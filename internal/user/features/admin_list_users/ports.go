package adminlistusers

import (
	"context"

	shared "github.com/ryanpzr/shopping-cart-api/internal/user/shared"
)

type Usecase interface {
	ListUsers(ctx context.Context, page, limit int) (PaginatedResponse, error)
}

type Repository = shared.Repository
