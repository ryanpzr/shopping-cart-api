package domain

import "errors"

var (
	// ErrUserNotFound is returned when no user matches the lookup.
	ErrUserNotFound = errors.New("user not found")
	// ErrEmailTaken is returned when the email already belongs to another user.
	ErrEmailTaken = errors.New("email already in use")
)

var (
	// ErrUserBanned is the reason a banned user may not use the API.
	ErrUserBanned = errors.New("user is banned")
	// ErrUserInTimeout is the reason a user in an unfinished timeout may not use the API.
	ErrUserInTimeout = errors.New("user is in timeout")
)
