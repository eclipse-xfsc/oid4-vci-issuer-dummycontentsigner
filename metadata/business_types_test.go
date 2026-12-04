package metadata

import (
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/tenant"
	"testing"
)

func TestBusinessConfigurationsPreserveTypesAndDoNotMutateDemo(t *testing.T) {
	result := BuildRegistration(tenant.Config{TenantID: "fixture"})
	for _, id := range BusinessCredentialTypes {
		value := result.Issuer.CredentialConfigurationsSupported[id]
		if value.Format != "ldp_vc" || value.Subject != "issuer.dummycontentsigner" {
			t.Fatalf("missing issuer binding for %s", id)
		}
		if value.CredentialDefinition == nil || len(value.CredentialDefinition.Type) != 2 || value.CredentialDefinition.Type[1] != id {
			t.Fatalf("wrong native credential type for %s", id)
		}
		if value.Schema["x-ocm-issuance-options"] != 1 {
			t.Fatalf("missing options capability for %s", id)
		}
	}
	if len(BaseRegistration.Issuer.CredentialConfigurationsSupported) != 2 {
		t.Fatal("mutated base registration")
	}
	if _, exists := BaseRegistration.Issuer.CredentialConfigurationsSupported[CredentialIdentifier].Schema["x-ocm-issuance-options"]; exists {
		t.Fatal("mutated base schema")
	}
}
