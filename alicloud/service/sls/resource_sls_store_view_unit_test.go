package sls

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitStoreViewNotFoundClassification(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		viewNotFound bool
		parentGone   bool
	}{
		{"store view not exist", normalizeStoreViewError(&sls.Error{HTTPCode: 404, Code: storeViewNotFoundCode}), true, false},
		{"parent project gone", normalizeStoreViewError(&sls.Error{HTTPCode: 404, Code: storeViewParentNotFoundCode}), false, true},
		{"project gone with forbidden status", normalizeStoreViewError(&sls.Error{HTTPCode: 403, Code: storeViewParentNotFoundCode}), false, false},
		{"other 404 code", normalizeStoreViewError(&sls.Error{HTTPCode: 404, Code: "LogStoreNotExist"}), false, false},
		{"bad response is not not-found", normalizeStoreViewError(&sls.BadResponseError{HTTPCode: 404}), false, false},
		{"nil", nil, false, false},
		{"raw sdk error is normalized before matching", &sls.Error{HTTPCode: 404, Code: storeViewNotFoundCode}, false, false},
	}
	for _, tc := range cases {
		if got := isStoreViewNotFound(tc.err); got != tc.viewNotFound {
			t.Errorf("%s: isStoreViewNotFound = %v, want %v", tc.name, got, tc.viewNotFound)
		}
		if got := isStoreViewParentNotFound(tc.err); got != tc.parentGone {
			t.Errorf("%s: isStoreViewParentNotFound = %v, want %v", tc.name, got, tc.parentGone)
		}
	}
}

func TestUnitStoreViewGoneParentNeedsRecordedPlacement(t *testing.T) {
	recorded := &storeViewPlacement{Region: "cn-hangzhou", Endpoint: "https://cn-hangzhou.log.aliyuncs.com"}
	same := &storeViewPlacement{Region: "cn-hangzhou", Endpoint: "https://cn-hangzhou.log.aliyuncs.com"}
	otherRegion := &storeViewPlacement{Region: "cn-shanghai", Endpoint: "https://cn-shanghai.log.aliyuncs.com"}
	otherEndpoint := &storeViewPlacement{Region: "cn-hangzhou", Endpoint: "https://cn-hangzhou-acdr-ut-3.log.aliyuncs.com"}
	viewMissing := normalizeStoreViewError(&sls.Error{HTTPCode: 404, Code: storeViewNotFoundCode})
	projectMissing := normalizeStoreViewError(&sls.Error{HTTPCode: 404, Code: storeViewParentNotFoundCode})
	serverError := normalizeStoreViewError(&sls.Error{HTTPCode: 500, Code: "InternalServerError"})

	cases := []struct {
		name              string
		err               error
		recorded, current *storeViewPlacement
		want              bool
	}{
		{"view gone from recorded placement", viewMissing, recorded, same, true},
		{"view gone without recorded placement", viewMissing, nil, same, true},
		{"view gone with changed placement is still authoritative", viewMissing, recorded, otherRegion, true},
		{"parent gone from recorded placement", projectMissing, recorded, same, true},
		{"parent gone but region changed", projectMissing, recorded, otherRegion, false},
		{"parent gone but endpoint changed", projectMissing, recorded, otherEndpoint, false},
		{"parent gone without recorded placement", projectMissing, nil, same, false},
		{"parent gone without current placement", projectMissing, recorded, nil, false},
		{"non not-found error", serverError, recorded, same, false},
	}
	for _, tc := range cases {
		if got := storeViewGone(tc.err, tc.recorded, tc.current); got != tc.want {
			t.Errorf("%s: storeViewGone = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitStoreViewPlacementRoundTrip(t *testing.T) {
	if placement, err := decodeStoreViewPlacement(nil); err != nil || placement != nil {
		t.Fatalf("empty placement = (%v, %v), want (nil, nil)", placement, err)
	}
	if _, err := decodeStoreViewPlacement([]byte("not json")); err == nil {
		t.Fatal("malformed placement must fail to decode")
	}

	original := &storeViewPlacement{Region: "cn-hangzhou", Endpoint: "https://cn-hangzhou.log.aliyuncs.com"}
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal placement: %v", err)
	}
	decoded, err := decodeStoreViewPlacement(raw)
	if err != nil {
		t.Fatalf("decode placement: %v", err)
	}
	if !original.matches(decoded) {
		t.Errorf("round-tripped placement %+v does not match %+v", decoded, original)
	}
	if original.matches(nil) || (*storeViewPlacement)(nil).matches(original) {
		t.Error("nil placement must never match")
	}
	if original.matches(&storeViewPlacement{Region: "cn-shanghai", Endpoint: original.Endpoint}) {
		t.Error("different region must not match")
	}
	if original.matches(&storeViewPlacement{Region: original.Region, Endpoint: "https://cn-shanghai.log.aliyuncs.com"}) {
		t.Error("different endpoint must not match")
	}
}

func TestUnitStoreViewPlacementMismatchIsNotRetried(t *testing.T) {
	err := &storeViewPlacementMismatchError{
		recorded: &storeViewPlacement{Region: "cn-hangzhou", Endpoint: "https://cn-hangzhou.log.aliyuncs.com"},
		current:  &storeViewPlacement{Region: "cn-shanghai", Endpoint: "https://cn-shanghai.log.aliyuncs.com"},
	}
	msg := err.Error()
	for _, want := range []string{"cn-hangzhou", "cn-shanghai", "ProjectNotExist", "state is kept"} {
		if !strings.Contains(msg, want) {
			t.Errorf("mismatch error %q does not contain %q", msg, want)
		}
	}
	if got := helper.ClassifyRetryError(err, nil); got != helper.RetryClassNonRetryable {
		t.Errorf("ClassifyRetryError(mismatch) = %v, want %v", got, helper.RetryClassNonRetryable)
	}
}

type fakeStoreViewPrivate struct {
	data map[string][]byte
}

func (f *fakeStoreViewPrivate) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return f.data[key], nil
}

func (f *fakeStoreViewPrivate) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	if f.data == nil {
		f.data = map[string][]byte{}
	}
	f.data[key] = value
	return nil
}

