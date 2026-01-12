package adapter

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	"github.com/jmoiron/sqlx"
)

// Default connection pool settings
const (
	DefaultMaxOpenConns    = 25              // Maximum number of open connections
	DefaultMaxIdleConns    = 5               // Maximum number of idle connections
	DefaultConnMaxLifetime = 5 * time.Minute // Maximum lifetime of a connection
	DefaultConnMaxIdleTime = 2 * time.Minute // Maximum idle time of a connection
)

// MySQLAdapter provides a MySQL database connection with connection pooling
type MySQLAdapter struct {
	host            string
	port            string
	database        string
	username        string
	password        string
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
	connMaxIdleTime time.Duration
	db              *sqlx.DB
}

// Config holds the configuration for MySQL adapter
type Config struct {
	Host            string
	Port            string
	Database        string
	Username        string
	Password        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// NewMySQLAdapter creates a new MySQL adapter with the given configuration
func NewMySQLAdapter(config Config) (*MySQLAdapter, error) {
	adapter := &MySQLAdapter{
		host:            config.Host,
		port:            config.Port,
		database:        config.Database,
		username:        config.Username,
		password:        config.Password,
		maxOpenConns:    config.MaxOpenConns,
		maxIdleConns:    config.MaxIdleConns,
		connMaxLifetime: config.ConnMaxLifetime,
		connMaxIdleTime: config.ConnMaxIdleTime,
	}

	// Set defaults if not provided
	if adapter.maxOpenConns == 0 {
		adapter.maxOpenConns = DefaultMaxOpenConns
	}
	if adapter.maxIdleConns == 0 {
		adapter.maxIdleConns = DefaultMaxIdleConns
	}
	if adapter.connMaxLifetime == 0 {
		adapter.connMaxLifetime = DefaultConnMaxLifetime
	}
	if adapter.connMaxIdleTime == 0 {
		adapter.connMaxIdleTime = DefaultConnMaxIdleTime
	}

	// Create database connection
	db, err := adapter.connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}

	adapter.db = db
	return adapter, nil
}

// Default creates a MySQL adapter using environment variables
// Environment variables:
//   - DB_HOST (default: localhost)
//   - DB_PORT (default: 3306)
//   - DB_DATABASE (required)
//   - DB_USERNAME (default: root)
//   - DB_PASSWORD (default: empty)
//   - DB_MAX_OPEN_CONNS (default: 25)
//   - DB_MAX_IDLE_CONNS (default: 5)
//   - DB_CONN_MAX_LIFETIME (default: 5m)
//   - DB_CONN_MAX_IDLE_TIME (default: 2m)
func Default() (*MySQLAdapter, error) {
	config := Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		Database: getEnv("DB_DATABASE", ""),
		Username: getEnv("DB_USERNAME", "root"),
		Password: getEnv("DB_PASSWORD", ""),
	}

	// Parse integer values
	if maxOpen := os.Getenv("DB_MAX_OPEN_CONNS"); maxOpen != "" {
		if val, err := strconv.Atoi(maxOpen); err == nil {
			config.MaxOpenConns = val
		}
	}

	if maxIdle := os.Getenv("DB_MAX_IDLE_CONNS"); maxIdle != "" {
		if val, err := strconv.Atoi(maxIdle); err == nil {
			config.MaxIdleConns = val
		}
	}

	// Parse duration values
	if lifetime := os.Getenv("DB_CONN_MAX_LIFETIME"); lifetime != "" {
		if val, err := time.ParseDuration(lifetime); err == nil {
			config.ConnMaxLifetime = val
		}
	}

	if idleTime := os.Getenv("DB_CONN_MAX_IDLE_TIME"); idleTime != "" {
		if val, err := time.ParseDuration(idleTime); err == nil {
			config.ConnMaxIdleTime = val
		}
	}

	return NewMySQLAdapter(config)
}

// connect establishes a connection to the MySQL database
func (a *MySQLAdapter) connect() (*sqlx.DB, error) {
	// Build DSN (Data Source Name)
	// Format: username:password@tcp(host:port)/database?parseTime=true
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci",
		a.username,
		a.password,
		a.host,
		a.port,
		a.database,
	)

	// Open database connection
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(a.maxOpenConns)
	db.SetMaxIdleConns(a.maxIdleConns)
	db.SetConnMaxLifetime(a.connMaxLifetime)
	db.SetConnMaxIdleTime(a.connMaxIdleTime)

	return db, nil
}

// GetDB returns the underlying sqlx.DB instance
func (a *MySQLAdapter) GetDB() *sqlx.DB {
	return a.db
}

// Ping verifies the database connection is alive
func (a *MySQLAdapter) Ping(ctx context.Context) error {
	if a.db == nil {
		return fmt.Errorf("database connection is not initialized")
	}
	return a.db.PingContext(ctx)
}

// Close closes the database connection
func (a *MySQLAdapter) Close() error {
	if a.db == nil {
		return nil
	}
	return a.db.Close()
}

// Stats returns database statistics
func (a *MySQLAdapter) Stats() map[string]interface{} {
	if a.db == nil {
		return nil
	}

	stats := a.db.Stats()
	return map[string]interface{}{
		"max_open_connections": a.maxOpenConns,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
		"wait_count":           stats.WaitCount,
		"wait_duration":        stats.WaitDuration.String(),
		"max_idle_closed":      stats.MaxIdleClosed,
		"max_lifetime_closed":  stats.MaxLifetimeClosed,
	}
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
