package main

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
)

var quotedWord = regexp.MustCompile("`([a-z][a-z0-9_]*)`")

func (g *generator) writePhysicalKeys(out *strings.Builder) {
	description := g.childrenOf(fieldReference{"client.key", true, "key"})
	for _, entry := range description {
		if entry.key != "key" {
			continue
		}
		_, list, _ := strings.Cut(entry.description, "One of ")
		keys := quotedWord.FindAllStringSubmatch(list, -1)
		if len(keys) == 0 {
			break
		}
		out.WriteString("// Physical key codes for [ClientKeyArgsKey.Key].\nconst (\n")
		for _, key := range keys {
			fmt.Fprintf(out, "%s = %q\n", physicalKeyName(key[1]), key[1])
		}
		out.WriteString(")\n\n")
		return
	}
	log.Fatal("no physical key codes found in client.key")
}

func writeEventTypes(out *strings.Builder, document string) {
	_, reference, _ := strings.Cut(document, "\n## Event Reference\n")
	section, _, _ := strings.Cut(reference, "\n## Method Reference\n")
	headings := methodHeading.FindAllStringSubmatch(section, -1)
	if len(headings) == 0 {
		log.Fatal("no event types found in API.md")
	}
	out.WriteString("// Rex event types carried by [EventPayload].\nconst (\n")
	fmt.Fprintf(out, "EventTypeSessionEvent = %q\n", "session_event")
	for _, heading := range headings {
		fmt.Fprintf(out, "EventType%s = %q\n", goName(heading[1]), heading[1])
	}
	out.WriteString(")\n\n")
}

func physicalKeyName(value string) string {
	return "PhysicalKey" + goName(strings.TrimPrefix(value, "key_"))
}

var optionFields = map[string]string{
	"SessionNewSplitArgsDirection":       "SplitDirection",
	"SessionMoveBlockArgsDirection":      "SplitDirection",
	"SessionResizePaneArgsDirection":     "SplitDirection",
	"SessionNewSplitArgsSide":            "SplitSide",
	"SessionMoveBlockArgsSide":           "SplitSide",
	"SessionFocusDirectionArgsDirection": "FocusDirection",
	"SessionAttachAllArgsEventScope":     "EventScope",
	"SessionBootstrapArgsEventScope":     "EventScope",
	"SessionOwnBlockArgsMode":            "OwnershipMode",
	"SessionSetLayerStateArgsState":      "LayerState",
	"TargetResolveArgsKinds":             "TargetKind",
	"TargetCompleteArgsKinds":            "TargetKind",
	"ClientListArgsKinds":                "ClientKind",
	"ClientActionArgsOrigin":             "ActionOrigin",
	"ClientPerformArgsOrigin":            "ActionOrigin",
	"ClientKeymapArgsServerActions":      "KeymapServerActions",
	"ClientKeymapArgsActionItemKind":     "KeymapActionKind",
	"BlockEventArgsEventType":            "BlockEventType",
	"ClientKeyArgsKeyAction":             "KeyAction",
	"ClientKeyArgsKeyMods":               "KeyModifier",
	"ClientKeyArgsKeyConsumedMods":       "KeyModifier",
	"ClientReplyArgsErrorCode":           "ErrorCode",
	"TerminalFormatArgsFormat":           "TerminalFormat",
	"TerminalSetThemeArgsScheme":         "TerminalColorScheme",
}

var optionLinks = map[string]string{
	"SplitDirection":      "[SplitDirectionHorizontal] or [SplitDirectionVertical]",
	"SplitSide":           "[SplitSideBefore] or [SplitSideAfter]",
	"FocusDirection":      "[FocusDirectionLeft], [FocusDirectionRight], [FocusDirectionUp], or [FocusDirectionDown]",
	"EventScope":          "[EventScopeSession] or [EventScopeAll]",
	"OwnershipMode":       "[OwnershipModeTake] or [OwnershipModeRequest]",
	"LayerState":          "[LayerStateNormal] or [LayerStateMinimized]",
	"TargetKind":          "[TargetKindSession], [TargetKindWindow], [TargetKindBlock], or [TargetKindClient]",
	"ClientKind":          "[ClientKindApp], [ClientKindCLI], [ClientKindAgent], or [ClientKindOther]",
	"KeyAction":           "[KeyActionPress], [KeyActionRelease], or [KeyActionRepeat]",
	"KeymapServerActions": "[KeymapServerActionsAll], [KeymapServerActionsConfigured], or [KeymapServerActionsNone]",
	"TerminalFormat":      "[TerminalFormatText], [TerminalFormatHTML], or [TerminalFormatVT]",
	"TerminalColorScheme": "[TerminalColorSchemeLight] or [TerminalColorSchemeDark]",
}

func exampleString(fieldPath string, raw json.RawMessage) string {
	var value string
	decodeExample(raw, &value)
	if value == "" {
		return `""`
	}
	switch fieldPath {
	case "ClientKeyArgsKeyKey":
		return "rex." + physicalKeyName(value)
	case "DataConnectArgsDataRefID", "SessionBootstrapArgsDataTicketItemDataRefID":
		if value == "terminal" {
			return "rex.TerminalDataRefID"
		}
	case "DataConnectArgsSubprotocol", "SessionBootstrapArgsDataTicketItemSubprotocol":
		switch value {
		case "rex.data.terminal.v1":
			return "rex.TerminalDataProtocol"
		case "rex.data.bytes.v1":
			return "rex.BytesDataProtocol"
		}
	case "SessionNewBlockArgsFlavor":
		if value == "com.superlogical.terminal.shell" {
			return "rex.TerminalShellFlavor"
		}
	}
	if prefix := optionFields[fieldPath]; prefix != "" {
		// Compound modifier strings are expressions supplied by the caller.
		if prefix != "KeyModifier" || !strings.Contains(value, "+") {
			return "rex." + prefix + goName(value)
		}
	}
	return strconv.Quote(value)
}
