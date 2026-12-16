package realtimecompute

// Internal unit tests for the private custom-role helpers. The public factory cannot exercise these
// request-construction, identity and response-classification functions without protocol or HTTP
// fixtures, and this file does not import acctest, so it stays in the product package without an
// import cycle. It is the single complementary internal test file for the custom-role resource.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func customRoleUnitStringSet(values ...string) types.Set {
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.SetValueMust(types.StringType, elements)
}

func TestUnitRealtimeComputeCustomRoleParseID(t *testing.T) {
	cases := []struct {
		name      string
		id        string
		wantError bool
	}{
		{name: "valid", id: "vvp-123:default-namespace:role-1"},
		{name: "too many components", id: "vvp-123:ns:role:extra", wantError: true},
		{name: "missing role id", id: "vvp-123:ns", wantError: true},
		{name: "empty namespace", id: "vvp-123::role-1", wantError: true},
		{name: "invalid namespace", id: "vvp-123:Bad_Namespace:role-1", wantError: true},
		{name: "whitespace role id", id: "vvp-123:ns: role-1", wantError: true},
		{name: "path traversal role id", id: "vvp-123:ns:../rbac", wantError: true},
		{name: "path separator role id", id: "vvp-123:ns:role/1", wantError: true},
		{name: "query marker role id", id: "vvp-123:ns:role?x=1", wantError: true},
		{name: "fragment marker role id", id: "vvp-123:ns:role#frag", wantError: true},
		{name: "dot role id", id: "vvp-123:ns:.", wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			workspace, namespace, roleID, err := customRoleParseID(tc.id)
			if tc.wantError {
				if err == nil {
					t.Fatalf("expected an error for %q, got workspace=%q namespace=%q role=%q", tc.id, workspace, namespace, roleID)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if workspace != "vvp-123" || namespace != "default-namespace" || roleID != "role-1" {
				t.Fatalf("unexpected parts: %q %q %q", workspace, namespace, roleID)
			}
		})
	}
	// The service assigns UUID-shaped role ids; they must stay valid path segments.
	if _, _, roleID, err := customRoleParseID("vvp-123:default-namespace:5f2d9a8c-1234-5678-9abc-def012345678"); err != nil || roleID != "5f2d9a8c-1234-5678-9abc-def012345678" {
		t.Fatalf("a UUID role id must parse, got role=%q err=%v", roleID, err)
	}
}

func TestUnitRealtimeComputeCustomRolePolicyIDs(t *testing.T) {
	policies := []interface{}{
		map[string]interface{}{"policyId": "p1", "policyName": "SECURITY__READ", "source": "DIRECT"},
		map[string]interface{}{"policyId": "p2", "policyName": "SECURITY__WRITE", "source": "SUB_POLICY"},
		map[string]interface{}{"policyId": "p1", "policyName": "SECURITY__READ", "source": "DIRECT"},
	}
	direct, present, err := customRolePolicyIDs(policies)
	if err != nil || !present {
		t.Fatalf("direct extraction failed: present=%v err=%v", present, err)
	}
	if !customRoleSameStringSet(direct, []string{"p1"}) {
		t.Fatalf("expected only the direct policy, got %v", direct)
	}
	if _, present, _ := customRolePolicyIDs(nil); present {
		t.Fatal("a nil collection must be reported as absent")
	}
	if _, _, err := customRolePolicyIDs("not-a-list"); err == nil {
		t.Fatal("a mistyped collection must be an error")
	}
}

func TestUnitRealtimeComputeCustomRoleStateFromObject(t *testing.T) {
	object := map[string]interface{}{
		"roleId":      "role-1",
		"roleName":    "developer-role",
		"preDefined":  true,
		"description": "custom role",
		"workspace":   "vvp-123",
		"namespace":   "ns",
		"createdAt":   float64(1714058507),
		"modifiedAt":  int64(1714058843),
		"policies": []interface{}{
			map[string]interface{}{"policyId": "p1", "policyName": "SECURITY__READ", "source": "DIRECT"},
			map[string]interface{}{"policyId": "p2", "policyName": "SECURITY__WRITE", "source": "SUB_POLICY"},
		},
		"deniedPolicies": []interface{}{
			map[string]interface{}{"policyId": "p3", "policyName": "SECURITY__DELETE"},
		},
	}
	prior := &customRoleResourceModel{
		PolicyIds:       customRoleUnitStringSet("p2", "p1"),
		DeniedPolicyIds: customRoleUnitStringSet("p3"),
	}
	model, err := customRoleStateFromObject("vvp-123:ns:role-1", object, prior)
	if err != nil {
		t.Fatalf("state mapping failed: %s", err)
	}
	if model.RoleName.ValueString() != "developer-role" || model.RoleId.ValueString() != "role-1" {
		t.Fatalf("unexpected identity: %+v", model)
	}
	if model.Description.ValueString() != "custom role" {
		t.Fatalf("unexpected description %q", model.Description.ValueString())
	}
	directIDs, err := customRoleStringValues(model.PolicyIds, true)
	if err != nil {
		t.Fatalf("policy ids: %s", err)
	}
	if !customRoleSameStringSet(directIDs, []string{"p1"}) {
		t.Fatalf("policy_ids must contain only direct grants, got %v", directIDs)
	}
	deniedIDs, err := customRoleStringValues(model.DeniedPolicyIds, false)
	if err != nil {
		t.Fatalf("denied policy ids: %s", err)
	}
	if !customRoleSameStringSet(deniedIDs, []string{"p3"}) {
		t.Fatalf("unexpected denied ids %v", deniedIDs)
	}
	if len(model.Policies.Elements()) != 2 {
		t.Fatalf("effective policies should carry both entries, got %d", len(model.Policies.Elements()))
	}
	if model.CreatedAt.ValueInt64() != 1714058507 || model.ModifiedAt.ValueInt64() != 1714058843 {
		t.Fatalf("unexpected timestamps: %v %v", model.CreatedAt, model.ModifiedAt)
	}
	if !model.PreDefined.ValueBool() {
		t.Fatal("pre_defined should be true")
	}

	// An omitted description or policy collection is the service's report of an empty value: the
	// prior state is cleared instead of kept, so drift stays visible and waits cannot converge on
	// stale values.
	sparse := map[string]interface{}{"roleId": "role-1", "roleName": "developer-role"}
	prior.Description = types.StringValue("keep me")
	model, err = customRoleStateFromObject("vvp-123:ns:role-1", sparse, prior)
	if err != nil {
		t.Fatalf("sparse mapping failed: %s", err)
	}
	if model.Description.ValueString() != "" {
		t.Fatalf("omitted description should be cleared, got %q", model.Description.ValueString())
	}
	kept, _ := customRoleStringValues(model.PolicyIds, true)
	if len(kept) != 0 {
		t.Fatalf("omitted policies should be cleared, got %v", kept)
	}
	deniedKept, _ := customRoleStringValues(model.DeniedPolicyIds, false)
	if len(deniedKept) != 0 {
		t.Fatalf("omitted deniedPolicies should be cleared, got %v", deniedKept)
	}

	// A response that reports another role's id must be rejected instead of adopted.
	foreign := map[string]interface{}{
		"roleId":   "role-2",
		"roleName": "developer-role",
	}
	if _, err := customRoleStateFromObject("vvp-123:ns:role-1", foreign, prior); err == nil {
		t.Fatal("a response reporting a different roleId must be an error")
	}
}

func TestUnitRealtimeComputeCustomRoleMatchesPlan(t *testing.T) {
	plan := &customRoleResourceModel{
		Description:     types.StringValue("custom role"),
		PolicyIds:       customRoleUnitStringSet("p1", "p2"),
		DeniedPolicyIds: customRoleUnitStringSet("p3"),
	}
	matching := &customRoleResourceModel{
		Description:     types.StringValue("custom role"),
		PolicyIds:       customRoleUnitStringSet("p2", "p1"),
		DeniedPolicyIds: customRoleUnitStringSet("p3"),
	}
	if !customRoleMatchesPlan(plan, matching) {
		t.Fatal("the same values in a different order must match")
	}
	// The zeroed model of a response that omitted every controlled field only matches an empty plan.
	omitted := &customRoleResourceModel{
		Description:     types.StringValue(""),
		PolicyIds:       customRoleUnitStringSet(),
		DeniedPolicyIds: customRoleUnitStringSet(),
	}
	if customRoleMatchesPlan(plan, omitted) {
		t.Fatal("a response reporting nothing must not match a non-empty plan")
	}
	empty := &customRoleResourceModel{
		Description:     types.StringValue(""),
		PolicyIds:       customRoleUnitStringSet(),
		DeniedPolicyIds: customRoleUnitStringSet(),
	}
	if !customRoleMatchesPlan(empty, omitted) {
		t.Fatal("an empty plan must match a response that reports nothing")
	}
	if customRoleMatchesPlan(nil, matching) || customRoleMatchesPlan(plan, nil) {
		t.Fatal("a nil operand must never match")
	}
}

func TestUnitRealtimeComputeCustomRoleNotFound(t *testing.T) {
	for _, code := range []string{"990301", "ResourceNotFound", "CustomRole.NotExist", "404"} {
		if !customRoleNotFoundCode(code) {
			t.Fatalf("%q should be recognized as not found", code)
		}
	}
	for _, code := range []string{"", "InvalidParameter", "Forbidden.RAM"} {
		if customRoleNotFoundCode(code) {
			t.Fatalf("%q should not be recognized as not found", code)
		}
	}
	notFound := tea.NewSDKError(map[string]interface{}{"statusCode": 404, "code": "NotFound", "message": "missing"})
	if !customRoleIsNotFound(notFound) {
		t.Fatal("an HTTP 404 SDK error must be recognized as not found")
	}
	businessNotFound := tea.NewSDKError(map[string]interface{}{
		"code":    "",
		"message": nil,
		"data": map[string]interface{}{
			"success":      false,
			"errorCode":    "990301",
			"errorMessage": "role not found",
		},
	})
	if !customRoleIsNotFound(businessNotFound) {
		t.Fatal("a business not-found code carried in the response body must be recognized")
	}
	if customRoleIsNotFound(fmt.Errorf("plain failure")) {
		t.Fatal("an unrelated error must not be recognized as not found")
	}
	sentinelCode := tea.NewSDKError(map[string]interface{}{
		"code":    "<nil>",
		"message": tea.ToString(nil),
		"data": map[string]interface{}{
			"success":      false,
			"errorCode":    "990301",
			"errorMessage": "role not found",
		},
	})
	if !customRoleIsNotFound(sentinelCode) {
		t.Fatal("a formatter sentinel code must not hide the business not-found code in the response body")
	}
}

func TestUnitRealtimeComputeCustomRoleCreateResultUncertain(t *testing.T) {
	if !customRoleCreateResultUncertain(context.Canceled) {
		t.Fatal("cancellation must be uncertain")
	}
	if !customRoleCreateResultUncertain(context.DeadlineExceeded) {
		t.Fatal("a deadline must be uncertain")
	}
	server := tea.NewSDKError(map[string]interface{}{"statusCode": 500, "code": "InternalError", "message": "boom"})
	if !customRoleCreateResultUncertain(server) {
		t.Fatal("a 5xx answer must be uncertain")
	}
	if !customRoleCreateResultUncertain(&json.SyntaxError{}) {
		t.Fatal("an undecodable success body must be uncertain")
	}
	if !customRoleCreateResultUncertain(&json.UnmarshalTypeError{}) {
		t.Fatal("a body with an unexpected shape must be uncertain")
	}
	client := tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidParameter", "message": "bad"})
	if customRoleCreateResultUncertain(client) {
		t.Fatal("a 4xx answer must not be uncertain")
	}
	if customRoleCreateResultUncertain(errors.New("plain failure")) {
		t.Fatal("an unrelated error must not be uncertain")
	}
}

func TestUnitRealtimeComputeCustomRoleBodies(t *testing.T) {
	plan := customRoleResourceModel{
		RoleName:        types.StringValue("developer-role"),
		Description:     types.StringValue("custom role"),
		PolicyIds:       customRoleUnitStringSet("p1", "p2"),
		DeniedPolicyIds: customRoleUnitStringSet("p3"),
	}
	createBody, err := customRoleCreateBody(plan)
	if err != nil {
		t.Fatalf("create body failed: %s", err)
	}
	if createBody["roleName"] != "developer-role" || createBody["description"] != "custom role" ||
		!customRoleSameStringSet(createBody["policyIds"].([]string), []string{"p1", "p2"}) ||
		!customRoleSameStringSet(createBody["deniedPolicyIds"].([]string), []string{"p3"}) {
		t.Fatalf("unexpected create body %v", createBody)
	}
	updateBody, err := customRoleUpdateBody(plan)
	if err != nil {
		t.Fatalf("update body failed: %s", err)
	}
	if updateBody["description"] != "custom role" ||
		!customRoleSameStringSet(updateBody["policyIds"].([]string), []string{"p1", "p2"}) ||
		!customRoleSameStringSet(updateBody["deniedPolicyIds"].([]string), []string{"p3"}) {
		t.Fatalf("unexpected update body %v", updateBody)
	}
	cleared := plan
	cleared.Description = types.StringValue("")
	cleared.PolicyIds = customRoleUnitStringSet("p1")
	cleared.DeniedPolicyIds = customRoleUnitStringSet()
	updateBody, err = customRoleUpdateBody(cleared)
	if err != nil {
		t.Fatalf("cleared update body failed: %s", err)
	}
	if updateBody["description"] != "" ||
		!customRoleSameStringSet(updateBody["policyIds"].([]string), []string{"p1"}) ||
		len(updateBody["deniedPolicyIds"].([]string)) != 0 {
		t.Fatalf("clearing must send the empty values, got %v", updateBody)
	}
}

func TestUnitRealtimeComputeCustomRoleResponseRoleID(t *testing.T) {
	response := map[string]interface{}{
		"success": true,
		"data":    map[string]interface{}{"roleId": "role-1"},
	}
	roleID, err := customRoleResponseRoleID(response)
	if err != nil || roleID != "role-1" {
		t.Fatalf("unexpected role id %q err=%v", roleID, err)
	}
	if _, err := customRoleResponseRoleID(map[string]interface{}{"success": true}); err == nil {
		t.Fatal("a response without data must be an error")
	}
	if _, err := customRoleResponseRoleID(map[string]interface{}{"success": true, "data": map[string]interface{}{}}); err == nil {
		t.Fatal("a response without roleId must be an error")
	}
	if _, err := customRoleResponseRoleID(map[string]interface{}{"success": true, "data": map[string]interface{}{"roleId": "../role"}}); err == nil {
		t.Fatal("a roleId that is not a safe path segment must be an error")
	}
}

// customRoleFakeGateway drives the create's identity decisions without a transport. List responses
// are served per call in order: the first list is the pre-create existence check, later ones are
// the recovery lookups, so a test can reproduce the race where a foreign role appears under the
// name only after this request's POST already failed. The last configured list repeats forever.
type customRoleFakeGateway struct {
	postCalls     int
	postErr       error
	postResponse  map[string]interface{}
	listCalls     int
	lists         [][]map[string]interface{}
	describeCalls int
	describeErr   error
}

func (f *customRoleFakeGateway) transport() customRoleTransport {
	return customRoleTransport{
		post: func(apiProductCode, apiVersion, pathName string, query, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
			f.postCalls++
			if f.postErr != nil {
				return nil, f.postErr
			}
			return f.postResponse, nil
		},
		put: func(apiProductCode, apiVersion, pathName string, query, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
			return nil, fmt.Errorf("unexpected RoaPut call to %s", pathName)
		},
		delete: func(apiProductCode, apiVersion, pathName string, query, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
			return nil, fmt.Errorf("unexpected RoaDelete call to %s", pathName)
		},
		get: func(apiProductCode, apiVersion, pathName string, query, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
			// DescribeCustomRole reads the role detail path; ListCustomRoles reads the collection path.
			if strings.HasSuffix(pathName, "/full") {
				f.describeCalls++
				if f.describeErr != nil {
					return nil, f.describeErr
				}
				return nil, fmt.Errorf("unexpected describe of %s", pathName)
			}
			roles := f.lists[len(f.lists)-1]
			if f.listCalls < len(f.lists) {
				roles = f.lists[f.listCalls]
			}
			f.listCalls++
			rows := make([]interface{}, 0, len(roles))
			for _, role := range roles {
				rows = append(rows, role)
			}
			return map[string]interface{}{"data": rows}, nil
		},
	}
}

func customRoleUnitDiagnosticsText(diags diag.Diagnostics) string {
	parts := make([]string, 0, 2*len(diags))
	for _, diagnostic := range diags {
		parts = append(parts, diagnostic.Summary(), diagnostic.Detail())
	}
	return strings.Join(parts, "\n")
}

func customRoleUnitCreatePlan() customRoleResourceModel {
	return customRoleResourceModel{
		Workspace:       types.StringValue("vvp-123"),
		Namespace:       types.StringValue("default-namespace"),
		RoleName:        types.StringValue("developer-role"),
		Description:     types.StringValue("custom role"),
		PolicyIds:       customRoleUnitStringSet("p1"),
		DeniedPolicyIds: customRoleUnitStringSet(),
	}
}

func customRoleUnitForeignRole() map[string]interface{} {
	return map[string]interface{}{"roleId": "role-foreign", "roleName": "developer-role"}
}

func customRoleUnitServer500() error {
	return tea.NewSDKError(map[string]interface{}{"statusCode": 500, "code": "InternalError", "message": "boom"})
}

// The public create failure contract: Create writes state exactly when customRoleCreateRole
// returns a model, so a nil model is "nothing was written to state". The scenario below is the
// reviewed race: the pre-create list is empty, this request's POST fails uncertainly, and a role
// under the same name then appears in the list. That role may belong to a concurrent request, so
// it must be reported as a candidate for the user to verify and import, never adopted.
func TestUnitRealtimeComputeCustomRoleCreateUncertainDoesNotAdoptForeignRole(t *testing.T) {
	plan := customRoleUnitCreatePlan()
	gateway := &customRoleFakeGateway{
		postErr: customRoleUnitServer500(),
		lists:   [][]map[string]interface{}{{}, {customRoleUnitForeignRole()}},
	}
	model, diags := customRoleCreateRole(context.Background(), gateway.transport(), plan, 2*time.Second)
	if model != nil {
		t.Fatalf("an uncertain create must not return a trackable model, got id %q", model.Id.ValueString())
	}
	if !diags.HasError() {
		t.Fatal("an uncertain create must report an error")
	}
	text := customRoleUnitDiagnosticsText(diags)
	for _, want := range []string{
		"role-foreign",
		"terraform import alicloud_realtime_compute_custom_role",
		"vvp-123:default-namespace:role-foreign",
		"was not written to Terraform state",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the reported candidate must include %q, got:\n%s", want, text)
		}
	}
	if gateway.postCalls != 1 {
		t.Fatalf("the create POST must run exactly once, got %d", gateway.postCalls)
	}
	if gateway.listCalls != 2 {
		t.Fatalf("the pre-create check and the recovery lookup are the two list calls, got %d", gateway.listCalls)
	}
}

