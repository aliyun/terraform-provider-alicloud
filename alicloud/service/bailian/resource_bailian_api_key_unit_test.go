package bailian

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestUnitBailianNoEmptyList* guard the explicitly-empty list branches of the
// api_key access_ips/accessible_models and model_permission models attributes:
// ModelStudio's flat formData arrays serialize an empty list as no keys at
// all, so an explicit `attr = []` is wire-identical to omitting it — the
// service applies its default (for access_ips, the all-open 0.0.0.0/0 and
// ::/0) instead of the requested empty value. The plan-time validator turns
// that silent semantic gap into an actionable error; null (omitted) and
// unknown (computed placeholder) values pass through untouched.

func TestUnitBailianNoEmptyListRejectsEmpty(t *testing.T) {
	resp := validator.ListResponse{}
	bailianNoEmptyList{advice: "list at least one entry"}.ValidateList(
		context.Background(),
		validator.ListRequest{
			ConfigValue: types.ListValueMust(types.StringType, []attr.Value{}),
			Path:        path.Root("access_ips"),
		},
		&resp,
	)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error for an explicitly empty list")
	}
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("expected exactly 1 error, got %d", len(resp.Diagnostics.Errors()))
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "access_ips") || !strings.Contains(detail, "list at least one entry") {
		t.Fatalf("expected the detail to carry the path and the advice, got: %s", detail)
	}
}

func TestUnitBailianNoEmptyListPassesNullAndUnknown(t *testing.T) {
	for name, value := range map[string]types.List{
		"null":    types.ListNull(types.StringType),
		"unknown": types.ListUnknown(types.StringType),
	} {
		resp := validator.ListResponse{}
		bailianNoEmptyList{advice: "list at least one entry"}.ValidateList(
			context.Background(),
			validator.ListRequest{ConfigValue: value, Path: path.Root("access_ips")},
			&resp,
		)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: expected no error, got %v", name, resp.Diagnostics.Errors())
		}
	}
}

func TestUnitBailianNoEmptyListPassesNonEmpty(t *testing.T) {
	resp := validator.ListResponse{}
	bailianNoEmptyList{advice: "list at least one entry"}.ValidateList(
		context.Background(),
		validator.ListRequest{
			ConfigValue: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
			Path:        path.Root("access_ips"),
		},
		&resp,
	)
	if resp.Diagnostics.HasError() {
		t.Fatalf("expected no error for a non-empty list, got %v", resp.Diagnostics.Errors())
	}
}

// TestUnitBailianNoEmptyString* guard the description = "" branch: the
// service reports a cleared description as an empty response
// value that bailianString maps to null, so a planned "" can never converge
// with the read-back state. The validator rejects it at plan time with the
// removal advice; null and unknown pass through.

func TestUnitBailianNoEmptyStringRejectsEmpty(t *testing.T) {
	resp := validator.StringResponse{}
	bailianNoEmptyString{advice: "Remove the attribute to clear it."}.ValidateString(
		context.Background(),
		validator.StringRequest{
			ConfigValue: types.StringValue(""),
			Path:        path.Root("description"),
		},
		&resp,
	)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error for an explicitly empty string")
	}
	if len(resp.Diagnostics.Errors()) != 1 {
		t.Fatalf("expected exactly 1 error, got %d", len(resp.Diagnostics.Errors()))
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "description") || !strings.Contains(detail, "Remove the attribute to clear it.") {
		t.Fatalf("expected the detail to carry the path and the advice, got: %s", detail)
	}
}

func TestUnitBailianNoEmptyStringPassesNullUnknownAndNonEmpty(t *testing.T) {
	for name, value := range map[string]types.String{
		"null":      types.StringNull(),
		"unknown":   types.StringUnknown(),
		"non-empty": types.StringValue("key for ci"),
	} {
		resp := validator.StringResponse{}
		bailianNoEmptyString{advice: "Remove the attribute to clear it."}.ValidateString(
			context.Background(),
			validator.StringRequest{ConfigValue: value, Path: path.Root("description")},
			&resp,
		)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: expected no error, got %v", name, resp.Diagnostics.Errors())
		}
	}
}

