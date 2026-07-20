package pterm

import (
	"io"
)

var (
	GrayBoxStyle = NewStyle(BgGray, FgLightWhite)
)

var (
	Info = PrefixPrinter{
		MessageStyle: &ThemeDefault.InfoMessageStyle,
		Prefix: Prefix{
			Style: &ThemeDefault.InfoPrefixStyle,
			Text:  " INFO  ",
		},
	}

	Warning = PrefixPrinter{
		MessageStyle: &ThemeDefault.WarningMessageStyle,
		Prefix: Prefix{
			Style: &ThemeDefault.WarningPrefixStyle,
			Text:  "WARNING",
		},
	}

	Success = PrefixPrinter{
		MessageStyle: &ThemeDefault.SuccessMessageStyle,
		Prefix: Prefix{
			Style: &ThemeDefault.SuccessPrefixStyle,
			Text:  "SUCCESS",
		},
	}

	Error = PrefixPrinter{
		MessageStyle: &ThemeDefault.ErrorMessageStyle,
		Prefix: Prefix{
			Style: &ThemeDefault.ErrorPrefixStyle,
			Text:  " ERROR ",
		},
	}

	Fatal = PrefixPrinter{
		MessageStyle: &ThemeDefault.FatalMessageStyle,
		Prefix: Prefix{
			Style: &ThemeDefault.FatalPrefixStyle,
			Text:  " FATAL ",
		},
		Fatal: true,
	}

	Debug = PrefixPrinter{
		MessageStyle: &ThemeDefault.DebugMessageStyle,
		Prefix: Prefix{
			Text:  " DEBUG ",
			Style: &ThemeDefault.DebugPrefixStyle,
		},
		Debugger: true,
	}

	Description = PrefixPrinter{
		MessageStyle: &ThemeDefault.DescriptionMessageStyle,
		Prefix: Prefix{
			Style: &ThemeDefault.DescriptionPrefixStyle,
			Text:  "Description",
		},
	}
)

type PrefixPrinter struct {
	Prefix           Prefix
	Scope            Scope
	MessageStyle     *Style
	Fatal            bool
	ShowLineNumber   bool
	LineNumberOffset int
	Writer           io.Writer

	Debugger bool
}

func (p PrefixPrinter) WithPrefix(prefix Prefix) *PrefixPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PrefixPrinter) WithScope(scope Scope) *PrefixPrinter { _ = "STUB: not implemented"; return nil }

func (p PrefixPrinter) WithMessageStyle(style *Style) *PrefixPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PrefixPrinter) WithFatal(b ...bool) *PrefixPrinter { _ = "STUB: not implemented"; return nil }

func (p PrefixPrinter) WithShowLineNumber(b ...bool) *PrefixPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PrefixPrinter) WithDebugger(b ...bool) *PrefixPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PrefixPrinter) WithLineNumberOffset(offset int) *PrefixPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PrefixPrinter) WithWriter(writer io.Writer) *PrefixPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *PrefixPrinter) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p PrefixPrinter) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p PrefixPrinter) Sprintf(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p PrefixPrinter) Sprintfln(format string, a ...any) string {
	_ = "STUB: not implemented"
	return ""
}

func (p *PrefixPrinter) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *PrefixPrinter) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *PrefixPrinter) Printf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *PrefixPrinter) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *PrefixPrinter) PrintOnError(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p *PrefixPrinter) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PrefixPrinter) GetFormattedPrefix() string { _ = "STUB: not implemented"; return "" }

func (p PrefixPrinter) GetWriter() io.Writer { _ = "STUB: not implemented"; return *new(io.Writer) }

type Prefix struct {
	Text  string
	Style *Style
}

type Scope struct {
	Text  string
	Style *Style
}

func checkFatal(p *PrefixPrinter) { _ = "STUB: not implemented"; return }
