package eflo_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/eflo"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

const (
	erRouteEntriesDataSourceAll      = "data.alicloud_eflo_er_route_entries.all"
	erRouteEntriesDataSourceFiltered = "data.alicloud_eflo_er_route_entries.filtered"
	erRouteEntriesDataSourceNoMatch  = "data.alicloud_eflo_er_route_entries.no_match"
)

// erRouteEntriesStateModel mirrors the data source model for decoding the state
// after a unit-test Read; the implementation's model is unexported.
type erRouteEntriesStateModel struct {
	Id                       types.String                 `tfsdk:"id"`
	ErId                     types.String                 `tfsdk:"er_id"`
	RouteType                types.String                 `tfsdk:"route_type"`
	NextHopId                types.String                 `tfsdk:"next_hop_id"`
	NextHopType              types.String                 `tfsdk:"next_hop_type"`
	Status                   types.String                 `tfsdk:"status"`
	DestinationCidrBlock     types.String                 `tfsdk:"destination_cidr_block"`
	InstanceId               types.String                 `tfsdk:"instance_id"`
	ResourceGroupId          types.String                 `tfsdk:"resource_group_id"`
	IgnoreDetailedRouteEntry types.Bool                   `tfsdk:"ignore_detailed_route_entry"`
	Ids                      types.List                   `tfsdk:"ids"`
	PageNumber               types.Int64                  `tfsdk:"page_number"`
	PageSize                 types.Int64                  `tfsdk:"page_size"`
	OutputFile               types.String                 `tfsdk:"output_file"`
	Entries                  []erRouteEntryItemStateModel `tfsdk:"entries"`
	Timeouts                 timeouts.Value               `tfsdk:"timeouts"`
}

type erRouteEntryItemStateModel struct {
	Id                   types.String `tfsdk:"id"`
	ErId                 types.String `tfsdk:"er_id"`
	ErRouteEntryId       types.String `tfsdk:"er_route_entry_id"`
	DestinationCidrBlock types.String `tfsdk:"destination_cidr_block"`
	NextHopType          types.String `tfsdk:"next_hop_type"`
	NextHopId            types.String `tfsdk:"next_hop_id"`
	RouteType            types.String `tfsdk:"route_type"`
	Status               types.String `tfsdk:"status"`
	GmtModified          types.String `tfsdk:"gmt_modified"`
	ResourceGroupId      types.String `tfsdk:"resource_group_id"`
	RegionId             types.String `tfsdk:"region_id"`
	TenantId             types.String `tfsdk:"tenant_id"`
	ResourceTenantId     types.String `tfsdk:"resource_tenant_id"`
}

// erRouteEntriesRead drives one data source Read against the mock client and
// decodes the resulting state. It returns a nil state when Read reported an
// error diagnostic.
func erRouteEntriesRead(ctx context.Context, t *testing.T, client *tfclient.AliyunClient, cfg map[string]tftypes.Value) (*datasource.ReadResponse, *erRouteEntriesStateModel) {
	t.Helper()
	ds := eflo.NewErRouteEntriesDataSource()

	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support Configure")
	}
	var cresp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &cresp)
	if cresp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", cresp.Diagnostics)
	}

	var sresp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	objType, ok := sresp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", sresp.Schema.Type().TerraformType(context.Background()))
	}

	raw := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range cfg {
		if _, ok := objType.AttributeTypes[name]; !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		raw[name] = value
	}

	resp := &datasource.ReadResponse{
		State: tfsdk.State{
			Schema: sresp.Schema,
			Raw:    tftypes.NewValue(objType, nil),
		},
	}
	ds.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, raw)},
	}, resp)
	if resp.Diagnostics.HasError() {
		return resp, nil
	}

	var state erRouteEntriesStateModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &state
}

func erRouteEntriesListValue(values []string) tftypes.Value {
	elems := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		elems = append(elems, tftypes.NewValue(tftypes.String, value))
	}
	return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elems)
}

func erRouteEntriesTimeoutsValue(value string) tftypes.Value {
	return tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"read": tftypes.String}}, map[string]tftypes.Value{
		"read": tftypes.NewValue(tftypes.String, value),
	})
}

func erRouteEntriesStringsFromState(t *testing.T, value types.List) []string {
	t.Helper()
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	raw, err := value.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var entries []tftypes.Value
	if err := raw.As(&entries); err != nil {
		t.Fatal(err)
	}
	values := make([]string, 0, len(entries))
	for _, entry := range entries {
		var s string
		if err := entry.As(&s); err != nil {
			t.Fatal(err)
		}
		values = append(values, s)
	}
	return values
}

