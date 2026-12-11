package gorex

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/coder/websocket"
)

type endpoint struct {
	base   url.URL
	client *http.Client
	local  *http.Transport
}

// HTTPError reports an unsuccessful HTTP request or WebSocket upgrade.
type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("rex: HTTP status %d", e.Status)
	}
	return fmt.Sprintf("rex: HTTP status %d: %s", e.Status, e.Message)
}

func newEndpoint(address string, client *http.Client) (*endpoint, error) {
	if client == nil {
		client = http.DefaultClient
	}
	switch {
	case strings.HasPrefix(address, "/") && !strings.HasPrefix(address, "//"):
		return localEndpoint(client, unixDialer(address))
	case strings.HasPrefix(address, `\\.\pipe\`), strings.HasPrefix(address, "//./pipe/"):
		return localEndpoint(client, pipeDialer(address))
	case !strings.Contains(address, "://"):
		address = "http://" + address
	}
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("rex: invalid endpoint: %w", err)
	}
	switch u.Scheme {
	case "unix":
		if u.Host != "" || !strings.HasPrefix(u.Path, "/") {
			return nil, fmt.Errorf("rex: unix endpoint requires an absolute socket path")
		}
		return localEndpoint(client, unixDialer(u.Path))
	case "npipe":
		path := u.Path
		if u.Host != "" {
			path = "//" + u.Host + path
		}
		return localEndpoint(client, pipeDialer(path))
	case "http", "https":
	case "ws":
		u.Scheme = "http"
	case "wss":
		u.Scheme = "https"
	default:
		return nil, fmt.Errorf("rex: unsupported endpoint scheme %q", u.Scheme)
	}
	if u.Hostname() == "" || u.Fragment != "" {
		return nil, fmt.Errorf("rex: endpoint requires a host and no fragment")
	}
	return &endpoint{base: *u, client: client}, nil
}

type dialContext func(context.Context, string, string) (net.Conn, error)

func unixDialer(path string) dialContext {
	return func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}
}

func localEndpoint(client *http.Client, dial dialContext) (*endpoint, error) {
	roundTripper := client.Transport
	if roundTripper == nil {
		roundTripper = http.DefaultTransport
	}
	base, ok := roundTripper.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("rex: a local endpoint requires an *http.Transport")
	}
	transport := base.Clone()
	transport.Proxy = nil
	transport.DialContext = dial
	local := *client
	local.Transport = transport
	return &endpoint{base: url.URL{Scheme: "http", Host: "localhost"}, client: &local, local: transport}, nil
}

func (e *endpoint) closeIdle() {
	if e.local != nil {
		e.local.CloseIdleConnections()
	}
}

func (e *endpoint) url(path string) string {
	u := e.base
	u.Path = strings.TrimRight(u.Path, "/") + path
	u.RawPath = ""
	return u.String()
}

func (e *endpoint) dial(ctx context.Context, path, protocol string) (*websocket.Conn, error) {
	conn, resp, err := websocket.Dial(ctx, e.url(path), &websocket.DialOptions{
		HTTPClient: e.client, Subprotocols: []string{protocol},
	})
	if err != nil {
		if resp != nil && resp.StatusCode != http.StatusSwitchingProtocols {
			return nil, responseError(resp)
		}
		return nil, fmt.Errorf("rex: open %s: %w", path, err)
	}
	if conn.Subprotocol() != protocol {
		_ = conn.CloseNow()
		return nil, fmt.Errorf("rex: server did not negotiate %s", protocol)
	}
	return conn, nil
}

func responseError(resp *http.Response) error {
	var body struct {
		Error string `json:"error"`
	}
	if resp.Body != nil {
		defer resp.Body.Close()
		// Read at most 4 KiB when decoding Rex's error message. An HTTP proxy
		// can return a much larger error page.
		_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&body)
	}
	return &HTTPError{Status: resp.StatusCode, Message: body.Error}
}

func (e *endpoint) get(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.url(path), nil)
	if err != nil {
		return nil, err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, responseError(resp)
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
