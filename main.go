package main

import (
	"fmt"
	"log"

	"github.com/bedantchh/pokedexcli/internal/pokeapi"
)

func main() {
	pokeApiClient := pokeapi.NewClient()
	resp, err := pokeApiClient.ListLocationAreas()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp)
	// startRepl()
}
