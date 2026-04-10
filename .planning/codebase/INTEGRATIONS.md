# External Integrations

**Analysis Date:** 2026-04-08

## APIs & External Services

**None.** This is a shared library module (`github.com/endor42/common-go`), not a standalone service. It provides integrations as pluggable adapters consumed by downstream services.

## Data Storage

**Databases:**
- **MySQL**
  - Adapter: `db/mysql/adapter/adapter.go` (`MySQLAdapter` wrapping `sqlx.DB`)
  - Driver: `github.com/go-sql-driver/mysql v1.9.3`
  - Connection: env vars `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME`, `DB_PASSWORD`
  - DSN format: `user:pass@tcp(host:port)/db?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci`
  - Pool settings env vars: `DB_MAX_OPEN_CONNS` (default 25), `DB_MAX_IDLE_CONNS` (default 5), `DB_CONN_MAX_LIFETIME` (default 5m), `DB_CONN_MAX_IDLE_TIME` (default 2m)
  - Constructor: `adapter.Default()` (env-based) or `adapter.NewMySQLAdapter(config Config)`

**File Storage:**
- Not present

**Caching:**
- **Redis**
  - Adapter: `cache/adapters/redis/adapter.go` (`RedisAdapter` wrapping `redis.Client`)
  - Client: `github.com/redis/go-redis/v9 v9.11.0`
  - Connection: env vars `CACHE_HOST` (default `localhost`), `CACHE_PORT` (default `6379`), `CACHE_PASSWORD`, `CACHE_DB`, `CACHE_PREFIX`
  - Pool settings env vars: `CACHE_POOL_SIZE` (default 10), `CACHE_MIN_IDLE_CONNS` (default 5), `CACHE_MAX_RETRIES` (default 3), `CACHE_DIAL_TIMEOUT` (default 5s), `CACHE_READ_TIMEOUT` (default 3s), `CACHE_WRITE_TIMEOUT` (default 3s), `CACHE_POOL_TIMEOUT` (default 4s), `CACHE_IDLE_TIMEOUT` (default 5m)
  - TTL: `CACHE_TTL` (default 3600s); supports both `time.Duration` strings and legacy integer-seconds format
  - Constructor: `redis.Default()` (env-based) or `redis.NewRedisAdapter(config Config)`
  - Operations exposed: `Ping`, `Close`, `Stats`, `Info`, `FlushDB`, `FlushAll`, `GetClient`, `GetTTL`, `GetPrefix`
  - Local docker-compose for dev/test: `cache/adapters/redis/docker-compose.yml`

## Authentication & Identity

**Auth Pattern:** Symfony-inspired security pipeline (no external auth provider)
- `http/security/authenticator/bearer/bearer_token.go` — Bearer token authenticator reads `Authorization: Bearer <token>` header
- `http/security/user/in_memory_user_provider.go` — In-memory user store; indexed by username and token
- Token stored in Gin context under key `"auth_token"`; user under key `"user"`
- Namespace/tenant field on tokens for multi-tenancy

## Monitoring & Observability

**Metrics:**
- **Prometheus**
  - Client: `github.com/prometheus/client_golang v1.22.0`
  - Implementation: `metrics/metrics.go` (`PrometheusMiddleware`)
  - Metrics registered:
    - `<namespace>_http_request_duration_seconds` (HistogramVec, labels: method/path/status)
    - `<namespace>_http_requests_total` (CounterVec, labels: status/path)
    - `<namespace>_app_info` (GaugeVec, label: version)
  - Gin middleware: `PrometheusMiddleware.GinHandler`
  - Standard net/http middleware: `PrometheusMiddleware.Handler`
  - Scrape endpoint served by `http/server/metrics/server.go` at `/metrics`

**Error Tracking:**
- None (errors logged via zap)

**Logs:**
- `go.uber.org/zap` structured JSON logging throughout; debug/production mode toggled by `APP_MODE` env var

## CI/CD & Deployment

**Hosting:**
- Not defined in this library (consumed by downstream services)

**CI Pipeline:**
- `.github/workflows/` directory present (workflow file contents not inspected)

## Environment Configuration

**Required env vars (bootstrap):**
- `APP_MODE` — `dev` or `prod` (default: `prod`)
- `APP_VERSION` — application version string
- `APP_NAME` — namespace prefix for Prometheus metrics
- `APP_API_HTTP_PORT` — port for the API server
- `APP_METRICS_HTTP_PORT` — port for the metrics server

**Required env vars (MySQL adapter):**
- `DB_DATABASE` — required (no default)
- `DB_HOST`, `DB_PORT`, `DB_USERNAME`, `DB_PASSWORD` — all have defaults

**Required env vars (Redis adapter):**
- All have defaults; none strictly required

**Secrets location:**
- `.env` excluded from git (listed in `.gitignore`); `.env.dist` committed as config template

## Webhooks & Callbacks

**Incoming:** None
**Outgoing:** None

---

*Integration audit: 2026-04-08*
