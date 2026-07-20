package pterm

import (
	"io"
	"strings"
)

type Panel struct {
	Data string
}

type Panels [][]Panel

var DefaultPanel = PanelPrinter{
	Padding: 1,
}

type PanelPrinter struct {
	Panels          Panels
	Padding         int
	BottomPadding   int
	SameColumnWidth bool
	BoxPrinter      BoxPrinter
	Writer          io.Writer
}

func (p PanelPrinter) WithPanels(panels Panels) *PanelPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PanelPrinter) WithPadding(padding int) *PanelPrinter { _ = "STUB: not implemented"; return nil }

func (p PanelPrinter) WithBottomPadding(bottomPadding int) *PanelPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PanelPrinter) WithSameColumnWidth(b ...bool) *PanelPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PanelPrinter) WithBoxPrinter(boxPrinter BoxPrinter) *PanelPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PanelPrinter) WithWriter(writer io.Writer) *PanelPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p PanelPrinter) getRawOutput() string { _ = "STUB: not implemented"; return "" }

func (p PanelPrinter) Srender() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (p PanelPrinter) preparedPanels() Panels { _ = "STUB: not implemented"; return *new(Panels) }

func (p PanelPrinter) sameColumnWidths() map[int]int { _ = "STUB: not implemented"; return nil }

func (p PanelPrinter) renderRow(ret *strings.Builder, row []Panel, columnWidths map[int]int) {
	_ = "STUB: not implemented"
	return
}

func (p PanelPrinter) Render() error { _ = "STUB: not implemented"; return nil }
