package adminmanageuser

import (
	"context"
	"time"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	"github.com/ryanpzr/shopping-cart-api/internal/user/usecaseerr"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

type usecase struct {
	repo Repository
}

func NewUsecase(repo Repository) Usecase {
	return &usecase{repo: repo}
}

func (u *usecase) guardNotAdmin(ctx context.Context, targetID int) (*domain.User, error) {
	user, err := u.repo.FindByID(ctx, targetID)
	if err != nil {
		return nil, usecaseerr.Map(err)
	}
	if user.Role == "admin" {
		return nil, apperrors.NewForbidden("cannot manage an admin user")
	}
	return user, nil
}

func mapToResponse(u domain.User) ManageUserResponse {
	return ManageUserResponse{
		ID:           u.ID,
		Name:         u.Name,
		Email:        u.Email,
		Role:         u.Role,
		Status:       u.Status,
		TimeoutUntil: u.TimeoutUntil,
		UpdatedAt:    u.UpdatedAt,
	}
}

func (u *usecase) BanUser(ctx context.Context, targetID int) (ManageUserResponse, error) {
	if _, err := u.guardNotAdmin(ctx, targetID); err != nil {
		return ManageUserResponse{}, err
	}
	updated, err := u.repo.UpdateStatus(ctx, targetID, "banned", nil)
	if err != nil {
		return ManageUserResponse{}, usecaseerr.Map(err)
	}
	return mapToResponse(updated), nil
}

func (u *usecase) TimeoutUser(ctx context.Context, targetID, durationHours int) (ManageUserResponse, error) {
	if _, err := u.guardNotAdmin(ctx, targetID); err != nil {
		return ManageUserResponse{}, err
	}
	until := time.Now().Add(time.Duration(durationHours) * time.Hour)
	updated, err := u.repo.UpdateStatus(ctx, targetID, "timeout", &until)
	if err != nil {
		return ManageUserResponse{}, usecaseerr.Map(err)
	}
	return mapToResponse(updated), nil
}

func (u *usecase) UnbanUser(ctx context.Context, targetID int) (ManageUserResponse, error) {
	if _, err := u.guardNotAdmin(ctx, targetID); err != nil {
		return ManageUserResponse{}, err
	}
	updated, err := u.repo.UpdateStatus(ctx, targetID, "active", nil)
	if err != nil {
		return ManageUserResponse{}, usecaseerr.Map(err)
	}
	return mapToResponse(updated), nil
}
