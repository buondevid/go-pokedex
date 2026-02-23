package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"go-pokedex/internal/pokeapi"
	"go-pokedex/internal/pokecache"
	"go-pokedex/repl"
)

// config holds pagination state and shared resources for location-area requests.
type config struct {
	Next         *string
	Previous     *string
	Cache        *pokecache.Cache
	UserPokemons map[string]pokeapi.Pokemon
}

func main() {
	cfg := &config{
		Cache:        pokecache.NewCache(5 * time.Minute),
		UserPokemons: make(map[string]pokeapi.Pokemon),
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
			}
			break // EOF or error
		}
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
		case "explore":
			cmdExplore(cfg, args)
		case "catch":
			cmdCatch(cfg, args)
		case "inspect":
			cmdInspect(cfg, args)
		case "pokedex":
			cmdPokedex(cfg)
		default:
			fmt.Printf("Unknown command: %s\n", command)
		}
	}
}

func cmdHelp(cfg *config, args []string) {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("  help              - show this help message")
	fmt.Println("  exit              - exit the Pokedex")
	fmt.Println("  map               - list next 20 location areas")
	fmt.Println("  mapb              - list previous 20 location areas")
	fmt.Println("  explore <area>    - list Pokemon in a location area")
	fmt.Println("  catch <pokemon>  - try to catch a Pokemon")
	fmt.Println("  inspect <pokemon> - view details of a caught Pokemon")
	fmt.Println("  pokedex          - list all caught Pokemon")
}

func cmdExit(cfg *config, args []string) {
	fmt.Println("Closing the Pokedex... Goodbye!")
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

func cmdExplore(cfg *config, args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: explore <area_name>")
		return
	}
	areaName := args[0]
	fmt.Printf("Exploring %s...\n", areaName)
	resp, err := pokeapi.FetchLocationAreaDetail(cfg.Cache, areaName)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Found Pokemon:")
	for _, enc := range resp.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
}

func cmdCatch(cfg *config, args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: catch <pokemon>")
		return
	}
	pokemon := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	resp, err := pokeapi.CatchPokemon(cfg.Cache, pokemon)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	baseExp := resp.BaseExperience
	catchThreshold := 40 + rand.Intn(30) // Random threshold between 40-70 for variety
	if baseExp-rand.Intn(baseExp) < catchThreshold {
		fmt.Printf("%s was caught!\n", pokemon)
		cfg.UserPokemons[strings.ToLower(resp.Name)] = resp
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}
}

func cmdInspect(cfg *config, args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: inspect <pokemon>")
		return
	}
	pokemon := strings.ToLower(args[0])
	e, ok := cfg.UserPokemons[pokemon]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return
	}

	fmt.Printf("Name: %s\n", e.Name)
	fmt.Printf("Height: %d\n", e.Height)
	fmt.Printf("Weight: %d\n", e.Weight)
	fmt.Println("Stats:")
	for _, s := range e.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range e.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}
}

func cmdPokedex(cfg *config) {
	if len(cfg.UserPokemons) == 0 {
		fmt.Println("You haven't caught any pokemon yet!")
		return
	}

	fmt.Println("Your Pokedex:")
	for p := range cfg.UserPokemons {
		fmt.Println("  - " + p)
	}
}
