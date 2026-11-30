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

// IsBlocked reports whether the user may not use the API: banned, or in a
// timeout that has not ended. The products of a blocked user are not sold
// (the SQL condition in the product repository mirrors this rule).
func (u User) IsBlocked(now time.Time) bool {
	return u.IsBanned() || u.IsInTimeout(now)
}
