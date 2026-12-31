package cloudmonitorservice

// These unit tests cover the private helpers of the maintain window resource
// that public entry points cannot reach deterministically without cloud calls
// or fault injection:
//   - maintainWindowRequestBody: per-field update clearing and expression
//     removal branches, plus the retained effect_time_range;
//   - maintainWindowStateFromObject / maintainWindowPersistPlanIdentity: the
//     unknown-settling fallback and cleared-field read-back mapping;
//   - maintainWindowAbsent / MaintainWindowDestroyCheck: the CMS business
//     absence-code classification and the cleanup identity chain used by the
//     acceptance CheckDestroy check;
//   - maintainWindowScanExactNameMatches / maintainWindowResolveCreatedID: the
//     exact-name selection and nextToken pagination of the create-id recovery;
//   - maintainWindowCreateOutcomeUncertain: the classification deciding whether
//     a failed create may still have been committed and needs the create-id
//     recovery;
//   - maintainWindowFind / operation timeouts: the read retry policy and the
//     single operation deadline shared across stages.
// The acceptance tests cover the remaining public lifecycle and validation paths.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitMaintainWindowRequestBodyClearsRemovedExpression(t *testing.T) {
	conditionType := types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}
	conditions := types.ListValueMust(conditionType, []attr.Value{
		types.ObjectValueMust(maintainWindowConditionAttrTypes, map[string]attr.Value{
			"field": types.StringValue("labels.alertname"),
			"op":    types.StringValue("EQ"),
			"value": types.StringValue("CRITICAL"),
		}),
	})
	planFilter := types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
		"expression": types.StringNull(),
		"relation":   types.StringValue("OR"),
		"conditions": conditions,
	})
	priorFilter := types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
		"expression": types.StringValue("1 and 2"),
		"relation":   types.StringValue("AND"),
		"conditions": conditions,
	})
	plan := maintainWindowResourceModel{
		MaintainWindowName: types.StringValue("maintain-window"),
		FilterSetting:      planFilter,
	}
	prior := maintainWindowResourceModel{FilterSetting: priorFilter}

	body, diags := maintainWindowRequestBody(plan, &prior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	filterSetting, ok := body["filterSetting"].(map[string]interface{})
	if !ok {
		t.Fatalf("filterSetting missing from body: %v", body)
	}
	if got, ok := filterSetting["expression"]; !ok || got != "" {
		t.Fatalf("removed expression must be sent as an explicit empty string, got %v (present=%v)", got, ok)
	}
	if got := filterSetting["relation"]; got != "OR" {
		t.Fatalf("relation must be sent as configured, got %v", got)
	}

	createBody, diags := maintainWindowRequestBody(plan, nil)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	createFilter := createBody["filterSetting"].(map[string]interface{})
	if _, ok := createFilter["expression"]; ok {
		t.Fatalf("create must omit an unconfigured expression, got %v", createFilter["expression"])
	}

	keptPlan := plan
	keptPlan.FilterSetting = types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
		"expression": types.StringValue("1 or 2"),
		"relation":   types.StringValue("OR"),
		"conditions": conditions,
	})
	keptBody, diags := maintainWindowRequestBody(keptPlan, &prior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if got := keptBody["filterSetting"].(map[string]interface{})["expression"]; got != "1 or 2" {
		t.Fatalf("configured expression must be sent, got %v", got)
	}
}

func TestUnitMaintainWindowStateFallbackSettlesUnknown(t *testing.T) {
	fallback := maintainWindowResourceModel{
		MaintainWindowName: types.StringValue("maintain-window"),
		Workspace:          types.StringValue("workspace"),
		Description:        types.StringUnknown(),
		Effective:          types.StringUnknown(),
		StartTime:          types.StringUnknown(),
		EndTime:            types.StringUnknown(),
		EffectTimeRange:    types.ListUnknown(maintainWindowEffectTimeRangeObjectType),
		FilterSetting: types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
			"expression": types.StringUnknown(),
			"relation":   types.StringUnknown(),
			"conditions": types.ListNull(types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}),
		}),
		RegionId:   types.StringUnknown(),
		Enable:     types.BoolUnknown(),
		UserId:     types.StringUnknown(),
		CreateTime: types.StringUnknown(),
		UpdateTime: types.StringUnknown(),
	}
	object := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"enable":             true,
	}

	model := maintainWindowStateFromObject(object, "window-id", "workspace", "cn-shanghai", &fallback, nil)
	for name, value := range map[string]attr.Value{
		"description":       model.Description,
		"effective":         model.Effective,
		"start_time":        model.StartTime,
		"end_time":          model.EndTime,
		"effect_time_range": model.EffectTimeRange,
		"filter_setting":    model.FilterSetting,
	} {
		if value.IsUnknown() {
			t.Fatalf("%s must not be stored as unknown", name)
		}
	}
	if !model.Description.IsNull() || !model.Effective.IsNull() || !model.StartTime.IsNull() || !model.EndTime.IsNull() {
		t.Fatalf("unconfigured optional strings must settle to null, got %v %v %v %v",
			model.Description, model.Effective, model.StartTime, model.EndTime)
	}
	if !model.EffectTimeRange.IsNull() {
		t.Fatalf("an unknown effect_time_range must not fall back into state, got %v", model.EffectTimeRange)
	}
	for key, value := range model.FilterSetting.Attributes() {
		if value.IsUnknown() {
			t.Fatalf("filter_setting.%s must not be stored as unknown", key)
		}
	}

	identity := maintainWindowResourceModel{
		Description:     types.StringUnknown(),
		Effective:       types.StringUnknown(),
		StartTime:       types.StringUnknown(),
		EndTime:         types.StringUnknown(),
		EffectTimeRange: types.ListUnknown(maintainWindowEffectTimeRangeObjectType),
		FilterSetting: types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
			"expression": types.StringUnknown(),
			"relation":   types.StringUnknown(),
			"conditions": types.ListNull(types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}),
		}),
		Enable:     types.BoolUnknown(),
		UserId:     types.StringUnknown(),
		CreateTime: types.StringUnknown(),
		UpdateTime: types.StringUnknown(),
	}
	maintainWindowPersistPlanIdentity(&identity, "window-id", "workspace", "cn-shanghai")
	for name, value := range map[string]attr.Value{
		"description": identity.Description,
		"effective":   identity.Effective,
		"start_time":  identity.StartTime,
		"end_time":    identity.EndTime,
		"enable":      identity.Enable,
		"user_id":     identity.UserId,
		"create_time": identity.CreateTime,
		"update_time": identity.UpdateTime,
	} {
		if value.IsUnknown() {
			t.Fatalf("%s must be settled before persisting a fallback state", name)
		}
	}
	if identity.Id.ValueString() != "window-id:workspace" {
		t.Fatalf("unexpected persisted id %q", identity.Id.ValueString())
	}
}

func TestUnitMaintainWindowAbsentCodes(t *testing.T) {
	absentCodes := []string{"NotFound", "MaintainWindowNotExists", "MaintainWindowNotExist", "MaintainWindow.NotFound", "ResourceNotFound", "Workspace.NotFound", "WorkspaceNotExist", "Environment.NotFound", "EnvironmentNotExist", "404"}
	for _, code := range absentCodes {
		if !maintainWindowAbsent(&tea.SDKError{Code: tea.String(code), StatusCode: tea.Int(404)}) {
			t.Fatalf("code %s with status 404 must be classified as absent", code)
		}
		if !maintainWindowAbsent(&tea.SDKError{Code: tea.String(code), StatusCode: tea.Int(400)}) {
			t.Fatalf("absence code %s with status 400 must be classified as absent", code)
		}
	}
	for _, status := range []int{0, 200, 302, 401, 403, 408, 429, 500, 503} {
		for _, code := range absentCodes {
			if maintainWindowAbsent(&tea.SDKError{Code: tea.String(code), StatusCode: tea.Int(status)}) {
				t.Fatalf("code %s with status %d must stay an error, got absent", code, status)
			}
		}
	}
	for _, status := range []int{400, 404} {
		for _, code := range []string{"Forbidden", "InvalidParameterValue", "SomethingElse", "APINotAuthorize", "MaintainWindowDuplicateName", "TaskNotExist", "FooNotExists", "Something.NotFound", "ResourceNotExisting"} {
			if maintainWindowAbsent(&tea.SDKError{Code: tea.String(code), StatusCode: tea.Int(status)}) {
				t.Fatalf("non-absence code %s with status %d must stay an error, got absent", code, status)
			}
		}
	}
	if maintainWindowAbsent(&tea.SDKError{Code: tea.String("APINotAuthorize"), Message: tea.String("resource NotFound"), StatusCode: tea.Int(404)}) {
		t.Fatalf("a non-absent code with a NotFound message must stay an error")
	}
	if maintainWindowAbsent(&tea.SDKError{Message: tea.String("NotFound"), StatusCode: tea.Int(404)}) {
		t.Fatalf("a 404 without a business absence code must stay an error")
	}
	if maintainWindowAbsent(&client.RoaResponseDecodeError{StatusCode: 404, Err: fmt.Errorf("invalid character")}) {
		t.Fatalf("a non-JSON 404 without a business code must stay an error")
	}
}

// TestUnitMaintainWindowCompositeID verifies that the composite state and
// import ID escapes each component with URL-path encoding so a colon in either
// the maintain window id or the workspace name cannot shift the split, and that
// malformed values are rejected instead of addressing a truncated window.
func TestUnitMaintainWindowCompositeID(t *testing.T) {
	cases := []struct{ id, workspace string }{
		{"window-id", "default-cms-123-cn-shanghai"},
		{"win:id", "team:prod"},
		{"win/id", "ws%name"},
		{"a:b:c", "d:e:f"},
	}
	for _, tc := range cases {
		joined := maintainWindowJoinID(tc.id, tc.workspace)
		if strings.Count(joined, ":") != 1 {
			t.Fatalf("composite ID %q must contain exactly one raw separator", joined)
		}
		gotID, gotWorkspace := maintainWindowSplitID(joined)
		if gotID != tc.id || gotWorkspace != tc.workspace {
			t.Fatalf("round trip of (%q, %q) through %q gave (%q, %q)", tc.id, tc.workspace, joined, gotID, gotWorkspace)
		}
	}
	if got := maintainWindowJoinID("win:id", "team:prod"); got != "win%3Aid:team%3Aprod" {
		t.Fatalf("a colon in a component must be percent-encoded, got %q", got)
	}
	if got := maintainWindowItemPath("win:id"); got != "/maintainWindows/win%3Aid" {
		t.Fatalf("the item path must percent-encode a colon in the id, got %q", got)
	}
	for _, malformed := range []string{"", "no-separator", ":workspace", "id:", "bad%zz:workspace", "id:bad%zz"} {
		id, workspace := maintainWindowSplitID(malformed)
		if id != "" || workspace != "" {
			t.Fatalf("malformed composite ID %q must not parse, got (%q, %q)", malformed, id, workspace)
		}
	}
	// A legacy raw composite ID whose workspace contains a colon still splits at
	// the first colon because PathUnescape leaves a raw colon untouched.
	if id, workspace := maintainWindowSplitID("window-id:team:prod"); id != "window-id" || workspace != "team:prod" {
		t.Fatalf("legacy composite ID with a colon in the workspace must still parse, got (%q, %q)", id, workspace)
	}
}

// newMaintainWindowTestClient configures a Cms client pointed at a local test
// endpoint so HTTP fixtures can observe requests without any cloud call.
func newMaintainWindowTestClient(t *testing.T, handler http.Handler) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("creating test credential: %v", err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	cli, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("creating test client: %v", err)
	}
	endpoints.Store("cms", endpoint)
	return cli
}

// newMaintainWindowTestResource configures a maintain window resource with a
// client pointed at a local Cms endpoint so cancellation can be verified on an
// isolated, delayed transport without any cloud call.
func newMaintainWindowTestResource(t *testing.T, handler http.Handler) *maintainWindowResource {
	t.Helper()
	cli := newMaintainWindowTestClient(t, handler)
	resource := &maintainWindowResource{}
	var configureResp fwresource.ConfigureResponse
	resource.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: cli}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring test resource: %v", configureResp.Diagnostics)
	}
	return resource
}

// MaintainWindowDestroyCheck reports whether the maintain window identified by
// compositeID still exists, using the same composite-ID decoding, item path
// encoding and strict absence classification as the resource. The acceptance
// CheckDestroy check consumes it so cleanup verification follows the production
// identity chain.
func MaintainWindowDestroyCheck(ctx context.Context, cli *client.AliyunClient, compositeID string) (bool, error) {
	id, workspace := maintainWindowSplitID(compositeID)
	if id == "" || workspace == "" {
		return false, fmt.Errorf("invalid maintain window composite ID %q", compositeID)
	}
	query := map[string]*string{"workspace": helper.StringPointer(workspace)}
	response, err := cli.RoaWithContext(ctx, "GET", maintainWindowProduct, maintainWindowAPIVersion, maintainWindowItemPath(id), query, nil, nil)
	if err != nil {
		if maintainWindowAbsent(err) {
			return false, nil
		}
		return false, err
	}
	object, ok := response["maintainWindow"].(map[string]interface{})
	if !ok || object == nil {
		return false, fmt.Errorf("GetMaintainWindow for %s returned no maintainWindow object", compositeID)
	}
	return true, nil
}

func TestUnitMaintainWindowContextCancellation(t *testing.T) {
	var hits int32
	block := make(chan struct{})
	defer close(block)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&hits, 1)
		select {
		case <-block:
		case <-req.Context().Done():
			return
		case <-time.After(5 * time.Second):
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"window-id","maintainWindowName":"name","workspace":"workspace"}}`))
	})
	resource := newMaintainWindowTestResource(t, handler)

	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if _, err := resource.maintainWindowFind(cancelCtx, "window-id", "workspace", time.Minute); err == nil {
		t.Fatalf("pre-cancelled read must fail")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("pre-cancelled read took %v", elapsed)
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("pre-cancelled read sent %d request(s)", got)
	}

	inflightCtx, inflightCancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer inflightCancel()
	start = time.Now()
	if _, err := resource.maintainWindowFind(inflightCtx, "window-id", "workspace", time.Minute); err == nil {
		t.Fatalf("cancelled in-flight read must fail")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("in-flight cancellation took %v", elapsed)
	}
	if got := atomic.LoadInt32(&hits); got == 0 {
		t.Fatalf("handler never received the in-flight request")
	}
}

// TestUnitMaintainWindowFindRetriesFrequencyLimit proves the delete-verification
// read shares the read retry policy: a CMS 417 FrequencyLimit answer is retried
// instead of failing the destroy on the first throttled read.
func TestUnitMaintainWindowFindRetriesFrequencyLimit(t *testing.T) {
	var hits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		attempt := atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		if attempt == 1 {
			w.WriteHeader(417)
			_, _ = w.Write([]byte(`{"Code":"FrequencyLimit","Message":"request was rate limited"}`))
			return
		}
		_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"window-id","maintainWindowName":"name","workspace":"workspace"}}`))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	object, err := resource.maintainWindowFind(ctx, "window-id", "workspace", 20*time.Second)
	if err != nil {
		t.Fatalf("a throttled verification read must be retried, got %v", err)
	}
	if object == nil {
		t.Fatal("expected the retried read to return the maintain window")
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("expected 417 then success (2 requests), got %d", got)
	}
}

