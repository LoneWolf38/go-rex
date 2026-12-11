// Command genmethods generates the Rex client methods from API.md.
package main

import (
	"fmt"
	"go/format"
	"log"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	methodHeading = regexp.MustCompile("(?m)^### `([\\w.]+)`[ \t]*$")
	argsHeading   = regexp.MustCompile("(?m)^Arguments(?: under `args`)?:\n\n")
	resultHeading = regexp.MustCompile("(?m)^Result:\n\n")
	fieldLine     = regexp.MustCompile("^( *)- `([^`]+)` \\(([^)]+)\\): (.*)")
	initialisms   = " api cli cwd eof fs html http id io ip json os pid pwd ssh tcp tls tty udp ui url uuid vt "
)

type method struct {
	name        string
	description string
	args        []*field
	result      []*field
	exampleArgs string
}

type field struct {
	key         string
	shape       string
	required    bool
	description string
	children    []*field
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("genmethods: ")

	document, err := os.ReadFile("API.md")
	if err != nil {
		log.Fatal(err)
	}
	methods := parseReference(string(document))
	g := newGenerator(methods)
	methodSource := g.generate(methods, string(document))
	exampleSource := g.generateExamples(methods)
	writeSource("methods_gen.go", methodSource)
	writeSource("methods_examples_test.go", exampleSource)
}

func writeSource(filename, source string) {
	formatted, err := format.Source([]byte(source))
	if err != nil {
		log.Fatalf("format %s: %v", filename, err)
	}
	if err := os.WriteFile(filename, formatted, 0644); err != nil {
		log.Fatal(err)
	}
}

func parseReference(document string) []method {
	_, reference, ok := strings.Cut(document, "\n## Method Reference\n")
	if !ok {
		log.Fatal("API.md is missing its Method Reference section")
	}
	headings := methodHeading.FindAllStringSubmatchIndex(reference, -1)
	if len(headings) == 0 {
		log.Fatal("no methods found in API.md")
	}
	methods := make([]method, 0, len(headings))
	for i, heading := range headings {
		end := len(reference)
		if i+1 < len(headings) {
			end = headings[i+1][0]
		}
		section := strings.TrimSpace(reference[heading[1]:end])
		description, _, _ := strings.Cut(section, "\n\n")
		methods = append(methods, method{
			name:        reference[heading[2]:heading[3]],
			description: strings.ReplaceAll(description, "\n", " "),
			args:        readFields(section, argsHeading),
			result:      readFields(section, resultHeading),
			exampleArgs: readExampleArgs(section),
		})
	}
	return methods
}

func readFields(section string, heading *regexp.Regexp) []*field {
	start := heading.FindStringIndex(section)
	if start == nil {
		return nil
	}

	type level struct {
		depth  int
		fields *[]*field
	}
	var fields []*field
	stack := []level{{depth: -1, fields: &fields}}
	for _, line := range strings.Split(section[start[1]:], "\n") {
		match := fieldLine.FindStringSubmatch(line)
		if match == nil {
			break
		}
		depth := len(match[1])
		for stack[len(stack)-1].depth >= depth {
			stack = stack[:len(stack)-1]
		}
		shape, required := strings.CutSuffix(match[3], ", required")
		entry := &field{key: match[2], shape: shape, required: required, description: match[4]}
		siblings := stack[len(stack)-1].fields
		*siblings = append(*siblings, entry)
		stack = append(stack, level{depth: depth, fields: &entry.children})
	}
	return fields
}

func goName(key string) string {
	var name strings.Builder
	for _, word := range strings.FieldsFunc(key, func(r rune) bool {
		return strings.ContainsRune("._-", r)
	}) {
		if strings.Contains(initialisms, " "+word+" ") {
			name.WriteString(strings.ToUpper(word))
		} else {
			name.WriteString(strings.ToUpper(word[:1]) + strings.ToLower(word[1:]))
		}
	}
	return name.String()
}

func writeComment(out *strings.Builder, description string) {
	const width = 96
	var lineWidth int
	for _, word := range strings.Fields(description) {
		wordWidth := utf8.RuneCountInString(word)
		switch {
		case lineWidth == 0:
			out.WriteString("// ")
		case lineWidth+1+wordWidth > width:
			out.WriteString("\n// ")
			lineWidth = 0
		default:
			out.WriteByte(' ')
			lineWidth++
		}
		out.WriteString(word)
		lineWidth += wordWidth
	}
	out.WriteByte('\n')
}

type fieldReference struct {
	method string
	args   bool
	path   string
}

