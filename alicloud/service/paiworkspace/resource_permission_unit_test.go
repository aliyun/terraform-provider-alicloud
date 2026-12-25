package paiworkspace

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitPaiWorkspacePermissionShouldProbeParent(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "bare 404 probes parent", err: &tea.SDKError{StatusCode: tea.Int(404)}, want: true},
		{name: "unmodeled code 100400008 does not probe parent", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("100400008")}, want: false},
		{name: "workspace numeric code 100400027 probes parent", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("100400027")}, want: true},
		{name: "permission code 100700008 probes parent", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("100700008"), Message: tea.String("No permission.")}, want: true},
		{name: "authorization error is not probed", err: &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("NoPermission")}, want: false},
		{name: "server error is not probed", err: &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError")}, want: false},
		{name: "transport error text containing an absence code is not probed", err: errors.New(`Get "http://example/api/v1/workspaces/ws-100400027": connection refused`), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := permissionShouldProbeParent(tc.err); got != tc.want {
				t.Fatalf("permissionShouldProbeParent(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitPaiWorkspacePermissionAbsenceRequiresStructuredCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "getworkspace missing code 100400027", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("100400027"), Message: tea.String("workspace not found")}, want: true},
		{name: "getworkspace missing code with 404 status", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("100400027")}, want: true},
		{name: "unmodeled code 100400008 is not absence", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("100400008")}, want: false},
		{name: "permission denial 100700008 is not absence", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("100700008"), Message: tea.String("No permission: not in workspace ws-1")}, want: false},
		{name: "bare 404 is not absence", err: &tea.SDKError{StatusCode: tea.Int(404)}, want: false},
		{name: "transport error text is not absence", err: errors.New(`Get "http://example/api/v1/workspaces/ws-100400027": connection refused`), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := permissionIsWorkspaceAbsentError(tc.err); got != tc.want {
				t.Fatalf("permissionIsWorkspaceAbsentError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitPaiWorkspacePermissionRulesFromRaw(t *testing.T) {
	t.Run("nil is rejected", func(t *testing.T) {
		if _, err := permissionRulesFromRaw(nil); err == nil {
			t.Fatal("expected an error for a nil PermissionRules payload")
		}
	})

	t.Run("valid rules are paired and sorted", func(t *testing.T) {
		raw := []interface{}{
			map[string]interface{}{"Accessibility": "PRIVATE", "EntityAccessType": "CREATOR"},
			map[string]interface{}{"Accessibility": "ANY", "EntityAccessType": "ANY"},
		}
		rules, err := permissionRulesFromRaw(raw)
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		if len(rules) != 2 {
			t.Fatalf("expected 2 rules, got %d", len(rules))
		}
		if rules[0].accessibility != "ANY" || rules[0].entityAccessType != "ANY" {
			t.Fatalf("unexpected first rule: %+v", rules[0])
		}
		if rules[1].accessibility != "PRIVATE" || rules[1].entityAccessType != "CREATOR" {
			t.Fatalf("unexpected second rule: %+v", rules[1])
		}
	})

	for name, raw := range map[string]interface{}{
		"non-array payload":        "PRIVATE",
		"non-object element":       []interface{}{"PRIVATE"},
		"missing Accessibility":    []interface{}{map[string]interface{}{"EntityAccessType": "CREATOR"}},
		"missing EntityAccessType": []interface{}{map[string]interface{}{"Accessibility": "PRIVATE"}},
		"non-string Accessibility": []interface{}{map[string]interface{}{"Accessibility": 1, "EntityAccessType": "CREATOR"}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := permissionRulesFromRaw(raw); err == nil {
				t.Fatalf("expected an error for %v", raw)
			}
		})
	}
}

func TestUnitPaiWorkspacePermissionValidatePathSegment(t *testing.T) {
	cases := []struct {
		name       string
		segment    string
		value      string
		allowColon bool
		wantErr    bool
	}{
		{name: "valid workspace", segment: "workspace_id", value: "workspace-123", wantErr: false},
		{name: "valid permission code with colon", segment: "permission_code", value: "PaiDLC:ListJobs", allowColon: true, wantErr: false},
		{name: "empty", segment: "workspace_id", value: "", wantErr: true},
		{name: "colon in workspace", segment: "workspace_id", value: "workspace:123", wantErr: true},
		{name: "reserved characters are escaped at request time", segment: "workspace_id", value: "workspace/123", wantErr: false},
		{name: "question mark is escaped at request time", segment: "permission_code", value: "PaiDLC?ListJobs", allowColon: true, wantErr: false},
		{name: "percent is escaped at request time", segment: "permission_code", value: "PaiDLC%3AListJobs", allowColon: true, wantErr: false},
		{name: "whitespace is escaped at request time", segment: "workspace_id", value: "work space", wantErr: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validatePathSegment(tc.segment, tc.value, tc.allowColon)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validatePathSegment(%q, %q, %v) error = %v, wantErr %v", tc.segment, tc.value, tc.allowColon, err, tc.wantErr)
			}
		})
	}
}