// ---- unit test scaffolding ----
//
// The unit tests run without cloud credentials against a local HTTP server, so
// the request parameters under test are the ones that would be signed and sent
// to the Eflo endpoint.

type erRouteEntriesRecorder struct {
	mu      sync.Mutex
	actions []string
	forms   []url.Values
}

func (r *erRouteEntriesRecorder) record(action string, form url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions = append(r.actions, action)
	r.forms = append(r.forms, form)
}

func (r *erRouteEntriesRecorder) formsByAction(action string) []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []url.Values
	for i, recorded := range r.actions {
		if recorded == action {
			result = append(result, r.forms[i])
		}
	}
	return result
}

func erRouteEntriesTestClient(t *testing.T, handler func(action string, form url.Values) (int, interface{})) (*tfclient.AliyunClient, *erRouteEntriesRecorder) {
	t.Helper()
	return erRouteEntriesTestClientWithRequest(t, func(_ *http.Request, action string, form url.Values) (int, interface{}) {
		return handler(action, form)
	})
}

// erRouteEntriesTestClientWithRequest additionally exposes the inbound request
// so a test can block a page until the client-side context is cancelled.
func erRouteEntriesTestClientWithRequest(t *testing.T, handler func(r *http.Request, action string, form url.Values) (int, interface{})) (*tfclient.AliyunClient, *erRouteEntriesRecorder) {
	t.Helper()
	recorder := &erRouteEntriesRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		recorder.record(action, r.Form)
		status, body := handler(r, action, r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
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
	clientConfig := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("eflo", endpoint)
	return client, recorder
}

func erRouteEntriesPageResponse(items []map[string]interface{}, total int) map[string]interface{} {
	data := make([]interface{}, 0, len(items))
	for _, item := range items {
		data = append(data, item)
	}
	return map[string]interface{}{
		"RequestId": "mock-request-id",
		"Code":      0,
		"Content": map[string]interface{}{
			"Total": total,
			"Data":  data,
		},
	}
}

func erRouteEntriesItem(erId, entryId string, overrides map[string]interface{}) map[string]interface{} {
	item := map[string]interface{}{
		"ErId":                 erId,
		"TenantId":             "1111156667137893",
		"ResourceTenantId":     "1111156667137893",
		"RegionId":             "cn-hangzhou",
		"ErRouteEntryId":       entryId,
		"DestinationCidrBlock": "10.0.0.0/8",
		"NextHopType":          "VPD",
		"NextHopId":            "vpd-001",
		"RouteType":            "System",
		"Status":               "Available",
		"GmtModified":          "1640930901000",
		"ResourceGroupId":      "rg-001",
	}
	for key, value := range overrides {
		item[key] = value
	}
	return item
}

// Every page is requested with the documented page parameters, PageNumber is
// followed, and both pages are merged into one result.
func TestUnitErRouteEntriesReadAllPages(t *testing.T) {
	var calls int32
	client, recorder := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		atomic.AddInt32(&calls, 1)
		assert.Equal(t, "ListErRouteEntries", action)
		assert.Equal(t, "er-paged", form.Get("ErId"))
		assert.Equal(t, "cn-hangzhou", form.Get("RegionId"))
		assert.Equal(t, "true", form.Get("EnablePage"))
		assert.Equal(t, "50", form.Get("PageSize"))
		assert.Equal(t, "", form.Get("IgnoreDetailedRouteEntry"), "unset ignore_detailed_route_entry must not be sent")
		switch form.Get("PageNumber") {
		case "1":
			return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
				erRouteEntriesItem("er-paged", "rte-p1", nil),
			}, 2)
		case "2":
			return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
				erRouteEntriesItem("er-paged", "rte-p2", map[string]interface{}{
					"DestinationCidrBlock": "10.1.0.0/16",
					"Status":               "Synchronizing",
				}),
			}, 2)
		default:
			assert.Failf(t, "unexpected PageNumber", "%q", form.Get("PageNumber"))
			return http.StatusOK, erRouteEntriesPageResponse(nil, 2)
		}
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id": tftypes.NewValue(tftypes.String, "er-paged"),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
	assert.Len(t, recorder.formsByAction("ListErRouteEntries"), 2)
	if assert.Len(t, state.Entries, 2) {
		assert.Equal(t, "er-paged:rte-p1", state.Entries[0].Id.ValueString())
		assert.Equal(t, "rte-p1", state.Entries[0].ErRouteEntryId.ValueString())
		assert.Equal(t, "er-paged", state.Entries[0].ErId.ValueString())
		assert.Equal(t, "10.0.0.0/8", state.Entries[0].DestinationCidrBlock.ValueString())
		assert.Equal(t, "VPD", state.Entries[0].NextHopType.ValueString())
		assert.Equal(t, "vpd-001", state.Entries[0].NextHopId.ValueString())
		assert.Equal(t, "System", state.Entries[0].RouteType.ValueString())
		assert.Equal(t, "Available", state.Entries[0].Status.ValueString())
		assert.Equal(t, "1640930901000", state.Entries[0].GmtModified.ValueString())
		assert.Equal(t, "rg-001", state.Entries[0].ResourceGroupId.ValueString())
		assert.Equal(t, "cn-hangzhou", state.Entries[0].RegionId.ValueString())
		assert.Equal(t, "1111156667137893", state.Entries[0].TenantId.ValueString())
		assert.Equal(t, "1111156667137893", state.Entries[0].ResourceTenantId.ValueString())
		assert.Equal(t, "er-paged:rte-p2", state.Entries[1].Id.ValueString())
		assert.Equal(t, "Synchronizing", state.Entries[1].Status.ValueString())
	}
	assert.Equal(t, []string{"er-paged:rte-p1", "er-paged:rte-p2"}, erRouteEntriesStringsFromState(t, state.Ids))
	assert.NotEmpty(t, state.Id.ValueString())
}

