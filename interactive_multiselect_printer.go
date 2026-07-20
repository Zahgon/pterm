package pterm

import (
	"atomicgo.dev/keyboard/keys"
)

var (
	DefaultInteractiveMultiselect = InteractiveMultiselectPrinter{
		TextStyle:              &ThemeDefault.PrimaryStyle,
		DefaultText:            "Please select your options",
		Options:                []string{},
		OptionStyle:            &ThemeDefault.DefaultText,
		DefaultOptions:         []string{},
		MaxHeight:              5,
		Selector:               "❯",
		SelectorStyle:          &ThemeDefault.SecondaryStyle,
		Filter:                 true,
		KeySelect:              keys.Enter,
		KeyConfirm:             keys.Tab,
		Checkmark:              &ThemeDefault.Checkmark,
		FilterInputPlaceholder: "[type to search]",
	}
)

type InteractiveMultiselectPrinter struct {
	DefaultText            string
	TextStyle              *Style
	Options                []string
	OptionStyle            *Style
	DefaultOptions         []string
	MaxHeight              int
	Selector               string
	SelectorStyle          *Style
	Filter                 bool
	Checkmark              *Checkmark
	OnInterruptFunc        func()
	ShowSelectedOptions    bool
	FilterInputPlaceholder string

	selectedOption        int
	selectedOptions       []int
	text                  string
	fuzzySearchString     string
	fuzzySearchMatches    []string
	displayedOptions      []string
	displayedOptionsStart int
	displayedOptionsEnd   int

	KeySelect keys.KeyCode

	KeyConfirm keys.KeyCode
}

func (p InteractiveMultiselectPrinter) WithOptions(options []string) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithDefaultOptions(options []string) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithDefaultText(text string) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithMaxHeight(maxHeight int) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithFilter(b ...bool) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithKeySelect(keySelect keys.KeyCode) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithKeyConfirm(keyConfirm keys.KeyCode) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithCheckmark(checkmark *Checkmark) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithOnInterruptFunc(exitFunc func()) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithShowSelectedOptions(b ...bool) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p InteractiveMultiselectPrinter) WithFilterInputPlaceholder(text string) *InteractiveMultiselectPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p *InteractiveMultiselectPrinter) Show(text ...string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p InteractiveMultiselectPrinter) findOptionByText(text string) int {
	_ = "STUB: not implemented"
	return 0
}

func (p *InteractiveMultiselectPrinter) isSelected(optionText string) bool {
	_ = "STUB: not implemented"
	return false
}

func (p *InteractiveMultiselectPrinter) selectOption(optionText string) {
	_ = "STUB: not implemented"
	return
}

func (p *InteractiveMultiselectPrinter) renderSelectMenu() string {
	_ = "STUB: not implemented"
	return ""
}

func (p InteractiveMultiselectPrinter) renderFinishedMenu() string {
	_ = "STUB: not implemented"
	return ""
}

func (p InteractiveMultiselectPrinter) renderSelector() string {
	_ = "STUB: not implemented"
	return ""
}
