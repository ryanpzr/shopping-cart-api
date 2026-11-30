package admingetuser

import (
	"context"

	shared "github.com/ryanpzr/shopping-cart-api/internal/user/shared"
)

type Usecase interface {
	GetUser(ctx context.Context, id int) (AdminUserResponse, error)
}

type Repository = shared.Repository
