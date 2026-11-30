// Package access decides whether the user behind a valid token may still use
// the API. The auth middleware calls it on every authenticated request, so a
// ban or a timeout takes effect immediately instead of when the token expires.
package access

import (
	"context"
	"errors"
	"time"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

// Finder is the part of the user repository the checker needs.
type Finder interface {
	FindByID(ctx context.Context, id int) (*domain.User, error)
}

type Checker struct {
	users Finder
	now   func() time.Time
}

func NewChecker(users Finder) *Checker {
	return &Checker{users: users, now: time.Now}
}

// Check returns nil when the user may proceed. Otherwise it returns the error
// the client gets: 401 when the account no longer exists, 403 when it is banned
// or in timeout, 500 when the lookup fails.
func (c *Checker) Check(ctx context.Context, userID int) error {
	user, err := c.users.FindByID(ctx, userID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return apperrors.NewUnauthorized("user no longer exists")
	}
	if err != nil {
		return apperrors.NewInternalServer(err.Error())
	}

	switch now := c.now(); {
	case user.IsBanned():
		return apperrors.NewForbidden("user is banned")
	case user.IsInTimeout(now):
		return apperrors.NewForbidden("user is in timeout")
	}
	return nil
}
