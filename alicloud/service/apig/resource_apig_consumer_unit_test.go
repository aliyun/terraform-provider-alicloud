// lintignore: S013
package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestUnitConsumerCreateId guards the CreateConsumer id extraction used by
// the F-03 recovery: a drifted response must normalize to an empty id so the
// caller runs the idempotent clientToken replay instead of writing a
// meaningless value into state.
func TestUnitConsumerCreateId(t *testing.T) {
	testCases := []struct {
		name     string
		response map[string]interface{}
		expected string
	}{
		{
			name:     "ContractResponse",
			response: map[string]interface{}{"data": map[string]interface{}{"consumerId": "cs-cvnjramm1hks1r3fmmug"}},
			expected: "cs-cvnjramm1hks1r3fmmug",
		},
		{
			name:     "MissingData",
			response: map[string]interface{}{"code": "Ok", "message": "success"},
			expected: "",
		},
		{
			name:     "DataWithoutConsumerId",
			response: map[string]interface{}{"data": map[string]interface{}{}},
			expected: "",
		},
		{
			name:     "NullData",
			response: map[string]interface{}{"data": nil},
			expected: "",
		},
		{
			name:     "NilResponse",
			response: nil,
			expected: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := consumerCreateId(tc.response); got != tc.expected {
				t.Errorf("consumerCreateId(%v) = %q, expected %q", tc.response, got, tc.expected)
			}
		})
	}
}

// TestUnitConsumerResponseRequestId guards the requestId extraction reported
// when a drifted CreateConsumer response must be escalated: a missing
// requestId stays distinguishable from an empty one.
func TestUnitConsumerResponseRequestId(t *testing.T) {
	testCases := []struct {
		name     string
		response map[string]interface{}
		expected string
	}{
		{
			name:     "RequestIdPresent",
			response: map[string]interface{}{"requestId": "00000000-0000-4000-8000-000000000001"},
			expected: "00000000-0000-4000-8000-000000000001",
		},
		{
			name:     "RequestIdAbsent",
			response: map[string]interface{}{"data": map[string]interface{}{}},
			expected: "<unknown>",
		},
		{
			name:     "NilResponse",
			response: nil,
			expected: "<unknown>",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := consumerResponseRequestId(tc.response); got != tc.expected {
				t.Errorf("consumerResponseRequestId(%v) = %q, expected %q", tc.response, got, tc.expected)
			}
		})
	}
}

// ---- fault-injection unit tests for the Create read-back recovery ----
//
// The Create path is exercised through the Framework Configure hook against
// a local HTTP endpoint that answers CreateConsumer and GetConsumer. The
// scenarios reproduced here decide what an errored apply leaves in state
// after CreateConsumer has already accepted the request: a read-back that
// fails outright, a read-back whose response drifted from the GetConsumer
// contract so it cannot be mapped into state, and the healthy control. What
// matters for each is whether the known consumer id survives into the
// partial state — without it the tainted resource cannot be destroyed and
// the next apply plans a re-create that duplicates the consumer.

// consumerCreateRequestLog counts the CreateConsumer POSTs and the
// GetConsumer GETs the resource dispatched and records the ids of the
// DeleteConsumer DELETEs, so a test can assert neither an idempotent replay
// nor a duplicate create was triggered and that a destroy targeted the
// consumer the partial state carries. CreateConsumer POSTs and UpdateConsumer
// PUTs are counted with their raw request bodies, so a test can assert
// exactly which fields each write request carried.
type consumerCreateRequestLog struct {
	mu           sync.Mutex
	creates      int
	createBodies []string
	createTokens []string
	reads        int
	deletes      []string
	updates      int
	updateBodies []string
}

// recordCreate records one CreateConsumer POST by its raw request body and
// the clientToken query parameter it carried.
func (l *consumerCreateRequestLog) recordCreate(body, token string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.creates++
	l.createBodies = append(l.createBodies, body)
	l.createTokens = append(l.createTokens, token)
}

func (l *consumerCreateRequestLog) recordRead() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.reads++
}

// recordDelete records one DeleteConsumer call by the consumer id it
// targeted — the path suffix of /v1/consumers/{id}.
func (l *consumerCreateRequestLog) recordDelete(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.deletes = append(l.deletes, id)
}

// recordUpdate records one UpdateConsumer PUT by its raw request body.
func (l *consumerCreateRequestLog) recordUpdate(body string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.updates++
	l.updateBodies = append(l.updateBodies, body)
}

func (l *consumerCreateRequestLog) createCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.creates
}

func (l *consumerCreateRequestLog) readCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reads
}

func (l *consumerCreateRequestLog) updateCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.updates
}

// updateBodiesSnapshot returns the raw bodies of the UpdateConsumer PUTs
// dispatched so far, in order.
func (l *consumerCreateRequestLog) updateBodiesSnapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.updateBodies...)
}

// createBodiesSnapshot returns the raw bodies of the CreateConsumer POSTs
// dispatched so far, in order.
func (l *consumerCreateRequestLog) createBodiesSnapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.createBodies...)
}

// createTokensSnapshot returns the clientToken query parameters of the
// CreateConsumer POSTs dispatched so far, in order, so a test can assert the
// idempotent replay carried the identical token instead of a fresh one.
func (l *consumerCreateRequestLog) createTokensSnapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.createTokens...)
}

func (l *consumerCreateRequestLog) deletedIds() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.deletes...)
}

// newConsumerCreateUnitClient builds a real client against a
// local HTTP server whose CreateConsumer always succeeds, whose DeleteConsumer
// always succeeds, and whose GetConsumer read-back behavior is decided by the
// readBack function's (status, body) answer.
func newConsumerCreateUnitClient(t *testing.T, readBack func() (int, string)) (*tfclient.AliyunClient, *consumerCreateRequestLog) {
	return newConsumerCreateUnitClientWithCreate(t, readBack, func(attempt int) (int, string) {
		return http.StatusOK, `{"code":"Ok","data":{"consumerId":"cs-unit-consumer"}}`
	})
}

