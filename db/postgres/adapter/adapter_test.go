package adapter

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var envKeys = []string{
	"DB_HOST", "DB_PORT", "DB_DATABASE", "DB_USERNAME", "DB_PASSWORD", "DB_SSLMODE", "DB_QUERY_EXEC_MODE",
	"DB_CONNECT_TIMEOUT", "DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONN_MAX_LIFETIME", "DB_CONN_MAX_IDLE_TIME",
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range envKeys {
		t.Setenv(key, "")
	}
}

func TestConfigDefaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("DB_DATABASE", "app")

	config, err := configFromEnv()
	require.NoError(t, err)
	config = config.withDefaults()

	require.NoError(t, config.validate())
	assert.Equal(t, Config{
		Host:            "localhost",
		Port:            "5432",
		Database:        "app",
		Username:        "postgres",
		SSLMode:         "prefer",
		QueryExecMode:   "cache_statement",
		ConnectTimeout:  5 * time.Second,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 2 * time.Minute,
	}, config)
}

func TestConfigFromEnv(t *testing.T) {
	values := []string{
		"db.internal", "6000", "app", "me", "secret", "verify-full", "exec",
		"7s", "20", "8", "10m", "90s",
	}
	for i, key := range envKeys {
		t.Setenv(key, values[i])
	}

	config, err := configFromEnv()
	require.NoError(t, err)
	assert.Equal(t, Config{
		Host:            "db.internal",
		Port:            "6000",
		Database:        "app",
		Username:        "me",
		Password:        "secret",
		SSLMode:         "verify-full",
		QueryExecMode:   "exec",
		ConnectTimeout:  7 * time.Second,
		MaxOpenConns:    20,
		MaxIdleConns:    8,
		ConnMaxLifetime: 10 * time.Minute,
		ConnMaxIdleTime: 90 * time.Second,
	}, config)
}

func TestDefaultRejectsUnparsableValues(t *testing.T) {
	for _, key := range []string{
		"DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONNECT_TIMEOUT", "DB_CONN_MAX_LIFETIME", "DB_CONN_MAX_IDLE_TIME",
	} {
		t.Run(key, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("DB_DATABASE", "app")
			t.Setenv(key, "lots")

			_, err := Default()
			assert.ErrorContains(t, err, key)
		})
	}
}

func TestNewPostgresAdapterRejectsInvalidConfig(t *testing.T) {
	tests := map[string]struct {
		change func(*Config)
		want   string
	}{
		"no database":        {func(c *Config) { c.Database = "" }, "database name is required"},
		"text port":          {func(c *Config) { c.Port = "abc" }, "port"},
		"port out of range":  {func(c *Config) { c.Port = "70000" }, "port"},
		"SSL mode":           {func(c *Config) { c.SSLMode = "on" }, "SSL mode"},
		"query exec mode":    {func(c *Config) { c.QueryExecMode = "fast" }, "query exec mode"},
		"negative pool":      {func(c *Config) { c.MaxOpenConns = -1 }, "connection limits"},
		"negative timeout":   {func(c *Config) { c.ConnectTimeout = -time.Second }, "durations"},
		"negative idle time": {func(c *Config) { c.ConnMaxIdleTime = -time.Second }, "durations"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			config := Config{Database: "app", Password: "hunter2"}
			tt.change(&config)

			_, err := NewPostgresAdapter(config)
			require.ErrorContains(t, err, tt.want)
			assert.NotContains(t, err.Error(), "hunter2")
		})
	}
}

func TestConnConfigKeepsSpecialCharacters(t *testing.T) {
	config := Config{
		Host:     "::1",
		Database: "my db/?&",
		Username: "me@corp:x",
		Password: `p@ss:/?#%&='\ word`,
	}.withDefaults()

	got, err := config.connConfig()
	require.NoError(t, err)
	assert.Equal(t, config.Host, got.Host)
	assert.Equal(t, uint16(5432), got.Port)
	assert.Equal(t, config.Database, got.Database)
	assert.Equal(t, config.Username, got.User)
	assert.Equal(t, config.Password, got.Password)
}

func TestConnConfigSettings(t *testing.T) {
	config := Config{Database: "app", SSLMode: "disable", QueryExecMode: "simple_protocol"}.withDefaults()

	got, err := config.connConfig()
	require.NoError(t, err)
	assert.Nil(t, got.TLSConfig)
	assert.Equal(t, pgx.QueryExecModeSimpleProtocol, got.DefaultQueryExecMode)
	assert.Equal(t, "UTC", got.RuntimeParams["timezone"])
	assert.Equal(t, DefaultConnectTimeout, got.ConnectTimeout)

	config.SSLMode = "verify-full"
	got, err = config.connConfig()
	require.NoError(t, err)
	require.NotNil(t, got.TLSConfig)
	assert.False(t, got.TLSConfig.InsecureSkipVerify)
}

// A server that accepts connections but never answers must not hang the caller.
func TestConnectTimeout(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	start := time.Now()
	_, err = NewPostgresAdapter(Config{
		Host:           "127.0.0.1",
		Port:           strconv.Itoa(listener.Addr().(*net.TCPAddr).Port),
		Database:       "app",
		Password:       "hunter2",
		ConnectTimeout: 200 * time.Millisecond,
	})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "hunter2")
	assert.Less(t, time.Since(start), 3*time.Second)
}

func TestUnconnectedAdapter(t *testing.T) {
	adapter := &PostgresAdapter{}
	assert.Error(t, adapter.Ping(context.Background()))
	assert.NoError(t, adapter.Close())
	assert.Nil(t, adapter.Stats())
	assert.Nil(t, adapter.GetDB())
}
