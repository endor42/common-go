# Redis Adapter

A reusable Redis cache adapter with connection pooling for Go applications.

## Features

- **Connection Pooling**: Configurable connection pool with sensible defaults
- **Environment-based Configuration**: Easy configuration via environment variables
- **Health Checks**: Built-in ping functionality with context support
- **Statistics**: Connection pool statistics for monitoring
- **Redis Info**: Access to Redis server information
- **Utility Methods**: FlushDB, FlushAll for testing and maintenance
- **go-redis Integration**: Uses `redis/go-redis/v9` for Redis operations
- **Thread-Safe**: Safe for concurrent use

## Installation

```bash
go get github.com/endor42/common-go/cache/adapters/redis
```

## Usage

### Basic Usage with Environment Variables

```go
import "github.com/endor42/common-go/cache/adapters/redis"

// Create adapter using environment variables
cache, err := redis.Default()
if err != nil {
    log.Fatal(err)
}
defer cache.Close()

// Use the Redis client
client := cache.GetClient()
```

### Custom Configuration

```go
import (
    "time"
    "github.com/endor42/common-go/cache/adapters/redis"
)

config := redis.Config{
    Host:         "localhost",
    Port:         "6379",
    Password:     "mypassword",
    DB:           0,
    Prefix:       "myapp:",
    TTL:          3600 * time.Second,
    PoolSize:     20,
    MinIdleConns: 10,
    MaxRetries:   3,
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
}

cache, err := redis.NewRedisAdapter(config)
if err != nil {
    log.Fatal(err)
}
defer cache.Close()
```

### Health Check

```go
ctx := context.Background()
if err := cache.Ping(ctx); err != nil {
    log.Printf("Redis is not healthy: %v", err)
}
```

### Connection Statistics

```go
stats := cache.Stats()
fmt.Printf("Total connections: %v\n", stats["total_conns"])
fmt.Printf("Idle connections: %v\n", stats["idle_conns"])
fmt.Printf("Hits: %v\n", stats["hits"])
fmt.Printf("Misses: %v\n", stats["misses"])
```

### Redis Server Information

```go
ctx := context.Background()
info, err := cache.Info(ctx)
if err != nil {
    log.Printf("Failed to get Redis info: %v", err)
}

fmt.Printf("Redis version: %s\n", info["redis_version"])
fmt.Printf("Used memory: %s\n", info["used_memory_human"])
```

### Flush Database (Testing)

```go
ctx := context.Background()

// Flush current database
if err := cache.FlushDB(ctx); err != nil {
    log.Printf("Failed to flush DB: %v", err)
}

// Flush all databases
if err := cache.FlushAll(ctx); err != nil {
    log.Printf("Failed to flush all: %v", err)
}
```

## Environment Variables

When using `redis.Default()`, the following environment variables are used:

| Variable | Default | Description |
|----------|---------|-------------|
| `CACHE_HOST` | `localhost` | Redis host |
| `CACHE_PORT` | `6379` | Redis port |
| `CACHE_PASSWORD` | *(empty)* | Redis password |
| `CACHE_DB` | `0` | Redis database number |
| `CACHE_PREFIX` | *(empty)* | Key prefix for all operations |
| `CACHE_TTL` | `3600s` | Default TTL for cache entries |
| `CACHE_POOL_SIZE` | `10` | Maximum pool size |
| `CACHE_MIN_IDLE_CONNS` | `5` | Minimum idle connections |
| `CACHE_MAX_RETRIES` | `3` | Maximum retries for failed operations |
| `CACHE_DIAL_TIMEOUT` | `5s` | Dial timeout |
| `CACHE_READ_TIMEOUT` | `3s` | Read timeout |
| `CACHE_WRITE_TIMEOUT` | `3s` | Write timeout |
| `CACHE_POOL_TIMEOUT` | `4s` | Pool timeout |
| `CACHE_IDLE_TIMEOUT` | `5m` | Idle connection timeout |
| `CACHE_MAX_CONN_AGE` | `0` | Maximum connection age (0 = no limit) |

