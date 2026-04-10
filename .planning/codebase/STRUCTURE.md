# Codebase Structure

**Analysis Date:** 2026-04-08

## Directory Layout

```
common-go/                          # Module root: github.com/endor42/common-go
├── bootstrap/                      # App/Kernel wiring — config, logger, HTTP servers
│   ├── app.go                      # App struct (Env + Logger)
│   ├── bootstrap.go                # NewApp() constructor
│   ├── env.go                      # Env struct + viper config loading
│   └── kernel.go                   # Kernel struct — wires ApiServer + MetricsServer + Prometheus
├── cache/                          # Cache abstractions
│   ├── cache.go                    # Constants (DEFAULT_CACHE_TTL)
│   └── adapters/redis/             # Redis adapter
│       ├── adapter.go              # RedisAdapter struct + NewRedisAdapter + Default()
│       ├── adapter_test.go
│       ├── docker-compose.yml      # Redis for local dev/test
│       └── README.md
├── crypto/                         # Cryptographic utilities
│   ├── uuid.go                     # GenerateUUIDv7() / MustGenerateUUIDv7()
│   ├── uuid_test.go
│   └── README.md
├── data/                           # Portable data primitives (filter/sort/display/criterion)
│   ├── criterion.go                # Criterion interface + StringCriterion + 22 operators
│   ├── criterion_test.go
│   ├── display.go                  # Display struct (field + alias)
│   ├── display_test.go
│   ├── doc.go                      # Package doc
│   ├── filter.go                   # Filter struct (AND/OR tree of Criterion + sub-Filters)
│   ├── filter_test.go
│   ├── sort.go                     # Sort struct (field + ASC/DESC)
│   ├── sort_test.go
│   ├── request/                    # HTTP parsing helpers (Gin / net/http)
│   │   ├── displays.go             # DisplaysFromRequest / DisplaysFromGinContext
│   │   ├── displays_test.go
│   │   ├── filters.go              # FiltersFromRequest / DirectiveToDataCriterion
│   │   ├── filters_test.go
│   │   ├── limit.go                # LimitFromRequest
│   │   ├── limit_test.go
│   │   ├── offset.go               # OffsetFromRequest
│   │   ├── offset_test.go
│   │   ├── sorts.go                # SortsFromRequest / SortsFromGinContext
│   │   └── sorts_test.go
│   └── validation/                 # Optional field validation for request parsing
│       ├── validator.go            # FieldValidator interface
│       └── validator_test.go
├── db/                             # Database adapters and SQL query builder
│   ├── mysql/adapter/              # MySQL connection pool adapter
│   │   ├── adapter.go              # MySQLAdapter + NewMySQLAdapter + Default()
│   │   └── adapter_test.go
│   └── sql/                        # SQL query builder (MySQL/Postgres/BigQuery)
│       ├── clause.go               # Clause interface + SqlClause
│       ├── criterion.go            # Criterion-to-SQL translation
│       ├── criterion_test.go
│       ├── filter.go               # Filter-to-SQL (WHERE / HAVING)
│       ├── filter_test.go
│       ├── join.go                 # Join struct + JoinTypeInner/Left/Right/Full
│       ├── join_test.go
│       ├── query.go                # QueryBuilder — full SELECT SQL assembly
│       ├── query_test.go
│       ├── utils.go                # Escape / Quote / GetSafeFieldName helpers
│       ├── utils_test.go
│       ├── integration_test.go     # Integration tests (require live DB)
│       └── examples/
│           └── logging_example.go  # Usage example with zap logger
├── handlers/                       # Built-in HTTP handlers
│   └── status/
│       └── status.go               # GET /v1/status → {"code":200,"status":"OK"}
├── http/                           # HTTP server, routing, and security
│   ├── router/
│   │   ├── route.go                # Route struct (Methods + Path + HandlerFunc)
│   │   └── router.go               # Router struct — slice of Routes
│   ├── security/                   # Security pipeline
│   │   ├── security.go             # Security orchestrator (ACL + Firewalls + Checker)
│   │   ├── security_test.go
│   │   ├── acl/
│   │   │   ├── access-control.go   # AccessControlList + ApplyACL middleware
│   │   │   ├── access-control_test.go
│   │   │   └── rule.go             # Rule struct (Path + Methods + IsAuthenticated)
│   │   ├── authenticator/
│   │   │   ├── authenticator.go    # Authenticator interface
│   │   │   ├── authentication_manager.go  # AuthenticationManager + AuthenticationToken
│   │   │   ├── authentication_manager_test.go
│   │   │   └── bearer/
│   │   │       ├── bearer_token.go         # BearerTokenAuthenticator
│   │   │       └── bearer_namespace_test.go
│   │   ├── checker/
│   │   │   ├── checker.go          # Checker (affirmative voter strategy) + DenyAccessUnlessGranted
│   │   │   └── checker_test.go
│   │   ├── firewall/
│   │   │   ├── firewall.go         # Firewall struct + ApplyFirewall middleware
│   │   │   └── firewall_test.go
│   │   ├── user/
│   │   │   ├── user.go             # UserInterface / UserProviderInterface / TokenInterface / UserCheckerInterface
│   │   │   ├── in_memory_user.go   # InMemoryUser (reference implementation)
│   │   │   ├── in_memory_user_test.go
│   │   │   ├── in_memory_user_provider.go  # InMemoryUserProvider (thread-safe map)
│   │   │   ├── in_memory_user_provider_test.go
│   │   │   ├── user_checker.go     # DefaultUserChecker (pre/post auth checks)
│   │   │   └── user_checker_test.go
│   │   └── voter/
│   │       ├── voter.go            # VoterInterface
│   │       ├── role_voter.go       # RoleVoter (ROLE_<SUBJECT>_<PERMISSION> convention)
│   │       └── role_voter_test.go
│   └── server/
│       ├── config.go               # Config struct (HttpServerPort + MetricsPort via viper)
│       ├── server.go               # Server struct (gin.Engine + Logger + Config + Prometheus)
│       ├── api/
│       │   └── server.go           # ApiServer — registers security middleware + routes
│       └── metrics/
│           └── server.go           # MetricsServer — exposes /metrics endpoint
├── metrics/                        # Prometheus middleware + response writer interceptor
│   ├── metrics.go                  # PrometheusMiddleware + PrometheusHandler + GinHandler
│   ├── interceptor.go              # HTTP response writer interceptor (captures status code)
│   └── PROMETHEUS_QUERIES.md       # Reference Prometheus query examples
├── go.mod                          # Module definition: github.com/endor42/common-go
├── go.sum
├── coverage.out                    # Test coverage output (generated, not committed)
├── LICENSE
└── README.md
```

