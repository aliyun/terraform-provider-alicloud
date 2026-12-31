package bastionhost

// White-box unit tests for the alicloud_bastionhost_policy abandoned-create
// reporting. The tests call the unexported helpers
// policyCreateOutcomeUnobservable, policySelectAbandonedCreateCandidates and
// policyAbandonedCreateDetail, so they live in the internal package
// bastionhost test binary — the resource_policy_unit complement of the
// external package bastionhost_test companion, per
// scripts/ci/provider-layout.md. They are plain table-driven tests without
// cloud credentials: the errors are the same concrete types the legacy RpcPost
// path surfaces (*tea.SDKError from formatError, *sdkerrors.ServerError /
// *sdkerrors.ClientError from the SDK, and the context/transport errors
// helper.RetryWithPolicy hands through when it abandons an in-flight request).
// The second half of this file drives the public Framework Create entry point
// against an in-process bastionhost RPC fixture for the confirmed-ID create
// branches, without a cloud account.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	config "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	fwpath "github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	fwvalidator "github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestUnitAliCloudBastionhostPolicyCreateOutcomeUnobservable pins which create
// failures may enter the abandoned-create reconciliation. A rejection the
// server answered — PolicyAlreadyExists, InvalidParameter, a permission
// denial, any structured business error, a wrapped transport refusal like
// connection refused — proves the create did not happen and must keep the
// plain error path; only an outcome the create never observed (a deadline, a
// cancellation, a dropped connection, a transport timeout) may reconcile,
// because the server may have committed the write anyway. The transport
// timeout case wraps os.ErrDeadlineExceeded, the real net.Error value the
// deadline path of the HTTP transport produces (Timeout() true).
func TestUnitAliCloudBastionhostPolicyCreateOutcomeUnobservable(t *testing.T) {
	// The legacy RpcPost path hands an undecodable body (a 502 HTML error
	// page, or a body whose types do not fit the response struct) up as a
	// bare JSON decode error: the request reached the server, the verdict
	// did not come back, so the outcome is unobservable — the finding F-05
	// case. Both errors are produced by real json.Unmarshal calls, the same
	// concrete values the decoder returns (*json.SyntaxError's message field
	// is unexported, so a literal cannot build one).
	var htmlDecodeTarget map[string]interface{}
	htmlDecodeErr := json.Unmarshal([]byte("<html>502 Bad Gateway</html>"), &htmlDecodeTarget)
	var typedDecodeTarget struct{ Priority int }
	typeDecodeErr := json.Unmarshal([]byte(`{"Priority":"five"}`), &typedDecodeTarget)
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"PolicyAlreadyExists rejection", &tea.SDKError{Code: tea.String("PolicyAlreadyExists"), Message: tea.String("the policy already exists"), StatusCode: tea.Int(400)}, false},
		{"InvalidParameter rejection", &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("invalid parameter"), StatusCode: tea.Int(400)}, false},
		{"Forbidden rejection", &tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("access denied"), StatusCode: tea.Int(403)}, false},
		{"generic 4xx business rejection", &tea.SDKError{Code: tea.String("SomeOtherCode"), Message: tea.String("rejected"), StatusCode: tea.Int(404)}, false},
		{"server 5xx answer", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("internal error"), StatusCode: tea.Int(500)}, false},
		{"legacy ServerError rejection", sdkerrors.NewServerError(400, `{"Code":"PolicyAlreadyExists","Message":"the policy already exists"}`, ""), false},
		{"legacy ServerError forbidden", sdkerrors.NewServerError(403, `{"Code":"Forbidden","Message":"access denied"}`, ""), false},
		{"plain error", errors.New("something terminal"), false},
		{"wrapped plain error", fmt.Errorf("calling CreatePolicy: %w", errors.New("InvalidParameter")), false},
		{"connection refused (request never sent)", &url.Error{Op: "Post", URL: "https://yundun-bastionhost.aliyuncs.com", Err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}}, false},
		{"EOF", io.EOF, true},
		{"unexpected EOF", io.ErrUnexpectedEOF, true},
		{"EOF behind url.Error", &url.Error{Op: "Post", URL: "https://yundun-bastionhost.aliyuncs.com", Err: io.EOF}, true},
		{"connection reset behind url.Error", &url.Error{Op: "Post", URL: "https://yundun-bastionhost.aliyuncs.com", Err: &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}}, true},
		{"deadline exceeded", context.DeadlineExceeded, true},
		{"deadline behind a wrapper", fmt.Errorf("abandoning the in-flight create: %w", context.DeadlineExceeded), true},
		{"context canceled", context.Canceled, true},
		{"transport timeout behind url.Error", &url.Error{Op: "Post", URL: "https://yundun-bastionhost.aliyuncs.com", Err: os.ErrDeadlineExceeded}, true},
		{"SDK client timeout", sdkerrors.NewClientError(sdkerrors.TimeoutErrorCode, "timeout", nil), true},
		{"SDK client timeout behind a wrapper", fmt.Errorf("calling CreatePolicy: %w", sdkerrors.NewClientError(sdkerrors.TimeoutErrorCode, "timeout", nil)), true},
		// The undecodable-body cases from the precomputed real decode errors
		// above: bare, wrapped, and the type-mismatch shape.
		{"undecodable response body (json.SyntaxError)", htmlDecodeErr, true},
		{"undecodable response body behind a wrapper", fmt.Errorf("calling CreatePolicy: %w", htmlDecodeErr), true},
		{"undecodable response body (json.UnmarshalTypeError)", typeDecodeErr, true},
	}
	for _, testCase := range testCases {
		if got := policyCreateOutcomeUnobservable(testCase.err); got != testCase.want {
			t.Errorf("case %q: policyCreateOutcomeUnobservable() = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}

// TestUnitAliCloudBastionhostPolicyReconcileContext pins that the
// abandoned-create reconciliation detaches its polling context from the
// lifecycle cancellation. A create abandoned by a Terraform cancellation
// (SIGINT) is the case the reconciliation exists for: the listing must still
// go out and record the identity, so a caller context that is already
// canceled must not cancel the derived one, while the values it carries are
// kept and the reconcile deadline bounds the window.
func TestUnitAliCloudBastionhostPolicyReconcileContext(t *testing.T) {
	testCases := []struct {
		name      string
		parent    context.Context
		wantValue string
	}{
		{"plain context", context.Background(), ""},
		{"canceled lifecycle context", func() context.Context {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx
		}(), ""},
		{"values survive the detachment", context.WithValue(context.Background(), unitTestReconcileKey{}, "policy-value"), "policy-value"},
	}
	for _, testCase := range testCases {
		reconcileCtx, cancel := policyReconcileContext(testCase.parent)
		if err := reconcileCtx.Err(); err != nil {
			t.Errorf("case %q: the derived reconcile context carries the parent's error %v; the reconciliation must survive a canceled caller", testCase.name, err)
		}
		if value, ok := reconcileCtx.Value(unitTestReconcileKey{}).(string); ok != (testCase.wantValue != "") || value != testCase.wantValue {
			t.Errorf("case %q: the derived context value = (%q, %v), want %q", testCase.name, value, ok, testCase.wantValue)
		}
		deadline, ok := reconcileCtx.Deadline()
		if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > policyReconcileTimeout {
			t.Errorf("case %q: the derived context deadline = (%v, %v); want a fresh positive deadline within policyReconcileTimeout", testCase.name, deadline, ok)
		}
		cancel()
		if err := reconcileCtx.Err(); err != context.Canceled {
			t.Errorf("case %q: after cancel() the derived context error = %v, want context.Canceled", testCase.name, err)
		}
	}
}

// unitTestReconcileKey is a private context key for the
// TestUnitAliCloudBastionhostPolicyReconcileContext value check.
type unitTestReconcileKey struct{}

// TestUnitAliCloudBastionhostPolicySelectAbandonedCreateCandidates pins what
// one same-name listing turns into report candidates. The decisive P0 case is
// that NO attribute decides candidacy: a policy that appeared while the
// create was in flight is a candidate with any comment, any priority and even
// an empty (API-defaulted) comment — two writers using the same template,
// both leaving the optional fields unset, produce identical values, so
// matching those values cannot prove whose create landed the policy. Only the
// identity range does: a policy the pre-create snapshot already held predates
// the create (the server refuses same-named creates, so the create cannot
// have landed while it exists) and is never a candidate, and that listing is
// terminal. An empty or unusable listing keeps the caller polling.
func TestUnitAliCloudBastionhostPolicySelectAbandonedCreateCandidates(t *testing.T) {
	listing := func(entries ...map[string]interface{}) []interface{} {
		policies := make([]interface{}, 0, len(entries))
		for _, entry := range entries {
			policies = append(policies, entry)
		}
		return policies
	}
	entry := func(id, name, comment string, priority interface{}) map[string]interface{} {
		return map[string]interface{}{
			"PolicyId":   id,
			"PolicyName": name,
			"Comment":    comment,
			"Priority":   priority,
		}
	}
	testCases := []struct {
		name         string
		policies     []interface{}
		preExisting  map[string]struct{}
		wantIds      []string
		wantComments []string
		wantDone     bool
	}{
		{"empty listing keeps polling", nil, map[string]struct{}{}, nil, nil, false},
		{"new policy carrying exactly the planned attributes is still only a candidate", listing(entry("p-new", "name", "the-plan", 5)), map[string]struct{}{}, []string{"p-new"}, []string{"the-plan"}, true},
		{"planned attributes as wire strings are a candidate", listing(entry("p-new", "name", "the-plan", "5")), map[string]struct{}{}, []string{"p-new"}, []string{"the-plan"}, true},
		{"foreign same-name policy with another comment is a candidate", listing(entry("p-foreign", "name", "another-source", 5)), map[string]struct{}{}, []string{"p-foreign"}, []string{"another-source"}, true},
		{"foreign same-name policy with another priority is a candidate", listing(entry("p-foreign", "name", "the-plan", 7)), map[string]struct{}{}, []string{"p-foreign"}, []string{"the-plan"}, true},
		{"omitted comment and default priority are a candidate", listing(entry("p-new", "name", "", 1)), map[string]struct{}{}, []string{"p-new"}, []string{""}, true},
		{"a priority that fails to convert is still a candidate", listing(entry("p-new", "name", "the-plan", true)), map[string]struct{}{}, []string{"p-new"}, []string{"the-plan"}, true},
		{"two new same-name policies are both candidates", listing(entry("p-mine", "name", "the-plan", 5), entry("p-theirs", "name", "the-plan", 5)), map[string]struct{}{}, []string{"p-mine", "p-theirs"}, []string{"the-plan", "the-plan"}, true},
		{"pre-existing policy is never a candidate", listing(entry("p-existing", "name", "the-plan", 5)), map[string]struct{}{"p-existing": {}}, nil, nil, true},
		{"snapshot with other ids still reports the new one", listing(entry("p-new", "name", "the-plan", 5)), map[string]struct{}{"p-other": {}}, []string{"p-new"}, []string{"the-plan"}, true},
		{"entry under another name is skipped even with a fuzzy filter", listing(entry("p-other", "name-suffix", "the-plan", 5)), map[string]struct{}{}, nil, nil, false},
		{"entry without a policy id is unusable", listing(map[string]interface{}{"PolicyName": "name", "Comment": "the-plan", "Priority": 5}), map[string]struct{}{}, nil, nil, false},
		{"non-object entry is unusable", []interface{}{"not-a-policy"}, map[string]struct{}{}, nil, nil, false},
	}
	for _, testCase := range testCases {
		gotCandidates, gotDone := policySelectAbandonedCreateCandidates(testCase.policies, testCase.preExisting, "name")
		gotIds := make([]string, 0, len(gotCandidates))
		gotComments := make([]string, 0, len(gotCandidates))
		for _, candidate := range gotCandidates {
			gotIds = append(gotIds, candidate.policyId)
			gotComments = append(gotComments, candidate.comment)
		}
		if gotDone != testCase.wantDone || fmt.Sprint(gotIds) != fmt.Sprint(testCase.wantIds) || fmt.Sprint(gotComments) != fmt.Sprint(testCase.wantComments) {
			t.Errorf("case %q: policySelectAbandonedCreateCandidates() = (%v, %v, %v), want (%v, %v, %v)", testCase.name, gotIds, gotComments, gotDone, testCase.wantIds, testCase.wantComments, testCase.wantDone)
		}
	}
}

// TestUnitAliCloudBastionhostPolicyAbandonedCreateDetail pins the guidance the
// abandoned-create report appends to the create's error: it names the
// candidates as composite IDs with the attributes an operator needs to verify
// them, states explicitly that no ID was written to the state, and gives both
// recovery routes — the terraform import of this create's landing and the
// warning that a rerun cannot create the policy again while a same-named one
// exists.
func TestUnitAliCloudBastionhostPolicyAbandonedCreateDetail(t *testing.T) {
	detail := policyAbandonedCreateDetail("inst-1", []policyAbandonedCreateCandidate{
		{policyId: "p-mine", comment: "the-plan", priority: 5},
		{policyId: "p-theirs", comment: "another-source", priority: "7"},
	})
	for _, want := range []string{
		"inst-1:p-mine (comment \"the-plan\", priority 5)",
		"inst-1:p-theirs (comment \"another-source\", priority 7)",
		"no policy ID was written to the state",
		"Matching name, comment or priority does not establish ownership",
		"terraform import alicloud_bastionhost_policy.<name> inst-1:<policy-id>",
		"verify these candidates",
		"if it is another writer's, leave it alone",
	} {
		if !strings.Contains(detail, want) {
			t.Errorf("policyAbandonedCreateDetail() detail = %q, want it to contain %q", detail, want)
		}
	}
}

// TestUnitAliCloudBastionhostPolicyIsNotFound pins which errors prove the
// policy itself no longer exists. Only dedicated signals count: the sentinel
// policyDescribeOnce wraps around a classified answer, and an API error whose
// code is exactly PolicyNotFound. Everything else — a 403 carrying a
// "not found" message, a 400 whose message matches the NotFound regex, a
// generic 404 with another code (a missing project), object-level codes an
// expired instance answers with, a code name embedded in a wrapper's text —
// must stay an error: misreading one as not-found would silently drop the
// state on Read or report a delete done that never ran.
func TestUnitAliCloudBastionhostPolicyIsNotFound(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"dedicated PolicyNotFound code", &tea.SDKError{Code: tea.String("PolicyNotFound"), Message: tea.String("the specified policy is not found"), StatusCode: tea.Int(404)}, true},
		{"dedicated code behind a wrapper", fmt.Errorf("calling GetPolicy: %w", &tea.SDKError{Code: tea.String("PolicyNotFound")}), true},
		{"sentinel wrap of a classified answer", fmt.Errorf("the policy i:p does not exist: %w", errPolicyNotFound), true},
		{"legacy ServerError PolicyNotFound", sdkerrors.NewServerError(404, `{"Code":"PolicyNotFound","Message":"not found"}`, ""), true},
		{"403 with a not-found message", &tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("the user is not found"), StatusCode: tea.Int(403)}, false},
		{"400 whose message matches the NotFound regex", &tea.SDKError{Code: tea.String("SomeError"), Message: tea.String("the resource is NotFound"), StatusCode: tea.Int(400)}, false},
		{"generic 404 with a project code", &tea.SDKError{Code: tea.String("PROJECT_NOT_FOUND"), Message: tea.String("the project is not found"), StatusCode: tea.Int(404)}, false},
		{"object-level code", &tea.SDKError{Code: tea.String("OBJECT_NOT_FOUND"), StatusCode: tea.Int(404)}, false},
		{"object-level code in the data payload", &tea.SDKError{Code: tea.String("SomeError"), Data: tea.String(`{"Code":"OBJECT_NOT_FOUND"}`), StatusCode: tea.Int(404)}, false},
		{"expired-instance code", &tea.SDKError{Code: tea.String("Commodity.BizError.InvalidStatus"), StatusCode: tea.Int(400)}, false},
		{"legacy ServerError whose message mentions PolicyNotFound", sdkerrors.NewServerError(400, `{"Code":"Other","Message":"a PolicyNotFound happened"}`, ""), false},
		{"plain error mentioning not found", errors.New("the policy was not found"), false},
	}
	for _, testCase := range testCases {
		if got := policyIsNotFound(testCase.err); got != testCase.want {
			t.Errorf("case %q: policyIsNotFound() = %v, want %v", testCase.name, got, testCase.want)
		}
		if got := IsPolicyNotFound(testCase.err); got != testCase.want {
			t.Errorf("case %q: IsPolicyNotFound() = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}

// TestUnitAliCloudBastionhostPolicyReadBackPolicy pins the not-found split of
// the read-back poll: the create read-back retries a not-found GetPolicy
// (eventual consistency between the accepted write and the readable policy),
// while the update read-back must not — a modified policy that answers
// not-found is gone, and retrying it would only poll to the update timeout
// and bury the real cause behind a deadline error.
func TestUnitAliCloudBastionhostPolicyReadBackPolicy(t *testing.T) {
	notFound := fmt.Errorf("the policy i:p does not exist: %w", errPolicyNotFound)
	other := errors.New("a terminal GetPolicy failure")

	createPolicy := policyReadBackPolicy(true)
	if createPolicy.ExtraRetryable == nil || !createPolicy.ExtraRetryable(notFound) {
		t.Errorf("policyReadBackPolicy(true).ExtraRetryable must retry a not-found GetPolicy: eventual consistency keeps the create read-back polling")
	}
	if createPolicy.ExtraRetryable(other) {
		t.Errorf("policyReadBackPolicy(true).ExtraRetryable must not retry an ordinary GetPolicy failure")
	}

	updatePolicy := policyReadBackPolicy(false)
	if updatePolicy.ExtraRetryable != nil && updatePolicy.ExtraRetryable(notFound) {
		t.Errorf("policyReadBackPolicy(false).ExtraRetryable must not retry a not-found GetPolicy: the modified policy is gone and the read-back must fail fast")
	}
}

// Hermetic wire regressions for the alicloud_bastionhost_policy Create error
// paths the P0 ownership review (#267965399) added: the create whose failed
// call still answered a usable body (the PolicyId a rejection body carries is
// NOT adopted — the create did not succeed, so nothing proves that ID is this
// request's own), the read-back failure and response-mapping failure after a
// confirmed create (the ID a SUCCESSFUL create returned persists before the
// error, tainting the resource instead of losing it), the read-back deadline,
// and the create deadline against a pre-existing same-name policy (a
// candidate the snapshot already held is never reported, let alone adopted).
// The fixtures below drive the public Framework Create entry point against an
// in-process bastionhost RPC fixture, the same credential-free shape the
// sibling rds unit tests use, so no cloud account is involved.

// policyUnitFixture records the RPC forms the resource sent to the in-process
// endpoint.
type policyUnitFixture struct {
	t     *testing.T
	forms []url.Values
}

func (f *policyUnitFixture) count(action string) int {
	count := 0
	for _, form := range f.forms {
		if form.Get("Action") == action {
			count++
		}
	}
	return count
}

// policyUnitClient starts an RPC fixture and returns a client whose
// Yundun-bastionhost endpoint is the fixture. The product key of the legacy
// RPC endpoint cache is the lowercased snake form of the product code, so the
// fixture host is registered under "yundun_bastionhost".
func policyUnitClient(t *testing.T, handler func(form url.Values) (int, interface{})) (*tfclient.AliyunClient, *policyUnitFixture) {
	t.Helper()
	fixture := &policyUnitFixture{t: t}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the request form: %v", err)
			return
		}
		fixture.forms = append(fixture.forms, r.Form)
		status, body := handler(r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Errorf("encoding the response: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("yundun_bastionhost", endpoint)
	return client, fixture
}

// policyUnitResource builds the policy resource with the fixture client
// injected through the Framework Configure entry point.
func policyUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewPolicyResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

// policyUnitResourceSchema derives the resource's fwschema.Schema and the
// plan object's tftypes type.
func policyUnitResourceSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var resp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T, want tftypes.Object", resp.Schema.Type().TerraformType(ctx))
	}
	return resp.Schema, objectType
}

// policyUnitValue builds an object value of the plan type with every
// attribute null except the overrides.
func policyUnitValue(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

// policyUnitTimeouts builds the timeouts block value with the create timeout
// overridden; the other timeouts stay at the resource defaults.
func policyUnitTimeouts(objectType tftypes.Object, create string) tftypes.Value {
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		return tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil)
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name := range timeoutsType.AttributeTypes {
		duration := "5m"
		if name == "create" {
			duration = create
		}
		values[name] = tftypes.NewValue(tftypes.String, duration)
	}
	return tftypes.NewValue(timeoutsType, values)
}

// policyUnitPlan builds the create plan of the wire regressions: only the
// required attributes are set, the Optional+Computed ones (comment, priority,
// project_id) stay null — the both-omitted writer shape of the two-writer
// regression, whose values are indistinguishable from another writer's.
func policyUnitPlan(objectType tftypes.Object, createTimeout string) tftypes.Value {
	return policyUnitValue(objectType, map[string]tftypes.Value{
		"instance_id": tftypes.NewValue(tftypes.String, "inst-1"),
		"policy_name": tftypes.NewValue(tftypes.String, "policy-unit-name"),
		"timeouts":    policyUnitTimeouts(objectType, createTimeout),
	})
}

// policyUnitCreate runs the resource's Create against the fixture with the
// given plan and returns its response for the assertions.
func policyUnitCreate(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, objectType tftypes.Object, createTimeout string) *fwresource.CreateResponse {
	t.Helper()
	planValue := policyUnitPlan(objectType, createTimeout)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	return resp
}

// policyUnitStateString reads a string attribute of the create response's
// state, empty when it is null or unknown.
func policyUnitStateString(t *testing.T, state tfsdk.State, name string) string {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), fwpath.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

// policyUnitErrorText renders the create response's error diagnostics.
func policyUnitErrorText(t *testing.T, resp *fwresource.CreateResponse) string {
	t.Helper()
	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create returned no error diagnostics: %v", resp.Diagnostics)
	}
	return fmt.Sprint(resp.Diagnostics)
}

// policyUnitListBody renders one ListPolicies answer of the wire regressions.
func policyUnitListBody(policies ...map[string]interface{}) map[string]interface{} {
	entries := make([]interface{}, 0, len(policies))
	for _, policy := range policies {
		entries = append(entries, policy)
	}
	return map[string]interface{}{
		"RequestId":  "request-id",
		"Policies":   entries,
		"TotalCount": len(entries),
	}
}

// policyUnitPolicy renders one ListPolicies entry.
func policyUnitPolicy(id, name, comment string, priority interface{}) map[string]interface{} {
	return map[string]interface{}{
		"PolicyId":   id,
		"PolicyName": name,
		"Comment":    comment,
		"Priority":   priority,
	}
}

// TestUnitAliCloudBastionhostPolicyCreateRejectionWithPolicyIdNotAdopted pins
// the F-13 rule of the P0 ownership review (#267965399): a CreatePolicy whose
// 2xx answer carries a business code alongside a PolicyId — formatError turns
// the answer into an SDKError while the decoded response map is still
// returned to the caller — FAILED, and a failed create must not adopt the ID
// its rejection body happens to carry. Nothing proves that ID names a policy
// this very request created: the server refused the write, so the ID may echo
// an existing, possibly another writer's policy, and persisting it would
// taint the resource so a replacement apply deletes that foreign policy. The
// state stays empty (the next apply retries the create), the plain create
// error is reported without the abandoned-create guidance (the server
// answered, so the outcome is observable and there is nothing to reconcile),
// and the foreign ID is never written.
func TestUnitAliCloudBastionhostPolicyCreateRejectionWithPolicyIdNotAdopted(t *testing.T) {
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ListPolicies":
			return http.StatusOK, policyUnitListBody()
		case "CreatePolicy":
			// The 2xx answer whose business code fails the call while its body
			// still carries a PolicyId — the shape the F-13 review produced: a
			// foreign ID riding along a rejection.
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-a",
				"Code":      "OperationDenied",
				"Message":   "the policy quota of the instance is exhausted",
				"PolicyId":  "17",
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)
	resp := policyUnitCreate(t, r, resourceSchema, objectType, "5m")

	errorText := policyUnitErrorText(t, resp)
	if got := policyUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("state id = %q, want no ID persisted: a failed create must not adopt the PolicyId its rejection body carries", got)
	}
	if !strings.Contains(errorText, "CreatePolicy") {
		t.Errorf("the create error must report the CreatePolicy failure: %s", errorText)
	}
	if !strings.Contains(errorText, "OperationDenied") {
		t.Errorf("the create error must carry the rejection's own code: %s", errorText)
	}
	if strings.Contains(errorText, "no policy ID was written to the state") {
		t.Errorf("a create the server answered must not run the abandoned-create guidance: %s", errorText)
	}
	// The non-idempotent write policy never replays a rejected create.
	if got := fixture.count("CreatePolicy"); got != 1 {
		t.Errorf("CreatePolicy was sent %d times, want a single attempt for a non-idempotent write", got)
	}
}