func TestUnitPaiWorkspacePermissionActionPathEscapesOnce(t *testing.T) {
	if got, want := workspaceActionPath("ws/1"), "/api/v1/workspaces/ws%2F1"; got != want {
		t.Fatalf("workspaceActionPath = %q, want %q", got, want)
	}
	if got, want := permissionActionPath("ws/1", "PaiDLC/Li?st%x"), "/api/v1/workspaces/ws%2F1/permissions/PaiDLC%2FLi%3Fst%25x"; got != want {
		t.Fatalf("permissionActionPath = %q, want %q", got, want)
	}
	if got, want := permissionActionPath("ws-1", "PaiDLC:ListJobs"), "/api/v1/workspaces/ws-1/permissions/PaiDLC:ListJobs"; got != want {
		t.Fatalf("permissionActionPath with colon = %q, want %q", got, want)
	}
}

func TestUnitPaiWorkspacePermissionSplitId(t *testing.T) {
	t.Run("compound id keeps colon in permission code", func(t *testing.T) {
		workspaceId, permissionCode, err := splitPermissionId("workspace-123:PaiDLC:ListJobs")
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		if workspaceId != "workspace-123" || permissionCode != "PaiDLC:ListJobs" {
			t.Fatalf("unexpected split: %q, %q", workspaceId, permissionCode)
		}
	})

	t.Run("reserved characters round trip through the compound id", func(t *testing.T) {
		workspaceId, permissionCode, err := splitPermissionId("work/space-1:PaiDLC:List/Jobs?x")
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		if workspaceId != "work/space-1" || permissionCode != "PaiDLC:List/Jobs?x" {
			t.Fatalf("unexpected split: %q, %q", workspaceId, permissionCode)
		}
	})

	for _, id := range []string{"workspace-123", "workspace-123:", ":PaiDLC:ListJobs"} {
		t.Run("invalid "+id, func(t *testing.T) {
			if _, _, err := splitPermissionId(id); err == nil {
				t.Fatalf("expected an error for %q", id)
			}
		})
	}
}

func permissionUnitResource(t *testing.T, apiClient *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewPermissionResource()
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

func permissionUnitState(t *testing.T, r fwresource.Resource) (fwschema.Schema, tfsdk.State) {
	t.Helper()
	resourceSchema, objType := configUnitSchema(t, r)
	stateValue := configUnitObject(t, objType, map[string]interface{}{
		"id":              "ws-1:PaiDLC:ListJobs",
		"workspace_id":    "ws-1",
		"permission_code": "PaiDLC:ListJobs",
	})
	return resourceSchema, tfsdk.State{Schema: resourceSchema, Raw: stateValue}
}

func permissionIsWorkspaceRequest(path string) bool {
	return !strings.Contains(path, "/permissions")
}

// TestUnitPaiWorkspacePermissionReadKeepsStateOnPermissionError proves a 404
// permission error (100700008) is not mistaken for an absent permission even
// after the parent workspace probe: Read reports the error and keeps state.
func TestUnitPaiWorkspacePermissionReadKeepsStateOnPermissionError(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission."}
	})
	r := permissionUnitResource(t, apiClient)
	_, state := permissionUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: state}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to report the permission error")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("permission error must keep the resource in state")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
		t.Fatalf("GET requests = %#v, want GetPermission plus parent workspace probe", gets)
	}
}

