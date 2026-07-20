package pterm

import (
	"io"
)

var DefaultCenter = CenterPrinter{
	CenterEachLineSeparately: false,
}

type CenterPrinter struct {
	CenterEachLineSeparately bool
	Writer                   io.Writer
}

func (p CenterPrinter) WithCenterEachLineSeparately(b ...bool) *CenterPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p CenterPrinter) WithWriter(writer io.Writer) *CenterPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p CenterPrinter) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p CenterPrinter) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p CenterPrinter) Sprintf(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p CenterPrinter) Sprintfln(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p CenterPrinter) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p CenterPrinter) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p CenterPrinter) Printf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p CenterPrinter) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p CenterPrinter) PrintOnError(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p CenterPrinter) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}
