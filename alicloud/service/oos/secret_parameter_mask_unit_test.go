package oos

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUnitMaskOosSecretParameterForDebug(t *testing.T) {
	request := map[string]interface{}{
		"Name":  "my-secret",
		"Type":  "Secret",
		"Value": "SECRET-PARAMETER-PLAINTEXT",
		"KeyId": "public-kms-key-id",
	}
	response := map[string]interface{}{
		"Parameter": map[string]interface{}{
			"Name":  "my-secret",
			"Value": "SECRET-PARAMETER-PLAINTEXT",
			"KeyId": "public-kms-key-id",
		},
		"RequestId": "PUBLIC-REQUEST-ID",
	}

	maskedRequest, ok := maskOosSecretParameterForDebug(request).(map[string]interface{})
	if !ok {
		t.Fatalf("masked request must stay a map, got %T", maskedRequest)
	}
	if maskedRequest["Value"] != "***" {
		t.Fatalf("request Value must be masked, got %v", maskedRequest["Value"])
	}
	if maskedRequest["Name"] != "my-secret" || maskedRequest["KeyId"] != "public-kms-key-id" {
		t.Fatalf("public request fields must survive masking: %v", maskedRequest)
	}
	if request["Value"] != "SECRET-PARAMETER-PLAINTEXT" {
		t.Fatalf("the original request must not be mutated: %v", request)
	}

	encoded, err := json.Marshal(maskOosSecretParameterForDebug(response))
	if err != nil {
		t.Fatalf("marshal masked response: %v", err)
	}
	out := string(encoded)
	if strings.Contains(out, "SECRET-PARAMETER-PLAINTEXT") {
		t.Fatalf("masked response leaked the secret plaintext: %s", out)
	}
	if !strings.Contains(out, "PUBLIC-REQUEST-ID") || !strings.Contains(out, "public-kms-key-id") {
		t.Fatalf("public response fields must survive masking: %s", out)
	}

	// The GetSecretParameter response nests Parameter one level down and
	// carries the decrypted plaintext in Value.
	nested := map[string]interface{}{
		"Parameter": map[string]interface{}{"Value": "SECRET-PARAMETER-PLAINTEXT"},
	}
	maskedNested, err := json.Marshal(maskOosSecretParameterForDebug(nested))
	if err != nil {
		t.Fatalf("marshal nested masked value: %v", err)
	}
	if strings.Contains(string(maskedNested), "SECRET-PARAMETER-PLAINTEXT") {
		t.Fatalf("nested Value must be masked: %s", maskedNested)
	}

	// nil map stays nil; scalar values pass through.
	if got := maskOosSecretParameterForDebug(map[string]interface{}(nil)); got != nil {
		t.Fatalf("nil map must stay nil, got %v", got)
	}
	if got := maskOosSecretParameterForDebug("plain"); got != "plain" {
		t.Fatalf("scalar values must pass through, got %v", got)
	}
}
