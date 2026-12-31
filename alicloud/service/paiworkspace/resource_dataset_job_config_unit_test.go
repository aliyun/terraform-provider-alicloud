// Canonical complementary same-package unit test file for
// resource_dataset_job_config.go (provider-layout.md allows one
// <owner>_unit_test.go when the companion tests use package paiworkspace_test).
// Direct unit tests for the named service owner live in
// service_dataset_job_config_unit_test.go. The AIWorkSpace httptest harness
// below belongs to the dataset-job-config entity and is used by both canonical
// companion files without duplication.

package paiworkspace

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type datasetJobConfigUnitRecorder struct {
	mu       sync.Mutex
	methods  []string
	paths    []string
	response func(method, path string, body map[string]interface{}) (int, interface{})
	request  func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{})
}

func (r *datasetJobConfigUnitRecorder) handle(w http.ResponseWriter, req *http.Request) {
	var body map[string]interface{}
	if req.Body != nil {
		_ = json.NewDecoder(req.Body).Decode(&body)
	}
	r.mu.Lock()
	r.methods = append(r.methods, req.Method)
	r.paths = append(r.paths, req.URL.EscapedPath())
	handler := r.response
	handlerWithRequest := r.request
	r.mu.Unlock()
	var status int
	var payload interface{}
	if handlerWithRequest != nil {
		status, payload = handlerWithRequest(req, req.Method, req.URL.EscapedPath(), body)
	} else {
		status, payload = handler(req.Method, req.URL.EscapedPath(), body)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func (r *datasetJobConfigUnitRecorder) requests(method string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	paths := make([]string, 0)
	for i, recorded := range r.methods {
		if recorded == method {
			paths = append(paths, r.paths[i])
		}
	}
	return paths
}

func datasetJobConfigUnitClient(t *testing.T, response func(method, path string, body map[string]interface{}) (int, interface{})) (*tfclient.AliyunClient, *datasetJobConfigUnitRecorder) {
	t.Helper()
	return datasetJobConfigUnitClientWithRecorder(t, &datasetJobConfigUnitRecorder{response: response})
}
func datasetJobConfigUnitRequestClient(t *testing.T, response func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{})) (*tfclient.AliyunClient, *datasetJobConfigUnitRecorder) {
	t.Helper()
	return datasetJobConfigUnitClientWithRecorder(t, &datasetJobConfigUnitRecorder{request: response})
}
func datasetJobConfigUnitClientWithRecorder(t *testing.T, recorder *datasetJobConfigUnitRecorder) (*tfclient.AliyunClient, *datasetJobConfigUnitRecorder) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(recorder.handle))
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
	endpoints.Store("aiworkspace", endpoint)
	return client, recorder
}
func datasetJobConfigUnitSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}
func datasetJobConfigUnitResource(t *testing.T, apiClient interface{}) fwresource.Resource {
	t.Helper()
	r := NewDatasetJobConfigResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}
