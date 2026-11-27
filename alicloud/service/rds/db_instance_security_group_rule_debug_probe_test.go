package rds_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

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

// probeRpcPost runs one raw RPC, retrying throttling errors: the RDS rule
// APIs rate-limit bursts of writes on the shared test account.
func probeRpcPost(client *connectivity.AliyunClient, product, version, action string, request map[string]interface{}) (map[string]interface{}, error) {
	var resp map[string]interface{}
	var err error
	for attempt := 0; attempt < 4; attempt++ {
		resp, err = client.RpcPost(product, version, action, nil, request, true)
		if err == nil || !strings.Contains(err.Error(), "Throttling") {
			return resp, err
		}
		time.Sleep(20 * time.Second)
	}
	return resp, err
}

// probePermissions decodes the describe response's permission list, accepting
// both gateway shapes of the Data field: an object whose securityGroup value
// is a JSON string, and already-parsed objects.
func probePermissions(resp map[string]interface{}) []map[string]interface{} {
	raw, ok := resp["Data"]
	if !ok || raw == nil {
		return nil
	}
	var outer map[string]interface{}
	switch v := raw.(type) {
	case map[string]interface{}:
		outer = v
	case string:
		if v == "" {
			return nil
		}
		if err := json.Unmarshal([]byte(v), &outer); err != nil {
			return nil
		}
	default:
		return nil
	}
	sgRaw, ok := outer["securityGroup"]
	if !ok {
		sgRaw, ok = outer["SecurityGroup"]
	}
	if !ok || sgRaw == nil {
		return nil
	}
	var group map[string]interface{}
	switch v := sgRaw.(type) {
	case string:
		if v == "" {
			return nil
		}
		if err := json.Unmarshal([]byte(v), &group); err != nil {
			return nil
		}
	case map[string]interface{}:
		group = v
	default:
		return nil
	}
	rawPermissions, _ := group["permissions"].([]interface{})
	permissions := make([]map[string]interface{}, 0, len(rawPermissions))
	for _, p := range rawPermissions {
		permission, _ := p.(map[string]interface{})
		if permission != nil {
			permissions = append(permissions, permission)
		}
	}
	return permissions
}

// TestAccDebugSgrRuleEmptyDescriptionProbe creates rules through the raw API
// and dumps the Describe responses, to see what the gateway actually returns
// for the description of a rule created or modified without one: the
// resource's read-back matching compares the described description with the
// planned one after normalizing the observed "null" echo.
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

					describe := func(label string) []map[string]interface{} {
						describeReq := map[string]interface{}{
							"RegionId":     client.RegionId,
							"DBInstanceId": instanceId,
							"SourceIp":     client.SourceIp,
						}
						describeResp, describeErr := probeRpcPost(client, "Rds", "2014-08-15", "DescribeDBInstanceSecurityGroupRule", describeReq)
						describeJSON, _ := json.Marshal(describeResp)
						t.Logf("[PROBE] describe %s: err=%v resp=%s", label, describeErr, describeJSON)
						if describeErr != nil {
							return nil
						}
						return probePermissions(describeResp)
					}

					// Pre-existing rules: the security group the rule APIs
					// manage is VPC-scoped, so rules of other instances of the
					// default VPC may already be visible here.
					describe("before any probe create")

					// Two shapes of an empty description: the key omitted
					// entirely and the key present as an empty string.
					createOmitted := map[string]interface{}{
						"RegionId":     client.RegionId,
						"DBInstanceId": instanceId,
						"PortRange":    "2383/2383",
						"IpProtocol":   "TCP",
						"SourceCidrIp": "10.0.0.1/32",
						"ClientToken":  fmt.Sprintf("jarvis-probe-omitted-%s", name),
					}
					createResp, createErr := probeRpcPost(client, "Rds", "2014-08-15", "CreateDBInstanceSecurityGroupRule", createOmitted)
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
					createResp2, createErr2 := probeRpcPost(client, "Rds", "2014-08-15", "CreateDBInstanceSecurityGroupRule", createEmpty)
					createJSON2, _ := json.Marshal(createResp2)
					t.Logf("[PROBE] create with description=\"\": err=%v resp=%s", createErr2, createJSON2)
					if createErr != nil && createErr2 != nil {
						return createErr
					}

					permissions := describe("after the empty-description creates")
					var emptyRuleId string
					for _, permission := range permissions {
						rule, _ := permission["rule"].(map[string]interface{})
						if rule == nil {
							continue
						}
						if fmt.Sprintf("%v", rule["portRange"]) == "2384/2384" {
							emptyRuleId = fmt.Sprintf("%v", permission["securityGroupRuleId"])
						}
					}

					// The modify API requires the description: observe what a
					// set one and an explicit empty string each echo.
					if emptyRuleId != "" {
						modifySet := map[string]interface{}{
							"RegionId":            client.RegionId,
							"DBInstanceId":        instanceId,
							"SecurityGroupRuleId": emptyRuleId,
							"PortRange":           "2384/2384",
							"IpProtocol":          "TCP",
							"SourceCidrIp":        "10.0.0.1/32",
							"Description":         "probe modified",
							"ClientToken":         fmt.Sprintf("jarvis-probe-modset-%s", name),
						}
						modifyResp, modifyErr := probeRpcPost(client, "Rds", "2014-08-15", "ModifyDBInstanceSecurityGroupRule", modifySet)
						modifyJSON, _ := json.Marshal(modifyResp)
						t.Logf("[PROBE] modify with description set: err=%v resp=%s", modifyErr, modifyJSON)
						describe("after modify with description set")

						modifyEmpty := map[string]interface{}{
							"RegionId":            client.RegionId,
							"DBInstanceId":        instanceId,
							"SecurityGroupRuleId": emptyRuleId,
							"PortRange":           "2384/2384",
							"IpProtocol":          "TCP",
							"SourceCidrIp":        "10.0.0.1/32",
							"Description":         "",
							"ClientToken":         fmt.Sprintf("jarvis-probe-modempty-%s", name),
						}
						modifyResp2, modifyErr2 := probeRpcPost(client, "Rds", "2014-08-15", "ModifyDBInstanceSecurityGroupRule", modifyEmpty)
						modifyJSON2, _ := json.Marshal(modifyResp2)
						t.Logf("[PROBE] modify with description=\"\": err=%v resp=%s", modifyErr2, modifyJSON2)
						describe("after modify with description=\"\"")
					}

					// Best-effort cleanup of the probe rules; the instance
					// destroy covers them anyway.
					for _, permission := range describe("before cleanup") {
						rule, _ := permission["rule"].(map[string]interface{})
						if rule == nil {
							continue
						}
						if fmt.Sprintf("%v", rule["sourceCidrIp"]) == "10.0.0.1/32" &&
							fmt.Sprintf("%v", rule["ipProtocol"]) == "TCP" {
							deleteReq := map[string]interface{}{
								"RegionId":             client.RegionId,
								"DBInstanceId":         instanceId,
								"SecurityGroupRuleIds": fmt.Sprintf("%v", permission["securityGroupRuleId"]),
								"ClientToken":          fmt.Sprintf("jarvis-probe-del-%s", name),
							}
							deleteResp, deleteErr := probeRpcPost(client, "Rds", "2014-08-15", "DeleteDBInstanceSecurityGroupRule", deleteReq)
							deleteJSON, _ := json.Marshal(deleteResp)
							t.Logf("[PROBE] delete probe rule: err=%v resp=%s", deleteErr, deleteJSON)
						}
					}
					return nil
				},
			},
		},
	})
}
