# Go Service Boilerplate

A small but production-ready Go project intended as a **reference boilerplate for structuring services** using clean, layered, and testable architecture principles.

The goal of this project is not to build a feature-rich product, but to provide a solid starting structure that demonstrates:
- clear separation of concerns
- explicit dependency boundaries
- idiomatic Go project layout
- testable application and persistence layers

This repository can be used as a foundation for real services or as a reference when designing new Go projects.

---

## Features

- REST API built with `Echo`
- `PostgreSQL` with raw SQL (no ORM)
- `Layered / Clean` Architecture
- Explicit dependency injection (no magic DI container)
- Migrations with `golang-migrate`
- Structured logging with `zap`

---

## Project Structure

```
internal/
├── apperr/                 # Shared application-level errors
│   └── errors.go
├── infrastructure/         # External adapters (frameworks, drivers)
│   ├── db/                 # PostgreSQL connection
│   ├── http/               # Echo setup + HTTP middleware
│   └── logger/             # zap logger setup
├── module/
│   └── coin/               # Coin module (self-contained)
│       ├── model/          # Core data structures (Coin)
│       ├── usecase/        # Application logic (business rules)
│       ├── repository/     # Persistence interfaces + implementations
│       │   └── postgres/   # PostgreSQL implementation
│       └── handler/        # HTTP handlers (transport layer)

cmd/
└── api/
    └── main.go             # Composition root (wiring + server start)
```

---

## Architectural Overview

This project follows a layered / clean architecture style:

HTTP Handler → Usecase (Service) → Repository → Database

Key rules:

- Handlers deal only with HTTP concerns (request/response, status codes)
- Usecases contain application logic and validation
- Repositories handle persistence and translate database-specific errors
- Infrastructure contains framework and driver code
- Dependencies always point inward (no cycles)

---

## Error Handling Strategy

Application-level errors are defined in a small shared package:

```
internal/apperr
```

Examples:
- `ErrNotFound`
- `ErrInvalidInput`
- `ErrConflict`

Why this approach:

- Prevents leaking database or framework details (e.g. sql.ErrNoRows)
- Avoids cyclic dependencies between layers
- Keeps HTTP, usecase, and repository layers decoupled

Flow example:

```
sql.ErrNoRows → apperr.ErrNotFound → HTTP 404
```

---

## Testing Strategy

Service (Usecase):
- Unit tests
- Repository is mocked using testify/mock
- Fast, deterministic, no database required

Repository: (to be added)
- Integration tests
- Real PostgreSQL / SQLite database
- Validates SQL, schema, and mappings

This aligns with Go best practices:

Mock business dependencies, not infrastructure.

---

## Prerequisites

The following tools are required to run the project locally:

- Go (1.22 or newer)
- Docker and Docker Compose
- golang-migrate (for database migrations)

## Getting Started

1. Start PostgreSQL
   ```bash
   make db-up
   ```

2. Run migrations
   ```bash
   make migrate-up
   ```

3. Run the service
   ```bash
   make run
   ```

The API will be available at:  
http://localhost:8080

---

## Useful Commands

```bash
make run        # run the service
make test       # run all tests
make lint       # run golangci-lint
make fmt        # format code with gofmt
make migrate-up # apply database migrations
```

---

## References & Inspiration

- Go Project Layout  
  https://github.com/golang-standards/project-layout

- Clean Architecture (Uncle Bob)  
  https://8thlight.com/blog/uncle-bob/2012/08/13/the-clean-architecture.html

- Effective Go  
  https://go.dev/doc/effective_go

- Golangci-lint  
  https://golangci-lint.run

- Testify  
  https://github.com/stretchr/testify

