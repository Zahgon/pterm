package pterm

import (
	"io"
)

type TreeNode struct {
	Children []TreeNode
	Text     string
}

type LeveledList []LeveledListItem

type LeveledListItem struct {
	Level int
	Text  string
}

var DefaultTree = TreePrinter{
	TreeStyle:            &ThemeDefault.TreeStyle,
	TextStyle:            &ThemeDefault.TreeTextStyle,
	TopRightCornerString: "└",
	HorizontalString:     "─",
	TopRightDownString:   "├",
	VerticalString:       "│",
	RightDownLeftString:  "",
	Indent:               2,
}

type TreePrinter struct {
	Root                 TreeNode
	TreeStyle            *Style
	TextStyle            *Style
	TopRightCornerString string
	TopRightDownString   string
	HorizontalString     string
	VerticalString       string

	RightDownLeftString string
	Indent              int
	Writer              io.Writer
}

func (p TreePrinter) WithTreeStyle(style *Style) *TreePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TreePrinter) WithTextStyle(style *Style) *TreePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TreePrinter) WithTopRightCornerString(s string) *TreePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TreePrinter) WithTopRightDownStringOngoing(s string) *TreePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TreePrinter) WithHorizontalString(s string) *TreePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TreePrinter) WithVerticalString(s string) *TreePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TreePrinter) WithRightDownLeftString(s string) *TreePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TreePrinter) WithRoot(root TreeNode) *TreePrinter { _ = "STUB: not implemented"; return nil }

func (p TreePrinter) WithIndent(indent int) *TreePrinter { _ = "STUB: not implemented"; return nil }

func (p TreePrinter) WithWriter(writer io.Writer) *TreePrinter {
	_ = "STUB: not implemented"
	return nil
}

func (p TreePrinter) Render() error { _ = "STUB: not implemented"; return nil }

func (p TreePrinter) Srender() (string, error) { _ = "STUB: not implemented"; return "", nil }

func walkOverTree(list []TreeNode, p TreePrinter, prefix string) string {
	_ = "STUB: not implemented"
	return ""
}