// TestUnitPaiWorkspacePermissionReadRemovesStateOnWorkspaceMissing proves an
// independently confirmed absent workspace removes the permission from state.
func TestUnitPaiWorkspacePermissionReadRemovesStateOnWorkspaceMissing(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusNotFound, map[string]interface{}{"Code": "100400027", "Message": "Workspace not exists"}
	})
	r := permissionUnitResource(t, apiClient)
	resourceSchema, state := permissionUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state.Raw}}
	r.Read(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected an absent workspace to remove the resource from state")
	}
	gets := recorder.requests(http.MethodGet)
	if len(gets) != 2 || permissionIsWorkspaceRequest(gets[0]) || !permissionIsWorkspaceRequest(gets[1]) {
		t.Fatalf("GET requests = %#v, want GetPermission then GetWorkspace probe", gets)
	}
}

// TestUnitPaiWorkspacePermissionReadKeepsStateOnMembershipErrorWhenParentAlive
// proves the membership message alone does not drop state when GetWorkspace
// confirms the parent workspace still exists.
func TestUnitPaiWorkspacePermissionReadKeepsStateOnMembershipErrorWhenParentAlive(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if permissionIsWorkspaceRequest(path) {
			return http.StatusOK, map[string]interface{}{"WorkspaceId": "ws-1"}
		}
		return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission: not in workspace ws-1"}
	})
	r := permissionUnitResource(t, apiClient)
	resourceSchema, state := permissionUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state.Raw}}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to report the membership error while the parent workspace is alive")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("a live parent workspace with a membership error must keep the resource in state")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
		t.Fatalf("GET requests = %#v, want GetPermission plus GetWorkspace", gets)
	}
}

// TestUnitPaiWorkspacePermissionReadRemovesStateWhenParentProbeAbsent proves
// the membership error removes state only after GetWorkspace independently
// reports the workspace-missing code.
func TestUnitPaiWorkspacePermissionReadRemovesStateWhenParentProbeAbsent(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if permissionIsWorkspaceRequest(path) {
			return http.StatusBadRequest, map[string]interface{}{"Code": "100400027", "Message": "workspace not found"}
		}
		return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission: not in workspace ws-1"}
	})
	r := permissionUnitResource(t, apiClient)
	resourceSchema, state := permissionUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state.Raw}}
	r.Read(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("an independently confirmed absent workspace must remove the resource from state")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
		t.Fatalf("GET requests = %#v, want GetPermission plus GetWorkspace", gets)
	}
}

// TestUnitPaiWorkspacePermissionReadKeepsStateWhenParentProbeDenied proves an
// inconclusive parent probe (permission denied on GetWorkspace) keeps the
// original GetPermission error and the resource in state.
func TestUnitPaiWorkspacePermissionReadKeepsStateWhenParentProbeDenied(t *testing.T) {
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if permissionIsWorkspaceRequest(path) {
			return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission."}
		}
		return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission: not in workspace ws-1"}
	})
	r := permissionUnitResource(t, apiClient)
	resourceSchema, state := permissionUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state.Raw}}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to keep the original error when the parent probe is inconclusive")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("an inconclusive parent probe must keep the resource in state")
	}
}