### Example .env file

```bash
CACHE_HOST=localhost
CACHE_PORT=6379
CACHE_PASSWORD=
CACHE_DB=0
CACHE_PREFIX=myapp:
CACHE_TTL=3600s
CACHE_POOL_SIZE=20
CACHE_MIN_IDLE_CONNS=10


## Connection Pool Configuration

### Default Values

- **PoolSize**: 10 - Maximum number of socket connections
- **MinIdleConns**: 5 - Minimum number of idle connections
- **MaxRetries**: 3 - Maximum number of retries for failed operations
- **DialTimeout**: 5 seconds - Timeout for establishing new connections
- **ReadTimeout**: 3 seconds - Timeout for socket reads
- **WriteTimeout**: 3 seconds - Timeout for socket writes
- **PoolTimeout**: 4 seconds - Time client waits for connection if all busy
- **IdleTimeout**: 5 minutes - Maximum idle time before connection is closed
- **MaxConnAge**: 0 - Maximum connection age (0 = no limit)

### Tuning Guidelines

1. **PoolSize**: Set based on your application's concurrency needs
   - Too high: May overwhelm Redis server
   - Too low: May cause connection wait times
   - Recommended: 10-50 for most applications

2. **MinIdleConns**: Should be less than PoolSize
   - Higher values reduce connection creation overhead
   - Lower values reduce resource usage
   - Recommended: 20-50% of PoolSize

3. **MaxRetries**: Number of retries for failed operations
   - Recommended: 3-5 retries
   - Set to 0 to disable retries

4. **Timeouts**: Adjust based on network latency and operation complexity
   - **DialTimeout**: Time to establish connection (5-10s recommended)
   - **ReadTimeout**: Time to read response (3-10s recommended)
   - **WriteTimeout**: Time to write command (3-10s recommended)
   - **PoolTimeout**: Time to wait for connection (4-10s recommended)

5. **IdleTimeout**: Helps clean up idle connections
   - Recommended: 5-10 minutes
   - Should be less than Redis server's `timeout` setting

6. **MaxConnAge**: Maximum lifetime of a connection
   - Set to 0 for no limit (default)
   - Useful for load balancing or connection rotation
   - Recommended: 0 or 30-60 minutes

## Testing

### Running Tests

Tests require a running Redis instance. Use Docker Compose for easy setup:

```bash
# Start Redis test container
docker-compose up -d

# Run tests
REDIS_TEST_ENABLED=true go test -v ./cache/adapters/redis/

# Stop Redis test container
docker-compose down
```

### Test Coverage

The test suite includes:
- Configuration tests (defaults, environment variables)
- Connection tests (ping, close, reconnection)
- Pool statistics tests
- Redis info tests
- Flush operations tests
- Getter methods tests
- Connection pool behavior tests

## Example: Using with Cache Pattern

```go
type UserCache struct {
    redis *redis.RedisAdapter
}

func NewUserCache(adapter *redis.RedisAdapter) *UserCache {
    return &UserCache{
        redis: adapter,
    }
}

func (c *UserCache) Get(ctx context.Context, userID string) (*User, error) {
    client := c.redis.GetClient()
    prefix := c.redis.GetPrefix()

    key := prefix + "user:" + userID
    data, err := client.Get(ctx, key).Bytes()
    if err != nil {
        return nil, err
    }

    var user User
    if err := json.Unmarshal(data, &user); err != nil {
        return nil, err
    }

    return &user, nil
}

