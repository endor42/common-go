package redis

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Default connection pool settings
const (
	DefaultHost         = "localhost"
	DefaultPort         = "6379"
	DefaultDB           = 0
	DefaultTTL          = 3600 * time.Second
	DefaultPoolSize     = 10
	DefaultMinIdleConns = 5
	DefaultMaxRetries   = 3
	DefaultDialTimeout  = 5 * time.Second
	DefaultReadTimeout  = 3 * time.Second
	DefaultWriteTimeout = 3 * time.Second
	DefaultPoolTimeout  = 4 * time.Second
	DefaultIdleTimeout  = 5 * time.Minute
	DefaultMaxConnAge   = 0 // No limit
)

// RedisAdapter provides a Redis cache connection with connection pooling
type RedisAdapter struct {
	host         string
	port         string
	password     string
	db           int
	prefix       string
	ttl          time.Duration
	poolSize     int
	minIdleConns int
	maxRetries   int
	dialTimeout  time.Duration
	readTimeout  time.Duration
	writeTimeout time.Duration
	poolTimeout  time.Duration
	idleTimeout  time.Duration
	maxConnAge   time.Duration
	client       *redis.Client
}

// Config holds the configuration for Redis adapter
type Config struct {
	Host         string
	Port         string
	Password     string
	DB           int
	Prefix       string
	TTL          time.Duration
	PoolSize     int
	MinIdleConns int
	MaxRetries   int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	PoolTimeout  time.Duration
	IdleTimeout  time.Duration
	MaxConnAge   time.Duration
}

// NewRedisAdapter creates a new Redis adapter with the given configuration
func NewRedisAdapter(config Config) (*RedisAdapter, error) {
	adapter := &RedisAdapter{
		host:         config.Host,
		port:         config.Port,
		password:     config.Password,
		db:           config.DB,
		prefix:       config.Prefix,
		ttl:          config.TTL,
		poolSize:     config.PoolSize,
		minIdleConns: config.MinIdleConns,
		maxRetries:   config.MaxRetries,
		dialTimeout:  config.DialTimeout,
		readTimeout:  config.ReadTimeout,
		writeTimeout: config.WriteTimeout,
		poolTimeout:  config.PoolTimeout,
		idleTimeout:  config.IdleTimeout,
		maxConnAge:   config.MaxConnAge,
	}

	// Set defaults if not provided
	if adapter.host == "" {
		adapter.host = DefaultHost
	}
	if adapter.port == "" {
		adapter.port = DefaultPort
	}
	if adapter.ttl == 0 {
		adapter.ttl = DefaultTTL
	}
	if adapter.poolSize == 0 {
		adapter.poolSize = DefaultPoolSize
	}
	if adapter.minIdleConns == 0 {
		adapter.minIdleConns = DefaultMinIdleConns
	}
	if adapter.maxRetries == 0 {
		adapter.maxRetries = DefaultMaxRetries
	}
	if adapter.dialTimeout == 0 {
		adapter.dialTimeout = DefaultDialTimeout
	}
	if adapter.readTimeout == 0 {
		adapter.readTimeout = DefaultReadTimeout
	}
	if adapter.writeTimeout == 0 {
		adapter.writeTimeout = DefaultWriteTimeout
	}
	if adapter.poolTimeout == 0 {
		adapter.poolTimeout = DefaultPoolTimeout
	}
	if adapter.idleTimeout == 0 {
		adapter.idleTimeout = DefaultIdleTimeout
	}

	// Create Redis connection
	client, err := adapter.connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	adapter.client = client
	return adapter, nil
}

