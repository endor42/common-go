# Implementation Plan: `crypto/publicid`

## Overview

Organisation-bound public resource IDs that embed a keyed HMAC fingerprint of the owning organisation's public ID into the resource's public ID.

**Format:** `<11-char base62 fingerprint>-<UUIDv7>`  
**Example:** `5Rk9qMz3bXp-0198f3a1-7b42-7c91-a81c-123456789abc`  
**Total length:** 48 characters

---

## Files

| File | Purpose |
|------|---------|
| `crypto/publicid.go` | Implementation |
| `crypto/publicid_test.go` | Tests |
| `crypto/README.md` | Updated documentation |

---

## Constants

| Name | Value | Description |
|------|-------|-------------|
| `FingerprintLength` | `11` | Base62-encoded 64-bit HMAC fingerprint length |

---

## Public API

| Function | Signature | Description |
|----------|-----------|-------------|
| `GenerateFingerprint` | `(secret []byte, orgPublicID string) string` | HMAC-SHA256 → first 8 bytes → 11-char base62. Deterministic, no error. |
| `GeneratePublicID` | `(secret []byte, orgPublicID string) (string, error)` | `GenerateFingerprint()` + `-` + `GenerateUUIDv7()` |
| `MustGeneratePublicID` | `(secret []byte, orgPublicID string) string` | Panic wrapper for `GeneratePublicID` |
| `ExtractFingerprint` | `(publicID string) (string, error)` | Returns first 11 chars; validates format |
| `ExtractUUID` | `(publicID string) (string, error)` | Returns UUID portion (after char 12); validates format |
| `ValidateOwnership` | `(secret []byte, orgPublicID, resourcePublicID string) bool` | Computes fingerprint, extracts from ID, constant-time compares |

---

## Internal Helpers

| Function | Signature | Description |
|----------|-----------|-------------|
| `encodeBase62` | `(b []byte) string` | Encodes 8 bytes (uint64) into exactly 11 base62 chars, zero-padded |

---

## Implementation Details

1. **`GenerateFingerprint`**: `hmac.New(sha256.New, secret)` → `Write([]byte(orgPublicID))` → `Sum(nil)[:8]` → `encodeBase62`
2. **`encodeBase62`**: Convert 8 bytes to `uint64` via `binary.BigEndian.Uint64`, repeatedly `mod 62` / `div 62`, reverse, pad to 11 chars
3. **`ValidateOwnership`**: Uses `crypto/subtle.ConstantTimeCompare` for timing-attack resistance
4. **`ExtractFingerprint` / `ExtractUUID`**: Validate minimum length (48 chars), validate separator at position 11

---

## Dependencies

- `crypto/hmac` — HMAC computation
- `crypto/sha256` — Hash function
- `crypto/subtle` — Constant-time comparison
- `encoding/binary` — Byte-to-uint64 conversion
- `crypto/uuid.go` — Reuses `GenerateUUIDv7()`
- `crypto/hash.go` — Reuses `base62` charset constant

---

## Tests (`crypto/publicid_test.go`)

| # | Test | Description |
|---|------|-------------|
| 1 | `TestGenerateFingerprint_Deterministic` | Same inputs → same output |
| 2 | `TestGenerateFingerprint_DifferentOrgs` | Different orgs → different fingerprints |
| 3 | `TestGenerateFingerprint_DifferentSecrets` | Different secrets → different fingerprints |
| 4 | `TestGenerateFingerprint_Length` | Always 11 chars |
| 5 | `TestGenerateFingerprint_Base62Only` | Output contains only base62 characters |
| 6 | `TestGeneratePublicID_Format` | Output is `<11 chars>-<UUIDv7>` |
| 7 | `TestGeneratePublicID_ContainsFingerprint` | Fingerprint portion matches `GenerateFingerprint` |
| 8 | `TestMustGeneratePublicID_DoesNotPanic` | No panic on valid inputs |
| 9 | `TestExtractFingerprint_Valid` | Extracts correct 11 chars |
| 10 | `TestExtractFingerprint_TooShort` | Returns error |
| 11 | `TestExtractUUID_Valid` | Extracts valid UUIDv7 |
| 12 | `TestExtractUUID_TooShort` | Returns error |
| 13 | `TestValidateOwnership_Match` | Returns true for correct org |
| 14 | `TestValidateOwnership_Mismatch` | Returns false for wrong org |
| 15 | `TestValidateOwnership_InvalidPublicID` | Returns false for malformed ID |

---

## Security Considerations

- HMAC secret must be server-side only, never exposed to clients
- Constant-time comparison prevents timing side-channel attacks
- Fingerprint is a **cheap gatekeeper** only — authoritative RBAC/DB check remains Stage 2
- Fingerprint collision = false positive at gate, caught by Stage 2

---

## Status

- [ ] Implement `crypto/publicid.go`
- [ ] Implement `crypto/publicid_test.go`
- [ ] Update `crypto/README.md`
- [ ] Run all tests
- [ ] Create branch, commit, and PR
