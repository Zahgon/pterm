package main

import "github.com/pterm/pterm"

func main() {

	primary := pterm.NewStyle(pterm.FgLightCyan, pterm.BgGray, pterm.Bold)
	secondary := pterm.NewStyle(pterm.FgLightGreen, pterm.BgWhite, pterm.Italic)

	primary.Println("Hello, World!")
	secondary.Println("Hello, World!")
}
