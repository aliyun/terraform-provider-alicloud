package paiworkspace

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitConfigLabelsFromAPIPreservesEmptyValue(t *testing.T) {
	emptyPrior := types.SetValueMust(types.ObjectType{AttrTypes: configLabelAttrTypes}, []attr.Value{})
	got := configLabelsFromAPI([]interface{}{
		map[string]interface{}{"Key": "k", "Value": ""},
		map[string]interface{}{"Key": "system.team", "Value": "tf"},
		map[string]interface{}{"Key": "system.categoryName", "Value": "CommonResourceConfig"},
	}, emptyPrior)
	if got.IsNull() || len(got.Elements()) != 2 {
		t.Fatalf("expected the two user labels (including the system. prefixed one), got %v", got)
	}
	values := make(map[string]string)
	for _, element := range got.Elements() {
		object := element.(types.Object)
		key := object.Attributes()["key"].(types.String)
		value := object.Attributes()["value"].(types.String)
		if value.IsNull() {
			t.Fatalf("expected a non-null value for %q", key.ValueString())
		}
		values[key.ValueString()] = value.ValueString()
	}
	if value, ok := values["k"]; !ok || value != "" {
		t.Fatalf("expected the empty string value for k, got %q (present=%v)", value, ok)
	}
	if value, ok := values["system.team"]; !ok || value != "tf" {
		t.Fatalf("expected the user system.team label, got %q (present=%v)", value, ok)
	}
	if _, ok := values["system.categoryName"]; ok {
		t.Fatal("the unmanaged service-injected system.categoryName label must be ignored")
	}
}

// The service rejects system.categoryName in UpdateConfig labels, so the key
// can never be user-configured and must always be dropped from read-back.
func TestUnitConfigLabelsFromAPIDropsInjectedKeyEvenIfPriorCarriesIt(t *testing.T) {
	prior := configUnitLabelSet(map[string]string{"key": "system.categoryName", "value": "CommonResourceConfig"})
	got := configLabelsFromAPI([]interface{}{
		map[string]interface{}{"Key": "system.categoryName", "Value": "CommonResourceConfig"},
		map[string]interface{}{"Key": "system.team", "Value": "tf"},
	}, prior)
	if got.IsNull() || len(got.Elements()) != 1 {
		t.Fatalf("expected only the user system.team label, got %v", got)
	}
	object := got.Elements()[0].(types.Object)
	if key := object.Attributes()["key"].(types.String).ValueString(); key != "system.team" {
		t.Fatalf("kept label key = %q, want system.team", key)
	}
}

func TestUnitConfigLabelsFromAPIEmptyKeepsPriorShape(t *testing.T) {
	elementType := types.ObjectType{AttrTypes: configLabelAttrTypes}
	if got := configLabelsFromAPI(nil, types.SetNull(elementType)); !got.IsNull() {
		t.Fatalf("expected null labels for a null prior, got %v", got)
	}
	emptyPrior := types.SetValueMust(elementType, []attr.Value{})
	got := configLabelsFromAPI(nil, emptyPrior)
	if got.IsNull() || len(got.Elements()) != 0 {
		t.Fatalf("expected an empty set for an empty prior, got %v", got)
	}
}

func TestUnitConfigIDRoundTrip(t *testing.T) {
	id := configID("12345", "CommonResourceConfig", "tempStoragePath")
	workspaceId, categoryName, configKey, ok := parseConfigID(id)
	if !ok || workspaceId != "12345" || categoryName != "CommonResourceConfig" || configKey != "tempStoragePath" {
		t.Fatalf("round trip failed for %q: %q %q %q %v", id, workspaceId, categoryName, configKey, ok)
	}
	for _, invalid := range []string{"", "12345", "12345:CommonResourceConfig", "12345:CommonResourceConfig:temp:extra", ":CommonResourceConfig:tempStoragePath"} {
		if _, _, _, ok := parseConfigID(invalid); ok {
			t.Fatalf("expected %q to be rejected", invalid)
		}
	}
}

// The tests below drive Create through the public factory, schema and lifecycle
// entry point against a local AIWorkSpace endpoint, so the assertions cover the
// request Create sends and the state it keeps when the read-back fails.

type configUnitRecorder struct {
	mu                  sync.Mutex
	methods             []string
	paths               []string
	queries             []string
	bodies              []map[string]interface{}
	response            func(method, path string, body map[string]interface{}) (int, interface{})
	responseWithRequest func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{})
}

