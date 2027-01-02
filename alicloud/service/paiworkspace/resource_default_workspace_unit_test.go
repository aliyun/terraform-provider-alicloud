package paiworkspace

// White-box unit tests for alicloud_pai_workspace_default_workspace. They cover the failure
// recovery, deferred validation and identity guards that acceptance tests cannot trigger
// deterministically (an expired create context, unknown plan values and an external default switch).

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

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func testUnitDefaultWorkspaceSchema(t *testing.T) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	NewDefaultWorkspaceResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func testUnitDefaultWorkspaceType(t *testing.T, s schema.Schema) tftypes.Object {
	t.Helper()
	objectType, ok := s.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected schema type %T", s.Type().TerraformType(context.Background()))
	}
	return objectType
}

// testUnitDefaultWorkspaceRaw builds a raw object value. envTypes may be []string (known),
// defaultUnitUnknownEnvTypes (unknown) or nil (null). id and createTimeout are optional.
func testUnitDefaultWorkspaceRaw(t *testing.T, s schema.Schema, envTypes interface{}, id string, createTimeout string) tftypes.Value {
	t.Helper()
	objectType := testUnitDefaultWorkspaceType(t, s)
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	if envTypes != nil {
		setType := objectType.AttributeTypes["env_types"]
		if envTypes == defaultUnitUnknownEnvTypes {
			values["env_types"] = tftypes.NewValue(setType, tftypes.UnknownValue)
		} else {
			known := envTypes.([]string)
			elements := make([]tftypes.Value, 0, len(known))
			for _, value := range known {
				elements = append(elements, tftypes.NewValue(tftypes.String, value))
			}
			values["env_types"] = tftypes.NewValue(setType, elements)
		}
	}
	if id != "" {
		values["id"] = tftypes.NewValue(tftypes.String, id)
	}
	if createTimeout != "" {
		timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
		if !ok {
			t.Fatalf("unexpected timeouts type %T", objectType.AttributeTypes["timeouts"])
		}
		timeoutsValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
		for name, attributeType := range timeoutsType.AttributeTypes {
			timeoutsValues[name] = tftypes.NewValue(attributeType, nil)
		}
		timeoutsValues["create"] = tftypes.NewValue(tftypes.String, createTimeout)
		values["timeouts"] = tftypes.NewValue(timeoutsType, timeoutsValues)
	}
	return tftypes.NewValue(objectType, values)
}

var defaultUnitUnknownEnvTypes = &struct{}{}

func testUnitDefaultWorkspaceClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_AIWORKSPACE", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("building the test credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := clientconfig.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	apiClient, err := client.NewClient(&cfg)
	if err != nil {
		t.Fatalf("building the test client: %s", err)
	}
	endpoints.Store("aiworkspace", strings.TrimPrefix(endpoint, "http://"))
	return apiClient
}

