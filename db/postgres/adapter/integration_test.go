//go:build integration

package adapter

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testConfig points at the PostgreSQL service in db/sql/docker-compose.yml unless
// POSTGRES_TEST_HOST or POSTGRES_TEST_PORT say otherwise.
func testConfig() Config {
	config := Config{
		Host:     "127.0.0.1",
		Port:     "15432",
		Database: "testdb",
		Username: "testuser",
		Password: "testpass",
	}
	if host := os.Getenv("POSTGRES_TEST_HOST"); host != "" {
		config.Host = host
	}
	if port := os.Getenv("POSTGRES_TEST_PORT"); port != "" {
		config.Port = port
	}
	return config
}

func open(t *testing.T, config Config) *PostgresAdapter {
	t.Helper()
	adapter, err := NewPostgresAdapter(config)
	require.NoError(t, err)
	t.Cleanup(func() { _ = adapter.Close() })
	return adapter
}

func TestIntegrationLifecycle(t *testing.T) {
	ctx := context.Background()
	adapter := open(t, testConfig())

	require.NoError(t, adapter.Ping(ctx))
	assert.Equal(t, DefaultMaxOpenConns, adapter.Stats()["max_open_connections"])
	require.NoError(t, adapter.Close())
	assert.Error(t, adapter.Ping(ctx))
}

func TestIntegrationDefault(t *testing.T) {
	config := testConfig()
	clearEnv(t)
	t.Setenv("DB_HOST", config.Host)
	t.Setenv("DB_PORT", config.Port)
	t.Setenv("DB_DATABASE", config.Database)
	t.Setenv("DB_USERNAME", config.Username)
	t.Setenv("DB_PASSWORD", config.Password)

	adapter, err := Default()
	require.NoError(t, err)
	require.NoError(t, adapter.Close())
}

func TestIntegrationQueryExecModes(t *testing.T) {
	for mode := range queryExecModes {
		t.Run(mode, func(t *testing.T) {
			config := testConfig()
			config.QueryExecMode = mode
			db := open(t, config).GetDB()

			var row struct {
				ID   int    `db:"id"`
				Name string `db:"name"`
			}
			query := db.Rebind("SELECT ?::int AS id, ?::text AS name")
			require.NoError(t, db.Get(&row, query, 7, "seven"))
			assert.Equal(t, 7, row.ID)
			assert.Equal(t, "seven", row.Name)
		})
	}
}

func TestIntegrationTimesAreUTC(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("UTC+5", 5*60*60)
	t.Cleanup(func() { time.Local = local })

	db := open(t, testConfig()).GetDB()

	var zone string
	require.NoError(t, db.Get(&zone, "SHOW timezone"))
	assert.Equal(t, "UTC", zone)

	want := time.Date(2026, 3, 29, 1, 30, 0, 0, time.UTC)
	var got time.Time
	require.NoError(t, db.Get(&got, "SELECT $1::timestamptz", want))
	assert.Equal(t, time.UTC, got.Location())
	assert.True(t, want.Equal(got))
}

func TestIntegrationSpecialCharacterPassword(t *testing.T) {
	const role = "adapter_special_password"
	const password = `p@ss:/?#%&=\ word`

	admin := open(t, testConfig()).GetDB()
	admin.MustExec("DROP ROLE IF EXISTS " + role)
	admin.MustExec("CREATE ROLE " + role + " LOGIN PASSWORD '" + password + "'")
	t.Cleanup(func() { admin.MustExec("DROP ROLE " + role) })

	config := testConfig()
	config.Username = role
	config.Password = password
	adapter, err := NewPostgresAdapter(config)
	require.NoError(t, err)
	require.NoError(t, adapter.Close())
}

func TestIntegrationWrongPassword(t *testing.T) {
	config := testConfig()
	config.Password = "wrong-hunter2"

	_, err := NewPostgresAdapter(config)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "wrong-hunter2")
}
