# go-fiber-template# Go Fiber Template

Layered architecture template for Go Fiber REST APIs.

## Architecture

```
Handler → Service → Repository → DB
   ↓          ↓           ↓
(HTTP)   (business)   (data access)
```

Dependency direction is always **inward**. Each layer depends only on the interface of the layer below it — never on a concrete implementation.

```
cmd/server/
└── main.go              ← wires all dependencies, starts server

internal/
├── domain/
│   └── user.go          ← entities + DTOs + Repository/Service interfaces (ports)
├── handler/
│   └── user_handler.go  ← HTTP: parse request → call service → return response
├── service/
│   └── user_service.go  ← business rules, JWT generation
├── repository/
│   └── user_repository.go ← GORM queries, implements domain.UserRepository
└── middleware/
    └── auth.go          ← JWT validation, CORS, logger

pkg/
├── response/            ← standard JSON response helpers
└── validator/           ← struct validation with formatted errors

config/
└── config.go            ← loads .env into typed Config struct
```

## Quick Start

```bash
cp .env.example .env
# fill in your DB credentials

go mod tidy
make run
```

## Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | /health | - | Health check |
| POST | /api/v1/users/register | - | Register user |
| POST | /api/v1/users/login | - | Login → returns JWT |
| GET | /api/v1/users | ✅ | List users (paginated) |
| GET | /api/v1/users/me | ✅ | Current user |
| GET | /api/v1/users/:id | ✅ | Get user by ID |
| PUT | /api/v1/users/:id | ✅ | Update user |
| DELETE | /api/v1/users/:id | ✅ | Delete user |

## Adding a New Resource

1. Define entity + DTOs + interfaces in `internal/domain/product.go`
2. Implement `internal/repository/product_repository.go`
3. Implement `internal/service/product_service.go`
4. Implement `internal/handler/product_handler.go`
5. Wire in `cmd/server/main.go`