// TestUnitBailianApiKeyCreate* regress the create-side contracts of
// alicloud_bailian_api_key:
//
//   - A disabled=true create must run the planned DisableApiKey BEFORE the
//     fallible GetApiKey read-back, so a read failure cannot skip the
//     disable: the disable's success lands in the persisted partial state
//     before the read, and its own failure errors the apply with the key
//     identity already persisted.
//   - A non-idempotent CreateApiKey POST answered 503 must be submitted
//     exactly once — no transport autoRetry, no resource-level retry.Retry
//     replay — and the failed apply persists no key identity.
//
// Injection layer: the real framework Create over a local httptest transport
// with a real connectivity.AliyunClient (the emr-serverless-spark in-process
// pattern the permission regressions in this package already use), so the
// production request encoding, transport, error mapping and retry layers all
// run; only the far end is fictional. No cloud account is touched and every
// payload, id, token and error is fictional test data.
// ---------------------------------------------------------------------------
// Shared helpers. The framework/transport harness of
// service_alicloud_bailian_model_permission_test.go is reused verbatim
// (bailianPermissionUnitTestClient / bailianPermissionUnitRecorder /
// bailianPermissionUnitSchemaAndType / bailianPermissionUnitRunCreate /
// bailianPermissionUnitStateString); the resource-generic plan/state builders
// and the Read driver added here also serve the workspace and
// workspace_member Read regressions in this package.
// ---------------------------------------------------------------------------

// bailianUnitResource configures an arbitrary bailian framework resource
// with the test client through the public Configure entry point.
func bailianUnitResource(t *testing.T, newResource func() fwresource.Resource, apiClient *connectivity.AliyunClient) fwresource.Resource {
	t.Helper()
	r := newResource()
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

// bailianUnitCreatePlanValue builds a real create-plan tftypes.Value: every
// attribute starts as the framework's unknown placeholder, then the known map
// overrides the configured attributes (mirrors the model_permission plan
// builder).
func bailianUnitCreatePlanValue(t *testing.T, r fwresource.Resource, known map[string]interface{}) (fwschema.Schema, tftypes.Value) {
	t.Helper()
	resourceSchema, objType := bailianPermissionUnitSchemaAndType(t, r)
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		if v, ok := known[name]; ok {
			values[name] = tftypes.NewValue(attrType, v)
			continue
		}
		values[name] = tftypes.NewValue(attrType, tftypes.UnknownValue)
	}
	return resourceSchema, tftypes.NewValue(objType, values)
}

// bailianUnitReadStateValue builds a fully-known state tftypes.Value for a
// Read request: unlisted attributes are null (a real engine never hands the
// provider an unknown state).
func bailianUnitReadStateValue(t *testing.T, r fwresource.Resource, known map[string]interface{}) (fwschema.Schema, tftypes.Value) {
	t.Helper()
	resourceSchema, objType := bailianPermissionUnitSchemaAndType(t, r)
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		if v, ok := known[name]; ok {
			values[name] = tftypes.NewValue(attrType, v)
			continue
		}
		values[name] = tftypes.NewValue(attrType, nil)
	}
	return resourceSchema, tftypes.NewValue(objType, values)
}

// bailianUnitRunRead drives the resource Read over the in-process transport.
func bailianUnitRunRead(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, stateValue tftypes.Value) *fwresource.ReadResponse {
	t.Helper()
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), req, resp)
	return resp
}

// bailianUnitStateBool reads a Bool attribute out of a state.
func bailianUnitStateBool(t *testing.T, state *tfsdk.State, name string) types.Bool {
	t.Helper()
	var value types.Bool
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value
}

// bailianUnitErrorsText joins a response's error summaries and details so a
// regression can assert which failure the provider actually surfaced.
func bailianUnitErrorsText(diagnostics diag.Diagnostics) string {
	var sb strings.Builder
	for _, d := range diagnostics.Errors() {
		sb.WriteString(d.Summary())
		sb.WriteString("\n")
		sb.WriteString(d.Detail())
		sb.WriteString("\n")
	}
	return sb.String()
}

// bailianUnitWriteJSON encodes a 200 response body.
func bailianUnitWriteJSON(t *testing.T, w http.ResponseWriter, payload map[string]interface{}) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("encoding response: %v", err)
	}
}

// ---------------------------------------------------------------------------
// A disabled=true create runs the planned DisableApiKey before the fallible
// GetApiKey read-back, so a read failure cannot skip it.
// ---------------------------------------------------------------------------

