package main

import (
	"os"

	commands "github.com/raiashpanda007/mc/fs/internal"
)

func main() {
	switch os.Args[1] {
	case "list":
		commands.List(os.Args[2:])
	case "cat":
		commands.Cat(os.Args[2])
	}
}
