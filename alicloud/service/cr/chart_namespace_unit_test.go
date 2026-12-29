package cr

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// Code extracted from the root-package unit tests as part of the cr
// product migration. These tests reach unexported cr CRUD funcs and the
// local Provider() helper, so they live in the internal package cr test
// scope (see nlb split-package convention). Bodies are preserved verbatim.

func TestUnitAlicloudCRChartNamespace(t *testing.T) {
	p := unitTestProvider().ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_cr_chart_namespace"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_cr_chart_namespace"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"default_repo_type": "PUBLIC",
		"instance_id":       "MockInstanceId",
		"auto_create_repo":  false,
		"namespace_name":    "namespace_name",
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
		//DescribeCrChartNamespace
		"default_repo_type": "PUBLIC",
		"instance_id":       "MockInstanceId",
		"auto_create_repo":  false,
		"namespace_name":    "namespace_name",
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
			result["Code"] = "CHART_NAMESPACE_NOT_EXIST"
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
			// at present, The result that api returned does not contain id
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
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewAcrClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudCrChartNamespaceCreate(d, rawClient)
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
			return responseMock["Normal"]("")
		})
		err := resourceAlicloudCrChartNamespaceCreate(d, rawClient)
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
		err := resourceAlicloudCrChartNamespaceCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint(ReadMockResponse["instance_id"], ":", ReadMockResponse["namespace_name"]))
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewAcrClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceAlicloudCrChartNamespaceUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateChartNamespaceAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"auto_create_repo", "default_repo_type"} {
			switch p["alicloud_cr_chart_namespace"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_cr_chart_namespace"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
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
			return responseMock["Normal"]("")
		})
		err := resourceAlicloudCrChartNamespaceUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateChartNamespaceNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"auto_create_repo", "default_repo_type"} {
			switch p["alicloud_cr_chart_namespace"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_cr_chart_namespace"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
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
			return responseMock["UpdateNormal"]("")
		})
		err := resourceAlicloudCrChartNamespaceUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {

		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewAcrClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudCrChartNamespaceDelete(d, rawClient)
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
		err := resourceAlicloudCrChartNamespaceDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("RetryError")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAlicloudCrChartNamespaceDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadDescribeCrChartNamespaceNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["NotFoundError"]("CHART_NAMESPACE_NOT_EXIST")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAlicloudCrChartNamespaceRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})
	t.Run("ReadDescribeCrChartNamespaceUnexpectedError", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := false
			noRetryFlag := true
			if NotFoundFlag {
				return responseMock["NotFoundError"]("CHART_NAMESPACE_NOT_EXIST")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAlicloudCrChartNamespaceRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

func TestUnitAlicloudCRChartNamespaceAutoCreateRepoRawConfig(t *testing.T) {
	objectType := cty.Object(map[string]cty.Type{"auto_create_repo": cty.Bool})
	testCases := []struct {
		name        string
		raw         cty.Value
		wantValue   bool
		wantPresent bool
	}{
		{"nil config", cty.NilVal, false, false},
		{"null object", cty.NullVal(objectType), false, false},
		{"unknown object", cty.UnknownVal(objectType), false, false},
		{"non-object", cty.StringVal("auto_create_repo"), false, false},
		{"missing attribute", cty.ObjectVal(map[string]cty.Value{"instance_id": cty.StringVal("cri-unit")}), false, false},
		{"null attribute", cty.ObjectVal(map[string]cty.Value{"auto_create_repo": cty.NullVal(cty.Bool)}), false, false},
		{"unknown attribute", cty.ObjectVal(map[string]cty.Value{"auto_create_repo": cty.UnknownVal(cty.Bool)}), false, false},
		{"non-bool attribute", cty.ObjectVal(map[string]cty.Value{"auto_create_repo": cty.StringVal("true")}), false, false},
		{"explicit false", cty.ObjectVal(map[string]cty.Value{"auto_create_repo": cty.BoolVal(false)}), false, true},
		{"explicit true", cty.ObjectVal(map[string]cty.Value{"auto_create_repo": cty.BoolVal(true)}), true, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			value, present := chartNamespaceAutoCreateRepoRawConfig(tc.raw)
			if value != tc.wantValue || present != tc.wantPresent {
				t.Fatalf("chartNamespaceAutoCreateRepoRawConfig() = (%v, %v), want (%v, %v)", value, present, tc.wantValue, tc.wantPresent)
			}
		})
	}
}

func TestUnitAlicloudCRChartNamespaceAutoCreateRepoRequest(t *testing.T) {
	r := unitTestProvider().ResourcesMap["alicloud_cr_chart_namespace"]
	ctx := context.Background()
	priorState := func(autoCreate bool, defaultRepoType string) *terraform.InstanceState {
		return &terraform.InstanceState{
			ID: "cri-unit:tf-unit",
			Attributes: map[string]string{
				"instance_id":          "cri-unit",
				"chart_namespace_name": "tf-unit",
				"namespace_name":       "tf-unit",
				"auto_create_repo":     strconv.FormatBool(autoCreate),
				"default_repo_type":    defaultRepoType,
				"resource_group_id":    "rg-unit",
			},
		}
	}
	testCases := []struct {
		name               string
		prior              *terraform.InstanceState
		config             map[string]interface{}
		action             string
		responseAutoCreate bool
		wantPresent        bool
		wantValue          bool
	}{
		{
			name:               "create without auto_create_repo omits the field",
			config:             map[string]interface{}{"instance_id": "cri-unit", "chart_namespace_name": "tf-unit"},
			action:             "CreateChartNamespace",
			responseAutoCreate: false,
		},
		{
			name:               "create with explicit false sends false",
			config:             map[string]interface{}{"instance_id": "cri-unit", "chart_namespace_name": "tf-unit", "auto_create_repo": false},
			action:             "CreateChartNamespace",
			responseAutoCreate: true,
			wantPresent:        true,
			wantValue:          false,
		},
		{
			name:               "create with explicit true sends true",
			config:             map[string]interface{}{"instance_id": "cri-unit", "chart_namespace_name": "tf-unit", "auto_create_repo": true},
			action:             "CreateChartNamespace",
			responseAutoCreate: false,
			wantPresent:        true,
			wantValue:          true,
		},
		{
			name:               "update changing auto_create_repo to true sends true",
			prior:              priorState(false, "PRIVATE"),
			config:             map[string]interface{}{"instance_id": "cri-unit", "chart_namespace_name": "tf-unit", "auto_create_repo": true},
			action:             "UpdateChartNamespace",
			responseAutoCreate: false,
			wantPresent:        true,
			wantValue:          true,
		},
		{
			name:               "update changing auto_create_repo to false sends false",
			prior:              priorState(true, "PRIVATE"),
			config:             map[string]interface{}{"instance_id": "cri-unit", "chart_namespace_name": "tf-unit", "auto_create_repo": false},
			action:             "UpdateChartNamespace",
			responseAutoCreate: true,
			wantPresent:        true,
			wantValue:          false,
		},
		{
			name:               "update changing only default_repo_type omits auto_create_repo",
			prior:              priorState(true, "PRIVATE"),
			config:             map[string]interface{}{"instance_id": "cri-unit", "chart_namespace_name": "tf-unit", "auto_create_repo": true, "default_repo_type": "PUBLIC"},
			action:             "UpdateChartNamespace",
			responseAutoCreate: true,
		},
		{
			name:               "update removing auto_create_repo while changing default_repo_type omits auto_create_repo",
			prior:              priorState(true, "PRIVATE"),
			config:             map[string]interface{}{"instance_id": "cri-unit", "chart_namespace_name": "tf-unit", "default_repo_type": "PUBLIC"},
			action:             "UpdateChartNamespace",
			responseAutoCreate: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			providerClient, captured := chartNamespaceUnitHTTPClient(t, tc.responseAutoCreate)
			raw, resourceConfig := chartNamespaceUnitRawConfig(r, tc.config)
			diff, err := r.Diff(ctx, tc.prior, resourceConfig, nil)
			if err != nil {
				t.Fatalf("plan through the public resource entry failed: %s", err)
			}
			if diff == nil {
				t.Fatal("expected a non-empty diff")
			}
			diff.RawConfig = raw
			state, diags := r.Apply(ctx, tc.prior, diff, providerClient)
			if diags.HasError() {
				t.Fatalf("apply through the fixture failed: %+v", diags)
			}
			if state == nil {
				t.Fatal("apply returned no state")
			}

			params := captured(tc.action)
			if params == nil {
				t.Fatalf("the fixture did not capture a %s request", tc.action)
			}
			if got := params.Get("InstanceId"); got != "cri-unit" {
				t.Fatalf("captured InstanceId = %q, want %q", got, "cri-unit")
			}
			if got := params.Get("NamespaceName"); got != "tf-unit" {
				t.Fatalf("captured NamespaceName = %q, want %q", got, "tf-unit")
			}
			values, present := params["AutoCreateRepo"]
			if present != tc.wantPresent {
				t.Fatalf("AutoCreateRepo present = %v, want %v (captured params: %v)", present, tc.wantPresent, params)
			}
			if tc.wantPresent {
				want := strconv.FormatBool(tc.wantValue)
				if got := values[0]; got != want {
					t.Fatalf("AutoCreateRepo = %q, want %q", got, want)
				}
			}
		})
	}
}

