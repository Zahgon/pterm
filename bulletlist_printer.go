package pterm

import (
	"io"
)

type BulletListItem struct {
	Level       int
	Text        string
	TextStyle   *Style
	Bullet      string
	BulletStyle *Style
}

func (p BulletListItem) WithLevel(level int) *BulletListItem { _ = "STUB: not implemented"; return nil }

func (p BulletListItem) WithText(text string) *BulletListItem {
	_ = "STUB: not implemented"
	return nil
}

func (p BulletListItem) WithTextStyle(style *Style) *BulletListItem {
	_ = "STUB: not implemented"
	return nil
}

func (p BulletListItem) WithBullet(bullet string) *BulletListItem {
	_ = "STUB: not implemented"
	return nil
}

func (p BulletListItem) WithBulletStyle(style *Style) *BulletListItem {
	_ = "STUB: not implemented"
	return nil
}

var DefaultBulletList = BulletListPrinter{
	Bullet:      "•",
	TextStyle:   &ThemeDefault.BulletListTextStyle,
	BulletStyle: &ThemeDefault.BulletListBulletStyle,
}

type BulletListPrinter struct {
	Items       []BulletListItem
	TextStyle   *Style
	Bullet      string
	BulletStyle *Style
	Writer      io.Writer
}

func (l BulletListPrinter) WithItems(items []BulletListItem) *BulletListPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (l BulletListPrinter) WithTextStyle(style *Style) *BulletListPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (l BulletListPrinter) WithBullet(bullet string) *BulletListPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (l BulletListPrinter) WithBulletStyle(style *Style) *BulletListPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (l BulletListPrinter) WithWriter(writer io.Writer) *BulletListPrinter {
	_ = "STUB: not implemented"
	return nil
}

func (l BulletListPrinter) Render() error { _ = "STUB: not implemented"; return nil }

func (l BulletListPrinter) Srender() (string, error) { _ = "STUB: not implemented"; return "", nil }