// TestUnitMaintainWindowCreateOutcomeUncertain verifies which failed create
// answers leave the server-side outcome unknown and therefore trigger the
// create-id name resolution.
func TestUnitMaintainWindowCreateOutcomeUncertain(t *testing.T) {
	if maintainWindowCreateOutcomeUncertain(nil, true) {
		t.Fatal("a nil error is not uncertain")
	}
	if !maintainWindowCreateOutcomeUncertain(&tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}, true) {
		t.Fatal("a 500 create answer may have committed and must be treated as uncertain")
	}
	if !maintainWindowCreateOutcomeUncertain(&tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(502)}, true) {
		t.Fatal("a 502 create answer may have committed and must be treated as uncertain")
	}
	if !maintainWindowCreateOutcomeUncertain(context.DeadlineExceeded, true) {
		t.Fatal("a deadline expiry may have committed and must be treated as uncertain")
	}
	if !maintainWindowCreateOutcomeUncertain(&client.RoaRequestConfigError{Err: context.DeadlineExceeded}, true) {
		t.Fatal("a context deadline wrapped by the ROA request wrapper may have aborted an in-flight create")
	}
	if !maintainWindowCreateOutcomeUncertain(context.Canceled, true) {
		t.Fatal("a cancellation that interrupted an attempted create leaves the outcome unknown")
	}
	if !maintainWindowCreateOutcomeUncertain(&client.RoaRequestConfigError{Err: context.Canceled}, true) {
		t.Fatal("a wrapped cancellation that interrupted an attempted create leaves the outcome unknown")
	}
	if maintainWindowCreateOutcomeUncertain(context.Canceled, false) {
		t.Fatal("a cancellation observed before any attempt did not reach the server")
	}
	if !maintainWindowCreateOutcomeUncertain(&client.RoaTransportError{Err: fmt.Errorf("connection reset")}, true) {
		t.Fatal("a transport failure leaves the create outcome unknown")
	}
	if !maintainWindowCreateOutcomeUncertain(&client.RoaResponseDecodeError{Err: fmt.Errorf("invalid character")}, true) {
		t.Fatal("an undecodable create response arrived after the server handled the request")
	}
	if !maintainWindowCreateOutcomeUncertain(&client.RoaResponseDecodeError{StatusCode: 200, Err: fmt.Errorf("invalid character")}, true) {
		t.Fatal("a 2xx response with an undecodable body may have committed the create")
	}
	if !maintainWindowCreateOutcomeUncertain(&client.RoaResponseDecodeError{StatusCode: 502, Err: fmt.Errorf("invalid character")}, true) {
		t.Fatal("a 5xx response with an undecodable body may have committed the create")
	}
	if maintainWindowCreateOutcomeUncertain(&client.RoaResponseDecodeError{StatusCode: 403, Err: fmt.Errorf("invalid character")}, true) {
		t.Fatal("a non-JSON 403 rejection did not create anything and must not be treated as uncertain")
	}
	if maintainWindowCreateOutcomeUncertain(&client.RoaResponseDecodeError{StatusCode: 400, Err: fmt.Errorf("invalid character")}, true) {
		t.Fatal("a non-JSON 400 rejection did not create anything and must not be treated as uncertain")
	}
	if !maintainWindowCreateOutcomeUncertain(&tea.SDKError{Code: tea.String("Found"), StatusCode: tea.Int(302)}, true) {
		t.Fatal("an unfollowed 3xx redirect may have committed the create and must be treated as uncertain")
	}
	if !maintainWindowCreateOutcomeUncertain(&tea.SDKError{StatusCode: tea.Int(307)}, true) {
		t.Fatal("an unfollowed 3xx redirect with an empty body may have committed the create")
	}
	if !maintainWindowCreateOutcomeUncertain(&client.RoaResponseDecodeError{StatusCode: 302, Err: fmt.Errorf("invalid character")}, true) {
		t.Fatal("a non-JSON 3xx redirect may have committed the create and must be treated as uncertain")
	}
	if maintainWindowCreateOutcomeUncertain(&client.RoaTransportError{Err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}}, true) {
		t.Fatal("a dial failure happened before the request reached the server")
	}
	if maintainWindowCreateOutcomeUncertain(&client.RoaTransportError{Err: &net.DNSError{Err: "no such host", Name: "metrics.cn-shanghai.aliyuncs.com"}}, true) {
		t.Fatal("a DNS failure happened before the request reached the server")
	}
	if maintainWindowCreateOutcomeUncertain(&tea.SDKError{Code: tea.String("InvalidParameterValue"), StatusCode: tea.Int(400)}, true) {
		t.Fatal("a 400 rejection did not create anything and must not be treated as uncertain")
	}
	if maintainWindowCreateOutcomeUncertain(&tea.SDKError{Code: tea.String("RequestTimeout"), StatusCode: tea.Int(408)}, true) {
		t.Fatal("a 408 timeout must not trigger name-based adoption")
	}
	if maintainWindowCreateOutcomeUncertain(&client.RoaRequestConfigError{Err: fmt.Errorf("missing endpoint")}, true) {
		t.Fatal("a failure before the request was sent must not be treated as uncertain")
	}
	if !maintainWindowCreateOutcomeUncertain(&tea.SDKError{Code: tea.String("Throttling"), StatusCode: tea.Int(429)}, true) {
		t.Fatal("a throttled create answer does not prove the request was unprocessed")
	}
	if !maintainWindowCreateOutcomeUncertain(&client.RoaResponseDecodeError{StatusCode: 429, Err: fmt.Errorf("invalid character")}, true) {
		t.Fatal("a non-JSON 429 create answer does not prove the request was unprocessed")
	}
	if maintainWindowCreateOutcomeUncertain(&tea.SDKError{Code: tea.String("MaintainWindowDuplicateName"), StatusCode: tea.Int(400)}, true) {
		t.Fatal("an explicit duplicate-name 4xx rejection did not create anything and must stay an error")
	}
}

// maintainWindowUnitCreateValue builds the plan/config value a real create
// sends: required fields carry configured values, optional attributes are null
// and computed attributes are unknown.
func maintainWindowUnitCreateValue(t *testing.T, r fwresource.Resource, name string) (fwschema.Schema, tftypes.Value) {
	t.Helper()
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, r)
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for attrName, attrType := range objType.AttributeTypes {
		values[attrName] = tftypes.NewValue(attrType, tftypes.UnknownValue)
	}
	for _, nullName := range []string{"description", "effective", "end_time", "effect_time_range", "timeouts"} {
		values[nullName] = tftypes.NewValue(objType.AttributeTypes[nullName], nil)
	}
	values["maintain_window_name"] = tftypes.NewValue(tftypes.String, name)
	values["workspace"] = tftypes.NewValue(tftypes.String, "default-cms-123-cn-shanghai")
	values["start_time"] = tftypes.NewValue(tftypes.String, "1796868000000")
	values["filter_setting"] = maintainWindowUnitFilterSettingValue(t, objType)
	return resourceSchema, tftypes.NewValue(objType, values)
}

func maintainWindowUnitSchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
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

func maintainWindowUnitFilterSettingValue(t *testing.T, objType tftypes.Object) tftypes.Value {
	t.Helper()
	filterSettingType, ok := objType.AttributeTypes["filter_setting"].(tftypes.Object)
	if !ok {
		t.Fatalf("filter_setting type is %T, want tftypes.Object", objType.AttributeTypes["filter_setting"])
	}
	conditionsType, ok := filterSettingType.AttributeTypes["conditions"].(tftypes.List)
	if !ok {
		t.Fatalf("filter_setting.conditions type is %T, want tftypes.List", filterSettingType.AttributeTypes["conditions"])
	}
	conditionType, ok := conditionsType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("filter_setting.conditions element type is %T, want tftypes.Object", conditionsType.ElementType)
	}
	condition := tftypes.NewValue(conditionType, map[string]tftypes.Value{
		"field": tftypes.NewValue(tftypes.String, "labels.alertname"),
		"op":    tftypes.NewValue(tftypes.String, "EQ"),
		"value": tftypes.NewValue(tftypes.String, "CRITICAL"),
	})
	return tftypes.NewValue(filterSettingType, map[string]tftypes.Value{
		"expression": tftypes.NewValue(tftypes.String, nil),
		"relation":   tftypes.NewValue(tftypes.String, nil),
		"conditions": tftypes.NewValue(conditionsType, []tftypes.Value{condition}),
	})
}

func maintainWindowUnitEffectTimeRangeValue(t *testing.T, objType tftypes.Object) tftypes.Value {
	t.Helper()
	listType, ok := objType.AttributeTypes["effect_time_range"].(tftypes.List)
	if !ok {
		t.Fatalf("effect_time_range type is %T, want tftypes.List", objType.AttributeTypes["effect_time_range"])
	}
	elementType, ok := listType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("effect_time_range element type is %T, want tftypes.Object", listType.ElementType)
	}
	element := tftypes.NewValue(elementType, map[string]tftypes.Value{
		"day_in_week": tftypes.NewValue(elementType.AttributeTypes["day_in_week"], []tftypes.Value{
			tftypes.NewValue(tftypes.Number, 1),
			tftypes.NewValue(tftypes.Number, 3),
		}),
		"start_time_in_minute": tftypes.NewValue(tftypes.Number, 60),
		"end_time_in_minute":   tftypes.NewValue(tftypes.Number, 120),
	})
	return tftypes.NewValue(listType, []tftypes.Value{element})
}

// maintainWindowUnitValue builds a resource value: every attribute starts as
// unknown, optional attributes default to null and the required identity/filter
// fields carry valid values, then overrides replace individual attributes.
func maintainWindowUnitValue(t *testing.T, objType tftypes.Object, name string, overrides map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for attrName, attrType := range objType.AttributeTypes {
		values[attrName] = tftypes.NewValue(attrType, tftypes.UnknownValue)
	}
	for _, nullName := range []string{"description", "effective", "start_time", "end_time", "effect_time_range", "timeouts"} {
		values[nullName] = tftypes.NewValue(objType.AttributeTypes[nullName], nil)
	}
	values["maintain_window_name"] = tftypes.NewValue(tftypes.String, name)
	values["workspace"] = tftypes.NewValue(tftypes.String, "default-cms-123-cn-shanghai")
	values["filter_setting"] = maintainWindowUnitFilterSettingValue(t, objType)
	for attrName, value := range overrides {
		values[attrName] = value
	}
	return tftypes.NewValue(objType, values)
}

// maintainWindowUnitTimeoutsValue builds the timeouts block object value from
// the configured durations; an omitted operation stays null.
func maintainWindowUnitTimeoutsValue(t *testing.T, objType tftypes.Object, values map[string]string) tftypes.Value {
	t.Helper()
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	attrs := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name := range timeoutsType.AttributeTypes {
		if value, ok := values[name]; ok {
			attrs[name] = tftypes.NewValue(tftypes.String, value)
		} else {
			attrs[name] = tftypes.NewValue(tftypes.String, nil)
		}
	}
	return tftypes.NewValue(timeoutsType, attrs)
}