// TestUnitAliCloudBastionhostPolicyCreateReadBackFailureKeepsId pins the
// read-back branch after a confirmed create: the PolicyId was returned by the
// CreatePolicy call, so a GetPolicy that fails terminally (here a 403 the
// read-back policy classifies as non-retryable) persists the ID into the state
// before reporting the read-back error — the failed create taints the
// resource instead of losing it, and the next apply replaces it rather than
// orphaning the server-side policy.
func TestUnitAliCloudBastionhostPolicyCreateReadBackFailureKeepsId(t *testing.T) {
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ListPolicies":
			return http.StatusOK, policyUnitListBody()
		case "CreatePolicy":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-b",
				"PolicyId":  "18",
			}
		case "GetPolicy":
			// A terminal read-back failure that is neither a not-found (which
			// would keep polling as eventual consistency) nor a throttling.
			return http.StatusForbidden, map[string]interface{}{
				"RequestId": "req-g",
				"Code":      "Forbidden",
				"Message":   "access denied",
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)
	resp := policyUnitCreate(t, r, resourceSchema, objectType, "5m")

	errorText := policyUnitErrorText(t, resp)
	if got := policyUnitStateString(t, resp.State, "id"); got != "inst-1:18" {
		t.Fatalf("state id = %q, want the confirmed PolicyId persisted as inst-1:18 before the read-back error", got)
	}
	if !strings.Contains(errorText, "reading back the new policy via GetPolicy") {
		t.Errorf("the create error must report the read-back failure: %s", errorText)
	}
	if !strings.Contains(errorText, "access denied") {
		t.Errorf("the create error must carry the GetPolicy failure's own message: %s", errorText)
	}
	if got := fixture.count("CreatePolicy"); got != 1 {
		t.Errorf("CreatePolicy was sent %d times, want a single attempt for a non-idempotent write", got)
	}
}