// Some field descriptions refer to another field's structure.
var references = map[string]fieldReference{
	"ClientKeymapArgsOverrides":                     {"client.keymap", true, "defaults"},
	"ClientKeymapResultBindings":                    {"client.keymap", true, "defaults.bindings"},
	"ClientKeymapResultActions":                     {"client.keymap", true, "actions"},
	"HostsPutResultHost":                            {"hosts.put", true, "host"},
	"TerminalProcessResultForeground":               {"com.superlogical.terminal.process", false, "child"},
	"SessionBootstrapResultAttachedSessionItemView": {"session.attach", false, "view"},
}

type generator struct {
	methods     map[string]method
	structNames map[string]string
	types       []string
}

func newGenerator(methods []method) *generator {
	g := &generator{methods: make(map[string]method), structNames: make(map[string]string)}
	for _, m := range methods {
		if _, ok := g.methods[m.name]; ok {
			log.Fatalf("duplicate method %s", m.name)
		}
		g.methods[m.name] = m
	}
	return g
}

func (g *generator) childrenOf(ref fieldReference) []*field {
	m := g.methods[ref.method]
	fields := m.result
	if ref.args {
		fields = m.args
	}
	for _, key := range strings.Split(ref.path, ".") {
		var found *field
		for _, entry := range fields {
			if entry.key == key {
				found = entry
				break
			}
		}
		if found == nil {
			log.Fatalf("field %s.%s is missing", ref.method, ref.path)
		}
		fields = found.children
	}
	return fields
}

func (g *generator) generate(methods []method, document string) string {
	g.addType("Layout", g.childrenOf(fieldReference{"session.view", false, "windows.layers.layout"}), false,
		"Layout is a node in a window layer's layout tree.")

	var out strings.Builder
	out.WriteString("// Code generated from API.md by internal/genmethods. DO NOT EDIT.\n\n")
	out.WriteString("package gorex\n\nimport (\n\"context\"\n\"encoding/json\"\n)\n\n")
	g.writePhysicalKeys(&out)
	writeEventTypes(&out, document)
	for _, m := range methods {
		g.writeWrapper(&out, m)
	}
	out.WriteString(strings.Join(g.types, "\n\n"))
	out.WriteByte('\n')
	return out.String()
}

func (g *generator) writeWrapper(out *strings.Builder, m method) {
	blockMethod := strings.HasPrefix(m.name, "com.superlogical.")
	name := goName(strings.TrimPrefix(m.name, "com.superlogical."))
	argsName, resultName := name+"Args", name+"Result"
	if len(m.args) != 0 {
		g.addType(argsName, m.args, true, fmt.Sprintf("%s contains arguments for [Conn.%s].", argsName, name))
	}
	replyName := "EmptyReply"
	switch {
	case len(m.result) != 0:
		replyName = name + "Reply"
		g.addType(resultName, m.result, false, fmt.Sprintf("%s contains the result of [Conn.%s].", resultName, name))
		g.types = append(g.types, fmt.Sprintf("// %s contains the result and event sequence from [Conn.%s].\ntype %s struct {\nResult %s\n// Seq is the last event sequence queued before Rex started the request.\nSeq uint64\n}",
			replyName, name, replyName, resultName))
	case m.name == "help.all" || m.name == "session.help":
		replyName = "HelpReply"
	}

	params := "ctx context.Context"
	values := fmt.Sprintf("ctx, %q", m.name)
	helper := "callInto"
	if blockMethod {
		params += ", sessionID, blockID string"
		values += ", sessionID, blockID"
		helper = "callBlockInto"
	}
	if len(m.args) == 0 {
		values += ", nil"
	} else {
		params += ", args " + argsName
		values += ", args"
	}
	writeComment(out, fmt.Sprintf("%s calls %s. %s", name, m.name, m.description))
	out.WriteString("//\n")
	if blockMethod {
		writeComment(out, "Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.")
	}
	if len(m.args) != 0 {
		writeComment(out, fmt.Sprintf("See [%s] for argument fields and defaults.", argsName))
	}
	if blockMethod || len(m.args) != 0 {
		out.WriteString("//\n")
	}
	switch replyName {
	case "EmptyReply":
		writeComment(out, "Returns an [EmptyReply] with the response's event sequence.")
	case "HelpReply":
		writeComment(out, "Returns a [HelpReply] containing the server's schema document and the response's event sequence.")
	default:
		writeComment(out, fmt.Sprintf("Returns a [%s] containing the [%s] and the response's event sequence.", replyName, resultName))
	}
	fmt.Fprintf(out, "func (c *Conn) %s(%s) (%s, error) {\n", name, params, replyName)
	fmt.Fprintf(out, "var reply %s\nseq, err := c.%s(%s, &reply.Result)\n", replyName, helper, values)
	out.WriteString("reply.Seq = seq\nreturn reply, err\n}\n\n")
}