// TestUnitMaintainWindowCreateUsesRetainedPlannedTimeRange covers a Create
// call whose plan carries time range values retained from the prior state (for
// example an update whose removed arguments keep their stored values): Create
// must rebuild the window from the planned values instead of failing locally.
// ModifyPlan separately rejects replacement plans whose removed arguments are
// not carried before any destroy happens.
func TestUnitMaintainWindowCreateUsesRetainedPlannedTimeRange(t *testing.T) {
	var postBody map[string]interface{}
	var listHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&listHits, 1)
			_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			_ = json.NewDecoder(req.Body).Decode(&postBody)
			_, _ = w.Write([]byte(`{"maintainWindowId":"retained-id"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/retained-id":
			_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"retained-id","maintainWindowName":"retained-window","workspace":"default-cms-123-cn-shanghai","effective":"* * 14-18 ? * *","effectTimeRange":{"dayInWeek":[1,3],"startTimeInMinute":60,"endTimeInMinute":120},"filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-01T00:00:00Z"}}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	nullTimes := map[string]tftypes.Value{
		"effective":         tftypes.NewValue(objType.AttributeTypes["effective"], nil),
		"start_time":        tftypes.NewValue(objType.AttributeTypes["start_time"], nil),
		"end_time":          tftypes.NewValue(objType.AttributeTypes["end_time"], nil),
		"effect_time_range": tftypes.NewValue(objType.AttributeTypes["effect_time_range"], nil),
	}
	configRaw := maintainWindowUnitValue(t, objType, "retained-window", nullTimes)
	planRaw := maintainWindowUnitValue(t, objType, "retained-window", map[string]tftypes.Value{
		"effective":         tftypes.NewValue(tftypes.String, "* * 14-18 ? * *"),
		"start_time":        tftypes.NewValue(objType.AttributeTypes["start_time"], nil),
		"end_time":          tftypes.NewValue(objType.AttributeTypes["end_time"], nil),
		"effect_time_range": maintainWindowUnitEffectTimeRangeValue(t, objType),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planRaw}}
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("create with retained planned time range must succeed: %v", resp.Diagnostics)
	}
	if got, ok := postBody["effective"].(string); !ok || got != "* * 14-18 ? * *" {
		t.Fatalf("create body must send the retained effective value, got %v", postBody["effective"])
	}
	if _, ok := postBody["effectTimeRange"].(map[string]interface{}); !ok {
		t.Fatalf("create body must send the retained effectTimeRange, got %v", postBody["effectTimeRange"])
	}
	var state maintainWindowResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if state.Effective.ValueString() != "* * 14-18 ? * *" || state.EffectTimeRange.IsNull() {
		t.Fatalf("state must keep the retained time range, got %v %v", state.Effective, state.EffectTimeRange)
	}
	if got := atomic.LoadInt32(&listHits); got != 1 {
		t.Fatalf("expected one baseline list lookup, got %d", got)
	}
}

// TestUnitMaintainWindowModifyPlanChecksRetainedEffective verifies the plan
// dependency uses the planned values once a prior state exists: retained
// effective with a retained time range passes, while retained effective with no
// time range is rejected before any replacement destroys the old window.
func TestUnitMaintainWindowModifyPlanChecksRetainedEffective(t *testing.T) {
	resource := &maintainWindowResource{}
	ctx := context.Background()
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	nullTimes := map[string]tftypes.Value{
		"effective":         tftypes.NewValue(objType.AttributeTypes["effective"], nil),
		"start_time":        tftypes.NewValue(objType.AttributeTypes["start_time"], nil),
		"end_time":          tftypes.NewValue(objType.AttributeTypes["end_time"], nil),
		"effect_time_range": tftypes.NewValue(objType.AttributeTypes["effect_time_range"], nil),
	}
	configRaw := maintainWindowUnitValue(t, objType, "window", nullTimes)

	retainedPlan := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"effective":         tftypes.NewValue(tftypes.String, "* * 14-18 ? * *"),
		"start_time":        tftypes.NewValue(objType.AttributeTypes["start_time"], nil),
		"end_time":          tftypes.NewValue(objType.AttributeTypes["end_time"], nil),
		"effect_time_range": maintainWindowUnitEffectTimeRangeValue(t, objType),
	})
	okResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: retainedPlan}}
	resource.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: retainedPlan},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: retainedPlan},
	}, okResp)
	if okResp.Diagnostics.HasError() {
		t.Fatalf("a retained effective with a retained time range must pass: %v", okResp.Diagnostics)
	}

	retainedEffectiveOnly := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"effective":         tftypes.NewValue(tftypes.String, "* * 14-18 ? * *"),
		"start_time":        tftypes.NewValue(objType.AttributeTypes["start_time"], nil),
		"end_time":          tftypes.NewValue(objType.AttributeTypes["end_time"], nil),
		"effect_time_range": tftypes.NewValue(objType.AttributeTypes["effect_time_range"], nil),
	})
	rejectResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: retainedEffectiveOnly}}
	resource.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: retainedEffectiveOnly},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: retainedEffectiveOnly},
	}, rejectResp)
	if !rejectResp.Diagnostics.HasError() {
		t.Fatal("a replacement keeping effective without any time range must be rejected at plan time")
	}
}

// TestUnitMaintainWindowModifyPlanRejectsReplacementWithoutRetainedRange
// covers a replacement plan (a workspace change or -replace) whose removed
// time arguments are not carried from the prior state: every removed
// Optional+Computed value is unknown in the plan while the configuration
// leaves them null. The plan must be rejected before apply so the old window
// is never destroyed for a Create that would fail without any time range.
func TestUnitMaintainWindowModifyPlanRejectsReplacementWithoutRetainedRange(t *testing.T) {
	resource := &maintainWindowResource{}
	ctx := context.Background()
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	configRaw := maintainWindowUnitValue(t, objType, "window", nil)
	priorRaw := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"effective":         tftypes.NewValue(tftypes.String, "* * 14-18 ? * *"),
		"effect_time_range": maintainWindowUnitEffectTimeRangeValue(t, objType),
	})
	replacementPlan := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"effective":         tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"start_time":        tftypes.NewValue(objType.AttributeTypes["start_time"], tftypes.UnknownValue),
		"end_time":          tftypes.NewValue(objType.AttributeTypes["end_time"], tftypes.UnknownValue),
		"effect_time_range": tftypes.NewValue(objType.AttributeTypes["effect_time_range"], tftypes.UnknownValue),
	})
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: replacementPlan}}
	resource.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: priorRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: replacementPlan},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a replacement plan without a retained time range must be rejected at plan time")
	}
	if !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "Maintain windows require at least one of") {
		t.Fatalf("unexpected replacement rejection detail: %v", resp.Diagnostics.Errors()[0].Detail())
	}

	effectiveOnlyPlan := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"effective":         tftypes.NewValue(tftypes.String, "* * 14-18 ? * *"),
		"start_time":        tftypes.NewValue(objType.AttributeTypes["start_time"], tftypes.UnknownValue),
		"end_time":          tftypes.NewValue(objType.AttributeTypes["end_time"], tftypes.UnknownValue),
		"effect_time_range": tftypes.NewValue(objType.AttributeTypes["effect_time_range"], tftypes.UnknownValue),
	})
	effectiveResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: effectiveOnlyPlan}}
	resource.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: priorRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: effectiveOnlyPlan},
	}, effectiveResp)
	if !effectiveResp.Diagnostics.HasError() {
		t.Fatal("a replacement plan keeping effective without any retained time range must be rejected at plan time")
	}
	if !strings.Contains(effectiveResp.Diagnostics.Errors()[0].Summary(), "Missing effective time range") {
		t.Fatalf("unexpected effective rejection: %v", effectiveResp.Diagnostics.Errors()[0].Summary())
	}
}

// TestUnitMaintainWindowCreateInFlightCancelIsUncertain drives Create against a
// fake endpoint that accepts the POST and stalls; cancelling the context while
// the POST is in flight must not be reported as a plain failure that drops the
// possibly created window, but as an uncertain outcome that warns about an
// unmanaged window.
func TestUnitMaintainWindowCreateInFlightCancelIsUncertain(t *testing.T) {
	postStarted := make(chan struct{})
	release := make(chan struct{})
	var listHits, postHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodGet && req.URL.Path == "/maintainWindows" {
			atomic.AddInt32(&listHits, 1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
			return
		}
		if req.Method == http.MethodPost && req.URL.Path == "/maintainWindows" {
			if atomic.AddInt32(&postHits, 1) == 1 {
				close(postStarted)
			}
			select {
			case <-req.Context().Done():
			case <-release:
			case <-time.After(5 * time.Second):
			}
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	resource := newMaintainWindowTestResource(t, handler)
	defer close(release)
	resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "cancel-window")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		resource.Create(ctx, fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
		}, resp)
	}()
	select {
	case <-postStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("the create request was never sent")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Create did not return after the in-flight request was cancelled")
	}
	if !resp.Diagnostics.HasError() {
		t.Fatalf("an in-flight cancelled create must surface an error, got %v", resp.Diagnostics)
	}
	detail := fmt.Sprint(resp.Diagnostics)
	for _, want := range []string{"outcome is uncertain", "unmanaged window"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("cancelled in-flight create must warn about %q, got %v", want, detail)
		}
	}
	if got := atomic.LoadInt32(&postHits); got != 1 {
		t.Fatalf("expected one POST attempt, got %d", got)
	}
	if got := atomic.LoadInt32(&listHits); got > 1 {
		t.Fatalf("a cancelled context must not start post-write resolution polling, got %d list calls", got)
	}
}

// TestUnitMaintainWindowResolveCreatedID exercises the ListMaintainWindows
// name resolution used by the create-id recovery, including the substring
// filter that requires an exact name match.
func TestUnitMaintainWindowResolveCreatedID(t *testing.T) {
	createTime := time.Now().UTC().Format(time.RFC3339)
	var hits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&hits, 1)
		if req.URL.Path != "/maintainWindows" {
			t.Errorf("unexpected resolve path %s", req.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"target-extended","maintainWindowId":"fuzzy-id","createTime":%q},{"maintainWindowName":"target","maintainWindowId":"exact-id","createTime":%q}],"nextToken":""}`, createTime, createTime)))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	id, err := resource.maintainWindowResolveCreatedID(ctx, "workspace", "target", 20*time.Second, nil, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if id != "exact-id" {
		t.Fatalf("expected the exact-name id, got %q", id)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("expected one list request, got %d", got)
	}
}

// TestUnitMaintainWindowResolveCreatedIDPollsUntilVisible proves the resolution
// polls ListMaintainWindows within the post-write budget instead of trusting a
// single empty scan of a newly created window.
func TestUnitMaintainWindowResolveCreatedIDPollsUntilVisible(t *testing.T) {
	createTime := time.Now().UTC().Format(time.RFC3339)
	var hits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		attempt := atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		if attempt == 1 {
			_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
			return
		}
		_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"new-id","createTime":%q}],"nextToken":""}`, createTime)))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	id, err := resource.maintainWindowResolveCreatedID(ctx, "workspace", "target", 20*time.Second, nil, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if id != "new-id" {
		t.Fatalf("expected new-id after the visibility poll, got %q", id)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("expected 2 list polls, got %d", got)
	}
}

// TestUnitMaintainWindowResolveCreatedIDSkipsBaseline verifies that a window
// that already existed before the create call is never adopted as the create
// result, even when it is the only exact-name match.
func TestUnitMaintainWindowResolveCreatedIDSkipsBaseline(t *testing.T) {
	createTime := time.Now().UTC().Format(time.RFC3339)
	var hits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"existing-id","createTime":%q}],"nextToken":""}`, createTime)))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	id, err := resource.maintainWindowResolveCreatedID(ctx, "workspace", "target", 300*time.Millisecond, map[string]bool{"existing-id": true}, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if id != "" {
		t.Fatalf("a pre-existing window must not be adopted, got %q", id)
	}
	if got := atomic.LoadInt32(&hits); got == 0 {
		t.Fatal("expected the baseline-excluded window to be listed at least once")
	}
}

// TestUnitMaintainWindowCreateRecoversSecondPrecisionCreateTime verifies the
// live service's second-granularity createTime formats (millisecond field 000,
// RFC3339 seconds, epoch seconds and a 400ms slow server clock) are still
// accepted for the window created by this call instead of being rejected as
// foreign (formal review F-03 second precision counterexample).
func TestUnitMaintainWindowCreateRecoversSecondPrecisionCreateTime(t *testing.T) {
	variants := map[string]func() string{
		"epoch milliseconds second-truncated": func() string {
			return strconv.FormatInt(time.Now().Truncate(time.Second).UnixMilli(), 10)
		},
		"RFC3339 seconds": func() string {
			return time.Now().UTC().Format(time.RFC3339)
		},
		"epoch seconds": func() string {
			return strconv.FormatInt(time.Now().Unix(), 10)
		},
		"slow server clock 400ms": func() string {
			return strconv.FormatInt(time.Now().Add(-400*time.Millisecond).Truncate(time.Second).UnixMilli(), 10)
		},
	}
	for name, formatCreateTime := range variants {
		var listHits, postHits int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
				if atomic.AddInt32(&listHits, 1) == 1 {
					_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
					return
				}
				createdAt := formatCreateTime()
				_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"second-window","maintainWindowId":"second-id","createTime":%q}],"nextToken":""}`, createdAt)))
			case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
				atomic.AddInt32(&postHits, 1)
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"Code":"Throttling","Message":"request was throttled"}`))
			case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/second-id":
				createdAt := formatCreateTime()
				_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindow":{"maintainWindowId":"second-id","maintainWindowName":"second-window","workspace":"default-cms-123-cn-shanghai","startTime":"1796868000000","filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":%q,"updateTime":%q}}`, createdAt, createdAt)))
			default:
				t.Errorf("%s: unexpected request %s %s", name, req.Method, req.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		})
		resource := newMaintainWindowTestResource(t, handler)
		resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "second-window")
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
		resource.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: own window with second-precision createTime must be recovered: %v", name, resp.Diagnostics)
		}
		if got := atomic.LoadInt32(&postHits); got != 1 {
			t.Fatalf("%s: expected one POST attempt, got %d", name, got)
		}
		var state maintainWindowResourceModel
		if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
			t.Fatalf("%s: reading state: %v", name, diags)
		}
		if got := state.MaintainWindowId.ValueString(); got != "second-id" {
			t.Fatalf("%s: recovered id = %q, want second-id", name, got)
		}
	}
}

// TestUnitMaintainWindowResolveCreatedIDRejectsForeignCreateTime verifies that
// a same-name window missed by an eventually consistent pre-create snapshot is
// not adopted when its createTime predates the create call (or is missing).
func TestUnitMaintainWindowResolveCreatedIDRejectsForeignCreateTime(t *testing.T) {
	for name, payload := range map[string]string{
		"old create time":     `{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"foreign-id","createTime":"2020-01-01T00:00:00Z"}],"nextToken":""}`,
		"missing create time": `{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"foreign-id"}],"nextToken":""}`,
	} {
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(payload))
		})
		resource := newMaintainWindowTestResource(t, handler)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		id, err := resource.maintainWindowResolveCreatedID(ctx, "workspace", "target", 5*time.Second, nil, time.Now().Add(-time.Minute))
		cancel()
		if err == nil || id != "" {
			t.Fatalf("%s: a foreign/unprovable candidate must be rejected, got id=%q err=%v", name, id, err)
		}
	}

	// A window created 90 seconds before the create call must be rejected as
	// well: the ownership threshold is the create start instant itself with no
	// clock-skew allowance (formal review F-03).
	createdAfter := time.Now()
	createdBefore := createdAfter.Add(-90 * time.Second).UTC().Format(time.RFC3339Nano)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"foreign-id","createTime":%q}],"nextToken":""}`, createdBefore)))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	id, err := resource.maintainWindowResolveCreatedID(ctx, "workspace", "target", 5*time.Second, nil, createdAfter)
	cancel()
	if err == nil || id != "" {
		t.Fatalf("a candidate created 90s before the create call must be rejected, got id=%q err=%v", id, err)
	}
}

// TestUnitMaintainWindowCreateDoesNotAdoptWindowCreatedBeforeCall drives the
// real Create path through an uncertain (throttled) create whose name recovery
// finds a same-name window created 90 seconds before the create call; Create
// must surface an error and must not write that foreign window identity to
// state (formal review F-03).
func TestUnitMaintainWindowCreateDoesNotAdoptWindowCreatedBeforeCall(t *testing.T) {
	var listHits, postHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			if atomic.AddInt32(&listHits, 1) == 1 {
				_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
				return
			}
			createdBefore := time.Now().Add(-90 * time.Second).UTC().Format(time.RFC3339Nano)
			_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"foreign-window","maintainWindowId":"foreign-id","createTime":%q}],"nextToken":""}`, createdBefore)))
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&postHits, 1)
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"Code":"Throttling","Message":"request was throttled"}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "foreign-window")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a same-name window created before the create call must not be adopted, got %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&postHits); got != 1 {
		t.Fatalf("expected one POST attempt, got %d", got)
	}
	if got := atomic.LoadInt32(&listHits); got != 2 {
		t.Fatalf("expected a baseline list plus one recovery list, got %d", got)
	}
	var state maintainWindowResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if strings.Contains(state.Id.ValueString(), "foreign-id") || strings.Contains(state.MaintainWindowId.ValueString(), "foreign-id") {
		t.Fatalf("a foreign window created before the create call must not enter state, got id=%q maintain_window_id=%q", state.Id.ValueString(), state.MaintainWindowId.ValueString())
	}
}

// TestUnitMaintainWindowStateReadBackMergesMissingSubfields verifies that a
// write read-back which reports only part of filter_setting or
// effect_time_range keeps the planned values for the omitted fields while the
// response wins for the fields it did report.
func TestUnitMaintainWindowStateReadBackMergesMissingSubfields(t *testing.T) {
	conditionType := types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}
	conditions := types.ListValueMust(conditionType, []attr.Value{
		types.ObjectValueMust(maintainWindowConditionAttrTypes, map[string]attr.Value{
			"field": types.StringValue("labels.alertname"),
			"op":    types.StringValue("EQ"),
			"value": types.StringValue("CRITICAL"),
		}),
	})
	planned := maintainWindowResourceModel{
		MaintainWindowName: types.StringValue("maintain-window"),
		Workspace:          types.StringValue("workspace"),
		EffectTimeRange: types.ListValueMust(maintainWindowEffectTimeRangeObjectType, []attr.Value{
			types.ObjectValueMust(maintainWindowEffectTimeRangeAttrTypes, map[string]attr.Value{
				"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1), types.Int64Value(3)}),
				"start_time_in_minute": types.Int64Value(60),
				"end_time_in_minute":   types.Int64Value(120),
			}),
		}),
		FilterSetting: types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
			"expression": types.StringValue("1 and 2"),
			"relation":   types.StringValue("OR"),
			"conditions": conditions,
		}),
	}
	object := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"filterSetting":      map[string]interface{}{"relation": "OR"},
		"effectTimeRange":    map[string]interface{}{"startTimeInMinute": int64(61)},
	}
	model := maintainWindowStateFromObject(object, "window-id", "workspace", "cn-shanghai", &planned, nil)
	plannedFilter := planned.FilterSetting.Attributes()
	modelFilter := model.FilterSetting.Attributes()
	if got, ok := modelFilter["expression"].(types.String); !ok || got.IsNull() || got.ValueString() != plannedFilter["expression"].(types.String).ValueString() {
		t.Fatalf("filter_setting.expression must keep the planned value, got %v", modelFilter["expression"])
	}
	if got, ok := modelFilter["conditions"].(types.List); !ok || got.IsNull() || len(got.Elements()) != 1 {
		t.Fatalf("filter_setting.conditions must keep the planned value, got %v", modelFilter["conditions"])
	}
	if got, ok := modelFilter["relation"].(types.String); !ok || got.ValueString() != "OR" {
		t.Fatalf("filter_setting.relation must use the response value, got %v", modelFilter["relation"])
	}
	rangeAttrs := model.EffectTimeRange.Elements()[0].(types.Object).Attributes()
	if got, ok := rangeAttrs["day_in_week"].(types.List); !ok || got.IsNull() {
		t.Fatalf("effect_time_range.day_in_week must keep the planned value, got %v", rangeAttrs["day_in_week"])
	}
	if got, ok := rangeAttrs["start_time_in_minute"].(types.Int64); !ok || got.ValueInt64() != 61 {
		t.Fatalf("effect_time_range.start_time_in_minute must use the response value, got %v", rangeAttrs["start_time_in_minute"])
	}
	if got, ok := rangeAttrs["end_time_in_minute"].(types.Int64); !ok || got.IsNull() || got.ValueInt64() != 120 {
		t.Fatalf("effect_time_range.end_time_in_minute must keep the planned value, got %v", rangeAttrs["end_time_in_minute"])
	}

	refreshed := maintainWindowStateFromObject(object, "window-id", "workspace", "cn-shanghai", nil, nil)
	if got, ok := refreshed.FilterSetting.Attributes()["expression"].(types.String); !ok || !got.IsNull() {
		t.Fatalf("a refresh without a plan must keep the reported omission as null, got %v", refreshed.FilterSetting.Attributes()["expression"])
	}
}

