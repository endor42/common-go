# Architecture

**Analysis Date:** 2026-04-08

## Pattern Overview

**Overall:** Shared library / framework — `github.com/endor42/common-go` is a Go module consumed by downstream services, not a standalone application. It provides reusable packages organized around distinct concerns.

**Key Characteristics:**
- Interface-driven design; concrete types implement interfaces (`UserInterface`, `Authenticator`, `VoterInterface`, `UserCheckerInterface`, `Query`)
- Adapter pattern for external systems (MySQL, Redis) behind thin structs with environment-variable-driven `Default()` constructors
- Symfony-style security pipeline (ACL → Firewall → AuthenticationManager → Authenticator → UserProvider → Voter)
- Gin middleware chain carries per-request state via `c.Set(key, value)` / `c.Get(key)` context

## Layers

**Bootstrap:**
- Purpose: Application wiring — config, logger, HTTP servers, Prometheus
- Location: `bootstrap/`
- Contains: `App` (config + logger), `Env` (viper-loaded config), `Kernel` (wires API server + metrics server + Prometheus)
- Depends on: `http/server`, `http/server/api`, `http/server/metrics`, `metrics`, `spf13/viper`, `go.uber.org/zap`

**HTTP Server:**
- Purpose: Gin engine lifecycle, middleware registration, route mounting
- Location: `http/server/`, `http/server/api/`, `http/server/metrics/`
- Contains: `Server` (Gin engine + logger + config + Prometheus), `ApiServer` (mounts routes + security middleware), `MetricsServer` (exposes `/metrics`)
- Depends on: `gin`, `metrics`, `http/router`, `http/security`

**Security:**
- Purpose: Request authentication and authorization pipeline
- Location: `http/security/` and sub-packages
- Contains:
  - `security.go` — `Security` orchestrator; manages `AccessControlList`, `[]*Firewall`, `Checker`
  - `acl/` — `AccessControlList` + `Rule`; regex path matching; scores rules to select best match; stores result in Gin context under `acl:selected_rule`
  - `firewall/` — `Firewall`; optional regex path pattern; weight-ordered; reads ACL rule from context; triggers `AuthenticationManager` when rule requires auth
  - `authenticator/` — `Authenticator` interface + `AuthenticationManager` (orchestrates multiple authenticators in order); `bearer/` implements Bearer token authenticator
  - `user/` — `UserInterface`, `UserProviderInterface`, `UserCheckerInterface`, `TokenInterface`; `InMemoryUser` / `InMemoryUserProvider` as reference implementations
  - `voter/` — `VoterInterface`, `RoleVoter` (checks `ROLE_<SUBJECT>_<PERMISSION>` convention); `Checker` (affirmative strategy — any voter grants access)
- Depends on: `gin`, `go.uber.org/zap`

**Data / Query:**
- Purpose: Portable filter/sort/display/criterion primitives; SQL query builder
- Location: `data/`, `data/request/`, `data/validation/`, `db/sql/`
- Contains:
  - `data.Criterion` interface + `StringCriterion` — typed filter conditions (22 operators: eq, ne, lt, gt, inc, in, re, begins, etc.)
  - `data.Filter` — tree of criteria joined by AND/OR logic
  - `data.Sort` — field + ASC/DESC direction
  - `data.Display` — field + alias for SELECT projection
  - `data/request/` — HTTP parsing helpers (extract filters/sorts/displays/limit/offset from `http.Request` or `*gin.Context`)
  - `db/sql.QueryBuilder` — builds parameterized SELECT SQL (supports MySQL/Postgres/BigQuery flavors, JOINs, GROUP BY, HAVING, named parameters compatible with `sqlx.BindNamed`)
- Depends on: `go.uber.org/zap`

**Database Adapter:**
- Purpose: MySQL connection pool management
- Location: `db/mysql/adapter/`
- Contains: `MySQLAdapter` wrapping `sqlx.DB`; `Default()` (env vars) or `NewMySQLAdapter(config)`
- Depends on: `jmoiron/sqlx`, `go-sql-driver/mysql`

**Cache Adapter:**
- Purpose: Redis connection pool management
- Location: `cache/`, `cache/adapters/redis/`
- Contains: constants (`DEFAULT_CACHE_TTL`), `RedisAdapter` wrapping `redis.Client`; `Default()` or `NewRedisAdapter(config)`
- Depends on: `redis/go-redis/v9`

