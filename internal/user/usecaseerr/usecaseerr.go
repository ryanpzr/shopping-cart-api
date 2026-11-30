// Package usecaseerr maps the errors of the user repository to the application
// errors the usecases of the user and auth modules return, so each usecase does
// not repeat the same switch.
package usecaseerr

import (
	"errors"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

// Map translates a repository error: unknown user is 404, a taken email is 409
// and anything else is an internal error. It returns nil for nil.
func Map(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, domain.ErrUserNotFound):
		return apperrors.NewNotFound("user not found")
	case errors.Is(err, domain.ErrEmailTaken):
		return apperrors.NewConflict("email already in use")
	default:
		return apperrors.NewInternalServer(err.Error())
	}
}
