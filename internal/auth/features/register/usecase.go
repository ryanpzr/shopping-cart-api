package register

import (
	"context"
	"errors"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	usershared "github.com/ryanpzr/shopping-cart-api/internal/user/shared"
	"github.com/ryanpzr/shopping-cart-api/internal/user/usecaseerr"
	"github.com/ryanpzr/shopping-cart-api/pkg/apperrors"
	jwtutil "github.com/ryanpzr/shopping-cart-api/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type usecase struct {
	repo usershared.Repository
}

func NewUsecase(repo usershared.Repository) Usecase {
	return &usecase{repo: repo}
}

func (u *usecase) Register(ctx context.Context, req RegisterRequest) (RegisterResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return RegisterResponse{}, apperrors.NewInternalServer("failed to hash password")
	}

	// A duplicate email is reported by the repository (unique constraint), so
	// two concurrent registrations cannot both succeed.
	user, err := u.repo.Create(ctx, domain.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
	})
	if err != nil {
		if errors.Is(err, domain.ErrEmailTaken) {
			return RegisterResponse{}, apperrors.NewConflict("email already registered")
		}
		return RegisterResponse{}, usecaseerr.Map(err)
	}

	token, err := jwtutil.Generate(user.ID, user.Role, user.Email)
	if err != nil {
		return RegisterResponse{}, err
	}

	return RegisterResponse{
		User: UserResponse{
			ID:     user.ID,
			Name:   user.Name,
			Email:  user.Email,
			Role:   user.Role,
			Status: user.Status,
		},
		Token: token,
	}, nil
}
