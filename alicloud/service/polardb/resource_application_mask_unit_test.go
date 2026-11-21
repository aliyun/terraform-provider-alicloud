package polardb

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUnitMaskPolarDBApplicationParametersForDebug(t *testing.T) {
	request := map[string]interface{}{
		"ApplicationId": "ap-public-id",
		"Parameters":    `[{"ParameterName":"private_network_password","ParameterValue":"PARAMETER-SECRET-VALUE"},{"ParameterName":"thread_pool_size","ParameterValue":"64"}]`,
	}

	// parameter_value is schema-Sensitive for every entry, so the whole
	// value slot is masked at the call site; parameter names stay legible.
	masked := maskPolarDBApplicationParametersForDebug(request)

	if masked["ApplicationId"] != "ap-public-id" {
		t.Fatalf("public request fields must survive masking: %v", masked)
	}
	maskedFunctions, ok := masked["Parameters"].(string)
	if !ok {
		t.Fatalf("masked Parameters must stay a JSON string, got %T", masked["Parameters"])
	}
	if strings.Contains(maskedFunctions, "PARAMETER-SECRET-VALUE") {
		t.Fatalf("masked Parameters leaked the parameter value: %s", maskedFunctions)
	}
	if !strings.Contains(maskedFunctions, "thread_pool_size") {
		t.Fatalf("parameter names must survive masking: %s", maskedFunctions)
	}
	if strings.Contains(maskedFunctions, "\"64\"") {
		t.Fatalf("every ParameterValue is schema-Sensitive and must be masked: %s", maskedFunctions)
	}
	if request["Parameters"].(string) == maskedFunctions {
		t.Fatal("the original request must not be returned unmasked")
	}

	var parameters []interface{}
	if err := json.Unmarshal([]byte(maskedFunctions), &parameters); err != nil {
		t.Fatalf("masked Parameters must stay valid JSON: %v", err)
	}
	byName := map[string]interface{}{}
	for _, parameter := range parameters {
		entry := parameter.(map[string]interface{})
		byName[entry["ParameterName"].(string)] = entry["ParameterValue"]
	}
	if byName["private_network_password"] != "***" {
		t.Fatalf("ParameterValue must be masked, got %v", byName["private_network_password"])
	}
	if byName["thread_pool_size"] != "***" {
		t.Fatalf("schema-Sensitive ParameterValue must be masked regardless of name, got %v", byName["thread_pool_size"])
	}

	// A request without a Parameters payload passes through untouched.
	plain := map[string]interface{}{"ApplicationId": "ap-public-id"}
	if got := maskPolarDBApplicationParametersForDebug(plain); len(got) != 1 {
		t.Fatalf("request without Parameters must pass through: %v", got)
	}
	// An unparseable Parameters payload is masked whole rather than printed.
	broken := map[string]interface{}{"ApplicationId": "ap-public-id", "Parameters": "not-json{"}
	if got := maskPolarDBApplicationParametersForDebug(broken); got["Parameters"] != "***" {
		t.Fatalf("unparseable Parameters must be masked whole, got %v", got["Parameters"])
	}
	// nil must not panic and stays nil.
	if got := maskPolarDBApplicationParametersForDebug(nil); got != nil {
		t.Fatalf("nil request must stay nil, got %v", got)
	}
}