func datasetJobConfigUnitValue(t *testing.T, valueType tftypes.Type, raw interface{}) tftypes.Value {
	t.Helper()
	if raw == nil {
		return tftypes.NewValue(valueType, nil)
	}
	switch {
	case valueType.Is(tftypes.String):
		return tftypes.NewValue(valueType, raw.(string))
	case valueType.Is(tftypes.Bool):
		return tftypes.NewValue(valueType, raw.(bool))
	case valueType.Is(tftypes.Number):
		return tftypes.NewValue(valueType, raw.(float64))
	}
	switch typed := valueType.(type) {
	case tftypes.Map:
		items, _ := raw.(map[string]interface{})
		values := make(map[string]tftypes.Value, len(items))
		for key, item := range items {
			values[key] = datasetJobConfigUnitValue(t, typed.ElementType, item)
		}
		return tftypes.NewValue(valueType, values)
	case tftypes.List:
		items, _ := raw.([]interface{})
		values := make([]tftypes.Value, 0, len(items))
		for _, item := range items {
			values = append(values, datasetJobConfigUnitValue(t, typed.ElementType, item))
		}
		return tftypes.NewValue(valueType, values)
	case tftypes.Object:
		attributes := raw.(map[string]interface{})
		values := make(map[string]tftypes.Value, len(typed.AttributeTypes))
		for name, attributeType := range typed.AttributeTypes {
			attributeRaw, present := attributes[name]
			if !present {
				values[name] = tftypes.NewValue(attributeType, nil)
				continue
			}
			values[name] = datasetJobConfigUnitValue(t, attributeType, attributeRaw)
		}
		return tftypes.NewValue(valueType, values)
	}
	t.Fatalf("unsupported tftypes type %T", valueType)
	return tftypes.Value{}
}
func datasetJobConfigUnitObject(t *testing.T, objType tftypes.Object, attributes map[string]interface{}) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attributeType := range objType.AttributeTypes {
		raw, present := attributes[name]
		if !present {
			values[name] = tftypes.NewValue(attributeType, nil)
			continue
		}
		values[name] = datasetJobConfigUnitValue(t, attributeType, raw)
	}
	return tftypes.NewValue(objType, values)
}
func datasetJobConfigUnitState(t *testing.T, r fwresource.Resource) (tfsdk.State, tfsdk.State) {
	t.Helper()
	schema, objType := datasetJobConfigUnitSchema(t, r)
	stateRaw := datasetJobConfigUnitObject(t, objType, map[string]interface{}{
		"id":                    "ws-1:ds-1:cfg-1",
		"workspace_id":          "ws-1",
		"dataset_id":            "ds-1",
		"dataset_job_config_id": "cfg-1",
		"config_type":           "MultimodalIntelligentTag",
		"config":                map[string]interface{}{"apiKey": "sk-x"},
	})
	return tfsdk.State{Schema: schema, Raw: stateRaw}, tfsdk.State{Schema: schema, Raw: stateRaw}
}
func datasetJobConfigTestMap(t *testing.T, values map[string]string) types.Map {
	t.Helper()
	elements := make(map[string]attr.Value, len(values))
	for key, value := range values {
		elements[key] = types.StringValue(value)
	}
	result, diags := types.MapValue(types.StringType, elements)
	if diags.HasError() {
		t.Fatalf("building config map: %v", diags)
	}
	return result
}

// TestUnitDatasetJobConfigReadPermissionErrorKeepsState proves a 404
// permission error is not mistaken for an absent config: Read reports the
// error and keeps the live resource in state instead of removing it.
func TestUnitDatasetJobConfigReadPermissionErrorKeepsState(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission."}
	})
	r := datasetJobConfigUnitResource(t, apiClient)
	state, respState := datasetJobConfigUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: respState}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to report the permission error")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("permission error must keep the configuration in state")
	}
}

