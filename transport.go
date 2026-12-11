package gorex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	handshakeTimeout = 5 * time.Second
	controlReadLimit = 8 << 20
	requestFragment  = 32 << 10
	eventQueueSize   = 64
)

// ErrEventBacklog means the event reader fell behind. Pending control calls
// still work. Reconnect and refresh state to start receiving events again.
var ErrEventBacklog = errors.New("rex: event queue exceeded")

// ClientInfo is the identity sent in a control hello.
type ClientInfo struct {
	// Kind describes the client program. See [ClientKindCLI] and [ClientKindApp].
	Kind string `json:"kind,omitempty"`
	// Platform describes where the program runs. See [ClientPlatformMacOS] and
	// [ClientPlatformLinux].
	Platform string `json:"platform,omitempty"`
	Name     string `json:"name,omitempty"`
	Version  string `json:"version,omitempty"`
	Label    string `json:"label,omitempty"`
}

// Welcome describes the negotiated control connection.
type Welcome struct {
	Protocol          string         `json:"protocol"`
	Limits            ControlLimits  `json:"limits"`
	Carriers          []Carrier      `json:"carriers"`
	Client            *WelcomeClient `json:"client"`
	Features          []string       `json:"features"`
	APIRevision       int            `json:"api_revision"`
	APIServerRevision int            `json:"api_server_revision"`
	APIMinRevision    int            `json:"api_min_revision"`
}

type ControlLimits struct {
	MaxMessageBytes int `json:"max_message_bytes"`
}

type Carrier struct {
	Carrier string   `json:"carrier"`
	Port    int      `json:"port"`
	ALPN    []string `json:"alpn"`
}

type WelcomeClient struct {
	ID             string `json:"id"`
	ReconnectToken string `json:"reconnect_token"`
	Resumed        bool   `json:"resumed"`
}

// EventPayload carries a Rex event's name and type-specific JSON.
type EventPayload struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Event is an unsolicited control message with its connection sequence.
type Event struct {
	Seq uint64
	EventPayload
}

// SessionEvent is the payload of a session_event.
type SessionEvent struct {
	SessionID string       `json:"session_id"`
	Event     EventPayload `json:"event"`
}