func (c *UserCache) Set(ctx context.Context, user *User) error {
    client := c.redis.GetClient()
    prefix := c.redis.GetPrefix()
    ttl := c.redis.GetTTL()

    key := prefix + "user:" + user.ID
    data, err := json.Marshal(user)
    if err != nil {
        return err
    }

    return client.Set(ctx, key, data, ttl).Err()
}
```

## Thread Safety

The Redis adapter is thread-safe and can be used concurrently from multiple goroutines. The underlying `redis.Client` manages connection pooling automatically.

## Best Practices

1. **Reuse the adapter**: Create one adapter instance and reuse it across your application
2. **Use context**: Always pass context to operations for timeout and cancellation control
3. **Close on shutdown**: Always defer `Close()` or close in a shutdown handler
4. **Monitor stats**: Periodically check `Stats()` to monitor connection pool health
5. **Use key prefixes**: Set a prefix to avoid key collisions in shared Redis instances
6. **Set appropriate TTLs**: Always set TTLs to prevent memory bloat
7. **Handle errors**: Redis operations can fail - always check and handle errors
8. **Use pipelining**: For bulk operations, use Redis pipelining for better performance

## Monitoring

### Pool Statistics

Monitor connection pool health using `Stats()`:

```go
stats := cache.Stats()

// Connection pool metrics
totalConns := stats["total_conns"].(uint32)  // Total connections created
idleConns := stats["idle_conns"].(uint32)    // Current idle connections
staleConns := stats["stale_conns"].(uint32)  // Stale connections removed

// Performance metrics
hits := stats["hits"].(uint32)               // Cache hits
misses := stats["misses"].(uint32)           // Cache misses
timeouts := stats["timeouts"].(uint32)       // Connection timeouts

// Configuration
poolSize := stats["pool_size"].(int)         // Configured pool size
minIdle := stats["min_idle"].(int)           // Configured min idle
```

### Redis Server Info

Get Redis server information using `Info()`:

```go
ctx := context.Background()
info, err := cache.Info(ctx)
if err != nil {
    log.Fatal(err)
}

// Server info
fmt.Printf("Redis version: %s\n", info["redis_version"])
fmt.Printf("OS: %s\n", info["os"])
fmt.Printf("Uptime: %s seconds\n", info["uptime_in_seconds"])

// Memory info
fmt.Printf("Used memory: %s\n", info["used_memory_human"])
fmt.Printf("Max memory: %s\n", info["maxmemory_human"])

// Stats
fmt.Printf("Total connections: %s\n", info["total_connections_received"])
fmt.Printf("Total commands: %s\n", info["total_commands_processed"])
```

## Troubleshooting

### Connection Timeouts

If you're experiencing connection timeouts:

1. Increase `PoolTimeout` to allow more time to wait for connections
2. Increase `PoolSize` to allow more concurrent connections
3. Check Redis server capacity and network latency
4. Monitor `Stats()` to see if pool is exhausted

### High Memory Usage

If Redis is using too much memory:

1. Ensure all keys have TTLs set
2. Use `Info()` to check memory usage
3. Consider using `FlushDB()` to clear test data
4. Review key naming and data structures

### Slow Operations

If operations are slow:

1. Increase timeout values (`ReadTimeout`, `WriteTimeout`)
2. Check network latency to Redis server
3. Monitor Redis server performance
4. Consider using pipelining for bulk operations

## Migration from Old Redis Adapter

If you're migrating from the old Redis adapter:

### Breaking Changes

1. **Ping() signature changed**:
   ```go
   // Old
   err := adapter.Ping()

   // New
   ctx := context.Background()
   err := adapter.Ping(ctx)
   ```

2. **NewRedisAdapter() signature changed**:
   ```go
   // Old
   adapter := redis.NewRedisAdapter(host, port, db, password, ttl, prefix)

   // New
   config := redis.Config{
       Host:     host,
       Port:     port,
       DB:       db,
       Password: password,
       TTL:      ttl,
       Prefix:   prefix,
   }
   adapter, err := redis.NewRedisAdapter(config)
   ```

3. **Default() now returns error**:
   ```go
   // Old
   adapter := redis.Default()

   // New
   adapter, err := redis.Default()
   if err != nil {
       log.Fatal(err)
   }
   ```

### Non-Breaking Changes

- `GetClient()` - Still works the same
- `Default()` - Still uses same environment variables
- All existing functionality is preserved

## License

This package is part of the common-go library.

