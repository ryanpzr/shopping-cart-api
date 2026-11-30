package updateme

import (
	"context"

	shared "github.com/ryanpzr/shopping-cart-api/internal/user/shared"
)

type Usecase interface {
	UpdateMe(ctx context.Context, userID int, req UpdateMeRequest) (UpdateMeResponse, error)
}

type Repository = shared.Repository
