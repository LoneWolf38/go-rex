// Code generated from API.md by internal/genmethods. DO NOT EDIT.

package gorex_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	rex "github.com/LoneWolf38/go-rex"
)

func ExampleConn_BlockClose() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.BlockClose(ctx, rex.BlockCloseArgs{
		SessionID: sessionID,
		BlockID:   new("block:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.BlockID)
}

func ExampleConn_BlockEvent() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.BlockEvent(ctx, rex.BlockEventArgs{
		SessionID: sessionID,
		BlockID:   "block:<uuid>",
		Event: rex.BlockEventArgsEvent{
			Type:    rex.BlockEventTypePaste,
			Payload: json.RawMessage(`{"text":"echo hello"}`),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_BlockCreatorList() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.BlockCreatorList(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Creators))
}

func ExampleConn_ClientAction() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.ClientAction(ctx, rex.ClientActionArgs{
		Action:    "com.superlogical.terminal.reset",
		Origin:    new(rex.ActionOriginKey),
		SessionID: &sessionID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.ClientActions))
}

func ExampleConn_ClientInspect() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ClientInspect(ctx, rex.ClientInspectArgs{
		ClientID: "client:<uuid>",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Client.ClientID)
}

func ExampleConn_ClientKey() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.ClientKey(ctx, rex.ClientKeyArgs{
		SessionID: sessionID,
		Key: rex.ClientKeyArgsKey{
			Key:                rex.PhysicalKeyG,
			Mods:               rex.KeyModifierCtrl,
			ConsumedMods:       "",
			Text:               "",
			UnshiftedCodepoint: 103,
			Composing:          false,
			Action:             rex.KeyActionPress,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Handled)
}

func ExampleConn_ClientKeymap() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ClientKeymap(ctx, rex.ClientKeymapArgs{
		Actions: []rex.ClientKeymapArgsActionItem{rex.ClientKeymapArgsActionItem{
			Name:  "pane.split",
			Kind:  new(rex.KeymapActionKindClient),
			Title: new("Split Pane"),
		}, rex.ClientKeymapArgsActionItem{
			Name:  "pane.close",
			Kind:  new(rex.KeymapActionKindClient),
			Title: new("Close Pane"),
		}},
		Defaults: []rex.ClientKeymapArgsDefaultItem{rex.ClientKeymapArgsDefaultItem{
			Name: "default",
			Bindings: []rex.ClientKeymapArgsDefaultItemBindingItem{rex.ClientKeymapArgsDefaultItemBindingItem{
				Keys:   []string{"cmd+d"},
				Action: "pane.split",
				Args:   json.RawMessage(`{"direction":"right"}`),
			}},
		}},
		Overrides: []rex.ClientKeymapArgsDefaultItem{rex.ClientKeymapArgsDefaultItem{
			Name: "settings",
			Bindings: []rex.ClientKeymapArgsDefaultItemBindingItem{rex.ClientKeymapArgsDefaultItemBindingItem{
				Keys:   []string{"cmd+e"},
				Action: "pane.split",
			}},
			Removals: []rex.ClientKeymapArgsDefaultItemRemovalItem{rex.ClientKeymapArgsDefaultItemRemovalItem{
				Keys:   []string{"cmd+d"},
				Action: new("pane.split"),
			}},
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Bindings))
}

func ExampleConn_ClientList() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ClientList(ctx, rex.ClientListArgs{
		Kinds: []string{rex.ClientKindApp},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Clients))
}

func ExampleConn_ClientPerform() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ClientPerform(ctx, rex.ClientPerformArgs{
		ClientID: "client:<uuid>",
		Action:   "pane.split",
		Args:     json.RawMessage(`{"direction":"right"}`),
		Origin:   new(rex.ActionOriginCLI),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.PerformedBy)
}

func ExampleConn_ClientReply() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ClientReply(ctx, rex.ClientReplyArgs{
		CallID: "1",
		Result: json.RawMessage(`{"revision":7}`),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_ClientSetLabel() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ClientSetLabel(ctx, rex.ClientSetLabelArgs{
		Label: "studio",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_ClientSetScript() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ClientSetScript(ctx, rex.ClientSetScriptArgs{
		Scripts: []rex.ClientSetScriptArgsScriptItem{rex.ClientSetScriptArgsScriptItem{
			Name:   new("init.lua"),
			Source: "rex.bind(\"ctrl+g\", function(ctx, ev)\n  rex.session.set_label{ label = \"work\" }\n  return true\nend)\nrex.bind(\"ctrl+hoem\", \"pane.zoom\")",
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_ClientUndoClose() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ClientUndoClose(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_DataConnect() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.DataConnect(ctx, rex.DataConnectArgs{
		SessionID:   sessionID,
		BlockID:     "block:<uuid>",
		DataRefID:   rex.TerminalDataRefID,
		Subprotocol: new(rex.TerminalDataProtocol),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.ExpiresInMs)
}

func ExampleConn_FocusHistoryReverse() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.FocusHistoryReverse(ctx, rex.FocusHistoryReverseArgs{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Reversed)
}

func ExampleConn_HelpAll() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.HelpAll(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Methods))
}

func ExampleConn_HostsList() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.HostsList(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Hosts))
}

func ExampleConn_HostsPut() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.HostsPut(ctx, rex.HostsPutArgs{
		Host: rex.HostsPutArgsHost{
			ID:        new("host:0199abcd-1234-7abc-8def-0123456789ab"),
			Label:     "studio",
			Endpoints: []string{"studio.tail1234.ts.net"},
			AddedFrom: new("laptop"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Hash)
}

func ExampleConn_HostsRemove() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.HostsRemove(ctx, rex.HostsRemoveArgs{
		ID: "host:0199abcd-1234-7abc-8def-0123456789ab",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Removed)
}

func ExampleConn_ServerAppleGrantFileAccess() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerAppleGrantFileAccess(ctx, rex.ServerAppleGrantFileAccessArgs{
		Files: []rex.ServerAppleGrantFileAccessArgsFileItem{rex.ServerAppleGrantFileAccessArgsFileItem{
			Path:  "/Users/alice/project/README.md",
			Token: new("<sandbox extension token>"),
		}, rex.ServerAppleGrantFileAccessArgsFileItem{
			Path:  "/var/folders/xy/T/TemporaryItems/Screenshot.png",
			Token: new("<sandbox extension token>"),
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Files))
}

func ExampleConn_ServerApplePrivacyStatus() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerApplePrivacyStatus(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Services))
}

func ExampleConn_ServerConfigReload() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerConfigReload(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Generation)
}

func ExampleConn_ServerPairingClose() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerPairingClose(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Pairing.State)
}

func ExampleConn_ServerPairingConfirm() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerPairingConfirm(ctx, rex.ServerPairingConfirmArgs{
		DeviceID: "nodekey:2de6d32549084995e0bd5c6a8c0f5b6f6c2f5a8e0d4b7a1c9e3f2a6b8d0c4e71",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Pairing.State)
}

func ExampleConn_ServerPairingOpen() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerPairingOpen(ctx, rex.ServerPairingOpenArgs{
		Name: new("studio"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Pairing.State)
}

func ExampleConn_ServerPairingReject() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerPairingReject(ctx, rex.ServerPairingRejectArgs{
		DeviceID: "nodekey:2de6d32549084995e0bd5c6a8c0f5b6f6c2f5a8e0d4b7a1c9e3f2a6b8d0c4e71",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Pairing.State)
}

func ExampleConn_ServerPairingRemove() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerPairingRemove(ctx, rex.ServerPairingRemoveArgs{
		DeviceID: "nodekey:2de6d32549084995e0bd5c6a8c0f5b6f6c2f5a8e0d4b7a1c9e3f2a6b8d0c4e71",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Pairing.State)
}

func ExampleConn_ServerPluginRestart() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerPluginRestart(ctx, rex.ServerPluginRestartArgs{
		Name: "notes",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_ServerStatus() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerStatus(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.PID)
}

func ExampleConn_ServerStop() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerStop(ctx, rex.ServerStopArgs{
		IfIdle: new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_ServerTailscaleDisable() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerTailscaleDisable(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Tailscale.State)
}

func ExampleConn_ServerTailscaleEnable() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerTailscaleEnable(ctx, rex.ServerTailscaleEnableArgs{
		Hostname:            new("studio"),
		AllowTailnetMembers: false,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Tailscale.State)
}

func ExampleConn_ServerTailscaleLogin() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerTailscaleLogin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Tailscale.State)
}

func ExampleConn_ServerTailscaleLogout() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerTailscaleLogout(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Tailscale.State)
}

func ExampleConn_ServerTailscaleRename() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerTailscaleRename(ctx, rex.ServerTailscaleRenameArgs{
		Hostname: "studio",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Tailscale.State)
}

func ExampleConn_ServerVersion() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerVersion(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.RexVersion)
}

func ExampleConn_ServerWhoami() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.ServerWhoami(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Principal.Kind)
}

func ExampleConn_SessionAttach() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.SessionAttach(ctx, rex.SessionAttachArgs{
		SessionID: "session:<uuid>",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.ClientID)
}

func ExampleConn_SessionAttachAll() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.SessionAttachAll(ctx, rex.SessionAttachAllArgs{
		EventScope: rex.EventScopeSession,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Sessions))
}

func ExampleConn_SessionBootstrap() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.SessionBootstrap(ctx, rex.SessionBootstrapArgs{
		EventScope:         rex.EventScopeSession,
		PreferredSessionID: new("session:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.ClientID)
}

func ExampleConn_SessionCloseLayer() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionCloseLayer(ctx, rex.SessionCloseLayerArgs{
		SessionID: sessionID,
		LayerID:   new("layer:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionCloseWindow() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionCloseWindow(ctx, rex.SessionCloseWindowArgs{
		SessionID: sessionID,
		WindowID:  new("window:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionCreate() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.SessionCreate(ctx, rex.SessionCreateArgs{
		Label: new("work"),
		InitialWindows: []rex.SessionCreateArgsInitialWindowItem{rex.SessionCreateArgsInitialWindowItem{
			WindowLabel: new("editor"),
			Layout: rex.Object{
				rex.LayoutBlockKey: json.RawMessage(`{"flavor":"com.superlogical.terminal.shell"}`),
			},
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.SessionID)
}

func ExampleConn_SessionDescribeBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionDescribeBlock(ctx, rex.SessionDescribeBlockArgs{
		SessionID: sessionID,
		BlockID:   new("block:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Block.Label)
}

func ExampleConn_SessionDestroy() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionDestroy(ctx, rex.SessionDestroyArgs{
		SessionID: sessionID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_SessionDetach() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionDetach(ctx, rex.SessionDetachArgs{
		SessionID: sessionID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_SessionDetachBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionDetachBlock(ctx, rex.SessionDetachBlockArgs{
		SessionID: sessionID,
		BlockID:   new("block:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionDisownBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionDisownBlock(ctx, rex.SessionDisownBlockArgs{
		SessionID: sessionID,
		BlockIds:  []*string{new("block:<uuid>")},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Blocks))
}

func ExampleConn_SessionFloatBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionFloatBlock(ctx, rex.SessionFloatBlockArgs{
		SessionID: sessionID,
		BlockID:   new("block:<uuid>"),
		Bounds:    json.RawMessage(`[0.1,0.1,0.6,0.5]`),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionFocusBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionFocusBlock(ctx, rex.SessionFocusBlockArgs{
		SessionID: sessionID,
		BlockID:   new("block:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionFocusDirection() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionFocusDirection(ctx, rex.SessionFocusDirectionArgs{
		SessionID: sessionID,
		Direction: rex.FocusDirectionRight,
		Wrap:      new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionFocusNextPane() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionFocusNextPane(ctx, rex.SessionFocusNextPaneArgs{
		SessionID: sessionID,
		Wrap:      new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionFocusNextWindow() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionFocusNextWindow(ctx, rex.SessionFocusNextWindowArgs{
		SessionID: sessionID,
		Wrap:      new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionFocusPreviousPane() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionFocusPreviousPane(ctx, rex.SessionFocusPreviousPaneArgs{
		SessionID: sessionID,
		Wrap:      new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionFocusPreviousWindow() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionFocusPreviousWindow(ctx, rex.SessionFocusPreviousWindowArgs{
		SessionID: sessionID,
		Wrap:      new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionFocusWindow() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionFocusWindow(ctx, rex.SessionFocusWindowArgs{
		SessionID: sessionID,
		WindowID:  new("window:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionHelp() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionHelp(ctx, rex.SessionHelpArgs{
		SessionID: sessionID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Methods))
}

func ExampleConn_SessionList() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.SessionList(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Sessions))
}

func ExampleConn_SessionListBlocks() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionListBlocks(ctx, rex.SessionListBlocksArgs{
		SessionID: sessionID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Blocks))
}

func ExampleConn_SessionListClients() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionListClients(ctx, rex.SessionListClientsArgs{
		SessionID: sessionID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Clients))
}

func ExampleConn_SessionLowerLayer() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionLowerLayer(ctx, rex.SessionLowerLayerArgs{
		SessionID: sessionID,
		LayerID:   new("layer:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionMove() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:01234567-89ab-cdef-0123-456789abcde1"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionMove(ctx, rex.SessionMoveArgs{
		SessionID:       sessionID,
		BeforeSessionID: new("session:01234567-89ab-cdef-0123-456789abcde2"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_SessionMoveBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionMoveBlock(ctx, rex.SessionMoveBlockArgs{
		SessionID:     sessionID,
		BlockID:       new("block:01234567-89ab-cdef-0123-456789abcde1"),
		AnchorBlockID: new("block:01234567-89ab-cdef-0123-456789abcde2"),
		Direction:     new(rex.SplitDirectionVertical),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionMoveWindow() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionMoveWindow(ctx, rex.SessionMoveWindowArgs{
		SessionID:      sessionID,
		WindowID:       new("window:01234567-89ab-cdef-0123-456789abcde1"),
		BeforeWindowID: new("window:01234567-89ab-cdef-0123-456789abcde2"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionNewBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionNewBlock(ctx, rex.SessionNewBlockArgs{
		SessionID: sessionID,
		Flavor:    rex.TerminalShellFlavor,
		Label:     new("logs"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionNewLayer() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionNewLayer(ctx, rex.SessionNewLayerArgs{
		SessionID: sessionID,
		Bounds:    json.RawMessage(`[0.1,0.1,0.8,0.6]`),
		Layout: rex.Object{
			rex.LayoutBlockKey: json.RawMessage(`{"flavor":"com.superlogical.terminal.shell","label":"shell"}`),
		},
		Focus: new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.BlockIds))
}

func ExampleConn_SessionNewSplit() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionNewSplit(ctx, rex.SessionNewSplitArgs{
		SessionID: sessionID,
		AnchorID:  new("block:01234567-89ab-cdef-0123-456789abcde1"),
		Direction: rex.SplitDirectionHorizontal,
		Side:      rex.SplitSideAfter,
		Layout: rex.Object{
			rex.LayoutBlockKey: json.RawMessage(`{"flavor":"com.superlogical.terminal.shell","label":"logs"}`),
		},
		Focus: new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.BlockIds))
}

func ExampleConn_SessionNewWindow() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionNewWindow(ctx, rex.SessionNewWindowArgs{
		SessionID:   sessionID,
		WindowLabel: new("server"),
		Layout: rex.Object{
			rex.LayoutSplitKey: json.RawMessage(`{"direction":"horizontal","before":{"block":{"flavor":"com.superlogical.terminal.shell","label":"shell"}},"after":{"block":{"flavor":"com.superlogical.terminal.shell","label":"logs"}}}`),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.BlockIds))
}

func ExampleConn_SessionOwnBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionOwnBlock(ctx, rex.SessionOwnBlockArgs{
		SessionID: sessionID,
		BlockIds:  []*string{new("block:<uuid>")},
		Mode:      new(rex.OwnershipModeRequest),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Blocks))
}

func ExampleConn_SessionRaiseLayer() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionRaiseLayer(ctx, rex.SessionRaiseLayerArgs{
		SessionID: sessionID,
		LayerID:   new("layer:<uuid>"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionResizeLayer() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionResizeLayer(ctx, rex.SessionResizeLayerArgs{
		SessionID: sessionID,
		LayerID:   new("layer:<uuid>"),
		Bounds:    json.RawMessage(`[0.2,0.15,0.5,0.6]`),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionResizePane() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionResizePane(ctx, rex.SessionResizePaneArgs{
		SessionID:     sessionID,
		Direction:     rex.SplitDirectionHorizontal,
		BeforeBlockID: new("block:01234567-89ab-cdef-0123-456789abcde1"),
		AfterBlockID:  new("block:01234567-89ab-cdef-0123-456789abcde2"),
		Ratio:         0.65,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionSetBlockLabel() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionSetBlockLabel(ctx, rex.SessionSetBlockLabelArgs{
		SessionID: sessionID,
		BlockID:   new("block:<uuid>"),
		Label:     new("shell"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionSetLabel() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionSetLabel(ctx, rex.SessionSetLabelArgs{
		SessionID: sessionID,
		Label:     new("work"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionSetLayerState() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionSetLayerState(ctx, rex.SessionSetLayerStateArgs{
		SessionID: sessionID,
		LayerID:   new("layer:<uuid>"),
		State:     rex.LayerStateMinimized,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionSetWindowLabel() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionSetWindowLabel(ctx, rex.SessionSetWindowLabelArgs{
		SessionID: sessionID,
		WindowID:  new("window:<uuid>"),
		Label:     new("editor"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionSwapBlocks() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionSwapBlocks(ctx, rex.SessionSwapBlocksArgs{
		SessionID:    sessionID,
		BlockID:      new("block:01234567-89ab-cdef-0123-456789abcde1"),
		OtherBlockID: new("block:01234567-89ab-cdef-0123-456789abcde2"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionTransferWindow() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:01234567-89ab-cdef-0123-456789abcde1"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionTransferWindow(ctx, rex.SessionTransferWindowArgs{
		SessionID:   sessionID,
		WindowID:    "window:01234567-89ab-cdef-0123-456789abcde3",
		ToSessionID: "session:01234567-89ab-cdef-0123-456789abcde2",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionView() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionView(ctx, rex.SessionViewArgs{
		SessionID: sessionID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Revision)
}

func ExampleConn_SessionZoomBlock() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use the ID of a session on your server.
	sessionID := "session:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.SessionZoomBlock(ctx, rex.SessionZoomBlockArgs{
		SessionID: sessionID,
		BlockID:   new("block:<uuid>"),
		Zoom:      new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Zoomed)
}

func ExampleConn_TargetComplete() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.TargetComplete(ctx, rex.TargetCompleteArgs{
		Kinds:  []string{rex.TargetKindBlock, rex.TargetKindWindow},
		Prefix: "s",
		Context: &rex.TargetCompleteArgsContext{
			BlockID: new("block:<uuid>"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Completions))
}

func ExampleConn_TargetResolve() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	reply, err := client.TargetResolve(ctx, rex.TargetResolveArgs{
		Kinds:   []string{rex.TargetKindBlock},
		Queries: []string{"shell", "build"},
		Scope: &rex.TargetCompleteArgsScope{
			Session: new("work"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Results))
}

func ExampleConn_AudioStatus() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.AudioStatus(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Flavor)
}

func ExampleConn_FSDownloadBegin() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.FSDownloadBegin(ctx, sessionID, blockID, rex.FSDownloadBeginArgs{
		Ref:   "download:01234567-89ab-4def-8123-456789abcdef",
		Paths: []string{"README.md"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.ExpiresInMs)
}

func ExampleConn_FSDrag() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.FSDrag(ctx, sessionID, blockID, rex.FSDragArgs{
		At: &rex.FSDragArgsAt{
			X: 0,
			Y: 0,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_FSDrop() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.FSDrop(ctx, sessionID, blockID, rex.FSDropArgs{
		At: &rex.FSDragArgsAt{
			X: 0,
			Y: 0,
		},
		Items: []rex.FSDropArgsItemItem{rex.FSDropArgsItemItem{
			Kind: "data",
			Name: new("hello.txt"),
			Data: new("aGVsbG8K"),
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_FSUploadBegin() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.FSUploadBegin(ctx, sessionID, blockID, rex.FSUploadBeginArgs{
		Ref:     "upload:01234567-89ab-4def-8123-456789abcdef",
		Roots:   1,
		Entries: 1,
		Size:    5,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.ExpiresInMs)
}

func ExampleConn_OnboardingSetStep() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.OnboardingSetStep(ctx, sessionID, blockID, rex.OnboardingSetStepArgs{
		Step: "",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Generation)
}

func ExampleConn_OnboardingState() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.OnboardingState(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Generation)
}

func ExampleConn_TerminalBlobRead() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalBlobRead(ctx, sessionID, blockID, rex.TerminalBlobReadArgs{
		MaxBytes: new(int64(4096)),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.ID)
}

func ExampleConn_TerminalClear() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalClear(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_TerminalClipboardRead() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalClipboardRead(ctx, sessionID, blockID, rex.TerminalClipboardReadArgs{
		MaxBytes: new(int64(4096)),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.ID)
}

func ExampleConn_TerminalDownloadBegin() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalDownloadBegin(ctx, sessionID, blockID, rex.TerminalDownloadBeginArgs{
		Ref:  "download:01234567-89ab-4def-8123-456789abcdef",
		Path: "README.md",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Path)
}

func ExampleConn_TerminalDrop() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalDrop(ctx, sessionID, blockID, rex.TerminalDropArgs{
		Items: []rex.FSDropArgsItemItem{rex.FSDropArgsItemItem{
			Kind: "data",
			Name: new("hello.txt"),
			Data: new("aGVsbG8K"),
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_TerminalFormat() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalFormat(ctx, sessionID, blockID, rex.TerminalFormatArgs{
		Format: new(rex.TerminalFormatText),
		Trim:   new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Content)
}

func ExampleConn_TerminalInput() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalInput(ctx, sessionID, blockID, rex.TerminalInputArgs{
		Parts: []rex.TerminalInputArgsPartItem{rex.TerminalInputArgsPartItem{
			Paste: new("ls"),
		}, rex.TerminalInputArgsPartItem{
			Key: new("enter"),
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.BytesWritten)
}

func ExampleConn_TerminalInputMode() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalInputMode(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Echo)
}

func ExampleConn_TerminalListDir() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalListDir(ctx, sessionID, blockID, rex.TerminalListDirArgs{
		Path:  new("."),
		Files: new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Path)
}

func ExampleConn_TerminalModes() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalModes(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Screen)
}

func ExampleConn_TerminalPorts() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalPorts(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Status)
}

func ExampleConn_TerminalProcess() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalProcess(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_TerminalProgramResumeRecords() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalProgramResumeRecords(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Records))
}

func ExampleConn_TerminalProgramStatus() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalProgramStatus(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(reply.Result.Records))
}

func ExampleConn_TerminalPWD() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalPWD(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_TerminalReset() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalReset(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_TerminalResize() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalResize(ctx, sessionID, blockID, rex.TerminalResizeArgs{
		Columns: 100,
		Rows:    35,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_TerminalSetTheme() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalSetTheme(ctx, sessionID, blockID, rex.TerminalSetThemeArgs{
		Foreground: new("#eeeeee"),
		Background: new("#161616"),
		Scheme:     new(rex.TerminalColorSchemeDark),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Seq)
}

func ExampleConn_TerminalSize() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalSize(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Columns)
}

func ExampleConn_TerminalTitle() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalTitle(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Title)
}

func ExampleConn_TerminalUploadBegin() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalUploadBegin(ctx, sessionID, blockID, rex.TerminalUploadBeginArgs{
		Ref:  "upload:01234567-89ab-4def-8123-456789abcdef",
		Name: "hello.txt",
		Size: 5,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.ExpiresInMs)
}

func ExampleConn_TerminalWrite() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TerminalWrite(ctx, sessionID, blockID, rex.TerminalWriteArgs{
		Data: "ls\n",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.BytesWritten)
}

func ExampleConn_TunnelInfo() {
	ctx := context.Background()
	client, err := rex.New(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use IDs from your Rex session and block.
	sessionID := "session:<uuid>"
	blockID := "block:<uuid>"
	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		log.Fatal(err)
	}

	reply, err := client.TunnelInfo(ctx, sessionID, blockID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Result.Flavor)
}
