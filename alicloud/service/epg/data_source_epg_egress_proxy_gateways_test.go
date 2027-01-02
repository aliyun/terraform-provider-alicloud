package epg_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/epg"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwdataschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAliCloudEpgEgressProxyGatewaysDataSource_basic0(t *testing.T) {
	requireEpgGatewayZones(t)
	name := fmt.Sprintf("tf-testacc-epg-gwds-%d", tfacctest.RandIntRange(10000, 99999))
	firstName := name + "-a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyGatewaysDataSource(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_name", tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_name", tfjsonpath.New("gateways"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_name", tfjsonpath.New("gateways").AtSliceIndex(0).AtMapKey("egress_proxy_gateway_name"), knownvalue.StringExact(firstName)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_name", tfjsonpath.New("gateways").AtSliceIndex(0).AtMapKey("status"), knownvalue.StringExact("Active")),
					statecheck.CompareValuePairs(
						"alicloud_epg_egress_proxy_gateway.first", tfjsonpath.New("create_time"),
						"data.alicloud_epg_egress_proxy_gateways.by_name", tfjsonpath.New("gateways").AtSliceIndex(0).AtMapKey("create_time"),
						compare.ValuesSame(),
					),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_name_regex", tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_name_regex", tfjsonpath.New("gateways").AtSliceIndex(0).AtMapKey("egress_proxy_gateway_name"), knownvalue.StringExact(firstName)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_ids", tfjsonpath.New("ids"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_ids", tfjsonpath.New("gateways"), knownvalue.ListSizeExact(2)),
					statecheck.CompareValuePairs(
						"data.alicloud_epg_egress_proxy_gateways.by_ids", tfjsonpath.New("id"),
						"data.alicloud_epg_egress_proxy_gateways.by_ids_again", tfjsonpath.New("id"),
						compare.ValuesSame(),
					),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_vpc", tfjsonpath.New("ids"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_vpc", tfjsonpath.New("gateways"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_vpc_empty", tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_vpc_empty", tfjsonpath.New("gateways"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_status", tfjsonpath.New("ids"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_status", tfjsonpath.New("gateways"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_status_inactive", tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.by_status_inactive", tfjsonpath.New("gateways"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyGatewaysDataSource_noMatch0(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_epg_egress_proxy_gateways" "default" {
  name_regex = "^tf-testacc-epg-gw-no-match-never-created$"
}

data "alicloud_epg_egress_proxy_gateways" "empty_ids" {
  ids = []
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyGatewaysDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(egressProxyGatewaysDataSourceId, tfjsonpath.New("gateways"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.empty_ids", tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue("data.alicloud_epg_egress_proxy_gateways.empty_ids", tfjsonpath.New("gateways"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func testAccEpgEgressProxyGatewaysDataSource(name string) string {
	return testAccEpgEgressProxyGatewayBase(name) + fmt.Sprintf(`
resource "alicloud_vpc" "empty" {
  vpc_name   = "%s-empty"
  cidr_block = "192.168.2.0/24"
}

resource "alicloud_epg_egress_proxy_configuration" "secondary" {
  egress_proxy_configuration_name = "%s-secondary"
}

resource "alicloud_epg_egress_proxy_gateway" "first" {
  egress_proxy_gateway_name     = "%s-a"
  vpc_id                        = alicloud_vpc.default.id
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  zone_mappings = [
    {
      zone_id    = alicloud_vswitch.default.zone_id
      vswitch_id = alicloud_vswitch.default.id
    },
    {
      zone_id    = alicloud_vswitch.second.zone_id
      vswitch_id = alicloud_vswitch.second.id
    }
  ]
  listener_properties = [
    {
      port     = 8080
      protocol = "HTTP"
    }
  ]
}

resource "alicloud_epg_egress_proxy_gateway" "second" {
  egress_proxy_gateway_name     = "%s-b"
  vpc_id                        = alicloud_vpc.default.id
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.secondary.id
  zone_mappings = [
    {
      zone_id    = alicloud_vswitch.default.zone_id
      vswitch_id = alicloud_vswitch.default.id
    },
    {
      zone_id    = alicloud_vswitch.second.zone_id
      vswitch_id = alicloud_vswitch.second.id
    }
  ]
  listener_properties = [
    {
      port     = 8080
      protocol = "HTTP"
    }
  ]
}

data "alicloud_epg_egress_proxy_gateways" "by_name" {
  name       = "%s-a"
  depends_on = [alicloud_epg_egress_proxy_gateway.first, alicloud_epg_egress_proxy_gateway.second]
}

data "alicloud_epg_egress_proxy_gateways" "by_name_regex" {
  name_regex = "^%s-a$"
  depends_on = [alicloud_epg_egress_proxy_gateway.first, alicloud_epg_egress_proxy_gateway.second]
}

data "alicloud_epg_egress_proxy_gateways" "by_ids" {
  ids        = [alicloud_epg_egress_proxy_gateway.first.id, alicloud_epg_egress_proxy_gateway.second.id]
  depends_on = [alicloud_epg_egress_proxy_gateway.first, alicloud_epg_egress_proxy_gateway.second]
}

data "alicloud_epg_egress_proxy_gateways" "by_ids_again" {
  ids        = [alicloud_epg_egress_proxy_gateway.first.id, alicloud_epg_egress_proxy_gateway.second.id]
  depends_on = [alicloud_epg_egress_proxy_gateway.first, alicloud_epg_egress_proxy_gateway.second]
}

data "alicloud_epg_egress_proxy_gateways" "by_vpc" {
  vpc_id     = alicloud_vpc.default.id
  depends_on = [alicloud_epg_egress_proxy_gateway.first, alicloud_epg_egress_proxy_gateway.second]
}

data "alicloud_epg_egress_proxy_gateways" "by_vpc_empty" {
  vpc_id = alicloud_vpc.empty.id
}

data "alicloud_epg_egress_proxy_gateways" "by_status" {
  name_regex = "^%s-"
  status     = "Active"
  depends_on = [alicloud_epg_egress_proxy_gateway.first, alicloud_epg_egress_proxy_gateway.second]
}

data "alicloud_epg_egress_proxy_gateways" "by_status_inactive" {
  name_regex = "^%s-"
  status     = "Inactive"
  depends_on = [alicloud_epg_egress_proxy_gateway.first, alicloud_epg_egress_proxy_gateway.second]
}
`, name, name, name, name, name, name, name, name)
}

func epgGatewayDataSourceUnitWithClient(t *testing.T, cli *tfclient.AliyunClient) fwdatasource.DataSource {
	t.Helper()
	ds := epg.NewEgressProxyGatewaysDataSource()
	configurable, ok := ds.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", ds)
	}
	var resp fwdatasource.ConfigureResponse
	configurable.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: cli}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", resp.Diagnostics)
	}
	return ds
}

func epgGatewayDataSourceUnitSchema(t *testing.T, ds fwdatasource.DataSource) (fwdatasource.SchemaResponse, tftypes.Object) {
	t.Helper()
	var schemaResp fwdatasource.SchemaResponse
	ds.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build data source schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return schemaResp, objType
}

func epgGatewayDataSourceUnitConfig(objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func epgGatewayDataSourceUnitWriteJSON(t *testing.T, w http.ResponseWriter, payload interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("encode response: %v", err)
	}
}

func epgGatewayDataSourceUnitResponse() map[string]interface{} {
	return map[string]interface{}{
		"RequestId": "mock-request-id",
		"EgressProxyGateways": []interface{}{
			map[string]interface{}{
				"EgressProxyGatewayId":       "gw-a",
				"EgressProxyGatewayName":     "gw-a",
				"Description":                "gateway a",
				"VpcId":                      "vpc-a",
				"EgressProxyConfigurationId": "epc-a",
				"Status":                     "Active",
				"CreateTime":                 int64(1767000000000),
				"ResourceGroupId":            "rg-a",
				"Tags":                       []interface{}{},
			},
			map[string]interface{}{
				"EgressProxyGatewayId":       "gw-b",
				"EgressProxyGatewayName":     "gw-b",
				"Description":                "gateway b",
				"VpcId":                      "vpc-b",
				"EgressProxyConfigurationId": "epc-b",
				"Status":                     "Inactive",
				"CreateTime":                 int64(1767000001000),
				"ResourceGroupId":            "rg-b",
				"Tags":                       []interface{}{},
			},
		},
	}
}

func epgGatewayDataSourceUnitRead(t *testing.T, ds fwdatasource.DataSource, configValue tftypes.Value) (int, int) {
	t.Helper()
	ctx := context.Background()
	schemaResp, objType := epgGatewayDataSourceUnitSchema(t, ds)
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, nil)}}
	ds.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
	}
	var ids types.List
	if diags := resp.State.GetAttribute(ctx, path.Root("ids"), &ids); diags.HasError() {
		t.Fatalf("read state ids: %v", diags)
	}
	var gateways types.List
	if diags := resp.State.GetAttribute(ctx, path.Root("gateways"), &gateways); diags.HasError() {
		t.Fatalf("read state gateways: %v", diags)
	}
	return len(ids.Elements()), len(gateways.Elements())
}

