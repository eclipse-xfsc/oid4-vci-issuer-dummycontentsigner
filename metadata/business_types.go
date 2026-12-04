package metadata

import (
	"encoding/json"
	"github.com/eclipse-xfsc/oid4-vci-vp-library/model/credential"
)

// These are extensible CR01 reference configurations, not a Gaia-X attestation
// or an assertion that the principal approved a particular business schema.
var BusinessCredentialTypes = []string{"ComplianceCredential", "MembershipCredential", "ParticipantCredential", "ServiceOfferingCredential"}

func IsBusinessType(id string) bool {
	for _, value := range BusinessCredentialTypes {
		if id == value {
			return true
		}
	}
	return false
}

func businessConfiguration(id string) credential.CredentialConfiguration {
	var result credential.CredentialConfiguration
	encoded, _ := json.Marshal(BaseRegistration.Issuer.CredentialConfigurationsSupported[CredentialIdentifier])
	_ = json.Unmarshal(encoded, &result)
	result.CredentialDefinition = &credential.CredentialDefinition{
		Context: []string{"https://www.w3.org/2018/credentials/v1", "https://schema.org"},
		Type:    []string{"VerifiableCredential", id},
	}
	result.CredentialMetadata = &credential.CredentialMetadata{Display: []credential.LocalizedCredential{
		{Name: id, Locale: "en-US"}, {Name: id, Locale: "de-DE"}, {Name: id, Locale: "fr-FR"},
	}}
	result.Schema = map[string]interface{}{"x-ocm-issuance-options": 1,
		"data": map[string]interface{}{"$schema": "https://json-schema.org/draft/2020-12/schema", "title": id,
			"type": "object", "additionalProperties": true}}
	return result
}
