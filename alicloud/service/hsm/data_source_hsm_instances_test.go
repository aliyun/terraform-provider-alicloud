package hsm_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hsm"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// hsmInstancesStateModel mirrors the data source state for decoding in tests.
type hsmInstancesStateModel struct {
	Id                  types.String `tfsdk:"id"`
	Ids                 types.List   `tfsdk:"ids"`
	OutputFile          types.String `tfsdk:"output_file"`
	KmsInstanceId       types.String `tfsdk:"kms_instance_id"`
	TenantIsolationType types.String `tfsdk:"tenant_isolation_type"`
	Instances           types.List   `tfsdk:"instances"`
}

// hsmInstancesItemState mirrors one instances item for decoding in tests.
// The string fields mirror the nullable projection of the data source, so an
// item read with only an id decodes with null strings instead of failing.
type hsmInstancesItemState struct {
	InstanceId          types.String `tfsdk:"instance_id"`
	Remark              types.String `tfsdk:"remark"`
	RegionId            types.String `tfsdk:"region_id"`
	ZoneId              types.String `tfsdk:"zone_id"`
	Vendor              types.String `tfsdk:"vendor"`
	DeviceType          types.String `tfsdk:"device_type"`
	PqcEnabled          int64        `tfsdk:"pqc_enabled"`
	TpsEnabled          int64        `tfsdk:"tps_enabled"`
	TenantIsolationType types.String `tfsdk:"tenant_isolation_type"`
	OrderId             types.String `tfsdk:"order_id"`
	IsTrial             bool         `tfsdk:"is_trial"`
	VpcId               types.String `tfsdk:"vpc_id"`
	VswitchId           types.String `tfsdk:"vswitch_id"`
	Ip                  types.String `tfsdk:"ip"`
	Whitelist           types.List   `tfsdk:"whitelist"`
	CreateTime          int64        `tfsdk:"create_time"`
	ExpireTime          int64        `tfsdk:"expire_time"`
	ClusterId           types.String `tfsdk:"cluster_id"`
	ClusterName         types.String `tfsdk:"cluster_name"`
	Master              bool         `tfsdk:"master"`
	Status              types.String `tfsdk:"status"`
	KmsInstanceId       types.String `tfsdk:"kms_instance_id"`
}

// hsmInstancesStubServer serves the ListInstances / GetInstance surface from
// canned bodies keyed by page and instance id, and records every served
// request.
type hsmInstancesStubServer struct {
	mu       sync.Mutex
	requests []map[string]string

	server *httptest.Server
}

// newHsmInstancesStubServer builds the stub: listPages maps CurrentPage to the
// canned ListInstances body, instances maps an instance id to the canned
// GetInstance body; an id without a body answers 404 Resource.NotFound.
func newHsmInstancesStubServer(t *testing.T, listPages map[string]string, instances map[string]string) *hsmInstancesStubServer {
	t.Helper()
	stub := &hsmInstancesStubServer{}
	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form := map[string]string{}
		for key, values := range r.Form {
			if len(values) > 0 {
				form[key] = values[0]
			}
		}
		stub.mu.Lock()
		stub.requests = append(stub.requests, form)
		stub.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch form["Action"] {
		case "ListInstances":
			body, ok := listPages[form["CurrentPage"]]
			if !ok {
				body = `{"RequestId":"mock","Total":0,"PageSize":100,"CurrentPage":1,"Instances":[]}`
			}
			fmt.Fprint(w, body)
		case "GetInstance":
			body, ok := instances[form["InstanceId"]]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"RequestId":"mock","Code":"Resource.NotFound","Message":"instance not found"}`)
				return
			}
			fmt.Fprint(w, body)
		default:
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"Code":"InternalError","Message":"unexpected action %s"}`, form["Action"])
		}
	}))
	t.Cleanup(stub.server.Close)
	return stub
}

// served returns a copy of the recorded requests.
func (s *hsmInstancesStubServer) served() []map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]string(nil), s.requests...)
}

// count returns how many requests were served for the action.
func (s *hsmInstancesStubServer) count(action string) int {
	count := 0
	for _, form := range s.served() {
		if form["Action"] == action {
			count++
		}
	}
	return count
}

// hsmInstancesRead drives one data source Read against the stub endpoint with
// the given config values and decodes the resulting state.
func hsmInstancesRead(t *testing.T, endpoint string, config map[string]interface{}) (*datasource.ReadResponse, *hsmInstancesStateModel) {
	t.Helper()
	ctx := context.Background()
	client := hsmTestClient(t, endpoint)
	ds := hsm.NewInstancesDataSource()
	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support Configure")
	}
	var cresp datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &cresp)
	if cresp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", cresp.Diagnostics)
	}
	var sresp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	objType, ok := sresp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", sresp.Schema.Type().TerraformType(ctx))
	}
	raw := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		attrType, ok := objType.AttributeTypes[name]
		if !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		if values, ok := value.([]string); ok {
			elements := make([]tftypes.Value, 0, len(values))
			for _, item := range values {
				elements = append(elements, tftypes.NewValue(tftypes.String, item))
			}
			value = elements
		}
		raw[name] = tftypes.NewValue(attrType, value)
	}
	resp := &datasource.ReadResponse{
		State: tfsdk.State{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, nil)},
	}
	ds.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, raw)},
	}, resp)
	if resp.Diagnostics.HasError() {
		return resp, nil
	}
	var state hsmInstancesStateModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &state
}

