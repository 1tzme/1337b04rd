package api

import (
	"context"
	"encoding/json"
	"fmt"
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
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/character/"+fmt.Sprint(id), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	var result struct {
		Name  string `json:"name"`
		Image string `json:"image"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"name":  result.Name,
		"image": result.Image,
	}, nil
}
