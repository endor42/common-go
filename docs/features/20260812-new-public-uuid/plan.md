# Implementation Plan: `crypto/publicid` (v2 — bit-packed Base62)

## Overview

Organisation-bound public resource IDs that bit-pack a 64-bit HMAC fingerprint with a 64-bit random resource component into a single 22-character Base62 string. No delimiter, no visible structure.

**Format:** Single 22-char Base62 string encoding 128 bits
**Example:** `5Rk9qMz3bXp7Hk2Lm9QaZ1`

```
┌────────────────────────────┬────────────────────────────┐
│ Organisation fingerprint   │ Resource randomness        │
│          64 bits           │         64 bits            │
└────────────────────────────┴────────────────────────────┘
                  │
                  ▼
             Base62 encode → 22 characters
```

### Why v2?

v1 used `<11-char fingerprint>-<UUIDv7>` (48 chars). The database already provides the real primary key via auto-increment integers, so UUIDv7's time-ordering and distributed uniqueness are unnecessary. The new design is shorter, has no visible delimiter (harder for attackers to identify structure), and is purpose-built for the actual requirements.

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
| `PublicIDLength` | `22` | Fixed length of Base62-encoded 128-bit public ID |

---

## Public API

| Function | Signature | Description |
|----------|-----------|-------------|
| `GenerateFingerprint` | `(secret []byte, orgPublicID string) []byte` | HMAC-SHA256 → first 8 bytes (64 bits). Deterministic. |
| `GeneratePublicID` | `(secret []byte, orgPublicID string) (string, error)` | Fingerprint + 64-bit random → 128-bit → Base62 (22 chars) |
| `MustGeneratePublicID` | `(secret []byte, orgPublicID string) string` | Panic wrapper |
| `DecodePublicID` | `(publicID string) (fingerprint uint64, resource uint64, error)` | Base62 decode → extract both 64-bit halves |
| `ValidateOwnership` | `(secret []byte, orgPublicID, resourcePublicID string) bool` | Decode + constant-time fingerprint comparison |

---

## Internal Helpers

| Function | Signature | Description |
|----------|-----------|-------------|
| `encodeBigBase62` | `(b []byte) string` | Encodes 16 bytes (128-bit) into exactly 22 Base62 chars via `math/big` |
| `decodeBigBase62` | `(s string) ([]byte, error)` | Decodes Base62 string back to raw bytes |
| `base62Index` | `(c byte) int` | Returns index of char in base62 charset, or -1 |

---

## Dependencies

- `crypto/hmac` — HMAC computation
- `crypto/sha256` — Hash function
- `crypto/rand` — Secure random for resource component
- `crypto/subtle` — Constant-time comparison
- `encoding/binary` — Byte ↔ uint64 conversion
- `math/big` — 128-bit Base62 encode/decode
- `crypto/hash.go` — Reuses `base62` charset constant

---

## Tests (`crypto/publicid_test.go`)

| # | Test | Description |
|---|------|-------------|
| 1 | `TestGenerateFingerprint_Deterministic` | Same inputs → same output |
| 2 | `TestGenerateFingerprint_DifferentOrgs` | Different orgs → different fingerprints |
| 3 | `TestGenerateFingerprint_DifferentSecrets` | Different secrets → different fingerprints |
| 4 | `TestGenerateFingerprint_Length` | Always 8 bytes |
| 5 | `TestGeneratePublicID_Format` | Output is exactly 22 chars |
| 6 | `TestGeneratePublicID_Base62Only` | Only base62 characters |
| 7 | `TestGeneratePublicID_ContainsFingerprint` | Decoded fingerprint matches GenerateFingerprint |
| 8 | `TestGeneratePublicID_Unique` | Two calls produce different IDs |
| 9 | `TestMustGeneratePublicID_DoesNotPanic` | No panic on valid inputs |
| 10 | `TestDecodePublicID_Valid` | Decodes to non-zero components |
| 11 | `TestDecodePublicID_RoundTrip` | Encode → decode → re-encode matches |
| 12 | `TestDecodePublicID_WrongLength` | Returns error |
| 13 | `TestDecodePublicID_InvalidChars` | Returns error |
| 14 | `TestValidateOwnership_Match` | Returns true for correct org |
| 15 | `TestValidateOwnership_Mismatch` | Returns false for wrong org |
| 16 | `TestValidateOwnership_DifferentSecret` | Returns false with wrong secret |
| 17 | `TestValidateOwnership_InvalidPublicID` | Returns false for malformed ID |

---

## Status

- [x] Implement `crypto/publicid.go`
- [x] Implement `crypto/publicid_test.go`
- [x] Update `crypto/README.md`
- [x] Run all tests (39 passing)
- [ ] Create branch, commit, and PR