// TestUnitBailianApiKeyCreateReadFailureStillDisables is the read-failure
// regression: the create POST succeeds and the identity fallback is
// persisted, the planned initial disable runs BEFORE the read-back, and the
// read-back then fails with a 403 permission denial — one DisableApiKey PUT
// whose success is already reflected in the persisted partial state
// (disabled=true) when the failing read errors the apply. Pre-fix the disable
// ran after the read, so the failure branch returned before the disable,
// leaving the remotely created key enabled while the configuration requested
// disabled=true.
func TestUnitBailianApiKeyCreateReadFailureStillDisables(t *testing.T) {
	const (
		workspaceId = "ws-fix-1"
		apiKeyId    = "ak-fix-1"
	)
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/modelstudio/apikeys":
			if got := r.URL.Query().Get("workspaceId"); got != workspaceId {
				t.Errorf("the create posted workspaceId %q, want %q", got, workspaceId)
			}
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"apiKey": map[string]interface{}{
					"apiKeyId":    apiKeyId,
					"apiKeyValue": "sk-fix-1-fictional",
				},
			})
		case r.Method == "GET" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId:
			// The stimulus: a 403 permission denial on the read-back.
			// Neither the 160012 gone shape nor any NotFound code, so
			// DescribeApiKey surfaces it as a real error.
			w.WriteHeader(http.StatusForbidden)
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"code":      "Forbidden.Access",
				"Code":      "Forbidden.Access",
				"message":   "no permission to call GetApiKey (fix injected)",
				"Message":   "no permission to call GetApiKey (fix injected)",
				"requestId": "req-fix-403",
			})
		case r.Method == "PUT" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId+"/disable":
			// The disable that runs BEFORE the read-back: it has already
			// succeeded by the time the 403 read fails.
			bailianUnitWriteJSON(t, w, map[string]interface{}{"requestId": "req-fix-disable"})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := bailianUnitResource(t, NewBailianApiKeyResource, apiClient)
	resourceSchema, planValue := bailianUnitCreatePlanValue(t, r, map[string]interface{}{
		"workspace_id": workspaceId,
		"description":  "fix regression key",
		"disabled":     true,
	})
	resp := bailianPermissionUnitRunCreate(t, r, resourceSchema, planValue)

	// The apply must error: the 403 read-back failure is surfaced.
	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose GetApiKey read-back answers 403 must error the apply")
	}
	if text := bailianUnitErrorsText(resp.Diagnostics); !strings.Contains(text, "GetApiKey") {
		t.Fatalf("the surfaced failure must name the read-back GetApiKey call, got: %s", text)
	}
	// The identity must survive (the fallback ran before the read-back).
	if got := bailianPermissionUnitStateString(t, &resp.State, "id"); got.ValueString() != apiKeyId {
		t.Fatalf("the failed create must keep the created key identity, got id %q", got.ValueString())
	}
	// Core assertion: DisableApiKey still runs despite the read-back
	// failure — exactly one PUT, no retry storm on a non-retryable read.
	if got := recorder.count("PUT /modelstudio/apikeys/" + apiKeyId + "/disable"); got != 1 {
		t.Fatalf("the failed read-back must still issue exactly one DisableApiKey, observed %d disable calls", got)
	}
	// The read-back is a single GET: 403 is not retryable, so exactly one
	// GetApiKey call issues before the apply errors.
	if got := recorder.count("GET /modelstudio/apikeys/" + apiKeyId); got != 1 {
		t.Fatalf("the 403 read-back must issue exactly one GetApiKey, observed %d GET calls", got)
	}
	// The disable success is reflected in the persisted partial state, so the
	// remotely created key is disabled and the next apply sees disabled=true.
	if got := bailianUnitStateBool(t, &resp.State, "disabled"); got.IsUnknown() || !got.ValueBool() {
		t.Fatalf("the partial state must carry disabled=true after the successful disable, got %+v", got)
	}
	// The create itself is a single POST.
	if got := recorder.count("POST /modelstudio/apikeys"); got != 1 {
		t.Fatalf("expected exactly one CreateApiKey call, got %d", got)
	}
}

