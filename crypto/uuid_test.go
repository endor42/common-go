package crypto

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGenerateUUIDv7_Format tests that generated UUIDs match the expected format
func TestGenerateUUIDv7_Format(t *testing.T) {
	uuid, err := GenerateUUIDv7()
	require.NoError(t, err)
	require.NotEmpty(t, uuid)

	// UUID v7 format: xxxxxxxx-xxxx-7xxx-xxxx-xxxxxxxxxxxx
	// where the first 7 in the third group indicates version 7
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	assert.True(t, uuidRegex.MatchString(uuid), "UUID should match v7 format: %s", uuid)
}

// TestGenerateUUIDv7_Version tests that the version bits are correctly set to 7
func TestGenerateUUIDv7_Version(t *testing.T) {
	uuid, err := GenerateUUIDv7()
	require.NoError(t, err)

	// Extract the version from the UUID string
	// Format: xxxxxxxx-xxxx-Vxxx-xxxx-xxxxxxxxxxxx
	// Version is the first character of the third group
	parts := strings.Split(uuid, "-")
	require.Len(t, parts, 5, "UUID should have 5 parts separated by hyphens")

	versionChar := parts[2][0]
	assert.Equal(t, byte('7'), versionChar, "Version should be 7")
}

// TestGenerateUUIDv7_Variant tests that the variant bits are correctly set to RFC 4122
func TestGenerateUUIDv7_Variant(t *testing.T) {
	uuid, err := GenerateUUIDv7()
	require.NoError(t, err)

	// Extract the variant from the UUID string
	// Format: xxxxxxxx-xxxx-xxxx-Vxxx-xxxxxxxxxxxx
	// Variant is the first character of the fourth group
	// Should be 8, 9, a, or b (binary 10xx)
	parts := strings.Split(uuid, "-")
	require.Len(t, parts, 5, "UUID should have 5 parts separated by hyphens")

	variantChar := parts[3][0]
	validVariants := []byte{'8', '9', 'a', 'b'}
	assert.Contains(t, validVariants, variantChar, "Variant should be 8, 9, a, or b (RFC 4122)")
}

// TestGenerateUUIDv7_Uniqueness tests that generated UUIDs are unique
func TestGenerateUUIDv7_Uniqueness(t *testing.T) {
	const iterations = 1000
	uuids := make(map[string]bool, iterations)

	for i := 0; i < iterations; i++ {
		uuid, err := GenerateUUIDv7()
		require.NoError(t, err)
		require.NotEmpty(t, uuid)

		// Check for duplicates
		assert.False(t, uuids[uuid], "UUID should be unique: %s", uuid)
		uuids[uuid] = true
	}

	assert.Len(t, uuids, iterations, "Should generate %d unique UUIDs", iterations)
}

// TestGenerateUUIDv7_TimeOrdering tests that UUIDs are time-ordered
// when generated with sufficient time gaps
func TestGenerateUUIDv7_TimeOrdering(t *testing.T) {
	const iterations = 10
	uuids := make([]string, 0, iterations)

	for i := 0; i < iterations; i++ {
		uuid, err := GenerateUUIDv7()
		require.NoError(t, err)
		uuids = append(uuids, uuid)

		// Sleep to ensure different timestamps (at least 2ms to be safe)
		time.Sleep(2 * time.Millisecond)
	}

	// Check that UUIDs are in ascending order (lexicographically)
	// Since we have time gaps, the timestamp portion should ensure ordering
	for i := 1; i < len(uuids); i++ {
		// UUIDs generated later should be > earlier ones (strict ordering with time gaps)
		assert.True(t, uuids[i] > uuids[i-1],
			"UUID[%d] (%s) should be > UUID[%d] (%s) when generated with time gap",
			i, uuids[i], i-1, uuids[i-1])
	}
}

// TestGenerateUUIDv7_SameMillisecond tests UUID generation within the same millisecond
func TestGenerateUUIDv7_SameMillisecond(t *testing.T) {
	const iterations = 100
	uuids := make([]string, 0, iterations)

	// Generate many UUIDs quickly (likely within the same millisecond)
	for i := 0; i < iterations; i++ {
		uuid, err := GenerateUUIDv7()
		require.NoError(t, err)
		uuids = append(uuids, uuid)
	}

	// All UUIDs should be unique even if generated in the same millisecond
	uniqueUUIDs := make(map[string]bool)
	for _, uuid := range uuids {
		assert.False(t, uniqueUUIDs[uuid], "UUID should be unique: %s", uuid)
		uniqueUUIDs[uuid] = true
	}

	// Extract timestamps (first 13 characters: xxxxxxxx-xxxx)
	// Many should share the same timestamp prefix if generated quickly
	timestamps := make(map[string]int)
	for _, uuid := range uuids {
		timestamp := uuid[:13] // First 13 chars include timestamp
		timestamps[timestamp]++
	}

	// We expect at least some UUIDs to share timestamps
	// (this is probabilistic, but with 100 UUIDs generated quickly, it's very likely)
	t.Logf("Generated %d UUIDs across %d different millisecond timestamps", iterations, len(timestamps))
}

// TestGenerateUUIDv7_Concurrent tests that UUID generation is safe for concurrent use
func TestGenerateUUIDv7_Concurrent(t *testing.T) {
	const goroutines = 10
	const uuidsPerGoroutine = 100

	results := make(chan string, goroutines*uuidsPerGoroutine)
	done := make(chan bool, goroutines)

	// Launch multiple goroutines generating UUIDs
	for i := 0; i < goroutines; i++ {
		go func() {
			for j := 0; j < uuidsPerGoroutine; j++ {
				uuid, err := GenerateUUIDv7()
				require.NoError(t, err)
				results <- uuid
			}
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < goroutines; i++ {
		<-done
	}
	close(results)

	// Collect all UUIDs and check for uniqueness
	uuids := make(map[string]bool)
	for uuid := range results {
		assert.False(t, uuids[uuid], "UUID should be unique even in concurrent generation: %s", uuid)
		uuids[uuid] = true
	}

	expectedCount := goroutines * uuidsPerGoroutine
	assert.Len(t, uuids, expectedCount, "Should generate %d unique UUIDs", expectedCount)
}

// TestMustGenerateUUIDv7 tests the MustGenerateUUIDv7 function
func TestMustGenerateUUIDv7(t *testing.T) {
	uuid := MustGenerateUUIDv7()
	assert.NotEmpty(t, uuid)

	// Verify format
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	assert.True(t, uuidRegex.MatchString(uuid), "UUID should match v7 format: %s", uuid)
}

// BenchmarkGenerateUUIDv7 benchmarks UUID generation performance
func BenchmarkGenerateUUIDv7(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := GenerateUUIDv7()
		if err != nil {
			b.Fatal(err)
		}
	}
}
