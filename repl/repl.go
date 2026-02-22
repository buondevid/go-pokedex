package repl

import (
	"strings"
)

// CleanInput trims, lowercases, and splits input into words.
func CleanInput(input string) []string {
	trimmed := strings.TrimSpace(input)
	lowerCased := strings.ToLower(trimmed)
	fields := strings.Fields(lowerCased)

	return fields

}
