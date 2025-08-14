package ports

import (
	"context"
)

// APIClient defines the interface for Rick and Morty API operations
type APIClient interface {
	// Get a character by ID
	GetCharacter(ctx context.Context, id int) (map[string]interface{}, error)

	// Get all characters (paginated)
	GetCharacters(ctx context.Context, page int) ([]map[string]interface{}, int, error)

	// Get total count of characters
	GetTotalCharacters(ctx context.Context) (int, error)
}
