package api

import (
	"context"
	"testing"

	"1337b04rd/internal/adapter/api"
)

func TestGetCharacter(t *testing.T) {
	client := api.NewRickAndMortyAPIClient("https://rickandmortyapi.com/api")
	result, err := client.GetCharacter(context.Background(), 1) // Rick Sanchez
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
		return
	}

	name, ok := result["name"].(string)
	if !ok {
		t.Error("Expected name to be a string")
		return
	}
	if name == "" {
		t.Error("Expected non-empty name")
	}

	image, ok := result["image"].(string)
	if !ok {
		t.Error("Expected image to be a string")
		return
	}
	if image == "" {
		t.Error("Expected non-empty image URL")
	}
}
