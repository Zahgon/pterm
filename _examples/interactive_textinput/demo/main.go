package main

import (
	"github.com/pterm/pterm"
)

func main() {

	result, _ := pterm.DefaultInteractiveTextInput.Show()

	pterm.Println()
	pterm.Info.Printfln("You answered: %s", result)
}
