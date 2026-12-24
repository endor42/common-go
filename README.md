# common-go

Common code to be used across endor42 projects.

## Overview

This repository contains shared Go packages and utilities used across multiple endor42 projects. The packages are designed to be modular, reusable, and well-tested.

## Packages

### 🗄️ Database (`db/`)

#### SQL Query Builder (`db/sql/`)

A flexible, type-safe SQL query builder with support for multiple database flavors.

**Features:**
- ✅ Multiple database flavors (MySQL, PostgreSQL, BigQuery)
- ✅ Advanced filtering with 20+ operators
- ✅ JOIN support (INNER, LEFT, RIGHT, FULL OUTER)
- ✅ **GROUP BY and HAVING** with validated aggregate functions (v0.8.0+)
- ✅ Sorting, pagination, and field mapping
- ✅ Named parameters for SQL injection prevention
- ✅ Optional Zap logger integration

**Quick Example:**
```go
import "github.com/endor42/common-go/db/sql"

q := &sql.QueryBuilder{
    Flavor:  "mysql",
    Table:   "customers",
    GroupBy: []string{"city_id"},
    Limit:   100,
}
```

**Documentation:** [db/sql/README.md](./db/sql/README.md)

**Key Features:**
- [Filter System](./db/sql/FILTER_INTEGRATION_DESIGN.md) - Comprehensive filtering
- [GROUP BY and HAVING](./db/sql/GROUP_BY_HAVING.md) - Full aggregation support
- [Integration Tests](./db/sql/INTEGRATION_TESTS.md) - Docker-based testing

#### MySQL Adapter (`db/mysql/`)

MySQL-specific database adapter and utilities.

#### PostgreSQL Adapter (`db/postgres/`)

PostgreSQL connection with pooling, built on `pgx` and `sqlx`, with UTC times and strict settings.

**Documentation:** [db/postgres/adapter/README.md](./db/postgres/adapter/README.md)

### 📊 Data Structures (`data/`)

Common data structures for filtering, sorting, and display configuration.

**Components:**
- **Criterion** - Filter criteria with multiple operators (eq, ne, lt, gt, inc, begins, regex, in, bool)
- **Filter** - Combine multiple criteria with AND/OR logic
- **Sort** - Sorting configuration with ASC/DESC
- **Display** - Field selection with optional aliases

**Documentation:** [data/README.md](./data/README.md)

### 🔐 Crypto (`crypto/`)

Cryptographic utilities including UUID generation.

**Documentation:** [crypto/README.md](./crypto/README.md)

### 🚀 Bootstrap (`bootstrap/`)

Application bootstrapping utilities for initializing services.

**Components:**
- Application initialization
- Environment configuration
- Kernel setup

### 💾 Cache (`cache/`)

Caching abstractions and adapters.

### 🌐 HTTP (`http/`)

HTTP server, router, and security utilities.

**Components:**
- **Router** - HTTP routing
- **Server** - HTTP server setup
- **Security** - Security middleware and utilities

### 📈 Metrics (`metrics/`)

Metrics collection and Prometheus integration.

**Documentation:** [metrics/PROMETHEUS_QUERIES.md](./metrics/PROMETHEUS_QUERIES.md)

### 🎯 Handlers (`handlers/`)

Common HTTP handlers.

**Components:**
- **Status** - Health check and status endpoints

## Installation

```bash
go get github.com/endor42/common-go
```

## Usage

Import the packages you need:

```go
import (
    "github.com/endor42/common-go/data"
    "github.com/endor42/common-go/db/sql"
    "github.com/endor42/common-go/crypto"
)
```

## Testing

### Unit Tests

Run all unit tests:

```bash
go test ./...
```

### Integration Tests

Some packages include integration tests that require Docker:

```bash
# SQL Query Builder integration tests
cd db/sql
docker-compose up -d
go test -v -tags=integration
docker-compose down
```

## Recent Updates

### v0.8.0 (2026-01-21) - GROUP BY and HAVING Support

Major update to the SQL query builder:

- ✅ Added GROUP BY clause support
- ✅ Added HAVING clause with aggregate function filtering
- ✅ Implemented aggregate function validation (COUNT, AVG, SUM, MAX, MIN)
- ✅ Added SQL injection prevention for aggregate expressions
- ✅ Comprehensive documentation and examples
- ✅ 5 new integration tests

**Example:**
```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "COUNT(id)", Alias: "customer_count"},
}

havingCriterion, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

q := &sql.QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    GroupBy:  []string{"city_id"},
    Filters:  []*data.Filter{havingFilter},
}
```

See [GROUP BY and HAVING Documentation](./db/sql/GROUP_BY_HAVING.md) for details.

### v0.7.0 (2026-01-20) - Filter System and Logging

- ✅ Comprehensive filter system with 20+ operators
- ✅ Zap logger integration for debugging
- ✅ Field-to-field comparisons
- ✅ Case-sensitive and case-insensitive operators

## Contributing

When contributing to this repository:

1. **Write tests** for new features
2. **Update documentation** in relevant README files
3. **Follow existing code style** and patterns
4. **Ensure all tests pass** before submitting
5. **Update version history** in relevant packages

## License

See [LICENSE](./LICENSE) file for details.

## Support

For questions or issues, please open an issue in the repository.
