package usecaseerr_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	"github.com/ryanpzr/shopping-cart-api/internal/user/usecaseerr"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
)

func TestMap(t *testing.T) {
	assert.NoError(t, usecaseerr.Map(nil))

	tests := map[string]struct {
		err    error
		status int
	}{
		"not found":         {domain.ErrUserNotFound, http.StatusNotFound},
		"wrapped not found": {fmt.Errorf("find: %w", domain.ErrUserNotFound), http.StatusNotFound},
		"email taken":       {domain.ErrEmailTaken, http.StatusConflict},
		"anything else":     {errors.New("connection refused"), http.StatusInternalServerError},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var appErr *apperrors.AppError
			require.ErrorAs(t, usecaseerr.Map(tt.err), &appErr)
			assert.Equal(t, tt.status, appErr.Code)
		})
	}
}