// The documented filters are sent to the server and the same filters are
// applied on the provider side, so a server that ignores them cannot widen the
// result; entries of another ER are dropped as well.
func TestUnitErRouteEntriesReadFilters(t *testing.T) {
	client, recorder := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		assert.Equal(t, "ListErRouteEntries", action)
		assert.Equal(t, "er-1", form.Get("ErId"))
		assert.Equal(t, "VCC", form.Get("RouteType"))
		assert.Equal(t, "vcc-1", form.Get("NextHopId"))
		assert.Equal(t, "VCC", form.Get("NextHopType"))
		assert.Equal(t, "Available", form.Get("Status"))
		assert.Equal(t, "10.0.0.0/8", form.Get("DestinationCidrBlock"))
		return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
			erRouteEntriesItem("er-1", "rte-target", map[string]interface{}{
				"RouteType": "VCC", "NextHopId": "vcc-1", "NextHopType": "VCC",
			}),
			erRouteEntriesItem("er-1", "rte-other-type", map[string]interface{}{
				"RouteType": "System", "NextHopId": "vcc-1", "NextHopType": "VCC",
			}),
			erRouteEntriesItem("er-1", "rte-other-status", map[string]interface{}{
				"RouteType": "VCC", "NextHopId": "vcc-1", "NextHopType": "VCC", "Status": "Synchronizing",
			}),
			erRouteEntriesItem("er-2", "rte-other-er", map[string]interface{}{
				"RouteType": "VCC", "NextHopId": "vcc-1", "NextHopType": "VCC",
			}),
			erRouteEntriesItem("er-1", "rte-other-id", map[string]interface{}{
				"RouteType": "VCC", "NextHopId": "vcc-1", "NextHopType": "VCC",
			}),
		}, 5)
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":                  tftypes.NewValue(tftypes.String, "er-1"),
		"route_type":             tftypes.NewValue(tftypes.String, "VCC"),
		"next_hop_id":            tftypes.NewValue(tftypes.String, "vcc-1"),
		"next_hop_type":          tftypes.NewValue(tftypes.String, "VCC"),
		"status":                 tftypes.NewValue(tftypes.String, "Available"),
		"destination_cidr_block": tftypes.NewValue(tftypes.String, "10.0.0.0/8"),
		"ids":                    erRouteEntriesListValue([]string{"er-1:rte-target"}),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Len(t, recorder.formsByAction("ListErRouteEntries"), 1)
	if !assert.Len(t, state.Entries, 1) {
		return
	}
	assert.Equal(t, "er-1:rte-target", state.Entries[0].Id.ValueString())
	assert.Equal(t, []string{"er-1:rte-target"}, erRouteEntriesStringsFromState(t, state.Ids))
}

