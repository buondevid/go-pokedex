package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"go-pokedex/internal/pokeapi"
	"go-pokedex/internal/pokecache"
	"go-pokedex/repl"
)

// config holds pagination state and shared resources for location-area requests.
type config struct {
	Next     *string
	Previous *string
	Cache    *pokecache.Cache
}

func main() {
	cfg := &config{
		Cache: pokecache.NewCache(5 * time.Minute),
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		fields := repl.CleanInput(input)
		if len(fields) == 0 {
			continue
		}
		command := fields[0]
		args := fields[1:]

		switch command {
		case "help":
			cmdHelp(cfg, args)
		case "exit":
			cmdExit(cfg, args)
		case "map":
			cmdMap(cfg, args)
		case "mapb":
			cmdMapB(cfg, args)
		default:
			fmt.Printf("Unknown command: %s\n", command)
		}
	}
}

func cmdHelp(cfg *config, args []string) {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("  help   - show this help")
	fmt.Println("  exit   - exit the program")
	fmt.Println("  map    - list next 20 location areas")
	fmt.Println("  mapb   - list previous 20 location areas")
}

func cmdExit(cfg *config, args []string) {
	os.Exit(0)
}

func cmdMap(cfg *config, args []string) {
	url := ""
	if cfg.Next != nil {
		url = *cfg.Next
	} else {
		url = pokeapi.BaseURL + "/location-area/?limit=20"
	}
	resp, err := pokeapi.FetchLocationAreas(cfg.Cache, url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	cfg.Next = resp.Next
	cfg.Previous = resp.Previous
	for _, r := range resp.Results {
		fmt.Println(r.Name)
	}
}

func cmdMapB(cfg *config, args []string) {
	if cfg.Previous == nil {
		fmt.Println("You're on the first page")
		return
	}
	resp, err := pokeapi.FetchLocationAreas(cfg.Cache, *cfg.Previous)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	cfg.Next = resp.Next
	cfg.Previous = resp.Previous
	for _, r := range resp.Results {
		fmt.Println(r.Name)
	}
}
