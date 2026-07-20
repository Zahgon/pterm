package pterm

var DefaultInteractiveConfirm = InteractiveConfirmPrinter{
	DefaultValue: false,
	DefaultText:  "Please confirm",
	TextStyle:    &ThemeDefault.PrimaryStyle,
	ConfirmText:  "Yes",
	ConfirmStyle: &ThemeDefault.SuccessMessageStyle,
	RejectText:   "No",
	RejectStyle:  &ThemeDefault.ErrorMessageStyle,
	SuffixStyle:  &ThemeDefault.SecondaryStyle,
	Delimiter:    ": ",
}

type InteractiveConfirmPrinter struct {
	DefaultValue    bool
	DefaultText     string
	Delimiter       string
	TextStyle       *Style
	ConfirmText     string
	ConfirmStyle    *Style
	RejectText      string
	RejectStyle     *Style
	SuffixStyle     *Style
	OnInterruptFunc func()
}

func (p InteractiveConfirmPrinter) WithDefaultText(text string) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithDefaultValue(value bool) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithTextStyle(style *Style) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithConfirmText(text string) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithConfirmStyle(style *Style) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithRejectText(text string) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithRejectStyle(style *Style) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithSuffixStyle(style *Style) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithOnInterruptFunc(exitFunc func()) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) WithDelimiter(delimiter string) *InteractiveConfirmPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveConfirmPrinter) Show(text ...string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (p InteractiveConfirmPrinter) getShortHandles() (string, string) {
	_ = "STUB: not implemented"
	return "", ""
}

func (p InteractiveConfirmPrinter) getSuffix() string { _ = "STUB: not implemented"; return "" }