// instance_id and resource_group_id reach the wire as InstanceId and
// ResourceGroupId. ResourceGroupId is additionally re-checked locally, while
// instance_id must not be silently re-interpreted as a NextHopId filter: the
// matched entry keeps a different NextHopId and is still returned.
func TestUnitErRouteEntriesReadInstanceAndResourceGroupFilters(t *testing.T) {
	client, recorder := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		assert.Equal(t, "ListErRouteEntries", action)
		assert.Equal(t, "er-1", form.Get("ErId"))
		assert.Equal(t, "vcc-example", form.Get("InstanceId"))
		assert.Equal(t, "rg-target", form.Get("ResourceGroupId"))
		return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
			erRouteEntriesItem("er-1", "rte-target", map[string]interface{}{
				"ResourceGroupId":  "rg-target",
				"NextHopId":        "vpd-001",
				"ResourceTenantId": "tenant-target",
			}),
			erRouteEntriesItem("er-1", "rte-other-group", map[string]interface{}{
				"ResourceGroupId": "rg-other",
			}),
			erRouteEntriesItem("er-2", "rte-other-er", map[string]interface{}{
				"ResourceGroupId": "rg-target",
			}),
		}, 3)
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":             tftypes.NewValue(tftypes.String, "er-1"),
		"instance_id":       tftypes.NewValue(tftypes.String, "vcc-example"),
		"resource_group_id": tftypes.NewValue(tftypes.String, "rg-target"),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Len(t, recorder.formsByAction("ListErRouteEntries"), 1)
	assert.Equal(t, "vcc-example", state.InstanceId.ValueString())
	assert.Equal(t, "rg-target", state.ResourceGroupId.ValueString())
	if !assert.Len(t, state.Entries, 1) {
		return
	}
	assert.Equal(t, "er-1:rte-target", state.Entries[0].Id.ValueString())
	assert.Equal(t, "rg-target", state.Entries[0].ResourceGroupId.ValueString())
	assert.Equal(t, "tenant-target", state.Entries[0].ResourceTenantId.ValueString())
	assert.Equal(t, []string{"er-1:rte-target"}, erRouteEntriesStringsFromState(t, state.Ids))
}

// The read budget is shared by every page: the first page consumes part of it,
// the second page blocks until the request context is cancelled, and Read
// fails without writing state. A fresh per-page budget would let the second
// page wait for the full timeout again, so the elapsed time stays well below
// firstPageDelay+readTimeout.
func TestUnitErRouteEntriesReadTimeoutSharedAcrossPages(t *testing.T) {
	const (
		readTimeout   = 300 * time.Millisecond
		firstPageWait = 200 * time.Millisecond
	)
	var pages []string
	var mu sync.Mutex
	client, _ := erRouteEntriesTestClientWithRequest(t, func(r *http.Request, action string, form url.Values) (int, interface{}) {
		assert.Equal(t, "ListErRouteEntries", action)
		mu.Lock()
		pages = append(pages, form.Get("PageNumber"))
		mu.Unlock()
		switch form.Get("PageNumber") {
		case "1":
			time.Sleep(firstPageWait)
			return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
				erRouteEntriesItem("er-1", "rte-slow", nil),
			}, 2)
		default:
			<-r.Context().Done()
			return http.StatusOK, nil
		}
	})

	startedAt := time.Now()
	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":    tftypes.NewValue(tftypes.String, "er-1"),
		"timeouts": erRouteEntriesTimeoutsValue(readTimeout.String()),
	})
	elapsed := time.Since(startedAt)
	assert.True(t, resp.Diagnostics.HasError(), "an exhausted read deadline must fail the read")
	assert.Nil(t, state, "a timed-out read must not return a decoded data source state")
	assert.True(t, resp.State.Raw.IsNull(), "a timed-out read must not write raw state")
	if assert.NotEmpty(t, resp.Diagnostics.Errors()) {
		detail := strings.ToLower(resp.Diagnostics.Errors()[0].Detail())
		assert.Contains(t, detail, "deadline exceeded", "the failure must be the configured read deadline, not an early cancellation: %s", detail)
	}
	mu.Lock()
	assert.Equal(t, []string{"1", "2"}, pages, "only the first two pages may be requested")
	mu.Unlock()
	// 25ms covers timer granularity; an early cancellation well before the
	// configured deadline would fall below this bound.
	assert.GreaterOrEqual(t, elapsed, readTimeout-25*time.Millisecond, "the configured read deadline must actually expire (elapsed %s)", elapsed)
	assert.Less(t, elapsed, firstPageWait+readTimeout, "the second page must not receive a fresh per-page budget (elapsed %s)", elapsed)
}

