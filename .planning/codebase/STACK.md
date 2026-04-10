# Technology Stack

**Analysis Date:** 2026-04-08

## Languages

**Primary:**
- Go 1.23.0 — all source code; toolchain pinned to go1.23.2

## Runtime

**Environment:**
- Go runtime (no separate VM/interpreter)

**Package Manager:**
- Go modules (`go.mod` / `go.sum`)
- Lockfile: `go.sum` present

## Frameworks

**HTTP:**
- `github.com/gin-gonic/gin v1.10.0` — primary HTTP server engine; all API and metrics servers use Gin (`gin.Engine`)
- `github.com/gorilla/mux v1.8.1` — used only inside `metrics/metrics.go` for route-name extraction in Prometheus labelling

**Configuration:**
- `github.com/spf13/viper v1.20.1` — reads `.env.dist` files; `AutomaticEnv()` for OS env override; used in `bootstrap/env.go` and `http/server/config.go`

**Logging:**
- `go.uber.org/zap v1.27.0` — structured logger; production mode by default, switches to development mode when `APP_MODE=dev`; `zap.Logger` propagated through all components via dependency injection

**Testing:**
- `github.com/stretchr/testify v1.10.0` — assertions in all `*_test.go` files

## Key Dependencies

**Critical:**
- `github.com/gin-gonic/gin v1.10.0` — entire HTTP layer depends on this
- `github.com/spf13/viper v1.20.1` — bootstrap and server config depend on this
- `go.uber.org/zap v1.27.0` — all components accept/use `*zap.Logger`

**Database:**
- `github.com/jmoiron/sqlx v1.4.0` — wraps `database/sql`; used in `db/mysql/adapter/adapter.go`
- `github.com/go-sql-driver/mysql v1.9.3` — MySQL driver; blank-imported in `db/mysql/adapter/adapter.go`
- `github.com/lib/pq v1.10.9` — PostgreSQL driver (indirect; present in go.mod but no direct usage found in source)

**Cache:**
- `github.com/redis/go-redis/v9 v9.11.0` — Redis client in `cache/adapters/redis/adapter.go`

**Observability:**
- `github.com/prometheus/client_golang v1.22.0` — metrics registration and HTTP handler in `metrics/metrics.go`

**Cryptography:**
- Standard library `crypto/rand` — UUID v7 generation in `crypto/uuid.go`

## Configuration

**Environment:**
- Config file: `.env.dist` (must be present; read via viper)
- OS env vars override file values (`viper.AutomaticEnv()`)
- Key vars: `APP_MODE`, `APP_VERSION`, `APP_NAME`, `APP_API_HTTP_PORT`, `APP_METRICS_HTTP_PORT`

**Build:**
- No Makefile, Dockerfile, or CI build config detected in source root
- GitHub Actions workflows directory present at `.github/workflows/` (contents not inspected)

## Platform Requirements

**Development:**
- Go 1.23+ required
- Redis instance for cache adapter tests (docker-compose.yml at `cache/adapters/redis/docker-compose.yml`)
- MySQL instance for DB integration tests

**Production:**
- Stateless Go binary; requires Redis and/or MySQL depending on which adapters are used

---

*Stack analysis: 2026-04-08*
