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
		"Functions":   `[{"functionArgs":[{"argName":"key1","argValue":"PRIMARY-AUTH-KEY"},{"argName":"key2","argValue":"BACKUP-AUTH-KEY"},{"argName":"pkey","argValue":"PRIVATE-CERT-KEY"},{"argName":"dkey","argValue":"PRIVATE-CERT-KEY-2"},{"argName":"timeout","argValue":"3000"}],"functionName":"reqeust_auth"}]`,
	}

	masked := maskCdnDomainConfigFunctionsForDebug(request)

	if masked["RegionId"] != "cn-hangzhou" || masked["DomainNames"] != "example.com" {
		t.Fatalf("public request fields must survive masking: %v", masked)
	}
	for _, secret := range []string{"PRIMARY-AUTH-KEY", "BACKUP-AUTH-KEY", "PRIVATE-CERT-KEY", "PRIVATE-CERT-KEY-2"} {
		if strings.Contains(masked["Functions"].(string), secret) {
			t.Fatalf("masked Functions leaked secret %q: %s", secret, masked["Functions"])
		}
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
		"pkey":    "***",
		"dkey":    "***",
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
							map[string]interface{}{"ArgName": "pkey", "ArgValue": "RESPONSE-PRIVATE-CERT-KEY"},
							map[string]interface{}{"ArgName": "dkey", "ArgValue": "RESPONSE-PRIVATE-CERT-KEY-2"},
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
	for _, secret := range []string{"RESPONSE-PRIMARY-AUTH-KEY", "RESPONSE-BACKUP-AUTH-KEY", "RESPONSE-PRIVATE-CERT-KEY", "RESPONSE-PRIVATE-CERT-KEY-2"} {
		if strings.Contains(out, secret) {
			t.Fatalf("masked response leaked secret %q: %s", secret, out)
		}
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
	if byName["key1"] != "***" || byName["key2"] != "***" || byName["pkey"] != "***" || byName["dkey"] != "***" {
		t.Fatalf("auth and certificate key arg values must be masked, got %v", byName)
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

func TestUnitCreateCdnDomainConfigMasksCertificateKeysInDebug(t *testing.T) {
	secrets := map[string]string{
		"pkey": "PRIVATE-CERT-KEY",
		"dkey": "PRIVATE-CERT-KEY-2",
		"key1": "LEGACY-PRIMARY-SECRET",
	}
	args := []interface{}{
		map[string]interface{}{"ArgName": "pkey", "ArgValue": secrets["pkey"]},
		map[string]interface{}{"ArgName": "dkey", "ArgValue": secrets["dkey"]},
		map[string]interface{}{"ArgName": "key1", "ArgValue": secrets["key1"]},
		map[string]interface{}{"ArgName": "timeout", "ArgValue": "3000"},
	}
	config := map[string]interface{}{
		"DomainName":   "example.com",
		"FunctionName": "aliauth",
		"ConfigId":     "123",
		"Status":       "success",
		"FunctionArgs": map[string]interface{}{"FunctionArg": args},
	}
	batchResponse := map[string]interface{}{
		"RequestId": "PUBLIC-REQUEST-ID",
		"DomainConfigList": map[string]interface{}{
			"DomainConfigModel": []interface{}{config},
		},
	}
	describeResponse := map[string]interface{}{
		"RequestId": "PUBLIC-REQUEST-ID",
		"DomainConfigs": map[string]interface{}{
			"DomainConfig": []interface{}{config},
		},
	}

	patches := gomonkey.ApplyMethod(
		reflect.TypeOf(&client.Client{}),
		"DoRequest",
		func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string,
			_ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions,
		) (map[string]interface{}, error) {
			switch *action {
			case "BatchSetCdnDomainConfig":
				return batchResponse, nil
			case "DescribeCdnDomainConfigs":
				return describeResponse, nil
			default:
				t.Fatalf("unexpected API action %q", *action)
				return nil, nil
			}
		},
	)
	defer patches.Reset()
	waitPatches := gomonkey.ApplyMethod(
		reflect.TypeOf(&CdnService{}),
		"WaitForCdnDomain",
		func(_ *CdnService, _ string, _ Status, _ int) error { return nil },
	)
	defer waitPatches.Reset()

	t.Setenv("DEBUG", "terraform")
	var debugOutput bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&debugOutput)
	defer log.SetOutput(originalOutput)

	d := schema.TestResourceDataRaw(t, resourceAliCloudCdnDomainConfig().Schema, map[string]interface{}{
		"domain_name":   "example.com",
		"function_name": "aliauth",
		"function_args": []interface{}{
			map[string]interface{}{"arg_name": "pkey", "arg_value": secrets["pkey"]},
			map[string]interface{}{"arg_name": "dkey", "arg_value": secrets["dkey"]},
			map[string]interface{}{"arg_name": "key1", "arg_value": secrets["key1"]},
			map[string]interface{}{"arg_name": "timeout", "arg_value": "3000"},
		},
	})
	if err := resourceAliCloudCdnDomainConfigCreate(d, testUnitCdnServiceMockMeta(t)); err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}
	if d.Id() != "example.com:aliauth:123" {
		t.Fatalf("Create ID = %q, want example.com:aliauth:123", d.Id())
	}

	logged := debugOutput.String()
	for name, secret := range secrets {
		if strings.Contains(logged, secret) {
			t.Fatalf("Create debug log leaked the %s value", name)
		}
	}
	for _, publicValue := range []string{"BatchSetCdnDomainConfig", "PUBLIC-REQUEST-ID", "example.com", "aliauth", "pkey", "dkey", "timeout", "3000"} {
		if !strings.Contains(logged, publicValue) {
			t.Fatalf("Create debug log omitted public value %q", publicValue)
		}
	}

	returned := d.Get("function_args").(*schema.Set).List()
	if len(returned) != 2 {
		t.Fatalf("returned function args count = %d, want key1 and timeout only", len(returned))
	}
	byName := map[string]interface{}{}
	for _, raw := range returned {
		entry := raw.(map[string]interface{})
		byName[entry["arg_name"].(string)] = entry["arg_value"]
	}
	if byName["key1"] != secrets["key1"] || byName["timeout"] != "3000" {
		t.Fatalf("debug masking changed returned public configuration: %v", byName)
	}
	for _, filtered := range []string{"pkey", "dkey"} {
		if _, ok := byName[filtered]; ok {
			t.Fatalf("sensitive certificate key %s must not be stored in state", filtered)
		}
	}
}

