package pterm

import (
	"atomicgo.dev/cursor"
)

var DefaultInteractiveTextInput = InteractiveTextInputPrinter{
	DefaultText: "Input text",
	Delimiter:   ": ",
	TextStyle:   &ThemeDefault.PrimaryStyle,
	Mask:        "",
}

type InteractiveTextInputPrinter struct {
	TextStyle       *Style
	DefaultText     string
	DefaultValue    string
	Delimiter       string
	MultiLine       bool
	Mask            string
	OnInterruptFunc func()

	input         []string
	cursorXPos    int
	cursorYPos    int
	text          string
	startedTyping bool
}

func (p InteractiveTextInputPrinter) WithDefaultText(text string) *InteractiveTextInputPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveTextInputPrinter) WithDefaultValue(value string) *InteractiveTextInputPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveTextInputPrinter) WithTextStyle(style *Style) *InteractiveTextInputPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveTextInputPrinter) WithMultiLine(multiLine ...bool) *InteractiveTextInputPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveTextInputPrinter) WithMask(mask string) *InteractiveTextInputPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveTextInputPrinter) WithOnInterruptFunc(exitFunc func()) *InteractiveTextInputPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveTextInputPrinter) WithDelimiter(delimiter string) *InteractiveTextInputPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveTextInputPrinter) Show(text ...string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (p InteractiveTextInputPrinter) updateArea(area *cursor.Area) string {
	_ = "STUB: not implemented"
	return ""
}
