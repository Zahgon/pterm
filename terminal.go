package pterm

var FallbackTerminalWidth = 80

var FallbackTerminalHeight = 10

var forcedTerminalWidth int

var forcedTerminalHeight int

func GetTerminalWidth() int { _ = "STUB: not implemented"; return 0 }

func GetTerminalHeight() int { _ = "STUB: not implemented"; return 0 }

func GetTerminalSize() (width, height int, err error) { _ = "STUB: not implemented"; return 0, 0, nil }

func SetForcedTerminalSize(width int, height int) { _ = "STUB: not implemented"; return }
