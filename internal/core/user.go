package core

import (
	"context"
	"errors"
)

var (
	ErrNotFound           = errors.New("user not found")
	ErrEmailExists        = errors.New("email already registered")
	ErrInvalidInput       = errors.New("invalid registration input")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

// User contém os dados de conta que podem chegar às camadas de apresentação.
type User struct {
	ID    int64
	Name  string
	Email string
}

// UserRepo define as operações de persistência exigidas pelos casos de uso.
type UserRepo interface {
	Create(context.Context, User, string) (User, error)
	ByEmail(context.Context, string) (User, string, error)
	ByID(context.Context, int64) (User, error)
}

// Passwords define como o núcleo solicita hash e comparação sem conhecer a implementação.
type Passwords interface {
	Hash(string) (string, error)
	Compare(hash, password string) error
}