## Naming Conventions

**Files:**
- `snake_case.go` for all Go source files (e.g., `access-control.go` is the one exception using a hyphen)
- Test files: `<filename>_test.go` co-located with the source file
- Example files: `<name>_example.go` or placed in `examples/` subdirectory

**Packages:**
- Package name matches directory name (e.g., dir `redis/` → `package redis`, dir `bearer/` → `package bearer`)
- Exception: `db/mysql/adapter/` uses `package adapter`

**Types/Functions:**
- Exported types: `PascalCase` (e.g., `RedisAdapter`, `AuthenticationManager`)
- Interfaces: `XxxInterface` suffix (e.g., `UserInterface`, `UserProviderInterface`, `VoterInterface`)
- Constructors: `New<TypeName>(...)` pattern; `Default()` for env-var-driven defaults

## Where to Add New Code

**New external service adapter:**
- Implementation: create `<service>/adapters/<provider>/adapter.go` following `cache/adapters/redis/adapter.go`
- Interface/constants: add to `<service>/<service>.go` (see `cache/cache.go` pattern)

**New HTTP handler:**
- Implementation: `handlers/<domain>/<handler>.go`
- Register in: `http/server/api/server.go` → `NewApiServer()` → `r.AddRoute(...)`

**New authenticator:**
- Implementation: `http/security/authenticator/<name>/<name>.go` implementing `authenticator.Authenticator`
- Register via: `AuthenticationManager.AddAuthenticator()`

**New authorization voter:**
- Implementation: `http/security/voter/<name>_voter.go` implementing `voter.VoterInterface`
- Register via: `Checker.AddVoter()`

**New SQL utility / query helper:**
- Location: `db/sql/`

**New data primitive or HTTP request parser:**
- Primitive: `data/<type>.go`
- Parser: `data/request/<type>.go`

## Special Directories

**`.history/`:**
- Purpose: VS Code Local History extension snapshots of previous file states
- Generated: Yes (by IDE extension)
- Committed: Yes (present in git; typically should be in `.gitignore`)

**`.planning/`:**
- Purpose: GSD planning documents
- Generated: By GSD tooling
- Committed: Yes

**`db/sql/examples/`:**
- Purpose: Runnable code examples for documentation
- Generated: No
- Committed: Yes

---

*Structure analysis: 2026-04-08*
