.PHONY: run build tidy dev test test-cover test-service test-handler test-pkg test-short lint

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

tidy:
	go mod tidy

dev:
	air ./cmd/server   # requires: go install github.com/cosmtrek/air@latest

# ── Testing ───────────────────────────────────────────────────────────────────

test:
	go test ./... -v

test-cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report written to coverage.html"

test-service:
	go test ./internal/service/... -v

test-handler:
	go test ./internal/handler/... -v

test-pkg:
	go test ./pkg/... -v

test-short:~
	go test ./... -short

lint:
	golangci-lint run ./...
