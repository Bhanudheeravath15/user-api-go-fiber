.PHONY: run build test sqlc docker-up docker-down migrate lint test-age

# Run locally.
run:
	go run ./cmd/server

# Build binary.
build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/server ./cmd/server

# Generate SQLC code.
sqlc:
	sqlc generate

# Run all unit tests with the race detector.
test:
	go test -race -v ./...

# Run only the age package tests.
test-age:
	go test -race -v ./pkg/age/...

# Docker compose.
docker-up:
	docker compose up --build -d

docker-down:
	docker compose down -v

# Apply migration manually (requires psql).
migrate:
	psql $(DATABASE_URL) -f internal/db/migrations/001_create_users.sql

# Lint (requires golangci-lint installed).
lint:
	golangci-lint run ./...
