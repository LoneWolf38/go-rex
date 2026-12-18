// Code generated from API.md by internal/genmethods. DO NOT EDIT.

package gorex

import (
	"context"
	"encoding/json"
)

// Physical key codes for [ClientKeyArgsKey.Key].
const (
	PhysicalKeyUnidentified         = "unidentified"
	PhysicalKeyBackquote            = "backquote"
	PhysicalKeyBackslash            = "backslash"
	PhysicalKeyBracketLeft          = "bracket_left"
	PhysicalKeyBracketRight         = "bracket_right"
	PhysicalKeyComma                = "comma"
	PhysicalKeyDigit0               = "digit_0"
	PhysicalKeyDigit1               = "digit_1"
	PhysicalKeyDigit2               = "digit_2"
	PhysicalKeyDigit3               = "digit_3"
	PhysicalKeyDigit4               = "digit_4"
	PhysicalKeyDigit5               = "digit_5"
	PhysicalKeyDigit6               = "digit_6"
	PhysicalKeyDigit7               = "digit_7"
	PhysicalKeyDigit8               = "digit_8"
	PhysicalKeyDigit9               = "digit_9"
	PhysicalKeyEqual                = "equal"
	PhysicalKeyIntlBackslash        = "intl_backslash"
	PhysicalKeyIntlRo               = "intl_ro"
	PhysicalKeyIntlYen              = "intl_yen"
	PhysicalKeyA                    = "key_a"
	PhysicalKeyB                    = "key_b"
	PhysicalKeyC                    = "key_c"
	PhysicalKeyD                    = "key_d"
	PhysicalKeyE                    = "key_e"
	PhysicalKeyF                    = "key_f"
	PhysicalKeyG                    = "key_g"
	PhysicalKeyH                    = "key_h"
	PhysicalKeyI                    = "key_i"
	PhysicalKeyJ                    = "key_j"
	PhysicalKeyK                    = "key_k"
	PhysicalKeyL                    = "key_l"
	PhysicalKeyM                    = "key_m"
	PhysicalKeyN                    = "key_n"
	PhysicalKeyO                    = "key_o"
	PhysicalKeyP                    = "key_p"
	PhysicalKeyQ                    = "key_q"
	PhysicalKeyR                    = "key_r"
	PhysicalKeyS                    = "key_s"
	PhysicalKeyT                    = "key_t"
	PhysicalKeyU                    = "key_u"
	PhysicalKeyV                    = "key_v"
	PhysicalKeyW                    = "key_w"
	PhysicalKeyX                    = "key_x"
	PhysicalKeyY                    = "key_y"
	PhysicalKeyZ                    = "key_z"
	PhysicalKeyMinus                = "minus"
	PhysicalKeyPeriod               = "period"
	PhysicalKeyQuote                = "quote"
	PhysicalKeySemicolon            = "semicolon"
	PhysicalKeySlash                = "slash"
	PhysicalKeyAltLeft              = "alt_left"
	PhysicalKeyAltRight             = "alt_right"
	PhysicalKeyBackspace            = "backspace"
	PhysicalKeyCapsLock             = "caps_lock"
	PhysicalKeyContextMenu          = "context_menu"
	PhysicalKeyControlLeft          = "control_left"
	PhysicalKeyControlRight         = "control_right"
	PhysicalKeyEnter                = "enter"
	PhysicalKeyMetaLeft             = "meta_left"
	PhysicalKeyMetaRight            = "meta_right"
	PhysicalKeyShiftLeft            = "shift_left"
	PhysicalKeyShiftRight           = "shift_right"
	PhysicalKeySpace                = "space"
	PhysicalKeyTab                  = "tab"
	PhysicalKeyConvert              = "convert"
	PhysicalKeyKanaMode             = "kana_mode"
	PhysicalKeyNonConvert           = "non_convert"
	PhysicalKeyDelete               = "delete"
	PhysicalKeyEnd                  = "end"
	PhysicalKeyHelp                 = "help"
	PhysicalKeyHome                 = "home"
	PhysicalKeyInsert               = "insert"
	PhysicalKeyPageDown             = "page_down"
	PhysicalKeyPageUp               = "page_up"
	PhysicalKeyArrowDown            = "arrow_down"
	PhysicalKeyArrowLeft            = "arrow_left"
	PhysicalKeyArrowRight           = "arrow_right"
	PhysicalKeyArrowUp              = "arrow_up"
	PhysicalKeyNumLock              = "num_lock"
	PhysicalKeyNumpad0              = "numpad_0"
	PhysicalKeyNumpad1              = "numpad_1"
	PhysicalKeyNumpad2              = "numpad_2"
	PhysicalKeyNumpad3              = "numpad_3"
	PhysicalKeyNumpad4              = "numpad_4"
	PhysicalKeyNumpad5              = "numpad_5"
	PhysicalKeyNumpad6              = "numpad_6"
	PhysicalKeyNumpad7              = "numpad_7"
	PhysicalKeyNumpad8              = "numpad_8"
	PhysicalKeyNumpad9              = "numpad_9"
	PhysicalKeyNumpadAdd            = "numpad_add"
	PhysicalKeyNumpadBackspace      = "numpad_backspace"
	PhysicalKeyNumpadClear          = "numpad_clear"
	PhysicalKeyNumpadClearEntry     = "numpad_clear_entry"
	PhysicalKeyNumpadComma          = "numpad_comma"
	PhysicalKeyNumpadDecimal        = "numpad_decimal"
	PhysicalKeyNumpadDivide         = "numpad_divide"
	PhysicalKeyNumpadEnter          = "numpad_enter"
	PhysicalKeyNumpadEqual          = "numpad_equal"
	PhysicalKeyNumpadMemoryAdd      = "numpad_memory_add"
	PhysicalKeyNumpadMemoryClear    = "numpad_memory_clear"
	PhysicalKeyNumpadMemoryRecall   = "numpad_memory_recall"
	PhysicalKeyNumpadMemoryStore    = "numpad_memory_store"
	PhysicalKeyNumpadMemorySubtract = "numpad_memory_subtract"
	PhysicalKeyNumpadMultiply       = "numpad_multiply"
	PhysicalKeyNumpadParenLeft      = "numpad_paren_left"
	PhysicalKeyNumpadParenRight     = "numpad_paren_right"
	PhysicalKeyNumpadSubtract       = "numpad_subtract"
	PhysicalKeyNumpadSeparator      = "numpad_separator"
	PhysicalKeyNumpadUp             = "numpad_up"
	PhysicalKeyNumpadDown           = "numpad_down"
	PhysicalKeyNumpadRight          = "numpad_right"
	PhysicalKeyNumpadLeft           = "numpad_left"
	PhysicalKeyNumpadBegin          = "numpad_begin"
	PhysicalKeyNumpadHome           = "numpad_home"
	PhysicalKeyNumpadEnd            = "numpad_end"
	PhysicalKeyNumpadInsert         = "numpad_insert"
	PhysicalKeyNumpadDelete         = "numpad_delete"
	PhysicalKeyNumpadPageUp         = "numpad_page_up"
	PhysicalKeyNumpadPageDown       = "numpad_page_down"
	PhysicalKeyEscape               = "escape"
	PhysicalKeyF1                   = "f1"
	PhysicalKeyF2                   = "f2"
	PhysicalKeyF3                   = "f3"
	PhysicalKeyF4                   = "f4"
	PhysicalKeyF5                   = "f5"
	PhysicalKeyF6                   = "f6"
	PhysicalKeyF7                   = "f7"
	PhysicalKeyF8                   = "f8"
	PhysicalKeyF9                   = "f9"
	PhysicalKeyF10                  = "f10"
	PhysicalKeyF11                  = "f11"
	PhysicalKeyF12                  = "f12"
	PhysicalKeyF13                  = "f13"
	PhysicalKeyF14                  = "f14"
	PhysicalKeyF15                  = "f15"
	PhysicalKeyF16                  = "f16"
	PhysicalKeyF17                  = "f17"
	PhysicalKeyF18                  = "f18"
	PhysicalKeyF19                  = "f19"
	PhysicalKeyF20                  = "f20"
	PhysicalKeyF21                  = "f21"
	PhysicalKeyF22                  = "f22"
	PhysicalKeyF23                  = "f23"
	PhysicalKeyF24                  = "f24"
	PhysicalKeyF25                  = "f25"
	PhysicalKeyFn                   = "fn"
	PhysicalKeyFnLock               = "fn_lock"
	PhysicalKeyPrintScreen          = "print_screen"
	PhysicalKeyScrollLock           = "scroll_lock"
	PhysicalKeyPause                = "pause"
	PhysicalKeyBrowserBack          = "browser_back"
	PhysicalKeyBrowserFavorites     = "browser_favorites"
	PhysicalKeyBrowserForward       = "browser_forward"
	PhysicalKeyBrowserHome          = "browser_home"
	PhysicalKeyBrowserRefresh       = "browser_refresh"
	PhysicalKeyBrowserSearch        = "browser_search"
	PhysicalKeyBrowserStop          = "browser_stop"
	PhysicalKeyEject                = "eject"
	PhysicalKeyLaunchApp1           = "launch_app_1"
	PhysicalKeyLaunchApp2           = "launch_app_2"
	PhysicalKeyLaunchMail           = "launch_mail"
	PhysicalKeyMediaPlayPause       = "media_play_pause"
	PhysicalKeyMediaSelect          = "media_select"
	PhysicalKeyMediaStop            = "media_stop"
	PhysicalKeyMediaTrackNext       = "media_track_next"
	PhysicalKeyMediaTrackPrevious   = "media_track_previous"
	PhysicalKeyPower                = "power"
	PhysicalKeySleep                = "sleep"
	PhysicalKeyAudioVolumeDown      = "audio_volume_down"
	PhysicalKeyAudioVolumeMute      = "audio_volume_mute"
	PhysicalKeyAudioVolumeUp        = "audio_volume_up"
	PhysicalKeyWakeUp               = "wake_up"
	PhysicalKeyCopy                 = "copy"
	PhysicalKeyCut                  = "cut"
	PhysicalKeyPaste                = "paste"
)

// Rex event types carried by [EventPayload].
const (
	EventTypeSessionEvent              = "session_event"
	EventTypeBlockCreatorsChanged      = "block_creators_changed"
	EventTypeClientCallRequested       = "client_call_requested"
	EventTypeClientChanged             = "client_changed"
	EventTypeClientJoined              = "client_joined"
	EventTypeClientLeft                = "client_left"
	EventTypeClientPerformRequested    = "client_perform_requested"
	EventTypeClientPerformed           = "client_performed"
	EventTypeClientPromptEnded         = "client_prompt_ended"
	EventTypeClientPromptRequested     = "client_prompt_requested"
	EventTypeClientScriptEventsDropped = "client_script_events_dropped"
	EventTypeEventDropped              = "event_dropped"
	EventTypeHostsChanged              = "hosts_changed"
	EventTypeKeymapChanged             = "keymap_changed"
	EventTypePluginsChanged            = "plugins_changed"
	EventTypeSessionCreated            = "session_created"
	EventTypeSessionDestroyed          = "session_destroyed"
	EventTypeSessionMoved              = "session_moved"
	EventTypeTailscaleStatusChanged    = "tailscale_status_changed"
	EventTypeActiveWindowChanged       = "active_window_changed"
	EventTypeBlockAvailabilityChanged  = "block_availability_changed"
	EventTypeBlockClosed               = "block_closed"
	EventTypeBlockCreated              = "block_created"
	EventTypeBlockEvent                = "block_event"
	EventTypeBlockOwnerChanged         = "block_owner_changed"
	EventTypeClientConnected           = "client_connected"
	EventTypeClientConnectionChanged   = "client_connection_changed"
	EventTypeClientDisconnected        = "client_disconnected"
	EventTypeCreatorChanged            = "creator_changed"
	EventTypeSessionLabelChanged       = "session_label_changed"
	EventTypeSessionViewChanged        = "session_view_changed"
	EventTypeWindowClosed              = "window_closed"
	EventTypeWindowCreated             = "window_created"
	EventTypeWindowLabelChanged        = "window_label_changed"
)

