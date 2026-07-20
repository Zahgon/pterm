package main

import (
	"github.com/pterm/pterm"
)

func main() {

	result, _ := pterm.DefaultInteractiveConfirm.
		WithDefaultText("Do you want to apply the update?").
		WithConfirmText("Apply").
		WithRejectText("Cancel").
		Show()

	pterm.Println()
	pterm.Info.Printfln("You answered: %s", boolToText(result))
}

func boolToText(b bool) string { _ = "STUB: not implemented"; return "" }