// hsmInstancesItems decodes the instances state list into item mirrors.
func hsmInstancesItems(t *testing.T, list types.List) []hsmInstancesItemState {
	t.Helper()
	items := make([]hsmInstancesItemState, 0, len(list.Elements()))
	if diags := list.ElementsAs(context.Background(), &items, false); diags.HasError() {
		t.Fatalf("decoding instances: %v", diags)
	}
	return items
}

// hsmInstanceStubItemJSON builds one GetInstance body around the instance
// part.
func hsmInstanceStubItemJSON(instance string) string {
	return `{"RequestId":"mock","Instance":` + instance + `}`
}

// TestUnitHsmInstancesReadWalksPagesAppliesFiltersAndProjects merges the
// pages, forwards the server-side filters on the ListInstances call, applies
// the ids filter before the detail reads, skips an instance that disappeared
// between the list and the read, and projects one item leniently (unexpected
// boolean shapes are dropped instead of failing the listing).
func TestUnitHsmInstancesReadWalksPagesAppliesFiltersAndProjects(t *testing.T) {
	stub := newHsmInstancesStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Total":3,"PageSize":2,"CurrentPage":1,"Instances":[{"InstanceId":"hsm-a","Status":"INIT"},{"InstanceId":"hsm-b","Status":"INIT"}]}`,
			"2": `{"RequestId":"mock","Total":3,"PageSize":2,"CurrentPage":2,"Instances":[{"InstanceId":"hsm-c","Status":"INIT"}]}`,
		},
		map[string]string{
			"hsm-a": hsmInstanceStubItemJSON(`{
				"InstanceId":"hsm-a",
				"Remark":"primary",
				"RegionId":"cn-hangzhou",
				"ZoneId":"cn-hangzhou-a",
				"Vendor":"tass",
				"DeviceType":"t300",
				"PqcEnabled":1,
				"TpsEnabled":0,
				"TenantIsolationType":"vsm",
				"OrderId":"order-a",
				"IsTrial":"not-a-bool",
				"VpcId":"vpc-unit",
				"VSwitchId":"vsw-a",
				"Ip":"172.16.0.10",
				"Whitelist":"10.0.0.1, 10.0.0.2",
				"CreateTime":1700000000000,
				"ExpireTime":1800000000000,
				"ClusterId":"cls-unit",
				"ClusterName":"unit-name",
				"Master":true,
				"Status":"INIT",
				"KmsInstanceId":"kms-unit"
			}`),
			// hsm-c is intentionally absent: it disappears between the list
			// and the detail read.
		})
	resp, state := hsmInstancesRead(t, stub.server.URL, map[string]interface{}{
		"kms_instance_id":       "kms-unit",
		"tenant_isolation_type": "vsm",
		"ids":                   []string{"hsm-a", "hsm-c"},
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}

	// The server-side filters must be part of the ListInstances call, and the
	// ids filter must be applied before the detail reads: hsm-b is never read,
	// while hsm-c matches the filter and is read but has disappeared (404), so
	// it is skipped.
	var listForm map[string]string
	pages := []string{}
	for _, form := range stub.served() {
		if form["Action"] == "ListInstances" {
			listForm = form
			pages = append(pages, form["CurrentPage"])
		}
	}
	if strings.Join(pages, ",") != "1,2" {
		t.Fatalf("ListInstances pages = %v, want [1 2]", pages)
	}
	if listForm["KmsInstanceId"] != "kms-unit" || listForm["TenantIsolationType"] != "vsm" {
		t.Fatalf("ListInstances form = %v, want the server-side filters", listForm)
	}
	if stub.count("GetInstance") != 2 {
		t.Fatalf("GetInstance was called %d times, want 2 (only the filtered ids hsm-a and hsm-c); served=%v", stub.count("GetInstance"), stub.served())
	}

	ids := hsmStringListFromState(t, state.Ids)
	if strings.Join(ids, "|") != "hsm-a" {
		t.Fatalf("state ids = %v, want [hsm-a]", ids)
	}
	items := hsmInstancesItems(t, state.Instances)
	if len(items) != 1 {
		t.Fatalf("state instances has %d items, want 1", len(items))
	}
	item := items[0]
	if item.InstanceId.ValueString() != "hsm-a" || item.Remark.ValueString() != "primary" || item.RegionId.ValueString() != "cn-hangzhou" ||
		item.ZoneId.ValueString() != "cn-hangzhou-a" || item.Vendor.ValueString() != "tass" || item.DeviceType.ValueString() != "t300" ||
		item.PqcEnabled != 1 || item.TpsEnabled != 0 || item.TenantIsolationType.ValueString() != "vsm" ||
		item.OrderId.ValueString() != "order-a" || item.VpcId.ValueString() != "vpc-unit" || item.VswitchId.ValueString() != "vsw-a" ||
		item.Ip.ValueString() != "172.16.0.10" || item.CreateTime != 1700000000000 || item.ExpireTime != 1800000000000 ||
		item.ClusterId.ValueString() != "cls-unit" || item.ClusterName.ValueString() != "unit-name" || item.Status.ValueString() != "INIT" ||
		item.KmsInstanceId.ValueString() != "kms-unit" {
		t.Fatalf("projected item = %+v", item)
	}
	// IsTrial arrives as a string, so the lenient projection drops it instead
	// of failing; Master is a real boolean and is kept.
	if item.IsTrial {
		t.Fatalf("projected is_trial = %v, want false (the malformed value is dropped)", item.IsTrial)
	}
	if !item.Master {
		t.Fatalf("projected master = %v, want true", item.Master)
	}
	if got := hsmStringListFromState(t, item.Whitelist); strings.Join(got, "|") != "10.0.0.1|10.0.0.2" {
		t.Fatalf("item whitelist = %v, want the split values", got)
	}
}