func (r *configUnitRecorder) handle(w http.ResponseWriter, req *http.Request) {
	var body map[string]interface{}
	if req.Body != nil {
		_ = json.NewDecoder(req.Body).Decode(&body)
	}
	r.mu.Lock()
	r.methods = append(r.methods, req.Method)
	r.paths = append(r.paths, req.URL.EscapedPath())
	r.queries = append(r.queries, req.URL.Query().Get("CategoryName"))
	r.bodies = append(r.bodies, body)
	handler := r.response
	handlerWithRequest := r.responseWithRequest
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

func (r *configUnitRecorder) requests(method string) []string {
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

func (r *configUnitRecorder) requestCategories(method string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	categories := make([]string, 0)
	for i, recorded := range r.methods {
		if recorded == method {
			categories = append(categories, r.queries[i])
		}
	}
	return categories
}

func (r *configUnitRecorder) bodiesFor(method string) []map[string]interface{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	bodies := make([]map[string]interface{}, 0)
	for i, recorded := range r.methods {
		if recorded == method {
			bodies = append(bodies, r.bodies[i])
		}
	}
	return bodies
}

func configUnitClient(t *testing.T, response func(method, path string, body map[string]interface{}) (int, interface{})) (*tfclient.AliyunClient, *configUnitRecorder) {
	t.Helper()
	return configUnitClientWithRecorder(t, &configUnitRecorder{response: response})
}

func configUnitRequestClient(t *testing.T, response func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{})) (*tfclient.AliyunClient, *configUnitRecorder) {
	t.Helper()
	return configUnitClientWithRecorder(t, &configUnitRecorder{responseWithRequest: response})
}

func configUnitClientWithRecorder(t *testing.T, recorder *configUnitRecorder) (*tfclient.AliyunClient, *configUnitRecorder) {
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

func configUnitResource(t *testing.T, apiClient *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewConfigResource()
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

func configUnitSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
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

type configUnitUnknown struct{}

func configUnitValue(t *testing.T, valueType tftypes.Type, raw interface{}) tftypes.Value {
	t.Helper()
	if prepared, ok := raw.(tftypes.Value); ok {
		return prepared
	}
	if _, ok := raw.(configUnitUnknown); ok {
		return tftypes.NewValue(valueType, tftypes.UnknownValue)
	}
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
	case tftypes.Set:
		items, _ := raw.([]interface{})
		values := make([]tftypes.Value, 0, len(items))
		for _, item := range items {
			values = append(values, configUnitValue(t, typed.ElementType, item))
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
			values[name] = configUnitValue(t, attributeType, attributeRaw)
		}
		return tftypes.NewValue(valueType, values)
	}
	t.Fatalf("unsupported tftypes type %T", valueType)
	return tftypes.Value{}
}

func configUnitObject(t *testing.T, objType tftypes.Object, attributes map[string]interface{}) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attributeType := range objType.AttributeTypes {
		raw, present := attributes[name]
		if !present {
			values[name] = tftypes.NewValue(attributeType, nil)
			continue
		}
		values[name] = configUnitValue(t, attributeType, raw)
	}
	return tftypes.NewValue(objType, values)
}

func configUnitStringAttribute(t *testing.T, state tfsdk.State, name string) types.String {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value
}

// TestUnitConfigCreateReadBackFailureKeepsIdentity reproduces the formal
// review finding F-01: UpdateConfig succeeded but GetConfig failed, so Create
// must keep the confirmed identity in state instead of leaving an orphan.
func TestUnitConfigCreateReadBackFailureKeepsIdentity(t *testing.T) {
	gets := 0
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		gets++
		if gets == 1 {
			// The existence probe sees an absent entry: GetConfig returns an
			// empty object for a key that never existed.
			return http.StatusOK, map[string]interface{}{"RequestId": "req-get-probe"}
		}
		return http.StatusForbidden, map[string]interface{}{"RequestId": "req-get", "Code": "Forbidden", "Message": "denied"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	planValue := configUnitObject(t, objType, map[string]interface{}{
		"id":                configUnitUnknown{},
		"workspace_id":      "ws-1",
		"category_name":     "CommonResourceConfig",
		"config_key":        "tempStoragePath",
		"config_value":      "oss://bucket.oss-cn-hangzhou.aliyuncs.com/path/",
		"labels":            configUnitUnknown{},
		"gmt_create_time":   configUnitUnknown{},
		"gmt_modified_time": configUnitUnknown{},
	})
	configValue := configUnitObject(t, objType, map[string]interface{}{
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket.oss-cn-hangzhou.aliyuncs.com/path/",
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}, Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the GetConfig failure")
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 || puts[0] != "/api/v1/workspaces/ws-1/config" {
		t.Fatalf("UpdateConfig requests = %#v, want exactly one PUT to /api/v1/workspaces/ws-1/config", puts)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
		t.Fatalf("GetConfig requests = %d, want the existence probe and the read-back", len(gets))
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:CommonResourceConfig:tempStoragePath" {
		t.Fatalf("state id = %q, want the composite identity", got)
	}
	for name, want := range map[string]string{
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket.oss-cn-hangzhou.aliyuncs.com/path/",
	} {
		if got := configUnitStringAttribute(t, resp.State, name); got.ValueString() != want {
			t.Fatalf("state %s = %q, want %q", name, got.ValueString(), want)
		}
	}
	var labels types.Set
	if diags := resp.State.GetAttribute(context.Background(), path.Root("labels"), &labels); diags.HasError() {
		t.Fatalf("reading state labels: %v", diags)
	}
	if labels.IsUnknown() {
		t.Fatal("state labels must not stay unknown after the write")
	}
	if got := configUnitStringAttribute(t, resp.State, "gmt_create_time"); !got.IsNull() {
		t.Fatalf("state gmt_create_time = %v, want null", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "gmt_modified_time"); !got.IsNull() {
		t.Fatalf("state gmt_modified_time = %v, want null", got)
	}
}

func configUnitLabelSet(labels ...map[string]string) types.Set {
	elements := make([]attr.Value, 0, len(labels))
	for _, label := range labels {
		elements = append(elements, types.ObjectValueMust(configLabelAttrTypes, map[string]attr.Value{
			"key":   types.StringValue(label["key"]),
			"value": types.StringValue(label["value"]),
		}))
	}
	return types.SetValueMust(types.ObjectType{AttrTypes: configLabelAttrTypes}, elements)
}

// TestUnitConfigPlanModifierRetainsOmittedLabels covers the attribute plan
// modifier: an omitted attribute keeps the state labels, while an explicit
// configuration is planned as-is.
func TestUnitConfigPlanModifierRetainsOmittedLabels(t *testing.T) {
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "req"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateValue := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
		"labels": []interface{}{
			map[string]interface{}{"key": "env", "value": "1"},
			map[string]interface{}{"key": "team", "value": "2"},
		},
	})
	state := tfsdk.State{Schema: resourceSchema, Raw: stateValue}

	t.Run("omitted keeps state labels", func(t *testing.T) {
		resp := &planmodifier.SetResponse{PlanValue: types.SetUnknown(types.ObjectType{AttrTypes: configLabelAttrTypes})}
		configRetainedLabelsPlanModifier{}.PlanModifySet(context.Background(), planmodifier.SetRequest{
			Path:        path.Root("labels"),
			State:       state,
			ConfigValue: types.SetNull(types.ObjectType{AttrTypes: configLabelAttrTypes}),
			StateValue:  configUnitLabelSet(map[string]string{"key": "env", "value": "1"}, map[string]string{"key": "team", "value": "2"}),
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("plan modifier diagnostics = %v", resp.Diagnostics)
		}
		if resp.PlanValue.IsNull() || len(resp.PlanValue.Elements()) != 2 {
			t.Fatalf("plan labels = %v, want the two state labels", resp.PlanValue)
		}
	})

	t.Run("configured stays as proposed", func(t *testing.T) {
		configured := configUnitLabelSet(map[string]string{"key": "env", "value": "9"})
		resp := &planmodifier.SetResponse{PlanValue: configured}
		configRetainedLabelsPlanModifier{}.PlanModifySet(context.Background(), planmodifier.SetRequest{
			Path:        path.Root("labels"),
			State:       state,
			ConfigValue: configured,
			StateValue:  configUnitLabelSet(map[string]string{"key": "env", "value": "1"}, map[string]string{"key": "team", "value": "2"}),
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("plan modifier diagnostics = %v", resp.Diagnostics)
		}
		if resp.PlanValue.IsNull() || len(resp.PlanValue.Elements()) != 1 {
			t.Fatalf("plan labels = %v, want the configured label", resp.PlanValue)
		}
	})

	t.Run("create leaves proposed value", func(t *testing.T) {
		configured := configUnitLabelSet(map[string]string{"key": "env", "value": "9"})
		resp := &planmodifier.SetResponse{PlanValue: configured}
		configRetainedLabelsPlanModifier{}.PlanModifySet(context.Background(), planmodifier.SetRequest{
			Path:        path.Root("labels"),
			State:       tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)},
			ConfigValue: configured,
			StateValue:  types.SetNull(types.ObjectType{AttrTypes: configLabelAttrTypes}),
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("plan modifier diagnostics = %v", resp.Diagnostics)
		}
		if len(resp.PlanValue.Elements()) != 1 {
			t.Fatalf("plan labels = %v, want the proposed label", resp.PlanValue)
		}
	})
}

// TestUnitConfigUpdateRejectsLabelRemoval proves an in-place update that drops
// a configured label key is rejected before any UpdateConfig request is sent.
func TestUnitConfigUpdateRejectsLabelRemoval(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusForbidden, map[string]interface{}{"RequestId": "req", "Code": "Unexpected"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	attrs := func(value string, labels []interface{}) map[string]interface{} {
		return map[string]interface{}{
			"id":            "ws-1:CommonResourceConfig:tempStoragePath",
			"workspace_id":  "ws-1",
			"category_name": "CommonResourceConfig",
			"config_key":    "tempStoragePath",
			"config_value":  value,
			"labels":        labels,
		}
	}
	stateRaw := configUnitObject(t, objType, attrs("v1", []interface{}{
		map[string]interface{}{"key": "env", "value": "1"},
		map[string]interface{}{"key": "team", "value": "2"},
	}))
	planRaw := configUnitObject(t, objType, attrs("v2", []interface{}{map[string]interface{}{"key": "env", "value": "1"}}))
	req := fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}
	resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Update(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an in-place label removal to be rejected")
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 0 {
		t.Fatalf("UpdateConfig requests = %#v, want none before the removal guard", puts)
	}
}

// TestUnitConfigCreateWarnsMergedLabelSuperset proves Create keeps the
// configured label set in state when UpdateConfig merges labels of a
// pre-existing entry: the write succeeds with a warning naming the extra keys
// instead of failing the apply with a state that differs from the plan.
func TestUnitConfigCreateWarnsMergedLabelSuperset(t *testing.T) {
	gets := 0
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		gets++
		if gets == 1 {
			// The existence probe sees an absent entry.
			return http.StatusOK, map[string]interface{}{"RequestId": "req-get-probe"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  "oss://bucket/path/",
			"Labels": []interface{}{
				map[string]interface{}{"Key": "env", "Value": "1"},
				map[string]interface{}{"Key": "team", "Value": "2"},
				map[string]interface{}{"Key": "system.categoryName", "Value": "CommonResourceConfig"},
			},
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":                configUnitUnknown{},
		"workspace_id":      "ws-1",
		"category_name":     "CommonResourceConfig",
		"config_key":        "tempStoragePath",
		"config_value":      "oss://bucket/path/",
		"labels":            []interface{}{map[string]interface{}{"key": "env", "value": "1"}},
		"gmt_create_time":   configUnitUnknown{},
		"gmt_modified_time": configUnitUnknown{},
	})
	configRaw := configUnitObject(t, objType, map[string]interface{}{
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
		"labels":        []interface{}{map[string]interface{}{"key": "env", "value": "1"}},
	})
	req := fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
	}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planRaw}}
	r.Create(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics = %v, want the merged labels reported as a warning", resp.Diagnostics)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) == 0 || !strings.Contains(warnings[0].Detail(), "team") {
		t.Fatalf("Create warnings = %v, want the merged label key named", resp.Diagnostics)
	}
	puts := recorder.bodiesFor(http.MethodPut)
	if len(puts) != 1 {
		t.Fatalf("UpdateConfig requests = %d, want 1", len(puts))
	}
	labels, ok := puts[0]["Labels"].([]interface{})
	if !ok || len(labels) != 1 {
		t.Fatalf("UpdateConfig Labels = %#v, want the one configured label", puts[0]["Labels"])
	}
	var stateLabels types.Set
	if diags := resp.State.GetAttribute(context.Background(), path.Root("labels"), &stateLabels); diags.HasError() {
		t.Fatalf("reading state labels: %v", diags)
	}
	if stateLabels.IsNull() || len(stateLabels.Elements()) != 1 {
		t.Fatalf("state labels = %v, want only the configured label to match the plan", stateLabels)
	}
	if key := stateLabels.Elements()[0].(types.Object).Attributes()["key"].(types.String).ValueString(); key != "env" {
		t.Fatalf("state label key = %q, want env", key)
	}
}

// TestUnitConfigUpdateWarnsMergedLabelSuperset reproduces formal review
// finding F-02: UpdateConfig commits the write and merges an extra remote
// label; Update must succeed with a warning and keep the configured label set
// in state instead of failing after the write and locking later applies.
func TestUnitConfigUpdateWarnsMergedLabelSuperset(t *testing.T) {
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "DSWPriorityConfig",
			"ConfigKey":    "priorityConfig",
			"ConfigValue":  "5",
			"Labels": []interface{}{
				map[string]interface{}{"Key": "env", "Value": "1"},
				map[string]interface{}{"Key": "extra", "Value": "3"},
			},
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	labelsRaw := []interface{}{map[string]interface{}{"key": "env", "value": "1"}}
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:DSWPriorityConfig:priorityConfig",
		"workspace_id":  "ws-1",
		"category_name": "DSWPriorityConfig",
		"config_key":    "priorityConfig",
		"config_value":  "4",
		"labels":        labelsRaw,
	})
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:DSWPriorityConfig:priorityConfig",
		"workspace_id":  "ws-1",
		"category_name": "DSWPriorityConfig",
		"config_key":    "priorityConfig",
		"config_value":  "5",
		"labels":        labelsRaw,
	})
	req := fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}
	resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Update(context.Background(), req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics = %v, want the merged labels reported as a warning", resp.Diagnostics)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) == 0 || !strings.Contains(warnings[0].Detail(), "extra") {
		t.Fatalf("Update warnings = %v, want the merged label key named", resp.Diagnostics)
	}
	if got := configUnitStringAttribute(t, resp.State, "config_value").ValueString(); got != "5" {
		t.Fatalf("state config_value = %q, want the written value", got)
	}
	var stateLabels types.Set
	if diags := resp.State.GetAttribute(context.Background(), path.Root("labels"), &stateLabels); diags.HasError() {
		t.Fatalf("reading state labels: %v", diags)
	}
	if stateLabels.IsNull() || len(stateLabels.Elements()) != 1 {
		t.Fatalf("state labels = %v, want only the configured label to match the plan", stateLabels)
	}
}