func TestUnitStoreViewPlacementPrivateState(t *testing.T) {
	ctx := context.Background()
	private := &fakeStoreViewPrivate{}

	placement, diags := readStoreViewPlacement(ctx, private)
	if diags.HasError() || placement != nil {
		t.Fatalf("empty private state = (%+v, %v), want (nil, no error)", placement, diags)
	}

	written := &storeViewPlacement{Region: "eu-west-1", Endpoint: "https://eu-west-1.log.aliyuncs.com"}
	if diags := writeStoreViewPlacement(ctx, private, written); diags.HasError() {
		t.Fatalf("write placement: %v", diags)
	}
	loaded, diags := readStoreViewPlacement(ctx, private)
	if diags.HasError() {
		t.Fatalf("read placement: %v", diags)
	}
	if !written.matches(loaded) {
		t.Fatalf("loaded placement %+v does not match written %+v", loaded, written)
	}

	if diags := writeStoreViewPlacement(ctx, private, nil); diags.HasError() {
		t.Fatalf("nil placement must be skipped without error: %v", diags)
	}

	private.data[storeViewPlacementKey] = []byte("not-json")
	if _, diags := readStoreViewPlacement(ctx, private); !diags.HasError() {
		t.Error("malformed placement must report an error")
	}
}

func TestUnitStoreViewErrorRetryClassification(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want helper.RetryErrorClass
	}{
		{"throttling on HTTP 400", normalizeStoreViewError(&sls.Error{HTTPCode: 400, Code: "Throttling"}), helper.RetryClassThrottling},
		{"throttling user on HTTP 403", normalizeStoreViewError(&sls.Error{HTTPCode: 403, Code: "Throttling.User"}), helper.RetryClassThrottling},
		{"rejected throttling", normalizeStoreViewError(&sls.Error{HTTPCode: 400, Code: "Rejected.Throttling"}), helper.RetryClassThrottling},
		{"http 429", normalizeStoreViewError(&sls.Error{HTTPCode: 429, Code: "TooManyRequests"}), helper.RetryClassThrottling},
		{"service unavailable on HTTP 400", normalizeStoreViewError(&sls.Error{HTTPCode: 400, Code: "ServiceUnavailable"}), helper.RetryClassTransientInfra},
		{"server 5xx", normalizeStoreViewError(&sls.Error{HTTPCode: 500, Code: "InternalServerError"}), helper.RetryClassServer5xx},
		{"store view not found", normalizeStoreViewError(&sls.Error{HTTPCode: 404, Code: storeViewNotFoundCode}), helper.RetryClassNonRetryable},
		{"bad request", normalizeStoreViewError(&sls.Error{HTTPCode: 400, Code: "InvalidParameter"}), helper.RetryClassNonRetryable},
	}
	for _, tc := range cases {
		if got := helper.ClassifyRetryError(tc.err, nil); got != tc.want {
			t.Errorf("%s: ClassifyRetryError = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitStoreViewErrorKeepsCodeMessageAndRequestID(t *testing.T) {
	err := normalizeStoreViewError(&sls.Error{HTTPCode: 400, Code: "Throttling", Message: "request was throttled", RequestID: "req-store-view"})
	msg := err.Error()
	for _, want := range []string{"Throttling", "request was throttled", "req-store-view", "400"} {
		if !strings.Contains(msg, want) {
			t.Errorf("normalized error %q does not contain %q", msg, want)
		}
	}
}

func TestUnitStoreViewAdoptionMatchesPlan(t *testing.T) {
	plan := storeViewResourceModel{
		StoreType: types.StringValue("logstore"),
		Stores: []storeViewModel{
			{Project: types.StringValue("proj"), StoreName: types.StringValue("store1"), Query: types.StringNull()},
			{Project: types.StringValue("proj"), StoreName: types.StringValue("store2"), Query: types.StringValue("*")},
		},
	}
	clone := func() storeViewResourceModel {
		remote := storeViewResourceModel{
			StoreType: plan.StoreType,
			Stores:    append([]storeViewModel(nil), plan.Stores...),
		}
		return remote
	}

	matching := clone()
	if !storeViewStateMatchesPlan(plan, &matching) {
		t.Error("identical remote view must match the plan")
	}

	emptyQuery := clone()
	emptyQuery.Stores[0].Query = types.StringValue("")
	if !storeViewStateMatchesPlan(plan, &emptyQuery) {
		t.Error("unset query and explicit empty query are equivalent")
	}

	cases := []struct {
		name   string
		mutate func(*storeViewResourceModel)
	}{
		{"different store type", func(r *storeViewResourceModel) { r.StoreType = types.StringValue("metricstore") }},
		{"fewer stores", func(r *storeViewResourceModel) { r.Stores = r.Stores[:1] }},
		{"different store name", func(r *storeViewResourceModel) { r.Stores[0].StoreName = types.StringValue("other") }},
		{"different project", func(r *storeViewResourceModel) { r.Stores[1].Project = types.StringValue("other") }},
		{"different query", func(r *storeViewResourceModel) { r.Stores[1].Query = types.StringValue("level:error") }},
		{"missing query", func(r *storeViewResourceModel) { r.Stores[1].Query = types.StringNull() }},
	}
	for _, tc := range cases {
		remote := clone()
		tc.mutate(&remote)
		if storeViewStateMatchesPlan(plan, &remote) {
			t.Errorf("%s: storeViewStateMatchesPlan = true, want false", tc.name)
		}
	}
	if storeViewStateMatchesPlan(plan, nil) {
		t.Error("nil remote view must not match the plan")
	}
}

func TestUnitStoreViewImportValidatesNameComponents(t *testing.T) {
	r := NewStoreViewResource()
	schema, objectType := storeViewUnitSchemaAndType(t, r)
	importer := r.(fwresource.ResourceWithImportState)
	for _, id := range []string{
		"proj:view1/index",
		"proj:view1?x=1",
		"proj:V#fragment",
		"proj.example:view1",
		"PROJ:View1",
		"proj:view1:extra",
	} {
		t.Run(id, func(t *testing.T) {
			resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("ImportState accepted invalid ID %q", id)
			}
		})
	}

	resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}}
	importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "proj:view_1"}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ImportState rejected a valid ID: %v", resp.Diagnostics)
	}
	if got := storeViewUnitStringAttribute(t, resp.State, path.Root("project_name")); got.ValueString() != "proj" {
		t.Fatalf("project_name = %q, want proj", got.ValueString())
	}
	if got := storeViewUnitStringAttribute(t, resp.State, path.Root("store_view_name")); got.ValueString() != "view_1" {
		t.Fatalf("store_view_name = %q, want view_1", got.ValueString())
	}
}