// TestUnitBailianApiKeyCreateDisableFailsBeforeReadErrorsEarly is the
// disable-failure regression: the create POST succeeds and the disable then
// fails with a non-retryable denial. The disable runs BEFORE the read-back,
// so its failure errors the apply and the read-back is never attempted (no
// GetApiKey call to either report or hang on); the disable error is surfaced
// alone, and the partial state keeps the persisted identity with
// disabled=false — the next apply re-runs the disable.
func TestUnitBailianApiKeyCreateDisableFailsBeforeReadErrorsEarly(t *testing.T) {
	const (
		workspaceId = "ws-fix-1b"
		apiKeyId    = "ak-fix-1b"
	)
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/modelstudio/apikeys":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"apiKey": map[string]interface{}{
					"apiKeyId":    apiKeyId,
					"apiKeyValue": "sk-fix-1b-fictional",
				},
			})
		case r.Method == "PUT" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId+"/disable":
			// The disable itself fails with a non-retryable denial, before
			// the read-back would run.
			w.WriteHeader(http.StatusForbidden)
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"code":      "Forbidden.Access",
				"Code":      "Forbidden.Access",
				"message":   "no permission to call DisableApiKey (fix injected)",
				"Message":   "no permission to call DisableApiKey (fix injected)",
				"requestId": "req-fix-403b-disable",
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := bailianUnitResource(t, NewBailianApiKeyResource, apiClient)
	resourceSchema, planValue := bailianUnitCreatePlanValue(t, r, map[string]interface{}{
		"workspace_id": workspaceId,
		"description":  "fix regression key (disable fails)",
		"disabled":     true,
	})
	resp := bailianPermissionUnitRunCreate(t, r, resourceSchema, planValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose initial disable fails must error the apply")
	}
	// The disable failure is the surfaced error the user acts on.
	text := bailianUnitErrorsText(resp.Diagnostics)
	if !strings.Contains(text, "DisableApiKey") {
		t.Fatalf("the surfaced failure must name the DisableApiKey attempt, got: %s", text)
	}
	// The disable was attempted exactly once, before the read-back.
	if got := recorder.count("PUT /modelstudio/apikeys/" + apiKeyId + "/disable"); got != 1 {
		t.Fatalf("the disable attempt must issue exactly one PUT, observed %d disable calls", got)
	}
	// The read-back never runs after the failed disable: no GetApiKey call is
	// issued to report or block on.
	if got := recorder.count("GET /modelstudio/apikeys"); got != 0 {
		t.Fatalf("no GetApiKey read-back may run after a failed initial disable, observed %d GET calls", got)
	}
	// The failed disable is not reflected in the state: disabled stays false
	// (the remote key could not be disabled), while the identity survives.
	if got := bailianPermissionUnitStateString(t, &resp.State, "id"); got.ValueString() != apiKeyId {
		t.Fatalf("the failed create must keep the created key identity, got id %q", got.ValueString())
	}
	if got := bailianUnitStateBool(t, &resp.State, "disabled"); got.IsUnknown() || got.ValueBool() {
		t.Fatalf("the partial state must keep disabled=false when the disable itself failed, got %+v", got)
	}
}

// TestUnitBailianApiKeyCreateHealthyReadRunsDisable is the control
// (normal path): with a healthy GetApiKey read-back the same disabled=true
// create issues the DisableApiKey PUT and persists disabled=true — the
// ordering must not change the healthy path's accounting. The read-back deliberately
// reports disabled=false (the disable only just committed, so this doubles as
// the read-lag guard: a lagging read must not resurrect an enabled key in the
// persisted state).
func TestUnitBailianApiKeyCreateHealthyReadRunsDisable(t *testing.T) {
	const (
		workspaceId = "ws-fix-1c"
		apiKeyId    = "ak-fix-1c"
	)
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/modelstudio/apikeys":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"apiKey": map[string]interface{}{
					"apiKeyId":    apiKeyId,
					"apiKeyValue": "sk-fix-1c-fictional",
				},
			})
		case r.Method == "GET" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId:
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"apiKey": map[string]interface{}{
					"apiKeyId":    apiKeyId,
					"workspaceId": workspaceId,
					"disabled":    false,
				},
			})
		case r.Method == "PUT" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId+"/disable":
			bailianUnitWriteJSON(t, w, map[string]interface{}{"requestId": "req-fix-disable-ok"})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := bailianUnitResource(t, NewBailianApiKeyResource, apiClient)
	resourceSchema, planValue := bailianUnitCreatePlanValue(t, r, map[string]interface{}{
		"workspace_id": workspaceId,
		"description":  "fix regression key (control)",
		"disabled":     true,
	})
	resp := bailianPermissionUnitRunCreate(t, r, resourceSchema, planValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("the healthy control create must succeed, got %v", resp.Diagnostics)
	}
	if got := recorder.count("PUT /modelstudio/apikeys/" + apiKeyId + "/disable"); got != 1 {
		t.Fatalf("the healthy control must issue exactly one DisableApiKey call, got %d", got)
	}
	if got := bailianUnitStateBool(t, &resp.State, "disabled"); !got.ValueBool() {
		t.Fatalf("the healthy control must persist disabled=true, got %+v", got)
	}
}

// ---------------------------------------------------------------------------
// A non-idempotent CreateApiKey POST answered 503 is submitted exactly once.
// ---------------------------------------------------------------------------

