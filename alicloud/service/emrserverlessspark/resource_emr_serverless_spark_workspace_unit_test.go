package emrserverlessspark

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// emrSparkWorkspaceRecorder records the method and path of every request so
// the tests can pin exactly which API calls a failing create and its recovery
// make.
type emrSparkWorkspaceRecorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *emrSparkWorkspaceRecorder) record(call string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, call)
}

func (r *emrSparkWorkspaceRecorder) list() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.calls...)
}

func (r *emrSparkWorkspaceRecorder) count(call string) int {
	total := 0
	for _, recorded := range r.list() {
		if recorded == call {
			total++
		}
	}
	return total
}

// emrSparkWorkspaceTestClient builds a real connectivity client against a
// local HTTP server, so the requests under test are the ones that would be
// signed and sent to the emr-serverless-spark endpoint.
func emrSparkWorkspaceTestClient(t *testing.T, handler http.HandlerFunc) (*client.AliyunClient, *emrSparkWorkspaceRecorder) {
	t.Helper()
	recorder := &emrSparkWorkspaceRecorder{}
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
	// The ROA transport resolves the endpoint under the snake-cased product
	// code of emr-serverless-spark.
	endpoints.Store("emr_serverless_spark", endpoint)
	return client, recorder
}

// newWorkspaceUnitResource builds the resource through the public factory and
// injects the client through the Framework Configure hook, the same path the
// provider uses.
func newWorkspaceUnitResource(t *testing.T, apiClient *client.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewWorkspaceResource()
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

func workspaceUnitSchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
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

// workspaceUnitCreatePlanValue builds the plan a real apply hands to Create:
// the required attributes are known while the computed ones are unknown.
func workspaceUnitCreatePlanValue(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Value) {
	return workspaceUnitCreatePlanValueWithTags(t, r, tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, nil))
}

// workspaceUnitCreatePlanValueWithTags is workspaceUnitCreatePlanValue with the
// tags plan value overridden, so a test can pin the Optional+Computed shape an
// omitted tags configuration actually plans: unknown, not null.
func workspaceUnitCreatePlanValueWithTags(t *testing.T, r fwresource.Resource, tagsValue tftypes.Value) (fwschema.Schema, tftypes.Value) {
	t.Helper()
	resourceSchema, objType := workspaceUnitSchemaAndType(t, r)
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, tftypes.UnknownValue)
	}
	values["workspace_name"] = tftypes.NewValue(tftypes.String, "tf-unit-workspace")
	values["cu"] = tftypes.NewValue(tftypes.Number, 10)
	values["ram_role_name"] = tftypes.NewValue(tftypes.String, "tf-unit-role")
	values["oss_bucket"] = tftypes.NewValue(tftypes.String, "oss://tf-unit-bucket/")
	// The optional attributes are null the way a real config that omits
	// them plans the non-computed ones; tags is Optional+Computed, so its
	// real omitted shape is unknown and is passed in by the caller.
	values["payment_type"] = tftypes.NewValue(tftypes.String, nil)
	values["dlf_catalog_id"] = tftypes.NewValue(tftypes.String, nil)
	values["dlf_type"] = tftypes.NewValue(tftypes.String, nil)
	values["resource_group_id"] = tftypes.NewValue(tftypes.String, nil)
	values["auto_start_session_cluster"] = tftypes.NewValue(tftypes.Bool, nil)
	values["client_token"] = tftypes.NewValue(tftypes.String, nil)
	values["tags"] = tagsValue
	// The timeouts block is absent from the configuration, so the plan carries
	// a null block and the accessors fall back to their defaults.
	values["timeouts"] = tftypes.NewValue(objType.AttributeTypes["timeouts"], nil)
	return resourceSchema, tftypes.NewValue(objType, values)
}

// workspaceUnitCreatePlanValueOmittingComputed builds the plan a real apply
// hands to Create when the configuration omits every Optional+Computed
// attribute: oss_bucket, dlf_catalog_id, dlf_type, payment_type,
// resource_group_id and tags all plan unknown, the way terraform core plans a
// computed attribute the config leaves unset. The partial-identity tests need
// exactly this shape, because the plan the helper above builds pins
// oss_bucket known and dlf_catalog_id null, which never exercises the
// unknown-to-null cleanup those attributes need.
func workspaceUnitCreatePlanValueOmittingComputed(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Value) {
	t.Helper()
	resourceSchema, objType := workspaceUnitSchemaAndType(t, r)
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, tftypes.UnknownValue)
	}
	values["workspace_name"] = tftypes.NewValue(tftypes.String, "tf-unit-workspace")
	values["cu"] = tftypes.NewValue(tftypes.Number, 10)
	values["ram_role_name"] = tftypes.NewValue(tftypes.String, "tf-unit-role")
	// Only the non-computed optional attributes plan null when the config
	// omits them; every Optional+Computed attribute stays unknown, exactly as
	// an omitted computed value plans.
	values["auto_start_session_cluster"] = tftypes.NewValue(tftypes.Bool, nil)
	values["client_token"] = tftypes.NewValue(tftypes.String, nil)
	// Same omitted-timeouts shape as the helper above: a null block, never an
	// unknown one.
	values["timeouts"] = tftypes.NewValue(objType.AttributeTypes["timeouts"], nil)
	return resourceSchema, tftypes.NewValue(objType, values)
}

