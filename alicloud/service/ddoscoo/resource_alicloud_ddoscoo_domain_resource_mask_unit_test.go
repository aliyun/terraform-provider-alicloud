package ddoscoo

import "testing"

func TestUnitMaskDdosCooWebCertForDebug(t *testing.T) {
	request := map[string]interface{}{
		"Domain": "example.com",
		"Key":    "WEB-CERT-PRIVATE-KEY",
		"Cert":   "WEB-CERT-CHAIN",
	}

	masked := maskDdosCooWebCertForDebug(request)

	if masked["Domain"] != "example.com" {
		t.Fatalf("public fields must survive masking: %v", masked)
	}
	if masked["Key"] != "***" {
		t.Fatalf("web cert private key must be masked, got %v", masked["Key"])
	}
	if masked["Cert"] != "***" {
		t.Fatalf("web cert chain must be masked, got %v", masked["Cert"])
	}
	if request["Key"] != "WEB-CERT-PRIVATE-KEY" || request["Cert"] != "WEB-CERT-CHAIN" {
		t.Fatalf("the original request must not be mutated: %v", request)
	}

	// A request carrying only the private key masks just that key.
	keyOnly := map[string]interface{}{"Domain": "example.com", "Key": "WEB-CERT-PRIVATE-KEY"}
	if got := maskDdosCooWebCertForDebug(keyOnly); got["Key"] != "***" {
		t.Fatalf("private-key-only request must mask the key, got %v", got["Key"])
	}

	// A request without cert material passes through untouched.
	plain := map[string]interface{}{"Domain": "example.com"}
	if got := maskDdosCooWebCertForDebug(plain); got["Domain"] != "example.com" {
		t.Fatalf("request without cert material must pass through: %v", got)
	}
	// nil must not panic and stays nil.
	if got := maskDdosCooWebCertForDebug(nil); got != nil {
		t.Fatalf("nil request must stay nil, got %v", got)
	}
}
