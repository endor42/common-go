package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
)

const (
	// PublicIDLength is the fixed length of a Base62-encoded public ID.
	// ceil(log62(2^128)) = 22 characters.
	PublicIDLength = 22

	// fingerprintBits is the number of bits used for the organisation fingerprint.
	fingerprintBits = 64

	// resourceBits is the number of bits used for the resource random component.
	resourceBits = 64
)

// base62Radix is the big.Int representation of 62 for Base62 encoding/decoding.
var base62Radix = big.NewInt(62)

// GenerateFingerprint produces the raw 64-bit organisation fingerprint
// as an 8-byte slice from HMAC-SHA256(secret, orgPublicID).
//
// This is primarily used internally. For most use cases, prefer
// GeneratePublicID and ValidateOwnership.
func GenerateFingerprint(secret []byte, orgPublicID string) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(orgPublicID))
	sum := mac.Sum(nil)
	result := make([]byte, 8)
	copy(result, sum[:8])
	return result
}

// GeneratePublicID creates an organisation-bound public resource identifier.
//
// The returned ID is a 22-character Base62 string encoding 128 bits:
//
//	┌────────────────────────────┬────────────────────────────┐
//	│ fingerprint XOR resource   │ Resource randomness        │
//	│          64 bits           │         64 bits            │
//	└────────────────────────────┴────────────────────────────┘
//	                  │
//	                  ▼
//	             Base62 encode
//	                  │
//	                  ▼
//	       22-character public ID
//
// The top 64 bits store (fingerprint XOR resource) so that every character
// of the encoded ID depends on both the organisation fingerprint and the
// random component. This prevents resources from the same organisation
// sharing a visible prefix. To recover the fingerprint, XOR the two halves:
//
//	fingerprint = top64 XOR bottom64
//
// Example: "5Rk9qMz3bXp7Hk2Lm9QaZ1"
//
// The fingerprint is derived from HMAC-SHA256(secret, orgPublicID) and allows
// zero-database-query ownership validation at the API gateway.
func GeneratePublicID(secret []byte, orgPublicID string) (string, error) {
	fingerprint := GenerateFingerprint(secret, orgPublicID)
	fpVal := binary.BigEndian.Uint64(fingerprint)

	// Generate 64-bit cryptographically secure random resource component
	resourceRandom := make([]byte, 8)
	if _, err := rand.Read(resourceRandom); err != nil {
		return "", fmt.Errorf("failed to generate public ID: %w", err)
	}
	resVal := binary.BigEndian.Uint64(resourceRandom)

	// XOR fingerprint with resource to diffuse the fingerprint across all bits.
	// The top 64 bits become (fingerprint ^ resource), the bottom 64 bits
	// remain the resource random. To recover: fingerprint = top ^ bottom.
	combined := make([]byte, 16)
	binary.BigEndian.PutUint64(combined[:8], fpVal^resVal)
	binary.BigEndian.PutUint64(combined[8:], resVal)

	return encodeBigBase62(combined), nil
}

// MustGeneratePublicID creates an organisation-bound public resource identifier
// and panics if random generation fails. Use when failure is unrecoverable.
func MustGeneratePublicID(secret []byte, orgPublicID string) string {
	id, err := GeneratePublicID(secret, orgPublicID)
	if err != nil {
		panic(fmt.Sprintf("failed to generate public ID: %v", err))
	}
	return id
}

// GenerateOpaqueID generates a 22-character Base62 opaque identifier from
// 128 bits of cryptographically secure random data.
//
// Unlike GeneratePublicID, no fingerprint is embedded — the full 128 bits
// are random. Use this for entities that do not require ownership gating
// (e.g. organisations, vendors, namespaces).
//
// The output has the same shape and length as GeneratePublicID, making all
// public identifiers uniform across the system.
func GenerateOpaqueID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate opaque ID: %w", err)
	}
	return encodeBigBase62(b), nil
}