// TestUnitConfigReadIgnoresUntrackedLabelsWithWarning proves Read keeps only
// the label keys already tracked in state and reports remote extra labels as a
// warning, so a merged or out-of-band label does not become an in-place removal
// that UpdateConfig cannot perform.
func TestUnitConfigReadIgnoresUntrackedLabelsWithWarning(t *testing.T) {
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "DSWPriorityConfig",
			"ConfigKey":    "priorityConfig",
			"ConfigValue":  "5",
			"Labels": []interface{}{
				map[string]interface{}{"Key": "env", "Value": "dev"},
				map[string]interface{}{"Key": "extra", "Value": "3"},
			},
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:DSWPriorityConfig:priorityConfig",
		"workspace_id":  "ws-1",
		"category_name": "DSWPriorityConfig",
		"config_key":    "priorityConfig",
		"config_value":  "5",
		"labels":        []interface{}{map[string]interface{}{"key": "env", "value": "prod"}},
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v, want the untracked label reported as a warning", resp.Diagnostics)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) == 0 || !strings.Contains(warnings[0].Detail(), "extra") {
		t.Fatalf("Read warnings = %v, want the untracked label key named", resp.Diagnostics)
	}
	var stateLabels types.Set
	if diags := resp.State.GetAttribute(context.Background(), path.Root("labels"), &stateLabels); diags.HasError() {
		t.Fatalf("reading state labels: %v", diags)
	}
	if stateLabels.IsNull() || len(stateLabels.Elements()) != 1 {
		t.Fatalf("state labels = %v, want only the tracked label key", stateLabels)
	}
	object := stateLabels.Elements()[0].(types.Object)
	if key := object.Attributes()["key"].(types.String).ValueString(); key != "env" {
		t.Fatalf("state label key = %q, want env", key)
	}
	if value := object.Attributes()["value"].(types.String).ValueString(); value != "dev" {
		t.Fatalf("state label value = %q, want the refreshed remote value dev", value)
	}
}

func TestUnitConfigLabelValidatorRejectsNullElement(t *testing.T) {
	elementType := types.ObjectType{AttrTypes: configLabelAttrTypes}
	withNull := types.SetValueMust(elementType, []attr.Value{types.ObjectNull(configLabelAttrTypes)})
	validatorResp := &validator.SetResponse{}
	configLabelValidator{}.ValidateSet(context.Background(), validator.SetRequest{Path: path.Root("labels"), ConfigValue: withNull}, validatorResp)
	if !validatorResp.Diagnostics.HasError() {
		t.Fatal("expected a null label element to be rejected")
	}

	validResp := &validator.SetResponse{}
	configLabelValidator{}.ValidateSet(context.Background(), validator.SetRequest{
		Path:        path.Root("labels"),
		ConfigValue: configUnitLabelSet(map[string]string{"key": "env", "value": "1"}),
	}, validResp)
	if validResp.Diagnostics.HasError() {
		t.Fatalf("valid labels diagnostics = %v", validResp.Diagnostics)
	}

	systemResp := &validator.SetResponse{}
	configLabelValidator{}.ValidateSet(context.Background(), validator.SetRequest{
		Path:        path.Root("labels"),
		ConfigValue: configUnitLabelSet(map[string]string{"key": "system.team", "value": "tf"}),
	}, systemResp)
	if systemResp.Diagnostics.HasError() {
		t.Fatalf("a system. prefixed key must be accepted, diagnostics = %v", systemResp.Diagnostics)
	}

	reservedResp := &validator.SetResponse{}
	configLabelValidator{}.ValidateSet(context.Background(), validator.SetRequest{
		Path:        path.Root("labels"),
		ConfigValue: configUnitLabelSet(map[string]string{"key": "system.categoryName", "value": "tf-custom"}),
	}, reservedResp)
	if !reservedResp.Diagnostics.HasError() {
		t.Fatal("expected the service-owned system.categoryName key to be rejected at plan time")
	}
	if !strings.Contains(reservedResp.Diagnostics.Errors()[0].Detail(), "system.categoryName") {
		t.Fatalf("rejection detail = %q, want the reserved key named", reservedResp.Diagnostics.Errors()[0].Detail())
	}
}

func TestUnitConfigApplyRejectsResolvedInvalidLabels(t *testing.T) {
	cases := []struct {
		name   string
		labels []interface{}
		want   string
	}{
		{
			name: "duplicate key",
			labels: []interface{}{
				map[string]interface{}{"key": "env", "value": "one"},
				map[string]interface{}{"key": "env", "value": "two"},
			},
			want: "Duplicate label key",
		},
		{
			name: "reserved key",
			labels: []interface{}{
				map[string]interface{}{"key": "system.categoryName", "value": "user-value"},
			},
			want: "system.categoryName",
		},
	}

	for _, operation := range []string{"create", "update"} {
		for _, tc := range cases {
			t.Run(operation+"/"+tc.name, func(t *testing.T) {
				apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
					if method == http.MethodPut {
						return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
					}
					return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
				})
				r := configUnitResource(t, apiClient)
				resourceSchema, objType := configUnitSchema(t, r)
				attrs := func(value string, labels interface{}) map[string]interface{} {
					return map[string]interface{}{
						"id":            "ws-1:CommonResourceConfig:tempStoragePath",
						"workspace_id":  "ws-1",
						"category_name": "CommonResourceConfig",
						"config_key":    "tempStoragePath",
						"config_value":  value,
						"labels":        labels,
					}
				}

				var diagnostics diag.Diagnostics
				if operation == "create" {
					planRaw := configUnitObject(t, objType, map[string]interface{}{
						"id":                configUnitUnknown{},
						"workspace_id":      "ws-1",
						"category_name":     "CommonResourceConfig",
						"config_key":        "tempStoragePath",
						"config_value":      "oss://bucket/path/",
						"labels":            configUnitUnknown{},
						"gmt_create_time":   configUnitUnknown{},
						"gmt_modified_time": configUnitUnknown{},
					})
					configAttrs := attrs("oss://bucket/path/", tc.labels)
					delete(configAttrs, "id")
					configRaw := configUnitObject(t, objType, configAttrs)
					resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema}}
					r.Create(context.Background(), fwresource.CreateRequest{
						Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
						Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
					}, &resp)
					diagnostics = resp.Diagnostics
				} else {
					stateRaw := configUnitObject(t, objType, attrs("oss://bucket/old/", tc.labels))
					planRaw := configUnitObject(t, objType, attrs("oss://bucket/new/", configUnitUnknown{}))
					configRaw := configUnitObject(t, objType, attrs("oss://bucket/new/", tc.labels))
					resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
					r.Update(context.Background(), fwresource.UpdateRequest{
						State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
						Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
						Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
					}, &resp)
					diagnostics = resp.Diagnostics
				}

				if !diagnostics.HasError() {
					t.Fatal("expected apply-time semantic validation to reject the resolved labels")
				}
				found := false
				for _, diagnostic := range diagnostics.Errors() {
					if strings.Contains(diagnostic.Summary(), tc.want) || strings.Contains(diagnostic.Detail(), tc.want) {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("diagnostics = %v, want %q", diagnostics, tc.want)
				}
				if puts := recorder.requests(http.MethodPut); len(puts) != 0 {
					t.Fatalf("UpdateConfig requests = %#v, want none for invalid resolved labels", puts)
				}
				if gets := recorder.requests(http.MethodGet); len(gets) != 0 {
					t.Fatalf("GetConfig requests = %#v, want none before invalid resolved labels are rejected", gets)
				}
			})
		}
	}
}

// TestUnitConfigPathsEscapeIdentity proves the ROA path segments escape the
// workspace ID and config key instead of allowing path metacharacters through.
func TestUnitConfigPathsEscapeIdentity(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodGet {
			return http.StatusOK, map[string]interface{}{
				"RequestId":    "req-get",
				"WorkspaceId":  "ws/1",
				"CategoryName": "CommonResourceConfig",
				"ConfigKey":    "a/b",
			}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-delete"}
	})
	id := "ws/1:CommonResourceConfig:a/b"
	if _, err := DescribeConfig(context.Background(), apiClient, id, time.Second); err != nil {
		t.Fatalf("DescribeConfig: %v", err)
	}
	if err := DeleteConfig(context.Background(), apiClient, id, "ws/1", "CommonResourceConfig", "a/b", time.Second); err != nil {
		t.Fatalf("DeleteConfig: %v", err)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 || gets[0] != "/api/v1/workspaces/ws%2F1/config" {
		t.Fatalf("GetConfig paths = %#v, want one escaped workspace path", gets)
	}
	if deletes := recorder.requests(http.MethodDelete); len(deletes) != 1 || deletes[0] != "/api/v1/workspaces/ws%2F1/configs/a%2Fb" {
		t.Fatalf("DeleteConfig paths = %#v, want escaped workspace and key paths", deletes)
	}
}

// TestUnitConfigPermissionErrorKeepsState proves a 404 permission error is not
// mistaken for an absent configuration: Read reports the error and keeps the
// live resource in state instead of removing it.
func TestUnitConfigPermissionErrorKeepsState(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission."}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to report the permission error")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("permission error must keep the configuration in state")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GetConfig requests = %#v, want one", gets)
	}
}

// TestUnitConfigWorkspaceMissingRemovesState proves the verified workspace
// not-found code still removes a configuration whose workspace is gone.
func TestUnitConfigWorkspaceMissingRemovesState(t *testing.T) {
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusNotFound, map[string]interface{}{"Code": "100400027", "Message": "Workspace not exists"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected an absent workspace to remove the resource from state")
	}
}

// TestUnitConfigReadRejectsInvalidIDWithoutRequest proves an invalid state ID
// is rejected before any GetConfig request is sent.
func TestUnitConfigReadRejectsInvalidIDWithoutRequest(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "not-a-composite-id",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to reject an invalid resource ID")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 0 {
		t.Fatalf("GetConfig requests = %#v, want none for an invalid ID", gets)
	}
}

// TestUnitConfigReadIDWithNotFoundLiteralKeepsState proves a non-absence error
// whose resource ID merely contains the synthetic text "ResourceNotfound" is
// not mistaken for an absent configuration.
func TestUnitConfigReadIDWithNotFoundLiteralKeepsState(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusForbidden, map[string]interface{}{"RequestId": "req-get", "Code": "Forbidden", "Message": "denied"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-ResourceNotfound:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-ResourceNotfound",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to report the forbidden error")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("a non-absence error must keep the configuration in state")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GetConfig requests = %#v, want one", gets)
	}
}

