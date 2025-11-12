package repl

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

const prompt = "Pokedex > "

func cleanInput(text string) []string {
	trimmed := strings.TrimSpace(text)
	split := strings.Split(trimmed, " ")
	output := []string{}

	for _, s := range split {
		if len(s) > 0 {
			output = append(output, strings.TrimSpace(s))
		}
	}

	return output
}

type REPL struct {
	scanner *bufio.Scanner
	looping bool
}

func New(r io.Reader) *REPL {
	repl := &REPL{
		scanner: bufio.NewScanner(r),
	}

	return repl
}

func (r *REPL) Read() ([]string, error) {
	fmt.Print(prompt)
	r.scanner.Scan()

	if r.scanner.Err() != nil {
		return nil, r.scanner.Err()
	}

	return cleanInput(r.scanner.Text()), nil
}

func (r *REPL) Eval(input []string) error {
	rootCmd := input[0]

	cmd, ok := commands[rootCmd]

	if !ok {
		return help(r, input)
	}

	return cmd.callback(r, input)
}

func (r *REPL) Print(output ...any) error {
	_, err := fmt.Println(output...)
	return err
}

func (r *REPL) Loop() error {
	r.looping = true
	for r.looping {
		input, err := r.Read()

		if err != nil {
			return err
		}

		err = r.Eval(input)

		if err != nil {
			return err
		}
	}

	return nil
}
