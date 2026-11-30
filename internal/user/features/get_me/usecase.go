package getme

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

func (u *usecase) GetMe(ctx context.Context, userID int) (GetMeResponse, error) {
	user, err := u.repo.FindByID(ctx, userID)
	if err != nil {
		return GetMeResponse{}, usecaseerr.Map(err)
	}
	return GetMeResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
	}, nil
}
