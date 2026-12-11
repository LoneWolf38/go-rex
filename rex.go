// Package gorex is a Go client for the Rex control and data APIs.
//
// Use [New] to connect to a server using REX_SERVER or [WithConnString].
// Use [Conn.SessionList] to find sessions and [Conn.SessionAttach] to act
// on a session and receive its events.
//
// # Method calls
//
// Each Rex method has a typed Go method on [Conn]. The method's argument type
// documents required fields and defaults. A nil pointer in an optional argument
// omits the field. Use an explicit pointer to send the zero value.
//
// A reply contains the decoded Result and a Seq marking the last event queued
// before Rex started the request. Apply events with a higher sequence when
// combining a snapshot with events from [Conn.NextEvent]. Use errors.As to
// inspect a server error as an [APIError].
//
// The method examples use a running Rex server. Replace placeholder IDs with
// IDs from that server. Use [Conn.Call] or [Conn.CallBlock] for custom methods.
package gorex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

//go:generate go run ./internal/genmethods

const (
	CONTROL_API = "/api/control"
	DATA_API    = "/api/data"
	HELP_API    = "/api/help"

	APIRevision     = 41
	ControlProtocol = "rex.control.v1"
)

// NoConnStringFound reports that neither WithConnString nor REX_SERVER supplied an endpoint.
var NoConnStringFound = errors.New("rex: no connection string")

// ErrClosed indicates that the caller has closed the connection.
var ErrClosed = errors.New("rex: connection closed")

// ErrUnsupportedTransport indicates that an operation needs the built-in WebSocket transport.
var ErrUnsupportedTransport = errors.New("rex: operation requires the built-in transport")

// Transport exchanges Rex control requests and responses. Implementations must
// support concurrent calls and unblock pending requests on Close.
type Transport interface {
	RoundTrip(ctx context.Context, method string, payload json.RawMessage) (Response, error)
	Close() error
}

// Response holds a control response's sequence, result, and optional API error.
type Response struct {
	Seq     uint64          `json:"seq"`
	Payload json.RawMessage `json:"payload"`
	Error   *APIError       `json:"error,omitempty"`
}

// APIError is a method error returned by the server. Use Code or Status to inspect it.
// See [ErrorCodeBadRequest], [ErrorCodeNotFound], and the other ErrorCode constants.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("rex: %s (%d): %s", e.Code, e.Status, e.Message)
}

// EmptyReply holds the event sequence and empty result of a successful call.
type EmptyReply struct {
	Result struct{}
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// HelpReply pairs a help document with its event sequence.
type HelpReply struct {
	Result HelpDocument
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// Object is a JSON object whose fields are defined by the server or caller.
type Object = map[string]json.RawMessage

// Conn is a Rex API client. Its methods may be called concurrently.
type Conn struct {
	connString     string
	timeout        time.Duration
	clientInfo     *ClientInfo
	reconnectToken string
	httpClient     *http.Client

	transport Transport
	ws        *webSocketTransport
	closed    atomic.Bool
	closeOnce sync.Once
}

// New opens the control connection and completes the Rex handshake. The
// context applies to setup; use Close to end the lifetime of the connection.
func New(ctx context.Context, opts ...ConnOptions) (*Conn, error) {
	c := &Conn{connString: os.Getenv("REX_SERVER")}
	for _, opt := range opts {
		opt(c)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.transport != nil {
		return c, nil
	}
	if c.connString == "" {
		return nil, NoConnStringFound
	}
	endpoint, err := newEndpoint(c.connString, c.httpClient)
	if err != nil {
		return nil, err
	}
	c.ws, err = openControl(ctx, endpoint, c.clientInfo, c.reconnectToken)
	if err != nil {
		endpoint.closeIdle()
		return nil, err
	}
	c.transport = c.ws
	return c, nil
}

// Close ends the control connection and wakes pending calls and event reads.
func (c *Conn) Close() {
	c.closeOnce.Do(func() {
		c.closed.Store(true)
		if c.transport != nil {
			_ = c.transport.Close()
		}
	})
}

// Connected reports whether the connection is open as far as the client knows.
func (c *Conn) Connected() bool {
	return c.transport != nil && !c.closed.Load() && (c.ws == nil || c.ws.connected())
}

// Call sends a documented or custom Rex method. The arguments must marshal
// to a JSON object. A nil payload omits the request's payload field.
func (c *Conn) Call(ctx context.Context, method string, payload any) (Response, error) {
	if c.transport == nil || c.closed.Load() {
		return Response{}, ErrClosed
	}
	if method == "" {
		return Response{}, errors.New("rex: method is empty")
	}
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	var raw json.RawMessage
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return Response{}, fmt.Errorf("rex: encode %s arguments: %w", method, err)
		}
		if data[0] != '{' {
			return Response{}, fmt.Errorf("rex: %s arguments must be a JSON object", method)
		}
		raw = data
	}
	response, err := c.transport.RoundTrip(ctx, method, raw)
	if err == nil && response.Error != nil {
		err = response.Error
	}
	return response, err
}

type blockPayload struct {
	SessionID string `json:"session_id"`
	BlockID   string `json:"block_id"`
	Args      any    `json:"args"`
}

// CallBlock calls a custom block method with the documented argument envelope.
func (c *Conn) CallBlock(ctx context.Context, method, sessionID, blockID string, args any) (Response, error) {
	if args == nil {
		args = struct{}{}
	}
	return c.Call(ctx, method, blockPayload{sessionID, blockID, args})
}

func decodeResult(method string, response Response, err error, result any) (uint64, error) {
	if err != nil {
		return response.Seq, err
	}
	if err := json.Unmarshal(response.Payload, result); err != nil {
		return response.Seq, fmt.Errorf("rex: decode %s result: %w", method, err)
	}
	return response.Seq, nil
}

func (c *Conn) callInto(ctx context.Context, method string, args, result any) (uint64, error) {
	resp, err := c.Call(ctx, method, args)
	return decodeResult(method, resp, err, result)
}

func (c *Conn) callBlockInto(ctx context.Context, method, sessionID, blockID string, args, result any) (uint64, error) {
	resp, err := c.CallBlock(ctx, method, sessionID, blockID, args)
	return decodeResult(method, resp, err, result)
}
