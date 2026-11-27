package rds_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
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

// TestAccDebugSgrRuleEmptyDescriptionProbe creates a rule without a
// description through the raw API and dumps the Describe response, to see
// what the gateway actually returns for the description of such a rule: the
// resource's read-back matching expects the empty string back.
func TestAccDebugSgrRuleEmptyDescriptionProbe(t *testing.T) {
	name := fmt.Sprintf("tf-testAccRdsDbInstanceSgrRuleProbe%d", tfacctest.RandIntRange(10000, 999999))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: resourceRdsDbInstanceSecurityGroupRuleConfigDependence(name),
				Check: func(s *terraform.State) error {
					client := acctest.Provider.Meta().(*connectivity.AliyunClient)
					rs, ok := s.RootModule().Resources["alicloud_db_instance.default"]
					if !ok {
						return fmt.Errorf("alicloud_db_instance.default not in state")
					}
					instanceId := rs.Primary.ID

					// Two shapes of an empty description: the key omitted
					// entirely (what the resource's create does today) and
					// the key present as an empty string.
					createOmitted := map[string]interface{}{
						"RegionId":     client.RegionId,
						"DBInstanceId": instanceId,
						"PortRange":    "2383/2383",
						"IpProtocol":   "TCP",
						"SourceCidrIp": "10.0.0.1/32",
						"ClientToken":  fmt.Sprintf("jarvis-probe-omitted-%s", name),
					}
					createResp, createErr := client.RpcPost("Rds", "2014-08-15", "CreateDBInstanceSecurityGroupRule", nil, createOmitted, true)
					createJSON, _ := json.Marshal(createResp)
					t.Logf("[PROBE] create with description key omitted: err=%v resp=%s", createErr, createJSON)

					createEmpty := map[string]interface{}{
						"RegionId":     client.RegionId,
						"DBInstanceId": instanceId,
						"PortRange":    "2384/2384",
						"IpProtocol":   "TCP",
						"SourceCidrIp": "10.0.0.1/32",
						"Description":  "",
						"ClientToken":  fmt.Sprintf("jarvis-probe-empty-%s", name),
					}
					createResp2, createErr2 := client.RpcPost("Rds", "2014-08-15", "CreateDBInstanceSecurityGroupRule", nil, createEmpty, true)
					createJSON2, _ := json.Marshal(createResp2)
					t.Logf("[PROBE] create with description=\"\": err=%v resp=%s", createErr2, createJSON2)
					if createErr != nil && createErr2 != nil {
						return createErr
					}

					describeReq := map[string]interface{}{
						"RegionId":     client.RegionId,
						"DBInstanceId": instanceId,
						"SourceIp":     client.SourceIp,
					}
					describeResp, describeErr := client.RpcPost("Rds", "2014-08-15", "DescribeDBInstanceSecurityGroupRule", nil, describeReq, true)
					describeJSON, _ := json.Marshal(describeResp)
					t.Logf("[PROBE] describe after empty-description create: err=%v resp=%s", describeErr, describeJSON)

					// Best-effort cleanup of the probe rule; the instance
					// destroy covers it anyway.
					if describeErr == nil {
						if data, ok := describeResp["Data"].(map[string]interface{}); ok {
							if sg, ok := data["securityGroup"].(map[string]interface{}); ok {
								if permissions, ok := sg["permissions"].([]interface{}); ok {
									for _, p := range permissions {
										permission, _ := p.(map[string]interface{})
										rule, _ := permission["rule"].(map[string]interface{})
										if fmt.Sprintf("%v", rule["sourceCidrIp"]) == "10.0.0.1/32" &&
											fmt.Sprintf("%v", rule["ipProtocol"]) == "TCP" {
											deleteReq := map[string]interface{}{
												"RegionId":            client.RegionId,
												"DBInstanceId":        instanceId,
												"SecurityGroupRuleId": fmt.Sprintf("%v", permission["securityGroupRuleId"]),
												"ClientToken":         fmt.Sprintf("jarvis-probe-del-%s", name),
											}
											deleteResp, deleteErr := client.RpcPost("Rds", "2014-08-15", "DeleteDBInstanceSecurityGroupRule", nil, deleteReq, true)
											deleteJSON, _ := json.Marshal(deleteResp)
											t.Logf("[PROBE] delete probe rule: err=%v resp=%s", deleteErr, deleteJSON)
										}
									}
								}
							}
						}
					}
					return nil
				},
			},
		},
	})
}
