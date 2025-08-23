package main

import (
	"1337b04rd/internal/adapter/api"
	"context"
	"fmt"
)

func TestGetCharacter() {
	client := api.NewRickAndMortyAPIClient("https://rickandmortyapi.com/api")
	result, err := client.GetCharacter(context.Background(), 1) // Rick Sanchez
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Name:", result["name"])
	fmt.Println("Image:", result["image"])
}

func main() {
	TestGetCharacter()
}
