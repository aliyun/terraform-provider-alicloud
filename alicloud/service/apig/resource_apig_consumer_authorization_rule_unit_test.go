// lintignore: S013
package apig

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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

// TestUnitConsumerAuthorizationRuleImportInfoFromID covers the validation
// matrix of the JSON import form: the required keys, the optional keys, the
// unknown-key rejection and the type checks.
func TestUnitConsumerAuthorizationRuleImportInfoFromID(t *testing.T) {
	testCases := []struct {
		name        string
		id          string
		expectInfo  consumerAuthorizationRuleImportInfo
		expectDiags int
	}{
		{
			name: "FullForm",
			id:   `{"consumer_id":"c-1","rule_id":"acr-1","environment_id":"env-1","parent_resource_id":"api-1","resources":["weather_query","stock_price"]}`,
			expectInfo: consumerAuthorizationRuleImportInfo{
				ConsumerId:       "c-1",
				RuleId:           "acr-1",
				EnvironmentId:    "env-1",
				ParentResourceId: "api-1",
				Resources:        []string{"weather_query", "stock_price"},
			},
		},
		{
			name: "MinimalForm",
			id:   `{"consumer_id":"c-1","rule_id":"acr-1"}`,
			expectInfo: consumerAuthorizationRuleImportInfo{
				ConsumerId: "c-1",
				RuleId:     "acr-1",
			},
		},
		{
			name: "EmptyOptionalValues",
			id:   `{"consumer_id":"c-1","rule_id":"acr-1","environment_id":"","parent_resource_id":""}`,
			expectInfo: consumerAuthorizationRuleImportInfo{
				ConsumerId: "c-1",
				RuleId:     "acr-1",
			},
		},
		{
			name: "EmptyResourcesList",
			id:   `{"consumer_id":"c-1","rule_id":"acr-1","resources":[]}`,
			expectInfo: consumerAuthorizationRuleImportInfo{
				ConsumerId: "c-1",
				RuleId:     "acr-1",
			},
		},
		{
			name:        "UnknownKey",
			id:          `{"consumer_id":"c-1","rule_id":"acr-1","parant_resource_id":"api-1"}`,
			expectDiags: 1,
		},
		{
			name:        "MissingConsumerId",
			id:          `{"rule_id":"acr-1"}`,
			expectDiags: 1,
		},
		{
			name:        "EmptyConsumerId",
			id:          `{"consumer_id":"","rule_id":"acr-1"}`,
			expectDiags: 1,
		},
		{
			name:        "MissingRuleId",
			id:          `{"consumer_id":"c-1"}`,
			expectDiags: 1,
		},
		{
			name:        "InvalidJSON",
			id:          `{"consumer_id":"c-1"`,
			expectDiags: 1,
		},
		{
			name:        "NonStringConsumerId",
			id:          `{"consumer_id":42,"rule_id":"acr-1"}`,
			expectDiags: 1,
		},
		{
			name:        "ResourcesNotAnArray",
			id:          `{"consumer_id":"c-1","rule_id":"acr-1","resources":"weather_query"}`,
			expectDiags: 1,
		},
		{
			name:        "ResourcesWithNonStringElement",
			id:          `{"consumer_id":"c-1","rule_id":"acr-1","resources":["weather_query",3]}`,
			expectDiags: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			info, diags := consumerAuthorizationRuleImportInfoFromID(tc.id)
			if len(diags) != tc.expectDiags {
				t.Fatalf("expected %d diagnostics, got %d: %v", tc.expectDiags, len(diags), diags)
			}
			if tc.expectDiags == 0 && !reflect.DeepEqual(info, tc.expectInfo) {
				t.Errorf("expected info %+v, got %+v", tc.expectInfo, info)
			}
		})
	}
}

// TestUnitConsumerAuthorizationRuleImportStatePinsSetSemantics pins the
// ImportState half of the resources set semantics (271378030): the JSON form
// round-trips the imported resources as a set, and a duplicate element is
// rejected with an explicit diagnostic — SetValueMust would silently
// deduplicate it, leaving the imported state disagreeing with the id the user
// actually typed. The schema itself must declare a SetAttribute: the server
// reorders and deduplicates the echo of the same request, and a list would
// turn that normalization into a permanent plan diff that re-sent the same
// PUT on every apply.
func TestUnitConsumerAuthorizationRuleImportStatePinsSetSemantics(t *testing.T) {
	r := &consumerAuthorizationRuleResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp)
	}
	if _, ok := schemaResp.Schema.Attributes["resources"].(fwschema.SetAttribute); !ok {
		t.Fatalf("resources must be declared as a SetAttribute, got %T", schemaResp.Schema.Attributes["resources"])
	}

	importJSON := func(t *testing.T, id string) *fwresource.ImportStateResponse {
		t.Helper()
		state := tfsdk.State{Schema: schemaResp.Schema}
		state.RemoveResource(context.Background())
		resp := &fwresource.ImportStateResponse{State: state}
		r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, resp)
		return resp
	}

	t.Run("ResourcesRoundTrip", func(t *testing.T) {
		resp := importJSON(t, `{"consumer_id":"c-1","rule_id":"acr-1","resources":["weather_query","stock_price"]}`)
		if resp.Diagnostics.HasError() {
			t.Fatalf("importing the JSON form must not fail: %v", resp.Diagnostics)
		}
		if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-1:acr-1" {
			t.Fatalf("id = %q (null=%v), want c-1:acr-1", id, isNull)
		}
		if consumer, isNull := consumerAuthorizationRuleStateString(t, resp.State, "consumer_id"); isNull || consumer != "c-1" {
			t.Fatalf("consumer_id = %q (null=%v), want c-1", consumer, isNull)
		}
		want := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("weather_query"), types.StringValue("stock_price")})
		if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); !resources.Equal(want) {
			t.Fatalf("resources = %s, want the imported set %s", resources, want)
		}
	})

	t.Run("DuplicateResourcesRejected", func(t *testing.T) {
		resp := importJSON(t, `{"consumer_id":"c-1","rule_id":"acr-1","resources":["weather_query","weather_query"]}`)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a duplicate resources element must fail the import instead of being silently deduplicated")
		}
		joined := ""
		for _, diagnostic := range resp.Diagnostics {
			joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
		}
		if !strings.Contains(joined, `duplicate element "weather_query"`) {
			t.Fatalf("the rejection must name the duplicate element, got: %v", resp.Diagnostics)
		}
	})
}

// TestUnitConsumerAuthorizationRuleStateWriteOnlyContext verifies that Read
// recovers the write-only context — parentResourceId and the resources list
// from the rule item, environmentId through its environmentInfo, its flat
// top-level echo, or the environmentInfo of the route nested under
// resourceInfo — so a plain import (whose state carries only the composite
// id) no longer leaves those ForceNew fields empty; a response that omits
// them keeps the configured value instead.
func TestUnitConsumerAuthorizationRuleStateWriteOnlyContext(t *testing.T) {
	newList := func(values ...string) types.Set {
		if len(values) == 0 {
			return types.SetNull(types.StringType)
		}
		elements := make([]attr.Value, 0, len(values))
		for _, value := range values {
			elements = append(elements, types.StringValue(value))
		}
		return types.SetValueMust(types.StringType, elements)
	}

	source := &consumerAuthorizationRuleResourceModel{
		EnvironmentId:    types.StringValue("env-config"),
		ParentResourceId: types.StringValue("api-config"),
		Resources:        newList("weather_query", "stock_price"),
	}

	testCases := []struct {
		name           string
		object         map[string]interface{}
		source         *consumerAuthorizationRuleResourceModel
		expectParent   types.String
		expectEnv      types.String
		expectResource types.Set
		expectDiags    int
	}{
		{
			// The plain-import scenario: no source state and the response
			// carries the write-only context.
			name: "ResponseCarriesWriteOnlyContext",
			object: map[string]interface{}{
				"resourceType":     "HttpApiRoute",
				"resourceId":       "hr-1",
				"parentResourceId": "api-1",
				"resources":        []interface{}{"weather_query", "stock_price"},
				"environmentInfo":  map[string]interface{}{"environmentId": "env-1"},
			},
			expectParent:   types.StringValue("api-1"),
			expectEnv:      types.StringValue("env-1"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			// The deployed service echoes the create identifier's
			// environmentId at the top level of the item, next to
			// parentResourceId and resources; a plain import recovers the
			// environment from that flat form as well.
			name: "ResponseCarriesFlatEnvironmentId",
			object: map[string]interface{}{
				"resourceType":     "HttpApiRoute",
				"resourceId":       "hr-1",
				"parentResourceId": "api-1",
				"resources":        []interface{}{"weather_query", "stock_price"},
				"environmentId":    "env-flat",
			},
			expectParent:   types.StringValue("api-1"),
			expectEnv:      types.StringValue("env-flat"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			// Both shapes present: the documented environmentInfo form takes
			// precedence over the flat echo.
			name: "BothEnvironmentFormsPresent",
			object: map[string]interface{}{
				"resourceType":     "HttpApiRoute",
				"resourceId":       "hr-1",
				"parentResourceId": "api-1",
				"environmentId":    "env-flat",
				"environmentInfo":  map[string]interface{}{"environmentId": "env-nested"},
			},
			expectParent:   types.StringValue("api-1"),
			expectEnv:      types.StringValue("env-nested"),
			expectResource: newList(),
		},
		{
			// The flat environmentId the response returns outranks the
			// configured value, like every response-backed field.
			name: "FlatEnvironmentIdBeatsSource",
			object: map[string]interface{}{
				"resourceType":  "HttpApiRoute",
				"resourceId":    "hr-1",
				"environmentId": "env-flat",
			},
			source:         source,
			expectParent:   types.StringValue("api-config"),
			expectEnv:      types.StringValue("env-flat"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			// A response that omits the context keeps the configured value.
			name: "ResponseOmitsWriteOnlyContext",
			object: map[string]interface{}{
				"resourceType": "HttpApiRoute",
				"resourceId":   "hr-1",
			},
			source:         source,
			expectParent:   types.StringValue("api-config"),
			expectEnv:      types.StringValue("env-config"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			// An empty response array reads as null and keeps the configured
			// list.
			name: "ResponseCarriesEmptyResourcesArray",
			object: map[string]interface{}{
				"resourceType": "HttpApiRoute",
				"resourceId":   "hr-1",
				"resources":    []interface{}{},
			},
			source:         source,
			expectParent:   types.StringValue("api-config"),
			expectEnv:      types.StringValue("env-config"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			// environmentInfo without environmentId keeps the configured
			// environment.
			name: "EnvironmentInfoWithoutEnvironmentId",
			object: map[string]interface{}{
				"resourceType":    "HttpApiRoute",
				"resourceId":      "hr-1",
				"environmentInfo": map[string]interface{}{"alias": "default"},
			},
			source:         source,
			expectParent:   types.StringValue("api-config"),
			expectEnv:      types.StringValue("env-config"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			// A response whose item carries no environment of its own still
			// names the route it authorizes; the route's environmentInfo —
			// the environment the route is in — recovers the environment for
			// a plain import.
			name: "ResponseCarriesRouteEnvironmentInfo",
			object: map[string]interface{}{
				"resourceType": "HttpApiRoute",
				"resourceId":   "hr-1",
				"resourceInfo": map[string]interface{}{
					"route": map[string]interface{}{
						"routeId": "hr-1",
						"environmentInfo": map[string]interface{}{
							"environmentId": "env-route",
						},
					},
				},
			},
			expectParent:   types.StringNull(),
			expectEnv:      types.StringValue("env-route"),
			expectResource: newList(),
		},
		{
			// The item's own environmentInfo outranks the route's when both
			// are present, like every response-backed field.
			name: "ItemEnvironmentBeatsRoute",
			object: map[string]interface{}{
				"resourceType":    "HttpApiRoute",
				"resourceId":      "hr-1",
				"environmentInfo": map[string]interface{}{"environmentId": "env-item"},
				"resourceInfo": map[string]interface{}{
					"route": map[string]interface{}{
						"routeId": "hr-1",
						"environmentInfo": map[string]interface{}{
							"environmentId": "env-route",
						},
					},
				},
			},
			expectParent:   types.StringNull(),
			expectEnv:      types.StringValue("env-item"),
			expectResource: newList(),
		},
		{
			// The route's environmentId outranks the configured value, like
			// every response-backed field.
			name: "RouteEnvironmentBeatsSource",
			object: map[string]interface{}{
				"resourceType": "HttpApiRoute",
				"resourceId":   "hr-1",
				"resourceInfo": map[string]interface{}{
					"route": map[string]interface{}{
						"routeId": "hr-1",
						"environmentInfo": map[string]interface{}{
							"environmentId": "env-route",
						},
					},
				},
			},
			source:         source,
			expectParent:   types.StringValue("api-config"),
			expectEnv:      types.StringValue("env-route"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			// A resourceInfo without a route — an operation-backed rule —
			// keeps the configured environment.
			name: "ResourceInfoWithoutRouteKeepsSource",
			object: map[string]interface{}{
				"resourceType": "HttpApiOperation",
				"resourceId":   "hro-1",
				"resourceInfo": map[string]interface{}{
					"operationInfo": map[string]interface{}{
						"operationId": "hro-1",
					},
				},
			},
			source:         source,
			expectParent:   types.StringValue("api-config"),
			expectEnv:      types.StringValue("env-config"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			// A route whose environmentInfo carries no environmentId keeps
			// the configured environment.
			name: "RouteEnvironmentWithoutEnvironmentId",
			object: map[string]interface{}{
				"resourceType": "HttpApiRoute",
				"resourceId":   "hr-1",
				"resourceInfo": map[string]interface{}{
					"route": map[string]interface{}{
						"routeId":         "hr-1",
						"environmentInfo": map[string]interface{}{"alias": "default"},
					},
				},
			},
			source:         source,
			expectParent:   types.StringValue("api-config"),
			expectEnv:      types.StringValue("env-config"),
			expectResource: newList("weather_query", "stock_price"),
		},
		{
			name: "ResourcesWithNonStringElement",
			object: map[string]interface{}{
				"resourceType": "HttpApiRoute",
				"resourceId":   "hr-1",
				"resources":    []interface{}{"weather_query", 42},
			},
			source:      source,
			expectDiags: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			model, diags := consumerAuthorizationRuleState(context.Background(), tc.object, authorizationPrincipal{id: "c-1"}, "acr-1", tc.source)
			if len(diags) != tc.expectDiags {
				t.Fatalf("expected %d diagnostics, got %d: %v", tc.expectDiags, len(diags), diags)
			}
			if tc.expectDiags > 0 {
				return
			}
			if !model.ParentResourceId.Equal(tc.expectParent) {
				t.Errorf("parent_resource_id: expected %s, got %s", tc.expectParent, model.ParentResourceId)
			}
			if !model.EnvironmentId.Equal(tc.expectEnv) {
				t.Errorf("environment_id: expected %s, got %s", tc.expectEnv, model.EnvironmentId)
			}
			if !model.Resources.Equal(tc.expectResource) {
				t.Errorf("resources: expected %s, got %s", tc.expectResource, model.Resources)
			}
			if model.Id.ValueString() != "c-1:acr-1" {
				t.Errorf("id: expected c-1:acr-1, got %s", model.Id.ValueString())
			}
		})
	}
}

// ---- fault-injection unit tests for the Read and Update pagination ----
//
// The Read and Update paths are exercised through the Framework Configure
// hook against a local HTTP endpoint that serves the
// QueryConsumerAuthorizationRules listing (and, for the Update tests, the
// UpdateAuthorizationRule PUT). The scenarios reproduced here decide between
// "the rule is gone" (a completed walk whose short terminal page holds no
// match), "the scan cannot complete" (stuck or over-limit pagination, which
// must keep the state) and "the rule is on a later page" (a completed walk
// that finds it); the Update scenarios add "the write succeeded but the
// read-back no longer finds the rule", which must fail the update and keep
// the prior state instead of removing it.

// consumerAuthorizationRuleRequestLog records the requests the mock server
// served: the page numbers of the listing requests the scan dispatched, the
// count of UpdateAuthorizationRule PUT requests, and the count of
// CreateConsumerAuthorizationRules POST requests, so a test can assert how
// far the walk went and whether a write was dispatched.
type consumerAuthorizationRuleRequestLog struct {
	mu       sync.Mutex
	requests []int
	puts     int
	posts    int
	deletes  int
}

func (l *consumerAuthorizationRuleRequestLog) recordDelete() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.deletes++
}

func (l *consumerAuthorizationRuleRequestLog) deleteCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.deletes
}

func (l *consumerAuthorizationRuleRequestLog) recordPost() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.posts++
}

func (l *consumerAuthorizationRuleRequestLog) postCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.posts
}

func (l *consumerAuthorizationRuleRequestLog) record(pageNumber int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.requests = append(l.requests, pageNumber)
}

func (l *consumerAuthorizationRuleRequestLog) recordPut() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.puts++
}

func (l *consumerAuthorizationRuleRequestLog) putCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.puts
}

func (l *consumerAuthorizationRuleRequestLog) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.requests)
}

// consumerAuthorizationRuleUnitServePage serves one GET
// /v1/authorization-rules listing request through the pages function and
// records the page number. It returns false without writing anything when
// the request is not the listing, so the enclosing handler can decide the
// fallback.
func consumerAuthorizationRuleUnitServePage(t *testing.T, requests *consumerAuthorizationRuleRequestLog, pages func(pageNumber int) []interface{}, w http.ResponseWriter, r *http.Request) bool {
	t.Helper()
	if r.Method != http.MethodGet || r.URL.Path != "/v1/authorization-rules" {
		return false
	}
	pageNumber, err := strconv.Atoi(r.URL.Query().Get("pageNumber"))
	if err != nil {
		t.Errorf("pageNumber query parameter: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return true
	}
	requests.record(pageNumber)
	body, err := json.Marshal(map[string]interface{}{
		"code": "Ok",
		"data": map[string]interface{}{"items": pages(pageNumber)},
	})
	if err != nil {
		t.Errorf("marshaling the page response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return true
	}
	_, _ = w.Write(body)
	return true
}

// newConsumerAuthorizationRuleUnitClientForHandler builds a real
// client against a local HTTP server whose handler is provided
// by the test through newHandler; the shared request log is handed to the
// closure so it can record the requests it serves, and is returned to the
// test for assertions.
func newConsumerAuthorizationRuleUnitClientForHandler(t *testing.T, newHandler func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	requests := &consumerAuthorizationRuleRequestLog{}
	server := httptest.NewServer(newHandler(requests))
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

// newConsumerAuthorizationRuleUnitClient builds the listing-only flavor of
// the mock server: it serves the /v1/authorization-rules listing and rejects
// every other request. The pages function receives the requested 1-based
// pageNumber and returns the items of that page; which pagination behavior
// the server exhibits is decided entirely by what it returns.
func newConsumerAuthorizationRuleUnitClient(t *testing.T, pages func(pageNumber int) []interface{}) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// newConsumerAuthorizationRuleUnitUpdateClient builds the update flavor of
// the mock server: it accepts the UpdateAuthorizationRule PUT on
// /v1/authorization-rules/<ruleId> — always answering Ok — and serves the
// /v1/authorization-rules listing through the pages function exactly like
// newConsumerAuthorizationRuleUnitClient. Whether the read-back finds the
// rule that was just written is decided entirely by what the pages function
// returns.
func newConsumerAuthorizationRuleUnitUpdateClient(t *testing.T, ruleId string, pages func(pageNumber int) []interface{}) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	putAction := "/v1/authorization-rules/" + ruleId
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPut && r.URL.Path == putAction {
				requests.recordPut()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
				return
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// newConsumerAuthorizationRuleUnitResource injects the mock client into the
// resource through the Framework Configure hook and returns the resource
// together with the schema and the state object type used to build and
// inspect the Read state.
func newConsumerAuthorizationRuleUnitResource(t *testing.T, client *tfclient.AliyunClient) (*consumerAuthorizationRuleResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &consumerAuthorizationRuleResource{}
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

// consumerAuthorizationRuleUnitTimeoutsValue builds the timeouts block value
// with one lifecycle key set and every other key null, mirroring the
// plugin_attachment unit helper.
func consumerAuthorizationRuleUnitTimeoutsValue(objType tftypes.Object, key, value string) tftypes.Value {
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		panic(fmt.Sprintf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"]))
	}
	timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name := range timeoutsType.AttributeTypes {
		timeoutValues[name] = tftypes.NewValue(tftypes.String, nil)
	}
	timeoutValues[key] = tftypes.NewValue(tftypes.String, value)
	return tftypes.NewValue(timeoutsType, timeoutValues)
}

// consumerAuthorizationRuleStateValue builds a Read state whose attributes
// are all null except the composite id, the consumer_id and — when set — the
// deploy_status the refresh starts from. A non-empty readTimeout pins the
// read budget of the timeouts block, so the not-found retry tests can run
// the bounded retry out on a one second budget instead of the five minute
// default.
func consumerAuthorizationRuleStateValue(objType tftypes.Object, id, consumerId, deployStatus, readTimeout string) tftypes.Value {
	overrides := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, id),
		"consumer_id": tftypes.NewValue(tftypes.String, consumerId),
	}
	if deployStatus != "" {
		overrides["deploy_status"] = tftypes.NewValue(tftypes.String, deployStatus)
	}
	if readTimeout != "" {
		overrides["timeouts"] = consumerAuthorizationRuleUnitTimeoutsValue(objType, "read", readTimeout)
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

// consumerAuthorizationRuleReadAgainstServer runs the real Read with the
// given starting state against the mock-backed resource.
func consumerAuthorizationRuleReadAgainstServer(t *testing.T, r *consumerAuthorizationRuleResource, schema fwschema.Schema, stateValue tftypes.Value) *fwresource.ReadResponse {
	t.Helper()
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: schema, Raw: stateValue}}, resp)
	return resp
}

// consumerAuthorizationRuleStateString reads one string attribute out of the
// response state.
func consumerAuthorizationRuleStateString(t *testing.T, state tfsdk.State, name string) (value string, isNull bool) {
	t.Helper()
	var v types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if v.IsNull() || v.IsUnknown() {
		return "", true
	}
	return v.ValueString(), false
}

// consumerAuthorizationRuleStateSet reads one set attribute out of the
// response state.
func consumerAuthorizationRuleStateSet(t *testing.T, state tfsdk.State, name string) types.Set {
	t.Helper()
	var v types.Set
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return v
}

// consumerAuthorizationRuleUnitItem builds one listing item. The refresh
// assertions rely on resourceId and deployStatus being distinct on the
// target rule.
func consumerAuthorizationRuleUnitItem(ruleId, resourceId, deployStatus string) map[string]interface{} {
	return map[string]interface{}{
		"consumerAuthorizationRuleId": ruleId,
		"resourceType":                "HttpApiRoute",
		"resourceId":                  resourceId,
		"deployStatus":                deployStatus,
	}
}

// consumerAuthorizationRuleUnitPages slices an honest listing of the given
// items into pages of consumerAuthorizationRulesPageSize. A page past the
// last item answers with an explicit empty list — not a nil items slice —
// because only a present-and-empty data.items proves the server page is
// honestly empty (F-02); a JSON null would be a contract drift the walk
// must reject instead of treating as a terminal short page.
func consumerAuthorizationRuleUnitPages(items []interface{}) func(pageNumber int) []interface{} {
	return func(pageNumber int) []interface{} {
		start := (pageNumber - 1) * consumerAuthorizationRulesPageSize
		if start >= len(items) {
			return []interface{}{}
		}
		end := start + consumerAuthorizationRulesPageSize
		if end > len(items) {
			end = len(items)
		}
		return items[start:end]
	}
}

// consumerAuthorizationRuleUnitFiller builds count honest filler items whose
// ids never match the target rule.
func consumerAuthorizationRuleUnitFiller(count int) []interface{} {
	items := make([]interface{}, 0, count)
	for i := 0; i < count; i++ {
		items = append(items, consumerAuthorizationRuleUnitItem(
			fmt.Sprintf("acr-filler-%d", i), fmt.Sprintf("hr-filler-%d", i), "deployed"))
	}
	return items
}

// TestUnitConsumerAuthorizationRuleReadScanBeyondLegacyLimit reproduces the
// reported defect scenario: an honest server holding 5001 rules, with the
// target beyond the legacy 100-page scan limit (page 101). The legacy walk
// stopped at page 100 without a match and reported the rule as deleted; the
// fixed walk must keep going until the short terminal page. When the target
// is the 5001st rule it is found on page 101 and the state is refreshed in
// a single walk; when the target is genuinely absent, the completed walk is
// re-checked exactly once — the listing can lag behind a just-deleted rule —
// and the second completed miss, not an exhausted read budget, is what
// reports the deletion.
func TestUnitConsumerAuthorizationRuleReadScanBeyondLegacyLimit(t *testing.T) {
	const targetRuleId = "acr-target"
	testCases := []struct {
		name          string
		items         []interface{}
		expectRemoved bool
		// wantRequests pins the exact listing traffic: one full walk when the
		// target is found, the walk plus its single re-check when it is not.
		wantRequests int
	}{
		{
			// The 5001st rule sits on the short terminal page 101; the legacy
			// walk never reached it.
			name: "TargetBeyondLegacyLimitFound",
			items: append(consumerAuthorizationRuleUnitFiller(5000),
				consumerAuthorizationRuleUnitItem(targetRuleId, "hr-target", "deployed-target")),
			expectRemoved: false,
			wantRequests:  101,
		},
		{
			// 5001 fillers and no target anywhere: the walk completes at the
			// short page 101, the refresh re-checks it once, and the second
			// completed miss reports the rule as deleted.
			name:          "TargetBeyondLegacyLimitMissing",
			items:         consumerAuthorizationRuleUnitFiller(5001),
			expectRemoved: true,
			wantRequests:  202,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newConsumerAuthorizationRuleUnitClient(t, consumerAuthorizationRuleUnitPages(tc.items))
			r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
			stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:"+targetRuleId, "c-consumer", "", "")

			resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

			if resp.Diagnostics.HasError() {
				t.Fatalf("Read failed: %v", resp.Diagnostics)
			}
			if got := resp.State.Raw.IsNull(); got != tc.expectRemoved {
				t.Fatalf("state removed = %v, want %v", got, tc.expectRemoved)
			}
			// The walk must pass the legacy 100-page limit and stop at the
			// short terminal page — one walk for a found target, the walk
			// plus its single re-check for a missing one — not a walk re-run
			// until the read budget is exhausted.
			if got := requests.count(); got != tc.wantRequests {
				t.Fatalf("listing requests = %d, want %d", got, tc.wantRequests)
			}
			if !tc.expectRemoved {
				if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-target" {
					t.Fatalf("deploy_status = %q (null=%v), want deployed-target", status, isNull)
				}
				if resourceId, isNull := consumerAuthorizationRuleStateString(t, resp.State, "resource_id"); isNull || resourceId != "hr-target" {
					t.Fatalf("resource_id = %q (null=%v), want hr-target", resourceId, isNull)
				}
			}
		})
	}
}