// page_number selects exactly one server page and page_size is sent as given.
func TestUnitErRouteEntriesReadSinglePage(t *testing.T) {
	var calls int32
	client, recorder := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		atomic.AddInt32(&calls, 1)
		assert.Equal(t, "ListErRouteEntries", action)
		assert.Equal(t, "2", form.Get("PageNumber"))
		assert.Equal(t, "10", form.Get("PageSize"))
		return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
			erRouteEntriesItem("er-1", "rte-page2", nil),
		}, 11)
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":       tftypes.NewValue(tftypes.String, "er-1"),
		"page_number": tftypes.NewValue(tftypes.Number, int64(2)),
		"page_size":   tftypes.NewValue(tftypes.Number, int64(10)),
		"timeouts":    erRouteEntriesTimeoutsValue("1m"),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
	assert.Len(t, recorder.formsByAction("ListErRouteEntries"), 1)
	assert.Len(t, state.Entries, 1)
	if readTimeout, ok := state.Timeouts.Attributes()["read"].(types.String); assert.True(t, ok) {
		assert.Equal(t, "1m", readTimeout.ValueString())
	}
}

// A filter that matches nothing is a successful empty result with a stable id,
// not an error.
func TestUnitErRouteEntriesReadNoMatch(t *testing.T) {
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		assert.Equal(t, "192.0.2.0/24", form.Get("DestinationCidrBlock"))
		return http.StatusOK, erRouteEntriesPageResponse(nil, 0)
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":                  tftypes.NewValue(tftypes.String, "er-1"),
		"destination_cidr_block": tftypes.NewValue(tftypes.String, "192.0.2.0/24"),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Empty(t, state.Entries)
	assert.Empty(t, erRouteEntriesStringsFromState(t, state.Ids))
	assert.NotEmpty(t, state.Id.ValueString(), "an empty result must still carry a stable id")
}

// A page that repeats the same entries while Total still reports outstanding
// records is a pagination failure, not a partial success.
func TestUnitErRouteEntriesReadPaginationNoProgress(t *testing.T) {
	var calls int32
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		atomic.AddInt32(&calls, 1)
		return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
			erRouteEntriesItem("er-1", "rte-repeated", nil),
		}, 5)
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id": tftypes.NewValue(tftypes.String, "er-1"),
	})
	assert.True(t, resp.Diagnostics.HasError())
	assert.Nil(t, state, "pagination without progress must not write a partial data source state")
	if assert.NotEmpty(t, resp.Diagnostics.Errors()) {
		assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "without new route entries")
	}
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
}

func TestUnitErRouteEntriesReadIgnoreDetailedRouteEntry(t *testing.T) {
	client, recorder := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		assert.Equal(t, "ListErRouteEntries", action)
		assert.Equal(t, "false", form.Get("IgnoreDetailedRouteEntry"))
		return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
			erRouteEntriesItem("er-1", "rte-1", nil),
		}, 1)
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":                       tftypes.NewValue(tftypes.String, "er-1"),
		"ignore_detailed_route_entry": tftypes.NewValue(tftypes.Bool, false),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Len(t, recorder.formsByAction("ListErRouteEntries"), 1)
	if state.IgnoreDetailedRouteEntry.IsNull() {
		t.Fatal("ignore_detailed_route_entry is null in state, want false")
	}
	assert.False(t, state.IgnoreDetailedRouteEntry.ValueBool())
}

// output_file receives the matched entries as JSON and a write failure surfaces
// as a read error instead of a silent no-op.
func TestUnitErRouteEntriesReadOutputFile(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "route-entries.json")
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
			erRouteEntriesItem("er-1", "rte-1", nil),
		}, 1)
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":       tftypes.NewValue(tftypes.String, "er-1"),
		"output_file": tftypes.NewValue(tftypes.String, outputPath),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("reading output_file: %v", err)
	}
	var written []map[string]interface{}
	if err := json.Unmarshal(content, &written); err != nil {
		t.Fatalf("output_file is not a JSON array: %v", err)
	}
	if assert.Len(t, written, 1) {
		assert.Equal(t, "er-1:rte-1", written[0]["id"])
		assert.Equal(t, "rte-1", written[0]["er_route_entry_id"])
		assert.Equal(t, "10.0.0.0/8", written[0]["destination_cidr_block"])
		assert.Equal(t, "1111156667137893", written[0]["resource_tenant_id"])
	}

	missingDirOutput := filepath.Join(t.TempDir(), "missing", "route-entries.json")
	resp, state = erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":       tftypes.NewValue(tftypes.String, "er-1"),
		"output_file": tftypes.NewValue(tftypes.String, missingDirOutput),
	})
	assert.True(t, resp.Diagnostics.HasError(), "a failed output_file write must surface as an error")
	assert.Nil(t, state)
}

