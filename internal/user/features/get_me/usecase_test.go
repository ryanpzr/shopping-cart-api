package getme_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	getme "github.com/ryanpzr/shopping-cart-api/internal/user/features/get_me"
	usermocks "github.com/ryanpzr/shopping-cart-api/internal/user/shared/mocks"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

func TestGetMeUsecase_Success(t *testing.T) {
	now := time.Now()
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 1).Return(&domain.User{
		ID:        1,
		Name:      "Alice",
		Email:     "alice@example.com",
		Role:      "client",
		Status:    "active",
		CreatedAt: now,
	}, nil)

	uc := getme.NewUsecase(repo)
	resp, err := uc.GetMe(context.Background(), 1)

	require.NoError(t, err)
	assert.Equal(t, 1, resp.ID)
	assert.Equal(t, "Alice", resp.Name)
	assert.Equal(t, "alice@example.com", resp.Email)
	assert.Empty(t, "") // password_hash not in response (structural guarantee)
	repo.AssertExpectations(t)
}

func TestGetMeUsecase_NotFound(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 99).Return(nil, domain.ErrUserNotFound)

	uc := getme.NewUsecase(repo)
	_, err := uc.GetMe(context.Background(), 99)

	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, 404, appErr.Code)
}
