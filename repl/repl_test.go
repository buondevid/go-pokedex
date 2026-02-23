package repl

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "lowercase with extra spaces",
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			name:     "uppercase with multiple spaces",
			input:    "HELLO    WORLD",
			expected: []string{"hello", "world"},
		},
		{
			name:     "mixed case single word",
			input:    "Charmander",
			expected: []string{"charmander"},
		},
		{
			name:     "empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "only whitespace",
			input:    "   \t\n  ",
			expected: []string{},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := CleanInput(c.input)

			if len(actual) != len(c.expected) {
				t.Errorf("CleanInput(%q) returned %d words, expected %d", c.input, len(actual), len(c.expected))
				return
			}

			for i := range actual {
				if actual[i] != c.expected[i] {
					t.Errorf("CleanInput(%q) word %d = %q, expected %q", c.input, i, actual[i], c.expected[i])
				}
			}
		})
	}
}