// TestUnitConfigCreateRejectsExistingEntry proves Create refuses to upsert
// over a live configuration instead of allowing a same-key replacement whose
// old instance would delete the entry just created.
func TestUnitConfigCreateRejectsExistingEntry(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  "oss://bucket/path/",
			"IsDeleted":    false,
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":                configUnitUnknown{},
		"workspace_id":      "ws-1",
		"category_name":     "CommonResourceConfig",
		"config_key":        "tempStoragePath",
		"config_value":      "oss://bucket/path/",
		"labels":            configUnitUnknown{},
		"gmt_create_time":   configUnitUnknown{},
		"gmt_modified_time": configUnitUnknown{},
	})
	configRaw := configUnitObject(t, objType, map[string]interface{}{
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planRaw}}
	r.Create(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to reject an existing configuration")
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 0 {
		t.Fatalf("UpdateConfig requests = %#v, want none for an existing entry", puts)
	}
}

// TestUnitConfigCreateOverSoftDeletedEntry proves a soft-deleted GetConfig
// record counts as absent: Create may write the same key again.
func TestUnitConfigCreateOverSoftDeletedEntry(t *testing.T) {
	gets := 0
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		gets++
		if gets == 1 {
			return http.StatusOK, map[string]interface{}{
				"RequestId":    "req-get-probe",
				"WorkspaceId":  "ws-1",
				"CategoryName": "CommonResourceConfig",
				"ConfigKey":    "tempStoragePath",
				"ConfigValue":  "stale",
				"IsDeleted":    true,
			}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  "oss://bucket/path/",
			"IsDeleted":    false,
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":                configUnitUnknown{},
		"workspace_id":      "ws-1",
		"category_name":     "CommonResourceConfig",
		"config_key":        "tempStoragePath",
		"config_value":      "oss://bucket/path/",
		"labels":            configUnitUnknown{},
		"gmt_create_time":   configUnitUnknown{},
		"gmt_modified_time": configUnitUnknown{},
	})
	configRaw := configUnitObject(t, objType, map[string]interface{}{
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planRaw}}
	r.Create(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics = %v", resp.Diagnostics)
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("UpdateConfig requests = %#v, want one", puts)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
		t.Fatalf("GetConfig requests = %d, want the existence probe and the read-back", len(gets))
	}
}

// TestUnitConfigReadSoftDeletedRemovesState proves a soft-deleted GetConfig
// record is treated as absent: Read removes the resource from state.
func TestUnitConfigReadSoftDeletedRemovesState(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  "stale",
			"IsDeleted":    true,
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected a soft-deleted configuration to remove the resource from state")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GetConfig requests = %#v, want one", gets)
	}
}

// TestUnitConfigReadIdentityMismatchKeepsState reproduces formal review P0
// finding F-07: Read received a 200 GetConfig response whose non-empty
// identity contradicted the addressed identity from the state ID. Read must
// report the mismatch and keep the addressed composite ID and identity fields
// instead of silently rebinding state to the response identity (which would
// propose a ForceNew replacement).
func TestUnitConfigReadIdentityMismatchKeepsState(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "DLCAutoRecycle",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  "other-category-value",
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to report the GetConfig response identity mismatch")
	}
	errors := resp.Diagnostics.Errors()
	if len(errors) == 0 ||
		!strings.Contains(errors[0].Detail(), "CategoryName") ||
		!strings.Contains(errors[0].Detail(), "DLCAutoRecycle") {
		t.Fatalf("Read errors = %v, want the contradicting identity field named", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("an identity mismatch must keep the configuration in state")
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:CommonResourceConfig:tempStoragePath" {
		t.Fatalf("state id = %q, want the addressed composite ID", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "category_name").ValueString(); got != "CommonResourceConfig" {
		t.Fatalf("state category_name = %q, want the addressed category", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "config_value").ValueString(); got != "oss://bucket/path/" {
		t.Fatalf("state config_value = %q, want the prior value unchanged", got)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GetConfig requests = %#v, want one", gets)
	}
}

// TestUnitConfigUpdateReadBackIdentityMismatchKeepsState proves Update refuses
// a write read-back whose response identity differs from the addressed
// identity instead of recording the response identity in state.
func TestUnitConfigUpdateReadBackIdentityMismatchKeepsState(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "DLCAutoRecycle",
			"ConfigKey":    "priorityConfig",
			"ConfigValue":  "5",
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:DSWPriorityConfig:priorityConfig",
		"workspace_id":  "ws-1",
		"category_name": "DSWPriorityConfig",
		"config_key":    "priorityConfig",
		"config_value":  "4",
	})
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:DSWPriorityConfig:priorityConfig",
		"workspace_id":  "ws-1",
		"category_name": "DSWPriorityConfig",
		"config_key":    "priorityConfig",
		"config_value":  "5",
	})
	req := fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}
	resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Update(context.Background(), req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Update to report the read-back identity mismatch")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("a read-back identity mismatch must keep the configuration in state")
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:DSWPriorityConfig:priorityConfig" {
		t.Fatalf("state id = %q, want the addressed composite ID", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "category_name").ValueString(); got != "DSWPriorityConfig" {
		t.Fatalf("state category_name = %q, want the addressed category", got)
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("UpdateConfig requests = %#v, want one", puts)
	}
}

func configUnitShortReconcile(t *testing.T, window time.Duration) {
	t.Helper()
	originalWindow, originalInterval := configReconcileWindow, configReconcileInterval
	configReconcileWindow, configReconcileInterval = window, 10*time.Millisecond
	t.Cleanup(func() {
		configReconcileWindow, configReconcileInterval = originalWindow, originalInterval
	})
}

func configUnitShortDeleteVerify(t *testing.T, window, readTimeout time.Duration) {
	t.Helper()
	originalWindow, originalReadTimeout := configDeleteVerifyWindow, configDeleteVerifyReadTimeout
	configDeleteVerifyWindow, configDeleteVerifyReadTimeout = window, readTimeout
	t.Cleanup(func() {
		configDeleteVerifyWindow, configDeleteVerifyReadTimeout = originalWindow, originalReadTimeout
	})
}

func configUnitCreatePlan(t *testing.T, r fwresource.Resource, value string, labels interface{}) (fwschema.Schema, tftypes.Object, fwresource.CreateRequest, fwresource.CreateResponse) {
	t.Helper()
	resourceSchema, objType := configUnitSchema(t, r)
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":                configUnitUnknown{},
		"workspace_id":      "ws-1",
		"category_name":     "CommonResourceConfig",
		"config_key":        "tempStoragePath",
		"config_value":      value,
		"labels":            labels,
		"gmt_create_time":   configUnitUnknown{},
		"gmt_modified_time": configUnitUnknown{},
	})
	configRaw := configUnitObject(t, objType, map[string]interface{}{
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  value,
		"labels":        labels,
	})
	req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema}}
	return resourceSchema, objType, req, resp
}

// TestUnitConfigCreateReconcilesCommittedWriteAfterDeadline reproduces the
// formal review finding F-06: UpdateConfig commits server-side after the
// operation deadline abandoned the request. Create must reconcile the write
// with an independent GetConfig instead of leaving an orphan.
func TestUnitConfigCreateReconcilesCommittedWriteAfterDeadline(t *testing.T) {
	configUnitShortReconcile(t, 3*time.Second)
	var mu sync.Mutex
	var stored map[string]interface{}
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			// The server accepts the request but answers after the operation
			// deadline: the abandoned call commits a little later.
			time.Sleep(500 * time.Millisecond)
			mu.Lock()
			stored = map[string]interface{}{"ConfigValue": body["ConfigValue"], "Labels": body["Labels"]}
			mu.Unlock()
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		mu.Lock()
		entry := stored
		mu.Unlock()
		if entry == nil {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-get-probe"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  entry["ConfigValue"],
			"Labels":       entry["Labels"],
		}
	})
	r := configUnitResource(t, apiClient)
	labels := []interface{}{map[string]interface{}{"key": "system.team", "value": "tf"}}
	_, _, req, resp := configUnitCreatePlan(t, r, "oss://bucket/path/", labels)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r.Create(ctx, req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics = %v, want the committed write reconciled", resp.Diagnostics)
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("UpdateConfig requests = %#v, want one", puts)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) < 2 {
		t.Fatalf("GetConfig requests = %d, want the existence probe plus the reconciliation read", len(gets))
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:CommonResourceConfig:tempStoragePath" {
		t.Fatalf("state id = %q, want the composite identity", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "config_value").ValueString(); got != "oss://bucket/path/" {
		t.Fatalf("state config_value = %q", got)
	}
	var stateLabels types.Set
	if diags := resp.State.GetAttribute(context.Background(), path.Root("labels"), &stateLabels); diags.HasError() {
		t.Fatalf("reading state labels: %v", diags)
	}
	if stateLabels.IsNull() || len(stateLabels.Elements()) != 1 {
		t.Fatalf("state labels = %v, want the configured system.team label", stateLabels)
	}
}

// TestUnitConfigCreateWriteNotCommittedReportsError proves a timed-out write
// whose absence is confirmed by the reconciliation read still reports the
// error while keeping the identity in state: the service may process the
// request after the window, so the entry must stay trackable.
func TestUnitConfigCreateWriteNotCommittedReportsError(t *testing.T) {
	configUnitShortReconcile(t, 200*time.Millisecond)
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			time.Sleep(500 * time.Millisecond)
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	_, _, req, resp := configUnitCreatePlan(t, r, "oss://bucket/path/", nil)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r.Create(ctx, req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the timed-out write")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("an ambiguous timed-out write must keep the identity in state")
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:CommonResourceConfig:tempStoragePath" {
		t.Fatalf("state id = %q, want the composite identity", got)
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("UpdateConfig requests = %#v, want one", puts)
	}
}

