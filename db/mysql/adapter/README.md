# MySQL Adapter

A reusable MySQL database adapter with connection pooling for Go applications.

## Features

- **Connection Pooling**: Configurable connection pool with sensible defaults
- **Environment-based Configuration**: Easy configuration via environment variables
- **Health Checks**: Built-in ping functionality
- **Statistics**: Connection pool statistics for monitoring
- **sqlx Integration**: Uses `jmoiron/sqlx` for enhanced database operations
- **Thread-Safe**: Safe for concurrent use

## Installation

```bash
go get github.com/endor42/common-go/db/mysql/adapter
```

## Usage

### Basic Usage with Environment Variables

```go
import "github.com/endor42/common-go/db/mysql/adapter"

// Create adapter using environment variables
db, err := adapter.Default()
if err != nil {
    log.Fatal(err)
}
defer db.Close()

// Use the database
sqlxDB := db.GetDB()
```

### Custom Configuration

```go
import (
    "time"
    "github.com/endor42/common-go/db/mysql/adapter"
)

config := adapter.Config{
    Host:            "localhost",
    Port:            "3306",
    Database:        "myapp",
    Username:        "myuser",
    Password:        "mypassword",
    MaxOpenConns:    25,
    MaxIdleConns:    5,
    ConnMaxLifetime: 5 * time.Minute,
    ConnMaxIdleTime: 2 * time.Minute,
}

db, err := adapter.NewMySQLAdapter(config)
if err != nil {
    log.Fatal(err)
}
defer db.Close()
```

### Health Check

```go
ctx := context.Background()
if err := db.Ping(ctx); err != nil {
    log.Printf("Database is not healthy: %v", err)
}
```

### Connection Statistics

```go
stats := db.Stats()
fmt.Printf("Open connections: %v\n", stats["open_connections"])
fmt.Printf("In use: %v\n", stats["in_use"])
fmt.Printf("Idle: %v\n", stats["idle"])
```

## Environment Variables

When using `adapter.Default()`, the following environment variables are used:

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | MySQL host |
| `DB_PORT` | `3306` | MySQL port |
| `DB_DATABASE` | *(required)* | Database name |
| `DB_USERNAME` | `root` | Database username |
| `DB_PASSWORD` | *(empty)* | Database password |
| `DB_MAX_OPEN_CONNS` | `25` | Maximum open connections |
| `DB_MAX_IDLE_CONNS` | `5` | Maximum idle connections |
| `DB_CONN_MAX_LIFETIME` | `5m` | Maximum connection lifetime |
| `DB_CONN_MAX_IDLE_TIME` | `2m` | Maximum connection idle time |

### Example .env file

```bash
DB_HOST=localhost
DB_PORT=3306
DB_DATABASE=iam
DB_USERNAME=iam-user
DB_PASSWORD=iam-password
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5m
DB_CONN_MAX_IDLE_TIME=2m
```

## Connection Pool Configuration

### Default Values

- **MaxOpenConns**: 25 - Maximum number of open connections to the database
- **MaxIdleConns**: 5 - Maximum number of idle connections in the pool
- **ConnMaxLifetime**: 5 minutes - Maximum time a connection can be reused
- **ConnMaxIdleTime**: 2 minutes - Maximum time a connection can be idle

### Tuning Guidelines

1. **MaxOpenConns**: Set based on your database server capacity and application load
   - Too high: May overwhelm the database
   - Too low: May cause connection wait times

2. **MaxIdleConns**: Should be less than MaxOpenConns
   - Higher values reduce connection creation overhead
   - Lower values reduce resource usage

3. **ConnMaxLifetime**: Helps prevent issues with long-lived connections
   - Recommended: 5-15 minutes
   - Should be less than MySQL's `wait_timeout`

4. **ConnMaxIdleTime**: Helps clean up idle connections
   - Recommended: 1-5 minutes
   - Should be less than ConnMaxLifetime

## DSN Format

The adapter automatically builds the DSN (Data Source Name) with the following format:

```
username:password@tcp(host:port)/database?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci
```

Features:
- `parseTime=true`: Automatically parse `DATE` and `DATETIME` to `time.Time`
- `charset=utf8mb4`: Full Unicode support (including emojis)
- `collation=utf8mb4_unicode_ci`: Case-insensitive Unicode collation

## Testing

Run tests with a MySQL database:

```bash
# Set up test database
export MYSQL_TEST_ENABLED=true
export DB_HOST=localhost
export DB_PORT=3306
export DB_DATABASE=test
export DB_USERNAME=root
export DB_PASSWORD=

# Run tests
go test -v ./db/mysql/adapter/
```

## Example: Using with Repository Pattern

```go
type UserRepository struct {
    db *sqlx.DB
}

func NewUserRepository(adapter *adapter.MySQLAdapter) *UserRepository {
    return &UserRepository{
        db: adapter.GetDB(),
    }
}

func (r *UserRepository) GetByID(ctx context.Context, id int) (*User, error) {
    var user User
    query := "SELECT * FROM users WHERE id = ?"
    err := r.db.GetContext(ctx, &user, query, id)
    return &user, err
}
```

## Thread Safety

The MySQL adapter is thread-safe and can be used concurrently from multiple goroutines. The underlying `sqlx.DB` manages connection pooling automatically.

## Best Practices

1. **Reuse the adapter**: Create one adapter instance and reuse it across your application
2. **Use context**: Always pass context to database operations for timeout control
3. **Close on shutdown**: Always defer `Close()` or close in a shutdown handler
4. **Monitor stats**: Periodically check `Stats()` to monitor connection pool health
5. **Use prepared statements**: Leverage sqlx's named queries for better performance

