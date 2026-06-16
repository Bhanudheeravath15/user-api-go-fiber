# User API — Go + PostgreSQL + SQLC

A production-ready REST API for managing users with dynamic age calculation.

## Tech Stack

- **Go 1.23** — runtime
- **GoFiber v2** — HTTP framework
- **PostgreSQL 16** — database
- **SQLC** — type-safe SQL code generation (pgx/v5)
- **Uber Zap** — structured logging
- **go-playground/validator v10** — input validation
- **Docker + Docker Compose** — containerization

## Prerequisites

- Go 1.23+
- Docker & Docker Compose
- `sqlc` CLI: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`

## Quick Start with Docker (recommended)

```bash
cp .env.example .env
docker compose up --build
```

The API is available at `http://localhost:8080`.

## Manual Setup

```bash
# 1. Install dependencies.
go mod download

# 2. Start PostgreSQL.
docker compose up postgres -d

# 3. Apply the migration.
make migrate

# 4. Generate SQLC code.
make sqlc

# 5. Start the server.
make run
```

## API Reference

### Health Check
`GET /health` → `200 { "status": "ok" }`

### Create User
`POST /users`

Request:
```json
{ "name": "Alice", "dob": "1995-06-15" }
```

Response `201`:
```json
{ "id": 1, "name": "Alice", "dob": "1995-06-15", "age": 30 }
```

### Get User
`GET /users/:id` → `200` / `404`

Response:
```json
{ "id": 1, "name": "Alice", "dob": "1995-06-15", "age": 30 }
```

### Update User
`PUT /users/:id` → `200` / `404`

Request:
```json
{ "name": "Alice Updated", "dob": "1991-03-15" }
```

### Delete User
`DELETE /users/:id` → `204` / `404`

### List Users (paginated)
`GET /users?page=1` → `200`

```json
{
  "data": [
    { "id": 11, "name": "Bob", "dob": "2000-01-01", "age": 25 }
  ],
  "total": 50,
  "page": 1,
  "page_size": 10,
  "total_pages": 5
}
```

### Validation Errors
`POST /users` with invalid body → `422 Unprocessable Entity`

```json
{
  "error": "validation failed",
  "fields": {
    "DOB":  "must be a valid date in format YYYY-MM-DD",
    "Name": "this field is required"
  }
}
```

## Response Headers

Every response includes:

- `X-Request-ID: <uuid>` — unique trace ID per request, also propagated to logs.

## Running Tests

```bash
make test           # all tests
make test-age       # age package only
```

The age test suite covers birthday-already-passed, birthday-not-yet,
birthday-today, newborn, and the Feb 29 leap-year edge case.

## Project Structure

```
user-api/
├── cmd/server/main.go        # Entry point
├── internal/
│   ├── config/               # Env config loader
│   ├── db/
│   │   ├── migrations/       # SQL migrations
│   │   ├── query/            # SQLC query definitions
│   │   └── sqlc/             # SQLC generated code
│   ├── handler/              # HTTP handlers (controllers)
│   ├── middleware/           # RequestID + Zap logger
│   ├── model/                # Request/Response DTOs
│   ├── repository/           # Wraps SQLC Queries
│   ├── router/               # Route definitions
│   ├── service/              # Business logic + age calc
│   └── validator/            # Singleton validator with custom rules
├── pkg/age/                  # Age calculation utility + tests
├── sqlc.yaml                 # SQLC config
├── Dockerfile                # Multi-stage build (FROM scratch)
├── docker-compose.yml        # Postgres + API
├── Makefile                  # Build/run/test shortcuts
└── README.md
```

## License

MIT