// Default creates a Redis adapter using environment variables
// Environment variables:
//   - CACHE_HOST (default: localhost)
//   - CACHE_PORT (default: 6379)
//   - CACHE_PASSWORD (default: empty)
//   - CACHE_DB (default: 0)
//   - CACHE_PREFIX (default: empty)
//   - CACHE_TTL (default: 3600s)
//   - CACHE_POOL_SIZE (default: 10)
//   - CACHE_MIN_IDLE_CONNS (default: 5)
//   - CACHE_MAX_RETRIES (default: 3)
//   - CACHE_DIAL_TIMEOUT (default: 5s)
//   - CACHE_READ_TIMEOUT (default: 3s)
//   - CACHE_WRITE_TIMEOUT (default: 3s)
//   - CACHE_POOL_TIMEOUT (default: 4s)
//   - CACHE_IDLE_TIMEOUT (default: 5m)
//   - CACHE_MAX_CONN_AGE (default: 0)
func Default() (*RedisAdapter, error) {
	config := Config{
		Host:     getEnv("CACHE_HOST", DefaultHost),
		Port:     getEnv("CACHE_PORT", DefaultPort),
		Password: getEnv("CACHE_PASSWORD", ""),
		Prefix:   getEnv("CACHE_PREFIX", ""),
	}

	// Parse integer values
	if db := os.Getenv("CACHE_DB"); db != "" {
		if val, err := strconv.Atoi(db); err == nil {
			config.DB = val
		}
	}

	if poolSize := os.Getenv("CACHE_POOL_SIZE"); poolSize != "" {
		if val, err := strconv.Atoi(poolSize); err == nil {
			config.PoolSize = val
		}
	}

	if minIdle := os.Getenv("CACHE_MIN_IDLE_CONNS"); minIdle != "" {
		if val, err := strconv.Atoi(minIdle); err == nil {
			config.MinIdleConns = val
		}
	}

	if maxRetries := os.Getenv("CACHE_MAX_RETRIES"); maxRetries != "" {
		if val, err := strconv.Atoi(maxRetries); err == nil {
			config.MaxRetries = val
		}
	}

	// Parse duration values
	if ttl := os.Getenv("CACHE_TTL"); ttl != "" {
		if val, err := time.ParseDuration(ttl); err == nil {
			config.TTL = val
		} else if val, err := strconv.Atoi(ttl); err == nil {
			// Support legacy integer seconds format
			config.TTL = time.Duration(val) * time.Second
		}
	}

	if dialTimeout := os.Getenv("CACHE_DIAL_TIMEOUT"); dialTimeout != "" {
		if val, err := time.ParseDuration(dialTimeout); err == nil {
			config.DialTimeout = val
		}
	}

	if readTimeout := os.Getenv("CACHE_READ_TIMEOUT"); readTimeout != "" {
		if val, err := time.ParseDuration(readTimeout); err == nil {
			config.ReadTimeout = val
		}
	}

	if writeTimeout := os.Getenv("CACHE_WRITE_TIMEOUT"); writeTimeout != "" {
		if val, err := time.ParseDuration(writeTimeout); err == nil {
			config.WriteTimeout = val
		}
	}

	if poolTimeout := os.Getenv("CACHE_POOL_TIMEOUT"); poolTimeout != "" {
		if val, err := time.ParseDuration(poolTimeout); err == nil {
			config.PoolTimeout = val
		}
	}

	if idleTimeout := os.Getenv("CACHE_IDLE_TIMEOUT"); idleTimeout != "" {
		if val, err := time.ParseDuration(idleTimeout); err == nil {
			config.IdleTimeout = val
		}
	}

	if maxConnAge := os.Getenv("CACHE_MAX_CONN_AGE"); maxConnAge != "" {
		if val, err := time.ParseDuration(maxConnAge); err == nil {
			config.MaxConnAge = val
		}
	}

	return NewRedisAdapter(config)
}

// connect establishes a connection to the Redis server
func (a *RedisAdapter) connect() (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:            fmt.Sprintf("%s:%s", a.host, a.port),
		Password:        a.password,
		DB:              a.db,
		PoolSize:        a.poolSize,
		MinIdleConns:    a.minIdleConns,
		MaxRetries:      a.maxRetries,
		DialTimeout:     a.dialTimeout,
		ReadTimeout:     a.readTimeout,
		WriteTimeout:    a.writeTimeout,
		PoolTimeout:     a.poolTimeout,
		ConnMaxIdleTime: a.idleTimeout,
	})

	// Verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping Redis server: %w", err)
	}

	return client, nil
}

// GetClient returns the underlying redis.Client instance
func (a *RedisAdapter) GetClient() *redis.Client {
	return a.client
}

// GetTTL returns the default TTL for cache entries
func (a *RedisAdapter) GetTTL() time.Duration {
	return a.ttl
}

// GetPrefix returns the key prefix
func (a *RedisAdapter) GetPrefix() string {
	return a.prefix
}

// Ping verifies the Redis connection is alive
func (a *RedisAdapter) Ping(ctx context.Context) error {
	if a.client == nil {
		return fmt.Errorf("Redis connection is not initialized")
	}
	return a.client.Ping(ctx).Err()
}

// Close closes the Redis connection
func (a *RedisAdapter) Close() error {
	if a.client == nil {
		return nil
	}
	return a.client.Close()
}

// Stats returns Redis connection pool statistics
func (a *RedisAdapter) Stats() map[string]interface{} {
	if a.client == nil {
		return nil
	}

	stats := a.client.PoolStats()
	return map[string]interface{}{
		"hits":        stats.Hits,
		"misses":      stats.Misses,
		"timeouts":    stats.Timeouts,
		"total_conns": stats.TotalConns,
		"idle_conns":  stats.IdleConns,
		"stale_conns": stats.StaleConns,
		"pool_size":   a.poolSize,
		"min_idle":    a.minIdleConns,
	}
}

// Info returns Redis server information
func (a *RedisAdapter) Info(ctx context.Context) (map[string]string, error) {
	if a.client == nil {
		return nil, fmt.Errorf("Redis connection is not initialized")
	}

	result, err := a.client.Info(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get Redis info: %w", err)
	}

	// Parse INFO response into map
	info := make(map[string]string)
	lines := splitLines(result)
	for _, line := range lines {
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		parts := splitKeyValue(line)
		if len(parts) == 2 {
			info[parts[0]] = parts[1]
		}
	}

	return info, nil
}

// FlushDB flushes the current database
func (a *RedisAdapter) FlushDB(ctx context.Context) error {
	if a.client == nil {
		return fmt.Errorf("Redis connection is not initialized")
	}
	return a.client.FlushDB(ctx).Err()
}

// FlushAll flushes all databases
func (a *RedisAdapter) FlushAll(ctx context.Context) error {
	if a.client == nil {
		return fmt.Errorf("Redis connection is not initialized")
	}
	return a.client.FlushAll(ctx).Err()
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// splitLines splits a string by newlines
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' || s[i] == '\r' {
			if start < i {
				lines = append(lines, s[start:i])
			}
			start = i + 1
			if i+1 < len(s) && s[i] == '\r' && s[i+1] == '\n' {
				i++
				start = i + 1
			}
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// splitKeyValue splits a key:value string
func splitKeyValue(s string) []string {
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s}
}