// TestUnitConsumerAuthorizationRuleReadRepeatedPagesKeepsState reproduces the
// second fault-injection scenario: a server that ignores pageNumber and keeps
// answering with the same full page. A full page that contributes no rule the
// scan has not already seen proves the pagination is stuck, so the read must
// fail and keep the state instead of walking a fixed budget and reporting the
// rule as deleted.
func TestUnitConsumerAuthorizationRuleReadRepeatedPagesKeepsState(t *testing.T) {
	repeated := consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize)
	client, requests := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
		// The server ignores pageNumber and always answers with the same full
		// page of fillers.
		return repeated
	})
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "", "")

	resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a full page of pure repeats must fail the read")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("a stuck pagination must keep the state")
	}
	// The first page is all fresh; the second full page is all repeats, which
	// is where the scan must stop.
	if got := requests.count(); got != 2 {
		t.Fatalf("listing requests = %d, want 2", got)
	}
}

// TestUnitConsumerAuthorizationRuleReadFindsRuleOnLaterPage is the control
// for the happy path: an honest 125-rule listing whose target sits on the
// short page 3. The walk must find it, refresh the state from the response
// and stop at page 3. The target item carries the write-only context — the
// parent resource, the resources list and the environment info — so the
// assertions cover the full refresh: the composite id, the response-backed
// deploy_status and resource_id, and the backfilled parent_resource_id,
// environment_id and resources that a plain import relies on.
func TestUnitConsumerAuthorizationRuleReadFindsRuleOnLaterPage(t *testing.T) {
	target := map[string]interface{}{
		"consumerAuthorizationRuleId": "acr-target",
		"resourceType":                "HttpApiRoute",
		"resourceId":                  "hr-target",
		"deployStatus":                "deployed-target",
		"parentResourceId":            "api-target",
		"resources":                   []interface{}{"weather_query", "stock_price"},
		"environmentInfo":             map[string]interface{}{"environmentId": "env-target"},
	}
	items := append(consumerAuthorizationRuleUnitFiller(124), target)
	client, requests := newConsumerAuthorizationRuleUnitClient(t, consumerAuthorizationRuleUnitPages(items))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	// The refresh starts from a stale deploy_status to prove the response
	// wins.
	stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "deployed-stale", "")

	resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("the rule is on page 3, the state must be kept")
	}
	if got, want := requests.count(), 3; got != want {
		t.Fatalf("listing requests = %d, want %d", got, want)
	}
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-consumer:acr-target" {
		t.Fatalf("id = %q (null=%v), want c-consumer:acr-target", id, isNull)
	}
	if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-target" {
		t.Fatalf("deploy_status = %q (null=%v), want deployed-target", status, isNull)
	}
	if resourceId, isNull := consumerAuthorizationRuleStateString(t, resp.State, "resource_id"); isNull || resourceId != "hr-target" {
		t.Fatalf("resource_id = %q (null=%v), want hr-target", resourceId, isNull)
	}
	if parent, isNull := consumerAuthorizationRuleStateString(t, resp.State, "parent_resource_id"); isNull || parent != "api-target" {
		t.Fatalf("parent_resource_id = %q (null=%v), want api-target", parent, isNull)
	}
	if environmentId, isNull := consumerAuthorizationRuleStateString(t, resp.State, "environment_id"); isNull || environmentId != "env-target" {
		t.Fatalf("environment_id = %q (null=%v), want env-target", environmentId, isNull)
	}
	wantResources := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("weather_query"), types.StringValue("stock_price"),
	})
	if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); !resources.Equal(wantResources) {
		t.Fatalf("resources = %s, want %s", resources, wantResources)
	}
}

// TestUnitConsumerAuthorizationRuleReadMissingRuleRemovedAfterShortPage is
// the control for the deletion semantics: an honest short listing without
// the target. One short page completes the walk, and the completed walk —
// not an exhausted budget — removes the state. The read budget is pinned to
// one second so the bounded not-found retry runs out after the first walk
// instead of polling the five minute default: the sentinel that survives
// the budget still removes the state, and only one listing request is
// dispatched because the retry backoff outlives the budget.
func TestUnitConsumerAuthorizationRuleReadMissingRuleRemovedAfterShortPage(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitClient(t,
		consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "", "1s")

	resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("the rule is absent from a completed listing, the state must be removed")
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1", got)
	}
}

// TestUnitConsumerAuthorizationRuleReadScanLimitIsAbsolute guards the loop
// bound itself: a server that invents endless full pages of fresh rules
// never reaches a short page. The walk requests one terminator page past
// the scan limit (F-05) — a full page 1000 alone cannot prove the listing
// exceeds the limit, since an exact multiple of the page size also fills
// it — and only a still-full terminator page trips the bound. The read must
// then fail — keeping the state — instead of looping forever.
func TestUnitConsumerAuthorizationRuleReadScanLimitIsAbsolute(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
		// Every page is full and every id is new, so no terminal short page
		// and no repeats ever arrive.
		items := make([]interface{}, 0, consumerAuthorizationRulesPageSize)
		for i := 0; i < consumerAuthorizationRulesPageSize; i++ {
			items = append(items, consumerAuthorizationRuleUnitItem(
				fmt.Sprintf("acr-fresh-%d-%d", pageNumber, i), "hr-fresh", "deployed"))
		}
		return items
	})
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "", "")

	resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a listing that stays full past the scan limit must fail the read")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("hitting the scan limit must keep the state")
	}
	if got, want := requests.count(), consumerAuthorizationRulesScanLimitPages+1; got != want {
		t.Fatalf("listing requests = %d, want %d", got, want)
	}
}

// consumerAuthorizationRuleUpdateValue builds an Update plan or prior state
// whose attributes are all null except the composite id, the consumer_id and
// the resources list — the only in-place updatable attribute. A non-empty
// updateTimeout pins the update budget of the timeouts block, so the
// not-found read-back tests can run the bounded retry out on a one second
// budget instead of the five minute default.
func consumerAuthorizationRuleUpdateValue(objType tftypes.Object, id, consumerId string, resources []string, updateTimeout string) tftypes.Value {
	elements := make([]tftypes.Value, 0, len(resources))
	for _, resource := range resources {
		elements = append(elements, tftypes.NewValue(tftypes.String, resource))
	}
	overrides := map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, id),
		"consumer_id": tftypes.NewValue(tftypes.String, consumerId),
		"resources":   tftypes.NewValue(objType.AttributeTypes["resources"], elements),
	}
	if updateTimeout != "" {
		overrides["timeouts"] = consumerAuthorizationRuleUnitTimeoutsValue(objType, "update", updateTimeout)
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

// TestUnitConsumerAuthorizationRuleUpdateNotFoundKeepsState reproduces the
// update read-back defect scenario: the UpdateAuthorizationRule PUT succeeds,
// yet the follow-up listing no longer finds the rule — it was deleted
// concurrently. Update must never remove the resource from the state on its
// own, so the read-back miss must surface as an error that keeps the prior
// state; the next refresh then removes the rule through the normal Read path
// once Read confirms it is gone. The framework seeds the response state with
// the planned state — whose pure Computed attributes are unknown and would
// normalize to null when an error is returned — so the resource must set the
// prior state explicitly (269218085): the response state here is seeded with
// the plan the way the framework does, and the assertions pin that the prior
// values, not the planned ones, survive the error. The update budget is
// pinned to one second so the bounded read-back retry runs out after the
// first walk: the not-found that survives the budget is the error under
// test, and only one listing request is dispatched because the retry
// backoff outlives the budget.
func TestUnitConsumerAuthorizationRuleUpdateNotFoundKeepsState(t *testing.T) {
	// An honest short listing of fillers without the target: the read-back
	// walk completes and legitimately reports the rule as gone.
	client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-target",
		consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	// A genuine update diff: the plan adds one resource to the prior state.
	planValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query", "stock_price"}, "1s")
	// The prior state additionally carries a known computed deploy_status, so
	// the assertions can prove the prior computed value survives an error
	// return instead of being planned-unknown — which normalizes to null.
	stateValues := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		stateValues[name] = tftypes.NewValue(attrType, nil)
	}
	stateValues["id"] = tftypes.NewValue(tftypes.String, "c-consumer:acr-target")
	stateValues["consumer_id"] = tftypes.NewValue(tftypes.String, "c-consumer")
	stateValues["resources"] = tftypes.NewValue(objType.AttributeTypes["resources"], []tftypes.Value{
		tftypes.NewValue(tftypes.String, "weather_query"),
	})
	stateValues["deploy_status"] = tftypes.NewValue(tftypes.String, "deployed-prior")
	stateValue := tftypes.NewValue(objType, stateValues)

	// The framework seeds the response state with the planned state before
	// calling Update.
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: stateValue},
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a read-back that no longer finds the rule must fail the update")
	}
	readBackReported := false
	for _, diagnostic := range resp.Diagnostics {
		if strings.Contains(diagnostic.Summary(), "not found during read-back") || strings.Contains(diagnostic.Detail(), "acr-target") {
			readBackReported = true
		}
	}
	if !readBackReported {
		t.Fatalf("expected a read-back not-found diagnostic naming the rule, got: %v", resp.Diagnostics)
	}
	// The prior state must be kept — not removed, and not the planned state —
	// so the rule stays trackable for the next refresh.
	if resp.State.Raw.IsNull() {
		t.Fatal("a read-back miss must keep the prior state, not remove the resource")
	}
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-consumer:acr-target" {
		t.Fatalf("id = %q (null=%v), want c-consumer:acr-target", id, isNull)
	}
	if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-prior" {
		t.Fatalf("deploy_status = %q (null=%v), want deployed-prior — the prior computed value, not the planned unknown", status, isNull)
	}
	wantResources := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("weather_query")})
	if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); !resources.Equal(wantResources) {
		t.Fatalf("resources = %s, want the prior single-element list %s", resources, wantResources)
	}
	// The PUT was dispatched exactly once, and the read-back walked the
	// one-page listing exactly once.
	if got := requests.putCount(); got != 1 {
		t.Fatalf("PUT requests = %d, want 1", got)
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1", got)
	}
}

// ---- explicit empty value rejection (F-03R) ----

