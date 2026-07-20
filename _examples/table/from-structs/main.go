package main

import (
	"github.com/pterm/pterm/putils"
)

type User struct {
	Name  string
	Age   int
	Email string
}

func main() {
	users := []User{
		{Name: "Ada Lovelace", Age: 36, Email: "ada@example.com"},
		{Name: "Alan Turing", Age: 41, Email: "alan@example.com"},
		{Name: "Grace Hopper", Age: 85, Email: "grace@example.com"},
	}

	putils.DefaultTableFromStructSlice(users).WithHasHeader().Render()
}
