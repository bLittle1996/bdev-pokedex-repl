package repl

import (
	"slices"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{input: "   hello      world    ", expected: []string{"hello", "world"}},
		{input: "hello      world    ", expected: []string{"hello", "world"}},
		{input: "   hello      world", expected: []string{"hello", "world"}},
		{input: "hello      world", expected: []string{"hello", "world"}},
		{input: "hello world", expected: []string{"hello", "world"}},
	}

	for _, c := range cases {
		result := cleanInput(c.input)
		if !slices.Equal(result, c.expected) {
			t.Errorf("expected %v, got %v", c.expected, result)
		}
	}
}
