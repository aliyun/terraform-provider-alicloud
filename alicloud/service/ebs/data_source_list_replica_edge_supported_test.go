package ebs_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	ebs "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ebs"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const listReplicaEdgeSupportedDataSourceId = "data.alicloud_ebs_list_replica_edge_supported.default"

func TestAccAliCloudEbsListReplicaEdgeSupportedDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.EBSSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccEbsListReplicaEdgeSupportedConfig("data.alicloud_regions.current.regions.0.id", "data.alicloud_zones.default.zones.0.id"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(listReplicaEdgeSupportedDataSourceId, "id"),
					resource.TestCheckResourceAttrPair(listReplicaEdgeSupportedDataSourceId, "region_id", "data.alicloud_regions.current", "regions.0.id"),
					resource.TestCheckResourceAttrPair(listReplicaEdgeSupportedDataSourceId, "zone_id", "data.alicloud_zones.default", "zones.0.id"),
					resource.TestCheckResourceAttrWith(listReplicaEdgeSupportedDataSourceId, "supported_regions.#", checkNonZeroCount),
					resource.TestCheckResourceAttrSet(listReplicaEdgeSupportedDataSourceId, "supported_regions.0.region_id"),
					resource.TestCheckResourceAttrWith(listReplicaEdgeSupportedDataSourceId, "supported_regions.0.zones.#", checkNonZeroCount),
					resource.TestCheckResourceAttrSet(listReplicaEdgeSupportedDataSourceId, "supported_regions.0.zones.0.zone_id"),
					resource.TestCheckResourceAttrWith(listReplicaEdgeSupportedDataSourceId, "supported_regions.0.zones.0.support_rtc", checkBooleanString),
				),
			},
			{
				Config: testAccEbsListReplicaEdgeSupportedConfig("data.alicloud_regions.current.regions.0.id", "\"${data.alicloud_regions.current.regions.0.id}-zz\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(listReplicaEdgeSupportedDataSourceId, "id"),
					resource.TestCheckResourceAttr(listReplicaEdgeSupportedDataSourceId, "supported_regions.#", "0"),
				),
			},
			{
				Config:      testAccEbsListReplicaEdgeSupportedConfig("\"cn-hangzhou-zz\"", "\"cn-hangzhou-h\""),
				ExpectError: regexp.MustCompile("region must match the provider region"),
			},
		},
	})
}

func checkNonZeroCount(value string) error {
	if value == "" || value == "0" {
		return fmt.Errorf("expected a non-zero count, got %q", value)
	}
	return nil
}

func checkBooleanString(value string) error {
	if value != "true" && value != "false" {
		return fmt.Errorf("expected true or false, got %q", value)
	}
	return nil
}

func testAccEbsListReplicaEdgeSupportedConfig(regionExpr, zoneExpr string) string {
	return fmt.Sprintf(`
data "alicloud_regions" "current" {
  current = true
}

data "alicloud_zones" "default" {
}

data "alicloud_ebs_list_replica_edge_supported" "default" {
  region_id = %s
  zone_id   = %s
}
`, regionExpr, zoneExpr)
}

type ebsReplicaEdgeRequest struct {
	action   string
	regionId string
	azone    string
}

type ebsReplicaEdgeRequests struct {
	mu       sync.Mutex
	requests []ebsReplicaEdgeRequest
}

func (r *ebsReplicaEdgeRequests) add(action, regionId, azone string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, ebsReplicaEdgeRequest{action: action, regionId: regionId, azone: azone})
}

func newEbsReplicaEdgeUnitClient(t *testing.T, handler http.HandlerFunc) (*tfclient.AliyunClient, *ebsReplicaEdgeRequests) {
	t.Helper()
	requests := &ebsReplicaEdgeRequests{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		requests.add(q.Get("Action"), q.Get("RegionId"), q.Get("Azone"))
		handler(w, r)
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
	endpoints.Store("ebs", endpoint)
	return client, requests
}

func newEbsReplicaEdgeUnitDataSource(t *testing.T, client *tfclient.AliyunClient) (datasource.DataSource, dsschema.Schema, tftypes.Object) {
	t.Helper()
	d := ebs.NewListReplicaEdgeSupportedDataSource()
	configurable, ok := d.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not implement datasource.DataSourceWithConfigure")
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &configureResp)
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

func ebsReplicaEdgeUnitConfigValue(objType tftypes.Object, regionId, zoneId string) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["region_id"] = tftypes.NewValue(tftypes.String, regionId)
	values["zone_id"] = tftypes.NewValue(tftypes.String, zoneId)
	values["timeouts"] = tftypes.NewValue(objType.AttributeTypes["timeouts"], map[string]tftypes.Value{
		"read": tftypes.NewValue(tftypes.String, "2m"),
	})
	return tftypes.NewValue(objType, values)
}

