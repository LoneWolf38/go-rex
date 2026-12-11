package gorex

import (
	"context"
	"encoding/json"
)

// HelpDocument holds method descriptions and schemas from the connected server.
type HelpDocument struct {
	Methods    []Object        `json:"methods"`
	BlockTypes []Object        `json:"block_types"`
	HTTP       json.RawMessage `json:"http,omitempty"`
}

// HTTPHelp fetches the JSON schema reference from GET /api/help.
func (c *Conn) HTTPHelp(ctx context.Context) (HelpDocument, error) {
	var help HelpDocument
	data, err := c.getReference(ctx, HELP_API)
	if err != nil {
		return help, err
	}
	err = json.Unmarshal(data, &help)
	return help, err
}

// APIMarkdown fetches the server's Markdown reference.
func (c *Conn) APIMarkdown(ctx context.Context) ([]byte, error) {
	return c.getReference(ctx, "/llms.txt")
}

// APIHTML fetches the server's HTML reference.
func (c *Conn) APIHTML(ctx context.Context) ([]byte, error) {
	return c.getReference(ctx, "/llms.html")
}

func (c *Conn) getReference(ctx context.Context, path string) ([]byte, error) {
	if c.ws == nil {
		return nil, ErrUnsupportedTransport
	}
	return c.ws.endpoint.get(ctx, path)
}