// The uncertain create with no role under the name at all: nothing to report as a candidate, and
// still nothing to write to state.
func TestUnitRealtimeComputeCustomRoleCreateUncertainWithoutCandidate(t *testing.T) {
	plan := customRoleUnitCreatePlan()
	gateway := &customRoleFakeGateway{
		postErr: customRoleUnitServer500(),
		lists:   [][]map[string]interface{}{{}},
	}
	model, diags := customRoleCreateRole(context.Background(), gateway.transport(), plan, 2*time.Second)
	if model != nil {
		t.Fatalf("a failed create must not return a trackable model, got id %q", model.Id.ValueString())
	}
	if !diags.HasError() {
		t.Fatal("a failed create must report an error")
	}
	text := customRoleUnitDiagnosticsText(diags)
	if strings.Contains(text, "role-foreign") {
		t.Fatalf("no candidate exists in this scenario, got:\n%s", text)
	}
}

// A 2xx answer whose body cannot be read is equally uncertain: a foreign role found by name
// afterwards is a candidate to verify and import, not an identity to write to state.
func TestUnitRealtimeComputeCustomRoleCreateUnreadableResponseDoesNotAdoptForeignRole(t *testing.T) {
	plan := customRoleUnitCreatePlan()
	gateway := &customRoleFakeGateway{
		postResponse: map[string]interface{}{"success": true},
		lists:        [][]map[string]interface{}{{}, {customRoleUnitForeignRole()}},
	}
	model, diags := customRoleCreateRole(context.Background(), gateway.transport(), plan, 2*time.Second)
	if model != nil {
		t.Fatalf("an unreadable create response must not return a trackable model, got id %q", model.Id.ValueString())
	}
	if !diags.HasError() {
		t.Fatal("an unreadable create response must report an error")
	}
	text := customRoleUnitDiagnosticsText(diags)
	for _, want := range []string{
		"role-foreign",
		"terraform import alicloud_realtime_compute_custom_role",
		"was not written to Terraform state",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the reported candidate must include %q, got:\n%s", want, text)
		}
	}
}

