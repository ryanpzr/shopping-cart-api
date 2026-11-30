package admingetuser_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	admingetuser "github.com/ryanpzr/shopping-cart-api/internal/user/features/admin_get_user"
	usermocks "github.com/ryanpzr/shopping-cart-api/internal/user/shared/mocks"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

func TestGetUserUsecase_Success(t *testing.T) {
	now := time.Now()
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 5).Return(&domain.User{
		ID: 5, Name: "Bob", Email: "bob@example.com",
		Role: "client", Status: "active", CreatedAt: now, UpdatedAt: now,
	}, nil)

	uc := admingetuser.NewUsecase(repo)
	resp, err := uc.GetUser(context.Background(), 5)

	require.NoError(t, err)
	assert.Equal(t, 5, resp.ID)
	assert.Equal(t, "Bob", resp.Name)
	repo.AssertExpectations(t)
}

func TestGetUserUsecase_NotFound(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 999).Return(nil, domain.ErrUserNotFound)

	uc := admingetuser.NewUsecase(repo)
	_, err := uc.GetUser(context.Background(), 999)

	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, 404, appErr.Code)
}