func TestUnitStoreViewFlattenStoresDuplicateIdentities(t *testing.T) {
	prior := []storeViewModel{
		{Project: types.StringValue("proj"), StoreName: types.StringValue("shared"), Query: types.StringValue("level:error")},
		{Project: types.StringValue("proj"), StoreName: types.StringValue("shared"), Query: types.StringValue("level:warn")},
	}
	for _, tc := range []struct {
		name        string
		prior       []storeViewModel
		remote      []*sls.StoreViewStore
		wantQueries []string
	}{
		{
			name:  "reordered duplicate identities keep exact query matches",
			prior: prior,
			remote: []*sls.StoreViewStore{
				{Project: "proj", StoreName: "shared", Query: "level:warn"},
				{Project: "proj", StoreName: "shared", Query: "level:error"},
			},
			wantQueries: []string{"level:error", "level:warn"},
		},
		{
			name:  "identity fallback preserves real query drift",
			prior: prior[:1],
			remote: []*sls.StoreViewStore{
				{Project: "proj", StoreName: "shared", Query: "level:warn"},
			},
			wantQueries: []string{"level:warn"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := flattenStoreViewStores(tc.remote, tc.prior)
			if len(got) != len(tc.wantQueries) {
				t.Fatalf("flattened store count = %d, want %d", len(got), len(tc.wantQueries))
			}
			for i, want := range tc.wantQueries {
				if !got[i].Query.Equal(types.StringValue(want)) {
					t.Errorf("flattened query at index %d = %q, want %q", i, got[i].Query.ValueString(), want)
				}
			}
		})
	}
}

func TestUnitStoreViewCreateSuccessfulResultRemainsRecoverable(t *testing.T) {
	tracker := &storeViewWriteTracker{}
	tracker.started.Store(true)
	tracker.outcomeUnknown.Store(true)

	tracker.complete(nil)

	if !storeViewCreateRecoveryAllowed(tracker) {
		t.Fatal("a successful write whose result has not reached RetryWithPolicy must remain recoverable")
	}
}

func TestUnitStoreViewProjectNameValidation(t *testing.T) {
	r := NewStoreViewResource()
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	projectAttribute := schemaResp.Schema.Attributes["project_name"].(fwschema.StringAttribute)
	storesBlock := schemaResp.Schema.Blocks["stores"].(fwschema.ListNestedBlock)
	referenceAttribute := storesBlock.NestedObject.Attributes["project"].(fwschema.StringAttribute)

	for _, tc := range []struct {
		value string
		valid bool
	}{
		{value: "abc", valid: true},
		{value: "a-1", valid: true},
		{value: strings.Repeat("a", 63), valid: true},
		{value: "Bad_Project", valid: false},
		{value: "-abc", valid: false},
		{value: "abc-", valid: false},
		{value: "ab", valid: false},
		{value: strings.Repeat("a", 64), valid: false},
	} {
		for name, attribute := range map[string]fwschema.StringAttribute{"project_name": projectAttribute, "stores.project": referenceAttribute} {
			var response validator.StringResponse
			for _, attributeValidator := range attribute.Validators {
				attributeValidator.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root(name),
					ConfigValue: types.StringValue(tc.value),
				}, &response)
			}
			if response.Diagnostics.HasError() == tc.valid {
				t.Errorf("%s value %q validation error = %v, want valid=%v", name, tc.value, response.Diagnostics, tc.valid)
			}
		}
	}
}