// newConsumerAuthorizationRuleUnitCreateClient builds the create flavor of
// the mock server: it counts the CreateConsumerAuthorizationRules POST
// requests on /v1/authorization-rules — answering them with a created rule
// id — and answers every other request with the honest NotFound, so a test
// can assert that a rejection happened before any create request was
// dispatched.
func newConsumerAuthorizationRuleUnitCreateClient(t *testing.T) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost && r.URL.Path == "/v1/authorization-rules" {
				requests.recordPost()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"consumerAuthorizationRuleIds":["acr-unit-rule"]}}`))
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// consumerAuthorizationRuleProtocolUnitProvider is the minimal provider that
// serves only the consumer authorization rule resource over the protocol 5
// wire; the httptest-backed client is injected through Configure, mirroring
// the consumer protocol tests.
type consumerAuthorizationRuleProtocolUnitProvider struct {
	client *tfclient.AliyunClient
}

func (p *consumerAuthorizationRuleProtocolUnitProvider) Metadata(ctx context.Context, req fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *consumerAuthorizationRuleProtocolUnitProvider) Schema(ctx context.Context, req fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *consumerAuthorizationRuleProtocolUnitProvider) Configure(ctx context.Context, req fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *consumerAuthorizationRuleProtocolUnitProvider) Resources(ctx context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{NewConsumerAuthorizationRuleResource}
}

func (p *consumerAuthorizationRuleProtocolUnitProvider) DataSources(ctx context.Context) []func() fwdatasource.DataSource {
	return nil
}

// consumerAuthorizationRuleProtocolUnitServer builds the protocol 5 provider
// server and configures it once, so the tests below run against the same
// entry point Terraform itself calls.
func consumerAuthorizationRuleProtocolUnitServer(t *testing.T, client *tfclient.AliyunClient) tfprotov5.ProviderServer {
	t.Helper()
	server := providerserver.NewProtocol5(&consumerAuthorizationRuleProtocolUnitProvider{client: client})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatalf("encoding provider config: %s", err)
	}
	configureResp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatalf("ConfigureProvider: %s", err)
	}
	for _, diagnostic := range configureResp.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("ConfigureProvider: %s: %s", diagnostic.Summary, diagnostic.Detail)
		}
	}
	return server
}

// consumerAuthorizationRuleProtocolUnitDynamic encodes one resource value
// for the protocol request.
func consumerAuthorizationRuleProtocolUnitDynamic(t *testing.T, objectType tftypes.Object, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(objectType, value)
	if err != nil {
		t.Fatalf("encoding resource value: %s", err)
	}
	return &dynamic
}

// consumerAuthorizationRuleConfigUnitValues builds the attribute values of a
// complete configuration — the required attributes set, everything else null
// — as a fresh map keyed by the resource's attribute names, so a test can
// override one attribute and validate the configuration as a whole.
func consumerAuthorizationRuleConfigUnitValues(t *testing.T, objType tftypes.Object) map[string]tftypes.Value {
	t.Helper()
	overrides := map[string]tftypes.Value{
		"consumer_id":   tftypes.NewValue(tftypes.String, "c-unit-consumer"),
		"resource_type": tftypes.NewValue(tftypes.String, "HttpApiRoute"),
		"resource_id":   tftypes.NewValue(tftypes.String, "hr-unit-route"),
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return values
}

// TestUnitConsumerAuthorizationRuleEmptyStringConfigValidation pins the
// F-03R fix at the protocol boundary: an explicit empty string for
// environment_id, parent_resource_id or expire_mode — the value the
// create-body guards used to silently swallow, sending the field as absent
// and letting the server derive a value the read-back then disagreed with —
// must fail configuration validation before any request is sent. Leaving
// the attributes unset stays valid and the legal values keep passing, so
// omission and ordinary configuration semantics are unchanged.
func TestUnitConsumerAuthorizationRuleEmptyStringConfigValidation(t *testing.T) {
	testCases := []struct {
		name      string
		attribute string
		value     string
		unset     bool
		wantError bool
	}{
		{name: "EnvironmentId", attribute: "environment_id", value: "env-unit"},
		{name: "EnvironmentIdUnset", attribute: "environment_id", unset: true},
		{name: "EnvironmentIdEmptyString", attribute: "environment_id", value: "", wantError: true},
		{name: "ParentResourceId", attribute: "parent_resource_id", value: "api-unit"},
		{name: "ParentResourceIdUnset", attribute: "parent_resource_id", unset: true},
		{name: "ParentResourceIdEmptyString", attribute: "parent_resource_id", value: "", wantError: true},
		{name: "ExpireMode", attribute: "expire_mode", value: "LongTerm"},
		{name: "ExpireModeUnset", attribute: "expire_mode", unset: true},
		{name: "ExpireModeEmptyString", attribute: "expire_mode", value: "", wantError: true},
		// LongTerm is the only mode the deployed service accepts — a create
		// carrying ShortTerm fails with InvalidParameter.WithValue — so the
		// OneOf validator rejects it at configuration time.
		{name: "ExpireModeShortTerm", attribute: "expire_mode", value: "ShortTerm", wantError: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newConsumerAuthorizationRuleUnitCreateClient(t)
			server := consumerAuthorizationRuleProtocolUnitServer(t, client)
			_, _, objType := newConsumerAuthorizationRuleUnitResource(t, client)

			values := consumerAuthorizationRuleConfigUnitValues(t, objType)
			if tc.unset {
				values[tc.attribute] = tftypes.NewValue(tftypes.String, nil)
			} else {
				values[tc.attribute] = tftypes.NewValue(tftypes.String, tc.value)
			}

			resp, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
				TypeName: consumerAuthorizationRuleTypeName,
				Config:   consumerAuthorizationRuleProtocolUnitDynamic(t, objType, tftypes.NewValue(objType, values)),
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
					t.Fatalf("%s = %q must be rejected", tc.attribute, tc.value)
				}
				if !strings.Contains(joined, tc.attribute) {
					t.Fatalf("the rejection must point at %s: %s", tc.attribute, joined)
				}
			} else if joined != "" {
				t.Fatalf("%s = %q must pass validation: %s", tc.attribute, tc.value, joined)
			}
			if got := requests.postCount(); got != 0 {
				t.Fatalf("validation must not reach the API, saw %d create requests", got)
			}
		})
	}
}

// TestUnitConsumerAuthorizationRuleCreateRejectsEmptyResources pins the
// Create half of the empty-list line: the Update path already rejects
// clearing the resources list with a diagnostic, and the create-body guard
// used to silently swallow an explicit empty list — sending no resources key
// and letting the server derive the authorized set, which the read-back then
// recorded as the derived list. Create must reject the explicit empty list
// with a diagnostic of its own, before any create request is dispatched.
func TestUnitConsumerAuthorizationRuleCreateRejectsEmptyResources(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitCreateClient(t)
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	// The honest shapes: the configuration carries the explicit empty list,
	// and the plan Terraform builds from it keeps that list known while
	// every other Computed attribute is marked unknown.
	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	configValues["resources"] = tftypes.NewValue(objType.AttributeTypes["resources"], []tftypes.Value{})
	planValues := map[string]tftypes.Value{}
	for name, value := range configValues {
		planValues[name] = value
	}
	for _, name := range []string{"id", "principal_type", "parent_resource_id", "environment_id",
		"expire_mode", "expire_timestamp", "expire_status", "deploy_status",
		"create_timestamp", "update_timestamp"} {
		planValues[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
	}

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an explicit empty resources list must fail the create")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "empty resources") {
		t.Fatalf("the rejection must explain the empty resources list, got: %v", resp.Diagnostics)
	}
	if got := requests.postCount(); got != 0 {
		t.Fatalf("the rejection must happen before any create request, saw %d create requests", got)
	}
}

// TestUnitConsumerAuthorizationRuleCreateRejectsUnsupportedExpireMode pins the
// apply-side half of the expire_mode contract: the schema's OneOf validator
// only sees the configured value, so a known planned expire_mode the
// configuration did not set — a value a refresh backfilled into the state of
// a rule created with an unsupported mode, carried into a replacement plan by
// UseStateForUnknown — must be rejected by Create with an explicit
// diagnostic, before any create request is dispatched.
func TestUnitConsumerAuthorizationRuleCreateRejectsUnsupportedExpireMode(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitCreateClient(t)
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := map[string]tftypes.Value{}
	for name, value := range configValues {
		planValues[name] = value
	}
	for _, name := range []string{"id", "principal_type", "parent_resource_id", "environment_id",
		"expire_timestamp", "expire_status", "deploy_status",
		"create_timestamp", "update_timestamp"} {
		planValues[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
	}
	// The planned expire_mode is known yet not LongTerm — the shape a
	// backfilled prior state produces on a replacement plan.
	planValues["expire_mode"] = tftypes.NewValue(tftypes.String, "ShortTerm")

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a known planned expire_mode other than LongTerm must fail the create")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "unsupported expire_mode") {
		t.Fatalf("the rejection must explain the unsupported expire_mode, got: %v", resp.Diagnostics)
	}
	if got := requests.postCount(); got != 0 {
		t.Fatalf("the rejection must happen before any create request, saw %d create requests", got)
	}
}

// TestUnitConsumerAuthorizationRuleUpdateRejectsUnresolvedResources pins the
// unknown-plan half of the update guard: resources is the only attribute
// UpdateAuthorizationRule accepts, and UseStateForUnknown carries the prior
// state into the plan whenever the configuration omits the attribute, so a
// plan that still holds an unknown list at apply time cannot be dispatched.
// The old shape fell through the len(planResources) > 0 branch, skipped the
// PUT entirely and reported success without touching the remote rule.
func TestUnitConsumerAuthorizationRuleUpdateRejectsUnresolvedResources(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-target",
		consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	// A genuine update diff whose planned resources list is unknown at apply
	// time — the value the update promised to write cannot be resolved.
	planValues := map[string]tftypes.Value{}
	for name, attrType := range objType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attrType, nil)
	}
	planValues["id"] = tftypes.NewValue(tftypes.String, "c-consumer:acr-target")
	planValues["consumer_id"] = tftypes.NewValue(tftypes.String, "c-consumer")
	planValues["resources"] = tftypes.NewValue(objType.AttributeTypes["resources"], tftypes.UnknownValue)
	planValue := tftypes.NewValue(objType, planValues)
	stateValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query"}, "")

	// The configuration declares resources while its value could not be
	// resolved — the genuinely-unresolved shape the 271378029 gate exists
	// for, as opposed to an omitted configuration.
	configValue := tftypes.NewValue(objType, planValues)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: stateValue},
		Config: tfsdk.Config{Schema: schema, Raw: configValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an update whose planned resources set is still unknown must fail")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "unresolved resources") {
		t.Fatalf("the rejection must explain the unresolved resources list, got: %v", resp.Diagnostics)
	}
	if got := requests.putCount(); got != 0 {
		t.Fatalf("the rejection must happen before any update request, saw %d PUT requests", got)
	}
	// The rejection restores the prior state (271378035): the response state
	// is seeded with the plan whose resources are unknown, which would
	// normalize to null and lose the recorded rule's set.
	if resp.State.Raw.IsNull() {
		t.Fatal("the rejection must keep the prior state, not remove the resource")
	}
	wantResources := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("weather_query")})
	if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); !resources.Equal(wantResources) {
		t.Fatalf("resources = %s, want the prior set %s", resources, wantResources)
	}
}

// TestUnitConsumerAuthorizationRuleUpdateReadBackKeepsPlannedResources pins
// the write-what-you-planned rule of the update read-back: the PUT just
// wrote the planned list, so a read-back response whose rule item carries no
// resources array — the shape a lagging or echoing listing produces — must
// not null the attribute out behind the plan and fail the apply with an
// inconsistent result; the known planned list stays authoritative. The
// Read/refresh path is deliberately different: there the response is the
// only source.
func TestUnitConsumerAuthorizationRuleUpdateReadBackKeepsPlannedResources(t *testing.T) {
	// The target rule item carries no resources key at all.
	target := map[string]interface{}{
		"consumerAuthorizationRuleId": "acr-target",
		"resourceType":                "HttpApiRoute",
		"resourceId":                  "hr-target",
		"deployStatus":                "deployed-retry",
	}
	client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-target",
		consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	// A genuine update diff: the plan grants one resource the prior state does
	// not carry.
	planValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query"}, "")
	stateValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", nil, "")

	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: stateValue},
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("an update whose read-back omits the resources array must not fail: %v", resp.Diagnostics)
	}
	wantResources := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("weather_query")})
	if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); !resources.Equal(wantResources) {
		t.Fatalf("resources = %s, want the planned list %s", resources, wantResources)
	}
	if got := requests.putCount(); got != 1 {
		t.Fatalf("PUT requests = %d, want 1", got)
	}
}

// TestUnitConsumerAuthorizationRuleUpdateWithoutResourcesChangeSkipsPut pins
// the two no-change shapes the 271378029 rework separates from a genuine
// update. Neither shape may dispatch a content-identical PUT the server
// would answer with success while nothing changed, and neither may fail
// before the read-back: the update still succeeds and refreshes the rule.
func TestUnitConsumerAuthorizationRuleUpdateWithoutResourcesChangeSkipsPut(t *testing.T) {
	t.Run("UnknownResourcesBehindOmittedConfig", func(t *testing.T) {
		// resources is still unknown behind an omitted configuration — the
		// prior state carried no value either, so the plan's unknown value
		// is the no-change case, not an unresolvable promise. The old gate
		// rejected any unknown plan outright and a timeouts-only update died
		// before the read-back could refresh the rule.
		echo := consumerAuthorizationRuleUnitItem("acr-target", "hr-target", "deployed-target")
		echo["resources"] = []interface{}{"weather_query"}
		client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-target",
			consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), echo)))
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

		unknownValues := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for name, attrType := range objType.AttributeTypes {
			unknownValues[name] = tftypes.NewValue(attrType, nil)
		}
		unknownValues["id"] = tftypes.NewValue(tftypes.String, "c-consumer:acr-target")
		unknownValues["consumer_id"] = tftypes.NewValue(tftypes.String, "c-consumer")
		unknownValues["resources"] = tftypes.NewValue(objType.AttributeTypes["resources"], tftypes.UnknownValue)
		planValue := tftypes.NewValue(objType, unknownValues)
		stateValue := tftypes.NewValue(objType, unknownValues)
		configValues := make(map[string]tftypes.Value, len(unknownValues))
		for name, value := range unknownValues {
			configValues[name] = value
		}
		// The omitted configuration: resources is null in the config, so the
		// plan's unknown value is not a declared-but-unresolved promise.
		configValues["resources"] = tftypes.NewValue(objType.AttributeTypes["resources"], nil)
		configValue := tftypes.NewValue(objType, configValues)

		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
			State:  tfsdk.State{Schema: schema, Raw: stateValue},
			Config: tfsdk.Config{Schema: schema, Raw: configValue},
		}, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("an update with no resources change must not fail on the unknown plan value: %v", resp.Diagnostics)
		}
		if got := requests.putCount(); got != 0 {
			t.Fatalf("an update with no resources change must not dispatch a PUT, saw %d", got)
		}
		if got := requests.count(); got == 0 {
			t.Fatal("the read-back must still refresh the rule even without a PUT")
		}
		// The read-back converges the unknown planned value onto the echoed
		// set instead of persisting an unknown into the applied state.
		wantResources := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("weather_query")})
		if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); !resources.Equal(wantResources) {
			t.Fatalf("resources = %s, want the echoed set %s", resources, wantResources)
		}
		if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-target" {
			t.Fatalf("deploy_status = %q (null=%v), want deployed-target", status, isNull)
		}
	})

	t.Run("ContentIdenticalPlanSkipsPut", func(t *testing.T) {
		// The plan's resources equal the prior state's by membership — the
		// shape every timeouts-only update produces, since UseStateForUnknown
		// copies the prior value into an omitted attribute. The membership
		// comparison must hold even when the echo reorders or duplicates
		// elements, so the state is built with a reordered echo of the same
		// two resources.
		echo := consumerAuthorizationRuleUnitItem("acr-target", "hr-target", "deployed-target")
		echo["resources"] = []interface{}{"stock_price", "weather_query"}
		client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-target",
			consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), echo)))
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
		planValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query", "stock_price"}, "")
		stateValues := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for name, attrType := range objType.AttributeTypes {
			stateValues[name] = tftypes.NewValue(attrType, nil)
		}
		stateValues["id"] = tftypes.NewValue(tftypes.String, "c-consumer:acr-target")
		stateValues["consumer_id"] = tftypes.NewValue(tftypes.String, "c-consumer")
		stateValues["resources"] = tftypes.NewValue(objType.AttributeTypes["resources"], []tftypes.Value{
			tftypes.NewValue(tftypes.String, "stock_price"),
			tftypes.NewValue(tftypes.String, "weather_query"),
		})
		stateValue := tftypes.NewValue(objType, stateValues)

		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
			State:  tfsdk.State{Schema: schema, Raw: stateValue},
			Config: tfsdk.Config{Schema: schema, Raw: planValue},
		}, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("an update whose planned resources equal the prior state must succeed: %v", resp.Diagnostics)
		}
		if got := requests.putCount(); got != 0 {
			t.Fatalf("a content-identical plan must not re-send the PUT, saw %d", got)
		}
		if got := requests.count(); got == 0 {
			t.Fatal("the read-back must still refresh the rule even without a PUT")
		}
		// The known planned set stays authoritative for the applied state
		// even though the echo arrived in a different order.
		wantResources := types.SetValueMust(types.StringType, []attr.Value{
			types.StringValue("weather_query"), types.StringValue("stock_price")})
		if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); !resources.Equal(wantResources) {
			t.Fatalf("resources = %s, want the planned set %s", resources, wantResources)
		}
	})
}

// TestUnitConsumerAuthorizationRuleUpdateRejectsEmptyResources pins the
// Update half of the empty-list line (269218081): the guard used to depend on
// the prior state — only rejecting the clear when state.Resources was
// non-empty — so after a create or import whose state carried no resources,
// an explicit `resources = []` sailed through as a silent no-op that reported
// success without dispatching the PUT the plan promised. The rejection must
// fire on the explicit known empty list alone, exactly like Create's.
func TestUnitConsumerAuthorizationRuleUpdateRejectsEmptyResources(t *testing.T) {
	testCases := []struct {
		name         string
		stateValue   func(objType tftypes.Object) tftypes.Value
		stateSummary string
	}{
		{
			// The defect scenario: a create or import that left
			// state.Resources null — the old state-dependent guard let the
			// explicit empty list through as a no-op here.
			name: "StateResourcesUnset",
			stateValue: func(objType tftypes.Object) tftypes.Value {
				return consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "", "")
			},
			stateSummary: "state resources null",
		},
		{
			// The previously-covered shape: state still holds one resource.
			name: "StateResourcesHeld",
			stateValue: func(objType tftypes.Object) tftypes.Value {
				return consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query"}, "")
			},
			stateSummary: "state resources [weather_query]",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-target",
				consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
			r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
			// The explicit empty list the user configured.
			planValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{}, "")
			stateValue := tc.stateValue(objType)

			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
				State:  tfsdk.State{Schema: schema, Raw: stateValue},
				Config: tfsdk.Config{Schema: schema, Raw: planValue},
			}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("an explicit empty resources list must fail the update even with %s", tc.stateSummary)
			}
			joined := ""
			for _, diagnostic := range resp.Diagnostics {
				joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
			}
			if !strings.Contains(joined, "clearing resources") {
				t.Fatalf("the rejection must explain the cleared resources list, got: %v", resp.Diagnostics)
			}
			// The rejection must happen before any request: neither the
			// UpdateAuthorizationRule PUT nor the read-back listing runs.
			if got := requests.putCount(); got != 0 {
				t.Fatalf("the rejection must happen before the PUT, saw %d PUT requests", got)
			}
			if got := requests.count(); got != 0 {
				t.Fatalf("the rejection must happen before the read-back, saw %d listing requests", got)
			}
			// The rejection restores the prior state (271378035): the
			// response state is seeded with the planned empty list, which
			// would persist the clear the server never accepted.
			if resp.State.Raw.IsNull() {
				t.Fatal("the rejection must keep the prior state, not remove the resource")
			}
			if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); tc.name == "StateResourcesHeld" && !resources.Equal(types.SetValueMust(types.StringType, []attr.Value{types.StringValue("weather_query")})) {
				t.Fatalf("resources = %s, want the prior set [weather_query]", resources)
			}
		})
	}
}

// TestUnitConsumerAuthorizationRuleUpdateEarlyErrorsKeepPriorState pins the
// 271378035 restores on Update's early exits: a failed PUT and a timeouts
// diagnostic must leave the recorded rule on the values the server still
// holds — the framework seeds the response state with the plan, whose pure
// Computed attributes are unknown and would normalize to null, and whose
// planned resources were never written.
func TestUnitConsumerAuthorizationRuleUpdateEarlyErrorsKeepPriorState(t *testing.T) {
	// priorState builds the prior state carrying a known computed
	// deploy_status and its own resources set, so the assertions can prove
	// the prior values survive instead of the planned ones.
	priorState := func(objType tftypes.Object) tftypes.Value {
		stateValues := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for name, attrType := range objType.AttributeTypes {
			stateValues[name] = tftypes.NewValue(attrType, nil)
		}
		stateValues["id"] = tftypes.NewValue(tftypes.String, "c-consumer:acr-target")
		stateValues["consumer_id"] = tftypes.NewValue(tftypes.String, "c-consumer")
		stateValues["resources"] = tftypes.NewValue(objType.AttributeTypes["resources"], []tftypes.Value{
			tftypes.NewValue(tftypes.String, "stock_price"),
		})
		stateValues["deploy_status"] = tftypes.NewValue(tftypes.String, "deployed-prior")
		return tftypes.NewValue(objType, stateValues)
	}
	assertPriorState := func(t *testing.T, resp *fwresource.UpdateResponse) {
		t.Helper()
		if !resp.Diagnostics.HasError() {
			t.Fatal("the update must fail")
		}
		if resp.State.Raw.IsNull() {
			t.Fatal("the failed update must keep the prior state, not remove the resource")
		}
		if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-prior" {
			t.Fatalf("deploy_status = %q (null=%v), want the prior deployed-prior", status, isNull)
		}
		wantResources := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("stock_price")})
		if resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources"); !resources.Equal(wantResources) {
			t.Fatalf("resources = %s, want the prior set %s", resources, wantResources)
		}
	}

	t.Run("PutErrorRestoresPriorState", func(t *testing.T) {
		// The PUT is answered with a terminal 400: the write policy owns the
		// retry decision and a 4xx is not retryable, so the update fails
		// without a read-back and the prior state survives.
		client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodPut && r.URL.Path == "/v1/authorization-rules/acr-target" {
					requests.recordPut()
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"code":"InvalidParameter","message":"bad resources"}`))
					return
				}
				if consumerAuthorizationRuleUnitServePage(t, requests, consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)), w, r) {
					return
				}
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
			}
		})
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
		planValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query"}, "")
		stateValue := priorState(objType)
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
			State:  tfsdk.State{Schema: schema, Raw: stateValue},
			Config: tfsdk.Config{Schema: schema, Raw: planValue},
		}, resp)

		if got := requests.putCount(); got != 1 {
			t.Fatalf("the PUT must have been dispatched once, saw %d", got)
		}
		if got := requests.count(); got != 0 {
			t.Fatalf("a failed PUT must not run the read-back, saw %d listing requests", got)
		}
		assertPriorState(t, resp)
	})

	t.Run("InvalidTimeoutsRestoresPriorState", func(t *testing.T) {
		// An unparseable update timeout surfaces as an error diagnostic
		// before the PUT: the update fails and the prior state survives.
		client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-target",
			consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
		planValues := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for name, attrType := range objType.AttributeTypes {
			planValues[name] = tftypes.NewValue(attrType, nil)
		}
		planValues["id"] = tftypes.NewValue(tftypes.String, "c-consumer:acr-target")
		planValues["consumer_id"] = tftypes.NewValue(tftypes.String, "c-consumer")
		planValues["resources"] = tftypes.NewValue(objType.AttributeTypes["resources"], []tftypes.Value{
			tftypes.NewValue(tftypes.String, "weather_query"),
		})
		planValues["timeouts"] = consumerAuthorizationRuleUnitTimeoutsValue(objType, "update", "not-a-duration")
		planValue := tftypes.NewValue(objType, planValues)
		stateValue := priorState(objType)
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
			State:  tfsdk.State{Schema: schema, Raw: stateValue},
			Config: tfsdk.Config{Schema: schema, Raw: planValue},
		}, resp)

		if got := requests.putCount(); got != 0 {
			t.Fatalf("the timeouts diagnostic must fail the update before the PUT, saw %d", got)
		}
		if got := requests.count(); got != 0 {
			t.Fatalf("the timeouts diagnostic must fail the update before the read-back, saw %d", got)
		}
		assertPriorState(t, resp)
	})
}