// TestUnitDatasetJobConfigWorkspaceMissingRemovesState proves the verified
// workspace-not-found code removes the config from state.
func TestUnitDatasetJobConfigWorkspaceMissingRemovesState(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusNotFound, map[string]interface{}{"Code": "100400027", "Message": "Workspace not exists"}
	})
	r := datasetJobConfigUnitResource(t, apiClient)
	state, respState := datasetJobConfigUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: respState}
	r.Read(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected a missing workspace to remove the config from state")
	}
}
func TestUnitDatasetJobConfigValidateValue(t *testing.T) {
	cases := []struct {
		name       string
		configType types.String
		values     map[string]string
		wantErr    bool
	}{
		{name: "valid intelligent tag", configType: types.StringValue("MultimodalIntelligentTag"), values: map[string]string{"apiKey": "sk-x"}},
		{name: "missing api key", configType: types.StringValue("MultimodalIntelligentTag"), values: map[string]string{"other": "x"}, wantErr: true},
		{name: "extra pass-through key allowed", configType: types.StringValue("MultimodalIntelligentTag"), values: map[string]string{"apiKey": "sk-x", "extra": "x"}},
		{name: "empty value", configType: types.StringValue("MultimodalIntelligentTag"), values: map[string]string{"apiKey": ""}, wantErr: true},
		{name: "empty map", configType: types.StringValue("MultimodalIntelligentTag"), values: map[string]string{}, wantErr: true},
		{name: "valid semantic index", configType: types.StringValue("MultimodalSemanticIndex"), values: map[string]string{"defaultModelId": "qwen-max", "defaultModelVersion": "1.0.0", "paiModelName": "qwen-max"}},
		{name: "semantic missing version", configType: types.StringValue("MultimodalSemanticIndex"), values: map[string]string{"defaultModelId": "qwen-max"}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config := datasetJobConfigTestMap(t, tc.values)
			err := datasetJobConfigValidateValue(tc.configType, config)
			if tc.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
func TestUnitDatasetJobConfigConfigRoundTrip(t *testing.T) {
	config := datasetJobConfigTestMap(t, map[string]string{"apiKey": "sk-x"})
	encoded, err := datasetJobConfigConfigJSON(config)
	if err != nil || encoded != `{"apiKey":"sk-x"}` {
		t.Fatalf("encoded = (%q, %v)", encoded, err)
	}
	decoded, err := datasetJobConfigConfigFromAPI(encoded)
	if err != nil {
		t.Fatalf("datasetJobConfigConfigFromAPI: %v", err)
	}
	if decoded.Elements()["apiKey"].(types.String).ValueString() != "sk-x" {
		t.Fatalf("decoded = %v", decoded)
	}
	semantic := datasetJobConfigTestMap(t, map[string]string{"defaultModelId": "qwen-max", "defaultModelVersion": "1.0.0"})
	encoded, err = datasetJobConfigConfigJSON(semantic)
	if err != nil || encoded != `{"defaultModelId":"qwen-max","defaultModelVersion":"1.0.0"}` {
		t.Fatalf("encoded semantic = (%q, %v)", encoded, err)
	}
}

// TestUnitDatasetJobConfigReadDatasetJobNoPermProvesAbsence pins the real
// deleted-config signal: Get returns 400 DatasetJobNoPerm, the workspace still
// exists, and the complete empty list response {"RequestId": "..."} proves the
// config is gone.
func TestUnitDatasetJobConfigReadDatasetJobNoPermProvesAbsence(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if path == "/api/v1/workspaces/ws-1" {
			return http.StatusOK, map[string]interface{}{"RequestId": "req", "WorkspaceId": "ws-1"}
		}
		if path == "/api/v1/datasets/ds-1/datasetjobconfigs" || path == "/api/v1/datasets/ds-1/datasetjobconfigs/" {
			return http.StatusOK, map[string]interface{}{"RequestId": "req"}
		}
		return http.StatusBadRequest, map[string]interface{}{"Code": "DatasetJobNoPerm", "Message": "Dataset job no perm or not exist: dscfg-1"}
	})
	r := datasetJobConfigUnitResource(t, apiClient)
	state, respState := datasetJobConfigUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: respState}
	r.Read(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected the proven-absent config to be removed from state")
	}
}

// TestUnitDatasetJobConfigReadServerErrorNotSwallowed proves a non-absence
// Get error is propagated even when the list endpoint still returns the config.
func TestUnitDatasetJobConfigReadServerErrorNotSwallowed(t *testing.T) {
	apiClient, recorder := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if path == "/api/v1/datasets/ds-1/datasetjobconfigs" || path == "/api/v1/datasets/ds-1/datasetjobconfigs/" {
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "req",
				"TotalCount": float64(1),
				"DatasetJobConfigs": []interface{}{
					map[string]interface{}{"DatasetJobConfigId": "cfg-1", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-x"}`},
				},
			}
		}
		return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "bad parameter"}
	})
	r := datasetJobConfigUnitResource(t, apiClient)
	state, respState := datasetJobConfigUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: respState}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the non-absence Get error to be propagated")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("error must keep the config in state")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("non-absence Get error must not fall back to other endpoints, got GETs %v", gets)
	}
}

