package updateme_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	updateme "github.com/ryanpzr/shopping-cart-api/internal/user/features/update_me"
	usermocks "github.com/ryanpzr/shopping-cart-api/internal/user/shared/mocks"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

var currentUser = &domain.User{
	ID:     1,
	Name:   "Alice",
	Email:  "alice@example.com",
	Role:   "client",
	Status: "active",
}

func TestUpdateMeUsecase_PartialUpdateNameOnly(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 1).Return(currentUser, nil)
	repo.On("UpdateProfile", mock.Anything, 1, "NewName", "alice@example.com").Return(domain.User{
		ID: 1, Name: "NewName", Email: "alice@example.com", Role: "client", Status: "active",
	}, nil)

	uc := updateme.NewUsecase(repo)
	resp, err := uc.UpdateMe(context.Background(), 1, updateme.UpdateMeRequest{Name: "NewName"})

	require.NoError(t, err)
	assert.Equal(t, "NewName", resp.Name)
	assert.Equal(t, "alice@example.com", resp.Email)
	repo.AssertExpectations(t)
}

func TestUpdateMeUsecase_EmailConflict(t *testing.T) {
	// The repository reports the taken email (unique constraint).
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 1).Return(currentUser, nil)
	repo.On("UpdateProfile", mock.Anything, 1, "Alice", "taken@example.com").Return(domain.User{}, domain.ErrEmailTaken)

	uc := updateme.NewUsecase(repo)
	_, err := uc.UpdateMe(context.Background(), 1, updateme.UpdateMeRequest{Email: "taken@example.com"})

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 409, appErr.Code)
	repo.AssertNotCalled(t, "FindByEmail", mock.Anything, mock.Anything)
}

func TestUpdateMeUsecase_UserNotFound(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 9).Return(nil, domain.ErrUserNotFound)

	uc := updateme.NewUsecase(repo)
	_, err := uc.UpdateMe(context.Background(), 9, updateme.UpdateMeRequest{Name: "X"})

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 404, appErr.Code)
}

func TestUpdateMeUsecase_DatabaseFailureIs500(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 1).Return(currentUser, nil)
	repo.On("UpdateProfile", mock.Anything, 1, "Alice", "alice@example.com").Return(domain.User{}, errors.New("connection refused"))

	uc := updateme.NewUsecase(repo)
	_, err := uc.UpdateMe(context.Background(), 1, updateme.UpdateMeRequest{})

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 500, appErr.Code)
}
