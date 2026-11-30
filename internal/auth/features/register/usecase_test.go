package register_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/auth/features/register"
	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	usermocks "github.com/ryanpzr/shopping-cart-api/internal/user/shared/mocks"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

func TestRegisterUsecase_Success(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")

	repo := new(usermocks.Repository)
	repo.On("Create", mock.Anything, mock.Anything).Return(domain.User{
		ID:     1,
		Name:   "New User",
		Email:  "new@example.com",
		Role:   "client",
		Status: "active",
	}, nil)

	uc := register.NewUsecase(repo)
	resp, err := uc.Register(context.Background(), register.RegisterRequest{
		Name:     "New User",
		Email:    "new@example.com",
		Password: "password123",
	})

	require.NoError(t, err)
	assert.Equal(t, "new@example.com", resp.User.Email)
	assert.Equal(t, "client", resp.User.Role)
	assert.NotEmpty(t, resp.Token)
	repo.AssertExpectations(t)
}

func TestRegisterUsecase_EmailConflict(t *testing.T) {
	// The unique constraint is the only check, so two concurrent registrations
	// of the same email cannot both succeed.
	repo := new(usermocks.Repository)
	repo.On("Create", mock.Anything, mock.Anything).Return(domain.User{}, domain.ErrEmailTaken)

	uc := register.NewUsecase(repo)
	_, err := uc.Register(context.Background(), register.RegisterRequest{
		Name:     "User",
		Email:    "taken@example.com",
		Password: "password123",
	})

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 409, appErr.Code)
	repo.AssertNotCalled(t, "FindByEmail", mock.Anything, mock.Anything)
}

func TestRegisterUsecase_DatabaseFailureIs500(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("Create", mock.Anything, mock.Anything).Return(domain.User{}, errors.New("connection refused"))

	uc := register.NewUsecase(repo)
	_, err := uc.Register(context.Background(), register.RegisterRequest{
		Name:     "User",
		Email:    "new@example.com",
		Password: "password123",
	})

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 500, appErr.Code)
}