// TestUnitDatasetJobConfigRedactsConfig proves credentials are masked in debug
// logging for single and list responses and request bodies without mutating
// the caller's map.
func TestUnitDatasetJobConfigRedactsConfig(t *testing.T) {
	response := map[string]interface{}{
		"Config": `{"apiKey":"secret"}`,
		"DatasetJobConfigs": []interface{}{
			map[string]interface{}{"DatasetJobConfigId": "cfg-1", "Config": `{"apiKey":"secret"}`},
		},
	}
	redacted := datasetJobConfigRedactResponse(response)
	if redacted["Config"] != "<redacted>" {
		t.Fatalf("top Config = %v", redacted["Config"])
	}
	if items := redacted["DatasetJobConfigs"].([]interface{}); items[0].(map[string]interface{})["Config"] != "<redacted>" {
		t.Fatalf("item Config not redacted: %v", items[0])
	}
	if response["Config"] != `{"apiKey":"secret"}` {
		t.Fatal("redaction mutated the caller map")
	}
	body := map[string]interface{}{"Config": `{"apiKey":"secret"}`}
	if got := datasetJobConfigRedactBody(body); got["Config"] != "<redacted>" {
		t.Fatalf("body Config = %v", got["Config"])
	}
}

// TestUnitDatasetJobConfigValidateUnknownDeferred proves plan-time validation
// defers keys whose value is not known yet (for example another resource's
// computed output) instead of rejecting the configuration.
func TestUnitDatasetJobConfigValidateUnknownDeferred(t *testing.T) {
	config, diags := types.MapValue(types.StringType, map[string]attr.Value{
		"apiKey": types.StringUnknown(),
	})
	if diags.HasError() {
		t.Fatalf("building map: %v", diags)
	}
	if err := datasetJobConfigValidateValue(types.StringValue("MultimodalIntelligentTag"), config); err != nil {
		t.Fatalf("unknown element should be deferred, got %v", err)
	}
}

// TestUnitDatasetJobConfigConfigFromAPIRejectsNonString covers the map<string>
// limitation: a non-string value in the API Config JSON is rejected.
func TestUnitDatasetJobConfigConfigFromAPIRejectsNonString(t *testing.T) {
	if _, err := datasetJobConfigConfigFromAPI(`{"apiKey":{"nested":1}}`); err == nil {
		t.Fatal("expected non-string config value to be rejected")
	}
	if _, err := datasetJobConfigConfigFromAPI(`{"apiKey":123}`); err == nil {
		t.Fatal("expected numeric config value to be rejected")
	}
}

// TestUnitDatasetJobConfigConfigFromAPIRejectsNull proves a JSON null member is
// rejected instead of silently dropped, so read stays inverse of write.
func TestUnitDatasetJobConfigConfigFromAPIRejectsNull(t *testing.T) {
	if _, err := datasetJobConfigConfigFromAPI(`{"apiKey":null}`); err == nil {
		t.Fatal("expected null config value to be rejected")
	}
	if _, err := datasetJobConfigState(map[string]interface{}{
		"WorkspaceId": "ws-1",
		"DatasetId":   "ds-1",
		"ConfigType":  "MultimodalIntelligentTag",
		"Config":      `{"apiKey":null,"other":"x"}`,
	}, "ws-1:ds-1:cfg-1", types.StringNull()); err == nil {
		t.Fatal("expected state mapping to reject a null Config member")
	}
}

// TestUnitDatasetJobConfigValidateValueRejectsNullMember proves a null map
// member is rejected at plan time instead of only failing during serialization.
func TestUnitDatasetJobConfigValidateValueRejectsNullMember(t *testing.T) {
	config, diags := types.MapValue(types.StringType, map[string]attr.Value{
		"apiKey": types.StringNull(),
	})
	if diags.HasError() {
		t.Fatalf("building map: %v", diags)
	}
	err := datasetJobConfigValidateValue(types.StringValue("MultimodalIntelligentTag"), config)
	if err == nil || !strings.Contains(err.Error(), "null") {
		t.Fatalf("expected a null-member validation error, got %v", err)
	}
}

