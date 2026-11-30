package adminlistusers_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	adminlistusers "github.com/ryanpzr/shopping-cart-api/internal/user/features/admin_list_users"
	usermocks "github.com/ryanpzr/shopping-cart-api/internal/user/shared/mocks"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

func TestListUsersUsecase_PaginationOffset(t *testing.T) {
	users := []domain.User{{ID: 3}, {ID: 4}}
	repo := new(usermocks.Repository)
	// page=2, limit=2 → offset=2
	repo.On("FindAll", mock.Anything, 2, 2).Return(users, 10, nil)

	uc := adminlistusers.NewUsecase(repo)
	resp, err := uc.ListUsers(context.Background(), 2, 2)

	require.NoError(t, err)
	assert.Equal(t, 2, resp.Page)
	assert.Equal(t, 2, resp.Limit)
	assert.Equal(t, 10, resp.Total)
	assert.Equal(t, 5, resp.TotalPages) // ceil(10/2)
	assert.Len(t, resp.Data, 2)
	repo.AssertExpectations(t)
}

func TestListUsersUsecase_TotalPagesCeiling(t *testing.T) {
	repo := new(usermocks.Repository)
	// total=11, limit=5 → total_pages=3 (ceil)
	repo.On("FindAll", mock.Anything, 5, 0).Return(make([]domain.User, 5), 11, nil)

	uc := adminlistusers.NewUsecase(repo)
	resp, err := uc.ListUsers(context.Background(), 1, 5)

	require.NoError(t, err)
	assert.Equal(t, 3, resp.TotalPages)
}

func TestListUsersUsecase_EmptyResult(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindAll", mock.Anything, 20, 0).Return([]domain.User{}, 0, nil)

	uc := adminlistusers.NewUsecase(repo)
	resp, err := uc.ListUsers(context.Background(), 1, 20)

	require.NoError(t, err)
	assert.Equal(t, 0, resp.Total)
	assert.Equal(t, 0, resp.TotalPages)
	assert.Empty(t, resp.Data)
}

func TestListUsersUsecase_DatabaseFailureIs500(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindAll", mock.Anything, 20, 0).Return(nil, 0, errors.New("connection refused"))

	_, err := adminlistusers.NewUsecase(repo).ListUsers(context.Background(), 1, 20)

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 500, appErr.Code)
}
