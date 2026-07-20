package pterm

var (
	DefaultInteractiveSelect = InteractiveSelectPrinter{
		TextStyle:              &ThemeDefault.PrimaryStyle,
		DefaultText:            "Please select an option",
		Options:                []string{},
		OptionStyle:            &ThemeDefault.DefaultText,
		DefaultOption:          "",
		MaxHeight:              5,
		Selector:               "❯",
		SelectorStyle:          &ThemeDefault.SecondaryStyle,
		Filter:                 true,
		FilterInputPlaceholder: "[type to search]",
	}
)

type InteractiveSelectPrinter struct {
	TextStyle              *Style
	DefaultText            string
	Options                []string
	OptionStyle            *Style
	DefaultOption          string
	MaxHeight              int
	Selector               string
	SelectorStyle          *Style
	OnInterruptFunc        func()
	Filter                 bool
	FilterInputPlaceholder string

	selectedOption        int
	result                string
	text                  string
	fuzzySearchString     string
	fuzzySearchMatches    []string
	displayedOptions      []string
	displayedOptionsStart int
	displayedOptionsEnd   int
}

func (p InteractiveSelectPrinter) WithDefaultText(text string) *InteractiveSelectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveSelectPrinter) WithOptions(options []string) *InteractiveSelectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveSelectPrinter) WithDefaultOption(option string) *InteractiveSelectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveSelectPrinter) WithMaxHeight(maxHeight int) *InteractiveSelectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveSelectPrinter) WithOnInterruptFunc(exitFunc func()) *InteractiveSelectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveSelectPrinter) WithFilter(b ...bool) *InteractiveSelectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveSelectPrinter) WithFilterInputPlaceholder(text string) *InteractiveSelectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *InteractiveSelectPrinter) Show(text ...string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (p *InteractiveSelectPrinter) renderSelectMenu() string { _ = "STUB: not implemented"; return "" }

func (p InteractiveSelectPrinter) renderFinishedMenu() string { _ = "STUB: not implemented"; return "" }

func (p InteractiveSelectPrinter) renderSelector() string { _ = "STUB: not implemented"; return "" }
