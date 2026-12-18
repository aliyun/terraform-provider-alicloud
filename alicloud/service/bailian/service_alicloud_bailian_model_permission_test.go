package bailian

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	tea "github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestUnitBailianPermissionMerge* guard the F-05 fix: ListModelPermissions is
// read with authorizationScope=AUTHORIZED, which returns only models with a
// granted action, so a configured entry whose permissions are all false never
// appears in the response. The old refresh built the state purely from the
// response, dropping such entries — config kept the all-false element while
// state lost it, so every plan showed a diff. The merge now persists
// response-missing entries as all-false. The out-of-band cases additionally
// guard the F-01/F-03 fixes: response-only models must never be merged into
// the Required models list — in any access_all_entities mode — or
// state.models exceeds plan.models and apply fails with "Provider produced
// inconsistent result after apply".

func bailianPermissionTestEntry(model string, inference, fineTune, deploy bool) types.Object {
	return types.ObjectValueMust(bailianModelPermissionAttrTypes, map[string]attr.Value{
		"model":     types.StringValue(model),
		"inference": types.BoolValue(inference),
		"fine_tune": types.BoolValue(fineTune),
		"deploy":    types.BoolValue(deploy),
	})
}

func bailianPermissionTestList(t *testing.T, entries ...types.Object) types.List {
	t.Helper()
	values := make([]attr.Value, 0, len(entries))
	for _, e := range entries {
		values = append(values, e)
	}
	list, diags := types.ListValue(bailianModelPermissionObjectType, values)
	if diags.HasError() {
		t.Fatalf("building prior models list: %v", diags.Errors())
	}
	return list
}

func bailianPermissionTestItem(model string, inference, fineTune, deploy bool) map[string]interface{} {
	return map[string]interface{}{
		"model": model,
		"permissions": map[string]interface{}{
			"inference": inference,
			"fineTune":  fineTune,
			"deploy":    deploy,
		},
	}
}

// bailianPermissionMergeEntry reads back one merged element as
// (model, inference, fineTune, deploy).
func bailianPermissionMergeEntry(t *testing.T, values []attr.Value, index int) (string, bool, bool, bool) {
	t.Helper()
	obj, ok := values[index].(types.Object)
	if !ok {
		t.Fatalf("merged element %d is %T, want object", index, values[index])
	}
	attrs := obj.Attributes()
	model, _ := attrs["model"].(types.String)
	inference, _ := attrs["inference"].(types.Bool)
	fineTune, _ := attrs["fine_tune"].(types.Bool)
	deploy, _ := attrs["deploy"].(types.Bool)
	return model.ValueString(), inference.ValueBool(), fineTune.ValueBool(), deploy.ValueBool()
}

func TestUnitBailianPermissionMergeRevokedEntryPersistsAllFalse(t *testing.T) {
	// The F-05 case: the prior list carries an entry with all permissions
	// false and the AUTHORIZED response is empty (no granted action).
	prior := bailianPermissionTestList(t, bailianPermissionTestEntry("qwen-plus", false, false, false))
	values := bailianPermissionMergeModels(prior, nil)
	if len(values) != 1 {
		t.Fatalf("expected the revoked entry to persist, got %d entries", len(values))
	}
	model, inference, fineTune, deploy := bailianPermissionMergeEntry(t, values, 0)
	if model != "qwen-plus" || inference || fineTune || deploy {
		t.Fatalf("expected qwen-plus all-false, got (%q, %v, %v, %v)", model, inference, fineTune, deploy)
	}
}

func TestUnitBailianPermissionMergeListedEntryUsesResponse(t *testing.T) {
	// An entry the response carries is rebuilt from the response, so an
	// out-of-band revocation of a granted action surfaces as drift.
	prior := bailianPermissionTestList(t, bailianPermissionTestEntry("qwen-plus", true, false, false))
	items := []map[string]interface{}{bailianPermissionTestItem("qwen-plus", false, false, false)}
	values := bailianPermissionMergeModels(prior, items)
	if len(values) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(values))
	}
	if _, inference, _, _ := bailianPermissionMergeEntry(t, values, 0); inference {
		t.Fatal("expected the response value (inference=false) to win over the plan value true")
	}
}

