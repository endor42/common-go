// Package adapter provides a PostgreSQL connection with connection pooling.
package adapter

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

// Default connection settings
const (
	DefaultHost            = "localhost"
	DefaultPort            = "5432"
	DefaultUsername        = "postgres"
	DefaultSSLMode         = "prefer"
	DefaultQueryExecMode   = "cache_statement"
	DefaultConnectTimeout  = 5 * time.Second
	DefaultMaxOpenConns    = 10              // PostgreSQL allows 100 connections in total by default
	DefaultMaxIdleConns    = 5               // Maximum number of idle connections
	DefaultConnMaxLifetime = 5 * time.Minute // Maximum lifetime of a connection
	DefaultConnMaxIdleTime = 2 * time.Minute // Maximum idle time of a connection
)

// driverName tells sqlx to use $1-style placeholders
const driverName = "pgx"

var sslModes = map[string]bool{
	"disable":     true,
	"allow":       true,
	"prefer":      true,
	"require":     true,
	"verify-ca":   true,
	"verify-full": true,
}

var queryExecModes = map[string]pgx.QueryExecMode{
	"cache_statement": pgx.QueryExecModeCacheStatement,
	"cache_describe":  pgx.QueryExecModeCacheDescribe,
	"describe_exec":   pgx.QueryExecModeDescribeExec,
	"exec":            pgx.QueryExecModeExec,
	"simple_protocol": pgx.QueryExecModeSimpleProtocol,
}

