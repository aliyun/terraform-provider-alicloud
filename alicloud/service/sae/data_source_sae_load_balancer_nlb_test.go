package sae_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sae"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudSAELoadBalancerNlbDataSource_basic(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.NLBSupportRegions)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tfaccds%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.NLBSupportRegions)
			acctest.PreCheckWithRegions(t, true, connectivity.SaeSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSaeLoadBalancerNlbDestroy,
		Steps: []resource.TestStep{
			{
				// The application does not exist, so the query must report the documented NotFound
				// instead of returning an empty or unrelated result.
				Config: `
data "alicloud_sae_load_balancer_nlb" "default" {
  app_id = "00000000-0000-0000-0000-000000000000"
}
`,
				ExpectError: regexp.MustCompile(`does not exist`),
			},
			{
				// The application exists but no NLB instance is bound to it yet, so the
				// documented result is an empty instance list, not an error.
				Config: AlicloudSAELoadBalancerNlbBasicDependence0(name) + `
data "alicloud_sae_load_balancer_nlb" "default" {
  app_id = alicloud_sae_application.default.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.#", "0"),
				),
			},
			{
				Config: AlicloudSAELoadBalancerNlbBasicDependence0(name) + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8080
        protocol    = "TCP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.#", "1"),
					resource.TestCheckResourceAttrPair(saeLoadBalancerNlbDataSourceId, "id", "alicloud_sae_application.default", "id"),
					resource.TestCheckResourceAttrPair(saeLoadBalancerNlbDataSourceId, "instances.0.nlb_id", "alicloud_nlb_load_balancer.default", "id"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbDataSourceId, "instances.0.dns_name"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbDataSourceId, "instances.0.created_by_sae"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "TCP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.port", "80"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.target_port", "8080"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				Config: AlicloudSAELoadBalancerNlbBasicDependence0(name) + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8080
        protocol    = "TCP"
        cert_ids    = ""
      },
    ]`) + `
resource "alicloud_nlb_load_balancer" "second" {
  load_balancer_name = "${var.name}-second"
  address_type       = "Intranet"
  vpc_id             = data.alicloud_vpcs.default.ids[0]

  zone_mappings {
    vswitch_id = data.alicloud_vswitches.default_0.ids[0]
    zone_id    = data.alicloud_nlb_zones.default.zones.0.id
  }

  zone_mappings {
    vswitch_id = data.alicloud_vswitches.default_1.ids[0]
    zone_id    = data.alicloud_nlb_zones.default.zones.1.id
  }
}

resource "alicloud_sae_load_balancer_nlb" "second" {
  app_id       = alicloud_sae_application.default.id
  nlb_id       = alicloud_nlb_load_balancer.second.id
  address_type = "Intranet"

  zone_mappings = [
    {
      vswitch_id = data.alicloud_vswitches.default_0.ids[0]
      zone_id    = data.alicloud_nlb_zones.default.zones.0.id
    },
    {
      vswitch_id = data.alicloud_vswitches.default_1.ids[0]
      zone_id    = data.alicloud_nlb_zones.default.zones.1.id
    },
  ]

  listeners = [
    {
      port        = 81
      target_port = 8081
      protocol    = "TCP"
      cert_ids    = ""
    },
  ]
}

data "alicloud_sae_load_balancer_nlb" "multiple" {
  app_id = alicloud_sae_application.default.id
  depends_on = [
    alicloud_sae_load_balancer_nlb.default,
    alicloud_sae_load_balancer_nlb.second,
  ]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_sae_load_balancer_nlb.multiple", "instances.#", "2"),
					testAccCheckSaeLoadBalancerNlbInstanceIds("data.alicloud_sae_load_balancer_nlb.multiple", "alicloud_sae_load_balancer_nlb.default", "alicloud_sae_load_balancer_nlb.second"),
				),
			},
			{
				ResourceName:      "alicloud_sae_load_balancer_nlb.second",
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId("alicloud_sae_load_balancer_nlb.second"),
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckSaeLoadBalancerNlbInstanceIds(dataSourceName string, expectedResources ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		root := s.RootModule()
		dataSource, ok := root.Resources[dataSourceName]
		if !ok || dataSource.Primary == nil {
			return fmt.Errorf("data source %s is missing from the test state", dataSourceName)
		}
		if actual := dataSource.Primary.Attributes["instances.#"]; actual != fmt.Sprintf("%d", len(expectedResources)) {
			return fmt.Errorf("%s instances.# = %q, want %d", dataSourceName, actual, len(expectedResources))
		}
		expected := make(map[string]bool, len(expectedResources))
		for _, resourceName := range expectedResources {
			binding, ok := root.Resources[resourceName]
			if !ok || binding.Primary == nil || binding.Primary.ID == "" {
				return fmt.Errorf("expected NLB resource %s is missing from the test state", resourceName)
			}
			nlbId := binding.Primary.Attributes["nlb_id"]
			if nlbId == "" {
				return fmt.Errorf("expected NLB resource %s has an empty nlb_id", resourceName)
			}
			expected[nlbId] = true
		}
		for index := range expectedResources {
			id := dataSource.Primary.Attributes[fmt.Sprintf("instances.%d.nlb_id", index)]
			if !expected[id] {
				return fmt.Errorf("%s instances.%d.nlb_id = %q, want one of %v", dataSourceName, index, id, expected)
			}
			delete(expected, id)
		}
		if len(expected) != 0 {
			return fmt.Errorf("%s did not return all expected NLB IDs: %v", dataSourceName, expected)
		}
		return nil
	}
}

type saeLoadBalancerNlbUnitDataSourceListener struct {
	Protocol   types.String `tfsdk:"protocol"`
	Port       types.Int64  `tfsdk:"port"`
	Status     types.String `tfsdk:"status"`
	TargetPort types.Int64  `tfsdk:"target_port"`
	CertIds    types.String `tfsdk:"cert_ids"`
}

type saeLoadBalancerNlbUnitDataSourceInstance struct {
	NlbId        types.String                               `tfsdk:"nlb_id"`
	DnsName      types.String                               `tfsdk:"dns_name"`
	CreatedBySae types.Bool                                 `tfsdk:"created_by_sae"`
	Listeners    []saeLoadBalancerNlbUnitDataSourceListener `tfsdk:"listeners"`
}

func saeLoadBalancerNlbUnitReadDataSource(t *testing.T, body interface{}) (datasource.ReadResponse, *saeLoadBalancerNlbRequestRecorder) {
	t.Helper()
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		return http.StatusOK, body
	})
	d := sae.NewLoadBalancerNlbDataSource()
	configurable, ok := d.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", d)
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building data source schema: %v", schemaResp.Diagnostics)
	}
	var resourceSchema dsschema.Schema = schemaResp.Schema
	objectType, ok := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("data source schema type is %T", resourceSchema.Type().TerraformType(context.Background()))
	}
	config := tfsdk.Config{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, map[string]tftypes.Value{
		"app_id": tftypes.NewValue(tftypes.String, "app-test"),
	})}
	resp := datasource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	d.Read(context.Background(), datasource.ReadRequest{Config: config}, &resp)
	return resp, recorder
}

func saeLoadBalancerNlbUnitDataSourceInstances(t *testing.T, resp *datasource.ReadResponse) []saeLoadBalancerNlbUnitDataSourceInstance {
	t.Helper()
	var instances []saeLoadBalancerNlbUnitDataSourceInstance
	resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("instances"), &instances)...)
	if resp.Diagnostics.HasError() {
		t.Fatalf("decoding instances: %v", resp.Diagnostics)
	}
	return instances
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbDataSourceResponseValidation(t *testing.T) {
	for _, test := range []struct {
		name      string
		listeners interface{}
	}{
		{name: "missing listeners", listeners: nil},
		{name: "null listeners", listeners: nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			instance := map[string]interface{}{"DnsName": "nlb-test.example.com", "CreatedBySae": false}
			if test.name == "null listeners" {
				instance["Listeners"] = test.listeners
			}
			resp, _ := saeLoadBalancerNlbUnitReadDataSource(t, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance}))
			if resp.Diagnostics.HasError() {
				t.Fatalf("reading empty listeners: %v", resp.Diagnostics)
			}
			instances := saeLoadBalancerNlbUnitDataSourceInstances(t, &resp)
			if len(instances) != 1 || len(instances[0].Listeners) != 0 {
				t.Fatalf("unexpected instances: %v", instances)
			}
		})
	}

	t.Run("unbinding missing target port", func(t *testing.T) {
		instance := saeLoadBalancerNlbUnitInstance(nil)
		listener := instance["Listeners"].(map[string]interface{})["TCP:80"].(map[string]interface{})
		listener["Status"] = "Unbinding"
		resp, _ := saeLoadBalancerNlbUnitReadDataSource(t, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance}))
		if resp.Diagnostics.HasError() {
			t.Fatalf("reading an Unbinding listener without TargetPort: %v", resp.Diagnostics)
		}
		instances := saeLoadBalancerNlbUnitDataSourceInstances(t, &resp)
		if len(instances) != 1 || len(instances[0].Listeners) != 0 {
			t.Fatalf("unexpected instances: %v", instances)
		}
	})

	for _, test := range []struct {
		name     string
		body     interface{}
		contains string
	}{
		{name: "malformed data", body: map[string]interface{}{"Data": "unexpected"}, contains: "$.Data"},
		{name: "malformed listeners", body: saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": map[string]interface{}{"Listeners": "unexpected"}}), contains: "Listeners"},
		{name: "malformed listener entry", body: saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": map[string]interface{}{"Listeners": map[string]interface{}{"TCP:80": "unexpected"}}}), contains: "unexpected type string"},
		{name: "missing target port", body: saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(nil)}), contains: "TargetPort"},
		{name: "malformed target port", body: saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance("not-a-number")}), contains: "TargetPort"},
		{name: "fractional target port", body: saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(0.5)}), contains: "TargetPort"},
		{name: "negative target port", body: saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(-1)}), contains: "TargetPort"},
		{name: "out of range target port", body: saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(70000)}), contains: "TargetPort"},
		{name: "overflowing target port", body: saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(1e100)}), contains: "TargetPort"},
		{name: "fractional port", body: func() interface{} {
			instance := saeLoadBalancerNlbUnitInstance(float64(8080))
			instance["Listeners"].(map[string]interface{})["TCP:80"].(map[string]interface{})["Port"] = 80.9
			return saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
		}(), contains: "Port"},
		{name: "out of range port", body: func() interface{} {
			instance := saeLoadBalancerNlbUnitInstance(float64(8080))
			instance["Listeners"].(map[string]interface{})["TCP:80"].(map[string]interface{})["Port"] = 70000
			return saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
		}(), contains: "Port"},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp, _ := saeLoadBalancerNlbUnitReadDataSource(t, test.body)
			if !resp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), test.contains) {
				t.Fatalf("unexpected data source diagnostics: %v", resp.Diagnostics)
			}
		})
	}

	t.Run("listeners are sorted and legal zero is preserved", func(t *testing.T) {
		instance := map[string]interface{}{
			"DnsName":      "nlb-test.example.com",
			"CreatedBySae": false,
			"Listeners": map[string]interface{}{
				"UDP:90":     map[string]interface{}{"Port": float64(90), "Protocol": "UDP", "Status": "Bounded", "TargetPort": float64(9090)},
				"TCPSSL:443": map[string]interface{}{"Port": float64(443), "Protocol": "TCPSSL", "Status": "Bounded", "TargetPort": float64(0), "CertIds": "cert-test"},
			},
		}
		resp, _ := saeLoadBalancerNlbUnitReadDataSource(t, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance}))
		if resp.Diagnostics.HasError() {
			t.Fatalf("reading valid listeners: %v", resp.Diagnostics)
		}
		instances := saeLoadBalancerNlbUnitDataSourceInstances(t, &resp)
		if len(instances) != 1 || len(instances[0].Listeners) != 2 {
			t.Fatalf("unexpected instances: %v", instances)
		}
		if instances[0].NlbId.ValueString() != "nlb-test" || instances[0].DnsName.ValueString() != "nlb-test.example.com" || instances[0].CreatedBySae.ValueBool() {
			t.Fatalf("unexpected instance identity: %v", instances[0])
		}
		first := instances[0].Listeners[0]
		second := instances[0].Listeners[1]
		if first.Protocol.ValueString() != "TCPSSL" || first.TargetPort.ValueInt64() != 0 || first.CertIds.ValueString() != "cert-test" || second.Protocol.ValueString() != "UDP" {
			t.Fatalf("unexpected listeners: %v", instances[0].Listeners)
		}
	})
}