// TestUnitDatasetJobConfigModifyPlanTypeSwitchValidation proves a config_type
// replacement plan is rejected before destroy unless the config that Create
// will use is known and valid for the new type.
func TestUnitDatasetJobConfigModifyPlanTypeSwitchValidation(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "req"}
	})
	r := datasetJobConfigUnitResource(t, apiClient)
	modifier, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	schema, objType := datasetJobConfigUnitSchema(t, r)
	stateRaw := datasetJobConfigUnitObject(t, objType, map[string]interface{}{
		"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
		"config_type": "MultimodalIntelligentTag", "config": map[string]interface{}{"apiKey": "sk-old"},
	})
	cases := []struct {
		name      string
		plan      map[string]interface{}
		wantError bool
	}{
		{
			name: "inherited config invalid for the new type",
			plan: map[string]interface{}{
				"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
				"config_type": "MultimodalSemanticIndex", "config": map[string]interface{}{"apiKey": "sk-old"},
			},
			wantError: true,
		},
		{
			name: "explicit config valid for the new type",
			plan: map[string]interface{}{
				"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
				"config_type": "MultimodalSemanticIndex", "config": map[string]interface{}{"defaultModelId": "m", "defaultModelVersion": "v"},
			},
			wantError: false,
		},
		{
			name: "null config member rejected at plan time",
			plan: map[string]interface{}{
				"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
				"config_type": "MultimodalIntelligentTag", "config": map[string]interface{}{"apiKey": nil},
			},
			wantError: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			planRaw := datasetJobConfigUnitObject(t, objType, tc.plan)
			req := fwresource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: schema, Raw: planRaw},
				Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
				State:  tfsdk.State{Schema: schema, Raw: stateRaw},
			}
			resp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schema, Raw: planRaw}}
			modifier.ModifyPlan(context.Background(), req, &resp)
			if tc.wantError && !resp.Diagnostics.HasError() {
				t.Fatal("expected a plan error")
			}
			if !tc.wantError && resp.Diagnostics.HasError() {
				t.Fatalf("unexpected plan error: %v", resp.Diagnostics)
			}
		})
	}
}

// TestUnitDatasetJobConfigModifyPlanTypeSwitchUnknownConfig proves a
// config_type replacement with an unknown config is rejected at plan time
// instead of destroying the existing config before validation.
func TestUnitDatasetJobConfigModifyPlanTypeSwitchUnknownConfig(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "req"}
	})
	r := datasetJobConfigUnitResource(t, apiClient)
	modifier := r.(fwresource.ResourceWithModifyPlan)
	schema, objType := datasetJobConfigUnitSchema(t, r)
	stateRaw := datasetJobConfigUnitObject(t, objType, map[string]interface{}{
		"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
		"config_type": "MultimodalIntelligentTag", "config": map[string]interface{}{"apiKey": "sk-old"},
	})
	values := map[string]tftypes.Value{}
	planAttrs := map[string]interface{}{
		"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
		"config_type": "MultimodalSemanticIndex",
	}
	for name, attrType := range objType.AttributeTypes {
		if name == "config" {
			values[name] = tftypes.NewValue(attrType, tftypes.UnknownValue)
			continue
		}
		raw, present := planAttrs[name]
		if !present {
			values[name] = tftypes.NewValue(attrType, nil)
			continue
		}
		values[name] = datasetJobConfigUnitValue(t, attrType, raw)
	}
	planRaw := tftypes.NewValue(objType, values)
	req := fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: schema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
		State:  tfsdk.State{Schema: schema, Raw: stateRaw},
	}
	resp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schema, Raw: planRaw}}
	modifier.ModifyPlan(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an unknown-config replacement plan error")
	}
}

// TestUnitDatasetJobConfigValidatePartialUnknownRequiresKeys proves a config map
// with unknown elements still rejects statically missing required keys at plan
// time, so a config_type replacement cannot destroy the old config before
// Create fails.
func TestUnitDatasetJobConfigValidatePartialUnknownRequiresKeys(t *testing.T) {
	missing, diags := types.MapValue(types.StringType, map[string]attr.Value{
		"defaultModelId": types.StringUnknown(),
	})
	if diags.HasError() {
		t.Fatalf("building map: %v", diags)
	}
	err := datasetJobConfigValidateValue(types.StringValue("MultimodalSemanticIndex"), missing)
	if err == nil || !strings.Contains(err.Error(), "defaultModelVersion") {
		t.Fatalf("expected missing defaultModelVersion error, got %v", err)
	}
	complete, diags := types.MapValue(types.StringType, map[string]attr.Value{
		"defaultModelId":      types.StringUnknown(),
		"defaultModelVersion": types.StringUnknown(),
	})
	if diags.HasError() {
		t.Fatalf("building map: %v", diags)
	}
	if err := datasetJobConfigValidateValue(types.StringValue("MultimodalSemanticIndex"), complete); err != nil {
		t.Fatalf("all required keys present with unknown values should be deferred, got %v", err)
	}
	tag, diags := types.MapValue(types.StringType, map[string]attr.Value{
		"apiKey":  types.StringUnknown(),
		"unknown": types.StringUnknown(),
	})
	if diags.HasError() {
		t.Fatalf("building map: %v", diags)
	}
	if err := datasetJobConfigValidateValue(types.StringValue("MultimodalIntelligentTag"), tag); err != nil {
		t.Fatalf("unknown value for the required key should be deferred, got %v", err)
	}
}

