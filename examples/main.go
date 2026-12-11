package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	rex "github.com/LoneWolf38/go-rex"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	client, err := rex.New(ctx, rex.WithClientInfo(rex.ClientInfo{
		Kind: rex.ClientKindCLI,
		Name: "go-rex example",
	}))
	if err != nil {
		return fmt.Errorf("connect to Rex using REX_SERVER: %w", err)
	}
	defer client.Close()

	sessionLabel := "go-rex-example"
	windowLabel := "ls demo"
	shell := rex.Object{
		rex.LayoutBlockKey: json.RawMessage(fmt.Sprintf("{%q:%q}", rex.LayoutFlavorKey, rex.TerminalShellFlavor)),
	}
	created, err := client.SessionCreate(ctx, rex.SessionCreateArgs{
		Label: &sessionLabel,
		InitialWindows: []rex.SessionCreateArgsInitialWindowItem{
			{WindowLabel: &windowLabel, Layout: shell},
		},
	})
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	sessionID := created.Result.SessionID
	fmt.Printf("Created Rex session %s (%s)\n", sessionLabel, sessionID)
	windows := created.Result.InitialWindows
	if len(windows) != 1 || len(windows[0].BlockIds) != 1 || windows[0].BlockIds[0] == "" {
		return fmt.Errorf("expected one initial window with one terminal pane")
	}
	window := windows[0]
	firstPane := window.BlockIds[0]

	if _, err := client.SessionAttach(ctx, rex.SessionAttachArgs{SessionID: sessionID}); err != nil {
		return fmt.Errorf("attach to session: %w", err)
	}
	split, err := client.SessionNewSplit(ctx, rex.SessionNewSplitArgs{
		SessionID: sessionID,
		AnchorID:  &firstPane,
		Direction: rex.SplitDirectionHorizontal,
		Side:      rex.SplitSideAfter,
		Layout:    shell,
	})
	if err != nil {
		return fmt.Errorf("create right-hand pane: %w", err)
	}
	if len(split.Result.BlockIds) != 1 || split.Result.BlockIds[0] == nil || *split.Result.BlockIds[0] == "" {
		return fmt.Errorf("expected one new split pane")
	}

	focus := true
	floating, err := client.SessionNewLayer(ctx, rex.SessionNewLayerArgs{
		SessionID: sessionID,
		WindowID:  &window.WindowID,
		Bounds:    [4]float64{0.2, 0.15, 0.6, 0.55},
		Layout:    shell,
		Focus:     &focus,
	})
	if err != nil {
		return fmt.Errorf("create floating pane: %w", err)
	}
	if len(floating.Result.BlockIds) != 1 || floating.Result.BlockIds[0] == nil || *floating.Result.BlockIds[0] == "" {
		return fmt.Errorf("expected one new floating pane")
	}

	for _, blockID := range []string{firstPane, *split.Result.BlockIds[0], *floating.Result.BlockIds[0]} {
		if _, err := client.TerminalWrite(ctx, sessionID, blockID, rex.TerminalWriteArgs{Data: "ls\n"}); err != nil {
			return fmt.Errorf("run ls in %s: %w", blockID, err)
		}
	}
	fmt.Printf("Open the %q tab in that session to see ls output in all three panes.\n", windowLabel)
	return nil
}