// TestUnitBailianApiKeyCreatePost503SubmitsOnce is the single-submission
// regression: the server committed the fictional submission but answers 503
// (the classic lost-response shape). CreateApiKey declares no
// idempotency/client token, so replaying an identical body would duplicate
// the submission and orphan the first. Both replay layers are removed: the
// POST carries autoRetry=false and no resource-level retry.Retry wraps it —
// exactly one POST, the failure is surfaced, and no key identity is
// persisted (a retry is a fresh submission the user reconciles).
func TestUnitBailianApiKeyCreatePost503SubmitsOnce(t *testing.T) {
	const workspaceId = "ws-fix-2"
	sink := &bailianPostBodySink{}
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/modelstudio/apikeys":
			sink.record(r)
			// The stimulus: the submission is committed server-side (it
			// would create a key) but the response is a 503, with the
			// ServiceUnavailable code in both envelope conventions so the
			// transport error classifies as retryable at a retry layer — the
			// precondition for a replay hazard.
			w.WriteHeader(http.StatusServiceUnavailable)
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"code":      "ServiceUnavailable",
				"Code":      "ServiceUnavailable",
				"message":   "code: 503, service unavailable (fix injected)",
				"Message":   "code: 503, service unavailable (fix injected)",
				"requestId": "req-fix-503",
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := bailianUnitResource(t, NewBailianApiKeyResource, apiClient)
	resourceSchema, planValue := bailianUnitCreatePlanValue(t, r, map[string]interface{}{
		"workspace_id": workspaceId,
		"description":  "fix regression key",
		"disabled":     false,
	})
	resp := bailianPermissionUnitRunCreate(t, r, resourceSchema, planValue)

	// The apply must error: the 503 failure is surfaced, not retried away.
	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose POST answers 503 must error the apply")
	}
	if text := bailianUnitErrorsText(resp.Diagnostics); !strings.Contains(text, "CreateApiKey") {
		t.Fatalf("the surfaced failure must name the CreateApiKey call, got: %s", text)
	}
	// Core assertion: exactly one submission. Neither the transport-level
	// autoRetry nor a resource-level retry.Retry may replay the
	// non-idempotent POST.
	if got := recorder.count("POST /modelstudio/apikeys"); got != 1 {
		t.Fatalf("the 503 must NOT replay the non-idempotent CreateApiKey POST, observed %d POST calls", got)
	}
	if bodies := sink.snapshot(); len(bodies) != 1 {
		t.Fatalf("expected exactly one captured POST body, got %d", len(bodies))
	}
	// No read-back runs after the failed submission.
	if got := recorder.count("GET /modelstudio/apikeys"); got != 0 {
		t.Fatalf("no GetApiKey read-back may run after a failed POST, observed %d GET calls", got)
	}
	// No key identity is persisted: the fallback state is written only after
	// a confirmed success, so the failed apply leaves the plan's unknown id
	// (a later retry is a fresh submission, not a claim on an unknown key).
	if got := bailianPermissionUnitStateString(t, &resp.State, "id"); !got.IsUnknown() {
		t.Fatalf("the failed create must persist no key identity, got id %q", got.ValueString())
	}
}

// bailianPostBodySink captures the POST bodies issued during the 503
// regression so the single-submission assertion is backed by the wire
// evidence. The httptest server serves requests on its own goroutine, so the
// capture is mutex-guarded.
type bailianPostBodySink struct {
	mu     sync.Mutex
	bodies [][]byte
}

func (s *bailianPostBodySink) record(r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bodies = append(s.bodies, body)
}

func (s *bailianPostBodySink) snapshot() [][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([][]byte(nil), s.bodies...)
}

// TestUnitBailianApiKeyUpdateReset* regress the single-submission contract of
// alicloud_bailian_api_key's Update step 2 (ResetApiKey, force_reset):
//
//   - ResetApiKey is a non-idempotent rotation with no idempotency/client
//     token (PUT /modelstudio/apikeys/{id}/reset declares no ClientToken and
//     PlainApiKey is only returned once upon reset), so a 5xx answered after
//     the server committed the rotation must not be replayed — neither by the
//     transport-level autoRetry nor by a resource-level retry.Retry. A replay
//     rotates the key again: the plaintext of the committed rotation is lost
//     with the failed response (the value only rides the response it failed
//     on) while the state still holds the invalidated old api_key_value,
//     because the partial-state write in Update step 2 only runs after a
//     confirmed success. Pre-fix the reset routed through the shared
//     bailianRoaPutRaw (retry.Retry + RoaPut(..., autoRetry=true)) and a
//     lost-response reset was replayed; bailianResetApiKey now submits
//     exactly once, mirroring the CreateApiKey mitigation.
//   - The surfaced failure carries the console-verification hint, and the
//     failed apply keeps the prior state values (the engine writes back the
//     prior state when the provider fails before any State.Set) — the user
//     reconciles the key's actual state before re-applying.
//   - A confirmed-success rotation still submits exactly once and persists
//     the new plaintext immediately (the partial-state write), so a failure
//     in a later step of the update cannot lose the only valid value.
//
// The scenarios mirror the QA-measured defect shapes: a sustained 503 (the
// lost-response case the pre-fix code replayed for the full 5-minute retry
// budget) and a first-call 5xx followed by a would-succeed replay (the
// pre-fix code re-submitted and silently rotated the key twice).
//
// Injection layer: the real framework Update over a local httptest transport
// with a real connectivity.AliyunClient (the emr-serverless-spark in-process
// pattern the permission regressions in this package already use), so the
// production request encoding, transport, error mapping and retry layers all
// run; only the far end is fictional. No cloud account is touched and every
// payload, id, token and error is fictional test data.
// ---------------------------------------------------------------------------
// Shared helpers. The framework/transport harness of
// service_alicloud_bailian_model_permission_test.go and the resource-generic
// plan/state builders of resource_bailian_api_key_unit_test.go are reused
// verbatim (bailianPermissionUnitTestClient / bailianPermissionUnitRecorder /
// bailianPermissionUnitSchemaAndType / bailianPermissionUnitStateString /
// bailianUnitResource / bailianUnitCreatePlanValue /
// bailianUnitReadStateValue / bailianUnitStateBool / bailianUnitErrorsText /
// bailianUnitWriteJSON); the Update driver added here follows the sae
// in-process Update idiom.
// ---------------------------------------------------------------------------

