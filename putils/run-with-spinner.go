package putils

import "github.com/pterm/pterm"

func RunWithSpinner(spinner *pterm.SpinnerPrinter, f func(spinner *pterm.SpinnerPrinter) error) error {
	_ = "STUB: not implemented"
	return nil
}

func RunWithDefaultSpinner(initialSpinnerText string, f func(spinner *pterm.SpinnerPrinter) error) error {
	_ = "STUB: not implemented"
	return nil
}