func TestUnitEpgGatewayDataSourceEmptyStringFiltersMatchNothing(t *testing.T) {
	for _, attr := range []string{"name", "vpc_id"} {
		t.Run("empty "+attr, func(t *testing.T) {
			var requests atomic.Int32
			cli := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				epgGatewayDataSourceUnitWriteJSON(t, w, epgGatewayDataSourceUnitResponse())
			}))
			ds := epgGatewayDataSourceUnitWithClient(t, cli)
			_, objType := epgGatewayDataSourceUnitSchema(t, ds)
			config := epgGatewayDataSourceUnitConfig(objType, map[string]tftypes.Value{
				attr: tftypes.NewValue(tftypes.String, ""),
			})
			ids, gateways := epgGatewayDataSourceUnitRead(t, ds, config)
			if got := requests.Load(); got != 0 {
				t.Fatalf("ListEgressProxyGateways requests = %d, want 0 for an explicit empty %s filter", got, attr)
			}
			if ids != 0 || gateways != 0 {
				t.Fatalf("explicit empty %s filter returned ids=%d gateways=%d, want no gateways", attr, ids, gateways)
			}
		})
	}
}

func TestUnitEpgGatewayDataSourceOmittedVersusExactFilters(t *testing.T) {
	var requests atomic.Int32
	cli := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		epgGatewayDataSourceUnitWriteJSON(t, w, epgGatewayDataSourceUnitResponse())
	}))
	ds := epgGatewayDataSourceUnitWithClient(t, cli)
	_, objType := epgGatewayDataSourceUnitSchema(t, ds)
	ids, gateways := epgGatewayDataSourceUnitRead(t, ds, epgGatewayDataSourceUnitConfig(objType, map[string]tftypes.Value{}))
	if got := requests.Load(); got != 1 {
		t.Fatalf("ListEgressProxyGateways requests = %d, want 1 for omitted filters", got)
	}
	if ids != 2 || gateways != 2 {
		t.Fatalf("omitted filters returned ids=%d gateways=%d, want all gateways", ids, gateways)
	}

	var mu sync.Mutex
	var captured map[string][]string
	cli2 := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		captured = make(map[string][]string)
		for key, values := range r.Form {
			captured[key] = append([]string(nil), values...)
		}
		mu.Unlock()
		epgGatewayDataSourceUnitWriteJSON(t, w, epgGatewayDataSourceUnitResponse())
	}))
	ds2 := epgGatewayDataSourceUnitWithClient(t, cli2)
	exact := epgGatewayDataSourceUnitConfig(objType, map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, "gw-a"),
		"vpc_id": tftypes.NewValue(tftypes.String, "vpc-a"),
		"status": tftypes.NewValue(tftypes.String, "Active"),
	})
	ids2, gateways2 := epgGatewayDataSourceUnitRead(t, ds2, exact)
	mu.Lock()
	gotForm := captured
	mu.Unlock()
	if len(gotForm["EgressProxyGatewayNames.1"]) != 1 || gotForm["EgressProxyGatewayNames.1"][0] != "gw-a" ||
		len(gotForm["VpcIds.1"]) != 1 || gotForm["VpcIds.1"][0] != "vpc-a" ||
		len(gotForm["Status"]) != 1 || gotForm["Status"][0] != "Active" {
		t.Fatalf("exact filters request = %v, want EgressProxyGatewayNames.1=gw-a VpcIds.1=vpc-a Status=Active", gotForm)
	}
	if ids2 != 1 || gateways2 != 1 {
		t.Fatalf("exact filters returned ids=%d gateways=%d, want only gw-a", ids2, gateways2)
	}
}

