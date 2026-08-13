package crypto

import (
	"bytes"
	"encoding/binary"
	"regexp"
	"testing"
)

var (
	testSecret    = []byte("test-server-secret-256-bit-key!!")
	testOrgID     = "0198f3a1-7b42-7c91-a81c-123456789abc"
	altSecret     = []byte("different-secret-key-for-testing!")
	altOrgID      = "0198f3a1-9999-7c91-a81c-999999999999"
	base62Pattern = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
)

// --- GenerateFingerprint ---

func TestGenerateFingerprint_Deterministic(t *testing.T) {
	fp1 := GenerateFingerprint(testSecret, testOrgID)
	fp2 := GenerateFingerprint(testSecret, testOrgID)
	if !bytes.Equal(fp1, fp2) {
		t.Errorf("expected deterministic output, got %x and %x", fp1, fp2)
	}
}

func TestGenerateFingerprint_DifferentOrgs(t *testing.T) {
	fp1 := GenerateFingerprint(testSecret, testOrgID)
	fp2 := GenerateFingerprint(testSecret, altOrgID)
	if bytes.Equal(fp1, fp2) {
		t.Error("expected different fingerprints for different orgs")
	}
}

func TestGenerateFingerprint_DifferentSecrets(t *testing.T) {
	fp1 := GenerateFingerprint(testSecret, testOrgID)
	fp2 := GenerateFingerprint(altSecret, testOrgID)
	if bytes.Equal(fp1, fp2) {
		t.Error("expected different fingerprints for different secrets")
	}
}

func TestGenerateFingerprint_Length(t *testing.T) {
	fp := GenerateFingerprint(testSecret, testOrgID)
	if len(fp) != 8 {
		t.Errorf("expected 8 bytes, got %d", len(fp))
	}
}

// --- GeneratePublicID ---

func TestGeneratePublicID_Format(t *testing.T) {
	id, err := GeneratePublicID(testSecret, testOrgID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(id) != PublicIDLength {
		t.Errorf("expected length %d, got %d for %q", PublicIDLength, len(id), id)
	}
}

func TestGeneratePublicID_Base62Only(t *testing.T) {
	id, err := GeneratePublicID(testSecret, testOrgID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !base62Pattern.MatchString(id) {
		t.Errorf("public ID contains non-base62 characters: %q", id)
	}
}

func TestGeneratePublicID_ContainsFingerprint(t *testing.T) {
	id, err := GeneratePublicID(testSecret, testOrgID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fp, _, err := DecodePublicID(id)
	if err != nil {
		t.Fatalf("failed to decode public ID: %v", err)
	}
	expected := GenerateFingerprint(testSecret, testOrgID)
	expectedFP := binary.BigEndian.Uint64(expected)
	if fp != expectedFP {
		t.Errorf("embedded fingerprint %d does not match expected %d", fp, expectedFP)
	}
}

func TestGeneratePublicID_Unique(t *testing.T) {
	id1, _ := GeneratePublicID(testSecret, testOrgID)
	id2, _ := GeneratePublicID(testSecret, testOrgID)
	if id1 == id2 {
		t.Error("expected different public IDs for separate calls")
	}
}

func TestMustGeneratePublicID_DoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()
	id := MustGeneratePublicID(testSecret, testOrgID)
	if len(id) != PublicIDLength {
		t.Errorf("expected length %d, got %d", PublicIDLength, len(id))
	}
}

// --- DecodePublicID ---

func TestDecodePublicID_Valid(t *testing.T) {
	id := MustGeneratePublicID(testSecret, testOrgID)
	fp, resource, err := DecodePublicID(id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fp == 0 {
		t.Error("expected non-zero fingerprint")
	}
	if resource == 0 {
		t.Error("expected non-zero resource component")
	}
}

func TestDecodePublicID_RoundTrip(t *testing.T) {
	id := MustGeneratePublicID(testSecret, testOrgID)
	fp, resource, err := DecodePublicID(id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Re-encode and compare
	combined := make([]byte, 16)
	binary.BigEndian.PutUint64(combined[:8], fp)
	binary.BigEndian.PutUint64(combined[8:], resource)
	reEncoded := encodeBigBase62(combined)
	if reEncoded != id {
		t.Errorf("round-trip failed: %q != %q", reEncoded, id)
	}
}

func TestDecodePublicID_WrongLength(t *testing.T) {
	_, _, err := DecodePublicID("short")
	if err == nil {
		t.Error("expected error for wrong length")
	}
}

func TestDecodePublicID_InvalidChars(t *testing.T) {
	_, _, err := DecodePublicID("!!!!!!!!!!!!!!!!!!!!!!")
	if err == nil {
		t.Error("expected error for invalid characters")
	}
}

// --- GenerateOpaqueID ---

func TestGenerateOpaqueID_Format(t *testing.T) {
	id, err := GenerateOpaqueID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(id) != PublicIDLength {
		t.Errorf("expected length %d, got %d for %q", PublicIDLength, len(id), id)
	}
}

func TestGenerateOpaqueID_Base62Only(t *testing.T) {
	id, err := GenerateOpaqueID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !base62Pattern.MatchString(id) {
		t.Errorf("opaque ID contains non-base62 characters: %q", id)
	}
}

func TestGenerateOpaqueID_Unique(t *testing.T) {
	id1, _ := GenerateOpaqueID()
	id2, _ := GenerateOpaqueID()
	if id1 == id2 {
		t.Error("expected different opaque IDs for separate calls")
	}
}

func TestMustGenerateOpaqueID_DoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()
	id := MustGenerateOpaqueID()
	if len(id) != PublicIDLength {
		t.Errorf("expected length %d, got %d", PublicIDLength, len(id))
	}
}

// --- ValidateOwnership ---

func TestValidateOwnership_Match(t *testing.T) {
	id := MustGeneratePublicID(testSecret, testOrgID)
	if !ValidateOwnership(testSecret, testOrgID, id) {
		t.Error("expected ownership validation to pass for matching org")
	}
}

func TestValidateOwnership_Mismatch(t *testing.T) {
	id := MustGeneratePublicID(testSecret, testOrgID)
	if ValidateOwnership(testSecret, altOrgID, id) {
		t.Error("expected ownership validation to fail for different org")
	}
}

func TestValidateOwnership_DifferentSecret(t *testing.T) {
	id := MustGeneratePublicID(testSecret, testOrgID)
	if ValidateOwnership(altSecret, testOrgID, id) {
		t.Error("expected ownership validation to fail with different secret")
	}
}

func TestValidateOwnership_InvalidPublicID(t *testing.T) {
	if ValidateOwnership(testSecret, testOrgID, "not-a-valid-id") {
		t.Error("expected ownership validation to fail for invalid public ID")
	}
}