// workspaceUnitUpdatePlanFromState copies the state a successful create
// persisted into the plan a later apply hands to Update, so the copied
// attributes stay known while the overrides pin the diff Terraform core
// would plan (an unknown Optional+Computed tags among them).
func workspaceUnitUpdatePlanFromState(t *testing.T, stateRaw tftypes.Value, overrides map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	stateValues := map[string]tftypes.Value{}
	if err := stateRaw.As(&stateValues); err != nil {
		t.Fatalf("reading the persisted state values: %v", err)
	}
	planValues := make(map[string]tftypes.Value, len(stateValues))
	for name, value := range stateValues {
		planValues[name] = value
	}
	for name, value := range overrides {
		planValues[name] = value
	}
	return tftypes.NewValue(stateRaw.Type(), planValues)
}

// shrinkWorkspaceCreateWait shortens the create wait so the wait-failure
// paths fail in milliseconds instead of ten minutes, the same way the polardb
// wait tests override their package-level wait knobs.
func shrinkWorkspaceCreateWait(t *testing.T) {
	t.Helper()
	originalTimeout, originalDelay := workspaceCreateTimeout, workspaceCreateDelay
	workspaceCreateTimeout, workspaceCreateDelay = 200*time.Millisecond, 5*time.Millisecond
	t.Cleanup(func() {
		workspaceCreateTimeout, workspaceCreateDelay = originalTimeout, originalDelay
	})
}

func workspaceUnitRunCreate(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, planValue tftypes.Value) *fwresource.CreateResponse {
	t.Helper()
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), req, resp)
	return resp
}

func workspaceUnitStateString(t *testing.T, state tfsdk.State, name string) types.String {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value
}

func workspaceUnitStateInt64(t *testing.T, state tfsdk.State, name string) types.Int64 {
	t.Helper()
	var value types.Int64
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value
}

func workspaceUnitStateMap(t *testing.T, state tfsdk.State, name string) types.Map {
	t.Helper()
	var value types.Map
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value
}

// workspaceUnitAssertStateCarriesNoUnknowns walks the whole persisted state
// and fails on any unknown value: the partial state a failed create persists
// is written to the state file, and a persisted state must be fully known.
func workspaceUnitAssertStateCarriesNoUnknowns(t *testing.T, state tfsdk.State) {
	t.Helper()
	values := map[string]tftypes.Value{}
	if err := state.Raw.As(&values); err != nil {
		t.Fatalf("reading the persisted state values: %v", err)
	}
	for name, value := range values {
		workspaceUnitAssertValueKnown(t, name, value)
	}
}

// workspaceUnitAssertValueKnown recurses into the map attributes so an
// unknown nested inside a collection is caught too; converting a non-map
// value into a map simply fails and leaves nothing to walk.
func workspaceUnitAssertValueKnown(t *testing.T, name string, value tftypes.Value) {
	t.Helper()
	if !value.IsKnown() {
		t.Fatalf("the persisted state must carry no unknowns, attribute %q is unknown", name)
		return
	}
	if value.IsNull() {
		return
	}
	elements := map[string]tftypes.Value{}
	if err := value.As(&elements); err != nil {
		return
	}
	for key, element := range elements {
		workspaceUnitAssertValueKnown(t, name+"."+key, element)
	}
}

// workspaceUnitGetResponse is the GetWorkspace payload. resourceSpec follows
// the documented contract: a JSON string carrying cu.
func workspaceUnitGetResponse(id, status string, withResourceSpec bool) map[string]interface{} {
	workspace := map[string]interface{}{
		"workspaceId":     id,
		"workspaceName":   "tf-unit-workspace",
		"workspaceStatus": status,
		"paymentType":     "PayAsYouGo",
		"ramRoleName":     "tf-unit-role",
		"storage":         "oss://tf-unit-bucket/",
		"regionId":        "cn-hangzhou",
		"createTime":      1700000000000,
	}
	if withResourceSpec {
		workspace["resourceSpec"] = `{"cu":10}`
	}
	return map[string]interface{}{"workspace": workspace}
}

// workspaceUnitGetResponseWithTags is workspaceUnitGetResponse for a RUNNING
// workspace with the given cu and the server-side tags, the shape GetWorkspace
// answers after the workspace was created and tagged.
func workspaceUnitGetResponseWithTags(t *testing.T, id string, cu int, tags []interface{}) map[string]interface{} {
	t.Helper()
	response := workspaceUnitGetResponse(id, "RUNNING", true)
	resourceSpec, err := json.Marshal(map[string]int{"cu": cu})
	if err != nil {
		t.Fatalf("building the resourceSpec payload: %v", err)
	}
	workspace := response["workspace"].(map[string]interface{})
	workspace["resourceSpec"] = string(resourceSpec)
	workspace["tags"] = tags
	return response
}

