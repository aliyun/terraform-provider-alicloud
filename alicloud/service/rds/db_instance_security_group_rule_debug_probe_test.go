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
// data.alicloud_vpcs.default.ids came back empty inside terraform-plugin-test
// runs. Root cause is identified: the ACC runner account differs from the
// plain terraform account and only the latter carries the
// default-NODELETING-named VPCs the old bootstrap matched. These probes now
// observe the fixed default-VPC bootstrap on the ACC account. They are not
// acceptance coverage and are removed once the real tests pass.

// TestAccDebugVpcsDataSourceSolo logs how the is_default query and the
// single-page fallback query behave on the runner account.
func TestAccDebugVpcsDataSourceSolo(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_vpcs" "default" {
	is_default = true
}

data "alicloud_vpcs" "any" {
	page_number = 1
	page_size = 10
}

output "default_ids" {
	value = data.alicloud_vpcs.default.ids
}

output "default_cidrs" {
	value = [for v in data.alicloud_vpcs.default.vpcs : v.cidr_block]
}

output "any_ids" {
	value = data.alicloud_vpcs.any.ids
}
`,
				Check: func(s *terraform.State) error {
					for _, key := range []string{"data.alicloud_vpcs.default", "data.alicloud_vpcs.any"} {
						rs, ok := s.RootModule().Resources[key]
						if !ok {
							t.Logf("[PROBE] %s not in state", key)
							continue
						}
						t.Logf("[PROBE] %s id=%q ids=%q cidr0=%q", key, rs.Primary.ID, rs.Primary.Attributes["ids.#"], rs.Primary.Attributes["vpcs.0.cidr_block"])
					}
					return nil
				},
			},
		},
	})
}

// TestAccDebugVpcsRawClientProbe dumps what the framework-configured provider
// client itself sees, including the IsDefault-filtered page, straight through
// the same client the data source uses.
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
	is_default = true
}

output "ids" {
	value = data.alicloud_vpcs.default.ids
}
`,
				Check: func(s *terraform.State) error {
					client := acctest.Provider.Meta().(*connectivity.AliyunClient)
					t.Logf("[PROBE] RegionId=%q SourceIp=%q", client.RegionId, client.SourceIp)

					if resp, err := client.RpcPost("Sts", "2015-04-01", "GetCallerIdentity", nil, map[string]interface{}{}, true); err != nil {
						t.Logf("[PROBE] GetCallerIdentity error: %s", err)
					} else {
						raw, _ := json.Marshal(resp)
						t.Logf("[PROBE] GetCallerIdentity: %s", raw)
					}

					for _, filter := range []map[string]interface{}{
						{
							"RegionId":   client.RegionId,
							"PageSize":   50,
							"PageNumber": 1,
						},
						{
							"RegionId":   client.RegionId,
							"PageSize":   50,
							"PageNumber": 1,
							"IsDefault":  true,
						},
					} {
						resp, err := client.RpcPost("Vpc", "2016-04-28", "DescribeVpcs", nil, filter, true)
						if err != nil {
							t.Logf("[PROBE] DescribeVpcs %+v error: %s", filter, err)
							continue
						}
						vpcsObj, _ := resp["Vpcs"].(map[string]interface{})
						items, _ := vpcsObj["Vpc"].([]interface{})
						ids := make([]string, 0, len(items))
						for _, v := range items {
							item, _ := v.(map[string]interface{})
							ids = append(ids, fmt.Sprintf("%v/%v", item["VpcId"], item["VpcName"]))
						}
						t.Logf("[PROBE] DescribeVpcs IsDefault=%v count=%d %v", filter["IsDefault"], len(items), ids)
					}
					return nil
				},
			},
		},
	})
}

// TestAccDebugSgrRuleDependenceSolo runs the whole data-source dependence of
// the security group rule tests with the fixed default-VPC bootstrap, without
// any managed resource.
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
	is_default = true
}

data "alicloud_vpcs" "any" {
	page_number = 1
	page_size = 10
}

locals {
	vpc_id = try(data.alicloud_vpcs.default.ids[0], data.alicloud_vpcs.any.ids[0])
}

data "alicloud_vswitches" "default" {
	vpc_id  = local.vpc_id
	zone_id = data.alicloud_db_zones.default.zones.0.id
}

output "vpc_id" {
	value = local.vpc_id
}

output "vswitch_ids" {
	value = data.alicloud_vswitches.default.ids
}
`,
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources["data.alicloud_vswitches.default"]
					if !ok {
						t.Logf("[PROBE] vswitches data source not in state")
					} else {
						t.Logf("[PROBE] vswitches ids=%q", rs.Primary.Attributes["ids.#"])
					}
					return nil
				},
			},
		},
	})
}