// TestUnitAliCloudBastionhostPolicyCreateReadBackMappingFailureKeepsId pins
// the response-mapping branch: the create was confirmed, the read-back
// succeeded, but the Policy object the GetPolicy answer carries is unusable
// (no PolicyId inside the object). The confirmed ID is persisted before the
// mapping error for the same taint-not-lose reason.
func TestUnitAliCloudBastionhostPolicyCreateReadBackMappingFailureKeepsId(t *testing.T) {
	client, _ := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ListPolicies":
			return http.StatusOK, policyUnitListBody()
		case "CreatePolicy":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-c",
				"PolicyId":  "19",
			}
		case "GetPolicy":
			// A readable Policy object whose own PolicyId is missing.
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-g",
				"Policy": map[string]interface{}{
					"PolicyName": "policy-unit-name",
					"Comment":    "",
					"Priority":   1,
				},
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)
	resp := policyUnitCreate(t, r, resourceSchema, objectType, "5m")

	errorText := policyUnitErrorText(t, resp)
	if got := policyUnitStateString(t, resp.State, "id"); got != "inst-1:19" {
		t.Fatalf("state id = %q, want the confirmed PolicyId persisted as inst-1:19 before the mapping error", got)
	}
	if !strings.Contains(errorText, "mapping the GetPolicy response") {
		t.Errorf("the create error must report the mapping failure: %s", errorText)
	}
	if !strings.Contains(errorText, "without a PolicyId") {
		t.Errorf("the create error must name the unusable Policy object: %s", errorText)
	}
}