// TestUnitPaiWorkspacePermissionReadAcceptsMissingRulesAsEmpty proves a
// matching PermissionCode without a PermissionRules list is treated as a
// permission with no rules instead of being rejected.
func TestUnitPaiWorkspacePermissionReadAcceptsMissingRulesAsEmpty(t *testing.T) {
	for name, payload := range map[string]map[string]interface{}{
		"missing": {"RequestId": "req-1", "PermissionCode": "PaiDLC:ListJobs"},
		"null":    {"RequestId": "req-1", "PermissionCode": "PaiDLC:ListJobs", "PermissionRules": nil},
	} {
		t.Run(name, func(t *testing.T) {
			apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, payload
			})
			r := permissionUnitResource(t, apiClient)
			resourceSchema, state := permissionUnitState(t, r)
			req := fwresource.ReadRequest{State: state}
			resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state.Raw}}
			r.Read(context.Background(), req, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
			}
			var accessibilities types.List
			if diags := resp.State.GetAttribute(context.Background(), path.Root("permission_rule_accessibilities"), &accessibilities); diags.HasError() {
				t.Fatalf("reading state list: %v", diags)
			}
			if len(accessibilities.Elements()) != 0 {
				t.Fatalf("expected an empty computed list, got %d elements", len(accessibilities.Elements()))
			}
		})
	}
}

// TestUnitPaiWorkspacePermissionReadRejectsIdentityMismatch proves a response
// for another permission code fails instead of overwriting state with it.
func TestUnitPaiWorkspacePermissionReadRejectsIdentityMismatch(t *testing.T) {
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"RequestId":      "req-1",
			"PermissionCode": "PaiDLC:Other",
			"PermissionRules": []interface{}{
				map[string]interface{}{"Accessibility": "ANY", "EntityAccessType": "ANY"},
			},
		}
	})
	r := permissionUnitResource(t, apiClient)
	resourceSchema, state := permissionUnitState(t, r)
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state.Raw}}
	r.Read(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to reject a response for another permission code")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("an identity mismatch must keep the resource in state")
	}
}

// TestUnitPaiWorkspacePermissionCreatePropagatesPermissionError proves Create
// keeps the original API error instead of turning a refused read into a
// "permission not found" result.
func TestUnitPaiWorkspacePermissionCreatePropagatesPermissionError(t *testing.T) {
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusForbidden, map[string]interface{}{"Code": "Forbidden", "Message": "denied"}
	})
	r := permissionUnitResource(t, apiClient)
	resourceSchema, objType := configUnitSchema(t, r)
	planValue := configUnitObject(t, objType, map[string]interface{}{
		"id":                                  configUnitUnknown{},
		"workspace_id":                        "ws-1",
		"permission_code":                     "PaiDLC:ListJobs",
		"permission_rule_accessibilities":     configUnitUnknown{},
		"permission_rule_entity_access_types": configUnitUnknown{},
	})
	configValue := configUnitObject(t, objType, map[string]interface{}{
		"workspace_id":    "ws-1",
		"permission_code": "PaiDLC:ListJobs",
	})
	req := fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
	}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the API error")
	}
	detail := ""
	for _, d := range resp.Diagnostics.Errors() {
		detail += d.Summary() + " " + d.Detail() + "\n"
	}
	if !strings.Contains(detail, "calling GetPermission") || !strings.Contains(detail, "denied") {
		t.Fatalf("Create diagnostics must keep the original error, got %q", detail)
	}
}

// TestUnitPaiWorkspacePermissionReadHonorsCanceledContext proves cancellation
// stops the read instead of waiting for the full operation budget.
func TestUnitPaiWorkspacePermissionReadHonorsCanceledContext(t *testing.T) {
	apiClient, _ := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "req-1"}
	})
	r := permissionUnitResource(t, apiClient)
	resourceSchema, state := permissionUnitState(t, r)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := fwresource.ReadRequest{State: state}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state.Raw}}
	r.Read(ctx, req, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to report an error for a canceled context")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("a canceled read must keep the resource in state")
	}
}
