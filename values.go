package gorex

// Layout node keys distinguish a block from a split in a layout argument.
const (
	LayoutBlockKey = "block"
	LayoutSplitKey = "split"
)

// Block layout keys describe the block to create.
const (
	LayoutFlavorKey  = "flavor"
	LayoutOptionsKey = "options"
	LayoutLabelKey   = "label"
)

// Split layout keys specify its direction, child nodes, and optional ratio.
const (
	LayoutDirectionKey = "direction"
	LayoutBeforeKey    = "before"
	LayoutAfterKey     = "after"
	LayoutRatioKey     = "ratio"
)

// Split directions for SessionNewSplit, SessionMoveBlock, SessionResizePane,
// and split nodes inside a layout.
const (
	SplitDirectionHorizontal = "horizontal"
	SplitDirectionVertical   = "vertical"
)

// Split sides identify where to place the new or moved pane relative to its anchor.
const (
	SplitSideBefore = "before"
	SplitSideAfter  = "after"
)

// Focus directions for SessionFocusDirection.
const (
	FocusDirectionLeft  = "left"
	FocusDirectionRight = "right"
	FocusDirectionUp    = "up"
	FocusDirectionDown  = "down"
)

// Event scopes for SessionAttachAll and SessionBootstrap.
const (
	EventScopeSession = "session"
	EventScopeAll     = "all"
)

// Ownership modes for SessionOwnBlock.
const (
	OwnershipModeTake    = "take"
	OwnershipModeRequest = "request"
)

// Layer states for SessionSetLayerState.
const (
	LayerStateNormal    = "normal"
	LayerStateMinimized = "minimized"
)

// Layer kinds returned by SessionView.
const (
	LayerKindTiled    = "tiled"
	LayerKindFloating = "floating"
)

// Target kinds for TargetResolve and TargetComplete.
const (
	TargetKindSession = "session"
	TargetKindWindow  = "window"
	TargetKindBlock   = "block"
	TargetKindClient  = "client"
)

// Resolution statuses returned by TargetResolve.
const (
	TargetStatusResolved  = "resolved"
	TargetStatusNotFound  = "not_found"
	TargetStatusAmbiguous = "ambiguous"
)

// Completion forms returned by TargetComplete.
const (
	TargetFormLabel   = "label"
	TargetFormOrdinal = "ordinal"
	TargetFormID      = "id"
)

// Kinds for ClientInfo and the ClientList filter.
const (
	ClientKindApp   = "app"
	ClientKindCLI   = "cli"
	ClientKindAgent = "agent"
	ClientKindOther = "other"
)

// Platforms for ClientInfo.
const (
	ClientPlatformMacOS   = "macos"
	ClientPlatformIOS     = "ios"
	ClientPlatformLinux   = "linux"
	ClientPlatformWindows = "windows"
	ClientPlatformFreeBSD = "freebsd"
	ClientPlatformWeb     = "web"
	ClientPlatformOther   = "other"
)

// Action origins for ClientAction and ClientPerform. CLI is for ClientPerform.
const (
	ActionOriginAPI     = "api"
	ActionOriginKey     = "key"
	ActionOriginPalette = "palette"
	ActionOriginCLI     = "cli"
)

// Action selections for the ServerActions field of ClientKeymapArgs.
const (
	KeymapServerActionsAll        = "all"
	KeymapServerActionsConfigured = "configured"
	KeymapServerActionsNone       = "none"
)

// Action kinds for ClientKeymap.
const (
	KeymapActionKindClient = "client"
	KeymapActionKindLua    = "lua"
	KeymapActionKindBlock  = "block"
)

// Input event types for BlockEvent.
const (
	BlockEventTypeKey   = "key"
	BlockEventTypePaste = "paste"
	BlockEventTypeMouse = "mouse"
	BlockEventTypeWheel = "wheel"
	BlockEventTypeFocus = "focus"
)

// Actions for ClientKey.
const (
	KeyActionPress   = "press"
	KeyActionRelease = "release"
	KeyActionRepeat  = "repeat"
)

// Modifier names for ClientKey. Join multiple modifiers with + in this order.
const (
	KeyModifierShift     = "shift"
	KeyModifierCtrl      = "ctrl"
	KeyModifierAlt       = "alt"
	KeyModifierSuper     = "super"
	KeyModifierCapsLock  = "caps_lock"
	KeyModifierNumLock   = "num_lock"
	KeyModifierShiftSide = "shift_side"
	KeyModifierCtrlSide  = "ctrl_side"
	KeyModifierAltSide   = "alt_side"
	KeyModifierSuperSide = "super_side"
)

// Focus actions for the payload of a BlockEventTypeFocus event.
const (
	FocusEventActionIn  = "in"
	FocusEventActionOut = "out"
)

// Output formats for TerminalFormat.
const (
	TerminalFormatText = "text"
	TerminalFormatHTML = "html"
	TerminalFormatVT   = "vt"
)

// Terminal area coordinates and the cursor position sentinel for TerminalFormat.
const (
	TerminalAreaTagActive  = "active"
	TerminalAreaTagScreen  = "screen"
	TerminalAreaTagHistory = "history"
	TerminalAreaCursor     = "cursor"
)

// Color schemes for TerminalSetTheme.
const (
	TerminalColorSchemeLight = "light"
	TerminalColorSchemeDark  = "dark"
)

// TerminalDataRefID identifies a terminal's output stream for DataConnect and
// SessionBootstrap.
const TerminalDataRefID = "terminal"

// Built-in block creators for SessionBootstrap's data ticket filters and
// creator names returned in session views.
const (
	AudioCreatorName      = "com.superlogical.audio"
	FSCreatorName         = "com.superlogical.fs"
	OnboardingCreatorName = "com.superlogical.onboarding"
	TerminalCreatorName   = "com.superlogical.terminal"
	TunnelCreatorName     = "com.superlogical.tunnel"
)

// Built-in block flavors for SessionNewBlock and layout creation methods.
const (
	AudioMicrophoneFlavor = AudioCreatorName + ".microphone"
	AudioSpeakerFlavor    = AudioCreatorName + ".speaker"
	FSFlavor              = FSCreatorName + ".fs"
	OnboardingFlavor      = OnboardingCreatorName + ".onboarding"
	TerminalShellFlavor   = TerminalCreatorName + ".shell"
	TunnelDialFlavor      = TunnelCreatorName + ".dial"
	TunnelListenFlavor    = TunnelCreatorName + ".listen"
)

// Error codes reported by APIError. Servers may also return newer codes.
const (
	ErrorCodeBadRequest        = "bad_request"
	ErrorCodeNotFound          = "not_found"
	ErrorCodeMethodNotFound    = "method_not_found"
	ErrorCodeSessionNotFound   = "session_not_found"
	ErrorCodeConflict          = "conflict"
	ErrorCodeNotSupported      = "not_supported"
	ErrorCodeRefused           = "refused"
	ErrorCodeClientUnavailable = "client_unavailable"
	ErrorCodeTooLarge          = "too_large"
	ErrorCodeRevisionTooLow    = "revision_too_low"
	ErrorCodeTimeout           = "timeout"
	ErrorCodeInternal          = "internal"
)
