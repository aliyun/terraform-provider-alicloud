package cdn

import (
	"bytes"
	"encoding/json"
	"log"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitCdnDomainConfigUpdateStateConfUsesUpdateTimeout(t *testing.T) {
	r := resourceAliCloudCdnDomainConfig()
	r.Timeouts = &schema.ResourceTimeout{
		Create: schema.DefaultTimeout(17 * time.Second),
		Update: schema.DefaultTimeout(7 * time.Second),
	}
	d := r.Data(nil)

	stateConf := buildCdnDomainConfigUpdateStateConf(d, nil)
	if stateConf.Timeout != 7*time.Second {
		t.Fatalf("Update state wait timeout = %s, want %s", stateConf.Timeout, 7*time.Second)
	}
}

func TestUnitMaskCdnDomainConfigFunctionsForDebug(t *testing.T) {
	request := map[string]interface{}{
		"RegionId":    "cn-hangzhou",
		"DomainNames": "example.com",
		"Functions":   `[{"functionArgs":[{"argName":"key1","argValue":"PRIMARY-AUTH-KEY"},{"argName":"key2","argValue":"BACKUP-AUTH-KEY"},{"argName":"timeout","argValue":"3000"}],"functionName":"reqeust_auth"}]`,
	}

	masked := maskCdnDomainConfigFunctionsForDebug(request)

	if masked["RegionId"] != "cn-hangzhou" || masked["DomainNames"] != "example.com" {
		t.Fatalf("public request fields must survive masking: %v", masked)
	}
	if strings.Contains(masked["Functions"].(string), "PRIMARY-AUTH-KEY") || strings.Contains(masked["Functions"].(string), "BACKUP-AUTH-KEY") {
		t.Fatalf("masked Functions leaked an auth key: %s", masked["Functions"])
	}
	if request["Functions"].(string) == masked["Functions"].(string) {
		t.Fatal("the original request must not be returned unmasked")
	}

	var functions []interface{}
	if err := json.Unmarshal([]byte(masked["Functions"].(string)), &functions); err != nil {
		t.Fatalf("masked Functions must stay valid JSON: %v", err)
	}
	args := functions[0].(map[string]interface{})["functionArgs"].([]interface{})
	wantArgs := map[string]string{
		"key1":    "***",
		"key2":    "***",
		"timeout": "3000",
	}
	if len(args) != len(wantArgs) {
		t.Fatalf("arg count changed: %d, want %d", len(args), len(wantArgs))
	}
	for _, arg := range args {
		entry := arg.(map[string]interface{})
		name, _ := entry["argName"].(string)
		got, _ := entry["argValue"].(string)
		if want, ok := wantArgs[name]; !ok || want != got {
			t.Fatalf("arg %s: argValue = %q, want %q", name, got, wantArgs[name])
		}
	}

	// A request without a Functions payload passes through untouched.
	plain := map[string]interface{}{"DomainName": "example.com", "ConfigId": "123"}
	if got := maskCdnDomainConfigFunctionsForDebug(plain); got["ConfigId"] != "123" {
		t.Fatalf("request without Functions must pass through: %v", got)
	}
	// A nil request must not panic.
	if got := maskCdnDomainConfigFunctionsForDebug(nil); got != nil {
		t.Fatalf("nil request must stay nil, got %v", got)
	}
}

func TestUnitMaskCdnAuthKeysForDebug(t *testing.T) {
	// DescribeCdnDomainConfigs response shape: DomainConfig[].FunctionArgs.FunctionArg[]
	response := map[string]interface{}{
		"TotalCount": 1,
		"DomainConfigs": map[string]interface{}{
			"DomainConfig": []interface{}{
				map[string]interface{}{
					"FunctionName": "reqeust_auth",
					"FunctionArgs": map[string]interface{}{
						"FunctionArg": []interface{}{
							map[string]interface{}{"ArgName": "key1", "ArgValue": "RESPONSE-PRIMARY-AUTH-KEY"},
							map[string]interface{}{"ArgName": "key2", "ArgValue": "RESPONSE-BACKUP-AUTH-KEY"},
							map[string]interface{}{"ArgName": "timeout", "ArgValue": "3000"},
						},
					},
				},
			},
		},
	}

	masked, err := json.Marshal(maskCdnAuthKeysForDebug(response))
	if err != nil {
		t.Fatalf("marshal masked response: %v", err)
	}
	out := string(masked)
	if strings.Contains(out, "RESPONSE-PRIMARY-AUTH-KEY") || strings.Contains(out, "RESPONSE-BACKUP-AUTH-KEY") {
		t.Fatalf("masked response leaked an auth key: %s", out)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(masked, &decoded); err != nil {
		t.Fatalf("masked response must stay valid JSON: %v", err)
	}
	configs := decoded["DomainConfigs"].(map[string]interface{})["DomainConfig"].([]interface{})
	args := configs[0].(map[string]interface{})["FunctionArgs"].(map[string]interface{})["FunctionArg"].([]interface{})
	byName := map[string]interface{}{}
	for _, arg := range args {
		entry := arg.(map[string]interface{})
		byName[entry["ArgName"].(string)] = entry["ArgValue"]
	}
	if byName["key1"] != "***" || byName["key2"] != "***" {
		t.Fatalf("key1/key2 arg values must be masked, got %v", byName)
	}
	if byName["timeout"] != "3000" {
		t.Fatalf("non-key arg values must survive, got %v", byName)
	}
}

func TestUnitDescribeCdnDomainConfigMasksAuthKeysInDebug(t *testing.T) {
	secrets := map[string]string{
		"auth_key1": "ALIAUTH-PRIMARY-SECRET",
		"auth_key2": "ALIAUTH-BACKUP-SECRET",
		"key1":      "LEGACY-PRIMARY-SECRET",
		"key2":      "LEGACY-BACKUP-SECRET",
	}
	response := map[string]interface{}{
		"RequestId": "PUBLIC-REQUEST-ID",
		"DomainConfigs": map[string]interface{}{
			"DomainConfig": []interface{}{
				map[string]interface{}{
					"FunctionName": "aliauth",
					"Status":       "success",
					"FunctionArgs": map[string]interface{}{
						"FunctionArg": []interface{}{
							map[string]interface{}{"ArgName": "auth_key1", "ArgValue": secrets["auth_key1"]},
							map[string]interface{}{"ArgName": "auth_key2", "ArgValue": secrets["auth_key2"]},
							map[string]interface{}{"ArgName": "key1", "ArgValue": secrets["key1"]},
							map[string]interface{}{"ArgName": "key2", "ArgValue": secrets["key2"]},
							map[string]interface{}{"ArgName": "auth_type", "ArgValue": "no_auth"},
							map[string]interface{}{"ArgName": "timeout", "ArgValue": "3000"},
						},
					},
				},
			},
		},
	}

	var gotAction string
	var gotBody map[string]interface{}
	patches := gomonkey.ApplyMethod(
		reflect.TypeOf(&client.Client{}),
		"DoRequest",
		func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string,
			_ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions,
		) (map[string]interface{}, error) {
			gotAction = *action
			gotBody = body
			return response, nil
		},
	)
	defer patches.Reset()

	t.Setenv("DEBUG", "terraform")
	var debugOutput bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&debugOutput)
	defer log.SetOutput(originalOutput)

	object, err := NewCdnService(testUnitCdnServiceMockMeta(t)).DescribeCdnDomainConfig("example.com:aliauth")
	if err != nil {
		t.Fatalf("DescribeCdnDomainConfig returned an error: %v", err)
	}
	if gotAction != "DescribeCdnDomainConfigs" {
		t.Fatalf("action = %q, want DescribeCdnDomainConfigs", gotAction)
	}
	if gotBody["DomainName"] != "example.com" || gotBody["FunctionNames"] != "aliauth" {
		t.Fatalf("unexpected Describe request: %v", gotBody)
	}

	logged := debugOutput.String()
	for name, secret := range secrets {
		if strings.Contains(logged, secret) {
			t.Fatalf("shared Describe debug log leaked the %s value", name)
		}
	}
	for _, publicValue := range []string{"DescribeCdnDomainConfigs", "PUBLIC-REQUEST-ID", "aliauth", "no_auth", "timeout", "3000"} {
		if !strings.Contains(logged, publicValue) {
			t.Fatalf("shared Describe debug log omitted public value %q", publicValue)
		}
	}
	if strings.Count(logged, "***") < len(secrets) {
		t.Fatal("shared Describe debug log did not mask every auth-key value")
	}

	config := object.(map[string]interface{})
	args := config["FunctionArgs"].(map[string]interface{})["FunctionArg"].([]interface{})
	returned := make(map[string]interface{}, len(args))
	for _, arg := range args {
		entry := arg.(map[string]interface{})
		returned[entry["ArgName"].(string)] = entry["ArgValue"]
	}
	for name, secret := range secrets {
		if returned[name] != secret {
			t.Fatalf("debug masking changed the returned %s value", name)
		}
	}
	if returned["timeout"] != "3000" || returned["auth_type"] != "no_auth" {
		t.Fatal("debug masking changed returned public configuration")
	}
}
