package main

import (
	"github.com/pterm/pterm"
)

func main() {

	result, _ := pterm.DefaultInteractiveConfirm.Show()

	pterm.Println()
	pterm.Info.Printfln("You answered: %s", boolToText(result))
}

func boolToText(b bool) string { _ = "STUB: not implemented"; return "" }