func testUnitDefaultWorkspaceResource(t *testing.T, apiClient *client.AliyunClient) *defaultWorkspaceResource {
	t.Helper()
	res := &defaultWorkspaceResource{}
	var resp resource.ConfigureResponse
	res.Configure(context.Background(), resource.ConfigureRequest{ProviderData: apiClient}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return res
}

func TestUnitDefaultWorkspaceValidateEnvTypes(t *testing.T) {
	valid := [][]string{{"prod"}, {"dev", "prod"}, {"prod", "dev"}}
	for _, values := range valid {
		if err := defaultWorkspaceValidateEnvTypes(values); err != nil {
			t.Errorf("expected %v to be valid, got %s", values, err)
		}
	}
	invalid := [][]string{nil, {}, {"dev"}, {"staging"}, {"prod", "staging"}, {"dev", "prod", "staging"}}
	for _, values := range invalid {
		if err := defaultWorkspaceValidateEnvTypes(values); err == nil {
			t.Errorf("expected %v to be invalid", values)
		}
	}
}

func TestUnitDefaultWorkspaceEnvTypesUnknown(t *testing.T) {
	if defaultWorkspaceEnvTypesUnknown(types.SetNull(types.StringType)) {
		t.Error("a null set is not unknown")
	}
	if !defaultWorkspaceEnvTypesUnknown(types.SetUnknown(types.StringType)) {
		t.Error("an unknown set must be reported unknown")
	}
	unknownElement, diags := types.SetValue(types.StringType, []attr.Value{types.StringValue("prod"), types.StringUnknown()})
	if diags.HasError() {
		t.Fatalf("building the set with an unknown element: %v", diags)
	}
	if !defaultWorkspaceEnvTypesUnknown(unknownElement) {
		t.Error("a set with an unknown element must be reported unknown")
	}
	known, diags := types.SetValue(types.StringType, []attr.Value{types.StringValue("prod")})
	if diags.HasError() {
		t.Fatalf("building the known set: %v", diags)
	}
	if defaultWorkspaceEnvTypesUnknown(known) {
		t.Error("a known set is not unknown")
	}
}

func TestUnitDefaultWorkspaceModifyPlanWarnings(t *testing.T) {
	ctx := context.Background()
	s := testUnitDefaultWorkspaceSchema(t)
	res := &defaultWorkspaceResource{}

	cases := []struct {
		name         string
		stateEnv     interface{}
		planEnv      interface{}
		nullState    bool
		nullPlan     bool
		wantWarnings int
	}{
		{name: "known equal", stateEnv: []string{"prod"}, planEnv: []string{"prod"}, wantWarnings: 0},
		{name: "known change", stateEnv: []string{"prod"}, planEnv: []string{"dev", "prod"}, wantWarnings: 1},
		{name: "unknown plan", stateEnv: []string{"prod"}, planEnv: defaultUnitUnknownEnvTypes, wantWarnings: 1},
		{name: "create plan", stateEnv: []string{"prod"}, planEnv: []string{"prod"}, nullState: true, wantWarnings: 0},
		{name: "destroy plan", stateEnv: []string{"prod"}, nullPlan: true, wantWarnings: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stateRaw := tftypes.NewValue(testUnitDefaultWorkspaceType(t, s), nil)
			if !tc.nullState {
				stateRaw = testUnitDefaultWorkspaceRaw(t, s, tc.stateEnv, "ws-1", "")
			}
			planRaw := tftypes.NewValue(testUnitDefaultWorkspaceType(t, s), nil)
			if !tc.nullPlan {
				planRaw = testUnitDefaultWorkspaceRaw(t, s, tc.planEnv, "ws-1", "")
			}
			req := resource.ModifyPlanRequest{
				State: tfsdk.State{Raw: stateRaw, Schema: s},
				Plan:  tfsdk.Plan{Raw: planRaw, Schema: s},
			}
			var resp resource.ModifyPlanResponse
			res.ModifyPlan(ctx, req, &resp)
			if got := resp.Diagnostics.WarningsCount(); got != tc.wantWarnings {
				t.Fatalf("expected %d warnings, got %d: %v", tc.wantWarnings, got, resp.Diagnostics)
			}
		})
	}
}

func TestUnitDefaultWorkspaceCreateRejectsInvalidConfigWithoutRequest(t *testing.T) {
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	ctx := context.Background()
	s := testUnitDefaultWorkspaceSchema(t)
	apiClient := testUnitDefaultWorkspaceClient(t, server.URL)
	res := testUnitDefaultWorkspaceResource(t, apiClient)

	req := resource.CreateRequest{Plan: tfsdk.Plan{
		Raw:    testUnitDefaultWorkspaceRaw(t, s, []string{"dev"}, "", "30s"),
		Schema: s,
	}}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
	res.Create(ctx, req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an invalid env_types error")
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("expected no API request before validation, got %d", got)
	}
}

