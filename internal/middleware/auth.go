package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	fiberLimiter "github.com/gofiber/fiber/v2/middleware/limiter"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/golang-jwt/jwt/v4"
	"github.com/yourname/go-fiber-template/config"
	"github.com/yourname/go-fiber-template/pkg/response"
	"go.uber.org/zap"
)

// JWT returns JWT validation middleware.
// On success, injects `userID` and `email` into fiber.Ctx locals.
func JWT(cfg *config.Config) fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:  []byte(cfg.JWT.Secret),
		TokenLookup: "header:Authorization",
		AuthScheme:  "Bearer",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return response.Unauthorized(c)
		},
		SuccessHandler: func(c *fiber.Ctx) error {
			token := c.Locals("user").(*jwt.Token)
			claims := token.Claims.(jwt.MapClaims)

			if sub, ok := claims["sub"].(float64); ok {
				c.Locals("userID", uint(sub))
			}
			if email, ok := claims["email"].(string); ok {
				c.Locals("email", email)
			}

			return c.Next()
		},
	})
}

// RateLimiter restricts requests per IP using a sliding window.
// Reads limits from config (RATE_MAX_REQUESTS / RATE_WINDOW_SECS).
func RateLimiter(cfg *config.Config) fiber.Handler {
	return fiberLimiter.New(fiberLimiter.Config{
		Max:        cfg.Rate.MaxRequests,
		Expiration: time.Duration(cfg.Rate.WindowSecs) * time.Second,
		KeyGenerator: func(c *fiber.Ctx) string {
			// Rate-limit by IP. If behind a proxy, use X-Forwarded-For.
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   fmt.Sprintf("rate limit exceeded — max %d requests per %ds", cfg.Rate.MaxRequests, cfg.Rate.WindowSecs),
			})
		},
	})
}

// Timeout aborts requests that exceed the given duration.
func Timeout(duration time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		done := make(chan error, 1)

		go func() {
			done <- c.Next()
		}()

		select {
		case err := <-done:
			return err
		case <-time.After(duration):
			return c.Status(fiber.StatusRequestTimeout).JSON(fiber.Map{
				"success": false,
				"error":   "request timed out",
			})
		}
	}
}

// CORS sets CORS headers. Reads allowed origins from config.
// In production, set CORS_ALLOW_ORIGINS=https://yourapp.com
func CORS(cfg *config.Config) fiber.Handler {
	allowedOrigins := cfg.CORS.AllowOrigins
	originSet := buildOriginSet(allowedOrigins)

	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")

		if allowedOrigins == "*" {
			c.Set("Access-Control-Allow-Origin", "*")
		} else if _, ok := originSet[origin]; ok {
			c.Set("Access-Control-Allow-Origin", origin)
			c.Set("Vary", "Origin")
		}

		c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Content-Type,Authorization")

		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}

// ZapLogger returns a structured request logger using uber/zap.
func ZapLogger(log *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		fields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("latency", duration),
			zap.String("ip", c.IP()),
		}

		if err != nil {
			fields = append(fields, zap.Error(err))
			log.Error("request error", fields...)
		} else if c.Response().StatusCode() >= 500 {
			log.Error("server error", fields...)
		} else if c.Response().StatusCode() >= 400 {
			log.Warn("client error", fields...)
		} else {
			log.Info("request", fields...)
		}

		return err
	}
}

func buildOriginSet(origins string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, o := range strings.Split(origins, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			set[o] = struct{}{}
		}
	}
	return set
}
