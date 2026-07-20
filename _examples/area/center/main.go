package main

import (
	"time"

	"github.com/pterm/pterm"
)

func main() {

	area, _ := pterm.DefaultArea.WithCenter().Start()

	for i := range 5 {
		area.Update(pterm.Sprintfln("Current count: %d\nAreas can update their content dynamically!", i))
		time.Sleep(time.Second)
	}

	area.Stop()
}