// A Total larger than the old fixed page cap still completes when each page
// makes progress (for example page_size = 1 and Total = 1001).
func TestUnitErRouteEntriesReadPaginationLargeTotalSmallPageSize(t *testing.T) {
	var calls int32
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		page, err := strconv.Atoi(form.Get("PageNumber"))
		if err != nil {
			t.Fatalf("unexpected PageNumber %q", form.Get("PageNumber"))
		}
		assert.Equal(t, "1", form.Get("PageSize"))
		atomic.AddInt32(&calls, 1)
		return http.StatusOK, erRouteEntriesPageResponse([]map[string]interface{}{
			erRouteEntriesItem("er-1", fmt.Sprintf("rte-%04d", page), nil),
		}, 1001)
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":     tftypes.NewValue(tftypes.String, "er-1"),
		"page_size": tftypes.NewValue(tftypes.Number, int64(1)),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Equal(t, int32(1001), atomic.LoadInt32(&calls))
	assert.Len(t, state.Entries, 1001)
	assert.Equal(t, "er-1:rte-1001", state.Entries[1000].Id.ValueString())
}

// Without an authoritative Total, a short page does not end the walk: pages
// are requested until an empty page confirms the end of the result set.
func TestUnitErRouteEntriesReadMissingTotalShortPage(t *testing.T) {
	var calls int32
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		atomic.AddInt32(&calls, 1)
		page, err := strconv.Atoi(form.Get("PageNumber"))
		if err != nil {
			t.Fatalf("unexpected PageNumber %q", form.Get("PageNumber"))
		}
		data := make([]interface{}, 0)
		switch page {
		case 1:
			data = append(data,
				erRouteEntriesItem("er-1", "rte-1", nil),
				erRouteEntriesItem("er-1", "rte-2", nil),
			)
		case 2:
			data = append(data,
				erRouteEntriesItem("er-1", "rte-3", nil),
				erRouteEntriesItem("er-1", "rte-4", nil),
				erRouteEntriesItem("er-1", "rte-5", nil),
			)
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId": "mock-request-id",
			"Code":      0,
			"Content": map[string]interface{}{
				"Data": data,
			},
		}
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id": tftypes.NewValue(tftypes.String, "er-1"),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Equal(t, int32(3), atomic.LoadInt32(&calls))
	assert.Len(t, state.Entries, 5)
	assert.Equal(t, []string{"er-1:rte-1", "er-1:rte-2", "er-1:rte-3", "er-1:rte-4", "er-1:rte-5"}, erRouteEntriesStringsFromState(t, state.Ids))
}

// Without a Total, a non-empty page that repeats already seen entries is a
// pagination failure instead of an endless walk or a partial success.
func TestUnitErRouteEntriesReadMissingTotalNoProgress(t *testing.T) {
	var calls int32
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		atomic.AddInt32(&calls, 1)
		return http.StatusOK, map[string]interface{}{
			"RequestId": "mock-request-id",
			"Code":      0,
			"Content": map[string]interface{}{
				"Data": []interface{}{
					erRouteEntriesItem("er-1", "rte-repeated", nil),
				},
			},
		}
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id": tftypes.NewValue(tftypes.String, "er-1"),
	})
	assert.True(t, resp.Diagnostics.HasError())
	assert.Nil(t, state, "pagination without progress must not write a partial data source state")
	if assert.NotEmpty(t, resp.Diagnostics.Errors()) {
		assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "without new route entries")
	}
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
}

// The server may return the same result set in a different order; the data
// source ID, ids and entries stay stable because the matched entries are
// sorted by ID.
func TestUnitErRouteEntriesReadOrderStable(t *testing.T) {
	first := erRouteEntriesItem("er-1", "rte-a", nil)
	second := erRouteEntriesItem("er-1", "rte-b", nil)
	read := func(items []map[string]interface{}) *erRouteEntriesStateModel {
		client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, erRouteEntriesPageResponse(items, 2)
		})
		resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
			"er_id": tftypes.NewValue(tftypes.String, "er-1"),
		})
		assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
		if !assert.NotNil(t, state) {
			t.FailNow()
		}
		return state
	}

	forward := read([]map[string]interface{}{first, second})
	backward := read([]map[string]interface{}{second, first})
	assert.Equal(t, forward.Id.ValueString(), backward.Id.ValueString(), "id must not depend on the server return order")
	assert.Equal(t, []string{"er-1:rte-a", "er-1:rte-b"}, erRouteEntriesStringsFromState(t, forward.Ids))
	assert.Equal(t, []string{"er-1:rte-a", "er-1:rte-b"}, erRouteEntriesStringsFromState(t, backward.Ids))
	if assert.Len(t, backward.Entries, 2) {
		assert.Equal(t, "er-1:rte-a", backward.Entries[0].Id.ValueString())
		assert.Equal(t, "er-1:rte-b", backward.Entries[1].Id.ValueString())
	}
}

