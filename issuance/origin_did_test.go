package issuance

import "testing"

func TestOriginToDIDWebPreservesIndependentPort(t *testing.T) {
	for origin, expected := range map[string]string{
		"https://issuer.example": "did:web:issuer.example",
		"https://issuer.example:8443": "did:web:issuer.example%3A8443",
		"http://localhost:8080": "did:web:localhost%3A8080",
	} {
		actual, err := originToDIDWeb(origin)
		if err != nil || actual != expected { t.Fatalf("%s: %q, %v; want %q", origin, actual, err, expected) }
	}
}
