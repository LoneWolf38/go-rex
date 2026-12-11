package gorex

import (
	"net/http"
	"time"
)

type ConnOptions func(*Conn)

// WithConnString sets the server endpoint, overriding REX_SERVER.
func WithConnString(s string) ConnOptions {
	return func(c *Conn) { c.connString = s }
}

// WithTimeout sets a default timeout for control calls. Zero leaves the
// deadline to the caller's context.
func WithTimeout(timeout time.Duration) ConnOptions {
	return func(c *Conn) { c.timeout = timeout }
}

// WithClientInfo identifies this client in the hello message.
func WithClientInfo(info ClientInfo) ConnOptions {
	return func(c *Conn) { c.clientInfo = &info }
}

// WithReconnectToken asks Rex to resume a previous client. See Welcome.Client.
func WithReconnectToken(token string) ConnOptions {
	return func(c *Conn) { c.reconnectToken = token }
}

// WithHTTPClient configures network HTTP and WebSocket connections, including
// TLS and authentication. For local endpoints, its transport must be an
// *http.Transport or nil so the socket dialer can be installed on a clone.
func WithHTTPClient(client *http.Client) ConnOptions {
	return func(c *Conn) { c.httpClient = client }
}

// WithTransport supplies an already initialized custom control transport.
// Conn takes ownership of it and closes it when Close is called.
func WithTransport(transport Transport) ConnOptions {
	return func(c *Conn) { c.transport = transport }
}
