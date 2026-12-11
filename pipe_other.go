//go:build !windows

package gorex

import (
	"context"
	"errors"
	"net"
)

func pipeDialer(string) dialContext {
	return func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("rex: Windows named pipes are unavailable on this platform")
	}
}
