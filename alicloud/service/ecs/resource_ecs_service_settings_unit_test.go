package ecs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitECSServiceSettingsSlrCreationErrorExactCode(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "exact SDK error code",
			err:  &tea.SDKError{Code: tea.String(serviceSettingsSlrCreationCode)},
			want: true,
		},
		{
			name: "wrapped exact SDK error code",
			err: &errs.ComplexError{Cause: &errs.ComplexError{Cause: &tea.SDKError{
				Code: tea.String(serviceSettingsSlrCreationCode),
			}}},
			want: true,
		},
		{
			name: "exact server error code",
			err:  sdkerrors.NewServerError(409, `{"Code":"ResourceBusy.SlrCreation","Message":"SLR creation is in progress"}`, ""),
			want: true,
		},
		{
			name: "prefix does not match",
			err:  &tea.SDKError{Code: tea.String("ResourceBusy")},
			want: false,
		},
		{
			name: "longer code does not match",
			err:  &tea.SDKError{Code: tea.String(serviceSettingsSlrCreationCode + ".Other")},
			want: false,
		},
		{
			name: "SDK payload literal does not match",
			err: &tea.SDKError{
				Code:    tea.String("InvalidOperation.Conflict"),
				Message: tea.String("payload mentions ResourceBusy.SlrCreation"),
				Data:    tea.String(`{"Code":"InvalidOperation.Conflict","Message":"ResourceBusy.SlrCreation"}`),
			},
			want: false,
		},
		{
			name: "server payload literal does not match",
			err:  sdkerrors.NewServerError(409, `{"Code":"InvalidOperation.Conflict","Message":"ResourceBusy.SlrCreation"}`, ""),
			want: false,
		},
		{
			name: "unstructured literal does not match",
			err:  fmt.Errorf("request failed with %s", serviceSettingsSlrCreationCode),
			want: false,
		},
		{
			name: "nil error does not match",
			err:  nil,
			want: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := isServiceSettingsSlrCreationError(testCase.err); got != testCase.want {
				t.Fatalf("isServiceSettingsSlrCreationError() = %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestUnitECSServiceSettingsUnknownConfigUsesPlan(t *testing.T) {
	config := serviceSettingsResourceModel{
		AgentUpgradeDisableUpgrade: types.BoolUnknown(),
		ResourceUsageCpuLimit:      types.Int64Unknown(),
		ResourceUsageMemoryLimit:   types.StringUnknown(),
	}
	plan := serviceSettingsResourceModel{
		AgentUpgradeDisableUpgrade: types.BoolValue(true),
		ResourceUsageCpuLimit:      types.Int64Value(42),
		ResourceUsageMemoryLimit:   types.StringValue("128MB"),
	}

	agentPayload, ok := serviceSettingsAgentUpgradeRequest(config, plan)
	if !ok || agentPayload["DisableUpgrade"] != true {
		t.Fatalf("AgentUpgradeConfig payload = %#v, want DisableUpgrade=true", agentPayload)
	}
	resourcePayload, ok := serviceSettingsResourceUsageRequest(config, plan)
	if !ok || resourcePayload["CpuLimit"] != int64(42) || resourcePayload["MemoryLimit"] != "128MB" {
		t.Fatalf("ResourceUsageConfig payload = %#v, want CpuLimit=42 and MemoryLimit=128MB", resourcePayload)
	}

	observed := serviceSettingsResourceModel{
		AgentUpgradeDisableUpgrade: plan.AgentUpgradeDisableUpgrade,
		ResourceUsageCpuLimit:      plan.ResourceUsageCpuLimit,
		ResourceUsageMemoryLimit:   plan.ResourceUsageMemoryLimit,
	}
	if !serviceSettingsMatchConfig(observed, config, plan) {
		t.Fatal("known plan values must remain in the convergence target when config values are unknown")
	}
}

func TestUnitECSServiceSettingsUnknownPlanRejected(t *testing.T) {
	testCases := []struct {
		name      string
		config    serviceSettingsResourceModel
		plan      serviceSettingsResourceModel
		attribute string
	}{
		{
			name:      "bool",
			config:    serviceSettingsResourceModel{AgentUpgradeDisableUpgrade: types.BoolUnknown()},
			plan:      serviceSettingsResourceModel{AgentUpgradeDisableUpgrade: types.BoolUnknown()},
			attribute: "agent_upgrade_disable_upgrade",
		},
		{
			name:      "int64",
			config:    serviceSettingsResourceModel{ResourceUsageCpuLimit: types.Int64Unknown()},
			plan:      serviceSettingsResourceModel{ResourceUsageCpuLimit: types.Int64Unknown()},
			attribute: "resource_usage_cpu_limit",
		},
		{
			name:      "string",
			config:    serviceSettingsResourceModel{ResourceUsageMemoryLimit: types.StringUnknown()},
			plan:      serviceSettingsResourceModel{ResourceUsageMemoryLimit: types.StringUnknown()},
			attribute: "resource_usage_memory_limit",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := serviceSettingsValidatePlanKnown(testCase.config, testCase.plan)
			if err == nil || !strings.Contains(err.Error(), testCase.attribute) {
				t.Fatalf("serviceSettingsValidatePlanKnown() error = %v, want attribute %s", err, testCase.attribute)
			}
		})
	}

	config := serviceSettingsResourceModel{ResourceUsageCpuLimit: types.Int64Null()}
	plan := serviceSettingsResourceModel{ResourceUsageCpuLimit: types.Int64Unknown()}
	if err := serviceSettingsValidatePlanKnown(config, plan); err != nil {
		t.Fatalf("an unmanaged unknown plan value must not be rejected: %v", err)
	}
}

type serviceSettingsUnitCapturedRequest struct {
	action              string
	agentUpgradeConfig  string
	resourceUsageConfig string
}

func serviceSettingsUnitTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	clientConfig := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ecs", endpoint)
	return client
}

