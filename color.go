package pterm

import (
	"github.com/pterm/pterm/internal/color"
)

var PrintColor = color.SupportsANSI()

func EnableColor() { _ = "STUB: not implemented"; return }

func DisableColor() { _ = "STUB: not implemented"; return }

const (
	FgBlack Color = iota + 30
	FgRed
	FgGreen
	FgYellow
	FgBlue
	FgMagenta
	FgCyan
	FgWhite

	FgDefault Color = 39
)

const (
	FgDarkGray Color = iota + 90
	FgLightRed
	FgLightGreen
	FgLightYellow
	FgLightBlue
	FgLightMagenta
	FgLightCyan
	FgLightWhite

	FgGray Color = 90
)

const (
	BgBlack Color = iota + 40
	BgRed
	BgGreen
	BgYellow
	BgBlue
	BgMagenta
	BgCyan
	BgWhite

	BgDefault Color = 49
)

const (
	BgDarkGray Color = iota + 100
	BgLightRed
	BgLightGreen
	BgLightYellow
	BgLightBlue
	BgLightMagenta
	BgLightCyan
	BgLightWhite

	BgGray Color = 100
)

const (
	Reset Color = iota
	Bold
	Fuzzy
	Italic
	Underscore
	Blink
	FastBlink
	Reverse
	Concealed
	Strikethrough
)

var (
	Red = FgRed.Sprint

	Cyan = FgCyan.Sprint

	Gray = FgGray.Sprint

	Blue = FgBlue.Sprint

	Black = FgBlack.Sprint

	Green = FgGreen.Sprint

	White = FgWhite.Sprint

	Yellow = FgYellow.Sprint

	Magenta = FgMagenta.Sprint

	Normal = FgDefault.Sprint

	LightRed = FgLightRed.Sprint

	LightCyan = FgLightCyan.Sprint

	LightBlue = FgLightBlue.Sprint

	LightGreen = FgLightGreen.Sprint

	LightWhite = FgLightWhite.Sprint

	LightYellow = FgLightYellow.Sprint

	LightMagenta = FgLightMagenta.Sprint
)

type Color uint8

func (c Color) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (c Color) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (c Color) Sprintf(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (c Color) Sprintfln(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (c Color) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (c Color) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (c Color) Printf(format string, a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (c Color) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (c Color) PrintOnError(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (c Color) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (c Color) String() string { _ = "STUB: not implemented"; return "" }

func (c Color) ToStyle() *Style { _ = "STUB: not implemented"; return nil }

type Style []Color

func NewStyle(colors ...Color) *Style { _ = "STUB: not implemented"; return nil }

func (s Style) Add(styles ...Style) Style { _ = "STUB: not implemented"; return *new(Style) }

func (s Style) RemoveColor(colors ...Color) Style { _ = "STUB: not implemented"; return *new(Style) }

func (s Style) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (s Style) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (s Style) Sprintf(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (s Style) Sprintfln(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (s Style) Print(a ...any) { _ = "STUB: not implemented"; return }

func (s Style) Println(a ...any) { _ = "STUB: not implemented"; return }

func (s Style) Printf(format string, a ...any) { _ = "STUB: not implemented"; return }

func (s Style) Printfln(format string, a ...any) { _ = "STUB: not implemented"; return }

func (s Style) Code() string { _ = "STUB: not implemented"; return "" }

func (s Style) String() string { _ = "STUB: not implemented"; return "" }

func colors2code(colors ...Color) string { _ = "STUB: not implemented"; return "" }
