package main

import "github.com/pterm/pterm"

func main() {

	pterm.EnableDebugMessages()

	pterm.Debug.Println("Hello, World!")
	pterm.Info.Println("Hello, World!")
	pterm.Success.Println("Hello, World!")
	pterm.Warning.Println("Hello, World!")

	pterm.Error.Println("Errors show the filename and linenumber inside the terminal!")

	pterm.Info.WithShowLineNumber().Println("Other PrefixPrinters can do that too!")

	pterm.Fatal.WithFatal(false).Println("Hello, World!")
}
