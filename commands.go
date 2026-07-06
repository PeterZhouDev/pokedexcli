package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
)

// PokeAPIResponse maps the paginated location area schema
type PokeAPIResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// PokeAPIExploreResponse maps the detail schema for a specific location area
type PokeAPIExploreResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

// PokeAPIPokemonResponse updated with structural nested layouts for stats and types
type PokeAPIPokemonResponse struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *config, args []string) error {
	if cfg.Next == nil {
		return fmt.Errorf("you have reached the end of the world")
	}
	return fetchAndPrintLocations(cfg, *cfg.Next)
}

func commandMapb(cfg *config, args []string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	return fetchAndPrintLocations(cfg, *cfg.Previous)
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a location area name to explore")
	}

	areaName := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + areaName

	fmt.Printf("Exploring %s...\n", areaName)

	var bodyBytes []byte
	if cachedData, found := cfg.Cache.Get(url); found {
		bodyBytes = cachedData
	} else {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode == http.StatusNotFound {
			return fmt.Errorf("location area not found: %s", areaName)
		} else if res.StatusCode > 299 {
			return fmt.Errorf("failed request with status code: %d", res.StatusCode)
		}

		bodyBytes, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		cfg.Cache.Add(url, bodyBytes)
	}

	var exploreRes PokeAPIExploreResponse
	if err := json.Unmarshal(bodyBytes, &exploreRes); err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range exploreRes.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a Pokémon name to catch")
	}

	pokemonName := args[0]
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	var bodyBytes []byte
	if cachedData, found := cfg.Cache.Get(url); found {
		bodyBytes = cachedData
	} else {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode == http.StatusNotFound {
			return fmt.Errorf("pokemon not found: %s", pokemonName)
		} else if res.StatusCode > 299 {
			return fmt.Errorf("failed request with status code: %d", res.StatusCode)
		}

		bodyBytes, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		cfg.Cache.Add(url, bodyBytes)
	}

	var pokemon PokeAPIPokemonResponse
	if err := json.Unmarshal(bodyBytes, &pokemon); err != nil {
		return err
	}

	chance := rand.Intn(pokemon.BaseExperience)

	if chance < 40 {
		fmt.Printf("%s was caught!\n", pokemonName)
		cfg.Pokedex[pokemonName] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a Pokémon name to inspect")
	}

	pokemonName := args[0]

	// Lookup the pokemon in your map cache
	pokemon, caught := cfg.Pokedex[pokemonName]
	if !caught {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	// Print the requested text details formatting explicitly
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}

func fetchAndPrintLocations(cfg *config, url string) error {
	var bodyBytes []byte
	if cachedData, found := cfg.Cache.Get(url); found {
		bodyBytes = cachedData
	} else {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("failed request with status code: %d", res.StatusCode)
		}

		bodyBytes, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		cfg.Cache.Add(url, bodyBytes)
	}

	var apiRes PokeAPIResponse
	if err := json.Unmarshal(bodyBytes, &apiRes); err != nil {
		return err
	}

	cfg.Next = apiRes.Next
	cfg.Previous = apiRes.Previous

	for _, area := range apiRes.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandPokedex(cfg *config, args []string) error {
	if len(cfg.Pokedex) == 0 {
		fmt.Println("Your Pokedex is empty. Go catch some Pokémon!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range cfg.Pokedex {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}
