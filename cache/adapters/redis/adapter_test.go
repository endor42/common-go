package redis

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestNewRedisAdapter(t *testing.T) {
	// Skip if Redis is not available
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	config := Config{
		Host:         "localhost",
		Port:         "6379",
		DB:           0,
		PoolSize:     5,
		MinIdleConns: 2,
	}

	adapter, err := NewRedisAdapter(config)
	if err != nil {
		t.Fatalf("Failed to create Redis adapter: %v", err)
	}
	defer adapter.Close()

	// Verify adapter was created
	if adapter == nil {
		t.Fatal("Expected adapter to be non-nil")
	}

	// Verify client was created
	if adapter.GetClient() == nil {
		t.Fatal("Expected client to be non-nil")
	}
}

func TestNewRedisAdapter_WithDefaults(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	config := Config{} // Empty config should use defaults

	adapter, err := NewRedisAdapter(config)
	if err != nil {
		t.Fatalf("Failed to create Redis adapter with defaults: %v", err)
	}
	defer adapter.Close()

	// Verify defaults were applied
	if adapter.host != DefaultHost {
		t.Errorf("Expected host %s, got %s", DefaultHost, adapter.host)
	}
	if adapter.port != DefaultPort {
		t.Errorf("Expected port %s, got %s", DefaultPort, adapter.port)
	}
	if adapter.poolSize != DefaultPoolSize {
		t.Errorf("Expected pool size %d, got %d", DefaultPoolSize, adapter.poolSize)
	}
}

func TestDefault(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	// Set environment variables
	os.Setenv("CACHE_HOST", "localhost")
	os.Setenv("CACHE_PORT", "6379")
	os.Setenv("CACHE_DB", "1")
	os.Setenv("CACHE_POOL_SIZE", "15")
	defer func() {
		os.Unsetenv("CACHE_HOST")
		os.Unsetenv("CACHE_PORT")
		os.Unsetenv("CACHE_DB")
		os.Unsetenv("CACHE_POOL_SIZE")
	}()

	adapter, err := Default()
	if err != nil {
		t.Fatalf("Failed to create default adapter: %v", err)
	}
	defer adapter.Close()

	// Verify environment variables were used
	if adapter.host != "localhost" {
		t.Errorf("Expected host localhost, got %s", adapter.host)
	}
	if adapter.db != 1 {
		t.Errorf("Expected DB 1, got %d", adapter.db)
	}
	if adapter.poolSize != 15 {
		t.Errorf("Expected pool size 15, got %d", adapter.poolSize)
	}
}

func TestPing(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	adapter, err := Default()
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	ctx := context.Background()
	if err := adapter.Ping(ctx); err != nil {
		t.Errorf("Ping failed: %v", err)
	}
}

func TestPing_WithTimeout(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	adapter, err := Default()
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := adapter.Ping(ctx); err != nil {
		t.Errorf("Ping with timeout failed: %v", err)
	}
}

func TestClose(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	adapter, err := Default()
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}

	// Close should not return error
	if err := adapter.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Calling Close again should not panic (may return error from underlying client)
	// This is expected behavior - just verify it doesn't panic
	_ = adapter.Close()
}

func TestStats(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	adapter, err := Default()
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	stats := adapter.Stats()
	if stats == nil {
		t.Fatal("Expected stats to be non-nil")
	}

	// Verify expected keys exist
	expectedKeys := []string{"hits", "misses", "timeouts", "total_conns", "idle_conns", "stale_conns", "pool_size", "min_idle"}
	for _, key := range expectedKeys {
		if _, ok := stats[key]; !ok {
			t.Errorf("Expected stats to contain key %s", key)
		}
	}

	// Verify pool_size matches configuration
	if stats["pool_size"] != DefaultPoolSize {
		t.Errorf("Expected pool_size %d, got %v", DefaultPoolSize, stats["pool_size"])
	}
}

func TestInfo(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	adapter, err := Default()
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	ctx := context.Background()
	info, err := adapter.Info(ctx)
	if err != nil {
		t.Fatalf("Info failed: %v", err)
	}

	if info == nil {
		t.Fatal("Expected info to be non-nil")
	}

	// Verify some expected Redis info keys
	expectedKeys := []string{"redis_version", "os", "arch_bits"}
	for _, key := range expectedKeys {
		if _, ok := info[key]; !ok {
			t.Logf("Warning: Expected info to contain key %s (may vary by Redis version)", key)
		}
	}
}

func TestFlushDB(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	// Use a test database
	config := Config{
		Host: "localhost",
		Port: "6379",
		DB:   15, // Use DB 15 for testing
	}

	adapter, err := NewRedisAdapter(config)
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	ctx := context.Background()

	// Set a test key
	client := adapter.GetClient()
	if err := client.Set(ctx, "test_key", "test_value", 0).Err(); err != nil {
		t.Fatalf("Failed to set test key: %v", err)
	}

	// Flush the database
	if err := adapter.FlushDB(ctx); err != nil {
		t.Errorf("FlushDB failed: %v", err)
	}

	// Verify key was deleted
	val, err := client.Get(ctx, "test_key").Result()
	if err == nil {
		t.Errorf("Expected key to be deleted, but got value: %s", val)
	}
}

func TestGetters(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	config := Config{
		Host:   "localhost",
		Port:   "6379",
		Prefix: "test:",
		TTL:    60 * time.Second,
	}

	adapter, err := NewRedisAdapter(config)
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	// Test GetClient
	if adapter.GetClient() == nil {
		t.Error("Expected GetClient to return non-nil client")
	}

	// Test GetTTL
	if adapter.GetTTL() != 60*time.Second {
		t.Errorf("Expected TTL 60s, got %v", adapter.GetTTL())
	}

	// Test GetPrefix
	if adapter.GetPrefix() != "test:" {
		t.Errorf("Expected prefix 'test:', got %s", adapter.GetPrefix())
	}
}

func TestConnectionPool(t *testing.T) {
	if os.Getenv("REDIS_TEST_ENABLED") != "true" {
		t.Skip("Skipping Redis adapter tests. Set REDIS_TEST_ENABLED=true to run.")
	}

	config := Config{
		Host:         "localhost",
		Port:         "6379",
		PoolSize:     5,
		MinIdleConns: 2,
	}

	adapter, err := NewRedisAdapter(config)
	if err != nil {
		t.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	// Perform multiple operations to test connection pooling
	ctx := context.Background()
	client := adapter.GetClient()

	for i := 0; i < 10; i++ {
		if err := client.Ping(ctx).Err(); err != nil {
			t.Errorf("Ping %d failed: %v", i, err)
		}
	}

	// Check stats
	stats := adapter.Stats()
	totalConns := stats["total_conns"].(uint32)
	if totalConns == 0 {
		t.Error("Expected total_conns to be greater than 0")
	}
}
