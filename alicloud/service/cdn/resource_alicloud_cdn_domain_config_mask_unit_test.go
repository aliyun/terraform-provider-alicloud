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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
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

func TestUnitDescribeCdnDomainConfigMasksAliAuthSecretsInDebugLog(t *testing.T) {
	const primary = "ALIAUTH-PRIMARY-SECRET"
	const backup = "ALIAUTH-BACKUP-SECRET"

	response := map[string]interface{}{
		"DomainConfigs": map[string]interface{}{
			"DomainConfig": []interface{}{
				map[string]interface{}{
					"FunctionName": "aliauth",
					"FunctionArgs": map[string]interface{}{
						"FunctionArg": []interface{}{
							map[string]interface{}{"ArgName": "auth_key1", "ArgValue": primary},
							map[string]interface{}{"ArgName": "auth_key2", "ArgValue": backup},
							map[string]interface{}{"ArgName": "auth_type", "ArgValue": "no_auth"},
						},
					},
				},
			},
		},
	}

	patches := gomonkey.ApplyMethod(
		reflect.TypeOf(&connectivity.AliyunClient{}),
		"RpcPost",
		func(_ *connectivity.AliyunClient, product, version, action string, _, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			if product != "Cdn" || version != "2018-05-10" || action != "DescribeCdnDomainConfigs" {
				t.Errorf("unexpected RPC: %s %s %s", product, version, action)
			}
			if body["DomainName"] != "example.com" || body["FunctionNames"] != "aliauth" {
				t.Errorf("unexpected request: %v", body)
			}
			return response, nil
		},
	)
	t.Cleanup(patches.Reset)

	var buffer bytes.Buffer
	previousWriter := log.Writer()
	log.SetOutput(&buffer)
	t.Cleanup(func() { log.SetOutput(previousWriter) })
	t.Setenv("DEBUG", "terraform")

	client := &connectivity.AliyunClient{RegionId: "cn-hangzhou"}
	got, err := NewCdnService(client).DescribeCdnDomainConfig("example.com:aliauth")
	if err != nil {
		t.Fatalf("DescribeCdnDomainConfig failed: %v", err)
	}
	config, ok := got.(map[string]interface{})
	if !ok {
		t.Fatalf("DescribeCdnDomainConfig returned %T", got)
	}
	args := config["FunctionArgs"].(map[string]interface{})["FunctionArg"].([]interface{})
	if args[0].(map[string]interface{})["ArgValue"] != primary || args[1].(map[string]interface{})["ArgValue"] != backup {
		t.Fatal("debug masking mutated the service response")
	}

	output := buffer.String()
	if !strings.Contains(output, "DescribeCdnDomainConfigs") || !strings.Contains(output, "no_auth") {
		t.Fatal("debug output did not preserve the call and public configuration")
	}
	for _, secret := range []string{primary, backup} {
		if strings.Contains(output, secret) {
			t.Fatalf("debug log leaked %q", secret)
		}
	}
	if strings.Count(output, "***") < 2 {
		t.Fatal("debug output did not contain both auth-key masks")
	}
}
