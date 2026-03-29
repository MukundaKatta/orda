# CLAUDE.md — Orda Codebase Guide

Orda is a point-of-sale / account-management system with a Go backend and Angular frontend. It handles product assortments, account balances, transactions, and role-based access control.

---

## Repository Layout

```
orda/
├── cmd/
│   ├── server/          # Main entry point (go run cmd/server/main.go)
│   ├── server2/         # Experimental alternative server
│   └── repo_test/       # Sandbox CLI for manual repository testing
├── internal/
│   ├── accesscontrol/   # Casbin RBAC enforcer & policy sync
│   ├── build/           # Embedded version/build metadata
│   ├── config/          # Viper-based config loading (config.yaml / ENV)
│   ├── database/        # GORM connection, auto-migration, SQLite fallback
│   ├── domain/          # GORM entity structs (single source of truth)
│   ├── handlers/        # Fiber HTTP handlers (thin, delegate to services)
│   ├── middleware/       # Session store setup, admin seeding
│   ├── ports/           # Interfaces + request/response DTOs for every domain
│   ├── repository/      # Data-access implementations (one subdir per domain)
│   ├── router/          # Route registration & middleware wiring
│   ├── service/         # Business logic (one file per domain)
│   └── util/            # Shared helpers
├── web/client/          # Angular 21 frontend (ng serve / ng build)
├── mysql/init/          # Database init SQL (creates orda/casbin/fiber schemas)
├── deploy/              # Production docker-compose + Traefik proxy
├── ci/                  # Docker build helpers
├── docker-compose.yaml  # Local dev: MySQL 9.1 + Adminer
├── Makefile             # All build/dev targets (see below)
├── config.yaml          # Default runtime config
└── rbac_model.conf      # Casbin RBAC model definition
```

---

## Technology Stack

### Backend
| Concern | Library |
|---|---|
| Language | Go 1.26 |
| HTTP framework | Fiber v2 |
| ORM | GORM v1.31 |
| Database (prod) | MySQL 9.1 / 8.3 |
| Database (test) | SQLite in-memory |
| Access control | Casbin v3 + gorm-adapter |
| Config | Viper (YAML + ENV) |
| Password hashing | golang.org/x/crypto |
| Primary keys | UUID v7 (no dashes, 32-char string) |

### Frontend
| Concern | Library |
|---|---|
| Framework | Angular 21 |
| UI | Angular Material 21 |
| Charts | Chart.js 4 + ng2-charts |
| Styles | TailwindCSS 4 |
| Linting | ESLint 9 + angular-eslint |
| Formatting | Prettier 3 |
| Testing | Vitest 4 |

---

## Development Workflow

### Prerequisites
- Go 1.26+
- Node 21+ / npm 10+
- Docker & Docker Compose

### Start local environment

```bash
# 1. Start MySQL 9.1 + Adminer (http://localhost:8080)
make dev-up

# 2. Start Go backend (http://localhost:3000)
make run

# 3. Start Angular dev server (http://localhost:4200)
make run-ui
```

The backend auto-migrates all GORM models on startup. Default credentials from `config.yaml`:
- DB host: `localhost:3306`, database: `orda`, user: `orda`, password: `orda`

### Other useful Makefile targets

```bash
make dev-down        # Stop and remove dev containers + volumes
make dev-logs        # Tail container logs
make build-local     # Compile linux/amd64 binary → build/orda
make ci-build        # Full pipeline: bump UI version, build UI, build binary
make requirements    # go mod tidy
make install-ui      # npm install for web/client
make run-playground  # Run cmd/repo_test/main.go (sandbox)
```

Frontend npm scripts can be forwarded via the `%-ui` wildcard:
```bash
make lint-ui    # → npm run lint
make format-ui  # → npm run format
make test-ui    # → npm run test
```

---

## Architecture

The backend follows a layered clean architecture:

```
HTTP → Router → Handlers → Services → Repositories → GORM → MySQL
                    ↑           ↑             ↑
               ports/       ports/        ports/
            IXxxHandlers  IXxxService  IXxxRepository
```

Every domain area (user, account, transaction, assortment, view, statistics) defines:
1. **Domain model** in `internal/domain/` — the GORM struct
2. **Interfaces + DTOs** in `internal/ports/` — `IXxxRepository`, `IXxxService`, `IXxxHandlers`, `XxxRequest`, `XxxResponse`
3. **Repository** in `internal/repository/<domain>/` — GORM-backed implementation
4. **Service** in `internal/service/` — business logic, calls repository via interface
5. **Handler** in `internal/handlers/` — parses Fiber context, calls service, returns JSON

All layers are wired together in `cmd/server/main.go` via constructor injection.

### Domain Model Conventions (`internal/domain/`)

All entities embed `Base`:

