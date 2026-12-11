package bailian

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestUnitBailianWorkspaceCreateFallback* guard the F-01 fix for the workspace
// create: the identity (id + known plan fields) is persisted right after
// CreateWorkspace succeeds, so a ListWorkspaces read-back failure errors the
// apply but keeps the workspace managed instead of orphaning it. Every
// computed field must be an explicit null — the framework rejects an unknown
// (the zero value of types.String can be unknown) in a persisted state.

func TestUnitBailianWorkspaceCreateFallbackNormalizesUnknowns(t *testing.T) {
	plan := bailianWorkspaceResourceModel{
		WorkspaceName: types.StringValue("tf-acc-workspace"),
		ServiceSite:   types.StringUnknown(), // omitted Optional+Computed plans unknown
	}
	state := bailianWorkspaceCreateFallback(plan, "ws-123")
	if state.Id.ValueString() != "ws-123" {
		t.Fatalf("expected id ws-123, got %q", state.Id.ValueString())
	}
	if state.WorkspaceName.ValueString() != "tf-acc-workspace" {
		t.Fatalf("expected the plan workspace_name to pass through, got %q", state.WorkspaceName.ValueString())
	}
	if state.ServiceSite.IsUnknown() {
		t.Fatal("the unknown service_site placeholder must not persist")
	}
	if !state.ServiceSite.IsNull() {
		t.Fatalf("expected the omitted service_site to fall back to null, got %q", state.ServiceSite.ValueString())
	}
	for name, field := range map[string]types.String{
		"api_host": state.ApiHost,
		"region":   state.Region,
	} {
		if field.IsUnknown() {
			t.Fatalf("%s must not persist as unknown", name)
		}
		if !field.IsNull() {
			t.Fatalf("%s must be an explicit null, got %q", name, field.ValueString())
		}
	}
	if state.GmtCreate.IsUnknown() || !state.GmtCreate.IsNull() {
		t.Fatalf("gmt_create must be an explicit null (not unknown), got %+v", state.GmtCreate)
	}
}

func TestUnitBailianWorkspaceCreateFallbackKeepsKnownServiceSite(t *testing.T) {
	plan := bailianWorkspaceResourceModel{
		WorkspaceName: types.StringValue("tf-acc-workspace"),
		ServiceSite:   types.StringValue("global"),
	}
	state := bailianWorkspaceCreateFallback(plan, "ws-123")
	if state.ServiceSite.ValueString() != "global" {
		t.Fatalf("expected the known service_site to pass through, got %q", state.ServiceSite.ValueString())
	}
}

// TestUnitBailianExtractWorkspaceIdEncodings guards the id-extraction half of
// the F-01 fix: the extraction must detect a missing id (empty string) —
// fmt.Sprint returned "<nil>" for a missing key, defeating the "" guard — and
// must keep the decimal form of numeric encodings (a float64 whole number
// would render as 2.965964e+06 under fmt.Sprint).
func TestUnitBailianExtractWorkspaceIdEncodings(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		want     string
	}{
		{"wrapped string", map[string]interface{}{"workspace": map[string]interface{}{"workspaceId": "ws-1"}}, "ws-1"},
		{"top-level string", map[string]interface{}{"workspaceId": "ws-2"}, "ws-2"},
		{"wrapped json.Number", map[string]interface{}{"workspace": map[string]interface{}{"workspaceId": json.Number("2965964")}}, "2965964"},
		{"float64 whole number", map[string]interface{}{"workspaceId": float64(2965964)}, "2965964"},
		{"missing key", map[string]interface{}{"workspace": map[string]interface{}{}}, ""},
		{"empty object", map[string]interface{}{}, ""},
		{"nil response", nil, ""},
	}
	for _, c := range cases {
		if got := bailianExtractWorkspaceId(c.response); got != c.want {
			t.Fatalf("%s: expected %q, got %q", c.name, c.want, got)
		}
	}
}

