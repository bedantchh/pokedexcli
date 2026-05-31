package main

import "github.com/bedantchh/pokedexcli/internal/pokeapi"

type config struct {
	pokeApiClient       pokeapi.Client
	nextLocationAreaURL *string
	prevLocationAeraURL *string
}

func main() {
	cfg := config{
		pokeApiClient: pokeapi.NewClient(),
	}
	startRepl(&cfg)
}
