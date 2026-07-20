package pterm

import (
	"io"
)

var (
	DefaultHeader = HeaderPrinter{
		TextStyle:       &ThemeDefault.HeaderTextStyle,
		BackgroundStyle: &ThemeDefault.HeaderBackgroundStyle,
		Margin:          5,
	}
)

type HeaderPrinter struct {
	TextStyle       *Style
	BackgroundStyle *Style
	Margin          int
	FullWidth       bool
	Writer          io.Writer
}

func (p HeaderPrinter) WithTextStyle(style *Style) *HeaderPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeaderPrinter) WithBackgroundStyle(style *Style) *HeaderPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeaderPrinter) WithMargin(margin int) *HeaderPrinter { _ = "STUB: not implemented"; return nil }

func (p HeaderPrinter) WithFullWidth(b ...bool) *HeaderPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeaderPrinter) WithWriter(writer io.Writer) *HeaderPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeaderPrinter) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func splitText(text string, width int) string { _ = "STUB: not implemented"; return "" }

func (p HeaderPrinter) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p HeaderPrinter) Sprintf(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p HeaderPrinter) Sprintfln(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p *HeaderPrinter) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *HeaderPrinter) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *HeaderPrinter) Printf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *HeaderPrinter) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *HeaderPrinter) PrintOnError(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *HeaderPrinter) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}
