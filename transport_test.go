package gorex

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func acceptTestSocket(t *testing.T, w http.ResponseWriter, r *http.Request, protocol string) *websocket.Conn {
	t.Helper()
	socket, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{protocol}})
	if err != nil {
		t.Error(err)
		return nil
	}
	socket.SetReadLimit(1 << 20)
	return socket
}

func welcomeTestControl(t *testing.T, ctx context.Context, socket *websocket.Conn) bool {
	t.Helper()
	kind, data, err := socket.Read(ctx)
	var hello struct {
		Type           string `json:"type"`
		APIRevision    int    `json:"api_revision"`
		APIMinRevision int    `json:"api_min_revision"`
	}
	if err != nil || kind != websocket.MessageText || json.Unmarshal(data, &hello) != nil ||
		hello.Type != "hello" || hello.APIRevision != APIRevision || hello.APIMinRevision != APIRevision {
		t.Errorf("invalid hello %s (%v)", data, err)
		return false
	}
	return writeTestJSON(t, ctx, socket, struct {
		Type string `json:"type"`
		Welcome
	}{"welcome", Welcome{Protocol: ControlProtocol, APIRevision: APIRevision, Limits: ControlLimits{65536}}})
}

func writeTestJSON(t *testing.T, ctx context.Context, socket *websocket.Conn, v any) bool {
	t.Helper()
	data, err := json.Marshal(v)
	if err == nil {
		err = socket.Write(ctx, websocket.MessageText, data)
	}
	if err != nil {
		t.Error(err)
	}
	return err == nil
}

func readTestRequest(t *testing.T, ctx context.Context, socket *websocket.Conn) (requestMessage, bool) {
	t.Helper()
	kind, data, err := socket.Read(ctx)
	var req requestMessage
	if err != nil || kind != websocket.MessageText || json.Unmarshal(data, &req) != nil ||
		req.Type != "request" || req.ID == "" {
		t.Errorf("invalid request %s (%v)", data, err)
		return req, false
	}
	return req, true
}

