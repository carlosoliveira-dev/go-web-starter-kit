package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go-web-starter-kit/internal/core"
)

type Store struct {
	db *sql.DB
}

// New conecta o adaptador ao pool SQL configurado pela camada de inicialização.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// Create: insere os dados da conta usando parâmetros SQL; converte conflito de e-mail
// em erro de domínio; devolve a conta criada ou propaga falhas de persistência.
func (s *Store) Create(ctx context.Context, account core.User, passwordHash string) (core.User, error) {
	var created core.User
	// ON CONFLICT evita duplicar e-mails; RETURNING devolve os dados persistidos.
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		ON CONFLICT (email) DO NOTHING
		RETURNING id, name, email
	`, account.Name, account.Email, passwordHash).Scan(&created.ID, &created.Name, &created.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return core.User{}, core.ErrEmailExists
	}
	if err != nil {
		return core.User{}, fmt.Errorf("insert user: %w", err)
	}
	return created, nil
}

// ByEmail busca a conta e seu hash, traduzindo ausência para o erro do núcleo.
func (s *Store) ByEmail(ctx context.Context, email string) (core.User, string, error) {
	var found core.User
	var passwordHash string
	// O parâmetro mantém o valor fora da instrução SQL e o e-mail é normalizado.
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, email, password_hash
		FROM users
		WHERE email = $1
	`, strings.ToLower(strings.TrimSpace(email))).Scan(
		&found.ID, &found.Name, &found.Email, &passwordHash,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return core.User{}, "", core.ErrNotFound
	}
	if err != nil {
		return core.User{}, "", fmt.Errorf("select user by email: %w", err)
	}
	return found, passwordHash, nil
}

// ByID procura os dados públicos da conta vinculada à sessão.
func (s *Store) ByID(ctx context.Context, id int64) (core.User, error) {
	var found core.User
	// Ausência retorna ErrNotFound; outros erros continuam identificáveis como falhas SQL.
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, email
		FROM users
		WHERE id = $1
	`, id).Scan(&found.ID, &found.Name, &found.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return core.User{}, core.ErrNotFound
	}
	if err != nil {
		return core.User{}, fmt.Errorf("select user by id: %w", err)
	}
	return found, nil
}