// TestUnitConsumerAuthorizationRuleCreateReadBackRetriesNotFound pins the
// eventual-consistency fix (269218080): Create posts the rule successfully,
// but the consumerId-filtered listing it reads back can lag — the first walk
// completes without the new rule and reports it not-found. The read-back must
// poll the not-found case inside the create timeout instead of failing the
// apply: a plain failure would taint a rule that exists remotely, and the
// next apply's destroy+create could leave an untracked duplicate behind.
func TestUnitConsumerAuthorizationRuleCreateReadBackRetriesNotFound(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-unit-rule", "hr-unit-route", "deployed-target")
	client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost && r.URL.Path == "/v1/authorization-rules" {
				requests.recordPost()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"consumerAuthorizationRuleIds":["acr-unit-rule"]}}`))
				return
			}
			// The first listing walk lags behind the create and answers with
			// fillers only; the retry sees the rule on page 1.
			pages := func(pageNumber int) []interface{} {
				if requests.count() <= 1 {
					return consumerAuthorizationRuleUnitFiller(10)
				}
				return append(consumerAuthorizationRuleUnitFiller(10), target)
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	// resources stays unset so the server derives the authorized set — the
	// shape a plain create takes.
	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := map[string]tftypes.Value{}
	for name, value := range configValues {
		planValues[name] = value
	}
	for _, name := range []string{"id", "principal_type", "parent_resource_id", "environment_id",
		"expire_mode", "expire_timestamp", "expire_status", "deploy_status",
		"create_timestamp", "update_timestamp"} {
		planValues[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
	}

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a read-back that only lags behind the create must not fail it: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("the created rule must land in the state")
	}
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-unit-consumer:acr-unit-rule" {
		t.Fatalf("id = %q (null=%v), want c-unit-consumer:acr-unit-rule", id, isNull)
	}
	if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-target" {
		t.Fatalf("deploy_status = %q (null=%v), want deployed-target", status, isNull)
	}
	// One create, and at least two listing walks: the lagging first attempt
	// plus the retry that finds the rule.
	if got := requests.postCount(); got != 1 {
		t.Fatalf("POST requests = %d, want 1", got)
	}
	if got := requests.count(); got < 2 {
		t.Fatalf("listing requests = %d, want at least 2 (the lagging walk and the retry)", got)
	}
}

// TestUnitConsumerAuthorizationRuleResourcesValuesPropagatesDiagnostics pins
// the 269218089 helper contract: a null or unknown set reads as unset, a
// well-formed set flattens, and an ElementsAs conversion failure — for
// example a null element coming from a nullable variable — surfaces as
// diagnostics instead of being folded into "empty", which Update would then
// treat as a silent no-op.
func TestUnitConsumerAuthorizationRuleResourcesValuesPropagatesDiagnostics(t *testing.T) {
	ctx := context.Background()
	// A null set reads as unset.
	values, diags := consumerAuthorizationRuleResourcesValues(ctx, types.SetNull(types.StringType))
	if values != nil || diags.HasError() {
		t.Fatalf("null set = (%v, %v), want (nil, no error)", values, diags)
	}
	// An unknown set reads as unset.
	values, diags = consumerAuthorizationRuleResourcesValues(ctx, types.SetUnknown(types.StringType))
	if values != nil || diags.HasError() {
		t.Fatalf("unknown set = (%v, %v), want (nil, no error)", values, diags)
	}
	// A null element is a conversion failure that must surface.
	nullElement := types.SetValueMust(types.StringType, []attr.Value{types.StringNull()})
	values, diags = consumerAuthorizationRuleResourcesValues(ctx, nullElement)
	if !diags.HasError() {
		t.Fatalf("a set with a null element must produce diagnostics, got values %v", values)
	}
	if values != nil {
		t.Fatalf("a failed conversion must not also report values, got %v", values)
	}
	// A well-formed set flattens without diagnostics.
	set := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("weather_query"), types.StringValue("stock_price"),
	})
	values, diags = consumerAuthorizationRuleResourcesValues(ctx, set)
	if diags.HasError() {
		t.Fatalf("a well-formed set must not error: %v", diags)
	}
	if !reflect.DeepEqual(values, []string{"weather_query", "stock_price"}) {
		t.Fatalf("values = %v, want [weather_query stock_price]", values)
	}
}

// TestUnitConsumerAuthorizationRuleResponseResourcesRejectsTypeDrift pins the
// 269218093 contract: an absent resources field reads as null so the
// configured value can carry over, string arrays map to the model set, and
// every other non-nil shape — a contract drift such as a string or a map, or
// a non-string element — is a response-contract error instead of being
// silently normalized to null.
func TestUnitConsumerAuthorizationRuleResponseResourcesRejectsTypeDrift(t *testing.T) {
	// An absent field reads as null with no diagnostics.
	set, diags := consumerAuthorizationRuleResponseResources(nil)
	if !set.IsNull() || diags.HasError() {
		t.Fatalf("absent resources = (%s, %v), want (null, no error)", set, diags)
	}
	// A string array maps to the model set.
	set, diags = consumerAuthorizationRuleResponseResources([]interface{}{"weather_query"})
	if diags.HasError() {
		t.Fatalf("a string array must not error: %v", diags)
	}
	want := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("weather_query")})
	if !set.Equal(want) {
		t.Fatalf("set = %s, want %s", set, want)
	}
	// A non-nil non-list value is a contract error, not an omitted field.
	for name, raw := range map[string]interface{}{
		"StringDrift": "weather_query",
		"MapDrift":    map[string]interface{}{"weather_query": true},
	} {
		set, diags = consumerAuthorizationRuleResponseResources(raw)
		if !diags.HasError() {
			t.Fatalf("%s must be rejected as a contract drift", name)
		}
		joined := ""
		for _, diagnostic := range diags {
			joined += diagnostic.Detail()
		}
		if !strings.Contains(joined, "unexpected type") {
			t.Fatalf("%s must name the drifted type, got: %v", name, diags)
		}
		if !set.IsNull() {
			t.Fatalf("%s must not smuggle a value into state", name)
		}
	}
	// A non-string element remains a contract error.
	set, diags = consumerAuthorizationRuleResponseResources([]interface{}{map[string]interface{}{}})
	if !diags.HasError() {
		t.Fatal("a non-string element must be rejected")
	}
}

// ---- narrowed not-found mapping (F-01, 269456721) ----

// TestUnitConsumerAuthorizationRuleIsNotFound pins the narrowed not-found
// mapping: exactly the typed SDK 404, the business codes that name this rule
// missing — the contract's NotFound.ConsumerAuthorizationRule (270232692),
// the suffixed NotFound.ConsumerAuthorizationRuleNotFound spelling, and the
// deployed service's DatabaseError.RecordNotFound, spelled with independent
// literals so the test does not merely re-assert the constants — and the
// sentinel the completed listing walk reports prove this rule is absent,
// including through the ComplexError wrapper the call site adds, which needs
// the manual cause walk because ComplexError does not implement Unwrap.
// The contract code is exercised both bare and wrapped without a status
// code, pinning the non-404 delivery the 2xx envelope with Code/Message
// produces (the client synthesizes it into an SDKError at the default
// status 200). Everything else — another entity's NotFound.*, a plain 4xx/5xx
// or a message that merely contains "not found", the provider's generic
// string not-found and any plain error — must keep the predicate false so
// the call fails as-is instead of removing live state or reporting a
// successful delete for a rule whose fate is unknown.
func TestUnitConsumerAuthorizationRuleIsNotFound(t *testing.T) {
	wrap := func(err error) error {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "c-consumer", "/v1/authorization-rules", errs.AlibabaCloudSdkGoERROR)
	}
	sentinel := &consumerAuthorizationRuleWalkNotFound{consumerId: "c-consumer", target: "rule id acr-target"}
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "Nil", err: nil, want: false},
		{name: "Status404WithoutCode", err: &tea.SDKError{Message: tea.String("code: 404, rule not found"), StatusCode: tea.Int(404)}, want: true},
		{name: "Status404WithoutCodeWrapped", err: wrap(&tea.SDKError{Message: tea.String("code: 404, rule not found"), StatusCode: tea.Int(404)}), want: true},
		{name: "LiteralCode404", err: &tea.SDKError{Code: tea.String("404"), Message: tea.String("rule not found"), StatusCode: tea.Int(404)}, want: true},
		{name: "LiteralCode404WithoutStatus", err: &tea.SDKError{Code: tea.String("404"), Message: tea.String("rule not found")}, want: true},
		{name: "ContractBusinessCodeWithoutStatus", err: &tea.SDKError{Code: tea.String("NotFound.ConsumerAuthorizationRule"), Message: tea.String("the authorization rule is gone")}, want: true},
		{name: "ContractBusinessCodeWithoutStatusWrapped", err: wrap(&tea.SDKError{Code: tea.String("NotFound.ConsumerAuthorizationRule"), Message: tea.String("the authorization rule is gone")}), want: true},
		{name: "DocumentedBusinessCode", err: &tea.SDKError{Code: tea.String("NotFound.ConsumerAuthorizationRuleNotFound"), Message: tea.String("the authorization rule is gone")}, want: true},
		{name: "DocumentedBusinessCodeWrapped", err: wrap(&tea.SDKError{Code: tea.String("NotFound.ConsumerAuthorizationRuleNotFound"), Message: tea.String("the authorization rule is gone")}), want: true},
		{name: "DeployedBusinessCode", err: &tea.SDKError{Code: tea.String("DatabaseError.RecordNotFound"), Message: tea.String("record not found")}, want: true},
		{name: "DeployedBusinessCodeWrapped", err: wrap(&tea.SDKError{Code: tea.String("DatabaseError.RecordNotFound"), Message: tea.String("record not found")}), want: true},
		{name: "WalkSentinel", err: sentinel, want: true},
		{name: "WalkSentinelWrapped", err: wrap(sentinel), want: true},
		// errs.IsTypedNotFound matches any 404 status regardless of Code, so a
		// code that names another entity must stay that entity's error even on
		// an HTTP 404: consulting the code first is the whole fix (271065927).
		{name: "OtherEntityNotFoundIsNotAbsence", err: &tea.SDKError{Code: tea.String("NotFound.ConsumerNotFound"), Message: tea.String("the consumer is gone")}, want: false},
		{name: "OtherEntityNotFoundOnStatus404IsNotAbsence", err: &tea.SDKError{Code: tea.String("NotFound.ConsumerNotFound"), Message: tea.String("the consumer is gone"), StatusCode: tea.Int(404)}, want: false},
		{name: "GatewayNotFoundOnStatus404IsNotAbsence", err: &tea.SDKError{Code: tea.String("NotFound.Gateway"), Message: tea.String("the gateway is gone"), StatusCode: tea.Int(404)}, want: false},
		{name: "RouteNotFoundOnStatus404IsNotAbsence", err: &tea.SDKError{Code: tea.String("NotFound.HttpApiRoute"), Message: tea.String("the route is gone"), StatusCode: tea.Int(404)}, want: false},
		{name: "BareNotFoundCodeIsNotAbsence", err: &tea.SDKError{Code: tea.String("NotFound"), Message: tea.String("something else is gone")}, want: false},
		{name: "BareNotFoundCodeOnStatus404IsNotAbsence", err: &tea.SDKError{Code: tea.String("NotFound"), Message: tea.String("something else is gone"), StatusCode: tea.Int(404)}, want: false},
		{name: "ForbiddenWithNotFoundMessage", err: &tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("the consumer is not found in this gateway"), StatusCode: tea.Int(403)}, want: false},
		{name: "ProviderStringNotFound", err: errs.GetNotFoundErrorFromString("ConsumerAuthorizationRule (c-consumer:acr-target) is not found"), want: false},
		{name: "PlainError", err: fmt.Errorf("something failed"), want: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := consumerAuthorizationRuleIsNotFound(tc.err); got != tc.want {
				t.Fatalf("consumerAuthorizationRuleIsNotFound(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// ---- budget-bounded refresh re-check ----

// TestUnitConsumerAuthorizationRuleRefreshRetryable pins the refresh's
// bounded re-checks: an API-level not-found — an externally deleted consumer
// answers the listing with a 404 the walk turns into an SDK error, not the
// sentinel — is re-asked only while the check count is still within
// consumerAuthorizationRuleApiNotFoundRechecks, so a deleted consumer fails
// fast instead of riding the full read timeout (271065902); the sentinel of
// a completed walk — the listing lags behind a fresh write no matter how
// many pages the walk visited, so the page count no longer splits the
// verdict — is re-checked only while the walk count is still within
// consumerAuthorizationRuleRefreshRechecks and the remaining budget covers
// the read policy's first backoff; a budget the backoff outlives keeps the
// verdict, a walk count past the recheck bound keeps it too, and the
// sentinel that survives both bounds still removes the state. Anything else
// is not re-checked.
func TestUnitConsumerAuthorizationRuleRefreshRetryable(t *testing.T) {
	wrap := func(err error) error {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "c-consumer", "/v1/authorization-rules", errs.AlibabaCloudSdkGoERROR)
	}
	withinBudget := time.Now().Add(consumerAuthorizationRuleTimeout)
	runningOut := time.Now().Add(500 * time.Millisecond)
	apiPastBound := consumerAuthorizationRuleApiNotFoundRechecks + 1
	testCases := []struct {
		name              string
		err               error
		deadline          time.Time
		completedMisses   int
		apiNotFoundChecks int
		want              bool
	}{
		{name: "Nil", err: nil, deadline: withinBudget, want: false},
		{name: "Status404WithoutCode", err: &tea.SDKError{Message: tea.String("code: 404, rule not found"), StatusCode: tea.Int(404)}, deadline: runningOut, want: true},
		{name: "Status404WithoutCodePastApiRecheckBound", err: &tea.SDKError{Message: tea.String("code: 404, rule not found"), StatusCode: tea.Int(404)}, deadline: runningOut, apiNotFoundChecks: apiPastBound, want: false},
		{name: "ContractBusinessCode", err: &tea.SDKError{Code: tea.String("NotFound.ConsumerAuthorizationRule"), Message: tea.String("the authorization rule is gone")}, deadline: runningOut, want: true},
		{name: "ContractBusinessCodePastApiRecheckBound", err: &tea.SDKError{Code: tea.String("NotFound.ConsumerAuthorizationRule"), Message: tea.String("the authorization rule is gone")}, deadline: runningOut, apiNotFoundChecks: apiPastBound, want: false},
		{name: "ContractBusinessCodeWrapped", err: wrap(&tea.SDKError{Code: tea.String("NotFound.ConsumerAuthorizationRule"), Message: tea.String("the authorization rule is gone")}), deadline: runningOut, want: true},
		{name: "DocumentedBusinessCode", err: &tea.SDKError{Code: tea.String("NotFound.ConsumerAuthorizationRuleNotFound"), Message: tea.String("the authorization rule is gone")}, deadline: runningOut, want: true},
		{name: "DeployedBusinessCodePastApiRecheckBound", err: wrap(&tea.SDKError{Code: tea.String("DatabaseError.RecordNotFound"), Message: tea.String("record not found")}), deadline: runningOut, apiNotFoundChecks: apiPastBound, want: false},
		{name: "WalkSentinelWithinBudget", err: &consumerAuthorizationRuleWalkNotFound{consumerId: "c-consumer", target: "rule id acr-target"}, deadline: withinBudget, completedMisses: 1, want: true},
		{name: "WalkSentinelWrapped", err: wrap(&consumerAuthorizationRuleWalkNotFound{consumerId: "c-consumer", target: "rule id acr-target"}), deadline: withinBudget, completedMisses: 1, want: true},
		{name: "WalkSentinelPastRecheckBound", err: &consumerAuthorizationRuleWalkNotFound{consumerId: "c-consumer", target: "rule id acr-target"}, deadline: withinBudget, completedMisses: consumerAuthorizationRuleRefreshRechecks + 1, want: false},
		{name: "WalkSentinelWrappedPastRecheckBound", err: wrap(&consumerAuthorizationRuleWalkNotFound{consumerId: "c-consumer", target: "rule id acr-target"}), deadline: withinBudget, completedMisses: consumerAuthorizationRuleRefreshRechecks + 1, want: false},
		{name: "WalkSentinelBackoffOutlivesBudget", err: &consumerAuthorizationRuleWalkNotFound{consumerId: "c-consumer", target: "rule id acr-target"}, deadline: runningOut, completedMisses: 1, want: false},
		{name: "WalkSentinelWrappedBackoffOutlivesBudget", err: wrap(&consumerAuthorizationRuleWalkNotFound{consumerId: "c-consumer", target: "rule id acr-target"}), deadline: runningOut, completedMisses: 1, want: false},
		{name: "PlainError", err: fmt.Errorf("something failed"), deadline: withinBudget, want: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := consumerAuthorizationRuleRefreshRetryable(tc.err, tc.deadline, tc.completedMisses, tc.apiNotFoundChecks); got != tc.want {
				t.Fatalf("consumerAuthorizationRuleRefreshRetryable(%v, %v, %d, %d) = %v, want %v", tc.err, tc.deadline, tc.completedMisses, tc.apiNotFoundChecks, got, tc.want)
			}
		})
	}
}

// ---- read and update read-back bounded retry (F-02, 269456735) ----

// TestUnitConsumerAuthorizationRuleReadRetriesNotFound pins the refresh
// retry: the listing lags behind a just-created rule, so the first walk
// reports the not-found sentinel; the retry rides out the eventual
// consistency window inside the read timeout and the second walk finds the
// rule, so the state is refreshed instead of removed.
func TestUnitConsumerAuthorizationRuleReadRetriesNotFound(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-target", "hr-target", "deployed-retry")
	client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			// The first listing walk lags behind the create; the retry sees
			// the rule on page 1.
			pages := func(pageNumber int) []interface{} {
				if requests.count() <= 1 {
					return consumerAuthorizationRuleUnitFiller(10)
				}
				return append(consumerAuthorizationRuleUnitFiller(10), target)
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "", "")

	resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a refresh that only lags behind the listing must not fail: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("the rule exists remotely, the state must be refreshed — not removed")
	}
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-consumer:acr-target" {
		t.Fatalf("id = %q (null=%v), want c-consumer:acr-target", id, isNull)
	}
	if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-retry" {
		t.Fatalf("deploy_status = %q (null=%v), want deployed-retry", status, isNull)
	}
	// The lagging walk plus the retry that finds the rule.
	if got := requests.count(); got < 2 {
		t.Fatalf("listing requests = %d, want at least 2 (the lagging walk and the retry)", got)
	}
}

// TestUnitConsumerAuthorizationRuleUpdateReadBackRetriesNotFound pins the
// update read-back retry: the PUT succeeds, the first listing walk lags
// behind the write, and the retry inside the update timeout sees the rule on
// the second walk — so the update succeeds and reports the refreshed rule
// instead of failing with a not-found read-back.
func TestUnitConsumerAuthorizationRuleUpdateReadBackRetriesNotFound(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-target", "hr-target", "deployed-retry")
	client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPut && r.URL.Path == "/v1/authorization-rules/acr-target" {
				requests.recordPut()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
				return
			}
			// The first listing walk lags behind the write; the retry sees
			// the updated rule on page 1.
			pages := func(pageNumber int) []interface{} {
				if requests.count() <= 1 {
					return consumerAuthorizationRuleUnitFiller(10)
				}
				return append(consumerAuthorizationRuleUnitFiller(10), target)
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	// A genuine update diff: the plan grants one resource the prior state
	// does not carry.
	planValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query"}, "")
	stateValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", nil, "")

	// The framework seeds the response state with the planned state before
	// calling Update.
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: stateValue},
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("an update whose read-back only lags behind the write must not fail: %v", resp.Diagnostics)
	}
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-consumer:acr-target" {
		t.Fatalf("id = %q (null=%v), want c-consumer:acr-target", id, isNull)
	}
	if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-retry" {
		t.Fatalf("deploy_status = %q (null=%v), want deployed-retry", status, isNull)
	}
	// The PUT was dispatched exactly once, and the read-back needed the
	// lagging walk plus the retry that found the rule.
	if got := requests.putCount(); got != 1 {
		t.Fatalf("PUT requests = %d, want 1", got)
	}
	if got := requests.count(); got < 2 {
		t.Fatalf("listing requests = %d, want at least 2 (the lagging walk and the retry)", got)
	}
}

// ---- create-id recovery (F-11, 269456750) ----

// newConsumerAuthorizationRuleUnitCreateClientWithoutId builds the orphan
// flavor of the create mock server: the CreateConsumerAuthorizationRules
// POST answers Ok while carrying an empty consumerAuthorizationRuleIds array
// — the server created the rule, but the response gives no usable id.
func newConsumerAuthorizationRuleUnitCreateClientWithoutId(t *testing.T, pages func(pageNumber int) []interface{}) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost && r.URL.Path == "/v1/authorization-rules" {
				requests.recordPost()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"consumerAuthorizationRuleIds":[]}}`))
				return
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// consumerAuthorizationRuleUnitCreatePlan builds the create plan of a plain
// create — the required attributes set, the computed attributes unknown — so
// the recovery tests only add their timeouts override.
func consumerAuthorizationRuleUnitCreatePlan(t *testing.T, objType tftypes.Object, configValues map[string]tftypes.Value) map[string]tftypes.Value {
	t.Helper()
	planValues := map[string]tftypes.Value{}
	for name, value := range configValues {
		planValues[name] = value
	}
	for _, name := range []string{"id", "principal_type", "parent_resource_id", "environment_id",
		"expire_mode", "expire_timestamp", "expire_status", "deploy_status",
		"create_timestamp", "update_timestamp"} {
		planValues[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
	}
	return planValues
}

// TestUnitConsumerAuthorizationRuleCreateRecoversRuleIdFromListing pins the
// orphan fix: a 2xx create whose response carries no usable
// consumerAuthorizationRuleId must not end the apply with no state. The
// listing already holds the created rule — it matches the create body's
// resourceType and identifier — so the recovery restores the id, the create
// succeeds, and a warning documents that the id came from the listing.
func TestUnitConsumerAuthorizationRuleCreateRecoversRuleIdFromListing(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-recovered", "hr-unit-route", "deployed-recovered")
	client, requests := newConsumerAuthorizationRuleUnitCreateClientWithoutId(t,
		consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a create whose id is recoverable must not fail: %v", resp.Diagnostics)
	}
	// The recovery must be visible: a warning explains where the id came
	// from, so the operator can diagnose the lagging create response.
	warned := false
	for _, diagnostic := range resp.Diagnostics {
		if diagnostic.Severity() == diag.SeverityWarning && strings.Contains(diagnostic.Detail(), "acr-recovered") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("expected a warning naming the recovered id, got: %v", resp.Diagnostics)
	}
	// The rule is tracked with the composite id built from the recovered
	// rule id, and the read-back refreshed the computed attributes.
	if resp.State.Raw.IsNull() {
		t.Fatal("the created rule must land in the state — an unrecovered id would orphan it")
	}
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-unit-consumer:acr-recovered" {
		t.Fatalf("id = %q (null=%v), want c-unit-consumer:acr-recovered", id, isNull)
	}
	if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-recovered" {
		t.Fatalf("deploy_status = %q (null=%v), want deployed-recovered", status, isNull)
	}
	// One create, and two listing walks: the recovery walk that restored the
	// id plus the read-back walk that refreshed the state.
	if got := requests.postCount(); got != 1 {
		t.Fatalf("POST requests = %d, want 1", got)
	}
	if got := requests.count(); got != 2 {
		t.Fatalf("listing requests = %d, want 2 (the recovery walk and the read-back walk)", got)
	}
}

// TestUnitConsumerAuthorizationRuleCreateWritesSentinelWhenIdUnrecoverable
// pins the OP-ORPHAN/F-10 fix on the honest-failure side: a 2xx create whose
// response carries no usable consumerAuthorizationRuleIds and whose rule
// cannot be matched in the listing must not end the apply with no state —
// the rule was committed, so an empty state would orphan it. The state keeps
// a recoverable identity instead: the composite id carries the unresolved
// sentinel and the business key — consumer, resourceType, resourceId — is
// written alongside it, so the next apply's Read, Update and Delete resolve
// the real rule by walking the listing with that key. The apply still fails
// with the unreadable attribute named — the operator sees why the id could
// not be established — and Terraform taints the recorded resource so the
// next apply destroys and recreates it in place. The create budget is pinned
// to one second so the recovery retry runs out after the first walk instead
// of polling the five minute default.
func TestUnitConsumerAuthorizationRuleCreateWritesSentinelWhenIdUnrecoverable(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitCreateClientWithoutId(t,
		consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)
	planValues["timeouts"] = consumerAuthorizationRuleUnitTimeoutsValue(objType, "create", "1s")

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose id cannot be established must fail the apply so the resource is tainted")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "consumerAuthorizationRuleIds") {
		t.Fatalf("the failure must name the unreadable attribute, got: %v", resp.Diagnostics)
	}
	// The sentinel identity must land in the state: the composite id carries
	// the unresolved marker and the business key sits alongside it.
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-unit-consumer:unresolved" {
		t.Fatalf("id = %q (null=%v), want the unresolved sentinel composite id c-unit-consumer:unresolved", id, isNull)
	}
	if consumer, isNull := consumerAuthorizationRuleStateString(t, resp.State, "consumer_id"); isNull || consumer != "c-unit-consumer" {
		t.Fatalf("consumer_id = %q (null=%v), want the business key's consumer", consumer, isNull)
	}
	if resourceType, isNull := consumerAuthorizationRuleStateString(t, resp.State, "resource_type"); isNull || resourceType != "HttpApiRoute" {
		t.Fatalf("resource_type = %q (null=%v), want the business key's resource type", resourceType, isNull)
	}
	if resourceId, isNull := consumerAuthorizationRuleStateString(t, resp.State, "resource_id"); isNull || resourceId != "hr-unit-route" {
		t.Fatalf("resource_id = %q (null=%v), want the business key's resource id", resourceId, isNull)
	}
	// One create POST, and the recovery walk ran at least once before the
	// budget ran out.
	if got := requests.postCount(); got != 1 {
		t.Fatalf("POST requests = %d, want 1", got)
	}
	if got := requests.count(); got < 1 {
		t.Fatalf("listing requests = %d, want at least 1 (the recovery walk)", got)
	}
}

