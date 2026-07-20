package main

import "github.com/pterm/pterm"

func main() {

	pterm.DefaultHeader.Println("This is the default header!")

	pterm.Println()

	pterm.DefaultHeader.WithFullWidth().Println("This is a full-width header.")
}
