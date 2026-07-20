package pterm

type TextPrinter interface {
	Sprint(a ...any) string

	Sprintln(a ...any) string

	Sprintf(format string, a ...any) string

	Sprintfln(format string, a ...any) string

	Print(a ...any) *TextPrinter

	Println(a ...any) *TextPrinter

	Printf(format string, a ...any) *TextPrinter

	Printfln(format string, a ...any) *TextPrinter

	PrintOnError(a ...any) *TextPrinter

	PrintOnErrorf(format string, a ...any) *TextPrinter
}
