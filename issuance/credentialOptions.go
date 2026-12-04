package issuance

import (
	"errors"
	"github.com/eclipse-xfsc/oid4-vci-issuer-dummycontentsigner/metadata"
	"regexp"
	"strings"
	"time"
)

var targetDID = regexp.MustCompile(`^did:[a-z0-9]+:([A-Za-z0-9._:-]|%[0-9a-fA-F]{2})+$`)

func prepareCredential(payload map[string]interface{}, identifier string, now time.Time) (map[string]interface{}, error) {
	if identifier != metadata.CredentialIdentifier && identifier != metadata.CredentialIdentifier2 && !metadata.IsBusinessType(identifier) {
		return nil, errors.New("unsupported credential configuration")
	}
	claims := make(map[string]interface{}, len(payload))
	for key, value := range payload {
		if key != "_ocmIssuance" {
			claims[key] = value
		}
	}
	credential := map[string]interface{}{
		"context":           []string{"https://www.w3.org/2018/credentials/v1", "https://schema.org"},
		"issuanceDate":      now.UTC().Format(time.RFC3339Nano),
		"credentialSubject": claims,
		"type":              []string{"VerifiableCredential", identifier}, "format": "ldp_vc",
	}
	if identifier == metadata.CredentialIdentifier2 {
		credential["format"] = "dc+sd-jwt"
	}
	raw, present := payload["_ocmIssuance"]
	if !present && !metadata.IsBusinessType(identifier) {
		return credential, nil
	}
	options, ok := raw.(map[string]interface{})
	if !ok || len(options) != 3 {
		return nil, errors.New("target and validity options are required")
	}
	did, _ := options["targetDid"].(string)
	if len(did) > 2048 || !targetDID.MatchString(did) || strings.HasSuffix(did, ":") {
		return nil, errors.New("invalid target DID")
	}
	from, _ := options["validFrom"].(string)
	until, _ := options["validUntil"].(string)
	start, err := time.Parse(time.RFC3339Nano, from)
	if err != nil {
		return nil, errors.New("invalid validity start")
	}
	end, err := time.Parse(time.RFC3339Nano, until)
	if err != nil || !end.After(start) || !end.After(now) {
		return nil, errors.New("invalid validity end")
	}
	if existing, has := claims["id"]; has && existing != did {
		return nil, errors.New("target DID differs from subject")
	}
	claims["id"] = did
	credential["issuanceDate"] = start.UTC().Format(time.RFC3339Nano)
	credential["expirationDate"] = end.UTC().Format(time.RFC3339Nano)
	return credential, nil
}