// TestUnitAliCloudBastionhostPolicyCreateReadBackDeadlineKeepsId pins the
// read-back deadline variant: a confirmed create whose policy never becomes
// readable (the fixture answers the dedicated PolicyNotFound code, which the
// create read-back keeps polling as eventual consistency) polls until the
// create timeout and fails with the deadline — the confirmed ID stays
// persisted, so the taint survives even the timeout.
func TestUnitAliCloudBastionhostPolicyCreateReadBackDeadlineKeepsId(t *testing.T) {
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ListPolicies":
			return http.StatusOK, policyUnitListBody()
		case "CreatePolicy":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-d",
				"PolicyId":  "20",
			}
		case "GetPolicy":
			// The dedicated not-found code: a pending condition of the create
			// read-back, not a terminal one, so the poll continues to the
			// deadline instead of failing the create on the first answer.
			return http.StatusNotFound, map[string]interface{}{
				"RequestId": "req-g",
				"Code":      "PolicyNotFound",
				"Message":   "the specified policy is not found",
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)
	// 4s lets the read-back run its first backoff (3s) and re-poll before the
	// deadline, so the not-found is actually retried rather than failing the
	// create on the first answer.
	resp := policyUnitCreate(t, r, resourceSchema, objectType, "4s")

	errorText := policyUnitErrorText(t, resp)
	if got := policyUnitStateString(t, resp.State, "id"); got != "inst-1:20" {
		t.Fatalf("state id = %q, want the confirmed PolicyId persisted as inst-1:20 across the read-back deadline", got)
	}
	if !strings.Contains(errorText, "reading back the new policy via GetPolicy") {
		t.Errorf("the create error must report the read-back failure: %s", errorText)
	}
	if !strings.Contains(errorText, "context deadline exceeded") {
		t.Errorf("the create error must report the create timeout as the read-back's cause: %s", errorText)
	}
	if got := fixture.count("GetPolicy"); got < 2 {
		t.Errorf("GetPolicy was sent %d times, want the not-found pending to be polled at least twice before the deadline", got)
	}
}

