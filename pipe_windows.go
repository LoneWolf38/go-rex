package gorex

import (
	"context"
	"net"
	"strings"

	"github.com/Microsoft/go-winio"
)

func pipeDialer(path string) dialContext {
	path = strings.ReplaceAll(path, "/", `\`)
	return func(ctx context.Context, _, _ string) (net.Conn, error) {
		return winio.DialPipeContext(ctx, path)
	}
}
