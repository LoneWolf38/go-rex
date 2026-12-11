package gorex

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	TerminalDataProtocol = "rex.data.terminal.v1"
	BytesDataProtocol    = "rex.data.bytes.v1"
	dataMessageLimit     = 64 << 10
)

// DataWelcome holds metadata for an accepted data connection.
type DataWelcome struct {
	ReconnectToken string
	ResumeWindow   time.Duration
	ChannelNonce   uint64
}

// DataRejectError reports the reason byte returned by the server on rejection.
type DataRejectError struct {
	Reason byte
}

func (e *DataRejectError) Error() string {
	return fmt.Sprintf("rex: data handshake rejected (reason %#02x)", e.Reason)
}

// DataStream is a WebSocket data connection. Use one reader to preserve wire order.
type DataStream struct {
	socket  *websocket.Conn
	welcome DataWelcome
	offset  atomic.Uint64
}

// OpenData exchanges a one-time Rex ticket for a data connection. Use
// DataConnect or the block's download or upload method to obtain the ticket.
// The context applies to the handshake.
func (c *Conn) OpenData(ctx context.Context, subprotocol, ticket string) (*DataStream, error) {
	token, err := parseDataToken(ticket)
	if err != nil {
		return nil, err
	}
	return c.openData(ctx, subprotocol, append([]byte{0x01}, token...), 0)
}

// ResumeData reconnects to a stream using the last welcome's token and the
// exact byte offset consumed by the caller. Stop reading the old stream first.
// A resume may be made even after the control connection closes.
func (c *Conn) ResumeData(ctx context.Context, subprotocol, reconnectToken string, offset uint64) (*DataStream, error) {
	token, err := parseDataToken(reconnectToken)
	if err != nil {
		return nil, err
	}
	message := binary.LittleEndian.AppendUint64(append([]byte{0x02}, token...), offset)
	return c.openData(ctx, subprotocol, message, offset)
}

func parseDataToken(value string) ([]byte, error) {
	token, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(token) != 16 {
		return nil, errors.New("rex: data ticket or reconnect token must encode 16 bytes")
	}
	return token, nil
}

func (c *Conn) openData(ctx context.Context, protocol string, message []byte, offset uint64) (*DataStream, error) {
	if c.ws == nil {
		return nil, ErrUnsupportedTransport
	}
	if protocol == "" {
		return nil, errors.New("rex: data subprotocol is empty")
	}
	ctx, cancel := context.WithTimeout(ctx, handshakeTimeout)
	defer cancel()
	socket, err := c.ws.endpoint.dial(ctx, DATA_API, protocol)
	if err != nil {
		return nil, err
	}
	socket.SetReadLimit(dataMessageLimit)
	welcome, err := dataHandshake(ctx, socket, message)
	if err != nil {
		_ = socket.CloseNow()
		return nil, err
	}
	stream := &DataStream{socket: socket, welcome: welcome}
	stream.offset.Store(offset)
	return stream, nil
}

func dataHandshake(ctx context.Context, socket *websocket.Conn, message []byte) (DataWelcome, error) {
	if err := socket.Write(ctx, websocket.MessageBinary, message); err != nil {
		return DataWelcome{}, fmt.Errorf("rex: send data handshake: %w", err)
	}
	kind, data, err := socket.Read(ctx)
	if err != nil {
		return DataWelcome{}, fmt.Errorf("rex: read data handshake: %w", err)
	}
	if kind != websocket.MessageBinary {
		return DataWelcome{}, errors.New("rex: data handshake must be binary")
	}
	if len(data) == 2 && data[0] == 0x82 {
		return DataWelcome{}, &DataRejectError{Reason: data[1]}
	}
	if len(data) != 32 || data[0] != 0x81 {
		return DataWelcome{}, errors.New("rex: invalid data welcome")
	}
	welcome := DataWelcome{
		ReconnectToken: base64.RawURLEncoding.EncodeToString(data[1:17]),
		ResumeWindow:   time.Duration(binary.LittleEndian.Uint32(data[20:24])) * time.Millisecond,
		ChannelNonce:   binary.LittleEndian.Uint64(data[24:32]),
	}
	if welcome.ChannelNonce == 0 {
		return DataWelcome{}, errors.New("rex: invalid data channel nonce")
	}
	return welcome, nil
}

// Welcome returns the stream's handshake metadata. Treat its token as a secret.
func (s *DataStream) Welcome() DataWelcome {
	return s.welcome
}

// Offset is the total number of stream bytes returned by Read, including the
// initial offset of a resumed connection.
func (s *DataStream) Offset() uint64 {
	return s.offset.Load()
}

// Read returns one binary message and advances Offset. Frame boundaries have
// no meaning in a terminal stream. Read returns io.EOF on a normal close.
// Canceling an in-progress read may end the socket.
func (s *DataStream) Read(ctx context.Context) ([]byte, error) {
	kind, data, err := s.socket.Read(ctx)
	if websocket.CloseStatus(err) == websocket.StatusNormalClosure {
		return nil, io.EOF
	}
	if err != nil {
		return nil, err
	}
	if kind != websocket.MessageBinary {
		_ = s.socket.CloseNow()
		return nil, errors.New("rex: data message must be binary")
	}
	s.offset.Add(uint64(len(data)))
	return data, nil
}

// Write sends a binary message for a data subprotocol that accepts client
// input. The caller supplies the subprotocol's message framing.
func (s *DataStream) Write(ctx context.Context, message []byte) error {
	return s.socket.Write(ctx, websocket.MessageBinary, message)
}

// Close ends the stream with a normal WebSocket close.
func (s *DataStream) Close() error {
	return s.socket.Close(websocket.StatusNormalClosure, "")
}
