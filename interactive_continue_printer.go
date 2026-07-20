package pterm

var DefaultInteractiveContinue = InteractiveContinuePrinter{
	DefaultValueIndex: 0,
	DefaultText:       "Do you want to continue",
	TextStyle:         &ThemeDefault.PrimaryStyle,
	Options:           []string{"yes", "no", "all", "cancel"},
	OptionsStyle:      &ThemeDefault.SuccessMessageStyle,
	SuffixStyle:       &ThemeDefault.SecondaryStyle,
	Delimiter:         ": ",
}

type InteractiveContinuePrinter struct {
	DefaultValueIndex int
	DefaultText       string
	Delimiter         string
	TextStyle         *Style
	Options           []string
	OptionsStyle      *Style
	Handles           []string
	ShowShortHandles  bool
	SuffixStyle       *Style
	OnInterruptFunc   func()
}

func (p InteractiveContinuePrinter) WithDefaultText(text string) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithDefaultValueIndex(value int) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithDefaultValue(value string) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithTextStyle(style *Style) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithOptions(options []string) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithHandles(handles []string) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithShowShortHandles(b ...bool) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithOptionsStyle(style *Style) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithSuffixStyle(style *Style) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithOnInterruptFunc(exitFunc func()) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) WithDelimiter(delimiter string) *InteractiveContinuePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveContinuePrinter) Show(text ...string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (p InteractiveContinuePrinter) getShortHandles() []string {
	_ = "STUB: not implemented"
	return nil
}

func (p *InteractiveContinuePrinter) setDefaultHandles() { _ = "STUB: not implemented"; return }

func (p *InteractiveContinuePrinter) getSuffix() string { _ = "STUB: not implemented"; return "" }
