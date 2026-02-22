package repl

import (
	"strings"
)

func cleanInput(input string) []string {
	trimmed := strings.TrimSpace(input)
	lowerCased := strings.ToLower(trimmed)
	fields := strings.Fields(lowerCased)

	return fields

}
