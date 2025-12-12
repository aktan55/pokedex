package main

import "fmt"

func commandPokedex(cfg *config, param string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("Your pokedex is empty")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for pokemonName, _ := range cfg.pokedex {
		text := fmt.Sprintf("- %s", pokemonName)

		fmt.Println(text)

	}
	return nil
}
