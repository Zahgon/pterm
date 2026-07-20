package pterm

import (
	"io"
)

var DefaultParagraph = ParagraphPrinter{
	MaxWidth: GetTerminalWidth(),
}

type ParagraphPrinter struct {
	MaxWidth int
	Writer   io.Writer
}

func (p ParagraphPrinter) WithMaxWidth(width int) *ParagraphPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ParagraphPrinter) WithWriter(writer io.Writer) *ParagraphPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p ParagraphPrinter) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p ParagraphPrinter) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p ParagraphPrinter) Sprintf(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p ParagraphPrinter) Sprintfln(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p *ParagraphPrinter) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *ParagraphPrinter) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *ParagraphPrinter) Printf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *ParagraphPrinter) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *ParagraphPrinter) PrintOnError(a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *ParagraphPrinter) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}
