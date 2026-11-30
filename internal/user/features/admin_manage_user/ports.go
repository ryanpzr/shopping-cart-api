package adminmanageuser

import (
	"context"

	shared "github.com/ryanpzr/shopping-cart-api/internal/user/shared"
)

type Usecase interface {
	BanUser(ctx context.Context, targetID int) (ManageUserResponse, error)
	TimeoutUser(ctx context.Context, targetID, durationHours int) (ManageUserResponse, error)
	UnbanUser(ctx context.Context, targetID int) (ManageUserResponse, error)
}

type Repository = shared.Repository
