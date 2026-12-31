package domain

import (
	"errors"
)

var (
	ErrNotFound           = errors.New("user not found")
	ErrEmailExists        = errors.New("email already registered")
	ErrInvalidInput       = errors.New("invalid registration input")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

// User contém os dados de conta que podem chegar às camadas externas.
type User struct {
	ID    int64
	Name  string
	Email string
}
