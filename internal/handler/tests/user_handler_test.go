package handler_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/yourname/go-fiber-template/internal/domain"
	"github.com/yourname/go-fiber-template/internal/handler"
	"github.com/yourname/go-fiber-template/internal/testutil"
)

// ─── Mock UserService ──────────────────────────────────────────────────────────

type mockUserService struct {
	GetAllFn   func(page, limit int) ([]domain.User, int64, error)
	GetByIDFn  func(id uint) (*domain.User, error)
	RegisterFn func(req *domain.RegisterRequest) (*domain.User, error)
	LoginFn    func(req *domain.LoginRequest) (*domain.AuthResponse, error)
	UpdateFn   func(id uint, req *domain.UpdateUserRequest) (*domain.User, error)
	DeleteFn   func(id uint) error
}

func (m *mockUserService) GetAll(p, l int) ([]domain.User, int64, error) { return m.GetAllFn(p, l) }
func (m *mockUserService) GetByID(id uint) (*domain.User, error)         { return m.GetByIDFn(id) }
func (m *mockUserService) Register(req *domain.RegisterRequest) (*domain.User, error) {
	return m.RegisterFn(req)
}
func (m *mockUserService) Login(req *domain.LoginRequest) (*domain.AuthResponse, error) {
	return m.LoginFn(req)
}
func (m *mockUserService) Update(id uint, req *domain.UpdateUserRequest) (*domain.User, error) {
	return m.UpdateFn(id, req)
}
func (m *mockUserService) Delete(id uint) error { return m.DeleteFn(id) }

// ─── Test App Builder ──────────────────────────────────────────────────────────

func newTestApp(svc domain.UserService) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}})

	h := handler.NewUserHandler(svc)
	v1 := app.Group("/api/v1")
	users := v1.Group("/users")
	users.Post("/register", h.Register_)
	users.Post("/login", h.Login)
	users.Get("/", h.GetAll)
	users.Get("/:id", h.GetByID)
	users.Put("/:id", h.Update)
	users.Delete("/:id", h.Delete)
	return app
}

// ─── POST /users/register ──────────────────────────────────────────────────────

func TestHandler_Register_Success(t *testing.T) {
	svc := &mockUserService{
		RegisterFn: func(req *domain.RegisterRequest) (*domain.User, error) {
			u := testutil.NewUser(func(u *domain.User) { u.Email = req.Email })
			return &u, nil
		},
	}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodPost, "/api/v1/users/register",
		map[string]string{"name": "Alice", "email": "alice@example.com", "password": "secret123"})
	testutil.AssertStatus(t, resp, http.StatusCreated)
}

func TestHandler_Register_ValidationFail(t *testing.T) {
	resp := testutil.DoRequest(t, newTestApp(&mockUserService{}), http.MethodPost,
		"/api/v1/users/register", map[string]string{"name": "x"})
	testutil.AssertStatus(t, resp, http.StatusUnprocessableEntity)
}

// ─── POST /users/login ─────────────────────────────────────────────────────────

func TestHandler_Login_Success(t *testing.T) {
	user := testutil.NewUser()
	svc := &mockUserService{
		LoginFn: func(req *domain.LoginRequest) (*domain.AuthResponse, error) {
			return &domain.AuthResponse{Token: "jwt.token.here", User: user}, nil
		},
	}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodPost, "/api/v1/users/login",
		map[string]string{"email": "test@example.com", "password": "password123"})
	testutil.AssertStatus(t, resp, http.StatusOK)

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	testutil.DecodeBody(t, resp, &body)
	if body.Data.Token == "" {
		t.Error("expected token in response")
	}
}

func TestHandler_Login_InvalidCredentials(t *testing.T) {
	svc := &mockUserService{
		LoginFn: func(req *domain.LoginRequest) (*domain.AuthResponse, error) {
			return nil, domain.ErrInvalidCreds
		},
	}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodPost, "/api/v1/users/login",
		map[string]string{"email": "test@example.com", "password": "wrong"})
	testutil.AssertStatus(t, resp, http.StatusUnauthorized)
}

// ─── GET /users/:id ────────────────────────────────────────────────────────────

func TestHandler_GetByID_Found(t *testing.T) {
	user := testutil.NewUser()
	svc := &mockUserService{GetByIDFn: func(id uint) (*domain.User, error) { return &user, nil }}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodGet, "/api/v1/users/1", nil)
	testutil.AssertStatus(t, resp, http.StatusOK)
}

