package service_test

import (
	"testing"

	"github.com/yourname/go-fiber-template/config"
	"github.com/yourname/go-fiber-template/internal/domain"
	"github.com/yourname/go-fiber-template/internal/service"
	"github.com/yourname/go-fiber-template/internal/testutil"
	"golang.org/x/crypto/bcrypt"
)

// ─── Helpers ───────────────────────────────────────────────────────────────────

func newService(repo domain.UserRepository) domain.UserService {
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "1h",
		},
	}
	return service.NewUserService(repo, cfg)
}

func hashedPassword(t *testing.T, plain string) string {
	t.Helper()
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ─── Register ──────────────────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	svc := newService(repo)

	user, err := svc.Register(&domain.RegisterRequest{
		Name:     "Alice",
		Email:    "alice@example.com",
		Password: "secret123",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Email != "alice@example.com" {
		t.Errorf("expected email alice@example.com, got %s", user.Email)
	}
	if user.Password == "secret123" {
		t.Error("password must be hashed, not stored as plain text")
	}
	if len(repo.Users) != 1 {
		t.Errorf("expected 1 user in repo, got %d", len(repo.Users))
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	existing := testutil.NewUser()
	repo.Users[existing.ID] = &existing

	svc := newService(repo)
	_, err := svc.Register(&domain.RegisterRequest{
		Name:     "Bob",
		Email:    existing.Email,
		Password: "password123",
	})

	if err == nil {
		t.Fatal("expected duplicate email error, got nil")
	}
}

// ─── Login ─────────────────────────────────────────────────────────────────────

func TestLogin_Success(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	plain := "mypassword"
	user := testutil.NewUser(func(u *domain.User) {
		u.Password = hashedPassword(t, plain)
	})
	repo.Users[user.ID] = &user

	svc := newService(repo)
	auth, err := svc.Login(&domain.LoginRequest{
		Email:    user.Email,
		Password: plain,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if auth.Token == "" {
		t.Error("expected a JWT token, got empty string")
	}
	if auth.User.ID != user.ID {
		t.Errorf("expected user ID %d, got %d", user.ID, auth.User.ID)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	user := testutil.NewUser(func(u *domain.User) {
		u.Password = hashedPassword(t, "correctpassword")
	})
	repo.Users[user.ID] = &user

	svc := newService(repo)
	_, err := svc.Login(&domain.LoginRequest{
		Email:    user.Email,
		Password: "wrongpassword",
	})

	if err == nil {
		t.Fatal("expected invalid credentials error, got nil")
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	svc := newService(repo)
	_, err := svc.Login(&domain.LoginRequest{
		Email:    "nobody@example.com",
		Password: "anything",
	})
	if err == nil {
		t.Fatal("expected error for unknown email, got nil")
	}
}

// ─── GetByID ───────────────────────────────────────────────────────────────────

func TestGetByID_Found(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	user := testutil.NewUser()
	repo.Users[user.ID] = &user

	svc := newService(repo)
	got, err := svc.GetByID(user.ID)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.ID != user.ID {
		t.Errorf("expected ID %d, got %d", user.ID, got.ID)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	svc := newService(repo)
	_, err := svc.GetByID(999)
	if err == nil {
		t.Fatal("expected not found error, got nil")
	}
}

// ─── Update ────────────────────────────────────────────────────────────────────

func TestUpdate_Name(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	user := testutil.NewUser()
	repo.Users[user.ID] = &user

	svc := newService(repo)
	updated, err := svc.Update(user.ID, &domain.UpdateUserRequest{Name: "New Name"})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Name != "New Name" {
		t.Errorf("expected name 'New Name', got '%s'", updated.Name)
	}
}

func TestUpdate_EmailAlreadyTaken(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	user1 := testutil.NewUser(func(u *domain.User) { u.ID = 1; u.Email = "user1@example.com" })
	user2 := testutil.NewUser(func(u *domain.User) { u.ID = 2; u.Email = "user2@example.com" })
	repo.Users[1] = &user1
	repo.Users[2] = &user2

	svc := newService(repo)
	_, err := svc.Update(user1.ID, &domain.UpdateUserRequest{Email: user2.Email})
	if err == nil {
		t.Fatal("expected email taken error, got nil")
	}
}

// ─── Delete ────────────────────────────────────────────────────────────────────

func TestDelete_Success(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	user := testutil.NewUser()
	repo.Users[user.ID] = &user

	svc := newService(repo)
	err := svc.Delete(user.ID)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if _, exists := repo.Users[user.ID]; exists {
		t.Error("user should have been removed from repository")
	}
}

func TestDelete_NotFound(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	svc := newService(repo)
	err := svc.Delete(404)
	if err == nil {
		t.Fatal("expected not found error, got nil")
	}
}

// ─── GetAll ────────────────────────────────────────────────────────────────────

func TestGetAll_DefaultPagination(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	for i := uint(1); i <= 5; i++ {
		u := testutil.NewUser(func(u *domain.User) { u.ID = i })
		repo.Users[i] = &u
	}

	svc := newService(repo)
	users, total, err := svc.GetAll(1, 10)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if int(total) != 5 {
		t.Errorf("expected total=5, got %d", total)
	}
	if len(users) != 5 {
		t.Errorf("expected 5 users, got %d", len(users))
	}
}

func TestGetAll_InvalidPageDefaults(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	svc := newService(repo)
	_, _, err := svc.GetAll(0, 0)
	if err != nil {
		t.Fatalf("expected no error with invalid pagination, got %v", err)
	}
}
