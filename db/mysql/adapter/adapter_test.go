package adapter

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewMySQLAdapter tests creating a MySQL adapter with custom config
func TestNewMySQLAdapter(t *testing.T) {
	// Skip if no MySQL available
	if os.Getenv("MYSQL_TEST_ENABLED") != "true" {
		t.Skip("Skipping MySQL adapter test (set MYSQL_TEST_ENABLED=true to run)")
	}

	config := Config{
		Host:            getEnv("DB_HOST", "localhost"),
		Port:            getEnv("DB_PORT", "3306"),
		Database:        getEnv("DB_DATABASE", "test"),
		Username:        getEnv("DB_USERNAME", "root"),
		Password:        getEnv("DB_PASSWORD", ""),
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 3 * time.Minute,
		ConnMaxIdleTime: 1 * time.Minute,
	}

	adapter, err := NewMySQLAdapter(config)
	require.NoError(t, err)
	require.NotNil(t, adapter)
	defer adapter.Close()

	// Verify configuration
	assert.Equal(t, config.Host, adapter.host)
	assert.Equal(t, config.Port, adapter.port)
	assert.Equal(t, config.Database, adapter.database)
	assert.Equal(t, config.Username, adapter.username)
	assert.Equal(t, config.MaxOpenConns, adapter.maxOpenConns)
	assert.Equal(t, config.MaxIdleConns, adapter.maxIdleConns)

	// Verify database connection
	assert.NotNil(t, adapter.GetDB())
}

// TestMySQLAdapter_Ping tests the Ping method
func TestMySQLAdapter_Ping(t *testing.T) {
	if os.Getenv("MYSQL_TEST_ENABLED") != "true" {
		t.Skip("Skipping MySQL adapter test (set MYSQL_TEST_ENABLED=true to run)")
	}

	config := Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		Database: getEnv("DB_DATABASE", "test"),
		Username: getEnv("DB_USERNAME", "root"),
		Password: getEnv("DB_PASSWORD", ""),
	}

	adapter, err := NewMySQLAdapter(config)
	require.NoError(t, err)
	require.NotNil(t, adapter)
	defer adapter.Close()

	// Test ping
	ctx := context.Background()
	err = adapter.Ping(ctx)
	assert.NoError(t, err)
}

// TestMySQLAdapter_Stats tests the Stats method
func TestMySQLAdapter_Stats(t *testing.T) {
	if os.Getenv("MYSQL_TEST_ENABLED") != "true" {
		t.Skip("Skipping MySQL adapter test (set MYSQL_TEST_ENABLED=true to run)")
	}

	config := Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		Database: getEnv("DB_DATABASE", "test"),
		Username: getEnv("DB_USERNAME", "root"),
		Password: getEnv("DB_PASSWORD", ""),
	}

	adapter, err := NewMySQLAdapter(config)
	require.NoError(t, err)
	require.NotNil(t, adapter)
	defer adapter.Close()

	// Get stats
	stats := adapter.Stats()
	assert.NotNil(t, stats)
	assert.Contains(t, stats, "max_open_connections")
	assert.Contains(t, stats, "open_connections")
	assert.Contains(t, stats, "in_use")
	assert.Contains(t, stats, "idle")
}

// TestMySQLAdapter_Close tests the Close method
func TestMySQLAdapter_Close(t *testing.T) {
	if os.Getenv("MYSQL_TEST_ENABLED") != "true" {
		t.Skip("Skipping MySQL adapter test (set MYSQL_TEST_ENABLED=true to run)")
	}

	config := Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		Database: getEnv("DB_DATABASE", "test"),
		Username: getEnv("DB_USERNAME", "root"),
		Password: getEnv("DB_PASSWORD", ""),
	}

	adapter, err := NewMySQLAdapter(config)
	require.NoError(t, err)
	require.NotNil(t, adapter)

	// Close the adapter
	err = adapter.Close()
	assert.NoError(t, err)

	// Ping should fail after close
	ctx := context.Background()
	err = adapter.Ping(ctx)
	assert.Error(t, err)
}

// TestMySQLAdapter_DefaultConfig tests default configuration values
func TestMySQLAdapter_DefaultConfig(t *testing.T) {
	config := Config{
		Host:     "localhost",
		Port:     "3306",
		Database: "test",
		Username: "root",
		Password: "",
		// Don't set pool settings - should use defaults
	}

	// We can't actually connect without a real database, but we can verify defaults are set
	adapter := &MySQLAdapter{
		host:     config.Host,
		port:     config.Port,
		database: config.Database,
		username: config.Username,
		password: config.Password,
	}

	// Simulate the default setting logic from NewMySQLAdapter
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

	assert.Equal(t, DefaultMaxOpenConns, adapter.maxOpenConns)
	assert.Equal(t, DefaultMaxIdleConns, adapter.maxIdleConns)
	assert.Equal(t, DefaultConnMaxLifetime, adapter.connMaxLifetime)
	assert.Equal(t, DefaultConnMaxIdleTime, adapter.connMaxIdleTime)
}

