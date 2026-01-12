package crypto

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"time"
)

// GenerateUUIDv7 generates a UUID v7 (time-ordered UUID)
// UUID v7 format: https://datatracker.ietf.org/doc/html/draft-peabody-dispatch-new-uuid-format
//
// Structure:
// - 48 bits: Unix timestamp in milliseconds
// - 12 bits: Random data (sub-millisecond precision)
// - 4 bits: Version (0b0111 = 7)
// - 2 bits: Variant (0b10 = RFC 4122)
// - 62 bits: Random data
//
// Benefits:
// - Time-ordered (better for database indexes)
// - Monotonically increasing within the same millisecond
// - Better database performance than UUID v4
// - Globally unique
// - Sortable by creation time
func GenerateUUIDv7() (string, error) {
	// Get current Unix timestamp in milliseconds
	now := time.Now()
	unixMilli := now.UnixMilli()

	// Create 16-byte array for UUID
	var uuid [16]byte

	// Fill all bytes with random data first
	if _, err := rand.Read(uuid[:]); err != nil {
		return "", fmt.Errorf("failed to generate random data: %w", err)
	}

	// Set timestamp (48 bits = 6 bytes) in the first 6 bytes
	// This overwrites the random data in bytes 0-5
	binary.BigEndian.PutUint64(uuid[0:8], uint64(unixMilli)<<16)

	// Set version (4 bits) to 7 (0b0111)
	// Version is in the most significant 4 bits of byte 6
	uuid[6] = (uuid[6] & 0x0F) | 0x70

	// Set variant (2 bits) to RFC 4122 (0b10)
	// Variant is in the most significant 2 bits of byte 8
	uuid[8] = (uuid[8] & 0x3F) | 0x80

	// Format as UUID string: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4],
		uuid[4:6],
		uuid[6:8],
		uuid[8:10],
		uuid[10:16],
	), nil
}

// MustGenerateUUIDv7 generates a UUID v7 and panics on error
// Use this when UUID generation failure is unrecoverable
func MustGenerateUUIDv7() string {
	uuid, err := GenerateUUIDv7()
	if err != nil {
		panic(fmt.Sprintf("failed to generate UUID v7: %v", err))
	}
	return uuid
}