func TestUnitUpdateCdnDomainConfigMasksCertificateKeysInDebug(t *testing.T) {
	secrets := map[string]string{
		"pkey": "PRIVATE-CERT-KEY",
		"dkey": "PRIVATE-CERT-KEY-2",
		"key1": "LEGACY-PRIMARY-SECRET",
	}
	args := []interface{}{
		map[string]interface{}{"ArgName": "pkey", "ArgValue": secrets["pkey"]},
		map[string]interface{}{"ArgName": "dkey", "ArgValue": secrets["dkey"]},
		map[string]interface{}{"ArgName": "key1", "ArgValue": secrets["key1"]},
		map[string]interface{}{"ArgName": "timeout", "ArgValue": "3000"},
	}
	config := map[string]interface{}{
		"DomainName":   "example.com",
		"FunctionName": "aliauth",
		"ConfigId":     "123",
		"Status":       "success",
		"FunctionArgs": map[string]interface{}{"FunctionArg": args},
	}
	batchResponse := map[string]interface{}{
		"RequestId": "PUBLIC-REQUEST-ID",
		"DomainConfigList": map[string]interface{}{
			"DomainConfigModel": []interface{}{config},
		},
	}
	describeResponse := map[string]interface{}{
		"RequestId": "PUBLIC-REQUEST-ID",
		"DomainConfigs": map[string]interface{}{
			"DomainConfig": []interface{}{config},
		},
	}

	patches := gomonkey.ApplyMethod(
		reflect.TypeOf(&client.Client{}),
		"DoRequest",
		func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string,
			_ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions,
		) (map[string]interface{}, error) {
			switch *action {
			case "BatchSetCdnDomainConfig":
				return batchResponse, nil
			case "DescribeCdnDomainConfigs":
				return describeResponse, nil
			default:
				t.Fatalf("unexpected API action %q", *action)
				return nil, nil
			}
		},
	)
	defer patches.Reset()
	waitPatches := gomonkey.ApplyMethod(
		reflect.TypeOf(&CdnService{}),
		"WaitForCdnDomain",
		func(_ *CdnService, _ string, _ Status, _ int) error { return nil },
	)
	defer waitPatches.Reset()

	t.Setenv("DEBUG", "terraform")
	var debugOutput bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&debugOutput)
	defer log.SetOutput(originalOutput)

	d := schema.TestResourceDataRaw(t, resourceAliCloudCdnDomainConfig().Schema, map[string]interface{}{
		"domain_name":   "example.com",
		"function_name": "aliauth",
		"function_args": []interface{}{
			map[string]interface{}{"arg_name": "pkey", "arg_value": secrets["pkey"]},
			map[string]interface{}{"arg_name": "dkey", "arg_value": secrets["dkey"]},
			map[string]interface{}{"arg_name": "key1", "arg_value": secrets["key1"]},
			map[string]interface{}{"arg_name": "timeout", "arg_value": "3000"},
		},
	})
	d.SetId("example.com:aliauth:123")
	if err := resourceAliCloudCdnDomainConfigUpdate(d, testUnitCdnServiceMockMeta(t)); err != nil {
		t.Fatalf("Update returned an error: %v", err)
	}

	logged := debugOutput.String()
	for name, secret := range secrets {
		if strings.Contains(logged, secret) {
			t.Fatalf("Update debug log leaked the %s value", name)
		}
	}
	for _, publicValue := range []string{"BatchSetCdnDomainConfig", "PUBLIC-REQUEST-ID", "example.com", "aliauth", "pkey", "dkey", "timeout", "3000"} {
		if !strings.Contains(logged, publicValue) {
			t.Fatalf("Update debug log omitted public value %q", publicValue)
		}
	}

	returned := d.Get("function_args").(*schema.Set).List()
	if len(returned) != 2 {
		t.Fatalf("returned function args count = %d, want key1 and timeout only", len(returned))
	}
	byName := map[string]interface{}{}
	for _, raw := range returned {
		entry := raw.(map[string]interface{})
		byName[entry["arg_name"].(string)] = entry["arg_value"]
	}
	if byName["key1"] != secrets["key1"] || byName["timeout"] != "3000" {
		t.Fatalf("debug masking changed returned public configuration: %v", byName)
	}
	for _, filtered := range []string{"pkey", "dkey"} {
		if _, ok := byName[filtered]; ok {
			t.Fatalf("sensitive certificate key %s must not be stored in state", filtered)
		}
	}
}
