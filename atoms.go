package pterm

type Checkmark struct {
	Checked   string
	Unchecked string
}

type Bars []Bar

type Bar struct {
	Label      string
	Value      int
	Style      *Style
	LabelStyle *Style
}

func (p Bar) WithLabel(s string) *Bar { _ = "STUB: not implemented"; return nil }

func (p Bar) WithLabelStyle(style *Style) *Bar { _ = "STUB: not implemented"; return nil }

func (p Bar) WithValue(value int) *Bar { _ = "STUB: not implemented"; return nil }

func (p Bar) WithStyle(style *Style) *Bar { _ = "STUB: not implemented"; return nil }
