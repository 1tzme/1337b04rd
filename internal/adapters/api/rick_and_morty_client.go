package api

import (
	"context"
	"net/http"
)

// RickAndMortyAPIClient implements the ports.APIClient interface
type RickAndMortyAPIClient struct {
	client  *http.Client
	baseURL string
}

// NewRickAndMortyAPIClient creates a new RickAndMortyAPIClient
func NewRickAndMortyAPIClient(baseURL string) *RickAndMortyAPIClient {
	return &RickAndMortyAPIClient{
		client:  &http.Client{},
		baseURL: baseURL,
	}
}

// GetCharacter gets a character by ID
func (c *RickAndMortyAPIClient) GetCharacter(ctx context.Context, id int) (map[string]interface{}, error) {
	// Empty implementation
	return nil, nil
}

// GetCharacters gets all characters (paginated)
func (c *RickAndMortyAPIClient) GetCharacters(ctx context.Context, page int) ([]map[string]interface{}, int, error) {
	// Empty implementation
	return nil, 0, nil
}

// GetTotalCharacters gets the total count of characters
func (c *RickAndMortyAPIClient) GetTotalCharacters(ctx context.Context) (int, error) {
	// Empty implementation
	return 0, nil
}
