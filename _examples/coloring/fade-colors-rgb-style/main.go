package main

import (
	"github.com/pterm/pterm"
)

func main() {
	white := pterm.NewRGB(255, 255, 255)
	grey := pterm.NewRGB(128, 128, 128)
	black := pterm.NewRGB(0, 0, 0)
	red := pterm.NewRGB(255, 0, 0)
	purple := pterm.NewRGB(255, 0, 255)
	green := pterm.NewRGB(0, 255, 0)

	str1 := "RGB colors only work in Terminals which support TrueColor."
	str2 := "The background and foreground colors can be customized individually."
	str3 := "Styles can also be applied. For example: Bold or Italic."

	printFadedString(str1, white, purple, grey, black)
	printFadedString(str2, black, purple, red, red)
	printStyledString(str3, white, green, red, black)
}

func printFadedString(str string, fgStart, fgEnd, bgStart, bgEnd pterm.RGB) {
	_ = "STUB: not implemented"
	return
}

func printStyledString(str string, fgStart, fgEnd, bgStart, bgEnd pterm.RGB) {
	_ = "STUB: not implemented"
	return
}