func TestHandler_GetByID_NotFound(t *testing.T) {
	svc := &mockUserService{
		GetByIDFn: func(id uint) (*domain.User, error) { return nil, domain.ErrNotFound },
	}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodGet, "/api/v1/users/999", nil)
	testutil.AssertStatus(t, resp, http.StatusNotFound)
}

func TestHandler_GetByID_InvalidID(t *testing.T) {
	resp := testutil.DoRequest(t, newTestApp(&mockUserService{}), http.MethodGet,
		"/api/v1/users/abc", nil)
	testutil.AssertStatus(t, resp, http.StatusBadRequest)
}

// ─── GET /users ────────────────────────────────────────────────────────────────

func TestHandler_GetAll_Success(t *testing.T) {
	users := []domain.User{testutil.NewUser(), testutil.NewUser()}
	svc := &mockUserService{
		GetAllFn: func(p, l int) ([]domain.User, int64, error) { return users, int64(len(users)), nil },
	}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodGet, "/api/v1/users?page=1&limit=10", nil)
	testutil.AssertStatus(t, resp, http.StatusOK)
}

// ─── DELETE /users/:id ─────────────────────────────────────────────────────────

func TestHandler_Delete_Success(t *testing.T) {
	svc := &mockUserService{DeleteFn: func(id uint) error { return nil }}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodDelete, "/api/v1/users/1", nil)
	testutil.AssertStatus(t, resp, http.StatusOK)
}

func TestHandler_Delete_NotFound(t *testing.T) {
	svc := &mockUserService{DeleteFn: func(id uint) error { return domain.ErrNotFound }}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodDelete, "/api/v1/users/999", nil)
	testutil.AssertStatus(t, resp, http.StatusNotFound)
}

// ─── PUT /users/:id ────────────────────────────────────────────────────────────

func TestHandler_Update_Success(t *testing.T) {
	user := testutil.NewUser(func(u *domain.User) { u.Name = "Updated Name" })
	svc := &mockUserService{
		UpdateFn: func(id uint, req *domain.UpdateUserRequest) (*domain.User, error) { return &user, nil },
	}
	resp := testutil.DoRequest(t, newTestApp(svc), http.MethodPut, "/api/v1/users/1",
		map[string]string{"name": "Updated Name"})
	testutil.AssertStatus(t, resp, http.StatusOK)
}

func Test_mockUserService_GetAll(t *testing.T) {
	type args struct {
		p int
		l int
	}
	tests := []struct {
		name    string
		m       *mockUserService
		args    args
		want    []domain.User
		want1   int64
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, err := tt.m.GetAll(tt.args.p, tt.args.l)
			if (err != nil) != tt.wantErr {
				t.Errorf("mockUserService.GetAll() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("mockUserService.GetAll() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("mockUserService.GetAll() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func Test_mockUserService_GetByID(t *testing.T) {
	type args struct {
		id uint
	}
	tests := []struct {
		name    string
		m       *mockUserService
		args    args
		want    *domain.User
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.m.GetByID(tt.args.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("mockUserService.GetByID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("mockUserService.GetByID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_mockUserService_Register(t *testing.T) {
	type args struct {
		req *domain.RegisterRequest
	}
	tests := []struct {
		name    string
		m       *mockUserService
		args    args
		want    *domain.User
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.m.Register(tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("mockUserService.Register() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("mockUserService.Register() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_mockUserService_Login(t *testing.T) {
	type args struct {
		req *domain.LoginRequest
	}
	tests := []struct {
		name    string
		m       *mockUserService
		args    args
		want    *domain.AuthResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.m.Login(tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("mockUserService.Login() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("mockUserService.Login() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_mockUserService_Update(t *testing.T) {
	type args struct {
		id  uint
		req *domain.UpdateUserRequest
	}
	tests := []struct {
		name    string
		m       *mockUserService
		args    args
		want    *domain.User
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.m.Update(tt.args.id, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("mockUserService.Update() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("mockUserService.Update() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_mockUserService_Delete(t *testing.T) {
	type args struct {
		id uint
	}
	tests := []struct {
		name    string
		m       *mockUserService
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.m.Delete(tt.args.id); (err != nil) != tt.wantErr {
				t.Errorf("mockUserService.Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_newTestApp(t *testing.T) {
	type args struct {
		svc domain.UserService
	}
	tests := []struct {
		name string
		args args
		want *fiber.App
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newTestApp(tt.args.svc); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("newTestApp() = %v, want %v", got, tt.want)
			}
		})
	}
}