// BlockClose calls block.close. Close a block and end the program running in it.
//
// See [BlockCloseArgs] for argument fields and defaults.
//
// Returns a [BlockCloseReply] containing the [BlockCloseResult] and the response's event sequence.
func (c *Conn) BlockClose(ctx context.Context, args BlockCloseArgs) (BlockCloseReply, error) {
	var reply BlockCloseReply
	seq, err := c.callInto(ctx, "block.close", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// BlockEvent calls block.event. Send an input event, such as a key press or a paste, to a block.
//
// See [BlockEventArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) BlockEvent(ctx context.Context, args BlockEventArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callInto(ctx, "block.event", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// BlockCreatorList calls block_creator.list. List the creators the server can make blocks with,
// and their flavors.
//
// Returns a [BlockCreatorListReply] containing the [BlockCreatorListResult] and the response's
// event sequence.
func (c *Conn) BlockCreatorList(ctx context.Context) (BlockCreatorListReply, error) {
	var reply BlockCreatorListReply
	seq, err := c.callInto(ctx, "block_creator.list", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientAction calls client.action. Perform an action from the configuration file or a block, as
// this client.
//
// See [ClientActionArgs] for argument fields and defaults.
//
// Returns a [ClientActionReply] containing the [ClientActionResult] and the response's event
// sequence.
func (c *Conn) ClientAction(ctx context.Context, args ClientActionArgs) (ClientActionReply, error) {
	var reply ClientActionReply
	seq, err := c.callInto(ctx, "client.action", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientInspect calls client.inspect. Get one connected client's details, including the actions it
// offers.
//
// See [ClientInspectArgs] for argument fields and defaults.
//
// Returns a [ClientInspectReply] containing the [ClientInspectResult] and the response's event
// sequence.
func (c *Conn) ClientInspect(ctx context.Context, args ClientInspectArgs) (ClientInspectReply, error) {
	var reply ClientInspectReply
	seq, err := c.callInto(ctx, "client.inspect", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientKey calls client.key. Send a key to a block, giving Lua key bindings the first chance at
// it.
//
// See [ClientKeyArgs] for argument fields and defaults.
//
// Returns a [ClientKeyReply] containing the [ClientKeyResult] and the response's event sequence.
func (c *Conn) ClientKey(ctx context.Context, args ClientKeyArgs) (ClientKeyReply, error) {
	var reply ClientKeyReply
	seq, err := c.callInto(ctx, "client.key", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientKeymap calls client.keymap. Get what each key does for this client. The result combines
// the client's own bindings with the configuration file and the client's Lua scripts.
//
// See [ClientKeymapArgs] for argument fields and defaults.
//
// Returns a [ClientKeymapReply] containing the [ClientKeymapResult] and the response's event
// sequence.
func (c *Conn) ClientKeymap(ctx context.Context, args ClientKeymapArgs) (ClientKeymapReply, error) {
	var reply ClientKeymapReply
	seq, err := c.callInto(ctx, "client.keymap", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientList calls client.list. List the clients connected to the server, in the order they
// connected.
//
// See [ClientListArgs] for argument fields and defaults.
//
// Returns a [ClientListReply] containing the [ClientListResult] and the response's event sequence.
func (c *Conn) ClientList(ctx context.Context, args ClientListArgs) (ClientListReply, error) {
	var reply ClientListReply
	seq, err := c.callInto(ctx, "client.list", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientPerform calls client.perform. Ask another client to perform one of its actions and wait
// for its answer.
//
// See [ClientPerformArgs] for argument fields and defaults.
//
// Returns a [ClientPerformReply] containing the [ClientPerformResult] and the response's event
// sequence.
func (c *Conn) ClientPerform(ctx context.Context, args ClientPerformArgs) (ClientPerformReply, error) {
	var reply ClientPerformReply
	seq, err := c.callInto(ctx, "client.perform", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientReply calls client.reply. Answer a client_call_requested, client_perform_requested, or
// client_prompt_requested event.
//
// See [ClientReplyArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) ClientReply(ctx context.Context, args ClientReplyArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callInto(ctx, "client.reply", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientSetLabel calls client.set_label. Set or remove this client's label.
//
// See [ClientSetLabelArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) ClientSetLabel(ctx context.Context, args ClientSetLabelArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callInto(ctx, "client.set_label", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientSetScript calls client.set_script. Load Lua scripts for this client, replacing any it
// loaded before.
//
// See [ClientSetScriptArgs] for argument fields and defaults.
//
// Returns a [ClientSetScriptReply] containing the [ClientSetScriptResult] and the response's event
// sequence.
func (c *Conn) ClientSetScript(ctx context.Context, args ClientSetScriptArgs) (ClientSetScriptReply, error) {
	var reply ClientSetScriptReply
	seq, err := c.callInto(ctx, "client.set_script", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ClientUndoClose calls client.undo_close. Reopen what this client closed most recently, a pane, a
// window, or a session, if it can still be undone.
//
// Returns a [ClientUndoCloseReply] containing the [ClientUndoCloseResult] and the response's event
// sequence.
func (c *Conn) ClientUndoClose(ctx context.Context) (ClientUndoCloseReply, error) {
	var reply ClientUndoCloseReply
	seq, err := c.callInto(ctx, "client.undo_close", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// DataConnect calls data.connect. Get a one-time ticket for opening a data connection to a block.
// A data connection streams a block's content as it changes, such as a terminal's output.
//
// See [DataConnectArgs] for argument fields and defaults.
//
// Returns a [DataConnectReply] containing the [DataConnectResult] and the response's event
// sequence.
func (c *Conn) DataConnect(ctx context.Context, args DataConnectArgs) (DataConnectReply, error) {
	var reply DataConnectReply
	seq, err := c.callInto(ctx, "data.connect", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// FocusHistoryReverse calls focus_history.reverse. Step back through the focus changes the calling
// principal made.
//
// See [FocusHistoryReverseArgs] for argument fields and defaults.
//
// Returns a [FocusHistoryReverseReply] containing the [FocusHistoryReverseResult] and the
// response's event sequence.
func (c *Conn) FocusHistoryReverse(ctx context.Context, args FocusHistoryReverseArgs) (FocusHistoryReverseReply, error) {
	var reply FocusHistoryReverseReply
	seq, err := c.callInto(ctx, "focus_history.reverse", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// HelpAll calls help.all. Describe every method the server provides, including block methods.
//
// Returns a [HelpReply] containing the server's schema document and the response's event sequence.
func (c *Conn) HelpAll(ctx context.Context) (HelpReply, error) {
	var reply HelpReply
	seq, err := c.callInto(ctx, "help.all", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// HostsList calls hosts.list. List the server's hosts: the other Rex servers you connect to by
// label.
//
// Returns a [HostsListReply] containing the [HostsListResult] and the response's event sequence.
func (c *Conn) HostsList(ctx context.Context) (HostsListReply, error) {
	var reply HostsListReply
	seq, err := c.callInto(ctx, "hosts.list", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// HostsPut calls hosts.put. Add a host to the server's host list, or replace the host with the
// same ID.
//
// See [HostsPutArgs] for argument fields and defaults.
//
// Returns a [HostsPutReply] containing the [HostsPutResult] and the response's event sequence.
func (c *Conn) HostsPut(ctx context.Context, args HostsPutArgs) (HostsPutReply, error) {
	var reply HostsPutReply
	seq, err := c.callInto(ctx, "hosts.put", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// HostsRemove calls hosts.remove. Remove a host from the server's host list.
//
// See [HostsRemoveArgs] for argument fields and defaults.
//
// Returns a [HostsRemoveReply] containing the [HostsRemoveResult] and the response's event
// sequence.
func (c *Conn) HostsRemove(ctx context.Context, args HostsRemoveArgs) (HostsRemoveReply, error) {
	var reply HostsRemoveReply
	seq, err := c.callInto(ctx, "hosts.remove", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerAppleGrantFileAccess calls server.apple.grant_file_access. Let the server, and every
// program it runs, read files a Mac app was given.
//
// See [ServerAppleGrantFileAccessArgs] for argument fields and defaults.
//
// Returns a [ServerAppleGrantFileAccessReply] containing the [ServerAppleGrantFileAccessResult]
// and the response's event sequence.
func (c *Conn) ServerAppleGrantFileAccess(ctx context.Context, args ServerAppleGrantFileAccessArgs) (ServerAppleGrantFileAccessReply, error) {
	var reply ServerAppleGrantFileAccessReply
	seq, err := c.callInto(ctx, "server.apple.grant_file_access", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerApplePrivacyStatus calls server.apple.privacy_status. Report the macOS privacy permissions
// the server and its programs have.
//
// Returns a [ServerApplePrivacyStatusReply] containing the [ServerApplePrivacyStatusResult] and
// the response's event sequence.
func (c *Conn) ServerApplePrivacyStatus(ctx context.Context) (ServerApplePrivacyStatusReply, error) {
	var reply ServerApplePrivacyStatusReply
	seq, err := c.callInto(ctx, "server.apple.privacy_status", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerConfigReload calls server.config_reload. Reload the configuration file and tell every
// client to fetch its keymap again.
//
// Returns a [ServerConfigReloadReply] containing the [ServerConfigReloadResult] and the response's
// event sequence.
func (c *Conn) ServerConfigReload(ctx context.Context) (ServerConfigReloadReply, error) {
	var reply ServerConfigReloadReply
	seq, err := c.callInto(ctx, "server.config_reload", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerPairingClose calls server.pairing.close. Stop new devices from asking to pair. Paired
// devices stay paired.
//
// Returns a [ServerPairingCloseReply] containing the [ServerPairingCloseResult] and the response's
// event sequence.
func (c *Conn) ServerPairingClose(ctx context.Context) (ServerPairingCloseReply, error) {
	var reply ServerPairingCloseReply
	seq, err := c.callInto(ctx, "server.pairing.close", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerPairingConfirm calls server.pairing.confirm. Pair the device that asked to pair, once it
// shows the same code.
//
// See [ServerPairingConfirmArgs] for argument fields and defaults.
//
// Returns a [ServerPairingConfirmReply] containing the [ServerPairingConfirmResult] and the
// response's event sequence.
func (c *Conn) ServerPairingConfirm(ctx context.Context, args ServerPairingConfirmArgs) (ServerPairingConfirmReply, error) {
	var reply ServerPairingConfirmReply
	seq, err := c.callInto(ctx, "server.pairing.confirm", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerPairingOpen calls server.pairing.open. Let one new device ask to pair with the server, and
// get the pairing link to show it.
//
// See [ServerPairingOpenArgs] for argument fields and defaults.
//
// Returns a [ServerPairingOpenReply] containing the [ServerPairingOpenResult] and the response's
// event sequence.
func (c *Conn) ServerPairingOpen(ctx context.Context, args ServerPairingOpenArgs) (ServerPairingOpenReply, error) {
	var reply ServerPairingOpenReply
	seq, err := c.callInto(ctx, "server.pairing.open", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerPairingReject calls server.pairing.reject. Turn away the device that asked to pair.
//
// See [ServerPairingRejectArgs] for argument fields and defaults.
//
// Returns a [ServerPairingRejectReply] containing the [ServerPairingRejectResult] and the
// response's event sequence.
func (c *Conn) ServerPairingReject(ctx context.Context, args ServerPairingRejectArgs) (ServerPairingRejectReply, error) {
	var reply ServerPairingRejectReply
	seq, err := c.callInto(ctx, "server.pairing.reject", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerPairingRemove calls server.pairing.remove. Unpair a device, so that it can no longer reach
// the server.
//
// See [ServerPairingRemoveArgs] for argument fields and defaults.
//
// Returns a [ServerPairingRemoveReply] containing the [ServerPairingRemoveResult] and the
// response's event sequence.
func (c *Conn) ServerPairingRemove(ctx context.Context, args ServerPairingRemoveArgs) (ServerPairingRemoveReply, error) {
	var reply ServerPairingRemoveReply
	seq, err := c.callInto(ctx, "server.pairing.remove", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerPluginRestart calls server.plugin_restart. Restart one of the server's block plugins.
//
// See [ServerPluginRestartArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) ServerPluginRestart(ctx context.Context, args ServerPluginRestartArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callInto(ctx, "server.plugin_restart", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerStatus calls server.status. Get the server's identity, session count, configuration, and
// Tailscale and pairing status.
//
// Returns a [ServerStatusReply] containing the [ServerStatusResult] and the response's event
// sequence.
func (c *Conn) ServerStatus(ctx context.Context) (ServerStatusReply, error) {
	var reply ServerStatusReply
	seq, err := c.callInto(ctx, "server.status", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerStop calls server.stop. Shut the server down, or with if_idle, only if nothing is using
// it.
//
// See [ServerStopArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) ServerStop(ctx context.Context, args ServerStopArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callInto(ctx, "server.stop", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerTailscaleDisable calls server.tailscale.disable. Turn off built-in Tailscale, keeping its
// sign-in for the next enable.
//
// Returns a [ServerTailscaleDisableReply] containing the [ServerTailscaleDisableResult] and the
// response's event sequence.
func (c *Conn) ServerTailscaleDisable(ctx context.Context) (ServerTailscaleDisableReply, error) {
	var reply ServerTailscaleDisableReply
	seq, err := c.callInto(ctx, "server.tailscale.disable", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerTailscaleEnable calls server.tailscale.enable. Turn on built-in Tailscale so devices on
// your tailnet can reach the server.
//
// See [ServerTailscaleEnableArgs] for argument fields and defaults.
//
// Returns a [ServerTailscaleEnableReply] containing the [ServerTailscaleEnableResult] and the
// response's event sequence.
func (c *Conn) ServerTailscaleEnable(ctx context.Context, args ServerTailscaleEnableArgs) (ServerTailscaleEnableReply, error) {
	var reply ServerTailscaleEnableReply
	seq, err := c.callInto(ctx, "server.tailscale.enable", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerTailscaleLogin calls server.tailscale.login. Ask Tailscale for a sign-in link for the
// server's Tailscale device.
//
// Returns a [ServerTailscaleLoginReply] containing the [ServerTailscaleLoginResult] and the
// response's event sequence.
func (c *Conn) ServerTailscaleLogin(ctx context.Context) (ServerTailscaleLoginReply, error) {
	var reply ServerTailscaleLoginReply
	seq, err := c.callInto(ctx, "server.tailscale.login", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerTailscaleLogout calls server.tailscale.logout. Sign the server out of Tailscale and turn
// off built-in Tailscale.
//
// Returns a [ServerTailscaleLogoutReply] containing the [ServerTailscaleLogoutResult] and the
// response's event sequence.
func (c *Conn) ServerTailscaleLogout(ctx context.Context) (ServerTailscaleLogoutReply, error) {
	var reply ServerTailscaleLogoutReply
	seq, err := c.callInto(ctx, "server.tailscale.logout", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerTailscaleRename calls server.tailscale.rename. Change the server's Tailscale device name
// without signing in again.
//
// See [ServerTailscaleRenameArgs] for argument fields and defaults.
//
// Returns a [ServerTailscaleRenameReply] containing the [ServerTailscaleRenameResult] and the
// response's event sequence.
func (c *Conn) ServerTailscaleRename(ctx context.Context, args ServerTailscaleRenameArgs) (ServerTailscaleRenameReply, error) {
	var reply ServerTailscaleRenameReply
	seq, err := c.callInto(ctx, "server.tailscale.rename", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerVersion calls server.version. Get the version of Rex that the server is running and how it
// was built.
//
// Returns a [ServerVersionReply] containing the [ServerVersionResult] and the response's event
// sequence.
func (c *Conn) ServerVersion(ctx context.Context) (ServerVersionReply, error) {
	var reply ServerVersionReply
	seq, err := c.callInto(ctx, "server.version", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// ServerWhoami calls server.whoami. Get how the server identified you, and the account the server
// runs as.
//
// Returns a [ServerWhoamiReply] containing the [ServerWhoamiResult] and the response's event
// sequence.
func (c *Conn) ServerWhoami(ctx context.Context) (ServerWhoamiReply, error) {
	var reply ServerWhoamiReply
	seq, err := c.callInto(ctx, "server.whoami", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionAttach calls session.attach. Attach to a session: start receiving its events and get its
// current view.
//
// See [SessionAttachArgs] for argument fields and defaults.
//
// Returns a [SessionAttachReply] containing the [SessionAttachResult] and the response's event
// sequence.
func (c *Conn) SessionAttach(ctx context.Context, args SessionAttachArgs) (SessionAttachReply, error) {
	var reply SessionAttachReply
	seq, err := c.callInto(ctx, "session.attach", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionAttachAll calls session.attach_all. Start receiving events from the whole server and get
// the list of sessions.
//
// See [SessionAttachAllArgs] for argument fields and defaults.
//
// Returns a [SessionAttachAllReply] containing the [SessionAttachAllResult] and the response's
// event sequence.
func (c *Conn) SessionAttachAll(ctx context.Context, args SessionAttachAllArgs) (SessionAttachAllReply, error) {
	var reply SessionAttachAllReply
	seq, err := c.callInto(ctx, "session.attach_all", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionBootstrap calls session.bootstrap. Set up a new connection in one call: receive events,
// list sessions, and attach.
//
// See [SessionBootstrapArgs] for argument fields and defaults.
//
// Returns a [SessionBootstrapReply] containing the [SessionBootstrapResult] and the response's
// event sequence.
func (c *Conn) SessionBootstrap(ctx context.Context, args SessionBootstrapArgs) (SessionBootstrapReply, error) {
	var reply SessionBootstrapReply
	seq, err := c.callInto(ctx, "session.bootstrap", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionCloseLayer calls session.close_layer. Close a floating layer and every block in it.
//
// See [SessionCloseLayerArgs] for argument fields and defaults.
//
// Returns a [SessionCloseLayerReply] containing the [SessionCloseLayerResult] and the response's
// event sequence.
func (c *Conn) SessionCloseLayer(ctx context.Context, args SessionCloseLayerArgs) (SessionCloseLayerReply, error) {
	var reply SessionCloseLayerReply
	seq, err := c.callInto(ctx, "session.close_layer", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionCloseWindow calls session.close_window. Close a window and every block in it.
//
// See [SessionCloseWindowArgs] for argument fields and defaults.
//
// Returns a [SessionCloseWindowReply] containing the [SessionCloseWindowResult] and the response's
// event sequence.
func (c *Conn) SessionCloseWindow(ctx context.Context, args SessionCloseWindowArgs) (SessionCloseWindowReply, error) {
	var reply SessionCloseWindowReply
	seq, err := c.callInto(ctx, "session.close_window", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionCreate calls session.create. Create a session, optionally with its first windows already
// in it.
//
// See [SessionCreateArgs] for argument fields and defaults.
//
// Returns a [SessionCreateReply] containing the [SessionCreateResult] and the response's event
// sequence.
func (c *Conn) SessionCreate(ctx context.Context, args SessionCreateArgs) (SessionCreateReply, error) {
	var reply SessionCreateReply
	seq, err := c.callInto(ctx, "session.create", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionDescribeBlock calls session.describe_block. Get a block's details and the methods,
// events, and actions it provides.
//
// See [SessionDescribeBlockArgs] for argument fields and defaults.
//
// Returns a [SessionDescribeBlockReply] containing the [SessionDescribeBlockResult] and the
// response's event sequence.
func (c *Conn) SessionDescribeBlock(ctx context.Context, args SessionDescribeBlockArgs) (SessionDescribeBlockReply, error) {
	var reply SessionDescribeBlockReply
	seq, err := c.callInto(ctx, "session.describe_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionDestroy calls session.destroy. Destroy a session and close every block in it.
//
// See [SessionDestroyArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) SessionDestroy(ctx context.Context, args SessionDestroyArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callInto(ctx, "session.destroy", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionDetach calls session.detach. Detach the connection from a session. The connection stays
// open and the session keeps running.
//
// See [SessionDetachArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) SessionDetach(ctx context.Context, args SessionDetachArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callInto(ctx, "session.detach", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionDetachBlock calls session.detach_block. Take a block out of its window without closing
// it. The block keeps running.
//
// See [SessionDetachBlockArgs] for argument fields and defaults.
//
// Returns a [SessionDetachBlockReply] containing the [SessionDetachBlockResult] and the response's
// event sequence.
func (c *Conn) SessionDetachBlock(ctx context.Context, args SessionDetachBlockArgs) (SessionDetachBlockReply, error) {
	var reply SessionDetachBlockReply
	seq, err := c.callInto(ctx, "session.detach_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionDisownBlock calls session.disown_block. Give up the calling client's claim on blocks. The
// result lists each block's owner.
//
// See [SessionDisownBlockArgs] for argument fields and defaults.
//
// Returns a [SessionDisownBlockReply] containing the [SessionDisownBlockResult] and the response's
// event sequence.
func (c *Conn) SessionDisownBlock(ctx context.Context, args SessionDisownBlockArgs) (SessionDisownBlockReply, error) {
	var reply SessionDisownBlockReply
	seq, err := c.callInto(ctx, "session.disown_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionFloatBlock calls session.float_block. Move a block out of its window's layout into a new
// floating layer.
//
// See [SessionFloatBlockArgs] for argument fields and defaults.
//
// Returns a [SessionFloatBlockReply] containing the [SessionFloatBlockResult] and the response's
// event sequence.
func (c *Conn) SessionFloatBlock(ctx context.Context, args SessionFloatBlockArgs) (SessionFloatBlockReply, error) {
	var reply SessionFloatBlockReply
	seq, err := c.callInto(ctx, "session.float_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionFocusBlock calls session.focus_block. Focus a block, and make its window the active
// window if it isn't.
//
// See [SessionFocusBlockArgs] for argument fields and defaults.
//
// Returns a [SessionFocusBlockReply] containing the [SessionFocusBlockResult] and the response's
// event sequence.
func (c *Conn) SessionFocusBlock(ctx context.Context, args SessionFocusBlockArgs) (SessionFocusBlockReply, error) {
	var reply SessionFocusBlockReply
	seq, err := c.callInto(ctx, "session.focus_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionFocusDirection calls session.focus_direction. Move focus to the nearest block to the
// left, right, above, or below.
//
// See [SessionFocusDirectionArgs] for argument fields and defaults.
//
// Returns a [SessionFocusDirectionReply] containing the [SessionFocusDirectionResult] and the
// response's event sequence.
func (c *Conn) SessionFocusDirection(ctx context.Context, args SessionFocusDirectionArgs) (SessionFocusDirectionReply, error) {
	var reply SessionFocusDirectionReply
	seq, err := c.callInto(ctx, "session.focus_direction", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionFocusNextPane calls session.focus_next_pane. Move focus to the next block in the active
// window.
//
// See [SessionFocusNextPaneArgs] for argument fields and defaults.
//
// Returns a [SessionFocusNextPaneReply] containing the [SessionFocusNextPaneResult] and the
// response's event sequence.
func (c *Conn) SessionFocusNextPane(ctx context.Context, args SessionFocusNextPaneArgs) (SessionFocusNextPaneReply, error) {
	var reply SessionFocusNextPaneReply
	seq, err := c.callInto(ctx, "session.focus_next_pane", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionFocusNextWindow calls session.focus_next_window. Make the next window the active window.
//
// See [SessionFocusNextWindowArgs] for argument fields and defaults.
//
// Returns a [SessionFocusNextWindowReply] containing the [SessionFocusNextWindowResult] and the
// response's event sequence.
func (c *Conn) SessionFocusNextWindow(ctx context.Context, args SessionFocusNextWindowArgs) (SessionFocusNextWindowReply, error) {
	var reply SessionFocusNextWindowReply
	seq, err := c.callInto(ctx, "session.focus_next_window", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionFocusPreviousPane calls session.focus_previous_pane. Move focus to the previous block in
// the active window.
//
// See [SessionFocusPreviousPaneArgs] for argument fields and defaults.
//
// Returns a [SessionFocusPreviousPaneReply] containing the [SessionFocusPreviousPaneResult] and
// the response's event sequence.
func (c *Conn) SessionFocusPreviousPane(ctx context.Context, args SessionFocusPreviousPaneArgs) (SessionFocusPreviousPaneReply, error) {
	var reply SessionFocusPreviousPaneReply
	seq, err := c.callInto(ctx, "session.focus_previous_pane", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionFocusPreviousWindow calls session.focus_previous_window. Make the previous window the
// active window.
//
// See [SessionFocusPreviousWindowArgs] for argument fields and defaults.
//
// Returns a [SessionFocusPreviousWindowReply] containing the [SessionFocusPreviousWindowResult]
// and the response's event sequence.
func (c *Conn) SessionFocusPreviousWindow(ctx context.Context, args SessionFocusPreviousWindowArgs) (SessionFocusPreviousWindowReply, error) {
	var reply SessionFocusPreviousWindowReply
	seq, err := c.callInto(ctx, "session.focus_previous_window", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionFocusWindow calls session.focus_window. Make a window the active window. Focus goes to
// the block it last had focused.
//
// See [SessionFocusWindowArgs] for argument fields and defaults.
//
// Returns a [SessionFocusWindowReply] containing the [SessionFocusWindowResult] and the response's
// event sequence.
func (c *Conn) SessionFocusWindow(ctx context.Context, args SessionFocusWindowArgs) (SessionFocusWindowReply, error) {
	var reply SessionFocusWindowReply
	seq, err := c.callInto(ctx, "session.focus_window", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionHelp calls session.help. Describe the methods this session accepts and the methods its
// blocks provide.
//
// See [SessionHelpArgs] for argument fields and defaults.
//
// Returns a [HelpReply] containing the server's schema document and the response's event sequence.
func (c *Conn) SessionHelp(ctx context.Context, args SessionHelpArgs) (HelpReply, error) {
	var reply HelpReply
	seq, err := c.callInto(ctx, "session.help", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionList calls session.list. List the sessions on the server.
//
// Returns a [SessionListReply] containing the [SessionListResult] and the response's event
// sequence.
func (c *Conn) SessionList(ctx context.Context) (SessionListReply, error) {
	var reply SessionListReply
	seq, err := c.callInto(ctx, "session.list", nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionListBlocks calls session.list_blocks. List every block in the session, including detached
// blocks.
//
// See [SessionListBlocksArgs] for argument fields and defaults.
//
// Returns a [SessionListBlocksReply] containing the [SessionListBlocksResult] and the response's
// event sequence.
func (c *Conn) SessionListBlocks(ctx context.Context, args SessionListBlocksArgs) (SessionListBlocksReply, error) {
	var reply SessionListBlocksReply
	seq, err := c.callInto(ctx, "session.list_blocks", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionListClients calls session.list_clients. List the clients attached to the session.
//
// See [SessionListClientsArgs] for argument fields and defaults.
//
// Returns a [SessionListClientsReply] containing the [SessionListClientsResult] and the response's
// event sequence.
func (c *Conn) SessionListClients(ctx context.Context, args SessionListClientsArgs) (SessionListClientsReply, error) {
	var reply SessionListClientsReply
	seq, err := c.callInto(ctx, "session.list_clients", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionLowerLayer calls session.lower_layer. Move a floating layer to the back, or just below
// another floating layer.
//
// See [SessionLowerLayerArgs] for argument fields and defaults.
//
// Returns a [SessionLowerLayerReply] containing the [SessionLowerLayerResult] and the response's
// event sequence.
func (c *Conn) SessionLowerLayer(ctx context.Context, args SessionLowerLayerArgs) (SessionLowerLayerReply, error) {
	var reply SessionLowerLayerReply
	seq, err := c.callInto(ctx, "session.lower_layer", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionMove calls session.move. Move a session to another place in the order that session.list
// returns.
//
// See [SessionMoveArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) SessionMove(ctx context.Context, args SessionMoveArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callInto(ctx, "session.move", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionMoveBlock calls session.move_block. Move a block, or place a detached one, in a new split
// beside another block.
//
// See [SessionMoveBlockArgs] for argument fields and defaults.
//
// Returns a [SessionMoveBlockReply] containing the [SessionMoveBlockResult] and the response's
// event sequence.
func (c *Conn) SessionMoveBlock(ctx context.Context, args SessionMoveBlockArgs) (SessionMoveBlockReply, error) {
	var reply SessionMoveBlockReply
	seq, err := c.callInto(ctx, "session.move_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionMoveWindow calls session.move_window. Move a window to another place in the session's
// window order.
//
// See [SessionMoveWindowArgs] for argument fields and defaults.
//
// Returns a [SessionMoveWindowReply] containing the [SessionMoveWindowResult] and the response's
// event sequence.
func (c *Conn) SessionMoveWindow(ctx context.Context, args SessionMoveWindowArgs) (SessionMoveWindowReply, error) {
	var reply SessionMoveWindowReply
	seq, err := c.callInto(ctx, "session.move_window", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionNewBlock calls session.new_block. Create a block without placing it in a window. Place it
// later with session.move_block.
//
// See [SessionNewBlockArgs] for argument fields and defaults.
//
// Returns a [SessionNewBlockReply] containing the [SessionNewBlockResult] and the response's event
// sequence.
func (c *Conn) SessionNewBlock(ctx context.Context, args SessionNewBlockArgs) (SessionNewBlockReply, error) {
	var reply SessionNewBlockReply
	seq, err := c.callInto(ctx, "session.new_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionNewLayer calls session.new_layer. Create blocks in a new floating layer at the front of a
// window.
//
// See [SessionNewLayerArgs] for argument fields and defaults.
//
// Returns a [SessionNewLayerReply] containing the [SessionNewLayerResult] and the response's event
// sequence.
func (c *Conn) SessionNewLayer(ctx context.Context, args SessionNewLayerArgs) (SessionNewLayerReply, error) {
	var reply SessionNewLayerReply
	seq, err := c.callInto(ctx, "session.new_layer", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionNewSplit calls session.new_split. Create blocks in a new split beside an existing block
// or split.
//
// See [SessionNewSplitArgs] for argument fields and defaults.
//
// Returns a [SessionNewSplitReply] containing the [SessionNewSplitResult] and the response's event
// sequence.
func (c *Conn) SessionNewSplit(ctx context.Context, args SessionNewSplitArgs) (SessionNewSplitReply, error) {
	var reply SessionNewSplitReply
	seq, err := c.callInto(ctx, "session.new_split", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionNewWindow calls session.new_window. Create a window and the blocks in its layout. It
// becomes the active window by default.
//
// See [SessionNewWindowArgs] for argument fields and defaults.
//
// Returns a [SessionNewWindowReply] containing the [SessionNewWindowResult] and the response's
// event sequence.
func (c *Conn) SessionNewWindow(ctx context.Context, args SessionNewWindowArgs) (SessionNewWindowReply, error) {
	var reply SessionNewWindowReply
	seq, err := c.callInto(ctx, "session.new_window", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionOwnBlock calls session.own_block. Claim blocks for the calling client. The result lists
// each block's owner.
//
// See [SessionOwnBlockArgs] for argument fields and defaults.
//
// Returns a [SessionOwnBlockReply] containing the [SessionOwnBlockResult] and the response's event
// sequence.
func (c *Conn) SessionOwnBlock(ctx context.Context, args SessionOwnBlockArgs) (SessionOwnBlockReply, error) {
	var reply SessionOwnBlockReply
	seq, err := c.callInto(ctx, "session.own_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionRaiseLayer calls session.raise_layer. Move a floating layer to the front, or just above
// another floating layer.
//
// See [SessionRaiseLayerArgs] for argument fields and defaults.
//
// Returns a [SessionRaiseLayerReply] containing the [SessionRaiseLayerResult] and the response's
// event sequence.
func (c *Conn) SessionRaiseLayer(ctx context.Context, args SessionRaiseLayerArgs) (SessionRaiseLayerReply, error) {
	var reply SessionRaiseLayerReply
	seq, err := c.callInto(ctx, "session.raise_layer", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionResizeLayer calls session.resize_layer. Move or resize a floating layer.
//
// See [SessionResizeLayerArgs] for argument fields and defaults.
//
// Returns a [SessionResizeLayerReply] containing the [SessionResizeLayerResult] and the response's
// event sequence.
func (c *Conn) SessionResizeLayer(ctx context.Context, args SessionResizeLayerArgs) (SessionResizeLayerReply, error) {
	var reply SessionResizeLayerReply
	seq, err := c.callInto(ctx, "session.resize_layer", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionResizePane calls session.resize_pane. Move the border between two blocks to change their
// sizes.
//
// See [SessionResizePaneArgs] for argument fields and defaults.
//
// Returns a [SessionResizePaneReply] containing the [SessionResizePaneResult] and the response's
// event sequence.
func (c *Conn) SessionResizePane(ctx context.Context, args SessionResizePaneArgs) (SessionResizePaneReply, error) {
	var reply SessionResizePaneReply
	seq, err := c.callInto(ctx, "session.resize_pane", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionSetBlockLabel calls session.set_block_label. Set a block's label.
//
// See [SessionSetBlockLabelArgs] for argument fields and defaults.
//
// Returns a [SessionSetBlockLabelReply] containing the [SessionSetBlockLabelResult] and the
// response's event sequence.
func (c *Conn) SessionSetBlockLabel(ctx context.Context, args SessionSetBlockLabelArgs) (SessionSetBlockLabelReply, error) {
	var reply SessionSetBlockLabelReply
	seq, err := c.callInto(ctx, "session.set_block_label", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionSetLabel calls session.set_label. Set the session's label.
//
// See [SessionSetLabelArgs] for argument fields and defaults.
//
// Returns a [SessionSetLabelReply] containing the [SessionSetLabelResult] and the response's event
// sequence.
func (c *Conn) SessionSetLabel(ctx context.Context, args SessionSetLabelArgs) (SessionSetLabelReply, error) {
	var reply SessionSetLabelReply
	seq, err := c.callInto(ctx, "session.set_label", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionSetLayerState calls session.set_layer_state. Minimize a floating layer or return it to
// normal, optionally raising and focusing it.
//
// See [SessionSetLayerStateArgs] for argument fields and defaults.
//
// Returns a [SessionSetLayerStateReply] containing the [SessionSetLayerStateResult] and the
// response's event sequence.
func (c *Conn) SessionSetLayerState(ctx context.Context, args SessionSetLayerStateArgs) (SessionSetLayerStateReply, error) {
	var reply SessionSetLayerStateReply
	seq, err := c.callInto(ctx, "session.set_layer_state", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionSetWindowLabel calls session.set_window_label. Set a window's label.
//
// See [SessionSetWindowLabelArgs] for argument fields and defaults.
//
// Returns a [SessionSetWindowLabelReply] containing the [SessionSetWindowLabelResult] and the
// response's event sequence.
func (c *Conn) SessionSetWindowLabel(ctx context.Context, args SessionSetWindowLabelArgs) (SessionSetWindowLabelReply, error) {
	var reply SessionSetWindowLabelReply
	seq, err := c.callInto(ctx, "session.set_window_label", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionSwapBlocks calls session.swap_blocks. Swap the places of two blocks.
//
// See [SessionSwapBlocksArgs] for argument fields and defaults.
//
// Returns a [SessionSwapBlocksReply] containing the [SessionSwapBlocksResult] and the response's
// event sequence.
func (c *Conn) SessionSwapBlocks(ctx context.Context, args SessionSwapBlocksArgs) (SessionSwapBlocksReply, error) {
	var reply SessionSwapBlocksReply
	seq, err := c.callInto(ctx, "session.swap_blocks", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionTransferWindow calls session.transfer_window. Move a window, with its blocks still
// running, to another session.
//
// See [SessionTransferWindowArgs] for argument fields and defaults.
//
// Returns a [SessionTransferWindowReply] containing the [SessionTransferWindowResult] and the
// response's event sequence.
func (c *Conn) SessionTransferWindow(ctx context.Context, args SessionTransferWindowArgs) (SessionTransferWindowReply, error) {
	var reply SessionTransferWindowReply
	seq, err := c.callInto(ctx, "session.transfer_window", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionView calls session.view. Get the session's windows, their layouts, and their blocks in
// one snapshot.
//
// See [SessionViewArgs] for argument fields and defaults.
//
// Returns a [SessionViewReply] containing the [SessionViewResult] and the response's event
// sequence.
func (c *Conn) SessionView(ctx context.Context, args SessionViewArgs) (SessionViewReply, error) {
	var reply SessionViewReply
	seq, err := c.callInto(ctx, "session.view", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// SessionZoomBlock calls session.zoom_block. Zoom a block to fill its window, or undo the zoom.
//
// See [SessionZoomBlockArgs] for argument fields and defaults.
//
// Returns a [SessionZoomBlockReply] containing the [SessionZoomBlockResult] and the response's
// event sequence.
func (c *Conn) SessionZoomBlock(ctx context.Context, args SessionZoomBlockArgs) (SessionZoomBlockReply, error) {
	var reply SessionZoomBlockReply
	seq, err := c.callInto(ctx, "session.zoom_block", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TargetComplete calls target.complete. List the labels, window positions, and short IDs that
// start with a prefix. Use it to complete a name as someone types it.
//
// See [TargetCompleteArgs] for argument fields and defaults.
//
// Returns a [TargetCompleteReply] containing the [TargetCompleteResult] and the response's event
// sequence.
func (c *Conn) TargetComplete(ctx context.Context, args TargetCompleteArgs) (TargetCompleteReply, error) {
	var reply TargetCompleteReply
	seq, err := c.callInto(ctx, "target.complete", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TargetResolve calls target.resolve. Look up sessions, windows, blocks, or clients by ID, label,
// or position. Each query gets its own result, which says whether it matched one thing, nothing,
// or several.
//
// See [TargetResolveArgs] for argument fields and defaults.
//
// Returns a [TargetResolveReply] containing the [TargetResolveResult] and the response's event
// sequence.
func (c *Conn) TargetResolve(ctx context.Context, args TargetResolveArgs) (TargetResolveReply, error) {
	var reply TargetResolveReply
	seq, err := c.callInto(ctx, "target.resolve", args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// AudioStatus calls com.superlogical.audio.status. Return whether the device is ready, whether a
// program is using it, and who owns the block.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [AudioStatusReply] containing the [AudioStatusResult] and the response's event
// sequence.
func (c *Conn) AudioStatus(ctx context.Context, sessionID, blockID string) (AudioStatusReply, error) {
	var reply AudioStatusReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.audio.status", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// FSDownloadBegin calls com.superlogical.fs.download_begin. Find files and directories to send to
// the client as a tar, and return the ticket for the rex.data.bytes.v1 stream that carries it. The
// block writes the tar and ends its output; the stream ends with ok once all of it is sent.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [FSDownloadBeginArgs] for argument fields and defaults.
//
// Returns a [FSDownloadBeginReply] containing the [FSDownloadBeginResult] and the response's event
// sequence.
func (c *Conn) FSDownloadBegin(ctx context.Context, sessionID, blockID string, args FSDownloadBeginArgs) (FSDownloadBeginReply, error) {
	var reply FSDownloadBeginReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.fs.download_begin", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// FSDrag calls com.superlogical.fs.drag. Returns what can be dragged from the cell at, for a
// client that is starting a drag. No items means there is nothing to drag there. Call it only on a
// block whose flavor sets drag.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [FSDragArgs] for argument fields and defaults.
//
// Returns a [FSDragReply] containing the [FSDragResult] and the response's event sequence.
func (c *Conn) FSDrag(ctx context.Context, sessionID, blockID string, args FSDragArgs) (FSDragReply, error) {
	var reply FSDragReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.fs.drag", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// FSDrop calls com.superlogical.fs.drop. Tells the block that items were dropped on the cell at.
// Leave at out for a drop with no position, such as a paste. The output is empty when the block
// needs nothing more. An error with the code refused means the block declined the items, and its
// message says why. Call it only on a block whose flavor lists drop.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [FSDropArgs] for argument fields and defaults.
//
// Returns a [FSDropReply] containing the [FSDropResult] and the response's event sequence.
func (c *Conn) FSDrop(ctx context.Context, sessionID, blockID string, args FSDropArgs) (FSDropReply, error) {
	var reply FSDropReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.fs.drop", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// FSUploadBegin calls com.superlogical.fs.upload_begin. Prepare to receive files and directories
// from the client as a tar, and return the ticket for the rex.data.bytes.v1 stream that carries
// it. The client writes the tar and ends its input; the stream ends with ok once every file is in
// place.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [FSUploadBeginArgs] for argument fields and defaults.
//
// Returns a [FSUploadBeginReply] containing the [FSUploadBeginResult] and the response's event
// sequence.
func (c *Conn) FSUploadBegin(ctx context.Context, sessionID, blockID string, args FSUploadBeginArgs) (FSUploadBeginReply, error) {
	var reply FSUploadBeginReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.fs.upload_begin", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// OnboardingSetStep calls com.superlogical.onboarding.set_step. Move the walkthrough to another
// step. Emits step_changed when the step changes.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [OnboardingSetStepArgs] for argument fields and defaults.
//
// Returns a [OnboardingSetStepReply] containing the [OnboardingSetStepResult] and the response's
// event sequence.
func (c *Conn) OnboardingSetStep(ctx context.Context, sessionID, blockID string, args OnboardingSetStepArgs) (OnboardingSetStepReply, error) {
	var reply OnboardingSetStepReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.onboarding.set_step", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// OnboardingState calls com.superlogical.onboarding.state. Return the step the walkthrough is on.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [OnboardingStateReply] containing the [OnboardingStateResult] and the response's event
// sequence.
func (c *Conn) OnboardingState(ctx context.Context, sessionID, blockID string) (OnboardingStateReply, error) {
	var reply OnboardingStateReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.onboarding.state", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalBlobRead calls com.superlogical.terminal.blob_read. Read a result that was too large for
// one reply or event, such as the output of format with max_bytes set, or a selection_copied event
// without text. The server keeps each result for about five minutes.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalBlobReadArgs] for argument fields and defaults.
//
// Returns a [TerminalBlobReadReply] containing the [TerminalBlobReadResult] and the response's
// event sequence.
func (c *Conn) TerminalBlobRead(ctx context.Context, sessionID, blockID string, args TerminalBlobReadArgs) (TerminalBlobReadReply, error) {
	var reply TerminalBlobReadReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.blob_read", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalClear calls com.superlogical.terminal.clear. Clear the screen and scrollback, keeping
// the current line at the top. It changes nothing while a full-screen program, such as an editor,
// is running.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) TerminalClear(ctx context.Context, sessionID, blockID string) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.clear", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalClipboardRead calls com.superlogical.terminal.clipboard_read. Read text that a program
// in the terminal copied to the clipboard. The server keeps each copy for about a minute, so a
// client can read text too large to send in an event.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalClipboardReadArgs] for argument fields and defaults.
//
// Returns a [TerminalClipboardReadReply] containing the [TerminalClipboardReadResult] and the
// response's event sequence.
func (c *Conn) TerminalClipboardRead(ctx context.Context, sessionID, blockID string, args TerminalClipboardReadArgs) (TerminalClipboardReadReply, error) {
	var reply TerminalClipboardReadReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.clipboard_read", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalDownloadBegin calls com.superlogical.terminal.download_begin. Open a file on the
// terminal's machine for download, and get a ticket for the rex.data.bytes.v1 data stream that
// carries its bytes from the terminal. A relative path is relative to the working directory of the
// terminal's foreground process. On Windows, the path of a file URL such as /C:/x is accepted as
// well. Only regular files can be downloaded.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalDownloadBeginArgs] for argument fields and defaults.
//
// Returns a [TerminalDownloadBeginReply] containing the [TerminalDownloadBeginResult] and the
// response's event sequence.
func (c *Conn) TerminalDownloadBegin(ctx context.Context, sessionID, blockID string, args TerminalDownloadBeginArgs) (TerminalDownloadBeginReply, error) {
	var reply TerminalDownloadBeginReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.download_begin", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalDrop calls com.superlogical.terminal.drop. Tells the block that items were dropped on
// the cell at. Leave at out for a drop with no position, such as a paste. The output is empty when
// the block needs nothing more. An error with the code refused means the block declined the items,
// and its message says why. Call it only on a block whose flavor lists drop.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalDropArgs] for argument fields and defaults.
//
// Returns a [TerminalDropReply] containing the [TerminalDropResult] and the response's event
// sequence.
func (c *Conn) TerminalDrop(ctx context.Context, sessionID, blockID string, args TerminalDropArgs) (TerminalDropReply, error) {
	var reply TerminalDropReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.drop", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalFormat calls com.superlogical.terminal.format. Get the screen and scrollback as plain
// text, HTML, or escape sequences. To get only part of the terminal, set area. Its from and to are
// each 'cursor' or a point such as {"tag": "active", "x": 0, "y": 0}. The tag 'active' counts rows
// from the top of the live screen, 'screen' counts from the top of the scrollback, and 'history'
// covers only the scrollback. While a full-screen program runs, 'active' and 'screen' both mean
// the program's screen. Examples: {"area": {"from": {"tag": "active", "x": 0, "y": 0}}} returns
// only the live screen. {"area": {"to": "cursor"}, "trim": true, "unwrap": true} returns
// everything up to the cursor. {"area": {"from": {"tag": "active", "x": 0, "y": 0}, "to": {"tag":
// "active", "x": 39, "y": 23}, "rectangle": true}} returns the left 40 columns of the live screen.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalFormatArgs] for argument fields and defaults.
//
// Returns a [TerminalFormatReply] containing the [TerminalFormatResult] and the response's event
// sequence.
func (c *Conn) TerminalFormat(ctx context.Context, sessionID, blockID string, args TerminalFormatArgs) (TerminalFormatReply, error) {
	var reply TerminalFormatReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.format", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalInput calls com.superlogical.terminal.input. Send text, pastes, and key presses to the
// terminal in one write, so no other input can land between them. A paste followed by the enter
// key submits the text whether or not the program has turned on bracketed paste. If any part is of
// a kind this server does not know, the call fails and nothing is sent.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalInputArgs] for argument fields and defaults.
//
// Returns a [TerminalInputReply] containing the [TerminalInputResult] and the response's event
// sequence.
func (c *Conn) TerminalInput(ctx context.Context, sessionID, blockID string, args TerminalInputArgs) (TerminalInputReply, error) {
	var reply TerminalInputReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.input", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalInputMode calls com.superlogical.terminal.input_mode. Get how the terminal handles typed
// input, such as whether it is echoed. On Windows the call fails with not_found.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalInputModeReply] containing the [TerminalInputModeResult] and the response's
// event sequence.
func (c *Conn) TerminalInputMode(ctx context.Context, sessionID, blockID string) (TerminalInputModeReply, error) {
	var reply TerminalInputModeReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.input_mode", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalListDir calls com.superlogical.terminal.list_dir. List the subdirectories of a
// directory, and optionally its files. A relative path or ~ is resolved the way a program in the
// terminal would resolve it. On Windows, the path of a file URL such as /C:/x is accepted as well.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalListDirArgs] for argument fields and defaults.
//
// Returns a [TerminalListDirReply] containing the [TerminalListDirResult] and the response's event
// sequence.
func (c *Conn) TerminalListDir(ctx context.Context, sessionID, blockID string, args TerminalListDirArgs) (TerminalListDirReply, error) {
	var reply TerminalListDirReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.list_dir", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalModes calls com.superlogical.terminal.modes. List the terminal modes that programs can
// turn on, such as the alternate screen, bracketed paste, and mouse reporting, with each mode's
// name, number, and whether it is on. It doesn't wake an idle terminal.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalModesReply] containing the [TerminalModesResult] and the response's event
// sequence.
func (c *Conn) TerminalModes(ctx context.Context, sessionID, blockID string) (TerminalModesReply, error) {
	var reply TerminalModesReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.modes", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalPorts calls com.superlogical.terminal.ports. List the TCP ports that programs in the
// terminal are listening on, such as a development server's, with each port's address and the
// process that holds it. status is 'partial' when some processes couldn't be looked at, so a port
// missing from a partial reply may still be open. A truncated reply has an id, and blob_read with
// that id returns the whole list. It doesn't wake an idle terminal. To follow changes, call it
// once and then follow the ports_changed event.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalPortsReply] containing the [TerminalPortsResult] and the response's event
// sequence.
func (c *Conn) TerminalPorts(ctx context.Context, sessionID, blockID string) (TerminalPortsReply, error) {
	var reply TerminalPortsReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.ports", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalProcess calls com.superlogical.terminal.process. Get the processes running in the
// terminal and how its program exited.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalProcessReply] containing the [TerminalProcessResult] and the response's event
// sequence.
func (c *Conn) TerminalProcess(ctx context.Context, sessionID, blockID string) (TerminalProcessReply, error) {
	var reply TerminalProcessReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.process", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalProgramResumeRecords calls com.superlogical.terminal.program_resume_records. List the
// commands that programs in the terminal reported with OSC 7577 for starting them again after a
// restart. The record a restart would use is marked chosen. A trusted record also lists the
// environment variables a restart would set. Commands and variables can hold secrets, such as a
// token passed as a flag. It doesn't wake an idle terminal. To follow changes, call it once and
// then follow the program_resume_changed event.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalProgramResumeRecordsReply] containing the
// [TerminalProgramResumeRecordsResult] and the response's event sequence.
func (c *Conn) TerminalProgramResumeRecords(ctx context.Context, sessionID, blockID string) (TerminalProgramResumeRecordsReply, error) {
	var reply TerminalProgramResumeRecordsReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.program_resume_records", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalProgramStatus calls com.superlogical.terminal.program_status. List the status that
// programs in the terminal have reported. Programs report a status, such as working or blocked,
// with OSC 7501 escape sequences.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalProgramStatusReply] containing the [TerminalProgramStatusResult] and the
// response's event sequence.
func (c *Conn) TerminalProgramStatus(ctx context.Context, sessionID, blockID string) (TerminalProgramStatusReply, error) {
	var reply TerminalProgramStatusReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.program_status", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalPWD calls com.superlogical.terminal.pwd. Get the working directory that a program in the
// terminal last reported. To find where each process actually is, call process instead.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalPWDReply] containing the [TerminalPWDResult] and the response's event
// sequence.
func (c *Conn) TerminalPWD(ctx context.Context, sessionID, blockID string) (TerminalPWDReply, error) {
	var reply TerminalPWDReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.pwd", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalReset calls com.superlogical.terminal.reset. Reset the terminal to its starting state
// and clear the screen and scrollback. The program keeps running, and the size and default colors
// stay the same.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) TerminalReset(ctx context.Context, sessionID, blockID string) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.reset", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalResize calls com.superlogical.terminal.resize. Request a terminal size in columns and
// rows. It applies at once if the caller owns the block or no client does, and otherwise when the
// caller becomes the owner.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalResizeArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) TerminalResize(ctx context.Context, sessionID, blockID string, args TerminalResizeArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.resize", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalSetTheme calls com.superlogical.terminal.set_theme. Replace the terminal's default
// colors. As with resize, they apply at once if the caller owns the block or no client does, and
// otherwise when the caller becomes the owner.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalSetThemeArgs] for argument fields and defaults.
//
// Returns an [EmptyReply] with the response's event sequence.
func (c *Conn) TerminalSetTheme(ctx context.Context, sessionID, blockID string, args TerminalSetThemeArgs) (EmptyReply, error) {
	var reply EmptyReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.set_theme", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalSize calls com.superlogical.terminal.size. Get the terminal's size, its owner, and the
// size each client last requested.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalSizeReply] containing the [TerminalSizeResult] and the response's event
// sequence.
func (c *Conn) TerminalSize(ctx context.Context, sessionID, blockID string) (TerminalSizeReply, error) {
	var reply TerminalSizeReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.size", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalTitle calls com.superlogical.terminal.title. Get the terminal's title and the process
// that set it.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TerminalTitleReply] containing the [TerminalTitleResult] and the response's event
// sequence.
func (c *Conn) TerminalTitle(ctx context.Context, sessionID, blockID string) (TerminalTitleReply, error) {
	var reply TerminalTitleReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.title", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalUploadBegin calls com.superlogical.terminal.upload_begin. Reserve a file to upload to
// the terminal's machine, such as one the user dropped on the terminal, and get a ticket for the
// rex.data.bytes.v1 data stream that carries its bytes. Once every file of the batch has arrived,
// the terminal types their paths as if the user had pasted them.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalUploadBeginArgs] for argument fields and defaults.
//
// Returns a [TerminalUploadBeginReply] containing the [TerminalUploadBeginResult] and the
// response's event sequence.
func (c *Conn) TerminalUploadBegin(ctx context.Context, sessionID, blockID string, args TerminalUploadBeginArgs) (TerminalUploadBeginReply, error) {
	var reply TerminalUploadBeginReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.upload_begin", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TerminalWrite calls com.superlogical.terminal.write. Type text into the terminal as if the user
// had typed it. The call returns once the text is queued, without waiting for the program to read
// it.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
// See [TerminalWriteArgs] for argument fields and defaults.
//
// Returns a [TerminalWriteReply] containing the [TerminalWriteResult] and the response's event
// sequence.
func (c *Conn) TerminalWrite(ctx context.Context, sessionID, blockID string, args TerminalWriteArgs) (TerminalWriteReply, error) {
	var reply TerminalWriteReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.terminal.write", sessionID, blockID, args, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// TunnelInfo calls com.superlogical.tunnel.info. Return what the tunnel forwards and how many
// connections it is relaying.
//
// Pass the session ID and the block ID. See [Conn.SessionAttach] for session access.
//
// Returns a [TunnelInfoReply] containing the [TunnelInfoResult] and the response's event sequence.
func (c *Conn) TunnelInfo(ctx context.Context, sessionID, blockID string) (TunnelInfoReply, error) {
	var reply TunnelInfoReply
	seq, err := c.callBlockInto(ctx, "com.superlogical.tunnel.info", sessionID, blockID, nil, &reply.Result)
	reply.Seq = seq
	return reply, err
}

// Layout is a node in a window layer's layout tree.
type Layout struct {
	// Where this node sits, as [x, y, w, h] fractions of the window's width and height.
	Rect [4]float64 `json:"rect"`
	// The block at this node. Set only when split isn't.
	BlockID *string `json:"block_id,omitempty"`
	// How this node divides in two. Set only when block_id isn't.
	Split *LayoutSplit `json:"split,omitempty"`
}

type LayoutSplit struct {
	// The split's ID. It stays the same while the split exists, so you can match splits across views.
	SplitID *string `json:"split_id"`
	// How the space is divided: 'horizontal' puts before on the left and after on the right, and
	// 'vertical' puts before above after. Draw a direction you don't know as 'horizontal'. One of
	// `horizontal` or `vertical`.
	Direction string `json:"direction"`
	// The fraction of the space that before gets, between 0 and 1.
	Ratio float64 `json:"ratio"`
	// The node on the left or top.
	Before *Layout `json:"before"`
	// The node on the right or bottom.
	After *Layout `json:"after"`
}

// BlockCloseArgs contains arguments for [Conn.BlockClose].
type BlockCloseArgs struct {
	// The session that holds the block.
	// Required.
	SessionID string `json:"session_id"`
	// The block to close. It may be a detached block. Send this or window_id, not both.
	BlockID *string `json:"block_id,omitempty"`
	// The window whose focused block to close. It doesn't have to be the active window. Send this or
	// block_id, not both.
	WindowID *string `json:"window_id,omitempty"`
	// If true, fail rather than close the only block left in a window, counting floating layers.
	// Ignored for detached blocks.
	KeepLast *bool `json:"keep_last,omitempty"`
	// How many seconds to hold the block so that the calling client can bring it back with
	// client.undo_close. Send it when a person closed the block. Zero, or leaving it out, closes at
	// once. The server holds for at most 600 seconds, however many are asked for. It only has an
	// effect for a client attached to the session, and for a block that is in a window and has
	// started.
	UndoableForSecs *int64 `json:"undoable_for_secs,omitempty"`
}

// BlockCloseResult contains the result of [Conn.BlockClose].
type BlockCloseResult struct {
	// The block that closed.
	BlockID string `json:"block_id"`
	// The session's revision after this call. It is unchanged if the block was detached, because a
	// detached block isn't part of the view.
	Revision int64 `json:"revision"`
}

// BlockCloseReply contains the result and event sequence from [Conn.BlockClose].
type BlockCloseReply struct {
	Result BlockCloseResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// BlockEventArgs contains arguments for [Conn.BlockEvent].
type BlockEventArgs struct {
	// The session that holds the block.
	// Required.
	SessionID string `json:"session_id"`
	// The block to send the event to.
	// Required.
	BlockID string `json:"block_id"`
	// The event to send: its type, such as paste, and its payload.
	// Required.
	Event BlockEventArgsEvent `json:"event"`
}

type BlockEventArgsEvent struct {
	// The kind of event, such as key, paste, mouse, wheel, or focus.
	// Required.
	Type string `json:"type"`
	// The event's fields. Leaving it out is the same as an empty object.
	Payload any `json:"payload,omitempty"`
}

// BlockCreatorListResult contains the result of [Conn.BlockCreatorList].
type BlockCreatorListResult struct {
	// Every creator available, with its flavors and the API its blocks provide.
	Creators []BlockCreatorListResultCreatorItem `json:"creators"`
	// Identifies this version of the list. It starts at zero when the server starts and goes up each
	// time the list changes. If a block_creators_changed event carries a higher number, call
	// block_creator.list again. Left out when it is zero.
	Generation *int64 `json:"generation,omitempty"`
}

type BlockCreatorListResultCreatorItem struct {
	// The creator's name, such as com.superlogical.terminal.
	Name string `json:"name"`
	// A short name for people to read, such as Terminal.
	Title string `json:"title"`
	// A sentence about what the creator's blocks do.
	Description string `json:"description"`
	// Identifies the machine and account its blocks run as. If it equals your local server's host_id,
	// its blocks see the same files you do.
	HostID *string `json:"host_id,omitempty"`
	// The flavors this creator offers.
	Flavors []BlockCreatorListResultCreatorItemFlavorItem `json:"flavors"`
	// The methods and events that this creator's blocks provide.
	API BlockCreatorListResultCreatorItemAPI `json:"api"`
	// Optional features the creator supports. Ignore names you don't know. No names are defined yet.
	Features []string `json:"features,omitempty"`
	// The block plugin that offers this creator, as rex.plugin names it in the configuration file.
	// Left out for a creator built into Rex.
	Plugin *string `json:"plugin,omitempty"`
	// Why this creator can't make blocks right now, in the same words as a block's availability, such
	// as plugin_crashed with the time of the next retry. Creating a block from it fails with
	// block_unavailable until then. Left out when it can make blocks.
	Availability *BlockCreatorListResultCreatorItemAvailability `json:"availability,omitempty"`
}

type BlockCreatorListResultCreatorItemFlavorItem struct {
	// The flavor's short name within its creator, such as shell.
	Name string `json:"name"`
	// The flavor's full name, such as com.superlogical.terminal.shell. Use it in the flavor field of
	// session.new_block or a layout.
	Flavor string `json:"flavor"`
	// A short name for people to read, such as Shell.
	Title string `json:"title"`
	// A sentence about what this flavor creates.
	Description string `json:"description"`
	// A JSON Schema for the options this flavor accepts.
	OptionsSchema json.RawMessage `json:"options_schema,omitempty"`
	// The kinds of user interface this flavor's blocks present, as in session.view, in the order they
	// prefer them. 'terminal' means a block serves the terminal data stream and the methods and events
	// a terminal renderer uses. More kinds may come later: skip a kind you don't know. Left out when
	// the blocks present none, and by servers that predate this member.
	UI []string `json:"ui,omitempty"`
	// True if items can be dragged out of this flavor's blocks, as in session.view. Left out when they
	// can't, and by older servers.
	Drag *bool `json:"drag,omitempty"`
	// What this flavor's blocks accept when items are dropped on them, as in session.view: kinds of
	// item such as file, and media types such as text/plain. Left out when they accept no drops, and
	// by older servers.
	Drop []string `json:"drop,omitempty"`
}

type BlockCreatorListResultCreatorItemAPI struct {
	// The block events, by name. Each value is a JSON Schema for the event's fields.
	Events Object `json:"events,omitempty"`
	// The block methods, by short name.
	Methods map[string]Object `json:"methods,omitempty"`
}

type BlockCreatorListResultCreatorItemAvailability struct {
	// What the block is doing: 'starting' (calls wait for it to start) or 'unavailable' (calls fail
	// with block_unavailable). Treat a value you don't know as 'unavailable'.
	State string `json:"state"`
	// A short stable word that says why, such as plugin_crashed. More reasons may come later. Show a
	// reason you don't know as it is, or show message.
	Reason string `json:"reason"`
	// The reason as a short sentence for people, such as 'the plugin crashed'. Show it as it is. It
	// may be left out.
	Message *string `json:"message,omitempty"`
	// When the server will next try to bring the block back by itself, as an RFC 3339 timestamp. Left
	// out when no time is set.
	RetryAt *string `json:"retry_at,omitempty"`
}

// BlockCreatorListReply contains the result and event sequence from [Conn.BlockCreatorList].
type BlockCreatorListReply struct {
	Result BlockCreatorListResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ClientActionArgs contains arguments for [Conn.ClientAction].
type ClientActionArgs struct {
	// The full name of the action, such as dev_layout or com.superlogical.terminal.reset.
	// client.keymap lists them.
	// Required.
	Action string `json:"action"`
	// The action's arguments, as a JSON object. Leave it out if there are none, and always for an
	// action a creator declares.
	Args any `json:"args,omitempty"`
	// What caused the request: key, palette, or api (the default). The action reads it as ctx.origin.
	// Other values count as api, but script makes the call fail with bad_request.
	Origin *string `json:"origin,omitempty"`
	// The session the action applies to. Required for a block action. A configuration file action may
	// leave it out, and then has no default session.
	SessionID *string `json:"session_id,omitempty"`
	// The block the action applies to. Defaults to the session's focused block, unless server is set.
	// Requires session_id.
	BlockID *string `json:"block_id,omitempty"`
	// Other servers this client is connected to, which a configuration file action can call with
	// rex.server(name). Don't list the server you're sending this to.
	Servers []ClientActionArgsServerItem `json:"servers,omitzero"`
	// The name, from servers, of the server that holds session_id and block_id. Leave it out when
	// they're on the server you're sending this to.
	Server *string `json:"server,omitempty"`
}

type ClientActionArgsServerItem struct {
	// The name an action uses for the server, in rex.server(name) and ctx.server. It must be unique
	// and not empty.
	// Required.
	Name string `json:"name"`
	// Any non-empty value the client uses to recognize the server. It comes back unchanged in
	// client_call_requested events.
	// Required.
	ID string `json:"id"`
}

// ClientActionResult contains the result of [Conn.ClientAction].
type ClientActionResult struct {
	// The block method's result, or what the configuration file action returned. Left out if that
	// action returned nothing, nil, or true.
	Result json.RawMessage `json:"result,omitempty"`
	// Actions the configuration file action asked this client to perform with rex.client.queue, in
	// order. Perform each one as you would a key binding.
	ClientActions []ClientActionResultClientActionItem `json:"client_actions"`
	// The id of the request this connection ran just before this one, counting only methods that run
	// in order, such as client.key. Left out if there was none.
	OrderedAfter *string `json:"ordered_after,omitempty"`
}

type ClientActionResultClientActionItem struct {
	// The name of the client action to perform. Ignore a name you don't know.
	Action string `json:"action"`
	// The action's arguments, as a JSON object. Left out if there are none.
	Args json.RawMessage `json:"args,omitempty"`
}

// ClientActionReply contains the result and event sequence from [Conn.ClientAction].
type ClientActionReply struct {
	Result ClientActionResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ClientInspectArgs contains arguments for [Conn.ClientInspect].
type ClientInspectArgs struct {
	// The client to describe. It can be any client, not only the one calling.
	// Required.
	ClientID string `json:"client_id"`
}

// ClientInspectResult contains the result of [Conn.ClientInspect].
type ClientInspectResult struct {
	// The client, as client.list describes it.
	Client ClientInspectResultClient `json:"client"`
	// The actions the client declared in its latest client.keymap request that listed any. Left out if
	// it declared none.
	Actions []ClientInspectResultActionItem `json:"actions,omitempty"`
}

type ClientInspectResultClient struct {
	// The client's ID. It stays the same when the client reconnects.
	ClientID string `json:"client_id"`
	// What the client says about itself, such as its name and version, for showing to people. Left out
	// if it said nothing.
	Info *ClientInspectResultClientInfo `json:"info,omitempty"`
	// Who the client is, as the server identified it when it accepted the connection.
	Principal ClientInspectResultClientPrincipal `json:"principal"`
	// When the client first connected, as an RFC 3339 timestamp. It doesn't change when the client
	// reconnects.
	ConnectedAt string `json:"connected_at"`
	// Whether the client has a connection: connected, or lost if it dropped and the client may still
	// reconnect. Treat a missing or unknown value as connected.
	ConnectionState *string `json:"connection_state,omitempty"`
	// When the server noticed the connection drop, as an RFC 3339 timestamp. Set only while
	// connection_state is lost.
	ConnectionLostAt *string `json:"connection_lost_at,omitempty"`
	// The sessions the client attached to with session.attach or session.bootstrap, sorted by ID. Left
	// out if there are none.
	SessionIds []string `json:"session_ids,omitempty"`
}

type ClientInspectResultClientInfo struct {
	// What sort of program the client is: app, cli, agent, or other. Left out if the client didn't
	// say. Treat a kind you don't know as other.
	Kind *string `json:"kind,omitempty"`
	// What the client runs on: macos, ios, linux, windows, freebsd, web, or other. Left out if the
	// client didn't say. Treat a platform you don't know as other.
	Platform *string `json:"platform,omitempty"`
	// The program's name, such as Rex.app or rex. If it is longer than 256 bytes, the server keeps
	// only the first 256.
	Name *string `json:"name,omitempty"`
	// The program's version, as the program prints it, such as 1.6.0. If it is longer than 256 bytes,
	// the server keeps only the first 256.
	Version *string `json:"version,omitempty"`
	// The client's label, such as studio. Two clients can share a label.
	Label *string `json:"label,omitempty"`
}

type ClientInspectResultClientPrincipal struct {
	// How the server identified the client: 'peer' (Unix socket credentials), 'windows_peer' (named
	// pipe credentials), 'tailscale' (a Tailscale login), 'paired_device' (a paired device), or
	// 'anonymous' (not identified). Show a kind you don't know by its name.
	Kind string `json:"kind"`
	// How the client first reached Rex: 'unix', 'named_pipe', 'tcp', 'tailscale', or 'pairing'. A
	// login server passes it on unchanged. Show a transport you don't know by its name.
	Transport string `json:"transport"`
	// A readable name for the client, such as uid 501 or alice@example.com. It can be out of date or
	// shared, so compare uid, sid, or user_id instead.
	Display string `json:"display"`
	// The client's network address. Left out when there is none, such as on a Unix socket.
	RemoteAddr *string `json:"remote_addr,omitempty"`
	// The client's Unix user ID. Only for kind peer.
	Uid *int64 `json:"uid,omitempty"`
	// The client's Unix group ID. Only for kind peer.
	Gid *int64 `json:"gid,omitempty"`
	// The client's process ID when it connected, for kind peer or windows_peer, if known. Process IDs
	// are reused, so use it only for debugging.
	PID *int64 `json:"pid,omitempty"`
	// The client's Windows security identifier, which survives account renames. Only for kind
	// windows_peer.
	Sid *string `json:"sid,omitempty"`
	// The Tailscale user ID that owns the client's device. Only for kind tailscale. Check tags before
	// treating it as a person.
	UserID *string `json:"user_id,omitempty"`
	// The client's Tailscale login name, usually an email address. For display only.
	LoginName *string `json:"login_name,omitempty"`
	// The name of the client's Tailscale device. Only for kind tailscale.
	Node *string `json:"node,omitempty"`
	// The Tailscale tags of the client's device. Any tag means the client is a machine, such as a CI
	// runner, not a person.
	Tags []string `json:"tags,omitempty"`
	// The route the client took to this server, for troubleshooting. Entries include 'tailscale'
	// (built-in Tailscale), 'tailnet' and 'tailnet-serve' (the machine's own Tailscale), and
	// 'login-server' (passed on by a login server).
	Path []string `json:"path,omitempty"`
}

type ClientInspectResultActionItem struct {
	// The name that bindings use for the action, such as pane.split. Names from the configuration file
	// never contain a dot.
	Name string `json:"name"`
	// What performs the action: client (the client itself), lua (a rex.action in the configuration
	// file), or block (a block of the creator that the name starts with).
	Kind *string `json:"kind,omitempty"`
	// The name to show a person, such as Split Pane.
	Title *string `json:"title,omitempty"`
	// A sentence about what the action does, to show under its title in a menu or command palette.
	Description *string `json:"description,omitempty"`
	// A group of related actions, such as Layouts. Configuration file actions without one are filed
	// under Actions.
	Category *string `json:"category,omitempty"`
	// More words to search for the action by, separated by spaces.
	Keywords *string `json:"keywords,omitempty"`
	// A JSON Schema of the arguments the action takes. Left out when the action doesn't describe any.
	Args json.RawMessage `json:"args,omitempty"`
	// True if holding the key down should run the action again, as holding an arrow key does.
	Repeats *bool `json:"repeats,omitempty"`
	// Where the action is defined, as file:line, such as init.lua:12. Left out when there's no
	// location, as for every action a client declares.
	Source *string `json:"source,omitempty"`
}

// ClientInspectReply contains the result and event sequence from [Conn.ClientInspect].
type ClientInspectReply struct {
	Result ClientInspectResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ClientKeyArgs contains arguments for [Conn.ClientKey].
type ClientKeyArgs struct {
	// The session the key is typed in.
	// Required.
	SessionID string `json:"session_id"`
	// The key event, as the keyboard reported it.
	// Required.
	Key ClientKeyArgsKey `json:"key"`
	// The block to send the key to. Defaults to the session's focused block.
	BlockID *string `json:"block_id,omitempty"`
	// The keys pressed before key when key ends a key sequence, in order. For ctrl+b then x, send x as
	// key and ctrl+b here.
	Prefix []string `json:"prefix,omitzero"`
}

type ClientKeyArgsKey struct {
	// The physical key, named after its W3C KeyboardEvent code in snake_case, such as key_a for KeyA,
	// the A key on a US keyboard. It doesn't change with the keyboard layout. Any other key is
	// unidentified. One of `unidentified`, `backquote`, `backslash`, `bracket_left`, `bracket_right`,
	// `comma`, `digit_0`, `digit_1`, `digit_2`, `digit_3`, `digit_4`, `digit_5`, `digit_6`, `digit_7`,
	// `digit_8`, `digit_9`, `equal`, `intl_backslash`, `intl_ro`, `intl_yen`, `key_a`, `key_b`,
	// `key_c`, `key_d`, `key_e`, `key_f`, `key_g`, `key_h`, `key_i`, `key_j`, `key_k`, `key_l`,
	// `key_m`, `key_n`, `key_o`, `key_p`, `key_q`, `key_r`, `key_s`, `key_t`, `key_u`, `key_v`,
	// `key_w`, `key_x`, `key_y`, `key_z`, `minus`, `period`, `quote`, `semicolon`, `slash`,
	// `alt_left`, `alt_right`, `backspace`, `caps_lock`, `context_menu`, `control_left`,
	// `control_right`, `enter`, `meta_left`, `meta_right`, `shift_left`, `shift_right`, `space`,
	// `tab`, `convert`, `kana_mode`, `non_convert`, `delete`, `end`, `help`, `home`, `insert`,
	// `page_down`, `page_up`, `arrow_down`, `arrow_left`, `arrow_right`, `arrow_up`, `num_lock`,
	// `numpad_0`, `numpad_1`, `numpad_2`, `numpad_3`, `numpad_4`, `numpad_5`, `numpad_6`, `numpad_7`,
	// `numpad_8`, `numpad_9`, `numpad_add`, `numpad_backspace`, `numpad_clear`, `numpad_clear_entry`,
	// `numpad_comma`, `numpad_decimal`, `numpad_divide`, `numpad_enter`, `numpad_equal`,
	// `numpad_memory_add`, `numpad_memory_clear`, `numpad_memory_recall`, `numpad_memory_store`,
	// `numpad_memory_subtract`, `numpad_multiply`, `numpad_paren_left`, `numpad_paren_right`,
	// `numpad_subtract`, `numpad_separator`, `numpad_up`, `numpad_down`, `numpad_right`,
	// `numpad_left`, `numpad_begin`, `numpad_home`, `numpad_end`, `numpad_insert`, `numpad_delete`,
	// `numpad_page_up`, `numpad_page_down`, `escape`, `f1`, `f2`, `f3`, `f4`, `f5`, `f6`, `f7`, `f8`,
	// `f9`, `f10`, `f11`, `f12`, `f13`, `f14`, `f15`, `f16`, `f17`, `f18`, `f19`, `f20`, `f21`, `f22`,
	// `f23`, `f24`, `f25`, `fn`, `fn_lock`, `print_screen`, `scroll_lock`, `pause`, `browser_back`,
	// `browser_favorites`, `browser_forward`, `browser_home`, `browser_refresh`, `browser_search`,
	// `browser_stop`, `eject`, `launch_app_1`, `launch_app_2`, `launch_mail`, `media_play_pause`,
	// `media_select`, `media_stop`, `media_track_next`, `media_track_previous`, `power`, `sleep`,
	// `audio_volume_down`, `audio_volume_mute`, `audio_volume_up`, `wake_up`, `copy`, `cut`, or
	// `paste`.
	// Required.
	Key string `json:"key"`
	// The modifier keys held down, joined with + in this order: shift, ctrl, alt, super, caps_lock,
	// num_lock, shift_side, ctrl_side, alt_side, super_side. On a Mac, super is the Command key. The
	// lock names mean the lock is on, and a name ending in _side means the right-hand key of that pair
	// is held. An empty string means none.
	// Required.
	Mods string `json:"mods"`
	// The modifiers the keyboard layout used to produce text, such as shift for a capital letter.
	// Written like mods, which also includes them.
	// Required.
	ConsumedMods string `json:"consumed_mods"`
	// The text the key typed. Empty for keys that type nothing, such as arrows and modifiers.
	// Required.
	Text string `json:"text"`
	// The Unicode code point the key types without shift, such as 110 for n. Bindings such as ctrl+n
	// match on it, so they follow the keyboard layout. 0 if none.
	// Required.
	UnshiftedCodepoint int64 `json:"unshifted_codepoint"`
	// True while the key is part of an unfinished composition, such as a dead key or an input method.
	// Required.
	Composing bool `json:"composing"`
	// What happened to the key: press, release, or repeat while it's held down. One of `press`,
	// `release`, or `repeat`.
	// See [KeyActionPress], [KeyActionRelease], or [KeyActionRepeat].
	// Required.
	Action string `json:"action"`
}

// ClientKeyResult contains the result of [Conn.ClientKey].
type ClientKeyResult struct {
	// True if a Lua function in the client's script or the configuration file took the key. No block
	// received it then.
	Handled bool `json:"handled"`
}

// ClientKeyReply contains the result and event sequence from [Conn.ClientKey].
type ClientKeyReply struct {
	Result ClientKeyResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ClientKeymapArgs contains arguments for [Conn.ClientKeymap].
type ClientKeymapArgs struct {
	// The actions the client performs itself. Leave it out to skip the checks for unknown actions and
	// wrong arguments. The server keeps the list for client.inspect and client.perform.
	Actions []ClientKeymapArgsActionItem `json:"actions,omitzero"`
	// Which of the server's actions the reply lists: all (the default), configured (only the
	// configuration file's), or none. An unknown value means all.
	// See [KeymapServerActionsAll], [KeymapServerActionsConfigured], or [KeymapServerActionsNone].
	ServerActions *string `json:"server_actions,omitempty"`
	// The client's built-in layers, lowest first. They sit beneath the configuration file. Problems
	// found only in them aren't reported, because the user can't edit them.
	Defaults []ClientKeymapArgsDefaultItem `json:"defaults,omitzero"`
	// Layers of shortcuts a person recorded in the client, lowest first. They sit above the
	// configuration file and this client's scripts. Problems in them come back as warnings. It has the
	// same fields as `defaults`.
	Overrides []ClientKeymapArgsDefaultItem `json:"overrides,omitzero"`
}

type ClientKeymapArgsActionItem struct {
	// The name that bindings use for the action, such as pane.split. Names from the configuration file
	// never contain a dot.
	// Required.
	Name string `json:"name"`
	// What performs the action: client (the client itself), lua (a rex.action in the configuration
	// file), or block (a block of the creator that the name starts with).
	Kind *string `json:"kind,omitempty"`
	// The name to show a person, such as Split Pane.
	Title *string `json:"title,omitempty"`
	// A sentence about what the action does, to show under its title in a menu or command palette.
	Description *string `json:"description,omitempty"`
	// A group of related actions, such as Layouts. Configuration file actions without one are filed
	// under Actions.
	Category *string `json:"category,omitempty"`
	// More words to search for the action by, separated by spaces.
	Keywords *string `json:"keywords,omitempty"`
	// A JSON Schema of the arguments the action takes. Left out when the action doesn't describe any.
	Args any `json:"args,omitempty"`
	// True if holding the key down should run the action again, as holding an arrow key does.
	Repeats *bool `json:"repeats,omitempty"`
	// Where the action is defined, as file:line, such as init.lua:12. Left out when there's no
	// location, as for every action a client declares.
	Source *string `json:"source,omitempty"`
}

type ClientKeymapArgsDefaultItem struct {
	// The layer's name, such as default or settings, which its bindings report as their source. Unique
	// in the request, with no colon.
	// Required.
	Name string `json:"name"`
	// What the layer binds, in the order it bound them. A later binding sits above an earlier one on
	// the same key.
	Bindings []ClientKeymapArgsDefaultItemBindingItem `json:"bindings,omitzero"`
	// What the layer takes off the layers beneath it. Removals never touch the layer's own bindings.
	Removals []ClientKeymapArgsDefaultItemRemovalItem `json:"removals,omitzero"`
}

type ClientKeymapArgsDefaultItemBindingItem struct {
	// The keys that trigger the binding, such as cmd+k, or cmd+[KeyK] for a key by its position. A key
	// sequence has one element per key, in the order pressed.
	// Required.
	Keys []string `json:"keys"`
	// The name of the action to run.
	// Required.
	Action string `json:"action"`
	// The arguments to run the action with, as a JSON object, exactly as the user wrote them. Left out
	// if there are none.
	Args any `json:"args,omitempty"`
	// Where the binding came from: a layer name, such as default, or a file:line, such as init.lua:12.
	// Ignored in a request.
	Source *string `json:"source,omitempty"`
	// The mode the binding belongs to, such as resize. The binding applies only while that mode is
	// active. Left out for a binding outside every mode.
	Mode *string `json:"mode,omitempty"`
}

type ClientKeymapArgsDefaultItemRemovalItem struct {
	// The keys to clear, spelled like a binding's keys. Only the same spelling matches. Empty, with
	// mode set, to remove that whole mode.
	// Required.
	Keys []string `json:"keys"`
	// The one action to take off the keys, such as pane.split. Leave it out to clear the keys whatever
	// is bound to them.
	Action *string `json:"action,omitempty"`
	// The mode to remove the keys from. Leave it out for keys outside every mode. With empty keys, it
	// removes the whole mode.
	Mode *string `json:"mode,omitempty"`
}

// ClientKeymapResult contains the result of [Conn.ClientKeymap].
type ClientKeymapResult struct {
	// The resolved bindings, in the order to try them. When several share a key, run the first one
	// whose action is available. It has the same fields as `defaults.bindings` in the arguments.
	Bindings []ClientKeymapResultBindingItem `json:"bindings"`
	// Problems to show the user, such as a binding to an action that doesn't exist. Empty when there
	// are none.
	Diagnostics []ClientKeymapResultDiagnosticItem `json:"diagnostics"`
	// The server's actions that keys can be bound to: the configuration file's, then each creator's,
	// by creator name. Left out when there are none. It has the same fields as `actions` in the
	// arguments.
	Actions []ClientInspectResultActionItem `json:"actions,omitempty"`
	// Every mode in the keymap, sorted by name. Left out when there are none. The client decides which
	// mode is active.
	Modes []ClientKeymapResultModeItem `json:"modes,omitempty"`
	// The configuration file the keymap came from. Present even when the file doesn't exist, so you
	// can tell the user where to create it.
	Config ClientKeymapResultConfig `json:"config"`
}

type ClientKeymapResultBindingItem struct {
	// The keys that trigger the binding, such as cmd+k, or cmd+[KeyK] for a key by its position. A key
	// sequence has one element per key, in the order pressed.
	Keys []string `json:"keys"`
	// The name of the action to run.
	Action string `json:"action"`
	// The arguments to run the action with, as a JSON object, exactly as the user wrote them. Left out
	// if there are none.
	Args json.RawMessage `json:"args,omitempty"`
	// Where the binding came from: a layer name, such as default, or a file:line, such as init.lua:12.
	// Ignored in a request.
	Source *string `json:"source,omitempty"`
	// The mode the binding belongs to, such as resize. The binding applies only while that mode is
	// active. Left out for a binding outside every mode.
	Mode *string `json:"mode,omitempty"`
}

type ClientKeymapResultDiagnosticItem struct {
	// How serious the problem is: warning, for something the user probably didn't mean, or error, for
	// a part that was skipped. Show a value you don't know as a warning.
	Severity string `json:"severity"`
	// Where the problem is, as file:line, such as init.lua:22. Left out when it isn't known.
	Source *string `json:"source,omitempty"`
	// The problem in one sentence, ready to show. Its wording may change, so don't parse it.
	Message string `json:"message"`
	// The full name of the action the problem is about, as written, even if misspelled. Left out if it
	// isn't about one action.
	Action *string `json:"action,omitempty"`
	// The key the problem is about, spelled like a binding's keys, with a sequence joined by spaces,
	// such as ctrl+a b. Left out if it isn't about one key.
	Key *string `json:"key,omitempty"`
	// The mode the problem is about. Left out if it isn't about a mode.
	Mode *string `json:"mode,omitempty"`
}

type ClientKeymapResultModeItem struct {
	// The mode's name, such as resize. Its bindings have it as their mode, and client.mode.enter takes
	// it as its name argument.
	Name string `json:"name"`
	// True if keys the mode doesn't bind are ignored while it's active. If false, they do what they do
	// outside the mode.
	Exclusive bool `json:"exclusive"`
	// Keys that must not reach the bindings outside the mode while it's active. If the mode also binds
	// one, that binding still runs. Each is spelled like a binding's keys.
	Blocked [][]*string `json:"blocked,omitempty"`
}

type ClientKeymapResultConfig struct {
	// The absolute path of the configuration file, whether or not it exists.
	Path string `json:"path"`
	// True if the file existed when the server last read it.
	Exists bool `json:"exists"`
	// How many times the server has loaded its configuration file since it started, counting from 1.
	// It goes up even when the file didn't change, so compare hash and instance_id, not this, to tell
	// whether a keymap you kept is current.
	Generation int64 `json:"generation"`
	// The ID of the server process, as server.status reports it. A new value means the server
	// restarted, so send your client.set_script scripts again.
	InstanceID string `json:"instance_id"`
	// Identifies the keymap the configuration produced in this load, as a SHA-256 in lowercase
	// hexadecimal. A load that produces the same keymap has the same hash. Empty if there's no file.
	Hash string `json:"hash"`
}

// ClientKeymapReply contains the result and event sequence from [Conn.ClientKeymap].
type ClientKeymapReply struct {
	Result ClientKeymapResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ClientListArgs contains arguments for [Conn.ClientList].
type ClientListArgs struct {
	// List only the clients attached to this session with session.attach or session.bootstrap.
	SessionID *string `json:"session_id,omitempty"`
	// List only the clients of these kinds, such as app. A client that didn't report a kind matches
	// none.
	// See [ClientKindApp], [ClientKindCLI], [ClientKindAgent], or [ClientKindOther].
	Kinds []string `json:"kinds,omitzero"`
}

// ClientListResult contains the result of [Conn.ClientList].
type ClientListResult struct {
	// The clients, in the order they first connected. An empty list, never null, when none match.
	Clients []ClientInspectResultClient `json:"clients"`
}

// ClientListReply contains the result and event sequence from [Conn.ClientList].
type ClientListReply struct {
	Result ClientListResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ClientPerformArgs contains arguments for [Conn.ClientPerform].
type ClientPerformArgs struct {
	// The client to ask. To find one by its label, call target.resolve with kinds set to client.
	// Required.
	ClientID string `json:"client_id"`
	// The name of an action the client declared, such as pane.split. client.inspect lists them. At
	// most 256 bytes.
	// Required.
	Action string `json:"action"`
	// The action's arguments, as a JSON object. Leave it out if there are none.
	Args any `json:"args,omitempty"`
	// What caused the request, such as key, palette, api, or cli. The client receives it unchanged.
	// Empty means api.
	Origin *string `json:"origin,omitempty"`
	// The session the action applies to, if any. The client receives it without the server checking
	// it.
	SessionID *string `json:"session_id,omitempty"`
	// The block to act on instead of the client's focused block, if any. The client receives it
	// without the server checking it.
	BlockID *string `json:"block_id,omitempty"`
	// How long to wait for the answer, in milliseconds, once the client is sent the request. Defaults
	// to 10000. Values over 30000 count as 30000.
	TimeoutMs *int64 `json:"timeout_ms,omitempty"`
}

// ClientPerformResult contains the result of [Conn.ClientPerform].
type ClientPerformResult struct {
	// What the client's action returned. Left out if it returned null, as most actions do.
	Result json.RawMessage `json:"result,omitempty"`
	// The client that performed the action. It is always the client that client_id named.
	PerformedBy string `json:"performed_by"`
}

// ClientPerformReply contains the result and event sequence from [Conn.ClientPerform].
type ClientPerformReply struct {
	Result ClientPerformResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ClientReplyArgs contains arguments for [Conn.ClientReply].
type ClientReplyArgs struct {
	// The call_id of the event you're answering.
	// Required.
	CallID string `json:"call_id"`
	// The call's result, what the action returned, or the prompt's answer. For a call or action with
	// no output, use null. For a prompt, send a prompt result: text, ids, or cancelled. Set this or
	// error, not both.
	Result any `json:"result,omitempty"`
	// Why the call failed, the action wasn't performed, or the prompt couldn't be shown. Set this or
	// result, not both.
	Error *ClientReplyArgsError `json:"error,omitempty"`
}

type ClientReplyArgsError struct {
	// The kind of failure, as an error code such as not_found, refused, or internal.
	// Required.
	Code string `json:"code"`
	// What went wrong, written for people. In client.reply, a message longer than 4096 bytes is
	// shortened and ends with an ellipsis.
	// Required.
	Message string `json:"message"`
}

// ClientSetLabelArgs contains arguments for [Conn.ClientSetLabel].
type ClientSetLabelArgs struct {
	// The label to set, such as studio. An empty string removes it. At most 64 bytes, with no control
	// characters.
	// Required.
	Label string `json:"label"`
}

// ClientSetScriptArgs contains arguments for [Conn.ClientSetScript].
type ClientSetScriptArgs struct {
	// Every Lua source to load, run in order. They replace all the scripts loaded before. An empty
	// list unloads them.
	// Required.
	Scripts []ClientSetScriptArgsScriptItem `json:"scripts"`
}

type ClientSetScriptArgsScriptItem struct {
	// A file name to show in error messages and diagnostics, such as init.lua.
	Name *string `json:"name,omitempty"`
	// The Lua code.
	// Required.
	Source string `json:"source"`
}

// ClientSetScriptResult contains the result of [Conn.ClientSetScript].
type ClientSetScriptResult struct {
	// The single keys the scripts bind to Lua functions. A key sent alone reaches the scripts only if
	// it's listed here and pressed or repeating. Key sequences aren't listed.
	Bindings []string `json:"bindings,omitempty"`
	// Never sent by this server. If an older server sends true, send every key to client.key, not only
	// those in bindings.
	AllKeys *bool `json:"all_keys,omitempty"`
	// Problems in the scripts, written to show the user. The server skips each line it can't carry out
	// and loads the rest.
	Diagnostics []ClientKeymapResultDiagnosticItem `json:"diagnostics,omitempty"`
}

// ClientSetScriptReply contains the result and event sequence from [Conn.ClientSetScript].
type ClientSetScriptReply struct {
	Result ClientSetScriptResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ClientUndoCloseResult contains the result of [Conn.ClientUndoClose].
type ClientUndoCloseResult struct {
	// The session that holds what came back, or the session that came back. It may not be the session
	// the client is showing.
	SessionID *string `json:"session_id,omitempty"`
	// The window that holds the reopened block, or the reopened window. It is that session's active
	// window. For a session that came back, it is the session's active window, and is left out if the
	// session has none.
	WindowID *string `json:"window_id,omitempty"`
	// The reopened block, or the focused block of the reopened window. For a session that came back,
	// it is the focused block of its active window. Left out if that window has no focused block.
	BlockID *string `json:"block_id,omitempty"`
}

// ClientUndoCloseReply contains the result and event sequence from [Conn.ClientUndoClose].
type ClientUndoCloseReply struct {
	Result ClientUndoCloseResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// DataConnectArgs contains arguments for [Conn.DataConnect].
type DataConnectArgs struct {
	// The session that holds the block. The connection must be attached to it with session.attach or
	// session.bootstrap.
	// Required.
	SessionID string `json:"session_id"`
	// The block that provides the data.
	// Required.
	BlockID string `json:"block_id"`
	// Which of the block's data sources to open, such as terminal.
	// Required.
	DataRefID string `json:"data_ref_id"`
	// The subprotocol the data connection will use, such as rex.data.terminal.v1. If set, the ticket
	// works only on a connection that uses it.
	Subprotocol *string `json:"subprotocol,omitempty"`
	// The channel nonce the data connection will have, as a decimal number from 1 to
	// 18446744073709551615. Leave it out and the server picks one. A server that passes the stream on
	// to a client of its own sends that client's nonce.
	ChannelNonce *string `json:"channel_nonce,omitempty"`
}

// DataConnectResult contains the result of [Conn.DataConnect].
type DataConnectResult struct {
	// A single-use ticket to send in the HELLO message that opens the data connection. Only a data
	// connection from the same user can use it.
	Ticket string `json:"ticket"`
	// How long the ticket stays valid after the server issues it, in milliseconds.
	ExpiresInMs int64 `json:"expires_in_ms"`
}

// DataConnectReply contains the result and event sequence from [Conn.DataConnect].
type DataConnectReply struct {
	Result DataConnectResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// FocusHistoryReverseArgs contains arguments for [Conn.FocusHistoryReverse].
type FocusHistoryReverseArgs struct {
	// Only go back to a block in this session. The client must be attached to it.
	SessionID *string `json:"session_id,omitempty"`
	// Only go back to a block in another session than this one.
	NotSessionID *string `json:"not_session_id,omitempty"`
	// Only go back to a block in this window.
	WindowID *string `json:"window_id,omitempty"`
	// Only go back to a block in another window than this one.
	NotWindowID *string `json:"not_window_id,omitempty"`
	// The cursor from an earlier result, to keep stepping back from where that call stopped. Leave it
	// out to start from where focus is now.
	Cursor *int64 `json:"cursor,omitempty"`
}

// FocusHistoryReverseResult contains the result of [Conn.FocusHistoryReverse].
type FocusHistoryReverseResult struct {
	// Whether the call moved focus. False means no place the request allows was left to go back to,
	// and the other fields are left out.
	Reversed bool `json:"reversed"`
	// Pass this as cursor in the next call to keep stepping back.
	Cursor *int64 `json:"cursor,omitempty"`
	// The session that holds the block focus moved to. It may not be the session the client is
	// showing.
	SessionID *string `json:"session_id,omitempty"`
	// The window that holds the block focus moved to. It is that session's active window.
	WindowID *string `json:"window_id,omitempty"`
	// The block focus moved to.
	BlockID *string `json:"block_id,omitempty"`
}

// FocusHistoryReverseReply contains the result and event sequence from [Conn.FocusHistoryReverse].
type FocusHistoryReverseReply struct {
	Result FocusHistoryReverseResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// HostsListResult contains the result of [Conn.HostsList].
type HostsListResult struct {
	// Every host in the list, sorted by label, ignoring case, then by id. An empty list when there are
	// no hosts.
	Hosts []HostsListResultHostItem `json:"hosts"`
	// Identifies this version of the list. hosts.put, hosts.remove, and the hosts_changed event report
	// the same hash for the same list.
	Hash string `json:"hash"`
	// Warnings about the hosts declared in the configuration file. Left out when there are none. The
	// hash doesn't cover them.
	Diagnostics []ClientKeymapResultDiagnosticItem `json:"diagnostics,omitempty"`
}

type HostsListResultHostItem struct {
	// The host's ID, such as host:<uuid>, chosen by the device that adds the host. If hosts.put leaves
	// it out, the server creates one.
	ID *string `json:"id,omitempty"`
	// The name you connect to the host by, such as studio. Unique in the list, ignoring case, and at
	// most 64 characters.
	Label string `json:"label"`
	// The addresses that reach the host, in the order to try them, such as studio.tail1234.ts.net or
	// unix:///tmp/rex.sock. Each takes a form the -S option of rex accepts. A socket path works only
	// on a device where the path exists, such as the local end of an ssh -L forward.
	Endpoints []string `json:"endpoints"`
	// The name of an icon for clients to show next to the label. Rex doesn't interpret it.
	Icon *string `json:"icon,omitempty"`
	// The host_id that the host's server.status reported when the host was added, if known. Compare it
	// with a server's host_id to tell whether this host is that server.
	HostID *string `json:"host_id,omitempty"`
	// The device or client that added the host. For display only.
	AddedFrom *string `json:"added_from,omitempty"`
	// When the host last changed, as an RFC 3339 timestamp. The server sets it and ignores any value a
	// client sends.
	UpdatedAt *string `json:"updated_at,omitempty"`
	// Where the configuration file declares the host, such as init.lua:12. Left out for a host added
	// with hosts.put. The server sets it.
	Source *string `json:"source,omitempty"`
}

// HostsListReply contains the result and event sequence from [Conn.HostsList].
type HostsListReply struct {
	Result HostsListResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// HostsPutArgs contains arguments for [Conn.HostsPut].
type HostsPutArgs struct {
	// The host to add, or to store in place of the host with the same id.
	// Required.
	Host HostsPutArgsHost `json:"host"`
}

type HostsPutArgsHost struct {
	// The host's ID, such as host:<uuid>, chosen by the device that adds the host. If hosts.put leaves
	// it out, the server creates one.
	ID *string `json:"id,omitempty"`
	// The name you connect to the host by, such as studio. Unique in the list, ignoring case, and at
	// most 64 characters.
	// Required.
	Label string `json:"label"`
	// The addresses that reach the host, in the order to try them, such as studio.tail1234.ts.net or
	// unix:///tmp/rex.sock. Each takes a form the -S option of rex accepts. A socket path works only
	// on a device where the path exists, such as the local end of an ssh -L forward.
	// Required.
	Endpoints []string `json:"endpoints"`
	// The name of an icon for clients to show next to the label. Rex doesn't interpret it.
	Icon *string `json:"icon,omitempty"`
	// The host_id that the host's server.status reported when the host was added, if known. Compare it
	// with a server's host_id to tell whether this host is that server.
	HostID *string `json:"host_id,omitempty"`
	// The device or client that added the host. For display only.
	AddedFrom *string `json:"added_from,omitempty"`
	// When the host last changed, as an RFC 3339 timestamp. The server sets it and ignores any value a
	// client sends.
	UpdatedAt *string `json:"updated_at,omitempty"`
	// Where the configuration file declares the host, such as init.lua:12. Left out for a host added
	// with hosts.put. The server sets it.
	Source *string `json:"source,omitempty"`
}

// HostsPutResult contains the result of [Conn.HostsPut].
type HostsPutResult struct {
	// The host as the server stored it, with its id and updated_at. It has the same fields as `host`
	// in the arguments.
	Host HostsListResultHostItem `json:"host"`
	// Identifies the list after the call, the same way hosts.list does.
	Hash string `json:"hash"`
}

// HostsPutReply contains the result and event sequence from [Conn.HostsPut].
type HostsPutReply struct {
	Result HostsPutResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// HostsRemoveArgs contains arguments for [Conn.HostsRemove].
type HostsRemoveArgs struct {
	// The host to remove.
	// Required.
	ID string `json:"id"`
}

// HostsRemoveResult contains the result of [Conn.HostsRemove].
type HostsRemoveResult struct {
	// True if the host was in the list before the call and isn't now. False if there was nothing to
	// remove.
	Removed bool `json:"removed"`
	// Identifies the list after the call, the same way hosts.list does.
	Hash string `json:"hash"`
}

// HostsRemoveReply contains the result and event sequence from [Conn.HostsRemove].
type HostsRemoveReply struct {
	Result HostsRemoveResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerAppleGrantFileAccessArgs contains arguments for [Conn.ServerAppleGrantFileAccess].
type ServerAppleGrantFileAccessArgs struct {
	// The files to make readable, in the order they were dropped or pasted. At most 256.
	// Required.
	Files []ServerAppleGrantFileAccessArgsFileItem `json:"files"`
}

type ServerAppleGrantFileAccessArgsFileItem struct {
	// The file's absolute path. If it names a directory, access covers everything inside it.
	// Required.
	Path string `json:"path"`
	// A macOS sandbox extension token for path, which the app gets from sandbox_extension_issue_file.
	// The server uses it only if it can't already open path.
	Token *string `json:"token,omitempty"`
}

// ServerAppleGrantFileAccessResult contains the result of [Conn.ServerAppleGrantFileAccess].
type ServerAppleGrantFileAccessResult struct {
	// One result for each requested file, in the same order as the request.
	Files []ServerAppleGrantFileAccessResultFileItem `json:"files"`
}

type ServerAppleGrantFileAccessResultFileItem struct {
	// The requested path, unchanged.
	Path string `json:"path"`
	// 'readable' if the server could already open the file, 'granted' if it can now because it used
	// the token, or 'denied' if it still can't. Treat a value you don't know as 'denied'.
	Access string `json:"access"`
	// Why access was denied, written for a log. The wording can change, so check access instead.
	Message *string `json:"message,omitempty"`
}

// ServerAppleGrantFileAccessReply contains the result and event sequence from [Conn.ServerAppleGrantFileAccess].
type ServerAppleGrantFileAccessReply struct {
	Result ServerAppleGrantFileAccessResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerApplePrivacyStatusResult contains the result of [Conn.ServerApplePrivacyStatus].
type ServerApplePrivacyStatusResult struct {
	// One entry for each privacy service the server knows. Empty when the server can't read privacy
	// decisions, for example when it doesn't run on macOS.
	Services []ServerApplePrivacyStatusResultServiceItem `json:"services"`
	// The executable macOS holds responsible for the server. Privacy decisions belong to the app that
	// contains it. Left out when the server can't tell.
	ResponsiblePath *string `json:"responsible_path,omitempty"`
}

type ServerApplePrivacyStatusResultServiceItem struct {
	// The protected resource. Later versions of Rex may add services, so skip one you don't know.
	Service string `json:"service"`
	// 'granted' if the server may use the resource, 'denied' if the person turned it off or has not
	// turned it on, 'not_determined' if the person has not been asked yet, or 'unknown' if the server
	// could not tell. Treat a value you don't know as 'unknown'.
	Status string `json:"status"`
}

// ServerApplePrivacyStatusReply contains the result and event sequence from [Conn.ServerApplePrivacyStatus].
type ServerApplePrivacyStatusReply struct {
	Result ServerApplePrivacyStatusResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerConfigReloadResult contains the result of [Conn.ServerConfigReload].
type ServerConfigReloadResult struct {
	// How many times the server has loaded its configuration file since it started, counting this
	// load. It goes up on every load, even one that fails.
	Generation int64 `json:"generation"`
	// Problems found in the configuration file, written for people to read. Empty when there are none.
	Diagnostics []ClientKeymapResultDiagnosticItem `json:"diagnostics"`
}

// ServerConfigReloadReply contains the result and event sequence from [Conn.ServerConfigReload].
type ServerConfigReloadReply struct {
	Result ServerConfigReloadResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerPairingCloseResult contains the result of [Conn.ServerPairingClose].
type ServerPairingCloseResult struct {
	// The pairing status after the call.
	Pairing ServerPairingCloseResultPairing `json:"pairing"`
}

type ServerPairingCloseResultPairing struct {
	// 'off' (no device is paired and no pairing window is open), 'starting' (coming online), or 'on'
	// (paired devices can connect). Treat a value you don't know as 'starting'.
	State string `json:"state"`
	// Why pairing couldn't come online, such as no network. Left out when there is no problem.
	Error *string `json:"error,omitempty"`
	// Until when a new device can ask to pair, as an RFC 3339 timestamp. Left out when no new device
	// can. Allowing a device closes the window early.
	OpenUntil *string `json:"open_until,omitempty"`
	// The device that has asked to pair and is waiting for an answer. Left out when no device is
	// waiting. Answer it with server.pairing.confirm or server.pairing.reject.
	Request *ServerPairingCloseResultPairingRequest `json:"request,omitempty"`
	// The paired devices, oldest first. Left out when there are none.
	Devices []ServerPairingCloseResultPairingDeviceItem `json:"devices,omitempty"`
}

type ServerPairingCloseResultPairingRequest struct {
	// Identifies the device that asked, such as nodekey:2de6…. Pass it to server.pairing.confirm or
	// server.pairing.reject.
	DeviceID string `json:"device_id"`
	// What the device calls itself, such as Jack's iPhone. The device chose it, so it proves nothing.
	// Left out when the device gave none.
	Name *string `json:"name,omitempty"`
	// Six digits that the device also shows. Confirm only if the device in hand shows the same code.
	Code string `json:"code"`
	// When the device asked, as an RFC 3339 timestamp.
	RequestedAt string `json:"requested_at"`
}

type ServerPairingCloseResultPairingDeviceItem struct {
	// Identifies the device, such as nodekey:7a10…. Pass it to server.pairing.remove.
	ID string `json:"id"`
	// What the device called itself when it paired, such as Jack's iPhone. Left out when the device
	// gave none.
	Name *string `json:"name,omitempty"`
	// When the device paired, as an RFC 3339 timestamp. Left out when the server didn't record it.
	PairedAt *string `json:"paired_at,omitempty"`
	// True while the device has a connection to the server open. Left out when it has none.
	Connected *bool `json:"connected,omitempty"`
}

// ServerPairingCloseReply contains the result and event sequence from [Conn.ServerPairingClose].
type ServerPairingCloseReply struct {
	Result ServerPairingCloseResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerPairingConfirmArgs contains arguments for [Conn.ServerPairingConfirm].
type ServerPairingConfirmArgs struct {
	// The device_id of the request to confirm, from the pairing status.
	// Required.
	DeviceID string `json:"device_id"`
}

// ServerPairingConfirmResult contains the result of [Conn.ServerPairingConfirm].
type ServerPairingConfirmResult struct {
	// The pairing status after the call.
	Pairing ServerPairingCloseResultPairing `json:"pairing"`
}

// ServerPairingConfirmReply contains the result and event sequence from [Conn.ServerPairingConfirm].
type ServerPairingConfirmReply struct {
	Result ServerPairingConfirmResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerPairingOpenArgs contains arguments for [Conn.ServerPairingOpen].
type ServerPairingOpenArgs struct {
	// What the link calls this server, such as Studio. The device saves the server under this name. If
	// left out, the server uses the machine's host name. Longer than 64 bytes is cut.
	Name *string `json:"name,omitempty"`
}

// ServerPairingOpenResult contains the result of [Conn.ServerPairingOpen].
type ServerPairingOpenResult struct {
	// The pairing status after the call.
	Pairing ServerPairingCloseResultPairing `json:"pairing"`
	// The pairing link, such as rex://pair?a=…&n=Studio&t=…. Show it as a QR code or copy it to the
	// new device. Every call returns a new link, and a device can use it to ask to pair only until
	// pairing.open_until. Don't log it.
	Link string `json:"link"`
}

// ServerPairingOpenReply contains the result and event sequence from [Conn.ServerPairingOpen].
type ServerPairingOpenReply struct {
	Result ServerPairingOpenResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerPairingRejectArgs contains arguments for [Conn.ServerPairingReject].
type ServerPairingRejectArgs struct {
	// The device_id of the request to reject, from the pairing status.
	// Required.
	DeviceID string `json:"device_id"`
}

// ServerPairingRejectResult contains the result of [Conn.ServerPairingReject].
type ServerPairingRejectResult struct {
	// The pairing status after the call.
	Pairing ServerPairingCloseResultPairing `json:"pairing"`
}

// ServerPairingRejectReply contains the result and event sequence from [Conn.ServerPairingReject].
type ServerPairingRejectReply struct {
	Result ServerPairingRejectResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerPairingRemoveArgs contains arguments for [Conn.ServerPairingRemove].
type ServerPairingRemoveArgs struct {
	// The id of the device to unpair, from the pairing status.
	// Required.
	DeviceID string `json:"device_id"`
}

// ServerPairingRemoveResult contains the result of [Conn.ServerPairingRemove].
type ServerPairingRemoveResult struct {
	// The pairing status after the call.
	Pairing ServerPairingCloseResultPairing `json:"pairing"`
}

// ServerPairingRemoveReply contains the result and event sequence from [Conn.ServerPairingRemove].
type ServerPairingRemoveReply struct {
	Result ServerPairingRemoveResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerPluginRestartArgs contains arguments for [Conn.ServerPluginRestart].
type ServerPluginRestartArgs struct {
	// The plugin's name, as server.status lists it in plugins.
	// Required.
	Name string `json:"name"`
}

// ServerStatusResult contains the result of [Conn.ServerStatus].
type ServerStatusResult struct {
	// The server's process ID.
	PID int64 `json:"pid"`
	// A random ID for this run of the server. A new value means a new server process, even if pid is
	// the same.
	InstanceID string `json:"instance_id"`
	// Identifies the machine and account the server runs as. Servers that see the same files report
	// the same value. Left out when the server has no state directory.
	HostID *string `json:"host_id,omitempty"`
	// When the server started, as an RFC 3339 timestamp.
	StartedAt string `json:"started_at"`
	// True if the server stops on its own soon after its last session and last connection close.
	ExitEmpty bool `json:"exit_empty"`
	// How many sessions the server has.
	SessionCount int64 `json:"session_count"`
	// The status of built-in Tailscale. Present only when the server can run it.
	Tailscale *ServerStatusResultTailscale `json:"tailscale,omitempty"`
	// The status of pairing: whether paired devices can reach the server, a device that is asking to
	// pair, and the paired devices. Present only when the server can pair and the caller connected
	// through the server's Unix socket or named pipe, where pairing is managed.
	Pairing *ServerPairingCloseResultPairing `json:"pairing,omitempty"`
	// The newest revision of the API the server supports. Left out when it is 0.
	APIRevision *int64 `json:"api_revision,omitempty"`
	// The oldest revision of the API the server supports. Left out when it is 0.
	APIMinRevision *int64 `json:"api_min_revision,omitempty"`
	// The configuration file the server loaded most recently. Always present, even when there is no
	// file.
	Config ServerStatusResultConfig `json:"config"`
	// Each endpoint the server accepts connections on, primary first. Servers older than API revision
	// 12 leave it out. Doesn't include built-in Tailscale, which the tailscale member describes.
	Listeners []ServerStatusResultListenerItem `json:"listeners,omitempty"`
	// The device policy of the server's machine: who manages it, which remote features it turns off
	// and why, and whether the server must restart to apply it. Left out when there is no policy. A
	// server that leaves it out for that reason lists the device_policy feature in its welcome.
	DevicePolicy *ServerStatusResultDevicePolicy `json:"device_policy,omitempty"`
	// Each block plugin the server runs, in the order the configuration file declares them, then each
	// removed plugin that still has blocks. Left out when there are none.
	Plugins []ServerStatusResultPluginItem `json:"plugins,omitempty"`
	// Identifies this version of plugins. It starts at zero when the server starts and goes up each
	// time plugins changes. If a plugins_changed event carries a higher number, call server.status
	// again. Left out when it is zero.
	PluginsGeneration *int64 `json:"plugins_generation,omitempty"`
}

type ServerStatusResultTailscale struct {
	// A message for a person. While disabled: why Tailscale is off when nobody turned it off, such as
	// a security tool that blocked it. The next enable clears it. While starting: what the start is
	// waiting for, such as someone to approve the program that runs Tailscale. It clears by itself.
	Error *string `json:"error,omitempty"`
	// 'disabled' (off), 'starting', 'needs_login' (see auth_url), 'needs_machine_approval' (a tailnet
	// admin must approve the device), or 'running' (on the tailnet). Treat a value you don't know as
	// 'starting'.
	State string `json:"state"`
	// The device's MagicDNS name, such as rex.tail1234.ts.net. Left out until known.
	DnsName *string `json:"dns_name,omitempty"`
	// The link to open to sign the device in to Tailscale. Present while state is needs_login, once
	// Tailscale has made the link.
	AuthURL *string `json:"auth_url,omitempty"`
	// The Tailscale account that signed the device in. Left out until Tailscale reports it.
	Account *ServerStatusResultTailscaleAccount `json:"account,omitempty"`
	// The tailnet's display name, or its domain if it has none. Left out until known.
	TailnetName *string `json:"tailnet_name,omitempty"`
	// True if anyone your tailnet's access rules allow may connect. False lets in only the Tailscale
	// user who signed the device in.
	AllowTailnetMembers bool `json:"allow_tailnet_members"`
	// The Tailscale tags the device has, such as tag:rex. A tagged device has no owner. Left out when
	// it has none.
	Tags []string `json:"tags,omitempty"`
	// The state of the device's HTTPS listener. Left out while built-in Tailscale is off, and by older
	// servers.
	Https *ServerStatusResultTailscaleHttps `json:"https,omitempty"`
	// The control server the device uses, such as a Headscale server. Left out for Tailscale's own,
	// while built-in Tailscale is off, and by older servers.
	ControlURL *string `json:"control_url,omitempty"`
	// True if commands and apps on the server's machine may connect to tailnet devices through the
	// device. Left out when that's off, while built-in Tailscale is off, and by older servers.
	Outbound *bool `json:"outbound,omitempty"`
}

type ServerStatusResultTailscaleAccount struct {
	// The Tailscale login name, usually an email address. For display only, because it can change.
	LoginName string `json:"login_name"`
}

type ServerStatusResultTailscaleHttps struct {
	// 'pending' until the HTTPS listener is ready, then 'available'. The server is reachable over the
	// tailnet only when available. Treat a value you don't know as 'pending'.
	State string `json:"state"`
	// The server's address on the tailnet, such as https://rex.tail1234.ts.net. Present once HTTPS is
	// available and the device's name is known.
	URL *string `json:"url,omitempty"`
}

type ServerStatusResultConfig struct {
	// How many times the server has loaded its configuration file since it started, counting from 1.
	// It goes up on every load, even one that fails.
	Generation int64 `json:"generation"`
	// Identifies the keymap the configuration produced in this load, as a SHA-256 in lowercase
	// hexadecimal. A load that produces the same keymap has the same hash. Empty if there's no file.
	Hash string `json:"hash"`
}

type ServerStatusResultListenerItem struct {
	// The endpoint the listener was configured with, such as unix:///run/rex.sock, 127.0.0.1:7297, or
	// tailnet://:7297.
	Endpoint string `json:"endpoint"`
	// The addresses the listener is bound to, such as a socket path or 127.0.0.1:54321. They show the
	// port that an endpoint like 127.0.0.1:0 got. Left out when the server can't tell.
	Addresses []string `json:"addresses,omitempty"`
	// How the listener identifies its callers: 'unix', 'named_pipe', 'tcp', or 'tailscale'. Show a
	// value you don't know as it is.
	Transport string `json:"transport"`
	// Which callers the listener lets in: 'peer_credentials', 'anonymous', 'tailscale_owner',
	// 'tailscale_identified', or 'login_server'. Left out when the server can't tell. Show a value you
	// don't know as it is.
	Admission *string `json:"admission,omitempty"`
	// True for the server's primary endpoint, where commands such as rex server status and rex server
	// stop look for the server. Left out for the other listeners.
	Primary *bool `json:"primary,omitempty"`
}

type ServerStatusResultDevicePolicy struct {
	// True if the machine has a device policy. False only when the policy was removed after the server
	// started and disabled still lists what it turned off then.
	Managed bool `json:"managed"`
	// The organization that manages the machine, such as Example Corp. For display only. Left out when
	// the policy doesn't name one.
	ManagedBy *string `json:"managed_by,omitempty"`
	// The oldest Rex version that may use remote features. An older Rex has all of them turned off.
	// Left out when the policy sets none.
	MinimumVersion *string `json:"minimum_version,omitempty"`
	// True if a policy exists that the server can't trust, such as one that other users can write or
	// that isn't valid. Every remote feature is then off. Left out when false.
	Untrusted *bool `json:"untrusted,omitempty"`
	// Whether the policy allows remote access at all. When it doesn't, tailscale, anonymous, and
	// pairing are off too.
	RemoteAccess ServerStatusResultDevicePolicyRemoteAccess `json:"remote_access"`
	// Whether the policy allows built-in Tailscale and tailnet listeners. It has the same fields as
	// `device_policy.remote_access`.
	Tailscale ServerStatusResultDevicePolicyRemoteAccess `json:"tailscale"`
	// Whether the policy allows listeners that let in anyone who can connect, such as TCP listeners
	// started with --allow-anonymous. It has the same fields as `device_policy.remote_access`.
	Anonymous ServerStatusResultDevicePolicyRemoteAccess `json:"anonymous"`
	// Whether the policy allows pairing devices with the server. It has the same fields as
	// `device_policy.remote_access`.
	Pairing ServerStatusResultDevicePolicyRemoteAccess `json:"pairing"`
	// Which browser origin patterns the server may allow.
	WebsocketOrigins ServerStatusResultDevicePolicyWebsocketOrigins `json:"websocket_origins"`
	// Each place the server looked for a policy, in the order it read them.
	Stores []ServerStatusResultDevicePolicyStoreItem `json:"stores,omitempty"`
	// Problems that don't change what the policy allows, such as a key this version of Rex doesn't
	// know. Show them as they are. Left out when there are none.
	Warnings []string `json:"warnings,omitempty"`
	// What the server was asked to serve when it started but didn't, because of the policy, such as a
	// listener or an origin pattern. It doesn't change while the server runs. Left out when there is
	// nothing.
	Disabled []ServerStatusResultDevicePolicyDisabledItem `json:"disabled,omitempty"`
	// What the server still serves that the policy now turns off. The server turns these off only when
	// it restarts. Left out when no restart is needed. It has the same fields as
	// `device_policy.disabled`.
	RestartRequired []ServerStatusResultDevicePolicyDisabledItem `json:"restart_required,omitempty"`
}

type ServerStatusResultDevicePolicyRemoteAccess struct {
	// True if the user may turn the feature on.
	Allowed bool `json:"allowed"`
	// Why the feature is off: 'key' (a policy key turns it off), 'untrusted' (a policy can't be
	// trusted), or 'minimum_version' (this Rex is older than the policy allows). Left out when
	// allowed. Show a value you don't know as it is.
	Cause *string `json:"cause,omitempty"`
	// The policy key that turned the feature off, such as allow_pairing or allow_remote_access.
	// Present when cause is 'key'.
	Key *string `json:"key,omitempty"`
	// Where the policy that turned the feature off is stored, such as a file path. Sent only to
	// callers on the server's Unix socket or named pipe.
	Store *string `json:"store,omitempty"`
	// A sentence that says why the feature is off, to show to a person. Left out when allowed.
	Reason *string `json:"reason,omitempty"`
}

type ServerStatusResultDevicePolicyWebsocketOrigins struct {
	// True if the policy allows every browser origin pattern.
	Any bool `json:"any"`
	// The only origin patterns the server may allow. Present, possibly empty, when any is false. An
	// empty list allows none.
	Patterns []string `json:"patterns,omitempty"`
	// Why origins are limited, as in a rule. Left out when any is true.
	Cause *string `json:"cause,omitempty"`
	// Where the policy that limits origins is stored. Sent only to callers on the server's Unix socket
	// or named pipe.
	Store *string `json:"store,omitempty"`
	// A sentence that says why origins are limited. Left out when any is true.
	Reason *string `json:"reason,omitempty"`
}

type ServerStatusResultDevicePolicyStoreItem struct {
	// The kind of store: 'file', 'profile' (a macOS configuration profile), or 'registry' (the Windows
	// registry). Show a value you don't know as it is.
	Kind string `json:"kind"`
	// Where the store is, such as a file path. Sent only to callers on the server's Unix socket or
	// named pipe.
	Location *string `json:"location,omitempty"`
	// What the store holds: 'absent' (no policy), 'valid', or 'untrusted'. Treat a value you don't
	// know as 'untrusted'.
	State string `json:"state"`
	// Whom a configuration profile applies to: 'system' (the whole Mac) or 'user' (the account the
	// server runs as). Left out when the store has no scope or the server can't tell.
	Scope *string `json:"scope,omitempty"`
	// What is wrong with an untrusted store and how to fix it. Sent only to callers on the server's
	// Unix socket or named pipe.
	Error *string `json:"error,omitempty"`
}

type ServerStatusResultDevicePolicyDisabledItem struct {
	// The policy key that governs the item, such as allow_anonymous or websocket_origins.
	Setting string `json:"setting"`
	// What the item is, such as an endpoint, a flag like --tailscale, or an origin pattern.
	Name string `json:"name"`
	// Where the request for the item came from, such as --extra-listen or --websocket-origin-pattern.
	Source *string `json:"source,omitempty"`
	// Why the item is off, as in a rule.
	Cause *string `json:"cause,omitempty"`
	// The policy key that turned the item off. Present when cause is 'key'.
	Key *string `json:"key,omitempty"`
	// Where the policy that turned the item off is stored. Sent only to callers on the server's Unix
	// socket or named pipe.
	Store *string `json:"store,omitempty"`
	// A sentence that says why the item is off, to show to a person.
	Reason *string `json:"reason,omitempty"`
}

type ServerStatusResultPluginItem struct {
	// The plugin's name, as rex.plugin declares it in the configuration file.
	Name string `json:"name"`
	// Why the plugin can't run blocks right now, in the same words as its creators' and blocks'
	// availability, such as plugin_crashed with the time of the next start. Left out while the plugin
	// runs.
	Availability *BlockCreatorListResultCreatorItemAvailability `json:"availability,omitempty"`
	// The process ID of the plugin's program. Left out while no process runs.
	PID *int64 `json:"pid,omitempty"`
	// The version the plugin reported when it last started. The text comes from the plugin. One line
	// of at most 256 bytes. Left out until the plugin has started once.
	Version *string `json:"version,omitempty"`
	// How many times the server started the plugin again after its first start, for any reason. Left
	// out when zero.
	Restarts *int64 `json:"restarts,omitempty"`
	// The most recent problem with the plugin, such as a crash. Kept after the plugin runs again. Left
	// out if nothing has gone wrong.
	LastError *ServerStatusResultPluginItemLastError `json:"last_error,omitempty"`
	// The names of the plugin's block creators that sessions can use, sorted. Left out when there are
	// none.
	Creators []string `json:"creators,omitempty"`
	// True if the plugin's program changed on disk since the plugin started. The new version runs
	// after the next restart. Left out when false.
	UpdatePending *bool `json:"update_pending,omitempty"`
}

type ServerStatusResultPluginItemLastError struct {
	// The problem, in a sentence the server writes, such as 'the plugin crashed (exit status 1)'.
	// Never contains text from the plugin.
	Message string `json:"message"`
	// The plugin's own explanation, such as why it rejected its settings. The text comes from the
	// plugin. One line of at most 256 bytes. Left out when the plugin gave none.
	PluginMessage *string `json:"plugin_message,omitempty"`
	// When the problem happened, as an RFC 3339 timestamp.
	At *string `json:"at,omitempty"`
}

// ServerStatusReply contains the result and event sequence from [Conn.ServerStatus].
type ServerStatusReply struct {
	Result ServerStatusResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerStopArgs contains arguments for [Conn.ServerStop].
type ServerStopArgs struct {
	// Stop only if the server has no sessions and no other client is connected. A server that is in
	// use refuses with conflict and keeps running.
	IfIdle *bool `json:"if_idle,omitempty"`
}

// ServerTailscaleDisableResult contains the result of [Conn.ServerTailscaleDisable].
type ServerTailscaleDisableResult struct {
	// The status of built-in Tailscale after the call.
	Tailscale ServerStatusResultTailscale `json:"tailscale"`
}

// ServerTailscaleDisableReply contains the result and event sequence from [Conn.ServerTailscaleDisable].
type ServerTailscaleDisableReply struct {
	Result ServerTailscaleDisableResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerTailscaleEnableArgs contains arguments for [Conn.ServerTailscaleEnable].
type ServerTailscaleEnableArgs struct {
	// The device name to use if this call starts the device, such as studio. If left out, the server
	// uses its configured name, or rex.
	Hostname *string `json:"hostname,omitempty"`
	// True lets in anyone your tailnet's access rules allow. False lets in only the Tailscale user who
	// signed the device in. Applies on every call, even when the device is already on.
	// Required.
	AllowTailnetMembers bool `json:"allow_tailnet_members"`
	// A Tailscale auth key that signs the device in without a browser. Used only when this call starts
	// the device. Never logged or saved.
	AuthKey *string `json:"auth_key,omitempty"`
	// Tailscale tags, such as tag:rex, for the device to sign in with. Used only when this call starts
	// the device. Needs allow_tailnet_members set to true.
	AdvertiseTags []string `json:"advertise_tags,omitzero"`
	// The control server to sign in with if this call starts the device, such as
	// https://headscale.example.com. If left out, the server uses its configured control server, or
	// Tailscale's own.
	ControlURL *string `json:"control_url,omitempty"`
	// True lets commands and apps on the server's machine connect to tailnet devices through the
	// device, so the machine needs no Tailscale app. Off unless asked for. Applies on every call, even
	// when the device is already on.
	Outbound *bool `json:"outbound,omitempty"`
}

// ServerTailscaleEnableResult contains the result of [Conn.ServerTailscaleEnable].
type ServerTailscaleEnableResult struct {
	// The status of built-in Tailscale after the call.
	Tailscale ServerStatusResultTailscale `json:"tailscale"`
}

// ServerTailscaleEnableReply contains the result and event sequence from [Conn.ServerTailscaleEnable].
type ServerTailscaleEnableReply struct {
	Result ServerTailscaleEnableResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerTailscaleLoginResult contains the result of [Conn.ServerTailscaleLogin].
type ServerTailscaleLoginResult struct {
	// The status of built-in Tailscale after the call. auth_url holds the sign-in link if it is ready.
	Tailscale ServerStatusResultTailscale `json:"tailscale"`
}

// ServerTailscaleLoginReply contains the result and event sequence from [Conn.ServerTailscaleLogin].
type ServerTailscaleLoginReply struct {
	Result ServerTailscaleLoginResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerTailscaleLogoutResult contains the result of [Conn.ServerTailscaleLogout].
type ServerTailscaleLogoutResult struct {
	// The status of built-in Tailscale after the call.
	Tailscale ServerStatusResultTailscale `json:"tailscale"`
}

// ServerTailscaleLogoutReply contains the result and event sequence from [Conn.ServerTailscaleLogout].
type ServerTailscaleLogoutReply struct {
	Result ServerTailscaleLogoutResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerTailscaleRenameArgs contains arguments for [Conn.ServerTailscaleRename].
type ServerTailscaleRenameArgs struct {
	// The new device name, such as studio: 1 to 63 ASCII letters, digits, and hyphens, not starting or
	// ending with a hyphen.
	// Required.
	Hostname string `json:"hostname"`
}

// ServerTailscaleRenameResult contains the result of [Conn.ServerTailscaleRename].
type ServerTailscaleRenameResult struct {
	// The status of built-in Tailscale after the call. dns_name may still show the old name.
	Tailscale ServerStatusResultTailscale `json:"tailscale"`
}

// ServerTailscaleRenameReply contains the result and event sequence from [Conn.ServerTailscaleRename].
type ServerTailscaleRenameReply struct {
	Result ServerTailscaleRenameResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerVersionResult contains the result of [Conn.ServerVersion].
type ServerVersionResult struct {
	// The version of Rex the server runs, as rex version prints it, such as 1.2.0-snapshot.214.
	RexVersion string `json:"rex_version"`
	// The operating system and CPU the server was built for, such as darwin_arm64 or linux_amd64.
	Platform string `json:"platform"`
	// The Git commit the server was built from. Left out when unknown.
	Commit *string `json:"commit,omitempty"`
	// When the server was built, as an RFC 3339 timestamp. Most builds record the time of their Git
	// commit. Left out when unknown.
	BuiltAt *string `json:"built_at,omitempty"`
	// True if the server was built from source with uncommitted changes.
	Dirty bool `json:"dirty"`
	// The newest revision of the API the server supports. Left out when it is 0.
	APIRevision *int64 `json:"api_revision,omitempty"`
	// The oldest revision of the API the server supports. Left out when it is 0.
	APIMinRevision *int64 `json:"api_min_revision,omitempty"`
}

// ServerVersionReply contains the result and event sequence from [Conn.ServerVersion].
type ServerVersionReply struct {
	Result ServerVersionResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// ServerWhoamiResult contains the result of [Conn.ServerWhoami].
type ServerWhoamiResult struct {
	// How the server identified you when your connection opened.
	Principal ClientInspectResultClientPrincipal `json:"principal"`
	// The operating system account the server runs as. It can differ from your own name. Left out when
	// unknown.
	Account *string `json:"account,omitempty"`
}

// ServerWhoamiReply contains the result and event sequence from [Conn.ServerWhoami].
type ServerWhoamiReply struct {
	Result ServerWhoamiResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionAttachArgs contains arguments for [Conn.SessionAttach].
type SessionAttachArgs struct {
	// The session to attach to.
	// Required.
	SessionID string `json:"session_id"`
}

// SessionAttachResult contains the result of [Conn.SessionAttach].
type SessionAttachResult struct {
	// This connection's client ID. It's the same for every session the connection attaches to.
	ClientID string `json:"client_id"`
	// The session's view, read after the connection started receiving its events. Apply it first, then
	// the events whose seq is higher than the response's.
	View SessionViewResult `json:"view"`
}

// SessionAttachReply contains the result and event sequence from [Conn.SessionAttach].
type SessionAttachReply struct {
	Result SessionAttachResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionAttachAllArgs contains arguments for [Conn.SessionAttachAll].
type SessionAttachAllArgs struct {
	// Which events to receive. 'session' sends every session's events except block_event, plus
	// session_created, session_destroyed, session_moved, and tailscale_status_changed. 'all' also
	// sends block_event and the client events, such as client_joined.
	// See [EventScopeSession] or [EventScopeAll].
	// Required.
	EventScope string `json:"event_scope"`
}

// SessionAttachAllResult contains the result of [Conn.SessionAttachAll].
type SessionAttachAllResult struct {
	// Every session on the server when this connection started receiving events.
	Sessions []SessionAttachAllResultSessionItem `json:"sessions"`
}

type SessionAttachAllResultSessionItem struct {
	// The session's ID.
	SessionID string `json:"session_id"`
	// The session's label.
	Label string `json:"label"`
}

// SessionAttachAllReply contains the result and event sequence from [Conn.SessionAttachAll].
type SessionAttachAllReply struct {
	Result SessionAttachAllResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionBootstrapArgs contains arguments for [Conn.SessionBootstrap].
type SessionBootstrapArgs struct {
	// Which events to receive. 'session' sends every session's events except block_event, plus
	// session_created, session_destroyed, session_moved, and tailscale_status_changed. 'all' also
	// sends block_event and the client events, such as client_joined.
	// See [EventScopeSession] or [EventScopeAll].
	// Required.
	EventScope string `json:"event_scope"`
	// The session to attach to, if it exists. Otherwise the server attaches the first session it can.
	// Ignored when attach_session_ids is set.
	PreferredSessionID *string `json:"preferred_session_id,omitempty"`
	// The sessions to attach to, in order. Unknown and repeated IDs are skipped, and an empty list
	// attaches none. Leave it out to let the server pick one.
	AttachSessionIds []string `json:"attach_session_ids,omitzero"`
	// The kinds of block to issue data tickets for. The response has a ticket for each visible block
	// in an attached session that matches one. At most 8 entries.
	DataTickets []SessionBootstrapArgsDataTicketItem `json:"data_tickets,omitzero"`
}

type SessionBootstrapArgsDataTicketItem struct {
	// Issue tickets for blocks whose creator_name is this, such as com.superlogical.terminal.
	// Required.
	// Required.
	CreatorName string `json:"creator_name"`
	// Which of each block's data sources the ticket opens, such as terminal.
	// Required.
	DataRefID string `json:"data_ref_id"`
	// The subprotocol the data connection will use, such as rex.data.terminal.v1. If set, each ticket
	// works only on a connection that uses it.
	Subprotocol *string `json:"subprotocol,omitempty"`
}

// SessionBootstrapResult contains the result of [Conn.SessionBootstrap].
type SessionBootstrapResult struct {
	// This connection's client ID, the same one session.attach returns. Present even when no session
	// is attached.
	ClientID string `json:"client_id"`
	// The server's status, as server.status returns it.
	ServerStatus ServerStatusResult `json:"server_status"`
	// What session.attach_all returns: every session on the server when this connection started
	// receiving events.
	AttachAll SessionBootstrapResultAttachAll `json:"attach_all"`
	// The session the server chose and attached. Null if you sent attach_session_ids, or if no session
	// could be attached.
	SelectedSession *SessionBootstrapResultSelectedSession `json:"selected_session"`
	// The sessions attached from attach_session_ids, in the order requested. Sessions that don't exist
	// are left out, and so may be sessions that are being destroyed.
	AttachedSessions []SessionBootstrapResultAttachedSessionItem `json:"attached_sessions,omitempty"`
	// A data ticket for each visible block in the returned views that matches an entry of the
	// request's data_tickets. Call data.connect for a block that has none.
	DataTickets []SessionBootstrapResultDataTicketItem `json:"data_tickets,omitempty"`
}

type SessionBootstrapResultAttachAll struct {
	// Every session on the server when this connection started receiving events.
	Sessions []SessionAttachAllResultSessionItem `json:"sessions"`
}

type SessionBootstrapResultSelectedSession struct {
	// The session's entry from attach_all.
	Session SessionAttachAllResultSessionItem `json:"session"`
	// The session's view, read after the connection started receiving its events. Apply it first, then
	// the events whose seq is higher than the response's.
	View SessionViewResult `json:"view"`
}

type SessionBootstrapResultAttachedSessionItem struct {
	// The session's entry from attach_all.
	Session SessionAttachAllResultSessionItem `json:"session"`
	// The session's view, read after the connection started receiving its events. Apply it first, then
	// the events whose seq is higher than the response's. It has the same fields as
	// `selected_session.view`.
	View SessionViewResult `json:"view"`
}

type SessionBootstrapResultDataTicketItem struct {
	// The session that holds the block.
	SessionID string `json:"session_id"`
	// The block the ticket opens.
	BlockID string `json:"block_id"`
	// The data source the ticket opens.
	DataRefID string `json:"data_ref_id"`
	// The subprotocol the ticket is bound to. Left out if the request named none.
	Subprotocol *string `json:"subprotocol,omitempty"`
	// A single-use ticket to send in the HELLO message that opens the data connection. Only a data
	// connection from the same user can use it.
	Ticket string `json:"ticket"`
	// How long the ticket stays valid after the server issues it, in milliseconds.
	ExpiresInMs int64 `json:"expires_in_ms"`
}

// SessionBootstrapReply contains the result and event sequence from [Conn.SessionBootstrap].
type SessionBootstrapReply struct {
	Result SessionBootstrapResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionCloseLayerArgs contains arguments for [Conn.SessionCloseLayer].
type SessionCloseLayerArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The floating layer to close. Every block in it closes too.
	// Required.
	LayerID *string `json:"layer_id"`
}

// SessionCloseLayerResult contains the result of [Conn.SessionCloseLayer].
type SessionCloseLayerResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionCloseLayerReply contains the result and event sequence from [Conn.SessionCloseLayer].
type SessionCloseLayerReply struct {
	Result SessionCloseLayerResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionCloseWindowArgs contains arguments for [Conn.SessionCloseWindow].
type SessionCloseWindowArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The window to close. Leave it out to close the active window. Every block in it closes too.
	WindowID *string `json:"window_id,omitempty"`
	// How many seconds to hold the window's blocks so that the calling client can bring the window
	// back with client.undo_close. Send it when a person closed the window. Zero, or leaving it out,
	// closes at once. The server holds for at most 600 seconds, however many are asked for. It only
	// has an effect for a client attached to the session.
	UndoableForSecs *int64 `json:"undoable_for_secs,omitempty"`
}

// SessionCloseWindowResult contains the result of [Conn.SessionCloseWindow].
type SessionCloseWindowResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionCloseWindowReply contains the result and event sequence from [Conn.SessionCloseWindow].
type SessionCloseWindowReply struct {
	Result SessionCloseWindowResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionCreateArgs contains arguments for [Conn.SessionCreate].
type SessionCreateArgs struct {
	// The session's label, up to 128 characters. Leave it out to let the server choose one, such as
	// quiet-meadow.
	Label *string `json:"label,omitempty"`
	// Windows to create with the session, in order. The last one becomes the active window. If any of
	// them fails, the server creates no session.
	InitialWindows []SessionCreateArgsInitialWindowItem `json:"initial_windows,omitzero"`
	// A key of up to 128 bytes, chosen by the caller, that makes the call safe to retry. A call that
	// repeats the key of an earlier successful call to the same method by the same principal, a short
	// time later, creates nothing and returns the earlier response.
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
}

type SessionCreateArgsInitialWindowItem struct {
	// The window's label, up to 128 characters. Leave it out for a label made from the window's ID,
	// such as Window 89abcdef.
	WindowLabel *string `json:"window_label,omitempty"`
	// The blocks to create in the window and how to arrange them. Required. Each node holds either
	// block, with a flavor and optional options and label, or split, with direction, before, after,
	// and an optional ratio.
	Layout Object `json:"layout,omitzero"`
}

// SessionCreateResult contains the result of [Conn.SessionCreate].
type SessionCreateResult struct {
	// The new session's ID.
	SessionID string `json:"session_id"`
	// The windows created with the session, in the order requested.
	InitialWindows []SessionCreateResultInitialWindowItem `json:"initial_windows,omitempty"`
}

type SessionCreateResultInitialWindowItem struct {
	// The new window's ID.
	WindowID string `json:"window_id"`
	// The new blocks' IDs, in layout order: each split's before side comes ahead of its after side.
	BlockIds []string `json:"block_ids"`
	// The session's revision after the window was created.
	Revision int64 `json:"revision"`
}

// SessionCreateReply contains the result and event sequence from [Conn.SessionCreate].
type SessionCreateReply struct {
	Result SessionCreateResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionDescribeBlockArgs contains arguments for [Conn.SessionDescribeBlock].
type SessionDescribeBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The block to describe. It may be a detached block.
	// Required.
	BlockID *string `json:"block_id"`
}

// SessionDescribeBlockResult contains the result of [Conn.SessionDescribeBlock].
type SessionDescribeBlockResult struct {
	// The block, described as in session.list_blocks.
	Block SessionDescribeBlockResultBlock `json:"block"`
	// The methods and events the block provides.
	API *BlockCreatorListResultCreatorItemAPI `json:"api,omitempty"`
}

type SessionDescribeBlockResultBlock struct {
	// The block's ID.
	BlockID *string `json:"block_id"`
	// The block's label.
	Label string `json:"label"`
	// The creator that made the block, such as com.superlogical.terminal.
	CreatorName *string `json:"creator_name,omitempty"`
	// The flavor the block was made from, such as com.superlogical.terminal.shell.
	Flavor *string `json:"flavor,omitempty"`
	// Identifies the machine and account the block runs as. If it equals your local server's host_id,
	// the block sees the same files you do. Otherwise treat the block as remote.
	HostID *string `json:"host_id,omitempty"`
	// Whether the block is in a window: 'placed' or 'detached'. Treat a value you don't know as
	// 'detached'.
	Placement string `json:"placement"`
	// The window the block is in. Left out when the block is detached.
	WindowID *string `json:"window_id,omitempty"`
	// The layer the block is in, as session.view and session.set_layer_state name it. Left out when
	// the block is detached.
	LayerID *string `json:"layer_id,omitempty"`
	// The host the block runs on, as the ID of a record from hosts.list, such as host:<uuid>. It is
	// the host the block was created with. Left out when the block runs on this server.
	Host *string `json:"host,omitempty"`
	// The client that owns the block. Left out when the block has no owner.
	Owner *string `json:"owner,omitempty"`
	// Why the block can't take calls or input right now, as in session.view. Left out when the block
	// is available.
	Availability *BlockCreatorListResultCreatorItemAvailability `json:"availability,omitempty"`
	// The kinds of user interface the block presents, in the order it prefers them. 'terminal' means
	// the block serves the terminal data stream and the methods and events a terminal renderer uses,
	// so draw it as a terminal. More kinds may come later: skip a kind you don't know and use the
	// first one you do. Left out when the block presents none. A server that predates this member
	// never sends it. With such a server, decide by creator_name as before. A block may list different
	// kinds after block_availability_changed says it is available again, so read it again then.
	UI []string `json:"ui,omitempty"`
	// True if items can be dragged out of the block, as in session.view.
	Drag *bool `json:"drag,omitempty"`
	// What the block accepts when items are dropped on it, as in session.view.
	Drop []string `json:"drop,omitempty"`
}

// SessionDescribeBlockReply contains the result and event sequence from [Conn.SessionDescribeBlock].
type SessionDescribeBlockReply struct {
	Result SessionDescribeBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionDestroyArgs contains arguments for [Conn.SessionDestroy].
type SessionDestroyArgs struct {
	// The session to destroy. Every block in it closes.
	// Required.
	SessionID string `json:"session_id"`
	// How many seconds to hold the session, hidden, so that the calling client can bring it back with
	// client.undo_close. Send it when a person destroyed the session. Zero, or leaving it out, closes
	// at once. The server holds for at most 600 seconds, however many are asked for. It only has an
	// effect for a client attached to the session, and for a session that has a window.
	UndoableForSecs *int64 `json:"undoable_for_secs,omitempty"`
}

// SessionDetachArgs contains arguments for [Conn.SessionDetach].
type SessionDetachArgs struct {
	// The session to detach from.
	// Required.
	SessionID string `json:"session_id"`
}

// SessionDetachBlockArgs contains arguments for [Conn.SessionDetachBlock].
type SessionDetachBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The block to detach. It keeps running but leaves its window.
	// Required.
	BlockID *string `json:"block_id"`
}

// SessionDetachBlockResult contains the result of [Conn.SessionDetachBlock].
type SessionDetachBlockResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionDetachBlockReply contains the result and event sequence from [Conn.SessionDetachBlock].
type SessionDetachBlockReply struct {
	Result SessionDetachBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionDisownBlockArgs contains arguments for [Conn.SessionDisownBlock].
type SessionDisownBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The blocks to give up. Leave it out or empty to give up every block in the session.
	BlockIds []*string `json:"block_ids,omitzero"`
}

// SessionDisownBlockResult contains the result of [Conn.SessionDisownBlock].
type SessionDisownBlockResult struct {
	// Each block and its owner after this call.
	Blocks []SessionDisownBlockResultBlockItem `json:"blocks"`
}

type SessionDisownBlockResultBlockItem struct {
	// The block's ID.
	BlockID *string `json:"block_id"`
	// The client that owns the block. Left out when the block has no owner.
	Owner *string `json:"owner,omitempty"`
}

// SessionDisownBlockReply contains the result and event sequence from [Conn.SessionDisownBlock].
type SessionDisownBlockReply struct {
	Result SessionDisownBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionFloatBlockArgs contains arguments for [Conn.SessionFloatBlock].
type SessionFloatBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The block to float. It must be in its window's layout, not already in a floating layer.
	// Required.
	BlockID *string `json:"block_id"`
	// Where the new floating layer sits, as [x, y, w, h] fractions of the window's width and height.
	// It must fit inside the window.
	// Required.
	Bounds any `json:"bounds"`
}

// SessionFloatBlockResult contains the result of [Conn.SessionFloatBlock].
type SessionFloatBlockResult struct {
	// The new floating layer's ID.
	LayerID *string `json:"layer_id"`
	// The session's revision after this call.
	Revision int64 `json:"revision"`
}

// SessionFloatBlockReply contains the result and event sequence from [Conn.SessionFloatBlock].
type SessionFloatBlockReply struct {
	Result SessionFloatBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionFocusBlockArgs contains arguments for [Conn.SessionFocusBlock].
type SessionFocusBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The block to focus. It must be in a window, which becomes the active window.
	// Required.
	BlockID *string `json:"block_id"`
}

// SessionFocusBlockResult contains the result of [Conn.SessionFocusBlock].
type SessionFocusBlockResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionFocusBlockReply contains the result and event sequence from [Conn.SessionFocusBlock].
type SessionFocusBlockReply struct {
	Result SessionFocusBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionFocusDirectionArgs contains arguments for [Conn.SessionFocusDirection].
type SessionFocusDirectionArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// Which way to move focus from the focused block in the active window. One of `left`, `right`,
	// `up`, or `down`.
	// See [FocusDirectionLeft], [FocusDirectionRight], [FocusDirectionUp], or [FocusDirectionDown].
	// Required.
	Direction string `json:"direction"`
	// Whether to continue from the opposite edge when no block lies that way. Defaults to false. Older
	// servers ignore it and always wrap.
	Wrap *bool `json:"wrap,omitempty"`
}

// SessionFocusDirectionResult contains the result of [Conn.SessionFocusDirection].
type SessionFocusDirectionResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionFocusDirectionReply contains the result and event sequence from [Conn.SessionFocusDirection].
type SessionFocusDirectionReply struct {
	Result SessionFocusDirectionResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionFocusNextPaneArgs contains arguments for [Conn.SessionFocusNextPane].
type SessionFocusNextPaneArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// Whether to go from the last block back to the first. Defaults to false.
	Wrap *bool `json:"wrap,omitempty"`
}

// SessionFocusNextPaneResult contains the result of [Conn.SessionFocusNextPane].
type SessionFocusNextPaneResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionFocusNextPaneReply contains the result and event sequence from [Conn.SessionFocusNextPane].
type SessionFocusNextPaneReply struct {
	Result SessionFocusNextPaneResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionFocusNextWindowArgs contains arguments for [Conn.SessionFocusNextWindow].
type SessionFocusNextWindowArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// Whether to go from the last window back to the first. Defaults to false.
	Wrap *bool `json:"wrap,omitempty"`
}

// SessionFocusNextWindowResult contains the result of [Conn.SessionFocusNextWindow].
type SessionFocusNextWindowResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionFocusNextWindowReply contains the result and event sequence from [Conn.SessionFocusNextWindow].
type SessionFocusNextWindowReply struct {
	Result SessionFocusNextWindowResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionFocusPreviousPaneArgs contains arguments for [Conn.SessionFocusPreviousPane].
type SessionFocusPreviousPaneArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// Whether to go from the first block back to the last. Defaults to false.
	Wrap *bool `json:"wrap,omitempty"`
}

// SessionFocusPreviousPaneResult contains the result of [Conn.SessionFocusPreviousPane].
type SessionFocusPreviousPaneResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionFocusPreviousPaneReply contains the result and event sequence from [Conn.SessionFocusPreviousPane].
type SessionFocusPreviousPaneReply struct {
	Result SessionFocusPreviousPaneResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionFocusPreviousWindowArgs contains arguments for [Conn.SessionFocusPreviousWindow].
type SessionFocusPreviousWindowArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// Whether to go from the first window back to the last. Defaults to false.
	Wrap *bool `json:"wrap,omitempty"`
}

// SessionFocusPreviousWindowResult contains the result of [Conn.SessionFocusPreviousWindow].
type SessionFocusPreviousWindowResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionFocusPreviousWindowReply contains the result and event sequence from [Conn.SessionFocusPreviousWindow].
type SessionFocusPreviousWindowReply struct {
	Result SessionFocusPreviousWindowResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionFocusWindowArgs contains arguments for [Conn.SessionFocusWindow].
type SessionFocusWindowArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The window to make active. Focus goes to the block that was focused in it.
	// Required.
	WindowID *string `json:"window_id"`
}

// SessionFocusWindowResult contains the result of [Conn.SessionFocusWindow].
type SessionFocusWindowResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionFocusWindowReply contains the result and event sequence from [Conn.SessionFocusWindow].
type SessionFocusWindowReply struct {
	Result SessionFocusWindowResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionHelpArgs contains arguments for [Conn.SessionHelp].
type SessionHelpArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
}

// SessionListResult contains the result of [Conn.SessionList].
type SessionListResult struct {
	// Every session on the server. New sessions go at the end, and session.move changes the order.
	Sessions []SessionAttachAllResultSessionItem `json:"sessions"`
}

// SessionListReply contains the result and event sequence from [Conn.SessionList].
type SessionListReply struct {
	Result SessionListResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionListBlocksArgs contains arguments for [Conn.SessionListBlocks].
type SessionListBlocksArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
}

// SessionListBlocksResult contains the result of [Conn.SessionListBlocks].
type SessionListBlocksResult struct {
	// Every block in the session, including detached blocks.
	Blocks []SessionDescribeBlockResultBlock `json:"blocks"`
}

// SessionListBlocksReply contains the result and event sequence from [Conn.SessionListBlocks].
type SessionListBlocksReply struct {
	Result SessionListBlocksResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionListClientsArgs contains arguments for [Conn.SessionListClients].
type SessionListClientsArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
}

// SessionListClientsResult contains the result of [Conn.SessionListClients].
type SessionListClientsResult struct {
	// The clients attached to the session, in the order they attached.
	Clients []SessionListClientsResultClientItem `json:"clients"`
}

type SessionListClientsResultClientItem struct {
	// The client's ID.
	ClientID *string `json:"client_id"`
	// Who the client is, as the server identified it when it accepted the connection.
	Principal ClientInspectResultClientPrincipal `json:"principal"`
	// What the client says about itself, such as its name and version, for showing to people. Left out
	// if it said nothing.
	Info *ClientInspectResultClientInfo `json:"info,omitempty"`
	// When the client attached to this session, as an RFC 3339 timestamp.
	ConnectedAt string `json:"connected_at"`
	// Whether the client has a connection: connected, or lost if it dropped and the client may still
	// reconnect. Treat a missing or unknown value as connected.
	ConnectionState *string `json:"connection_state,omitempty"`
	// When the server noticed the connection drop, as an RFC 3339 timestamp. Set only while
	// connection_state is lost. A client that doesn't reconnect within 60 seconds leaves the session.
	ConnectionLostAt *string `json:"connection_lost_at,omitempty"`
}

// SessionListClientsReply contains the result and event sequence from [Conn.SessionListClients].
type SessionListClientsReply struct {
	Result SessionListClientsResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionLowerLayerArgs contains arguments for [Conn.SessionLowerLayer].
type SessionLowerLayerArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The floating layer to move back.
	// Required.
	LayerID *string `json:"layer_id"`
	// Another floating layer in the same window to place it just below. Leave it out to move it behind
	// every other floating layer.
	RelativeLayerID *string `json:"relative_layer_id,omitempty"`
}

// SessionLowerLayerResult contains the result of [Conn.SessionLowerLayer].
type SessionLowerLayerResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionLowerLayerReply contains the result and event sequence from [Conn.SessionLowerLayer].
type SessionLowerLayerReply struct {
	Result SessionLowerLayerResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionMoveArgs contains arguments for [Conn.SessionMove].
type SessionMoveArgs struct {
	// The session to move.
	// Required.
	SessionID string `json:"session_id"`
	// The session to place it just before. Leave it out to move the session to the end.
	BeforeSessionID *string `json:"before_session_id,omitempty"`
}

// SessionMoveBlockArgs contains arguments for [Conn.SessionMoveBlock].
type SessionMoveBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The block to move. It may be detached or placed in any window.
	// Required.
	BlockID *string `json:"block_id"`
	// The block to place it beside. It must be placed in a window.
	// Required.
	AnchorBlockID *string `json:"anchor_block_id"`
	// How to divide the anchor's space: 'horizontal' for side by side or 'vertical' for one above the
	// other. Defaults to horizontal. One of `horizontal` or `vertical`.
	// See [SplitDirectionHorizontal] or [SplitDirectionVertical].
	Direction *string `json:"direction,omitempty"`
	// Where the moved block goes: 'before' for the left or top part, or 'after' for the right or
	// bottom part. Defaults to after. One of `before` or `after`.
	// See [SplitSideBefore] or [SplitSideAfter].
	Side *string `json:"side,omitempty"`
	// The fraction of the space that the before part gets, greater than 0 and less than 1. Defaults to
	// 0.5.
	Ratio *float64 `json:"ratio,omitempty"`
}

// SessionMoveBlockResult contains the result of [Conn.SessionMoveBlock].
type SessionMoveBlockResult struct {
	// The split created beside the anchor.
	CreatedSplitID *string `json:"created_split_id"`
	// The split that held the block before the move, which the move removed. Left out if no split was
	// removed, such as for a detached block.
	RemovedSplitID *string `json:"removed_split_id,omitempty"`
	// The session's revision after this call.
	Revision int64 `json:"revision"`
}

// SessionMoveBlockReply contains the result and event sequence from [Conn.SessionMoveBlock].
type SessionMoveBlockReply struct {
	Result SessionMoveBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionMoveWindowArgs contains arguments for [Conn.SessionMoveWindow].
type SessionMoveWindowArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The window to move.
	// Required.
	WindowID *string `json:"window_id"`
	// The window to place it just before. Leave it out to move the window to the end.
	BeforeWindowID *string `json:"before_window_id,omitempty"`
}

// SessionMoveWindowResult contains the result of [Conn.SessionMoveWindow].
type SessionMoveWindowResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionMoveWindowReply contains the result and event sequence from [Conn.SessionMoveWindow].
type SessionMoveWindowReply struct {
	Result SessionMoveWindowResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionNewBlockArgs contains arguments for [Conn.SessionNewBlock].
type SessionNewBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The flavor of block to create, such as com.superlogical.terminal.shell. block_creator.list lists
	// them.
	// Required.
	Flavor string `json:"flavor"`
	// Settings for the block's creator, in the shape of the flavor's options_schema from
	// block_creator.list.
	Options any `json:"options,omitempty"`
	// The block's label, up to 128 characters. Defaults to the flavor's short name, such as shell.
	Label *string `json:"label,omitempty"`
	// The host to run the block on, as the ID of a record from hosts.list, such as host:<uuid>. Leave
	// it out to run the block on this server. The block appears in this session, and the host's server
	// runs it.
	Host *string `json:"host,omitempty"`
	// A key of up to 128 bytes, chosen by the caller, that makes the call safe to retry. A call that
	// repeats the key of an earlier successful call to the same method by the same principal, a short
	// time later, creates nothing and returns the earlier response.
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
}

// SessionNewBlockResult contains the result of [Conn.SessionNewBlock].
type SessionNewBlockResult struct {
	// The new block's ID. The block is detached until you place it with session.move_block.
	BlockID *string `json:"block_id"`
	// The session's revision. Creating a detached block doesn't change it.
	Revision int64 `json:"revision"`
}

// SessionNewBlockReply contains the result and event sequence from [Conn.SessionNewBlock].
type SessionNewBlockReply struct {
	Result SessionNewBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionNewLayerArgs contains arguments for [Conn.SessionNewLayer].
type SessionNewLayerArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The window to add the floating layer to. Leave it out to use the active window.
	WindowID *string `json:"window_id,omitempty"`
	// Where the new floating layer sits, as [x, y, w, h] fractions of the window's width and height.
	// It must fit inside the window.
	// Required.
	Bounds any `json:"bounds"`
	// The blocks to create in the floating layer and how to arrange them. Each node holds either
	// block, with a flavor and optional options and label, or split, with direction, before, after,
	// and an optional ratio.
	// Required.
	Layout Object `json:"layout"`
	// Whether to make the window active and focus the first new block. Defaults to false.
	Focus *bool `json:"focus,omitempty"`
	// A key of up to 128 bytes, chosen by the caller, that makes the call safe to retry. A call that
	// repeats the key of an earlier successful call to the same method by the same principal, a short
	// time later, creates nothing and returns the earlier response.
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
}

// SessionNewLayerResult contains the result of [Conn.SessionNewLayer].
type SessionNewLayerResult struct {
	// The new floating layer's ID.
	LayerID *string `json:"layer_id"`
	// The new blocks' IDs, in layout order: each split's before side comes ahead of its after side.
	BlockIds []*string `json:"block_ids"`
	// The session's revision after this call.
	Revision int64 `json:"revision"`
}

// SessionNewLayerReply contains the result and event sequence from [Conn.SessionNewLayer].
type SessionNewLayerReply struct {
	Result SessionNewLayerResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionNewSplitArgs contains arguments for [Conn.SessionNewSplit].
type SessionNewSplitArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The block or split whose space to split. A block ID splits that one block. A split ID puts the
	// new blocks beside that split and everything under it. Leave it out to split the focused block of
	// window_id, or of the active window. Don't send it with window_id.
	AnchorID *string `json:"anchor_id,omitempty"`
	// The window whose focused block to split. Send it only when anchor_id is left out.
	WindowID *string `json:"window_id,omitempty"`
	// How to divide the anchor's space: 'horizontal' for side by side or 'vertical' for one above the
	// other. One of `horizontal` or `vertical`.
	// See [SplitDirectionHorizontal] or [SplitDirectionVertical].
	// Required.
	Direction string `json:"direction"`
	// Where the new blocks go: 'before' for the left or top part, or 'after' for the right or bottom
	// part. One of `before` or `after`.
	// See [SplitSideBefore] or [SplitSideAfter].
	// Required.
	Side string `json:"side"`
	// The fraction of the space that the before part gets, greater than 0 and less than 1. Defaults to
	// 0.5.
	Ratio *float64 `json:"ratio,omitempty"`
	// The blocks to create beside the anchor and how to arrange them. Each node holds either block,
	// with a flavor and optional options and label, or split, with direction, before, after, and an
	// optional ratio.
	// Required.
	Layout Object `json:"layout"`
	// Whether to make the anchor's window active and focus the first new block. Defaults to false.
	Focus *bool `json:"focus,omitempty"`
	// A key of up to 128 bytes, chosen by the caller, that makes the call safe to retry. A call that
	// repeats the key of an earlier successful call to the same method by the same principal, a short
	// time later, creates nothing and returns the earlier response.
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
}

// SessionNewSplitResult contains the result of [Conn.SessionNewSplit].
type SessionNewSplitResult struct {
	// The block or split whose space was split. If the request didn't name one, this is the focused
	// block the server used.
	AnchorID *string `json:"anchor_id"`
	// The new blocks' IDs, in layout order: each split's before side comes ahead of its after side.
	BlockIds []*string `json:"block_ids"`
	// The IDs of the splits this call created: first the one at the anchor, then the new layout's own
	// splits in layout order.
	SplitIds []*string `json:"split_ids"`
	// The session's revision after this call.
	Revision int64 `json:"revision"`
}

// SessionNewSplitReply contains the result and event sequence from [Conn.SessionNewSplit].
type SessionNewSplitReply struct {
	Result SessionNewSplitResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionNewWindowArgs contains arguments for [Conn.SessionNewWindow].
type SessionNewWindowArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The window's label, up to 128 characters. Leave it out for a label made from the window's ID,
	// such as Window 89abcdef.
	WindowLabel *string `json:"window_label,omitempty"`
	// The blocks to create in the window and how to arrange them. Required. Each node holds either
	// block, with a flavor and optional options and label, or split, with direction, before, after,
	// and an optional ratio.
	Layout Object `json:"layout,omitzero"`
	// Whether to make the new window the active window. Defaults to true. A session with no active
	// window always makes the new one active.
	Focus *bool `json:"focus,omitempty"`
	// A key of up to 128 bytes, chosen by the caller, that makes the call safe to retry. A call that
	// repeats the key of an earlier successful call to the same method by the same principal, a short
	// time later, creates nothing and returns the earlier response.
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
}

// SessionNewWindowResult contains the result of [Conn.SessionNewWindow].
type SessionNewWindowResult struct {
	// The new window's ID.
	WindowID *string `json:"window_id"`
	// The new blocks' IDs, in layout order: each split's before side comes ahead of its after side.
	BlockIds []*string `json:"block_ids"`
	// The session's revision after the window was created.
	Revision int64 `json:"revision"`
}

// SessionNewWindowReply contains the result and event sequence from [Conn.SessionNewWindow].
type SessionNewWindowReply struct {
	Result SessionNewWindowResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionOwnBlockArgs contains arguments for [Conn.SessionOwnBlock].
type SessionOwnBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The blocks to claim. Leave it out or empty to claim every block in the session.
	BlockIds []*string `json:"block_ids,omitzero"`
	// How to claim them. 'take' makes the calling client the owner right away. 'request' makes it the
	// owner only of blocks that have none, and it may get the rest when their owner gives them up or
	// leaves. Defaults to take.
	// See [OwnershipModeTake] or [OwnershipModeRequest].
	Mode *string `json:"mode,omitempty"`
}

// SessionOwnBlockResult contains the result of [Conn.SessionOwnBlock].
type SessionOwnBlockResult struct {
	// Each claimed block and its owner after this call.
	Blocks []SessionDisownBlockResultBlockItem `json:"blocks"`
}

// SessionOwnBlockReply contains the result and event sequence from [Conn.SessionOwnBlock].
type SessionOwnBlockReply struct {
	Result SessionOwnBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionRaiseLayerArgs contains arguments for [Conn.SessionRaiseLayer].
type SessionRaiseLayerArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The floating layer to move forward.
	// Required.
	LayerID *string `json:"layer_id"`
	// Another floating layer in the same window to place it just above. Leave it out to move it in
	// front of every other floating layer.
	RelativeLayerID *string `json:"relative_layer_id,omitempty"`
}

// SessionRaiseLayerResult contains the result of [Conn.SessionRaiseLayer].
type SessionRaiseLayerResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionRaiseLayerReply contains the result and event sequence from [Conn.SessionRaiseLayer].
type SessionRaiseLayerReply struct {
	Result SessionRaiseLayerResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionResizeLayerArgs contains arguments for [Conn.SessionResizeLayer].
type SessionResizeLayerArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The floating layer to move or resize.
	// Required.
	LayerID *string `json:"layer_id"`
	// The layer's new position and size, as [x, y, w, h] fractions of the window's width and height.
	// It must fit inside the window.
	// Required.
	Bounds any `json:"bounds"`
}

// SessionResizeLayerResult contains the result of [Conn.SessionResizeLayer].
type SessionResizeLayerResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionResizeLayerReply contains the result and event sequence from [Conn.SessionResizeLayer].
type SessionResizeLayerReply struct {
	Result SessionResizeLayerResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionResizePaneArgs contains arguments for [Conn.SessionResizePane].
type SessionResizePaneArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The kind of split between the two blocks: 'horizontal' for a border between left and right, or
	// 'vertical' for one between top and bottom. One of `horizontal` or `vertical`.
	// See [SplitDirectionHorizontal] or [SplitDirectionVertical].
	// Required.
	Direction string `json:"direction"`
	// A block on the left of the border, or above it when direction is vertical.
	// Required.
	BeforeBlockID *string `json:"before_block_id"`
	// A block on the right of the border, or below it when direction is vertical.
	// Required.
	AfterBlockID *string `json:"after_block_id"`
	// The fraction of the split's space that the before part gets, greater than 0 and less than 1.
	// Required.
	Ratio float64 `json:"ratio"`
}

// SessionResizePaneResult contains the result of [Conn.SessionResizePane].
type SessionResizePaneResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionResizePaneReply contains the result and event sequence from [Conn.SessionResizePane].
type SessionResizePaneReply struct {
	Result SessionResizePaneResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionSetBlockLabelArgs contains arguments for [Conn.SessionSetBlockLabel].
type SessionSetBlockLabelArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The block to relabel. Required.
	BlockID *string `json:"block_id,omitempty"`
	// The new label, up to 128 characters. An empty or missing label restores a default made from the
	// block's ID.
	Label *string `json:"label,omitempty"`
}

// SessionSetBlockLabelResult contains the result of [Conn.SessionSetBlockLabel].
type SessionSetBlockLabelResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionSetBlockLabelReply contains the result and event sequence from [Conn.SessionSetBlockLabel].
type SessionSetBlockLabelReply struct {
	Result SessionSetBlockLabelResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionSetLabelArgs contains arguments for [Conn.SessionSetLabel].
type SessionSetLabelArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The new label, up to 128 characters. An empty or missing label restores the label the server
	// chose when it created the session.
	Label *string `json:"label,omitempty"`
}

// SessionSetLabelResult contains the result of [Conn.SessionSetLabel].
type SessionSetLabelResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionSetLabelReply contains the result and event sequence from [Conn.SessionSetLabel].
type SessionSetLabelReply struct {
	Result SessionSetLabelResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionSetLayerStateArgs contains arguments for [Conn.SessionSetLayerState].
type SessionSetLayerStateArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The layer to change.
	// Required.
	LayerID *string `json:"layer_id"`
	// The state to set: 'normal' or 'minimized'.
	// See [LayerStateNormal] or [LayerStateMinimized].
	// Required.
	State string `json:"state"`
	// Whether to also raise the layer, focus the block last focused in it, and make its window active,
	// all in one change. Needs state to be 'normal' and the layer to have a block. Defaults to false.
	Focus *bool `json:"focus,omitempty"`
}

// SessionSetLayerStateResult contains the result of [Conn.SessionSetLayerState].
type SessionSetLayerStateResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionSetLayerStateReply contains the result and event sequence from [Conn.SessionSetLayerState].
type SessionSetLayerStateReply struct {
	Result SessionSetLayerStateResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionSetWindowLabelArgs contains arguments for [Conn.SessionSetWindowLabel].
type SessionSetWindowLabelArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The window to relabel.
	// Required.
	WindowID *string `json:"window_id"`
	// The new label, up to 128 characters. An empty or missing label restores a default made from the
	// window's ID.
	Label *string `json:"label,omitempty"`
}

// SessionSetWindowLabelResult contains the result of [Conn.SessionSetWindowLabel].
type SessionSetWindowLabelResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionSetWindowLabelReply contains the result and event sequence from [Conn.SessionSetWindowLabel].
type SessionSetWindowLabelReply struct {
	Result SessionSetWindowLabelResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionSwapBlocksArgs contains arguments for [Conn.SessionSwapBlocks].
type SessionSwapBlocksArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// One of the two blocks to swap.
	// Required.
	BlockID *string `json:"block_id"`
	// The other block. The order of the two doesn't matter.
	// Required.
	OtherBlockID *string `json:"other_block_id"`
}

// SessionSwapBlocksResult contains the result of [Conn.SessionSwapBlocks].
type SessionSwapBlocksResult struct {
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows, unless the method's notes say otherwise.
	Revision int64 `json:"revision"`
}

// SessionSwapBlocksReply contains the result and event sequence from [Conn.SessionSwapBlocks].
type SessionSwapBlocksReply struct {
	Result SessionSwapBlocksResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionTransferWindowArgs contains arguments for [Conn.SessionTransferWindow].
type SessionTransferWindowArgs struct {
	// The session that holds the window.
	// Required.
	SessionID string `json:"session_id"`
	// The window to move.
	// Required.
	WindowID string `json:"window_id"`
	// The session to move the window to. It must be a different session.
	// Required.
	ToSessionID string `json:"to_session_id"`
	// The window in the destination session to place it just before. Leave it out to put the window at
	// the end.
	BeforeWindowID *string `json:"before_window_id,omitempty"`
	// Whether to make the window the destination session's active window. Defaults to false. A session
	// with no active window always makes it active.
	Focus *bool `json:"focus,omitempty"`
}

// SessionTransferWindowResult contains the result of [Conn.SessionTransferWindow].
type SessionTransferWindowResult struct {
	// The revision of the session the window left, after it left.
	Revision int64 `json:"revision"`
	// The revision of the destination session, after the window arrived.
	ToRevision int64 `json:"to_revision"`
}

// SessionTransferWindowReply contains the result and event sequence from [Conn.SessionTransferWindow].
type SessionTransferWindowReply struct {
	Result SessionTransferWindowResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionViewArgs contains arguments for [Conn.SessionView].
type SessionViewArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
}

// SessionViewResult contains the result of [Conn.SessionView].
type SessionViewResult struct {
	// The view's revision. A larger revision is a newer view of the session, even across a server
	// restart. It goes up by one with each change, and jumps ahead when a restarted server restores
	// the session.
	Revision int64 `json:"revision"`
	// The session's ID.
	SessionID *string `json:"session_id"`
	// The session's label.
	Label *string `json:"label,omitempty"`
	// The window the session shows. Left out when the session has no windows.
	ActiveWindowID *string `json:"active_window_id,omitempty"`
	// The session's windows, in order. Rex.app shows them as tabs in this order.
	Windows []SessionViewResultWindowItem `json:"windows,omitempty"`
}

type SessionViewResultWindowItem struct {
	// The window's ID.
	WindowID *string `json:"window_id"`
	// The window's label.
	Label *string `json:"label,omitempty"`
	// The window's focused block, which receives typing while the window is active. Left out if the
	// window has none.
	FocusedBlockID *string `json:"focused_block_id,omitempty"`
	// The focused block, if it is zoomed to fill the window. If it equals tiled_zoomed_block_id, draw
	// it as that field says. Otherwise it is in a floating layer, so draw it over the whole window, in
	// front of every layer. Layouts keep their normal sizes.
	ZoomedBlockID *string `json:"zoomed_block_id,omitempty"`
	// The block of the tiled layer zoomed to fill the window, if any. Focus can be on it or in a
	// floating layer. Draw it over the whole window, behind the floating layers. Layouts keep their
	// normal sizes.
	TiledZoomedBlockID *string `json:"tiled_zoomed_block_id,omitempty"`
	// The window's layers, from back to front. The first is the tiled layer, which holds the window's
	// layout and fills the window.
	Layers []SessionViewResultWindowItemLayerItem `json:"layers"`
}

type SessionViewResultWindowItemLayerItem struct {
	// The layer's ID.
	LayerID *string `json:"layer_id"`
	// How the layer is placed: 'tiled' for the layer that fills the window, or 'floating' for a
	// floating layer. Draw a kind you don't know as 'floating'.
	Kind string `json:"kind"`
	// Where the layer sits, as [x, y, w, h] fractions of the window's width and height.
	Bounds [4]float64 `json:"bounds"`
	// How the layer is presented: 'minimized' means don't draw it, though its blocks keep running, and
	// only a floating layer can be minimized. Left out for a normal layer. Draw a state you don't know
	// as normal.
	State *string `json:"state,omitempty"`
	// How the layer divides its space between blocks, as a tree of splits. Null when the layer is
	// empty.
	Layout *Layout `json:"layout"`
	// The blocks in the layer, in layout order. The layout field says where each one sits.
	Blocks []SessionViewResultWindowItemLayerItemBlockItem `json:"blocks"`
}

type SessionViewResultWindowItemLayerItemBlockItem struct {
	// The block's ID.
	BlockID *string `json:"block_id"`
	// The block's label.
	Label *string `json:"label,omitempty"`
	// The creator that made the block, such as com.superlogical.terminal.
	CreatorName *string `json:"creator_name,omitempty"`
	// The flavor the block was made from, such as com.superlogical.terminal.shell.
	Flavor *string `json:"flavor,omitempty"`
	// Identifies the machine and account the block runs as. If it equals your local server's host_id,
	// the block sees the same files you do. Otherwise treat the block as remote.
	HostID *string `json:"host_id,omitempty"`
	// The host the block runs on, as the ID of a record from hosts.list, such as host:<uuid>. It is
	// the host the block was created with. Left out when the block runs on this server.
	Host *string `json:"host,omitempty"`
	// The client that owns the block. Left out when the block has no owner.
	Owner *string `json:"owner,omitempty"`
	// Why the block can't take calls or input right now, with a reason and a retry time. Left out when
	// the block is available. Show the block in its place either way.
	Availability *BlockCreatorListResultCreatorItemAvailability `json:"availability,omitempty"`
	// The kinds of user interface the block presents, in the order it prefers them. 'terminal' means
	// the block serves the terminal data stream and the methods and events a terminal renderer uses,
	// so draw it as a terminal. More kinds may come later: skip a kind you don't know and use the
	// first one you do. Left out when the block presents none. A server that predates this member
	// never sends it. With such a server, decide by creator_name as before. A block may list different
	// kinds after block_availability_changed says it is available again, so read it again then.
	UI []string `json:"ui,omitempty"`
	// True if items can be dragged out of the block. Call its drag method at the cell where a drag
	// starts. Left out when they can't, and by older servers. Read it again after
	// block_availability_changed.
	Drag *bool `json:"drag,omitempty"`
	// What the block accepts when items are dropped on it with its drop method. An entry without a
	// slash is a kind of item, such as file or directory. An entry with a slash is a media type, such
	// as text/plain. Skip entries you don't recognize. Left out when the block accepts no drops, and
	// by older servers. Read it again after block_availability_changed.
	Drop []string `json:"drop,omitempty"`
}

// SessionViewReply contains the result and event sequence from [Conn.SessionView].
type SessionViewReply struct {
	Result SessionViewResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// SessionZoomBlockArgs contains arguments for [Conn.SessionZoomBlock].
type SessionZoomBlockArgs struct {
	// The session to act on.
	// Required.
	SessionID string `json:"session_id"`
	// The block to zoom. It takes focus, and its window becomes active. Leave it out to use the
	// focused block of window_id, or of the active window.
	BlockID *string `json:"block_id,omitempty"`
	// A window whose focused block to zoom. The active window doesn't change. Send it only when
	// block_id is left out.
	WindowID *string `json:"window_id,omitempty"`
	// Set true to zoom or false to restore the layout. Leave it out to switch between the two.
	Zoom *bool `json:"zoom,omitempty"`
}

// SessionZoomBlockResult contains the result of [Conn.SessionZoomBlock].
type SessionZoomBlockResult struct {
	// The block this call zoomed or restored. If the request didn't name one, this is the focused
	// block the server used.
	BlockID *string `json:"block_id"`
	// Whether the block is zoomed after this call.
	Zoomed bool `json:"zoomed"`
	// The session's revision after this call. It is unchanged if the call changed nothing that
	// session.view shows.
	Revision int64 `json:"revision"`
}

// SessionZoomBlockReply contains the result and event sequence from [Conn.SessionZoomBlock].
type SessionZoomBlockReply struct {
	Result SessionZoomBlockResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TargetCompleteArgs contains arguments for [Conn.TargetComplete].
type TargetCompleteArgs struct {
	// What to complete: session, window, block, or client, with the same rules as in target.resolve.
	// Completions come back in this order.
	// See [TargetKindSession], [TargetKindWindow], [TargetKindBlock], or [TargetKindClient].
	// Required.
	Kinds []string `json:"kinds"`
	// The text typed so far. It matches the start of labels (ignoring case), window positions, and
	// short IDs. An empty prefix matches everything.
	// Required.
	Prefix string `json:"prefix"`
	// Where the caller is. Only the caller's session is used, found from block_id or session_id as in
	// target.resolve. Without scope.session, windows and blocks come from that session.
	Context *TargetCompleteArgsContext `json:"context,omitempty"`
	// Limits completion to one session, or block completion to one window, as in target.resolve.
	Scope *TargetCompleteArgsScope `json:"scope,omitempty"`
}

type TargetCompleteArgsContext struct {
	// The caller's session. It's used only when block_id is left out or no longer names an open block.
	// Without scope.session, windows and blocks are searched only in the caller's session, and an
	// empty session query selects it.
	SessionID *string `json:"session_id,omitempty"`
	// The caller's block, such as the terminal a script runs in. The session that holds it is the
	// caller's session, even if session_id names another. In target.resolve, empty block and window
	// queries default to it and its window.
	BlockID *string `json:"block_id,omitempty"`
	// The caller's own client. In target.resolve, an empty client query selects it if it's among the
	// clients searched.
	ClientID *string `json:"client_id,omitempty"`
}

type TargetCompleteArgsScope struct {
	// The session to search in, named by ID, label, or the end of its ID. The full ID of a block, such
	// as $REX_BLOCK, names the session that holds it. A client search then covers only clients
	// attached to it.
	Session *string `json:"session,omitempty"`
	// The window to search in, named by ID, label, position, or the end of its ID. Allowed only when
	// kinds is just block.
	Window *string `json:"window,omitempty"`
}

// TargetCompleteResult contains the result of [Conn.TargetComplete].
type TargetCompleteResult struct {
	// Every match, grouped by kind in the order of kinds. Empty if nothing matches or a scope doesn't
	// resolve.
	Completions []TargetCompleteResultCompletionItem `json:"completions"`
}

type TargetCompleteResultCompletionItem struct {
	// The text to offer, such as a label, a window position, or a short ID.
	Value string `json:"value"`
	// What value is: 'label', 'ordinal' (a window position), or 'id' (a short ID, the last six
	// hexadecimal digits of an ID).
	Form string `json:"form"`
	// The session, window, block, or client that value names.
	Target TargetCompleteResultCompletionItemTarget `json:"target"`
}

type TargetCompleteResultCompletionItemTarget struct {
	// What this is: session, window, block, or client. Skip a candidate whose kind you don't know.
	Kind string `json:"kind"`
	// The session's ID, or the ID of the session that holds the window or block. Left out for a
	// client.
	SessionID *string `json:"session_id,omitempty"`
	// The window's ID, or the ID of the window that holds the block. Left out for sessions, clients,
	// and detached blocks.
	WindowID *string `json:"window_id,omitempty"`
	// The layer that holds the block, as session.view and session.set_layer_state name it. Left out
	// for everything but blocks, and for detached blocks.
	LayerID *string `json:"layer_id,omitempty"`
	// The block's ID. Set only for blocks.
	BlockID *string `json:"block_id,omitempty"`
	// The client's ID. Set only for clients.
	ClientID *string `json:"client_id,omitempty"`
	// Its label, or an empty string if it has none.
	Label string `json:"label"`
	// A window's position in its session, counting from 1, in the order session.view lists windows.
	// Left out for everything else.
	Ordinal *int64 `json:"ordinal,omitempty"`
	// Where it is, for showing to a person, such as 'window 2' or 'detached'. For a client, the
	// program, such as 'Rex.app 1.6.0'. May be empty. Don't parse it.
	Where *string `json:"where,omitempty"`
}

// TargetCompleteReply contains the result and event sequence from [Conn.TargetComplete].
type TargetCompleteReply struct {
	Result TargetCompleteResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TargetResolveArgs contains arguments for [Conn.TargetResolve].
type TargetResolveArgs struct {
	// What each query may name: session, window, block, or client. List each kind once, and list
	// client only on its own.
	// See [TargetKindSession], [TargetKindWindow], [TargetKindBlock], or [TargetKindClient].
	// Required.
	Kinds []string `json:"kinds"`
	// The names to look up. Each is a full ID, a label, a window position, the end of an ID, or an
	// empty string for the default. When kinds includes session but not block, the full ID of a block
	// names the session that holds it.
	// Required.
	Queries []string `json:"queries"`
	// Where the caller is, such as the terminal a script runs in. IDs in it that no longer exist are
	// ignored.
	Context *TargetCompleteArgsContext `json:"context,omitempty"`
	// Limits the search to one session, or a block search to one window. Not allowed when kinds
	// includes session.
	Scope *TargetCompleteArgsScope `json:"scope,omitempty"`
}

// TargetResolveResult contains the result of [Conn.TargetResolve].
type TargetResolveResult struct {
	// One result for each query, in the same order as queries.
	Results []TargetResolveResultResultItem `json:"results"`
}

type TargetResolveResultResultItem struct {
	// The query this result answers, exactly as sent.
	Query string `json:"query"`
	// Whether the query matched: 'resolved' for one thing, 'not_found' for nothing, or 'ambiguous' for
	// several. Treat a value you don't know as 'not_found'.
	Status string `json:"status"`
	// What the query matched. Set only when status is resolved.
	Target *TargetCompleteResultCompletionItemTarget `json:"target,omitempty"`
	// Why the query didn't resolve, for showing to a person. May be empty.
	Reason *string `json:"reason,omitempty"`
	// When status is ambiguous, the choices for a person to pick from. Check each one's kind.
	Candidates []TargetCompleteResultCompletionItemTarget `json:"candidates,omitempty"`
}

// TargetResolveReply contains the result and event sequence from [Conn.TargetResolve].
type TargetResolveReply struct {
	Result TargetResolveResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// AudioStatusResult contains the result of [Conn.AudioStatus].
type AudioStatusResult struct {
	// The block's flavor: microphone or speaker.
	Flavor string `json:"flavor"`
	// Whether audio sent now reaches the device.
	Ready bool `json:"ready"`
	// What plays the audio: coreaudio_driver, pipe_source, or none. Ignore a value you don't know.
	Backend string `json:"backend"`
	// The device's name as programs on the machine see it. Left out when there is none.
	Device *string `json:"device,omitempty"`
	// Whether a program on the machine is recording from the device right now.
	Listening bool `json:"listening"`
	// Whether a program on the machine is playing audio into the device right now. Left out when
	// false, and always for a microphone.
	Playing *bool `json:"playing,omitempty"`
	// The block's owner: whose audio a microphone plays, or who hears a speaker. Left out when the
	// block has no owner.
	Source *AudioStatusResultSource `json:"source,omitempty"`
	// What keeps ready false. Show the message of a code you don't know.
	Problems []AudioStatusResultProblemItem `json:"problems,omitempty"`
}

type AudioStatusResultSource struct {
	// The client that owns the block.
	ClientID string `json:"client_id"`
	// Whether the owner's stream is open.
	Streaming bool `json:"streaming"`
}

type AudioStatusResultProblemItem struct {
	// The problem, such as driver_not_installed. Ignore a code you don't know and show the message.
	Code string `json:"code"`
	// A sentence for the person that says how to fix it.
	Message string `json:"message"`
}

// AudioStatusReply contains the result and event sequence from [Conn.AudioStatus].
type AudioStatusReply struct {
	Result AudioStatusResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// FSDownloadBeginArgs contains arguments for [Conn.FSDownloadBegin].
type FSDownloadBeginArgs struct {
	// The ref for the download's data stream: download: followed by a UUID the client chooses, in
	// canonical form.
	// Required.
	Ref string `json:"ref"`
	// The files and directories to send. Each is absolute, or starts with ~ for the home directory, or
	// is relative to the block's working directory, and may be a pattern with *, ? and [...] as Go's
	// filepath.Match reads them. On Windows, a path that starts with a single slash or backslash is
	// read the way Windows reads it. /C:/x means C:\x, so the path from a file:///C:/x URL can be sent
	// unchanged, and \x means x at the top of the working directory's drive. Percent escapes such as
	// %20 are not decoded. A path or pattern that matches nothing fails the request. Each match
	// becomes one top-level entry of the tar, named after the last part of its path.
	// Required.
	Paths []string `json:"paths"`
	// Send directories, with everything in them. Without it a directory among the matches fails the
	// request.
	Recursive *bool `json:"recursive,omitempty"`
}

// FSDownloadBeginResult contains the result of [Conn.FSDownloadBegin].
type FSDownloadBeginResult struct {
	// The single-use ticket for the download's data stream.
	Ticket string `json:"ticket"`
	// How long the ticket stays valid after the server issues it, in milliseconds. A download whose
	// stream has not arrived by then is given up.
	ExpiresInMs int64 `json:"expires_in_ms"`
	// How many top-level entries the tar will hold.
	Roots int64 `json:"roots"`
	// How many files, directories and symbolic links the tar will hold in all.
	Entries int64 `json:"entries"`
	// How many bytes of file content the tar will hold.
	Size int64 `json:"size"`
}

// FSDownloadBeginReply contains the result and event sequence from [Conn.FSDownloadBegin].
type FSDownloadBeginReply struct {
	Result FSDownloadBeginResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// FSDragArgs contains arguments for [Conn.FSDrag].
type FSDragArgs struct {
	// The cell where the drag starts, counted as in a mouse event.
	At *FSDragArgsAt `json:"at,omitempty"`
}

type FSDragArgsAt struct {
	// The column, counting from 0 at the block's left edge.
	// Required.
	X int64 `json:"x"`
	// The row, counting from 0 at the block's top edge.
	// Required.
	Y int64 `json:"y"`
}

// FSDragResult contains the result of [Conn.FSDrag].
type FSDragResult struct {
	// The things that can be dragged from the cell. Left out when there is nothing to drag there. That
	// is not an error.
	Items []FSDragResultItemItem `json:"items,omitempty"`
}

type FSDragResultItemItem struct {
	// What the item is: file, directory or data. Treat any other value as data.
	Kind string `json:"kind"`
	// A single file name, such as report.pdf, never a path. Left out for data with no name.
	Name *string `json:"name,omitempty"`
	// The media type without parameters, such as application/pdf. For a file it is usually guessed
	// from the name. Left out when it is not known.
	Mime *string `json:"mime,omitempty"`
	// The size in bytes. Left out when it is not known, as for a folder. An empty file has a size of
	// 0.
	Size *int64 `json:"size,omitempty"`
	// The absolute path of the item on the machine that holds it: the source block's machine, or the
	// client's own for an item from the client. Send it to a target only when the target block has the
	// same host_id as that machine. Even then it is only a hint.
	Path *string `json:"path,omitempty"`
	// Small content such as text, base64 encoded. At most 64 KiB in total for all the items of one
	// drag.
	Data *string `json:"data,omitempty"`
	// A data ref on the source block that serves the item's content. Never forward it to the target.
	Ref *string `json:"ref,omitempty"`
}

// FSDragReply contains the result and event sequence from [Conn.FSDrag].
type FSDragReply struct {
	Result FSDragResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// FSDropArgs contains arguments for [Conn.FSDrop].
type FSDropArgs struct {
	// The cell the items were dropped on, counted as in a mouse event. Left out when the drop has no
	// position, as for a paste or a picked attachment. A drop with no position is not a drop on the
	// top left cell.
	At *FSDragArgsAt `json:"at,omitempty"`
	// The dropped items, from a source block's drag output or from the client's own machine. Include
	// path only when the target block has the same host_id as the machine that holds the item. Never
	// include ref.
	Items []FSDropArgsItemItem `json:"items,omitzero"`
}

type FSDropArgsItemItem struct {
	// What the item is: file, directory or data. Treat any other value as data.
	// Required.
	Kind string `json:"kind"`
	// A single file name, such as report.pdf, never a path. Left out for data with no name.
	Name *string `json:"name,omitempty"`
	// The media type without parameters, such as application/pdf. For a file it is usually guessed
	// from the name. Left out when it is not known.
	Mime *string `json:"mime,omitempty"`
	// The size in bytes. Left out when it is not known, as for a folder. An empty file has a size of
	// 0.
	Size *int64 `json:"size,omitempty"`
	// The absolute path of the item on the machine that holds it: the source block's machine, or the
	// client's own for an item from the client. Send it to a target only when the target block has the
	// same host_id as that machine. Even then it is only a hint.
	Path *string `json:"path,omitempty"`
	// Small content such as text, base64 encoded. At most 64 KiB in total for all the items of one
	// drag.
	Data *string `json:"data,omitempty"`
	// A data ref on the source block that serves the item's content. Never forward it to the target.
	Ref *string `json:"ref,omitempty"`
}

// FSDropResult contains the result of [Conn.FSDrop].
type FSDropResult struct {
	// The items whose content the target wants, each with the data ref to send it to. Left out when
	// the target needs nothing more.
	Send []FSDropResultSendItem `json:"send,omitempty"`
}

type FSDropResultSendItem struct {
	// The index of the item in the drop input's items.
	Item int64 `json:"item"`
	// The data ref on the target block to send the item's content to.
	Ref string `json:"ref"`
}

// FSDropReply contains the result and event sequence from [Conn.FSDrop].
type FSDropReply struct {
	Result FSDropResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// FSUploadBeginArgs contains arguments for [Conn.FSUploadBegin].
type FSUploadBeginArgs struct {
	// The ref for the upload's data stream: upload: followed by a UUID the client chooses, in
	// canonical form.
	// Required.
	Ref string `json:"ref"`
	// Where the files go. If it is an existing directory, each top-level entry of the tar goes inside
	// it. Otherwise the directory that would hold it must exist, the tar must have exactly one
	// top-level entry, and that entry takes this name, replacing a file already there. A trailing
	// separator says it must be a directory. Absolute, or starting with ~ for the home directory, or
	// relative to the block's working directory. Empty means the working directory. On Windows, a path
	// that starts with a single slash or backslash is read the way Windows reads it. /C:/x means C:\x,
	// so the path from a file:///C:/x URL can be sent unchanged, and \x means x at the top of the
	// working directory's drive. Percent escapes such as %20 are not decoded.
	Path *string `json:"path,omitempty"`
	// How many top-level entries the tar will hold. At least 1.
	// Required.
	Roots int64 `json:"roots"`
	// How many files, directories and symbolic links the tar will hold in all, top-level entries
	// included.
	// Required.
	Entries int64 `json:"entries"`
	// How many bytes of file content the tar will hold. The upload is refused if the destination's
	// filesystem has too little room for them.
	// Required.
	Size int64 `json:"size"`
}

// FSUploadBeginResult contains the result of [Conn.FSUploadBegin].
type FSUploadBeginResult struct {
	// The single-use ticket for the upload's data stream.
	Ticket string `json:"ticket"`
	// How long the ticket stays valid after the server issues it, in milliseconds. An upload whose
	// stream has not arrived by then is given up.
	ExpiresInMs int64 `json:"expires_in_ms"`
	// The absolute path of the destination, for showing to people.
	Path string `json:"path"`
}

// FSUploadBeginReply contains the result and event sequence from [Conn.FSUploadBegin].
type FSUploadBeginReply struct {
	Result FSUploadBeginResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// OnboardingSetStepArgs contains arguments for [Conn.OnboardingSetStep].
type OnboardingSetStepArgs struct {
	// The step to move to. Empty means the first step.
	// Required.
	Step string `json:"step"`
}

// OnboardingSetStepResult contains the result of [Conn.OnboardingSetStep].
type OnboardingSetStepResult struct {
	// Increases with every change to the state.
	Generation int64 `json:"generation"`
	// The step the walkthrough is on. Empty means the first step.
	Step *string `json:"step,omitempty"`
}

// OnboardingSetStepReply contains the result and event sequence from [Conn.OnboardingSetStep].
type OnboardingSetStepReply struct {
	Result OnboardingSetStepResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// OnboardingStateResult contains the result of [Conn.OnboardingState].
type OnboardingStateResult struct {
	// Increases with every change to the state.
	Generation int64 `json:"generation"`
	// The step the walkthrough is on. Empty means the first step.
	Step *string `json:"step,omitempty"`
}

// OnboardingStateReply contains the result and event sequence from [Conn.OnboardingState].
type OnboardingStateReply struct {
	Result OnboardingStateResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalBlobReadArgs contains arguments for [Conn.TerminalBlobRead].
type TerminalBlobReadArgs struct {
	// The result to read, from the reply or event that named it, such as the id in a format reply or a
	// selection_copied event. Zero or left out reads the newest result, whatever produced it. If the
	// server no longer has the result, the call fails with not_found.
	ID *int64 `json:"id,omitempty"`
	// Where to start reading, in bytes from the start of the result. To read the next part, add the
	// length in bytes of the data you received. Must not be negative.
	Offset *int64 `json:"offset,omitempty"`
	// The most bytes of data to return, measured once it is encoded as a JSON string. Zero or left out
	// means 49152 (48 KiB), and values above 983040 (960 KiB) are lowered to that. Must not be
	// negative.
	MaxBytes *int64 `json:"max_bytes,omitempty"`
}

// TerminalBlobReadResult contains the result of [Conn.TerminalBlobRead].
type TerminalBlobReadResult struct {
	// The result that was read. Send it in later requests so that every part comes from the same
	// result.
	ID int64 `json:"id"`
	// The text read, starting at offset. It never ends partway through a character. It can be shorter
	// than max_bytes even when more text remains.
	Data string `json:"data"`
	// The length of the whole result, in bytes.
	Total int64 `json:"total"`
	// True if data reaches the end of the result.
	EOF bool `json:"eof"`
}

// TerminalBlobReadReply contains the result and event sequence from [Conn.TerminalBlobRead].
type TerminalBlobReadReply struct {
	Result TerminalBlobReadResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalClipboardReadArgs contains arguments for [Conn.TerminalClipboardRead].
type TerminalClipboardReadArgs struct {
	// The copy to read, from a clipboard_written event or an earlier reply. Zero or left out reads the
	// newest copy. If the server no longer has the copy, the call fails with not_found.
	ID *int64 `json:"id,omitempty"`
	// Where to start reading, in bytes from the start of the text. To read the next part, add the
	// length in bytes of the data you received. Must not be negative.
	Offset *int64 `json:"offset,omitempty"`
	// The most bytes of data to return, measured once it is encoded as a JSON string. Zero or left out
	// means 49152 (48 KiB), and values above 983040 (960 KiB) are lowered to that. Must not be
	// negative.
	MaxBytes *int64 `json:"max_bytes,omitempty"`
}

// TerminalClipboardReadResult contains the result of [Conn.TerminalClipboardRead].
type TerminalClipboardReadResult struct {
	// The copy that was read. Send it in later requests so that every part comes from the same copy.
	ID int64 `json:"id"`
	// The text read, starting at offset. It never ends partway through a character. It can be shorter
	// than max_bytes even when more text remains.
	Data string `json:"data"`
	// The length of the whole copied text, in bytes.
	Total int64 `json:"total"`
	// True if data reaches the end of the text.
	EOF bool `json:"eof"`
}

// TerminalClipboardReadReply contains the result and event sequence from [Conn.TerminalClipboardRead].
type TerminalClipboardReadReply struct {
	Result TerminalClipboardReadResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalDownloadBeginArgs contains arguments for [Conn.TerminalDownloadBegin].
type TerminalDownloadBeginArgs struct {
	// The data reference for the file's stream: download: followed by a new UUID in lower-case
	// canonical form, which the client chooses.
	// Required.
	Ref string `json:"ref"`
	// The file to download. A relative path is relative to the working directory of the terminal's
	// foreground process, and a leading ~ is the home directory. On Windows, /C:/x names C:\x, so the
	// path of a file:///C:/x URL can be sent as it is, and any other path that starts with a single
	// slash or backslash, such as \x, is on the drive of the working directory. Percent escapes are
	// not decoded.
	// Required.
	Path string `json:"path"`
	// The version of the copy the client already has, from an earlier result for the same path. If the
	// file still has it, the result has not_modified and no ticket.
	IfNoneMatch *string `json:"if_none_match,omitempty"`
}

// TerminalDownloadBeginResult contains the result of [Conn.TerminalDownloadBegin].
type TerminalDownloadBeginResult struct {
	// A single-use ticket to send in the HELLO message that opens the data connection. Only a data
	// connection from the same user can use it. Left out with not_modified.
	Ticket *string `json:"ticket,omitempty"`
	// How long the ticket stays valid after the server issues it, in milliseconds. Left out with
	// not_modified.
	ExpiresInMs *int64 `json:"expires_in_ms,omitempty"`
	// The file still has the version named in if_none_match, so the client's copy is current. There is
	// no ticket and nothing to download.
	NotModified *bool `json:"not_modified,omitempty"`
	// The absolute path of the file, with symlinks left as they are.
	Path string `json:"path"`
	// The file's name: the last element of path.
	Name string `json:"name"`
	// The file's size in bytes when it was opened, for showing progress only. The stream may carry
	// more or fewer bytes if the file changes.
	Size int64 `json:"size"`
	// The file's modification time when it was opened, as an RFC 3339 timestamp. Programs can set it
	// to anything, so use version to tell whether the file changed.
	ModifiedAt string `json:"modified_at"`
	// An opaque string that changes whenever the file's contents may have, for caching. The same path
	// with the same version has the same contents. Left out when the file changed within the last
	// second, or when the server can't tell, and then the download must not be cached.
	Version *string `json:"version,omitempty"`
}

// TerminalDownloadBeginReply contains the result and event sequence from [Conn.TerminalDownloadBegin].
type TerminalDownloadBeginReply struct {
	Result TerminalDownloadBeginResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalDropArgs contains arguments for [Conn.TerminalDrop].
type TerminalDropArgs struct {
	// The cell the items were dropped on, counted as in a mouse event. Left out when the drop has no
	// position, as for a paste or a picked attachment. A drop with no position is not a drop on the
	// top left cell.
	At *FSDragArgsAt `json:"at,omitempty"`
	// The dropped items, from a source block's drag output or from the client's own machine. Include
	// path only when the target block has the same host_id as the machine that holds the item. Never
	// include ref.
	Items []FSDropArgsItemItem `json:"items,omitzero"`
}

// TerminalDropResult contains the result of [Conn.TerminalDrop].
type TerminalDropResult struct {
	// The items whose content the target wants, each with the data ref to send it to. Left out when
	// the target needs nothing more.
	Send []FSDropResultSendItem `json:"send,omitempty"`
}

// TerminalDropReply contains the result and event sequence from [Conn.TerminalDrop].
type TerminalDropReply struct {
	Result TerminalDropResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalFormatArgs contains arguments for [Conn.TerminalFormat].
type TerminalFormatArgs struct {
	// The format to return: 'text' for plain text, 'html' for HTML with inline styles, or 'vt' for
	// escape sequences that redraw the screen with its colors and styles. Defaults to 'text'.
	// See [TerminalFormatText], [TerminalFormatHTML], or [TerminalFormatVT].
	Format *string `json:"format,omitempty"`
	// Return only this part of the terminal. If left out, the reply holds the whole scrollback and
	// live screen. Both ends are included, and they may be given in either order. If from is left out,
	// the area starts at the first cell of the scrollback. If to is left out, it ends at the last cell
	// of the live screen. For example, {"from": {"tag": "active", "x": 0, "y": 0}} is only the live
	// screen, and {"to": "cursor"} is everything up to the cursor. Older servers ignore area and
	// return everything, so the reply may hold more than the area.
	Area *TerminalFormatArgsArea `json:"area,omitempty"`
	// Remove spaces from the end of each line.
	Trim *bool `json:"trim,omitempty"`
	// Join lines that the terminal wrapped because they were too long, so each line of output is one
	// line the program wrote.
	Unwrap *bool `json:"unwrap,omitempty"`
	// Include the selected character sets. Only used with the vt format.
	ExtraCharsets *bool `json:"extra_charsets,omitempty"`
	// Include the cursor position. Only used with the vt format.
	ExtraCursor *bool `json:"extra_cursor,omitempty"`
	// Include the hyperlink in effect at the cursor. Only used with the vt format.
	ExtraHyperlink *bool `json:"extra_hyperlink,omitempty"`
	// Include keyboard modes such as modifyOtherKeys. Only used with the vt format.
	ExtraKeyboard *bool `json:"extra_keyboard,omitempty"`
	// Include the state of the Kitty keyboard protocol. Only used with the vt format.
	ExtraKittyKeyboard *bool `json:"extra_kitty_keyboard,omitempty"`
	// Include terminal modes that differ from their defaults. Only used with the vt format.
	ExtraModes *bool `json:"extra_modes,omitempty"`
	// Include the color palette. Only used with the vt format.
	ExtraPalette *bool `json:"extra_palette,omitempty"`
	// Include the character protection mode. Only used with the vt format.
	ExtraProtection *bool `json:"extra_protection,omitempty"`
	// Include the reported working directory. Only used with the vt format.
	ExtraPWD *bool `json:"extra_pwd,omitempty"`
	// Include the scrolling region. Only used with the vt format.
	ExtraScrollingRegion *bool `json:"extra_scrolling_region,omitempty"`
	// Include the text style in effect at the cursor. Only used with the vt format.
	ExtraStyle *bool `json:"extra_style,omitempty"`
	// Include the tab stops. Only used with the vt format.
	ExtraTabstops *bool `json:"extra_tabstops,omitempty"`
	// The most bytes of content to return, measured once it is encoded as a JSON string. If more
	// output remains, the reply has an id, and you read the rest with blob_read. Values above 983040
	// (960 KiB) are lowered to that. Zero or left out returns the whole output in one reply, and the
	// call fails with too_large if the output doesn't fit. Must not be negative.
	MaxBytes *int64 `json:"max_bytes,omitempty"`
}

type TerminalFormatArgsArea struct {
	// The first cell, either 'cursor' or a point such as {"tag": "active", "x": 0, "y": 0}. If left
	// out, the area starts at the first cell of the scrollback.
	From any `json:"from,omitempty"`
	// The last cell, either 'cursor' or a point such as {"tag": "active", "x": 79, "y": 23}. If left
	// out, the area ends at the last cell of the live screen. It has the same fields as `area.from`.
	To any `json:"to,omitempty"`
	// If true, the area is the block of cells with from and to at opposite corners, such as one column
	// of a full-screen program. If false or left out, the area is every cell from from to to, read
	// like text.
	Rectangle *bool `json:"rectangle,omitempty"`
}

// TerminalFormatResult contains the result of [Conn.TerminalFormat].
type TerminalFormatResult struct {
	// The screen and scrollback in the requested format, or only the area if the request set one. If
	// id is set, this is only the first part.
	Content string `json:"content"`
	// Set only when more output remains. To read the rest, call blob_read with this id and with offset
	// set to the length of content in bytes. A reply without id holds the whole output.
	ID *int64 `json:"id,omitempty"`
	// The length of the whole output in bytes. Sent only when the request set max_bytes, and left out
	// when it is 0.
	Total *int64 `json:"total,omitempty"`
	// True if content is the whole output. Sent only when the request set max_bytes. Older servers
	// never send it, so check id instead to tell whether more output remains.
	EOF *bool `json:"eof,omitempty"`
}

// TerminalFormatReply contains the result and event sequence from [Conn.TerminalFormat].
type TerminalFormatReply struct {
	Result TerminalFormatResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalInputArgs contains arguments for [Conn.TerminalInput].
type TerminalInputArgs struct {
	// What to send, in order. Each part has exactly one of text, paste, or key. All parts are sent in
	// one write, so no other input can land between them.
	// Required.
	Parts []TerminalInputArgsPartItem `json:"parts"`
}

type TerminalInputArgsPartItem struct {
	// Text to send exactly as given, as write sends its data. It may contain escape sequences.
	Text *string `json:"text,omitempty"`
	// Text to send as a paste. If the program has turned on bracketed paste, the text is wrapped in
	// paste markers. Otherwise each newline becomes a carriage return. Control characters that could
	// act as commands are replaced with spaces.
	Paste *string `json:"paste,omitempty"`
	// A key to press and release, such as enter or ctrl+c, written as in a key binding. It is encoded
	// for the program's keyboard modes and does not trigger key bindings.
	Key *string `json:"key,omitempty"`
}

// TerminalInputResult contains the result of [Conn.TerminalInput].
type TerminalInputResult struct {
	// The number of bytes queued once every part was encoded.
	BytesWritten int64 `json:"bytes_written"`
}

// TerminalInputReply contains the result and event sequence from [Conn.TerminalInput].
type TerminalInputReply struct {
	Result TerminalInputResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalInputModeResult contains the result of [Conn.TerminalInputMode].
type TerminalInputModeResult struct {
	// True if typed characters appear on the screen. A program usually turns this off while it reads a
	// password.
	Echo bool `json:"echo"`
	// True if input reaches the program a line at a time, with backspace and similar keys handled
	// before the program sees it.
	Canonical bool `json:"canonical"`
	// True if keys such as Ctrl+C and Ctrl+Z send signals to the foreground process instead of
	// reaching it as input.
	Signals bool `json:"signals"`
}

// TerminalInputModeReply contains the result and event sequence from [Conn.TerminalInputMode].
type TerminalInputModeReply struct {
	Result TerminalInputModeResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalListDirArgs contains arguments for [Conn.TerminalListDir].
type TerminalListDirArgs struct {
	// The directory to list: an absolute path, ~ or a path under ~/ for the home directory, or a path
	// relative to the working directory of the terminal's foreground process. Empty lists that working
	// directory. On Windows, /C:/x names C:\x, so the path of a file:///C:/x URL can be sent as it is,
	// and any other path that starts with a single slash or backslash, such as \x, is on the drive of
	// the working directory. Percent escapes are not decoded.
	Path *string `json:"path,omitempty"`
	// Keep only entries whose names start with this text, ignoring case. Use it to narrow a listing
	// that came back truncated.
	Prefix *string `json:"prefix,omitempty"`
	// The most entries to return. Zero, negative, or left out means 2000.
	Limit *int64 `json:"limit,omitempty"`
	// Include entries that aren't directories, such as files, and mark each with file set to true.
	Files *bool `json:"files,omitempty"`
}

// TerminalListDirResult contains the result of [Conn.TerminalListDir].
type TerminalListDirResult struct {
	// The directory that was listed, as an absolute path. It is set even when the directory couldn't
	// be read.
	Path string `json:"path"`
	// The home directory of the terminal's program. Empty if the server can't tell.
	Home string `json:"home"`
	// Whether the directory could be read: 'ok', 'missing' (it doesn't exist), 'not_dir' (it, or a
	// directory on its path, isn't a directory), or 'denied' (the server isn't allowed to read it).
	Status string `json:"status"`
	// The matching entries, hidden ones included, in the order the filesystem returns them. Sorting
	// and hiding are up to the client. Empty unless status is 'ok'.
	Entries []TerminalListDirResultEntrieItem `json:"entries"`
	// True if some matching entries were left out because the listing reached limit or grew too large
	// for one reply. To see the rest, list again with a prefix.
	Truncated bool `json:"truncated"`
}

type TerminalListDirResultEntrieItem struct {
	// The entry's name within the directory.
	Name string `json:"name"`
	// True if the entry is a symbolic link. A link that leads nowhere is left out of the listing.
	Symlink *bool `json:"symlink,omitempty"`
	// True if the entry isn't a directory, or is a link to something that isn't. Only set when the
	// request sets files.
	File *bool `json:"file,omitempty"`
}

// TerminalListDirReply contains the result and event sequence from [Conn.TerminalListDir].
type TerminalListDirReply struct {
	Result TerminalListDirResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalModesResult contains the result of [Conn.TerminalModes].
type TerminalModesResult struct {
	// Which screen the terminal shows: 'primary', or 'alternate' while a full-screen program such as
	// an editor has switched to it with mode 47, 1047, or 1049. Treat any other value as 'primary'.
	Screen string `json:"screen"`
	// Every mode the terminal tracks, ANSI modes first, each group by number. Newer servers can add
	// modes, so look modes up by name or number and skip any you don't know.
	Modes []TerminalModesResultModeItem `json:"modes"`
}

type TerminalModesResultModeItem struct {
	// The mode's name, as Ghostty names it, such as 'bracketed_paste' or
	// 'alt_screen_save_cursor_clear_enter'.
	Name string `json:"name"`
	// The number a program sends to set or reset the mode, such as 2004 for bracketed paste.
	Number int64 `json:"number"`
	// True for an ANSI mode, which a program sets with ESC [ number h. Left out for a DEC private
	// mode, which a program sets with ESC [ ? number h. The two kinds are numbered separately, so the
	// same number can name one mode of each kind.
	Ansi *bool `json:"ansi,omitempty"`
	// True if the mode is on.
	Set bool `json:"set"`
	// True if the mode is on in a new terminal and after a reset. Left out if it is off. A mode whose
	// set differs from its default was changed by a program.
	Default *bool `json:"default,omitempty"`
}

// TerminalModesReply contains the result and event sequence from [Conn.TerminalModes].
type TerminalModesReply struct {
	Result TerminalModesResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalPortsResult contains the result of [Conn.TerminalPorts].
type TerminalPortsResult struct {
	// How complete ports is: 'ok' if every process in the terminal was looked at, 'partial' if some
	// could not be, so ports may be missing some, or 'unsupported' if this server cannot list ports
	// for this terminal. Treat any other value as 'partial'.
	Status string `json:"status"`
	// The ports that programs in the terminal listen on, sorted by port and then by address, with one
	// entry for each protocol, address and port. An empty array when nothing is listening.
	Ports []TerminalPortsResultPortItem `json:"ports"`
	// The processes that hold the ports, sorted by pid, with one entry for each, described as the
	// process method describes them. A pid in ports with no entry here is a process the server
	// couldn't describe. Each is described when its first port is found, so fields such as cwd show
	// their value from then.
	Processes []TerminalPortsResultProcesseItem `json:"processes"`
	// True if entries were left out from the end of ports so that the reply fits in one message.
	// processes then describes only the processes that the remaining entries name. Left out when
	// false.
	Truncated *bool `json:"truncated,omitempty"`
	// Set only when truncated is true. Names a stored copy of the whole reply, from the same scan.
	// Read it with blob_read from offset 0 until eof, and decode the text as a ports reply. The server
	// keeps it for a few minutes. Left out if the server couldn't store the copy.
	ID *int64 `json:"id,omitempty"`
}

type TerminalPortsResultPortItem struct {
	// The port number.
	Port int64 `json:"port"`
	// The address the socket is bound to, as an IP literal with no brackets, such as 127.0.0.1, ::1,
	// 0.0.0.0, or ::. An IPv4 address mapped into IPv6 is given as plain IPv4. An IPv6 link-local
	// address keeps its zone, an interface index, as in fe80::1%1.
	Address string `json:"address"`
	// The transport protocol, 'tcp' today. Skip an entry whose protocol you don't know.
	Protocol string `json:"protocol"`
	// When the server first saw this address and port held by this process in this terminal, as an RFC
	// 3339 timestamp. The server looks in the background, every second while there is output or input
	// in any terminal and every 5 minutes at most while nothing happens, and also when asked, so this
	// can be minutes after the port opened. It changes if the port closes and opens again or another
	// process holds it.
	FirstSeenAt string `json:"first_seen_at"`
	// The ID of the process that holds the socket, or the first started of several that share it. The
	// process is described by the entry in processes with the same pid. Left out when the server can't
	// tell which process holds the socket, such as a server started with sudo, and the reply is then
	// partial.
	PID *int64 `json:"pid,omitempty"`
}

type TerminalPortsResultProcesseItem struct {
	// The process ID.
	PID int64 `json:"pid"`
	// The user ID the process runs as on Unix, which shows when a command runs as another user, such
	// as with sudo. Zero on Windows.
	UserID int64 `json:"user_id"`
	// The name of the account the process runs as. Left out if it can't be looked up.
	User *string `json:"user,omitempty"`
	// The file name of the executable, such as zsh. When path is left out, the system's own name for
	// the process, which Linux limits to 15 bytes. To label a process, use the first of script, argv0,
	// and name that is present.
	Name string `json:"name"`
	// The absolute path of the executable, with symlinks resolved. Left out if it can't be read, as
	// for another user's process on Linux.
	Path *string `json:"path,omitempty"`
	// The absolute path the executable was started through, before symlinks were resolved, such as a
	// link in a bin directory. Present only when Rex can confirm it leads to the same file as path.
	InvokedPath *string `json:"invoked_path,omitempty"`
	// The first argument as the process shows it now, such as -zsh for a login shell, cut to 256
	// bytes. Rex never returns the other arguments, because they can hold secrets.
	Argv0 *string `json:"argv0,omitempty"`
	// For an interpreter such as node or python, the absolute path of the script it is running, as the
	// user named it. Left out for other programs.
	Script *string `json:"script,omitempty"`
	// The process's working directory, as an absolute path. Left out if it can't be read, as for
	// another user's process.
	CWD *string `json:"cwd,omitempty"`
}

// TerminalPortsReply contains the result and event sequence from [Conn.TerminalPorts].
type TerminalPortsReply struct {
	Result TerminalPortsResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalProcessResult contains the result of [Conn.TerminalProcess].
type TerminalProcessResult struct {
	// How the terminal's program exited. Null while it is still running, and for a terminal that
	// didn't start a program of its own.
	LastExit *TerminalProcessResultLastExit `json:"last_exit"`
	// The process the terminal started, usually a shell. On macOS a login shell runs under login, and
	// this describes login. Left out if there is no such process or it can't be read.
	Child *TerminalPortsResultProcesseItem `json:"child,omitempty"`
	// The process in the foreground, such as the shell at its prompt or the command it is running. For
	// a wrapper such as sudo, git, or cargo, it is the command the wrapper runs. Left out if it can't
	// be found or read. It has the same fields as `child`.
	Foreground *TerminalPortsResultProcesseItem `json:"foreground,omitempty"`
	// The processes between foreground and child, nearest first: the parent of foreground, then its
	// parent, and so on, ending with child. Left out when foreground is child, when there are more
	// than 16, or when one of them has exited.
	Ancestors []TerminalPortsResultProcesseItem `json:"ancestors,omitempty"`
	// The home directory that the terminal's program inherited, for showing and expanding ~ in paths.
	Home *string `json:"home,omitempty"`
}

type TerminalProcessResultLastExit struct {
	// The program's exit code, or -1 if it has none, as when a signal ended it.
	ExitCode int64 `json:"exit_code"`
	// Why the program failed, such as 'exit status 1'. Left out when it exited successfully.
	Error *string `json:"error,omitempty"`
}

// TerminalProcessReply contains the result and event sequence from [Conn.TerminalProcess].
type TerminalProcessReply struct {
	Result TerminalProcessResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalProgramResumeRecordsResult contains the result of [Conn.TerminalProgramResumeRecords].
type TerminalProgramResumeRecordsResult struct {
	// The terminal's records, newest report first. An empty array when it has none, including when the
	// terminal doesn't support Program Resume.
	Records []TerminalProgramResumeRecordsResultRecordItem `json:"records"`
}

type TerminalProgramResumeRecordsResultRecordItem struct {
	// The process the record belongs to. name is empty if the process exited before the server read
	// its name.
	Owner TerminalProgramResumeRecordsResultRecordItemOwner `json:"owner"`
	// The last element of the command's program, such as claude. Show it to name the record.
	Program string `json:"program"`
	// The directory to run the command in. Left out when it isn't known, and the program then starts
	// where a new shell would.
	CWD *string `json:"cwd,omitempty"`
	// The time the report gave, as an RFC 3339 timestamp. For a detected record, the time the terminal
	// detected the program.
	ReportedAt string `json:"reported_at"`
	// Where the record came from. Left out when the program reported the record itself. 'detected':
	// the program never reported, and a trust rule with detect set named it while it ran in the
	// terminal's foreground. Rex built the command from the command line the program was started with.
	// Treat a value you don't know as a record that no report set, and show it like any other.
	Source *string `json:"source,omitempty"`
	// True for the one record a restart of the terminal would resume. Left out for the others.
	Chosen *bool `json:"chosen,omitempty"`
	// True if Rex would run the command without asking the user first, because a trust rule names the
	// start of it. Left out for a record that isn't trusted.
	Trusted *bool `json:"trusted,omitempty"`
	// The name of the rule that trusts the record, such as claude. Set only when trusted is true.
	Rule *string `json:"rule,omitempty"`
	// Why Rex doesn't trust the record. 'wrapped': its process runs under a program, such as bwrap,
	// that running the command alone would leave out. 'no_rule': no trust rule names the command.
	// 'program_differs': its process isn't the program the command starts, or the command starts with
	// a path that ends in the program's name but leads to a file other than the one its process runs.
	// 'program_not_found': no absolute entry of the PATH its process was started with holds the
	// command's program, or that PATH couldn't be read and the process the shell started isn't named
	// after the program. 'program_in_dir': every file that PATH finds for the program lies inside the
	// directory the command starts in, and none of them is the running program. 'flag_not_listed': its
	// process was started with a flag the rule doesn't list. 'flag_value': a flag's values don't fit
	// the rule. 'word_excepted': its process was started with a subcommand, such as run in crush run,
	// that the rule lists in except because it means there is no interactive session. 'flags_differ':
	// the command goes on after the part the rule names, and the rule allows nothing there.
	// 'extra_argument': a detected program's command line has an argument that the rule doesn't name.
	// 'dir_not_allowed': the command would start outside the directories the rule allows.
	// 'launch_unreadable': the server couldn't read its process's command line. 'config_incomplete':
	// init.lua failed before it finished loading, so nothing is trusted. Treat a value you don't know
	// as not trusted, for a reason you can't name. Left out when there is no reason to give.
	UntrustedReason *string `json:"untrusted_reason,omitempty"`
	// The command that starts the program again, as a list of arguments that begins with the program.
	// For a trusted record, it is the command a restart would run, which Rex builds from the rule and
	// the command line the process was started with. Otherwise it is the reported command, or only the
	// program's name for a detected record. It can hold a secret, such as a token passed as a flag, so
	// don't log it.
	Command []string `json:"command"`
	// The command from the report, when it differs from command. Left out when they are the same. It
	// can hold a secret, so don't log it.
	ReportedCommand []string `json:"reported_command,omitempty"`
	// The environment variables a restart would set for command, as NAME=value entries sorted by name.
	// Set only for a trusted record, and left out when there are none. Rex reads them from the
	// environment the process was started with, and the trust rule decides which of them come back. A
	// value can hold a secret, so don't log it.
	Env []string `json:"env,omitempty"`
	// The absolute path of the file a restart runs for the first element of command, such as
	// /opt/homebrew/bin/codex. Rex either found it in the PATH the process was started with, or took
	// it from the start of the reported command after checking that it leads to the running program.
	// Set only for a trusted record whose command starts with a bare name, and left out otherwise.
	ProgramPath *string `json:"program_path,omitempty"`
}

type TerminalProgramResumeRecordsResultRecordItemOwner struct {
	// The process ID.
	PID int64 `json:"pid"`
	// The process's name, found the same way as name in the result of process. Compare it as well as
	// pid, because the system reuses process IDs.
	Name string `json:"name"`
}

// TerminalProgramResumeRecordsReply contains the result and event sequence from [Conn.TerminalProgramResumeRecords].
type TerminalProgramResumeRecordsReply struct {
	Result TerminalProgramResumeRecordsResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalProgramStatusResult contains the result of [Conn.TerminalProgramStatus].
type TerminalProgramStatusResult struct {
	// Every record, sorted by id. The root record comes first, and each parent comes before its
	// children. Empty if no program has reported a status.
	Records []TerminalProgramStatusResultRecordItem `json:"records"`
}

type TerminalProgramStatusResultRecordItem struct {
	// The record's ID. A slash separates a parent from a child, as in build/test. Left out for the
	// root record, which holds the reports that give no ID.
	ID *string `json:"id,omitempty"`
	// What the program says it is doing: 'idle', 'working', 'done', 'blocked' (waiting for the user),
	// or 'error'. Treat a value you don't know as 'idle'.
	State string `json:"state"`
	// What a blocked program is waiting for: 'permission', 'question', or 'auth' (a password or other
	// credential). Left out if the program didn't say. Treat a value you don't know as if it were left
	// out.
	Kind *string `json:"kind,omitempty"`
	// How far along the program is, as a percentage from 0 to 100. Only working and blocked records
	// have one, and only if the program reported it.
	Progress *int64 `json:"progress,omitempty"`
	// The program's name, such as cargo or terraform, exactly as it reported it.
	App *string `json:"app,omitempty"`
	// The name of the program the record belongs to: app if it is set, or else the app of the nearest
	// parent record that has one. Left out if no record in the chain has an app.
	EffectiveApp *string `json:"effective_app,omitempty"`
	// A short label for the record, such as the name of a task. It comes from the program, so show it
	// as plain text.
	Title *string `json:"title,omitempty"`
	// One line of text describing the status. Show it as plain text. A client may shorten it but
	// shouldn't try to interpret it.
	Msg *string `json:"msg,omitempty"`
	// When the report arrived, by the server's clock, as an RFC 3339 timestamp.
	UpdatedAt string `json:"updated_at"`
	// The terminal's foreground process when the report arrived. Left out if the server couldn't tell.
	Owner *TerminalProgramResumeRecordsResultRecordItemOwner `json:"owner,omitempty"`
}

// TerminalProgramStatusReply contains the result and event sequence from [Conn.TerminalProgramStatus].
type TerminalProgramStatusReply struct {
	Result TerminalProgramStatusResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalPWDResult contains the result of [Conn.TerminalPWD].
type TerminalPWDResult struct {
	// The reported directory: a file:// URL when the program used OSC 7, or a plain path otherwise.
	// Left out if no directory has been reported or a reset cleared it.
	PWD *string `json:"pwd,omitempty"`
	// The process that reported the directory. Left out if pwd is left out or the server couldn't
	// tell.
	Owner *TerminalProgramResumeRecordsResultRecordItemOwner `json:"owner,omitempty"`
}

// TerminalPWDReply contains the result and event sequence from [Conn.TerminalPWD].
type TerminalPWDReply struct {
	Result TerminalPWDResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalResizeArgs contains arguments for [Conn.TerminalResize].
type TerminalResizeArgs struct {
	// The width in columns, that is, characters per line, from 1 to 65535.
	// Required.
	Columns int64 `json:"columns"`
	// The height in rows, from 1 to 65535.
	// Required.
	Rows int64 `json:"rows"`
	// The width of one character cell in pixels, from 1 to 65535. Send it together with
	// cell_height_px, or leave both out to keep the current cell size.
	CellWidthPx *int64 `json:"cell_width_px,omitempty"`
	// The height of one character cell in pixels, from 1 to 65535. Send it together with
	// cell_width_px, or leave both out to keep the current cell size.
	CellHeightPx *int64 `json:"cell_height_px,omitempty"`
}

// TerminalSetThemeArgs contains arguments for [Conn.TerminalSetTheme].
type TerminalSetThemeArgs struct {
	// The default text color, as hex RRGGBB or #RRGGBB, such as #d6deeb. Empty or left out uses the
	// built-in color.
	Foreground *string `json:"foreground,omitempty"`
	// The default background color, as hex RRGGBB or #RRGGBB, such as #011627. Empty or left out uses
	// the built-in color.
	Background *string `json:"background,omitempty"`
	// The cursor color, as hex RRGGBB or #RRGGBB, such as #80a4c2. Empty or left out uses the built-in
	// color.
	Cursor *string `json:"cursor,omitempty"`
	// Changes to the 256-color palette, each written as index=RRGGBB or index=#RRGGBB with an index
	// from 0 to 255, such as 1=#ef5350. Colors not listed keep their built-in values.
	Palette []string `json:"palette,omitzero"`
	// Whether the theme is 'light' or 'dark', which programs in the terminal can ask for. If empty,
	// the terminal decides from how bright background is, and treats no background as dark.
	// See [TerminalColorSchemeLight] or [TerminalColorSchemeDark].
	Scheme *string `json:"scheme,omitempty"`
}

// TerminalSizeResult contains the result of [Conn.TerminalSize].
type TerminalSizeResult struct {
	// The terminal's width in columns.
	Columns int64 `json:"columns"`
	// The terminal's height in rows.
	Rows int64 `json:"rows"`
	// The width of one character cell in pixels.
	CellWidthPx int64 `json:"cell_width_px"`
	// The height of one character cell in pixels.
	CellHeightPx int64 `json:"cell_height_px"`
	// The client that owns the block, whose size the terminal uses. Null if the block has no owner.
	Owner *string `json:"owner"`
	// The last size each client requested, the owner's included, newest first.
	Desired []TerminalSizeResultDesiredItem `json:"desired"`
}

type TerminalSizeResultDesiredItem struct {
	// The client that requested this size.
	ClientID *string `json:"client_id"`
	// The requested width in columns.
	Columns int64 `json:"columns"`
	// The requested height in rows.
	Rows int64 `json:"rows"`
	// When the server received the request, as an RFC 3339 timestamp.
	UpdatedAt string `json:"updated_at"`
}

// TerminalSizeReply contains the result and event sequence from [Conn.TerminalSize].
type TerminalSizeReply struct {
	Result TerminalSizeResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalTitleResult contains the result of [Conn.TerminalTitle].
type TerminalTitleResult struct {
	// The terminal's title, as a program last set it. Empty if no title is set.
	Title string `json:"title"`
	// The process that set the title, as title_changed reported it. Left out if no title is set, a
	// reset cleared it, or the server couldn't tell.
	Owner *TerminalProgramResumeRecordsResultRecordItemOwner `json:"owner,omitempty"`
}

// TerminalTitleReply contains the result and event sequence from [Conn.TerminalTitle].
type TerminalTitleReply struct {
	Result TerminalTitleResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalUploadBeginArgs contains arguments for [Conn.TerminalUploadBegin].
type TerminalUploadBeginArgs struct {
	// The data reference for the file's stream: upload: followed by a new UUID in lower-case canonical
	// form, which the client chooses.
	// Required.
	Ref string `json:"ref"`
	// The file's name. Only its last path component is used, without control characters.
	// Required.
	Name string `json:"name"`
	// The file's exact size in bytes.
	// Required.
	Size int64 `json:"size"`
	// An ID the client chooses for a group of files whose paths are typed together. Left out, the file
	// is uploaded on its own.
	Batch *string `json:"batch,omitempty"`
	// The file's position in its batch, from 0. Paths are typed in this order.
	Index *int64 `json:"index,omitempty"`
	// How many files the batch has. Required with batch.
	Count *int64 `json:"count,omitempty"`
}

// TerminalUploadBeginResult contains the result of [Conn.TerminalUploadBegin].
type TerminalUploadBeginResult struct {
	// A single-use ticket to send in the HELLO message that opens the data connection. Only a data
	// connection from the same user can use it.
	Ticket string `json:"ticket"`
	// How long the ticket stays valid after the server issues it, in milliseconds.
	ExpiresInMs int64 `json:"expires_in_ms"`
}

// TerminalUploadBeginReply contains the result and event sequence from [Conn.TerminalUploadBegin].
type TerminalUploadBeginReply struct {
	Result TerminalUploadBeginResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TerminalWriteArgs contains arguments for [Conn.TerminalWrite].
type TerminalWriteArgs struct {
	// The text to type. It can hold escape sequences for keys that aren't text, such as \u001b[A for
	// the up arrow.
	// Required.
	Data string `json:"data"`
}

// TerminalWriteResult contains the result of [Conn.TerminalWrite].
type TerminalWriteResult struct {
	// The number of bytes queued, which is the length of data in UTF-8 bytes, not characters.
	BytesWritten int64 `json:"bytes_written"`
}

// TerminalWriteReply contains the result and event sequence from [Conn.TerminalWrite].
type TerminalWriteReply struct {
	Result TerminalWriteResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}

// TunnelInfoResult contains the result of [Conn.TunnelInfo].
type TunnelInfoResult struct {
	// How the tunnel runs: dial or listen.
	Flavor string `json:"flavor"`
	// For a dial tunnel, the host and port it connects to, or the absolute path of the Unix socket it
	// connects to. A path starts with a slash, which a host and port never do. Left out for a listen
	// tunnel.
	Target *string `json:"target,omitempty"`
	// For a listen tunnel, the IP address and port it listens on, including the port it picked if it
	// was asked for port 0, or the absolute path of the Unix socket it listens on. A path starts with
	// a slash, which an IP address and port never do. Left out for a dial tunnel.
	Address *string `json:"address,omitempty"`
	// For a tunnel on a Unix socket, the path option it was created with, exactly as it was sent.
	// target or address holds the path the server resolved it to, which differs for a path that
	// started with ~/. Left out for a tunnel on a TCP address.
	RequestedPath *string `json:"requested_path,omitempty"`
	// True for a listen tunnel that is the SSH agent of the terminals in its session. address holds
	// the Unix socket the server chose for it. Left out otherwise.
	SSHAgent *bool `json:"ssh_agent,omitempty"`
	// For a dial tunnel, where the owner said it listens, if it said. Left out for a listen tunnel.
	ClientAddress *string `json:"client_address,omitempty"`
	// For a listen tunnel, where the owner said it connects to, if it said. Left out for a dial
	// tunnel.
	ClientTarget *string `json:"client_target,omitempty"`
	// The client that owned the tunnel most recently. It stays set after the tunnel loses its owner,
	// as it does as soon as the owner's connection drops, so it can be the owner of a tunnel that has
	// none now. Left out if the tunnel has had no owner since it was created or restored.
	LastOwner *string `json:"last_owner,omitempty"`
	// How many connections the tunnel is relaying now.
	Connections int64 `json:"connections"`
}

// TunnelInfoReply contains the result and event sequence from [Conn.TunnelInfo].
type TunnelInfoReply struct {
	Result TunnelInfoResult
	// Seq is the last event sequence queued before Rex started the request.
	Seq uint64
}
