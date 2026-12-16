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

// hsmClustersStateModel mirrors the data source state for decoding in tests.
type hsmClustersStateModel struct {
	Id         types.String `tfsdk:"id"`
	Ids        types.List   `tfsdk:"ids"`
	OutputFile types.String `tfsdk:"output_file"`
	Clusters   types.List   `tfsdk:"clusters"`
}

// hsmClustersItemState mirrors one clusters item for decoding in tests.
type hsmClustersItemState struct {
	ClusterId            types.String `tfsdk:"cluster_id"`
	ClusterName          types.String `tfsdk:"cluster_name"`
	Status               types.String `tfsdk:"status"`
	CreateTime           types.Int64  `tfsdk:"create_time"`
	RegionId             types.String `tfsdk:"region_id"`
	VpcId                types.String `tfsdk:"vpc_id"`
	DeviceType           types.String `tfsdk:"device_type"`
	ClusterMode          types.Int64  `tfsdk:"cluster_mode"`
	Size                 types.Int64  `tfsdk:"size"`
	KmsInstanceId        types.String `tfsdk:"kms_instance_id"`
	CertManaged          types.Bool   `tfsdk:"cert_managed"`
	EntityCertExpireTime types.String `tfsdk:"entity_cert_expire_time"`
	Whitelist            types.List   `tfsdk:"whitelist"`
	Zones                types.List   `tfsdk:"zones"`
	Instances            types.List   `tfsdk:"instances"`
}

type hsmZoneState struct {
	VSwitchId string `tfsdk:"vswitch_id"`
	ZoneId    string `tfsdk:"zone_id"`
}

type hsmClusterInstanceState struct {
	InstanceId string `tfsdk:"instance_id"`
	NodeId     int64  `tfsdk:"node_id"`
	Master     bool   `tfsdk:"master"`
}

// hsmClustersStubServer serves the ListClusters / GetCluster surface from
// canned bodies keyed by page and cluster id, and records every served
// request.
type hsmClustersStubServer struct {
	mu       sync.Mutex
	requests []map[string]string

	server *httptest.Server
}