// TestUnitConsumerAuthorizationRuleMatchesIdentifier pins the create-id
// recovery matcher: the resourceType and resourceId are exact matches — they
// are required in the create body — while the write-only context is compared
// only when the listing item echoes it, and the resources set matches by
// membership so a reordered or deduplicated echo still counts as the same rule.
func TestUnitConsumerAuthorizationRuleMatchesIdentifier(t *testing.T) {
	baseIdentifier := map[string]interface{}{
		"resourceId":       "hr-route",
		"environmentId":    "env-1",
		"parentResourceId": "api-1",
		"resources":        []string{"weather_query", "stock_price"},
	}
	baseItem := func(mutate func(map[string]interface{})) map[string]interface{} {
		item := map[string]interface{}{
			"consumerAuthorizationRuleId": "acr-1",
			"resourceType":                "HttpApiRoute",
			"resourceId":                  "hr-route",
			"environmentId":               "env-1",
			"parentResourceId":            "api-1",
			"resources":                   []interface{}{"weather_query", "stock_price"},
		}
		if mutate != nil {
			mutate(item)
		}
		return item
	}
	testCases := []struct {
		name string
		item map[string]interface{}
		// ident defaults to baseIdentifier; a nil value means "no key".
		ident map[string]interface{}
		want  bool
	}{
		{name: "ExactMatch", item: baseItem(nil), want: true},
		{name: "ResourcesOrderIsIrrelevant", item: baseItem(func(m map[string]interface{}) {
			m["resources"] = []interface{}{"stock_price", "weather_query"}
		}), want: true},
		{name: "ResourceTypeMismatch", item: baseItem(func(m map[string]interface{}) {
			m["resourceType"] = "HttpApi"
		}), want: false},
		{name: "ResourceIdMismatch", item: baseItem(func(m map[string]interface{}) {
			m["resourceId"] = "hr-other"
		}), want: false},
		{name: "EnvironmentMismatch", item: baseItem(func(m map[string]interface{}) {
			m["environmentId"] = "env-2"
		}), want: false},
		{name: "EnvironmentEchoedThroughEnvironmentInfo", item: baseItem(func(m map[string]interface{}) {
			delete(m, "environmentId")
			m["environmentInfo"] = map[string]interface{}{"environmentId": "env-1"}
		}), want: true},
		{name: "ItemWithoutEchoedEnvironmentStillMatches", item: baseItem(func(m map[string]interface{}) {
			delete(m, "environmentId")
		}), want: true},
		{name: "ParentMismatch", item: baseItem(func(m map[string]interface{}) {
			m["parentResourceId"] = "api-2"
		}), want: false},
		{name: "ItemWithoutEchoedParentStillMatches", item: baseItem(func(m map[string]interface{}) {
			delete(m, "parentResourceId")
		}), want: true},
		{name: "ResourcesMismatch", item: baseItem(func(m map[string]interface{}) {
			m["resources"] = []interface{}{"weather_query"}
		}), want: false},
		{name: "ResourcesElementDriftIsRejected", item: baseItem(func(m map[string]interface{}) {
			m["resources"] = []interface{}{"weather_query", map[string]interface{}{}}
		}), want: false},
		{name: "ItemWithoutEchoedResourcesStillMatches", item: baseItem(func(m map[string]interface{}) {
			delete(m, "resources")
		}), want: true},
		{name: "IdentifierWithoutOptionalContextMatchesBareItem", item: baseItem(func(m map[string]interface{}) {
			delete(m, "environmentId")
			delete(m, "parentResourceId")
			delete(m, "resources")
		}), ident: map[string]interface{}{"resourceId": "hr-route"}, want: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ident := tc.ident
			if ident == nil {
				ident = baseIdentifier
			}
			if got := consumerAuthorizationRuleMatchesIdentifier(tc.item, "HttpApiRoute", ident); got != tc.want {
				t.Fatalf("consumerAuthorizationRuleMatchesIdentifier(%v, HttpApiRoute, %v) = %v, want %v", tc.item, ident, got, tc.want)
			}
		})
	}
}

// ---- timeouts block (F-02 support) ----

// TestUnitConsumerAuthorizationRuleTimeouts pins the read lifecycle join the
// bounded retries read their budget from: the schema declares the timeouts
// block with the read key, a null timeouts object falls back to the five
// minute default, a configured duration is honored, and an invalid duration
// falls back to the default with a diagnostic instead of silently breaking
// the retry budget.
func TestUnitConsumerAuthorizationRuleTimeouts(t *testing.T) {
	r := &consumerAuthorizationRuleResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp)
	}
	if _, ok := schemaResp.Schema.Blocks["timeouts"]; !ok {
		t.Fatal("schema must declare the official timeouts block")
	}

	ctx := context.Background()
	nullTimeouts := timeouts.Value{Object: types.ObjectNull(consumerAuthorizationRuleTimeoutAttrTypes)}
	if got, diags := nullTimeouts.Create(ctx, consumerAuthorizationRuleTimeout); diags.HasError() || got != consumerAuthorizationRuleTimeout {
		t.Errorf("null create timeout = %s (diags %v), want default %s", got, diags, consumerAuthorizationRuleTimeout)
	}
	if got, diags := nullTimeouts.Read(ctx, consumerAuthorizationRuleTimeout); diags.HasError() || got != consumerAuthorizationRuleTimeout {
		t.Errorf("null read timeout = %s (diags %v), want default %s", got, diags, consumerAuthorizationRuleTimeout)
	}
	if got, diags := nullTimeouts.Update(ctx, consumerAuthorizationRuleTimeout); diags.HasError() || got != consumerAuthorizationRuleTimeout {
		t.Errorf("null update timeout = %s (diags %v), want default %s", got, diags, consumerAuthorizationRuleTimeout)
	}
	if got, diags := nullTimeouts.Delete(ctx, consumerAuthorizationRuleTimeout); diags.HasError() || got != consumerAuthorizationRuleTimeout {
		t.Errorf("null delete timeout = %s (diags %v), want default %s", got, diags, consumerAuthorizationRuleTimeout)
	}

	custom := timeouts.Value{Object: types.ObjectValueMust(consumerAuthorizationRuleTimeoutAttrTypes, map[string]attr.Value{
		"create": types.StringValue("2m"),
		"read":   types.StringValue("3m"),
		"update": types.StringValue("4m"),
		"delete": types.StringValue("5m"),
	})}
	if got, diags := custom.Create(ctx, consumerAuthorizationRuleTimeout); diags.HasError() || got != 2*time.Minute {
		t.Errorf("custom create timeout = %s (diags %v), want 2m", got, diags)
	}
	if got, diags := custom.Read(ctx, consumerAuthorizationRuleTimeout); diags.HasError() || got != 3*time.Minute {
		t.Errorf("custom read timeout = %s (diags %v), want 3m", got, diags)
	}
	if got, diags := custom.Update(ctx, consumerAuthorizationRuleTimeout); diags.HasError() || got != 4*time.Minute {
		t.Errorf("custom update timeout = %s (diags %v), want 4m", got, diags)
	}
	if got, diags := custom.Delete(ctx, consumerAuthorizationRuleTimeout); diags.HasError() || got != 5*time.Minute {
		t.Errorf("custom delete timeout = %s (diags %v), want 5m", got, diags)
	}

	invalid := timeouts.Value{Object: types.ObjectValueMust(consumerAuthorizationRuleTimeoutAttrTypes, map[string]attr.Value{
		"create": types.StringValue("not-a-duration"),
		"read":   types.StringNull(),
		"update": types.StringNull(),
		"delete": types.StringNull(),
	})}
	if got, diags := invalid.Create(ctx, consumerAuthorizationRuleTimeout); !diags.HasError() || got != consumerAuthorizationRuleTimeout {
		t.Errorf("invalid create timeout = %s (diags %v), want default with diagnostic", got, diags)
	}
}

// ---- unresolved configured writes (F-06, 270122962) ----

// TestUnitConsumerAuthorizationRuleConfiguredWriteUnknown pins the create
// guard: an attribute the configuration declares but whose planned value is
// still unknown cannot be carried by the create request — the body would
// omit it and the server would derive a value the configuration never asked
// for — so the create fails with every unresolved field named. A null
// configuration legitimately leaves the value unknown (the server-derivation
// path) and a fully known plan passes untouched. expire_timestamp is not in
// the set: the schema no longer accepts it from the configuration (F-01), so
// its planned value is server-stamped, never a configured unknown.
func TestUnitConsumerAuthorizationRuleConfiguredWriteUnknown(t *testing.T) {
	configured := consumerAuthorizationRuleResourceModel{
		EnvironmentId:    types.StringValue("env-unit"),
		ParentResourceId: types.StringValue("api-unit"),
		Resources:        types.SetValueMust(types.StringType, []attr.Value{types.StringValue("weather_query")}),
		ExpireMode:       types.StringValue("LongTerm"),
	}
	unknownDerived := consumerAuthorizationRuleResourceModel{
		EnvironmentId:    types.StringUnknown(),
		ParentResourceId: types.StringUnknown(),
		Resources:        types.SetUnknown(types.StringType),
		ExpireMode:       types.StringUnknown(),
	}

	// Every write attribute configured but unknown: the error names them all
	// so the operator knows which references to make known before applying.
	diags := consumerAuthorizationRuleConfiguredWriteUnknownDiags(configured, unknownDerived)
	if !diags.HasError() {
		t.Fatal("a configured write attribute that is still unknown must fail the create")
	}
	joined := ""
	for _, diagnostic := range diags {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	for _, field := range []string{"environment_id", "parent_resource_id", "resources", "expire_mode"} {
		if !strings.Contains(joined, field) {
			t.Errorf("the diagnostic must name %q, got: %s", field, joined)
		}
	}

	// Only one unresolved attribute: the error names just that one.
	partial := unknownDerived
	partial.EnvironmentId = types.StringValue("env-unit")
	partial.ParentResourceId = types.StringValue("api-unit")
	partial.ExpireMode = types.StringValue("LongTerm")
	diags = consumerAuthorizationRuleConfiguredWriteUnknownDiags(configured, partial)
	if !diags.HasError() {
		t.Fatal("an unresolved resources list must fail the create")
	}
	joined = ""
	for _, diagnostic := range diags {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "resources") {
		t.Errorf("the diagnostic must name the unresolved attribute, got: %s", joined)
	}
	for _, field := range []string{"environment_id", "parent_resource_id", "expire_mode"} {
		if strings.Contains(joined, field) {
			t.Errorf("the diagnostic must not name the resolved attribute %q, got: %s", field, joined)
		}
	}

	// A null configuration with unknown plan values is the server-derivation
	// path Create relies on: no diagnostic.
	nullConfig := consumerAuthorizationRuleResourceModel{
		EnvironmentId:    types.StringNull(),
		ParentResourceId: types.StringNull(),
		Resources:        types.SetNull(types.StringType),
		ExpireMode:       types.StringNull(),
	}
	if diags := consumerAuthorizationRuleConfiguredWriteUnknownDiags(nullConfig, unknownDerived); len(diags) != 0 {
		t.Fatalf("a null configuration with unknown plan values must not diagnose, got: %v", diags)
	}

	// A fully known plan passes untouched.
	if diags := consumerAuthorizationRuleConfiguredWriteUnknownDiags(configured, configured); len(diags) != 0 {
		t.Fatalf("a fully known plan must not diagnose, got: %v", diags)
	}
}

// ---- replacement reset of derived attributes (F-07, 270165149) ----

// TestUnitConsumerAuthorizationRuleResetDerivedForReplacement pins the
// replacement reset: when any RequiresReplace attribute changes — the
// identity triple, or environment_id, parent_resource_id or expire_mode, the
// attributes the schema marks ForceNew — the
// service-derived values the configuration leaves unset must go back to
// unknown so the create body omits them and the server derives them for the
// new rule; a configured value is never touched, and without a replacement
// the carried state stays. The environment_id case
// reproduces a replacement whose identity is unchanged:
// the old rule's parentResourceId, resources and expireMode
// must not ride along in the create body. expire_timestamp is no longer a
// trigger (F-01): the schema made it Computed-only and UseStateForUnknown, so
// no configuration change of it can exist. A resources-only change is an
// update, not a replacement, and an attribute whose plan went unknown
// because its state is null is not a change either. An attribute the
// configuration explicitly sets to an unknown value — the upstream
// alicloud_apig_route or alicloud_apig_consumer is itself replacing, so the
// referenced id is (known after apply) — does raise the replacement and
// resets the derived fields (271065976); an unknown plan with a null
// configuration does not.
func TestUnitConsumerAuthorizationRuleResetDerivedForReplacement(t *testing.T) {
	// The derived attributes the reset governs, mapped to a getter that
	// exposes the attr.Value interface for the assertions.
	derived := map[string]func(m consumerAuthorizationRuleResourceModel) attr.Value{
		"environment_id":     func(m consumerAuthorizationRuleResourceModel) attr.Value { return m.EnvironmentId },
		"parent_resource_id": func(m consumerAuthorizationRuleResourceModel) attr.Value { return m.ParentResourceId },
		"resources":          func(m consumerAuthorizationRuleResourceModel) attr.Value { return m.Resources },
		"expire_mode":        func(m consumerAuthorizationRuleResourceModel) attr.Value { return m.ExpireMode },
	}
	nullDerived := consumerAuthorizationRuleResourceModel{
		EnvironmentId:    types.StringNull(),
		ParentResourceId: types.StringNull(),
		Resources:        types.SetNull(types.StringType),
		ExpireMode:       types.StringNull(),
	}
	// baseState is the old rule: the identity the plan may change plus the
	// carried derived values.
	baseState := func(consumer, resourceType, resourceId string) consumerAuthorizationRuleResourceModel {
		state := consumerAuthorizationRuleResourceModel{
			ConsumerId:   types.StringValue(consumer),
			ResourceType: types.StringValue(resourceType),
			ResourceId:   types.StringValue(resourceId),
		}
		state.EnvironmentId = types.StringValue("env-old")
		state.ParentResourceId = types.StringValue("api-old")
		state.Resources = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("old_resource")})
		state.ExpireMode = types.StringValue("LongTerm")
		return state
	}
	// planFrom mirrors what the attribute plan modifiers produce: every
	// derived attribute the configuration leaves unset carries the state
	// value, and a configured attribute carries the configured value.
	planFrom := func(state consumerAuthorizationRuleResourceModel, config consumerAuthorizationRuleResourceModel) consumerAuthorizationRuleResourceModel {
		plan := state
		if !config.EnvironmentId.IsNull() {
			plan.EnvironmentId = config.EnvironmentId
		}
		if !config.ParentResourceId.IsNull() {
			plan.ParentResourceId = config.ParentResourceId
		}
		if !config.Resources.IsNull() {
			plan.Resources = config.Resources
		}
		if !config.ExpireMode.IsNull() {
			plan.ExpireMode = config.ExpireMode
		}
		return plan
	}

	testCases := []struct {
		name string
		// config defaults to nullDerived; the case overrides the attributes
		// it leaves configured. The plan is derived from the state and the
		// config the way the plan modifiers derive it, so only the identity
		// overrides below need spelling out.
		config consumerAuthorizationRuleResourceModel
		// identity overrides applied to the plan after planFrom: the new
		// consumer_id/resource_type/resource_id of a replacement.
		planIdentity func(plan *consumerAuthorizationRuleResourceModel)
		// unsetUnknown replaces every derived attribute the plan modifiers
		// left unknown — the shape a null state value produces (computed
		// nulls are marked unknown and UseStateForUnknown cannot copy null).
		unsetUnknown bool
		wantChanged  bool
		// wantUnknown lists the derived attributes expected unknown after
		// the reset; every derived attribute not listed must keep its
		// planned value.
		wantUnknown []string
	}{
		{
			name: "SwitchFromIndividualToNewGroupDoesNotCarryOldGrant",
			config: consumerAuthorizationRuleResourceModel{
				ConsumerGroupId: types.StringUnknown(),
				Resources:       types.SetNull(types.StringType),
			},
			planIdentity: func(plan *consumerAuthorizationRuleResourceModel) {
				plan.ConsumerId = types.StringNull()
				plan.ConsumerGroupId = types.StringUnknown()
			},
			wantChanged: true,
			wantUnknown: []string{"environment_id", "parent_resource_id", "resources", "expire_mode"},
		},
		{
			name:   "IdentityChangeWithNullConfigResetsEveryDerivedAttribute",
			config: nullDerived,
			planIdentity: func(plan *consumerAuthorizationRuleResourceModel) {
				plan.ConsumerId = types.StringValue("c-new")
				plan.ResourceId = types.StringValue("hr-new")
			},
			wantChanged: true,
			wantUnknown: []string{"environment_id", "parent_resource_id", "resources", "expire_mode"},
		},
		{
			name: "IdentityChangeWithPartiallyConfiguredDerivedResetsOnlyUnset",
			config: consumerAuthorizationRuleResourceModel{
				EnvironmentId:    types.StringValue("env-new"),
				ParentResourceId: types.StringNull(),
				Resources:        types.SetValueMust(types.StringType, []attr.Value{types.StringValue("new_resource")}),
				ExpireMode:       types.StringNull(),
			},
			planIdentity: func(plan *consumerAuthorizationRuleResourceModel) {
				plan.ConsumerId = types.StringValue("c-new")
				plan.ResourceId = types.StringValue("hr-new")
			},
			wantChanged: true,
			wantUnknown: []string{"parent_resource_id", "expire_mode"},
		},
		{
			name: "IdentityChangeWithEveryDerivedConfiguredKeepsConfigured",
			config: consumerAuthorizationRuleResourceModel{
				EnvironmentId:    types.StringValue("env-new"),
				ParentResourceId: types.StringValue("api-new"),
				Resources:        types.SetValueMust(types.StringType, []attr.Value{types.StringValue("new_resource")}),
				ExpireMode:       types.StringValue("LongTerm"),
			},
			planIdentity: func(plan *consumerAuthorizationRuleResourceModel) {
				plan.ConsumerId = types.StringValue("c-new")
				plan.ResourceId = types.StringValue("hr-new")
			},
			wantChanged: false,
		},
		{
			name:        "IdentityUnchangedKeepsCarriedState",
			config:      nullDerived,
			wantChanged: false,
		},
		// The upstream resource (alicloud_apig_route or
		// alicloud_apig_consumer) is itself replacing, so the ids the
		// configuration references are unknown in the plan. The
		// RequiresReplace modifier still marks the replacement, so the
		// derived fields must go back to unknown — (known after apply) —
		// instead of riding along with the old rule's values (271065976).
		{
			name: "UpstreamReplacementMakesConfiguredIdentityUnknownResetsDerived",
			config: consumerAuthorizationRuleResourceModel{
				ConsumerId: types.StringUnknown(),
				ResourceId: types.StringUnknown(),
			},
			planIdentity: func(plan *consumerAuthorizationRuleResourceModel) {
				plan.ConsumerId = types.StringUnknown()
				plan.ResourceId = types.StringUnknown()
			},
			wantChanged: true,
			wantUnknown: []string{"environment_id", "parent_resource_id", "resources", "expire_mode"},
		},
		{
			name: "UpstreamReplacementMakesConfiguredEnvironmentIdUnknownResetsDerived",
			config: consumerAuthorizationRuleResourceModel{
				EnvironmentId: types.StringUnknown(),
			},
			wantChanged: true,
			wantUnknown: []string{"parent_resource_id", "resources", "expire_mode"},
		},
		// An unknown plan value whose configuration is null states nothing:
		// it is not a configured reference, so no reset fires.
		{
			name:   "IdentityUnknownWithNullConfigIsNotAReplacement",
			config: nullDerived,
			planIdentity: func(plan *consumerAuthorizationRuleResourceModel) {
				plan.ConsumerId = types.StringUnknown()
				plan.ResourceId = types.StringUnknown()
			},
			wantChanged: false,
		},
		// Replacement with an unchanged identity:
		// a configured environment_id change alone raises
		// the replacement, so the derived attributes the configuration leaves
		// unset must go back to unknown exactly as they do for an identity
		// change.
		{
			name: "EnvironmentIdChangeResetsUnsetDerived",
			config: consumerAuthorizationRuleResourceModel{
				EnvironmentId: types.StringValue("env-new"),
			},
			wantChanged: true,
			wantUnknown: []string{"parent_resource_id", "resources", "expire_mode"},
		},
		{
			name: "ParentResourceIdChangeResetsUnsetDerived",
			config: consumerAuthorizationRuleResourceModel{
				ParentResourceId: types.StringValue("api-new"),
			},
			wantChanged: true,
			wantUnknown: []string{"environment_id", "resources", "expire_mode"},
		},
		{
			name: "ExpireModeChangeResetsUnsetDerived",
			config: consumerAuthorizationRuleResourceModel{
				ExpireMode: types.StringValue("ShortTerm"),
			},
			wantChanged: true,
			wantUnknown: []string{"environment_id", "parent_resource_id", "resources"},
		},
		// resources carries no RequiresReplace: changing it is an update in
		// place, and the carried derived values stay.
		{
			name: "ResourcesOnlyChangeIsAnUpdateNotAReplacement",
			config: consumerAuthorizationRuleResourceModel{
				Resources: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("new_resource")}),
			},
			wantChanged: false,
		},
		// A null state value whose plan went unknown is not a change: the
		// configuration states nothing new, so no reset fires.
		{
			name:         "UnknownPlanFromNullStateIsNotAReplacement",
			config:       nullDerived,
			unsetUnknown: true,
			wantChanged:  false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			state := baseState("c-old", "HttpApiRoute", "hr-old")
			if tc.unsetUnknown {
				state.EnvironmentId = types.StringNull()
				state.ParentResourceId = types.StringNull()
				state.Resources = types.SetNull(types.StringType)
				state.ExpireMode = types.StringNull()
			}
			plan := planFrom(state, tc.config)
			if tc.unsetUnknown {
				// Computed nulls the configuration leaves unset are marked
				// unknown in the plan, and UseStateForUnknown cannot copy a
				// null state value over them.
				plan.EnvironmentId = types.StringUnknown()
				plan.ParentResourceId = types.StringUnknown()
				plan.Resources = types.SetUnknown(types.StringType)
				plan.ExpireMode = types.StringUnknown()
			}
			if tc.planIdentity != nil {
				tc.planIdentity(&plan)
			}
			wantKept := map[string]attr.Value{}
			for name, get := range derived {
				wantKept[name] = get(plan)
			}

			got, changed := consumerAuthorizationRuleResetDerivedForReplacement(tc.config, plan, state)
			if changed != tc.wantChanged {
				t.Fatalf("changed = %v, want %v", changed, tc.wantChanged)
			}
			wantUnknown := map[string]bool{}
			for _, name := range tc.wantUnknown {
				wantUnknown[name] = true
			}
			for name, get := range derived {
				if wantUnknown[name] {
					if !get(got).IsUnknown() {
						t.Errorf("%s must be reset to unknown, got %v", name, get(got))
					}
					continue
				}
				if !get(got).IsUnknown() && !get(got).Equal(wantKept[name]) {
					t.Errorf("%s must keep its planned value, got %v, want %v", name, get(got), wantKept[name])
				}
			}
		})
	}
}

// ---- conflict takeover on create (F-08, 270165157) ----