func TestControlMultiplexing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	firstReceived := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != CONTROL_API {
			t.Errorf("unexpected endpoint %s", r.URL.Path)
		}
		socket := acceptTestSocket(t, w, r, ControlProtocol)
		if socket == nil {
			return
		}
		defer socket.CloseNow()
		if !welcomeTestControl(t, ctx, socket) {
			return
		}
		first, ok := readTestRequest(t, ctx, socket)
		if !ok {
			return
		}
		close(firstReceived)
		second, ok := readTestRequest(t, ctx, socket)
		if !ok {
			return
		}
		if first.Method != "server.status" || len(first.Payload) != 0 || second.Method != "com.superlogical.terminal.write" || first.ID == second.ID {
			t.Errorf("unexpected requests: %+v %+v", first, second)
		}
		data := strings.Repeat("a", 40000)
		want := `{"session_id":"session:test","block_id":"block:test","args":{"data":"` + data + `"}}`
		if string(second.Payload) != want {
			t.Errorf("unexpected terminal.write envelope (%d bytes)", len(second.Payload))
		}
		for _, message := range []responseMessage{
			{Type: "future"},
			{Type: "event", Response: Response{Seq: 1, Payload: json.RawMessage(`{"type":"keymap_changed","payload":{}}`)}},
			{Type: "response", ID: second.ID, Response: Response{Seq: 1, Payload: json.RawMessage(`{"bytes_written":40000}`)}},
			{Type: "response", ID: first.ID, Response: Response{Error: &APIError{Code: "conflict", Status: 409}}},
		} {
			if !writeTestJSON(t, ctx, socket, message) {
				return
			}
		}
		_, _, _ = socket.Read(ctx)
	}))
	defer server.Close()

	client, err := New(ctx, WithConnString(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	firstErr := make(chan error, 1)
	go func() {
		_, err := client.ServerStatus(ctx)
		firstErr <- err
	}()
	select {
	case <-firstReceived:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if _, err := client.TerminalWrite(ctx, "session:test", "block:test", TerminalWriteArgs{Data: strings.Repeat("a", 65536)}); err == nil {
		t.Fatal("expected oversized request to be rejected")
	}
	reply, err := client.TerminalWrite(ctx, "session:test", "block:test", TerminalWriteArgs{Data: strings.Repeat("a", 40000)})
	if err != nil || reply.Seq != 1 || reply.Result.BytesWritten != 40000 {
		t.Fatalf("unexpected write result %+v (%v)", reply, err)
	}
	var methodErr *APIError
	if err := <-firstErr; !errors.As(err, &methodErr) || methodErr.Code != "conflict" {
		t.Fatalf("unexpected status error %v", err)
	}
	event, err := client.NextEvent(ctx)
	if err != nil || event.Seq != 1 || event.Type != "keymap_changed" {
		t.Fatalf("unexpected event %+v (%v)", event, err)
	}
}

func TestCanceledCallIgnoresLateResponse(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	callCtx, cancelCall := context.WithCancel(ctx)
	defer cancelCall()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		socket := acceptTestSocket(t, w, r, ControlProtocol)
		if socket == nil {
			return
		}
		defer socket.CloseNow()
		if !welcomeTestControl(t, ctx, socket) {
			return
		}
		first, ok := readTestRequest(t, ctx, socket)
		if !ok {
			return
		}
		cancelCall()
		second, ok := readTestRequest(t, ctx, socket)
		if !ok {
			return
		}
		for _, message := range []responseMessage{
			{Type: "response", ID: first.ID, Response: Response{Payload: json.RawMessage(`{"pid":1}`)}},
			{Type: "response", ID: second.ID, Response: Response{Payload: json.RawMessage(`{"pid":2}`)}},
		} {
			if !writeTestJSON(t, ctx, socket, message) {
				return
			}
		}
		_, _, _ = socket.Read(ctx)
	}))
	defer server.Close()

	client, err := New(ctx, WithConnString(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.ServerStatus(callCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled call, got %v", err)
	}
	reply, err := client.ServerStatus(ctx)
	if err != nil || reply.Result.PID != 2 || !client.Connected() {
		t.Fatalf("unexpected result after cancellation %+v (%v)", reply, err)
	}
}

func TestDataHandshakeAndResume(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	token := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef"))
	mux := http.NewServeMux()
	mux.HandleFunc(CONTROL_API, func(w http.ResponseWriter, r *http.Request) {
		socket := acceptTestSocket(t, w, r, ControlProtocol)
		if socket == nil {
			return
		}
		defer socket.CloseNow()
		if welcomeTestControl(t, ctx, socket) {
			_, _, _ = socket.Read(ctx)
		}
	})
	mux.HandleFunc(DATA_API, func(w http.ResponseWriter, r *http.Request) {
		socket := acceptTestSocket(t, w, r, TerminalDataProtocol)
		if socket == nil {
			return
		}
		defer socket.CloseNow()
		kind, msg, err := socket.Read(ctx)
		if err != nil || kind != websocket.MessageBinary || len(msg) < 17 || string(msg[1:17]) != "0123456789abcdef" {
			t.Errorf("invalid data handshake %x (%v)", msg, err)
			return
		}
		if (msg[0] != 1 || len(msg) != 17) && (msg[0] != 2 || len(msg) != 25 || binary.LittleEndian.Uint64(msg[17:]) != 3) {
			t.Errorf("invalid data handshake layout %x", msg)
			return
		}
		welcome := make([]byte, 32)
		welcome[0] = 0x81
		copy(welcome[1:17], msg[1:17])
		binary.LittleEndian.PutUint32(welcome[20:24], 60000)
		binary.LittleEndian.PutUint64(welcome[24:32], 42)
		for _, bytes := range [][]byte{welcome, []byte("abc")} {
			if err := socket.Write(ctx, websocket.MessageBinary, bytes); err != nil {
				t.Error(err)
				return
			}
		}
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	client, err := New(ctx, WithConnString(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	stream, err := client.OpenData(ctx, TerminalDataProtocol, token)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	data, err := stream.Read(ctx)
	if err != nil || string(data) != "abc" || stream.Offset() != 3 || stream.Welcome().ChannelNonce != 42 {
		t.Fatalf("unexpected stream read %q (%v)", data, err)
	}
	resumed, err := client.ResumeData(ctx, TerminalDataProtocol, stream.Welcome().ReconnectToken, stream.Offset())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	data, err = resumed.Read(ctx)
	if err != nil || string(data) != "abc" || resumed.Offset() != 6 {
		t.Fatalf("unexpected resumed stream read %q (%v)", data, err)
	}
}
