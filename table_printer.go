package pterm

import (
	"encoding/csv"
	"io"
)

var DefaultTable = TablePrinter{
	Style:                   &ThemeDefault.TableStyle,
	HeaderStyle:             &ThemeDefault.TableHeaderStyle,
	HeaderRowSeparator:      "─",
	HeaderRowSeparatorStyle: &ThemeDefault.TableSeparatorStyle,
	Separator:               " │ ",
	SeparatorStyle:          &ThemeDefault.TableSeparatorStyle,
	RowSeparator:            "",
	RowSeparatorStyle:       &ThemeDefault.TableSeparatorStyle,
	LeftAlignment:           true,
	RightAlignment:          false,
}

type TableData [][]string

type TablePrinter struct {
	Style                   *Style
	HasHeader               bool
	HeaderStyle             *Style
	HeaderRowSeparator      string
	HeaderRowSeparatorStyle *Style
	Separator               string
	SeparatorStyle          *Style
	RowSeparator            string
	RowSeparatorStyle       *Style
	Data                    TableData
	Boxed                   bool
	LeftAlignment           bool
	RightAlignment          bool
	Writer                  io.Writer
	AlternateRowStyle       *Style
}

func (p TablePrinter) WithStyle(style *Style) *TablePrinter { _ = "STUB: not implemented"; return nil }

func (p TablePrinter) WithHasHeader(b ...bool) *TablePrinter { _ = "STUB: not implemented"; return nil }

func (p TablePrinter) WithHeaderStyle(style *Style) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithHeaderRowSeparator(separator string) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithHeaderRowSeparatorStyle(style *Style) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithSeparator(separator string) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithSeparatorStyle(style *Style) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithRowSeparator(separator string) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithRowSeparatorStyle(style *Style) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithData(data [][]string) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithCSVReader(reader *csv.Reader) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithBoxed(b ...bool) *TablePrinter { _ = "STUB: not implemented"; return nil }

func (p TablePrinter) WithLeftAlignment(b ...bool) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithRightAlignment(b ...bool) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithWriter(writer io.Writer) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TablePrinter) WithAlternateRowStyle(style *Style) *TablePrinter {
	_ = "STUB: not implemented"
	return nil
}

type table struct {
	rows            []row
	maxColumnWidths []int
}

type row struct {
	height int
	cells  []cell
}

type cell struct {
	width  int
	height int
	lines  []string
}

func (p TablePrinter) Srender() (string, error) { _ = "STUB: not implemented"; return "", nil }

func (p TablePrinter) renderRow(t table, r row) string { _ = "STUB: not implemented"; return "" }

func (p TablePrinter) Render() error { _ = "STUB: not implemented"; return nil }