// TestUnitConfigCreateUnreconciledWriteKeepsIdentity proves that when the
// GetConfig reconciliation cannot read the server either, Create still records
// the identity in state so the entry stays trackable.
func TestUnitConfigCreateUnreconciledWriteKeepsIdentity(t *testing.T) {
	configUnitShortReconcile(t, 200*time.Millisecond)
	gets := 0
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			time.Sleep(500 * time.Millisecond)
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		gets++
		if gets == 1 {
			// Existence probe sees an absent entry.
			return http.StatusOK, map[string]interface{}{"RequestId": "req-get-probe"}
		}
		return http.StatusForbidden, map[string]interface{}{"RequestId": "req-get", "Code": "Forbidden", "Message": "denied"}
	})
	r := configUnitResource(t, apiClient)
	_, _, req, resp := configUnitCreatePlan(t, r, "oss://bucket/path/", nil)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r.Create(ctx, req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the failed write")
	}
	if !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "reconciling the write outcome via GetConfig also failed") {
		t.Fatalf("error detail = %q, want the reconciliation failure noted", resp.Diagnostics.Errors()[0].Detail())
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("an unreconciled write must keep the identity in state")
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:CommonResourceConfig:tempStoragePath" {
		t.Fatalf("state id = %q, want the composite identity", got)
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("UpdateConfig requests = %#v, want one", puts)
	}
}

// TestUnitConfigUpdateReconcilesCommittedWrite proves a timed-out in-place
// update that committed server-side is adopted from the reconciliation read.
func TestUnitConfigUpdateReconcilesCommittedWrite(t *testing.T) {
	configUnitShortReconcile(t, 3*time.Second)
	var mu sync.Mutex
	var stored map[string]interface{}
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			time.Sleep(500 * time.Millisecond)
			mu.Lock()
			stored = map[string]interface{}{"ConfigValue": body["ConfigValue"]}
			mu.Unlock()
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		mu.Lock()
		value := "oss://bucket/old/"
		if stored != nil {
			value, _ = stored["ConfigValue"].(string)
		}
		mu.Unlock()
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  value,
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/old/",
	})
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/new/",
	})
	req := fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}
	resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r.Update(ctx, req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics = %v, want the committed write reconciled", resp.Diagnostics)
	}
	if got := configUnitStringAttribute(t, resp.State, "config_value").ValueString(); got != "oss://bucket/new/" {
		t.Fatalf("state config_value = %q, want the reconciled value", got)
	}
}

// TestUnitConfigDeleteReconcilesCommittedDelete proves a timed-out delete that
// committed server-side is recognized from the reconciliation read instead of
// failing the destroy.
func TestUnitConfigDeleteReconcilesCommittedDelete(t *testing.T) {
	configUnitShortReconcile(t, 3*time.Second)
	var mu sync.Mutex
	deleted := false
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			time.Sleep(500 * time.Millisecond)
			mu.Lock()
			deleted = true
			mu.Unlock()
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete"}
		}
		mu.Lock()
		gone := deleted
		mu.Unlock()
		if gone {
			return http.StatusOK, map[string]interface{}{
				"RequestId":    "req-get",
				"WorkspaceId":  "ws-1",
				"CategoryName": "CommonResourceConfig",
				"ConfigKey":    "tempStoragePath",
				"IsDeleted":    true,
			}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  "oss://bucket/path/",
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r.Delete(ctx, req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics = %v, want the committed delete reconciled", resp.Diagnostics)
	}
	if deletes := recorder.requests(http.MethodDelete); len(deletes) != 1 {
		t.Fatalf("DeleteConfig requests = %#v, want one", deletes)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) < 1 {
		t.Fatalf("GetConfig requests = %d, want the reconciliation read", len(gets))
	}
}

// TestUnitConfigDeleteReconcilesSoftDeletedRetry proves a retry that hits an
// already soft-deleted record (a 404 other than the verified not-found code)
// still succeeds because GetConfig reports the record absent.
func TestUnitConfigDeleteReconcilesSoftDeletedRetry(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusNotFound, map[string]interface{}{"RequestId": "req-delete", "Code": "NotFoundErrorProblem", "Message": "not found"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  "stale",
			"IsDeleted":    true,
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics = %v, want the soft-deleted record to count as deleted", resp.Diagnostics)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GetConfig requests = %#v, want one reconciliation read", gets)
	}
}

// TestUnitConfigDeleteWarnsSurvivingRowUnderOtherCategory reproduces the
// reviewed F-06/F-07 behaviour: DeleteConfig returns 200 Count=0 when the
// addressed (category, key) filter matches no row, and a row with the same
// ConfigKey survives under another category. Delete verifies only the
// addressed identity (absent -> success) and reports the sibling row as a
// non-blocking warning instead of failing the destroy.
func TestUnitConfigDeleteWarnsSurvivingRowUnderOtherCategory(t *testing.T) {
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			if got := req.URL.Query().Get("CategoryName"); got != "DSWPriorityConfig" {
				t.Errorf("DeleteConfig CategoryName = %q, want the state category DSWPriorityConfig", got)
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete", "Count": 0}
		}
		query := req.URL.Query()
		if query.Get("CategoryName") == "DLCPriorityConfig" && query.Get("ConfigKey") == "priorityConfig" {
			return http.StatusOK, map[string]interface{}{
				"RequestId":    "req-get",
				"WorkspaceId":  "ws-1",
				"CategoryName": "DLCPriorityConfig",
				"ConfigKey":    "priorityConfig",
				"ConfigValue":  `[{"Type":"Role","Key":"PAI.Developer","Value":"1"}]`,
				"IsDeleted":    false,
			}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:DSWPriorityConfig:priorityConfig",
		"workspace_id":  "ws-1",
		"category_name": "DSWPriorityConfig",
		"config_key":    "priorityConfig",
		"config_value":  `[{"Type":"Role","Key":"PAI.Developer","Value":"1"}]`,
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics = %v, want success when only the addressed identity is gone", resp.Diagnostics)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) == 0 || !strings.Contains(warnings[0].Detail(), "DLCPriorityConfig") {
		t.Fatalf("Delete warnings = %v, want the surviving sibling category named", resp.Diagnostics)
	}
	if deletes := recorder.requests(http.MethodDelete); len(deletes) != 1 {
		t.Fatalf("DeleteConfig requests = %#v, want one", deletes)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1+len(configCategoryNames)-1 {
		t.Fatalf("GetConfig requests = %d, want the addressed read-back plus every other documented category", len(gets))
	}
}

// TestUnitConfigDeleteRejectsAddressStillReadableAfterSuccess proves the
// success path reads the addressed entry back: a configuration that is still
// readable fails the delete so it stays managed.
func TestUnitConfigDeleteRejectsAddressStillReadableAfterSuccess(t *testing.T) {
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  "oss://bucket/path/",
			"IsDeleted":    false,
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Delete diagnostics = none, want an error when GetConfig still returns the addressed entry")
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "still readable") {
		t.Fatalf("Delete error detail = %q, want the still-readable diagnosis", detail)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GetConfig requests = %#v, want one addressed read-back and no category probes", gets)
	}
}

// TestUnitConfigDeleteIdempotentWhenNoRowSurvives proves an idempotent delete
// with the addressed entry already absent and no same-key row under another
// category succeeds without warnings after the addressed read-back and the
// sibling probes.
func TestUnitConfigDeleteIdempotentWhenNoRowSurvives(t *testing.T) {
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete", "Count": 0}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics = %v, want the idempotent delete to succeed", resp.Diagnostics)
	}
	if len(resp.Diagnostics.Warnings()) != 0 {
		t.Fatalf("Delete warnings = %v, want none when no same-key row survives", resp.Diagnostics)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1+len(configCategoryNames)-1 {
		t.Fatalf("GetConfig requests = %d, want the addressed read-back plus every other documented category", len(gets))
	}
	gotCategories := make(map[string]bool)
	for _, category := range recorder.requestCategories(http.MethodGet) {
		gotCategories[category] = true
	}
	for _, category := range configCategoryNames {
		if !gotCategories[category] {
			t.Fatalf("expected GetConfig probe for category %q, got %v", category, gotCategories)
		}
	}
}

// TestUnitConfigDeleteWarnsLiveSiblingEvenWhenRowsRemoved proves a delete of
// an existing row still warns about a live configuration under the sibling
// category (the documented dual-category priorityConfig case) without failing,
// regardless of any removed-row count in the response.
func TestUnitConfigDeleteWarnsLiveSiblingEvenWhenRowsRemoved(t *testing.T) {
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete", "Count": 1}
		}
		if req.URL.Query().Get("CategoryName") == "DSWPriorityConfig" {
			return http.StatusOK, map[string]interface{}{
				"RequestId":    "req-get",
				"WorkspaceId":  "ws-1",
				"CategoryName": "DSWPriorityConfig",
				"ConfigKey":    "priorityConfig",
				"ConfigValue":  `[{"Type":"Role","Key":"PAI.Developer","Value":"1"}]`,
				"IsDeleted":    false,
			}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:DLCPriorityConfig:priorityConfig",
		"workspace_id":  "ws-1",
		"category_name": "DLCPriorityConfig",
		"config_key":    "priorityConfig",
		"config_value":  `[{"Type":"Role","Key":"PAI.Developer","Value":"1"}]`,
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics = %v, want a successful delete", resp.Diagnostics)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) == 0 || !strings.Contains(warnings[0].Detail(), "DSWPriorityConfig") {
		t.Fatalf("Delete warnings = %v, want the live sibling category named", resp.Diagnostics)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1+len(configCategoryNames)-1 {
		t.Fatalf("GetConfig requests = %d, want the addressed read-back plus every other documented category", len(gets))
	}
}