// TestUnitMaintainWindowStateReadBackKeepsOmittedFields verifies that a write
// read-back which omits scalar or computed keys keeps the planned value, or
// the prior state value for computed attributes the plan carries as unknown,
// while the response still wins for every key it reports.
func TestUnitMaintainWindowStateReadBackKeepsOmittedFields(t *testing.T) {
	plan := maintainWindowResourceModel{
		MaintainWindowName: types.StringValue("maintain-window"),
		Description:        types.StringValue("planned description"),
		Effective:          types.StringValue("* * 14-18 ? * *"),
		StartTime:          types.StringValue("1796868000000"),
		EndTime:            types.StringValue("1796875200000"),
		Workspace:          types.StringValue("workspace"),
		Enable:             types.BoolUnknown(),
		UserId:             types.StringUnknown(),
		CreateTime:         types.StringUnknown(),
		UpdateTime:         types.StringUnknown(),
	}
	prior := maintainWindowResourceModel{
		Enable:     types.BoolValue(true),
		UserId:     types.StringValue("user-1"),
		CreateTime: types.StringValue("2026-12-01T00:00:00Z"),
		UpdateTime: types.StringValue("2026-12-02T00:00:00Z"),
	}
	object := map[string]interface{}{
		"workspace":  "workspace",
		"updateTime": "2026-12-20T00:00:00Z",
	}
	model := maintainWindowStateFromObject(object, "window-id", "workspace", "cn-shanghai", &plan, &prior)
	for name, tc := range map[string]struct {
		got  types.String
		want string
	}{
		"maintain_window_name": {model.MaintainWindowName, "maintain-window"},
		"description":          {model.Description, "planned description"},
		"effective":            {model.Effective, "* * 14-18 ? * *"},
		"start_time":           {model.StartTime, "1796868000000"},
		"end_time":             {model.EndTime, "1796875200000"},
		"user_id":              {model.UserId, "user-1"},
		"create_time":          {model.CreateTime, "2026-12-01T00:00:00Z"},
		"update_time":          {model.UpdateTime, "2026-12-20T00:00:00Z"},
	} {
		if tc.got.IsNull() || tc.got.ValueString() != tc.want {
			t.Fatalf("%s must settle to %q for an omitted response key, got %v", name, tc.want, tc.got)
		}
	}
	if model.Enable.IsNull() || !model.Enable.ValueBool() {
		t.Fatalf("enable must keep the prior known value for an omitted response key, got %v", model.Enable)
	}

	reported := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"description":        "server description",
		"effective":          "server effective",
		"startTime":          "1",
		"endTime":            "2",
		"enable":             false,
		"userId":             "user-2",
		"createTime":         "2026-12-03T00:00:00Z",
		"updateTime":         "2026-12-04T00:00:00Z",
	}
	reportedModel := maintainWindowStateFromObject(reported, "window-id", "workspace", "cn-shanghai", &plan, &prior)
	if got := reportedModel.Description.ValueString(); got != "server description" {
		t.Fatalf("description must use the response value, got %q", got)
	}
	if got := reportedModel.Effective.ValueString(); got != "server effective" {
		t.Fatalf("effective must use the response value, got %q", got)
	}
	if got := reportedModel.StartTime.ValueString(); got != "1" {
		t.Fatalf("start_time must use the response value, got %q", got)
	}
	if got := reportedModel.EndTime.ValueString(); got != "2" {
		t.Fatalf("end_time must use the response value, got %q", got)
	}
	if reportedModel.Enable.IsNull() || reportedModel.Enable.ValueBool() {
		t.Fatalf("enable must use the reported false value, got %v", reportedModel.Enable)
	}
	if got := reportedModel.UserId.ValueString(); got != "user-2" {
		t.Fatalf("user_id must use the response value, got %q", got)
	}
	if got := reportedModel.CreateTime.ValueString(); got != "2026-12-03T00:00:00Z" {
		t.Fatalf("create_time must use the response value, got %q", got)
	}
	if got := reportedModel.UpdateTime.ValueString(); got != "2026-12-04T00:00:00Z" {
		t.Fatalf("update_time must use the response value, got %q", got)
	}

	createPlan := maintainWindowResourceModel{
		MaintainWindowName: types.StringValue("maintain-window"),
		Workspace:          types.StringValue("workspace"),
		Enable:             types.BoolUnknown(),
		UserId:             types.StringUnknown(),
		CreateTime:         types.StringUnknown(),
		UpdateTime:         types.StringUnknown(),
	}
	createModel := maintainWindowStateFromObject(map[string]interface{}{"workspace": "workspace"}, "window-id", "workspace", "cn-shanghai", &createPlan, nil)
	if got := createModel.MaintainWindowName.ValueString(); got != "maintain-window" {
		t.Fatalf("maintain_window_name must keep the planned value on create, got %q", got)
	}
	if !createModel.Enable.IsNull() || !createModel.UserId.IsNull() || !createModel.CreateTime.IsNull() || !createModel.UpdateTime.IsNull() {
		t.Fatalf("unknown computed attributes without prior state must settle to null, got %v %v %v %v",
			createModel.Enable, createModel.UserId, createModel.CreateTime, createModel.UpdateTime)
	}
}

// TestUnitMaintainWindowModifyPlanRejectsUnknownEffectiveWithoutRange verifies
// that an effective attribute whose plan value is unknown does not bypass the
// coupling check when no start_time, end_time or effect_time_range is
// configured: the plan is rejected before any write request is built.
func TestUnitMaintainWindowModifyPlanRejectsUnknownEffectiveWithoutRange(t *testing.T) {
	resource := &maintainWindowResource{}
	ctx := context.Background()
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	unknownEffective := map[string]tftypes.Value{
		"effective":         tftypes.NewValue(objType.AttributeTypes["effective"], tftypes.UnknownValue),
		"start_time":        tftypes.NewValue(objType.AttributeTypes["start_time"], nil),
		"end_time":          tftypes.NewValue(objType.AttributeTypes["end_time"], nil),
		"effect_time_range": tftypes.NewValue(objType.AttributeTypes["effect_time_range"], nil),
	}
	configRaw := maintainWindowUnitValue(t, objType, "window", unknownEffective)
	planRaw := maintainWindowUnitValue(t, objType, "window", unknownEffective)
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}
	resource.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("an unknown effective without any configured time range must be rejected at plan time")
	}
	if !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "effective requires at least one of") {
		t.Fatalf("unexpected unknown-effective rejection detail: %v", resp.Diagnostics.Errors()[0].Detail())
	}
}

// TestUnitMaintainWindowCreateRejectsEffectiveWithoutRange verifies the write
// guard: even when a resolved plan carries effective without any time range,
// Create reports the pairing error before sending any API request.
func TestUnitMaintainWindowCreateRejectsEffectiveWithoutRange(t *testing.T) {
	var requests int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.WriteHeader(http.StatusInternalServerError)
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	values := map[string]tftypes.Value{
		"effective": tftypes.NewValue(tftypes.String, "* * 14-18 ? * *"),
	}
	planRaw := maintainWindowUnitValue(t, objType, "effective-only", values)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planRaw}}
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a create with effective but no time range must be rejected before the API call")
	}
	if !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "effective requires at least one of") {
		t.Fatalf("unexpected effective-only create error: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Fatalf("effective-only create must not send any request, got %d", got)
	}
}

// TestUnitMaintainWindowRequestBodyRejectsInvalidEffectTimeRange verifies the
// write-time re-check of effect_time_range completeness and ordering once the
// apply has resolved every subfield.
func TestUnitMaintainWindowRequestBodyRejectsInvalidEffectTimeRange(t *testing.T) {
	buildModel := func(attrs map[string]attr.Value) maintainWindowResourceModel {
		return maintainWindowResourceModel{
			MaintainWindowName: types.StringValue("maintain-window"),
			EffectTimeRange: types.ListValueMust(maintainWindowEffectTimeRangeObjectType, []attr.Value{
				types.ObjectValueMust(maintainWindowEffectTimeRangeAttrTypes, attrs),
			}),
		}
	}
	cases := map[string]map[string]attr.Value{
		"empty day list": {
			"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{}),
			"start_time_in_minute": types.Int64Value(60),
			"end_time_in_minute":   types.Int64Value(120),
		},
		"null day list": {
			"day_in_week":          types.ListNull(types.Int64Type),
			"start_time_in_minute": types.Int64Value(60),
			"end_time_in_minute":   types.Int64Value(120),
		},
		"null start minute": {
			"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1)}),
			"start_time_in_minute": types.Int64Null(),
			"end_time_in_minute":   types.Int64Value(120),
		},
		"start equals end": {
			"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1)}),
			"start_time_in_minute": types.Int64Value(120),
			"end_time_in_minute":   types.Int64Value(120),
		},
		"start after end": {
			"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1)}),
			"start_time_in_minute": types.Int64Value(121),
			"end_time_in_minute":   types.Int64Value(120),
		},
	}
	for name, attrs := range cases {
		if _, diags := maintainWindowRequestBody(buildModel(attrs), nil); !diags.HasError() {
			t.Fatalf("%s must be rejected before building the request body", name)
		}
	}
	valid := map[string]interface{}{}
	body, diags := maintainWindowRequestBody(buildModel(map[string]attr.Value{
		"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1), types.Int64Value(3)}),
		"start_time_in_minute": types.Int64Value(60),
		"end_time_in_minute":   types.Int64Value(120),
	}), nil)
	if diags.HasError() {
		t.Fatalf("a valid effect_time_range must build cleanly: %v", diags)
	}
	if rangeBody, ok := body["effectTimeRange"].(map[string]interface{}); !ok {
		t.Fatalf("effectTimeRange missing from request body: %v", body)
	} else {
		valid = rangeBody
	}
	if days, ok := valid["dayInWeek"].([]interface{}); !ok || len(days) != 2 {
		t.Fatalf("dayInWeek must carry both configured days, got %v", valid["dayInWeek"])
	}
}

// TestUnitMaintainWindowScanRejectsMalformedListPages verifies that a list page
// missing or mistyping maintainWindowList (or a mistyped nextToken) fails the
// scan instead of being treated as a successful empty baseline, while an
// omitted or empty nextToken ends pagination cleanly.
func TestUnitMaintainWindowScanRejectsMalformedListPages(t *testing.T) {
	invalid := map[string]string{
		"missing list":     `{"nextToken":""}`,
		"wrong list type":  `{"maintainWindowList":"none","nextToken":""}`,
		"wrong token type": `{"maintainWindowList":[],"nextToken":123}`,
	}
	for name, payload := range invalid {
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(payload))
		})
		resource := newMaintainWindowTestResource(t, handler)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if _, err := resource.maintainWindowScanExactNameIDs(ctx, "workspace", "target"); err == nil {
			t.Fatalf("%s must fail the scan, got no error", name)
		}
		ids, known, err := resource.maintainWindowExistingNameIDs(ctx, time.Now().Add(10*time.Second), "workspace", "target")
		cancel()
		if known || ids != nil || err == nil {
			t.Fatalf("%s must keep the pre-create baseline unknown with its error, got known=%v ids=%v err=%v", name, known, ids, err)
		}
	}

	for name, payload := range map[string]string{
		"empty token":   `{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"existing-id"}],"nextToken":""}`,
		"missing token": `{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"existing-id"}]}`,
		"null token":    `{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"existing-id"}],"nextToken":null}`,
	} {
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(payload))
		})
		resource := newMaintainWindowTestResource(t, handler)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		ids, known, err := resource.maintainWindowExistingNameIDs(ctx, time.Now().Add(10*time.Second), "workspace", "target")
		cancel()
		if err != nil || !known || !ids["existing-id"] {
			t.Fatalf("%s must end pagination and record the existing baseline id, got known=%v ids=%v err=%v", name, known, ids, err)
		}
	}
}

// TestUnitMaintainWindowClassifyDecodeErrorByStatus verifies a non-JSON ROA
// response is classified by its HTTP status like a JSON response: 429 is a
// throttle, 5xx/502-504 are transient or server errors and an explicit 4xx
// rejection stays non-retryable.
func TestUnitMaintainWindowClassifyDecodeErrorByStatus(t *testing.T) {
	cases := []struct {
		status int
		want   helper.RetryErrorClass
	}{
		{429, helper.RetryClassThrottling},
		{500, helper.RetryClassServer5xx},
		{502, helper.RetryClassTransientInfra},
		{503, helper.RetryClassTransientInfra},
		{504, helper.RetryClassTransientInfra},
		{403, helper.RetryClassNonRetryable},
		{404, helper.RetryClassNonRetryable},
	}
	for _, tc := range cases {
		err := &client.RoaResponseDecodeError{StatusCode: tc.status, Err: fmt.Errorf("invalid character '<' looking for beginning of value")}
		if got := helper.ClassifyRetryError(err, nil); got != tc.want {
			t.Fatalf("RoaResponseDecodeError status %d classified as %v, want %v", tc.status, got, tc.want)
		}
	}
}