func TestUnitDatasetJobConfigUpdateReadsCommittedStateWithRecoveryBudget(t *testing.T) {
	apiClient, recorder := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		switch method {
		case http.MethodPut:
			if body["Config"] != `{"apiKey":"sk-new"}` {
				return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "unexpected update body"}
			}
			time.Sleep(50 * time.Millisecond)
			return http.StatusOK, map[string]interface{}{"RequestId": "req"}
		case http.MethodGet:
			time.Sleep(180 * time.Millisecond)
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req", "WorkspaceId": "ws-1", "DatasetId": "ds-1",
				"ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`,
				"CreateTime": "2026-12-23T01:00:00Z", "ModifyTime": "2026-12-23T02:00:00Z",
			}
		default:
			return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "unexpected request"}
		}
	})
	r := datasetJobConfigUnitResource(t, apiClient)
	schema, objType := datasetJobConfigUnitSchema(t, r)
	stateRaw := datasetJobConfigUnitObject(t, objType, map[string]interface{}{
		"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
		"config_type": "MultimodalIntelligentTag", "config": map[string]interface{}{"apiKey": "sk-old"},
	})
	planRaw := datasetJobConfigUnitObject(t, objType, map[string]interface{}{
		"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
		"config_type": "MultimodalIntelligentTag", "config": map[string]interface{}{"apiKey": "sk-new"},
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: stateRaw}}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r.Update(ctx, fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schema, Raw: planRaw},
		State: tfsdk.State{Schema: schema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update must recover the committed state after the operation budget is exhausted: %v", resp.Diagnostics)
	}
	var got datasetJobConfigResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("reading updated state: %v", diags)
	}
	if got.Config.Elements()["apiKey"].(types.String).ValueString() != "sk-new" {
		t.Fatalf("updated config = %v, want sk-new", got.Config)
	}
	if got.ModifyTime.ValueString() != "2026-12-23T02:00:00Z" {
		t.Fatalf("modify_time = %q, want the committed remote value", got.ModifyTime.ValueString())
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("Update requests = %v, want exactly one committed PUT", puts)
	}
}

