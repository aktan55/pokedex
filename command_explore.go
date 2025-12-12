package main

import (
	"fmt"
)

func commandExplore(cfg *config, param string) error {
	locationAreaResp, err := cfg.pokeapiClient.GetLocationArea(param)
	if err != nil {
		return err
	}
	exploreText := fmt.Sprintf("Exploring %s...", param)
	fmt.Println(exploreText)
	fmt.Println("Found Pokemon:")
	for _, PokemonEncounter := range locationAreaResp.PokemonEncounters {
		fmt.Println(PokemonEncounter.Pokemon.Name)
	}
	return nil
}