// The protected path: once the create answer itself reports the roleId, that identity is this
// request's own and must survive a failed visibility wait — the returned model is what Create
// writes to state, so the role stays managed and a later refresh can find it.
func TestUnitRealtimeComputeCustomRoleCreateKeepsTrustedIdentityOnWaitFailure(t *testing.T) {
	plan := customRoleUnitCreatePlan()
	gateway := &customRoleFakeGateway{
		postResponse: map[string]interface{}{"success": true, "data": map[string]interface{}{"roleId": "role-own"}},
		lists:        [][]map[string]interface{}{{}},
		// The role never becomes visible: describe keeps answering the business not-found code.
		describeErr: tea.NewSDKError(map[string]interface{}{
			"code":    "",
			"message": nil,
			"data": map[string]interface{}{
				"success":      false,
				"errorCode":    "990301",
				"errorMessage": "role not found",
			},
		}),
	}
	model, diags := customRoleCreateRole(context.Background(), gateway.transport(), plan, 400*time.Millisecond)
	if model == nil {
		t.Fatal("a create with a trusted identity must keep the identity even when the wait fails")
	}
	if model.Id.ValueString() != "vvp-123:default-namespace:role-own" || model.RoleId.ValueString() != "role-own" {
		t.Fatalf("the tracked identity must be the create answer's own, got id %q role %q", model.Id.ValueString(), model.RoleId.ValueString())
	}
	if !diags.HasError() {
		t.Fatal("a failed visibility wait must still report an error")
	}
}