// newHsmClustersStubServer builds the stub: listPages maps CurrentPage to the
// canned ListClusters body, clusters maps a cluster id to the canned
// GetCluster body; an id without a body answers 404 Resource.NotFound.
func newHsmClustersStubServer(t *testing.T, listPages map[string]string, clusters map[string]string) *hsmClustersStubServer {
	t.Helper()
	stub := &hsmClustersStubServer{}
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
		case "ListClusters":
			body, ok := listPages[form["CurrentPage"]]
			if !ok {
				body = `{"RequestId":"mock","Clusters":[],"CurrentPage":1,"PageSize":100,"Total":0}`
			}
			fmt.Fprint(w, body)
		case "GetCluster":
			body, ok := clusters[form["ClusterId"]]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"RequestId":"mock","Code":"Resource.NotFound","Message":"cluster not found"}`)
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
func (s *hsmClustersStubServer) served() []map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]string(nil), s.requests...)
}

// count returns how many requests were served for the action.
func (s *hsmClustersStubServer) count(action string) int {
	count := 0
	for _, form := range s.served() {
		if form["Action"] == action {
			count++
		}
	}
	return count
}

// hsmClustersRead drives one data source Read against the stub endpoint with
// the given config values and decodes the resulting state.
func hsmClustersRead(t *testing.T, endpoint string, config map[string]interface{}) (*datasource.ReadResponse, *hsmClustersStateModel) {
	t.Helper()
	ctx := context.Background()
	client := hsmTestClient(t, endpoint)
	ds := hsm.NewClustersDataSource()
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
	var state hsmClustersStateModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &state
}

// hsmClustersItems decodes the clusters state list into item mirrors.
func hsmClustersItems(t *testing.T, list types.List) []hsmClustersItemState {
	t.Helper()
	items := make([]hsmClustersItemState, 0, len(list.Elements()))
	if diags := list.ElementsAs(context.Background(), &items, false); diags.HasError() {
		t.Fatalf("decoding clusters: %v", diags)
	}
	return items
}

// hsmClusterStubItemJSON builds one GetCluster body around the cluster part.
func hsmClusterStubItemJSON(cluster string) string {
	return `{"RequestId":"mock","Cluster":` + cluster + `}`
}

// TestUnitHsmClustersReadWalksPagesFiltersAndProjects merges the pages,
// applies the ids filter, skips a cluster that disappeared between the list
// and the read, and projects one item leniently (a malformed zones entry is
// dropped instead of failing the listing).
func TestUnitHsmClustersReadWalksPagesFiltersAndProjects(t *testing.T) {
	stub := newHsmClustersStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Clusters":[{"ClusterId":"cls-a","Status":"NEW"},{"ClusterId":"cls-b","Status":"NEW"}],"CurrentPage":1,"PageSize":2,"Total":3}`,
			"2": `{"RequestId":"mock","Clusters":[{"ClusterId":"cls-c","Status":"NEW"}],"CurrentPage":2,"PageSize":2,"Total":3}`,
		},
		map[string]string{
			"cls-a": hsmClusterStubItemJSON(`{
				"ClusterId":"cls-a",
				"ClusterName":"demo-a",
				"Status":"NEW",
				"CreateTime":1700000000000,
				"RegionId":"cn-hangzhou",
				"VpcId":"vpc-unit",
				"Whitelist":"10.0.0.1, 10.0.0.2",
				"DeviceType":"t300",
				"ClusterMode":0,
				"Size":2,
				"CertManaged":false,
				"EntityCertExpireTime":"2033-11-13",
				"KmsInstanceId":"kms-unit",
				"Zones":[{"VSwitchId":"vsw-a","ZoneId":"cn-hangzhou-a"},{"ZoneId":"cn-hangzhou-b"}],
				"Instances":[{"InstanceId":"hsm-a","NodeId":1,"Master":true}]
			}`),
			// cls-c is intentionally absent: it disappears between the list
			// and the detail read.
		})
	resp, state := hsmClustersRead(t, stub.server.URL, map[string]interface{}{
		"ids": []string{"cls-a", "cls-c"},
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}

	// The walk must reach the last page, and the ids filter must be applied
	// before the detail reads: cls-b is never read, while cls-c matches the
	// filter and is read but has disappeared (404), so it is skipped.
	pages := []string{}
	for _, form := range stub.served() {
		if form["Action"] == "ListClusters" {
			pages = append(pages, form["CurrentPage"])
		}
	}
	if strings.Join(pages, ",") != "1,2" {
		t.Fatalf("ListClusters pages = %v, want [1 2]", pages)
	}
	if stub.count("GetCluster") != 2 {
		t.Fatalf("GetCluster was called %d times, want 2 (only the filtered ids cls-a and cls-c); served=%v", stub.count("GetCluster"), stub.served())
	}

	ids := hsmStringListFromState(t, state.Ids)
	if strings.Join(ids, "|") != "cls-a" {
		t.Fatalf("state ids = %v, want [cls-a]", ids)
	}
	items := hsmClustersItems(t, state.Clusters)
	if len(items) != 1 {
		t.Fatalf("state clusters has %d items, want 1", len(items))
	}
	item := items[0]
	if item.ClusterId.ValueString() != "cls-a" || item.ClusterName.ValueString() != "demo-a" ||
		item.Status.ValueString() != "NEW" || item.CreateTime.ValueInt64() != 1700000000000 ||
		item.RegionId.ValueString() != "cn-hangzhou" || item.VpcId.ValueString() != "vpc-unit" ||
		item.DeviceType.ValueString() != "t300" || item.ClusterMode.ValueInt64() != 0 ||
		item.Size.ValueInt64() != 2 || item.KmsInstanceId.ValueString() != "kms-unit" ||
		item.EntityCertExpireTime.ValueString() != "2033-11-13" {
		t.Fatalf("projected item = %+v", item)
	}
	if item.CertManaged.IsNull() || item.CertManaged.ValueBool() {
		t.Fatalf("projected cert_managed = %v, want false", item.CertManaged)
	}
	if got := hsmStringListFromState(t, item.Whitelist); strings.Join(got, "|") != "10.0.0.1|10.0.0.2" {
		t.Fatalf("item whitelist = %v, want the split values", got)
	}
	// The malformed zones entry (no VSwitchId) is dropped, not fatal.
	zones := []hsmZoneState{}
	if diags := item.Zones.ElementsAs(context.Background(), &zones, false); diags.HasError() {
		t.Fatalf("decoding zones: %v", diags)
	}
	if len(zones) != 1 || zones[0].VSwitchId != "vsw-a" || zones[0].ZoneId != "cn-hangzhou-a" {
		t.Fatalf("item zones = %+v, want the one well-formed entry", zones)
	}
	instances := []hsmClusterInstanceState{}
	if diags := item.Instances.ElementsAs(context.Background(), &instances, false); diags.HasError() {
		t.Fatalf("decoding instances: %v", diags)
	}
	if len(instances) != 1 || instances[0].InstanceId != "hsm-a" || instances[0].NodeId != 1 || !instances[0].Master {
		t.Fatalf("item instances = %+v", instances)
	}
}

