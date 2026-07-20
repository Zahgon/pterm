package pterm

func NewLettersFromString(text string) Letters { _ = "STUB: not implemented"; return *new(Letters) }

func NewLettersFromStringWithStyle(text string, style *Style) Letters {
	_ = "STUB: not implemented"
	return *new(Letters)
}

func NewLettersFromStringWithRGB(text string, rgb RGB) Letters {
	_ = "STUB: not implemented"
	return *new(Letters)
}

func NewBulletListFromStrings(s []string, padding string) BulletListPrinter {
	_ = "STUB: not implemented"
	return *new(BulletListPrinter)
}

func NewBulletListItemFromString(text string, padding string) BulletListItem {
	_ = "STUB: not implemented"
	return *new(BulletListItem)
}

func NewBulletListFromString(s string, padding string) BulletListPrinter {
	_ = "STUB: not implemented"
	return *new(BulletListPrinter)
}

func NewTreeFromLeveledList(leveledListItems LeveledList) TreeNode {
	_ = "STUB: not implemented"
	return *new(TreeNode)
}

func NewRGBFromHEX(hex string) (RGB, error) { _ = "STUB: not implemented"; return *new(RGB), nil }