// TestUnitHsmInstancesReadSortsResultsAndStableId: the items and ids are
// sorted by instance id regardless of the page order.
func TestUnitHsmInstancesReadSortsResultsAndStableId(t *testing.T) {
	stub := newHsmInstancesStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Total":2,"PageSize":2,"CurrentPage":1,"Instances":[{"InstanceId":"hsm-b","Status":"INIT"},{"InstanceId":"hsm-a","Status":"INIT"}]}`,
		},
		map[string]string{
			"hsm-a": hsmInstanceStubItemJSON(`{"InstanceId":"hsm-a"}`),
			"hsm-b": hsmInstanceStubItemJSON(`{"InstanceId":"hsm-b"}`),
		})
	resp, state := hsmInstancesRead(t, stub.server.URL, nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	ids := hsmStringListFromState(t, state.Ids)
	if strings.Join(ids, "|") != "hsm-a|hsm-b" {
		t.Fatalf("state ids = %v, want sorted [hsm-a hsm-b]", ids)
	}
	items := hsmInstancesItems(t, state.Instances)
	if len(items) != 2 || items[0].InstanceId.ValueString() != "hsm-a" || items[1].InstanceId.ValueString() != "hsm-b" {
		t.Fatalf("state instances = %+v, want sorted by instance_id", items)
	}
	if state.Id.ValueString() == "" {
		t.Fatalf("state id must be set")
	}
}

// TestUnitHsmInstancesReadEmptyCollection: an empty listing is a valid empty
// result, not an error.
func TestUnitHsmInstancesReadEmptyCollection(t *testing.T) {
	stub := newHsmInstancesStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Total":0,"PageSize":100,"CurrentPage":1,"Instances":[]}`,
		},
		map[string]string{})
	resp, state := hsmInstancesRead(t, stub.server.URL, nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if len(state.Ids.Elements()) != 0 || len(state.Instances.Elements()) != 0 {
		t.Fatalf("an empty listing must produce empty lists")
	}
}

// TestUnitHsmInstancesReadRejectsPageEchoMismatch: the response page must echo
// the requested page, otherwise the walk stops with an error.
func TestUnitHsmInstancesReadRejectsPageEchoMismatch(t *testing.T) {
	stub := newHsmInstancesStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Total":2,"PageSize":1,"CurrentPage":1,"Instances":[{"InstanceId":"hsm-a","Status":"INIT"}]}`,
			"2": `{"RequestId":"mock","Total":2,"PageSize":1,"CurrentPage":3,"Instances":[{"InstanceId":"hsm-b","Status":"INIT"}]}`,
		},
		map[string]string{
			"hsm-a": hsmInstanceStubItemJSON(`{"InstanceId":"hsm-a"}`),
		})
	resp, _ := hsmInstancesRead(t, stub.server.URL, nil)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the page echo mismatch must surface a diagnostic")
	}
}

// TestUnitHsmInstancesReadRejectsMissingCollection: a response without the
// Instances collection is malformed.
func TestUnitHsmInstancesReadRejectsMissingCollection(t *testing.T) {
	stub := newHsmInstancesStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Total":0,"PageSize":100,"CurrentPage":1}`,
		},
		map[string]string{})
	resp, _ := hsmInstancesRead(t, stub.server.URL, nil)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the missing collection must surface a diagnostic")
	}
}

// TestAccAliCloudHsmInstances_basic reads the real listing of the account.
// The list call is free and returns an empty collection for an account
// without purchased instances, so the test runs deterministically on any
// account.
func TestAccAliCloudHsmInstances_basic(t *testing.T) {
	dataId := "data.alicloud_hsm_instances.default"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `data "alicloud_hsm_instances" "default" {}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataId, "id"),
					resource.TestCheckResourceAttrSet(dataId, "instances.#"),
					resource.TestCheckResourceAttrSet(dataId, "ids.#"),
				),
			},
			{
				Config: `data "alicloud_hsm_instances" "default" {
  ids = ["hsm-nonexistent-tf-test"]
}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "instances.#", "0"),
					resource.TestCheckResourceAttr(dataId, "ids.#", "0"),
				),
			},
		},
	})
}