func TestUnitStoreViewStoresRequired(t *testing.T) {
	r := NewStoreViewResource()
	configurable := r.(fwresource.ResourceWithConfigValidators)
	schema, objectType := storeViewUnitSchemaAndType(t, r)
	configRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, nil), "proj", "view1", "logstore", nil)

	var response fwresource.ValidateConfigResponse
	for _, configValidator := range configurable.ConfigValidators(context.Background()) {
		configValidator.ValidateResource(context.Background(), fwresource.ValidateConfigRequest{
			Config: tfsdk.Config{Schema: schema, Raw: configRaw},
		}, &response)
	}
	if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), "Missing stores block") {
		t.Fatalf("diagnostics = %v, want Missing stores block", response.Diagnostics)
	}
}

type storeViewUnitRecorder struct {
	mu       sync.Mutex
	requests []string
}

func (r *storeViewUnitRecorder) record(req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, req.Method+" "+req.URL.Path+"@"+req.Host)
}

func (r *storeViewUnitRecorder) countPrefix(prefix string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, entry := range r.requests {
		if strings.HasPrefix(entry, prefix) {
			count++
		}
	}
	return count
}

func newStoreViewUnitClient(t *testing.T, handler func(http.ResponseWriter, *http.Request)) (*tfclient.AliyunClient, *storeViewUnitRecorder) {
	t.Helper()
	recorder := &storeViewUnitRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder.record(r)
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building credential: %s", err)
	}
	var endpoints sync.Map
	endpoints.Store("log", "http://unit-test.log.aliyuncs.com")
	client, err := tfclient.NewClient(&tfconfig.Config{
		SkipRegionValidation: true,
		RegionId:             "cn-hangzhou",
		Protocol:             "HTTP",
		AccountType:          "Normal",
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		Endpoints:            &endpoints,
		SignVersion:          &sync.Map{},
	})
	if err != nil {
		t.Fatalf("building test client: %s", err)
	}
	proxyURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parsing test server URL: %s", err)
	}
	if _, err := client.WithLogClient(func(logClient *sls.Client) (interface{}, error) {
		logClient.HTTPClient = &http.Client{
			Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
			Timeout:   60 * time.Second,
		}
		return nil, nil
	}); err != nil {
		t.Fatalf("priming SLS log client: %s", err)
	}
	return client, recorder
}

func newStoreViewUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewStoreViewResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", resp.Diagnostics)
	}
	return r
}

func storeViewUnitSchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	var resp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", resp.Schema.Type().TerraformType(context.Background()))
	}
	return resp.Schema, objectType
}

type storeViewUnitStore struct {
	project  string
	name     string
	query    string
	setQuery bool
}

func storeViewUnitObject(t *testing.T, objectType tftypes.Object, id tftypes.Value, project, view, storeType string, stores []storeViewUnitStore) tftypes.Value {
	t.Helper()
	listType, ok := objectType.AttributeTypes["stores"].(tftypes.List)
	if !ok {
		t.Fatalf("stores attribute type is %T", objectType.AttributeTypes["stores"])
	}
	elementType, ok := listType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("stores element type is %T", listType.ElementType)
	}
	items := make([]tftypes.Value, 0, len(stores))
	for _, store := range stores {
		query := tftypes.NewValue(tftypes.String, nil)
		if store.setQuery {
			query = tftypes.NewValue(tftypes.String, store.query)
		}
		items = append(items, tftypes.NewValue(elementType, map[string]tftypes.Value{
			"project":    tftypes.NewValue(tftypes.String, store.project),
			"store_name": tftypes.NewValue(tftypes.String, store.name),
			"query":      query,
		}))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = id
	values["project_name"] = tftypes.NewValue(tftypes.String, project)
	values["store_view_name"] = tftypes.NewValue(tftypes.String, view)
	values["store_type"] = tftypes.NewValue(tftypes.String, storeType)
	values["stores"] = tftypes.NewValue(listType, items)
	return tftypes.NewValue(objectType, values)
}

func storeViewUnitStringAttribute(t *testing.T, state tfsdk.State, attributePath path.Path) types.String {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), attributePath, &value); diags.HasError() {
		t.Fatalf("reading state attribute %s: %v", attributePath, diags)
	}
	return value
}