// bailianUnitRotationUpdate builds the plan/state pair of a rotation-only
// update of an enabled key: the only planned change is force_reset
// false→true. The id, workspace and description plan as their configured
// (unchanged) values, and every other Optional+Computed attribute arrives as
// the framework's unknown placeholder so the update's effective-auth merge
// falls back to the persisted state — the update therefore calls only
// ResetApiKey and, once it succeeds, the step-5 GetApiKey refresh.
func bailianUnitRotationUpdate(t *testing.T, r fwresource.Resource, id, oldValue string) (fwschema.Schema, tftypes.Value, tftypes.Value) {
	t.Helper()
	resourceSchema, planValue := bailianUnitCreatePlanValue(t, r, map[string]interface{}{
		"id":           id,
		"workspace_id": "ws-reset-1",
		"description":  "reset regression key",
		"force_reset":  true,
	})
	_, stateValue := bailianUnitReadStateValue(t, r, map[string]interface{}{
		"id":            id,
		"workspace_id":  "ws-reset-1",
		"description":   "reset regression key",
		"disabled":      false,
		"force_reset":   false,
		"api_key_value": oldValue,
	})
	return resourceSchema, planValue, stateValue
}

// bailianUnitRunUpdate drives the resource Update over the in-process
// transport. The response state starts as the prior state, which is what the
// engine keeps when the provider fails before any State.Set — so a regression
// can assert the persisted prior values after a mid-update failure.
func bailianUnitRunUpdate(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, planValue, stateValue tftypes.Value) *fwresource.UpdateResponse {
	t.Helper()
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), req, resp)
	return resp
}

// ---------------------------------------------------------------------------
// A sustained 503 on ResetApiKey is submitted exactly once.
// ---------------------------------------------------------------------------