// TestUnitConfigDeleteProbeErrorWarns proves a category probe that fails with
// a non-NotFound error is reported as a warning without blocking a delete
// whose addressed entry is confirmed absent.
func TestUnitConfigDeleteProbeErrorWarns(t *testing.T) {
	apiClient, _ := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete"}
		}
		if req.URL.Query().Get("CategoryName") == "DLCAutoRecycle" {
			return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "invalid parameter"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics = %v, want a warning for a failed informational probe", resp.Diagnostics)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) == 0 || !strings.Contains(warnings[0].Detail(), "Could not check") {
		t.Fatalf("Delete warnings = %v, want the probe failure reported as a warning", resp.Diagnostics)
	}
}

// TestUnitConfigDeleteReadBackErrorKeepsState proves an addressed read-back
// that fails after a successful DeleteConfig keeps the resource in state
// instead of reporting an unconfirmed delete as successful.
func TestUnitConfigDeleteReadBackErrorKeepsState(t *testing.T) {
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete"}
		}
		return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "invalid parameter"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Delete diagnostics = none, want an error when the addressed read-back fails")
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "reading back") {
		t.Fatalf("Delete error detail = %q, want the read-back failure diagnosis", detail)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GetConfig requests = %#v, want one addressed read-back and no category probes", gets)
	}
}

// TestUnitConfigDeleteVerificationUsesIndependentBudget proves the
// confirmation read-back runs on its own budget: DeleteConfig consumes most of
// the configured delete timeout, yet the addressed read-back still runs to
// completion and confirms the absent entry.
func TestUnitConfigDeleteVerificationUsesIndependentBudget(t *testing.T) {
	configUnitShortDeleteVerify(t, time.Second, time.Second)
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			time.Sleep(80 * time.Millisecond)
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete", "Count": 1}
		}
		if req.URL.Query().Get("CategoryName") == "CommonResourceConfig" {
			time.Sleep(120 * time.Millisecond)
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
		"timeouts":      map[string]interface{}{"delete": "150ms"},
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics = %v, want success when the confirmation read fits its own budget", resp.Diagnostics)
	}
	if len(resp.Diagnostics.Warnings()) != 0 {
		t.Fatalf("Delete warnings = %v, want none when the addressed entry is confirmed absent", resp.Diagnostics)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 6 {
		t.Fatalf("GetConfig requests = %#v, want the addressed read-back plus every other documented category", gets)
	}
}

// TestUnitConfigDeleteVerificationBudgetExhaustedKeepsState proves an already
// exhausted verification budget fails the delete and keeps the resource in
// state instead of reporting an unconfirmed delete as successful, and sends no
// GetConfig request on the expired budget.
func TestUnitConfigDeleteVerificationBudgetExhaustedKeepsState(t *testing.T) {
	configUnitShortDeleteVerify(t, -time.Second, time.Second)
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete", "Count": 0}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Delete diagnostics = none, want an error when verification has no budget left")
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "verification budget exhausted") {
		t.Fatalf("Delete error detail = %q, want the exhausted verification budget diagnosis", detail)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 0 {
		t.Fatalf("GetConfig requests = %#v, want none on an exhausted verification budget", gets)
	}
}

// TestUnitConfigDeleteVerificationWindowExhaustedKeepsState proves a blocking
// confirmation read is aborted at its own window and fails the delete so the
// resource stays in state instead of reporting an unconfirmed delete.
func TestUnitConfigDeleteVerificationWindowExhaustedKeepsState(t *testing.T) {
	configUnitShortDeleteVerify(t, 200*time.Millisecond, 150*time.Millisecond)
	apiClient, _ := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-delete"}
		}
		select {
		case <-req.Context().Done():
		case <-time.After(2 * time.Second):
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}

	start := time.Now()
	r.Delete(context.Background(), req, &resp)
	elapsed := time.Since(start)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Delete diagnostics = none, want an error when the confirmation read hits its own window")
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "reading back") {
		t.Fatalf("Delete error detail = %q, want the read-back failure diagnosis", detail)
	}
	if elapsed >= 1500*time.Millisecond {
		t.Fatalf("Delete took %s, want the blocking read-back aborted by the 200ms verification window", elapsed)
	}
}

// TestUnitConfigCreateLateCommitAfterReconcileWindowKeepsIdentity covers a
// write that commits after the reconciliation window: Create reports the
// failure but keeps the identity, and a later refresh adopts the entry instead
// of leaving an orphan.
func TestUnitConfigCreateLateCommitAfterReconcileWindowKeepsIdentity(t *testing.T) {
	configUnitShortReconcile(t, 200*time.Millisecond)
	var mu sync.Mutex
	var stored map[string]interface{}
	committed := make(chan struct{})
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			// Commit after the client aborts and after the reconcile window.
			time.Sleep(350 * time.Millisecond)
			mu.Lock()
			stored = map[string]interface{}{"ConfigValue": body["ConfigValue"]}
			mu.Unlock()
			close(committed)
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		mu.Lock()
		entry := stored
		mu.Unlock()
		if entry == nil {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  entry["ConfigValue"],
		}
	})
	r := configUnitResource(t, apiClient)
	_, _, req, resp := configUnitCreatePlan(t, r, "oss://bucket/path/", nil)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	r.Create(ctx, req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the unresolved write")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("a late-committing write must keep the identity in state")
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:CommonResourceConfig:tempStoragePath" {
		t.Fatalf("state id = %q, want the composite identity", got)
	}

	// Wait for the server-side commit, then refresh the kept state: the entry
	// must be adopted rather than orphaned.
	<-committed
	readReq := fwresource.ReadRequest{State: resp.State}
	readResp := fwresource.ReadResponse{State: resp.State}
	r.Read(context.Background(), readReq, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v, want the late-committed entry adopted", readResp.Diagnostics)
	}
	if got := configUnitStringAttribute(t, readResp.State, "config_value").ValueString(); got != "oss://bucket/path/" {
		t.Fatalf("refreshed state config_value = %q, want the committed value", got)
	}
	if got := configUnitStringAttribute(t, readResp.State, "id").ValueString(); got != "ws-1:CommonResourceConfig:tempStoragePath" {
		t.Fatalf("refreshed state id = %q, want the composite identity", got)
	}
}

// TestUnitConfigUpdatePreSendCancellationSkipsReconcile proves an update on an
// already-ended context never sends a request and does not spend the reconcile
// window on reads.
func TestUnitConfigUpdatePreSendCancellationSkipsReconcile(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "unexpected"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/old/",
	})
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/new/",
	})
	req := fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}
	resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r.Update(ctx, req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Update to report the cancelled write")
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 0 {
		t.Fatalf("UpdateConfig requests = %#v, want none on a cancelled context", puts)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 0 {
		t.Fatalf("GetConfig requests = %#v, want no reconciliation read for an unsent write", gets)
	}
}

// TestUnitConfigDeletePreSendCancellationSkipsReconcile proves a delete on an
// already-ended context never sends a request and does not spend the reconcile
// window on reads.
func TestUnitConfigDeletePreSendCancellationSkipsReconcile(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "unexpected"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r.Delete(ctx, req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Delete to report the cancelled call")
	}
	if deletes := recorder.requests(http.MethodDelete); len(deletes) != 0 {
		t.Fatalf("DeleteConfig requests = %#v, want none on a cancelled context", deletes)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 0 {
		t.Fatalf("GetConfig requests = %#v, want no reconciliation read for an unsent delete", gets)
	}
}

// TestUnitConfigWriteOutcomeUnknownClassifies covers the write-failure
// classification table: context errors wrapped by RoaWithContext must stay an
// unknown outcome, while pre-send configuration errors and refused writes are
// known failures.
func TestUnitConfigWriteOutcomeUnknownClassifies(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"wrapped deadline", &errs.ComplexError{Cause: &tfclient.RoaRequestConfigError{Err: context.DeadlineExceeded}}, true},
		{"wrapped cancel", &errs.ComplexError{Cause: &tfclient.RoaRequestConfigError{Err: context.Canceled}}, true},
		{"endpoint config error", &errs.ComplexError{Cause: &tfclient.RoaRequestConfigError{Err: stderrors.New("missing endpoint")}}, false},
		{"transport", &errs.ComplexError{Cause: &tfclient.RoaTransportError{Err: io.EOF}}, true},
		{"decode", &errs.ComplexError{Cause: &tfclient.RoaResponseDecodeError{Err: io.ErrUnexpectedEOF}}, true},
		{"not sent", fmt.Errorf("%w: %w", context.Canceled, errConfigWriteNotSent), false},
		{"plain context deadline", context.DeadlineExceeded, true},
	}
	for _, tc := range cases {
		if got := configWriteOutcomeUnknown(tc.err); got != tc.want {
			t.Errorf("%s: configWriteOutcomeUnknown = %v, want %v", tc.name, got, tc.want)
		}
	}
	if got := configReconcileWindowFor(&errs.ComplexError{Cause: &tfclient.RoaRequestConfigError{Err: context.Canceled}}); got != 0 {
		t.Errorf("cancelled write reconcile window = %v, want a single read", got)
	}
	if got := configReconcileWindowFor(&errs.ComplexError{Cause: context.DeadlineExceeded}); got != configReconcileWindow {
		t.Errorf("deadline write reconcile window = %v, want %v", got, configReconcileWindow)
	}
}

func configUnitTimeoutForOperation(t *testing.T, value timeouts.Value, operation string, fallback time.Duration) time.Duration {
	t.Helper()
	ctx := context.Background()
	var (
		got      time.Duration
		hasError bool
	)
	switch operation {
	case "create":
		var diagnostics diag.Diagnostics
		got, diagnostics = value.Create(ctx, fallback)
		hasError = diagnostics.HasError()
	case "read":
		var diagnostics diag.Diagnostics
		got, diagnostics = value.Read(ctx, fallback)
		hasError = diagnostics.HasError()
	case "update":
		var diagnostics diag.Diagnostics
		got, diagnostics = value.Update(ctx, fallback)
		hasError = diagnostics.HasError()
	case "delete":
		var diagnostics diag.Diagnostics
		got, diagnostics = value.Delete(ctx, fallback)
		hasError = diagnostics.HasError()
	default:
		t.Fatalf("unknown timeout operation %q", operation)
	}
	if hasError {
		t.Fatalf("%s timeout accessor reported an error", operation)
	}
	return got
}

