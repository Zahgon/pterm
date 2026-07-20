package pterm

import (
	"github.com/pterm/pterm/internal/color"
)

func rgbColorLevel() color.Level { _ = "STUB: not implemented"; return *new(color.Level) }

type RGB struct {
	R          uint8
	G          uint8
	B          uint8
	Background bool
}

type RGBStyle struct {
	Options                []Color
	Foreground, Background RGB

	hasBg bool
}

func NewRGBStyle(foreground RGB, background ...RGB) RGBStyle {
	_ = "STUB: not implemented"
	return *new(RGBStyle)
}

func (p RGBStyle) AddOptions(opts ...Color) RGBStyle {
	_ = "STUB: not implemented"
	return *new(RGBStyle)
}

func (p RGBStyle) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p RGBStyle) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p RGBStyle) Printf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p RGBStyle) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p RGBStyle) PrintOnError(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p RGBStyle) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p RGBStyle) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p RGBStyle) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p RGBStyle) Sprintf(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (p RGBStyle) Sprintfln(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (p RGB) GetValues() (r, g, b uint8) { _ = "STUB: not implemented"; return 0, 0, 0 }

func NewRGB(r, g, b uint8, background ...bool) RGB { _ = "STUB: not implemented"; return *new(RGB) }

func (p RGB) Fade(minRGB, maxRGB, current float32, end ...RGB) RGB {
	_ = "STUB: not implemented"
	return *new(RGB)
}

func (p RGB) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p RGB) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p RGB) Sprintf(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (p RGB) Sprintfln(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (p RGB) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p RGB) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p RGB) Printf(format string, a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p RGB) Printfln(format string, a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p RGB) PrintOnError(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p RGB) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p RGB) ToRGBStyle() RGBStyle { _ = "STUB: not implemented"; return *new(RGBStyle) }
