package ports

import (
	"context"

	"go-web-starter-kit/internal/domain"
)

// AuthService define o contrato usado pela infraestrutura HTTP.
type AuthService interface {
	Register(context.Context, string, string, string) (domain.User, error)
	Login(context.Context, string, string) (domain.User, error)
	User(context.Context, int64) (domain.User, error)
}
