package ecs

// White-box unit test for alicloud_ecs_command, split out of the external
// ecs_test file resource_alicloud_ecs_command_test.go. This test calls
// unexported CRUD funcs (resourceEcsCommand Create/Read/Delete) and
// helper.String, so it must live in the internal package ecs test binary
// (mirroring disk_unit_test.go and
// resource_alicloud_ecs_activation_unit_test.go). Provider().ResourcesMap /
// sharedClientForRegion are replaced with the package-internal
// unitTestProviderResources / unitTestSharedClientForRegion copies to avoid
// importing acctest (import cycle: alicloud -> service/ecs).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAlicloudECSCommand(t *testing.T) {
	p := unitTestProviderResources()
	d, _ := schema.InternalMap(p["alicloud_ecs_command"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_ecs_command"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"command_content": "bHMK",
		"description":     "description",
		"name":            "name",
		"type":            "RunShellScript",
		"working_dir":     "/root",
		"timeout":         60,
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"Commands": map[string]interface{}{
			"Command": []interface{}{
				map[string]interface{}{
					"Name":            "name",
					"CommandContent":  "bHMK",
					"Description":     "description",
					"EnableParameter": "enable_parameter",
					"Timeout":         60,
					"Type":            "RunShellScript",
					"WorkingDir":      "/root",
					"CommandId":       "MockCommandId",
				},
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["CommandId"] = "MockCommandId"
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadDescribeEcsCommandNotFound": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"Commands": map[string]interface{}{
					"Command": []interface{}{},
				},
			}
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceEcsCommandCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceEcsCommandCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceEcsCommandCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("CreateNonRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceEcsCommandCreate(dCreate, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("MockCommandId")

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceEcsCommandDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceEcsCommandDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceEcsCommandDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadDescribeEcsCommandNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["ReadDescribeEcsCommandNotFound"]("")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceEcsCommandRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeHaVipsAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceEcsCommandRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

func TestUnitAlicloudECSCommandWorkingDirDiff(t *testing.T) {
	testCases := []struct {
		name             string
		stateWorkingDir  string
		configWorkingDir string
		setWorkingDir    bool
		wantDiff         bool
		wantRequiresNew  bool
	}{
		{
			name:            "omitted config keeps server default",
			stateWorkingDir: "/root",
		},
		{
			name:            "removed from existing resource keeps current value",
			stateWorkingDir: "/tmp",
		},
		{
			name:             "explicit empty string keeps current value",
			stateWorkingDir:  "/tmp",
			configWorkingDir: "",
			setWorkingDir:    true,
		},
		{
			name:             "explicit matching value has no diff",
			stateWorkingDir:  "/root",
			configWorkingDir: "/root",
			setWorkingDir:    true,
		},
		{
			name:             "explicit change forces new",
			stateWorkingDir:  "/root",
			configWorkingDir: "/tmp",
			setWorkingDir:    true,
			wantDiff:         true,
			wantRequiresNew:  true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := resourceEcsCommand()
			state := &sdktf.InstanceState{
				ID: "c-unit-test",
				Attributes: map[string]string{
					"command_content":   "bHMK",
					"content_encoding":  "Base64",
					"name":              "name",
					"resource_group_id": "rg-test",
					"type":              "RunShellScript",
					"enable_parameter":  "false",
					"timeout":           "60",
					"working_dir":       tc.stateWorkingDir,
				},
			}
			config := map[string]interface{}{
				"command_content":   "bHMK",
				"content_encoding":  "Base64",
				"name":              "name",
				"resource_group_id": "rg-test",
				"type":              "RunShellScript",
			}
			if tc.setWorkingDir {
				config["working_dir"] = tc.configWorkingDir
			}
			diff, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatalf("diff: %s", err)
			}
			var attribute *sdktf.ResourceAttrDiff
			ok := false
			if diff != nil {
				attribute, ok = diff.Attributes["working_dir"]
			}
			if ok != tc.wantDiff {
				t.Fatalf("working_dir in diff = %t, want %t (diff: %#v)", ok, tc.wantDiff, diff)
			}
			if !tc.wantDiff {
				return
			}
			if attribute == nil {
				t.Fatalf("working_dir diff attribute is nil")
			}
			if attribute.New != tc.configWorkingDir {
				t.Fatalf("working_dir new value = %q, want %q", attribute.New, tc.configWorkingDir)
			}
			if attribute.RequiresNew != tc.wantRequiresNew {
				t.Fatalf("working_dir RequiresNew = %t, want %t", attribute.RequiresNew, tc.wantRequiresNew)
			}
		})
	}
}

func TestUnitAlicloudECSCommandStateUpgradeV0(t *testing.T) {
	r := resourceEcsCommand()
	if r.SchemaVersion != 1 {
		t.Fatalf("SchemaVersion = %d, want 1", r.SchemaVersion)
	}
	if len(r.StateUpgraders) != 1 || r.StateUpgraders[0].Version != 0 {
		t.Fatalf("StateUpgraders = %#v, want one version-0 upgrader", r.StateUpgraders)
	}
	for _, tc := range []struct {
		name  string
		set   bool
		value interface{}
	}{
		{name: "missing"},
		{name: "nil", set: true, value: nil},
		{name: "empty", set: true, value: ""},
		{name: "existing", set: true, value: "Base64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rawState := map[string]interface{}{"id": "c-legacy", "command_content": "bHMK"}
			if tc.set {
				rawState["content_encoding"] = tc.value
			}
			upgraded, err := resourceEcsCommandStateUpgradeV0(context.Background(), rawState, nil)
			if err != nil {
				t.Fatalf("upgrade: %s", err)
			}
			if upgraded["content_encoding"] != "Base64" {
				t.Fatalf("content_encoding = %#v, want Base64", upgraded["content_encoding"])
			}
			if upgraded["command_content"] != "bHMK" {
				t.Fatalf("command_content changed to %#v", upgraded["command_content"])
			}
		})
	}
}