// newConsumerCreateUnitClientWithCreate is newConsumerCreateUnitClient with a
// configurable CreateConsumer handler: the answer to the attempt-th POST — the
// original create and any idempotent clientToken replay alike — is decided by
// the create function, so a test can inject a create failure and watch the
// error path replay the identical request.
func newConsumerCreateUnitClientWithCreate(t *testing.T, readBack func() (int, string), create func(attempt int) (int, string)) (*tfclient.AliyunClient, *consumerCreateRequestLog) {
	t.Helper()
	requests := &consumerCreateRequestLog{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/consumers":
			body, readErr := io.ReadAll(r.Body)
			if readErr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"InternalError","message":"reading the create body failed"}`))
				return
			}
			requests.recordCreate(string(body), r.URL.Query().Get("clientToken"))
			status, respBody := create(requests.createCount())
			w.WriteHeader(status)
			_, _ = w.Write([]byte(respBody))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/consumers/"):
			requests.recordRead()
			status, body := readBack()
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/v1/consumers/"):
			body, readErr := io.ReadAll(r.Body)
			if readErr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"InternalError","message":"reading the update body failed"}`))
				return
			}
			requests.recordUpdate(string(body))
			_, _ = w.Write([]byte(`{"code":"Ok"}`))
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/consumers/"):
			requests.recordDelete(strings.TrimPrefix(r.URL.Path, "/v1/consumers/"))
			_, _ = w.Write([]byte(`{"code":"Ok"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	}))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return client, requests
}

// newConsumerCreateUnitResource injects the mock client into the resource
// through the Framework Configure hook and returns the resource together
// with the schema and the object type used to build the plan and inspect the
// written state.
func newConsumerCreateUnitResource(t *testing.T, client *tfclient.AliyunClient) (*consumerResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &consumerResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return r, schemaResp.Schema, objType
}

// consumerCreateUnitValue builds the apply-time Config (only the configured
// attributes are concrete) or Plan (Terraform marks every computed attribute
// unknown before apply) as a tftypes value of the resource's object type.
// The identity-config blocks stay null, like a configuration that does not
// set them.
func consumerCreateUnitValue(objType tftypes.Object, plan bool) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["name"] = tftypes.NewValue(tftypes.String, "unit-consumer")
	if plan {
		for _, name := range []string{"id", "consumer_id", "description", "enable",
			"deploy_status", "create_timestamp", "update_timestamp", "consumer_groups"} {
			values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
		}
	}
	return tftypes.NewValue(objType, values)
}

// consumerCreateUnitRun runs the real Create with the built plan against the
// mock-backed resource. The response state starts as the null object — the
// state a fresh resource's create begins from — so whatever Create leaves
// there is exactly what an errored apply would persist.
func consumerCreateUnitRun(t *testing.T, r *consumerResource, schema fwschema.Schema, objType tftypes.Object) *fwresource.CreateResponse {
	t.Helper()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: consumerCreateUnitValue(objType, false)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: consumerCreateUnitValue(objType, true)},
	}, resp)
	return resp
}

// consumerCreateUnitStateString reads one string attribute out of the
// response state, distinguishing a concrete value from null and unknown.
func consumerCreateUnitStateString(t *testing.T, state tfsdk.State, name string) (value string, null, unknown bool) {
	t.Helper()
	var v types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return v.ValueString(), v.IsNull(), v.IsUnknown()
}

// consumerCreateUnitStateInt64 reads one int64 attribute out of the response
// state, distinguishing a concrete value from null and unknown.
func consumerCreateUnitStateInt64(t *testing.T, state tfsdk.State, name string) (value int64, null, unknown bool) {
	t.Helper()
	var v types.Int64
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return v.ValueInt64(), v.IsNull(), v.IsUnknown()
}

// consumerCreateUnitHealthyObject is the contract-shaped GetConsumer object
// for the created consumer.
func consumerCreateUnitHealthyObject() map[string]interface{} {
	return map[string]interface{}{
		"consumerId":      "cs-unit-consumer",
		"name":            "unit-consumer",
		"description":     "unit description",
		"deployStatus":    "deployed",
		"enable":          true,
		"createTimestamp": 1712345678000,
		"updateTimestamp": 1712345678001,
		"consumerGroups":  []interface{}{},
	}
}

// consumerCreateUnitReadBackBody marshals a GetConsumer envelope whose $.data
// is the given object.
func consumerCreateUnitReadBackBody(object map[string]interface{}) string {
	body, err := json.Marshal(map[string]interface{}{"code": "Ok", "data": object})
	if err != nil {
		// A map of strings and basic values always marshals; the caller owns
		// the failure if it somehow does not.
		return `{"code":"Ok"}`
	}
	return string(body)
}

// TestUnitConsumerCreateReadBackHappyPath is the control: CreateConsumer
// succeeds and GetConsumer returns the contract-shaped object. The state
// must carry the id and the read-back values, and neither an idempotent
// replay nor a duplicate create may be dispatched.
func TestUnitConsumerCreateReadBackHappyPath(t *testing.T) {
	healthy := consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, healthy
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := consumerCreateUnitRun(t, r, schema, objType)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("the healthy read-back must write the state")
	}
	if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "cs-unit-consumer" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want cs-unit-consumer", id, null, unknown)
	}
	if consumerId, null, unknown := consumerCreateUnitStateString(t, resp.State, "consumer_id"); consumerId != "cs-unit-consumer" || null || unknown {
		t.Fatalf("consumer_id = %q (null=%v, unknown=%v), want cs-unit-consumer", consumerId, null, unknown)
	}
	if name, null, unknown := consumerCreateUnitStateString(t, resp.State, "name"); name != "unit-consumer" || null || unknown {
		t.Fatalf("name = %q (null=%v, unknown=%v), want unit-consumer", name, null, unknown)
	}
	if status, null, unknown := consumerCreateUnitStateString(t, resp.State, "deploy_status"); status != "deployed" || null || unknown {
		t.Fatalf("deploy_status = %q (null=%v, unknown=%v), want deployed", status, null, unknown)
	}
	if ts, null, unknown := consumerCreateUnitStateInt64(t, resp.State, "create_timestamp"); ts != 1712345678000 || null || unknown {
		t.Fatalf("create_timestamp = %d (null=%v, unknown=%v), want 1712345678000", ts, null, unknown)
	}
	if got := requests.createCount(); got != 1 {
		t.Fatalf("create requests = %d, want 1", got)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1", got)
	}
}

// TestUnitConsumerCreateGetConsumerFailureKeepsId reproduces the read-back
// failure after a successful create: CreateConsumer accepted the request,
// but the GetConsumer read-back fails — here with HTTP 200 whose $.data is
// missing, which describeConsumer surfaces as an explicit envelope-drift
// error (not a NotFound: only HTTP 404 or the deletion code proves absence).
// The consumer exists, so the errored apply must still record the id in the
// partial state: the tainted resource stays destroyable, and no idempotent
// create replay is triggered on this path.
func TestUnitConsumerCreateGetConsumerFailureKeepsId(t *testing.T) {
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, `{"code":"Ok"}`
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := consumerCreateUnitRun(t, r, schema, objType)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a failed read-back must fail the create")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("the consumer exists; the errored apply must keep the id in the partial state")
	}
	if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "cs-unit-consumer" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want cs-unit-consumer", id, null, unknown)
	}
	if consumerId, null, unknown := consumerCreateUnitStateString(t, resp.State, "consumer_id"); consumerId != "cs-unit-consumer" || null || unknown {
		t.Fatalf("consumer_id = %q (null=%v, unknown=%v), want cs-unit-consumer", consumerId, null, unknown)
	}
	// The partial state is built from the configuration, not the plan: the
	// plan's computed values are Unknown until the read-back makes them
	// concrete, and an apply result carrying Unknown cannot be persisted as
	// the tainted state, so the failed read-back leaves them null.
	if _, null, unknown := consumerCreateUnitStateString(t, resp.State, "deploy_status"); !null || unknown {
		t.Fatal("deploy_status must be null in the partial state, the read-back failed")
	}
	if got := requests.createCount(); got != 1 {
		t.Fatalf("create requests = %d, want 1", got)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1", got)
	}
}

// TestUnitConsumerCreateStateDriftKeepsId reproduces the contract-drift
// variant: CreateConsumer accepted the request and GetConsumer answered with
// an object, but the object drifted from the GetConsumer contract so
// consumerState cannot map it (a missing name, or a timestamp that arrives
// as a string). The consumer exists all the same, so the errored apply must
// still record the id in the partial state — otherwise the tainted resource
// cannot be destroyed and the next apply plans a re-create that duplicates
// the consumer. These are simulated service contract drifts, not inputs the
// real API is known to produce; the assertion is about what the provider
// does with the id it already holds.
func TestUnitConsumerCreateStateDriftKeepsId(t *testing.T) {
	testCases := []struct {
		name   string
		object map[string]interface{}
	}{
		{
			name: "MissingName",
			object: func() map[string]interface{} {
				object := consumerCreateUnitHealthyObject()
				delete(object, "name")
				return object
			}(),
		},
		{
			name: "TimestampAsString",
			object: func() map[string]interface{} {
				object := consumerCreateUnitHealthyObject()
				object["createTimestamp"] = "1712345678000"
				return object
			}(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body := consumerCreateUnitReadBackBody(tc.object)
			client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
				return http.StatusOK, body
			})
			r, schema, objType := newConsumerCreateUnitResource(t, client)

			resp := consumerCreateUnitRun(t, r, schema, objType)

			if !resp.Diagnostics.HasError() {
				t.Fatal("a drifted GetConsumer response must fail the create")
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("the consumer exists; the errored apply must keep the id in the partial state")
			}
			if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "cs-unit-consumer" || null || unknown {
				t.Fatalf("id = %q (null=%v, unknown=%v), want cs-unit-consumer", id, null, unknown)
			}
			if consumerId, null, unknown := consumerCreateUnitStateString(t, resp.State, "consumer_id"); consumerId != "cs-unit-consumer" || null || unknown {
				t.Fatalf("consumer_id = %q (null=%v, unknown=%v), want cs-unit-consumer", consumerId, null, unknown)
			}
			// Mirrors the read-back failure branch: the partial state comes
			// from the configuration, so a value the drifted response could
			// not confirm is null, never Unknown.
			if _, null, unknown := consumerCreateUnitStateString(t, resp.State, "deploy_status"); !null || unknown {
				t.Fatal("deploy_status must be null in the partial state, the drifted read-back could not map it")
			}
			if got := requests.createCount(); got != 1 {
				t.Fatalf("create requests = %d, want 1", got)
			}
			if got := requests.readCount(); got != 1 {
				t.Fatalf("read requests = %d, want 1", got)
			}
		})
	}
}

// ---- description explicit-empty semantics tests ----
//
// The settled semantics of `description` (Optional, Computed,
// UseStateForUnknown): an explicitly configured empty description is sent
// verbatim in the request body — UpdateConsumer clears the remote
// description when it receives description "" (verified against the real
// service) — and CreateConsumer accepts the empty value the same way. The
// apply then pins the configured empty value back into state, but only when
// the read-back reports no description: the remote answer is null exactly
// when the cleared value is what the service holds, so pinning keeps the
// state equal to the plan without masking. A remote description that
// diverges after the write is reported truthfully, so the next plan offers
// the clearing update again instead of hiding the drift.

// consumerDescriptionUnitValue builds the apply-time Config or Plan for a
// configuration whose description is the explicit value — including the empty
// string, which stays known in the plan because the attribute is set in the
// configuration; only unset Optional+Computed attributes plan as Unknown.
func consumerDescriptionUnitValue(objType tftypes.Object, description string, plan bool) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["name"] = tftypes.NewValue(tftypes.String, "unit-consumer")
	values["description"] = tftypes.NewValue(tftypes.String, description)
	if plan {
		for _, name := range []string{"id", "consumer_id", "enable",
			"deploy_status", "create_timestamp", "update_timestamp", "consumer_groups"} {
			values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
		}
	}
	return tftypes.NewValue(objType, values)
}

// consumerDescriptionUnitPriorState builds the wholly-known state of an
// applied consumer carrying the given description.
func consumerDescriptionUnitPriorState(objType tftypes.Object, description string) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, "cs-unit-consumer")
	values["consumer_id"] = tftypes.NewValue(tftypes.String, "cs-unit-consumer")
	values["name"] = tftypes.NewValue(tftypes.String, "unit-consumer")
	values["description"] = tftypes.NewValue(tftypes.String, description)
	values["enable"] = tftypes.NewValue(tftypes.Bool, true)
	values["deploy_status"] = tftypes.NewValue(tftypes.String, "deployed")
	values["create_timestamp"] = tftypes.NewValue(tftypes.Number, int64(1712345678000))
	values["update_timestamp"] = tftypes.NewValue(tftypes.Number, int64(1712345678001))
	return tftypes.NewValue(objType, values)
}

// TestUnitConsumerUpdateExplicitEmptyDescriptionClears is the clearing
// scenario: the configuration sets description to the empty string while the
// remote consumer carries a description. UpdateConsumer must send the empty
// value verbatim — the service clears the remote description when it receives
// description "" — and the cleared read-back leaves the state equal to the
// plan. Omitting the field from the body would silently keep the remote
// description while the state claims "", the divergence 266200584 reported.
func TestUnitConsumerUpdateExplicitEmptyDescriptionClears(t *testing.T) {
	object := consumerCreateUnitHealthyObject()
	delete(object, "description")
	remote := consumerCreateUnitReadBackBody(object)
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: consumerDescriptionUnitValue(objType, "", false)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: consumerDescriptionUnitValue(objType, "", true)},
		State:  tfsdk.State{Schema: schema, Raw: consumerDescriptionUnitPriorState(objType, "unit description")},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", resp.Diagnostics)
	}
	if description, null, unknown := consumerCreateUnitStateString(t, resp.State, "description"); description != "" || null || unknown {
		t.Fatalf("description = %q (null=%v, unknown=%v), want the cleared empty string equal to the plan", description, null, unknown)
	}
	if name, null, unknown := consumerCreateUnitStateString(t, resp.State, "name"); name != "unit-consumer" || null || unknown {
		t.Fatalf("name = %q (null=%v, unknown=%v), want unit-consumer", name, null, unknown)
	}
	if got := requests.updateCount(); got != 1 {
		t.Fatalf("update requests = %d, want 1", got)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1", got)
	}
	bodies := requests.updateBodiesSnapshot()
	if len(bodies) != 1 {
		t.Fatalf("recorded update bodies = %d, want 1", len(bodies))
	}
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(bodies[0]), &body); err != nil {
		t.Fatalf("decoding the UpdateConsumer body %q: %s", bodies[0], err)
	}
	if value, present := body["description"]; !present || value != "" {
		t.Fatalf("UpdateConsumer body %q must carry description \"\" verbatim to clear the remote value, got %v (present=%v)", bodies[0], value, present)
	}
}

// consumerUpdateCredentialsUnitValues builds the plan and the prior state of
// an update whose configuration still carries the identity blocks but omits
// every Optional+Computed credential field: the plan holds those fields as
// Unknown while the prior state carries the credentials the create
// generated. The description changes, so the update has a real mutation to
// send besides the identity echo.
func consumerUpdateCredentialsUnitValues(t *testing.T, objType tftypes.Object) (tftypes.Value, tftypes.Value) {
	t.Helper()
	akskList, ok := objType.AttributeTypes["ak_sk_identity_configs"].(tftypes.List)
	if !ok {
		t.Fatalf("ak_sk_identity_configs type is %T, want tftypes.List", objType.AttributeTypes["ak_sk_identity_configs"])
	}
	akskObj, ok := akskList.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("ak_sk_identity_configs element type is %T, want tftypes.Object", akskList.ElementType)
	}
	akskEntry := func(typeValue, generateMode, ak, sk interface{}) tftypes.Value {
		return tftypes.NewValue(akskObj, map[string]tftypes.Value{
			"type":          tftypes.NewValue(tftypes.String, typeValue),
			"generate_mode": tftypes.NewValue(tftypes.String, generateMode),
			"ak":            tftypes.NewValue(tftypes.String, ak),
			"sk":            tftypes.NewValue(tftypes.String, sk),
		})
	}
	planAkSk := tftypes.NewValue(akskList, []tftypes.Value{akskEntry(tftypes.UnknownValue, "System", tftypes.UnknownValue, tftypes.UnknownValue)})
	stateAkSk := tftypes.NewValue(akskList, []tftypes.Value{akskEntry("AkSk", "System", "ak-unit", "sk-unit")})

	apikeyObj, ok := objType.AttributeTypes["apikey_identity_config"].(tftypes.Object)
	if !ok {
		t.Fatalf("apikey_identity_config type is %T, want tftypes.Object", objType.AttributeTypes["apikey_identity_config"])
	}
	sourcesList, ok := apikeyObj.AttributeTypes["apikey_sources"].(tftypes.List)
	if !ok {
		t.Fatalf("apikey_sources type is %T, want tftypes.List", apikeyObj.AttributeTypes["apikey_sources"])
	}
	sourcesObj, ok := sourcesList.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("apikey_sources element type is %T, want tftypes.Object", sourcesList.ElementType)
	}
	sourceEntry := func(source, value interface{}) tftypes.Value {
		return tftypes.NewValue(sourcesObj, map[string]tftypes.Value{
			"source": tftypes.NewValue(tftypes.String, source),
			"value":  tftypes.NewValue(tftypes.String, value),
		})
	}
	credsList, ok := apikeyObj.AttributeTypes["credentials"].(tftypes.List)
	if !ok {
		t.Fatalf("credentials type is %T, want tftypes.List", apikeyObj.AttributeTypes["credentials"])
	}
	credsObj, ok := credsList.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("credentials element type is %T, want tftypes.Object", credsList.ElementType)
	}
	credEntry := func(generateMode, apikey interface{}) tftypes.Value {
		return tftypes.NewValue(credsObj, map[string]tftypes.Value{
			"generate_mode": tftypes.NewValue(tftypes.String, generateMode),
			"apikey":        tftypes.NewValue(tftypes.String, apikey),
		})
	}
	apikeyConfigValue := func(entryType, sourceValue, apikey interface{}) tftypes.Value {
		return tftypes.NewValue(apikeyObj, map[string]tftypes.Value{
			"type":           tftypes.NewValue(tftypes.String, entryType),
			"apikey_source":  tftypes.NewValue(apikeyObj.AttributeTypes["apikey_source"], nil),
			"apikey_sources": tftypes.NewValue(sourcesList, []tftypes.Value{sourceEntry("Header", sourceValue)}),
			"credentials":    tftypes.NewValue(credsList, []tftypes.Value{credEntry("System", apikey)}),
		})
	}
	planApikey := apikeyConfigValue(tftypes.UnknownValue, tftypes.UnknownValue, tftypes.UnknownValue)
	stateApikey := apikeyConfigValue("Apikey", "X-Api-Key", "apikey-unit")

	planValues := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attrType, nil)
		stateValues[name] = tftypes.NewValue(attrType, nil)
	}
	for _, values := range []map[string]tftypes.Value{planValues, stateValues} {
		values["name"] = tftypes.NewValue(tftypes.String, "unit-consumer")
	}
	planValues["ak_sk_identity_configs"] = planAkSk
	planValues["apikey_identity_config"] = planApikey
	stateValues["ak_sk_identity_configs"] = stateAkSk
	stateValues["apikey_identity_config"] = stateApikey

	planValues["description"] = tftypes.NewValue(tftypes.String, "unit description updated")
	for _, name := range []string{"id", "consumer_id", "enable", "deploy_status",
		"create_timestamp", "update_timestamp", "consumer_groups"} {
		planValues[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
	}
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cs-unit-consumer")
	stateValues["consumer_id"] = tftypes.NewValue(tftypes.String, "cs-unit-consumer")
	stateValues["description"] = tftypes.NewValue(tftypes.String, "unit description")
	stateValues["enable"] = tftypes.NewValue(tftypes.Bool, true)
	stateValues["deploy_status"] = tftypes.NewValue(tftypes.String, "deployed")
	stateValues["create_timestamp"] = tftypes.NewValue(tftypes.Number, int64(1712345678000))
	stateValues["update_timestamp"] = tftypes.NewValue(tftypes.Number, int64(1712345678001))
	stateValues["consumer_groups"] = tftypes.NewValue(objType.AttributeTypes["consumer_groups"], []tftypes.Value{})

	return tftypes.NewValue(objType, planValues), tftypes.NewValue(objType, stateValues)
}

// TestUnitConsumerUpdateOmittedCredentialsBackfilledIntoBody pins the F-02
// fix: UpdateConsumer replaces the whole identity record, so an update whose
// configuration omits the Optional+Computed credential fields (plan value
// Unknown) must copy the prior state credentials into the request — a
// description-only change must not rotate or clear the ak/sk, the apikey,
// the apikey type, or the header source value. Without the backfill the
// request body dropped those fields and the real service regenerated the
// credentials silently (consumer cs-dcl65r6m1hkrdubq66a0).
func TestUnitConsumerUpdateOmittedCredentialsBackfilledIntoBody(t *testing.T) {
	object := consumerCreateUnitHealthyObject()
	object["description"] = "unit description updated"
	object["akSkIdentityConfigs"] = []interface{}{map[string]interface{}{
		"type": "AkSk", "generateMode": "System", "ak": "ak-unit", "sk": "sk-unit",
	}}
	object["apiKeyIdentityConfig"] = map[string]interface{}{
		"type": "Apikey",
		"apikeySources": []interface{}{map[string]interface{}{
			"source": "Header", "value": "X-Api-Key",
		}},
		"credentials": []interface{}{map[string]interface{}{
			"generateMode": "System", "apikey": "apikey-unit",
		}},
	}
	remote := consumerCreateUnitReadBackBody(object)
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	planValue, stateValue := consumerUpdateCredentialsUnitValues(t, objType)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: stateValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", resp.Diagnostics)
	}
	bodies := requests.updateBodiesSnapshot()
	if len(bodies) != 1 {
		t.Fatalf("recorded update bodies = %d, want 1", len(bodies))
	}
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(bodies[0]), &body); err != nil {
		t.Fatalf("decoding the UpdateConsumer body %q: %s", bodies[0], err)
	}
	if value, present := body["description"]; !present || value != "unit description updated" {
		t.Fatalf("UpdateConsumer body %q must carry the changed description, got %v (present=%v)", bodies[0], value, present)
	}
	aksk, ok := body["akSkIdentityConfigs"].([]interface{})
	if !ok || len(aksk) != 1 {
		t.Fatalf("UpdateConsumer body %q must carry the single ak_sk entry, got %v", bodies[0], body["akSkIdentityConfigs"])
	}
	akskEntry, ok := aksk[0].(map[string]interface{})
	if !ok {
		t.Fatalf("ak_sk entry is %T, want a JSON object", aksk[0])
	}
	for key, want := range map[string]interface{}{
		"type": "AkSk", "generateMode": "System", "ak": "ak-unit", "sk": "sk-unit",
	} {
		if got, present := akskEntry[key]; !present || got != want {
			t.Fatalf("ak_sk entry %v must carry %s=%v backfilled from the prior state, got %v (present=%v)", akskEntry, key, want, got, present)
		}
	}
	apikey, ok := body["apikeyIdentityConfig"].(map[string]interface{})
	if !ok {
		t.Fatalf("UpdateConsumer body %q must carry the apikey identity config, got %v", bodies[0], body["apikeyIdentityConfig"])
	}
	if got, present := apikey["type"]; !present || got != "Apikey" {
		t.Fatalf("apikey identity config must carry type=Apikey backfilled from the prior state, got %v (present=%v)", got, present)
	}
	sources, ok := apikey["apikeySources"].([]interface{})
	if !ok || len(sources) != 1 {
		t.Fatalf("apikey identity config %v must carry the single apikey source", apikey)
	}
	source, ok := sources[0].(map[string]interface{})
	if !ok {
		t.Fatalf("apikey source is %T, want a JSON object", sources[0])
	}
	for key, want := range map[string]interface{}{
		"source": "Header", "value": "X-Api-Key",
	} {
		if got, present := source[key]; !present || got != want {
			t.Fatalf("apikey source %v must carry %s=%v backfilled from the prior state, got %v (present=%v)", source, key, want, got, present)
		}
	}
	credentials, ok := apikey["credentials"].([]interface{})
	if !ok || len(credentials) != 1 {
		t.Fatalf("apikey identity config %v must carry the single credential", apikey)
	}
	credential, ok := credentials[0].(map[string]interface{})
	if !ok {
		t.Fatalf("credential is %T, want a JSON object", credentials[0])
	}
	for key, want := range map[string]interface{}{
		"generateMode": "System", "apikey": "apikey-unit",
	} {
		if got, present := credential[key]; !present || got != want {
			t.Fatalf("credential %v must carry %s=%v backfilled from the prior state, got %v (present=%v)", credential, key, want, got, present)
		}
	}

	// The credentials must also survive into the written state, paired from
	// the read-back, so a refresh after the update does not plan a change.
	stateChecks := []struct {
		attributePath path.Path
		want          string
	}{
		{path.Root("ak_sk_identity_configs").AtListIndex(0).AtName("ak"), "ak-unit"},
		{path.Root("ak_sk_identity_configs").AtListIndex(0).AtName("sk"), "sk-unit"},
		{path.Root("ak_sk_identity_configs").AtListIndex(0).AtName("type"), "AkSk"},
		{path.Root("apikey_identity_config").AtName("type"), "Apikey"},
		{path.Root("apikey_identity_config").AtName("credentials").AtListIndex(0).AtName("apikey"), "apikey-unit"},
	}
	for _, check := range stateChecks {
		var value types.String
		if diags := resp.State.GetAttribute(context.Background(), check.attributePath, &value); diags.HasError() {
			t.Fatalf("reading state attribute %s: %v", check.attributePath, diags)
		}
		if value.ValueString() != check.want || value.IsNull() || value.IsUnknown() {
			t.Fatalf("state attribute %s = %q (null=%v, unknown=%v), want the kept %q", check.attributePath, value.ValueString(), value.IsNull(), value.IsUnknown(), check.want)
		}
	}
}

// consumerIdentityUnitSeedState runs the real Read against a remote object
// that carries an identity config, so the returned state holds the block the
// read-back builds — the shape a refresh produces, not a hand-rolled one. The
// update tests that remove a block use this as their prior state. The Read is
// served by the helper's own mock so the counting mock of the update itself
// stays clean.
func consumerIdentityUnitSeedState(t *testing.T, object map[string]interface{}) tftypes.Value {
	t.Helper()
	remote := consumerCreateUnitReadBackBody(object)
	client, _ := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)
	priorState := consumerDescriptionUnitPriorState(objType, "unit description")
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: priorState}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: schema, Raw: priorState},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("seeding the prior state through Read: %v", resp.Diagnostics)
	}
	return resp.State.Raw
}

// TestUnitConsumerUpdateJwtRemovalRejected pins the F-01 contract for
// jwt_identity_config: UpdateConsumer keeps the old record when the request
// omits the key, so removing the block from the configuration cannot be
// applied in place — the update must be rejected with guidance to recreate
// the consumer instead of silently keeping the old JWT identity while the
// state diverges from the plan.
func TestUnitConsumerUpdateJwtRemovalRejected(t *testing.T) {
	object := consumerCreateUnitHealthyObject()
	object["jwtIdentityConfig"] = map[string]interface{}{
		"type": "Jwt", "secretType": "Symmetry",
		"jwks": `{"keys":[{"kty":"oct","k":"dW5pdC1rZXk=","alg":"HS256","use":"sig"}]}`,
	}
	remote := consumerCreateUnitReadBackBody(object)
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	// The prior state carries the jwt block the refresh built; the plan drops
	// the block from the configuration.
	priorState := consumerIdentityUnitSeedState(t, object)
	planValue := consumerDescriptionUnitValue(objType, "unit description updated", true)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: priorState},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("removing jwt_identity_config from the configuration must be rejected")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "jwt_identity_config cannot be removed") {
		t.Fatalf("the rejection must name the block: %s", joined)
	}
	if !strings.Contains(joined, "-replace") {
		t.Fatalf("the rejection must point at recreating the consumer: %s", joined)
	}
	// The refusal must happen before the request: no UpdateConsumer, and the
	// seeding Read is served by a separate mock so the counts stay clean.
	if got := requests.updateCount(); got != 0 {
		t.Fatalf("update requests = %d, want 0: a refused removal must not reach the API", got)
	}
	if got := requests.readCount(); got != 0 {
		t.Fatalf("read requests = %d, want 0: a refused removal must not read back", got)
	}
}

// TestUnitConsumerUpdateApikeyRemovalRejected is the apikey_identity_config
// half of the same F-01 contract: the block cannot be cleared in place, so the
// removal is rejected before any request is dispatched.
func TestUnitConsumerUpdateApikeyRemovalRejected(t *testing.T) {
	object := consumerCreateUnitHealthyObject()
	object["apiKeyIdentityConfig"] = map[string]interface{}{
		"type": "Apikey",
		"apikeySources": []interface{}{map[string]interface{}{
			"source": "Header", "value": "X-Api-Key",
		}},
		"credentials": []interface{}{map[string]interface{}{
			"generateMode": "System", "apikey": "apikey-unit",
		}},
	}
	remote := consumerCreateUnitReadBackBody(object)
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	priorState := consumerIdentityUnitSeedState(t, object)
	planValue := consumerDescriptionUnitValue(objType, "unit description updated", true)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: priorState},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("removing apikey_identity_config from the configuration must be rejected")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "apikey_identity_config cannot be removed") {
		t.Fatalf("the rejection must name the block: %s", joined)
	}
	if got := requests.updateCount(); got != 0 {
		t.Fatalf("update requests = %d, want 0: a refused removal must not reach the API", got)
	}
}

// consumerAkSkUnitPriorState builds the wholly-known state of an applied
// consumer carrying a single ak/sk identity entry, the starting point for an
// update whose configuration drops the block.
func consumerAkSkUnitPriorState(t *testing.T, objType tftypes.Object) tftypes.Value {
	t.Helper()
	akskList, ok := objType.AttributeTypes["ak_sk_identity_configs"].(tftypes.List)
	if !ok {
		t.Fatalf("ak_sk_identity_configs type is %T, want tftypes.List", objType.AttributeTypes["ak_sk_identity_configs"])
	}
	akskObj, ok := akskList.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("ak_sk_identity_configs element type is %T, want tftypes.Object", akskList.ElementType)
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, "cs-unit-consumer")
	values["consumer_id"] = tftypes.NewValue(tftypes.String, "cs-unit-consumer")
	values["name"] = tftypes.NewValue(tftypes.String, "unit-consumer")
	values["description"] = tftypes.NewValue(tftypes.String, "unit description")
	values["enable"] = tftypes.NewValue(tftypes.Bool, true)
	values["deploy_status"] = tftypes.NewValue(tftypes.String, "deployed")
	values["create_timestamp"] = tftypes.NewValue(tftypes.Number, int64(1712345678000))
	values["update_timestamp"] = tftypes.NewValue(tftypes.Number, int64(1712345678001))
	values["ak_sk_identity_configs"] = tftypes.NewValue(akskList, []tftypes.Value{
		tftypes.NewValue(akskObj, map[string]tftypes.Value{
			"type":          tftypes.NewValue(tftypes.String, "AkSk"),
			"generate_mode": tftypes.NewValue(tftypes.String, "System"),
			"ak":            tftypes.NewValue(tftypes.String, "ak-unit"),
			"sk":            tftypes.NewValue(tftypes.String, "sk-unit"),
		}),
	})
	return tftypes.NewValue(objType, values)
}

// TestUnitConsumerUpdateAkSkRemovalClearsExplicitly is the ak_sk half of the
// F-01 contract, and the one the API can actually serve: removing all entries
// must reach the server as an explicit empty list — consumerFillMutableBody
// omits the key for an empty list, which the server reads as "keep the old
// records", so the update spells the empty list out itself.
func TestUnitConsumerUpdateAkSkRemovalClearsExplicitly(t *testing.T) {
	// The read-back after the update reports the consumer without ak/sk
	// entries — the cleared remote state.
	cleared := consumerCreateUnitHealthyObject()
	cleared["description"] = "unit description updated"
	remote := consumerCreateUnitReadBackBody(cleared)
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	// The prior state carries one ak/sk entry; the plan drops the block.
	stateValue := consumerAkSkUnitPriorState(t, objType)
	planValue := consumerDescriptionUnitValue(objType, "unit description updated", true)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: stateValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", resp.Diagnostics)
	}
	bodies := requests.updateBodiesSnapshot()
	if len(bodies) != 1 {
		t.Fatalf("recorded update bodies = %d, want 1", len(bodies))
	}
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(bodies[0]), &body); err != nil {
		t.Fatalf("decoding the UpdateConsumer body %q: %s", bodies[0], err)
	}
	value, present := body["akSkIdentityConfigs"]
	if !present {
		t.Fatalf("UpdateConsumer body %q must carry the explicit empty akSkIdentityConfigs list, got the key omitted", bodies[0])
	}
	if entries, ok := value.([]interface{}); !ok || len(entries) != 0 {
		t.Fatalf("UpdateConsumer body %q must carry akSkIdentityConfigs as an empty list, got %v", bodies[0], value)
	}
	if got := requests.updateCount(); got != 1 {
		t.Fatalf("update requests = %d, want 1", got)
	}
}

// TestUnitConsumerApikeyCredentialsStateAlignment pins the F-03 state
// alignment of consumerApikeyCredentialsState in both directions: credentials
// the read-back dropped stay in the state so a refresh does not plan a
// spurious removal, and credentials the server materialised without any
// configuration are suppressed so the state does not carry blocks the plan
// does not. Within a paired entry, fields the read-back omitted fall back to
// the configured value — Unknown values excepted, which would fail the apply
// with an inconsistent state.
func TestUnitConsumerApikeyCredentialsStateAlignment(t *testing.T) {
	source := []consumerApikeyCredentialModel{
		{GenerateMode: types.StringValue("System"), Apikey: types.StringValue("apikey-unit")},
	}

	// The read-back dropped the credentials: the configured ones are kept.
	kept := consumerApikeyCredentialsState(nil, source)
	if len(kept) != 1 || kept[0].Apikey.ValueString() != "apikey-unit" || kept[0].GenerateMode.ValueString() != "System" {
		t.Fatalf("a dropped credentials list must keep the configured credentials, got %v", kept)
	}
	kept = consumerApikeyCredentialsState([]interface{}{}, source)
	if len(kept) != 1 {
		t.Fatalf("an empty credentials list must keep the configured credentials, got %v", kept)
	}

	// The server materialised credentials nobody configured: they are
	// suppressed instead of surfacing blocks the plan does not carry.
	suppressed := consumerApikeyCredentialsState([]interface{}{map[string]interface{}{
		"generateMode": "System", "apikey": "materialized",
	}}, nil)
	if suppressed != nil {
		t.Fatalf("server-materialised credentials must be suppressed, got %v", suppressed)
	}
	suppressed = consumerApikeyCredentialsState([]interface{}{map[string]interface{}{
		"generateMode": "System", "apikey": "materialized",
	}}, []consumerApikeyCredentialModel{})
	if suppressed != nil {
		t.Fatalf("credentials materialised over an empty configuration must be suppressed, got %v", suppressed)
	}

	// A paired entry the read-back reported without its generate mode keeps
	// the configured mode; the returned apikey stays the server's answer.
	raw := []interface{}{map[string]interface{}{"apikey": "apikey-unit"}}
	aligned := consumerApikeyCredentialsState(raw, source)
	if len(aligned) != 1 {
		t.Fatalf("paired credentials = %v, want 1 entry", aligned)
	}
	if aligned[0].GenerateMode.ValueString() != "System" || aligned[0].GenerateMode.IsNull() {
		t.Fatalf("the omitted generate_mode must fall back to the configured System, got %v", aligned[0].GenerateMode)
	}
	if aligned[0].Apikey.ValueString() != "apikey-unit" {
		t.Fatalf("the returned apikey must be kept, got %v", aligned[0].Apikey)
	}

	// An entry whose apikey was rotated server-side keeps the server's answer:
	// the positional pair does not overwrite a field the read-back reported.
	raw = []interface{}{map[string]interface{}{"generateMode": "Custom", "apikey": "apikey-rotated"}}
	rotated := consumerApikeyCredentialsState(raw, source)
	if len(rotated) != 1 {
		t.Fatalf("rotated credentials = %v, want 1 entry", rotated)
	}
	if rotated[0].GenerateMode.ValueString() != "Custom" || rotated[0].Apikey.ValueString() != "apikey-rotated" {
		t.Fatalf("an unpaired entry must keep the server's answer, got %v", rotated[0])
	}

	// Unknown configured values must not be copied into the state.
	unknownSource := []consumerApikeyCredentialModel{
		{GenerateMode: types.StringUnknown(), Apikey: types.StringUnknown()},
	}
	aligned = consumerApikeyCredentialsState([]interface{}{map[string]interface{}{"apikey": "apikey-unit"}}, unknownSource)
	if len(aligned) != 1 {
		t.Fatalf("aligned credentials = %v, want 1 entry", aligned)
	}
	if !aligned[0].GenerateMode.IsNull() {
		t.Fatalf("an omitted generate_mode must stay null when the configured value is Unknown, got %v", aligned[0].GenerateMode)
	}
}

// TestUnitConsumerReadReportsRemoteDescriptionOverStateEmpty guards the
// refresh side against masking: the state holds the empty string while the
// remote consumer carries a description. A refresh must report the remote
// value — pinning the configured empty value over a described remote
// consumer would hide the drift and report a phantom cleared state, the
// other half of 266200584.
func TestUnitConsumerReadReportsRemoteDescriptionOverStateEmpty(t *testing.T) {
	remote := consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	priorState := consumerDescriptionUnitPriorState(objType, "")
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: priorState}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: schema, Raw: priorState},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	if description, null, unknown := consumerCreateUnitStateString(t, resp.State, "description"); description != "unit description" || null || unknown {
		t.Fatalf("description = %q (null=%v, unknown=%v), want the remote unit description reported, not the masked empty string", description, null, unknown)
	}
	if name, null, unknown := consumerCreateUnitStateString(t, resp.State, "name"); name != "unit-consumer" || null || unknown {
		t.Fatalf("name = %q (null=%v, unknown=%v), want the remote unit-consumer", name, null, unknown)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1", got)
	}
}

// TestUnitConsumerReadKeepsEmptyDescriptionWhenRemoteReportsNone covers the
// legitimate half of the pin: the state holds the empty string the apply
// wrote and the remote consumer reports no description. The refresh must keep
// the empty string — mapping the absent remote field back to null would make
// the state disagree with the configuration's pinned value and surface a
// permanent plan diff.
func TestUnitConsumerReadKeepsEmptyDescriptionWhenRemoteReportsNone(t *testing.T) {
	object := consumerCreateUnitHealthyObject()
	delete(object, "description")
	remote := consumerCreateUnitReadBackBody(object)
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	priorState := consumerDescriptionUnitPriorState(objType, "")
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: priorState}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: schema, Raw: priorState},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	if description, null, unknown := consumerCreateUnitStateString(t, resp.State, "description"); description != "" || null || unknown {
		t.Fatalf("description = %q (null=%v, unknown=%v), want the pinned empty string kept across the refresh", description, null, unknown)
	}
	if name, null, unknown := consumerCreateUnitStateString(t, resp.State, "name"); name != "unit-consumer" || null || unknown {
		t.Fatalf("name = %q (null=%v, unknown=%v), want the remote unit-consumer", name, null, unknown)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1", got)
	}
}

// TestUnitConsumerCreateExplicitEmptyDescription covers the create side: the
// configuration sets description to the empty string, CreateConsumer must send
// the value verbatim, and the read-back returns a consumer without a
// description. The state must record the configured empty value — not null —
// so the attribute the user pinned in the configuration stays pinned and no
// diff appears on the next plan.
func TestUnitConsumerCreateExplicitEmptyDescription(t *testing.T) {
	object := consumerCreateUnitHealthyObject()
	delete(object, "description")
	remote := consumerCreateUnitReadBackBody(object)
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, remote
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: consumerDescriptionUnitValue(objType, "", false)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: consumerDescriptionUnitValue(objType, "", true)},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", resp.Diagnostics)
	}
	if description, null, unknown := consumerCreateUnitStateString(t, resp.State, "description"); description != "" || null || unknown {
		t.Fatalf("description = %q (null=%v, unknown=%v), want the configured empty string pinned in state", description, null, unknown)
	}
	if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "cs-unit-consumer" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want cs-unit-consumer", id, null, unknown)
	}
	if got := requests.createCount(); got != 1 {
		t.Fatalf("create requests = %d, want 1", got)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1", got)
	}
	bodies := requests.createBodiesSnapshot()
	if len(bodies) != 1 {
		t.Fatalf("recorded create bodies = %d, want 1", len(bodies))
	}
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(bodies[0]), &body); err != nil {
		t.Fatalf("decoding the CreateConsumer body %q: %s", bodies[0], err)
	}
	if value, present := body["description"]; !present || value != "" {
		t.Fatalf("CreateConsumer body %q must carry the configured description \"\" verbatim, got %v (present=%v)", bodies[0], value, present)
	}
}

// TestUnitConsumerUpdateNotFoundKeepsState is the 266200573 regression: the
// PUT succeeds but the follow-up GetConsumer no longer finds the consumer —
// deleted concurrently. Update must not remove the resource from state: an
// Update that returns an empty state fails the apply with "Missing Resource
// State After Update", dropping the consumer from tracking on what may be a
// transient read miss. The prior state stays, the error is reported, and the
// next refresh removes the consumer only once Read itself confirms it is
// gone.
func TestUnitConsumerUpdateNotFoundKeepsState(t *testing.T) {
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusNotFound, `{"code":"DatabaseError.RecordNotFound","message":"The consumer does not exist"}`
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	priorState := consumerDescriptionUnitPriorState(objType, "unit description")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: priorState}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: consumerDescriptionUnitValue(objType, "updated description", false)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: consumerDescriptionUnitValue(objType, "updated description", true)},
		State:  tfsdk.State{Schema: schema, Raw: priorState},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a read-back miss after a successful UpdateConsumer must fail the update")
	}
	joined := ""
	for _, diag := range resp.Diagnostics {
		joined += diag.Summary() + " " + diag.Detail() + " "
	}
	if !strings.Contains(joined, "not found during read-back") {
		t.Fatalf("diagnostics %q must explain the consumer was not found during the read-back", joined)
	}
	if !strings.Contains(joined, "cs-unit-consumer") {
		t.Fatalf("diagnostics %q must name the consumer id", joined)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Update must keep the prior state instead of removing the resource")
	}
	if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "cs-unit-consumer" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want the prior cs-unit-consumer retained", id, null, unknown)
	}
	if description, null, unknown := consumerCreateUnitStateString(t, resp.State, "description"); description != "unit description" || null || unknown {
		t.Fatalf("description = %q (null=%v, unknown=%v), want the prior description retained", description, null, unknown)
	}
	if got := requests.updateCount(); got != 1 {
		t.Fatalf("update requests = %d, want 1", got)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1 (a 404 is not retried)", got)
	}
}

// ---- protocol-level apply tests for the Consumer create recovery ----
//
// The Create read-back recovery is exercised here through the real
// Framework ApplyResourceChange protocol (providerserver.NewProtocol5), not
// through the resource method: the question is what the wire-level apply
// result holds after an errored create — a partial state that still carries
// the plan's Computed Unknown values cannot be saved as the tainted state,
// refreshed, or destroyed, so every scenario asserts the returned NewState is
// wholly known and that the id it carries actually drives a successful
// destroy apply against the same protocol server.

// consumerProtocolUnitProvider is the minimal provider that serves only the
// consumer resource over the apply protocol; the httptest-backed client is
// injected through Configure, mirroring the SAE protocol tests.
type consumerProtocolUnitProvider struct {
	client *tfclient.AliyunClient
}

func (p *consumerProtocolUnitProvider) Metadata(ctx context.Context, req fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *consumerProtocolUnitProvider) Schema(ctx context.Context, req fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *consumerProtocolUnitProvider) Configure(ctx context.Context, req fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *consumerProtocolUnitProvider) Resources(ctx context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{NewConsumerResource}
}

func (p *consumerProtocolUnitProvider) DataSources(ctx context.Context) []func() fwdatasource.DataSource {
	return nil
}

// consumerProtocolUnitServer builds the protocol 5 provider server and
// configures it once, so the tests below run against the same entry point
// Terraform itself calls.
func consumerProtocolUnitServer(t *testing.T, client *tfclient.AliyunClient) tfprotov5.ProviderServer {
	t.Helper()
	server := providerserver.NewProtocol5(&consumerProtocolUnitProvider{client: client})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatalf("encoding provider config: %s", err)
	}
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatalf("ConfigureProvider: %s", err)
	}
	for _, diagnostic := range resp.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("ConfigureProvider: %s: %s", diagnostic.Summary, diagnostic.Detail)
		}
	}
	return server
}

// consumerProtocolUnitDynamic encodes one resource value for the protocol
// request.
func consumerProtocolUnitDynamic(t *testing.T, objectType tftypes.Object, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(objectType, value)
	if err != nil {
		t.Fatalf("encoding resource value: %s", err)
	}
	return &dynamic
}

// consumerProtocolUnknownPaths lists the paths of every Unknown value inside
// value — the whole apply result, nested attributes included. An empty result
// means the value is wholly known.
func consumerProtocolUnknownPaths(value tftypes.Value, prefix string) []string {
	if !value.IsKnown() {
		return []string{prefix}
	}
	if value.IsNull() {
		return nil
	}
	switch value.Type().(type) {
	case tftypes.Object, tftypes.Map:
		var attributes map[string]tftypes.Value
		if err := value.As(&attributes); err != nil {
			return nil
		}
		names := make([]string, 0, len(attributes))
		for name := range attributes {
			names = append(names, name)
		}
		sort.Strings(names)
		var unknown []string
		for _, name := range names {
			unknown = append(unknown, consumerProtocolUnknownPaths(attributes[name], prefix+"."+name)...)
		}
		return unknown
	case tftypes.List, tftypes.Set, tftypes.Tuple:
		var elements []tftypes.Value
		if err := value.As(&elements); err != nil {
			return nil
		}
		var unknown []string
		for index, element := range elements {
			unknown = append(unknown, consumerProtocolUnknownPaths(element, fmt.Sprintf("%s[%d]", prefix, index))...)
		}
		return unknown
	}
	return nil
}

// TestUnitConsumerProtocolApplyResultIsKnownAndDestroyable runs the create
// apply through the real protocol server for the three read-back outcomes —
// GetConsumer failure, contract drift on the mapped response, and the
// healthy control — and then destroys through the same protocol with the
// state the create returned. Every scenario must return a wholly known
// state: the errored applies persist the partial state built from the
// configuration, whose computed values the failed read-back could not
// confirm are null instead of the plan's Unknown. The id that state carries
// must be the one DeleteConsumer actually targets, or the tainted resource
// is not destroyable.
func TestUnitConsumerProtocolApplyResultIsKnownAndDestroyable(t *testing.T) {
	testCases := []struct {
		name      string
		readBack  func() (int, string)
		wantError bool
	}{
		{
			name: "GetConsumerFailure",
			readBack: func() (int, string) {
				return http.StatusOK, `{"code":"Ok"}`
			},
			wantError: true,
		},
		{
			name: "StateDrift",
			readBack: func() (int, string) {
				object := consumerCreateUnitHealthyObject()
				delete(object, "name")
				return http.StatusOK, consumerCreateUnitReadBackBody(object)
			},
			wantError: true,
		},
		{
			name: "Healthy",
			readBack: func() (int, string) {
				return http.StatusOK, consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
			},
			wantError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newConsumerCreateUnitClient(t, tc.readBack)
			server := consumerProtocolUnitServer(t, client)
			_, _, objType := newConsumerCreateUnitResource(t, client)

			// The planned state Terraform would send: every computed
			// attribute — id, consumer_id, description, enable,
			// deploy_status, the timestamps, consumer_groups — is Unknown
			// until the read-back makes it concrete; the config carries the
			// user's values only.
			priorNull := tftypes.NewValue(objType, nil)
			createResp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName:     consumerTypeName,
				PriorState:   consumerProtocolUnitDynamic(t, objType, priorNull),
				PlannedState: consumerProtocolUnitDynamic(t, objType, consumerCreateUnitValue(objType, true)),
				Config:       consumerProtocolUnitDynamic(t, objType, consumerCreateUnitValue(objType, false)),
			})
			if err != nil {
				t.Fatalf("ApplyResourceChange(create): %s", err)
			}
			var hasError bool
			for _, diagnostic := range createResp.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					hasError = true
					break
				}
			}
			if hasError != tc.wantError {
				t.Fatalf("create diagnostics: error=%v, want %v: %v", hasError, tc.wantError, createResp.Diagnostics)
			}
			if createResp.NewState == nil {
				t.Fatal("the apply must always return a NewState")
			}
			newState, err := createResp.NewState.Unmarshal(objType)
			if err != nil {
				t.Fatalf("decoding the apply result: %s", err)
			}
			if unknown := consumerProtocolUnknownPaths(newState, "state"); len(unknown) > 0 {
				t.Fatalf("the apply result still carries Unknown values: %v", unknown)
			}

			var values map[string]tftypes.Value
			if err := newState.As(&values); err != nil {
				t.Fatalf("decoding the apply result attributes: %s", err)
			}
			var id string
			if err := values["id"].As(&id); err != nil {
				t.Fatalf("decoding the apply result id: %s", err)
			}
			if id != "cs-unit-consumer" {
				t.Fatalf("apply result id = %q, want cs-unit-consumer", id)
			}
			if tc.wantError {
				// The partial state is the configuration plus the ids: the
				// configured name survives, the values the failed read-back
				// could not confirm are null.
				var name string
				if err := values["name"].As(&name); err != nil {
					t.Fatalf("decoding the apply result name: %s", err)
				}
				if name != "unit-consumer" {
					t.Fatalf("apply result name = %q, want the configured unit-consumer", name)
				}
				if !values["deploy_status"].IsNull() {
					t.Fatalf("apply result deploy_status = %v, want null", values["deploy_status"])
				}
				if !values["consumer_groups"].IsNull() {
					t.Fatalf("apply result consumer_groups = %v, want null", values["consumer_groups"])
				}
			} else {
				var deployStatus string
				if err := values["deploy_status"].As(&deployStatus); err != nil {
					t.Fatalf("decoding the apply result deploy_status: %s", err)
				}
				if deployStatus != "deployed" {
					t.Fatalf("apply result deploy_status = %q, want deployed", deployStatus)
				}
				// tftypes.Value.As decodes numbers only into *big.Float: neither
				// int64 nor the framework's basetypes.Int64Value is an accepted
				// target. 1712345678000 is exactly representable in a Float.
				var createTimestamp *big.Float
				if err := values["create_timestamp"].As(&createTimestamp); err != nil {
					t.Fatalf("decoding the apply result create_timestamp: %s", err)
				}
				if createTimestamp == nil || createTimestamp.Cmp(big.NewFloat(1712345678000)) != 0 {
					t.Fatalf("apply result create_timestamp = %v, want 1712345678000", createTimestamp)
				}
			}

			// The id the errored apply persisted must drive a successful
			// destroy through the same protocol: a tainted state that cannot
			// be destroyed leaves an orphaned consumer in the cloud.
			destroyResp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName:     consumerTypeName,
				PriorState:   createResp.NewState,
				PlannedState: consumerProtocolUnitDynamic(t, objType, priorNull),
				Config:       consumerProtocolUnitDynamic(t, objType, priorNull),
			})
			if err != nil {
				t.Fatalf("ApplyResourceChange(destroy): %s", err)
			}
			for _, diagnostic := range destroyResp.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					t.Fatalf("destroying the tainted state: %s: %s", diagnostic.Summary, diagnostic.Detail)
				}
			}
			if got := requests.deletedIds(); len(got) != 1 || got[0] != "cs-unit-consumer" {
				t.Fatalf("DeleteConsumer targeted %v, want exactly [cs-unit-consumer]", got)
			}
			if destroyResp.NewState == nil {
				t.Fatal("the destroy apply must always return a NewState")
			}
			destroyedState, err := destroyResp.NewState.Unmarshal(objType)
			if err != nil {
				t.Fatalf("decoding the destroy result: %s", err)
			}
			if !destroyedState.IsNull() {
				t.Fatalf("the destroy apply must remove the resource from state, got %v", destroyedState)
			}
		})
	}
}

// ---- idempotent clientToken recovery on the Create error path (266426926) ----
//

// TestUnitConsumerCreateErrorRecoversIdViaClientTokenReplay is the 266426926
// regression: CreateConsumer fails — the write policy is exhausted or the
// error is not retryable — yet the request may already have been accepted, a
// timeout answering a create the service settled being the canonical case.
// The error path must replay the identical request with the same clientToken
// instead of discarding it: the contract-guaranteed replay returns the id of
// the consumer the accepted request created, the read-back then completes the
// state, and no orphaned consumer is left for the next apply to duplicate
// with a fresh token. A 400-class error is injected because it is not
// retried by the write policy, so the request count is deterministic.
func TestUnitConsumerCreateErrorRecoversIdViaClientTokenReplay(t *testing.T) {
	remote := consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
	client, requests := newConsumerCreateUnitClientWithCreate(t, func() (int, string) {
		return http.StatusOK, remote
	}, func(attempt int) (int, string) {
		if attempt == 1 {
			return http.StatusBadRequest, `{"code":"InvalidParameter","message":"injected create failure"}`
		}
		// The idempotent replay answers with the id of the consumer the
		// accepted request created instead of creating a duplicate.
		return http.StatusOK, `{"code":"Ok","data":{"consumerId":"cs-unit-consumer"}}`
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := consumerCreateUnitRun(t, r, schema, objType)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", resp.Diagnostics)
	}
	if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "cs-unit-consumer" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want the id the replay recovered", id, null, unknown)
	}
	if name, null, unknown := consumerCreateUnitStateString(t, resp.State, "name"); name != "unit-consumer" || null || unknown {
		t.Fatalf("name = %q (null=%v, unknown=%v), want the read-back name", name, null, unknown)
	}
	if got := requests.createCount(); got != 2 {
		t.Fatalf("create requests = %d, want 2 (the failed create plus the idempotent replay)", got)
	}
	// The replay must carry the identical clientToken: a fresh token would
	// create a duplicate consumer instead of recovering the accepted one.
	tokens := requests.createTokensSnapshot()
	if len(tokens) != 2 || tokens[0] == "" || tokens[0] != tokens[1] {
		t.Fatalf("create clientTokens = %v, want the same non-empty token on the create and the replay", tokens)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want the read-back of the recovered consumer", got)
	}
}

// TestUnitConsumerCreateErrorWithoutRecoveryReportsEvidence pins the failure
// half of 266426926: the create errors and the idempotent replay cannot
// recover an id either. The error must carry both the create error and the
// replay evidence — requestId and response — so a consumer the failed request
// may still have left on the service side can be found and resolved manually
// before any retry; and no state may be recorded, since an id-less skeleton
// would corrupt the resource.
func TestUnitConsumerCreateErrorWithoutRecoveryReportsEvidence(t *testing.T) {
	client, requests := newConsumerCreateUnitClientWithCreate(t, func() (int, string) {
		return http.StatusOK, consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
	}, func(attempt int) (int, string) {
		return http.StatusBadRequest, `{"code":"InvalidParameter","message":"injected create failure"}`
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := consumerCreateUnitRun(t, r, schema, objType)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose error cannot be recovered must fail")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	for _, want := range []string{"injected create failure", "replay error", "replay requestId"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("diagnostics %q must mention %q so the drift is resolvable manually", joined, want)
		}
	}
	if id, null, _ := consumerCreateUnitStateString(t, resp.State, "id"); id != "" || !null {
		t.Fatalf("id = %q (null=%v), want no id recorded in state", id, null)
	}
	// A 400-class error is not retried by the write policy, so the original
	// create and the replay take exactly one POST each, and the read-back is
	// never dispatched.
	if got := requests.createCount(); got != 2 {
		t.Fatalf("create requests = %d, want 2 (the failed create plus the failed replay)", got)
	}
	if got := requests.readCount(); got != 0 {
		t.Fatalf("read requests = %d, want 0", got)
	}
	tokens := requests.createTokensSnapshot()
	for i, token := range tokens {
		if token == "" || token != tokens[0] {
			t.Fatalf("create clientTokens = %v, want the same non-empty token on every attempt (index %d differs)", tokens, i)
		}
	}
}

// ---- GetConsumer 200 without the $.data envelope: drift, not absence (266426929 follow-up) ----
//

// TestUnitConsumerReadMissingDataEnvelopeKeepsState pins the envelope-drift
// contract: GetConsumer answering HTTP 200 without the $.data envelope is not
// a verdict that the consumer is gone — only HTTP 404 or the deletion code
// DatabaseError.RecordNotFound proves absence — so Read must fail the refresh
// with an explicit drift error and keep the resource in state. The prior
// mapping of the empty envelope to NotFound removed the resource on any
// transient drift; the Read still fails deterministically instead of silently
// erasing a consumer that may be alive.
func TestUnitConsumerReadMissingDataEnvelopeKeepsState(t *testing.T) {
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, `{"code":"Ok"}`
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	priorState := consumerDescriptionUnitPriorState(objType, "unit description")
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: priorState}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: schema, Raw: priorState},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("the missing $.data envelope is a contract drift and must fail the refresh")
	}
	joined := ""
	for _, diag := range resp.Diagnostics {
		joined += diag.Summary() + " " + diag.Detail() + " "
	}
	if !strings.Contains(joined, "not proven absent") {
		t.Fatalf("diagnostics %q must explain the consumer is not proven absent", joined)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Read must keep the resource in state: the envelope drift does not prove absence")
	}
	if description, null, _ := consumerCreateUnitStateString(t, resp.State, "description"); null || description != "unit description" {
		t.Fatalf("description = %q (null=%v), want the prior state value kept", description, null)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1", got)
	}
}

// TestUnitConsumerIsNotFoundPredicate pins the narrowed deletion verdict of
// consumerIsNotFound: a typed tea SDK error answering HTTP 404 or the literal
// code "404", or the observed deletion code DatabaseError.RecordNotFound —
// including when wrapped in the provider's ComplexError — is a not-found.
// Anything else is not proof of absence: a 403 whose message merely mentions
// "not found", a partial code prefix the old IsExpectedErrors matching would
// have accepted, and an unrelated error carrying the deletion code inside its
// data payload must all stay non-verdicts so a live consumer is never erased
// from state.
func TestUnitConsumerIsNotFoundPredicate(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		expected bool
	}{
		{name: "Nil", err: nil, expected: false},
		{name: "HttpStatus404", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound")}, expected: true},
		{name: "LiteralCode404", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("404")}, expected: true},
		{name: "DocumentedDeletionCode", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("DatabaseError.RecordNotFound")}, expected: true},
		{
			name:     "WrappedDeletionCode",
			err:      errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("DatabaseError.RecordNotFound")}, "getting consumer"),
			expected: true,
		},
		{
			name:     "403MentioningNotFound",
			err:      &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("the consumer is not found in this gateway")},
			expected: false,
		},
		{
			name:     "PartialCodePrefix",
			err:      &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("NotFound")},
			expected: false,
		},
		{
			name:     "DeletionCodeOnlyInData",
			err:      &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("AnotherError"), Data: tea.String(`{"code":"DatabaseError.RecordNotFound"}`)},
			expected: false,
		},
		{
			name:     "ProviderNotFoundFromString",
			err:      errs.GetNotFoundErrorFromString("Consumer cs-x is not found"),
			expected: false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := consumerIsNotFound(tc.err); got != tc.expected {
				t.Fatalf("consumerIsNotFound(%v) = %v, want %v", tc.err, got, tc.expected)
			}
		})
	}
}

// TestUnitConsumerReadNotFoundRemovesResource pins the other half of the
// narrowed deletion verdict: a GetConsumer answering HTTP 404 with the
// documented deletion code is a proven absence, so Read removes the resource
// from state quietly — the out-of-band deletion is adopted without an error.
func TestUnitConsumerReadNotFoundRemovesResource(t *testing.T) {
	client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusNotFound, `{"code":"DatabaseError.RecordNotFound","message":"The consumer does not exist"}`
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	priorState := consumerDescriptionUnitPriorState(objType, "unit description")
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: priorState}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: schema, Raw: priorState},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a proven 404 absence must remove the resource without an error, got: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("Read must remove the resource from state, got %v", resp.State.Raw)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read requests = %d, want 1", got)
	}
}

// ---- composite import seeding gateway_type (266426928) ----
//

// TestUnitConsumerImportStateCompositeSeedsGatewayType is the 266426928 fix:
// GetConsumer does not return gatewayType, so a bare import leaves the
// ForceNew attribute null and a configuration that declares it plans a
// replacement right after the import. The gatewayType:consumerId form seeds
// gateway_type from the import id itself, and consumerState keeps that source
// value on every refresh, so no replacement is planned for it.
func TestUnitConsumerImportStateCompositeSeedsGatewayType(t *testing.T) {
	client, _ := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "API:cs-imported"}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics)
	}
	if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "cs-imported" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want the bare consumer id", id, null, unknown)
	}
	if gatewayType, null, unknown := consumerCreateUnitStateString(t, resp.State, "gateway_type"); gatewayType != "API" || null || unknown {
		t.Fatalf("gateway_type = %q (null=%v, unknown=%v), want the seeded API", gatewayType, null, unknown)
	}
}

// TestUnitConsumerImportStateBareIdStaysPassthrough pins the pre-existing
// form: a bare consumer id without a valid gateway-type prefix is imported
// verbatim and gateway_type stays null — the documented limitation for
// configurations that do not declare the attribute.
func TestUnitConsumerImportStateBareIdStaysPassthrough(t *testing.T) {
	client, _ := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "cs-imported"}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics)
	}
	if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "cs-imported" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want the bare consumer id verbatim", id, null, unknown)
	}
	if _, null, _ := consumerCreateUnitStateString(t, resp.State, "gateway_type"); !null {
		t.Fatal("gateway_type must stay null for a bare import id")
	}
}

// TestUnitConsumerImportStateOpaqueIdWithColonKeptVerbatim guards the
// conservative prefix rule: only a prefix that is exactly a valid gateway
// type (API, AI) is stripped. An opaque consumer id that happens to contain
// colons is imported verbatim instead of being misparsed as a composite form,
// so importing such an id neither drops characters nor seeds gateway_type.
func TestUnitConsumerImportStateOpaqueIdWithColonKeptVerbatim(t *testing.T) {
	client, _ := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "XYZ:cs-opaque"}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", resp.Diagnostics)
	}
	if id, null, unknown := consumerCreateUnitStateString(t, resp.State, "id"); id != "XYZ:cs-opaque" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want the opaque id verbatim", id, null, unknown)
	}
	if _, null, _ := consumerCreateUnitStateString(t, resp.State, "gateway_type"); !null {
		t.Fatal("gateway_type must stay null for an opaque import id")
	}
}

// TestUnitConsumerImportStateEmptyConsumerIdRejected covers the degenerate
// composite form "API:" — the prefix parses but the consumer id is empty —
// and the empty id itself: both must fail at the import boundary instead of
// seeding state with an empty id that the first refresh would then try to
// address.
func TestUnitConsumerImportStateEmptyConsumerIdRejected(t *testing.T) {
	client, _ := newConsumerCreateUnitClient(t, func() (int, string) {
		return http.StatusOK, consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
	})
	r, schema, objType := newConsumerCreateUnitResource(t, client)

	for _, id := range []string{"API:", "AI:", ""} {
		resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
		r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("import id %q must be rejected", id)
		}
		joined := ""
		for _, diagnostic := range resp.Diagnostics {
			joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
		}
		if !strings.Contains(joined, "does not carry a consumer id") {
			t.Fatalf("diagnostics %q must explain the import id carries no consumer id", joined)
		}
	}
}

// ---- gateway_type domain validation (V-1) ----

// TestUnitConsumerGatewayTypeDomainValidation pins the V-1 fix at the
// protocol boundary: the CreateConsumer contract documents exactly two
// gateway types, so an out-of-domain value — the explicit empty string being
// the case the create-body guard used to silently swallow — must fail
// configuration validation before any request is sent. Leaving the attribute
// unset stays valid, and a lower-case variant is rejected alongside the
// empty string to pin that the domain is exact.
func TestUnitConsumerGatewayTypeDomainValidation(t *testing.T) {
	testCases := []struct {
		name        string
		gatewayType string
		unset       bool
		wantError   bool
	}{
		{name: "Api", gatewayType: "API"},
		{name: "Ai", gatewayType: "AI"},
		{name: "Unset", unset: true},
		{name: "EmptyString", gatewayType: "", wantError: true},
		{name: "LowerCase", gatewayType: "api", wantError: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newConsumerCreateUnitClient(t, func() (int, string) {
				return http.StatusOK, consumerCreateUnitReadBackBody(consumerCreateUnitHealthyObject())
			})
			server := consumerProtocolUnitServer(t, client)
			_, _, objType := newConsumerCreateUnitResource(t, client)

			var values map[string]tftypes.Value
			if err := consumerCreateUnitValue(objType, false).As(&values); err != nil {
				t.Fatalf("decoding the config template: %s", err)
			}
			if tc.unset {
				values["gateway_type"] = tftypes.NewValue(tftypes.String, nil)
			} else {
				values["gateway_type"] = tftypes.NewValue(tftypes.String, tc.gatewayType)
			}

			resp, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
				TypeName: consumerTypeName,
				Config:   consumerProtocolUnitDynamic(t, objType, tftypes.NewValue(objType, values)),
			})
			if err != nil {
				t.Fatalf("ValidateResourceTypeConfig: %s", err)
			}

			joined := ""
			for _, diagnostic := range resp.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					joined += diagnostic.Summary + ": " + diagnostic.Detail + " "
				}
			}
			if tc.wantError {
				if joined == "" {
					t.Fatalf("gateway_type = %q must be rejected", tc.gatewayType)
				}
				if !strings.Contains(joined, "gateway_type") {
					t.Fatalf("the rejection must point at gateway_type: %s", joined)
				}
			} else if joined != "" {
				t.Fatalf("gateway_type = %q must pass validation: %s", tc.gatewayType, joined)
			}
			if got := requests.createCount(); got != 0 {
				t.Fatalf("validation must not reach the API, saw %d create requests", got)
			}
		})
	}
}
