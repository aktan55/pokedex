package main

import (
	"fmt"
	"math/rand/v2"
)

func commandCatch(cfg *config, pokemonName string) error {
	catchText := fmt.Sprintf("Throwing a Pokeball at %s...", pokemonName)
	fmt.Println(catchText)
	pokemon, err := cfg.pokeapiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}
	r := rand.IntN(100)
	chance := int((255.0 - float64(pokemon.BaseExperience)) / 255.0 * 100)
	if r < chance {
		fmt.Println(pokemonName, " was caught!")
		cfg.pokedex[pokemonName] = pokemon
	} else {
		fmt.Println(pokemonName, " escaped")
	}
	return nil
}
