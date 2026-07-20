package main

import (
	"os"
	"time"

	"atomicgo.dev/keyboard"
)

func init() {
	if os.Getenv("CI") == "true" {
		go func() {
			time.Sleep(time.Second * 2)

			keyboard.SimulateKeyPress('a')
		}()
	}
}
