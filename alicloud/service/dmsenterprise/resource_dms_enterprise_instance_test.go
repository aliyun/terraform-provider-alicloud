package dmsenterprise_test

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/PaesslerAG/jsonpath"
	tfacctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tferrs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfhelper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	tflogs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	dmsenterprise "github.com/aliyun/terraform-provider-alicloud/alicloud/service/dmsenterprise"
	tfsweep "github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_dms_enterprise_instance", &resource.Sweeper{
		Name: "alicloud_dms_enterprise_instance",
		F:    testSweepDMSEnterpriseInstances,
	})
}

func testSweepDMSEnterpriseInstances(region string) error {

	rawClient, err := tfsweep.SharedClientForRegion(region)
	if err != nil {
		return tferrs.WrapErrorf(err, "Error getting Alicloud client.")
	}
	rpcClient := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"testacc",
	}
	request := map[string]interface{}{
		"InstanceState": "NORMAL",
		"PageSize":      tfhelper.PageSizeXLarge,
		"PageNumber":    1,
	}
	var response map[string]interface{}
	action := "ListInstances"
	for {
		response, err = rpcClient.RpcPost("dms-enterprise", "2018-11-01", action, nil, request, true)
		if err != nil {
			log.Printf("[ERROR] Failed to list DMS Enterprise Instance : %s", err)
			return nil
		}
		tflogs.AddDebug(action, response, request)

		resp, err := jsonpath.Get("$.InstanceList.Instance", response)
		if err != nil {
			log.Printf("[ERROR] Failed to parse DMS Enterprise Instance response: %s", err)
			return nil
		}

		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			id := item["Host"].(string) + ":" + item["Port"].(json.Number).String()
			skip := true

			for _, prefix := range prefixes {
				if item["InstanceAlias"] != nil &&
					strings.HasPrefix(strings.ToLower(item["InstanceAlias"].(string)), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip || item["InstanceAlias"] == nil {
				log.Printf("[INFO] Skipping DMS Enterprise Instances: %s", id)
				continue
			}
			action = "DeleteInstance"
			request = map[string]interface{}{
				"Host": item["Host"],
				"Port": item["Port"],
			}
			_, err = rpcClient.RpcPost("dms-enterprise", "2018-11-01", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete DMS Enterprise Instance (%s (%s)): %s", item["InstanceAlias"].(string), id, err)
				continue
			}
			log.Printf("[INFO] Delete DMS Enterprise Instance Success: %s ", item["InstanceAlias"].(string))
		}
		if len(result) < tfhelper.PageSizeXLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	return nil
}

func TestAccAliCloudDMSEnterprise(t *testing.T) {
	tfacctest.CheckoutSupportedRegions(t, true, config.DMSEnterpriseSupportRegions)
	resourceId := "alicloud_dms_enterprise_instance.default"
	rac := tfacctest.ResourceAttrCheckInit(
		tfacctest.ResourceCheckInit(resourceId, &map[string]interface{}{},
			func() interface{} {
				return dmsenterprise.NewDmsEnterpriseService(tfacctest.Provider.Meta().(*client.AliyunClient))
			}),
		tfacctest.ResourceAttrInit(resourceId, map[string]string{}))

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := acctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccDmsEnterpriseInstance%d", rand)
	testAccConfig := tfacctest.ResourceTestAccConfig(resourceId, name, resourceDmsConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfacctest.PreCheck(t)
		},
		ProviderFactories: tfacctest.SDKProviderFactories,
		CheckDestroy:      resourceDMSEnterpriseCheckDestroy(rac.ResourceCheck),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"dba_uid":           "${tonumber(data.alicloud_account.current.id)}",
					"host":              "${alicloud_db_instance.instance.connection_string}",
					"port":              "3306",
					"network_type":      "VPC",
					"safe_rule":         "自由操作",
					"tid":               "${data.alicloud_dms_user_tenants.default.ids.0}",
					"instance_type":     "mysql",
					"instance_source":   "RDS",
					"env_type":          "test",
					"database_user":     "${alicloud_db_account.account.name}",
					"database_password": "${alicloud_db_account.account.password}",
					"instance_name":     name,
					"query_timeout":     "70",
					"export_timeout":    "2000",
					"ecs_region":        os.Getenv("ALICLOUD_REGION"),
					"ddl_online":        "0",
					"sell_trust":        "false",
				}),
				ExpectNonEmptyPlan: true, // database_user will be encrypted if sell_trust=false
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dba_uid":         tfacctest.CHECKSET,
						"host":            tfacctest.CHECKSET,
						"port":            "3306",
						"network_type":    "VPC",
						"safe_rule":       "自由操作",
						"tid":             tfacctest.CHECKSET,
						"instance_type":   "mysql",
						"instance_source": "RDS",
						"env_type":        "test",
						"database_user":   tfacctest.CHECKSET,
						"instance_name":   name,
						"query_timeout":   "70",
						"export_timeout":  "2000",
						"ecs_region":      os.Getenv("ALICLOUD_REGION"),
						"ddl_online":      "0",
						"use_dsql":        tfacctest.CHECKSET,
						"data_link_name":  tfacctest.CHECKSET,
						"sell_trust":      "false",
					}),
				),
			},
			{
				// dba_id/safe_rule_id/ecs_instance_id/vpc_id refer to
				// tenant-owned resources that cannot be pre-provisioned
				// here; removing the required env_type stops the plan
				// before the placeholders reach the API.
				Config: testAccConfig(map[string]interface{}{
					"data_link_name":  "dl-tfacc-placeholder",
					"dba_id":          "1",
					"ddl_online":      "1",
					"ecs_instance_id": "i-tfacc-placeholder",
					"ecs_region":      "cn-hangzhou",
					"export_timeout":  "2001",
					"instance_id":     "i-tfacc-alias",
					"instance_name":   fmt.Sprintf("%s-x", name),
					"instance_source": "PUBLIC_OWN",
					"instance_type":   "SQLServer",
					"safe_rule_id":    "1",
					"sid":             "sid-tfacc-placeholder",
					"skip_test":       "true",
					"vpc_id":          "vpc-tfacc-placeholder",
					"env_type":        tfacctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"database_password", "dba_uid", "network_type", "safe_rule", "tid", "database_user"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"env_type":   "dev",
					"sell_trust": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"env_type":   "dev",
						"sell_trust": "true",
						// database_user will be plain text if sell_trust=true
						"database_user": tfacctest.CHECKSET,
					}),
				),
			},
			// instance_name cannot update
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"instance_name": name + "update",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"instance_name": name + "update",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_timeout": "77",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_timeout": "77",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"dba_uid":           "${tonumber(data.alicloud_account.current.id)}",
					"host":              "${alicloud_db_instance.instance.connection_string}",
					"port":              "3306",
					"network_type":      "VPC",
					"safe_rule":         "自由操作",
					"tid":               "${data.alicloud_dms_user_tenants.default.ids.0}",
					"instance_type":     "mysql",
					"instance_source":   "RDS",
					"env_type":          "test",
					"database_user":     "${alicloud_db_account.account.name}",
					"database_password": "${alicloud_db_account.account.password}",
					"instance_name":     name,
					"query_timeout":     "70",
					"export_timeout":    "2000",
					"ecs_region":        os.Getenv("ALICLOUD_REGION"),
					"ddl_online":        "0",
					"use_dsql":          "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dba_uid":         tfacctest.CHECKSET,
						"host":            tfacctest.CHECKSET,
						"port":            "3306",
						"network_type":    "VPC",
						"safe_rule":       "自由操作",
						"tid":             tfacctest.CHECKSET,
						"instance_type":   "mysql",
						"instance_source": "RDS",
						"env_type":        "test",
						"database_user":   tfacctest.CHECKSET,
						"instance_name":   name,
						"query_timeout":   "70",
						"export_timeout":  "2000",
						"ecs_region":      os.Getenv("ALICLOUD_REGION"),
						"ddl_online":      "0",
						"use_dsql":        "0",
					}),
				),
			},
		},
	})
}

func resourceDmsConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_account" "current" {
}
data "alicloud_dms_user_tenants" "default" {
  status = "ACTIVE"
}

data "alicloud_db_zones" "default" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
  zone_id                  = data.alicloud_db_zones.default.zones.0.id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING"
}
data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_db_instance" "instance" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  db_instance_storage_type = "cloud_essd"
  instance_type            = data.alicloud_db_instance_classes.default.instance_classes.0.instance_class
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
  vswitch_id               = data.alicloud_vswitches.default.ids.0
  instance_name            = var.name
  security_ips             = ["100.104.5.0/24", "192.168.0.6"]
  tags = {
    "key1" = "value1"
    "key2" = "value2"
  }
}

resource "alicloud_db_account" "account" {
  instance_id = "${alicloud_db_instance.instance.id}"
  name        = "tftestnormal"
  password    = "Test12345"
  type        = "Normal"
}`, name)
}

func resourceDMSEnterpriseCheckDestroy(rc *tfacctest.ResourceCheck) func(*terraform.State) error {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "alicloud_dms_enterprise_instance" {
				continue
			}

			aliClient := tfacctest.Provider.Meta().(*client.AliyunClient)
			dmsEnterpriseService := dmsenterprise.NewDmsEnterpriseService(aliClient)
			resp, err := dmsEnterpriseService.DescribeDmsEnterpriseInstance(rs.Primary.ID)
			if err != nil {
				if tferrs.NotFoundError(err) {
					continue
				}
				return tferrs.WrapError(err)
			}

			// DMS enterprise resource deletion check depend on the response status, not the HTTP code 404
			if v, ok := resp["State"]; ok && v == "DELETED" {
				log.Printf(" Resource (alicloud_dms_enterprise_instance | %s) has been deleted.", rs.Primary.ID)
				continue
			}
			return tferrs.WrapError(tferrs.Error("the resource %s %s was not destroyed ! ", rc.ResourceId, rs.Primary.ID))
		}
		return nil
	}
}
