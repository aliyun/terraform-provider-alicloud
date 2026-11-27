package rds_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Temporary diagnostic probes for the ACC-framework failure where
// data.alicloud_vpcs.default.ids comes back empty inside terraform-plugin-test
// runs while the same account returns three default-NODELETING VPCs through
// the plain terraform plan path. These probes are not acceptance coverage and
// are removed once the root cause is resolved.

// TestAccDebugVpcsDataSourceSolo is the minimal framework reproduction of the
// failing read. It splits the read into the two discriminating halves: an
// unfiltered read (does the framework provider see ANY VPC at all?) and the
// same name_regex read that fails, so names.# reveals whether the objects come
// back but lose their name during filtering.
func TestAccDebugVpcsDataSourceSolo(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_vpcs" "all" {
}

output "all_count" {
  value = length(data.alicloud_vpcs.all.ids)
}

output "all_names" {
  value = data.alicloud_vpcs.all.names
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_vpcs.all", "ids.#", "187"),
					resource.TestCheckResourceAttr("data.alicloud_vpcs.all", "names.#", "187"),
				),
			},
			{
				Config: `
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

output "ids" {
  value = data.alicloud_vpcs.default.ids
}

output "names" {
  value = data.alicloud_vpcs.default.names
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_vpcs.default", "ids.#", "3"),
					resource.TestCheckResourceAttr("data.alicloud_vpcs.default", "names.#", "3"),
				),
			},
		},
	})
}

// TestAccDebugVpcsRawClientProbe dumps what the framework-configured provider
// client itself sees. The raw client can only be reached once the harness has
// configured the shared SDKv2 provider instance, so the probe body runs as the
// Check of a trivial read step: identity (GetCallerIdentity), the raw
// DescribeVpcs first page (unfiltered and name-filtered) straight through the
// same client, and the raw state of the read data source for cross-checking.
func TestAccDebugVpcsRawClientProbe(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

output "ids" {
  value = data.alicloud_vpcs.default.ids
}
`,
				Check: func(s *terraform.State) error {
					client := acctest.Provider.Meta().(*connectivity.AliyunClient)
					t.Logf("[PROBE] RegionId=%q SourceIp=%q", client.RegionId, client.SourceIp)
					rs, ok := s.RootModule().Resources["data.alicloud_vpcs.default"]
					if !ok {
						t.Logf("[PROBE] data.alicloud_vpcs.default not in state")
					} else {
						t.Logf("[PROBE] state id=%q ids=%v", rs.Primary.ID, rs.Primary.Attributes["ids.#"])
					}

					if resp, err := client.RpcPost("Sts", "2015-04-01", "GetCallerIdentity", nil, map[string]interface{}{}, true); err != nil {
						t.Logf("[PROBE] GetCallerIdentity error: %s", err)
					} else {
						raw, _ := json.Marshal(resp)
						t.Logf("[PROBE] GetCallerIdentity: %s", raw)
					}

					request := map[string]interface{}{
						"RegionId":   client.RegionId,
						"PageSize":   50,
						"PageNumber": 1,
					}
					resp, err := client.RpcPost("Vpc", "2016-04-28", "DescribeVpcs", nil, request, true)
					if err != nil {
						t.Fatalf("[PROBE] DescribeVpcs unfiltered error: %s", err)
					}
					vpcsObj, _ := resp["Vpcs"].(map[string]interface{})
					items, _ := vpcsObj["Vpc"].([]interface{})
					t.Logf("[PROBE] DescribeVpcs unfiltered page1 count=%d", len(items))
					matched := 0
					for i, v := range items {
						item, _ := v.(map[string]interface{})
						if fmt.Sprint(item["VpcName"]) == "default-NODELETING" {
							matched++
						}
						if i < 3 {
							t.Logf("[PROBE] vpc[%d] id=%v name=%v", i, item["VpcId"], item["VpcName"])
						}
					}
					t.Logf("[PROBE] default-NODELETING matches in page1=%d", matched)

					filtered := map[string]interface{}{
						"RegionId":   client.RegionId,
						"PageSize":   50,
						"PageNumber": 1,
						"VpcName":    "default-NODELETING",
					}
					resp2, err2 := client.RpcPost("Vpc", "2016-04-28", "DescribeVpcs", nil, filtered, true)
					if err2 != nil {
						t.Logf("[PROBE] DescribeVpcs VpcName-filtered error: %s", err2)
					} else {
						vpcsObj2, _ := resp2["Vpcs"].(map[string]interface{})
						items2, _ := vpcsObj2["Vpc"].([]interface{})
						t.Logf("[PROBE] DescribeVpcs VpcName-filtered count=%d", len(items2))
					}
					return nil
				},
			},
		},
	})
}

// TestAccDebugSgrRuleDependenceSolo runs the whole data-source dependence of
// the security group rule tests (db_zones, db_instance_classes, vpcs,
// vswitches) without any managed resource, the way the plain terraform plan
// probe does, but through the terraform-plugin-test framework.
func TestAccDebugSgrRuleDependenceSolo(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_db_zones" "default" {
  engine                   = "SQLServer"
  engine_version           = "2017_std_ha"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
  zone_id                  = data.alicloud_db_zones.default.zones.0.id
  engine                   = "SQLServer"
  engine_version           = "2017_std_ha"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
  db_instance_class        = "mssql.x4.medium.s2"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

output "vpc_ids" {
  value = data.alicloud_vpcs.default.ids
}

output "vswitch_ids" {
  value = data.alicloud_vswitches.default.ids
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_vpcs.default", "ids.#", "3"),
					resource.TestCheckResourceAttr("data.alicloud_db_zones.default", "zones.#", "1"),
				),
			},
		},
	})
}