// TestUnitBailianPermissionMergeOutOfBandEntryStaysOutOfState guards the F-01
// fix under KEEP (the omitted default): a model granted out of band is not in
// the prior list and must stay out of the merged result — the old append made
// state.models exceed the plan and apply failed with "Provider produced
// inconsistent result after apply (.models: new element has appeared)" while
// the out-of-band grant itself was never revoked. state.models mirrors the
// configuration exactly; the out-of-band grant is unmanaged drift the user
// brings under management by adding an entry.
func TestUnitBailianPermissionMergeOutOfBandEntryStaysOutOfState(t *testing.T) {
	prior := bailianPermissionTestList(t, bailianPermissionTestEntry("qwen-plus", true, false, false))
	items := []map[string]interface{}{
		bailianPermissionTestItem("qwen-plus", true, false, false),
		bailianPermissionTestItem("qwen-turbo", true, false, false),
	}
	values := bailianPermissionMergeModels(prior, items)
	if len(values) != 1 {
		t.Fatalf("expected the configured entry only, got %d entries", len(values))
	}
	if model, _, _, _ := bailianPermissionMergeEntry(t, values, 0); model != "qwen-plus" {
		t.Fatalf("expected qwen-plus, got %q", model)
	}
}

func TestUnitBailianPermissionMergeNullPriorReturnsResponse(t *testing.T) {
	// After an import the prior list is null: the merge reduces to the
	// response alone.
	items := []map[string]interface{}{bailianPermissionTestItem("qwen-plus", true, false, false)}
	values := bailianPermissionMergeModels(types.ListNull(bailianModelPermissionObjectType), items)
	if len(values) != 1 {
		t.Fatalf("expected the response entry only, got %d", len(values))
	}
	if model, inference, _, _ := bailianPermissionMergeEntry(t, values, 0); model != "qwen-plus" || !inference {
		t.Fatalf("expected qwen-plus inference=true, got (%q, %v)", model, inference)
	}
}

func TestUnitBailianPermissionMergePriorOrderLeads(t *testing.T) {
	// The state list keeps the configuration order even when the response
	// orders models differently.
	prior := bailianPermissionTestList(
		t,
		bailianPermissionTestEntry("qwen-plus", true, false, false),
		bailianPermissionTestEntry("qwen-turbo", false, true, false),
	)
	items := []map[string]interface{}{
		bailianPermissionTestItem("qwen-turbo", false, true, false),
		bailianPermissionTestItem("qwen-plus", true, false, false),
	}
	values := bailianPermissionMergeModels(prior, items)
	if len(values) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(values))
	}
	if model, _, _, _ := bailianPermissionMergeEntry(t, values, 0); model != "qwen-plus" {
		t.Fatalf("expected the prior order to lead (qwen-plus first), got %q", model)
	}
}

func TestUnitBailianPermissionMergeOpenSkipsBulkGranted(t *testing.T) {
	// F-03: with a bulk OPEN action in effect, ListModelPermissions returns
	// every granted model (the bulk action's own product). Those response-only
	// models must stay out of the Required models list, or state.models
	// diverges from plan.models and every apply fails with an inconsistent
	// result. The never-append rule (F-01) covers OPEN the same way, so no
	// mode-specific short-circuit is needed.
	prior := bailianPermissionTestList(t, bailianPermissionTestEntry("qwen-plus", true, false, false))
	items := []map[string]interface{}{
		bailianPermissionTestItem("qwen-max", true, false, false),
		bailianPermissionTestItem("qwen-plus", true, false, false),
		bailianPermissionTestItem("qwen-turbo", true, false, false),
	}
	values := bailianPermissionMergeModels(prior, items)
	if len(values) != 1 {
		t.Fatalf("expected the configured subset only, got %d entries", len(values))
	}
	if model, inference, _, _ := bailianPermissionMergeEntry(t, values, 0); model != "qwen-plus" || !inference {
		t.Fatalf("expected qwen-plus inference=true, got (%q, %v)", model, inference)
	}
}

