package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
)

// Explicit samples cover methods whose arguments have no example in API.md.
var exampleArguments = map[string]string{
	"focus_history.reverse":                    `{}`,
	"com.superlogical.fs.drag":                 `{"at":{"x":0,"y":0}}`,
	"com.superlogical.fs.drop":                 `{"at":{"x":0,"y":0},"items":[{"kind":"data","name":"hello.txt","data":"aGVsbG8K"}]}`,
	"com.superlogical.fs.download_begin":       `{"ref":"download:01234567-89ab-4def-8123-456789abcdef","paths":["README.md"]}`,
	"com.superlogical.fs.upload_begin":         `{"ref":"upload:01234567-89ab-4def-8123-456789abcdef","roots":1,"entries":1,"size":5}`,
	"com.superlogical.onboarding.set_step":     `{"step":""}`,
	"com.superlogical.terminal.blob_read":      `{"max_bytes":4096}`,
	"com.superlogical.terminal.clipboard_read": `{"max_bytes":4096}`,
	"com.superlogical.terminal.download_begin": `{"ref":"download:01234567-89ab-4def-8123-456789abcdef","path":"README.md"}`,
	"com.superlogical.terminal.drop":           `{"items":[{"kind":"data","name":"hello.txt","data":"aGVsbG8K"}]}`,
	"com.superlogical.terminal.format":         `{"format":"text","trim":true}`,
	"com.superlogical.terminal.input":          `{"parts":[{"paste":"ls"},{"key":"enter"}]}`,
	"com.superlogical.terminal.list_dir":       `{"path":".","files":true}`,
	"com.superlogical.terminal.resize":         `{"columns":100,"rows":35}`,
	"com.superlogical.terminal.set_theme":      `{"background":"#161616","foreground":"#eeeeee","scheme":"dark"}`,
	"com.superlogical.terminal.upload_begin":   `{"ref":"upload:01234567-89ab-4def-8123-456789abcdef","name":"hello.txt","size":5}`,
	"com.superlogical.terminal.write":          `{"data":"ls\n"}`,
}

func readExampleArgs(section string) string {
	const start = "Example arguments:\n\n" + "```json\n"
	_, code, ok := strings.Cut(section, start)
	if !ok {
		return ""
	}
	example, _, ok := strings.Cut(code, "\n```")
	if !ok {
		log.Fatal("unterminated example arguments in API.md")
	}
	return example
}

func (g *generator) generateExamples(methods []method) string {
	var examples strings.Builder
	for _, m := range methods {
		g.writeExample(&examples, m)
	}
	var out strings.Builder
	out.WriteString("// Code generated from API.md by internal/genmethods. DO NOT EDIT.\n\npackage gorex_test\n\nimport (\n\"context\"\n")
	if strings.Contains(examples.String(), "json.RawMessage") {
		out.WriteString("\"encoding/json\"\n")
	}
	out.WriteString("\"fmt\"\n\"log\"\n\nrex \"github.com/LoneWolf38/go-rex\"\n)\n\n")
	out.WriteString(examples.String())
	return out.String()
}

func (g *generator) writeExample(out *strings.Builder, m method) {
	blockMethod := strings.HasPrefix(m.name, "com.superlogical.")
	name := goName(strings.TrimPrefix(m.name, "com.superlogical."))
	fmt.Fprintf(out, "func ExampleConn_%s() {\n", name)
	out.WriteString("ctx := context.Background()\nclient, err := rex.New(ctx)\n")
	writeErrorCheck(out)
	out.WriteString("defer client.Close()\n\n")

	raw := m.exampleArgs
	if raw == "" {
		raw = exampleArguments[m.name]
	}
	args := make(map[string]json.RawMessage)
	if len(m.args) != 0 {
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			log.Fatalf("example arguments for %s: %v", m.name, err)
		}
	}

	values := "ctx"
	attached := false
	if blockMethod {
		out.WriteString("// Use IDs from your Rex session and block.\nsessionID := \"session:<uuid>\"\nblockID := \"block:<uuid>\"\n")
		attached = true
		values += ", sessionID, blockID"
	} else if id := args["session_id"]; needsAttachment(m.name) && len(id) != 0 && string(id) != "null" {
		fmt.Fprintf(out, "// Use the ID of a session on your server.\nsessionID := %s\n", scalarLiteral("string", id))
		attached = true
	}
	if attached {
		out.WriteString("if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {\nlog.Fatal(err)\n}\n\n")
	}
	if len(m.args) != 0 {
		literal := g.exampleStruct(name+"Args", m.args, args, attached && !blockMethod)
		values += ", " + literal
	}
	fmt.Fprintf(out, "reply, err := client.%s(%s)\n", name, values)
	writeErrorCheck(out)
	fmt.Fprintf(out, "fmt.Println(%s)\n}\n\n", resultExpression(m))
}

// These examples use the session ID without first attaching to it.
func needsAttachment(method string) bool {
	switch method {
	case "session.attach", "client.list", "client.perform":
		return false
	}
	return true
}