// TestUnitConsumerAuthorizationRuleIsConflict pins the conflict classifier:
// the typed 409 the deployed service answers a duplicate create with —
// matched by the SDK error's HTTP status or a literal "409" business code,
// wrapped or not — is a conflict; a 409 that only appears inside a message,
// a not-found, a 5xx and a plain error are not.
func TestUnitConsumerAuthorizationRuleIsConflict(t *testing.T) {
	wrap := func(err error) error {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "c-consumer", "/v1/authorization-rules", errs.AlibabaCloudSdkGoERROR)
	}
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "Nil", err: nil, want: false},
		{name: "Typed409", err: &tea.SDKError{Code: tea.String("Conflict"), Message: tea.String("消费方已授权该资源"), StatusCode: tea.Int(409)}, want: true},
		{name: "Typed409Wrapped", err: wrap(&tea.SDKError{Code: tea.String("Conflict"), Message: tea.String("消费方已授权该资源"), StatusCode: tea.Int(409)}), want: true},
		{name: "LiteralCode409", err: &tea.SDKError{Code: tea.String("409"), Message: tea.String("conflict")}, want: true},
		{name: "LiteralCode409Wrapped", err: wrap(&tea.SDKError{Code: tea.String("409"), Message: tea.String("conflict")}), want: true},
		{name: "StatusOnly409", err: &tea.SDKError{StatusCode: tea.Int(409)}, want: true},
		{name: "Message409IsNotConflict", err: &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 409, something failed")}, want: false},
		{name: "NotFound404", err: &tea.SDKError{Code: tea.String("NotFound"), StatusCode: tea.Int(404)}, want: false},
		{name: "Internal500", err: &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}, want: false},
		{name: "PlainError", err: fmt.Errorf("something failed"), want: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := consumerAuthorizationRuleIsConflict(tc.err); got != tc.want {
				t.Fatalf("consumerAuthorizationRuleIsConflict(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// newConsumerAuthorizationRuleUnitCreateConflictClient builds the
// first-attempt conflict flavor of the create mock server: the
// CreateConsumerAuthorizationRules POST answers the typed 409 the deployed
// service returns when the consumer is already authorized for the resource
// — on the very first attempt, meaning the rule existed before this apply —
// while the listing is served through the pages function exactly like
// newConsumerAuthorizationRuleUnitClient.
func newConsumerAuthorizationRuleUnitCreateConflictClient(t *testing.T, pages func(pageNumber int) []interface{}) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost && r.URL.Path == "/v1/authorization-rules" {
				requests.recordPost()
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"code":"Conflict","message":"消费方已授权该资源"}`))
				return
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// newConsumerAuthorizationRuleUnitCreateRetriedConflictClient builds the
// retried-conflict flavor of the create mock server: the first
// CreateConsumerAuthorizationRules POST answers a generic 500 — the write
// policy replays it once with its initial backoff — and every subsequent
// POST answers the typed 409. This is the shape the conflict takeover is
// for: the first attempt failed with an unknown outcome and may have
// committed the rule, so the 409 that follows most likely names the very
// rule this create wrote. The listing is served through the pages function
// exactly like newConsumerAuthorizationRuleUnitClient.
func newConsumerAuthorizationRuleUnitCreateRetriedConflictClient(t *testing.T, pages func(pageNumber int) []interface{}) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost && r.URL.Path == "/v1/authorization-rules" {
				if requests.postCount() == 0 {
					requests.recordPost()
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"code":"InternalError","message":"request timeout"}`))
					return
				}
				requests.recordPost()
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"code":"Conflict","message":"消费方已授权该资源"}`))
				return
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// TestUnitConsumerAuthorizationRuleCreateTakesOverConflict pins the
// conflict takeover: a create whose first POST failed with an unknown
// outcome and whose replay is answered with the 409 the service returns
// when the consumer is already authorized must not end the apply with no
// state forever — the conflicting rule is usually the committed write of
// the failed attempt of this very resource. The listing already holds the
// rule — it matches the create body's resourceType and identifier — and its
// createTimestamp carries the commit evidence the 271383492 gate demands,
// falling inside this apply's dispatch window, so the takeover recovers
// the id, the create succeeds, a warning documents that the existing rule
// was taken over, and the state tracks the composite id.
func TestUnitConsumerAuthorizationRuleCreateTakesOverConflict(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-conflict", "hr-unit-route", "deployed-conflict")
	// The takeover gate (271383492) only takes over a conflicting rule whose
	// createTimestamp falls inside this apply's dispatch window, so the
	// committed write the 409 names is stamped as fresh.
	target["createTimestamp"] = float64(time.Now().UnixMilli())
	client, requests := newConsumerAuthorizationRuleUnitCreateRetriedConflictClient(t,
		consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a conflicting rule that can be taken over must not fail: %v", resp.Diagnostics)
	}
	// The takeover must be visible: a warning explains that the existing
	// rule was adopted, so the operator can diagnose the lost write.
	warned := false
	for _, diagnostic := range resp.Diagnostics {
		if diagnostic.Severity() == diag.SeverityWarning && strings.Contains(diagnostic.Summary(), "taking over") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("expected a warning documenting the takeover, got: %v", resp.Diagnostics)
	}
	// The rule is tracked with the composite id built from the recovered
	// rule id, and the read-back refreshed the computed attributes.
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-unit-consumer:acr-conflict" {
		t.Fatalf("id = %q (null=%v), want c-unit-consumer:acr-conflict", id, isNull)
	}
	if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-conflict" {
		t.Fatalf("deploy_status = %q (null=%v), want deployed-conflict", status, isNull)
	}
	// The 500 is replayed once by the write policy and the replay's 409 is
	// not retried, so the create dispatches two POSTs.
	if got := requests.postCount(); got != 2 {
		t.Fatalf("POST requests = %d, want 2 (the unknown-outcome 500 and the replayed 409)", got)
	}
	if got := requests.count(); got != 2 {
		t.Fatalf("listing requests = %d, want 2 (the takeover walk and the read-back walk)", got)
	}
}

// TestUnitConsumerAuthorizationRuleCreateConflictWithoutMatchFails pins the
// first-attempt conflict contract (271065876): a 409 that answers the very
// first POST names a rule that existed before this apply, so adopting it
// would silently take over a rule this configuration never wrote and put a
// destroy in charge of removing someone else's authorization. The create
// fails directly with the conflict — pointing operators who really do want
// to adopt the rule at the terraform import escape hatch — without
// dispatching any listing walk, and no id lands in the state.
func TestUnitConsumerAuthorizationRuleCreateConflictWithoutMatchFails(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitCreateConflictClient(t,
		consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a first-attempt conflict must fail instead of adopting a rule that existed before this apply")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "conflicting consumer authorization rule") {
		t.Fatalf("the failure must name the conflicting rule and the import escape hatch, got: %v", resp.Diagnostics)
	}
	if !strings.Contains(joined, "Conflict") {
		t.Fatalf("the failure must carry the original conflict error, got: %v", resp.Diagnostics)
	}
	// No id may land in the state: the rule was never this configuration's,
	// and an invented id would silently claim someone else's rule.
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %s, want no id in state", resp.State.Raw)
	}
	// The conflict answers the first POST and is not retried, and the
	// direct failure must not scan the listing at all.
	if got := requests.postCount(); got != 1 {
		t.Fatalf("POST requests = %d, want 1", got)
	}
	if got := requests.count(); got != 0 {
		t.Fatalf("listing requests = %d, want 0 (a first-attempt conflict must not scan)", got)
	}
}

// TestUnitConsumerAuthorizationRuleCreateConflictWithoutEvidenceRefuses pins
// the 271383492 fix: the retried-conflict takeover used to adopt any
// matching rule a 409 pointed at, without the commit-evidence gate the
// unknown-outcome branch already applied — so a create whose first attempt
// never reached the server could replay into a 409 against a rule that
// existed all along, and the apply would silently take over someone else's
// authorization and put a later destroy in charge of removing it. The
// fixed conflict branch demands the same evidence: the found rule's
// createTimestamp must fall inside this apply's dispatch window. A
// pre-existing rule's timestamp predates the window, so the create refuses
// — pointing at the import escape hatch — and nothing is tracked.
func TestUnitConsumerAuthorizationRuleCreateConflictWithoutEvidenceRefuses(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-preexisting-conflict", "hr-unit-route", "deployed-preexisting")
	// The createTimestamp predates the apply: the conflict takeover gate
	// must refuse instead of adopting the rule the 409 names.
	target["createTimestamp"] = float64(time.Now().Add(-time.Hour).UnixMilli())
	client, requests := newConsumerAuthorizationRuleUnitCreateRetriedConflictClient(t,
		consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a conflicting rule without commit evidence must be refused, not taken over")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "refusing to take over a pre-existing consumer authorization rule") {
		t.Fatalf("the failure must name the refusal, got: %v", resp.Diagnostics)
	}
	if !strings.Contains(joined, "Conflict") {
		t.Fatalf("the failure must carry the original conflict error, got: %v", resp.Diagnostics)
	}
	// Nothing is tracked: a refused rule must not land in the state.
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %s, want nothing tracked for a refused rule", resp.State.Raw)
	}
	// The write policy replays the generic 500 once and the replay answers
	// the 409; the takeover walk finds the pre-existing rule on its first
	// page and the refusal ends the apply before any read-back.
	if got := requests.postCount(); got != 2 {
		t.Fatalf("POST requests = %d, want 2 (the unknown-outcome 500 and the replayed 409)", got)
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1 (the takeover walk finds the rule on the first page)", got)
	}
}

// TestUnitConsumerAuthorizationRuleReadBrokenEntryKeepsState pins the
// 270211503 fix: a listing entry the scan cannot identify — not an object, or
// carrying no usable consumerAuthorizationRuleId — is not evidence the target
// rule is absent, because the unidentifiable entry may be the target itself.
// The legacy walk skipped such entries silently, so a completed listing stood
// as a deletion proof and the refresh removed the state of a rule that still
// existed. The fixed walk fails the lookup instead: the read reports the
// broken entry and keeps the state, mirroring the data source's per-entry
// contract validation.
func TestUnitConsumerAuthorizationRuleReadBrokenEntryKeepsState(t *testing.T) {
	// The three entry shapes the finding reproduced: an entry that is not an
	// object at all, an entry whose id is JSON null, and an entry that omits
	// the id key.
	brokenNonObject := "not-an-object"
	brokenNullId := map[string]interface{}{
		"consumerAuthorizationRuleId": nil,
		"resourceType":                "HttpApiRoute",
		"resourceId":                  "hr-target",
		"deployStatus":                "deployed-target",
	}
	brokenMissingId := map[string]interface{}{
		"resourceType": "HttpApiRoute",
		"resourceId":   "hr-target",
		"deployStatus": "deployed-target",
	}
	testCases := []struct {
		name   string
		broken interface{}
	}{
		{name: "EntryNotAnObject", broken: brokenNonObject},
		{name: "EntryNullId", broken: brokenNullId},
		{name: "EntryMissingId", broken: brokenMissingId},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// The listing holds honest fillers plus the broken entry: the walk
			// meets the broken entry on the first page and must fail there.
			items := append(consumerAuthorizationRuleUnitFiller(10), tc.broken)
			client, requests := newConsumerAuthorizationRuleUnitClient(t, consumerAuthorizationRuleUnitPages(items))
			r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
			stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "", "")

			resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

			if !resp.Diagnostics.HasError() {
				t.Fatal("a listing entry that cannot be identified must fail the read instead of completing the walk")
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("a broken listing entry must keep the state — the rule's existence is unproven, not disproven")
			}
			joined := ""
			for _, diagnostic := range resp.Diagnostics {
				joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
			}
			if !strings.Contains(joined, "refuses to treat") {
				t.Fatalf("the failure must explain that the scan refuses to treat the rule as deleted, got: %v", resp.Diagnostics)
			}
			// The walk fails on the first page that holds the broken entry —
			// no re-check loop, because a broken entry is not a not-found.
			if got := requests.count(); got != 1 {
				t.Fatalf("listing requests = %d, want 1 (the walk fails on the broken entry)", got)
			}
		})
	}
}

// TestUnitConsumerAuthorizationRuleCreateRecoveryBrokenEntryFails pins the
// create-id recovery side of the 270211503 fix: when the Create response
// carries no usable id and the listing's entry for the created rule is itself
// broken — no usable consumerAuthorizationRuleId — the recovery must fail with
// a diagnostic naming the broken entry instead of walking to completion and
// reporting the rule as not found, which would end the create with an error
// that hides the real cause. The F-10 fix (270211498) applies on top: the
// committed-but-unidentifiable rule must not vanish from the state either, so
// the failure carries the unresolved sentinel identity for the next apply.
func TestUnitConsumerAuthorizationRuleCreateRecoveryBrokenEntryFails(t *testing.T) {
	// The listing holds fillers plus the created rule's entry without an id:
	// the entry matches the create identifier, so the old walk skipped it and
	// the sentinel turned the takeover into a plain miss.
	target := map[string]interface{}{
		"resourceType": "HttpApiRoute",
		"resourceId":   "hr-unit-route",
		"deployStatus": "deployed-recovery",
	}
	client, requests := newConsumerAuthorizationRuleUnitCreateClientWithoutId(t,
		consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)
	planValues["timeouts"] = consumerAuthorizationRuleUnitTimeoutsValue(objType, "create", "1s")

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a recovery that meets a broken listing entry must fail instead of reporting the rule as not found")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "refuses to treat") {
		t.Fatalf("the failure must name the broken entry the scan refused to drop, got: %v", resp.Diagnostics)
	}
	// The committed rule still lands the F-10 sentinel identity: the broken
	// entry keeps the recovery from resolving the real id, so the state must
	// carry the unresolved composite id and the business key alongside it.
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-unit-consumer:unresolved" {
		t.Fatalf("id = %q (null=%v), want the unresolved sentinel composite id c-unit-consumer:unresolved", id, isNull)
	}
	if resourceId, isNull := consumerAuthorizationRuleStateString(t, resp.State, "resource_id"); isNull || resourceId != "hr-unit-route" {
		t.Fatalf("resource_id = %q (null=%v), want the business key's resource id", resourceId, isNull)
	}
	if resourceType, isNull := consumerAuthorizationRuleStateString(t, resp.State, "resource_type"); isNull || resourceType != "HttpApiRoute" {
		t.Fatalf("resource_type = %q (null=%v), want the business key's resource type", resourceType, isNull)
	}
	// One create POST, and the recovery walk fails on the first page that
	// holds the broken entry — a broken entry is not retryable as a miss.
	if got := requests.postCount(); got != 1 {
		t.Fatalf("POST requests = %d, want 1", got)
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1 (the walk fails on the broken entry)", got)
	}
}

// ---- create write-outcome recovery (F-10, 270211498) ----

// newConsumerAuthorizationRuleUnitCreateInternalErrorClient builds the
// unknown-outcome flavor of the create mock server: the
// CreateConsumerAuthorizationRules POST answers a generic 500 InternalError —
// the write policy replays it once and then gives up — while the listing is
// served through the pages function exactly like
// newConsumerAuthorizationRuleUnitClient. Whether the failed write committed
// is decided entirely by what the pages function returns.
func newConsumerAuthorizationRuleUnitCreateInternalErrorClient(t *testing.T, pages func(pageNumber int) []interface{}) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost && r.URL.Path == "/v1/authorization-rules" {
				requests.recordPost()
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"InternalError","message":"request timeout"}`))
				return
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// TestUnitConsumerAuthorizationRuleIsWriteOutcomeUnknown pins the outcome
// classifier: a 4xx the server answered with proves the write was rejected —
// nothing was committed, so no recovery scan is warranted — while a 5xx, a
// transport failure or a plain error leaves the outcome unknown, and a 409 is
// a conflict handled by its own takeover. A 2xx business error is a definite
// answer too: client.go's formatError synthesizes the SDKError for an HTTP
// 200 envelope error at the default status 200, so classifying "not 4xx" as
// unknown would misread a business rejection as a lost write and drive the
// recovery scan (271065876).
//
// The requestAttempted flag (R-ERR-02/F-06) separates the two faces of a
// context error: a cancellation or deadline observed while a request was in
// flight may have committed the write, so the outcome is unknown; the same
// error observed at the retry loop top — before any dispatch — is a definite
// failure. Pre-send markers of the ROA client and connection setup failures
// prove the server was never reached regardless of the flag, so the write
// definitely did not commit; a response that arrived but could not be decoded
// is classified by its status alone.
func TestUnitConsumerAuthorizationRuleIsWriteOutcomeUnknown(t *testing.T) {
	wrap := func(err error) error {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "c-unit-consumer", "/v1/authorization-rules", errs.AlibabaCloudSdkGoERROR)
	}
	testCases := []struct {
		name             string
		err              error
		requestAttempted bool
		want             bool
	}{
		{name: "Nil", err: nil, requestAttempted: true, want: false},
		// A context error with a request in flight may have committed the
		// write; at the loop top, with no dispatch yet, it is definite.
		{name: "CanceledInFlight", err: context.Canceled, requestAttempted: true, want: true},
		{name: "CanceledBeforeDispatch", err: context.Canceled, requestAttempted: false, want: false},
		{name: "DeadlineExceededInFlight", err: context.DeadlineExceeded, requestAttempted: true, want: true},
		{name: "DeadlineExceededBeforeDispatch", err: context.DeadlineExceeded, requestAttempted: false, want: false},
		{name: "CanceledInFlightWrapped", err: wrap(context.Canceled), requestAttempted: true, want: true},
		// Pre-send markers of the ROA client prove the request never left,
		// even with the attempt flag set.
		{name: "RoaPreflightError", err: &tfclient.RoaPreflightError{Err: fmt.Errorf("endpoint resolution failed")}, requestAttempted: true, want: false},
		{name: "RoaPreflightErrorWrapped", err: wrap(&tfclient.RoaPreflightError{Err: fmt.Errorf("endpoint resolution failed")}), requestAttempted: true, want: false},
		{name: "RoaRequestConfigError", err: &tfclient.RoaRequestConfigError{Err: fmt.Errorf("request setup failed")}, requestAttempted: true, want: false},
		// Connection setup failures: the server was never reached.
		{name: "DNSError", err: &net.DNSError{Err: "no such host", Name: "apig.example.com"}, requestAttempted: true, want: false},
		{name: "DialRefused", err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}, requestAttempted: true, want: false},
		{name: "ProxyConnectRefused", err: &net.OpError{Op: "proxyconnect", Net: "tcp", Err: syscall.ECONNREFUSED}, requestAttempted: true, want: false},
		{name: "ECONNREFUSED", err: syscall.ECONNREFUSED, requestAttempted: true, want: false},
		{name: "TLSRecordHeaderError", err: tls.RecordHeaderError{Msg: "first record does not look like a TLS handshake"}, requestAttempted: true, want: false},
		{name: "CertificateVerificationError", err: &tls.CertificateVerificationError{Err: fmt.Errorf("x509: certificate signed by unknown authority")}, requestAttempted: true, want: false},
		// x509.UnknownAuthorityError keeps its hint fields unexported, so the
		// zero value is the only constructible form; the type match alone
		// classifies it as a connection setup failure.
		{name: "UnknownAuthorityError", err: x509.UnknownAuthorityError{}, requestAttempted: true, want: false},
		{name: "HostnameError", err: x509.HostnameError{Host: "apig.example.com"}, requestAttempted: true, want: false},
		{name: "CertificateInvalidError", err: x509.CertificateInvalidError{Reason: x509.Expired, Detail: "certificate is expired"}, requestAttempted: true, want: false},
		// The TLS handshake can fail as a plain error with no typed cause
		// (F-03, 271378026): the marker text proves the request never left,
		// so the outcome is definite no matter which error shape carries it
		// — bare or wrapped, including a net.OpError that is not a dial.
		{name: "TLSHandshakeTimeout", err: fmt.Errorf("net/http: TLS handshake timeout"), requestAttempted: true, want: false},
		{name: "TLSHandshakeTimeoutWrapped", err: wrap(fmt.Errorf("net/http: TLS handshake timeout")), requestAttempted: true, want: false},
		{name: "LowercaseHandshakeTimeout", err: fmt.Errorf("tls: handshake timeout"), requestAttempted: true, want: false},
		{name: "HTTPResponseToHTTPSClient", err: fmt.Errorf(`Get "https://apig.example.com": server gave HTTP response to HTTPS client`), requestAttempted: true, want: false},
		{name: "FirstRecordNotTLS", err: fmt.Errorf("tls: first record does not look like a TLS handshake"), requestAttempted: true, want: false},
		{name: "RemoteHandshakeFailure", err: fmt.Errorf("remote error: tls: handshake failure"), requestAttempted: true, want: false},
		{name: "HandshakeTimeoutInReadOpError", err: &net.OpError{Op: "read", Net: "tcp", Err: fmt.Errorf("net/http: TLS handshake timeout")}, requestAttempted: true, want: false},
		{name: "HandshakeTimeoutInSDKError", err: &tea.SDKError{Message: tea.String("net/http: TLS handshake timeout"), StatusCode: tea.Int(500)}, requestAttempted: true, want: false},
		// A response that arrived but could not be decoded is classified by
		// its status: an undecodable 4xx is still an explicit rejection; 429
		// throttling, a 5xx and an unknown status stay unknown.
		{name: "DecodeError400", err: &tfclient.RoaResponseDecodeError{StatusCode: 400, Err: fmt.Errorf("invalid character 'x'")}, requestAttempted: true, want: false},
		{name: "DecodeError429", err: &tfclient.RoaResponseDecodeError{StatusCode: 429, Err: fmt.Errorf("invalid character 'x'")}, requestAttempted: true, want: true},
		{name: "DecodeError500", err: &tfclient.RoaResponseDecodeError{StatusCode: 500, Err: fmt.Errorf("invalid character 'x'")}, requestAttempted: true, want: true},
		{name: "DecodeErrorNoStatus", err: &tfclient.RoaResponseDecodeError{Err: fmt.Errorf("invalid character 'x'")}, requestAttempted: true, want: true},
		// A transport failure happens after the request was sent: unknown.
		{name: "RoaTransportError", err: &tfclient.RoaTransportError{Err: fmt.Errorf("connection reset by peer")}, requestAttempted: true, want: true},
		{name: "RoaTransportErrorWrapped", err: wrap(&tfclient.RoaTransportError{Err: fmt.Errorf("connection reset by peer")}), requestAttempted: true, want: true},
		{name: "Internal500", err: &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("request timeout"), StatusCode: tea.Int(500)}, requestAttempted: true, want: true},
		{name: "Internal500Wrapped", err: wrap(&tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}), requestAttempted: true, want: true},
		{name: "BadGateway502", err: &tea.SDKError{Code: tea.String("BadGateway"), StatusCode: tea.Int(502)}, requestAttempted: true, want: true},
		{name: "StatusOnly500", err: &tea.SDKError{StatusCode: tea.Int(500)}, requestAttempted: true, want: true},
		{name: "NoStatusOnlyCode", err: &tea.SDKError{Code: tea.String("InternalError")}, requestAttempted: true, want: true},
		// An envelope business error on HTTP 200 is delivered with
		// StatusCode 200: the server answered, so the outcome is known.
		{name: "BusinessErrorOn2xx", err: &tea.SDKError{Code: tea.String("SomeBusinessError"), Message: tea.String("the request was rejected"), StatusCode: tea.Int(200)}, requestAttempted: true, want: false},
		{name: "BusinessErrorOn2xxWrapped", err: wrap(&tea.SDKError{Code: tea.String("SomeBusinessError"), Message: tea.String("the request was rejected"), StatusCode: tea.Int(200)}), requestAttempted: true, want: false},
		{name: "BusinessErrorOn201", err: &tea.SDKError{Code: tea.String("SomeBusinessError"), Message: tea.String("the request was rejected"), StatusCode: tea.Int(201)}, requestAttempted: true, want: false},
		{name: "BadRequest400", err: &tea.SDKError{Code: tea.String("InvalidParameter"), StatusCode: tea.Int(400)}, requestAttempted: true, want: false},
		{name: "Unauthorized401", err: &tea.SDKError{Code: tea.String("Unauthorized"), StatusCode: tea.Int(401)}, requestAttempted: true, want: false},
		{name: "Forbidden403", err: &tea.SDKError{Code: tea.String("Forbidden"), StatusCode: tea.Int(403)}, requestAttempted: true, want: false},
		{name: "NotFound404", err: &tea.SDKError{Code: tea.String("NotFound"), StatusCode: tea.Int(404)}, requestAttempted: true, want: false},
		// A 409 is a definite server answer, so the classifier reads it as a
		// known rejection; Create handles the conflict takeover before this
		// predicate is ever consulted.
		{name: "Conflict409", err: &tea.SDKError{Code: tea.String("Conflict"), StatusCode: tea.Int(409)}, requestAttempted: true, want: false},
		{name: "TransportError", err: fmt.Errorf("connection reset by peer"), requestAttempted: true, want: true},
		{name: "TransportErrorWrapped", err: wrap(fmt.Errorf("connection reset by peer")), requestAttempted: true, want: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := consumerAuthorizationRuleIsWriteOutcomeUnknown(tc.err, tc.requestAttempted); got != tc.want {
				t.Fatalf("consumerAuthorizationRuleIsWriteOutcomeUnknown(%v, %v) = %v, want %v", tc.err, tc.requestAttempted, got, tc.want)
			}
		})
	}
}