func TestUnitEpgGatewayDataSourceStatusValidator(t *testing.T) {
	ds := epgGatewayDataSourceUnitWithClient(t, epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		epgGatewayDataSourceUnitWriteJSON(t, w, epgGatewayDataSourceUnitResponse())
	})))
	schemaResp, _ := epgGatewayDataSourceUnitSchema(t, ds)
	statusAttr, ok := schemaResp.Schema.Attributes["status"].(fwdataschema.StringAttribute)
	if !ok {
		t.Fatalf("status attribute is %T, want datasource/schema.StringAttribute", schemaResp.Schema.Attributes["status"])
	}
	for _, tt := range []struct {
		value     string
		wantError bool
	}{
		{value: "", wantError: true},
		{value: "Active", wantError: false},
		{value: "Inactive", wantError: false},
		{value: "Unknown", wantError: true},
	} {
		resp := &validator.StringResponse{}
		for _, v := range statusAttr.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("status"),
				ConfigValue: types.StringValue(tt.value),
			}, resp)
		}
		if resp.Diagnostics.HasError() != tt.wantError {
			t.Fatalf("status validator for %q error=%v, want %v (%v)", tt.value, resp.Diagnostics.HasError(), tt.wantError, resp.Diagnostics)
		}
	}
}

func TestUnitEpgGatewayDataSourceIdsChunking(t *testing.T) {
	var batchSizes []int
	cli := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		count := 0
		for key := range r.Form {
			if strings.HasPrefix(key, "EgressProxyGatewayIds.") {
				count++
			}
		}
		batchSizes = append(batchSizes, count)
		epgGatewayDataSourceUnitWriteJSON(t, w, epgGatewayDataSourceUnitResponse())
	}))
	ds := epgGatewayDataSourceUnitWithClient(t, cli)
	_, objType := epgGatewayDataSourceUnitSchema(t, ds)
	ids := make([]tftypes.Value, 0, 21)
	for i := 0; i < 21; i++ {
		ids = append(ids, tftypes.NewValue(tftypes.String, fmt.Sprintf("gw-%02d", i)))
	}
	config := epgGatewayDataSourceUnitConfig(objType, map[string]tftypes.Value{
		"ids": tftypes.NewValue(objType.AttributeTypes["ids"], ids),
	})
	_, _ = epgGatewayDataSourceUnitRead(t, ds, config)
	if len(batchSizes) != 2 || batchSizes[0] != 20 || batchSizes[1] != 1 {
		t.Fatalf("EgressProxyGatewayIds chunk sizes = %v, want [20 1]", batchSizes)
	}
}

