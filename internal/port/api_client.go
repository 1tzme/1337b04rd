package port

import (
	"context"
)

type APIClient interface {
	GetCharacter(ctx context.Context, id int) (map[string]interface{}, error)
}
