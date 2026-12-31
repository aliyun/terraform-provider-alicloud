// lintignore: S013
package apig

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// ---- fault-injection unit tests for the data source listing ----
//
// The Read path is exercised through the Framework Configure hook against a
// local HTTP server that answers ListConsumers. The scenarios here pin the
// consumer-facing contract that pairs with the resource's: an honest listing
// is walked to its short terminal page, a listing whose data/items shape
// drifted from the ListConsumers contract fails the read instead of the miss
// being silently treated as an empty page — the prior behavior ended the walk
// on any items-miss and reported the partial result collected so far as the
// whole listing — and a listing that is legitimately empty completes with
// empty result lists instead of an error.

// newConsumersUnitClient builds a real client against a local
// HTTP server whose ListConsumers answer is decided by the list function's
// (status, body) response to the requested page. Requests are counted so a
// test can assert the walk stopped where the contract says it must.
func newConsumersUnitClient(t *testing.T, list func(pageNumber int) (int, string)) (*tfclient.AliyunClient, *consumersUnitRequestLog) {
	t.Helper()
	requests := &consumersUnitRequestLog{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/consumers":
			pageNumber, err := strconv.Atoi(r.URL.Query().Get("pageNumber"))
			if err != nil {
				pageNumber = 1
			}
			requests.recordList()
			status, body := list(pageNumber)
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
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

// consumersUnitRequestLog counts the ListConsumers requests the data source
// dispatched.
type consumersUnitRequestLog struct {
	mu    sync.Mutex
	lists int
}

func (l *consumersUnitRequestLog) recordList() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lists++
}

func (l *consumersUnitRequestLog) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lists
}

// newConsumersUnitDataSource injects the mock client into the data source
// through the Framework Configure hook and returns the data source together
// with the schema and the config object type used to build the Read config
// and inspect the Read state.
func newConsumersUnitDataSource(t *testing.T, client *tfclient.AliyunClient) (*consumersDataSource, dsschema.Schema, tftypes.Object) {
	t.Helper()
	d := &consumersDataSource{}
	var configureResp datasource.ConfigureResponse
	d.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return d, schemaResp.Schema, objType
}

// consumersUnitConfigValue builds a Read config whose attributes are all
// null: the plainest listing query, with no name_regex, name_like or
// gateway_type filter.
func consumersUnitConfigValue(objType tftypes.Object) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	return tftypes.NewValue(objType, values)
}

// consumersUnitReadAgainstServer runs the real Read with the given config
// against the mock-backed data source.
func consumersUnitReadAgainstServer(t *testing.T, d *consumersDataSource, schema dsschema.Schema, configValue tftypes.Value) *datasource.ReadResponse {
	t.Helper()
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: configValue}}
	d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: configValue}}, resp)
	return resp
}

// consumersUnitStateList reads one list attribute out of the response state.
func consumersUnitStateList(t *testing.T, state tfsdk.State, name string) types.List {
	t.Helper()
	var v types.List
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return v
}