func epgGatewayDataSourceUnitReadResponse(t *testing.T, ds fwdatasource.DataSource, configValue tftypes.Value) *fwdatasource.ReadResponse {
	t.Helper()
	schemaResp, objType := epgGatewayDataSourceUnitSchema(t, ds)
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, nil)}}
	ds.Read(context.Background(), fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue}}, resp)
	return resp
}

func TestUnitEpgGatewayDataSourceMalformedMemberTypes(t *testing.T) {
	baseResponse := func(mutate func(item map[string]interface{})) map[string]interface{} {
		item := map[string]interface{}{
			"EgressProxyGatewayId":       "gw-a",
			"EgressProxyGatewayName":     "gw-a",
			"Description":                "gateway a",
			"VpcId":                      "vpc-a",
			"EgressProxyConfigurationId": "epc-a",
			"Status":                     "Active",
			"CreateTime":                 int64(1767000000000),
			"ResourceGroupId":            "rg-a",
			"Tags":                       []interface{}{},
		}
		mutate(item)
		return map[string]interface{}{
			"RequestId":           "mock-request-id",
			"EgressProxyGateways": []interface{}{item},
		}
	}
	cases := []struct {
		name   string
		mutate func(item map[string]interface{})
		filter map[string]tftypes.Value
		want   string
	}{
		{name: "numeric name", mutate: func(item map[string]interface{}) { item["EgressProxyGatewayName"] = 123 }, want: "EgressProxyGatewayName is float64, not a string"},
		{name: "numeric status", mutate: func(item map[string]interface{}) { item["Status"] = 1 }, want: "Status is float64, not a string"},
		{name: "object description", mutate: func(item map[string]interface{}) { item["Description"] = map[string]interface{}{} }, want: "Description is map[string]interface {}, not a string"},
		{name: "tags not a list", mutate: func(item map[string]interface{}) { item["Tags"] = "bad" }, want: "Tags is string, not a list"},
		{name: "tag value not a string", mutate: func(item map[string]interface{}) {
			item["Tags"] = []interface{}{map[string]interface{}{"Key": "k", "Value": 1}}
		}, want: "Tags[0]: Value is float64, not a string"},
		{name: "create time object", mutate: func(item map[string]interface{}) { item["CreateTime"] = map[string]interface{}{} }, want: "CreateTime is map[string]interface {}, not an epoch-millisecond number or RFC3339 string"},
		{name: "numeric gateway id", mutate: func(item map[string]interface{}) { item["EgressProxyGatewayId"] = 42 }, want: "EgressProxyGatewayId is float64, not a string"},
		{
			name:   "malformed member is not silently dropped by filters",
			mutate: func(item map[string]interface{}) { item["EgressProxyGatewayName"] = 123 },
			filter: map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "gw-a")},
			want:   "EgressProxyGatewayName is float64, not a string",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			cli := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				epgGatewayDataSourceUnitWriteJSON(t, w, baseResponse(tt.mutate))
			}))
			ds := epgGatewayDataSourceUnitWithClient(t, cli)
			_, objType := epgGatewayDataSourceUnitSchema(t, ds)
			resp := epgGatewayDataSourceUnitReadResponse(t, ds, epgGatewayDataSourceUnitConfig(objType, tt.filter))
			if !resp.Diagnostics.HasError() {
				t.Fatalf("Read must return a diagnostic for %s", tt.name)
			}
			if text := fmt.Sprintf("%v", resp.Diagnostics); !strings.Contains(text, tt.want) {
				t.Fatalf("diagnostics %q do not contain %q", text, tt.want)
			}
		})
	}
}

