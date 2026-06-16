# User API — Go + PostgreSQL + SQLC

A production-ready REST API for managing users with **dynamic age calculation** from their date of birth. Built with GoFiber, PostgreSQL, SQLC, Uber Zap, and `go-playground/validator`.

Age is computed on every read using Go's `time` package — it is never stored — so the value is always correct regardless of when a user is fetched.

---

## Table of Contents

1. [Features](#features)
2. [Tech Stack](#tech-stack)
3. [Architecture](#architecture)
4. [Project Structure](#project-structure)
5. [Prerequisites](#prerequisites)
6. [Quick Start — Docker (recommended)](#quick-start--docker-recommended)
7. [Manual Setup — Local Development](#manual-setup--local-development)
8. [Configuration / Environment Variables](#configuration--environment-variables)
9. [Database Schema](#database-schema)
10. [API Reference](#api-reference)
11. [Response Headers](#response-headers)
12. [Error Handling](#error-handling)
13. [Running Tests](#running-tests)
14. [Makefile Targets](#makefile-targets)
15. [How Age Is Calculated](#how-age-is-calculated)
16. [Logging](#logging)
17. [Troubleshooting](#troubleshooting)
18. [Project Layout — File-by-File](#project-layout--file-by-file)
19. [License](#license)

---

## Features

- ✅ Full CRUD for users (`POST`, `GET`, `PUT`, `DELETE`)
- ✅ Paginated list with total/page/page_size/total_pages
- ✅ **Dynamic age calculation** in `time` (no `age` column in DB)
- ✅ `pgx/v5` connection pool for high-throughput DB access
- ✅ **SQLC** for type-safe, compile-time-checked SQL
- ✅ Structured logging with **Uber Zap** (JSON or console, request_id, duration, status)
- ✅ `X-Request-ID` middleware (honors upstream ID or generates a UUID)
- ✅ Request-duration logging middleware
- ✅ Custom `dob_not_future` validation rule
- ✅ Singleton validator (avoids reflection cost on every request)
- ✅ Clean HTTP status codes: `200`, `201`, `204`, `400`, `404`, `422`, `500`
- ✅ Field-level validation errors
- ✅ Graceful shutdown on `SIGINT` / `SIGTERM` (5 s timeout)
- ✅ `recover` middleware catches panics → 500
- ✅ `/health` endpoint for K8s/load-balancer readiness probes
- ✅ Multi-stage `Dockerfile` (final image is `FROM scratch`, sub-15 MB)
- ✅ Docker Compose with Postgres healthcheck + `service_healthy` dependency
- ✅ **Unit tests** for age calc including Feb 29 leap-year edge case

---

## Tech Stack

| Component             | Version | Purpose                                  |
|-----------------------|---------|------------------------------------------|
| Go                    | 1.23+   | Runtime                                  |
| GoFiber               | v2.52   | HTTP framework                           |
| pgx / pgxpool         | v5.10   | Postgres driver + connection pool        |
| SQLC                  | v1.31   | Type-safe SQL code generation           |
| PostgreSQL            | 16      | Database                                 |
| Uber Zap              | v1.28   | Structured logging                       |
| go-playground/validator | v10.30 | Input validation                         |
| godotenv              | v1.5    | `.env` file loader (dev only)            |
| google/uuid           | v1.6    | Request ID generation                    |
| Docker                | 24+     | Containerization                         |

---

## Architecture

```
                  ┌────────────────────────────────────────┐
                  │             HTTP Client                │
                  └──────────────────┬─────────────────────┘
                                     │
                  ┌──────────────────▼─────────────────────┐
                  │   RequestID  →  ZapLogger  →  Recover  │  (global middleware)
                  └──────────────────┬─────────────────────┘
                                     │
                  ┌──────────────────▼─────────────────────┐
                  │              Fiber Router              │
                  │       /health  +  /users (group)        │
                  └──────────────────┬─────────────────────┘
                                     │
                  ┌──────────────────▼─────────────────────┐
                  │            UserHandler (HTTP)           │
                  │   parseID · BodyParser · Validator     │
                  └──────────────────┬─────────────────────┘
                                     │
                  ┌──────────────────▼─────────────────────┐
                  │           UserService (logic)          │
                  │   ErrNotFound · toUserResponse · Age   │
                  └──────────────────┬─────────────────────┘
                                     │
                  ┌──────────────────▼─────────────────────┐
                  │        UserRepository (adapter)        │
                  │     string DOB → pgtype.Date           │
                  └──────────────────┬─────────────────────┘
                                     │
                  ┌──────────────────▼─────────────────────┐
                  │       SQLC Queries (generated)         │
                  │   CreateUser · GetUserByID · Update…   │
                  └──────────────────┬─────────────────────┘
                                     │
                  ┌──────────────────▼─────────────────────┐
                  │           PostgreSQL 16                │
                  └────────────────────────────────────────┘
```

Each layer is independently testable and replaceable. The handler never touches the DB; the service never touches HTTP types; the repository never returns a wire-format DTO.

---

## Project Structure

```
user-api/
├── cmd/
│   └── server/
│       └── main.go                  # Entry point: config + logger + pool + wiring + graceful shutdown
├── internal/
│   ├── config/
│   │   └── config.go                # Env-based config loader
│   ├── db/
│   │   ├── migrations/
│   │   │   └── 001_create_users.sql # users table + idx_users_name
│   │   ├── query/
│   │   │   └── users.sql            # SQLC query definitions
│   │   └── sqlc/                    # SQLC-generated code (do not edit)
│   │       ├── db.go
│   │       ├── models.go
│   │       └── users.sql.go
│   ├── handler/
│   │   └── user_handler.go          # Fiber HTTP handlers
│   ├── middleware/
│   │   ├── request_id.go            # X-Request-ID injection
│   │   └── logger.go                # Zap request logger
│   ├── model/
│   │   └── user.go                  # Request / Response DTOs
│   ├── repository/
│   │   └── user_repository.go       # Wraps SQLC Queries
│   ├── router/
│   │   └── router.go                # Route definitions
│   ├── service/
│   │   └── user_service.go          # Business logic + age calculation
│   └── validator/
│       └── validator.go             # Singleton validator + custom rules
├── pkg/
│   └── age/
│       ├── age.go                   # Age calculation utility
│       └── age_test.go              # Unit tests (6 cases, incl. leap year)
├── sqlc.yaml                        # SQLC config
├── .env.example                     # Environment template (committed)
├── .gitignore
├── Dockerfile                       # Multi-stage scratch build
├── docker-compose.yml               # Postgres + API + healthcheck
├── Makefile                         # Convenience targets
├── go.mod / go.sum
└── README.md
```

---

## Prerequisites

| Tool       | Version | Notes                                          |
|------------|---------|------------------------------------------------|
| Go         | 1.23+   | `go version`                                   |
| Docker     | 24+     | For containerized run                          |
| Docker Compose | v2 (`docker compose`) | Bundled with modern Docker                |
| sqlc CLI   | latest  | `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest` (only needed if you change SQL) |
| psql       | 16      | Optional — for manual migration               |

---

## Quick Start — Docker (recommended)

This brings up **PostgreSQL 16** + the **API** with a single command. The Postgres container auto-applies the migration on first boot via its `docker-entrypoint-initdb.d` mount.

```bash
# 1. Clone
git clone <your-repo-url> user-api
cd user-api

# 2. Copy env template
cp .env.example .env

# 3. Start everything
docker compose up --build
```

You should see:

```
userapi_db       | PostgreSQL init process complete; ready for start of command
userapi_server   | database connected successfully
userapi_server   | server starting  {"port": "8080"}
```

Test it:

```bash
curl http://localhost:8080/health
# {"status":"ok"}

curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
# {"id":1,"name":"Alice","dob":"1990-05-10","age":36}
```

Stop it with `docker compose down`. Add `-v` to also drop the `pgdata` volume.

---

## Manual Setup — Local Development

Useful when you want fast iteration on Go code (no container rebuild).

```bash
# 1. Install Go dependencies
go mod download

# 2. Start ONLY the database (no api service)
docker compose up postgres -d

# 3. Apply migration
make migrate
#   or: psql "$DATABASE_URL" -f internal/db/migrations/001_create_users.sql

# 4. Generate SQLC code (only if you change SQL)
make sqlc
#   or: sqlc generate

# 5. Run the server
make run
#   or: go run ./cmd/server
```

The server listens on `:8080` (configurable via `SERVER_PORT`).

---

## Configuration / Environment Variables

All configuration is loaded from environment variables. A `.env` file is read automatically in development (via `godotenv`) and ignored in production.

| Variable        | Required | Default                                        | Description                                |
|-----------------|----------|------------------------------------------------|--------------------------------------------|
| `SERVER_PORT`   | no       | `8080`                                         | Port the Fiber app listens on              |
| `DATABASE_URL`  | **yes**  | —                                              | PostgreSQL connection string (pgx format)  |
| `APP_ENV`       | no       | `development`                                  | `production` enables Zap's JSON encoder    |
| `PAGE_SIZE`     | no       | `10`                                           | Page size for `GET /users`                 |

Example `.env`:

```env
SERVER_PORT=8080
DATABASE_URL=postgres://postgres:password@localhost:5432/userapi?sslmode=disable
APP_ENV=development
PAGE_SIZE=10
```

`DATABASE_URL` follows the standard pgx format:

```
postgres://<user>:<password>@<host>:<port>/<dbname>?sslmode=<disable|require|verify-full>
```

---

## Database Schema

```sql
CREATE TABLE IF NOT EXISTS users (
    id    SERIAL      PRIMARY KEY,
    name  TEXT        NOT NULL,
    dob   DATE        NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_users_name ON users (name);
```

- `id` is auto-incremented by Postgres.
- `dob` is a `DATE` (not `TIMESTAMP`) — semantically correct, no timezone bugs.
- `idx_users_name` accelerates any future search-by-name queries.

---

## API Reference

Base URL: `http://localhost:8080`

All request and response bodies are JSON. The `X-Request-ID` header is set on every response.

### `GET /health`

Liveness / readiness check.

**Response 200**
```json
{ "status": "ok" }
```

---

### `POST /users`

Create a new user.

**Request body**
```json
{ "name": "Alice", "dob": "1990-05-10" }
```

| Field | Type   | Required | Rules                                                  |
|-------|--------|----------|--------------------------------------------------------|
| name  | string | yes      | 2–100 characters                                       |
| dob   | string | yes      | `YYYY-MM-DD`, must not be in the future                |

**Response 201**
```json
{ "id": 1, "name": "Alice", "dob": "1990-05-10", "age": 36 }
```

---

### `GET /users/:id`

Fetch one user with the dynamically calculated age.

**Response 200**
```json
{ "id": 1, "name": "Alice", "dob": "1990-05-10", "age": 36 }
```

**Response 404**
```json
{ "error": "user not found" }
```

---

### `PUT /users/:id`

Update an existing user.

**Request body** (same validation as `POST`)
```json
{ "name": "Alice Updated", "dob": "1991-03-15" }
```

**Response 200**
```json
{ "id": 1, "name": "Alice Updated", "dob": "1991-03-15", "age": 35 }
```

**Response 404** — user with that id does not exist.

---

### `DELETE /users/:id`

Delete a user.

**Response 204** — empty body, no content.

---

### `GET /users?page=N`

List users, paginated.

| Query param | Default | Description      |
|-------------|---------|------------------|
| `page`      | `1`     | 1-based page number |

**Response 200**
```json
{
  "data": [
    { "id": 1, "name": "Alice", "dob": "1990-05-10", "age": 36 },
    { "id": 2, "name": "Bob",   "dob": "1995-08-20", "age": 30 }
  ],
  "total":      2,
  "page":       1,
  "page_size":  10,
  "total_pages": 1
}
```

---

## Response Headers

| Header          | Always? | Description                                                |
|-----------------|---------|------------------------------------------------------------|
| `Content-Type`  | yes     | `application/json`                                         |
| `X-Request-ID`  | yes     | UUID (or echoed from your request) for tracing this call   |

You can supply your own `X-Request-ID` on the request and the server will echo it back. The same id appears in every log line for that request, which is invaluable for debugging.

```bash
curl -i -H "X-Request-ID: my-trace-abc" http://localhost:8080/users/1
# Response header:  X-Request-Id: my-trace-abc
# Log line:         ... http request { "request_id": "my-trace-abc", ... }
```

---

## Error Handling

The API uses standard HTTP status codes and a consistent JSON shape:

| Code | When                                                                |
|------|---------------------------------------------------------------------|
| 200  | Successful read or update                                            |
| 201  | Resource created                                                     |
| 204  | Resource deleted                                                     |
| 400  | Malformed body or invalid path parameter (e.g. `/users/abc`)         |
| 404  | User not found                                                       |
| 422  | Validation failed — see `fields` for per-field error messages        |
| 500  | Unexpected internal error (also caught by `recover` middleware)      |

### Example: validation error (HTTP 422)

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"X","dob":"2099-01-01"}'
```

```json
{
  "error": "validation failed",
  "fields": {
    "DOB":  "date of birth cannot be in the future",
    "Name": "must be at least 2 characters"
  }
}
```

---

## Running Tests

```bash
# All tests
make test

# Age calculation only (faster, no DB needed)
make test-age
```

The age package covers six cases — all pass:

| Case                                  | Verifies                                  |
|---------------------------------------|-------------------------------------------|
| Birthday already passed this year     | Standard year subtraction                 |
| Birthday not yet reached this year    | The most commonly missed edge case        |
| Birthday is exactly today             | Boundary condition                        |
| Newborn (dob = now)                   | Zero age                                  |
| Born on Feb 29 leap day               | Leap-year safe                            |
| Future DOB                            | Negative-result clamping                  |

---

## Makefile Targets

```bash
make run            # go run ./cmd/server
make build          # compile to bin/server (CGO disabled, stripped)
make sqlc           # regenerate SQLC code
make test           # go test -race -v ./...
make test-age       # go test -race -v ./pkg/age/...
make docker-up      # docker compose up --build -d
make docker-down    # docker compose down -v
make migrate        # apply migration via psql
make lint           # golangci-lint run ./...  (requires golangci-lint)
```

---

## How Age Is Calculated

The age function lives in [`pkg/age/age.go`](pkg/age/age.go) and is called from [`internal/service/user_service.go`](internal/service/user_service.go) (`toUserResponse`) on every read. It is **never** stored in the database.

```go
func Calculate(dob time.Time) int {
    now := time.Now()
    years := now.Year() - dob.Year()

    birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, time.UTC)
    if now.Before(birthdayThisYear) {
        years--      // birthday hasn't happened yet this year
    }
    if years < 0 {
        return 0
    }
    return years
}
```

Three subtleties most implementations get wrong:

1. **Birthday not yet reached this year** — must subtract 1.
2. **Born on Feb 29** — Go's `time.Date` normalises `Feb 29` of a non-leap year to `Mar 1`, which gives the correct "after Mar 1 = birthday passed" behaviour.
3. **Future DOB** — clamped to 0 (defensive).

---

## Logging

Uber Zap is initialized in `cmd/server/main.go` — `zap.NewProduction()` in production (JSON, machine-friendly), `zap.NewDevelopment()` everywhere else (colorized console).

Every HTTP request produces one log line with this shape:

```json
{
  "level":     "info",
  "ts":        "2026-06-16T15:15:54.804+05:30",
  "msg":       "http request",
  "request_id":"f4318efc-ebe2-4213-9438-4fc0b0cf8c3c",
  "method":    "DELETE",
  "path":      "/users/2",
  "status":    204,
  "duration":  "793.609µs",
  "ip":        "127.0.0.1",
  "user_agent":"curl/8.5.0"
}
```

Status-aware level: `2xx/3xx → INFO`, `4xx → WARN`, `5xx → ERROR`.

Service-level events (`user created`, `user updated`, `user deleted`) are logged from the service layer with the relevant fields.

---

## Troubleshooting

### `failed to connect to ... 127.0.0.1:5432`

Postgres isn't running, or your `DATABASE_URL` points to the wrong host/port.
- Docker path: `docker compose ps` should show `userapi_db` as `healthy`.
- Local path: `pg_isready -h 127.0.0.1 -p 5432` (or whatever port).

### `password authentication failed for user "postgres"`

The local Postgres you're connecting to expects a password. Either:
- Add the password to your `DATABASE_URL`: `postgres://postgres:YOUR_PASS@...`
- Or change your local `pg_hba.conf` to `trust` for local connections (development only).

### `relation "users" does not exist`

The migration hasn't been applied. Run `make migrate`, or let Docker apply it automatically by mounting the migrations folder (already configured in `docker-compose.yml`).

### `dial tcp 127.0.0.1:8080: connect: connection refused`

The server isn't running. Check the log output of your `docker compose up` or the terminal where you ran `make run`.

### `sqlc: command not found`

Install the SQLC CLI: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest` and ensure `$HOME/go/bin` is on your `PATH`.

### `bind: address already in use`

Another process is using port 8080. Either stop it or set `SERVER_PORT=8081` in `.env`.

### Generated image is larger than 15 MB

You're not using the multi-stage build. Always build with `docker build` (which uses the `Dockerfile` in this repo), not `docker compose build` with a custom target.

---

## Project Layout — File-by-File

| File                                                | Responsibility                                                                 |
|-----------------------------------------------------|--------------------------------------------------------------------------------|
| `cmd/server/main.go`                                | Wires everything; pgxpool, Zap, Fiber, recover, graceful shutdown              |
| `internal/config/config.go`                         | Reads env vars into a `Config` struct                                          |
| `internal/db/migrations/001_create_users.sql`       | Schema for `users` table                                                       |
| `internal/db/query/users.sql`                       | SQLC-annotated queries                                                         |
| `internal/db/sqlc/`                                 | Auto-generated; **do not edit**                                                |
| `internal/handler/user_handler.go`                  | Fiber HTTP handlers; `parseID`, body parsing, status code mapping              |
| `internal/middleware/request_id.go`                 | Honors or generates `X-Request-ID`                                             |
| `internal/middleware/logger.go`                     | Per-request Zap log with method, path, status, duration                        |
| `internal/model/user.go`                            | Request/Response DTOs                                                          |
| `internal/repository/user_repository.go`            | SQLC adapter; converts `string` ↔ `pgtype.Date`                                |
| `internal/router/router.go`                         | Registers global middleware and `/health` + `/users` routes                     |
| `internal/service/user_service.go`                  | Business logic, dynamic age, `ErrNotFound`, Zap logs                           |
| `internal/validator/validator.go`                   | Singleton validator, `dob_not_future` custom rule                              |
| `pkg/age/age.go`                                    | `Calculate(dob) int`                                                           |
| `pkg/age/age_test.go`                               | Unit tests for age calc                                                        |
| `sqlc.yaml`                                         | SQLC config (pgx/v5, JSON tags)                                                |
| `Dockerfile`                                        | Multi-stage `golang:1.23-alpine` → `FROM scratch`                              |
| `docker-compose.yml`                                | Postgres 16-alpine + healthcheck + api with `depends_on: service_healthy`       |
| `Makefile`                                          | `run`, `build`, `sqlc`, `test`, `test-age`, `docker-up/down`, `migrate`, `lint`|
| `.env.example`                                      | Env template (committed)                                                       |
| `.gitignore`                                        | Ignores `.env`, `bin/`, IDE files                                              |

---

## License

MIT