// workspaceUnitAssertPartialIdentity checks the partial state a failed create
// must persist: the server-side identity and every plan attribute survive,
// while the computed values the failing path never resolved stay null because
// a persisted state cannot carry unknowns.
func workspaceUnitAssertPartialIdentity(t *testing.T, state tfsdk.State, id string) {
	t.Helper()
	if got := workspaceUnitStateString(t, state, "id"); got.ValueString() != id {
		t.Fatalf("the failed create must keep the server-side identity, got id %q", got.ValueString())
	}
	if got := workspaceUnitStateString(t, state, "workspace_id"); got.ValueString() != id {
		t.Fatalf("the failed create must keep the server-side identity, got workspace_id %q", got.ValueString())
	}
	if got := workspaceUnitStateString(t, state, "workspace_name"); got.ValueString() != "tf-unit-workspace" {
		t.Fatalf("workspace_name must ride along from the plan, got %q", got.ValueString())
	}
	if got := workspaceUnitStateInt64(t, state, "cu"); got.ValueInt64() != 10 {
		t.Fatalf("cu must ride along from the plan, got %d", got.ValueInt64())
	}
	if got := workspaceUnitStateString(t, state, "ram_role_name"); got.ValueString() != "tf-unit-role" {
		t.Fatalf("ram_role_name must ride along from the plan, got %q", got.ValueString())
	}
	if got := workspaceUnitStateString(t, state, "oss_bucket"); got.ValueString() != "oss://tf-unit-bucket/" {
		t.Fatalf("oss_bucket must ride along from the plan, got %q", got.ValueString())
	}
	for _, name := range []string{"payment_type", "dlf_catalog_id", "dlf_type", "resource_group_id", "status", "create_time", "region_id"} {
		if value := workspaceUnitStateString(t, state, name); !value.IsNull() {
			t.Fatalf("state attribute %q must stay null after a failed create, got %q", name, value.ValueString())
		}
	}
	if value := workspaceUnitStateMap(t, state, "tags"); !value.IsNull() {
		t.Fatalf("state attribute tags must stay null after a failed create, got %v", value)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWaitFailureKeepsIdentity
// pins the orphan-resource contract of a failed create: CreateWorkspace
// already returned a workspaceId, so a wait failure must still write that
// identity into state (Terraform core then taints the resource) instead of
// leaving a billable workspace no state owns.
func TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWaitFailureKeepsIdentity(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-1"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-1":
			// The workspace never leaves STARTING, so the wait fails on its
			// (shrunken) timeout.
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-1", "STARTING", true))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	resp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose wait never reaches RUNNING must fail")
	}
	workspaceUnitAssertPartialIdentity(t, resp.State, "w-unit-1")
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the create must issue exactly one CreateWorkspace call, got %d", got)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceCreateReadFailureKeepsIdentity
// covers the other post-id failure path: the wait reaches RUNNING but the
// response cannot be parsed (missing resourceSpec), so the create fails after
// the workspace exists and must still persist the identity.
func TestUnitAliCloudEmrServerlessSparkWorkspaceCreateReadFailureKeepsIdentity(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-2"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-2":
			// RUNNING ends the wait, but the missing resourceSpec makes the
			// follow-up state parse fail.
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-2", "RUNNING", false))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	resp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose response cannot be parsed must fail")
	}
	workspaceUnitAssertPartialIdentity(t, resp.State, "w-unit-2")
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the create must issue exactly one CreateWorkspace call, got %d", got)
	}
}