// TestUnitBailianApiKeyUpdateReset503SubmitsOnce is the lost-response
// regression: the server committed the fictional rotation but answers 503
// (with the ServiceUnavailable code in both envelope conventions so a retry
// layer would classify it as retryable — the precondition for the replay
// hazard). ResetApiKey declares no idempotency/client token, so replaying
// the reset would rotate the key again and orphan the committed plaintext.
// The reset must be submitted exactly once, the failure surfaced (not
// retried away) with the console-verification hint, and the failed apply
// keeps the prior state: the old api_key_value and force_reset=false are
// what Terraform still holds, so the user reconciles the actual key state
// in the console before re-applying.
func TestUnitBailianApiKeyUpdateReset503SubmitsOnce(t *testing.T) {
	const apiKeyId = "ak-reset-1"
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "PUT" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId+"/reset":
			// The stimulus: the rotation is committed server-side (it would
			// rotate the key) but the response is a 503, with the
			// ServiceUnavailable code in both envelope conventions so the
			// transport error classifies as retryable at a retry layer — the
			// precondition for a replay hazard.
			w.WriteHeader(http.StatusServiceUnavailable)
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"code":      "ServiceUnavailable",
				"Code":      "ServiceUnavailable",
				"message":   "code: 503, service unavailable (fix injected)",
				"Message":   "code: 503, service unavailable (fix injected)",
				"requestId": "req-reset-503",
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := bailianUnitResource(t, NewBailianApiKeyResource, apiClient)
	resourceSchema, planValue, stateValue := bailianUnitRotationUpdate(t, r, apiKeyId, "sk-old-1")
	resp := bailianUnitRunUpdate(t, r, resourceSchema, planValue, stateValue)

	// The apply must error: the 503 failure is surfaced, not retried away.
	if !resp.Diagnostics.HasError() {
		t.Fatal("an update whose reset answers 503 must error the apply")
	}
	text := bailianUnitErrorsText(resp.Diagnostics)
	if !strings.Contains(text, "ResetApiKey") {
		t.Fatalf("the surfaced failure must name the ResetApiKey call, got: %s", text)
	}
	// The failure detail must point the user at the console, since the lost
	// response may have committed the rotation server-side.
	if !strings.Contains(text, "Model Studio console") {
		t.Fatalf("the surfaced failure must suggest verifying the key's actual state in the console, got: %s", text)
	}
	// Core assertion: exactly one submission. Neither the transport-level
	// autoRetry nor a resource-level retry.Retry may replay the
	// non-idempotent reset.
	if got := recorder.count("PUT /modelstudio/apikeys/" + apiKeyId + "/reset"); got != 1 {
		t.Fatalf("the 503 must NOT replay the non-idempotent ResetApiKey, observed %d reset calls", got)
	}
	// No read-back or UpdateApiKey runs after the failed reset.
	if got := recorder.count("GET /modelstudio/apikeys/" + apiKeyId); got != 0 {
		t.Fatalf("no GetApiKey refresh may run after a failed reset, observed %d GET calls", got)
	}
	if got := recorder.count("PUT /modelstudio/apikeys/" + apiKeyId); got != 0 {
		t.Fatalf("no UpdateApiKey may run after a failed reset, observed %d update PUT calls", got)
	}
	// The failed apply keeps the prior state: the old plaintext and the
	// un-rotated force_reset trigger. The partial-state write only runs after
	// a confirmed reset, so nothing here claims the rotation happened.
	if got := bailianPermissionUnitStateString(t, &resp.State, "api_key_value"); got.ValueString() != "sk-old-1" {
		t.Fatalf("the failed reset must keep the prior api_key_value in the state, got %q", got.ValueString())
	}
	if got := bailianUnitStateBool(t, &resp.State, "force_reset"); got.ValueBool() {
		t.Fatalf("the failed reset must keep force_reset=false in the state, got %+v", got)
	}
}

// ---------------------------------------------------------------------------
// A first-call 5xx answered by a would-succeed replay still fails fast.
// ---------------------------------------------------------------------------

// TestUnitBailianApiKeyUpdateReset500ThenSuccessFailsFast: the server answers
// the first reset with a 500 InternalError and every later call would
// succeed — the exact shape the pre-fix code replayed (QA measured two
// submissions for one planned rotation, silently rotating the key twice).
// The single-submission contract fails fast instead: the first failure
// surfaces, the would-succeed replay never leaves the client, and the state
// keeps the prior values.
func TestUnitBailianApiKeyUpdateReset500ThenSuccessFailsFast(t *testing.T) {
	const apiKeyId = "ak-reset-2"
	var mu sync.Mutex
	resetCalls := 0
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "PUT" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId+"/reset":
			mu.Lock()
			resetCalls++
			first := resetCalls == 1
			mu.Unlock()
			if first {
				w.WriteHeader(http.StatusInternalServerError)
				bailianUnitWriteJSON(t, w, map[string]interface{}{
					"code":      "InternalError",
					"Code":      "InternalError",
					"message":   "code: 500, internal error (fix injected)",
					"Message":   "code: 500, internal error (fix injected)",
					"requestId": "req-reset-500",
				})
				return
			}
			// The would-succeed replay: pre-fix the retry layers re-submitted
			// here and the rotation ran twice; the fixed code must never
			// reach it.
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"apiKey": map[string]interface{}{
					"apiKeyId":    apiKeyId,
					"apiKeyValue": "sk-unexpected-second-rotation",
				},
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := bailianUnitResource(t, NewBailianApiKeyResource, apiClient)
	resourceSchema, planValue, stateValue := bailianUnitRotationUpdate(t, r, apiKeyId, "sk-old-2")
	resp := bailianUnitRunUpdate(t, r, resourceSchema, planValue, stateValue)

	// The apply must error on the first failure instead of converging through
	// a silent extra rotation.
	if !resp.Diagnostics.HasError() {
		t.Fatal("an update whose first reset call answers 500 must error the apply, not replay into success")
	}
	if text := bailianUnitErrorsText(resp.Diagnostics); !strings.Contains(text, "ResetApiKey") {
		t.Fatalf("the surfaced failure must name the ResetApiKey call, got: %s", text)
	}
	// Core assertion: exactly one submission — the would-succeed second call
	// never happens.
	if got := recorder.count("PUT /modelstudio/apikeys/" + apiKeyId + "/reset"); got != 1 {
		t.Fatalf("the 500 must fail fast without replaying the reset, observed %d reset calls", got)
	}
	// No read-back runs after the failed reset.
	if got := recorder.count("GET /modelstudio/apikeys/" + apiKeyId); got != 0 {
		t.Fatalf("no GetApiKey refresh may run after a failed reset, observed %d GET calls", got)
	}
	// The prior plaintext stays; the would-be second rotation's value never
	// reaches the state.
	if got := bailianPermissionUnitStateString(t, &resp.State, "api_key_value"); got.ValueString() != "sk-old-2" {
		t.Fatalf("the failed reset must keep the prior api_key_value in the state, got %q", got.ValueString())
	}
}

