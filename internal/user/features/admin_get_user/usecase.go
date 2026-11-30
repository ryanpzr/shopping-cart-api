package admingetuser

import (
	"context"

	"github.com/ryanpzr/shopping-cart-api/internal/user/usecaseerr"
)

type usecase struct {
	repo Repository
}

func NewUsecase(repo Repository) Usecase {
	return &usecase{repo: repo}
}

func (u *usecase) GetUser(ctx context.Context, id int) (AdminUserResponse, error) {
	user, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return AdminUserResponse{}, usecaseerr.Map(err)
	}
	return AdminUserResponse{
		ID:           user.ID,
		Name:         user.Name,
		Email:        user.Email,
		Role:         user.Role,
		Status:       user.Status,
		TimeoutUntil: user.TimeoutUntil,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}, nil
}