// TestUnitBailianPermissionMergeCloseDoesNotAppendOutOfBand guards the F-01
// fix under CLOSE: the never-append rule holds in every mode, so a model the
// server still returns beyond the configuration (e.g. a grant removed from
// `models` in a previous apply -- KEEP never revokes it) stays out of
// state.models instead of reappearing as a new element and failing apply.
func TestUnitBailianPermissionMergeCloseDoesNotAppendOutOfBand(t *testing.T) {
	prior := bailianPermissionTestList(t, bailianPermissionTestEntry("qwen-plus", true, false, false))
	items := []map[string]interface{}{
		bailianPermissionTestItem("qwen-plus", true, false, false),
		bailianPermissionTestItem("qwen-turbo", true, false, false),
	}
	values := bailianPermissionMergeModels(prior, items)
	if len(values) != 1 {
		t.Fatalf("expected the configured entry only, got %d entries", len(values))
	}
	if model, _, _, _ := bailianPermissionMergeEntry(t, values, 0); model != "qwen-plus" {
		t.Fatalf("expected qwen-plus, got %q", model)
	}
}

// TestUnitBailianPermissionCreateReadFailureKeepsIdentity guards the P1 fix
// for the create (review 263297874): Create called UpdateModelPermissions and
// only read the permissions back via ListModelPermissions before its first
// State.Set, so a read-back failure (network, permission or response-parse
// error) returned with no id/workspace_id in state — the cloud permission had
// changed while Terraform held no management record, and a later config
// removal could not locate the resource to revoke. The regression drives a
// real framework Create over a local HTTP transport (the emr-serverless-spark
// in-process pattern): the POST grant succeeds, the first GET answers a
// response-parse failure (a 200 envelope without the F-02 "list" container),
// and the test asserts the apply errors while the persisted state keeps the
// workspace identity and a fully-known configuration. It also asserts the
// contract the review set for the recovery half: once the read recovers, Read
// locates the same workspace through exactly one more list call — never a
// second write and never the CLOSE bulk revoke as an automatic rollback,
// which would destroy out-of-band grants the config never owned.

func TestUnitBailianPermissionCreateReadFailureKeepsIdentity(t *testing.T) {
	const workspaceId = "ws-unit-mp-1"
	var recovered atomic.Bool
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/modelstudio/models/permissions":
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decoding the UpdateModelPermissions body: %v", err)
				return
			}
			if got := fmt.Sprint(body["workspaceId"]); got != workspaceId {
				t.Errorf("the grant posted workspaceId %q, want %q", got, workspaceId)
			}
			if _, ok := body["accessAllEntities"]; ok {
				t.Errorf("the grant must not carry a bulk action, got accessAllEntities %v", body["accessAllEntities"])
			}
			if got := fmt.Sprint(body["models.1.model"]); got != "qwen-plus" {
				t.Errorf("the grant posted models.1.model %q, want qwen-plus", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-post-1"})
		case r.Method == "GET" && r.URL.Path == "/modelstudio/models/permissions":
			if got := r.URL.Query().Get("workspaceId"); got != workspaceId {
				t.Errorf("the permission list queried workspaceId %q, want %q", got, workspaceId)
			}
			if !recovered.Load() {
				// Phase 1: the write succeeded but the read-back payload is
				// unusable — an envelope without the "list" container fails the
				// F-02 shape guard, the response-parse failure class of the
				// review.
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"requestId": "req-get-1"})
				return
			}
			// Phase 2: the read recovers and answers the granted model.
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"requestId": "req-get-2",
				"list":      []interface{}{bailianPermissionTestItem("qwen-plus", true, false, false)},
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := bailianPermissionUnitResource(t, apiClient)
	resourceSchema, planValue := bailianPermissionUnitCreatePlanValue(t, r, workspaceId)
	resp := bailianPermissionUnitRunCreate(t, r, resourceSchema, planValue)

	// The apply must fail: the read-back failure is surfaced, not swallowed.
	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose read-back fails must error the apply")
	}
	// The identity must survive. Model permissions are scoped per workspace,
	// so id == workspace_id (pre-fix this fails: no State.Set ran before the
	// read-back, so id stays the plan's unknown placeholder).
	if got := bailianPermissionUnitStateString(t, &resp.State, "id"); got.IsUnknown() || got.ValueString() != workspaceId {
		t.Fatalf("the failed create must keep the workspace identity, got id %q (unknown=%v)", got.ValueString(), got.IsUnknown())
	}
	if got := bailianPermissionUnitStateString(t, &resp.State, "workspace_id"); got.ValueString() != workspaceId {
		t.Fatalf("the failed create must keep workspace_id, got %q", got.ValueString())
	}
	if got := bailianPermissionUnitStateString(t, &resp.State, "access_all_entities"); !got.IsNull() {
		t.Fatalf("the omitted access_all_entities must persist as null, got %q", got.ValueString())
	}
	bailianPermissionUnitAssertModels(t, &resp.State, "qwen-plus", true, false, false)
	if got := recorder.count("POST /modelstudio/models/permissions"); got != 1 {
		t.Fatalf("the create must issue exactly one UpdateModelPermissions call, got %d", got)
	}
	if got := recorder.count("GET /modelstudio/models/permissions"); got != 1 {
		t.Fatalf("the failed read-back must be a single ListModelPermissions call, got %d", got)
	}

	// Recovery: the next refresh locates the workspace the failed create left
	// in state — one more list round trip, no second write, no CLOSE revoke.
	recovered.Store(true)
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: resp.State.Raw}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: resp.State.Raw}}
	r.Read(context.Background(), readReq, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("refreshing the workspace the failed create owns: %v", readResp.Diagnostics)
	}
	if got := bailianPermissionUnitStateString(t, &readResp.State, "id"); got.ValueString() != workspaceId {
		t.Fatalf("the refreshed id must stay %q, got %q", workspaceId, got.ValueString())
	}
	if got := bailianPermissionUnitStateString(t, &readResp.State, "workspace_id"); got.ValueString() != workspaceId {
		t.Fatalf("the refreshed workspace_id must stay %q, got %q", workspaceId, got.ValueString())
	}
	bailianPermissionUnitAssertModels(t, &readResp.State, "qwen-plus", true, false, false)
	if got := recorder.count("GET /modelstudio/models/permissions"); got != 2 {
		t.Fatalf("the recovery must be exactly one more ListModelPermissions call, got %d", got)
	}
	if got := recorder.count("POST /modelstudio/models/permissions"); got != 1 {
		t.Fatalf("the recovery must not write or revoke permissions again, got %d POST calls", got)
	}
}

