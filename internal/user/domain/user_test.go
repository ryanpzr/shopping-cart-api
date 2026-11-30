package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
)

func TestUser_IsBlocked(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)

	tests := map[string]struct {
		user        domain.User
		wantBanned  bool
		wantTimeout bool
		wantBlocked bool
	}{
		"active":                 {domain.User{Status: domain.StatusActive}, false, false, false},
		"banned":                 {domain.User{Status: domain.StatusBanned}, true, false, true},
		"timeout running":        {domain.User{Status: domain.StatusTimeout, TimeoutUntil: &future}, false, true, true},
		"timeout over":           {domain.User{Status: domain.StatusTimeout, TimeoutUntil: &past}, false, false, false},
		"timeout ends right now": {domain.User{Status: domain.StatusTimeout, TimeoutUntil: &now}, false, false, false},
		"timeout without end":    {domain.User{Status: domain.StatusTimeout}, false, false, false},
		"active with old end":    {domain.User{Status: domain.StatusActive, TimeoutUntil: &future}, false, false, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.wantBanned, tt.user.IsBanned())
			assert.Equal(t, tt.wantTimeout, tt.user.IsInTimeout(now))
			assert.Equal(t, tt.wantBlocked, tt.user.IsBlocked(now))
		})
	}
}

func TestUser_AccessError(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)

	assert.NoError(t, domain.User{Status: domain.StatusActive}.AccessError(now))
	assert.ErrorIs(t, domain.User{Status: domain.StatusBanned}.AccessError(now), domain.ErrUserBanned)
	assert.ErrorIs(t, domain.User{Status: domain.StatusTimeout, TimeoutUntil: &future}.AccessError(now), domain.ErrUserInTimeout)
	assert.NoError(t, domain.User{Status: domain.StatusTimeout, TimeoutUntil: &past}.AccessError(now))
}