// TestUnitConsumerAuthorizationRuleCreateUnknownOutcomeTakesOverCommittedRule
// pins the 270211498 fix: a create that fails with a terminal error whose
// write outcome is unknown — the write budget exhausted the generic 500 — may
// have committed the rule on the server while the response was lost. The
// legacy create failed immediately without any recovery, leaving the
// committed rule untracked. The fixed create walks the listing recovery by
// the create identifier first: the committed rule is found and — carrying a
// fresh createTimestamp inside this apply's dispatch window, the commit
// evidence the F-07 gate requires — taken over with a warning and tracked
// with the composite id.
func TestUnitConsumerAuthorizationRuleCreateUnknownOutcomeTakesOverCommittedRule(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-unknown", "hr-unit-route", "deployed-unknown")
	// The takeover gate (R-ERR-03/F-07) only takes over a rule whose
	// createTimestamp falls inside this apply's dispatch window, so the
	// committed rule must be stamped fresh.
	target["createTimestamp"] = time.Now().UnixMilli()
	client, requests := newConsumerAuthorizationRuleUnitCreateInternalErrorClient(t,
		consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a failed write whose committed rule can be recovered must not fail: %v", resp.Diagnostics)
	}
	// The takeover must be visible: a warning documents that the failed write
	// had committed, so the operator can diagnose the lost response.
	warned := false
	for _, diagnostic := range resp.Diagnostics {
		if diagnostic.Severity() == diag.SeverityWarning && strings.Contains(diagnostic.Summary(), "committed by the failed write") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("expected a warning documenting the takeover of the committed rule, got: %v", resp.Diagnostics)
	}
	// The committed rule is tracked with the composite id built from the
	// recovered rule id, and the read-back refreshed the computed attributes.
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-unit-consumer:acr-unknown" {
		t.Fatalf("id = %q (null=%v), want c-unit-consumer:acr-unknown", id, isNull)
	}
	if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-unknown" {
		t.Fatalf("deploy_status = %q (null=%v), want deployed-unknown", status, isNull)
	}
	// The write policy replays a generic 500 exactly once — two POSTs — and
	// the recovery walk plus the read-back walk account for two listing
	// requests.
	if got := requests.postCount(); got != 2 {
		t.Fatalf("POST requests = %d, want 2 (the write policy retries a generic 500 once)", got)
	}
	if got := requests.count(); got != 2 {
		t.Fatalf("listing requests = %d, want 2 (the recovery walk and the read-back walk)", got)
	}
}

// TestUnitConsumerAuthorizationRuleCreateUnknownOutcomeWithoutMatchFails pins
// the honest failure side of the 270211498 fix: when the failed write left no
// rule behind — the listing holds only fillers — the recovery cannot restore
// an id, so the create fails with the original write error and the guidance
// that a committed rule would answer the next apply with the 409 takeover. No
// id may land in the state. The create budget is pinned to ten seconds —
// safely above the write policy's jittered three second first backoff — so
// the single 500 replay always completes and the retry loop returns the
// original InternalError instead of the deadline: a one second pin raced that
// backoff, and when the jitter lost the race the deadline both replaced the
// 500 in the diagnostic and expired the operation context before the recovery
// could issue a single listing request, flaking roughly two runs out of three.
// The recovery's own bounds — at most one completed-miss re-ask — end the
// walk well inside the budget, so the longer pin does not slow the test down.
func TestUnitConsumerAuthorizationRuleCreateUnknownOutcomeWithoutMatchFails(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitCreateInternalErrorClient(t,
		consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)
	planValues["timeouts"] = consumerAuthorizationRuleUnitTimeoutsValue(objType, "create", "10s")

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a failed write whose rule cannot be recovered must fail instead of reporting success")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "confirming the consumer authorization rule") {
		t.Fatalf("the failure must name the unconfirmed write outcome, got: %v", resp.Diagnostics)
	}
	if !strings.Contains(joined, "InternalError") {
		t.Fatalf("the failure must carry the original write error, got: %v", resp.Diagnostics)
	}
	// No id may land in the state: the recovery could not establish the
	// rule's identity.
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %s, want no id in state", resp.State.Raw)
	}
	// The ten second budget always covers the write policy's jittered first
	// backoff, so the 500 replay deterministically completes and the loop
	// returns the original 500 the diagnostics assertions above pin: two
	// POSTs, exactly like the takeover twin that pins no budget.
	if got := requests.postCount(); got != 2 {
		t.Fatalf("POST requests = %d, want 2 (the write policy retries a generic 500 once)", got)
	}
	if got := requests.count(); got < 1 {
		t.Fatalf("listing requests = %d, want at least 1 (the recovery walk)", got)
	}
}

// TestUnitConsumerAuthorizationRuleCreateRejected4xxFailsFast pins the
// boundary of the 270211498 fix: a 4xx the server answered with — the typed
// 400 the deployed service returns for a rejected body — proves the write was
// rejected and nothing was committed, so the create fails immediately without
// spending its budget on a recovery scan, even when the listing already holds
// a rule matching the create identifier.
func TestUnitConsumerAuthorizationRuleCreateRejected4xxFailsFast(t *testing.T) {
	// The listing holds a rule matching the create identifier: a recovery
	// scan would take it over, so the no-scan assertion is meaningful.
	target := consumerAuthorizationRuleUnitItem("acr-present", "hr-unit-route", "deployed-present")
	client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost && r.URL.Path == "/v1/authorization-rules" {
				requests.recordPost()
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"code":"InvalidParameter.WithValue","message":"the expireMode is invalid"}`))
				return
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)), w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a rejected create must fail")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "InvalidParameter") {
		t.Fatalf("the failure must carry the original rejection, got: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %s, want no id in state", resp.State.Raw)
	}
	// One create — a 4xx is not replayed — and no listing request at all:
	// the rejection is definite, so no recovery scan runs.
	if got := requests.postCount(); got != 1 {
		t.Fatalf("POST requests = %d, want 1", got)
	}
	if got := requests.count(); got != 0 {
		t.Fatalf("listing requests = %d, want 0 (a definite rejection warrants no recovery scan)", got)
	}
}

// ---- missing data envelope on the listing (F-02, 270227098) ----

// TestUnitConsumerAuthorizationRuleReadMissingDataEnvelopeKeepsState pins the
// resource side of the 270227098 fix: the single-rule lookup shares the data
// source's page parser, so a listing page that answers a success code with no
// data envelope — the key missing or JSON null — must fail the walk instead of
// counting as an empty, and therefore short, page. The legacy walk completed
// on the drift page, the completed miss stood as a deletion proof, and the
// refresh silently removed the state of a rule whose existence the response
// could not prove or disprove. The fixed read reports the drift and keeps the
// state.
func TestUnitConsumerAuthorizationRuleReadMissingDataEnvelopeKeepsState(t *testing.T) {
	testCases := []struct {
		name      string
		driftBody string
	}{
		{name: "EnvelopeKeyMissing", driftBody: `{"code":"Ok"}`},
		{name: "EnvelopeNull", driftBody: `{"code":"Ok","data":null}`},
		// The data.items half of the same contract (F-02): a data object
		// without items, a null items, and a mistyped items all carry no
		// evidence the page was honestly empty, so the shared reader refuses
		// them exactly like the missing envelope.
		{name: "ItemsKeyMissing", driftBody: `{"code":"Ok","data":{}}`},
		{name: "ItemsNull", driftBody: `{"code":"Ok","data":{"items":null}}`},
		{name: "ItemsWrongType", driftBody: `{"code":"Ok","data":{"items":"nope"}}`},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					if r.Method == http.MethodGet && r.URL.Path == "/v1/authorization-rules" {
						pageNumber, err := strconv.Atoi(r.URL.Query().Get("pageNumber"))
						if err != nil {
							t.Errorf("pageNumber query parameter: %v", err)
							w.WriteHeader(http.StatusBadRequest)
							return
						}
						requests.record(pageNumber)
						if pageNumber == 1 {
							// A full page of fillers, so the walk keeps going
							// and reaches the drift page.
							body, err := json.Marshal(map[string]interface{}{
								"code": "Ok",
								"data": map[string]interface{}{"items": consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize)},
							})
							if err != nil {
								t.Errorf("marshaling the page response: %v", err)
								w.WriteHeader(http.StatusInternalServerError)
								return
							}
							_, _ = w.Write(body)
							return
						}
						_, _ = w.Write([]byte(tc.driftBody))
						return
					}
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
				}
			})
			r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
			stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "", "")

			resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

			if !resp.Diagnostics.HasError() {
				t.Fatal("a listing page without a data envelope must fail the read instead of completing the walk")
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("a listing the walk could not complete must keep the state — the rule's existence is unproven, not disproven")
			}
			joined := ""
			for _, diagnostic := range resp.Diagnostics {
				joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
			}
			// The refusal surfaces through the shared page-items reader: the
			// envelope drift names the data envelope, the items drift (F-02)
			// names data.items. Both are the same contract, so either marker
			// identifies the refusal.
			if !strings.Contains(joined, "data envelope") && !strings.Contains(joined, "data.items") {
				t.Fatalf("the failure must name the data envelope or data.items contract, got: %v", resp.Diagnostics)
			}
			// The walk fails on the drift page — page 2 — and the read policy
			// does not retry a contract drift, so exactly two listing pages
			// are served.
			if got := requests.count(); got != 2 {
				t.Fatalf("listing requests = %d, want 2 (the walk fails on the drift page)", got)
			}
		})
	}
}

// ---- zero expireTimestamp preserved in state (F-04, 270227099) ----

// TestUnitConsumerAuthorizationRuleStatePreservesZeroExpireTimestamp pins the
// 270227099 fix: the schema documents expire_timestamp = 0 as the no-expiry
// sentinel, and the data source keeps the same value in its output, so the
// state mapping preserves a zero the response carries instead of normalizing
// it to null. Under the Computed-only schema (F-01) the value can no longer
// arrive from the configuration at all, so preserving the server's stamp —
// including the legacy no-expiry zero — is the whole contract on refresh. A
// response that omits the value entirely still falls back to the source
// value.
func TestUnitConsumerAuthorizationRuleStatePreservesZeroExpireTimestamp(t *testing.T) {
	source := &consumerAuthorizationRuleResourceModel{ExpireTimestamp: types.Int64Value(111)}

	object := consumerAuthorizationRuleUnitItem("acr-zero", "hr-zero", "deployed-zero")
	object["expireTimestamp"] = float64(0)
	model, diags := consumerAuthorizationRuleState(context.Background(), object, authorizationPrincipal{id: "c-consumer"}, "acr-zero", source)
	if diags.HasError() {
		t.Fatalf("mapping a rule that carries a zero expireTimestamp: %v", diags)
	}
	if model.ExpireTimestamp.IsNull() {
		t.Fatal("a zero expireTimestamp must be preserved in the state, not normalized to null")
	}
	if got := model.ExpireTimestamp.ValueInt64(); got != 0 {
		t.Fatalf("expire_timestamp = %d, want 0 preserved from the response", got)
	}

	// A response that omits the value keeps the source fallback: the zero
	// preservation must not widen into swallowing genuine absences.
	objectWithout := consumerAuthorizationRuleUnitItem("acr-omitted", "hr-zero", "deployed-zero")
	model, diags = consumerAuthorizationRuleState(context.Background(), objectWithout, authorizationPrincipal{id: "c-consumer"}, "acr-omitted", source)
	if diags.HasError() {
		t.Fatalf("mapping a rule that omits expireTimestamp: %v", diags)
	}
	if model.ExpireTimestamp.IsNull() || model.ExpireTimestamp.ValueInt64() != 111 {
		t.Fatalf("expire_timestamp = %v, want the source value 111 to fall back", model.ExpireTimestamp)
	}
}

// ---- Additional regression coverage ----

// TestUnitConsumerAuthorizationRuleSchemaExpireTimestampComputedOnly pins
// F-01: expire_timestamp is a server-stamped attribute — only LongTerm is a
// legal expire_mode and the server writes its own far-future timestamp — so
// the schema exposes it Computed-only: no Optional, no Required. A
// configurable value would let a plan diff on a field the create body never
// carries, forcing spurious replacements.
func TestUnitConsumerAuthorizationRuleSchemaExpireTimestampComputedOnly(t *testing.T) {
	r := &consumerAuthorizationRuleResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	attr, ok := schemaResp.Schema.Attributes["expire_timestamp"]
	if !ok {
		t.Fatal("expire_timestamp must be part of the schema")
	}
	if !attr.IsComputed() {
		t.Fatal("expire_timestamp must be Computed: the server stamps it and the configuration cannot set it")
	}
	if attr.IsOptional() || attr.IsRequired() {
		t.Fatalf("expire_timestamp must not be configurable (optional=%v, required=%v)", attr.IsOptional(), attr.IsRequired())
	}
}

// TestUnitConsumerAuthorizationRuleReadExactPageMultipleEndsNormally pins
// the F-05 terminator semantics on the resource side: a full page alone
// cannot prove the listing continues — an exact multiple of the page size
// also fills it — so the walk asks for one more page and only a full
// terminator page would trip the scan limit. Here the terminator page comes
// back honestly empty, the walk ends normally through the short-page break,
// and the rule absent from the completed listing is reported as gone through
// the normal not-found path instead of a scan-limit failure. The read
// budget is pinned to one second so the bounded completed-miss re-check
// runs out after the first walk: two listing requests decide the outcome.
func TestUnitConsumerAuthorizationRuleReadExactPageMultipleEndsNormally(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitClient(t,
		consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	stateValue := consumerAuthorizationRuleStateValue(objType, "c-consumer:acr-target", "c-consumer", "", "1s")

	resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("an exact page multiple with an honest empty terminator must end the walk normally: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("the rule is absent from the completed listing, the state must be removed")
	}
	if got := requests.count(); got != 2 {
		t.Fatalf("listing requests = %d, want 2 (the full page and its empty terminator)", got)
	}
}

// TestUnitConsumerAuthorizationRuleCreatedDuringApply pins the F-07
// commit-evidence gate in isolation: a listing item's createTimestamp counts
// as evidence that this apply committed the rule only when it lands inside
// the dispatch window widened by the clock-skew allowance. Anything older,
// missing, zero, negative or unparseable is not evidence — the gate must
// refuse rather than guess.
func TestUnitConsumerAuthorizationRuleCreatedDuringApply(t *testing.T) {
	dispatchStart := time.Now()
	testCases := []struct {
		name            string
		createTimestamp interface{}
		want            bool
	}{
		{"FreshInsideWindow", float64(time.Now().UnixMilli()), true},
		{"InsideSkewAllowance", float64(dispatchStart.Add(-30 * time.Second).UnixMilli()), true},
		{"BeforeWindow", float64(dispatchStart.Add(-10 * time.Minute).UnixMilli()), false},
		{"MissingTimestamp", nil, false},
		{"Zero", float64(0), false},
		{"Negative", float64(-1), false},
		{"Unparseable", "yesterday", false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			object := map[string]interface{}{}
			if tc.createTimestamp != nil {
				object["createTimestamp"] = tc.createTimestamp
			}
			if got := consumerAuthorizationRuleCreatedDuringApply(object, dispatchStart); got != tc.want {
				t.Fatalf("consumerAuthorizationRuleCreatedDuringApply(%v) = %v, want %v", object["createTimestamp"], got, tc.want)
			}
		})
	}
}

// TestUnitConsumerAuthorizationRuleCreateUnknownOutcomeRefusesPreExistingRule
// pins the honest-refusal side of the commit-evidence gate (R-ERR-03/F-07):
// the recovery walk finding a rule that matches the create identifier does
// not by itself prove this apply created it — the listing may already have
// held a rule with the same business key, created manually or managed by
// another state. A rule whose createTimestamp predates this apply's dispatch
// window is therefore refused: the create fails, nothing is tracked, and the
// diagnostic points at the import path for adopting the pre-existing rule
// instead of silently dual-managing it.
func TestUnitConsumerAuthorizationRuleCreateUnknownOutcomeRefusesPreExistingRule(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-preexisting", "hr-unit-route", "deployed-preexisting")
	// The createTimestamp predates the apply: the takeover gate must refuse.
	target["createTimestamp"] = float64(time.Now().Add(-time.Hour).UnixMilli())
	client, requests := newConsumerAuthorizationRuleUnitCreateInternalErrorClient(t,
		consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a matching rule without commit evidence must be refused, not taken over")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "refusing to take over a pre-existing consumer authorization rule") {
		t.Fatalf("the failure must name the refusal, got: %v", resp.Diagnostics)
	}
	// Nothing is tracked: a refused rule must not land in the state.
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %s, want nothing tracked for a refused rule", resp.State.Raw)
	}
	// The write policy replays the generic 500 exactly once, and the recovery
	// walk finds the pre-existing rule on its first page.
	if got := requests.postCount(); got != 2 {
		t.Fatalf("POST requests = %d, want 2 (the write policy retries a generic 500 once)", got)
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1 (the recovery walk finds the rule on the first page)", got)
	}
}

// TestUnitConsumerAuthorizationRuleCreateEarlierUnknownRunsRecovery pins
// R-ERR-02/F-08: the write policy replays the POST, so an earlier attempt
// can end unknown — a generic 500 — while the final error is a definite 4xx
// rejection. The earlier attempt may still have committed the rule, so the
// recovery scan must run for the retry loop's history, not only for its
// final error: the old code skipped the scan entirely for that shape and
// reported only the 4xx, leaving a committed write untracked. The listing
// here holds no match, so the create fails with the definite error while
// naming the earlier attempt's unresolved commit risk. The create budget is
// pinned to ten seconds — above the write policy's jittered three second
// first backoff — so the replay always completes and the loop returns the
// 400.
func TestUnitConsumerAuthorizationRuleCreateEarlierUnknownRunsRecovery(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost && r.URL.Path == "/v1/authorization-rules" {
				if requests.postCount() == 0 {
					requests.recordPost()
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"code":"InternalError","message":"request timeout"}`))
					return
				}
				requests.recordPost()
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"code":"InvalidParameter.WithValue","message":"the expireMode is invalid"}`))
				return
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)), w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)

	configValues := consumerAuthorizationRuleConfigUnitValues(t, objType)
	planValues := consumerAuthorizationRuleUnitCreatePlan(t, objType, configValues)
	planValues["timeouts"] = consumerAuthorizationRuleUnitTimeoutsValue(objType, "create", "10s")

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, configValues)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, planValues)},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose final error is a definite 4xx must fail the apply")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	// The report carries the definite rejection the caller needs to see...
	if !strings.Contains(joined, "InvalidParameter") {
		t.Fatalf("the failure must carry the definite 4xx rejection, got: %v", resp.Diagnostics)
	}
	// ...while naming the earlier unknown attempt's unresolved commit risk.
	if !strings.Contains(joined, "earlier attempt") {
		t.Fatalf("the failure must name the earlier unknown attempt, got: %v", resp.Diagnostics)
	}
	// The recovery scan ran despite the definite final error.
	if got := requests.count(); got < 1 {
		t.Fatalf("listing requests = %d, want at least 1 (the recovery runs on the earlier unknown attempt)", got)
	}
	// The 500 was replayed once before the definite 400 ended the loop.
	if got := requests.postCount(); got != 2 {
		t.Fatalf("POST requests = %d, want 2 (the write policy retries a generic 500 once)", got)
	}
	// Nothing was tracked: no match was found.
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %s, want nothing tracked", resp.State.Raw)
	}
}

// consumerAuthorizationRuleSentinelStateValue builds the state a tainted
// create leaves behind when it committed the rule but could not name it
// (OP-ORPHAN/F-10): the composite id carries the unresolved sentinel and the
// business key — the consumer, resourceType and resourceId — is stored
// alongside it, which is what Read, Update and Delete resolve the real rule
// from. A non-empty readTimeout pins the read budget for the not-found
// variant of the resolution test.
func consumerAuthorizationRuleSentinelStateValue(objType tftypes.Object, consumerId, resourceType, resourceId, readTimeout string) tftypes.Value {
	overrides := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, fmt.Sprintf("%s:%s", consumerId, consumerAuthorizationRuleUnresolvedId)),
		"consumer_id":   tftypes.NewValue(tftypes.String, consumerId),
		"resource_type": tftypes.NewValue(tftypes.String, resourceType),
		"resource_id":   tftypes.NewValue(tftypes.String, resourceId),
	}
	if readTimeout != "" {
		overrides["timeouts"] = consumerAuthorizationRuleUnitTimeoutsValue(objType, "read", readTimeout)
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

// TestUnitConsumerAuthorizationRuleReadResolvesSentinelRule pins the
// OP-ORPHAN/F-10 refresh side: the sentinel composite id a tainted create
// leaves behind resolves through the business key stored alongside it. When
// the listing holds the rule, the refresh adopts the resolved composite id
// and refreshes the state normally; when the completed walk holds no match,
// the state is removed — the rule is gone, so the next apply recreates it —
// the same destroy-and-recreate convergence the sentinel exists for.
func TestUnitConsumerAuthorizationRuleReadResolvesSentinelRule(t *testing.T) {
	t.Run("ResolvedFromListing", func(t *testing.T) {
		target := consumerAuthorizationRuleUnitItem("acr-resolved", "hr-unit-route", "deployed-resolved")
		client, requests := newConsumerAuthorizationRuleUnitClient(t,
			consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
		stateValue := consumerAuthorizationRuleSentinelStateValue(objType, "c-consumer", "HttpApiRoute", "hr-unit-route", "")

		resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a sentinel whose rule is resolvable must refresh normally: %v", resp.Diagnostics)
		}
		if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-consumer:acr-resolved" {
			t.Fatalf("id = %q (null=%v), want the resolved composite id c-consumer:acr-resolved", id, isNull)
		}
		if status, isNull := consumerAuthorizationRuleStateString(t, resp.State, "deploy_status"); isNull || status != "deployed-resolved" {
			t.Fatalf("deploy_status = %q (null=%v), want deployed-resolved", status, isNull)
		}
		if got := requests.count(); got != 1 {
			t.Fatalf("listing requests = %d, want 1 (the resolution walk)", got)
		}
	})
	t.Run("MissingRuleRemoved", func(t *testing.T) {
		client, requests := newConsumerAuthorizationRuleUnitClient(t,
			consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
		// The read budget is pinned to one second so the bounded not-found
		// re-check runs out after the first walk.
		stateValue := consumerAuthorizationRuleSentinelStateValue(objType, "c-consumer", "HttpApiRoute", "hr-unit-route", "1s")

		resp := consumerAuthorizationRuleReadAgainstServer(t, r, schema, stateValue)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a sentinel whose rule is gone must remove the state, not fail: %v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("the rule is absent from a completed listing, the state must be removed")
		}
		if got := requests.count(); got != 1 {
			t.Fatalf("listing requests = %d, want 1 (the resolution walk)", got)
		}
	})
}

// TestUnitConsumerAuthorizationRuleUpdateUnresolvedRuleNotFoundKeepsState
// pins the OP-ORPHAN/F-10 update side: when the sentinel composite id's rule
// is no longer found in the listing, the update cannot address it, so it
// fails with an explicit diagnostic while keeping the prior state — Update
// must never remove the resource from the state — and the next refresh
// removes it once Read confirms it is gone. The update budget is pinned to
// one second so the bounded resolution retry runs out after the first walk.
func TestUnitConsumerAuthorizationRuleUpdateUnresolvedRuleNotFoundKeepsState(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-resolved",
		consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	// The plan keeps the sentinel id the tainted create recorded and pins the
	// update budget to one second; the prior state carries the sentinel
	// identity and its business key.
	planValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:unresolved", "c-consumer", []string{"weather_query"}, "1s")
	stateValue := consumerAuthorizationRuleSentinelStateValue(objType, "c-consumer", "HttpApiRoute", "hr-unit-route", "")

	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: stateValue},
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an update whose sentinel rule is gone must fail instead of reporting success")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "unresolved rule not found") {
		t.Fatalf("the failure must name the unresolved rule, got: %v", resp.Diagnostics)
	}
	// The prior state — the sentinel identity and its business key — survives
	// the error so the resource stays trackable for the next refresh.
	if id, isNull := consumerAuthorizationRuleStateString(t, resp.State, "id"); isNull || id != "c-consumer:unresolved" {
		t.Fatalf("id = %q (null=%v), want the prior sentinel id kept", id, isNull)
	}
	// The PUT was never dispatched: the resolution failed before it.
	if got := requests.putCount(); got != 0 {
		t.Fatalf("PUT requests = %d, want 0 (the resolution fails before the PUT)", got)
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1 (the resolution walk)", got)
	}
}

// newConsumerAuthorizationRuleUnitDeleteClient builds the delete flavor of
// the mock server: it serves the RemoveConsumerAuthorizationRule DELETE on
// /v1/authorization-rules/<resolvedId> and the /v1/authorization-rules
// listing through the pages function. A DELETE dispatched on any other id is
// answered with a definite 400 — the delete closure maps the not-found class
// to success, so a 404 would let a wrong-path delete pass unnoticed.
func newConsumerAuthorizationRuleUnitDeleteClient(t *testing.T, resolvedId string, pages func(pageNumber int) []interface{}) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	deleteAction := "/v1/authorization-rules/" + resolvedId
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/authorization-rules/") {
				if r.URL.Path != deleteAction {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"code":"InvalidParameter","message":"unexpected delete path"}`))
					return
				}
				requests.recordDelete()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
				return
			}
			if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// TestUnitConsumerAuthorizationRuleDeleteResolvesSentinelRule pins the
