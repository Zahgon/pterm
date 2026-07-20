package pterm

import (
	"io"
)

var (
	DefaultBasicText = BasicTextPrinter{}
)

type BasicTextPrinter struct {
	Style  *Style
	Writer io.Writer
}

func (p BasicTextPrinter) WithStyle(style *Style) *BasicTextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BasicTextPrinter) WithWriter(writer io.Writer) *BasicTextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BasicTextPrinter) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p BasicTextPrinter) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p BasicTextPrinter) Sprintf(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p BasicTextPrinter) Sprintfln(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p *BasicTextPrinter) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *BasicTextPrinter) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *BasicTextPrinter) Printf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *BasicTextPrinter) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *BasicTextPrinter) PrintOnError(a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *BasicTextPrinter) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}