func TestUnitDefaultWorkspaceCreatesIdentityAfterExpiredCreate(t *testing.T) {
	var getCount, postCount atomic.Int64
	var postStarted atomic.Bool
	createEnvTypes := make(chan []string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getCount.Add(1)
			if !postStarted.Load() {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"Code":"100400020","Message":"no default workspace"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"WorkspaceId":"ws-1","WorkspaceName":"ws","DisplayName":"ws","Description":"defaultWorkspace","EnvTypes":["prod"],"Status":"ENABLED","Owner":{"UserId":"1","UserName":"user"},"Conditions":[]}`))
		case http.MethodPost:
			postCount.Add(1)
			postStarted.Store(true)
			var body struct {
				EnvTypes []string `json:"EnvTypes"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decoding the create request: %s", err)
			}
			createEnvTypes <- body.EnvTypes
			// The operation context expires while the request is in flight; the server still
			// accepts the write, which is the orphan-identity scenario.
			time.Sleep(500 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"WorkspaceId":"ws-1"}`))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()

	ctx := context.Background()
	s := testUnitDefaultWorkspaceSchema(t)
	apiClient := testUnitDefaultWorkspaceClient(t, server.URL)
	res := testUnitDefaultWorkspaceResource(t, apiClient)

	req := resource.CreateRequest{Plan: tfsdk.Plan{
		Raw:    testUnitDefaultWorkspaceRaw(t, s, []string{"prod"}, "", "150ms"),
		Schema: s,
	}}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
	res.Create(ctx, req, &resp)

	if got := postCount.Load(); got != 1 {
		t.Fatalf("expected exactly one create request, got %d", got)
	}
	gotEnvTypes := <-createEnvTypes
	if len(gotEnvTypes) != 1 || gotEnvTypes[0] != "prod" {
		t.Fatalf("expected the create request wire EnvTypes to be [prod], got %v", gotEnvTypes)
	}
	if got := getCount.Load(); got < 2 {
		t.Fatalf("expected the recovery read to run after the expired create, got %d GET requests", got)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("expected the created workspace identity to be persisted in state, diagnostics: %v", resp.Diagnostics)
	}
	var model defaultWorkspaceResourceModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("reading the recovered state: %v", diags)
	}
	if got := model.Id.ValueString(); got != "ws-1" {
		t.Fatalf("expected the recovered state to track ws-1, got %q", got)
	}
	if got := model.WorkspaceId.ValueString(); got != "ws-1" {
		t.Fatalf("expected the recovered state workspace_id to be ws-1, got %q", got)
	}
}

func TestUnitDefaultWorkspaceUpdateRejectsExternalSwitch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"WorkspaceId":"ws-2","WorkspaceName":"ws","DisplayName":"ws","Description":"defaultWorkspace","EnvTypes":["prod"],"Status":"ENABLED","Owner":{"UserId":"1","UserName":"user"},"Conditions":[]}`))
	}))
	defer server.Close()

	ctx := context.Background()
	s := testUnitDefaultWorkspaceSchema(t)
	apiClient := testUnitDefaultWorkspaceClient(t, server.URL)
	res := testUnitDefaultWorkspaceResource(t, apiClient)

	stateRaw := testUnitDefaultWorkspaceRaw(t, s, []string{"prod"}, "ws-1", "")
	planRaw := testUnitDefaultWorkspaceRaw(t, s, []string{"prod"}, "ws-1", "")
	req := resource.UpdateRequest{
		State: tfsdk.State{Raw: stateRaw, Schema: s},
		Plan:  tfsdk.Plan{Raw: planRaw, Schema: s},
	}
	resp := resource.UpdateResponse{State: tfsdk.State{Raw: stateRaw, Schema: s}}
	res.Update(ctx, req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error when the account default changed outside Terraform")
	}
	found := false
	for _, diagnostic := range resp.Diagnostics {
		if strings.Contains(diagnostic.Summary(), "changed outside Terraform") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the external switch error, got %v", resp.Diagnostics)
	}
	if !resp.State.Raw.Equal(stateRaw) {
		t.Fatal("expected the update to leave the tracked state unchanged")
	}
}