// TestUnitStoreViewCreateCancellationAdoptsInFlightView verifies that a parent
// cancellation aborts the in-flight CreateStoreView transfer, and the read-back
// runs under the remaining operation budget without the cancelled parent, so a
// view the server created after the POST arrived is adopted into state instead
// of being left unmanaged. The global SLS client mutex must be released without
// waiting for the abandoned response.
func TestUnitStoreViewCreateCancellationAdoptsInFlightView(t *testing.T) {
	postStarted := make(chan struct{})
	releasePost := make(chan struct{})
	var postOnce, releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releasePost) }) }
	defer release()
	var getCalls atomic.Int32
	client, recorder := newStoreViewUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/storeviews":
			postOnce.Do(func() { close(postStarted) })
			<-releasePost
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/storeviews/"):
			getCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"view1","storeType":"logstore","stores":[{"project":"proj","storeName":"store1"}]}`))
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	r := newStoreViewUnitResource(t, client)
	schema, objectType := storeViewUnitSchemaAndType(t, r)
	stores := []storeViewUnitStore{{project: "proj", name: "store1"}}
	planRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "proj", "view1", "logstore", stores)
	configRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, nil), "proj", "view1", "logstore", stores)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: planRaw}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Create(ctx, fwresource.CreateRequest{
			Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
			Config: tfsdk.Config{Schema: schema, Raw: configRaw},
		}, resp)
	}()
	select {
	case <-postStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("CreateStoreView request never reached the server")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Create did not return after the parent context was cancelled")
	}

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create reported an error instead of adopting the in-flight view: %v", resp.Diagnostics)
	}
	if id := storeViewUnitStringAttribute(t, resp.State, path.Root("id")); id.ValueString() != "proj:view1" {
		t.Fatalf("adopted state id = %q, want %q", id.ValueString(), "proj:view1")
	}
	if got := getCalls.Load(); got == 0 {
		t.Fatal("recovery GetStoreView was not issued after the cancelled Create")
	}
	if got := recorder.countPrefix("POST /storeviews@proj."); got != 1 {
		t.Fatalf("CreateStoreView POST calls = %d, want 1", got)
	}

	// The original POST handler is still blocked on the server; the shared SLS
	// client mutex must already be free because the cancelled transfer ended.
	lockReleased := make(chan error, 1)
	go func() {
		_, err := client.WithLogClient(func(*sls.Client) (interface{}, error) { return nil, nil })
		lockReleased <- err
	}()
	select {
	case err := <-lockReleased:
		if err != nil {
			t.Fatalf("using the SLS client after cancellation failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the global SLS client mutex was not released after the cancelled in-flight POST")
	}
}

func TestUnitStoreViewCreateRecoveryRejectsUnrelatedOrFailedRead(t *testing.T) {
	for _, tc := range []struct {
		name           string
		status         int
		response       string
		wantDiagnostic string
	}{
		{
			name:           "mismatched object",
			status:         http.StatusOK,
			response:       `{"name":"view1","storeType":"logstore","stores":[{"project":"other","storeName":"store1"}]}`,
			wantDiagnostic: "differ from the configuration",
		},
		{
			name:           "recovery read not found",
			status:         http.StatusNotFound,
			response:       `{"errorCode":"StoreViewNotExist","errorMessage":"not found","httpCode":404}`,
			wantDiagnostic: "CreateStoreView is not idempotent",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			postStarted := make(chan struct{})
			releasePost := make(chan struct{})
			var postOnce, releaseOnce sync.Once
			release := func() { releaseOnce.Do(func() { close(releasePost) }) }
			defer release()
			var getCalls atomic.Int32
			client, recorder := newStoreViewUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Method {
				case http.MethodPost:
					postOnce.Do(func() { close(postStarted) })
					<-releasePost
					w.WriteHeader(http.StatusOK)
				case http.MethodGet:
					getCalls.Add(1)
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(tc.response))
				default:
					http.Error(w, "unexpected request", http.StatusBadRequest)
				}
			})
			r := newStoreViewUnitResource(t, client)
			schema, objectType := storeViewUnitSchemaAndType(t, r)
			stores := []storeViewUnitStore{{project: "proj", name: "store1"}}
			planRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "proj", "view1", "logstore", stores)
			configRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, nil), "proj", "view1", "logstore", stores)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			nullRaw := tftypes.NewValue(objectType, nil)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: nullRaw}}
			done := make(chan struct{})
			go func() {
				defer close(done)
				r.Create(ctx, fwresource.CreateRequest{
					Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
					Config: tfsdk.Config{Schema: schema, Raw: configRaw},
				}, resp)
			}()
			select {
			case <-postStarted:
			case <-time.After(5 * time.Second):
				t.Fatal("CreateStoreView request never reached the server")
			}
			cancel()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("Create did not return after the parent context was cancelled")
			}

			message := fmt.Sprint(resp.Diagnostics)
			if !resp.Diagnostics.HasError() || !strings.Contains(message, "context canceled") || !strings.Contains(message, tc.wantDiagnostic) {
				t.Fatalf("diagnostics = %v, want the original cancellation and %q", resp.Diagnostics, tc.wantDiagnostic)
			}
			if !resp.State.Raw.Equal(nullRaw) {
				t.Fatal("Create wrote resource state after an unrelated or failed recovery read")
			}
			if got := recorder.countPrefix("POST /storeviews@"); got != 1 {
				t.Fatalf("CreateStoreView POST calls = %d, want 1", got)
			}
			if got := getCalls.Load(); got != 1 {
				t.Fatalf("recovery GetStoreView calls = %d, want 1", got)
			}
		})
	}
}

// A pre-cancelled Create has no uncertain write to recover: it must return
// without either a POST or a detached recovery GET, and must release the lock.
func TestUnitStoreViewCreateCancelledBeforeSendDoesNotPost(t *testing.T) {
	getStarted := make(chan struct{})
	releaseGet := make(chan struct{})
	var getOnce, releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseGet) }) }
	defer release()
	client, recorder := newStoreViewUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getOnce.Do(func() { close(getStarted) })
			<-releaseGet
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errorCode":"StoreViewNotExist","errorMessage":"not found","httpCode":404}`))
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	r := newStoreViewUnitResource(t, client)
	schema, objectType := storeViewUnitSchemaAndType(t, r)
	stores := []storeViewUnitStore{{project: "proj", name: "store1"}}
	planRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "proj", "view1", "logstore", stores)
	configRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, nil), "proj", "view1", "logstore", stores)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: planRaw}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Create(ctx, fwresource.CreateRequest{
			Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
			Config: tfsdk.Config{Schema: schema, Raw: configRaw},
		}, resp)
	}()
	select {
	case <-done:
	case <-getStarted:
		t.Fatal("pre-cancelled Create issued a detached recovery GetStoreView")
	case <-time.After(2 * time.Second):
		t.Fatal("pre-cancelled Create did not return promptly")
	}

	if got := recorder.countPrefix("POST "); got != 0 {
		t.Fatalf("CreateStoreView POST calls = %d, want 0 after pre-send cancellation", got)
	}
	if got := recorder.countPrefix("GET "); got != 0 {
		t.Fatalf("recovery GetStoreView calls = %d, want 0 after pre-send cancellation", got)
	}
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "context canceled") {
		t.Fatalf("diagnostics = %v, want context canceled error", resp.Diagnostics)
	}

	lockReleased := make(chan error, 1)
	go func() {
		_, err := client.WithLogClient(func(*sls.Client) (interface{}, error) { return nil, nil })
		lockReleased <- err
	}()
	select {
	case err := <-lockReleased:
		if err != nil {
			t.Fatalf("using the SLS client after pre-send cancellation failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the global SLS client mutex remained held after pre-send cancellation")
	}
}