// TestUnitAliCloudBastionhostPolicyCreateDeadlinePreExistingNotReported pins
// the QA-requested short-timeout regression against a pre-existing same-name
// policy: a create whose in-flight call is abandoned by a very short create
// timeout (the unobservable outcome) must not report — let alone adopt — the
// policy the pre-create snapshot already held. The server refuses same-named
// creates, so the abandoned create cannot have landed under that name while
// the pre-existing policy exists; the listing is terminal with no candidates,
// the plain deadline error is reported, and no ID is written to the state.
func TestUnitAliCloudBastionhostPolicyCreateDeadlinePreExistingNotReported(t *testing.T) {
	preExisting := policyUnitPolicy("p-old", "policy-unit-name", "another writer's policy", 5)
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ListPolicies":
			// The pre-create snapshot and the abandoned-create reconciliation
			// both see the same pre-existing policy.
			return http.StatusOK, policyUnitListBody(preExisting)
		case "CreatePolicy":
			// The call stays in flight past the 1s create timeout, so its
			// outcome is abandoned — unobservable — even though the fixture
			// would eventually answer a PolicyId.
			time.Sleep(2 * time.Second)
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-e",
				"PolicyId":  "p-new",
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)
	resp := policyUnitCreate(t, r, resourceSchema, objectType, "1s")

	errorText := policyUnitErrorText(t, resp)
	if got := policyUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("state id = %q, want no policy ID written for an unobservable create outcome", got)
	}
	if !strings.Contains(errorText, "context deadline exceeded") {
		t.Errorf("the create error must report the create timeout: %s", errorText)
	}
	if strings.Contains(errorText, "p-old") || strings.Contains(errorText, "may or may not be this create's landing") {
		t.Errorf("a policy the pre-create snapshot already held must not be reported as an abandoned-create candidate: %s", errorText)
	}
	if strings.Contains(errorText, "p-new") {
		t.Errorf("the ID of a response the abandoned call never delivered must not appear anywhere: %s", errorText)
	}
	if got := fixture.count("CreatePolicy"); got != 1 {
		t.Errorf("CreatePolicy was sent %d times, want a single attempt for a non-idempotent write", got)
	}
	// The snapshot listing and at least one reconciliation listing went out;
	// no read of the policy the abandoned create never confirmed.
	if got := fixture.count("ListPolicies"); got < 2 {
		t.Errorf("ListPolicies was sent %d times, want the pre-create snapshot and the abandoned-create reconciliation", got)
	}
	if got := fixture.count("GetPolicy"); got != 0 {
		t.Errorf("GetPolicy was sent %d times, want none: the abandoned create confirmed no ID to read back", got)
	}
}

// policyUnitTimeoutsWith builds the timeouts block with one overridden
// duration; the other timeouts stay at the resource defaults. policyUnitTimeouts
// above overrides only "create", so the update/delete regressions below use this
// variant for their own timeout field.
func policyUnitTimeoutsWith(objectType tftypes.Object, name, duration string) tftypes.Value {
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		return tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil)
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for field := range timeoutsType.AttributeTypes {
		fieldDuration := "5m"
		if field == name {
			fieldDuration = duration
		}
		values[field] = tftypes.NewValue(tftypes.String, fieldDuration)
	}
	return tftypes.NewValue(timeoutsType, values)
}