```go
type Base struct {
    ID        string         `gorm:"size:36;primary_key"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index"`
}
```

- `BeforeCreate` hook generates a UUID v7, strips dashes → 32-char lowercase hex string
- All deletes are **soft deletes** (GORM `DeletedAt`)
- Many-to-many relations use GORM join tables (e.g. `ViewProduct`, `ViewRole`)

### Ports Conventions (`internal/ports/`)

Each domain file follows this pattern:
```go
type XxxRequest  struct { ... }   // parsed from HTTP body
type XxxResponse struct { ... }   // returned as JSON
type IXxxRepository interface { Create/Read/Update/Delete(ctx, ...) }
type IXxxService    interface { business-level methods }
type IXxxHandlers   interface { Fiber handler signatures }
```

Never bypass the port interfaces — services must call repositories only through `IXxxRepository`.

### Access Control

- **Model:** Casbin RBAC (`rbac_model.conf`) — `sub`, `obj`, `act` with admin bypass
- **Policies:** Stored in the `casbin` database, managed via `PolicySync`
- **Enforcement:** `RequireAuth` middleware validates session; `RequireRole("admin")` restricts routes
- **Routes:** Most write operations require `admin` role; reads are generally open to authenticated users

---

## API Reference

**Base URL:** `/api/v1` (all routes require session authentication)

| Group | Path | Notes |
|---|---|---|
| Auth | `POST /auth/login`, `POST /auth/logout`, `GET /auth/session`, `GET /auth/policy` | Session cookies |
| Version | `GET /api/v1/version` | Build metadata |
| Users | `GET/POST /api/v1/user`, `GET/PUT/DELETE /api/v1/user/:id` | Admin only |
| Roles | `GET/POST /api/v1/role`, `GET/PUT/DELETE /api/v1/role/:id` | Admin only |
| Accounts | `GET/POST /api/v1/account`, `GET/PUT/DELETE /api/v1/account/:id` | Write = admin |
| Account deposits | `POST /api/v1/account/:id/deposit`, `POST /api/v1/account/deposit` | Admin |
| Account correction | `POST /api/v1/account/:id/correct` | Admin |
| Account history | `GET /api/v1/account-history` | |
| Account groups | `GET/POST /api/v1/account-group`, `DELETE /api/v1/account-group/:id` | Write = admin |
| Assortment groups | `GET/POST/PUT/DELETE /api/v1/assortment/group/:id` | Write = admin |
| Products | `GET/PUT/DELETE /api/v1/assortment/product/:id`, `PATCH /:id/toggle` | Write = admin |
| Transactions | `GET/POST/DELETE /api/v1/transactions` | Admin only |
| Views | `GET/POST/PUT/DELETE /api/v1/views/:id` + roles/products sub-resources | |
| Order | `GET /api/v1/order/views`, `GET /api/v1/order/views/:id`, `POST /api/v1/order/checkout` | |
| Statistics | `GET /api/v1/stats/transactions/qty`, `.../dates`, `.../products`, `.../paymentoptions` | |

---

## Testing

### Backend tests

Tests live alongside source files in `internal/repository/<domain>/`.

- **SQLite in-memory** database — no Docker needed for unit/integration tests
- `TestHelper` struct provides: DB setup, fixture creation, assertion helpers
- Run all tests:
  ```bash
  go test ./...
  ```
- Run a specific package:
  ```bash
  go test ./internal/repository/user/...
  ```
- Benchmarks are included in repository tests; run with:
  ```bash
  go test -bench=. ./internal/repository/user/...
  ```

Coverage is concentrated in the repository layer. Handler and service layers currently lack dedicated tests.

### Frontend tests

```bash
make test-ui   # or: npm --prefix web/client test
```

Uses Vitest. Test files live alongside components in `web/client/`.

---

## CI/CD

`.github/workflows/makefile.yml`:
- Triggers on **tags** matching `v*` (releases) and **PRs to master**
- Builds Angular frontend (Node 21), then compiles Go binary, then builds Docker image
- **On tag push:** pushes image as `scharphio/orda:v<tag>` to DockerHub
- **On PR:** build-only, no push (smoke test)
- Required secrets: `DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN`

### Docker image

Multi-stage build in `ci/Dockerfile`:
1. Node stage — `ng build`
2. Go stage — `go build` with embedded version ldflags
3. Final `scratch` image with timezone data

---

## Configuration

Config is loaded from `config.yaml`, then overridden by environment variables (Viper).

```yaml
server:
  port: 3000
  tz: Europe/Vienna
database:
  host: localhost
  port: 3306
  name: orda
  user: orda
  password: orda
```

Key ENV overrides (Viper auto-maps with `.` → `_`): `DATABASE_HOST`, `DATABASE_PASSWORD`, etc.

If MySQL is unreachable, the app falls back to SQLite automatically.

---

## Deployment

Production deployment uses `deploy/docker-compose.yaml`:
- MySQL 8.3
- Traefik reverse proxy with Let's Encrypt HTTPS (domain: `orda.schartis.at`)
- Resource limits: 1 CPU, 600 MB memory
- Restart policy: `unless-stopped`

```bash
# Production
docker compose -f deploy/docker-compose.yaml up -d
```

---

## Key Conventions for AI Assistants

1. **Interfaces first.** All new domain features must define `IXxxRepository`, `IXxxService`, `IXxxHandlers` in `internal/ports/` before implementing them.

2. **Handlers are thin.** Handlers parse the request and call service methods. No business logic in handlers.

3. **Context everywhere.** Every repository and service method accepts `context.Context` as its first argument.

4. **Soft deletes by default.** Use `db.Delete(...)` (GORM soft delete) unless hard-delete is explicitly required. Hard deletes require a separate `Unscoped()` call.

5. **UUID v7 IDs.** Primary keys are auto-generated via the `BeforeCreate` hook. Never set `ID` manually unless restoring from an external source.

6. **No business logic in repositories.** Repositories only translate between domain structs and the database. Validation and orchestration belong in services.

7. **RBAC enforcement.** New admin-only endpoints must be guarded with `s.authHandlers.RequireRole("admin")` in `router.go`. Never rely solely on frontend checks.

8. **SQLite for tests.** Always use the in-memory SQLite setup (see `internal/repository/user/test_helpers.go`) for isolated repository tests. Never write tests that require a running MySQL instance.

9. **Version ldflags.** Build metadata (`version`, `time`, `build`) is injected at compile time via `Makefile` ldflags into `internal/build/`. Do not hardcode version strings.

10. **Frontend lives in `web/client/`.** All Angular work happens there. The compiled `dist/` output is embedded into the Go binary via `go:embed` and served by Fiber's filesystem middleware.
