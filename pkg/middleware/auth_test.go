package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"

	jwtutil "github.com/ryanpzr/shopping-cart-api/pkg/jwt"
	"github.com/ryanpzr/shopping-cart-api/pkg/middleware"
)

func newProtectedRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", middleware.Auth(allowAll{}), func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})
	return r
}

func TestAuth_MissingHeader(t *testing.T) {
	r := newProtectedRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_InvalidToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	r := newProtectedRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer this.is.invalid")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_ValidToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	token, _ := jwtutil.Generate(42, "client", "user@example.com")

	r := newProtectedRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func newRoleRouter(allowedRoles ...string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/admin", middleware.Auth(allowAll{}), middleware.RequireRole(allowedRoles...), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func TestRequireRole_Allowed(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	token, _ := jwtutil.Generate(1, "admin", "admin@example.com")

	r := newRoleRouter("admin")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequireRole_Forbidden(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	token, _ := jwtutil.Generate(1, "client", "user@example.com")

	r := newRoleRouter("admin")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

type allowAll struct{}

func (allowAll) Check(context.Context, int) error { return nil }

type checkerStub struct {
	err   error
	calls []int
}

func (s *checkerStub) Check(_ context.Context, userID int) error {
	s.calls = append(s.calls, userID)
	return s.err
}

func serve(t *testing.T, checker middleware.AccessChecker) *httptest.ResponseRecorder {
	t.Helper()
	t.Setenv("JWT_SECRET", "test-secret")
	token, err := jwtutil.Generate(42, "client", "user@example.com")
	require.NoError(t, err)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", middleware.Auth(checker), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": c.GetInt("user_id")})
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	return w
}

func TestAuth_ChecksTheUserOfTheToken(t *testing.T) {
	checker := &checkerStub{}
	w := serve(t, checker)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []int{42}, checker.calls)
}

func TestAuth_RefusedByTheCheckerKeepsItsStatus(t *testing.T) {
	tests := map[string]struct {
		err    error
		status int
	}{
		"banned":      {apperrors.NewForbidden("user is banned"), http.StatusForbidden},
		"in timeout":  {apperrors.NewForbidden("user is in timeout"), http.StatusForbidden},
		"deleted":     {apperrors.NewUnauthorized("user no longer exists"), http.StatusUnauthorized},
		"lookup fail": {apperrors.NewInternalServer("boom"), http.StatusInternalServerError},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			w := serve(t, &checkerStub{err: tt.err})
			assert.Equal(t, tt.status, w.Code)
			assert.NotContains(t, w.Body.String(), `"user_id"`, "the handler must not run")
		})
	}
}

func TestAuth_InvalidTokenNeverReachesTheChecker(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	checker := &checkerStub{}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", middleware.Auth(checker), func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer garbage")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Empty(t, checker.calls)
}