// TestUnitBailianResponseListField* guard the F-02 fix: the four list reads
// used jsonpath, which returns an empty list — not an error — when the
// container is missing, renamed or nested, so a query anomaly was
// indistinguishable from an empty result and Read could misjudge a healthy
// resource as gone. The required-field helper must reject every wrong shape
// while still reading a legal empty array (probed 2026-11-26, cn-beijing:
// ListModelPermissions and ListModels carry "list"/"models" as [] on empty
// results, and ListOrganizationMembers carries "Data" with Total 0).
func TestUnitBailianResponseListFieldShapes(t *testing.T) {
	present := map[string]interface{}{
		"requestId": "req-1",
		"list":      []interface{}{map[string]interface{}{"model": "qwen-plus"}},
	}
	items, err := bailianResponseListField(present, "list")
	if err != nil || len(items) != 1 || items[0]["model"] != "qwen-plus" {
		t.Fatalf("expected the present field to extract, got items=%v err=%v", items, err)
	}
	// A legal empty result: the key exists with an empty array.
	empty := map[string]interface{}{"requestId": "req-2", "list": []interface{}{}}
	items, err = bailianResponseListField(empty, "list")
	if err != nil || len(items) != 0 {
		t.Fatalf("expected an empty array to extract as zero items, got items=%v err=%v", items, err)
	}
	for name, response := range map[string]map[string]interface{}{
		"absent key":     {"requestId": "req-3"},
		"map container":  {"requestId": "req-4", "list": map[string]interface{}{}},
		"scalar element": {"requestId": "req-5", "list": []interface{}{"qwen-plus"}},
	} {
		items, err = bailianResponseListField(response, "list")
		if err == nil {
			t.Fatalf("%s: expected a shape error, got items=%v", name, items)
		}
	}
}

// TestUnitBailianOptionalListFieldShapes guards the ListWorkspaces half of
// F-02: that API's documented empty encoding omits the field entirely (probed
// 2026-11-26, cn-beijing, requestId 01A2150E-2725-553F-97B1-7DB5709041AF), so
// an absent key is legal only while the envelope holds no unexpected key — a
// rename ("Workspaces") or a nested container ("data") must still error.
func TestUnitBailianOptionalListFieldShapes(t *testing.T) {
	// The documented empty response: envelope keys only, no list field.
	legal := map[string]interface{}{
		"code":           "0",
		"requestId":      "01A2150E-2725-553F-97B1-7DB5709041AF",
		"success":        true,
		"message":        "",
		"httpStatusCode": 200,
	}
	items, err := bailianOptionalListField(legal, "workspaces",
		"code", "maxResults", "requestId", "success", "message",
		"httpStatusCode", "totalCount", "nextToken", "workspaces")
	if err != nil || items != nil {
		t.Fatalf("expected the omitted-field empty response to read as empty, got items=%v err=%v", items, err)
	}
	for name, response := range map[string]map[string]interface{}{
		"renamed container": {"requestId": "req-6", "Workspaces": []interface{}{}},
		"nested container":  {"requestId": "req-7", "data": map[string]interface{}{"workspaces": []interface{}{}}},
	} {
		items, err = bailianOptionalListField(response, "workspaces",
			"code", "maxResults", "requestId", "success", "message",
			"httpStatusCode", "totalCount", "nextToken", "workspaces")
		if err == nil {
			t.Fatalf("%s: expected a shape error, got items=%v", name, items)
		}
	}
	// When the field is present the whitelist is not consulted: additive
	// envelope keys are benign and only the container shape is validated.
	present := map[string]interface{}{
		"requestId":   "req-8",
		"workspaces":  []interface{}{map[string]interface{}{"workspaceId": "ws-1"}},
		"unknownMeta": "future field",
	}
	items, err = bailianOptionalListField(present, "workspaces",
		"code", "maxResults", "requestId", "success", "message",
		"httpStatusCode", "totalCount", "nextToken", "workspaces")
	if err != nil || len(items) != 1 {
		t.Fatalf("expected the present field to extract despite extra keys, got items=%v err=%v", items, err)
	}
	// A present-but-reshaped container still errors.
	reshaped := map[string]interface{}{"workspaces": map[string]interface{}{}}
	items, err = bailianOptionalListField(reshaped, "workspaces",
		"code", "maxResults", "requestId", "success", "message",
		"httpStatusCode", "totalCount", "nextToken", "workspaces")
	if err == nil {
		t.Fatalf("expected a shape error for a present map container, got items=%v", items)
	}
}

// TestUnitBailianWorkspaceRead* regress the ListWorkspaces pagination guard:
// a stuck or cycled nextToken is an error, never a silent stop that resolves
// a possibly live workspace to NotFound (which would make the resource Read
// remove the state); an exhausted cursor still ends normally, and a fresh
// second page carrying the sought workspace must keep working. The tests
// drive the real framework Read over the in-process transport harness of
// service_alicloud_bailian_model_permission_test.go, so the production
// request encoding, transport, error mapping and retry layers all run; only
// the far end is fictional. No cloud account is touched and every payload,
// id, token and error is fictional test data.

