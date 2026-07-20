package pterm

import (
	"bytes"
	"io"
)

const rgbLegendSteps = 10

var DefaultHeatmap = HeatmapPrinter{
	AxisStyle:                  &ThemeDefault.HeatmapHeaderStyle,
	SeparatorStyle:             &ThemeDefault.HeatmapSeparatorStyle,
	VerticalSeparator:          "│",
	TopRightCornerSeparator:    "╰",
	TopLeftCornerSeparator:     "╯",
	BottomLeftCornerSeparator:  "╮",
	BottomRightCornerSeparator: "╭",
	HorizontalSeparator:        "─",
	TSeparator:                 "┬",
	TReverseSeparator:          "┴",
	LSeparator:                 "├",
	LReverseSeparator:          "┤",
	TCrossSeparator:            "┼",
	LegendLabel:                "Legend",
	Boxed:                      true,
	Grid:                       true,
	Legend:                     true,
	TextRGB:                    ThemeDefault.HeatmapTextRGB,
	RGBRange:                   ThemeDefault.HeatmapRGBRange,
	TextColor:                  ThemeDefault.HeatmapTextColor,
	Colors:                     ThemeDefault.HeatmapColors,

	EnableRGB: false,
}

type HeatmapData [][]float32

type HeatmapAxis struct {
	XAxis []string
	YAxis []string
}

type HeatmapPrinter struct {
	HasHeader                  bool
	AxisStyle                  *Style
	VerticalSeparator          string
	TopRightCornerSeparator    string
	TopLeftCornerSeparator     string
	BottomLeftCornerSeparator  string
	BottomRightCornerSeparator string
	HorizontalSeparator        string
	TSeparator                 string
	TReverseSeparator          string
	LSeparator                 string
	LReverseSeparator          string
	TCrossSeparator            string
	LegendLabel                string
	SeparatorStyle             *Style
	Data                       HeatmapData
	Axis                       HeatmapAxis
	Boxed                      bool
	Grid                       bool
	OnlyColoredCells           bool
	LegendOnlyColoredCells     bool
	EnableComplementaryColor   bool
	Legend                     bool
	CellSize                   int
	Colors                     []Color
	TextColor                  Color
	EnableRGB                  bool
	RGBRange                   []RGB
	TextRGB                    RGB
	Writer                     io.Writer

	minValue float32
	maxValue float32
}

var complementaryColors = map[Color]Color{
	BgBlack:        FgLightWhite,
	BgRed:          FgCyan,
	BgGreen:        FgMagenta,
	BgYellow:       FgBlue,
	BgBlue:         FgYellow,
	BgMagenta:      FgGreen,
	BgCyan:         FgRed,
	BgWhite:        FgBlack,
	BgDefault:      FgBlack,
	BgDarkGray:     FgLightWhite,
	BgLightRed:     FgLightCyan,
	BgLightGreen:   FgLightMagenta,
	BgLightYellow:  FgLightBlue,
	BgLightBlue:    FgLightYellow,
	BgLightMagenta: FgLightGreen,
	BgLightCyan:    FgLightRed,
	BgLightWhite:   FgBlack,
}

func (p HeatmapPrinter) WithAxisData(hd HeatmapAxis) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithAxisStyle(style *Style) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithSeparatorStyle(style *Style) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithData(data [][]float32) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithTextColor(color Color) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithTextRGB(rgb RGB) *HeatmapPrinter { _ = "STUB: not implemented"; return nil }

func (p HeatmapPrinter) WithBoxed(b ...bool) *HeatmapPrinter { _ = "STUB: not implemented"; return nil }

func (p HeatmapPrinter) WithGrid(b ...bool) *HeatmapPrinter { _ = "STUB: not implemented"; return nil }

func (p HeatmapPrinter) WithEnableRGB(b ...bool) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithOnlyColoredCells(b ...bool) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithLegendOnlyColoredCells(b ...bool) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithEnableComplementaryColor(b ...bool) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithLegend(b ...bool) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithCellSize(i int) *HeatmapPrinter { _ = "STUB: not implemented"; return nil }

func (p HeatmapPrinter) WithLegendLabel(s string) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithRGBRange(rgb ...RGB) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithColors(colors ...Color) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) WithWriter(writer io.Writer) *HeatmapPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p HeatmapPrinter) Srender() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (p HeatmapPrinter) columnWidth() int { _ = "STUB: not implemented"; return 0 }

func (p HeatmapPrinter) gridColumns() int { _ = "STUB: not implemented"; return 0 }

func (p HeatmapPrinter) writeGridLine(buffer *bytes.Buffer, colWidth int, left, cross, right string) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeRowSeparator(buffer *bytes.Buffer, colWidth int) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeRows(buffer *bytes.Buffer, colWidth int) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeCellSeparator(buffer *bytes.Buffer, lastCol bool) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeXAxisRow(buffer *bytes.Buffer, colWidth int) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) sprintCell(value float32, colWidth int) string {
	_ = "STUB: not implemented"
	return ""
}

func (p HeatmapPrinter) rgbStyleFor(value float32) RGBStyle {
	_ = "STUB: not implemented"
	return *new(RGBStyle)
}

func (p HeatmapPrinter) textColorFor(background Color) Color {
	_ = "STUB: not implemented"
	return *new(Color)
}

func (p HeatmapPrinter) writeLegend(buffer *bytes.Buffer, legendColWidth int) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeBoxedLegend(buffer *bytes.Buffer, legendColWidth int) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeLegendRow(buffer *bytes.Buffer, legendColWidth int) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeColorLegendCells(buffer *bytes.Buffer, legendColWidth int) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeRGBLegendCells(buffer *bytes.Buffer, legendColWidth int) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) writeLegendSeparatorRow(buffer *bytes.Buffer, legendColWidth int, top bool) {
	_ = "STUB: not implemented"
	return
}

func (p HeatmapPrinter) legendValue(i, steps int) float32 { _ = "STUB: not implemented"; return 0 }

func padCell(text string, width int, padLeft bool) string { _ = "STUB: not implemented"; return "" }

func centerAndShorten(f float32, lineLength int, onlyColor bool) string {
	_ = "STUB: not implemented"
	return ""
}

func getColor(minStep float32, maxStep float32, current float32, colors ...Color) Color {
	_ = "STUB: not implemented"
	return *new(Color)
}

func (p HeatmapPrinter) Render() error { _ = "STUB: not implemented"; return nil }

func (p HeatmapPrinter) errCheck() error { _ = "STUB: not implemented"; return nil }

func minMaxFloat32(s [][]float32) (float32, float32) { _ = "STUB: not implemented"; return 0, 0 }