// TestUnitAliCloudBastionhostPolicyBuildRequestProjectId pins the write-side
// ProjectId rule of the F-12 review: a zero ProjectId is omitted from the
// CreatePolicy/ModifyPolicy requests exactly like the reads omit it, while a
// real project scope is still sent. 0 is the unscoped value the server assigns
// itself; sending it explicitly made the write's request differ from the read
// that had to find the same policy.
func TestUnitAliCloudBastionhostPolicyBuildRequestProjectId(t *testing.T) {
	client, _ := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		t.Errorf("no RPC is expected while building a request, got %q", form.Get("Action"))
		return http.StatusOK, map[string]interface{}{}
	})
	testCases := []struct {
		name      string
		projectId types.Int64
		isUpdate  bool
		want      interface{} // nil means the parameter must be omitted
	}{
		{"create with an explicit zero omits ProjectId", types.Int64Value(0), false, nil},
		{"update with an explicit zero omits ProjectId", types.Int64Value(0), true, nil},
		{"null stays omitted", types.Int64Null(), false, nil},
		{"create with a project scope sends it", types.Int64Value(3), false, int64(3)},
		{"update with a project scope sends it", types.Int64Value(3), true, int64(3)},
	}
	for _, testCase := range testCases {
		model := &policyResourceModel{
			InstanceId: types.StringValue("inst-1"),
			PolicyName: types.StringValue("name"),
			ProjectId:  testCase.projectId,
		}
		request, err := policyBuildRequest(client, model, testCase.isUpdate)
		if err != nil {
			t.Fatalf("case %q: policyBuildRequest failed: %v", testCase.name, err)
		}
		got, present := request["ProjectId"]
		if testCase.want == nil {
			if present {
				t.Errorf("case %q: the request carries ProjectId %v, want the zero/unset scope omitted", testCase.name, got)
			}
			continue
		}
		if !present || got != testCase.want {
			t.Errorf("case %q: the request's ProjectId = (%v, %v), want %v", testCase.name, got, present, testCase.want)
		}
	}
}

// TestUnitAliCloudBastionhostPolicyReadBackConverged pins the convergence
// comparison of the update read-back (the F-14 review): every mutable
// attribute the update requested is compared through the same mapping helpers
// the state uses, a null and an empty comment read as one cleared value, and
// a priority the plan does not carry (UseStateForUnknown left it unknown) is
// not compared at all — a request that omitted Priority keeps whatever the
// server answers. A mismatch is the retryable errPolicyNotConverged carrying
// the observed and requested values, while an unusable read-back priority is
// a terminal mapping error.
func TestUnitAliCloudBastionhostPolicyReadBackConverged(t *testing.T) {
	want := func(comment types.String, priority types.Int64) *policyResourceModel {
		return &policyResourceModel{
			PolicyName: types.StringValue("name"),
			Comment:    comment,
			Priority:   priority,
		}
	}
	testCases := []struct {
		name       string
		object     map[string]interface{}
		want       *policyResourceModel
		wantNil    bool
		wantInText []string
	}{
		{
			name:    "a fully converged read-back",
			object:  map[string]interface{}{"PolicyName": "name", "Comment": "the-plan", "Priority": 5},
			want:    want(types.StringValue("the-plan"), types.Int64Value(5)),
			wantNil: true,
		},
		{
			name:       "a stale comment is a difference",
			object:     map[string]interface{}{"PolicyName": "name", "Comment": "stale", "Priority": 5},
			want:       want(types.StringValue("the-plan"), types.Int64Value(5)),
			wantInText: []string{"comment: read back \"stale\", requested \"the-plan\""},
		},
		{
			name:       "a stale priority is a difference",
			object:     map[string]interface{}{"PolicyName": "name", "Comment": "the-plan", "Priority": 5},
			want:       want(types.StringValue("the-plan"), types.Int64Value(7)),
			wantInText: []string{"priority: read back 5, requested 7"},
		},
		{
			name:       "a stale name is a difference",
			object:     map[string]interface{}{"PolicyName": "stale", "Comment": "the-plan", "Priority": 5},
			want:       want(types.StringValue("name"), types.Int64Value(5)),
			wantInText: []string{`policy_name: read back "stale", requested "name"`},
		},
		{
			name:       "all three stale are joined",
			object:     map[string]interface{}{"PolicyName": "stale", "Comment": "old", "Priority": 5},
			want:       want(types.StringValue("name"), types.Int64Value(7)),
			wantInText: []string{"; "},
		},
		{
			name:    "a null requested comment and an empty read-back comment are the cleared value",
			object:  map[string]interface{}{"PolicyName": "name", "Comment": "", "Priority": 5},
			want:    want(types.StringNull(), types.Int64Value(5)),
			wantNil: true,
		},
		{
			name:    "an absent read-back comment and a null requested comment converge",
			object:  map[string]interface{}{"PolicyName": "name", "Priority": 5},
			want:    want(types.StringNull(), types.Int64Value(5)),
			wantNil: true,
		},
		{
			name:    "an unknown requested priority is not compared",
			object:  map[string]interface{}{"PolicyName": "name", "Comment": "the-plan", "Priority": 5},
			want:    want(types.StringValue("the-plan"), types.Int64Unknown()),
			wantNil: true,
		},
	}
	for _, testCase := range testCases {
		err := policyReadBackConverged(testCase.object, testCase.want)
		if testCase.wantNil {
			if err != nil {
				t.Errorf("case %q: policyReadBackConverged() = %v, want converged", testCase.name, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("case %q: policyReadBackConverged() = nil, want a difference", testCase.name)
			continue
		}
		if !errors.Is(err, errPolicyNotConverged) {
			t.Errorf("case %q: the difference must be the retryable errPolicyNotConverged, got %v", testCase.name, err)
		}
		for _, want := range testCase.wantInText {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("case %q: the difference %q does not carry %q", testCase.name, err.Error(), want)
			}
		}
	}
	// An unusable read-back priority is terminal, not a convergence retry:
	// retrying a deterministic decode failure would only burn the timeout.
	err := policyReadBackConverged(map[string]interface{}{"PolicyName": "name", "Comment": "the-plan", "Priority": "not-a-number"}, want(types.StringValue("the-plan"), types.Int64Value(5)))
	if err == nil || errors.Is(err, errPolicyNotConverged) {
		t.Errorf("a read-back priority that cannot be converted must be a terminal error, got %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "converting the Priority") {
		t.Errorf("the terminal error must name the unusable priority, got %v", err)
	}
}

// TestUnitAliCloudBastionhostPolicyUpdateReadBackConvergence pins the F-14
// wire behavior: ModifyPolicy's answer only says the request was accepted, so
// the update read-back keeps polling GetPolicy until the visible attributes
// equal the plan instead of succeeding on the first existence-only answer
// that still serves the stale values. The fixture answers the modify, then
// one stale GetPolicy, then the converged one; the update succeeds only after
// the second read-back, and the applied state carries the requested values.
// The plan also carries project_id = 0, so the F-12 write-side rule is
// exercised on the real ModifyPolicy/GetPolicy forms: neither carries
// ProjectId.
func TestUnitAliCloudBastionhostPolicyUpdateReadBackConvergence(t *testing.T) {
	var getPolicyCalls atomic.Int32
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ModifyPolicy":
			if form.Get("ProjectId") != "" {
				t.Errorf("the modify form carries ProjectId %q, want the zero scope omitted", form.Get("ProjectId"))
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req-m"}
		case "GetPolicy":
			if form.Get("ProjectId") != "" {
				t.Errorf("the read-back form carries ProjectId %q, want the zero scope omitted", form.Get("ProjectId"))
			}
			// The first read-back still serves the values before the modify;
			// every later one has converged.
			if getPolicyCalls.Add(1) == 1 {
				return http.StatusOK, map[string]interface{}{
					"RequestId": "req-u1",
					"Policy":    policyUnitPolicy("17", "policy-unit-name", "old-comment", 5),
				}
			}
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-u2",
				"Policy":    policyUnitPolicy("17", "policy-unit-name", "new-comment", 7),
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)

	planValue := policyUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "inst-1:17"),
		"instance_id": tftypes.NewValue(tftypes.String, "inst-1"),
		"policy_name": tftypes.NewValue(tftypes.String, "policy-unit-name"),
		"comment":     tftypes.NewValue(tftypes.String, "new-comment"),
		"priority":    tftypes.NewValue(tftypes.Number, 7),
		"project_id":  tftypes.NewValue(tftypes.Number, 0),
		"timeouts":    policyUnitTimeoutsWith(objectType, "update", "5m"),
	})
	stateValue := policyUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "inst-1:17"),
		"instance_id": tftypes.NewValue(tftypes.String, "inst-1"),
		"policy_name": tftypes.NewValue(tftypes.String, "policy-unit-name"),
		"comment":     tftypes.NewValue(tftypes.String, "old-comment"),
		"priority":    tftypes.NewValue(tftypes.Number, 5),
		"project_id":  tftypes.NewValue(tftypes.Number, 0),
		"timeouts":    policyUnitTimeoutsWith(objectType, "update", "5m"),
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned error diagnostics: %v", resp.Diagnostics)
	}
	if got := policyUnitStateString(t, resp.State, "comment"); got != "new-comment" {
		t.Errorf("state comment = %q, want the converged new-comment", got)
	}
	if got := fixture.count("ModifyPolicy"); got != 1 {
		t.Errorf("ModifyPolicy was sent %d times, want a single modify", got)
	}
	if got := fixture.count("GetPolicy"); got < 2 {
		t.Errorf("GetPolicy was sent %d times, want the stale first answer repolled until convergence", got)
	}
}