func TestUnitDefaultWorkspaceStateMapsOwnerAndConditions(t *testing.T) {
	object := map[string]interface{}{
		"WorkspaceId": "ws-1",
		"EnvTypes":    []interface{}{"prod"},
		"Owner": map[string]interface{}{
			"UserId":   "owner-id",
			"UserName": "owner-name",
			"UserKp":   "owner-kp",
		},
		"Conditions": []interface{}{
			map[string]interface{}{"Type": "CREATING", "Code": float64(200), "Message": ""},
			map[string]interface{}{"Type": "ENABLED", "Code": json.Number("500"), "Message": "stage failed"},
		},
	}
	model, diagnostics := defaultWorkspaceState(context.Background(), object, &defaultWorkspaceResourceModel{})
	if diagnostics.HasError() {
		t.Fatalf("mapping the default workspace response: %v", diagnostics)
	}
	if got := model.WorkspaceId.ValueString(); got != "ws-1" {
		t.Errorf("model.workspace_id = %q, want ws-1", got)
	}
	if got := model.Id.ValueString(); got != model.WorkspaceId.ValueString() {
		t.Errorf("model.id = %q, want the same value as workspace_id %q", got, model.WorkspaceId.ValueString())
	}

	owners := model.Owner.Elements()
	if len(owners) != 1 {
		t.Fatalf("expected one owner, got %d", len(owners))
	}
	owner := owners[0].(types.Object).Attributes()
	for field, expected := range map[string]string{"user_id": "owner-id", "user_name": "owner-name", "user_kp": "owner-kp"} {
		if got := owner[field].(types.String).ValueString(); got != expected {
			t.Errorf("owner.%s = %q, want %q", field, got, expected)
		}
	}

	conditions := model.Conditions.Elements()
	if len(conditions) != 2 {
		t.Fatalf("expected two conditions, got %d", len(conditions))
	}
	first := conditions[0].(types.Object).Attributes()
	if got := first["type"].(types.String).ValueString(); got != "CREATING" {
		t.Errorf("conditions[0].type = %q, want CREATING", got)
	}
	if got := first["code"].(types.Int64).ValueInt64(); got != 200 {
		t.Errorf("conditions[0].code = %d, want 200", got)
	}
	second := conditions[1].(types.Object).Attributes()
	if got := second["code"].(types.Int64).ValueInt64(); got != 500 {
		t.Errorf("conditions[1].code = %d, want 500", got)
	}
	if got := second["message"].(types.String).ValueString(); got != "stage failed" {
		t.Errorf("conditions[1].message = %q, want stage failed", got)
	}
}

func TestUnitDefaultWorkspaceReadRejectsInvalidSuccessfulResponse(t *testing.T) {
	for _, body := range []string{`null`, `{}`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			}))
			defer server.Close()

			ctx := context.Background()
			s := testUnitDefaultWorkspaceSchema(t)
			res := testUnitDefaultWorkspaceResource(t, testUnitDefaultWorkspaceClient(t, server.URL))
			stateRaw := testUnitDefaultWorkspaceRaw(t, s, []string{"prod"}, "ws-1", "")
			req := resource.ReadRequest{State: tfsdk.State{Raw: stateRaw, Schema: s}}
			resp := resource.ReadResponse{State: tfsdk.State{Raw: stateRaw, Schema: s}}
			res.Read(ctx, req, &resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("expected an invalid successful response error")
			}
			if !resp.State.Raw.Equal(stateRaw) {
				t.Fatal("expected an invalid successful response to preserve the tracked state")
			}
		})
	}
}

func TestUnitDefaultWorkspaceCreateRejectsInvalidSuccessfulResponse(t *testing.T) {
	var postCount atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postCount.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	ctx := context.Background()
	s := testUnitDefaultWorkspaceSchema(t)
	res := testUnitDefaultWorkspaceResource(t, testUnitDefaultWorkspaceClient(t, server.URL))
	req := resource.CreateRequest{Plan: tfsdk.Plan{
		Raw:    testUnitDefaultWorkspaceRaw(t, s, []string{"prod"}, "", "30s"),
		Schema: s,
	}}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
	res.Create(ctx, req, &resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an invalid successful response error")
	}
	if got := postCount.Load(); got != 0 {
		t.Fatalf("expected no create request after an invalid pre-read response, got %d", got)
	}
}

