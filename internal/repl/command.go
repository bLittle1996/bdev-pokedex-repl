package repl

import "fmt"

type command struct {
	name     string
	desc     string
	callback func(repl *REPL, input []string) error
}

var commands map[string]command = map[string]command{}

func init() {
	commands["exit"] = command{name: "exit", desc: "Exit the Pokedex", callback: exit}
	commands["help"] = command{name: "help", desc: "Displays a help message", callback: help}
}

func exit(r *REPL, input []string) error {
	r.looping = false
	fmt.Println("Closing the Pokedex... Goodbye!")
	return nil
}

func help(r *REPL, input []string) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n")

	for _, v := range commands {
		fmt.Println(fmt.Sprintf("%s: %s", v.name, v.desc))
	}
	return nil
}