// Without a Total, full pages that never stop are cut off by the page guard
// instead of looping forever.
func TestUnitErRouteEntriesReadMissingTotalPageGuard(t *testing.T) {
	var calls int32
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		page, err := strconv.Atoi(form.Get("PageNumber"))
		if err != nil {
			t.Fatalf("unexpected PageNumber %q", form.Get("PageNumber"))
		}
		atomic.AddInt32(&calls, 1)
		return http.StatusOK, map[string]interface{}{
			"RequestId": "mock-request-id",
			"Code":      0,
			"Content": map[string]interface{}{
				"Data": []interface{}{
					erRouteEntriesItem("er-1", fmt.Sprintf("rte-%04d", page), nil),
				},
			},
		}
	})

	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id":     tftypes.NewValue(tftypes.String, "er-1"),
		"page_size": tftypes.NewValue(tftypes.Number, int64(1)),
	})
	assert.True(t, resp.Diagnostics.HasError())
	assert.Nil(t, state, "page guard exhaustion must not write a partial data source state")
	if assert.NotEmpty(t, resp.Diagnostics.Errors()) {
		assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "without a Total field")
	}
	assert.Equal(t, int32(1000), atomic.LoadInt32(&calls))
}

func TestUnitErRouteEntriesReadMalformedResponse(t *testing.T) {
	for name, body := range map[string]map[string]interface{}{
		"missingContent": {"RequestId": "mock", "Code": 0},
		"contentNotMap":  {"RequestId": "mock", "Code": 0, "Content": "unexpected"},
		"dataNotArray":   {"RequestId": "mock", "Code": 0, "Content": map[string]interface{}{"Total": 1, "Data": "unexpected"}},
		"invalidTotal":   {"RequestId": "mock", "Code": 0, "Content": map[string]interface{}{"Total": -1, "Data": []interface{}{}}},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, body
			})
			resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
				"er_id": tftypes.NewValue(tftypes.String, "er-1"),
			})
			assert.True(t, resp.Diagnostics.HasError(), "malformed response must fail")
			assert.Nil(t, state)
		})
	}
}

func TestUnitErRouteEntriesReadRejectsNullIds(t *testing.T) {
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusOK, erRouteEntriesPageResponse(nil, 0)
	})
	nullIds := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
		tftypes.NewValue(tftypes.String, nil),
	})
	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id": tftypes.NewValue(tftypes.String, "er-1"),
		"ids":   nullIds,
	})
	assert.True(t, resp.Diagnostics.HasError())
	assert.Nil(t, state)
	if assert.NotEmpty(t, resp.Diagnostics.Errors()) {
		assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "ids[0]")
	}
}

func TestUnitErRouteEntriesReadRejectsEmptyErId(t *testing.T) {
	client, _ := erRouteEntriesTestClient(t, func(action string, form url.Values) (int, interface{}) {
		t.Error("no API call is expected when er_id is empty")
		return http.StatusOK, erRouteEntriesPageResponse(nil, 0)
	})
	resp, state := erRouteEntriesRead(context.Background(), t, client, map[string]tftypes.Value{
		"er_id": tftypes.NewValue(tftypes.String, ""),
	})
	assert.True(t, resp.Diagnostics.HasError())
	assert.Nil(t, state)
}

// ---- acceptance test ----

// The test account has no ER route entries the provider can manage: ER route
// entries are learned from network instance attachments, the provider has no
// attachment resource, and attaching an otherwise empty VPD through the public
// CreateErAttachment API did not produce route entries within five minutes.
// The acceptance test therefore verifies the real service contract that is
// provable here: the data source accepts the required er_id, the documented
// filters, page parameters and composite ids, calls ListErRouteEntries without
// error, and returns an empty result with a non-empty id. Populated-result
// mapping, filtering and pagination are covered by the TestUnit* cases above.
func TestAccAliCloudEfloErRouteEntries_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests require TF_ACC; the Eflo ER fixture needs the test account credentials")
	}
	t.Setenv("ALICLOUD_REGION", "cn-wulanchabu")
	rand := tfacctest.RandIntRange(10000, 99999)
	erName := fmt.Sprintf("tfaccefloer%d", rand)

	var erId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-wulanchabu"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkErRouteEntriesFixtureDestroy(&erId),
		Steps: []resource.TestStep{
			{
				Config: testAccEfloErRouteEntriesQueryConfig(erName),
				Check: resource.ComposeTestCheckFunc(
					captureErRouteEntriesFixtureId(&erId),
					checkErRouteEntriesEmptyState(erRouteEntriesDataSourceAll, &erId),
					checkErRouteEntriesEmptyState(erRouteEntriesDataSourceFiltered, &erId),
					checkErRouteEntriesEmptyState(erRouteEntriesDataSourceNoMatch, &erId),
				),
			},
		},
	})
}

