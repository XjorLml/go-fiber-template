package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/yourname/go-fiber-template/config"
	"github.com/yourname/go-fiber-template/internal/handler"
	"github.com/yourname/go-fiber-template/internal/middleware"
	"github.com/yourname/go-fiber-template/internal/repository"
	"github.com/yourname/go-fiber-template/internal/service"
	"github.com/yourname/go-fiber-template/pkg/database"
	"github.com/yourname/go-fiber-template/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	// ── Config ────────────────────────────────────────────────────────────────
	cfg := config.Load()

	// ── Structured Logger ─────────────────────────────────────────────────────
	log := logger.Must(cfg.AppEnv)
	defer log.Sync() //nolint:errcheck

	// ── Database ──────────────────────────────────────────────────────────────
	db, err := database.Connect(cfg, log)
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}

	// if err := db.AutoMigrate(&domain.User{}); err != nil {
	// 	log.Fatal("failed to run migrations", zap.Error(err))
	// }

	// ── Dependency Injection ──────────────────────────────────────────────────
	//
	//  Handler → Service → Repository → DB
	//
	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo, cfg)
	userHandler := handler.NewUserHandler(userSvc)

	// ── Fiber App ─────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:      "Go Fiber Template",
		ErrorHandler: globalErrorHandler(log),
		BodyLimit:    4 * 1024 * 1024, // 4 MB max request body
	})

	// ── Global Middleware (order matters) ─────────────────────────────────────
	app.Use(recover.New(recover.Config{
		EnableStackTrace: cfg.AppEnv != "production",
	}))
	app.Use(middleware.ZapLogger(log))            // structured request logging
	app.Use(middleware.CORS(cfg))                 // env-aware CORS
	app.Use(middleware.RateLimiter(cfg))          // per-IP rate limiting
	app.Use(middleware.Timeout(10 * time.Second)) // global request timeout

	// ── Health Check (DB-aware) ───────────────────────────────────────────────
	app.Get("/health", func(c *fiber.Ctx) error {
		if err := database.Ping(db); err != nil {
			log.Error("health check: DB unreachable", zap.Error(err))
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status":   "degraded",
				"database": "unreachable",
			})
		}
		return c.JSON(fiber.Map{
			"status":   "ok",
			"database": "reachable",
		})
	})

	// ── API v1 ────────────────────────────────────────────────────────────────
	v1 := app.Group("/api/v1")

	authMiddleware := middleware.JWT(cfg)
	userHandler.Register(v1, authMiddleware)
	// productHandler.Register(v1, authMiddleware)

	// ── Start Server ──────────────────────────────────────────────────────────
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	log.Info("server starting", zap.String("addr", addr), zap.String("env", cfg.AppEnv))

	if err := app.Listen(addr); err != nil {
		log.Fatal("server stopped", zap.Error(err))
	}
}

func globalErrorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
		}

		log.Error("unhandled error",
			zap.Int("status", code),
			zap.String("path", c.Path()),
			zap.Error(err),
		)

		return c.Status(code).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}
}
