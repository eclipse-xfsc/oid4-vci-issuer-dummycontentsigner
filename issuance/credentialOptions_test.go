package issuance

import (
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/metadata"
	"testing"
	"time"
)

func TestBusinessCredentialsPreserveTypeClaimsTargetAndValidity(t *testing.T) {
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	for _, kind := range metadata.BusinessCredentialTypes {
		payload := map[string]interface{}{"name": "Synthetic CR01 fixture", "_ocmIssuance": map[string]interface{}{
			"targetDid": "did:web:recipient.example", "validFrom": "2026-12-03T00:00:00Z", "validUntil": "2027-01-02T00:00:00Z"}}
		vc, err := prepareCredential(payload, kind, now)
		if err != nil {
			t.Fatal(err)
		}
		if vc["type"].([]string)[1] != kind || vc["expirationDate"] != "2027-01-02T00:00:00Z" {
			t.Fatalf("type/window lost: %v", kind)
		}
		claims := vc["credentialSubject"].(map[string]interface{})
		if claims["id"] != "did:web:recipient.example" || claims["name"] != "Synthetic CR01 fixture" {
			t.Fatal("subject fields lost")
		}
		if _, present := claims["_ocmIssuance"]; present {
			t.Fatal("transport options leaked into claims")
		}
		if _, changed := payload["id"]; changed {
			t.Fatal("caller payload mutated")
		}
		payload["_ocmIssuance"].(map[string]interface{})["validUntil"] = "2026-12-01T00:00:00Z"
		if _, err := prepareCredential(payload, kind, now); err == nil {
			t.Fatal("accepted expired validity")
		}
	}
	if _, err := prepareCredential(map[string]interface{}{}, "UnknownCredential", now); err == nil {
		t.Fatal("unknown type became a demo credential")
	}
}
