// Package testutil provides shared test helpers, mock builders,
// and fake implementations for use across all test packages.
package testutil

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/yourname/go-fiber-template/internal/domain"
)

// ─── Fake Data Builders ────────────────────────────────────────────────────────

func NewUser(overrides ...func(*domain.User)) domain.User {
	u := domain.User{
		ID:        1,
		Name:      "Test User",
		Email:     "test@example.com",
		Password:  "$2a$10$hashedpassword",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	for _, o := range overrides {
		o(&u)
	}
	return u
}

// ─── HTTP Test Helpers ─────────────────────────────────────────────────────────

// DoRequest fires a request against a Fiber app and returns the response.
func DoRequest(t *testing.T, app *fiber.App, method, path string, body interface{}, token ...string) *http.Response {
	t.Helper()

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("testutil.DoRequest: marshal body: %v", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if len(token) > 0 && token[0] != "" {
		req.Header.Set("Authorization", "Bearer "+token[0])
	}

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("testutil.DoRequest: app.Test: %v", err)
	}

	return resp
}

// DecodeBody unmarshals a JSON response body into v.
func DecodeBody(t *testing.T, resp *http.Response, v interface{}) {
	t.Helper()
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatalf("testutil.DecodeBody: %v", err)
	}
}

// AssertStatus fails the test if the response status doesn't match.
func AssertStatus(t *testing.T, resp *http.Response, expected int) {
	t.Helper()
	if resp.StatusCode != expected {
		body, _ := io.ReadAll(resp.Body)
		t.Errorf("expected status %d, got %d — body: %s", expected, resp.StatusCode, string(body))
	}
}

// ─── Mock: UserRepository ──────────────────────────────────────────────────────

type MockUserRepository struct {
	Users  map[uint]*domain.User
	NextID uint

	// Override per-test
	FindByIDFn    func(id uint) (*domain.User, error)
	FindByEmailFn func(email string) (*domain.User, error)
	CreateFn      func(user *domain.User) error
	UpdateFn      func(user *domain.User) error
	DeleteFn      func(id uint) error
	FindAllFn     func(page, limit int) ([]domain.User, int64, error)
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		Users:  make(map[uint]*domain.User),
		NextID: 1,
	}
}

func (m *MockUserRepository) FindAll(page, limit int) ([]domain.User, int64, error) {
	if m.FindAllFn != nil {
		return m.FindAllFn(page, limit)
	}
	users := make([]domain.User, 0, len(m.Users))
	for _, u := range m.Users {
		users = append(users, *u)
	}
	return users, int64(len(users)), nil
}

func (m *MockUserRepository) FindByID(id uint) (*domain.User, error) {
	if m.FindByIDFn != nil {
		return m.FindByIDFn(id)
	}
	u, ok := m.Users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	if m.FindByEmailFn != nil {
		return m.FindByEmailFn(email)
	}
	for _, u := range m.Users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *MockUserRepository) Create(user *domain.User) error {
	if m.CreateFn != nil {
		return m.CreateFn(user)
	}
	user.ID = m.NextID
	m.NextID++
	m.Users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Update(user *domain.User) error {
	if m.UpdateFn != nil {
		return m.UpdateFn(user)
	}
	m.Users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Delete(id uint) error {
	if m.DeleteFn != nil {
		return m.DeleteFn(id)
	}
	delete(m.Users, id)
	return nil
}
