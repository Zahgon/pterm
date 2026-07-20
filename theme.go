package pterm

var (
	ThemeDefault = Theme{
		DefaultText:             Style{FgDefault, BgDefault},
		PrimaryStyle:            Style{FgLightCyan},
		SecondaryStyle:          Style{FgLightMagenta},
		HighlightStyle:          Style{Bold, FgYellow},
		InfoMessageStyle:        Style{FgLightCyan},
		InfoPrefixStyle:         Style{FgBlack, BgCyan},
		SuccessMessageStyle:     Style{FgGreen},
		SuccessPrefixStyle:      Style{FgBlack, BgGreen},
		WarningMessageStyle:     Style{FgYellow},
		WarningPrefixStyle:      Style{FgBlack, BgYellow},
		ErrorMessageStyle:       Style{FgLightRed},
		ErrorPrefixStyle:        Style{FgBlack, BgLightRed},
		FatalMessageStyle:       Style{FgLightRed},
		FatalPrefixStyle:        Style{FgLightWhite, BgRed, Bold},
		DescriptionMessageStyle: Style{FgDefault},
		DescriptionPrefixStyle:  Style{FgLightWhite, BgDarkGray},
		ScopeStyle:              Style{FgGray},
		ProgressbarBarStyle:     Style{FgCyan},
		ProgressbarTitleStyle:   Style{FgLightCyan},
		ProgressbarFillerStyle:  Style{FgDarkGray},
		HeaderTextStyle:         Style{FgBlack, Bold},
		HeaderBackgroundStyle:   Style{BgCyan},
		SpinnerStyle:            Style{FgLightCyan},
		SpinnerTextStyle:        Style{FgLightWhite},
		TableStyle:              Style{FgDefault},
		TableHeaderStyle:        Style{Bold, FgLightCyan},
		TableSeparatorStyle:     Style{FgGray},
		HeatmapStyle:            Style{FgDefault},
		HeatmapHeaderStyle:      Style{FgLightCyan},
		HeatmapSeparatorStyle:   Style{FgGray},
		SectionStyle:            Style{Bold, FgLightMagenta},
		BulletListTextStyle:     Style{FgDefault},
		BulletListBulletStyle:   Style{FgCyan},
		TreeStyle:               Style{FgGray},
		TreeTextStyle:           Style{FgDefault},
		LetterStyle:             Style{FgDefault},
		DebugMessageStyle:       Style{FgGray},
		DebugPrefixStyle:        Style{FgBlack, BgGray},
		BoxStyle:                Style{FgGray},
		BoxTextStyle:            Style{FgDefault},
		BoxTitleStyle:           Style{Bold, FgLightCyan},
		BarLabelStyle:           Style{FgLightCyan},
		BarStyle:                Style{FgCyan},
		TimerStyle:              Style{FgGray},
		LoggerTraceStyle:        Style{Bold, FgGray},
		LoggerDebugStyle:        Style{Bold, FgBlue},
		LoggerInfoStyle:         Style{Bold, FgCyan},
		LoggerWarnStyle:         Style{Bold, FgYellow},
		LoggerErrorStyle:        Style{Bold, FgRed},
		LoggerFatalStyle:        Style{Bold, FgLightWhite, BgRed},
		LoggerPrintStyle:        Style{Bold, FgWhite},
		LoggerFatalKeyStyle:     Style{FgRed, Bold},
		LoggerTimestampStyle:    Style{FgGray},
		LoggerCallerStyle:       Style{FgGray},
		HeatmapTextColor:        FgBlack,
		HeatmapColors:           []Color{BgRed, BgLightRed, BgYellow, BgLightYellow, BgLightGreen, BgGreen},
		HeatmapTextRGB:          RGB{0, 0, 0, false},
		HeatmapRGBRange:         []RGB{{R: 255, G: 0, B: 0, Background: true}, {R: 255, G: 165, B: 0, Background: true}, {R: 0, G: 255, B: 0, Background: true}},
		Checkmark: Checkmark{
			Checked:   Green("✓"),
			Unchecked: Red("✗"),
		},
	}
)

type Theme struct {
	DefaultText             Style
	PrimaryStyle            Style
	SecondaryStyle          Style
	HighlightStyle          Style
	InfoMessageStyle        Style
	InfoPrefixStyle         Style
	SuccessMessageStyle     Style
	SuccessPrefixStyle      Style
	WarningMessageStyle     Style
	WarningPrefixStyle      Style
	ErrorMessageStyle       Style
	ErrorPrefixStyle        Style
	FatalMessageStyle       Style
	FatalPrefixStyle        Style
	DescriptionMessageStyle Style
	DescriptionPrefixStyle  Style
	ScopeStyle              Style
	ProgressbarBarStyle     Style
	ProgressbarTitleStyle   Style

	ProgressbarFillerStyle Style
	HeaderTextStyle        Style
	HeaderBackgroundStyle  Style
	SpinnerStyle           Style
	SpinnerTextStyle       Style
	TimerStyle             Style
	TableStyle             Style
	TableHeaderStyle       Style
	TableSeparatorStyle    Style
	HeatmapStyle           Style
	HeatmapHeaderStyle     Style
	HeatmapSeparatorStyle  Style
	SectionStyle           Style
	BulletListTextStyle    Style
	BulletListBulletStyle  Style
	TreeStyle              Style
	TreeTextStyle          Style
	LetterStyle            Style
	DebugMessageStyle      Style
	DebugPrefixStyle       Style
	BoxStyle               Style
	BoxTextStyle           Style

	BoxTitleStyle Style
	BarLabelStyle Style
	BarStyle      Style

	LoggerTraceStyle Style
	LoggerDebugStyle Style
	LoggerInfoStyle  Style
	LoggerWarnStyle  Style
	LoggerErrorStyle Style
	LoggerFatalStyle Style
	LoggerPrintStyle Style

	LoggerFatalKeyStyle  Style
	LoggerTimestampStyle Style
	LoggerCallerStyle    Style

	HeatmapTextColor Color
	HeatmapColors    []Color
	HeatmapTextRGB   RGB
	HeatmapRGBRange  []RGB
	Checkmark        Checkmark
}

func (t Theme) WithPrimaryStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithSecondaryStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithHighlightStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithInfoMessageStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithInfoPrefixStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithSuccessMessageStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithSuccessPrefixStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithWarningMessageStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithWarningPrefixStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithErrorMessageStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithErrorPrefixStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithFatalMessageStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithFatalPrefixStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithDescriptionMessageStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithDescriptionPrefixStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithBulletListTextStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithBulletListBulletStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithLetterStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithDebugMessageStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithDebugPrefixStyle(style Style) Theme {
	_ = "STUB: not implemented"
	return *new(Theme)
}

func (t Theme) WithTreeStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithTreeTextStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithBoxStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithBoxTextStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithBarLabelStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }

func (t Theme) WithBarStyle(style Style) Theme { _ = "STUB: not implemented"; return *new(Theme) }
