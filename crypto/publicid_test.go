package crypto

import (
	"regexp"
	"strings"
	"testing"
)

var (
	testSecret    = []byte("test-server-secret-256-bit-key!!")
	testOrgID     = "0198f3a1-7b42-7c91-a81c-123456789abc"
	altSecret     = []byte("different-secret-key-for-testing!")
	altOrgID      = "0198f3a1-9999-7c91-a81c-999999999999"
	base62Pattern = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	uuidPattern   = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// --- GenerateFingerprint ---

func TestGenerateFingerprint_Deterministic(t *testing.T) {
	fp1 := GenerateFingerprint(testSecret, testOrgID)
	fp2 := GenerateFingerprint(testSecret, testOrgID)
	if fp1 != fp2 {
		t.Errorf("expected deterministic output, got %q and %q", fp1, fp2)
	}
}

func TestGenerateFingerprint_DifferentOrgs(t *testing.T) {
	fp1 := GenerateFingerprint(testSecret, testOrgID)
	fp2 := GenerateFingerprint(testSecret, altOrgID)
	if fp1 == fp2 {
		t.Error("expected different fingerprints for different orgs")
	}
}

func TestGenerateFingerprint_DifferentSecrets(t *testing.T) {
	fp1 := GenerateFingerprint(testSecret, testOrgID)
	fp2 := GenerateFingerprint(altSecret, testOrgID)
	if fp1 == fp2 {
		t.Error("expected different fingerprints for different secrets")
	}
}

func TestGenerateFingerprint_Length(t *testing.T) {
	fp := GenerateFingerprint(testSecret, testOrgID)
	if len(fp) != FingerprintLength {
		t.Errorf("expected length %d, got %d", FingerprintLength, len(fp))
	}
}

func TestGenerateFingerprint_Base62Only(t *testing.T) {
	fp := GenerateFingerprint(testSecret, testOrgID)
	if !base62Pattern.MatchString(fp) {
		t.Errorf("fingerprint contains non-base62 characters: %q", fp)
	}
}

// --- GeneratePublicID ---

func TestGeneratePublicID_Format(t *testing.T) {
	id, err := GeneratePublicID(testSecret, testOrgID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(id) != PublicIDMinLength {
		t.Errorf("expected length %d, got %d for %q", PublicIDMinLength, len(id), id)
	}
	// Fingerprint portion should be base62
	if !base62Pattern.MatchString(id[:FingerprintLength]) {
		t.Errorf("fingerprint portion is not base62: %q", id[:FingerprintLength])
	}
	// UUID portion should match UUID format
	uuidPart := id[FingerprintLength+1:]
	if !uuidPattern.MatchString(uuidPart) {
		t.Errorf("UUID portion does not match UUID format: %q", uuidPart)
	}
}

func TestGeneratePublicID_ContainsFingerprint(t *testing.T) {
	id, err := GeneratePublicID(testSecret, testOrgID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := GenerateFingerprint(testSecret, testOrgID)
	if !strings.HasPrefix(id, expected+"-") {
		t.Errorf("public ID %q does not start with fingerprint %q", id, expected)
	}
}

func TestMustGeneratePublicID_DoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()
	id := MustGeneratePublicID(testSecret, testOrgID)
	if len(id) != PublicIDMinLength {
		t.Errorf("expected length %d, got %d", PublicIDMinLength, len(id))
	}
}

// --- ExtractFingerprint ---

func TestExtractFingerprint_Valid(t *testing.T) {
	id := MustGeneratePublicID(testSecret, testOrgID)
	fp, err := ExtractFingerprint(id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := GenerateFingerprint(testSecret, testOrgID)
	if fp != expected {
		t.Errorf("expected %q, got %q", expected, fp)
	}
}

func TestExtractFingerprint_TooShort(t *testing.T) {
	_, err := ExtractFingerprint("short")
	if err == nil {
		t.Error("expected error for short input")
	}
}

// --- ExtractUUID ---

func TestExtractUUID_Valid(t *testing.T) {
	id := MustGeneratePublicID(testSecret, testOrgID)
	uuid, err := ExtractUUID(id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !uuidPattern.MatchString(uuid) {
		t.Errorf("extracted UUID does not match format: %q", uuid)
	}
}

func TestExtractUUID_TooShort(t *testing.T) {
	_, err := ExtractUUID("short")
	if err == nil {
		t.Error("expected error for short input")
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

func TestValidateOwnership_InvalidPublicID(t *testing.T) {
	if ValidateOwnership(testSecret, testOrgID, "not-a-valid-id") {
		t.Error("expected ownership validation to fail for invalid public ID")
	}
}