func TestUnitEpgGatewayDataSourceTotalCountMismatchWarns(t *testing.T) {
	cli := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload := epgGatewayDataSourceUnitResponse()
		payload["TotalCount"] = 3
		epgGatewayDataSourceUnitWriteJSON(t, w, payload)
	}))
	ds := epgGatewayDataSourceUnitWithClient(t, cli)
	_, objType := epgGatewayDataSourceUnitSchema(t, ds)
	resp := epgGatewayDataSourceUnitReadResponse(t, ds, epgGatewayDataSourceUnitConfig(objType, map[string]tftypes.Value{}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read must not fail when TotalCount exceeds delivered items: %v", resp.Diagnostics)
	}
	foundWarning := false
	for _, diagnostic := range resp.Diagnostics.Warnings() {
		if strings.Contains(diagnostic.Detail(), "may be incomplete") {
			foundWarning = true
		}
	}
	if !foundWarning {
		t.Fatalf("Read must surface a completeness warning when TotalCount exceeds delivered items: %v", resp.Diagnostics)
	}
}

func TestUnitEpgGatewayDataSourceConfiguredIdsPreserveOrderAndWarnUnmatched(t *testing.T) {
	cli := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		epgGatewayDataSourceUnitWriteJSON(t, w, epgGatewayDataSourceUnitResponse())
	}))
	ds := epgGatewayDataSourceUnitWithClient(t, cli)
	_, objType := epgGatewayDataSourceUnitSchema(t, ds)
	resp := epgGatewayDataSourceUnitReadResponse(t, ds, epgGatewayDataSourceUnitConfig(objType, map[string]tftypes.Value{
		"ids": tftypes.NewValue(objType.AttributeTypes["ids"], []tftypes.Value{
			tftypes.NewValue(tftypes.String, "gw-b"),
			tftypes.NewValue(tftypes.String, "gw-a"),
			tftypes.NewValue(tftypes.String, "gw-404"),
		}),
	}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read must not fail for unknown configured ids: %v", resp.Diagnostics)
	}
	ctx := context.Background()
	var ids types.List
	if diags := resp.State.GetAttribute(ctx, path.Root("ids"), &ids); diags.HasError() {
		t.Fatalf("read state ids: %v", diags)
	}
	if len(ids.Elements()) != 2 || ids.Elements()[0].(types.String).ValueString() != "gw-b" || ids.Elements()[1].(types.String).ValueString() != "gw-a" {
		t.Fatalf("state ids = %v, want configured order [gw-b gw-a]", ids.Elements())
	}
	var gateways types.List
	if diags := resp.State.GetAttribute(ctx, path.Root("gateways"), &gateways); diags.HasError() {
		t.Fatalf("read state gateways: %v", diags)
	}
	if len(gateways.Elements()) != 2 {
		t.Fatalf("state gateways count = %d, want 2", len(gateways.Elements()))
	}
	first := gateways.Elements()[0].(types.Object).Attributes()["egress_proxy_gateway_id"].(types.String)
	if first.ValueString() != "gw-b" {
		t.Fatalf("first gateway = %q, want gw-b to follow the configured ids order", first.ValueString())
	}
	foundWarning := false
	for _, diagnostic := range resp.Diagnostics.Warnings() {
		if strings.Contains(diagnostic.Detail(), "gw-404") {
			foundWarning = true
		}
	}
	if !foundWarning {
		t.Fatalf("Read must warn about configured ids that did not match: %v", resp.Diagnostics)
	}
}

