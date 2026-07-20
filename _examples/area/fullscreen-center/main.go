package main

import (
	"time"

	"github.com/pterm/pterm"
)

func main() {

	area, _ := pterm.DefaultArea.WithFullscreen().WithCenter().Start()

	for i := range 5 {
		area.Update(pterm.Sprintf("Current count: %d\nAreas can update their content dynamically!", i))
		time.Sleep(time.Second)
	}

	area.Stop()
}