// TestUnitConfigTimeoutsSchema covers QA-01: the resource declares the official
// Framework timeouts block with all four lifecycle operations, validates the Go
// duration format through the module's own validator, and keeps legacy null and
// configured values decodable with the 5m default.
func TestUnitConfigTimeoutsSchema(t *testing.T) {
	ctx := context.Background()
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "req"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	block, ok := resourceSchema.Blocks["timeouts"].(fwschema.SingleNestedBlock)
	if !ok {
		t.Fatalf("timeouts block has type %T", resourceSchema.Blocks["timeouts"])
	}
	if _, ok := block.CustomType.(timeouts.Type); !ok {
		t.Fatalf("timeouts CustomType = %T, want timeouts.Type", block.CustomType)
	}
	if len(block.Attributes) != 4 {
		t.Fatalf("timeouts has %d attributes, want create/read/update/delete", len(block.Attributes))
	}
	for _, operation := range []string{"create", "read", "update", "delete"} {
		attribute, ok := block.Attributes[operation].(fwschema.StringAttribute)
		if !ok {
			t.Fatalf("timeouts.%s has type %T", operation, block.Attributes[operation])
		}
		for _, testCase := range []struct {
			value     string
			wantError bool
		}{
			{value: "10m"},
			{value: "0s"},
			{value: "-1m"},
			{value: "soon", wantError: true},
		} {
			var validatorResp validator.StringResponse
			for _, attributeValidator := range attribute.Validators {
				attributeValidator.ValidateString(ctx, validator.StringRequest{
					Path:        path.Root("timeouts").AtName(operation),
					ConfigValue: types.StringValue(testCase.value),
				}, &validatorResp)
			}
			if validatorResp.Diagnostics.HasError() != testCase.wantError {
				t.Fatalf("timeouts.%s=%q validation error = %v, want %v", operation, testCase.value, validatorResp.Diagnostics.HasError(), testCase.wantError)
			}
		}
	}

	nullState := tfsdk.State{Schema: resourceSchema, Raw: configUnitObject(t, objType, map[string]interface{}{
		"id": "ws-1:CommonResourceConfig:tempStoragePath",
	})}
	var nullTimeouts timeouts.Value
	if diagnostics := nullState.GetAttribute(ctx, path.Root("timeouts"), &nullTimeouts); diagnostics.HasError() {
		t.Fatalf("decoding null timeouts: %v", diagnostics)
	}
	if !nullTimeouts.IsNull() {
		t.Fatal("legacy null timeouts did not remain null")
	}
	for _, operation := range []string{"create", "read", "update", "delete"} {
		if got := configUnitTimeoutForOperation(t, nullTimeouts, operation, configDefaultTimeout); got != configDefaultTimeout {
			t.Fatalf("default %s timeout = %s, want %s", operation, got, configDefaultTimeout)
		}
	}

	configuredState := tfsdk.State{Schema: resourceSchema, Raw: configUnitObject(t, objType, map[string]interface{}{
		"id":       "ws-1:CommonResourceConfig:tempStoragePath",
		"timeouts": map[string]interface{}{"create": "10m", "read": "11m", "update": "12m", "delete": "13m"},
	})}
	var configured timeouts.Value
	if diagnostics := configuredState.GetAttribute(ctx, path.Root("timeouts"), &configured); diagnostics.HasError() {
		t.Fatalf("decoding configured timeouts: %v", diagnostics)
	}
	for operation, want := range map[string]time.Duration{"create": 10 * time.Minute, "read": 11 * time.Minute, "update": 12 * time.Minute, "delete": 13 * time.Minute} {
		if got := configUnitTimeoutForOperation(t, configured, operation, configDefaultTimeout); got != want {
			t.Fatalf("configured %s timeout = %s, want %s", operation, got, want)
		}
	}
}

// TestUnitConfigLifecycleStateRetainsTimeouts covers QA-01 state retention:
// Create, Read and Update rebuild the model from API responses while keeping
// the configured timeouts block intact.
func TestUnitConfigLifecycleStateRetainsTimeouts(t *testing.T) {
	var mu sync.Mutex
	created := false
	value := "oss://bucket/path/"
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		if method == http.MethodPut {
			created = true
			if v, ok := body["ConfigValue"].(string); ok {
				value = v
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		if !created {
			// Existence probe sees an absent entry.
			return http.StatusOK, map[string]interface{}{"RequestId": "req-get-probe"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":    "req-get",
			"WorkspaceId":  "ws-1",
			"CategoryName": "CommonResourceConfig",
			"ConfigKey":    "tempStoragePath",
			"ConfigValue":  value,
		}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)

	createPlan := configUnitObject(t, objType, map[string]interface{}{
		"id":                configUnitUnknown{},
		"workspace_id":      "ws-1",
		"category_name":     "CommonResourceConfig",
		"config_key":        "tempStoragePath",
		"config_value":      value,
		"labels":            configUnitUnknown{},
		"gmt_create_time":   configUnitUnknown{},
		"gmt_modified_time": configUnitUnknown{},
		"timeouts":          map[string]interface{}{"create": "2m"},
	})
	createConfig := configUnitObject(t, objType, map[string]interface{}{
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  value,
		"timeouts":      map[string]interface{}{"create": "2m"},
	})
	createResp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: createPlan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: createConfig},
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics = %v", createResp.Diagnostics)
	}
	var createTimeouts timeouts.Value
	if diagnostics := createResp.State.GetAttribute(context.Background(), path.Root("timeouts"), &createTimeouts); diagnostics.HasError() {
		t.Fatalf("reading Create state timeouts: %v", diagnostics)
	}
	if got := configUnitTimeoutForOperation(t, createTimeouts, "create", configDefaultTimeout); got != 2*time.Minute {
		t.Fatalf("Create state create timeout = %s, want 2m", got)
	}

	readState := createResp.State
	readResp := fwresource.ReadResponse{State: createResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: readState}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v", readResp.Diagnostics)
	}
	var readTimeouts timeouts.Value
	if diagnostics := readResp.State.GetAttribute(context.Background(), path.Root("timeouts"), &readTimeouts); diagnostics.HasError() {
		t.Fatalf("reading Read state timeouts: %v", diagnostics)
	}
	if got := configUnitTimeoutForOperation(t, readTimeouts, "create", configDefaultTimeout); got != 2*time.Minute {
		t.Fatalf("Read state create timeout = %s, want 2m", got)
	}

	updateState := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  value,
		"timeouts":      map[string]interface{}{"create": "2m"},
	})
	updatePlan := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/updated/",
		"timeouts":      map[string]interface{}{"update": "3m"},
	})
	updateResp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: updatePlan},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: updatePlan},
		State:  tfsdk.State{Schema: resourceSchema, Raw: updateState},
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics = %v", updateResp.Diagnostics)
	}
	var updateTimeouts timeouts.Value
	if diagnostics := updateResp.State.GetAttribute(context.Background(), path.Root("timeouts"), &updateTimeouts); diagnostics.HasError() {
		t.Fatalf("reading Update state timeouts: %v", diagnostics)
	}
	if got := configUnitTimeoutForOperation(t, updateTimeouts, "update", configDefaultTimeout); got != 3*time.Minute {
		t.Fatalf("Update state update timeout = %s, want 3m", got)
	}
	if got := configUnitStringAttribute(t, updateResp.State, "config_value").ValueString(); got != "oss://bucket/updated/" {
		t.Fatalf("Update state config_value = %q, want the updated value", got)
	}
}

// TestUnitConfigConfiguredCreateTimeoutBoundsBlockingWrite covers QA-01 with a
// discriminating counterexample: a blocking UpdateConfig returns far faster
// with a 150ms create timeout than the default 5m budget would allow, and the
// identity plus timeout configuration stay in state.
func TestUnitConfigConfiguredCreateTimeoutBoundsBlockingWrite(t *testing.T) {
	configUnitShortReconcile(t, 200*time.Millisecond)
	aborted := make(chan struct{}, 1)
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPut {
			select {
			case <-req.Context().Done():
				aborted <- struct{}{}
			case <-time.After(2 * time.Second):
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req-put"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":                configUnitUnknown{},
		"workspace_id":      "ws-1",
		"category_name":     "CommonResourceConfig",
		"config_key":        "tempStoragePath",
		"config_value":      "oss://bucket/path/",
		"labels":            configUnitUnknown{},
		"gmt_create_time":   configUnitUnknown{},
		"gmt_modified_time": configUnitUnknown{},
		"timeouts":          map[string]interface{}{"create": "150ms"},
	})
	configRaw := configUnitObject(t, objType, map[string]interface{}{
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
		"timeouts":      map[string]interface{}{"create": "150ms"},
	})
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema}}

	start := time.Now()
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
	}, &resp)
	elapsed := time.Since(start)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the 150ms create timeout to fail the blocking write")
	}
	if elapsed >= 1500*time.Millisecond {
		t.Fatalf("Create elapsed %s, want the configured 150ms timeout to bound the blocking write", elapsed)
	}
	select {
	case <-aborted:
	case <-time.After(2 * time.Second):
		t.Fatal("the blocking UpdateConfig request was not aborted by the configured create timeout")
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("UpdateConfig requests = %#v, want one", puts)
	}
	var preserved timeouts.Value
	if diagnostics := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &preserved); diagnostics.HasError() {
		t.Fatalf("reading preserved timeouts: %v", diagnostics)
	}
	if got := configUnitTimeoutForOperation(t, preserved, "create", configDefaultTimeout); got != 150*time.Millisecond {
		t.Fatalf("state create timeout = %s, want 150ms", got)
	}
}

