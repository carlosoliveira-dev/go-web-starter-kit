package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go-web-starter-kit/internal/domain"
)

type memoryUsers struct {
	next  int64
	users map[string]domain.User
	hash  map[string]string
}

// newMemoryUsers cria armazenamento isolado para os testes dos casos de uso.
func newMemoryUsers() *memoryUsers {
	return &memoryUsers{next: 1, users: make(map[string]domain.User), hash: make(map[string]string)}
}

// Create simula gravação e rejeita e-mail duplicado como faria o adaptador SQL.
func (m *memoryUsers) Create(_ context.Context, account domain.User, passwordHash string) (domain.User, error) {
	if _, exists := m.users[account.Email]; exists {
		return domain.User{}, domain.ErrEmailExists
	}
	account.ID = m.next
	m.next++
	m.users[account.Email] = account
	m.hash[account.Email] = passwordHash
	return account, nil
}

// ByEmail devolve a conta e o hash associados ao e-mail de teste.
func (m *memoryUsers) ByEmail(_ context.Context, email string) (domain.User, string, error) {
	account, exists := m.users[email]
	if !exists {
		return domain.User{}, "", domain.ErrNotFound
	}
	return account, m.hash[email], nil
}

// ByID simula a busca por identificador no armazenamento em memória.
func (m *memoryUsers) ByID(_ context.Context, id int64) (domain.User, error) {
	for _, account := range m.users {
		if account.ID == id {
			return account, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}

type fakePasswords struct{}

// Hash oferece uma implementação determinística para testar o fluxo sem bcrypt.
func (fakePasswords) Hash(password string) (string, error) {
	return "hash:" + password, nil
}

// Compare verifica a senha simples do teste contra o valor produzido por Hash.
func (fakePasswords) Compare(hash, password string) error {
	if hash != "hash:"+password {
		return errors.New("password mismatch")
	}
	return nil
}

// TestRegisterAndLogin percorre cadastro normalizado, armazenamento do hash e login.
func TestRegisterAndLogin(t *testing.T) {
	repo := newMemoryUsers()
	auth := NewAuth(repo, fakePasswords{})

	created, err := auth.Register(context.Background(), "  Ada  ", "ADA@EXAMPLE.COM ", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "Ada" || created.Email != "ada@example.com" {
		t.Fatalf("dados registrados inesperados: %#v", created)
	}
	if repo.hash[created.Email] != "hash:password123" {
		t.Fatal("senha não foi passada pelo serviço de hash")
	}

	// Confirma que e-mail e senha equivalentes autenticam a conta cadastrada.
	loggedIn, err := auth.Login(context.Background(), " ADA@example.com ", "password123")
	if err != nil || loggedIn.ID != created.ID {
		t.Fatalf("login falhou: user=%#v err=%v", loggedIn, err)
	}
	if _, err := auth.Login(context.Background(), created.Email, "senha-errada"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("esperava credenciais inválidas, recebeu %v", err)
	}
}

// TestRegisterRejectsInvalidInput garante que dados inválidos não sejam cadastrados.
func TestRegisterRejectsInvalidInput(t *testing.T) {
	auth := NewAuth(newMemoryUsers(), fakePasswords{})
	tests := []struct {
		name     string
		email    string
		password string
	}{
		{name: "", email: "aluno@exemplo.com", password: "password123"},
		{name: "Aluno", email: "email-invalido", password: "password123"},
		{name: "Aluno", email: "aluno@exemplo.com", password: "short"},
		{name: "Aluno", email: "aluno@exemplo.com", password: strings.Repeat("x", 73)},
	}

	// Executa cada combinação inválida e espera o mesmo erro de validação do domínio.
	for _, test := range tests {
		if _, err := auth.Register(context.Background(), test.name, test.email, test.password); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("Register(%q, %q, ...) retornou %v", test.name, test.email, err)
		}
	}
}