func chartNamespaceUnitRawConfig(r *schema.Resource, config map[string]interface{}) (cty.Value, *terraform.ResourceConfig) {
	block := r.CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range config {
		switch v := value.(type) {
		case string:
			attrs[name] = cty.StringVal(v)
		case bool:
			attrs[name] = cty.BoolVal(v)
		default:
			panic(fmt.Sprintf("unsupported config value type for %s: %T", name, value))
		}
	}
	raw := cty.ObjectVal(attrs)
	return raw, terraform.NewResourceConfigShimmed(raw, block)
}

func chartNamespaceUnitHTTPClient(t *testing.T, responseAutoCreateRepo bool) (*tfclient.AliyunClient, func(string) url.Values) {
	t.Helper()
	var mu sync.Mutex
	captured := map[string]url.Values{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		params, err := url.ParseQuery(r.URL.RawQuery + "&" + string(body))
		if err != nil {
			t.Errorf("parse request form: %s", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch params.Get("Action") {
		case "CreateChartNamespace", "UpdateChartNamespace":
			mu.Lock()
			if _, ok := captured[params.Get("Action")]; !ok {
				captured[params.Get("Action")] = params
			}
			mu.Unlock()
			_, _ = w.Write([]byte(`{"RequestId":"fixture"}`))
		case "GetChartNamespace":
			_, _ = fmt.Fprintf(w, `{"RequestId":"fixture","InstanceId":"cri-unit","NamespaceName":"tf-unit","AutoCreateRepo":%t,"DefaultRepoType":"PRIVATE","ResourceGroupId":"rg-unit","NamespaceStatus":"NORMAL"}`, responseAutoCreateRepo)
		default:
			_, _ = w.Write([]byte(`{"RequestId":"fixture"}`))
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
	cfg := &tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		AccountId: "1234567890123456", RegionId: "cn-hangzhou", AccountType: "Domestic",
		Protocol: "http", Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	providerClient, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cr", endpoint)
	return providerClient, func(action string) url.Values {
		mu.Lock()
		defer mu.Unlock()
		return captured[action]
	}
}