func TestUnitStoreViewCreateDoesNotAdoptAfterDefiniteFailure(t *testing.T) {
	for _, tc := range []struct {
		name               string
		status             int
		code               string
		wantImportGuidance bool
	}{
		{name: "forbidden", status: http.StatusForbidden, code: "Forbidden"},
		{name: "invalid parameter", status: http.StatusBadRequest, code: "InvalidParameter"},
		{name: "already exists", status: http.StatusBadRequest, code: storeViewAlreadyExistCode, wantImportGuidance: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var getCalls atomic.Int32
			client, recorder := newStoreViewUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet {
					getCalls.Add(1)
					_, _ = w.Write([]byte(`{"name":"view1","storeType":"logstore","stores":[{"project":"proj","storeName":"store1"}]}`))
					return
				}
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprintf(w, `{"errorCode":%q,"errorMessage":%q,"httpCode":%d}`, tc.code, tc.name, tc.status)
			})
			r := newStoreViewUnitResource(t, client)
			schema, objectType := storeViewUnitSchemaAndType(t, r)
			stores := []storeViewUnitStore{{project: "proj", name: "store1"}}
			planRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "proj", "view1", "logstore", stores)
			configRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, nil), "proj", "view1", "logstore", stores)

			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: planRaw}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
				Config: tfsdk.Config{Schema: schema, Raw: configRaw},
			}, resp)

			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.code) {
				t.Fatalf("diagnostics = %v, want the original %s error", resp.Diagnostics, tc.code)
			}
			if tc.wantImportGuidance {
				for _, want := range []string{"terraform import", "proj:view1", "remove it before retrying"} {
					if !strings.Contains(fmt.Sprint(resp.Diagnostics), want) {
						t.Errorf("diagnostics = %v, want already-exists guidance containing %q", resp.Diagnostics, want)
					}
				}
			}
			if got := recorder.countPrefix("POST /storeviews@"); got != 1 {
				t.Fatalf("CreateStoreView POST calls = %d, want 1", got)
			}
			if got := getCalls.Load(); got != 0 {
				t.Fatalf("recovery GetStoreView calls = %d, want 0 after a definite create rejection", got)
			}
		})
	}
}