func TestUnitAlicloudECSCommandContentEncodingLegacyDiff(t *testing.T) {
	rawState := map[string]interface{}{
		"id":               "c-legacy",
		"command_content":  "bHMK",
		"description":      "description",
		"enable_parameter": false,
		"name":             "name",
		"timeout":          60,
		"type":             "RunShellScript",
		"working_dir":      "/root",
	}
	upgraded, err := resourceEcsCommandStateUpgradeV0(context.Background(), rawState, nil)
	if err != nil {
		t.Fatalf("upgrade: %s", err)
	}
	attributes := make(map[string]string, len(upgraded))
	for key, value := range upgraded {
		attributes[key] = fmt.Sprint(value)
	}
	state := &sdktf.InstanceState{ID: "c-legacy", Attributes: attributes}
	config := map[string]interface{}{
		"command_content":  "bHMK",
		"description":      "description",
		"enable_parameter": false,
		"name":             "name",
		"timeout":          60,
		"type":             "RunShellScript",
		"working_dir":      "/root",
	}
	diff, err := resourceEcsCommand().Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("diff: %s", err)
	}
	if diff == nil {
		return
	}
	if attribute, ok := diff.Attributes["content_encoding"]; ok && attribute.RequiresNew {
		t.Fatalf("legacy content_encoding forces replacement: %#v", attribute)
	}
}

// ecsCommandUnitClient builds a real client pointed at a local HTTP server,
// so request assertions run on the serialized form the SDK sends.
func ecsCommandUnitClient(t *testing.T, handler func(action string, form url.Values) (int, interface{})) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		status, body := handler(r.Form.Get("Action"), r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ecs", endpoint)
	return client
}

// TestUnitAlicloudECSCommandCreateWireRequest asserts the serialized
// CreateCommand request captured on the wire carries ContentEncoding and
// ResourceGroupId; it does not depend on local cloud credentials.
func TestUnitAlicloudECSCommandCreateWireRequest(t *testing.T) {
	var createForm url.Values
	client := ecsCommandUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateCommand":
			createForm = form
			return http.StatusOK, map[string]interface{}{"RequestId": "test", "CommandId": "MockCommandId"}
		case "DescribeCommands":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "test",
				"Commands": map[string]interface{}{
					"Command": []interface{}{
						map[string]interface{}{
							"CommandId":       "MockCommandId",
							"CommandContent":  "bHMK",
							"Description":     "description",
							"EnableParameter": false,
							"Name":            "name",
							"ResourceGroupId": "rg-mock",
							"Timeout":         60,
							"Type":            "RunShellScript",
							"WorkingDir":      "/root",
						},
					},
				},
			}
		}
		return http.StatusBadRequest, map[string]interface{}{"RequestId": "test", "Code": "UnexpectedAction", "Message": action}
	})

	p := unitTestProviderResources()
	d, _ := schema.InternalMap(p["alicloud_ecs_command"].Schema).Data(nil, nil)
	d.MarkNewResource()
	assert.Nil(t, d.Set("command_content", "bHMK"))
	assert.Nil(t, d.Set("content_encoding", "Base64"))
	assert.Nil(t, d.Set("name", "name"))
	assert.Nil(t, d.Set("resource_group_id", "rg-mock"))
	assert.Nil(t, d.Set("type", "RunShellScript"))
	err := resourceEcsCommandCreate(d, client)
	assert.Nil(t, err)
	if assert.NotNil(t, createForm) {
		assert.Equal(t, "Base64", createForm.Get("ContentEncoding"))
		assert.Equal(t, "rg-mock", createForm.Get("ResourceGroupId"))
	}
}

func TestUnitAlicloudECSCommandUpdateErrorIncludesID(t *testing.T) {
	joinCalls := 0
	client := ecsCommandUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "JoinResourceGroup" {
			return http.StatusBadRequest, map[string]interface{}{"RequestId": "test", "Code": "UnexpectedAction", "Message": action}
		}
		joinCalls++
		if form.Get("ResourceId") != "c-update-error" {
			t.Errorf("ResourceId = %q, want c-update-error", form.Get("ResourceId"))
		}
		return http.StatusBadRequest, map[string]interface{}{
			"RequestId": "test",
			"Code":      "InvalidResourceGroup.NotFound",
			"Message":   "target resource group does not exist",
		}
	})

	diff := sdktf.NewInstanceDiff()
	diff.Attributes = map[string]*sdktf.ResourceAttrDiff{
		"resource_group_id": {Old: "rg-old", New: "rg-new"},
	}
	d, err := schema.InternalMap(resourceEcsCommand().Schema).Data(nil, diff)
	if err != nil {
		t.Fatal(err)
	}
	d.SetId("c-update-error")
	err = resourceEcsCommandUpdate(d, client)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "c-update-error")
	}
	assert.Equal(t, 1, joinCalls)
}
