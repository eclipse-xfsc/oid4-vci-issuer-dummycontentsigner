package metadata

import (
	"encoding/json"
	"log"
	"strings"
	"time"

	cloudeventprovider "github.com/eclipse-xfsc/cloud-event-provider"
	messaging "github.com/eclipse-xfsc/nats-message-library"
	"github.com/eclipse-xfsc/nats-message-library/common"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/config"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/tenant"
	"github.com/eclipse-xfsc/oid4-vci-vp-library/model/credential"
	"github.com/eclipse-xfsc/oid4-vci-vp-library/model/oauth"
	"github.com/google/uuid"
)

const (
	CredentialIdentifier  = "DeveloperCredential"
	CredentialIdentifier2 = "SDJWTCredential"
)

var vct = "SD_JWT_DEVELOPER_CREDENTIAL"

var BaseRegistration = messaging.IssuerRegistration{
	Issuer: credential.IssuerMetadata{
		CredentialResponseEncryption: &credential.CredentialResponseEncryption{
			AlgValuesSupported: []string{
				"ECDH-ES",
			},
			EncValuesSupported: []string{
				"A128GCM",
			},
			EncryptionRequired: false,
		},

		Display: []credential.LocalizedCredential{
			{
				Name:   "Example Issuer",
				Locale: "en-US",
			},
			{
				Name:   "Beispiel Issuer",
				Locale: "de-DE",
			},
		},

		CredentialConfigurationsSupported: map[string]credential.CredentialConfiguration{
			CredentialIdentifier: {
				Format: "ldp_vc",

				CryptographicBindingMethodsSupported: []string{
					"did",
				},

				CredentialSigningAlgValuesSupported: []string{
					"ES256",
				},

				CredentialDefinition: &credential.CredentialDefinition{
					Context: []string{
						"https://www.w3.org/2018/credentials/v1",
						"https://www.w3.org/2018/credentials/examples/v1",
					},
					Type: []string{
						"VerifiableCredential",
						"UniversityDegreeCredential",
					},
				},

				CredentialMetadata: &credential.CredentialMetadata{
					Display: []credential.LocalizedCredential{
						{
							Name:   "Developer Credential",
							Locale: "en-US",
							Logo: &credential.DescriptiveURL{
								URI:             "https://www.eclipse.org/eclipse.org-common/themes/solstice/public/images/logo/eclipse-foundation-grey-orange.svg",
								AlternativeText: "Eclipse Foundation Logo",
							},
							BackgroundColor: "#FFFFFF",
							TextColor:       "#000000",
						},
						{
							Name:   "Developer Credential",
							Locale: "de-DE",
							Logo: &credential.DescriptiveURL{
								URI:             "https://www.eclipse.org/eclipse.org-common/themes/solstice/public/images/logo/eclipse-foundation-grey-orange.svg",
								AlternativeText: "Eclipse Foundation Logo",
							},
							BackgroundColor: "#FFFFFF",
							TextColor:       "#000000",
						},
					},

					Claims: []oauth.Claim{
						{
							Path: []any{
								"credentialSubject",
								"given_name",
							},
						},
						{
							Path: []any{
								"credentialSubject",
								"family_name",
							},
						},
					},
				},

				ProofTypesSupported: map[credential.ProofVariant]credential.ProofType{
					credential.ProofTypeJWT: {
						ProofSigningAlgValuesSupported: []string{
							"ES256",
						},
					},
				},

				Schema: map[string]interface{}{
					"data": map[string]interface{}{
						"$schema": "https://json-schema.org/draft/2020-12/schema",
						"$id":     "https://example.com/developercredential.schema.json",
						"title":   "Developer Credential",

						"description": "Developer Credential",

						"type": "object",

						"properties": map[string]interface{}{
							"given_name": map[string]interface{}{
								"description": "Given name of the holder",
								"type":        "string",
							},
							"family_name": map[string]interface{}{
								"description": "Family name of the holder",
								"type":        "string",
							},
						},
					},

					"ui": map[string]interface{}{
						"ui:order": []string{
							"given_name",
							"family_name",
						},
					},
				},

				Subject: "issuer.dummycontentsigner",
			},

			CredentialIdentifier2: {
				Format: "dc+sd-jwt",

				CryptographicBindingMethodsSupported: []string{
					"jwk",
				},

				CredentialSigningAlgValuesSupported: []string{
					"ES256",
				},

				Vct: &vct,

				CredentialMetadata: &credential.CredentialMetadata{
					Display: []credential.LocalizedCredential{
						{
							Name:   "SDJWT Credential",
							Locale: "en-US",
							Logo: &credential.DescriptiveURL{
								URI:             "https://www.eclipse.org/eclipse.org-common/themes/solstice/public/images/logo/eclipse-foundation-grey-orange.svg",
								AlternativeText: "Eclipse Foundation Logo",
							},
							BackgroundColor: "#FFFFFF",
							TextColor:       "#000000",
						},
						{
							Name:   "SDJWT Credential",
							Locale: "de-DE",
							Logo: &credential.DescriptiveURL{
								URI:             "https://www.eclipse.org/eclipse.org-common/themes/solstice/public/images/logo/eclipse-foundation-grey-orange.svg",
								AlternativeText: "Eclipse Foundation Logo",
							},
							BackgroundColor: "#FFFFFF",
							TextColor:       "#000000",
						},
					},

					Claims: []oauth.Claim{
						{
							Path: []any{
								"given_name",
							},
						},
						{
							Path: []any{
								"family_name",
							},
						},
					},
				},

				ProofTypesSupported: map[credential.ProofVariant]credential.ProofType{
					credential.ProofTypeJWT: {
						ProofSigningAlgValuesSupported: []string{
							"ES256",
						},
					},
				},

				Schema: map[string]interface{}{
					"data": map[string]interface{}{
						"$schema": "https://json-schema.org/draft/2020-12/schema",
						"$id":     "https://example.com/sdjwtdevelopercredential.schema.json",
						"title":   "SDJWT Credential",

						"description": "SD-JWT Developer Credential",

						"type": "object",

						"properties": map[string]interface{}{
							"given_name": map[string]interface{}{
								"description": "Given name of the holder",
								"type":        "string",
							},
							"family_name": map[string]interface{}{
								"description": "Family name of the holder",
								"type":        "string",
							},
						},
					},

					"ui": map[string]interface{}{
						"ui:order": []string{
							"given_name",
							"family_name",
						},
					},
				},

				Subject: "issuer.dummycontentsigner",
			},
		},
	},
}