// MustGenerateOpaqueID generates a 22-character Base62 opaque identifier
// and panics if random generation fails. Use when failure is unrecoverable.
func MustGenerateOpaqueID() string {
	id, err := GenerateOpaqueID()
	if err != nil {
		panic(fmt.Sprintf("failed to generate opaque ID: %v", err))
	}
	return id
}

// DecodePublicID decodes a 22-character Base62 public ID into its two components:
// the 64-bit organisation fingerprint and the 64-bit resource random value.
//
// The fingerprint is recovered by XORing the two 64-bit halves of the decoded
// 128-bit value: fingerprint = top64 XOR bottom64.
//
// Returns an error if the public ID is not exactly 22 characters or contains
// invalid Base62 characters.
func DecodePublicID(publicID string) (fingerprint uint64, resource uint64, err error) {
	if len(publicID) != PublicIDLength {
		return 0, 0, fmt.Errorf("invalid public ID length: expected %d, got %d", PublicIDLength, len(publicID))
	}

	b, err := decodeBigBase62(publicID)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid public ID: %w", err)
	}

	// b is up to 16 bytes; pad to exactly 16 bytes (big-endian)
	padded := make([]byte, 16)
	offset := 16 - len(b)
	copy(padded[offset:], b)

	xored := binary.BigEndian.Uint64(padded[:8])
	resource = binary.BigEndian.Uint64(padded[8:])

	// Recover fingerprint: top64 = fingerprint XOR resource, so fingerprint = top64 XOR resource
	fingerprint = xored ^ resource
	return fingerprint, resource, nil
}

// ValidateOwnership checks whether a resource's public ID belongs to the
// given organisation by comparing the embedded fingerprint against the
// expected fingerprint using constant-time comparison.
//
// Returns true if the fingerprint derived from orgPublicID matches the
// fingerprint embedded in resourcePublicID. Returns false if the public ID
// is malformed or the fingerprints do not match.
//
// This is intended as a cheap gatekeeper check (Stage 1). A fingerprint
// match should always be followed by authoritative RBAC/DB checks (Stage 2).
func ValidateOwnership(secret []byte, orgPublicID, resourcePublicID string) bool {
	embeddedFP, _, err := DecodePublicID(resourcePublicID)
	if err != nil {
		return false
	}

	expected := GenerateFingerprint(secret, orgPublicID)
	expectedFP := binary.BigEndian.Uint64(expected)

	// Convert to bytes for constant-time comparison
	expectedBytes := make([]byte, 8)
	embeddedBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(expectedBytes, expectedFP)
	binary.BigEndian.PutUint64(embeddedBytes, embeddedFP)

	return subtle.ConstantTimeCompare(expectedBytes, embeddedBytes) == 1
}

// encodeBigBase62 encodes a 16-byte (128-bit) value as a 22-character Base62 string.
// The output is zero-padded to ensure a fixed length of exactly 22 characters.
func encodeBigBase62(b []byte) string {
	n := new(big.Int).SetBytes(b)
	buf := make([]byte, PublicIDLength)

	mod := new(big.Int)
	for i := PublicIDLength - 1; i >= 0; i-- {
		n.DivMod(n, base62Radix, mod)
		buf[i] = base62[mod.Int64()]
	}

	return string(buf)
}

// decodeBigBase62 decodes a Base62 string back into raw bytes.
// Returns an error if the string contains invalid Base62 characters.
func decodeBigBase62(s string) ([]byte, error) {
	n := new(big.Int)

	for i := 0; i < len(s); i++ {
		idx := base62Index(s[i])
		if idx < 0 {
			return nil, errors.New("invalid Base62 character")
		}
		n.Mul(n, base62Radix)
		n.Add(n, big.NewInt(int64(idx)))
	}

	return n.Bytes(), nil
}

// base62Index returns the index of a character in the base62 charset,
// or -1 if the character is not found.
func base62Index(c byte) int {
	for i := 0; i < len(base62); i++ {
		if base62[i] == c {
			return i
		}
	}
	return -1
}