func TestUnitDatasetJobConfigCreateReadFailureKeepsKnownPartialState(t *testing.T) {
	cases := []struct {
		name       string
		getStatus  int
		getPayload map[string]interface{}
	}{
		{
			name:      "get request fails",
			getStatus: http.StatusBadRequest,
			getPayload: map[string]interface{}{
				"Code": "InvalidParameter", "Message": "injected get failure", "RequestId": "req",
			},
		},
		{
			name:      "get response cannot be mapped",
			getStatus: http.StatusOK,
			getPayload: map[string]interface{}{
				"RequestId": "req", "WorkspaceId": "ws-1", "DatasetId": "ds-1",
				"ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":null}`,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				switch {
				case method == http.MethodGet && strings.Contains(path, "/datasetjobconfigs/cfg-new"):
					return tc.getStatus, tc.getPayload
				case method == http.MethodGet:
					return http.StatusOK, map[string]interface{}{"RequestId": "req"}
				case method == http.MethodPost:
					return http.StatusOK, map[string]interface{}{"DatasetJobConfigId": "cfg-new", "RequestId": "req"}
				default:
					return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "unexpected request"}
				}
			})
			r := datasetJobConfigUnitResource(t, apiClient)
			schema, objType := datasetJobConfigUnitSchema(t, r)
			planRaw := datasetJobConfigUnitObject(t, objType, map[string]interface{}{
				"workspace_id": "ws-1", "dataset_id": "ds-1", "config_type": "MultimodalIntelligentTag",
				"config": map[string]interface{}{"apiKey": "sk-new"}, "dataset_version": "v1",
			})
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Config: tfsdk.Config{Schema: schema, Raw: planRaw},
				Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create must retain the known identity with a warning, got %v", resp.Diagnostics)
			}
			warnings := resp.Diagnostics.Warnings()
			if len(warnings) != 1 || !strings.Contains(warnings[0].Detail(), "created id was kept in state") {
				t.Fatalf("Create warnings = %v, want explicit identity retention", resp.Diagnostics)
			}
			if resp.State.Raw.IsNull() || !resp.State.Raw.IsFullyKnown() {
				t.Fatalf("partial state must be non-null and fully known: %v", resp.State.Raw)
			}
			var got datasetJobConfigResourceModel
			if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
				t.Fatalf("reading partial state: %v", diags)
			}
			if got.Id.ValueString() != "ws-1:ds-1:cfg-new" || got.DatasetJobConfigId.ValueString() != "cfg-new" {
				t.Fatalf("partial identity = (%q, %q), want the created composite and raw ids", got.Id.ValueString(), got.DatasetJobConfigId.ValueString())
			}
			if got.WorkspaceId.ValueString() != "ws-1" || got.DatasetId.ValueString() != "ds-1" || got.DatasetVersion.ValueString() != "v1" {
				t.Fatalf("partial planned inputs were not retained: %+v", got)
			}
			if got.Config.Elements()["apiKey"].(types.String).ValueString() != "sk-new" {
				t.Fatalf("partial config = %v, want the planned value", got.Config)
			}
			if posts := recorder.requests(http.MethodPost); len(posts) != 1 {
				t.Fatalf("Create requests = %v, want exactly one successful POST", posts)
			}
		})
	}
}

// TestUnitDatasetJobConfigModifyPlanTypeSwitchPartialUnknownConfig proves a
// config_type replacement whose config map contains unknown elements is still
// rejected at plan time when a required key is statically missing.
func TestUnitDatasetJobConfigModifyPlanTypeSwitchPartialUnknownConfig(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "req"}
	})
	r := datasetJobConfigUnitResource(t, apiClient)
	modifier := r.(fwresource.ResourceWithModifyPlan)
	schema, objType := datasetJobConfigUnitSchema(t, r)
	stateRaw := datasetJobConfigUnitObject(t, objType, map[string]interface{}{
		"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
		"config_type": "MultimodalIntelligentTag", "config": map[string]interface{}{"apiKey": "sk-old"},
	})
	cases := []struct {
		name      string
		config    map[string]tftypes.Value
		wantError bool
	}{
		{
			name: "partial unknown missing required key",
			config: map[string]tftypes.Value{
				"defaultModelId": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			},
			wantError: true,
		},
		{
			name: "partial unknown with all required keys present",
			config: map[string]tftypes.Value{
				"defaultModelId":      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"defaultModelVersion": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			},
			wantError: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]tftypes.Value{}
			planAttrs := map[string]interface{}{
				"id": "ws-1:ds-1:cfg-1", "workspace_id": "ws-1", "dataset_id": "ds-1", "dataset_job_config_id": "cfg-1",
				"config_type": "MultimodalSemanticIndex",
			}
			for name, attrType := range objType.AttributeTypes {
				if name == "config" {
					values[name] = tftypes.NewValue(attrType, tc.config)
					continue
				}
				raw, present := planAttrs[name]
				if !present {
					values[name] = tftypes.NewValue(attrType, nil)
					continue
				}
				values[name] = datasetJobConfigUnitValue(t, attrType, raw)
			}
			planRaw := tftypes.NewValue(objType, values)
			req := fwresource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: schema, Raw: planRaw},
				Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
				State:  tfsdk.State{Schema: schema, Raw: stateRaw},
			}
			resp := fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schema, Raw: planRaw}}
			modifier.ModifyPlan(context.Background(), req, &resp)
			if tc.wantError && !resp.Diagnostics.HasError() {
				t.Fatal("expected a plan error")
			}
			if !tc.wantError && resp.Diagnostics.HasError() {
				t.Fatalf("unexpected plan error: %v", resp.Diagnostics)
			}
		})
	}
}
