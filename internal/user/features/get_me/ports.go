package getme

import (
	"context"

	shared "github.com/ryanpzr/shopping-cart-api/internal/user/shared"
)

type Usecase interface {
	GetMe(ctx context.Context, userID int) (GetMeResponse, error)
}

type Repository = shared.Repository