func serviceSettingsUnitFramework(t *testing.T, client *tfclient.AliyunClient) (*serviceSettingsResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &serviceSettingsResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return r, schemaResp.Schema, objType
}

func serviceSettingsUnitValue(t *testing.T, objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		if _, ok := objType.AttributeTypes[name]; !ok {
			t.Fatalf("unknown test attribute %q", name)
		}
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func serviceSettingsUnitDefaults(objType tftypes.Object) map[string]tftypes.Value {
	return map[string]tftypes.Value{
		"id":                                  tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		"region_id":                           tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		"agent_upgrade_disable_upgrade":       tftypes.NewValue(tftypes.Bool, false),
		"agent_upgrade_bootstrap_upgrade":     tftypes.NewValue(tftypes.Bool, true),
		"resource_usage_cpu_limit":            tftypes.NewValue(tftypes.Number, 20),
		"resource_usage_memory_limit":         tftypes.NewValue(tftypes.String, "50MB"),
		"resource_usage_overload_limit":       tftypes.NewValue(tftypes.Number, 3),
		"resource_usage_log_file_count_limit": tftypes.NewValue(tftypes.Number, 30),
		"resource_usage_log_size_limit":       tftypes.NewValue(tftypes.String, "100MB"),
		"resource_usage_keep_script_file":     tftypes.NewValue(tftypes.Bool, false),
	}
}

func serviceSettingsUnitUnknownValues(objType tftypes.Object, names ...string) map[string]tftypes.Value {
	values := make(map[string]tftypes.Value, len(names))
	for _, name := range names {
		values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
	}
	return values
}

func serviceSettingsUnitPlanValues() map[string]tftypes.Value {
	return map[string]tftypes.Value{
		"region_id":                     tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		"agent_upgrade_disable_upgrade": tftypes.NewValue(tftypes.Bool, true),
		"resource_usage_cpu_limit":      tftypes.NewValue(tftypes.Number, 42),
		"resource_usage_memory_limit":   tftypes.NewValue(tftypes.String, "128MB"),
	}
}

func serviceSettingsUnitHandler(t *testing.T, captured *[]serviceSettingsUnitCapturedRequest) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		*captured = append(*captured, serviceSettingsUnitCapturedRequest{
			action:              r.Form.Get("Action"),
			agentUpgradeConfig:  r.Form.Get("AgentUpgradeConfig"),
			resourceUsageConfig: r.Form.Get("ResourceUsageConfig"),
		})
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ModifyCloudAssistantSettings":
			_ = json.NewEncoder(w).Encode(map[string]string{"RequestId": "test-request-id"})
		case "DescribeCloudAssistantSettings":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "test-request-id",
				"AgentUpgradeConfig": map[string]interface{}{
					"DisableUpgrade": true, "BootstrapUpgrade": true,
				},
				"ResourceUsageConfig": map[string]interface{}{
					"CpuLimit": 42, "MemoryLimit": "128MB", "OverloadLimit": 3,
					"LogFileCountLimit": 30, "LogSizeLimit": "100MB", "KeepScriptFile": false,
				},
			})
		default:
			t.Errorf("unexpected Action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}
}

func serviceSettingsUnitAssertSerializedPlan(t *testing.T, captured []serviceSettingsUnitCapturedRequest) {
	t.Helper()
	if len(captured) != 3 {
		t.Fatalf("captured %d requests, want two Modify calls and one Describe call: %#v", len(captured), captured)
	}
	if captured[0].action != "ModifyCloudAssistantSettings" || captured[1].action != "ModifyCloudAssistantSettings" || captured[2].action != "DescribeCloudAssistantSettings" {
		t.Fatalf("unexpected request sequence: %#v", captured)
	}
	var agent map[string]interface{}
	if err := json.Unmarshal([]byte(captured[0].agentUpgradeConfig), &agent); err != nil {
		t.Fatalf("decoding AgentUpgradeConfig: %v", err)
	}
	if agent["DisableUpgrade"] != true {
		t.Fatalf("AgentUpgradeConfig = %#v, want DisableUpgrade=true", agent)
	}
	if _, present := agent["BootstrapUpgrade"]; present {
		t.Fatalf("unconfigured BootstrapUpgrade must be absent: %#v", agent)
	}
	var usage map[string]interface{}
	if err := json.Unmarshal([]byte(captured[1].resourceUsageConfig), &usage); err != nil {
		t.Fatalf("decoding ResourceUsageConfig: %v", err)
	}
	if usage["CpuLimit"] != float64(42) || usage["MemoryLimit"] != "128MB" {
		t.Fatalf("ResourceUsageConfig = %#v, want CpuLimit=42 and MemoryLimit=128MB", usage)
	}
	for _, name := range []string{"OverloadLimit", "LogFileCountLimit", "LogSizeLimit", "KeepScriptFile"} {
		if _, present := usage[name]; present {
			t.Fatalf("unconfigured %s must be absent: %#v", name, usage)
		}
	}
}