// workspaceUnitAssertPartialOmittedState checks the partial state of a failed
// create whose plan omitted every Optional+Computed attribute: the identity
// and the known plan attributes survive, while every attribute the plan
// carried unknown - oss_bucket and dlf_catalog_id among them - is persisted
// null, because a state written to the state file must be fully known.
func workspaceUnitAssertPartialOmittedState(t *testing.T, state tfsdk.State, id string) {
	t.Helper()
	if got := workspaceUnitStateString(t, state, "id"); got.ValueString() != id {
		t.Fatalf("the failed create must keep the server-side identity, got id %q", got.ValueString())
	}
	if got := workspaceUnitStateString(t, state, "workspace_id"); got.ValueString() != id {
		t.Fatalf("the failed create must keep the server-side identity, got workspace_id %q", got.ValueString())
	}
	if got := workspaceUnitStateString(t, state, "workspace_name"); got.ValueString() != "tf-unit-workspace" {
		t.Fatalf("workspace_name must ride along from the plan, got %q", got.ValueString())
	}
	if got := workspaceUnitStateInt64(t, state, "cu"); got.ValueInt64() != 10 {
		t.Fatalf("cu must ride along from the plan, got %d", got.ValueInt64())
	}
	if got := workspaceUnitStateString(t, state, "ram_role_name"); got.ValueString() != "tf-unit-role" {
		t.Fatalf("ram_role_name must ride along from the plan, got %q", got.ValueString())
	}
	for _, name := range []string{"oss_bucket", "dlf_catalog_id", "dlf_type", "payment_type", "resource_group_id", "status", "create_time", "region_id"} {
		if value := workspaceUnitStateString(t, state, name); !value.IsNull() {
			t.Fatalf("state attribute %q must be persisted null after a failed create planned it unknown, got %q", name, value.ValueString())
		}
	}
	if value := workspaceUnitStateMap(t, state, "tags"); !value.IsNull() {
		t.Fatalf("state attribute tags must be persisted null after a failed create planned it unknown, got %v", value)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWaitFailureOmittedComputedPersistsKnownState
// pins the partial-identity contract on the plan a real omitted configuration
// produces: oss_bucket and dlf_catalog_id are Optional+Computed, so the plan
// carries them unknown, and the create that fails while waiting must persist
// them null. The whole state stays known, the server-side id survives, and
// the only error diagnostic is the wait failure itself - converting the plan
// into the persisted state adds none.
func TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWaitFailureOmittedComputedPersistsKnownState(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-omit-1"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-omit-1":
			// The workspace never leaves STARTING, so the wait fails on its
			// (shrunken) timeout.
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-omit-1", "STARTING", true))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValueOmittingComputed(t, r)
	resp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose wait never reaches RUNNING must fail")
	}
	// Persisting the partial identity must not add its own conversion errors
	// on top of the wait failure the apply already reported.
	if errors := resp.Diagnostics.Errors(); len(errors) != 1 {
		t.Fatalf("the failed create must surface exactly its wait error, got %d error diagnostics: %v", len(errors), resp.Diagnostics)
	}
	workspaceUnitAssertPartialOmittedState(t, resp.State, "w-unit-omit-1")
	workspaceUnitAssertStateCarriesNoUnknowns(t, resp.State)
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the create must issue exactly one CreateWorkspace call, got %d", got)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceCreateReadFailureOmittedComputedPersistsKnownState
// covers the read-failure partial path with the same omitted plan: the wait
// reaches RUNNING but the response cannot be parsed, and the persisted state
// must again be fully known with the identity intact and no extra
// state-conversion errors.
func TestUnitAliCloudEmrServerlessSparkWorkspaceCreateReadFailureOmittedComputedPersistsKnownState(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-omit-2"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-omit-2":
			// RUNNING ends the wait, but the missing resourceSpec makes the
			// follow-up state parse fail.
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-omit-2", "RUNNING", false))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValueOmittingComputed(t, r)
	resp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose response cannot be parsed must fail")
	}
	// Persisting the partial identity must not add its own conversion errors
	// on top of the read failure the apply already reported.
	if errors := resp.Diagnostics.Errors(); len(errors) != 1 {
		t.Fatalf("the failed create must surface exactly its read error, got %d error diagnostics: %v", len(errors), resp.Diagnostics)
	}
	workspaceUnitAssertPartialOmittedState(t, resp.State, "w-unit-omit-2")
	workspaceUnitAssertStateCarriesNoUnknowns(t, resp.State)
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the create must issue exactly one CreateWorkspace call, got %d", got)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceFailedCreateRetryDoesNotRecreate
// shows the retry semantics the persisted identity buys: the apply that
// follows a failed create starts from the partial state and refreshes the
// known id, so the recovery is one GetWorkspace round trip, never a second
// CreateWorkspace call and never a name-based takeover.
func TestUnitAliCloudEmrServerlessSparkWorkspaceFailedCreateRetryDoesNotRecreate(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	var running atomic.Bool
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-3"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-3":
			status := "STARTING"
			if running.Load() {
				status = "RUNNING"
			}
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-3", status, true))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	createResp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("the first create must fail while the workspace stays STARTING")
	}
	workspaceUnitAssertPartialIdentity(t, createResp.State, "w-unit-3")

	// The workspace finishes starting; the next apply refreshes the identity
	// the failed create persisted instead of creating again.
	running.Store(true)
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
	r.Read(context.Background(), readReq, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("refreshing the workspace the failed create owns: %v", readResp.Diagnostics)
	}
	if got := workspaceUnitStateString(t, readResp.State, "status").ValueString(); got != "RUNNING" {
		t.Fatalf("the refreshed status must converge to RUNNING, got %q", got)
	}
	if got := workspaceUnitStateInt64(t, readResp.State, "cu"); got.ValueInt64() != 10 {
		t.Fatalf("the refreshed cu must converge to 10, got %d", got.ValueInt64())
	}
	if got := workspaceUnitStateString(t, readResp.State, "create_time"); got.IsNull() {
		t.Fatal("the refreshed state must carry create_time")
	}
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the recovery must reuse the persisted identity, so exactly one CreateWorkspace call may happen, got %d", got)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWithUnknownTags pins the
// plan shape a configuration that omits tags produces: tags is
// Optional+Computed, so the plan carries an unknown map, and Create must skip
// the tag payload instead of failing to convert that unknown into
// map[string]string (the Value Conversion Error a docs example without tags
// hit in DocsExampleTest).
func TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWithUnknownTags(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	var bodyMu sync.Mutex
	var createBody map[string]interface{}
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			body := map[string]interface{}{}
			_ = json.NewDecoder(r.Body).Decode(&body)
			bodyMu.Lock()
			createBody = body
			bodyMu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-4"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-4":
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-4", "RUNNING", true))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValueWithTags(t, r, tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, tftypes.UnknownValue))
	resp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a create whose plan carries unknown tags must succeed, got %v", resp.Diagnostics)
	}
	if got := workspaceUnitStateString(t, resp.State, "status").ValueString(); got != "RUNNING" {
		t.Fatalf("the created workspace must reach RUNNING, got %q", got)
	}
	if got := workspaceUnitStateString(t, resp.State, "id").ValueString(); got != "w-unit-4" {
		t.Fatalf("the created workspace must keep its id, got %q", got)
	}
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the create must issue exactly one CreateWorkspace call, got %d", got)
	}
	bodyMu.Lock()
	defer bodyMu.Unlock()
	if createBody == nil {
		t.Fatal("the CreateWorkspace request body must be captured")
	}
	if _, ok := createBody["tag"]; ok {
		t.Fatal("the create body must not carry a tag payload when the planned tags are unknown")
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceUpdateWithUnknownTags pins the
// update-side shape of the omitted-tags plan: tags is Optional+Computed, so
// the later apply that keeps omitting tags plans an unknown map while the
// persisted state carries the server-side tags. Update must skip the whole
// tag sync instead of diffing that unknown against the state (which would
// read as "remove every tag"), and the refresh must keep the server-side
// tags; only the real change (cu) reaches UpdateWorkspace.
func TestUnitAliCloudEmrServerlessSparkWorkspaceUpdateWithUnknownTags(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	serverTags := []interface{}{map[string]interface{}{"tagKey": "team", "tagValue": "platform"}}
	var updated atomic.Bool
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-5"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-5":
			// The server echoes its own tags throughout; the cu reflects the
			// value it has accepted, 20 once the update landed.
			cu := 10
			if updated.Load() {
				cu = 20
			}
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponseWithTags(t, "w-unit-5", cu, serverTags))
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces/update":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	createResp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("the setup create must succeed, got %v", createResp.Diagnostics)
	}

	// The follow-up apply changes cu and keeps omitting tags, so its plan
	// copies the persisted state with cu overridden and tags unknown.
	updated.Store(true)
	updatePlan := workspaceUnitUpdatePlanFromState(t, createResp.State.Raw, map[string]tftypes.Value{
		"cu":   tftypes.NewValue(tftypes.Number, 20),
		"tags": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, tftypes.UnknownValue),
	})
	updateReq := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: updatePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw},
	}
	updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: updatePlan}}
	r.Update(context.Background(), updateReq, updateResp)

	if updateResp.Diagnostics.HasError() {
		t.Fatalf("an update whose plan carries unknown tags must succeed, got %v", updateResp.Diagnostics)
	}
	if got := workspaceUnitStateInt64(t, updateResp.State, "cu").ValueInt64(); got != 20 {
		t.Fatalf("the updated workspace must report the accepted cu, got %d", got)
	}
	tags := workspaceUnitStateMap(t, updateResp.State, "tags")
	if tags.IsNull() {
		t.Fatal("the updated state must keep the server-side tags")
	}
	tagsMap := map[string]string{}
	if diags := tags.ElementsAs(context.Background(), &tagsMap, false); diags.HasError() {
		t.Fatalf("reading the updated tags: %v", diags)
	}
	if len(tagsMap) != 1 || tagsMap["team"] != "platform" {
		t.Fatalf("the updated state must keep the server-side tags, got %v", tagsMap)
	}
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the update must not recreate the workspace, got %d CreateWorkspace calls", got)
	}
	if got := recorder.count("POST /api/v1/workspaces/update"); got != 1 {
		t.Fatalf("the update must issue exactly one UpdateWorkspace call, got %d", got)
	}
	for _, call := range []string{"POST /api/v1/tags", "DELETE /api/v1/tags"} {
		if got := recorder.count(call); got != 0 {
			t.Fatalf("an unknown tags plan must skip the tag sync entirely, got %d %q calls", got, call)
		}
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWithEmptyTagsKeepsEmptyMap
// pins the tags = {} side of the Optional+Computed tags attribute: a
// configuration that explicitly sets an empty tag map plans a known empty map,
// and the state the create persists must be that same known empty map. A null
// state instead fails the apply with "Provider produced inconsistent result
// after apply" (HCL lifecycle run 58063, MR 31376074 head 0032fa96), which is
// what the read-back produced before the reconciliation: GetWorkspace answers
// a workspace with no user tags by returning only system tags, and those
// filter away to a null map. The create body must stay free of a tag payload
// just like the omitted-tags create.
func TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWithEmptyTagsKeepsEmptyMap(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	// The server attaches its own resource-group tag, the shape GetWorkspace
	// answers for a workspace the user never tagged.
	serverTags := []interface{}{map[string]interface{}{"tagKey": "acs:rm:rgId", "tagValue": "rg-unit"}}
	var bodyMu sync.Mutex
	var createBody map[string]interface{}
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			body := map[string]interface{}{}
			_ = json.NewDecoder(r.Body).Decode(&body)
			bodyMu.Lock()
			createBody = body
			bodyMu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-empty-1"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-empty-1":
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponseWithTags(t, "w-unit-empty-1", 10, serverTags))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	// tags = {} in the configuration plans a known empty map: neither null
	// (the import shape) nor unknown (the omitted shape).
	emptyTags := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{})
	resourceSchema, planValue := workspaceUnitCreatePlanValueWithTags(t, r, emptyTags)
	resp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a create whose plan carries an explicit empty tags map must succeed, got %v", resp.Diagnostics)
	}
	tags := workspaceUnitStateMap(t, resp.State, "tags")
	if tags.IsNull() {
		t.Fatal(`an explicitly planned tags = {} must persist as a known empty map, not null: a null state fails the apply with "Provider produced inconsistent result after apply"`)
	}
	tagsMap := map[string]string{}
	if diags := tags.ElementsAs(context.Background(), &tagsMap, false); diags.HasError() {
		t.Fatalf("reading the persisted tags: %v", diags)
	}
	if len(tagsMap) != 0 {
		t.Fatalf("the persisted tags must stay empty, got %v", tagsMap)
	}
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the create must issue exactly one CreateWorkspace call, got %d", got)
	}
	if got := recorder.count("POST /api/v1/tags"); got != 0 {
		t.Fatalf("an empty tags plan must not tag the workspace, got %d TagResources calls", got)
	}
	bodyMu.Lock()
	defer bodyMu.Unlock()
	if createBody == nil {
		t.Fatal("the CreateWorkspace request body must be captured")
	}
	if _, ok := createBody["tag"]; ok {
		t.Fatal("the create body must not carry a tag payload when the planned tags are empty")
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceUpdateEmptyTagsUntagsLastTag pins
// the update side of the same contract: the configuration drops the only user
// tag, so the plan carries a known empty tags map while the persisted state
// still holds that tag. Update must untag exactly that key - and nothing
// else, because no other attribute changed, so UpdateWorkspace itself is
// skipped - and the read-back must persist the known empty map again instead
// of collapsing it back to null.
func TestUnitAliCloudEmrServerlessSparkWorkspaceUpdateEmptyTagsUntagsLastTag(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	var untagged atomic.Bool
	var untagMu sync.Mutex
	untagTagKeys := []string(nil)
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-empty-2"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-empty-2":
			// The server keeps the user tag until the untag lands, then answers
			// with only the system tags the platform attaches.
			tags := []interface{}{map[string]interface{}{"tagKey": "team", "tagValue": "platform"}}
			if untagged.Load() {
				tags = []interface{}{map[string]interface{}{"tagKey": "acs:rm:rgId", "tagValue": "rg-unit"}}
			}
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponseWithTags(t, "w-unit-empty-2", 10, tags))
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces/update":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		case r.Method == "DELETE" && r.URL.Path == "/api/v1/tags":
			untagged.Store(true)
			keys := []string{}
			if raw := r.URL.Query().Get("tagKey"); raw != "" {
				_ = json.Unmarshal([]byte(raw), &keys)
			}
			untagMu.Lock()
			untagTagKeys = keys
			untagMu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	planTags := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
		"team": tftypes.NewValue(tftypes.String, "platform"),
	})
	resourceSchema, planValue := workspaceUnitCreatePlanValueWithTags(t, r, planTags)
	createResp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("the setup create must succeed, got %v", createResp.Diagnostics)
	}

	// The follow-up apply keeps every attribute but rewrites tags to {}, so
	// the update path must clear the last tag and persist an empty map.
	emptyTags := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{})
	updatePlan := workspaceUnitUpdatePlanFromState(t, createResp.State.Raw, map[string]tftypes.Value{
		"tags": emptyTags,
	})
	updateReq := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: updatePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw},
	}
	updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: updatePlan}}
	r.Update(context.Background(), updateReq, updateResp)

	if updateResp.Diagnostics.HasError() {
		t.Fatalf("an update whose plan clears the last tag must succeed, got %v", updateResp.Diagnostics)
	}
	tags := workspaceUnitStateMap(t, updateResp.State, "tags")
	if tags.IsNull() {
		t.Fatal(`a tags = {} update must persist a known empty map, not null: a null state fails the apply with "Provider produced inconsistent result after apply"`)
	}
	tagsMap := map[string]string{}
	if diags := tags.ElementsAs(context.Background(), &tagsMap, false); diags.HasError() {
		t.Fatalf("reading the updated tags: %v", diags)
	}
	if len(tagsMap) != 0 {
		t.Fatalf("the updated state must carry no tags, got %v", tagsMap)
	}
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the update must not recreate the workspace, got %d CreateWorkspace calls", got)
	}
	if got := recorder.count("POST /api/v1/workspaces/update"); got != 0 {
		t.Fatalf("a tag-only update must not call UpdateWorkspace, got %d", got)
	}
	if got := recorder.count("POST /api/v1/tags"); got != 0 {
		t.Fatalf("clearing the last tag must not tag anything, got %d TagResources calls", got)
	}
	if got := recorder.count("DELETE /api/v1/tags"); got != 1 {
		t.Fatalf("clearing the last tag must untag exactly once, got %d", got)
	}
	untagMu.Lock()
	defer untagMu.Unlock()
	if len(untagTagKeys) != 1 || untagTagKeys[0] != "team" {
		t.Fatalf("the untag must remove exactly the team key, got %v", untagTagKeys)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceUpdateTagOnlyWithOmittedGroup
// pins the resource_group_id side of the same Optional+Computed contract the
// tags guard already covers: the group carries no plan modifier, so an apply
// that changes tags while the configuration omits the group plans the group
// as unknown while the state holds the group the server assigned. Diffing
// that unknown against the state read as a group change, so the tag-only
// apply fired UpdateWorkspace with a payload missing resourceGroupId before
// the tags sync (QA comment 264984987 on MR 31376074). The group only counts
// as a change when the planned value is known and differs, so this tag-only
// apply must send exactly one untag and zero workspace update requests.
func TestUnitAliCloudEmrServerlessSparkWorkspaceUpdateTagOnlyWithOmittedGroup(t *testing.T) {
	shrinkWorkspaceCreateWait(t)
	var untagged atomic.Bool
	var untagMu sync.Mutex
	untagTagKeys := []string(nil)
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-6"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-6":
			// The server keeps the resource group the workspace belongs to;
			// the user tag stays until the untag lands, then only the system
			// tag the platform attaches remains.
			tags := []interface{}{map[string]interface{}{"tagKey": "team", "tagValue": "platform"}}
			if untagged.Load() {
				tags = []interface{}{map[string]interface{}{"tagKey": "acs:rm:rgId", "tagValue": "rg-unit"}}
			}
			response := workspaceUnitGetResponseWithTags(t, "w-unit-6", 10, tags)
			workspace := response["workspace"].(map[string]interface{})
			workspace["resourceGroupId"] = "rg-unit-6"
			_ = json.NewEncoder(w).Encode(response)
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces/update":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		case r.Method == "DELETE" && r.URL.Path == "/api/v1/tags":
			untagged.Store(true)
			keys := []string{}
			if raw := r.URL.Query().Get("tagKey"); raw != "" {
				_ = json.Unmarshal([]byte(raw), &keys)
			}
			untagMu.Lock()
			untagTagKeys = keys
			untagMu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	planTags := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
		"team": tftypes.NewValue(tftypes.String, "platform"),
	})
	resourceSchema, planValue := workspaceUnitCreatePlanValueWithTags(t, r, planTags)
	createResp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("the setup create must succeed, got %v", createResp.Diagnostics)
	}

	// The follow-up apply keeps every attribute but rewrites tags to {} and
	// omits resource_group_id, so the plan carries the group as unknown - the
	// shape a real omitted configuration plans - while the state still holds
	// the server-assigned group.
	emptyTags := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{})
	updatePlan := workspaceUnitUpdatePlanFromState(t, createResp.State.Raw, map[string]tftypes.Value{
		"tags":              emptyTags,
		"resource_group_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})
	updateReq := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: updatePlan},
		State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw},
	}
	updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: updatePlan}}
	r.Update(context.Background(), updateReq, updateResp)

	if updateResp.Diagnostics.HasError() {
		t.Fatalf("a tag-only update whose plan omits the group must succeed, got %v", updateResp.Diagnostics)
	}
	if got := recorder.count("POST /api/v1/workspaces"); got != 1 {
		t.Fatalf("the update must not recreate the workspace, got %d CreateWorkspace calls", got)
	}
	if got := recorder.count("POST /api/v1/workspaces/update"); got != 0 {
		t.Fatalf("a tag-only update that omits the group must not call UpdateWorkspace, got %d", got)
	}
	if got := recorder.count("POST /api/v1/tags"); got != 0 {
		t.Fatalf("clearing the last tag must not tag anything, got %d TagResources calls", got)
	}
	if got := recorder.count("DELETE /api/v1/tags"); got != 1 {
		t.Fatalf("clearing the last tag must untag exactly once, got %d", got)
	}
	if got := workspaceUnitStateString(t, updateResp.State, "resource_group_id").ValueString(); got != "rg-unit-6" {
		t.Fatalf("the omitted group must keep the server-side value, got %q", got)
	}
	tags := workspaceUnitStateMap(t, updateResp.State, "tags")
	if tags.IsNull() {
		t.Fatal(`a tags = {} update must persist a known empty map, not null: a null state fails the apply with "Provider produced inconsistent result after apply"`)
	}
	tagsMap := map[string]string{}
	if diags := tags.ElementsAs(context.Background(), &tagsMap, false); diags.HasError() {
		t.Fatalf("reading the updated tags: %v", diags)
	}
	if len(tagsMap) != 0 {
		t.Fatalf("the updated state must carry no tags, got %v", tagsMap)
	}
	untagMu.Lock()
	defer untagMu.Unlock()
	if len(untagTagKeys) != 1 || untagTagKeys[0] != "team" {
		t.Fatalf("the untag must remove exactly the team key, got %v", untagTagKeys)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWithoutIdSetsNoState pins
// the ownership rule: a CreateWorkspace response without a workspaceId proves
// no ownership, so the error leaves no identity behind and no name-based
// read or list may happen.
func TestUnitAliCloudEmrServerlessSparkWorkspaceCreateWithoutIdSetsNoState(t *testing.T) {
	apiClient, recorder := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.Path == "/api/v1/workspaces" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			return
		}
		t.Errorf("a create without an id must not read or list workspaces: %s %s", r.Method, r.URL.Path)
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	resp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create response without a workspaceId must fail")
	}
	if value := workspaceUnitStateString(t, resp.State, "id"); !value.IsUnknown() {
		t.Fatalf("no id may be persisted when the response carries none, got %q", value.ValueString())
	}
	if calls := recorder.list(); len(calls) != 1 || calls[0] != "POST /api/v1/workspaces" {
		t.Fatalf("only the create call may happen, got %v", calls)
	}
}

