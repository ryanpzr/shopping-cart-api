package access_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/user/access"
	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

type finder struct {
	user *domain.User
	err  error
}

func (f finder) FindByID(context.Context, int) (*domain.User, error) { return f.user, f.err }

func TestChecker(t *testing.T) {
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)

	tests := map[string]struct {
		finder finder
		code   int // 0 = allowed
		msg    string
	}{
		"active user":         {finder{user: &domain.User{Status: domain.StatusActive}}, 0, ""},
		"banned":              {finder{user: &domain.User{Status: domain.StatusBanned}}, 403, "user is banned"},
		"timeout running":     {finder{user: &domain.User{Status: domain.StatusTimeout, TimeoutUntil: &future}}, 403, "user is in timeout"},
		"timeout over":        {finder{user: &domain.User{Status: domain.StatusTimeout, TimeoutUntil: &past}}, 0, ""},
		"account deleted":     {finder{err: domain.ErrUserNotFound}, 401, "user no longer exists"},
		"database failure":    {finder{err: errors.New("connection refused")}, 500, "connection refused"},
		"timeout, no end set": {finder{user: &domain.User{Status: domain.StatusTimeout}}, 0, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := access.NewChecker(tt.finder).Check(context.Background(), 1)
			if tt.code == 0 {
				assert.NoError(t, err)
				return
			}
			var appErr *apperrors.AppError
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, tt.code, appErr.Code)
			assert.Equal(t, tt.msg, appErr.Message)
		})
	}
}