// ---------------------------------------------------------------------------
// A successful rotation submits exactly once and persists the plaintext.
// ---------------------------------------------------------------------------

// TestUnitBailianApiKeyUpdateResetSuccessSubmitsOnce is the success control:
// the reset answers the new plaintext on the first call, the rotation is
// persisted immediately (the partial-state write of Update step 2 — the new
// plaintext with the planned force_reset), and the step-5 refresh keeps the
// captured plaintext while re-reading the served fields. Exactly one reset
// PUT and one GetApiKey; no UpdateApiKey, enable or disable, since the
// rotation is the only planned change.
func TestUnitBailianApiKeyUpdateResetSuccessSubmitsOnce(t *testing.T) {
	const apiKeyId = "ak-reset-3"
	apiClient, recorder := bailianPermissionUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "PUT" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId+"/reset":
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"apiKey": map[string]interface{}{
					"apiKeyId":    apiKeyId,
					"apiKeyValue": "sk-new-3",
				},
			})
		case r.Method == "GET" && r.URL.Path == "/modelstudio/apikeys/"+apiKeyId:
			// The read-back returns the served fields; the read-back copy of
			// apiKeyValue is masked (absent), so the captured plaintext from
			// the state wins.
			bailianUnitWriteJSON(t, w, map[string]interface{}{
				"apiKey": map[string]interface{}{
					"apiKeyId":      apiKeyId,
					"workspaceId":   "ws-reset-1",
					"workspaceName": "ws-reset",
					"description":   "reset regression key",
					"disabled":      false,
					"auth":          map[string]interface{}{"type": "All"},
					"createdBy":     "someone",
					"gmtCreate":     1760000000000,
				},
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})
	r := bailianUnitResource(t, NewBailianApiKeyResource, apiClient)
	resourceSchema, planValue, stateValue := bailianUnitRotationUpdate(t, r, apiKeyId, "sk-old-3")
	resp := bailianUnitRunUpdate(t, r, resourceSchema, planValue, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("the healthy control rotation must succeed, got %v", resp.Diagnostics)
	}
	// Exactly one reset submission and one read-back.
	if got := recorder.count("PUT /modelstudio/apikeys/" + apiKeyId + "/reset"); got != 1 {
		t.Fatalf("a successful rotation must submit the reset exactly once, observed %d reset calls", got)
	}
	if got := recorder.count("GET /modelstudio/apikeys/" + apiKeyId); got != 1 {
		t.Fatalf("a successful rotation must refresh the key exactly once, observed %d GET calls", got)
	}
	// The rotation is the only planned change: no auth/description update and
	// no enable/disable around it.
	for _, call := range []string{
		"PUT /modelstudio/apikeys/" + apiKeyId,
		"PUT /modelstudio/apikeys/" + apiKeyId + "/enable",
		"PUT /modelstudio/apikeys/" + apiKeyId + "/disable",
	} {
		if got := recorder.count(call); got != 0 {
			t.Fatalf("a rotation-only update must not call %s, observed %d calls", call, got)
		}
	}
	// The rotated plaintext is persisted (the masked read-back cannot supply
	// it) together with the planned force_reset.
	if got := bailianPermissionUnitStateString(t, &resp.State, "api_key_value"); got.ValueString() != "sk-new-3" {
		t.Fatalf("the successful rotation must persist the new api_key_value, got %q", got.ValueString())
	}
	if got := bailianUnitStateBool(t, &resp.State, "force_reset"); !got.ValueBool() {
		t.Fatalf("the successful rotation must persist force_reset=true, got %+v", got)
	}
	if got := bailianUnitStateBool(t, &resp.State, "disabled"); got.ValueBool() {
		t.Fatalf("the control keeps the key enabled, got disabled=%+v", got)
	}
}