func (g *generator) addType(name string, fields []*field, args bool, description string) {
	// Reserve the parent's location before generating its nested types.
	index := len(g.types)
	g.types = append(g.types, "")
	var out strings.Builder
	if description != "" {
		writeComment(&out, description)
	}
	fmt.Fprintf(&out, "type %s struct {\n", name)
	for _, entry := range fields {
		fieldName := goName(entry.key)
		typ := g.goType(name+fieldName, entry, args)
		tag := entry.key
		if !entry.required {
			// Keep explicitly empty slices and maps in optional arguments.
			if args && (strings.HasPrefix(typ, "[]") || typ == "Object" || strings.HasPrefix(typ, "map[")) {
				tag += ",omitzero"
			} else {
				tag += ",omitempty"
			}
		}
		writeComment(&out, entry.description)
		if links := optionLinks[optionFields[name+fieldName]]; args && links != "" {
			writeComment(&out, "See "+links+".")
		}
		if args && entry.required {
			out.WriteString("// Required.\n")
		}
		fmt.Fprintf(&out, "%s %s `json:%q`\n", fieldName, typ, tag)
	}
	out.WriteByte('}')
	g.types[index] = out.String()
}

func (g *generator) nestedType(name string, fields []*field, args bool) string {
	var signature strings.Builder
	fmt.Fprintf(&signature, "%t", args)
	writeSignature(&signature, fields)
	key := signature.String()
	if existing, ok := g.structNames[key]; ok {
		return existing
	}
	g.structNames[key] = name
	g.addType(name, fields, args, "")
	return name
}

func writeSignature(out *strings.Builder, fields []*field) {
	out.WriteByte('(')
	for _, entry := range fields {
		fmt.Fprintf(out, "%q%q%t", entry.key, entry.shape, entry.required)
		writeSignature(out, entry.children)
	}
	out.WriteByte(')')
}

var scalarTypes = map[string]string{
	"string": "string", "integer": "int64", "boolean": "bool", "number": "float64",
}

func (g *generator) goType(name string, entry *field, args bool) string {
	shape, nullable := strings.CutSuffix(entry.shape, " or null")
	optional := !entry.required
	if typ, ok := scalarTypes[shape]; ok {
		if optional || nullable {
			return "*" + typ
		}
		return typ
	}
	switch entry.shape {
	case "object", "object or null":
		children := g.resolveChildren(name, entry.children)
		if len(children) == 0 {
			return "Object"
		}
		switch {
		case entry.key == "layout":
			return "*Layout"
		case entry.key == "view" && !args:
			if optional {
				return "*SessionViewResult"
			}
			return "SessionViewResult"
		case entry.key == "server_status" && !args:
			return "ServerStatusResult"
		}
		typ := g.nestedType(name, children, args)
		if optional || nullable {
			return "*" + typ
		}
		return typ
	case "object, same fields as `layout`":
		return "*Layout"
	case "array of objects", "array of objects or null":
		children := g.resolveChildren(name, entry.children)
		if len(children) == 0 {
			return "[]Object"
		}
		return "[]" + g.nestedType(strings.TrimSuffix(name, "s")+"Item", children, args)
	case "array of strings", "array of strings or null":
		return "[]string"
	case "array of strings or nulls, or null":
		return "[]*string"
	case "array of arrays of strings or nulls, or null":
		return "[][]*string"
	case "array of 4 numbers":
		return "[4]float64"
	case "map of string to object":
		return "map[string]Object"
	case "any", "string or object or null", "array of 4 numbers or object":
		if args {
			return "any"
		}
		return "json.RawMessage"
	default:
		log.Fatalf("unsupported field shape %q for %s", entry.shape, name)
		return ""
	}
}

func (g *generator) resolveChildren(name string, children []*field) []*field {
	if ref, ok := references[name]; ok {
		return g.childrenOf(ref)
	}
	switch {
	case strings.HasSuffix(name, "DevicePolicyTailscale"),
		strings.HasSuffix(name, "DevicePolicyAnonymous"),
		strings.HasSuffix(name, "DevicePolicyPairing"):
		return g.childrenOf(fieldReference{"server.status", false, "device_policy.remote_access"})
	case strings.HasSuffix(name, "DevicePolicyRestartRequired"):
		return g.childrenOf(fieldReference{"server.status", false, "device_policy.disabled"})
	}
	return children
}