// TestUnitMaintainWindowFindRetriesNonJSONServerError proves a non-JSON 502
// read answer uses the same retry budget as a JSON one: the first attempt is
// retried and the second one succeeds.
func TestUnitMaintainWindowFindRetriesNonJSONServerError(t *testing.T) {
	var hits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		attempt := atomic.AddInt32(&hits, 1)
		if attempt == 1 {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`<html><body>502 Bad Gateway</body></html>`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"window-id","maintainWindowName":"name","workspace":"workspace"}}`))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	object, err := resource.maintainWindowFind(ctx, "window-id", "workspace", 20*time.Second)
	if err != nil {
		t.Fatalf("a non-JSON 502 read must be retried, got %v", err)
	}
	if object == nil {
		t.Fatal("expected the retried read to return the maintain window")
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("expected a non-JSON 502 then success (2 requests), got %d", got)
	}
}

// TestUnitMaintainWindowStateRelationUsesResponseOrDefault verifies that the
// state relation comes from the response when reported, and otherwise keeps the
// planned default relation instead of falling back to null.
func TestUnitMaintainWindowStateRelationUsesResponseOrDefault(t *testing.T) {
	conditionType := types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}
	conditions := types.ListValueMust(conditionType, []attr.Value{
		types.ObjectValueMust(maintainWindowConditionAttrTypes, map[string]attr.Value{
			"field": types.StringValue("labels.alertname"),
			"op":    types.StringValue("EQ"),
			"value": types.StringValue("CRITICAL"),
		}),
	})
	object := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"filterSetting": map[string]interface{}{
			"relation": "OR",
		},
	}
	plan := maintainWindowResourceModel{
		FilterSetting: types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
			"expression": types.StringNull(),
			"relation":   types.StringValue("AND"),
			"conditions": conditions,
		}),
	}
	reported := maintainWindowStateFromObject(object, "window-id", "workspace", "cn-shanghai", &plan, nil)
	if got, ok := reported.FilterSetting.Attributes()["relation"].(types.String); !ok || got.ValueString() != "OR" {
		t.Fatalf("a reported relation must win in state, got %v", reported.FilterSetting.Attributes()["relation"])
	}

	omittedObject := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"filterSetting":      map[string]interface{}{},
	}
	omitted := maintainWindowStateFromObject(omittedObject, "window-id", "workspace", "cn-shanghai", &plan, nil)
	if got, ok := omitted.FilterSetting.Attributes()["relation"].(types.String); !ok || got.ValueString() != "AND" {
		t.Fatalf("an omitted relation must fall back to the planned default AND, got %v", omitted.FilterSetting.Attributes()["relation"])
	}
}

// TestUnitMaintainWindowCreateThrottledRecoversName verifies that a throttled
// create is never resent, and that its uncertain outcome goes through the same
// guarded name resolution as every other uncertain create: a window the server
// created is saved to state instead of staying unmanaged.
func TestUnitMaintainWindowCreateThrottledRecoversName(t *testing.T) {
	cases := map[string]func(http.ResponseWriter){
		"json 429": func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"Code":"Throttling","Message":"request was throttled"}`))
		},
		"non-json 429": func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`<html><body>429 Too Many Requests</body></html>`))
		},
		"json 417 frequency limit": func(w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusExpectationFailed)
			_, _ = w.Write([]byte(`{"Code":"FrequencyLimit","Message":"request was rate limited"}`))
		},
	}
	for name, respond := range cases {
		var listHits, postHits, getHits int32
		const recoveredID = "throttled-recovered-id"
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
				if atomic.AddInt32(&listHits, 1) == 1 {
					_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
					return
				}
				createdAt := time.Now().UTC().Format(time.RFC3339Nano)
				_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"throttled-window","maintainWindowId":%q,"createTime":%q}],"nextToken":""}`, recoveredID, createdAt)))
			case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
				atomic.AddInt32(&postHits, 1)
				respond(w)
			case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/"+recoveredID:
				atomic.AddInt32(&getHits, 1)
				_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"throttled-recovered-id","maintainWindowName":"throttled-window","workspace":"default-cms-123-cn-shanghai","startTime":"1796868000000","filterSetting":{"conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-01T00:00:00Z"}}`))
			default:
				t.Errorf("%s: unexpected request %s %s", name, req.Method, req.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		})
		resource := newMaintainWindowTestResource(t, handler)
		resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "throttled-window")
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
		resource.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: a throttled create that recovers its window by name must not fail: %v", name, resp.Diagnostics)
		}
		if len(resp.Diagnostics.Warnings()) == 0 {
			t.Fatalf("%s: recovering a throttled create must warn that the window was adopted", name)
		}
		if got := atomic.LoadInt32(&postHits); got != 1 {
			t.Fatalf("%s: a throttled create must be sent exactly once, got %d POSTs", name, got)
		}
		if got := atomic.LoadInt32(&listHits); got != 2 {
			t.Fatalf("%s: expected a baseline list plus one recovery list, got %d GETs", name, got)
		}
		if got := atomic.LoadInt32(&getHits); got == 0 {
			t.Fatalf("%s: expected a convergence read-back after name recovery", name)
		}
		var state maintainWindowResourceModel
		if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
			t.Fatalf("%s: reading state: %v", name, diags)
		}
		if state.MaintainWindowId.ValueString() != recoveredID {
			t.Fatalf("%s: recovered window id must be saved to state, got %q", name, state.MaintainWindowId.ValueString())
		}
		if got := state.Id.ValueString(); got != recoveredID+":default-cms-123-cn-shanghai" {
			t.Fatalf("%s: recovered composite id mismatch, got %q", name, got)
		}
	}
}

// TestUnitMaintainWindowCreateThrottledDoesNotAdoptExisting verifies that the
// throttled-create recovery keeps the pre-create guardrail: a same-name window
// that already existed is never adopted, and the POST is still sent once.
func TestUnitMaintainWindowCreateThrottledDoesNotAdoptExisting(t *testing.T) {
	var listHits, postHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&listHits, 1)
			_, _ = w.Write([]byte(`{"maintainWindowList":[{"maintainWindowName":"throttled-window","maintainWindowId":"pre-existing-id","createTime":"2026-12-01T00:00:00Z"}],"nextToken":""}`))
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&postHits, 1)
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"Code":"Throttling","Message":"request was throttled"}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "throttled-window")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a throttled create with a pre-existing same-name window must fail, got %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&postHits); got != 1 {
		t.Fatalf("a throttled create must be sent exactly once, got %d POSTs", got)
	}
	if got := atomic.LoadInt32(&listHits); got != 1 {
		t.Fatalf("a pre-existing same-name window must stop recovery after the baseline list, got %d GETs", got)
	}
	var state maintainWindowResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if strings.Contains(state.Id.ValueString(), "pre-existing-id") || strings.Contains(state.MaintainWindowId.ValueString(), "pre-existing-id") {
		t.Fatalf("a pre-existing same-name window must never be adopted into state, got id=%q maintain_window_id=%q", state.Id.ValueString(), state.MaintainWindowId.ValueString())
	}
}

// TestUnitMaintainWindowCreateDuplicateNameIsNotAdopted verifies that a
// duplicate-name 4xx on Create is returned as an explicit rejection: the
// provider never adopts a same-name window it did not create, so a later
// destroy cannot delete a concurrent creator's maintain window.
func TestUnitMaintainWindowCreateDuplicateNameIsNotAdopted(t *testing.T) {
	var listHits, postHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&listHits, 1)
			_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&postHits, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"MaintainWindowDuplicateName","Message":"maintain window name already exists"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/foreign-id":
			_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"foreign-id","maintainWindowName":"duplicate-window","workspace":"default-cms-123-cn-shanghai"}}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "duplicate-window")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a duplicate-name 4xx must be returned as an explicit error, got %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&postHits); got != 1 {
		t.Fatalf("expected one POST attempt, got %d", got)
	}
	if got := atomic.LoadInt32(&listHits); got != 1 {
		t.Fatalf("a duplicate-name rejection must not trigger a name-recovery scan, got %d list calls", got)
	}
	var state maintainWindowResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if strings.Contains(state.Id.ValueString(), "foreign-id") || strings.Contains(state.MaintainWindowId.ValueString(), "foreign-id") {
		t.Fatalf("a foreign same-name window must never be adopted into state, got id=%q maintain_window_id=%q", state.Id.ValueString(), state.MaintainWindowId.ValueString())
	}
}

// TestUnitMaintainWindowCreateBaselineFailureWarnsAndDoesNotAdopt verifies that
// a failed pre-create name lookup is surfaced to the user and disables
// name-based recovery: a create that returns no id fails instead of adopting an
// existing same-name window.
func TestUnitMaintainWindowCreateBaselineFailureWarnsAndDoesNotAdopt(t *testing.T) {
	var listHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&listHits, 1)
			_, _ = w.Write([]byte(`{"nextToken":""}`))
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "baseline-window")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a create without an id and an unknown baseline must fail, got %v", resp.Diagnostics)
	}
	if len(resp.Diagnostics.Warnings()) == 0 {
		t.Fatal("a failed pre-create name lookup must warn that name recovery is disabled")
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "pre-create maintain window lookup failed") {
		t.Fatalf("missing baseline failure warning, got %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&listHits); got != 1 {
		t.Fatalf("a failed baseline must not trigger a name-recovery scan, got %d list calls", got)
	}
}

// TestUnitMaintainWindowStateClearsExplicitEmptyValues verifies that a response
// key reported as an explicit empty string or null clears the stored value
// instead of falling back to the planned or prior value, while only a key the
// response omits keeps the fallback.
func TestUnitMaintainWindowStateClearsExplicitEmptyValues(t *testing.T) {
	conditionType := types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}
	conditions := types.ListValueMust(conditionType, []attr.Value{
		types.ObjectValueMust(maintainWindowConditionAttrTypes, map[string]attr.Value{
			"field": types.StringValue("labels.alertname"),
			"op":    types.StringValue("EQ"),
			"value": types.StringValue("CRITICAL"),
		}),
	})
	plan := maintainWindowResourceModel{
		MaintainWindowName: types.StringValue("maintain-window"),
		Description:        types.StringValue("planned description"),
		Effective:          types.StringValue("* * 14-18 ? * *"),
		StartTime:          types.StringValue("1796868000000"),
		EndTime:            types.StringValue("1796875200000"),
		Workspace:          types.StringValue("workspace"),
		EffectTimeRange: types.ListValueMust(maintainWindowEffectTimeRangeObjectType, []attr.Value{
			types.ObjectValueMust(maintainWindowEffectTimeRangeAttrTypes, map[string]attr.Value{
				"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1), types.Int64Value(3)}),
				"start_time_in_minute": types.Int64Value(60),
				"end_time_in_minute":   types.Int64Value(120),
			}),
		}),
		FilterSetting: types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
			"expression": types.StringValue("1 and 2"),
			"relation":   types.StringValue("OR"),
			"conditions": conditions,
		}),
	}
	prior := maintainWindowResourceModel{
		Enable:     types.BoolValue(true),
		UserId:     types.StringValue("user-1"),
		CreateTime: types.StringValue("2026-12-01T00:00:00Z"),
		UpdateTime: types.StringValue("2026-12-02T00:00:00Z"),
	}
	object := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"description":        "",
		"effective":          "",
		"startTime":          "",
		"endTime":            "",
		"userId":             "",
		"createTime":         "",
		"updateTime":         nil,
		"enable":             true,
		"filterSetting": map[string]interface{}{
			"expression": "",
			"relation":   "",
			"conditions": []interface{}{map[string]interface{}{
				"field": "labels.alertname",
				"op":    "EQ",
				"value": "CRITICAL",
			}},
		},
		"effectTimeRange": map[string]interface{}{
			"startTimeInMinute": nil,
			"endTimeInMinute":   "",
		},
	}
	model := maintainWindowStateFromObject(object, "window-id", "workspace", "cn-shanghai", &plan, &prior)
	for name, value := range map[string]types.String{
		"description": model.Description,
		"effective":   model.Effective,
		"start_time":  model.StartTime,
		"end_time":    model.EndTime,
		"user_id":     model.UserId,
		"create_time": model.CreateTime,
		"update_time": model.UpdateTime,
		"expression":  model.FilterSetting.Attributes()["expression"].(types.String),
		"relation":    model.FilterSetting.Attributes()["relation"].(types.String),
	} {
		if !value.IsNull() {
			t.Fatalf("%s must be cleared for an explicit empty/null response value, got %v", name, value)
		}
	}
	if got, ok := model.EffectTimeRange.Elements()[0].(types.Object).Attributes()["start_time_in_minute"].(types.Int64); !ok || !got.IsNull() {
		t.Fatalf("effect_time_range.start_time_in_minute must be cleared, got %v", got)
	}
	if got, ok := model.EffectTimeRange.Elements()[0].(types.Object).Attributes()["end_time_in_minute"].(types.Int64); !ok || !got.IsNull() {
		t.Fatalf("effect_time_range.end_time_in_minute must be cleared, got %v", got)
	}
	if got, ok := model.EffectTimeRange.Elements()[0].(types.Object).Attributes()["day_in_week"].(types.List); !ok || got.IsNull() {
		t.Fatalf("a missing effect_time_range subfield must still keep the planned value, got %v", got)
	}
}

// TestUnitMaintainWindowCreatePollsUntilVisible proves Create retries the
// post-write read-back while the new window is still reported as absent and
// only persists state once the read-back reports the requested values.
func TestUnitMaintainWindowCreatePollsUntilVisible(t *testing.T) {
	var getHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			_, _ = w.Write([]byte(`{"maintainWindowId":"visible-id"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/visible-id":
			if atomic.AddInt32(&getHits, 1) == 1 {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"Code":"ResourceNotFound","Message":"not found"}`))
				return
			}
			_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"visible-id","maintainWindowName":"visible-window","workspace":"default-cms-123-cn-shanghai","startTime":"1796868000000","filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-01T00:00:00Z"}}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "visible-window")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("create must wait for visibility and succeed: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&getHits); got != 2 {
		t.Fatalf("expected the read-back to be retried after the initial 404, got %d GETs", got)
	}
	var state maintainWindowResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if state.Id.ValueString() != "visible-id:default-cms-123-cn-shanghai" {
		t.Fatalf("unexpected persisted id %q", state.Id.ValueString())
	}
}

// TestUnitMaintainWindowUpdatePollsUntilConverged proves Update retries the
// read-back when the first GET still returns the pre-update values instead of
// writing those stale values into state.
func TestUnitMaintainWindowUpdatePollsUntilConverged(t *testing.T) {
	var getHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodPut && req.URL.Path == "/maintainWindows/window-id":
			_, _ = w.Write([]byte(`{"maintainWindowId":"window-id"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/window-id":
			description := "old description"
			if atomic.AddInt32(&getHits, 1) > 1 {
				description = "new description"
			}
			_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindow":{"maintainWindowId":"window-id","maintainWindowName":"update-window","workspace":"default-cms-123-cn-shanghai","description":%q,"startTime":"1796868000000","filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-02T00:00:00Z"}}`, description)))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	base := map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "window-id:default-cms-123-cn-shanghai"),
		"maintain_window_id": tftypes.NewValue(tftypes.String, "window-id"),
	}
	stateOverrides := map[string]tftypes.Value{
		"id":                 base["id"],
		"maintain_window_id": base["maintain_window_id"],
		"description":        tftypes.NewValue(tftypes.String, "old description"),
		"start_time":         tftypes.NewValue(tftypes.String, "1796868000000"),
	}
	planOverrides := map[string]tftypes.Value{
		"id":                 base["id"],
		"maintain_window_id": base["maintain_window_id"],
		"description":        tftypes.NewValue(tftypes.String, "new description"),
		"start_time":         tftypes.NewValue(tftypes.String, "1796868000000"),
	}
	stateRaw := maintainWindowUnitValue(t, objType, "update-window", stateOverrides)
	planRaw := maintainWindowUnitValue(t, objType, "update-window", planOverrides)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resource.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("update must wait for the read-back to converge and succeed: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&getHits); got != 2 {
		t.Fatalf("expected a second read-back after the stale first answer, got %d GETs", got)
	}
	var state maintainWindowResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if got := state.Description.ValueString(); got != "new description" {
		t.Fatalf("state must reflect the converged read-back, got %q", got)
	}
}