// Config holds the configuration for PostgreSQL adapter.
// Zero values are replaced by the defaults above; Database is required.
type Config struct {
	Host            string
	Port            string
	Database        string
	Username        string
	Password        string
	SSLMode         string
	QueryExecMode   string
	ConnectTimeout  time.Duration
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// PostgresAdapter provides a PostgreSQL database connection with connection pooling
type PostgresAdapter struct {
	config Config
	db     *sqlx.DB
}

// NewPostgresAdapter validates the configuration, connects and verifies the connection
func NewPostgresAdapter(config Config) (*PostgresAdapter, error) {
	config = config.withDefaults()
	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("invalid PostgreSQL configuration: %w", err)
	}

	db, err := connect(config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	return &PostgresAdapter{config: config, db: db}, nil
}

// Default creates a PostgreSQL adapter using environment variables.
// A value that cannot be parsed is an error; it is never silently ignored.
// Environment variables:
//   - DB_HOST (default: localhost)
//   - DB_PORT (default: 5432)
//   - DB_DATABASE (required)
//   - DB_USERNAME (default: postgres)
//   - DB_PASSWORD (default: empty)
//   - DB_SSLMODE (default: prefer)
//   - DB_QUERY_EXEC_MODE (default: cache_statement)
//   - DB_CONNECT_TIMEOUT (default: 5s)
//   - DB_MAX_OPEN_CONNS (default: 10)
//   - DB_MAX_IDLE_CONNS (default: 5)
//   - DB_CONN_MAX_LIFETIME (default: 5m)
//   - DB_CONN_MAX_IDLE_TIME (default: 2m)
func Default() (*PostgresAdapter, error) {
	config, err := configFromEnv()
	if err != nil {
		return nil, fmt.Errorf("invalid PostgreSQL configuration: %w", err)
	}
	return NewPostgresAdapter(config)
}

func configFromEnv() (Config, error) {
	config := Config{
		Host:          os.Getenv("DB_HOST"),
		Port:          os.Getenv("DB_PORT"),
		Database:      os.Getenv("DB_DATABASE"),
		Username:      os.Getenv("DB_USERNAME"),
		Password:      os.Getenv("DB_PASSWORD"),
		SSLMode:       os.Getenv("DB_SSLMODE"),
		QueryExecMode: os.Getenv("DB_QUERY_EXEC_MODE"),
	}

	err := errors.Join(
		envInt("DB_MAX_OPEN_CONNS", &config.MaxOpenConns),
		envInt("DB_MAX_IDLE_CONNS", &config.MaxIdleConns),
		envDuration("DB_CONNECT_TIMEOUT", &config.ConnectTimeout),
		envDuration("DB_CONN_MAX_LIFETIME", &config.ConnMaxLifetime),
		envDuration("DB_CONN_MAX_IDLE_TIME", &config.ConnMaxIdleTime),
	)
	return config, err
}

func (c Config) withDefaults() Config {
	setDefault(&c.Host, DefaultHost)
	setDefault(&c.Port, DefaultPort)
	setDefault(&c.Username, DefaultUsername)
	setDefault(&c.SSLMode, DefaultSSLMode)
	setDefault(&c.QueryExecMode, DefaultQueryExecMode)
	setDefault(&c.ConnectTimeout, DefaultConnectTimeout)
	setDefault(&c.MaxOpenConns, DefaultMaxOpenConns)
	setDefault(&c.MaxIdleConns, DefaultMaxIdleConns)
	setDefault(&c.ConnMaxLifetime, DefaultConnMaxLifetime)
	setDefault(&c.ConnMaxIdleTime, DefaultConnMaxIdleTime)
	return c
}

func (c Config) validate() error {
	var errs []error
	if c.Database == "" {
		errs = append(errs, errors.New("database name is required"))
	}
	if port, err := strconv.Atoi(c.Port); err != nil || port < 1 || port > 65535 {
		errs = append(errs, fmt.Errorf("port %q must be a number from 1 to 65535", c.Port))
	}
	if !sslModes[c.SSLMode] {
		errs = append(errs, fmt.Errorf("unknown SSL mode %q", c.SSLMode))
	}
	if _, ok := queryExecModes[c.QueryExecMode]; !ok {
		errs = append(errs, fmt.Errorf("unknown query exec mode %q", c.QueryExecMode))
	}
	if c.MaxOpenConns < 0 || c.MaxIdleConns < 0 {
		errs = append(errs, errors.New("connection limits must not be negative"))
	}
	if c.ConnectTimeout < 0 || c.ConnMaxLifetime < 0 || c.ConnMaxIdleTime < 0 {
		errs = append(errs, errors.New("durations must not be negative"))
	}
	return errors.Join(errs...)
}

// connConfig builds the driver configuration. The database, username and password are set on the
// result rather than put in the connection string, so they need no escaping and the password cannot
// appear in a parse error.
func (c Config) connConfig() (*pgx.ConnConfig, error) {
	params := url.Values{
		"host":    {c.Host},
		"port":    {c.Port},
		"sslmode": {c.SSLMode},
	}
	connConfig, err := pgx.ParseConfig("postgres://?" + params.Encode())
	if err != nil {
		return nil, err
	}
	connConfig.Database = c.Database
	connConfig.User = c.Username
	connConfig.Password = c.Password
	connConfig.ConnectTimeout = c.ConnectTimeout
	connConfig.DefaultQueryExecMode = queryExecModes[c.QueryExecMode]
	connConfig.RuntimeParams["timezone"] = "UTC"
	return connConfig, nil
}

func connect(config Config) (*sqlx.DB, error) {
	connConfig, err := config.connConfig()
	if err != nil {
		return nil, err
	}

	db := sqlx.NewDb(stdlib.OpenDB(*connConfig, stdlib.OptionAfterConnect(useUTC)), driverName)
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
	db.SetConnMaxIdleTime(config.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), config.ConnectTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// useUTC makes TIMESTAMPTZ values scan as UTC. Without it pgx returns them in the machine's zone,
// whatever the session time zone is.
func useUTC(_ context.Context, conn *pgx.Conn) error {
	conn.TypeMap().RegisterType(&pgtype.Type{
		Name:  "timestamptz",
		OID:   pgtype.TimestamptzOID,
		Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC},
	})
	return nil
}

// GetDB returns the underlying sqlx.DB instance
func (a *PostgresAdapter) GetDB() *sqlx.DB {
	return a.db
}

// Ping verifies the database connection is alive
func (a *PostgresAdapter) Ping(ctx context.Context) error {
	if a.db == nil {
		return errors.New("database connection is not initialized")
	}
	return a.db.PingContext(ctx)
}

// Close closes the database connection
func (a *PostgresAdapter) Close() error {
	if a.db == nil {
		return nil
	}
	return a.db.Close()
}

// Stats returns database statistics
func (a *PostgresAdapter) Stats() map[string]interface{} {
	if a.db == nil {
		return nil
	}

	stats := a.db.Stats()
	return map[string]interface{}{
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
		"wait_count":           stats.WaitCount,
		"wait_duration":        stats.WaitDuration.String(),
		"max_idle_closed":      stats.MaxIdleClosed,
		"max_lifetime_closed":  stats.MaxLifetimeClosed,
	}
}

func setDefault[T comparable](value *T, defaultValue T) {
	var zero T
	if *value == zero {
		*value = defaultValue
	}
}

func envInt(key string, target *int) error {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("%s: %q is not a whole number", key, value)
	}
	*target = parsed
	return nil
}

func envDuration(key string, target *time.Duration) error {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("%s: %q is not a duration such as 5s or 2m", key, value)
	}
	*target = parsed
	return nil
}
