package pterm

import (
	"io"
)

var DefaultSection = SectionPrinter{
	Style:           &ThemeDefault.SectionStyle,
	Level:           1,
	TopPadding:      1,
	BottomPadding:   1,
	IndentCharacter: "»",
}

type SectionPrinter struct {
	Style           *Style
	Level           int
	IndentCharacter string
	TopPadding      int
	BottomPadding   int
	Writer          io.Writer
}

func (p SectionPrinter) WithStyle(style *Style) *SectionPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p SectionPrinter) WithLevel(level int) *SectionPrinter { _ = "STUB: not implemented"; return nil }

func (p SectionPrinter) WithIndentCharacter(char string) *SectionPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p SectionPrinter) WithTopPadding(padding int) *SectionPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p SectionPrinter) WithBottomPadding(padding int) *SectionPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p SectionPrinter) WithWriter(writer io.Writer) *SectionPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p SectionPrinter) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p SectionPrinter) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p SectionPrinter) Sprintf(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p SectionPrinter) Sprintfln(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p *SectionPrinter) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *SectionPrinter) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *SectionPrinter) Printf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *SectionPrinter) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *SectionPrinter) PrintOnError(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *SectionPrinter) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}