func writeErrorCheck(out *strings.Builder) {
	out.WriteString("if err != nil {\nlog.Fatal(err)\n}\n")
}

func resultExpression(m method) string {
	if m.name == "help.all" || m.name == "session.help" {
		return "len(reply.Result.Methods)"
	}
	if result := resultField("reply.Result", m.result); result != "" {
		return result
	}
	return "reply.Seq"
}

func resultField(parent string, fields []*field) string {
	for _, entry := range fields {
		if !entry.required {
			continue
		}
		switch entry.key {
		case "ticket", "token", "reconnect_token", "code", "auth_url":
			continue
		}
		access := parent + "." + goName(entry.key)
		switch {
		case entry.shape == "object":
			if child := resultField(access, entry.children); child != "" {
				return child
			}
		case strings.HasPrefix(entry.shape, "array of "):
			return "len(" + access + ")"
		case scalarTypes[entry.shape] != "":
			return access
		}
	}
	return ""
}

func (g *generator) exampleStruct(name string, fields []*field, data map[string]json.RawMessage, useSessionID bool) string {
	if len(data) == 0 {
		return "rex." + name + "{}"
	}
	var out strings.Builder
	fmt.Fprintf(&out, "rex.%s{\n", name)
	seen := 0
	for _, entry := range fields {
		raw, ok := data[entry.key]
		if !ok {
			continue
		}
		seen++
		fieldName := goName(entry.key)
		form := "sessionID"
		if entry.key != "session_id" || !useSessionID {
			fieldPath := name + fieldName
			typ := g.goType(fieldPath, entry, true)
			form = g.exampleValue(fieldPath, typ, g.resolveChildren(fieldPath, entry.children), raw)
		} else if !entry.required || strings.HasSuffix(entry.shape, " or null") {
			form = "&sessionID"
		}
		fmt.Fprintf(&out, "%s: %s,\n", fieldName, form)
	}
	if seen != len(data) {
		log.Fatalf("unrecognized example fields for %s", name)
	}
	out.WriteByte('}')
	return out.String()
}

func (g *generator) exampleValue(fieldPath, typ string, fields []*field, raw json.RawMessage) string {
	if string(raw) == "null" {
		return "nil"
	}
	if elem, ok := strings.CutPrefix(typ, "[]"); ok {
		var values []json.RawMessage
		decodeExample(raw, &values)
		var items []string
		for _, value := range values {
			items = append(items, g.exampleValue(fieldPath, elem, fields, value))
		}
		return "[]" + qualify(elem) + "{" + strings.Join(items, ", ") + "}"
	}
	base, pointer := strings.CutPrefix(typ, "*")
	switch base {
	case "string", "bool", "int64", "float64":
		literal := string(raw)
		if base == "string" {
			literal = exampleString(fieldPath, raw)
		}
		if !pointer {
			return literal
		}
		if base == "int64" || base == "float64" {
			literal = base + "(" + literal + ")"
		}
		return "new(" + literal + ")"
	case "Object":
		var data map[string]json.RawMessage
		decodeExample(raw, &data)
		keys := make([]string, 0, len(data))
		for key := range data {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		var out strings.Builder
		out.WriteString("rex.Object{\n")
		for _, key := range keys {
			keyLiteral := strconv.Quote(key)
			if strings.HasSuffix(fieldPath, "Layout") && (key == "block" || key == "split") {
				keyLiteral = "rex.Layout" + goName(key) + "Key"
			}
			fmt.Fprintf(&out, "%s: %s,\n", keyLiteral, rawLiteral(data[key]))
		}
		out.WriteByte('}')
		return out.String()
	case "any":
		switch raw[0] {
		case '{', '[':
			return rawLiteral(raw)
		case '"':
			return scalarLiteral("string", raw)
		default:
			return string(raw)
		}
	}
	if len(fields) == 0 {
		log.Fatalf("unsupported example value for %s", typ)
	}
	var data map[string]json.RawMessage
	decodeExample(raw, &data)
	literal := g.exampleStruct(base, fields, data, false)
	if pointer {
		return "&" + literal
	}
	return literal
}

func qualify(typ string) string {
	base, pointer := strings.CutPrefix(typ, "*")
	if base[0] >= 'A' && base[0] <= 'Z' {
		base = "rex." + base
	}
	if pointer {
		return "*" + base
	}
	return base
}

func scalarLiteral(typ string, raw json.RawMessage) string {
	if typ != "string" {
		return string(raw)
	}
	var value string
	decodeExample(raw, &value)
	return strconv.Quote(value)
}

func rawLiteral(raw json.RawMessage) string {
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		log.Fatalf("invalid example JSON: %v", err)
	}
	if strings.ContainsRune(compact.String(), '`') {
		return fmt.Sprintf("json.RawMessage(%q)", compact.String())
	}
	return "json.RawMessage(`" + compact.String() + "`)"
}

func decodeExample(raw json.RawMessage, value any) {
	if err := json.Unmarshal(raw, value); err != nil {
		log.Fatalf("invalid example value %s: %v", raw, err)
	}
}