// TestUnitHsmClustersReadSortsResultsAndStableId: the items and ids are
// sorted by cluster id regardless of the page order.
func TestUnitHsmClustersReadSortsResultsAndStableId(t *testing.T) {
	stub := newHsmClustersStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Clusters":[{"ClusterId":"cls-b","Status":"NEW"},{"ClusterId":"cls-a","Status":"NEW"}],"CurrentPage":1,"PageSize":2,"Total":2}`,
		},
		map[string]string{
			"cls-a": hsmClusterStubItemJSON(`{"ClusterId":"cls-a","ClusterName":"demo-a","Status":"NEW"}`),
			"cls-b": hsmClusterStubItemJSON(`{"ClusterId":"cls-b","ClusterName":"demo-b","Status":"NEW"}`),
		})
	resp, state := hsmClustersRead(t, stub.server.URL, nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	ids := hsmStringListFromState(t, state.Ids)
	if strings.Join(ids, "|") != "cls-a|cls-b" {
		t.Fatalf("state ids = %v, want sorted [cls-a cls-b]", ids)
	}
	items := hsmClustersItems(t, state.Clusters)
	if len(items) != 2 || items[0].ClusterId.ValueString() != "cls-a" || items[1].ClusterId.ValueString() != "cls-b" {
		t.Fatalf("state clusters = %+v, want sorted by cluster_id", items)
	}
	if state.Id.ValueString() == "" {
		t.Fatalf("state id must be set")
	}
}

// TestUnitHsmClustersReadEmptyCollection: an empty listing is a valid empty
// result, not an error.
func TestUnitHsmClustersReadEmptyCollection(t *testing.T) {
	stub := newHsmClustersStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Clusters":[],"CurrentPage":1,"PageSize":100,"Total":0}`,
		},
		map[string]string{})
	resp, state := hsmClustersRead(t, stub.server.URL, nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if len(state.Ids.Elements()) != 0 || len(state.Clusters.Elements()) != 0 {
		t.Fatalf("an empty listing must produce empty lists")
	}
}

// TestUnitHsmClustersReadRejectsPageEchoMismatch: the response page must echo
// the requested page, otherwise the walk stops with an error.
func TestUnitHsmClustersReadRejectsPageEchoMismatch(t *testing.T) {
	stub := newHsmClustersStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Clusters":[{"ClusterId":"cls-a","Status":"NEW"}],"CurrentPage":1,"PageSize":100,"Total":2}`,
			"2": `{"RequestId":"mock","Clusters":[{"ClusterId":"cls-b","Status":"NEW"}],"CurrentPage":3,"PageSize":100,"Total":2}`,
		},
		map[string]string{
			"cls-a": hsmClusterStubItemJSON(`{"ClusterId":"cls-a","Status":"NEW"}`),
		})
	resp, _ := hsmClustersRead(t, stub.server.URL, nil)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the page echo mismatch must surface a diagnostic")
	}
}

// TestUnitHsmClustersReadRejectsShrinkingTotal: a total that shrinks below
// the rows already seen is inconsistent and must stop the walk with an error.
func TestUnitHsmClustersReadRejectsShrinkingTotal(t *testing.T) {
	stub := newHsmClustersStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","Clusters":[{"ClusterId":"cls-a","Status":"NEW"},{"ClusterId":"cls-b","Status":"NEW"}],"CurrentPage":1,"PageSize":2,"Total":3}`,
			"2": `{"RequestId":"mock","Clusters":[{"ClusterId":"cls-c","Status":"NEW"}],"CurrentPage":2,"PageSize":2,"Total":2}`,
		},
		map[string]string{})
	resp, _ := hsmClustersRead(t, stub.server.URL, nil)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the shrinking total must surface a diagnostic")
	}
}

// TestUnitHsmClustersReadRejectsMissingCollection: a response without the
// Clusters collection is malformed.
func TestUnitHsmClustersReadRejectsMissingCollection(t *testing.T) {
	stub := newHsmClustersStubServer(t,
		map[string]string{
			"1": `{"RequestId":"mock","CurrentPage":1,"PageSize":100,"Total":0}`,
		},
		map[string]string{})
	resp, _ := hsmClustersRead(t, stub.server.URL, nil)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the missing collection must surface a diagnostic")
	}
}

// TestAccAliCloudHsmClusters_basic reads the real listing of the account.
// The list call is free and returns an empty collection for an account
// without clusters, so the test runs deterministically on any account.
func TestAccAliCloudHsmClusters_basic(t *testing.T) {
	dataId := "data.alicloud_hsm_clusters.default"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `data "alicloud_hsm_clusters" "default" {}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataId, "id"),
					resource.TestCheckResourceAttrSet(dataId, "clusters.#"),
					resource.TestCheckResourceAttrSet(dataId, "ids.#"),
				),
			},
			{
				Config: `data "alicloud_hsm_clusters" "default" {
  ids = ["cls-nonexistent-tf-test"]
}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "clusters.#", "0"),
					resource.TestCheckResourceAttr(dataId, "ids.#", "0"),
				),
			},
		},
	})
}
