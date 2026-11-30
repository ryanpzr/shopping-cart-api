package domain

import "time"

const (
	StatusActive  = "active"
	StatusBanned  = "banned"
	StatusTimeout = "timeout"
)

type User struct {
	ID           int
	Name         string
	Email        string
	PasswordHash string
	Role         string
	Status       string
	TimeoutUntil *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// IsBanned reports whether the user was banned.
func (u User) IsBanned() bool {
	return u.Status == StatusBanned
}

// IsInTimeout reports whether the user is in a timeout that has not ended yet.
// A timeout whose end has passed no longer restricts the user.
func (u User) IsInTimeout(now time.Time) bool {
	return u.Status == StatusTimeout && u.TimeoutUntil != nil && u.TimeoutUntil.After(now)
}

// AccessError is the single rule that keeps a user out of the API: it returns
// ErrUserBanned for a banned user, ErrUserInTimeout for a timeout that has not
// ended, and nil otherwise. Login and the auth middleware both use it. The
// products of a blocked user are not sold either; the SQL condition in the
// product repository (sellerBlockedExpr) mirrors this rule.
func (u User) AccessError(now time.Time) error {
	switch {
	case u.IsBanned():
		return ErrUserBanned
	case u.IsInTimeout(now):
		return ErrUserInTimeout
	}
	return nil
}

// IsBlocked reports whether AccessError says the user may not use the API.
func (u User) IsBlocked(now time.Time) bool {
	return u.AccessError(now) != nil
}
