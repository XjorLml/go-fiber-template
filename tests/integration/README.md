# Integration Tests

Integration tests require a real Postgres database. They are intentionally
kept separate from unit tests so CI can run unit tests without infrastructure.

## Setup

```bash
# Start Postgres via Docker
docker run --rm -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=myapp_test \
  -p 5433:5432 postgres:16-alpine

# Copy env and point to test DB
cp .env.example .env.test
# Set DB_PORT=5433 and DB_NAME=myapp_test in .env.test
```

## Running

```bash
# Unit tests only (no DB required)
go test ./internal/... ./pkg/...

# Integration tests (requires DB)
go test ./tests/integration/...

# All tests
go test ./...

# With race detector (recommended in CI)
go test -race ./...

# With coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## What goes in each folder

| Folder | What to test | DB required |
|--------|-------------|-------------|
| `internal/service/tests/` | Service business logic — use mocks | ❌ |
| `internal/handler/tests/` | HTTP layer — status codes, request parsing | ❌ |
| `internal/middleware/tests/` | JWT validation, rate limiting | ❌ |
| `internal/repository/tests/` | Repository SQL queries | ✅ |
| `pkg/*/tests/` | Shared pkg utilities | ❌ |
| `tests/integration/` | Full request → DB → response flows | ✅ |
| `tests/mocks/` | Shared mock implementations | — |
