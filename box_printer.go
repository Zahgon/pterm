package pterm

import (
	"io"
)

type BoxPrinter struct {
	Title             string
	TitleTopLeft      bool
	TitleTopRight     bool
	TitleTopCenter    bool
	TitleBottomLeft   bool
	TitleBottomRight  bool
	TitleBottomCenter bool

	TitleStyle              *Style
	TextStyle               *Style
	VerticalString          string
	BoxStyle                *Style
	HorizontalString        string
	TopRightCornerString    string
	TopLeftCornerString     string
	BottomLeftCornerString  string
	BottomRightCornerString string
	TopPadding              int
	BottomPadding           int
	RightPadding            int
	LeftPadding             int
	Writer                  io.Writer
}

var DefaultBox = BoxPrinter{
	VerticalString:          "│",
	TopRightCornerString:    "╰",
	TopLeftCornerString:     "╯",
	BottomLeftCornerString:  "╮",
	BottomRightCornerString: "╭",
	HorizontalString:        "─",
	BoxStyle:                &ThemeDefault.BoxStyle,
	TextStyle:               &ThemeDefault.BoxTextStyle,
	TitleStyle:              &ThemeDefault.BoxTitleStyle,
	RightPadding:            1,
	LeftPadding:             1,
	TopPadding:              0,
	BottomPadding:           0,
	TitleTopLeft:            true,
}

func (p BoxPrinter) WithTitle(str string) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithTitleStyle(style *Style) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithTitleTopLeft(b ...bool) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithTitleTopRight(b ...bool) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithTitleTopCenter(b ...bool) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithTitleBottomLeft(b ...bool) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithTitleBottomRight(b ...bool) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithTitleBottomCenter(b ...bool) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithBoxStyle(style *Style) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithTextStyle(style *Style) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithTopRightCornerString(str string) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithTopLeftCornerString(str string) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithBottomRightCornerString(str string) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithBottomLeftCornerString(str string) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithVerticalString(str string) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithHorizontalString(str string) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithTopPadding(padding int) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithBottomPadding(padding int) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithVerticalPadding(padding int) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithRightPadding(padding int) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithLeftPadding(padding int) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithHorizontalPadding(padding int) *BoxPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) WithPadding(padding int) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) WithWriter(writer io.Writer) *BoxPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) Sprint(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p BoxPrinter) Sprintln(a ...any) string { _ = "STUB: not implemented"; return "" }

func (p BoxPrinter) Sprintf(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (p BoxPrinter) Sprintfln(format string, a ...any) string { _ = "STUB: not implemented"; return "" }

func (p BoxPrinter) Print(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) Println(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) Printf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) Printfln(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BoxPrinter) PrintOnError(a ...any) *TextPrinter { _ = "STUB: not implemented"; return nil }

func (p BoxPrinter) PrintOnErrorf(format string, a ...any) *TextPrinter {
	_ = "STUB: not implemented"
	return nil
}
