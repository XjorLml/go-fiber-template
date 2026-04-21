package tests

import (
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/yourname/go-fiber-template/internal/domain"
	"github.com/yourname/go-fiber-template/internal/middleware"
	"github.com/yourname/go-fiber-template/internal/service"
	"github.com/yourname/go-fiber-template/tests/mocks"
)

func jwtApp(t *testing.T) (*fiber.App, string) {
	t.Helper()

	cfg := mocks.TestConfig()
	repo := mocks.NewUserRepositoryMock()
	svc := service.NewUserService(repo, cfg)

	_, err := svc.Register(&domain.RegisterRequest{
		Name:     "Alice",
		Email:    "alice@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("jwtApp: register failed: %v", err)
	}

	authResp, err := svc.Login(&domain.LoginRequest{
		Email:    "alice@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("jwtApp: login failed: %v", err)
	}

	app := fiber.New()
	app.Get("/protected", middleware.JWT(cfg), func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"userID": c.Locals("userID")})
	})

	return app, authResp.Token
}
