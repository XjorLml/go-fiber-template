package mocks

import (
	"github.com/yourname/go-fiber-template/config"
	"github.com/yourname/go-fiber-template/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// TestConfig returns a safe config for unit tests.
func TestConfig() *config.Config {
	return &config.Config{
		AppPort: "3000",
		AppEnv:  "test",
		JWT: config.JWTConfig{
			Secret:    "test-secret-key",
			ExpiresIn: "1h",
		},
	}
}

// HashedPassword returns a bcrypt hash for the given plain password.
// Use this to seed mock users with realistic hashed passwords.
func HashedPassword(plain string) string {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	if err != nil {
		panic("test helper: bcrypt failed: " + err.Error())
	}
	return string(b)
}

// SeedUser inserts a user into the mock repo and returns it.
func SeedUser(repo *UserRepositoryMock, name, email, password string) *domain.User {
	u := &domain.User{
		Name:     name,
		Email:    email,
		Password: HashedPassword(password),
	}
	_ = repo.Create(u)
	return u
}
