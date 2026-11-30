package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
	jwtutil "github.com/ryanpzr/shopping-cart-api/pkg/jwt"
)

// AccessChecker decides whether the user behind a valid token may still use the
// API (not banned, not in timeout, account still there). It returns the
// *apperrors.AppError the client should get, or nil to let the request through.
type AccessChecker interface {
	Check(ctx context.Context, userID int) error
}

// Auth validates the bearer token and then asks the checker about the user, so
// a ban or a timeout applies to tokens issued before it (BR-AUTH-003).
func Auth(checker AccessChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			apperrors.HandleError(c, apperrors.NewUnauthorized("missing or invalid authorization header"))
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwtutil.Parse(tokenStr)
		if err != nil {
			apperrors.HandleError(c, err)
			c.Abort()
			return
		}

		if err := checker.Check(c.Request.Context(), claims.UserID); err != nil {
			apperrors.HandleError(c, err)
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("email", claims.Email)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		userRole, _ := role.(string)
		for _, r := range roles {
			if r == userRole {
				c.Next()
				return
			}
		}
		apperrors.HandleError(c, apperrors.NewForbidden("insufficient permissions"))
		c.Abort()
	}
}