// TestUnitMaintainWindowUpdateFailureKeepsPriorState verifies that a write
// whose read-back never converges keeps the prior state instead of persisting
// the planned values, so the next plan still sees the difference and retries
// the update.
func TestUnitMaintainWindowUpdateFailureKeepsPriorState(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodPut && req.URL.Path == "/maintainWindows/window-id":
			_, _ = w.Write([]byte(`{"maintainWindowId":"window-id"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/window-id":
			_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"window-id","maintainWindowName":"update-window","workspace":"default-cms-123-cn-shanghai","description":"old description","startTime":"1796868000000","filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-02T00:00:00Z"}}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	stateOverrides := map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "window-id:default-cms-123-cn-shanghai"),
		"maintain_window_id": tftypes.NewValue(tftypes.String, "window-id"),
		"description":        tftypes.NewValue(tftypes.String, "old description"),
		"start_time":         tftypes.NewValue(tftypes.String, "1796868000000"),
		"enable":             tftypes.NewValue(tftypes.Bool, true),
		"user_id":            tftypes.NewValue(tftypes.String, "user-1"),
		"create_time":        tftypes.NewValue(tftypes.String, "2026-12-01T00:00:00Z"),
		"update_time":        tftypes.NewValue(tftypes.String, "2026-12-02T00:00:00Z"),
	}
	planOverrides := map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "window-id:default-cms-123-cn-shanghai"),
		"maintain_window_id": tftypes.NewValue(tftypes.String, "window-id"),
		"description":        tftypes.NewValue(tftypes.String, "new description"),
		"start_time":         tftypes.NewValue(tftypes.String, "1796868000000"),
	}
	stateRaw := maintainWindowUnitValue(t, objType, "update-window", stateOverrides)
	planRaw := maintainWindowUnitValue(t, objType, "update-window", planOverrides)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	resource.Update(ctx, fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a non-converging update must report an error, got %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "did not converge") {
		t.Fatalf("missing non-convergence diagnostic: %v", resp.Diagnostics)
	}
	var state maintainWindowResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if got := state.Description.ValueString(); got != "old description" {
		t.Fatalf("a failed update must keep the prior description instead of the planned value, got %q", got)
	}
	if got := state.Id.ValueString(); got != "window-id:default-cms-123-cn-shanghai" {
		t.Fatalf("identity must be retained on a failed update, got %q", got)
	}
	if got := state.Enable; got.IsNull() || !got.ValueBool() {
		t.Fatalf("computed attributes must keep their prior values on a failed update, got %v", got)
	}
	if got := state.UserId.ValueString(); got != "user-1" {
		t.Fatalf("user_id must keep the prior known value on a failed update, got %q", got)
	}
	if got := state.CreateTime.ValueString(); got != "2026-12-01T00:00:00Z" {
		t.Fatalf("create_time must keep the prior known value on a failed update, got %q", got)
	}
	if got := state.UpdateTime.ValueString(); got != "2026-12-02T00:00:00Z" {
		t.Fatalf("update_time must keep the prior known value on a failed update, got %q", got)
	}
}

// TestUnitMaintainWindowReadBackDoesNotConverge verifies the convergence wait
// reports an error instead of returning stale or absent read-back data.
func TestUnitMaintainWindowReadBackDoesNotConverge(t *testing.T) {
	staleHandler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"window-id","maintainWindowName":"window","workspace":"workspace","description":"old description"}}`))
	})
	staleResource := newMaintainWindowTestResource(t, staleHandler)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := staleResource.maintainWindowWaitForConvergedReadBack(ctx, "window-id", "workspace", map[string]interface{}{"description": "new description"}, 300*time.Millisecond)
	if err == nil {
		t.Fatal("a read-back that never reports the requested description must fail convergence")
	}

	absentHandler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"Code":"ResourceNotFound","Message":"not found"}`))
	})
	absentResource := newMaintainWindowTestResource(t, absentHandler)
	_, err = absentResource.maintainWindowWaitForConvergedReadBack(ctx, "window-id", "workspace", nil, 300*time.Millisecond)
	if err == nil {
		t.Fatal("a read-back that stays not found must fail convergence")
	}
}

// TestUnitMaintainWindowStateConvertsScalarEncodings verifies that numeric
// response scalars become strings in state and string-encoded minutes become
// int64, using the same scalar conversion as convergence matching.
func TestUnitMaintainWindowStateConvertsScalarEncodings(t *testing.T) {
	object := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"startTime":          json.Number("1796868000000"),
		"endTime":            float64(1796875200000),
		"createTime":         json.Number("1796868000001"),
		"updateTime":         float64(1796868000002),
		"effectTimeRange": map[string]interface{}{
			"dayInWeek":         []interface{}{json.Number("1"), "3"},
			"startTimeInMinute": "60",
			"endTimeInMinute":   float64(120),
		},
	}
	model := maintainWindowStateFromObject(object, "window-id", "workspace", "cn-shanghai", nil, nil)
	for name, tc := range map[string]struct {
		got  types.String
		want string
	}{
		"start_time":  {model.StartTime, "1796868000000"},
		"end_time":    {model.EndTime, "1796875200000"},
		"create_time": {model.CreateTime, "1796868000001"},
		"update_time": {model.UpdateTime, "1796868000002"},
	} {
		if tc.got.IsNull() || tc.got.ValueString() != tc.want {
			t.Fatalf("%s must convert the numeric scalar to %q, got %v", name, tc.want, tc.got)
		}
	}
	rangeAttrs := model.EffectTimeRange.Elements()[0].(types.Object).Attributes()
	if got, ok := rangeAttrs["start_time_in_minute"].(types.Int64); !ok || got.IsNull() || got.ValueInt64() != 60 {
		t.Fatalf("effect_time_range.start_time_in_minute must parse string minutes, got %v", rangeAttrs["start_time_in_minute"])
	}
	if got, ok := rangeAttrs["end_time_in_minute"].(types.Int64); !ok || got.IsNull() || got.ValueInt64() != 120 {
		t.Fatalf("effect_time_range.end_time_in_minute must parse numeric minutes, got %v", rangeAttrs["end_time_in_minute"])
	}
	if got, ok := rangeAttrs["day_in_week"].(types.List); !ok || got.IsNull() || len(got.Elements()) != 2 {
		t.Fatalf("effect_time_range.day_in_week must accept string/numeric day entries, got %v", rangeAttrs["day_in_week"])
	}
	body := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"startTime":          "1796868000000",
		"endTime":            "1796875200000",
		"effectTimeRange": map[string]interface{}{
			"dayInWeek":         []interface{}{int64(1), int64(3)},
			"startTimeInMinute": int64(60),
			"endTimeInMinute":   int64(120),
		},
	}
	if !maintainWindowReadBackMatches(object, body) {
		t.Fatal("convergence matching must accept the same scalar encodings as the state mapping")
	}
}

// TestUnitMaintainWindowEffectTimeRangeCanonicalDays verifies day_in_week is
// normalized consistently between convergence and state: the plan rejects
// unsorted/duplicate lists, state stores a sorted unique list and convergence
// accepts a server that reorders or deduplicates the days.
func TestUnitMaintainWindowEffectTimeRangeCanonicalDays(t *testing.T) {
	object := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"effectTimeRange": map[string]interface{}{
			"dayInWeek":         []interface{}{json.Number("3"), json.Number("1"), json.Number("3")},
			"startTimeInMinute": 60,
			"endTimeInMinute":   120,
		},
	}
	model := maintainWindowStateFromObject(object, "window-id", "workspace", "cn-shanghai", nil, nil)
	days := model.EffectTimeRange.Elements()[0].(types.Object).Attributes()["day_in_week"].(types.List).Elements()
	if len(days) != 2 || days[0].(types.Int64).ValueInt64() != 1 || days[1].(types.Int64).ValueInt64() != 3 {
		t.Fatalf("state day_in_week must be canonical sorted unique, got %v", days)
	}
	body := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"effectTimeRange": map[string]interface{}{
			"dayInWeek":         []interface{}{int64(1), int64(3)},
			"startTimeInMinute": int64(60),
			"endTimeInMinute":   int64(120),
		},
	}
	if !maintainWindowReadBackMatches(object, body) {
		t.Fatal("convergence must accept reordered/deduplicated days in the same canonical set semantics")
	}

	// The write-time body check must reject unsorted or duplicate day lists.
	for name, days := range map[string][]attr.Value{
		"unsorted":  {types.Int64Value(3), types.Int64Value(1)},
		"duplicate": {types.Int64Value(1), types.Int64Value(3), types.Int64Value(3)},
	} {
		attrs := map[string]attr.Value{
			"day_in_week":          types.ListValueMust(types.Int64Type, days),
			"start_time_in_minute": types.Int64Value(60),
			"end_time_in_minute":   types.Int64Value(120),
		}
		if _, diags := maintainWindowEffectTimeRangeBody(attrs); !diags.HasError() {
			t.Fatalf("%s day_in_week must be rejected before building the request body", name)
		}
	}
}

// TestUnitMaintainWindowEffectTimeRangeValidatorRejectsNonCanonicalDays checks
// the plan-time validator rejects unsorted and duplicate day lists so the
// canonical state can round-trip without an inconsistent result.
func TestUnitMaintainWindowEffectTimeRangeValidatorRejectsNonCanonicalDays(t *testing.T) {
	resource := &maintainWindowResource{}
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	listType := objType.AttributeTypes["effect_time_range"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	dayListType := elementType.AttributeTypes["day_in_week"].(tftypes.List)
	makeRange := func(days []tftypes.Value) tftypes.Value {
		return tftypes.NewValue(elementType, map[string]tftypes.Value{
			"day_in_week":          tftypes.NewValue(dayListType, days),
			"start_time_in_minute": tftypes.NewValue(tftypes.Number, 60),
			"end_time_in_minute":   tftypes.NewValue(tftypes.Number, 120),
		})
	}
	for name, days := range map[string][]tftypes.Value{
		"unsorted":  {tftypes.NewValue(tftypes.Number, 3), tftypes.NewValue(tftypes.Number, 1)},
		"duplicate": {tftypes.NewValue(tftypes.Number, 1), tftypes.NewValue(tftypes.Number, 3), tftypes.NewValue(tftypes.Number, 3)},
	} {
		configRaw := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
			"effect_time_range": tftypes.NewValue(listType, []tftypes.Value{makeRange(days)}),
		})
		resp := &fwresource.ValidateConfigResponse{}
		maintainWindowEffectTimeRangeValidator{}.ValidateResource(context.Background(), fwresource.ValidateConfigRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configRaw},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("%s day_in_week must be rejected by the plan-time validator", name)
		}
	}
	okConfig := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"effect_time_range": tftypes.NewValue(listType, []tftypes.Value{makeRange([]tftypes.Value{
			tftypes.NewValue(tftypes.Number, 1), tftypes.NewValue(tftypes.Number, 3),
		})}),
	})
	okResp := &fwresource.ValidateConfigResponse{}
	maintainWindowEffectTimeRangeValidator{}.ValidateResource(context.Background(), fwresource.ValidateConfigRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: okConfig},
	}, okResp)
	if okResp.Diagnostics.HasError() {
		t.Fatalf("a canonical ascending unique day list must pass the validator: %v", okResp.Diagnostics)
	}
}

// TestUnitMaintainWindowCreatePollsThroughEmptyEnvelope verifies that a 2xx
// GetMaintainWindow envelope without maintainWindow is treated as
// not-yet-readable during convergence instead of failing on the first read.
func TestUnitMaintainWindowCreatePollsThroughEmptyEnvelope(t *testing.T) {
	var getHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			_, _ = w.Write([]byte(`{"maintainWindowId":"empty-id"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/empty-id":
			if atomic.AddInt32(&getHits, 1) == 1 {
				_, _ = w.Write([]byte(`{"maintainWindow":null}`))
				return
			}
			_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"empty-id","maintainWindowName":"empty-window","workspace":"default-cms-123-cn-shanghai","startTime":"1796868000000","filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-01T00:00:00Z"}}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, raw := maintainWindowUnitCreateValue(t, resource, "empty-window")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("create must retry through an empty 2xx envelope: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&getHits); got != 2 {
		t.Fatalf("expected the read-back to be retried after the empty envelope, got %d GETs", got)
	}
}

