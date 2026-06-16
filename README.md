LINK: https://arkin-ainyx.onrender.com

# Ainyx User API

RESTful API for managing users with `name` and `dob` (date of birth). Age is calculated dynamically when fetching user details.

## Tech Stack

- [Go Fiber](https://gofiber.io/) — HTTP framework
- PostgreSQL + [SQLC](https://sqlc.dev/) — type-safe database access
- [Uber Zap](https://github.com/uber-go/zap) — structured logging
- [go-playground/validator](https://github.com/go-playground/validator) — request validation

## Project Structure

```
cmd/server/          Application entrypoint
config/              Environment configuration
db/migrations/       SQL migrations
db/queries/          SQLC query definitions
db/sqlc/             Generated database code
internal/
  handler/           HTTP handlers
  repository/        Database layer
  service/           Business logic
  routes/            Route registration
  middleware/        Request ID & logging
  models/            Request/response types
  logger/            Zap logger setup
```

## Prerequisites

- Go 1.23+
- PostgreSQL 16+ (or Docker)
- [SQLC](https://docs.sqlc.dev/en/latest/overview/install.html) (for regenerating DB code)

## Quick Start with Docker

```bash
docker compose up --build
```

The API will be available at `http://localhost:8080`.

## Local Setup

1. Start PostgreSQL and run the migration:

```bash
psql "$DATABASE_URL" -f db/migrations/001_create_users.sql
```

2. Set environment variables (optional — defaults shown):

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/ainyx?sslmode=disable"
export PORT=8080
export LOG_LEVEL=info
```

3. Run the server:

```bash
go run ./cmd/server
```

## Regenerate SQLC Code

```bash
sqlc generate
```

## API Endpoints

| Method | Endpoint      | Description              |
|--------|---------------|--------------------------|
| POST   | `/users`      | Create a user            |
| GET    | `/users`      | List all users (with age)|
| GET    | `/users/:id`  | Get user by ID (with age)|
| PUT    | `/users/:id`  | Update a user            |
| DELETE | `/users/:id`  | Delete a user            |

### Create User

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice", "dob": "1990-05-10"}'
```

### Get User

```bash
curl http://localhost:8080/users/1
```

### List Users

```bash
curl http://localhost:8080/users
```

### Pagination (optional)

```bash
curl "http://localhost:8080/users?page=1&page_size=10"
```

### Update User

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Updated", "dob": "1991-03-15"}'
```

### Delete User

```bash
curl -X DELETE http://localhost:8080/users/1
```

## Run Tests

```bash
go test ./...
```

## Middleware

- `X-Request-ID` — injected on every response (generated if not provided)
- Request duration logged via Zap
# Arkin-Ainyx