// TestUnitStoreViewCreateSharesSingleDeadline verifies that the write and its
// read-back spend one operation deadline; the read-back must not receive a
// fresh full budget after the write consumed part of it.
func TestUnitStoreViewCreateSharesSingleDeadline(t *testing.T) {
	originalTimeout := storeViewOperationTimeout
	storeViewOperationTimeout = 300 * time.Millisecond
	t.Cleanup(func() { storeViewOperationTimeout = originalTimeout })

	var postCalls, getCalls atomic.Int32
	client, _ := newStoreViewUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/storeviews":
			postCalls.Add(1)
			time.Sleep(120 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/storeviews/"):
			getCalls.Add(1)
			time.Sleep(250 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"view1","storeType":"logstore","stores":[{"project":"proj","storeName":"store1"}]}`))
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	r := newStoreViewUnitResource(t, client)
	schema, objectType := storeViewUnitSchemaAndType(t, r)
	stores := []storeViewUnitStore{{project: "proj", name: "store1"}}
	planRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "proj", "view1", "logstore", stores)
	configRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, nil), "proj", "view1", "logstore", stores)

	start := time.Now()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: planRaw}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
		Config: tfsdk.Config{Schema: schema, Raw: configRaw},
	}, resp)
	elapsed := time.Since(start)

	if got := postCalls.Load(); got != 1 {
		t.Fatalf("CreateStoreView POST calls = %d, want 1", got)
	}
	if got := getCalls.Load(); got != 1 {
		t.Fatalf("GetStoreView calls = %d, want 1", got)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatalf("read-back got a fresh budget instead of the remaining operation deadline: %v", resp.Diagnostics)
	}
	message := fmt.Sprint(resp.Diagnostics)
	if !strings.Contains(message, "after creation") || !strings.Contains(strings.ToLower(message), "deadline") {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if elapsed >= time.Second {
		t.Fatalf("Create exceeded the single operation budget: elapsed %s", elapsed)
	}
	if id := storeViewUnitStringAttribute(t, resp.State, path.Root("id")); id.ValueString() != "proj:view1" {
		t.Fatalf("identity was not persisted before the read-back: id = %q", id.ValueString())
	}
}

// TestUnitStoreViewUpdateSharesSingleDeadline verifies that the Update PUT and
// the read-back after it share one operation deadline.
func TestUnitStoreViewUpdateSharesSingleDeadline(t *testing.T) {
	originalTimeout := storeViewOperationTimeout
	storeViewOperationTimeout = 300 * time.Millisecond
	t.Cleanup(func() { storeViewOperationTimeout = originalTimeout })

	var putCalls, getCalls atomic.Int32
	client, _ := newStoreViewUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/storeviews/"):
			putCalls.Add(1)
			time.Sleep(120 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/storeviews/"):
			getCalls.Add(1)
			time.Sleep(250 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"view1","storeType":"logstore","stores":[{"project":"proj","storeName":"store1"},{"project":"proj","storeName":"store2"}]}`))
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	r := newStoreViewUnitResource(t, client)
	schema, objectType := storeViewUnitSchemaAndType(t, r)
	stateRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, "proj:view1"), "proj", "view1", "logstore", []storeViewUnitStore{{project: "proj", name: "store1"}})
	planRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, "proj:view1"), "proj", "view1", "logstore", []storeViewUnitStore{{project: "proj", name: "store1"}, {project: "proj", name: "store2"}})

	start := time.Now()
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: planRaw}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schema, Raw: planRaw},
		State: tfsdk.State{Schema: schema, Raw: stateRaw},
	}, resp)
	elapsed := time.Since(start)

	if got := putCalls.Load(); got != 1 {
		t.Fatalf("UpdateStoreView PUT calls = %d, want 1", got)
	}
	if got := getCalls.Load(); got != 1 {
		t.Fatalf("GetStoreView calls = %d, want 1", got)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatalf("read-back got a fresh budget instead of the remaining operation deadline: %v", resp.Diagnostics)
	}
	message := fmt.Sprint(resp.Diagnostics)
	if !strings.Contains(message, "after update") || !strings.Contains(strings.ToLower(message), "deadline") {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if elapsed >= time.Second {
		t.Fatalf("Update exceeded the single operation budget: elapsed %s", elapsed)
	}
}

type blockingStoreViewCredential struct {
	credentials.Credential
	armed       atomic.Bool
	started     chan struct{}
	release     chan struct{}
	finished    chan struct{}
	startOnce   sync.Once
	releaseOnce sync.Once
	finishOnce  sync.Once
}

func (c *blockingStoreViewCredential) GetCredential() (*credentials.CredentialModel, error) {
	if !c.armed.Load() {
		return c.Credential.GetCredential()
	}
	c.startOnce.Do(func() { close(c.started) })
	<-c.release
	model, err := c.Credential.GetCredential()
	c.finishOnce.Do(func() { close(c.finished) })
	return model, err
}

func (c *blockingStoreViewCredential) releaseRefresh() {
	c.releaseOnce.Do(func() { close(c.release) })
}

func TestUnitStoreViewCreateCancellationDuringCredentialRefresh(t *testing.T) {
	baseCredential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building credential: %s", err)
	}
	credential := &blockingStoreViewCredential{
		Credential: baseCredential,
		started:    make(chan struct{}),
		release:    make(chan struct{}),
		finished:   make(chan struct{}),
	}
	credentialModel, err := credential.GetCredential()
	if err != nil {
		t.Fatalf("delegating unarmed credential: %s", err)
	}
	if credentialModel == nil {
		t.Fatal("delegating unarmed credential returned a nil model")
	}
	defer credential.releaseRefresh()

	var postCalls, getCalls atomic.Int32
	client, endpoints, serverURL := newColdStoreViewUnitClientWithCredential(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			postCalls.Add(1)
		case http.MethodGet:
			getCalls.Add(1)
		}
		w.WriteHeader(http.StatusOK)
	}, credential)
	endpoints.Store("sls", serverURL)
	otherClient, _ := newStoreViewUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r := newStoreViewUnitResource(t, client)
	schema, objectType := storeViewUnitSchemaAndType(t, r)
	stores := []storeViewUnitStore{{project: "proj", name: "store1"}}
	planRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "proj", "view1", "logstore", stores)
	configRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, nil), "proj", "view1", "logstore", stores)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: planRaw}}
	done := make(chan struct{})
	credential.armed.Store(true)
	go func() {
		defer close(done)
		r.Create(ctx, fwresource.CreateRequest{
			Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
			Config: tfsdk.Config{Schema: schema, Raw: configRaw},
		}, resp)
	}()
	select {
	case <-credential.started:
	case <-time.After(2 * time.Second):
		t.Fatal("credential refresh did not start")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Create did not return promptly after cancellation during credential refresh")
	}
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "context canceled") {
		t.Fatalf("diagnostics = %v, want context canceled", resp.Diagnostics)
	}
	if got := postCalls.Load(); got != 0 {
		t.Fatalf("CreateStoreView POST calls = %d, want 0", got)
	}
	if got := getCalls.Load(); got != 0 {
		t.Fatalf("recovery GetStoreView calls = %d, want 0", got)
	}

	lockReleased := make(chan error, 1)
	go func() {
		_, err := otherClient.WithLogClient(func(*sls.Client) (interface{}, error) { return nil, nil })
		lockReleased <- err
	}()
	select {
	case err := <-lockReleased:
		if err != nil {
			t.Fatalf("using another SLS client during cancelled credential refresh failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the global SDK mutex remained held during credential refresh")
	}

	credential.releaseRefresh()
	select {
	case <-credential.finished:
	case <-time.After(2 * time.Second):
		t.Fatal("the bounded credential refresh did not finish after being released")
	}
}