// workspaceUnitAbsentReadTestCase runs the create-success flow, then makes
// GetWorkspace answer with the given absence response and refreshes, so the
// tests pin what a Read of an externally deleted workspace does.
func workspaceUnitAbsentReadTestCase(t *testing.T, name string, absentRespond func(w http.ResponseWriter)) {
	t.Helper()
	var absent atomic.Bool
	apiClient, _ := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-absent"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-absent":
			if absent.Load() {
				absentRespond(w)
				return
			}
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-absent", "RUNNING", true))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	createResp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("%s: the setup create must succeed, got %v", name, createResp.Diagnostics)
	}

	// The workspace is gone on the server side; the refresh must remove it
	// from state instead of failing with an API error.
	absent.Store(true)
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
	r.Read(context.Background(), readReq, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("%s: refreshing an absent workspace must not surface an error, got %v", name, readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatalf("%s: refreshing an absent workspace must remove it from state, got %v", name, readResp.State.Raw)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceReadHTTP404RemovesState pins the
// HTTP 404 absence path: a workspace deleted outside of Terraform makes
// GetWorkspace answer 404, and the refresh must drop the resource from state
// instead of erroring out.
func TestUnitAliCloudEmrServerlessSparkWorkspaceReadHTTP404RemovesState(t *testing.T) {
	workspaceUnitAbsentReadTestCase(t, "http-404", func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":    "NotFound",
			"Message": "The specified workspace is not found.",
		})
	})
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceReadBusinessAbsenceRemovesState
// pins the business-error absence path: the product reports a missing
// workspace with HTTP 200 and a Code/Message pair whose message says the
// workspace does not exist, and the refresh must still drop the resource
// from state.
func TestUnitAliCloudEmrServerlessSparkWorkspaceReadBusinessAbsenceRemovesState(t *testing.T) {
	workspaceUnitAbsentReadTestCase(t, "business-absence", func(w http.ResponseWriter) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":    "InvalidWorkspaceId",
			"Message": "The specified workspace does not exist.",
		})
	})
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceDeleteAlreadyAbsentSucceeds pins
// the delete idempotency: when the workspace is already gone (the delete call
// answers 404 or a business absence error), Delete must succeed without
// diagnostics instead of failing the destroy.
func TestUnitAliCloudEmrServerlessSparkWorkspaceDeleteAlreadyAbsentSucceeds(t *testing.T) {
	var deleteStatus int
	var deleteBody map[string]interface{}
	apiClient, _ := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-del"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-del":
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-del", "RUNNING", true))
		case r.Method == "DELETE" && r.URL.Path == "/api/v1/workspaces/w-unit-del":
			if deleteStatus != 0 {
				w.WriteHeader(deleteStatus)
			}
			_ = json.NewEncoder(w).Encode(deleteBody)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	createResp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("the setup create must succeed, got %v", createResp.Diagnostics)
	}

	// The workspace is already absent by the time the destroy runs: first as
	// HTTP 404, then as a 200 business "does not exist" error. Both must be
	// treated as a completed delete.
	for _, absence := range []struct {
		status int
		body   map[string]interface{}
	}{
		{http.StatusNotFound, map[string]interface{}{"Code": "NotFound", "Message": "The specified workspace is not found."}},
		{0, map[string]interface{}{"Code": "InvalidWorkspaceId", "Message": "The specified workspace does not exist."}},
	} {
		deleteStatus, deleteBody = absence.status, absence.body
		deleteReq := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
		deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
		r.Delete(context.Background(), deleteReq, deleteResp)
		if deleteResp.Diagnostics.HasError() {
			t.Fatalf("deleting an already-absent workspace (status %d) must succeed, got %v", absence.status, deleteResp.Diagnostics)
		}
	}
}

