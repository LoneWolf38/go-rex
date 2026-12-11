# go-rex

[![Go Reference](https://pkg.go.dev/badge/github.com/LoneWolf38/go-rex.svg)](https://pkg.go.dev/github.com/LoneWolf38/go-rex)

Go client for Rex API revision 41 with typed wrappers for every control and block method in [API.md](API.md).

```sh
go get github.com/LoneWolf38/go-rex
```

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	rex "github.com/LoneWolf38/go-rex"
)

func main() {
	ctx := context.Background()
	client, err := rex.New(ctx,
		rex.WithClientInfo(rex.ClientInfo{Kind: rex.ClientKindCLI, Name: "session-list"}),
		rex.WithTimeout(5*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.SessionList(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, session := range reply.Result.Sessions {
		fmt.Println(session.SessionID, session.Label)
	}
}
```

`New` uses `REX_SERVER` by default. Use `WithConnString` to supply an endpoint such as `unix:///tmp/rex.sock`, a TCP address, or an HTTP(S) or WS(S) base URL. Windows clients can use named pipes. `WithHTTPClient` configures TLS and HTTP authentication. The context passed to `New` controls setup. Call `Close` to disconnect.

- Call `SessionAttach` or `SessionBootstrap` before acting on a session that requires attachment. Methods return concrete reply types such as `SessionListReply`, with a typed `Result` and the server's `Seq`. When building a local state view, apply events from `NextEvent` with a sequence higher than the reply's.
- Use `Call` and `CallBlock` for methods with caller-defined arguments or methods introduced after revision 41. Use `errors.As` with `*rex.APIError` and branch on `Code`. Optional scalar fields in typed arguments are pointers. A nil pointer omits the field, while a pointer to a zero value sends that value.
- Use `DataConnect` to obtain a block stream ticket and `OpenData` to exchange it for a data connection. For terminal output, pass `TerminalDataProtocol`, then read binary chunks. To resume, use the stream's latest reconnect token and `Offset()` after consuming the chunks returned by `Read`. The library exposes raw binary messages for subprotocols with their own framing.
- To resume a control client after a dropped connection, pass the latest token from `Welcome` to `WithReconnectToken` when creating a new connection. Refresh application state after reconnecting and check the outcome of interrupted calls before retrying.
- Use `HelpAll` or `HTTPHelp` for the connected server's method schemas. Use `APIMarkdown` and `APIHTML` for its rendered references.
- Use constants such as `SplitDirectionHorizontal`, `SplitSideAfter`, and `EventScopeSession` for built-in API values. Argument fields accept plain strings, including values from newer servers.

Every method wrapper calls the shared `Transport`. Supply an alternative control transport with `WithTransport`. Use `go doc Conn.SessionAttach` to inspect a method locally. Regenerate the wrappers, method documentation, and Go examples from `API.md` with `go generate ./...`.

## Pane example

Run this from a terminal with `REX_SERVER` set to your Rex endpoint.

```sh
cd examples
go run main.go
```

Open the `ls demo` tab in the new `go-rex-example` session. The two side-by-side panes and the floating pane each display `ls` output.