func newColdStoreViewUnitClient(t *testing.T, handler http.HandlerFunc) (*tfclient.AliyunClient, *sync.Map) {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building credential: %s", err)
	}
	client, endpoints, _ := newColdStoreViewUnitClientWithCredential(t, handler, credential)
	return client, endpoints
}

func newColdStoreViewUnitClientWithCredential(t *testing.T, handler http.HandlerFunc, credential credentials.Credential) (*tfclient.AliyunClient, *sync.Map, string) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	endpoints := new(sync.Map)
	client, err := tfclient.NewClient(&tfconfig.Config{
		SkipRegionValidation: true,
		RegionId:             "cn-hangzhou",
		Protocol:             "HTTP",
		AccountType:          "Normal",
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		Endpoints:            endpoints,
		SignVersion:          &sync.Map{},
		LocationEndpoint:     server.Listener.Addr().String(),
		ClientReadTimeout:    5000,
		ClientConnectTimeout: 1000,
	})
	if err != nil {
		t.Fatalf("building cold test client: %s", err)
	}
	return client, endpoints, server.URL
}

// TestUnitStoreViewCreateColdClientCancellationStopsDiscovery verifies that
// cancellation stops cold discovery; because no StoreView write was sent, a
// recovery read is forbidden.
func TestUnitStoreViewCreateColdClientCancellationStopsDiscovery(t *testing.T) {
	originalTimeout := storeViewOperationTimeout
	storeViewOperationTimeout = 600 * time.Millisecond
	t.Cleanup(func() { storeViewOperationTimeout = originalTimeout })

	discoveryStarted := make(chan struct{})
	var discoveryOnce sync.Once
	var discoveryCalls, postCalls atomic.Int32
	client, endpoints := newColdStoreViewUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/storeviews" {
			postCalls.Add(1)
			w.WriteHeader(http.StatusOK)
			return
		}
		discoveryCalls.Add(1)
		discoveryOnce.Do(func() { close(discoveryStarted) })
		<-r.Context().Done()
	})
	r := newStoreViewUnitResource(t, client)
	schema, objectType := storeViewUnitSchemaAndType(t, r)
	stores := []storeViewUnitStore{{project: "proj", name: "store1"}}
	planRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "proj", "view1", "logstore", stores)
	configRaw := storeViewUnitObject(t, objectType, tftypes.NewValue(tftypes.String, nil), "proj", "view1", "logstore", stores)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: planRaw}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Create(ctx, fwresource.CreateRequest{
			Plan:   tfsdk.Plan{Schema: schema, Raw: planRaw},
			Config: tfsdk.Config{Schema: schema, Raw: configRaw},
		}, resp)
	}()
	select {
	case <-discoveryStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("cold Location discovery did not start")
	}

	started := time.Now()
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Create did not stop cold discovery and recovery within the original operation deadline")
	}
	if elapsed := time.Since(started); elapsed >= 2*time.Second {
		t.Fatalf("cold discovery outlived the operation budget: elapsed %s", elapsed)
	}
	if got := discoveryCalls.Load(); got != 1 {
		t.Fatalf("Location discovery calls = %d, want one cancelled write discovery and no recovery after an unsent write", got)
	}
	if got := postCalls.Load(); got != 0 {
		t.Fatalf("CreateStoreView POST calls = %d, want 0 after cancelled cold discovery", got)
	}
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "context canceled") {
		t.Fatalf("diagnostics = %v, want the original context cancellation", resp.Diagnostics)
	}
	settled := discoveryCalls.Load()
	time.Sleep(100 * time.Millisecond)
	if got := discoveryCalls.Load(); got != settled {
		t.Fatalf("Location discovery continued after Create returned: before=%d after=%d", settled, got)
	}

	endpoints.Store("sls", "http://unit-test.log.aliyuncs.com")
	lockReleased := make(chan error, 1)
	go func() {
		_, err := client.WithLogClient(func(*sls.Client) (interface{}, error) { return nil, nil })
		lockReleased <- err
	}()
	select {
	case err := <-lockReleased:
		if err != nil {
			t.Fatalf("using the SLS client after cold cancellation failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the global SLS client mutex remained held after cold discovery cancellation")
	}
}