func testAccEfloErRouteEntriesQueryConfig(erName string) string {
	return fmt.Sprintf(`
variable "er_name" {
  default = "%s"
}

resource "alicloud_eflo_er" "default" {
  er_name        = var.er_name
  master_zone_id = "cn-wulanchabu-b"
  description    = var.er_name
}

data "alicloud_eflo_er_route_entries" "all" {
  er_id = alicloud_eflo_er.default.id
}

data "alicloud_eflo_er_route_entries" "filtered" {
  er_id                       = alicloud_eflo_er.default.id
  ignore_detailed_route_entry = false
  route_type                  = "VCC"
  next_hop_id                 = "vcc-tfacc-not-exist"
  next_hop_type               = "VCC"
  status                      = "Available"
  destination_cidr_block      = "10.0.0.0/8"
  instance_id                 = "vcc-tfacc-not-exist"
  resource_group_id           = "rg-tfacc-not-exist"
  ids                         = ["${alicloud_eflo_er.default.id}:er-rte-not-exist"]
  page_number                 = 1
  page_size                   = 1
}

data "alicloud_eflo_er_route_entries" "no_match" {
  er_id                  = alicloud_eflo_er.default.id
  destination_cidr_block = "192.0.2.0/24"
}

output "eflo_er_route_entry_ids" {
  value = data.alicloud_eflo_er_route_entries.all.ids
}
`, erName)
}

func captureErRouteEntriesFixtureId(erId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_eflo_er.default"]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("alicloud_eflo_er.default is missing from state")
		}
		*erId = rs.Primary.ID
		return nil
	}
}

func checkErRouteEntriesEmptyState(resourceId string, erId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("data source %s is missing from state", resourceId)
		}
		attrs := rs.Primary.Attributes
		if attrs["entries.#"] != "0" {
			return fmt.Errorf("data source %s entries.#=%q, want 0 for an ER without route entries", resourceId, attrs["entries.#"])
		}
		if attrs["ids.#"] != "0" {
			return fmt.Errorf("data source %s ids.#=%q, want 0", resourceId, attrs["ids.#"])
		}
		if attrs["er_id"] != *erId {
			return fmt.Errorf("data source %s er_id=%q, want %q", resourceId, attrs["er_id"], *erId)
		}
		if attrs["id"] == "" {
			return fmt.Errorf("data source %s has an empty id", resourceId)
		}
		return nil
	}
}

// checkErRouteEntriesFixtureDestroy verifies the ER created by the test no
// longer exists after Terraform destroys it.
func checkErRouteEntriesFixtureDestroy(erId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *erId == "" {
			return nil
		}
		client := erRouteEntriesFixtureClient()
		if client == nil {
			return fmt.Errorf("provider client is not configured")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		response, err := client.RpcPostWithContext(ctx, "eflo", "2022-05-30", "ListErs", nil, map[string]interface{}{
			"RegionId":   client.RegionId,
			"ErId":       *erId,
			"EnablePage": true,
			"PageNumber": 1,
			"PageSize":   20,
		})
		if err != nil {
			return fmt.Errorf("ListErs checking %s destruction: %w", *erId, err)
		}
		content, ok := response["Content"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("ListErs returned no Content checking %s destruction: %v", *erId, response)
		}
		data, _ := content["Data"].([]interface{})
		for _, value := range data {
			item, _ := value.(map[string]interface{})
			if id, _ := item["ErId"].(string); id == *erId {
				return fmt.Errorf("ER %s still exists after destroy", *erId)
			}
		}
		return nil
	}
}

func erRouteEntriesFixtureClient() *tfclient.AliyunClient {
	if acctest.Provider == nil {
		return nil
	}
	client, _ := acctest.Provider.Meta().(*tfclient.AliyunClient)
	return client
}