func ebsReplicaEdgeUnitRead(t *testing.T, d datasource.DataSource, schema dsschema.Schema, configValue tftypes.Value) *datasource.ReadResponse {
	t.Helper()
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: configValue}}
	d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: configValue}}, resp)
	return resp
}

func ebsReplicaEdgeUnitStateList(t *testing.T, state tfsdk.State, name string) types.List {
	t.Helper()
	var v types.List
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return v
}

func TestUnitEbsReplicaEdgeSupportedMappingAndOrdering(t *testing.T) {
	client, requests := newEbsReplicaEdgeUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"SupportedRegions":[
			{"RegionId":"cn-qingdao","Zones":[{"ZoneId":"cn-qingdao-c","SupportRtc":true},{"ZoneId":"cn-qingdao-b","SupportRtc":false}]},
			{"RegionId":"cn-beijing","Zones":[{"ZoneId":"cn-beijing-b","SupportRtc":true},{"ZoneId":"cn-beijing-a","SupportRtc":false}]}
		],"RequestId":"unit-req"}`))
	})
	d, schema, objType := newEbsReplicaEdgeUnitDataSource(t, client)
	resp := ebsReplicaEdgeUnitRead(t, d, schema, ebsReplicaEdgeUnitConfigValue(objType, "cn-hangzhou", "cn-hangzhou-h"))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}

	if len(requests.requests) != 1 {
		t.Fatalf("expected exactly one ListReplicaEdgeSupported request, got %d", len(requests.requests))
	}
	request := requests.requests[0]
	if request.action != "ListReplicaEdgeSupported" || request.regionId != "cn-hangzhou" || request.azone != "cn-hangzhou-h" {
		t.Fatalf("unexpected API request: %+v", request)
	}

	regions := ebsReplicaEdgeUnitStateList(t, resp.State, "supported_regions")
	if len(regions.Elements()) != 2 {
		t.Fatalf("supported_regions len = %d, want 2", len(regions.Elements()))
	}

	first := regions.Elements()[0].(types.Object)
	if got := first.Attributes()["region_id"].(types.String).ValueString(); got != "cn-beijing" {
		t.Fatalf("first region_id = %q, want cn-beijing", got)
	}
	firstZones := first.Attributes()["zones"].(types.List).Elements()
	if len(firstZones) != 2 {
		t.Fatalf("first zones len = %d, want 2", len(firstZones))
	}
	zoneA := firstZones[0].(types.Object)
	if got := zoneA.Attributes()["zone_id"].(types.String).ValueString(); got != "cn-beijing-a" {
		t.Fatalf("first zone_id = %q, want cn-beijing-a", got)
	}
	if got := zoneA.Attributes()["support_rtc"].(types.Bool).ValueBool(); got {
		t.Fatal("first support_rtc = true, want false")
	}
	zoneB := firstZones[1].(types.Object)
	if got := zoneB.Attributes()["zone_id"].(types.String).ValueString(); got != "cn-beijing-b" {
		t.Fatalf("second zone_id = %q, want cn-beijing-b", got)
	}
	if got := zoneB.Attributes()["support_rtc"].(types.Bool).ValueBool(); !got {
		t.Fatal("second support_rtc = false, want true")
	}

	second := regions.Elements()[1].(types.Object)
	if got := second.Attributes()["region_id"].(types.String).ValueString(); got != "cn-qingdao" {
		t.Fatalf("second region_id = %q, want cn-qingdao", got)
	}
	secondZones := second.Attributes()["zones"].(types.List).Elements()
	if len(secondZones) != 2 {
		t.Fatalf("second zones len = %d, want 2", len(secondZones))
	}
	qingdaoB := secondZones[0].(types.Object)
	if got := qingdaoB.Attributes()["zone_id"].(types.String).ValueString(); got != "cn-qingdao-b" {
		t.Fatalf("qingdao zone_id[0] = %q, want cn-qingdao-b", got)
	}
	if got := qingdaoB.Attributes()["support_rtc"].(types.Bool).ValueBool(); got {
		t.Fatal("qingdao support_rtc[0] = true, want false")
	}
	qingdaoC := secondZones[1].(types.Object)
	if got := qingdaoC.Attributes()["zone_id"].(types.String).ValueString(); got != "cn-qingdao-c" {
		t.Fatalf("qingdao zone_id[1] = %q, want cn-qingdao-c", got)
	}
	if got := qingdaoC.Attributes()["support_rtc"].(types.Bool).ValueBool(); !got {
		t.Fatal("qingdao support_rtc[1] = false, want true")
	}
}

func TestUnitEbsReplicaEdgeSupportedResponseBoundaries(t *testing.T) {
	client, _ := newEbsReplicaEdgeUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("Azone") {
		case "cn-hangzhou-empty":
			_, _ = w.Write([]byte(`{"SupportedRegions":[]}`))
		case "cn-hangzhou-missing":
			_, _ = w.Write([]byte(`{"RequestId":"unit-req"}`))
		case "cn-hangzhou-badzones":
			_, _ = w.Write([]byte(`{"SupportedRegions":[{"RegionId":"cn-beijing","Zones":"not-a-list"}]}`))
		case "cn-hangzhou-nullrtc":
			_, _ = w.Write([]byte(`{"SupportedRegions":[{"RegionId":"cn-huhehaote","Zones":[{"ZoneId":"cn-huhehaote-a"}]}]}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":"InvalidParameter","message":"unexpected zone"}`))
		}
	})
	d, schema, objType := newEbsReplicaEdgeUnitDataSource(t, client)

	t.Run("emptySupportedRegions", func(t *testing.T) {
		resp := ebsReplicaEdgeUnitRead(t, d, schema, ebsReplicaEdgeUnitConfigValue(objType, "cn-hangzhou", "cn-hangzhou-empty"))
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read failed: %v", resp.Diagnostics)
		}
		regions := ebsReplicaEdgeUnitStateList(t, resp.State, "supported_regions")
		if got := len(regions.Elements()); got != 0 {
			t.Fatalf("supported_regions len = %d, want 0", got)
		}
	})

	t.Run("missingSupportedRegions", func(t *testing.T) {
		resp := ebsReplicaEdgeUnitRead(t, d, schema, ebsReplicaEdgeUnitConfigValue(objType, "cn-hangzhou", "cn-hangzhou-missing"))
		if !resp.Diagnostics.HasError() {
			t.Fatal("missing SupportedRegions payload must error instead of returning an empty list")
		}
	})

	t.Run("zonesNotAList", func(t *testing.T) {
		resp := ebsReplicaEdgeUnitRead(t, d, schema, ebsReplicaEdgeUnitConfigValue(objType, "cn-hangzhou", "cn-hangzhou-badzones"))
		if !resp.Diagnostics.HasError() {
			t.Fatal("a non-list Zones payload must error")
		}
	})

	t.Run("missingSupportRtc", func(t *testing.T) {
		resp := ebsReplicaEdgeUnitRead(t, d, schema, ebsReplicaEdgeUnitConfigValue(objType, "cn-hangzhou", "cn-hangzhou-nullrtc"))
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read failed: %v", resp.Diagnostics)
		}
		regions := ebsReplicaEdgeUnitStateList(t, resp.State, "supported_regions")
		if len(regions.Elements()) != 1 {
			t.Fatalf("supported_regions len = %d, want 1", len(regions.Elements()))
		}
		zone := regions.Elements()[0].(types.Object).Attributes()["zones"].(types.List).Elements()[0].(types.Object)
		if got := zone.Attributes()["zone_id"].(types.String).ValueString(); got != "cn-huhehaote-a" {
			t.Fatalf("zone_id = %q, want cn-huhehaote-a", got)
		}
		if rtc := zone.Attributes()["support_rtc"]; !rtc.IsNull() {
			t.Fatalf("support_rtc = %v, want null when the API omits the field", rtc)
		}
	})
}