func TestUnitDefaultWorkspaceReadBackfillsWorkspaceId(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"WorkspaceId":"ws-1","WorkspaceName":"ws","DisplayName":"ws","Description":"defaultWorkspace","EnvTypes":["prod"],"Status":"ENABLED","Owner":{"UserId":"1","UserName":"user"},"Conditions":[]}`))
	}))
	defer server.Close()

	ctx := context.Background()
	s := testUnitDefaultWorkspaceSchema(t)
	res := testUnitDefaultWorkspaceResource(t, testUnitDefaultWorkspaceClient(t, server.URL))
	stateRaw := testUnitDefaultWorkspaceRaw(t, s, []string{"prod"}, "ws-1", "")
	req := resource.ReadRequest{State: tfsdk.State{Raw: stateRaw, Schema: s}}
	resp := resource.ReadResponse{State: tfsdk.State{Raw: stateRaw, Schema: s}}
	res.Read(ctx, req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the default workspace: %v", resp.Diagnostics)
	}
	var model defaultWorkspaceResourceModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("decoding the refreshed state: %v", diags)
	}
	if got := model.WorkspaceId.ValueString(); got != "ws-1" {
		t.Fatalf("expected workspace_id ws-1 after refresh, got %q", got)
	}
	if got := model.Id.ValueString(); got != model.WorkspaceId.ValueString() {
		t.Fatalf("expected id %q to equal workspace_id %q", got, model.WorkspaceId.ValueString())
	}
}

func TestUnitDefaultWorkspaceReadDropsSwitchedIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"WorkspaceId":"ws-2","WorkspaceName":"ws","DisplayName":"ws","Description":"defaultWorkspace","EnvTypes":["prod"],"Status":"ENABLED","Owner":{"UserId":"1","UserName":"user"},"Conditions":[]}`))
	}))
	defer server.Close()

	ctx := context.Background()
	s := testUnitDefaultWorkspaceSchema(t)
	res := testUnitDefaultWorkspaceResource(t, testUnitDefaultWorkspaceClient(t, server.URL))
	stateRaw := testUnitDefaultWorkspaceRaw(t, s, []string{"prod"}, "ws-1", "")
	req := resource.ReadRequest{State: tfsdk.State{Raw: stateRaw, Schema: s}}
	resp := resource.ReadResponse{State: tfsdk.State{Raw: stateRaw, Schema: s}}
	res.Read(ctx, req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("refreshing the switched default workspace must not fail: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("expected the stale identity ws-1 to be dropped after the default switched to ws-2, got %v", resp.State.Raw)
	}
}

func TestUnitDefaultWorkspaceImportSeedsIdAndReadBackfillsWorkspaceId(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"WorkspaceId":"ws-1","WorkspaceName":"ws","DisplayName":"ws","Description":"defaultWorkspace","EnvTypes":["prod"],"Status":"ENABLED","Owner":{"UserId":"1","UserName":"user"},"Conditions":[]}`))
	}))
	defer server.Close()

	ctx := context.Background()
	s := testUnitDefaultWorkspaceSchema(t)
	res := testUnitDefaultWorkspaceResource(t, testUnitDefaultWorkspaceClient(t, server.URL))

	importResp := resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(testUnitDefaultWorkspaceType(t, s), nil), Schema: s}}
	res.ImportState(ctx, resource.ImportStateRequest{ID: "ws-1"}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("importing the default workspace: %v", importResp.Diagnostics)
	}
	var imported defaultWorkspaceResourceModel
	if diags := importResp.State.Get(ctx, &imported); diags.HasError() {
		t.Fatalf("decoding the imported state: %v", diags)
	}
	if got := imported.Id.ValueString(); got != "ws-1" {
		t.Fatalf("expected the import to seed id ws-1, got %q", got)
	}

	readReq := resource.ReadRequest{State: importResp.State}
	readResp := resource.ReadResponse{State: importResp.State}
	res.Read(ctx, readReq, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("reading after import: %v", readResp.Diagnostics)
	}
	var refreshed defaultWorkspaceResourceModel
	if diags := readResp.State.Get(ctx, &refreshed); diags.HasError() {
		t.Fatalf("decoding the state refreshed after import: %v", diags)
	}
	if got := refreshed.WorkspaceId.ValueString(); got != "ws-1" {
		t.Fatalf("expected workspace_id ws-1 after import refresh, got %q", got)
	}
	if got := refreshed.Id.ValueString(); got != refreshed.WorkspaceId.ValueString() {
		t.Fatalf("expected id %q to equal workspace_id %q after import refresh", got, refreshed.WorkspaceId.ValueString())
	}
}
