package crypto

import (
	"strings"
	"testing"
)

func TestExternalIDAndEncryptRoundTrip(t *testing.T) {
	t.Setenv("INFRAVIEW_MASTER_KEY", "test-master-key-at-least-32-characters-long")

	extID, err := GenerateExternalID()
	if err != nil {
		t.Fatalf("GenerateExternalID failed: %v", err)
	}
	if !strings.HasPrefix(extID, "iv-") || len(extID) < 20 {
		t.Fatalf("unexpected ExternalID format: %q", extID)
	}

	enc, err := EncryptSecret(extID)
	if err != nil {
		t.Fatalf("EncryptSecret failed: %v", err)
	}
	dec, err := DecryptSecret(enc)
	if err != nil {
		t.Fatalf("DecryptSecret failed: %v", err)
	}
	if dec != extID {
		t.Fatalf("round-trip mismatch: got %q want %q", dec, extID)
	}
}

func TestEncryptDecryptFailsWithoutMasterKey(t *testing.T) {
	t.Setenv("INFRAVIEW_MASTER_KEY", "")
	if _, err := EncryptSecret("secret"); err == nil {
		t.Fatal("expected EncryptSecret to fail when INFRAVIEW_MASTER_KEY is empty")
	}

	t.Setenv("INFRAVIEW_MASTER_KEY", "too-short")
	if _, err := DecryptSecret("AAAA"); err == nil {
		t.Fatal("expected DecryptSecret to fail when INFRAVIEW_MASTER_KEY is < 32 chars")
	}
}
