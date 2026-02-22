package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()

		fields := strings.Fields(strings.ToLower(strings.TrimSpace(input)))
		// fmt.Printf("Your command was: %s\n", fields[0])
		command := fields[0]

		if command == "map" {
			
		}
	}
}