// bailianPermissionUnitRecorder counts the transport calls the in-process
// Create/Read pair issues, so the regression can assert the exact call
// accounting (one grant, no revoke, one list per read).
type bailianPermissionUnitRecorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *bailianPermissionUnitRecorder) record(call string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, call)
}

func (r *bailianPermissionUnitRecorder) count(call string) int {
	total := 0
	for _, recorded := range r.calls {
		if recorded == call {
			total++
		}
	}
	return total
}

// bailianPermissionUnitTestClient wires a real connectivity.AliyunClient at a
// local httptest server (the emr-serverless-spark in-process pattern): a
// static access_key credential, no region validation, and the ModelStudio
// ROA endpoint stored under its snake-cased product key, so the resource
// under test exercises the production transport and request encoding.
func bailianPermissionUnitTestClient(t *testing.T, handler http.HandlerFunc) (*client.AliyunClient, *bailianPermissionUnitRecorder) {
	t.Helper()
	recorder := &bailianPermissionUnitRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder.record(r.Method + " " + r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("modelstudio", endpoint)
	return client, recorder
}

// bailianPermissionUnitResource builds the resource with the test client
// injected through the public Configure entry point.
func bailianPermissionUnitResource(t *testing.T, apiClient *client.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewBailianModelPermissionResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	return r
}

// bailianPermissionUnitCreatePlanValue builds the plan a real apply would
// send: every attribute starts as the framework's unknown placeholder, then
// the Required fields take their configured values, an omitted plain-Optional
// attribute plans as null, and the Computed id stays unknown.
func bailianPermissionUnitCreatePlanValue(t *testing.T, r fwresource.Resource, workspaceId string) (fwschema.Schema, tftypes.Value) {
	t.Helper()
	resourceSchema, objType := bailianPermissionUnitSchemaAndType(t, r)
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, tftypes.UnknownValue)
	}
	values["workspace_id"] = tftypes.NewValue(tftypes.String, workspaceId)
	values["access_all_entities"] = tftypes.NewValue(tftypes.String, nil)
	modelsType, ok := objType.AttributeTypes["models"].(tftypes.List)
	if !ok {
		t.Fatalf("models attribute type is %T, want tftypes.List", objType.AttributeTypes["models"])
	}
	entryType, ok := modelsType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("models element type is %T, want tftypes.Object", modelsType.ElementType)
	}
	entry := tftypes.NewValue(entryType, map[string]tftypes.Value{
		"model":     tftypes.NewValue(tftypes.String, "qwen-plus"),
		"inference": tftypes.NewValue(tftypes.Bool, true),
		"fine_tune": tftypes.NewValue(tftypes.Bool, false),
		"deploy":    tftypes.NewValue(tftypes.Bool, false),
	})
	values["models"] = tftypes.NewValue(modelsType, []tftypes.Value{entry})
	return resourceSchema, tftypes.NewValue(objType, values)
}

func bailianPermissionUnitSchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}

func bailianPermissionUnitRunCreate(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, planValue tftypes.Value) *fwresource.CreateResponse {
	t.Helper()
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), req, resp)
	return resp
}

func bailianPermissionUnitStateString(t *testing.T, state *tfsdk.State, name string) types.String {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value
}

// bailianPermissionUnitAssertModels asserts the persisted models list is
// fully known and holds exactly the given entry.
func bailianPermissionUnitAssertModels(t *testing.T, state *tfsdk.State, model string, inference, fineTune, deploy bool) {
	t.Helper()
	var list types.List
	if diags := state.GetAttribute(context.Background(), path.Root("models"), &list); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "models", diags)
	}
	if list.IsNull() || list.IsUnknown() {
		t.Fatalf("the models list must be fully known, got null=%v unknown=%v", list.IsNull(), list.IsUnknown())
	}
	elements := list.Elements()
	if len(elements) != 1 {
		t.Fatalf("expected exactly one models entry, got %d", len(elements))
	}
	gotModel, gotInference, gotFineTune, gotDeploy := bailianPermissionMergeEntry(t, elements, 0)
	if gotModel != model || gotInference != inference || gotFineTune != fineTune || gotDeploy != deploy {
		t.Fatalf("expected the models entry (%q, %v, %v, %v), got (%q, %v, %v, %v)",
			model, inference, fineTune, deploy, gotModel, gotInference, gotFineTune, gotDeploy)
	}
}

// TestUnitBailianModelPermission* regress the ListModelPermissions pagination
// guard: a stuck or cycled nextToken is an error (never a silent stop or a
// NotFound), and a server that keeps minting fresh cursors cannot spin the
// loop forever — the page cap terminates it. Natural exhaustion still
// terminates with every entry. The tests inject request-level roaGet funcs
// directly into the testable core, keeping the page-cap assertion fast and
// deterministic. No cloud account is touched and every payload, id, token
// and error is fictional test data.

// bailianPermissionPages fakes RoaGet at request level for the
// model_permission pagination regressions: every call answers one permission
// entry and the token plan decides whether pagination terminates, cycles or
// runs forever. It records the nextToken each request actually carried so
// the regressions can assert the loop followed the server's cursors.
func bailianPermissionPages(t *testing.T, workspaceId string, tokenPlan func(call int) string) (bailianRoaGetFunc, func() []string) {
	t.Helper()
	var mu = make(chan struct{}, 1)
	mu <- struct{}{}
	var observed []string
	roaGet := func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
		if pathName != "/modelstudio/models/permissions" {
			t.Fatalf("unexpected RoaGet path %q", pathName)
			return nil, fmt.Errorf("unexpected RoaGet path %q", pathName)
		}
		if got := tea.StringValue(query["workspaceId"]); got != workspaceId {
			t.Fatalf("permission list queried workspaceId %q, want %q", got, workspaceId)
		}
		<-mu
		observed = append(observed, tea.StringValue(query["nextToken"]))
		call := len(observed)
		token := tokenPlan(call)
		mu <- struct{}{}
		return map[string]interface{}{
			"requestId": fmt.Sprintf("req-fix-mp-%d", call),
			"list":      []interface{}{map[string]interface{}{"model": fmt.Sprintf("qwen-fix-%d", call), "inference": true}},
			"nextToken": token,
		}, nil
	}
	snapshot := func() []string {
		<-mu
		out := append([]string(nil), observed...)
		mu <- struct{}{}
		return out
	}
	return roaGet, snapshot
}