// OP-ORPHAN/F-10 destroy side: a tainted create's next apply destroys the
// recorded resource, so Delete must resolve the sentinel composite id
// through the stored business key and dispatch RemoveConsumerAuthorizationRule
// on the real rule id. When the completed walk finds no match, the rule is
// already gone — the delete succeeds without dispatching, which is exactly
// the destroy-and-recreate convergence the sentinel exists for. The
// resolution also carries the same bounded patience as Read's refresh
// (271378023): a single completed walk is no proof of a stable absence, so
// a lagging listing is re-asked before the delete reports success — without
// the re-walk the lagging listing made the delete succeed while the rule
// survived as an orphan.
func TestUnitConsumerAuthorizationRuleDeleteResolvesSentinelRule(t *testing.T) {
	t.Run("DeleteDispatchedOnResolvedId", func(t *testing.T) {
		target := consumerAuthorizationRuleUnitItem("acr-resolved", "hr-unit-route", "deployed-resolved")
		client, requests := newConsumerAuthorizationRuleUnitDeleteClient(t, "acr-resolved",
			consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
		stateValue := consumerAuthorizationRuleSentinelStateValue(objType, "c-consumer", "HttpApiRoute", "hr-unit-route", "")

		resp := &fwresource.DeleteResponse{}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: schema, Raw: stateValue}}, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a sentinel whose rule resolves must delete it: %v", resp.Diagnostics)
		}
		// The mock answers a definite 400 for a DELETE on any other id, so a
		// clean delete proves the closure addressed the resolved rule.
		if got := requests.deleteCount(); got != 1 {
			t.Fatalf("DELETE requests = %d, want 1 (dispatched on the resolved rule id)", got)
		}
		if got := requests.count(); got != 1 {
			t.Fatalf("listing requests = %d, want 1 (the resolution walk)", got)
		}
	})
	t.Run("LaggingListingWalkIsRetried", func(t *testing.T) {
		target := consumerAuthorizationRuleUnitItem("acr-resolved", "hr-unit-route", "deployed-resolved")
		deleteAction := "/v1/authorization-rules/acr-resolved"
		client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/authorization-rules/") {
					if r.URL.Path != deleteAction {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"code":"InvalidParameter","message":"unexpected delete path"}`))
						return
					}
					requests.recordDelete()
					_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
					return
				}
				// The first resolution walk lags behind the rule the tainted
				// create committed; the re-ask sees it on page 1.
				pages := func(pageNumber int) []interface{} {
					if requests.count() <= 1 {
						return consumerAuthorizationRuleUnitFiller(10)
					}
					return append(consumerAuthorizationRuleUnitFiller(10), target)
				}
				if consumerAuthorizationRuleUnitServePage(t, requests, pages, w, r) {
					return
				}
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
			}
		})
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
		stateValue := consumerAuthorizationRuleSentinelStateValue(objType, "c-consumer", "HttpApiRoute", "hr-unit-route", "")

		resp := &fwresource.DeleteResponse{}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: schema, Raw: stateValue}}, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a sentinel whose rule a lagging listing hides must still delete it: %v", resp.Diagnostics)
		}
		// The rule was committed before the create failed, so the delete must
		// have dispatched on the resolved id — not reported success on the
		// strength of one lagging walk.
		if got := requests.deleteCount(); got != 1 {
			t.Fatalf("DELETE requests = %d, want 1 (dispatched after the re-ask resolved the id)", got)
		}
		if got := requests.count(); got != 2 {
			t.Fatalf("listing requests = %d, want 2 (the lagging walk and the re-ask that finds the rule)", got)
		}
	})
	t.Run("MissingRuleSucceedsWithoutDelete", func(t *testing.T) {
		client, requests := newConsumerAuthorizationRuleUnitDeleteClient(t, "acr-resolved",
			consumerAuthorizationRuleUnitPages(consumerAuthorizationRuleUnitFiller(10)))
		r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
		stateValue := consumerAuthorizationRuleSentinelStateValue(objType, "c-consumer", "HttpApiRoute", "hr-unit-route", "")

		resp := &fwresource.DeleteResponse{}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: schema, Raw: stateValue}}, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a sentinel whose rule is already gone must delete cleanly: %v", resp.Diagnostics)
		}
		if got := requests.deleteCount(); got != 0 {
			t.Fatalf("DELETE requests = %d, want 0 (the rule is already gone)", got)
		}
		// A completed miss is re-asked once (271378023) before the budget
		// accepts the absence: two walks, then the delete succeeds.
		if got := requests.count(); got != 2 {
			t.Fatalf("listing requests = %d, want 2 (the walk and the confirming re-ask)", got)
		}
	})
}

// TestUnitConsumerAuthorizationRuleUpdatePlanWithoutTimeoutsKeepsItAbsent
// pins R-FW-04/F-13: an update plan whose configuration drops the timeouts
// block leaves the plan value known-but-empty — UseStateForUnknown does not
// carry a block the configuration dropped — so the plan value stays
// authoritative and the applied state keeps no timeouts block. The old
// null-and-unknown gate skipped the plan value, and the state-sourced
// backfill re-added the prior block, which the framework then rejected as an
// inconsistent result (.timeouts: was absent, but now present).
func TestUnitConsumerAuthorizationRuleUpdatePlanWithoutTimeoutsKeepsItAbsent(t *testing.T) {
	target := consumerAuthorizationRuleUnitItem("acr-target", "hr-target", "deployed-target")
	client, requests := newConsumerAuthorizationRuleUnitUpdateClient(t, "acr-target",
		consumerAuthorizationRuleUnitPages(append(consumerAuthorizationRuleUnitFiller(10), target)))
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	// The plan carries a genuine resources diff and no timeouts block; the
	// prior state carries one (update: 1s) — the exact shape the inconsistent
	// result used to surface on.
	planValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query", "stock_price"}, "")
	stateValue := consumerAuthorizationRuleUpdateValue(objType, "c-consumer:acr-target", "c-consumer", []string{"weather_query"}, "1s")

	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schema, Raw: planValue},
		State:  tfsdk.State{Schema: schema, Raw: stateValue},
		Config: tfsdk.Config{Schema: schema, Raw: planValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("an update whose plan drops the timeouts block must succeed: %v", resp.Diagnostics)
	}
	// The applied resources are the planned ones.
	resources := consumerAuthorizationRuleStateSet(t, resp.State, "resources")
	gotResources := make([]string, 0, len(resources.Elements()))
	if diags := resources.ElementsAs(context.Background(), &gotResources, false); diags.HasError() {
		t.Fatalf("reading the applied resources: %v", diags)
	}
	if len(gotResources) != 2 || gotResources[0] != "weather_query" || gotResources[1] != "stock_price" {
		t.Fatalf("resources = %v, want the planned [weather_query stock_price]", gotResources)
	}
	// The applied timeouts block stays absent: the plan's known-but-empty
	// value is authoritative, not the prior state's backfilled block.
	var appliedTimeouts timeouts.Value
	if diags := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &appliedTimeouts); diags.HasError() {
		t.Fatalf("reading the applied timeouts: %v", diags)
	}
	if !appliedTimeouts.IsNull() {
		t.Fatalf("timeouts = %s, want it absent (the plan's known-but-empty value stays authoritative)", appliedTimeouts)
	}
	// The PUT was dispatched on the resolved rule and the read-back walk
	// found it once.
	if got := requests.putCount(); got != 1 {
		t.Fatalf("PUT requests = %d, want 1", got)
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1 (the read-back walk)", got)
	}
}

func TestUnitConsumerAuthorizationRulePrincipalValidation(t *testing.T) {
	client, _ := newConsumerAuthorizationRuleUnitCreateClient(t)
	server := consumerAuthorizationRuleProtocolUnitServer(t, client)
	_, _, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	for _, tc := range []struct {
		name            string
		consumer, group interface{}
		valid           bool
	}{
		{"individual", "cs-1", nil, true},
		{"group", nil, "csg-1", true},
		{"unknown group", nil, tftypes.UnknownValue, true},
		{"both", "cs-1", "csg-1", false},
		{"neither", nil, nil, false},
		{"empty group", nil, "", false},
		{"ambiguous group", nil, "csg:1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := consumerAuthorizationRuleConfigUnitValues(t, objType)
			values["consumer_id"] = tftypes.NewValue(tftypes.String, tc.consumer)
			values["consumer_group_id"] = tftypes.NewValue(tftypes.String, tc.group)
			resp, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
				TypeName: consumerAuthorizationRuleTypeName,
				Config:   consumerAuthorizationRuleProtocolUnitDynamic(t, objType, tftypes.NewValue(objType, values)),
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range resp.Diagnostics {
				if d.Severity == tfprotov5.DiagnosticSeverityError {
					if tc.valid {
						t.Fatalf("unexpected diagnostic: %s %s", d.Summary, d.Detail)
					}
					return
				}
			}
			if !tc.valid {
				t.Fatal("expected principal validation to fail")
			}
		})
	}
}

func TestUnitConsumerAuthorizationRulePrincipalScope(t *testing.T) {
	group := authorizationPrincipal{id: "csg-unit", group: true}
	consumer := authorizationPrincipal{id: "cs-unit"}
	for _, tc := range []struct {
		name              string
		item              map[string]interface{}
		group, individual bool
	}{
		{"legacy consumer", map[string]interface{}{}, false, true},
		{"nested group", map[string]interface{}{"consumerGroupInfo": map[string]interface{}{"consumerGroupId": "csg-unit"}}, true, false},
		{"conflicting group IDs", map[string]interface{}{"consumerGroupId": "csg-other", "consumerGroupInfo": map[string]interface{}{"consumerGroupId": "csg-unit"}}, false, false},
		{"another nested consumer", map[string]interface{}{"consumerInfo": map[string]interface{}{"consumerId": "cs-other"}}, false, false},
		{"group only", map[string]interface{}{"consumerGroupId": "csg-unit"}, true, false},
		{"another group", map[string]interface{}{"consumerGroupId": "csg-other"}, false, false},
		{"another consumer", map[string]interface{}{"consumerId": "cs-other"}, false, false},
		{"group without id", map[string]interface{}{"principalType": "ConsumerGroup"}, false, false},
		{"conflicting kind", map[string]interface{}{"principalType": "Consumer", "consumerGroupId": "csg-unit"}, false, false},
	} {
		if group.matches(tc.item) != tc.group || consumer.matches(tc.item) != tc.individual {
			t.Errorf("%s: unexpected ownership of %v", tc.name, tc.item)
		}
	}
}

func TestUnitConsumerAuthorizationRuleGroup(t *testing.T) {
	const compositeID = "group:csg-test:acr-test"
	grant := consumerAuthorizationRuleUnitItem("acr-test", "hr-unit-route", "Success")
	grant["principalType"] = "ConsumerGroup"
	grant["consumerGroupInfo"] = map[string]interface{}{"consumerGroupId": "csg-test"}
	client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(log *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Method {
			case http.MethodPost:
				log.recordPost()
				var body struct {
					Rules []map[string]interface{} `json:"authorizationRules"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Rules) != 1 {
					t.Errorf("expected a single grant, decode error %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				rule := body.Rules[0]
				if _, ok := rule["consumerId"]; ok || rule["consumerGroupId"] != "csg-test" || rule["principalType"] != "ConsumerGroup" {
					t.Error("expected only the group principal in the create body")
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"consumerAuthorizationRuleIds":["acr-test"]}}`))
			case http.MethodGet:
				q := r.URL.Query()
				if q.Has("consumerId") || q.Get("consumerGroupId") != "csg-test" || q.Get("principalType") != "ConsumerGroup" {
					t.Errorf("unexpected principal filter: %v", q)
				}
				if !consumerAuthorizationRuleUnitServePage(t, log, consumerAuthorizationRuleUnitPages([]interface{}{grant}), w, r) {
					t.Error("unexpected listing path")
				}
			case http.MethodDelete:
				if r.URL.Path != "/v1/authorization-rules/acr-test" {
					t.Errorf("unexpected delete path: %q", r.URL.Path)
				}
				log.recordDelete()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
			default:
				t.Errorf("unexpected method: %s", r.Method)
				w.WriteHeader(http.StatusBadRequest)
			}
		}
	})
	r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
	config := consumerAuthorizationRuleConfigUnitValues(t, objType)
	config["consumer_id"] = tftypes.NewValue(tftypes.String, nil)
	config["consumer_group_id"] = tftypes.NewValue(tftypes.String, "csg-test")
	plan := consumerAuthorizationRuleUnitCreatePlan(t, objType, config)
	emptyState := func() tfsdk.State { return tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)} }
	ctx := context.Background()
	assertGroup := func(state tfsdk.State) {
		t.Helper()
		for name, want := range map[string]string{"id": compositeID, "consumer_group_id": "csg-test", "principal_type": "ConsumerGroup"} {
			if got, null := consumerAuthorizationRuleStateString(t, state, name); null || got != want {
				t.Fatalf("%s = %q, want %q", name, got, want)
			}
		}
		if _, null := consumerAuthorizationRuleStateString(t, state, "consumer_id"); !null {
			t.Error("group rule has an individual principal")
		}
	}
	created := &fwresource.CreateResponse{State: emptyState()}
	r.Create(ctx, fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, config)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, plan)},
	}, created)
	if created.Diagnostics.HasError() {
		t.Fatal(created.Diagnostics)
	}
	assertGroup(created.State)
	for _, id := range []string{compositeID, `{"consumer_group_id":"csg-test","rule_id":"acr-test"}`} {
		imported := &fwresource.ImportStateResponse{State: emptyState()}
		r.ImportState(ctx, fwresource.ImportStateRequest{ID: id}, imported)
		if imported.Diagnostics.HasError() {
			t.Fatal(imported.Diagnostics)
		}
		read := consumerAuthorizationRuleReadAgainstServer(t, r, schema, imported.State.Raw)
		if read.Diagnostics.HasError() {
			t.Fatal(read.Diagnostics)
		}
		assertGroup(read.State)
	}
	for _, id := range []string{"group::acr-test", "group:csg-test:unresolved", "group:csg-test:acr-test:extra", `{"consumer_id":"cs-test","consumer_group_id":"csg-test","rule_id":"acr-test"}`} {
		imported := &fwresource.ImportStateResponse{State: emptyState()}
		r.ImportState(ctx, fwresource.ImportStateRequest{ID: id}, imported)
		if !imported.Diagnostics.HasError() {
			t.Errorf("accepted invalid import %q", id)
		}
	}
	deleted := &fwresource.DeleteResponse{State: created.State}
	r.Delete(ctx, fwresource.DeleteRequest{State: created.State}, deleted)
	if deleted.Diagnostics.HasError() {
		t.Fatal(deleted.Diagnostics)
	}
	if requests.postCount() != 1 || requests.deleteCount() != 1 || requests.count() != 3 {
		t.Fatal("unexpected grant lifecycle request counts")
	}
}

func TestUnitConsumerAuthorizationRuleGroupCreateDoesNotAdopt(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"conflict", http.StatusConflict, `{"code":"Conflict","message":"already authorized"}`},
		{"unknown outcome", http.StatusInternalServerError, `{"code":"InternalError"}`},
		{"missing id", http.StatusOK, `{"code":"Ok","data":{}}`},
		{"multiple ids", http.StatusOK, `{"code":"Ok","data":{"consumerAuthorizationRuleIds":["a","b"]}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newConsumerAuthorizationRuleUnitClientForHandler(t, func(log *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Errorf("unexpected %s request after group create", r.Method)
					}
					log.recordPost()
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(tc.body))
				}
			})
			r, schema, objType := newConsumerAuthorizationRuleUnitResource(t, client)
			config := consumerAuthorizationRuleConfigUnitValues(t, objType)
			config["consumer_id"] = tftypes.NewValue(tftypes.String, nil)
			config["consumer_group_id"] = tftypes.NewValue(tftypes.String, "csg-test")
			plan := consumerAuthorizationRuleUnitCreatePlan(t, objType, config)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(objType, config)},
				Plan:   tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objType, plan)},
			}, resp)
			if requests.postCount() != 1 || !resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
				t.Fatalf("wanted one failed request and no adoption, got %d requests and diagnostics %v", requests.postCount(), resp.Diagnostics)
			}
		})
	}
}
