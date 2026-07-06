package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/PeterZhouDev/pokedexcli/internal/pokecache"
)

type config struct {
	Next     *string
	Previous *string
	Cache    pokecache.Cache
	Pokedex  map[string]PokeAPIPokemonResponse
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

func main() {
	initialURL := "https://pokeapi.co/api/v2/location-area"
	cfg := &config{
		Next:     &initialURL,
		Previous: nil,
		Cache:    pokecache.NewCache(5 * time.Minute),
		Pokedex:  make(map[string]PokeAPIPokemonResponse),
	}

	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		cleanedWords := cleanInput(scanner.Text())
		if len(cleanedWords) == 0 {
			continue
		}

		commandName := cleanedWords[0]
		args := cleanedWords[1:]

		cmd, exists := commands[commandName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		err := cmd.callback(cfg, args)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displays the next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <area_name>",
			description: "Displays all Pokémon found in a specific location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Attempts to catch a Pokémon and add it to your Pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "View stats, types, height, and weight of a caught Pokémon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays all caught Pokémon names in your Pokedex",
			callback:    commandPokedex,
		},
	}
}