// TestUnitBailianModelPermissionStuckCursorErrors is the stuck-cursor
// regression: the server always echoes the same nextToken. The guard must
// error on the second request (the repeated cursor), never spin the loop
// until the retry timeout, and the error must not classify as NotFound.
func TestUnitBailianModelPermissionStuckCursorErrors(t *testing.T) {
	const workspaceId = "ws-fix-mp-4"
	roaGet, observed := bailianPermissionPages(t, workspaceId, func(int) string { return "tok-fix-mp-stuck" })
	_, err := (&Service{}).listModelPermissionsWithRoaGet(workspaceId, roaGet)
	if err == nil {
		t.Fatal("a stuck ListModelPermissions cursor must error")
	}
	if !strings.Contains(err.Error(), "already followed") {
		t.Fatalf("the error must name the repeated cursor, got: %v", err)
	}
	if errs.NotFoundError(err) {
		t.Fatalf("a pagination anomaly must not classify as NotFound, got: %v", err)
	}
	if calls := len(observed()); calls != 2 {
		t.Fatalf("the stuck cursor must be detected on the second request, observed %d calls", calls)
	}
	// The loop really followed the server's cursor: the second request
	// carried the token the first response returned.
	if tokens := observed(); tokens[0] != "" || tokens[1] != "tok-fix-mp-stuck" {
		t.Fatalf("the requests must follow the server cursors, got %v", tokens)
	}
}

// TestUnitBailianModelPermissionCycledCursorErrors extends the guard to a
// cycle: tok-a → tok-b → tok-a. The seen-set guard must catch the closure.
func TestUnitBailianModelPermissionCycledCursorErrors(t *testing.T) {
	const workspaceId = "ws-fix-mp-4b"
	plan := []string{"tok-fix-mp-a", "tok-fix-mp-b", "tok-fix-mp-a"}
	roaGet, observed := bailianPermissionPages(t, workspaceId, func(call int) string {
		if call-1 < len(plan) {
			return plan[call-1]
		}
		return "tok-fix-mp-unexpected"
	})
	_, err := (&Service{}).listModelPermissionsWithRoaGet(workspaceId, roaGet)
	if err == nil || !strings.Contains(err.Error(), "already followed") {
		t.Fatalf("a cycled cursor must error naming the repeated cursor, got: %v", err)
	}
	if calls := len(observed()); calls != 3 {
		t.Fatalf("the cycle must be detected on its third request, observed %d calls", calls)
	}
}

// TestUnitBailianModelPermissionPageCapErrors is the page-cap regression:
// the server always mints a FRESH cursor, so no repeated-token guard can
// ever fire — the pre-fix loop spun until the retry timeout. The page cap
// must terminate it deterministically with an error.
func TestUnitBailianModelPermissionPageCapErrors(t *testing.T) {
	const workspaceId = "ws-fix-mp-4c"
	roaGet, observed := bailianPermissionPages(t, workspaceId, func(call int) string {
		return fmt.Sprintf("tok-fix-mp-fresh-%d", call)
	})
	_, err := (&Service{}).listModelPermissionsWithRoaGet(workspaceId, roaGet)
	if err == nil {
		t.Fatal("an endless fresh-cursor pagination must error at the page cap")
	}
	if !strings.Contains(err.Error(), "exceeded 100 pages") {
		t.Fatalf("the error must name the page cap, got: %v", err)
	}
	if errs.NotFoundError(err) {
		t.Fatalf("the page-cap error must not classify as NotFound, got: %v", err)
	}
	if calls := len(observed()); calls != bailianModelPermissionMaxPages+1 {
		t.Fatalf("the cap must fire after %d pages, observed %d calls", bailianModelPermissionMaxPages+1, calls)
	}
}

// TestUnitBailianModelPermissionExhaustedTokenTerminates is the control: the
// cursor exhausts naturally after two pages. The list returns every entry
// with no error and exactly three requests.
func TestUnitBailianModelPermissionExhaustedTokenTerminates(t *testing.T) {
	const workspaceId = "ws-fix-mp-4d"
	plan := []string{"tok-fix-mp-1", "tok-fix-mp-2", ""}
	roaGet, observed := bailianPermissionPages(t, workspaceId, func(call int) string {
		if call-1 < len(plan) {
			return plan[call-1]
		}
		return "tok-fix-mp-unexpected"
	})
	items, err := (&Service{}).listModelPermissionsWithRoaGet(workspaceId, roaGet)
	if err != nil {
		t.Fatalf("a naturally exhausting pagination must succeed, got: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("the exhausted pagination must return every entry, got %d", len(items))
	}
	if calls := len(observed()); calls != 3 {
		t.Fatalf("the exhausted pagination must end after three requests, observed %d calls", calls)
	}
}