type requestMessage struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Method  string          `json:"method"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type responseMessage struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Response
}

type outboundRequest struct {
	ctx  context.Context
	data []byte
}

type webSocketTransport struct {
	endpoint *endpoint
	socket   *websocket.Conn
	welcome  Welcome
	maxSize  int

	ctx      context.Context
	cancel   context.CancelFunc
	requests chan outboundRequest
	events   chan Event

	mu      sync.Mutex
	nextID  uint64
	pending map[string]chan Response
	err     error

	// The read loop owns the queue. It publishes eventErr by closing events.
	eventErr error
}

func openControl(ctx context.Context, endpoint *endpoint, info *ClientInfo, token string) (*webSocketTransport, error) {
	hello, err := json.Marshal(struct {
		Type           string      `json:"type"`
		APIRevision    int         `json:"api_revision"`
		APIMinRevision int         `json:"api_min_revision"`
		Client         *ClientInfo `json:"client,omitempty"`
		ReconnectToken string      `json:"reconnect_token,omitempty"`
	}{"hello", APIRevision, APIRevision, info, token})
	if err != nil {
		return nil, err
	}
	if len(hello) >= 512 {
		return nil, errors.New("rex: hello must be under 512 bytes")
	}
	ctx, cancel := context.WithTimeout(ctx, handshakeTimeout)
	defer cancel()
	socket, err := endpoint.dial(ctx, CONTROL_API, ControlProtocol)
	if err != nil {
		return nil, err
	}
	welcome, err := controlHandshake(ctx, socket, hello)
	if err != nil {
		_ = socket.CloseNow()
		return nil, err
	}
	size := min(welcome.Limits.MaxMessageBytes, controlReadLimit)
	socket.SetReadLimit(int64(size))
	lifetime, stop := context.WithCancel(context.Background())
	t := &webSocketTransport{
		endpoint: endpoint, socket: socket, welcome: welcome, maxSize: size,
		ctx: lifetime, cancel: stop, requests: make(chan outboundRequest),
		events: make(chan Event, eventQueueSize), pending: make(map[string]chan Response),
	}
	go t.readLoop()
	go t.writeLoop()
	go t.keepalive()
	return t, nil
}

func controlHandshake(ctx context.Context, socket *websocket.Conn, hello []byte) (Welcome, error) {
	socket.SetReadLimit(controlReadLimit)
	if err := socket.Write(ctx, websocket.MessageText, hello); err != nil {
		return Welcome{}, fmt.Errorf("rex: send hello: %w", err)
	}
	kind, data, err := socket.Read(ctx)
	if err != nil {
		return Welcome{}, fmt.Errorf("rex: read welcome: %w", err)
	}
	var message struct {
		Type string `json:"type"`
		Welcome
	}
	if err := json.Unmarshal(data, &message); err != nil {
		return Welcome{}, fmt.Errorf("rex: decode welcome: %w", err)
	}
	if kind != websocket.MessageText || message.Type != "welcome" || message.Protocol != ControlProtocol {
		return Welcome{}, errors.New("rex: invalid control welcome")
	}
	if message.APIRevision != APIRevision {
		return Welcome{}, fmt.Errorf("rex: expected API revision %d, got %d", APIRevision, message.APIRevision)
	}
	if message.Limits.MaxMessageBytes < 65536 {
		return Welcome{}, errors.New("rex: invalid control message limit")
	}
	return message.Welcome, nil
}

func (t *webSocketTransport) RoundTrip(ctx context.Context, method string, payload json.RawMessage) (Response, error) {
	t.mu.Lock()
	if t.err != nil {
		t.mu.Unlock()
		return Response{}, t.err
	}
	t.nextID++
	id := strconv.FormatUint(t.nextID, 10)
	reply := make(chan Response, 1)
	t.pending[id] = reply
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		delete(t.pending, id)
		t.mu.Unlock()
	}()

	data, err := json.Marshal(requestMessage{"request", id, method, payload})
	if err != nil {
		return Response{}, err
	}
	if len(data) > t.maxSize {
		return Response{}, fmt.Errorf("rex: %s request is %d bytes, limit is %d", method, len(data), t.maxSize)
	}
	select {
	case t.requests <- outboundRequest{ctx: ctx, data: data}:
	case <-ctx.Done():
		return Response{}, ctx.Err()
	case <-t.ctx.Done():
		return Response{}, t.connectionError()
	}

	select {
	case response := <-reply:
		return response, nil
	case <-ctx.Done():
		return Response{}, ctx.Err()
	case <-t.ctx.Done():
		select {
		case response := <-reply:
			return response, nil
		default:
			return Response{}, t.connectionError()
		}
	}
}

func (t *webSocketTransport) writeLoop() {
	for {
		select {
		case req := <-t.requests:
			if req.ctx.Err() != nil {
				continue
			}
			// Canceling a partial WebSocket message would break other calls.
			ctx, cancel := context.WithTimeout(t.ctx, 30*time.Second)
			err := writeText(ctx, t.socket, req.data)
			cancel()
			if err != nil {
				t.abort(fmt.Errorf("rex: write request: %w", err))
				return
			}
		case <-t.ctx.Done():
			return
		}
	}
}

func writeText(ctx context.Context, socket *websocket.Conn, data []byte) error {
	if len(data) <= requestFragment {
		return socket.Write(ctx, websocket.MessageText, data)
	}
	writer, err := socket.Writer(ctx, websocket.MessageText)
	if err != nil {
		return err
	}
	for len(data) > 0 {
		size := min(len(data), requestFragment)
		if _, err := writer.Write(data[:size]); err != nil {
			return err
		}
		data = data[size:]
	}
	return writer.Close()
}

func (t *webSocketTransport) readLoop() {
	eventsOpen := true
	defer func() {
		if eventsOpen {
			t.eventErr = t.connectionError()
			close(t.events)
		}
	}()
	for {
		kind, data, err := t.socket.Read(context.Background())
		if err != nil {
			t.abort(fmt.Errorf("rex: read control message: %w", err))
			return
		}
		var msg responseMessage
		if kind != websocket.MessageText {
			t.abort(errors.New("rex: control message must be text"))
			return
		}
		if err := json.Unmarshal(data, &msg); err != nil {
			t.abort(fmt.Errorf("rex: decode control message: %w", err))
			return
		}
		switch msg.Type {
		case "response":
			t.mu.Lock()
			if dest, ok := t.pending[msg.ID]; ok {
				delete(t.pending, msg.ID)
				dest <- msg.Response
			}
			t.mu.Unlock()
		case "event":
			if !eventsOpen {
				continue
			}
			event := Event{Seq: msg.Seq}
			if err := json.Unmarshal(msg.Payload, &event.EventPayload); err != nil {
				t.abort(fmt.Errorf("rex: decode event: %w", err))
				return
			}
			select {
			case t.events <- event:
			default:
				t.eventErr = ErrEventBacklog
				close(t.events)
				eventsOpen = false
			}
		}
	}
}

func (t *webSocketTransport) keepalive() {
	ticker := time.NewTicker(120 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(t.ctx, 60*time.Second)
			err := t.socket.Ping(ctx)
			cancel()
			if err != nil {
				t.abort(fmt.Errorf("rex: control keepalive: %w", err))
				return
			}
		case <-t.ctx.Done():
			return
		}
	}
}

func (t *webSocketTransport) connectionError() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.err
}

func (t *webSocketTransport) connected() bool {
	return t.ctx.Err() == nil
}

func (t *webSocketTransport) finish(err error) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return false
	}
	t.err = err
	t.cancel()
	t.endpoint.closeIdle()
	return true
}

func (t *webSocketTransport) abort(err error) {
	if t.finish(err) {
		_ = t.socket.CloseNow()
	}
}

func (t *webSocketTransport) Close() error {
	if t.finish(ErrClosed) {
		return t.socket.Close(websocket.StatusNormalClosure, "")
	}
	return nil
}

// Welcome returns the negotiated connection metadata, including the reconnect
// token when the server supports reconnection. Treat that token as a secret.
func (c *Conn) Welcome() (Welcome, error) {
	if c.ws == nil {
		return Welcome{}, ErrUnsupportedTransport
	}
	w := c.ws.welcome
	w.Features = append([]string(nil), w.Features...)
	w.Carriers = append([]Carrier(nil), w.Carriers...)
	for i := range w.Carriers {
		w.Carriers[i].ALPN = append([]string(nil), w.Carriers[i].ALPN...)
	}
	if w.Client != nil {
		client := *w.Client
		w.Client = &client
	}
	return w, nil
}

// NextEvent waits for the next server event in wire order. Read from a single
// goroutine to process events in that order.
func (c *Conn) NextEvent(ctx context.Context) (Event, error) {
	if c.ws == nil {
		return Event{}, ErrUnsupportedTransport
	}
	select {
	case event, ok := <-c.ws.events:
		if !ok {
			return Event{}, c.ws.eventErr
		}
		return event, nil
	case <-ctx.Done():
		return Event{}, ctx.Err()
	}
}