// workspaceUnitKeptReadTestCase runs the create-success flow, then makes
// GetWorkspace answer with the given error body and refreshes, so the tests
// can pin that a non-absence error keeps the resource in state and surfaces
// the diagnostics.
func workspaceUnitKeptReadTestCase(t *testing.T, name string, errorBody map[string]interface{}) {
	t.Helper()
	var broken atomic.Bool
	apiClient, _ := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-keep"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-keep":
			if broken.Load() {
				_ = json.NewEncoder(w).Encode(errorBody)
				return
			}
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-keep", "RUNNING", true))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	createResp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("%s: the setup create must succeed, got %v", name, createResp.Diagnostics)
	}

	// The workspace itself still exists; the refresh must surface the error
	// and keep the state instead of removing the resource.
	broken.Store(true)
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
	r.Read(context.Background(), readReq, readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatalf("%s: a non-absence error must surface an error, not an absence", name)
	}
	if readResp.State.Raw.IsNull() {
		t.Fatalf("%s: a non-absence error must keep the state, not remove the resource", name)
	}
	if id := workspaceUnitStateString(t, readResp.State, "id"); id.ValueString() != "w-unit-keep" {
		t.Fatalf("%s: the kept state must still name the workspace, got %q", name, id.ValueString())
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceReadNonWorkspaceErrorKeepsState
// pins the code-anchored absence rule: only the verified workspace-absence
// code counts, so a business error under any other code keeps the state and
// surfaces the diagnostics - whether its message names the missing dependency
// alone, names both the workspace and the missing dependency, or even reuses
// the absence wording itself.
func TestUnitAliCloudEmrServerlessSparkWorkspaceReadNonWorkspaceErrorKeepsState(t *testing.T) {
	workspaceUnitKeptReadTestCase(t, "dependency-error", map[string]interface{}{
		"Code":    "InvalidRamRole",
		"Message": "The specified RAM role not exist.",
	})
	workspaceUnitKeptReadTestCase(t, "dependency-error-mentioning-workspace", map[string]interface{}{
		"Code":    "InvalidRamRole",
		"Message": "The RAM role for workspace does not exist.",
	})
	workspaceUnitKeptReadTestCase(t, "absence-wording-with-dependency-code", map[string]interface{}{
		"Code":    "InvalidRamRole",
		"Message": "The specified workspace does not exist.",
	})
}

// workspaceUnitFailedDeleteTestCase runs the create-success flow, then makes
// DELETE answer with the given error body, so the tests can pin that a
// non-absence error fails the destroy instead of counting as an already
// completed delete.
func workspaceUnitFailedDeleteTestCase(t *testing.T, name string, errorBody map[string]interface{}) {
	t.Helper()
	apiClient, _ := emrSparkWorkspaceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"workspaceId": "w-unit-keep-del"})
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/w-unit-keep-del":
			_ = json.NewEncoder(w).Encode(workspaceUnitGetResponse("w-unit-keep-del", "RUNNING", true))
		case r.Method == "DELETE" && r.URL.Path == "/api/v1/workspaces/w-unit-keep-del":
			_ = json.NewEncoder(w).Encode(errorBody)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := newWorkspaceUnitResource(t, apiClient)
	resourceSchema, planValue := workspaceUnitCreatePlanValue(t, r)
	createResp := workspaceUnitRunCreate(t, r, resourceSchema, planValue)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("%s: the setup create must succeed, got %v", name, createResp.Diagnostics)
	}

	// The destroy fails because the API reports a non-absence error; it must
	// not be mistaken for a completed delete.
	deleteReq := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
	deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
	r.Delete(context.Background(), deleteReq, deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatalf("%s: a non-absence error must fail the destroy, not report success", name)
	}
}

// TestUnitAliCloudEmrServerlessSparkWorkspaceDeleteNonWorkspaceErrorFails
// pins the same code-anchored rule on the delete path: a business error under
// a non-absence code fails the destroy instead of being reported as an
// idempotent success, whatever its message wording says.
func TestUnitAliCloudEmrServerlessSparkWorkspaceDeleteNonWorkspaceErrorFails(t *testing.T) {
	workspaceUnitFailedDeleteTestCase(t, "dependency-error", map[string]interface{}{
		"Code":    "InvalidRamRole",
		"Message": "The specified RAM role not exist.",
	})
	workspaceUnitFailedDeleteTestCase(t, "dependency-error-mentioning-workspace", map[string]interface{}{
		"Code":    "InvalidRamRole",
		"Message": "The RAM role for workspace does not exist.",
	})
	workspaceUnitFailedDeleteTestCase(t, "absence-wording-with-dependency-code", map[string]interface{}{
		"Code":    "InvalidRamRole",
		"Message": "The specified workspace does not exist.",
	})
}