// TestUnitBailianWorkspaceReadStuckCursorSurfacesError is the stuck-cursor
// regression: page 2 echoes the token of the request itself while the sought
// workspace never appears. The guard must error the Read after exactly two
// list requests, and the state must be kept — never removed on a pagination
// anomaly. Pre-fix the repeated-token break resolved DescribeWorkspace to
// NotFound and the Read removed the state of a possibly live workspace.
func TestUnitBailianWorkspaceReadStuckCursorSurfacesError(t *testing.T) {
	const workspaceId = "ws-fix-3"
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/modelstudio/workspaces" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			return
		}
		if got := r.URL.Query().Get("workspaceId"); got != workspaceId {
			t.Errorf("the workspace list queried workspaceId %q, want %q", got, workspaceId)
		}
		switch r.URL.Query().Get("nextToken") {
		case "":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{
					map[string]interface{}{"workspaceId": "ws-fix-other-1", "workspaceName": "other"},
				},
				"nextToken":  "tok-fix-stuck",
				"maxResults": 10,
				"requestId":  "req-fix-ws-1",
			})
		case "tok-fix-stuck":
			// The stuck-cursor stimulus: the response repeats the request's
			// own token while the sought workspace stays absent.
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{},
				"nextToken":  "tok-fix-stuck",
				"maxResults": 10,
				"requestId":  "req-fix-ws-2",
			})
		default:
			t.Errorf("unexpected nextToken %q", r.URL.Query().Get("nextToken"))
		}
	})
	r := bailianUnitResource(t, NewBailianWorkspaceResource, apiClient)
	resourceSchema, stateValue := bailianUnitReadStateValue(t, r, map[string]interface{}{
		"id":             workspaceId,
		"workspace_name": "fix-ws",
	})
	resp := bailianUnitRunRead(t, r, resourceSchema, stateValue)

	// The pagination anomaly is an error, never a silent NotFound.
	if !resp.Diagnostics.HasError() {
		t.Fatal("a stuck pagination cursor must error the Read, not resolve to NotFound")
	}
	if text := bailianUnitErrorsText(resp.Diagnostics); !strings.Contains(text, "already followed") {
		t.Fatalf("the surfaced failure must name the repeated cursor, got: %s", text)
	}
	// The state is kept: a possibly live workspace is not forgotten.
	if resp.State.Raw.IsNull() {
		t.Fatal("the Read must keep the state on a pagination error")
	}
	if got := bailianPermissionUnitStateString(t, &resp.State, "id"); got.ValueString() != workspaceId {
		t.Fatalf("the kept state must retain id %q, got %q", workspaceId, got.ValueString())
	}
	// Exactly two list requests: the anomaly is detected on the repeated
	// token, without a retry storm.
	if got := recorder.count("GET /modelstudio/workspaces"); got != 2 {
		t.Fatalf("the stuck-cursor pagination must terminate after one extra request, got %d GET calls", got)
	}
}

// TestUnitBailianWorkspaceReadCycledCursorSurfacesError extends the guard to
// a longer cycle: the cursor walks tok-a → tok-b and back to tok-a. The
// seen-set guard (not just an immediate-repeat comparison) must catch the
// cycle and error.
func TestUnitBailianWorkspaceReadCycledCursorSurfacesError(t *testing.T) {
	const workspaceId = "ws-fix-3b"
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/modelstudio/workspaces" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			return
		}
		switch token := r.URL.Query().Get("nextToken"); token {
		case "":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{},
				"nextToken":  "tok-fix-a",
				"requestId":  "req-fix-ws-c1",
			})
		case "tok-fix-a":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{},
				"nextToken":  "tok-fix-b",
				"requestId":  "req-fix-ws-c2",
			})
		case "tok-fix-b":
			// The cycle closes: back to tok-fix-a.
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{},
				"nextToken":  "tok-fix-a",
				"requestId":  "req-fix-ws-c3",
			})
		default:
			t.Errorf("unexpected nextToken %q", token)
		}
	})
	r := bailianUnitResource(t, NewBailianWorkspaceResource, apiClient)
	resourceSchema, stateValue := bailianUnitReadStateValue(t, r, map[string]interface{}{
		"id":             workspaceId,
		"workspace_name": "fix-ws-cycle",
	})
	resp := bailianUnitRunRead(t, r, resourceSchema, stateValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a cycled pagination cursor must error the Read")
	}
	if text := bailianUnitErrorsText(resp.Diagnostics); !strings.Contains(text, "already followed") {
		t.Fatalf("the surfaced failure must name the cycled cursor, got: %s", text)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("the Read must keep the state on a cycled-cursor error")
	}
	if got := recorder.count("GET /modelstudio/workspaces"); got != 3 {
		t.Fatalf("the cycle must be detected on its third request, got %d GET calls", got)
	}
}

