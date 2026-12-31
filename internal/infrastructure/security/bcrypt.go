package security

import "golang.org/x/crypto/bcrypt"

type Bcrypt struct{}

// Hash converte a senha em hash bcrypt antes da persistência.
func (Bcrypt) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// Compare verifica a senha enviada contra o hash armazenado sem revelar o hash.
func (Bcrypt) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