func TestUnitECSServiceSettingsPublicCreateUnknownConfigUsesPlan(t *testing.T) {
	var captured []serviceSettingsUnitCapturedRequest
	client := serviceSettingsUnitTestClient(t, serviceSettingsUnitHandler(t, &captured))
	r, resourceSchema, objType := serviceSettingsUnitFramework(t, client)
	configRaw := serviceSettingsUnitValue(t, objType, serviceSettingsUnitUnknownValues(objType,
		"agent_upgrade_disable_upgrade", "resource_usage_cpu_limit", "resource_usage_memory_limit"))
	planRaw := serviceSettingsUnitValue(t, objType, serviceSettingsUnitPlanValues())
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planRaw}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
	}
	serviceSettingsUnitAssertSerializedPlan(t, captured)
	if !resp.State.Raw.IsKnown() {
		t.Fatal("Create must not persist unknown values in state")
	}
}

func TestUnitECSServiceSettingsPublicUpdateUnknownConfigUsesPlan(t *testing.T) {
	var captured []serviceSettingsUnitCapturedRequest
	client := serviceSettingsUnitTestClient(t, serviceSettingsUnitHandler(t, &captured))
	r, resourceSchema, objType := serviceSettingsUnitFramework(t, client)
	configRaw := serviceSettingsUnitValue(t, objType, serviceSettingsUnitUnknownValues(objType,
		"agent_upgrade_disable_upgrade", "resource_usage_cpu_limit", "resource_usage_memory_limit"))
	planRaw := serviceSettingsUnitValue(t, objType, serviceSettingsUnitPlanValues())
	stateRaw := serviceSettingsUnitValue(t, objType, serviceSettingsUnitDefaults(objType))
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
	}
	serviceSettingsUnitAssertSerializedPlan(t, captured)
	if !resp.State.Raw.IsKnown() {
		t.Fatal("Update must not persist unknown values in state")
	}
}

func TestUnitECSServiceSettingsPublicUnknownPlanRejectedBeforeNetwork(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		attribute string
	}{
		{name: "bool", attribute: "agent_upgrade_disable_upgrade"},
		{name: "int64", attribute: "resource_usage_cpu_limit"},
		{name: "string", attribute: "resource_usage_memory_limit"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			for _, operation := range []string{"create", "update"} {
				t.Run(operation, func(t *testing.T) {
					requestCount := 0
					client := serviceSettingsUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
						requestCount++
						w.WriteHeader(http.StatusInternalServerError)
					})
					r, resourceSchema, objType := serviceSettingsUnitFramework(t, client)
					unknownRaw := serviceSettingsUnitValue(t, objType, serviceSettingsUnitUnknownValues(objType, testCase.attribute))
					if operation == "create" {
						resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: unknownRaw}}
						r.Create(context.Background(), fwresource.CreateRequest{
							Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: unknownRaw},
							Config: tfsdk.Config{Schema: resourceSchema, Raw: unknownRaw},
						}, resp)
						if !resp.Diagnostics.HasError() {
							t.Fatal("Create must reject a configured unknown plan")
						}
						detail := ""
						for _, diagnostic := range resp.Diagnostics.Errors() {
							detail += diagnostic.Summary() + diagnostic.Detail()
						}
						if !strings.Contains(detail, testCase.attribute) {
							t.Fatalf("Create error %q does not identify %s", detail, testCase.attribute)
						}
					} else {
						stateRaw := serviceSettingsUnitValue(t, objType, serviceSettingsUnitDefaults(objType))
						resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
						r.Update(context.Background(), fwresource.UpdateRequest{
							Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: unknownRaw},
							State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
							Config: tfsdk.Config{Schema: resourceSchema, Raw: unknownRaw},
						}, resp)
						if !resp.Diagnostics.HasError() {
							t.Fatal("Update must reject a configured unknown plan")
						}
						detail := ""
						for _, diagnostic := range resp.Diagnostics.Errors() {
							detail += diagnostic.Summary() + diagnostic.Detail()
						}
						if !strings.Contains(detail, testCase.attribute) {
							t.Fatalf("Update error %q does not identify %s", detail, testCase.attribute)
						}
					}
					if requestCount != 0 {
						t.Fatalf("configured unknown plan triggered %d network requests", requestCount)
					}
				})
			}
		})
	}
}
