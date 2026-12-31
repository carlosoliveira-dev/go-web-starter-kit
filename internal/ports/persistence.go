package ports

import (
	"context"

	"go-web-starter-kit/internal/domain"
)

// UserRepository define as operações de persistência exigidas pela aplicação.
type UserRepository interface {
	Create(context.Context, domain.User, string) (domain.User, error)
	ByEmail(context.Context, string) (domain.User, string, error)
	ByID(context.Context, int64) (domain.User, error)
}

// PasswordHasher define o contrato para hash e comparação de senhas.
type PasswordHasher interface {
	Hash(string) (string, error)
	Compare(hash, password string) error
}