**Metrics:**
- Purpose: Prometheus middleware for Gin and standard net/http; HTTP response writer interceptor
- Location: `metrics/`
- Contains: `PrometheusMiddleware` (HistogramVec + CounterVec + GaugeVec), `interceptor` (captures status code from response writer)
- Depends on: `prometheus/client_golang`, `gin`, `gorilla/mux` (route name extraction only)

**Crypto:**
- Purpose: UUID v7 generation (time-ordered, sortable)
- Location: `crypto/`
- Contains: `GenerateUUIDv7()`, `MustGenerateUUIDv7()`
- Depends on: standard library only (`crypto/rand`, `time`)

**Handlers:**
- Purpose: Built-in HTTP handler implementations
- Location: `handlers/status/`
- Contains: `GetStatus` — `GET /v1/status` returns `{"code":200,"status":"OK"}`

## Data Flow

**Request Authentication Flow:**

1. HTTP request arrives → Gin engine
2. `PrometheusMiddleware.GinHandler` records request start time
3. `AccessControlList.ApplyACL()` iterates rules, scores regex matches, stores best `acl.Rule` in `c.Set("acl:selected_rule", rule)`
4. `Security.ApplyFirewalls()` selects the matching `Firewall` (by weight + regex pattern); if rule requires auth, calls `AuthenticationManager.Authenticate(c)`
5. `AuthenticationManager` iterates `Authenticator` list; first supporting authenticator runs: `Supports → GetCredentials → GetUser → CheckPreAuth → CheckCredentials → CheckPostAuth → OnAuthenticationSuccess`
6. On success: token stored in `c.Set("auth_token", token)`, user in `c.Set("user", user)`; `c.Next()` continues
7. Route handler may call `Checker.DenyAccessUnlessGranted(ctx, subject, permission)` to verify roles via voters

**Query Builder Flow:**

1. HTTP request parsed by `data/request/` helpers → `[]*data.Filter`, `[]*data.Sort`, `[]*data.Display`, limit, offset
2. `db/sql.QueryBuilder` consumes these data objects; builds parameterized SQL string
3. Parameters returned as `map[string]interface{}` for `sqlx.BindNamed()`

## Key Abstractions

**`UserInterface` / `TokenInterface` / `UserProviderInterface`:**
- Location: `http/security/user/user.go`
- Pattern: Interface trio for portable auth; downstream services implement custom providers backed by databases

**`Authenticator` interface:**
- Location: `http/security/authenticator/authenticator.go`
- Pattern: Strategy pattern; `BearerTokenAuthenticator` is the built-in implementation; custom authenticators plugged via `AuthenticationManager.AddAuthenticator()`

**`VoterInterface`:**
- Location: `http/security/voter/voter.go`
- Pattern: Voting strategy; `RoleVoter` uses `ROLE_<SUBJECT>_<PERMISSION>` naming; custom voters added to `Checker`

**`data.Criterion` interface:**
- Location: `data/criterion.go`
- Pattern: Criterion tree → SQL WHERE/HAVING; decouples API filter syntax from SQL dialect

## Entry Points

**`bootstrap.NewApp()`:**
- Location: `bootstrap/bootstrap.go`
- Triggers: Called by consuming service at startup
- Responsibilities: Loads `.env.dist`, creates `zap.Logger`, returns `*App`

**`bootstrap.NewKernel(app)`:**
- Location: `bootstrap/kernel.go`
- Triggers: Called after `NewApp()`
- Responsibilities: Creates API server and metrics server; wires Prometheus middleware; exposes `Start()` and `Shutdown(ctx)`

## Error Handling

**Strategy:** Errors returned as Go error values; no panic except `MustGenerateUUIDv7()` and `zap.Must()`

**Patterns:**
- Constructor errors wrapped with `fmt.Errorf("...: %w", err)`
- HTTP auth failures: `c.AbortWithStatus(401)` or `c.JSON(401, gin.H{...})`
- HTTP permission failures: `c.JSON(403, gin.H{...})`
- Fatal config errors: `log.Fatal(...)` in `bootstrap/env.go` and server startup

## Cross-Cutting Concerns

**Logging:** `*zap.Logger` passed explicitly to every struct that needs it (no global logger)
**Validation:** `data/validation/validator.go` (`FieldValidator` interface) used optionally in `data/request/filters.go`
**Authentication:** Stateless per-request; token stored in Gin context only for request lifetime

---

*Architecture analysis: 2026-04-08*
