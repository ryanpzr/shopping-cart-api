package adminmanageuser_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	adminmanageuser "github.com/ryanpzr/shopping-cart-api/internal/user/features/admin_manage_user"
	usermocks "github.com/ryanpzr/shopping-cart-api/internal/user/shared/mocks"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

var clientUser = &domain.User{ID: 2, Name: "Bob", Email: "bob@example.com", Role: "client", Status: "active"}
var adminUser = &domain.User{ID: 1, Name: "Admin", Email: "admin@example.com", Role: "admin", Status: "active"}

func TestBanUser_Success(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 2).Return(clientUser, nil)
	repo.On("UpdateStatus", mock.Anything, 2, "banned", (*time.Time)(nil)).Return(
		domain.User{ID: 2, Status: "banned"}, nil,
	)

	uc := adminmanageuser.NewUsecase(repo)
	resp, err := uc.BanUser(context.Background(), 2)

	require.NoError(t, err)
	assert.Equal(t, "banned", resp.Status)
	repo.AssertExpectations(t)
}

func TestBanUser_TargetIsAdmin(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 1).Return(adminUser, nil)

	uc := adminmanageuser.NewUsecase(repo)
	_, err := uc.BanUser(context.Background(), 1)

	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, 403, appErr.Code)
}

func TestTimeoutUser_Success(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 2).Return(clientUser, nil)
	repo.On("UpdateStatus", mock.Anything, 2, "timeout", mock.AnythingOfType("*time.Time")).Return(
		domain.User{ID: 2, Status: "timeout"}, nil,
	)

	uc := adminmanageuser.NewUsecase(repo)
	resp, err := uc.TimeoutUser(context.Background(), 2, 3)

	require.NoError(t, err)
	assert.Equal(t, "timeout", resp.Status)
	repo.AssertExpectations(t)
}

func TestTimeoutUser_TargetIsAdmin(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 1).Return(adminUser, nil)

	uc := adminmanageuser.NewUsecase(repo)
	_, err := uc.TimeoutUser(context.Background(), 1, 2)

	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, 403, appErr.Code)
}

func TestUnbanUser_Success(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 2).Return(clientUser, nil)
	repo.On("UpdateStatus", mock.Anything, 2, "active", (*time.Time)(nil)).Return(
		domain.User{ID: 2, Status: "active"}, nil,
	)

	uc := adminmanageuser.NewUsecase(repo)
	resp, err := uc.UnbanUser(context.Background(), 2)

	require.NoError(t, err)
	assert.Equal(t, "active", resp.Status)
	repo.AssertExpectations(t)
}

func TestBanUser_UserNotFound(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 9).Return(nil, domain.ErrUserNotFound)

	_, err := adminmanageuser.NewUsecase(repo).BanUser(context.Background(), 9)

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 404, appErr.Code)
	repo.AssertNotCalled(t, "UpdateStatus", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestBanUser_UpdateFailureIs500(t *testing.T) {
	repo := new(usermocks.Repository)
	repo.On("FindByID", mock.Anything, 2).Return(clientUser, nil)
	repo.On("UpdateStatus", mock.Anything, 2, "banned", (*time.Time)(nil)).Return(domain.User{}, errors.New("connection refused"))

	_, err := adminmanageuser.NewUsecase(repo).BanUser(context.Background(), 2)

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 500, appErr.Code)
}