// TestUnitAliCloudBastionhostPolicyDeleteOmitsZeroProjectId pins the F-12
// write-side rule on the delete: a state scoped with project_id = 0 sends a
// DeletePolicy without the ProjectId parameter, exactly like the reads that
// found the policy. The delete completes through the not-found wait.
func TestUnitAliCloudBastionhostPolicyDeleteOmitsZeroProjectId(t *testing.T) {
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "DeletePolicy":
			if form.Get("ProjectId") != "" {
				t.Errorf("the delete form carries ProjectId %q, want the zero scope omitted", form.Get("ProjectId"))
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req-del"}
		case "GetPolicy":
			return http.StatusNotFound, map[string]interface{}{
				"RequestId": "req-g",
				"Code":      "PolicyNotFound",
				"Message":   "the specified policy is not found",
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)
	stateValue := policyUnitValue(objectType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "inst-1:17"),
		"instance_id": tftypes.NewValue(tftypes.String, "inst-1"),
		"policy_name": tftypes.NewValue(tftypes.String, "policy-unit-name"),
		"project_id":  tftypes.NewValue(tftypes.Number, 0),
		"timeouts":    policyUnitTimeoutsWith(objectType, "delete", "5m"),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete returned error diagnostics: %v", resp.Diagnostics)
	}
	if got := fixture.count("DeletePolicy"); got != 1 {
		t.Errorf("DeletePolicy was sent %d times, want a single delete", got)
	}
}

