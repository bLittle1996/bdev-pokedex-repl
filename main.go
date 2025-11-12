package main

import (
	"os"

	"github.com/bLittle1996/pokedex/internal/repl"
)

func main() {
	repl := repl.New(os.Stdin)
	err := repl.Loop()

	if err != nil {
		panic(err)
	}
}