func BuildRegistration(
	tenantConfig tenant.Config,
) messaging.IssuerRegistration {
	registration := BaseRegistration

	// CredentialConfigurationsSupported is a map. A plain struct copy would
	// keep sharing this map with BaseRegistration and therefore leak a
	// tenant-specific VCT into subsequent tenants. Clone the map before any
	// tenant-specific modification.
	credentialConfigurations := make(
		map[string]credential.CredentialConfiguration,
		len(BaseRegistration.Issuer.CredentialConfigurationsSupported),
	)
	for id, configuration := range BaseRegistration.Issuer.CredentialConfigurationsSupported {
		credentialConfigurations[id] = configuration
	}
	registration.Issuer.CredentialConfigurationsSupported = credentialConfigurations
	for _, id := range BusinessCredentialTypes {
		credentialConfigurations[id] = businessConfiguration(id)
	}
	for id, configuration := range credentialConfigurations {
		// Clone nested schema data before adding this service's extension contract.
		var cloned credential.CredentialConfiguration
		encoded, _ := json.Marshal(configuration)
		_ = json.Unmarshal(encoded, &cloned)
		if cloned.Schema == nil {
			cloned.Schema = map[string]interface{}{}
		}
		cloned.Schema["x-ocm-issuance-options"] = 1
		credentialConfigurations[id] = cloned
	}

	registration.Request = common.Request{
		TenantId:  tenantConfig.TenantID,
		RequestId: uuid.NewString(),
	}

	registration.Issuer.CredentialIssuer =
		tenantConfig.CredentialIssuer

	registration.Issuer.AuthorizationServers =
		tenantConfig.AuthorizationServers

	registration.Issuer.CredentialEndpoint =
		tenantConfig.CredentialEndpoint

	registration.Issuer.NonceEndpoint = tenantConfig.NonceEndpoint

	configuration := registration.Issuer.CredentialConfigurationsSupported[CredentialIdentifier2]

	if tenantConfig.SchemaEndpoint != nil && strings.TrimSpace(*tenantConfig.SchemaEndpoint) != "" {
		vctURL := strings.TrimRight(*tenantConfig.SchemaEndpoint, "/") +
			"/" +
			strings.TrimLeft(vct, "/")

		configuration.Vct = &vctURL

		registration.Issuer.CredentialConfigurationsSupported[CredentialIdentifier2] = configuration
	}

	return registration
}

func Publish(
	conf config.Config,
	registry *tenant.Registry,
) {
	client, err := cloudeventprovider.New(
		cloudeventprovider.Config{
			Protocol: cloudeventprovider.ProtocolTypeNats,
			Settings: conf.Nats,
		},
		cloudeventprovider.ConnectionTypePub,
		messaging.TopicIssuerRegistration,
	)
	if err != nil {
		panic(err)
	}

	interval := time.NewTicker(30 * time.Second)
	defer interval.Stop()

	for range interval.C {
		for _, tenantConfig := range registry.List() {
			registration := BuildRegistration(tenantConfig)

			data, err := json.Marshal(registration)
			if err != nil {
				log.Printf(
					"failed to marshal registration for tenant %s: %v",
					tenantConfig.TenantID,
					err,
				)
				continue
			}

			event, err := cloudeventprovider.NewEvent(
				"test-issuer",
				messaging.EventTypeIssuerRegistration,
				data,
			)
			if err != nil {
				log.Printf(
					"failed to create registration event for tenant %s: %v",
					tenantConfig.TenantID,
					err,
				)
				continue
			}

			if err := client.Pub(event); err != nil {
				log.Printf(
					"failed to publish registration for tenant %s: %v",
					tenantConfig.TenantID,
					err,
				)
			}
		}
	}
}
