// Package mocks provides a testify mock of the user repository, shared by the
// feature tests.
package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	"github.com/ryanpzr/shopping-cart-api/internal/user/shared"
)

type Repository struct{ mock.Mock }

var _ shared.Repository = (*Repository)(nil)

func (m *Repository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	u, _ := args.Get(0).(*domain.User)
	return u, args.Error(1)
}

func (m *Repository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	args := m.Called(ctx, user)
	u, _ := args.Get(0).(domain.User)
	return u, args.Error(1)
}

func (m *Repository) FindByID(ctx context.Context, id int) (*domain.User, error) {
	args := m.Called(ctx, id)
	u, _ := args.Get(0).(*domain.User)
	return u, args.Error(1)
}

func (m *Repository) FindAll(ctx context.Context, limit, offset int) ([]domain.User, int, error) {
	args := m.Called(ctx, limit, offset)
	users, _ := args.Get(0).([]domain.User)
	return users, args.Int(1), args.Error(2)
}

func (m *Repository) UpdateProfile(ctx context.Context, id int, name, email string) (domain.User, error) {
	args := m.Called(ctx, id, name, email)
	u, _ := args.Get(0).(domain.User)
	return u, args.Error(1)
}

func (m *Repository) UpdateStatus(ctx context.Context, id int, status string, timeoutUntil *time.Time) (domain.User, error) {
	args := m.Called(ctx, id, status, timeoutUntil)
	u, _ := args.Get(0).(domain.User)
	return u, args.Error(1)
}