// TestUnitConsumerPageItems pins the ListConsumers envelope semantics of
// consumerPageItems: a missing or null data, or a missing or null items, is a
// legitimate empty page — the account simply has no consumers — while a data
// or items of an unexpected type is a contract drift that surfaces as an
// error instead of being swallowed.
func TestUnitConsumerPageItems(t *testing.T) {
	testCases := []struct {
		name        string
		response    map[string]interface{}
		expectedLen int
		expectedErr string
	}{
		{
			name:        "DataMissingIsAnEmptyPage",
			response:    map[string]interface{}{"code": "Ok"},
			expectedLen: 0,
		},
		{
			name:        "DataNullIsAnEmptyPage",
			response:    map[string]interface{}{"code": "Ok", "data": nil},
			expectedLen: 0,
		},
		{
			name:        "DataWithoutItemsIsAnEmptyPage",
			response:    map[string]interface{}{"data": map[string]interface{}{}},
			expectedLen: 0,
		},
		{
			name:        "ItemsNullIsAnEmptyPage",
			response:    map[string]interface{}{"data": map[string]interface{}{"items": nil}},
			expectedLen: 0,
		},
		{
			name:        "ValidItemsAreReturned",
			response:    map[string]interface{}{"data": map[string]interface{}{"items": []interface{}{"a", "b"}}},
			expectedLen: 2,
		},
		{
			name:        "DataNotAMapIsAnError",
			response:    map[string]interface{}{"code": "Ok", "data": "oops"},
			expectedErr: "data has unexpected type",
		},
		{
			name:        "ItemsNotAListIsAnError",
			response:    map[string]interface{}{"data": map[string]interface{}{"items": "oops"}},
			expectedErr: "data.items has unexpected type",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := consumerPageItems(tc.response)
			if tc.expectedErr != "" {
				if err == nil {
					t.Fatalf("consumerPageItems(%v) must error", tc.response)
				}
				if !strings.Contains(err.Error(), tc.expectedErr) {
					t.Fatalf("consumerPageItems(%v) error = %q, want it to mention %q", tc.response, err.Error(), tc.expectedErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("consumerPageItems(%v) = %v, expected no error", tc.response, err)
			}
			if len(items) != tc.expectedLen {
				t.Fatalf("consumerPageItems(%v) = %v, expected %d items", tc.response, items, tc.expectedLen)
			}
		})
	}
}

// TestUnitConsumersReadContractDriftSurfacesError is the 266426930 regression:
// a ListConsumers answer whose data.items is not a list has drifted from the
// contract, and the read must fail with an explicit diagnostic instead of the
// miss being treated as an empty page that ends the walk — the prior behavior
// silently returned whatever the earlier pages had collected, publishing a
// partial result as the whole listing.
func TestUnitConsumersReadContractDriftSurfacesError(t *testing.T) {
	client, requests := newConsumersUnitClient(t, func(pageNumber int) (int, string) {
		return http.StatusOK, `{"code":"Ok","data":{"items":"not-a-list"}}`
	})
	d, schema, objType := newConsumersUnitDataSource(t, client)

	resp := consumersUnitReadAgainstServer(t, d, schema, consumersUnitConfigValue(objType))

	if !resp.Diagnostics.HasError() {
		t.Fatal("a listing whose data.items drifted from the contract must fail the read")
	}
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	if !strings.Contains(joined, "data.items has unexpected type") {
		t.Fatalf("diagnostics %q must name the drifted field", joined)
	}
	// The refused read must not have written a partial listing into the state.
	if ids := consumersUnitStateList(t, resp.State, "ids"); !ids.IsNull() {
		t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1", got)
	}
}

// TestUnitConsumersReadEmptyEnvelopeIsEmptyResult pins the legitimate half of
// the same semantics: a 200 answer without the data envelope means the
// account has no consumers, so the read completes with empty result lists —
// no error, and exactly one request, since an empty page is a short page.
func TestUnitConsumersReadEmptyEnvelopeIsEmptyResult(t *testing.T) {
	client, requests := newConsumersUnitClient(t, func(pageNumber int) (int, string) {
		return http.StatusOK, `{"code":"Ok"}`
	})
	d, schema, objType := newConsumersUnitDataSource(t, client)

	resp := consumersUnitReadAgainstServer(t, d, schema, consumersUnitConfigValue(objType))

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	ids := consumersUnitStateList(t, resp.State, "ids")
	if ids.IsNull() {
		t.Fatal("a completed read must have written the ids list")
	}
	if got := len(ids.Elements()); got != 0 {
		t.Fatalf("ids elements = %d, want 0", got)
	}
	if consumers := consumersUnitStateList(t, resp.State, "consumers"); consumers.IsNull() || len(consumers.Elements()) != 0 {
		t.Fatalf("consumers must be an empty list, got %v", consumers)
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1", got)
	}
}

// TestUnitConsumersReadWalksHonestPage is the control for the happy path: a
// page of two contract-shaped consumers is mapped into the result lists with
// the ids the listing carried.
func TestUnitConsumersReadWalksHonestPage(t *testing.T) {
	client, requests := newConsumersUnitClient(t, func(pageNumber int) (int, string) {
		return http.StatusOK, `{"code":"Ok","data":{"items":[
			{"consumerId":"cs-one","name":"unit-one","description":"first","enable":true,"deployStatus":"deployed","createTimestamp":1712345678000,"updateTimestamp":1712345678001},
			{"consumerId":"cs-two","name":"unit-two","description":"second","enable":false,"deployStatus":"deployed","createTimestamp":1712345678000,"updateTimestamp":1712345678002}
		]}}`
	})
	d, schema, objType := newConsumersUnitDataSource(t, client)

	resp := consumersUnitReadAgainstServer(t, d, schema, consumersUnitConfigValue(objType))

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	ids := consumersUnitStateList(t, resp.State, "ids")
	if got := len(ids.Elements()); got != 2 {
		t.Fatalf("ids elements = %d, want 2", got)
	}
	if first, ok := ids.Elements()[0].(types.String); !ok || first.ValueString() != "cs-one" {
		t.Fatalf("ids[0] = %v, want cs-one", ids.Elements()[0])
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1", got)
	}
}

// consumersUnitPageBody builds one ListConsumers answer whose data envelope
// carries the given count of contract-shaped consumers — ids unique per page —
// plus the pagination signals the test wants the server to echo.
func consumersUnitPageBody(pageNumber, count int, signals string) string {
	items := make([]string, 0, count)
	for i := 0; i < count; i++ {
		items = append(items, fmt.Sprintf(
			`{"consumerId":"cs-p%d-%d","name":"unit-p%d-%d","description":"d","enable":true,"deployStatus":"deployed","createTimestamp":1712345678000,"updateTimestamp":1712345678001}`,
			pageNumber, i, pageNumber, i))
	}
	return fmt.Sprintf(`{"code":"Ok","data":{"items":[%s]%s}}`, strings.Join(items, ","), signals)
}

// consumersUnitErrorText joins the diagnostics of a failed read response; the
// callers only invoke it after HasError, so every diagnostic is an error.
func consumersUnitErrorText(t *testing.T, resp *datasource.ReadResponse) string {
	t.Helper()
	joined := ""
	for _, diagnostic := range resp.Diagnostics {
		joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
	}
	return joined
}

// TestUnitConsumersReadWalksServerCappedPages pins the F-07 termination fix:
// the server caps the page at two items — well below the fifty the data source
// requested — and echoes the real total in data.totalSize. The walk must keep
// paging until the total is reached instead of ending on the first short page
// and publishing the partial result as the whole listing, which is what the
// prior local short-page heuristic did.
func TestUnitConsumersReadWalksServerCappedPages(t *testing.T) {
	client, requests := newConsumersUnitClient(t, func(pageNumber int) (int, string) {
		return http.StatusOK, consumersUnitPageBody(pageNumber, 2, `,"totalSize":4`)
	})
	d, schema, objType := newConsumersUnitDataSource(t, client)

	resp := consumersUnitReadAgainstServer(t, d, schema, consumersUnitConfigValue(objType))

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	ids := consumersUnitStateList(t, resp.State, "ids")
	if got := len(ids.Elements()); got != 4 {
		t.Fatalf("ids elements = %d, want the full listing of 4", got)
	}
	if got := requests.count(); got != 2 {
		t.Fatalf("listing requests = %d, want 2 pages of the capped walk", got)
	}
}

// TestUnitConsumersReadWalksEchoedPageSize is the fallback completeness
// signal: the server echoes the page size it actually honored — two — without
// a total. The walk ends on the first page that comes back shorter than that
// echoed size, not shorter than the fifty locally requested.
func TestUnitConsumersReadWalksEchoedPageSize(t *testing.T) {
	client, requests := newConsumersUnitClient(t, func(pageNumber int) (int, string) {
		if pageNumber > 2 {
			return http.StatusOK, consumersUnitPageBody(pageNumber, 0, `,"pageSize":2`)
		}
		return http.StatusOK, consumersUnitPageBody(pageNumber, 2, `,"pageSize":2`)
	})
	d, schema, objType := newConsumersUnitDataSource(t, client)

	resp := consumersUnitReadAgainstServer(t, d, schema, consumersUnitConfigValue(objType))

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	ids := consumersUnitStateList(t, resp.State, "ids")
	if got := len(ids.Elements()); got != 4 {
		t.Fatalf("ids elements = %d, want 4", got)
	}
	if got := requests.count(); got != 3 {
		t.Fatalf("listing requests = %d, want 3: two full pages plus the short terminal page", got)
	}
}

// TestUnitConsumersReadStuckPaginationErrors pins the F-07 non-advancing
// diagnostic: the server reports a non-zero total but returns an empty page.
// The walk must fail with an explicit error instead of looping or publishing
// the partial result.
func TestUnitConsumersReadStuckPaginationErrors(t *testing.T) {
	client, requests := newConsumersUnitClient(t, func(pageNumber int) (int, string) {
		return http.StatusOK, consumersUnitPageBody(pageNumber, 0, `,"totalSize":5`)
	})
	d, schema, objType := newConsumersUnitDataSource(t, client)

	resp := consumersUnitReadAgainstServer(t, d, schema, consumersUnitConfigValue(objType))

	joined := consumersUnitErrorText(t, resp)
	if !strings.Contains(joined, "pagination is not advancing") {
		t.Fatalf("a walk the server does not advance must fail with the non-advancing diagnostic: %s", joined)
	}
	if ids := consumersUnitStateList(t, resp.State, "ids"); !ids.IsNull() {
		t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1: the empty page ends the walk with the error", got)
	}
}

// TestUnitConsumersReadScanLimitRefusesToEndlessListing pins the F-07 scan
// limit: a server that keeps answering full pages under a huge total must not
// be walked forever — the read fails at the cap with the scan limit
// diagnostic instead of silently truncating the listing.
func TestUnitConsumersReadScanLimitRefusesToEndlessListing(t *testing.T) {
	client, requests := newConsumersUnitClient(t, func(pageNumber int) (int, string) {
		return http.StatusOK, consumersUnitPageBody(pageNumber, 50, `,"totalSize":100000`)
	})
	d, schema, objType := newConsumersUnitDataSource(t, client)

	resp := consumersUnitReadAgainstServer(t, d, schema, consumersUnitConfigValue(objType))

	joined := consumersUnitErrorText(t, resp)
	if !strings.Contains(joined, "scan limit") {
		t.Fatalf("an endless listing must fail with the scan limit diagnostic: %s", joined)
	}
	if got := requests.count(); got != 100 {
		t.Fatalf("listing requests = %d, want the 100-page cap", got)
	}
}

// TestUnitConsumersReadDriftDiagnosticSanitized pins the F-09 log half: the
// drift diagnostic embeds the raw response so the user can see what the
// server answered, and the embedded copy must have the credentials masked —
// the ListConsumers items carry the consumers' secrets.
func TestUnitConsumersReadDriftDiagnosticSanitized(t *testing.T) {
	client, requests := newConsumersUnitClient(t, func(pageNumber int) (int, string) {
		return http.StatusOK, `{"code":"Ok","data":{"sk":"unit-secret","apikey":"unit-apikey","items":"not-a-list"}}`
	})
	d, schema, objType := newConsumersUnitDataSource(t, client)

	resp := consumersUnitReadAgainstServer(t, d, schema, consumersUnitConfigValue(objType))

	joined := consumersUnitErrorText(t, resp)
	if !strings.Contains(joined, "data.items has unexpected type") {
		t.Fatalf("diagnostics %q must name the drifted field", joined)
	}
	for _, secret := range []string{"unit-secret", "unit-apikey"} {
		if strings.Contains(joined, secret) {
			t.Fatalf("the drift diagnostic must mask %q: %s", secret, joined)
		}
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1", got)
	}
}

// TestUnitConsumerSanitizeErrorMasksSdkErrorData pins the F-09 error-channel
// half: a tea.SDKError may carry the raw response body in its Data field, and
// the wrapper chain — errs.ComplexError does not implement Unwrap — must be
// rebuilt with the masked leaf, preserving each wrapper's message, path and
// line, while an error chain without SDK Data passes through unchanged.
func TestUnitConsumerSanitizeErrorMasksSdkErrorData(t *testing.T) {
	rawBody := `{"data":{"items":[{"consumerId":"cs-x","sk":"unit-secret","apikey":"unit-apikey"}]}}`
	sdkErr := &tea.SDKError{
		Code:    tea.String("InternalError"),
		Message: tea.String("boom"),
		Data:    tea.String(rawBody),
	}
	wrapped := errs.WrapErrorf(sdkErr, "calling ListConsumers %s", "/v1/consumers")

	masked := consumerSanitizeError(wrapped)
	if masked == nil {
		t.Fatal("consumerSanitizeError must return the masked chain, not nil")
	}
	// The wrapper's own message survives the rebuild — the chain is rewritten
	// leaf-first, preserving each ComplexError's Err.
	if got := masked.Error(); !strings.Contains(got, "calling ListConsumers") {
		t.Fatalf("the masked chain must keep the wrapper context, got %q", got)
	}
	if got := masked.Error(); strings.Contains(got, "unit-secret") || strings.Contains(got, "unit-apikey") {
		t.Fatalf("the masked chain must not echo the credentials in clear text: %q", got)
	}
	leaf := consumerChainSdkError(masked)
	if leaf == nil {
		t.Fatal("the masked chain must still end in a tea.SDKError")
	}
	if got := tea.StringValue(leaf.Data); got != "***" {
		t.Fatalf("the leaf SDK error Data must be masked, got %q", got)
	}
	if got := tea.StringValue(leaf.Code); got != "InternalError" {
		t.Fatalf("the leaf SDK error Code must be preserved, got %q", got)
	}
	if got := tea.StringValue(leaf.Message); got != "boom" {
		t.Fatalf("the leaf SDK error Message must be preserved, got %q", got)
	}

	// An error chain whose SDK Data is empty passes through unchanged.
	plain := errs.WrapErrorf(&tea.SDKError{Code: tea.String("NotFound")}, "calling ListConsumers")
	if consumerSanitizeError(plain) != plain {
		t.Fatal("an error without SDK Data must be returned unchanged")
	}
	if consumerSanitizeError(nil) != nil {
		t.Fatal("a nil error must stay nil")
	}
}