// TestUnitConfigReadCancellationAbortsGetConfig covers N-09 on the normal Read
// path: cancelling the operation aborts the in-flight GetConfig HTTP request
// instead of leaving it running after RetryWithPolicy returns.
func TestUnitConfigReadCancellationAbortsGetConfig(t *testing.T) {
	started := make(chan struct{})
	aborted := make(chan struct{})
	apiClient, _ := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		close(started)
		<-req.Context().Done()
		close(aborted)
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		r.Read(ctx, req, &resp)
		close(done)
	}()
	<-started
	cancel()

	select {
	case <-aborted:
	case <-time.After(2 * time.Second):
		t.Fatal("the blocking GetConfig request was not aborted by context cancellation")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Read did not return after cancellation")
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to report the cancelled GetConfig")
	}
}

// TestUnitConfigReadTimeoutAbortsBlockingGetConfig covers N-09 on deadline: the
// configured read timeout bounds the HTTP request itself and reports an error.
func TestUnitConfigReadTimeoutAbortsBlockingGetConfig(t *testing.T) {
	aborted := make(chan struct{}, 1)
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		select {
		case <-req.Context().Done():
			aborted <- struct{}{}
		case <-time.After(2 * time.Second):
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
		"timeouts":      map[string]interface{}{"read": "150ms"},
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}

	start := time.Now()
	r.Read(context.Background(), req, &resp)
	elapsed := time.Since(start)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the 150ms read timeout to fail the blocking GetConfig")
	}
	if elapsed >= 1500*time.Millisecond {
		t.Fatalf("Read elapsed %s, want the configured 150ms timeout to bound GetConfig", elapsed)
	}
	select {
	case <-aborted:
	case <-time.After(2 * time.Second):
		t.Fatal("the blocking GetConfig request was not aborted by the configured read timeout")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GetConfig requests = %#v, want one", gets)
	}
}

// TestUnitConfigReadRejectsUnparsableTimeout proves a malformed timeout in
// state reports the official accessor diagnostic before any API call.
func TestUnitConfigReadRejectsUnparsableTimeout(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "unexpected"}
	})
	r := configUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	stateRaw := configUnitObject(t, objType, map[string]interface{}{
		"id":            "ws-1:CommonResourceConfig:tempStoragePath",
		"workspace_id":  "ws-1",
		"category_name": "CommonResourceConfig",
		"config_key":    "tempStoragePath",
		"config_value":  "oss://bucket/path/",
		"timeouts":      map[string]interface{}{"read": "soon"},
	})
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected a malformed read timeout to be reported")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 0 {
		t.Fatalf("GetConfig requests = %#v, want none for a malformed timeout", gets)
	}
}

// TestUnitConfigReadZeroAndNegativeTimeoutsExpireImmediately covers CAND-02:
// the official validator accepts 0s and negative durations, and the accessor
// returns them verbatim. Read must treat them like the other lifecycle entries
// do through context.WithTimeout: the budget is already expired and no request
// is sent.
func TestUnitConfigReadZeroAndNegativeTimeoutsExpireImmediately(t *testing.T) {
	for _, configured := range []string{"0s", "-1m"} {
		t.Run(configured, func(t *testing.T) {
			apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"RequestId": "unexpected"}
			})
			r := configUnitResource(t, apiClient)
			resourceSchema, objType := configUnitSchema(t, r)
			stateRaw := configUnitObject(t, objType, map[string]interface{}{
				"id":            "ws-1:CommonResourceConfig:tempStoragePath",
				"workspace_id":  "ws-1",
				"category_name": "CommonResourceConfig",
				"config_key":    "tempStoragePath",
				"config_value":  "oss://bucket/path/",
				"timeouts":      map[string]interface{}{"read": configured},
			})
			req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
			resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}

			start := time.Now()
			r.Read(context.Background(), req, &resp)
			elapsed := time.Since(start)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected Read to report the expired %s timeout", configured)
			}
			if elapsed >= 500*time.Millisecond {
				t.Fatalf("Read elapsed %s for %s, want an immediately expired budget", elapsed, configured)
			}
			if gets := recorder.requests(http.MethodGet); len(gets) != 0 {
				t.Fatalf("GetConfig requests = %#v, want none for an expired timeout", gets)
			}
		})
	}
}

// TestUnitConfigReconcileReadTimeoutAbortsBlockingGetConfig covers N-09 on the
// reconciliation path: the single-read cap bounds the actual HTTP request so a
// blocking GetConfig cannot extend a reconciliation past its window.
func TestUnitConfigReconcileReadTimeoutAbortsBlockingGetConfig(t *testing.T) {
	configUnitShortReconcile(t, 250*time.Millisecond)
	originalReadTimeout := configReconcileReadTimeout
	configReconcileReadTimeout = 150 * time.Millisecond
	t.Cleanup(func() { configReconcileReadTimeout = originalReadTimeout })

	aborted := make(chan struct{}, 4)
	apiClient, recorder := configUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		select {
		case <-req.Context().Done():
			aborted <- struct{}{}
		case <-time.After(2 * time.Second):
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
	})

	start := time.Now()
	object, readErr, decided := configReconcileWrite(context.Background(), apiClient, "ws-1:CommonResourceConfig:tempStoragePath", 250*time.Millisecond, func(object map[string]interface{}, readErr error) bool {
		return false
	})
	elapsed := time.Since(start)

	if decided || object != nil {
		t.Fatalf("reconcile = (object=%v, decided=%v), want an undecided absent result", object, decided)
	}
	if elapsed >= 1500*time.Millisecond {
		t.Fatalf("configReconcileWrite elapsed %s, want the read cap to bound blocking GetConfig calls", elapsed)
	}
	select {
	case <-aborted:
	case <-time.After(2 * time.Second):
		t.Fatal("the blocking reconciliation GetConfig was not aborted by the read cap")
	}
	if readErr == nil {
		t.Fatal("reconcile read error = nil, want the read-cap failure")
	}
	if errs.IsProviderNotFound(readErr) {
		t.Fatalf("reconcile read error = %v, want the read-cap timeout rather than NotFound", readErr)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) == 0 {
		t.Fatal("expected at least one reconciliation GetConfig request")
	}
}

// TestUnitConfigReconcileWriteDistinguishesAbsentAndDone covers the O-37
// cleanup: an absent entry and a matching entry are both returned to the state
// waiter as non-nil outcomes, with the probe deciding the target.
func TestUnitConfigReconcileWriteDistinguishesAbsentAndDone(t *testing.T) {
	t.Run("absent", func(t *testing.T) {
		configUnitShortReconcile(t, 200*time.Millisecond)
		apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
		})
		object, readErr, decided := configReconcileWrite(context.Background(), apiClient, "ws-1:CommonResourceConfig:tempStoragePath", 200*time.Millisecond, func(object map[string]interface{}, readErr error) bool {
			return errs.IsProviderNotFound(readErr)
		})
		if !decided || object != nil || !errs.IsProviderNotFound(readErr) {
			t.Fatalf("reconcile absent = (object=%v, err=%v, decided=%v), want decided NotFound", object, readErr, decided)
		}
	})

	t.Run("done", func(t *testing.T) {
		configUnitShortReconcile(t, 200*time.Millisecond)
		apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"RequestId":    "req-get",
				"WorkspaceId":  "ws-1",
				"CategoryName": "CommonResourceConfig",
				"ConfigKey":    "tempStoragePath",
				"ConfigValue":  "oss://bucket/path/",
			}
		})
		object, readErr, decided := configReconcileWrite(context.Background(), apiClient, "ws-1:CommonResourceConfig:tempStoragePath", 200*time.Millisecond, func(object map[string]interface{}, readErr error) bool {
			return readErr == nil && object != nil
		})
		if !decided || readErr != nil || object == nil {
			t.Fatalf("reconcile done = (object=%v, err=%v, decided=%v), want decided object", object, readErr, decided)
		}
		if value, _ := object["ConfigValue"].(string); value != "oss://bucket/path/" {
			t.Fatalf("reconciled ConfigValue = %q", value)
		}
	})

	t.Run("pending", func(t *testing.T) {
		configUnitShortReconcile(t, 80*time.Millisecond)
		apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-get"}
		})
		object, _, decided := configReconcileWrite(context.Background(), apiClient, "ws-1:CommonResourceConfig:tempStoragePath", 80*time.Millisecond, func(object map[string]interface{}, readErr error) bool {
			return false
		})
		if decided || object != nil {
			t.Fatalf("reconcile pending = (object=%v, decided=%v), want undecided absent", object, decided)
		}
	})
}

// TestUnitConfigWritePolicySingleTransportBudget covers N-11: a persistent ROA
// transport failure consumes one bounded retry budget (3 retries, 4 attempts),
// never a custom budget followed by a transient one.
func TestUnitConfigWritePolicySingleTransportBudget(t *testing.T) {
	fastPolicy := func() helper.RetryPolicy {
		policy := configWritePolicy()
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = time.Millisecond
		return policy
	}
	for name, transportErr := range map[string]error{
		"eof":         &tfclient.RoaTransportError{Err: io.EOF},
		"unexpected":  &tfclient.RoaTransportError{Err: io.ErrUnexpectedEOF},
		"dial-refuse": &tfclient.RoaTransportError{Err: stderrors.New("dial tcp: connection refused")},
	} {
		t.Run(name, func(t *testing.T) {
			if class := helper.ClassifyRetryError(transportErr, configWritePolicy().ExtraRetryable); class == helper.RetryClassNonRetryable {
				t.Fatalf("%s was classified as non-retryable", name)
			}
			if name != "dial-refuse" {
				if class := helper.ClassifyRetryError(transportErr, configWritePolicy().ExtraRetryable); class != helper.RetryClassTransientInfra {
					t.Fatalf("%s classification = %s, want transient_infra (single shared budget)", name, class)
				}
			}
			attempts := 0
			_, err := helper.RetryWithPolicy(context.Background(), 5*time.Second, fastPolicy(), func() (struct{}, error) {
				attempts++
				return struct{}{}, transportErr
			})
			if err == nil {
				t.Fatal("expected the persistent transport failure to be returned")
			}
			if want := 1 + configWriteTransportRetries; attempts != want {
				t.Fatalf("%s attempts = %d, want %d (one shared transport retry budget)", name, attempts, want)
			}
		})
	}
}
