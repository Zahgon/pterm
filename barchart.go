package pterm

import (
	"io"
	"strings"
)

type BarChartPrinter struct {
	Writer     io.Writer
	Bars       Bars
	Horizontal bool
	ShowValue  bool

	Height int

	Width                  int
	VerticalBarCharacter   string
	HorizontalBarCharacter string
}

var (
	DefaultBarChart = BarChartPrinter{
		Horizontal:             false,
		VerticalBarCharacter:   "██",
		HorizontalBarCharacter: "█",

		Height: GetTerminalHeight() * 2 / 3,
		Width:  GetTerminalWidth() * 2 / 3,
	}
)

func (p BarChartPrinter) WithBars(bars Bars) *BarChartPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BarChartPrinter) WithVerticalBarCharacter(char string) *BarChartPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BarChartPrinter) WithHorizontalBarCharacter(char string) *BarChartPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BarChartPrinter) WithHorizontal(b ...bool) *BarChartPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BarChartPrinter) WithHeight(value int) *BarChartPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BarChartPrinter) WithWidth(value int) *BarChartPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BarChartPrinter) WithShowValue(b ...bool) *BarChartPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BarChartPrinter) WithWriter(writer io.Writer) *BarChartPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p BarChartPrinter) getRawOutput() string { _ = "STUB: not implemented"; return "" }

type barRenderParams struct {
	repeatCount int
	bar         Bar

	positiveChartPartHeight int
	negativeChartPartHeight int
	positiveChartPartWidth  int
	negativeChartPartWidth  int

	indent    string
	showValue bool

	moveUp    bool
	moveRight bool
}

func (p BarChartPrinter) renderPositiveVerticalBar(out *strings.Builder, rp barRenderParams) {
	_ = "STUB: not implemented"
	return
}

func (p BarChartPrinter) renderNegativeVerticalBar(out *strings.Builder, rp barRenderParams) {
	_ = "STUB: not implemented"
	return
}

func (p BarChartPrinter) renderPositiveHorizontalBar(out *strings.Builder, rp barRenderParams) {
	_ = "STUB: not implemented"
	return
}

func (p BarChartPrinter) renderNegativeHorizontalBar(out *strings.Builder, rp barRenderParams) {
	_ = "STUB: not implemented"
	return
}

func (p BarChartPrinter) Srender() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (p BarChartPrinter) themedBars() Bars { _ = "STUB: not implemented"; return *new(Bars) }

func (p BarChartPrinter) barStats() (minValue, maxValue, maxLabelHeight int) {
	_ = "STUB: not implemented"
	return 0, 0, 0
}

func (p BarChartPrinter) srenderHorizontal(minBarValue, maxBarValue, maxAbsBarValue int) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (p BarChartPrinter) srenderVertical(minBarValue, maxBarValue, maxAbsBarValue, maxLabelHeight int) string {
	_ = "STUB: not implemented"
	return ""
}

func joinBarColumns(renderedBars []string) string { _ = "STUB: not implemented"; return "" }

func intAbs(value int) int { _ = "STUB: not implemented"; return 0 }

func (p BarChartPrinter) Render() error { _ = "STUB: not implemented"; return nil }