func TestUnitEpgGatewayDataSourceDuplicateGatewayUsesLatestCopy(t *testing.T) {
	page1 := map[string]interface{}{
		"RequestId":  "mock-request-id",
		"TotalCount": 2,
		"NextToken":  "page-2",
		"EgressProxyGateways": []interface{}{
			map[string]interface{}{
				"EgressProxyGatewayId":       "gw-a",
				"EgressProxyGatewayName":     "gw-old",
				"Description":                "old copy",
				"VpcId":                      "vpc-a",
				"EgressProxyConfigurationId": "epc-a",
				"Status":                     "Inactive",
				"CreateTime":                 int64(1767000000000),
				"ResourceGroupId":            "rg-a",
				"Tags":                       []interface{}{},
			},
		},
	}
	page2 := map[string]interface{}{
		"RequestId":  "mock-request-id",
		"TotalCount": 2,
		"EgressProxyGateways": []interface{}{
			map[string]interface{}{
				"EgressProxyGatewayId":       "gw-a",
				"EgressProxyGatewayName":     "gw-new",
				"Description":                "new copy",
				"VpcId":                      "vpc-a",
				"EgressProxyConfigurationId": "epc-a",
				"Status":                     "Active",
				"CreateTime":                 int64(1767000000000),
				"ResourceGroupId":            "rg-a",
				"Tags":                       []interface{}{},
			},
		},
	}
	cli := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("NextToken") == "page-2" {
			epgGatewayDataSourceUnitWriteJSON(t, w, page2)
			return
		}
		epgGatewayDataSourceUnitWriteJSON(t, w, page1)
	}))
	ds := epgGatewayDataSourceUnitWithClient(t, cli)
	_, objType := epgGatewayDataSourceUnitSchema(t, ds)
	resp := epgGatewayDataSourceUnitReadResponse(t, ds, epgGatewayDataSourceUnitConfig(objType, map[string]tftypes.Value{
		"name_regex": tftypes.NewValue(tftypes.String, "^gw-new$"),
		"status":     tftypes.NewValue(tftypes.String, "Active"),
	}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
	}
	ctx := context.Background()
	var ids types.List
	if diags := resp.State.GetAttribute(ctx, path.Root("ids"), &ids); diags.HasError() {
		t.Fatalf("read state ids: %v", diags)
	}
	if len(ids.Elements()) != 1 || ids.Elements()[0].(types.String).ValueString() != "gw-a" {
		t.Fatalf("state ids = %v, want [gw-a] matched from the latest duplicate copy", ids.Elements())
	}
	var gateways types.List
	if diags := resp.State.GetAttribute(ctx, path.Root("gateways"), &gateways); diags.HasError() {
		t.Fatalf("read state gateways: %v", diags)
	}
	if len(gateways.Elements()) != 1 {
		t.Fatalf("state gateways count = %d, want 1 deduplicated gateway", len(gateways.Elements()))
	}
	attrs := gateways.Elements()[0].(types.Object).Attributes()
	if name := attrs["egress_proxy_gateway_name"].(types.String).ValueString(); name != "gw-new" {
		t.Fatalf("gateway name = %q, want the latest copy gw-new", name)
	}
}