// TestUnitBailianWorkspaceReadTargetOnSecondPageKeepsState is the control: a
// legitimate second page carries the sought workspace (the page-1 token is
// fresh, not repeated). The Read must find it and keep the state — the guard
// must not misfire on healthy pagination.
func TestUnitBailianWorkspaceReadTargetOnSecondPageKeepsState(t *testing.T) {
	const workspaceId = "ws-fix-3c"
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/modelstudio/workspaces" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			return
		}
		switch token := r.URL.Query().Get("nextToken"); token {
		case "":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{
					map[string]interface{}{"workspaceId": "ws-fix-other-1", "workspaceName": "other"},
				},
				"nextToken": "tok-fix-fresh",
				"requestId": "req-fix-ws-h1",
			})
		case "tok-fix-fresh":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{
					map[string]interface{}{"workspaceId": workspaceId, "workspaceName": "fix-ws-control"},
				},
				"requestId": "req-fix-ws-h2",
			})
		default:
			t.Errorf("unexpected nextToken %q", token)
		}
	})
	r := bailianUnitResource(t, NewBailianWorkspaceResource, apiClient)
	resourceSchema, stateValue := bailianUnitReadStateValue(t, r, map[string]interface{}{
		"id":             workspaceId,
		"workspace_name": "fix-ws-control",
	})
	resp := bailianUnitRunRead(t, r, resourceSchema, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("the healthy two-page read must succeed, got %v", resp.Diagnostics)
	}
	if got := bailianPermissionUnitStateString(t, &resp.State, "id"); got.ValueString() != workspaceId {
		t.Fatalf("the refreshed id must stay %q, got %q", workspaceId, got.ValueString())
	}
	if got := recorder.count("GET /modelstudio/workspaces"); got != 2 {
		t.Fatalf("the healthy two-page read must issue exactly two list requests, got %d", got)
	}
}

// TestUnitBailianWorkspaceReadExhaustedTokenRemovesState is the control: the
// cursor exhausts naturally (page 2 returns no nextToken) and the sought
// workspace is genuinely absent — the legitimate NotFound path that removes
// the state must keep working.
func TestUnitBailianWorkspaceReadExhaustedTokenRemovesState(t *testing.T) {
	const workspaceId = "ws-fix-3d"
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/modelstudio/workspaces" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			return
		}
		switch token := r.URL.Query().Get("nextToken"); token {
		case "":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{
					map[string]interface{}{"workspaceId": "ws-fix-other-1", "workspaceName": "other"},
				},
				"nextToken": "tok-fix-last",
				"requestId": "req-fix-ws-e1",
			})
		case "tok-fix-last":
			// Natural exhaustion: no nextToken in the response.
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"workspaces": []interface{}{
					map[string]interface{}{"workspaceId": "ws-fix-other-2", "workspaceName": "other"},
				},
				"requestId": "req-fix-ws-e2",
			})
		default:
			t.Errorf("unexpected nextToken %q", token)
		}
	})
	r := bailianUnitResource(t, NewBailianWorkspaceResource, apiClient)
	resourceSchema, stateValue := bailianUnitReadStateValue(t, r, map[string]interface{}{
		"id":             workspaceId,
		"workspace_name": "fix-ws-gone",
	})
	resp := bailianUnitRunRead(t, r, resourceSchema, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a genuinely absent workspace must be a clean NotFound, got %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the exhausted, absent workspace must be removed from the state, got %v", resp.State.Raw)
	}
	if got := recorder.count("GET /modelstudio/workspaces"); got != 2 {
		t.Fatalf("the exhausted pagination must end after two requests, got %d", got)
	}
}
