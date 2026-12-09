package crypto

import (
	"strings"
	"testing"
)

func TestExternalIDAndEncryptRoundTrip(t *testing.T) {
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
