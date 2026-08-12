package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// FingerprintLength is the length of the base62-encoded organisation fingerprint.
	// 11 base62 characters encode 64 bits (62^11 > 2^64).
	FingerprintLength = 11

	// PublicIDMinLength is the minimum length of a valid public ID:
	// 11 (fingerprint) + 1 (separator) + 36 (UUIDv7) = 48
	PublicIDMinLength = FingerprintLength + 1 + 36
)

// GenerateFingerprint produces a deterministic 11-character base62 fingerprint
// from an organisation's public ID using HMAC-SHA256 with the provided secret.
//
// The fingerprint is derived from the first 64 bits of the HMAC output,
// making it a keyed pseudonym that cannot be reproduced without the secret.
func GenerateFingerprint(secret []byte, orgPublicID string) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(orgPublicID))
	sum := mac.Sum(nil)
	return encodeBase62(sum[:8])
}

// GeneratePublicID creates an organisation-bound public resource identifier.
//
// The returned ID has the format:
//
//	<11-char base62 fingerprint>-<UUIDv7>
//
// Example:
//
//	5Rk9qMz3bXp-0198f3a1-7b42-7c91-a81c-123456789abc
//
// The fingerprint portion is derived from HMAC-SHA256(secret, orgPublicID)
// and allows zero-database-query ownership validation at the API gateway.
func GeneratePublicID(secret []byte, orgPublicID string) (string, error) {
	fingerprint := GenerateFingerprint(secret, orgPublicID)

	uuid, err := GenerateUUIDv7()
	if err != nil {
		return "", fmt.Errorf("failed to generate public ID: %w", err)
	}

	return fingerprint + "-" + uuid, nil
}

// MustGeneratePublicID creates an organisation-bound public resource identifier
// and panics if UUID generation fails. Use when failure is unrecoverable.
func MustGeneratePublicID(secret []byte, orgPublicID string) string {
	id, err := GeneratePublicID(secret, orgPublicID)
	if err != nil {
		panic(fmt.Sprintf("failed to generate public ID: %v", err))
	}
	return id
}

// ExtractFingerprint returns the organisation fingerprint from a public ID.
// Returns an error if the public ID format is invalid.
func ExtractFingerprint(publicID string) (string, error) {
	if len(publicID) < PublicIDMinLength {
		return "", errors.New("public ID too short")
	}

	if publicID[FingerprintLength] != '-' {
		return "", errors.New("invalid public ID format: missing separator")
	}

	return publicID[:FingerprintLength], nil
}

// ExtractUUID returns the UUIDv7 portion from a public ID.
// Returns an error if the public ID format is invalid.
func ExtractUUID(publicID string) (string, error) {
	if len(publicID) < PublicIDMinLength {
		return "", errors.New("public ID too short")
	}

	if publicID[FingerprintLength] != '-' {
		return "", errors.New("invalid public ID format: missing separator")
	}

	return publicID[FingerprintLength+1:], nil
}

// ValidateOwnership checks whether a resource's public ID belongs to the
// given organisation by comparing fingerprints using constant-time comparison.
//
// Returns true if the fingerprint derived from orgPublicID matches the
// fingerprint embedded in resourcePublicID. Returns false if the public ID
// is malformed or the fingerprints do not match.
//
// This is intended as a cheap gatekeeper check (Stage 1). A fingerprint
// match should always be followed by authoritative RBAC/DB checks (Stage 2).
func ValidateOwnership(secret []byte, orgPublicID, resourcePublicID string) bool {
	extracted, err := ExtractFingerprint(resourcePublicID)
	if err != nil {
		return false
	}

	expected := GenerateFingerprint(secret, orgPublicID)

	return subtle.ConstantTimeCompare([]byte(expected), []byte(extracted)) == 1
}

// encodeBase62 encodes 8 bytes as an 11-character base62 string.
// The output is zero-padded to ensure a fixed length of exactly 11 characters.
func encodeBase62(b []byte) string {
	n := binary.BigEndian.Uint64(b)
	const size = FingerprintLength

	buf := make([]byte, size)
	for i := size - 1; i >= 0; i-- {
		buf[i] = base62[n%62]
		n /= 62
	}

	return string(buf)
}
