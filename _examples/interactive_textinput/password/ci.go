package main

import (
	"os"
	"time"

	"atomicgo.dev/keyboard"
	"atomicgo.dev/keyboard/keys"
)

func init() {
	if os.Getenv("CI") == "true" {
		go func() {
			time.Sleep(time.Second)
			input := "Hello, World!"
			for _, r := range input {
				if r == '\n' {
					keyboard.SimulateKeyPress(keys.Enter)
				} else {
					keyboard.SimulateKeyPress(r)
				}
				time.Sleep(time.Millisecond * 250)
			}

			keyboard.SimulateKeyPress(keys.Enter)
		}()
	}
}
