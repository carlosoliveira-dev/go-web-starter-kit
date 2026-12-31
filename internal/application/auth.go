package application

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"go-web-starter-kit/internal/domain"
	"go-web-starter-kit/internal/ports"
)

// Auth executa os casos de uso de conta usando apenas portas.
type Auth struct {
	users    ports.UserRepository
	password ports.PasswordHasher
}

// NewAuth injeta o repositório e o serviço de senha usados pelos casos de uso.
func NewAuth(users ports.UserRepository, password ports.PasswordHasher) *Auth {
	return &Auth{users: users, password: password}
}

// Register: normaliza e valida os campos; pede o hash da senha; cria a conta
// pelo repositório; devolve erros de domínio ou problemas de dependências.
func (a *Auth) Register(ctx context.Context, name, email, password string) (domain.User, error) {
	name = strings.TrimSpace(name)
	email = normalizeEmail(email)
	if !validRegistration(name, email, password) {
		return domain.User{}, domain.ErrInvalidInput
	}

	// A senha original não é enviada ao repositório, somente seu hash.
	hash, err := a.password.Hash(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}

	// O repositório persiste a conta; conflitos e falhas são propagados ao chamador.
	created, err := a.users.Create(ctx, domain.User{Name: name, Email: email}, hash)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return created, nil
}

// Login: normaliza e valida credenciais; procura a conta; compara senha e hash;
// responde com a conta apenas se tudo corresponder.
func (a *Auth) Login(ctx context.Context, email, password string) (domain.User, error) {
	email = normalizeEmail(email)
	if email == "" || len(password) == 0 || len(password) > 72 {
		return domain.User{}, domain.ErrInvalidCredentials
	}

	// Conta ausente e senha incorreta resultam no mesmo erro público.
	found, hash, err := a.users.ByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("find user for login: %w", err)
	}
	if err := a.password.Compare(hash, password); err != nil {
		return domain.User{}, domain.ErrInvalidCredentials
	}
	return found, nil
}

// User carrega pelo ID os dados da conta para o painel autenticado.
func (a *Auth) User(ctx context.Context, id int64) (domain.User, error) {
	found, err := a.users.ByID(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("find user by id: %w", err)
	}
	return found, nil
}

// normalizeEmail remove espaços externos e padroniza maiúsculas/minúsculas.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// validRegistration exige nome limitado, e-mail válido e senha dentro do limite bcrypt.
func validRegistration(name, email, password string) bool {
	if name == "" || utf8.RuneCountInString(name) > 100 || len(password) < 8 || len(password) > 72 {
		return false
	}
	if len(email) > 254 {
		return false
	}
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && strings.Contains(email, "@")
}