// TestUnitMaintainWindowDeleteToleratesEmptyEnvelope verifies that delete
// verification keeps waiting when GetMaintainWindow returns a 2xx envelope
// without maintainWindow and succeeds once the window is reported absent.
func TestUnitMaintainWindowDeleteToleratesEmptyEnvelope(t *testing.T) {
	var getHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodDelete && req.URL.Path == "/maintainWindows/window-id":
			_, _ = w.Write([]byte(`{}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/window-id":
			if atomic.AddInt32(&getHits, 1) == 1 {
				_, _ = w.Write([]byte(`{"maintainWindow":null}`))
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"Code":"ResourceNotFound","Message":"not found"}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	stateRaw := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "window-id:default-cms-123-cn-shanghai"),
		"maintain_window_id": tftypes.NewValue(tftypes.String, "window-id"),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resource.Delete(context.Background(), fwresource.DeleteRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("delete verification must tolerate an empty 2xx envelope and keep waiting: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&getHits); got != 2 {
		t.Fatalf("expected the verification read to be retried, got %d GETs", got)
	}
}

// TestUnitMaintainWindowRequestBodyClearsRemovedOptionalFields verifies the
// per-field update contract of the live service: a string field removed from
// the configuration is sent as an explicit empty string so the service clears
// it, a configured value replaces the prior one, relation falls back to the
// server default when omitted, and effect_time_range keeps the planned value.
func TestUnitMaintainWindowRequestBodyClearsRemovedOptionalFields(t *testing.T) {
	conditionType := types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}
	conditions := types.ListValueMust(conditionType, []attr.Value{
		types.ObjectValueMust(maintainWindowConditionAttrTypes, map[string]attr.Value{
			"field": types.StringValue("labels.alertname"),
			"op":    types.StringValue("EQ"),
			"value": types.StringValue("CRITICAL"),
		}),
	})
	rangeA := types.ListValueMust(maintainWindowEffectTimeRangeObjectType, []attr.Value{
		types.ObjectValueMust(maintainWindowEffectTimeRangeAttrTypes, map[string]attr.Value{
			"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(1), types.Int64Value(3)}),
			"start_time_in_minute": types.Int64Value(60),
			"end_time_in_minute":   types.Int64Value(120),
		}),
	})
	rangeB := types.ListValueMust(maintainWindowEffectTimeRangeObjectType, []attr.Value{
		types.ObjectValueMust(maintainWindowEffectTimeRangeAttrTypes, map[string]attr.Value{
			"day_in_week":          types.ListValueMust(types.Int64Type, []attr.Value{types.Int64Value(2), types.Int64Value(4)}),
			"start_time_in_minute": types.Int64Value(120),
			"end_time_in_minute":   types.Int64Value(240),
		}),
	})
	prior := maintainWindowResourceModel{
		Description:     types.StringValue("description A"),
		Effective:       types.StringValue("* * 14-18 ? * *"),
		StartTime:       types.StringValue("1796868000000"),
		EndTime:         types.StringValue("1796875200000"),
		EffectTimeRange: rangeA,
		FilterSetting: types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
			"expression": types.StringValue("1 and 2"),
			"relation":   types.StringValue("OR"),
			"conditions": conditions,
		}),
	}

	removed := maintainWindowResourceModel{
		MaintainWindowName: types.StringValue("maintain-window"),
		Description:        types.StringNull(),
		Effective:          types.StringNull(),
		StartTime:          types.StringNull(),
		EndTime:            types.StringNull(),
		EffectTimeRange:    rangeB,
		FilterSetting: types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
			"expression": types.StringNull(),
			"relation":   types.StringValue("AND"),
			"conditions": conditions,
		}),
	}
	body, diags := maintainWindowRequestBody(removed, &prior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	for _, key := range []string{"description", "effective", "startTime", "endTime"} {
		if got, ok := body[key]; !ok || got != "" {
			t.Fatalf("removed %s must be sent as an explicit empty string, got %v (present=%v)", key, got, ok)
		}
	}
	if got := body["effectTimeRange"].(map[string]interface{})["startTimeInMinute"]; got != int64(120) {
		t.Fatalf("effectTimeRange must send the planned range, got %v", got)
	}
	filterSetting := body["filterSetting"].(map[string]interface{})
	if got, ok := filterSetting["expression"]; !ok || got != "" {
		t.Fatalf("removed expression must be sent as empty string, got %v (present=%v)", got, ok)
	}
	if got := filterSetting["relation"]; got != "AND" {
		t.Fatalf("relation must be sent as planned default AND, got %v", got)
	}

	createBody, diags := maintainWindowRequestBody(removed, nil)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	for _, key := range []string{"description", "effective", "startTime", "endTime"} {
		if _, ok := createBody[key]; ok {
			t.Fatalf("create must omit unconfigured %s, got %v", key, createBody[key])
		}
	}
	if got, ok := createBody["filterSetting"].(map[string]interface{})["relation"]; !ok || got != "AND" {
		t.Fatalf("create must send the planned default relation, got %v", got)
	}

	updated := removed
	updated.Description = types.StringValue("description B")
	updated.Effective = types.StringValue("* * 9-12 ? * *")
	updated.StartTime = types.StringValue("1796954400000")
	updated.EndTime = types.StringValue("1796961600000")
	updatedBody, diags := maintainWindowRequestBody(updated, &prior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	for key, want := range map[string]string{
		"description": "description B",
		"effective":   "* * 9-12 ? * *",
		"startTime":   "1796954400000",
		"endTime":     "1796961600000",
	} {
		if got := updatedBody[key]; got != want {
			t.Fatalf("updated %s must be sent as %q, got %v", key, want, got)
		}
	}

	noRelationPlan := removed
	noRelationPlan.FilterSetting = types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, map[string]attr.Value{
		"expression": types.StringNull(),
		"relation":   types.StringNull(),
		"conditions": conditions,
	})
	noRelationBody, diags := maintainWindowRequestBody(noRelationPlan, &prior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if _, ok := noRelationBody["filterSetting"].(map[string]interface{})["relation"]; ok {
		t.Fatalf("an absent plan relation must be omitted so the API default applies, got %v", noRelationBody["filterSetting"])
	}
}

// TestUnitMaintainWindowStateAfterClearDoesNotResurrectPrior verifies that a
// read-back after clearing description, effective, start_time and end_time
// keeps those values null even when the response reports empty or omitted keys,
// instead of falling back to the prior state.
func TestUnitMaintainWindowStateAfterClearDoesNotResurrectPrior(t *testing.T) {
	prior := maintainWindowResourceModel{
		Description: types.StringValue("description A"),
		Effective:   types.StringValue("* * 14-18 ? * *"),
		StartTime:   types.StringValue("1796868000000"),
		EndTime:     types.StringValue("1796875200000"),
		Enable:      types.BoolValue(true),
		UserId:      types.StringValue("user-1"),
		CreateTime:  types.StringValue("2026-12-01T00:00:00Z"),
		UpdateTime:  types.StringValue("2026-12-02T00:00:00Z"),
	}
	plan := maintainWindowResourceModel{
		MaintainWindowName: types.StringValue("maintain-window"),
		Description:        types.StringNull(),
		Effective:          types.StringNull(),
		StartTime:          types.StringNull(),
		EndTime:            types.StringNull(),
		Enable:             types.BoolUnknown(),
		UserId:             types.StringUnknown(),
		CreateTime:         types.StringUnknown(),
		UpdateTime:         types.StringUnknown(),
	}
	clearedObject := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
		"description":        "",
		"effective":          "",
		"enable":             true,
		"userId":             "user-1",
		"createTime":         "2026-12-01T00:00:00Z",
		"updateTime":         "2026-12-21T00:00:00Z",
	}
	model := maintainWindowStateFromObject(clearedObject, "window-id", "workspace", "cn-shanghai", &plan, &prior)
	for name, value := range map[string]types.String{
		"description": model.Description,
		"effective":   model.Effective,
		"start_time":  model.StartTime,
		"end_time":    model.EndTime,
	} {
		if !value.IsNull() {
			t.Fatalf("%s must stay null after being cleared, got %v", name, value)
		}
	}
	if got := model.UpdateTime.ValueString(); got != "2026-12-21T00:00:00Z" {
		t.Fatalf("update_time must use the reported value, got %q", got)
	}
	if got := model.CreateTime.ValueString(); got != "2026-12-01T00:00:00Z" {
		t.Fatalf("create_time must keep the prior known value, got %q", got)
	}

	omittedObject := map[string]interface{}{
		"maintainWindowName": "maintain-window",
		"workspace":          "workspace",
	}
	omitted := maintainWindowStateFromObject(omittedObject, "window-id", "workspace", "cn-shanghai", &plan, &prior)
	for name, value := range map[string]types.String{
		"description": omitted.Description,
		"effective":   omitted.Effective,
		"start_time":  omitted.StartTime,
		"end_time":    omitted.EndTime,
	} {
		if !value.IsNull() {
			t.Fatalf("%s must stay null when the response omits the cleared key, got %v", name, value)
		}
	}
}

// TestUnitMaintainWindowDestroyCheckIdentityAndAbsence verifies the CheckDestroy
// chain: special characters in the composite ID are decoded once and re-encoded
// once for the item path while the query uses the raw workspace, a live object
// is reported as existing, and only the production absence whitelist with the
// matching HTTP status is accepted as gone.
func TestUnitMaintainWindowDestroyCheckIdentityAndAbsence(t *testing.T) {
	compositeID := "win%3Aid:team%3Aprod"
	cases := []struct {
		name       string
		response   func(http.ResponseWriter)
		wantExists bool
		wantErr    bool
	}{
		{
			name: "absent with declared code",
			response: func(w http.ResponseWriter) {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"Code":"ResourceNotFound","Message":"not found"}`))
			},
			wantExists: false,
			wantErr:    false,
		},
		{
			name: "live object",
			response: func(w http.ResponseWriter) {
				_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"win:id","maintainWindowName":"name","workspace":"team:prod"}}`))
			},
			wantExists: true,
			wantErr:    false,
		},
		{
			name: "unrelated 404 business code stays an error",
			response: func(w http.ResponseWriter) {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"Code":"TaskNotExist","Message":"task not exist"}`))
			},
			wantExists: false,
			wantErr:    true,
		},
		{
			name: "404 without business code stays an error",
			response: func(w http.ResponseWriter) {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"Message":"not found"}`))
			},
			wantExists: false,
			wantErr:    true,
		},
		{
			name: "empty 2xx envelope is not proof of absence",
			response: func(w http.ResponseWriter) {
				_, _ = w.Write([]byte(`{"maintainWindow":null}`))
			},
			wantExists: false,
			wantErr:    true,
		},
	}
	for _, tc := range cases {
		var mismatches int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if req.URL.EscapedPath() != "/maintainWindows/win%3Aid" || req.URL.Query().Get("workspace") != "team:prod" {
				atomic.AddInt32(&mismatches, 1)
				_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"wrong","maintainWindowName":"wrong","workspace":"wrong"}}`))
				return
			}
			tc.response(w)
		})
		cli := newMaintainWindowTestClient(t, handler)
		exists, err := MaintainWindowDestroyCheck(context.Background(), cli, compositeID)
		if got := atomic.LoadInt32(&mismatches); got != 0 {
			t.Fatalf("%s: cleanup request did not use the decoded/encoded identity: %d mismatched request(s)", tc.name, got)
		}
		if (err != nil) != tc.wantErr {
			t.Fatalf("%s: error = %v, wantErr = %v", tc.name, err, tc.wantErr)
		}
		if exists != tc.wantExists {
			t.Fatalf("%s: exists = %v, want %v", tc.name, exists, tc.wantExists)
		}
	}

	var hits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&hits, 1)
	})
	cli := newMaintainWindowTestClient(t, handler)
	for _, malformed := range []string{"no-separator", ":workspace", "win-id:", "win%zz:workspace"} {
		if _, err := MaintainWindowDestroyCheck(context.Background(), cli, malformed); err == nil {
			t.Fatalf("malformed composite ID %q must fail the destroy check", malformed)
		}
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("malformed composite IDs must not send any request, got %d", got)
	}
}

// TestUnitMaintainWindowTimeoutsSchemaAndAccessors verifies the official
// terraform-plugin-framework-timeouts wiring: the schema declares the four
// operation timeouts, null/unknown values fall back to the 5-minute default,
// configured values are returned, and invalid durations report diagnostics.
func TestUnitMaintainWindowTimeoutsSchemaAndAccessors(t *testing.T) {
	ctx := context.Background()
	resource := &maintainWindowResource{}
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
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
		for _, tc := range []struct {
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
					ConfigValue: types.StringValue(tc.value),
				}, &validatorResp)
			}
			if validatorResp.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("timeouts.%s=%q validation error = %v, want %v", operation, tc.value, validatorResp.Diagnostics.HasError(), tc.wantError)
			}
		}
	}

	nullState := tfsdk.State{Schema: resourceSchema, Raw: maintainWindowUnitValue(t, objType, "window", nil)}
	var nullTimeouts timeouts.Value
	if diags := nullState.GetAttribute(ctx, path.Root("timeouts"), &nullTimeouts); diags.HasError() {
		t.Fatalf("decoding null timeouts: %v", diags)
	}
	if !nullTimeouts.IsNull() {
		t.Fatal("unset timeouts must decode as null")
	}
	if got, diags := nullTimeouts.Create(ctx, maintainWindowTimeout); diags.HasError() || got != maintainWindowTimeout {
		t.Fatalf("null create timeout = %s, want default %s; diagnostics = %v", got, maintainWindowTimeout, diags)
	}
	if got, diags := nullTimeouts.Read(ctx, maintainWindowTimeout); diags.HasError() || got != maintainWindowTimeout {
		t.Fatalf("null read timeout = %s, want default %s; diagnostics = %v", got, maintainWindowTimeout, diags)
	}
	if got, diags := nullTimeouts.Update(ctx, maintainWindowTimeout); diags.HasError() || got != maintainWindowTimeout {
		t.Fatalf("null update timeout = %s, want default %s; diagnostics = %v", got, maintainWindowTimeout, diags)
	}
	if got, diags := nullTimeouts.Delete(ctx, maintainWindowTimeout); diags.HasError() || got != maintainWindowTimeout {
		t.Fatalf("null delete timeout = %s, want default %s; diagnostics = %v", got, maintainWindowTimeout, diags)
	}

	configuredRaw := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"timeouts": maintainWindowUnitTimeoutsValue(t, objType, map[string]string{
			"create": "10m", "read": "11m", "update": "12m", "delete": "13m",
		}),
	})
	configuredState := tfsdk.State{Schema: resourceSchema, Raw: configuredRaw}
	var configured timeouts.Value
	if diags := configuredState.GetAttribute(ctx, path.Root("timeouts"), &configured); diags.HasError() {
		t.Fatalf("decoding configured timeouts: %v", diags)
	}
	if got, diags := configured.Create(ctx, maintainWindowTimeout); diags.HasError() || got != 10*time.Minute {
		t.Fatalf("configured create timeout = %s, want 10m; diagnostics = %v", got, diags)
	}
	if got, diags := configured.Read(ctx, maintainWindowTimeout); diags.HasError() || got != 11*time.Minute {
		t.Fatalf("configured read timeout = %s, want 11m; diagnostics = %v", got, diags)
	}
	if got, diags := configured.Update(ctx, maintainWindowTimeout); diags.HasError() || got != 12*time.Minute {
		t.Fatalf("configured update timeout = %s, want 12m; diagnostics = %v", got, diags)
	}
	if got, diags := configured.Delete(ctx, maintainWindowTimeout); diags.HasError() || got != 13*time.Minute {
		t.Fatalf("configured delete timeout = %s, want 13m; diagnostics = %v", got, diags)
	}

	timeoutsType := objType.AttributeTypes["timeouts"].(tftypes.Object)
	unknownAttrs := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name := range timeoutsType.AttributeTypes {
		if name == "create" {
			unknownAttrs[name] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
		} else {
			unknownAttrs[name] = tftypes.NewValue(tftypes.String, nil)
		}
	}
	unknownState := tfsdk.State{Schema: resourceSchema, Raw: maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"timeouts": tftypes.NewValue(timeoutsType, unknownAttrs),
	})}
	var unknown timeouts.Value
	if diags := unknownState.GetAttribute(ctx, path.Root("timeouts"), &unknown); diags.HasError() {
		t.Fatalf("decoding unknown timeout: %v", diags)
	}
	if got, diags := unknown.Create(ctx, maintainWindowTimeout); diags.HasError() || got != maintainWindowTimeout {
		t.Fatalf("unknown create timeout = %s, want default %s; diagnostics = %v", got, maintainWindowTimeout, diags)
	}

	invalidState := tfsdk.State{Schema: resourceSchema, Raw: maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"timeouts": maintainWindowUnitTimeoutsValue(t, objType, map[string]string{"create": "soon"}),
	})}
	var invalid timeouts.Value
	if diags := invalidState.GetAttribute(ctx, path.Root("timeouts"), &invalid); diags.HasError() {
		t.Fatalf("decoding invalid timeout: %v", diags)
	}
	if got, diags := invalid.Create(ctx, maintainWindowTimeout); !diags.HasError() || got != maintainWindowTimeout {
		t.Fatalf("invalid create timeout must report a diagnostic and keep the default, got %s diags=%v", got, diags)
	}
}

// TestUnitMaintainWindowReadPreservesTimeouts verifies Read keeps the
// configured timeouts block in the persisted state while refreshing the API
// fields.
func TestUnitMaintainWindowReadPreservesTimeouts(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"win-1","maintainWindowName":"name","workspace":"ws-1","startTime":"1796868000000","filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-02T00:00:00Z"}}`))
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	stateRaw := maintainWindowUnitValue(t, objType, "name", map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "win-1:ws-1"),
		"maintain_window_id": tftypes.NewValue(tftypes.String, "win-1"),
		"workspace":          tftypes.NewValue(tftypes.String, "ws-1"),
		"timeouts": maintainWindowUnitTimeoutsValue(t, objType, map[string]string{
			"create": "10m", "read": "11m", "update": "12m", "delete": "13m",
		}),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resource.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	var preserved timeouts.Value
	if diags := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &preserved); diags.HasError() {
		t.Fatalf("reading preserved timeouts: %v", diags)
	}
	if got, diags := preserved.Read(context.Background(), maintainWindowTimeout); diags.HasError() || got != 11*time.Minute {
		t.Fatalf("preserved read timeout = %s, want 11m; diagnostics = %v", got, diags)
	}
}

// TestUnitMaintainWindowConfiguredReadTimeoutCancellation verifies a user
// configured read timeout bounds the Read operation.
func TestUnitMaintainWindowConfiguredReadTimeoutCancellation(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		select {
		case <-req.Context().Done():
			return
		case <-time.After(2 * time.Second):
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"win-1","maintainWindowName":"name","workspace":"ws-1"}}`))
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	stateRaw := maintainWindowUnitValue(t, objType, "name", map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "win-1:ws-1"),
		"maintain_window_id": tftypes.NewValue(tftypes.String, "win-1"),
		"workspace":          tftypes.NewValue(tftypes.String, "ws-1"),
		"timeouts":           maintainWindowUnitTimeoutsValue(t, objType, map[string]string{"read": "50ms"}),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	start := time.Now()
	resource.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a configured 50ms read timeout must cancel the operation")
	}
	if elapsed := time.Since(start); elapsed > 1500*time.Millisecond {
		t.Fatalf("configured read timeout was not applied, elapsed %v", elapsed)
	}
}

