package updateme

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

func (u *usecase) UpdateMe(ctx context.Context, userID int, req UpdateMeRequest) (UpdateMeResponse, error) {
	current, err := u.repo.FindByID(ctx, userID)
	if err != nil {
		return UpdateMeResponse{}, usecaseerr.Map(err)
	}

	// Partial update: keep existing values when the request field is empty.
	// Role and status are not in the request body — protection is structural.
	finalName := current.Name
	if req.Name != "" {
		finalName = req.Name
	}

	// A taken email is reported by the repository (unique constraint), so two
	// concurrent requests cannot both win.
	finalEmail := current.Email
	if req.Email != "" {
		finalEmail = req.Email
	}

	updated, err := u.repo.UpdateProfile(ctx, userID, finalName, finalEmail)
	if err != nil {
		return UpdateMeResponse{}, usecaseerr.Map(err)
	}

	return UpdateMeResponse{
		ID:        updated.ID,
		Name:      updated.Name,
		Email:     updated.Email,
		Role:      updated.Role,
		Status:    updated.Status,
		CreatedAt: updated.CreatedAt,
		UpdatedAt: updated.UpdatedAt,
	}, nil
}