// TestUnitAliCloudBastionhostPolicyProjectIdSchemaContract pins the F-01 and
// F-04 rules of the formal review (run 106769531, findings 270963898 and
// 270940495): project_id is Optional+Computed, rejects values below 0 at plan
// time, and its plan modifiers run in the UseStateForUnknown → RequiresReplace
// order — a configured value change forces a replacement, while removing the
// attribute from the configuration plans the previously applied scope without
// replacing the resource. The modifiers are driven exactly the way the
// framework runs them: in declaration order, each one receiving the PlanValue
// its predecessor produced.
func TestUnitAliCloudBastionhostPolicyProjectIdSchemaContract(t *testing.T) {
	client, _ := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		t.Errorf("unexpected action %q: the schema contract test drives no RPC", form.Get("Action"))
		return http.StatusOK, map[string]interface{}{}
	})
	r := policyUnitResource(t, client)
	resourceSchema, _ := policyUnitResourceSchema(t, r)

	attribute, ok := resourceSchema.Attributes["project_id"].(fwschema.Int64Attribute)
	if !ok {
		t.Fatalf("project_id attribute is %T, want fwschema.Int64Attribute", resourceSchema.Attributes["project_id"])
	}
	if !attribute.Optional || !attribute.Computed {
		t.Errorf("project_id Optional=%v Computed=%v, want both true: the attribute is settable at create and kept in the state afterwards", attribute.Optional, attribute.Computed)
	}

	// F-04: 0 keeps the "no project scope" meaning and passes, while any value
	// below 0 is rejected at plan time instead of silently carrying no scope.
	for _, testCase := range []struct {
		value     int64
		wantError bool
	}{
		{-1, true},
		{0, false},
	} {
		response := fwvalidator.Int64Response{}
		for _, item := range attribute.Validators {
			item.ValidateInt64(context.Background(), fwvalidator.Int64Request{
				Path:        fwpath.Root("project_id"),
				ConfigValue: types.Int64Value(testCase.value),
			}, &response)
		}
		if response.Diagnostics.HasError() != testCase.wantError {
			t.Errorf("project_id validator for %d: error=%v, want error=%v", testCase.value, response.Diagnostics.HasError(), testCase.wantError)
		}
	}

	if len(attribute.PlanModifiers) != 2 {
		t.Fatalf("project_id has %d plan modifiers, want UseStateForUnknown followed by RequiresReplace", len(attribute.PlanModifiers))
	}
	// The raw values follow the modifier contracts: only Raw.IsNull() is
	// inspected — a null State.Raw models creation, a known one an update.
	rawNull := tftypes.NewValue(tftypes.String, nil)
	rawKnown := tftypes.NewValue(tftypes.String, "x")
	testCases := []struct {
		name                string
		request             planmodifier.Int64Request
		wantRequiresReplace bool
		wantPlanValue       types.Int64
	}{
		{
			name: "create keeps the unknown planned value",
			request: planmodifier.Int64Request{
				State:       tfsdk.State{Raw: rawNull},
				Plan:        tfsdk.Plan{Raw: rawKnown},
				ConfigValue: types.Int64Null(),
				StateValue:  types.Int64Null(),
				PlanValue:   types.Int64Unknown(),
			},
			wantRequiresReplace: false,
			wantPlanValue:       types.Int64Unknown(),
		},
		{
			name: "configured change forces a replacement",
			request: planmodifier.Int64Request{
				State:       tfsdk.State{Raw: rawKnown},
				Plan:        tfsdk.Plan{Raw: rawKnown},
				ConfigValue: types.Int64Value(2),
				StateValue:  types.Int64Value(1),
				PlanValue:   types.Int64Value(2),
			},
			wantRequiresReplace: true,
			wantPlanValue:       types.Int64Value(2),
		},
		{
			name: "unchanged configured value keeps the resource",
			request: planmodifier.Int64Request{
				State:       tfsdk.State{Raw: rawKnown},
				Plan:        tfsdk.Plan{Raw: rawKnown},
				ConfigValue: types.Int64Value(1),
				StateValue:  types.Int64Value(1),
				PlanValue:   types.Int64Value(1),
			},
			wantRequiresReplace: false,
			wantPlanValue:       types.Int64Value(1),
		},
		{
			// F-01's complement: removing the attribute from the configuration
			// plans the previously applied scope — UseStateForUnknown resolves
			// the unknown plan value to the state value first, so
			// RequiresReplace compares equal values and keeps the resource.
			name: "config removed keeps the applied scope without replacement",
			request: planmodifier.Int64Request{
				State:       tfsdk.State{Raw: rawKnown},
				Plan:        tfsdk.Plan{Raw: rawKnown},
				ConfigValue: types.Int64Null(),
				StateValue:  types.Int64Value(1),
				PlanValue:   types.Int64Unknown(),
			},
			wantRequiresReplace: false,
			wantPlanValue:       types.Int64Value(1),
		},
	}
	for _, testCase := range testCases {
		request := testCase.request
		response := planmodifier.Int64Response{PlanValue: request.PlanValue}
		for _, modifier := range attribute.PlanModifiers {
			modifier.PlanModifyInt64(context.Background(), request, &response)
			// The framework feeds every later modifier the PlanValue its
			// predecessor produced, so the driver threads the response forward
			// the same way.
			request.PlanValue = response.PlanValue
		}
		if response.RequiresReplace != testCase.wantRequiresReplace {
			t.Errorf("case %q: RequiresReplace = %v, want %v", testCase.name, response.RequiresReplace, testCase.wantRequiresReplace)
		}
		if !response.PlanValue.Equal(testCase.wantPlanValue) {
			t.Errorf("case %q: PlanValue = %v, want %v", testCase.name, response.PlanValue, testCase.wantPlanValue)
		}
	}
}

// TestUnitAliCloudBastionhostPolicyCreateRetriesTransientInternalError pins
// the F-02 rule (run 106769531, finding 270963912): a structured
// InternalError(500) answer is retried exactly once — the non-idempotent
// create policy with MaxServer5xxRetries=1 — and a create whose retry succeeds
// lands the confirmed PolicyId and reads the new policy back, exactly like an
// unretried success.
func TestUnitAliCloudBastionhostPolicyCreateRetriesTransientInternalError(t *testing.T) {
	createAttempts := 0
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ListPolicies":
			return http.StatusOK, policyUnitListBody()
		case "CreatePolicy":
			createAttempts++
			if createAttempts == 1 {
				// A structured 5xx answer: the server answered, so the
				// outcome is observable and the single retry cannot hide a
				// duplicate landing — a first attempt that actually landed
				// answers the retry with PolicyAlreadyExists.
				return http.StatusInternalServerError, map[string]interface{}{
					"RequestId": "req-500",
					"Code":      "InternalError",
					"Message":   "internal error",
				}
			}
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-r",
				"PolicyId":  "18",
			}
		case "GetPolicy":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-g",
				"Policy":    policyUnitPolicy("18", "policy-unit-name", "", 5),
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)
	resp := policyUnitCreate(t, r, resourceSchema, objectType, "5m")

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned error diagnostics after the retried 500: %v", resp.Diagnostics)
	}
	if got := policyUnitStateString(t, resp.State, "id"); got != "inst-1:18" {
		t.Errorf("state id = %q, want the retried create's confirmed PolicyId as inst-1:18", got)
	}
	if got := fixture.count("CreatePolicy"); got != 2 {
		t.Errorf("CreatePolicy was sent %d times, want exactly the initial attempt plus one InternalError retry", got)
	}
}

// TestUnitAliCloudBastionhostPolicyCreatePersistentInternalErrorFailsAfterOneRetry
// pins the other edge of F-02: an InternalError that persists past the single
// retry fails the create after exactly two attempts, keeps the structured
// error (no abandoned-create reconciliation: the server answered, so the
// outcome is observable), and adopts no PolicyId.
func TestUnitAliCloudBastionhostPolicyCreatePersistentInternalErrorFailsAfterOneRetry(t *testing.T) {
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ListPolicies":
			return http.StatusOK, policyUnitListBody()
		case "CreatePolicy":
			return http.StatusInternalServerError, map[string]interface{}{
				"RequestId": "req-500",
				"Code":      "InternalError",
				"Message":   "internal error",
			}
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := policyUnitResource(t, client)
	resourceSchema, objectType := policyUnitResourceSchema(t, r)
	resp := policyUnitCreate(t, r, resourceSchema, objectType, "5m")

	errorText := policyUnitErrorText(t, resp)
	if !strings.Contains(errorText, "InternalError") {
		t.Errorf("the create error must carry the structured InternalError code: %s", errorText)
	}
	if got := fixture.count("CreatePolicy"); got != 2 {
		t.Errorf("CreatePolicy was sent %d times, want the initial attempt plus the single InternalError retry", got)
	}
	if got := policyUnitStateString(t, resp.State, "id"); got != "" {
		t.Errorf("state id = %q, want no ID adopted from a failed create", got)
	}
	// The pre-write same-name snapshot is the only listing: the structured
	// answer keeps the failure on the plain error path, so the
	// abandoned-create reconciliation listing never runs.
	if got := fixture.count("ListPolicies"); got != 1 {
		t.Errorf("ListPolicies was sent %d times, want only the pre-create snapshot for an observable failure", got)
	}
}
