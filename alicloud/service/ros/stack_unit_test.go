package ros

import (
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAlicloudROSStack(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_ros_stack"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_ros_stack"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"stack_name":          "CreateStackValue",
		"stack_policy_body":   "CreateStackValue",
		"template_body":       "CreateStackValue",
		"create_option":       "CreateStackValue",
		"deletion_protection": "CreateStackValue",
		"disable_rollback":    false,
		"parameters": []map[string]interface{}{
			{
				"parameter_key":   "CreateStackValue",
				"parameter_value": "CreateStackValue",
			},
		},
		"notification_urls":  []string{"CreateStackValue"},
		"ram_role_name":      "CreateStackValue",
		"stack_policy_url":   "CreateStackValue",
		"template_url":       "CreateStackValue",
		"template_version":   "CreateStackValue",
		"timeout_in_minutes": 60,
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetStack
		"StackId":            "CreateStackValue",
		"DeletionProtection": "CreateStackValue",
		"DisableRollback":    false,
		"Parameters": []interface{}{
			map[string]interface{}{
				"ParameterKey":   "CreateStackValue",
				"ParameterValue": "CreateStackValue",
			},
		},
		"RamRoleName":      "CreateStackValue",
		"StackName":        "CreateStackValue",
		"Status":           "CREATE_COMPLETE",
		"TimeoutInMinutes": 60,
		"StackPolicyBody":  "CreateStackValue",
		// GetTemplate (Read queries it by stack ID when GetStack reports
		// neither TemplateId nor TemplateURL)
		"TemplateBody": "CreateStackValue",
		"TagResources": []interface{}{
			map[string]interface{}{
				"TagKey":   "TagResourcesValue_1",
				"TagValue": "TagResourcesValue",
			},
			map[string]interface{}{
				"TagKey":   "TagResourcesValue_2",
				"TagValue": "TagResourcesValue",
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		// CreateStack
		"StackId": "CreateStackValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ros_stack", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewRosClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudRosStackCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// GetStack Response
		"StackId": "CreateStackValue",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateStack" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudRosStackCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ros_stack"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			// Read mirrors only the remote template source: GetStack
			// reports neither TemplateId nor TemplateURL, so the actual
			// template body is mirrored via GetTemplate while the
			// template_url set by the configuration is cleared and would
			// show up as drift the next plan re-aligns.
			dCompare.Set("template_url", "")
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewRosClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudRosStackUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// TagResources
	attributesDiff := map[string]interface{}{
		"tags": map[string]interface{}{
			"TagResourcesValue_1": "TagResourcesValue_1",
			"TagResourcesValue_2": "TagResourcesValue_2",
		},
	}
	diff, err := newInstanceDiff("alicloud_ros_stack", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ros_stack"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetStack Response
		// The refresh cleared template_url (the remote reports no template
		// source), so the tag-only diff also carries a template_url change
		// and UpdateStack runs in this section too; the refresh must reach
		// UPDATE_COMPLETE.
		"Status": "UPDATE_COMPLETE",
		"TagResources": []interface{}{
			map[string]interface{}{
				"TagKey":   "TagResourcesValue_1",
				"TagValue": "TagResourcesValue_1",
			},
			map[string]interface{}{
				"TagKey":   "TagResourcesValue_2",
				"TagValue": "TagResourcesValue_2",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "TagResources" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudRosStackUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ros_stack"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			// Read mirrors only the remote template source: GetStack
			// reports neither TemplateId nor TemplateURL, so the actual
			// template body is mirrored via GetTemplate while the
			// template_url set by the diff is cleared again by the refresh.
			dCompare.Set("template_url", "")
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// UpdateStack
	// The mock diff is built from raw attribute maps and bypasses the plan
	// machinery: the raw-config exclusivity check never runs here, so the generated base
	// attribute set keeps its template_url next to template_body (a plan
	// would reject that combination). This segment stays in the shape a
	// real single-source configuration produces: only template_body (and
	// template_version, which must not reach the API without template_id)
	// change, with no second source in the diff itself.
	attributesDiff = map[string]interface{}{
		"disable_rollback":                true,
		"ram_role_name":                   "UpdateStackValue",
		"stack_policy_body":               "UpdateStackValue",
		"timeout_in_minutes":              120,
		"replacement_option":              "UpdateStackValue",
		"stack_policy_during_update_body": "UpdateStackValue",
		"stack_policy_during_update_url":  "UpdateStackValue",
		"stack_policy_url":                "UpdateStackValue",
		"template_body":                   "UpdateStackValue",
		"template_version":                "UpdateStackValue",
		"use_previous_parameters":         true,
		"parameters": []map[string]interface{}{
			{
				"parameter_key":   "UpdateStackValue",
				"parameter_value": "UpdateStackValue",
			},
		},
	}
	diff, err = newInstanceDiff("alicloud_ros_stack", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ros_stack"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetStack Response
		"DisableRollback": true,
		"Parameters": []interface{}{
			map[string]interface{}{
				"ParameterKey":   "UpdateStackValue",
				"ParameterValue": "UpdateStackValue",
			},
		},
		"RamRoleName":      "UpdateStackValue",
		"Status":           "UPDATE_COMPLETE",
		"TimeoutInMinutes": 120,
		"StackPolicyBody":  "UpdateStackValue",
		// GetTemplate mirrors the template content actually in use after
		// the update.
		"TemplateBody": "UpdateStackValue",
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateStack" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudRosStackUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ros_stack"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			for key, value := range attributesDiff {
				dCompare.Set(key, value)
			}
			// Read mirrors only the remote template source: GetStack
			// reports neither TemplateId nor TemplateURL, so the updated
			// template body is mirrored via GetTemplate while the
			// template_url set by the diff is cleared again by the refresh.
			dCompare.Set("template_url", "")
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetStack" {
				switch errorCode {
				case "{}":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudRosStackRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewRosClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudRosStackDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "StackNotFound"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteStack" {
				switch errorCode {
				case "NonRetryableError", "StackNotFound":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{
							"Status": "DELETE_COMPLETE",
						}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudRosStackDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "StackNotFound":
			assert.Nil(t, err)
		}
	}

}

func TestUnitAlicloudROSStackParameterValueSensitive(t *testing.T) {
	resourceSchema := unitTestProviderResources()["alicloud_ros_stack"]
	parametersSchema, ok := resourceSchema.Schema["parameters"].Elem.(*schema.Resource)
	if !ok {
		t.Fatal("parameters is not a nested resource")
	}
	parameterValueSchema := parametersSchema.Schema["parameter_value"]
	if !parameterValueSchema.Sensitive {
		t.Error("parameters.parameter_value must be Sensitive so plan and show hide the value")
	}
	if parameterValueSchema.Type != schema.TypeString {
		t.Errorf("parameters.parameter_value must stay TypeString, got %v", parameterValueSchema.Type)
	}
	if !parameterValueSchema.Required {
		t.Error("parameters.parameter_value must stay Required")
	}
	if parametersSchema.Schema["parameter_key"].Sensitive {
		t.Error("parameters.parameter_key must stay readable")
	}
}

// unitTestRosStackClient builds a client that signs with fake credentials and
// routes ROS traffic to a local test server, so the update regression can
// observe the request the provider actually puts on the wire.
func unitTestRosStackClient(t *testing.T, serverURL string) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	aliyunClient, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ros", endpoint)
	return aliyunClient
}

// TestUnitRosStackUpdateSendsOnlyConfiguredTemplateSource drives the update
// through the public Diff+Apply entry with the raw configuration attached the
// way PlanResourceChange delivers it. The state mirrors the template source
// the remote reports and the plan suppresses the removal of a source the
// configuration dropped, so the merged view keeps reporting the old source:
// the UpdateStack request must carry only the source the configuration
// declares, never a second one carried over from the mirrored state
// (UpdateStack accepts exactly one of TemplateBody, TemplateURL and
// TemplateId).
func TestUnitRosStackUpdateSendsOnlyConfiguredTemplateSource(t *testing.T) {
	for _, tc := range []struct {
		name string
		// stateTemplate is the template source the state mirrors before the
		// update, as Read reported it from the remote.
		stateTemplate map[string]string
		// configTemplate is what the raw configuration declares.
		configTemplate map[string]cty.Value
		// configTimeout, when > 0, declares timeout_in_minutes in the raw
		// configuration to fire an update that declares no template source.
		configTimeout int
		// expected holds the template request parameters UpdateStack must
		// carry, as exact form values; every other template parameter must
		// be absent.
		expected map[string]string
	}{
		{
			name:           "switch_template_id_to_body",
			stateTemplate:  map[string]string{"template_id": "tpl-old"},
			configTemplate: map[string]cty.Value{"template_body": cty.StringVal(`{"Version": "2"}`)},
			expected:       map[string]string{"TemplateBody": `{"Version": "2"}`},
		},
		{
			name:          "switch_template_body_to_id_with_version",
			stateTemplate: map[string]string{"template_body": `{"Version": "1"}`},
			configTemplate: map[string]cty.Value{
				"template_id":      cty.StringVal("tpl-new"),
				"template_version": cty.StringVal("2"),
			},
			expected: map[string]string{"TemplateId": "tpl-new", "TemplateVersion": "2"},
		},
		{
			name:          "no_source_timeout_only",
			stateTemplate: map[string]string{"template_id": "tpl-old"},
			configTimeout: 120,
			expected:      map[string]string{},
		},
		{
			// Removing template_version while keeping template_id must fire
			// an UpdateStack without TemplateVersion: the server then
			// switches the stack to the template's default version, which is
			// the convergence the removal asks for. Skipping the update
			// would leave the remote on the old version until an unrelated
			// update switches versions out of the blue.
			name:          "remove_template_version_keep_template_id",
			stateTemplate: map[string]string{"template_id": "tpl-old", "template_version": "1"},
			configTemplate: map[string]cty.Value{
				"template_id": cty.StringVal("tpl-old"),
			},
			expected: map[string]string{"TemplateId": "tpl-old"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			updateSeen := false
			updateForm := map[string][]string{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %s", err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch action := r.Form.Get("Action"); action {
				case "UpdateStack":
					mu.Lock()
					updateSeen = true
					updateForm = r.PostForm
					mu.Unlock()
					_, _ = w.Write([]byte(`{"StackId":"stack-unit","RequestId":"test"}`))
				case "GetStack":
					// The remote keeps reporting the pre-switch template
					// source; Read mirrors it, which is exactly the state
					// the regression must survive.
					_, _ = w.Write([]byte(`{"StackId":"stack-unit","Status":"UPDATE_COMPLETE","StackName":"stack-unit","TemplateId":"tpl-old","DisableRollback":false,"DeletionProtection":"Disabled","TimeoutInMinutes":60,"Parameters":[]}`))
				case "GetStackPolicy":
					_, _ = w.Write([]byte(`{}`))
				case "ListTagResources":
					// ListTagResources reads the $.TagResources path and fails
					// on a response without it; an empty list is what an
					// untagged stack reports.
					_, _ = w.Write([]byte(`{"TagResources":[]}`))
				default:
					t.Errorf("unexpected action: %q", action)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"unexpected action"}`))
				}
			}))
			t.Cleanup(server.Close)

			resourceSchema := resourceAlicloudRosStack()
			attrs := map[string]cty.Value{}
			for name, attributeType := range resourceSchema.CoreConfigSchema().ImpliedType().AttributeTypes() {
				attrs[name] = cty.NullVal(attributeType)
			}
			attrs["stack_name"] = cty.StringVal("stack-unit")
			for name, value := range tc.configTemplate {
				attrs[name] = value
			}
			if tc.configTimeout > 0 {
				attrs["timeout_in_minutes"] = cty.NumberIntVal(int64(tc.configTimeout))
			}
			rawConfig := cty.ObjectVal(attrs)

			state := &sdktf.InstanceState{
				ID: "stack-unit",
				Attributes: map[string]string{
					"id":                  "stack-unit",
					"stack_name":          "stack-unit",
					"deletion_protection": "Disabled",
					"disable_rollback":    "false",
					"timeout_in_minutes":  "60",
				},
			}
			for name, value := range tc.stateTemplate {
				state.Attributes[name] = value
			}

			diff, err := resourceSchema.Diff(context.Background(), state, sdktf.NewResourceConfigShimmed(rawConfig, resourceSchema.CoreConfigSchema()), nil)
			if err != nil {
				t.Fatalf("plan through the public resource entry failed: %s", err)
			}
			// PlanResourceChange carries the raw configuration on the diff;
			// mirror it so the update reads the same source as production.
			diff.RawConfig = rawConfig
			diff.Meta = map[string]interface{}{
				schema.TimeoutKey: map[string]interface{}{
					schema.TimeoutCreate: 5 * time.Minute,
					schema.TimeoutUpdate: 5 * time.Minute,
					schema.TimeoutDelete: 5 * time.Minute,
				},
			}
			if _, diags := resourceSchema.Apply(context.Background(), state, diff, unitTestRosStackClient(t, server.URL)); diags.HasError() {
				t.Fatalf("apply through the public resource entry failed: %v", diags)
			}

			mu.Lock()
			defer mu.Unlock()
			if !updateSeen {
				t.Fatal("the diff must fire an UpdateStack request")
			}
			for key, want := range tc.expected {
				if values, exists := updateForm[key]; !exists || len(values) != 1 || values[0] != want {
					t.Fatalf("%s serialized as %v, want %q", key, values, want)
				}
			}
			for _, key := range []string{"TemplateBody", "TemplateId", "TemplateURL", "TemplateVersion"} {
				if _, want := tc.expected[key]; want {
					continue
				}
				if values, exists := updateForm[key]; exists {
					t.Fatalf("%s must not be serialized without the configuration declaring it, got %v", key, values)
				}
			}
		})
	}
}

// TestUnitRosStackUpdateRejectsMultipleTemplateSources reproduces the gap
// the plan-time exclusivity check leaves: CustomizeDiff skips values
// unknown when the plan was made, so a configuration declaring a second
// template source that only resolves during apply (e.g. template_body plus
// the id of an alicloud_ros_template created in the same apply) passes the
// plan. The Create/Update entry re-check must reject such a raw
// configuration before anything is sent: the fixed-order source resolution
// would silently drop one source, send a wrong UpdateStack and leave the
// state desynchronized ("inconsistent result after apply").
func TestUnitRosStackUpdateRejectsMultipleTemplateSources(t *testing.T) {
	var mu sync.Mutex
	requests := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		mu.Lock()
		requests[r.Form.Get("Action")]++
		mu.Unlock()
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"no request may reach the server"}`))
	}))
	t.Cleanup(server.Close)

	resourceSchema := resourceAlicloudRosStack()
	// The plan is made while template_id is still unknown: it declares
	// template_body only, so CustomizeDiff cannot see the combination.
	planAttrs := map[string]cty.Value{}
	for name, attributeType := range resourceSchema.CoreConfigSchema().ImpliedType().AttributeTypes() {
		planAttrs[name] = cty.NullVal(attributeType)
	}
	planAttrs["stack_name"] = cty.StringVal("stack-unit")
	planAttrs["template_body"] = cty.StringVal(`{"Version": "2"}`)
	planRawConfig := cty.ObjectVal(planAttrs)

	// The raw configuration the apply receives carries both sources, the
	// plan-time unknown having resolved to a value.
	applyAttrs := map[string]cty.Value{}
	for name, attributeType := range resourceSchema.CoreConfigSchema().ImpliedType().AttributeTypes() {
		applyAttrs[name] = cty.NullVal(attributeType)
	}
	applyAttrs["stack_name"] = cty.StringVal("stack-unit")
	applyAttrs["template_body"] = cty.StringVal(`{"Version": "2"}`)
	applyAttrs["template_id"] = cty.StringVal("tpl-new")
	applyRawConfig := cty.ObjectVal(applyAttrs)

	state := &sdktf.InstanceState{
		ID: "stack-unit",
		Attributes: map[string]string{
			"id":                  "stack-unit",
			"stack_name":          "stack-unit",
			"deletion_protection": "Disabled",
			"disable_rollback":    "false",
			"timeout_in_minutes":  "60",
			"template_id":         "tpl-old",
		},
	}

	diff, err := resourceSchema.Diff(context.Background(), state, sdktf.NewResourceConfigShimmed(planRawConfig, resourceSchema.CoreConfigSchema()), nil)
	if err != nil {
		t.Fatalf("plan through the public resource entry failed: %s", err)
	}
	// PlanResourceChange carries the raw configuration on the diff; attach
	// the one the apply actually receives, with the resolved template_id.
	diff.RawConfig = applyRawConfig
	diff.Meta = map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{
			schema.TimeoutCreate: 5 * time.Minute,
			schema.TimeoutUpdate: 5 * time.Minute,
			schema.TimeoutDelete: 5 * time.Minute,
		},
	}

	_, diags := resourceSchema.Apply(context.Background(), state, diff, unitTestRosStackClient(t, server.URL))
	if !diags.HasError() {
		t.Fatal("an apply carrying two non-empty template sources must fail")
	}

	mu.Lock()
	defer mu.Unlock()
	if got := requests["UpdateStack"]; got != 0 {
		t.Fatalf("UpdateStack must not be called for two non-empty template sources, got %d call(s)", got)
	}
}

func TestUnitRosStackTemplateSourceExclusivity(t *testing.T) {
	ty := cty.Object(map[string]cty.Type{
		"template_body": cty.String,
		"template_id":   cty.String,
		"template_url":  cty.String,
	})
	obj := func(body, id, url cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"template_body": body,
			"template_id":   id,
			"template_url":  url,
		})
	}
	empty := cty.StringVal("")
	for _, tc := range []struct {
		name    string
		raw     cty.Value
		wantErr bool
	}{
		{"null config", cty.NullVal(ty), false},
		{"unset sources", obj(cty.NullVal(cty.String), cty.NullVal(cty.String), cty.NullVal(cty.String)), false},
		{"single non-empty source", obj(cty.StringVal(`{"ROSTemplateFormatVersion": "2015-09-01"}`), cty.NullVal(cty.String), empty), false},
		{"empty placeholder plus non-empty url", obj(empty, empty, cty.StringVal("oss://ros/template/demo")), false},
		{"empty placeholder plus non-empty id", obj(empty, cty.StringVal("ti-123"), empty), false},
		{"two non-empty sources", obj(cty.StringVal(`{"ROSTemplateFormatVersion": "2015-09-01"}`), cty.StringVal("ti-123"), cty.NullVal(cty.String)), true},
		{"three non-empty sources", obj(cty.StringVal("{}"), cty.StringVal("ti-123"), cty.StringVal("oss://ros/template/demo")), true},
	} {
		err := validateRosStackTemplateSourceExclusivity(tc.raw)
		if tc.wantErr && err == nil {
			t.Fatalf("%s: expected an exclusivity error, got nil", tc.name)
		}
		if !tc.wantErr && err != nil {
			t.Fatalf("%s: unexpected error: %s", tc.name, err)
		}
	}
}
