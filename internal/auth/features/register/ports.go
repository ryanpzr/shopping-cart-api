package register

import "context"

type Usecase interface {
	Register(ctx context.Context, req RegisterRequest) (RegisterResponse, error)
}