// TestUnitMaintainWindowOperationBudgetSharedAcrossStages verifies Create
// derives one operation deadline from the configured create timeout and the
// post-write read-back spends only the remaining budget instead of restarting
// a full timeout after a slow write stage.
func TestUnitMaintainWindowOperationBudgetSharedAcrossStages(t *testing.T) {
	var postHits, getHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&postHits, 1)
			time.Sleep(1400 * time.Millisecond)
			_, _ = w.Write([]byte(`{"maintainWindowId":"budget-id"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/budget-id":
			atomic.AddInt32(&getHits, 1)
			_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"budget-id","maintainWindowName":"budget-window","workspace":"default-cms-123-cn-shanghai","description":"old description","startTime":"1796868000000","filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-02T00:00:00Z"}}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	raw := maintainWindowUnitValue(t, objType, "budget-window", map[string]tftypes.Value{
		"description": tftypes.NewValue(tftypes.String, "new description"),
		"start_time":  tftypes.NewValue(tftypes.String, "1796868000000"),
		"timeouts":    maintainWindowUnitTimeoutsValue(t, objType, map[string]string{"create": "2s"}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	start := time.Now()
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
	}, resp)
	elapsed := time.Since(start)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a non-converging read-back must report an error, got %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "did not converge") {
		t.Fatalf("missing non-convergence diagnostic: %v", resp.Diagnostics)
	}
	if elapsed < 1300*time.Millisecond {
		t.Fatalf("the slow write stage was not actually driven, elapsed %v", elapsed)
	}
	if elapsed >= 3*time.Second {
		t.Fatalf("the post-write read-back restarted a full budget instead of sharing the 2s operation deadline, elapsed %v", elapsed)
	}
	if got := atomic.LoadInt32(&postHits); got != 1 {
		t.Fatalf("expected one POST attempt, got %d", got)
	}
	if got := atomic.LoadInt32(&getHits); got == 0 {
		t.Fatal("expected the read-back to be attempted within the remaining budget")
	}
}

// TestUnitMaintainWindowScanExactNameIDs verifies the production scan filters
// fuzzy names and unusable ids and keeps the exact-name createTime.
func TestUnitMaintainWindowScanExactNameIDs(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"maintainWindowList":[null,{"maintainWindowName":"prefix-target","maintainWindowId":"fuzzy-id","createTime":"2026-12-01T00:00:00Z"},{"maintainWindowName":"target"},{"maintainWindowName":"target","maintainWindowId":""},{"maintainWindowName":"target","maintainWindowId":"exact-id","createTime":"2026-12-01T00:00:00Z"}],"nextToken":""}`))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ids, err := resource.maintainWindowScanExactNameIDs(ctx, "workspace", "target")
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if len(ids) != 1 || ids[0] != "exact-id" {
		t.Fatalf("expected only the exact-name id, got %v", ids)
	}
	matches, err := resource.maintainWindowScanExactNameMatches(ctx, "workspace", "target")
	if err != nil {
		t.Fatalf("scan matches failed: %v", err)
	}
	if len(matches) != 1 || matches[0].ID != "exact-id" || matches[0].CreateTime != "2026-12-01T00:00:00Z" {
		t.Fatalf("unexpected exact-name matches: %+v", matches)
	}
}

// TestUnitMaintainWindowResolveCreatedIDPaginatesNextToken verifies the create
// id recovery walks a non-empty nextToken to the next page, sends the previous
// cursor in the query, and resolves a target found only on that page.
func TestUnitMaintainWindowResolveCreatedIDPaginatesNextToken(t *testing.T) {
	createTime := time.Now().UTC().Format(time.RFC3339)
	var requests int32
	var tokens []string
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&requests, 1)
		if req.URL.Path != "/maintainWindows" {
			t.Errorf("unexpected resolve path %s", req.URL.Path)
		}
		if got := req.URL.Query().Get("workspace"); got != "workspace" {
			t.Errorf("workspace query = %q, want workspace", got)
		}
		if got := req.URL.Query().Get("maintainWindowName"); got != "target" {
			t.Errorf("maintainWindowName query = %q, want target", got)
		}
		if got := req.URL.Query().Get("maxResults"); got != "100" {
			t.Errorf("maxResults query = %q, want 100", got)
		}
		token := req.URL.Query().Get("nextToken")
		tokens = append(tokens, token)
		w.Header().Set("Content-Type", "application/json")
		switch token {
		case "":
			_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"target-extended","maintainWindowId":"fuzzy-id","createTime":%q}],"nextToken":"cursor-1"}`, createTime)))
		case "cursor-1":
			_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"target","maintainWindowId":"paged-id","createTime":%q}],"nextToken":""}`, createTime)))
		default:
			t.Errorf("unexpected nextToken %q", token)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	id, err := resource.maintainWindowResolveCreatedID(ctx, "workspace", "target", 5*time.Second, nil, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if id != "paged-id" {
		t.Fatalf("expected the second-page id, got %q", id)
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("expected two page requests, got %d", got)
	}
	if len(tokens) != 2 || tokens[0] != "" || tokens[1] != "cursor-1" {
		t.Fatalf("second page must carry the first page cursor, got tokens %v", tokens)
	}
}

// TestUnitMaintainWindowResolveCreatedIDSecondPageNoMatch verifies a scan whose
// second page ends without a match does not adopt the fuzzy first-page entry.
func TestUnitMaintainWindowResolveCreatedIDSecondPageNoMatch(t *testing.T) {
	createTime := time.Now().UTC().Format(time.RFC3339)
	var requests int32
	var secondToken string
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&requests, 1)
		token := req.URL.Query().Get("nextToken")
		w.Header().Set("Content-Type", "application/json")
		if token == "" {
			_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"target-extended","maintainWindowId":"fuzzy-id","createTime":%q}],"nextToken":"cursor-1"}`, createTime)))
			return
		}
		secondToken = token
		_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"other","maintainWindowId":"other-id","createTime":%q}],"nextToken":""}`, createTime)))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	id, err := resource.maintainWindowResolveCreatedID(ctx, "workspace", "target", 250*time.Millisecond, nil, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("an empty second page must end the scan without an error, got %v", err)
	}
	if id != "" {
		t.Fatalf("an empty second page must not adopt a fuzzy first-page entry, got %q", id)
	}
	if got := atomic.LoadInt32(&requests); got < 2 {
		t.Fatalf("expected both pages to be requested, got %d", got)
	}
	if secondToken != "cursor-1" {
		t.Fatalf("second page must use the first page cursor, got %q", secondToken)
	}
}

// TestUnitMaintainWindowScanPageLimitIsIncomplete verifies hitting the page
// guard is reported as an incomplete scan error and never treated as a known
// empty baseline or an empty create-id resolution.
func TestUnitMaintainWindowScanPageLimitIsIncomplete(t *testing.T) {
	var hits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":"next-cursor"}`))
	})
	resource := newMaintainWindowTestResource(t, handler)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := resource.maintainWindowScanExactNameMatches(ctx, "workspace", "target"); err == nil || !strings.Contains(err.Error(), "pagination did not finish") {
		t.Fatalf("hitting the page limit must fail the scan, got %v", err)
	}
	if got := atomic.LoadInt32(&hits); got != maintainWindowListMaxPages {
		t.Fatalf("expected %d page requests before the guard, got %d", maintainWindowListMaxPages, got)
	}

	atomic.StoreInt32(&hits, 0)
	ids, known, err := resource.maintainWindowExistingNameIDs(ctx, time.Now().Add(30*time.Second), "workspace", "target")
	if known || ids != nil || err == nil {
		t.Fatalf("an incomplete scan must keep the create baseline unknown, got known=%v ids=%v err=%v", known, ids, err)
	}
	if got := atomic.LoadInt32(&hits); got != maintainWindowListMaxPages {
		t.Fatalf("expected %d baseline page requests, got %d", maintainWindowListMaxPages, got)
	}

	atomic.StoreInt32(&hits, 0)
	if id, err := resource.maintainWindowResolveCreatedID(ctx, "workspace", "target", 5*time.Second, nil, time.Now().Add(-time.Minute)); err == nil || id != "" {
		t.Fatalf("an incomplete scan must fail the create-id resolution instead of returning no candidate, got id=%q err=%v", id, err)
	}
}

// TestUnitMaintainWindowBudgetNotResetAfterLongRecovery verifies that a long
// uncertain-create name recovery consumes the same create deadline as the
// post-write read-back: the read-back spends only the remaining budget instead
// of restarting the configured 5s timeout after the recovery finishes.
func TestUnitMaintainWindowBudgetNotResetAfterLongRecovery(t *testing.T) {
	var listHits, postHits, getHits int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows":
			attempt := atomic.AddInt32(&listHits, 1)
			switch attempt {
			case 1, 2:
				_, _ = w.Write([]byte(`{"maintainWindowList":[],"nextToken":""}`))
			default:
				createTime := time.Now().UTC().Format(time.RFC3339Nano)
				_, _ = w.Write([]byte(fmt.Sprintf(`{"maintainWindowList":[{"maintainWindowName":"budget-window","maintainWindowId":"budget-id","createTime":%q}],"nextToken":""}`, createTime)))
			}
		case req.Method == http.MethodPost && req.URL.Path == "/maintainWindows":
			atomic.AddInt32(&postHits, 1)
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"Code":"Throttling","Message":"request was throttled"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/budget-id":
			atomic.AddInt32(&getHits, 1)
			_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"budget-id","maintainWindowName":"budget-window","workspace":"default-cms-123-cn-shanghai","description":"old description","startTime":"1796868000000","filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-02T00:00:00Z"}}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	raw := maintainWindowUnitValue(t, objType, "budget-window", map[string]tftypes.Value{
		"description": tftypes.NewValue(tftypes.String, "new description"),
		"start_time":  tftypes.NewValue(tftypes.String, "1796868000000"),
		"timeouts":    maintainWindowUnitTimeoutsValue(t, objType, map[string]string{"create": "5s"}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: raw}}
	start := time.Now()
	resource.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
	}, resp)
	elapsed := time.Since(start)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a non-converging read-back after name recovery must report an error, got %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "did not converge") {
		t.Fatalf("missing non-convergence diagnostic: %v", resp.Diagnostics)
	}
	if elapsed < 2800*time.Millisecond {
		t.Fatalf("the name recovery stage was not actually driven long enough, elapsed %v", elapsed)
	}
	if elapsed >= 6500*time.Millisecond {
		t.Fatalf("the post-recovery read-back restarted a full 5s budget instead of sharing the create deadline, elapsed %v", elapsed)
	}
	if got := atomic.LoadInt32(&postHits); got != 1 {
		t.Fatalf("expected one POST attempt, got %d", got)
	}
	if got := atomic.LoadInt32(&listHits); got != 3 {
		t.Fatalf("expected a baseline list, one empty recovery poll and one recovered poll, got %d list calls", got)
	}
	if got := atomic.LoadInt32(&getHits); got == 0 {
		t.Fatal("expected the read-back to be attempted within the remaining budget")
	}
}

// TestUnitMaintainWindowUpdateClearsRemovedStringsOnWire drives Update against
// an HTTP fixture and verifies the actual JSON body sends explicit empty
// strings for removed description/effective/startTime/endTime and expression,
// restores relation AND, resends the retained effect_time_range, and persists
// the cleared state.
func TestUnitMaintainWindowUpdateClearsRemovedStringsOnWire(t *testing.T) {
	var putBody map[string]interface{}
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodPut && req.URL.Path == "/maintainWindows/window-id":
			_ = json.NewDecoder(req.Body).Decode(&putBody)
			_, _ = w.Write([]byte(`{"maintainWindowId":"window-id"}`))
		case req.Method == http.MethodGet && req.URL.Path == "/maintainWindows/window-id":
			_, _ = w.Write([]byte(`{"maintainWindow":{"maintainWindowId":"window-id","maintainWindowName":"window","workspace":"default-cms-123-cn-shanghai","description":"","effective":"","effectTimeRange":{"dayInWeek":[1,3],"startTimeInMinute":60,"endTimeInMinute":120},"filterSetting":{"relation":"AND","conditions":[{"field":"labels.alertname","op":"EQ","value":"CRITICAL"}]},"enable":true,"userId":"user-1","createTime":"2026-12-01T00:00:00Z","updateTime":"2026-12-02T00:00:00Z"}}`))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	resource := newMaintainWindowTestResource(t, handler)
	resourceSchema, objType := maintainWindowUnitSchemaAndType(t, resource)
	filterType := objType.AttributeTypes["filter_setting"].(tftypes.Object)
	conditionsType := filterType.AttributeTypes["conditions"].(tftypes.List)
	conditionType := conditionsType.ElementType.(tftypes.Object)
	condition := tftypes.NewValue(conditionType, map[string]tftypes.Value{
		"field": tftypes.NewValue(tftypes.String, "labels.alertname"),
		"op":    tftypes.NewValue(tftypes.String, "EQ"),
		"value": tftypes.NewValue(tftypes.String, "CRITICAL"),
	})
	buildFilter := func(expression, relation interface{}) tftypes.Value {
		return tftypes.NewValue(filterType, map[string]tftypes.Value{
			"expression": tftypes.NewValue(tftypes.String, expression),
			"relation":   tftypes.NewValue(tftypes.String, relation),
			"conditions": tftypes.NewValue(conditionsType, []tftypes.Value{condition}),
		})
	}
	rangeValue := maintainWindowUnitEffectTimeRangeValue(t, objType)
	stateRaw := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "window-id:default-cms-123-cn-shanghai"),
		"maintain_window_id": tftypes.NewValue(tftypes.String, "window-id"),
		"description":        tftypes.NewValue(tftypes.String, "old description"),
		"effective":          tftypes.NewValue(tftypes.String, "* * 14-18 ? * *"),
		"start_time":         tftypes.NewValue(tftypes.String, "1796868000000"),
		"end_time":           tftypes.NewValue(tftypes.String, "1796875200000"),
		"effect_time_range":  rangeValue,
		"filter_setting":     buildFilter("1 and 2", "OR"),
	})
	planRaw := maintainWindowUnitValue(t, objType, "window", map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "window-id:default-cms-123-cn-shanghai"),
		"maintain_window_id": tftypes.NewValue(tftypes.String, "window-id"),
		"description":        tftypes.NewValue(tftypes.String, nil),
		"effective":          tftypes.NewValue(tftypes.String, nil),
		"start_time":         tftypes.NewValue(tftypes.String, nil),
		"end_time":           tftypes.NewValue(tftypes.String, nil),
		"effect_time_range":  rangeValue,
		"filter_setting":     buildFilter(nil, "AND"),
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resource.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("update through the wire fixture failed: %v", resp.Diagnostics)
	}
	for _, key := range []string{"description", "effective", "startTime", "endTime"} {
		if got, ok := putBody[key]; !ok || got != "" {
			t.Fatalf("wire body must send removed %s as an explicit empty string, got %v (present=%v)", key, got, ok)
		}
	}
	filterBody, ok := putBody["filterSetting"].(map[string]interface{})
	if !ok {
		t.Fatalf("wire body missing filterSetting: %v", putBody)
	}
	if got, ok := filterBody["expression"]; !ok || got != "" {
		t.Fatalf("wire body must send removed expression as an explicit empty string, got %v (present=%v)", got, ok)
	}
	if got := filterBody["relation"]; got != "AND" {
		t.Fatalf("wire body must send relation AND, got %v", got)
	}
	rangeBody, ok := putBody["effectTimeRange"].(map[string]interface{})
	if !ok || rangeBody["startTimeInMinute"] != float64(60) || rangeBody["endTimeInMinute"] != float64(120) {
		t.Fatalf("wire body must resend the retained effectTimeRange, got %v", putBody["effectTimeRange"])
	}
	var state maintainWindowResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	for name, value := range map[string]types.String{
		"description": state.Description,
		"effective":   state.Effective,
		"start_time":  state.StartTime,
		"end_time":    state.EndTime,
	} {
		if !value.IsNull() {
			t.Fatalf("%s must be null after the wire update, got %v", name, value)
		}
	}
	if state.EffectTimeRange.IsNull() || len(state.EffectTimeRange.Elements()) != 1 {
		t.Fatalf("effect_time_range must stay in state, got %v", state.EffectTimeRange)
	}
	if got, ok := state.FilterSetting.Attributes()["relation"].(types.String); !ok || got.ValueString() != "AND" {
		t.Fatalf("relation must be AND in state, got %v", state.FilterSetting.Attributes()["relation"])
	}
}
