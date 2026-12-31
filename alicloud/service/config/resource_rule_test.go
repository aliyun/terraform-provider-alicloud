package config_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

// collection-order: bypass resource_types_scope -- pre-existing attribute outside this change
func init() {
	resource.AddTestSweepers("alicloud_config_rule", &resource.Sweeper{
		Name: "alicloud_config_rule",
		F:    testSweepConfigRule,
	})
}

func testSweepConfigRule(region string) error {
	prefixes := []string{
		"tf-testAcc",
		"tf-test",
	}
	return testSweepConfigRuleByPrefixes(region, prefixes)
}

func testSweepConfigRuleByPrefixes(region string, prefixes []string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return errs.WrapErrorf(err, "Error getting AliCloud client.")
	}
	client := rawClient.(*client.AliyunClient)

	request := make(map[string]interface{})
	var response map[string]interface{}
	action := "ListConfigRules"

	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	var ruleIds []string
	for {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err := retry.Retry(3*time.Minute, func() *retry.RetryError {
			response, err = client.RpcGet("Config", "2019-01-08", action, request, nil)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Throttling.User"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] Failed to retrieve config rule in service list: %s", err)
			return nil
		}
		resp, err := jsonpath.Get("$.ConfigRules.ConfigRuleList", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.ConfigRules.ConfigRuleList", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			if !sweep.SweepAll() {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(item["ConfigRuleName"].(string)), strings.ToLower(prefix)) {
						skip = false
					}
				}
				if skip {
					log.Printf("[INFO] Skipping config rule: %s ", item["ConfigRuleName"].(string))
					continue
				}
			}
			ruleIds = append(ruleIds, item["ConfigRuleId"].(string))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	for _, ruleId := range ruleIds {
		action = "DeleteConfigRules"
		request := map[string]interface{}{
			"ConfigRuleIds": ruleId,
		}
		_, err = client.RpcPost("Config", "2019-01-08", action, nil, request, false)
		if err != nil {
			log.Printf("[ERROR] Failed to retrieve config rule (%s): %s", ruleId, err)
			continue
		}
		log.Printf("[INFO] Delete config rule success: %s ", ruleId)
	}
	return nil
}

func TestAccAliCloudConfigRule_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccConfigRule%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, tfconfig.CloudConfigSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name":                 name,
					"risk_level":                "1",
					"resource_types_scope":      []string{"ACS::ECS::Instance"},
					"config_rule_trigger_types": "ConfigurationItemChangeNotification",
					"source_identifier":         "ecs-instances-in-vpc",
					"source_owner":              "ALIYUN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":                 name,
						"risk_level":                "1",
						"resource_types_scope.#":    "1",
						"config_rule_trigger_types": "ConfigurationItemChangeNotification",
						"source_identifier":         "ecs-instances-in-vpc",
						"source_owner":              "ALIYUN",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test_rule",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test_rule",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"input_parameters": map[string]string{
						"vpcIds": "${alicloud_instance.default.vpc_id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"input_parameters.%": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"risk_level": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"risk_level": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"exclude_resource_ids_scope": "${alicloud_instance.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"exclude_resource_ids_scope": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_ids_scope": "cn-hangzhou",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"region_ids_scope": "cn-hangzhou",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_ids_scope": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_ids_scope": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_key_scope":   "tfTest123Update",
					"tag_value_scope": "tfTest 123 Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_key_scope":   "tfTest123Update",
						"tag_value_scope": "tfTest 123 Update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rule_trigger_types":   "ScheduledNotification",
					"maximum_execution_frequency": "One_Hour",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rule_trigger_types":   "ScheduledNotification",
						"maximum_execution_frequency": "One_Hour",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name":                  name,
					"risk_level":                 "1",
					"source_identifier":          "ecs-instances-in-vpc",
					"source_owner":               "ALIYUN",
					"region_ids_scope":           "cn-beijing",
					"resource_group_ids_scope":   "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"exclude_resource_ids_scope": "${alicloud_instance.default.id}",
					"tag_key_scope":              "tfTest123",
					"tag_value_scope":            "tfTest 123 Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":                  name,
						"risk_level":                 "1",
						"source_identifier":          "ecs-instances-in-vpc",
						"source_owner":               "ALIYUN",
						"region_ids_scope":           "cn-beijing",
						"resource_group_ids_scope":   acctest.CHECKSET,
						"exclude_resource_ids_scope": acctest.CHECKSET,
						"tag_key_scope":              "tfTest123",
						"tag_value_scope":            "tfTest 123 Update",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudConfigRule_status(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccConfigRule%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, tfconfig.CloudConfigSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name":                 name,
					"risk_level":                "1",
					"resource_types_scope":      []string{"ACS::ECS::Instance"},
					"config_rule_trigger_types": "ConfigurationItemChangeNotification",
					"source_identifier":         "ecs-instances-in-vpc",
					"source_owner":              "ALIYUN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":                 name,
						"risk_level":                "1",
						"resource_types_scope.#":    "1",
						"config_rule_trigger_types": "ConfigurationItemChangeNotification",
						"source_identifier":         "ecs-instances-in-vpc",
						"source_owner":              "ALIYUN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "INACTIVE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "INACTIVE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "ACTIVE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "ACTIVE",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
			},
		},
	})
}

func TestAccAliCloudConfigRule_evaluation(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccConfigRule%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(string) string { return "" })
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, tfconfig.CloudConfigSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name":                 name,
					"risk_level":                "1",
					"resource_types_scope":      []string{"ACS::ECS::Instance"},
					"config_rule_trigger_types": "ConfigurationItemChangeNotification",
					"source_identifier":         "ecs-instances-in-vpc",
					"source_owner":              "ALIYUN",
					"evaluation_trigger":        "run-1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":                 name,
						"risk_level":                "1",
						"resource_types_scope.#":    "1",
						"config_rule_trigger_types": "ConfigurationItemChangeNotification",
						"evaluation_trigger":        "run-1",
					}),
					resource.TestMatchResourceAttr(resourceId, "status", regexp.MustCompile("^(ACTIVE|EVALUATING)$")),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"evaluation_trigger", "status", "compliance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"evaluation_trigger": "run-2",
					"status":             "ACTIVE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"evaluation_trigger": "run-2",
						"status":             "ACTIVE",
					}),
					resource.TestMatchResourceAttr(resourceId, "status", regexp.MustCompile("^(ACTIVE|EVALUATING)$")),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"evaluation_trigger", "status", "compliance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"risk_level": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"risk_level":                "2",
						"evaluation_trigger":        "run-2",
						"config_rule_trigger_types": "ConfigurationItemChangeNotification",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"evaluation_trigger", "status", "compliance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"evaluation_trigger": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"evaluation_trigger": "",
						"risk_level":         "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"evaluation_trigger", "status", "compliance"},
			},
		},
	})
}

func TestAccAliCloudConfigRule_fixbug(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccConfigRule%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, tfconfig.CloudConfigSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name":                       name,
					"risk_level":                      "1",
					"scope_compliance_resource_types": "ACS::ECS::Instance",
					"config_rule_trigger_types":       "ConfigurationItemChangeNotification",
					"source_identifier":               "ecs-instances-in-vpc",
					"source_owner":                    "ALIYUN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":                       name,
						"risk_level":                      "1",
						"scope_compliance_resource_types": "ACS::ECS::Instance",
						"config_rule_trigger_types":       "ConfigurationItemChangeNotification",
						"source_identifier":               "ecs-instances-in-vpc",
						"source_owner":                    "ALIYUN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "INACTIVE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "INACTIVE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "ACTIVE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "ACTIVE",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
			},
		},
	})
}

var AliCloudConfigRuleMap0 = map[string]string{}

func AliCloudConfigRuleBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
  		status = "OK"
	}

	data "alicloud_zones" "default" {
  		available_disk_category     = "cloud_efficiency"
  		available_resource_creation = "VSwitch"
	}

	data "alicloud_images" "default" {
  		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent = true
  		owners      = "system"
	}

	data "alicloud_instance_types" "default" {
  		availability_zone = data.alicloud_zones.default.zones.0.id
  		image_id          = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/24"
  		zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
  		image_id                   = data.alicloud_images.default.images.0.id
  		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  		security_groups            = alicloud_security_group.default.*.id
  		internet_charge_type       = "PayByTraffic"
  		internet_max_bandwidth_out = "10"
  		availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		instance_charge_type       = "PostPaid"
  		system_disk_category       = "cloud_efficiency"
  		vswitch_id                 = alicloud_vswitch.default.id
  		instance_name              = var.name
	}
`, name)
}

// Test this case need use a custom `source_identifier`
func SkipTestAccAliCloudConfigRule_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccConfigRule%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, tfconfig.CloudConfigSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name":                 name,
					"risk_level":                "1",
					"resource_types_scope":      []string{"ACS::ECS::Instance"},
					"config_rule_trigger_types": "ConfigurationItemChangeNotification",
					"source_identifier":         "acs:fc:cn-shanghai:1009318965****:services/customer-demo.LATEST/functions/ApprovedAimsByIdPython",
					"source_owner":              "CUSTOM_FC",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":                 name,
						"risk_level":                "1",
						"resource_types_scope.#":    "1",
						"config_rule_trigger_types": "ConfigurationItemChangeNotification",
						"source_identifier":         "acs:fc:cn-shanghai:1009318965****:services/customer-demo.LATEST/functions/ApprovedAimsByIdPython",
						"source_owner":              "CUSTOM_FC",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test_rule",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test_rule",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"input_parameters": map[string]string{
						"vpcIds": "${alicloud_instance.default.vpc_id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"input_parameters.%": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"risk_level": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"risk_level": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"exclude_resource_ids_scope": "${alicloud_instance.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"exclude_resource_ids_scope": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_types_scope": []string{"ACS::OSS::Bucket"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_types_scope.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rule_trigger_types": "ScheduledNotification",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rule_trigger_types": "ScheduledNotification",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maximum_execution_frequency": "One_Hour",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maximum_execution_frequency": "One_Hour",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_ids_scope": "cn-hangzhou",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"region_ids_scope": "cn-hangzhou",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_ids_scope": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_ids_scope": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_key_scope": "tfTest123Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_key_scope": "tfTest123Update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope": "tfTest 123 Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope": "tfTest 123 Update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"risk_level":                "1",
					"config_rule_trigger_types": "ConfigurationItemChangeNotification",
					"resource_types_scope":      []string{"ACS::ECS::Instance"},
					"region_ids_scope":          "cn-beijing",
					"resource_group_ids_scope":  "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"tag_key_scope":             "tfTest123",
					"tag_value_scope":           "tfTest 123 Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"risk_level":                "1",
						"config_rule_trigger_types": "ConfigurationItemChangeNotification",
						"resource_types_scope.#":    "1",
						"region_ids_scope":          "cn-beijing",
						"resource_group_ids_scope":  acctest.CHECKSET,
						"tag_key_scope":             "tfTest123",
						"tag_value_scope":           "tfTest 123 Update",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudConfigRule_regression(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigRuleMap3019)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sConfigRule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigRuleBasicDependence3019)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_owner":               "ALIYUN",
					"source_identifier":          "root-ak-check",
					"risk_level":                 "1",
					"source_detail_message_type": "ScheduledNotification",
					"rule_name":                  "${var.name}",
					"resource_types_scope": []string{
						"ACS::::Account"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_owner":               "ALIYUN",
						"source_identifier":          "root-ak-check",
						"risk_level":                 "1",
						"source_detail_message_type": "ScheduledNotification",
						"rule_name":                  name,
						"resource_types_scope.#":     "1",
					}),
				),
			}, {
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope":                    "test",
					"tag_key_scope":                      "test",
					"exclude_resource_ids_scope":         "test",
					"description":                        "检查根账户访问密钥是否存在，如果存在视为“不合规”。",
					"region_ids_scope":                   "cn-hangzhou",
					"resource_group_ids_scope":           "${alicloud_resource_manager_resource_group.example.1.id}",
					"risk_level":                         "2",
					"source_maximum_execution_frequency": "TwentyFour_Hours",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope":                    "test",
						"tag_key_scope":                      "test",
						"exclude_resource_ids_scope":         "test",
						"description":                        "检查根账户访问密钥是否存在，如果存在视为“不合规”。",
						"region_ids_scope":                   "cn-hangzhou",
						"resource_group_ids_scope":           acctest.CHECKSET,
						"risk_level":                         "2",
						"source_maximum_execution_frequency": "TwentyFour_Hours",
					}),
				),
			}, {
				Config: testAccConfig(map[string]interface{}{
					"description":                "检查根账户访问密钥是否存在，如果存在视为“不合规”。",
					"source_owner":               "ALIYUN",
					"source_identifier":          "root-ak-check",
					"risk_level":                 "1",
					"tag_value_scope":            "test",
					"tag_key_scope":              "test",
					"exclude_resource_ids_scope": "test",
					"region_ids_scope":           "cn-hangzhou",
					"rule_name":                  "${var.name}_update",
					"resource_types_scope": []string{
						"ACS::::Account"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                "检查根账户访问密钥是否存在，如果存在视为“不合规”。",
						"source_owner":               "ALIYUN",
						"source_identifier":          "root-ak-check",
						"risk_level":                 "1",
						"tag_value_scope":            "test",
						"tag_key_scope":              "test",
						"exclude_resource_ids_scope": "test",
						"region_ids_scope":           "cn-hangzhou",
						"rule_name":                  name + "_update",
						"resource_types_scope.#":     "1",
					}),
				),
			}, {
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// Test Config Rule. >>> Resource test cases, automatically generated.
// Case 3019
func TestAccAliCloudConfigRule_basic3019(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigRuleMap3019)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sConfigRule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigRuleBasicDependence3019)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_owner":              "ALIYUN",
					"source_identifier":         "required-tags",
					"risk_level":                "1",
					"config_rule_trigger_types": "ConfigurationItemChangeNotification",
					"resource_types_scope": []string{
						"ACS::RDS::DBInstance", "ACS::ECS::Instance"},
					"rule_name": "${var.name}",
					"input_parameters": map[string]string{
						"tag1Key":   "terraform",
						"tag1Value": "terraform",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_owner":              "ALIYUN",
						"source_identifier":         "required-tags",
						"risk_level":                "1",
						"config_rule_trigger_types": "ConfigurationItemChangeNotification",
						"resource_types_scope.#":    "2",
						"rule_name":                 acctest.CHECKSET,
						"input_parameters.%":        "2",
					}),
				),
			}, {
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope":            "test",
					"tag_key_scope":              "test",
					"exclude_resource_ids_scope": "test",
					"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
					"region_ids_scope":           "cn-hangzhou",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"resource_group_ids_scope":   "${alicloud_resource_manager_resource_group.example.1.id}",
					"risk_level":                 "2",
					"resource_types_scope": []string{
						"ACS::ECS::Instance", "ACS::ECS::Disk"},
					"input_parameters": map[string]string{
						"tag1Key": "terraform",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope":            "test",
						"tag_key_scope":              "test",
						"exclude_resource_ids_scope": "test",
						"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
						"region_ids_scope":           "cn-hangzhou",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"resource_group_ids_scope":   acctest.CHECKSET,
						"risk_level":                 "2",
						"resource_types_scope.#":     "2",
						"input_parameters.%":         "1",
					}),
				),
			}, {
				Config: testAccConfig(map[string]interface{}{
					"description":                "关联的资源类型下实体资源均已有指定标签，存在没有指定标签的资源则视为“不合规”。",
					"source_owner":               "ALIYUN",
					"source_identifier":          "required-tags",
					"risk_level":                 "1",
					"tag_value_scope":            "test",
					"tag_key_scope":              "test",
					"exclude_resource_ids_scope": "test",
					"region_ids_scope":           "cn-hangzhou",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"resource_types_scope": []string{
						"ACS::RDS::DBInstance", "ACS::ECS::Instance"},
					"rule_name": "tf-cicd-rule-by-required-tags",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                "关联的资源类型下实体资源均已有指定标签，存在没有指定标签的资源则视为“不合规”。",
						"source_owner":               "ALIYUN",
						"source_identifier":          "required-tags",
						"risk_level":                 "1",
						"tag_value_scope":            "test",
						"tag_key_scope":              "test",
						"exclude_resource_ids_scope": "test",
						"region_ids_scope":           "cn-hangzhou",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"resource_types_scope.#":     "2",
						"rule_name":                  "tf-cicd-rule-by-required-tags",
					}),
				),
			}, {
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope":            "test",
					"tag_key_scope":              "test",
					"exclude_resource_ids_scope": "test",
					"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
					"region_ids_scope":           "cn-hangzhou",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"risk_level":                 "2",
					"resource_types_scope": []string{
						"ACS::ECS::Instance", "ACS::ECS::Disk"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope":            "test",
						"tag_key_scope":              "test",
						"exclude_resource_ids_scope": "test",
						"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
						"region_ids_scope":           "cn-hangzhou",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"risk_level":                 "2",
						"resource_types_scope.#":     "2",
					}),
				),
			}, {
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope":            "test",
					"tag_key_scope":              "test",
					"exclude_resource_ids_scope": "test",
					"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
					"region_ids_scope":           "cn-hangzhou",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"risk_level":                 "2",
					"resource_types_scope": []string{
						"ACS::ECS::Instance", "ACS::ECS::Disk"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope":            "test",
						"tag_key_scope":              "test",
						"exclude_resource_ids_scope": "test",
						"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
						"region_ids_scope":           "cn-hangzhou",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"risk_level":                 "2",
						"resource_types_scope.#":     "2",
					}),
				),
			}, {
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope":            "test",
					"tag_key_scope":              "test",
					"exclude_resource_ids_scope": "test",
					"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
					"region_ids_scope":           "cn-hangzhou",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"risk_level":                 "2",
					"resource_types_scope": []string{
						"ACS::ECS::Instance", "ACS::ECS::Disk"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope":            "test",
						"tag_key_scope":              "test",
						"exclude_resource_ids_scope": "test",
						"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
						"region_ids_scope":           "cn-hangzhou",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"risk_level":                 "2",
						"resource_types_scope.#":     "2",
					}),
				),
			}, {
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope":            "test",
					"tag_key_scope":              "test",
					"exclude_resource_ids_scope": "test",
					"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
					"region_ids_scope":           "cn-hangzhou",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"rule_name":                  "${var.name}_update",
					"resource_group_ids_scope":   "${alicloud_resource_manager_resource_group.example.0.id}",
					"risk_level":                 "2",
					"resource_types_scope": []string{
						"ACS::ECS::Instance", "ACS::ECS::Disk"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope":            "test",
						"tag_key_scope":              "test",
						"exclude_resource_ids_scope": "test",
						"description":                "RDS实例的CPU核数大于等于设置的阈值，视为“合规”",
						"region_ids_scope":           "cn-hangzhou",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"resource_group_ids_scope":   acctest.CHECKSET,
						"rule_name":                  name + "_update",
						"risk_level":                 "2",
						"resource_types_scope.#":     "2",
					}),
				),
			}, {
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudConfigRuleMap3019 = map[string]string{}

func AliCloudConfigRuleBasicDependence3019(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_resource_manager_resource_group" "example" {
  count = 2
  resource_group_name = join("-", [var.name, count.index])
  display_name        = join("-", [var.name, count.index])
}
`, name)
}

// Test Config Rule. <<< Resource test cases, automatically generated.

// lintignore: R001
func TestUnitAliCloudConfigRule(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_config_rule"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_config_rule"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"config_rule_trigger_types":  "CreateConfigRuleValue",
		"description":                "CreateConfigRuleValue",
		"exclude_resource_ids_scope": "CreateConfigRuleValue",
		"input_parameters": map[string]interface{}{
			"vpcIds": "CreateConfigRuleValue",
		},
		"maximum_execution_frequency": "CreateConfigRuleValue",
		"region_ids_scope":            "CreateConfigRuleValue",
		"resource_group_ids_scope":    "CreateConfigRuleValue",
		"resource_types_scope":        []interface{}{"CreateConfigRuleValue0", "CreateConfigRuleValue1"},
		"risk_level":                  10,
		"rule_name":                   "CreateConfigRuleValue",
		"source_identifier":           "CreateConfigRuleValue",
		"source_owner":                "CreateConfigRuleValue",
		"tag_key_scope":               "CreateConfigRuleValue",
		"tag_value_scope":             "CreateConfigRuleValue",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*client.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetConfigRule
		"ConfigRule": map[string]interface{}{
			"ConfigRuleId":            "CreateConfigRuleValue",
			"Description":             "CreateConfigRuleValue",
			"ExcludeResourceIdsScope": "CreateConfigRuleValue",
			"InputParameters": map[string]interface{}{
				"vpcIds": "CreateConfigRuleValue",
			},
			"MaximumExecutionFrequency": "CreateConfigRuleValue",
			"RegionIdsScope":            "CreateConfigRuleValue",
			"ResourceGroupIdsScope":     "CreateConfigRuleValue",
			"Scope": map[string]interface{}{
				"ComplianceResourceTypes": "CreateConfigRuleValue",
			},
			"Source": map[string]interface{}{
				"Owner":      "CreateConfigRuleValue",
				"Identifier": "CreateConfigRuleValue",
				"SourceDetails": []interface{}{
					map[string]interface{}{
						"MessageType": "CreateConfigRuleValue",
					},
				},
			},
			"RiskLevel":       10,
			"ConfigRuleName":  "CreateConfigRuleValue",
			"ConfigRuleState": "ACTIVE",
			"TagKeyScope":     "CreateConfigRuleValue",
			"TagValueScope":   "CreateConfigRuleValue",
		},
	}
	CreateMockResponse := map[string]interface{}{
		// CreateConfigRule
		"ConfigRuleId": "CreateConfigRuleValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_config_rule", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "NewConfigClient", func(_ *client.AliyunClient) (*client.AliyunClient, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceRuleCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// GetConfigRule Response
		"ConfigRule": map[string]interface{}{
			"ConfigRuleId": "CreateConfigRuleValue",
		},
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "DoRequest", func(_ *client.AliyunClient, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateConfigRule" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceRuleCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_rule"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "NewConfigClient", func(_ *client.AliyunClient) (*client.AliyunClient, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceRuleUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// UpdateConfigRule
	attributesDiff := map[string]interface{}{
		"config_rule_trigger_types":  "UpdateConfigRuleValue",
		"description":                "UpdateConfigRuleValue",
		"resource_types_scope":       []interface{}{"UpdateConfigRuleValue"},
		"risk_level":                 15,
		"exclude_resource_ids_scope": "UpdateConfigRuleValue",
		"input_parameters": map[string]interface{}{
			"vpcIds": "UpdateConfigRuleValue",
		},
		"maximum_execution_frequency": "UpdateConfigRuleValue",
		"region_ids_scope":            "UpdateConfigRuleValue",
		"resource_group_ids_scope":    "UpdateConfigRuleValue",
		"tag_key_scope":               "UpdateConfigRuleValue",
		"tag_value_scope":             "UpdateConfigRuleValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_config_rule", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_rule"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetConfigRule Response
		"ConfigRule": map[string]interface{}{
			"Source": map[string]interface{}{
				"SourceDetails": []interface{}{
					map[string]interface{}{
						"MessageType": "UpdateConfigRuleValue",
					},
				},
			},
			"Description":             "UpdateConfigRuleValue",
			"ResourceTypesScope":      []interface{}{"UpdateConfigRuleValue"},
			"RiskLevel":               15,
			"ExcludeResourceIdsScope": "UpdateConfigRuleValue",
			"InputParameters": map[string]interface{}{
				"vpcIds": "UpdateConfigRuleValue",
			},
			"MaximumExecutionFrequency": "UpdateConfigRuleValue",
			"RegionIdsScope":            "UpdateConfigRuleValue",
			"ResourceGroupIdsScope":     "UpdateConfigRuleValue",
			"TagKeyScope":               "UpdateConfigRuleValue",
			"TagValueScope":             "UpdateConfigRuleValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "DoRequest", func(_ *client.AliyunClient, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateConfigRule" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceRuleUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_rule"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// StopConfigRules
	attributesDiff = map[string]interface{}{
		"status": "INACTIVE",
	}
	diff, err = acctest.NewInstanceDiff("alicloud_config_rule", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_rule"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetConfigRule Response
		"ConfigRule": map[string]interface{}{
			"ConfigRuleState": "INACTIVE",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "DoRequest", func(_ *client.AliyunClient, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "StopConfigRules" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceRuleUpdate(dExisted, rawClient)
		patches.Reset()

		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_rule"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// ActiveConfigRule
	attributesDiff = map[string]interface{}{
		"status": "ACTIVE",
	}
	diff, err = acctest.NewInstanceDiff("alicloud_config_rule", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_rule"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetConfigRule Response
		"ConfigRule": map[string]interface{}{
			"ConfigRuleState": "ACTIVE",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "DoRequest", func(_ *client.AliyunClient, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ActiveConfigRules" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceRuleUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_rule"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "ConfigRuleNotExists", "Invalid.ConfigRuleId.Value", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "DoRequest", func(_ *client.AliyunClient, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetConfigRule" {
				switch errorCode {
				case "{}", "ConfigRuleNotExists", "Invalid.ConfigRuleId.Value":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceRuleRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}", "ConfigRuleNotExists", "Invalid.ConfigRuleId.Value":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "NewConfigClient", func(_ *client.AliyunClient) (*client.AliyunClient, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceRuleDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "ConfigRuleNotExists"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "DoRequest", func(_ *client.AliyunClient, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteConfigRules" {
				switch errorCode {
				case "NonRetryableError", "ConfigRuleNotExists":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceRuleDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "ConfigRuleNotExists":
			assert.Nil(t, err)
		}
	}

}

// TestUnitAliCloudConfigRuleEvaluationTrigger pins the request contract of the
// auxiliary evaluation action: a changed non-empty evaluation_trigger sends one
// StartConfigRuleEvaluation for the managed rule, unrelated updates and trigger
// removal send none, and a Result=false response fails the apply.
func TestUnitAliCloudConfigRuleEvaluationTrigger(t *testing.T) {
	const ruleID = "cr-unit-evaluation"
	type capturedRequest struct {
		action string
		body   url.Values
	}
	var (
		mu                  sync.Mutex
		requests            []capturedRequest
		evaluateResult      interface{} = true
		evaluateErrorCode   string
		evaluateErrorStatus int
	)
	ruleObject := map[string]interface{}{
		"ConfigRuleId":   ruleID,
		"ConfigRuleName": "tf-testacc-config-rule-evaluation",
		"RiskLevel":      1,
		"Scope": map[string]interface{}{
			"ComplianceResourceTypes": []interface{}{"ACS::ECS::Instance"},
		},
		"Source": map[string]interface{}{
			"Owner":      "ALIYUN",
			"Identifier": "ecs-instances-in-vpc",
			"SourceDetails": []interface{}{
				map[string]interface{}{"MessageType": "ConfigurationItemChangeNotification"},
			},
		},
		"ConfigRuleState": "ACTIVE",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		body, err := url.ParseQuery(string(raw))
		if err != nil {
			t.Errorf("parse request body: %v", err)
		}
		action := req.URL.Query().Get("Action")
		if action == "" {
			action = req.Header.Get("x-acs-action")
		}
		mu.Lock()
		requests = append(requests, capturedRequest{action: action, body: body})
		result := evaluateResult
		errorCode := evaluateErrorCode
		errorStatus := evaluateErrorStatus
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if action == "StartConfigRuleEvaluation" && errorCode != "" {
			status := errorStatus
			if status == 0 {
				status = http.StatusBadRequest
			}
			message := "mock error"
			if errorCode == "IdempotentResultPending" {
				message = "previous request outcome is unknown; contact support before submitting another request"
			}
			w.WriteHeader(status)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": errorCode, "Message": message}); err != nil {
				t.Errorf("encode error response: %v", err)
			}
			return
		}
		var payload map[string]interface{}
		switch action {
		case "StartConfigRuleEvaluation":
			payload = map[string]interface{}{"Result": result}
		case "CreateConfigRule":
			payload = map[string]interface{}{"ConfigRuleId": ruleID}
		case "GetConfigRule":
			payload = map[string]interface{}{"ConfigRule": ruleObject}
		default:
			payload = map[string]interface{}{}
		}
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer server.Close()

	client := configRuleUnitTestClient(t, server)
	r := config.ResourceRule()
	ctx := context.Background()

	baseConfig := map[string]interface{}{
		"rule_name":                 "tf-testacc-config-rule-evaluation",
		"risk_level":                1,
		"resource_types_scope":      []interface{}{"ACS::ECS::Instance"},
		"config_rule_trigger_types": "ConfigurationItemChangeNotification",
		"source_identifier":         "ecs-instances-in-vpc",
		"source_owner":              "ALIYUN",
	}
	if diags := r.Validate(sdktf.NewResourceConfigRaw(map[string]interface{}{
		"rule_name":                 "tf-testacc-config-rule-evaluation",
		"risk_level":                1,
		"resource_types_scope":      []interface{}{"ACS::ECS::Instance"},
		"config_rule_trigger_types": "ConfigurationItemChangeNotification",
		"source_identifier":         "ecs-instances-in-vpc",
		"source_owner":              "ALIYUN",
		"status":                    "Inactive",
	})); !diags.HasError() {
		t.Fatal("expected a validation error for a non-canonical status value")
	}
	buildConfig := func(trigger string, extra map[string]interface{}) map[string]interface{} {
		config := make(map[string]interface{}, len(baseConfig)+len(extra)+1)
		for key, value := range baseConfig {
			config[key] = value
		}
		for key, value := range extra {
			config[key] = value
		}
		if trigger != "" {
			config["evaluation_trigger"] = trigger
		}
		return config
	}
	apply := func(prior *sdktf.InstanceState, config map[string]interface{}) *sdktf.InstanceState {
		t.Helper()
		diff, err := r.Diff(ctx, prior, sdktf.NewResourceConfigRaw(config), client)
		if err != nil {
			t.Fatalf("diff: %v", err)
		}
		if diff == nil || diff.Empty() {
			t.Fatalf("expected a diff for %#v", config)
		}
		next, diags := r.Apply(ctx, prior, diff, client)
		if diags.HasError() {
			t.Fatalf("apply: %v", diags)
		}
		return next
	}
	evaluations := func() []capturedRequest {
		mu.Lock()
		defer mu.Unlock()
		var found []capturedRequest
		for _, request := range requests {
			if request.action == "StartConfigRuleEvaluation" {
				found = append(found, request)
			}
		}
		return found
	}

	state := apply(nil, buildConfig("", nil))
	if got := len(evaluations()); got != 0 {
		t.Fatalf("create without evaluation_trigger started %d evaluations, want 0", got)
	}
	if state.ID != ruleID {
		t.Fatalf("created rule id = %q, want %q", state.ID, ruleID)
	}

	state = apply(state, buildConfig("run-1", nil))
	started := evaluations()
	if len(started) != 1 {
		t.Fatalf("evaluation_trigger change started %d evaluations, want 1", len(started))
	}
	if got := started[0].body.Get("ConfigRuleId"); got != ruleID {
		t.Fatalf("StartConfigRuleEvaluation ConfigRuleId = %q, want %q", got, ruleID)
	}
	if got := started[0].body.Get("ClientToken"); got == "" {
		t.Fatal("StartConfigRuleEvaluation request is missing ClientToken")
	}
	if got := state.Attributes["evaluation_trigger"]; got != "run-1" {
		t.Fatalf("evaluation_trigger state = %q, want run-1", got)
	}
	diff, err := r.Diff(ctx, state, sdktf.NewResourceConfigRaw(buildConfig("run-1", nil)), client)
	if err != nil {
		t.Fatalf("diff after evaluation: %v", err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("evaluation_trigger produced a persistent diff: %#v", diff)
	}

	state = apply(state, buildConfig("run-2", nil))
	if got := len(evaluations()); got != 2 {
		t.Fatalf("second evaluation_trigger change made %d evaluations in total, want 2", got)
	}

	state = apply(state, buildConfig("run-2", map[string]interface{}{"risk_level": 2}))
	if got := len(evaluations()); got != 2 {
		t.Fatalf("unrelated update made %d evaluations in total, want 2", got)
	}

	state = apply(state, buildConfig("", nil))
	if got := len(evaluations()); got != 2 {
		t.Fatalf("removing evaluation_trigger made %d evaluations in total, want 2", got)
	}
	if got := state.Attributes["evaluation_trigger"]; got != "" {
		t.Fatalf("evaluation_trigger state after removal = %q, want empty", got)
	}

	mu.Lock()
	evaluateResult = false
	mu.Unlock()
	diff, err = r.Diff(ctx, state, sdktf.NewResourceConfigRaw(buildConfig("run-3", nil)), client)
	if err != nil {
		t.Fatalf("diff before failing evaluation: %v", err)
	}
	if _, diags := r.Apply(ctx, state, diff, client); !diags.HasError() {
		t.Fatal("expected an error when StartConfigRuleEvaluation returns Result=false")
	}

	mu.Lock()
	evaluateResult = "false"
	mu.Unlock()
	diff, err = r.Diff(ctx, state, sdktf.NewResourceConfigRaw(buildConfig("run-4", nil)), client)
	if err != nil {
		t.Fatalf("diff before non-boolean result evaluation: %v", err)
	}
	if _, diags := r.Apply(ctx, state, diff, client); !diags.HasError() {
		t.Fatal("expected an error when StartConfigRuleEvaluation returns a non-boolean Result")
	}

	mu.Lock()
	evaluateResult = true
	evaluateErrorCode = "IdempotentResultPending"
	evaluateErrorStatus = http.StatusServiceUnavailable
	mu.Unlock()
	diff, err = r.Diff(ctx, state, sdktf.NewResourceConfigRaw(buildConfig("run-4b", nil)), client)
	if err != nil {
		t.Fatalf("diff before pending result evaluation: %v", err)
	}
	if _, diags := r.Apply(ctx, state, diff, client); !diags.HasError() {
		t.Fatal("expected an error when StartConfigRuleEvaluation returns IdempotentResultPending")
	} else if !strings.Contains(fmt.Sprint(diags), "IdempotentResultPending") {
		t.Fatalf("error does not preserve the pending outcome code: %v", diags)
	}
	if got := len(evaluations()); got != 5 {
		t.Fatalf("IdempotentResultPending was retried: got %d evaluations in total, want 5", got)
	}

	mu.Lock()
	evaluateResult = true
	evaluateErrorCode = "Invalid.ConfigRuleId.Value"
	evaluateErrorStatus = http.StatusBadRequest
	mu.Unlock()
	state = apply(state, buildConfig("run-5", nil))
	if got := len(evaluations()); got != 6 {
		t.Fatalf("vanished-rule apply made %d evaluations in total, want 6", got)
	}

	mu.Lock()
	evaluateErrorCode = ""
	ruleObject["ConfigRuleState"] = "INACTIVE"
	mu.Unlock()
	state = apply(state, buildConfig("run-6", map[string]interface{}{"status": "INACTIVE"}))
	if got := len(evaluations()); got != 6 {
		t.Fatalf("deactivation apply made %d evaluations in total, want 6", got)
	}
	if got := state.Attributes["evaluation_trigger"]; got != "run-6" {
		t.Fatalf("evaluation_trigger state after deactivation apply = %q, want run-6", got)
	}

	state = apply(state, buildConfig("run-6b", nil))
	if got := len(evaluations()); got != 6 {
		t.Fatalf("evaluation_trigger change on an inactive rule made %d evaluations in total, want 6", got)
	}
	if got := state.Attributes["status"]; got != "INACTIVE" {
		t.Fatalf("status after inactive trigger change = %q, want INACTIVE", got)
	}

	mu.Lock()
	ruleObject["ConfigRuleState"] = "EVALUATING"
	mu.Unlock()
	state = apply(state, buildConfig("run-7", map[string]interface{}{"status": "ACTIVE"}))
	if got := state.Attributes["status"]; got != "ACTIVE" {
		t.Fatalf("transient EVALUATING status leaked into state: got %q, want ACTIVE", got)
	}
	if got := len(evaluations()); got != 7 {
		t.Fatalf("reactivating apply made %d evaluations in total, want 7", got)
	}
	mu.Lock()
	ruleObject["ConfigRuleState"] = "ACTIVE"
	mu.Unlock()
}

func TestUnitAliCloudConfigRuleEvaluationTimeout(t *testing.T) {
	const (
		ruleID        = "cr-unit-evaluation-timeout"
		updateTimeout = 600 * time.Millisecond
	)
	var (
		mu            sync.Mutex
		evaluations   int
		release       = make(chan struct{})
		evalStarted   = make(chan struct{})
		evalCancelled = make(chan struct{})
		startOnce     sync.Once
		cancelOnce    sync.Once
	)
	ruleObject := map[string]interface{}{
		"ConfigRuleId":   ruleID,
		"ConfigRuleName": "tf-testacc-config-rule-evaluation-timeout",
		"RiskLevel":      1,
		"Scope": map[string]interface{}{
			"ComplianceResourceTypes": []interface{}{"ACS::ECS::Instance"},
		},
		"Source": map[string]interface{}{
			"Owner":      "ALIYUN",
			"Identifier": "ecs-instances-in-vpc",
			"SourceDetails": []interface{}{
				map[string]interface{}{"MessageType": "ConfigurationItemChangeNotification"},
			},
		},
		"ConfigRuleState": "ACTIVE",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if _, err := url.ParseQuery(string(raw)); err != nil {
			t.Errorf("parse request body: %v", err)
		}
		action := req.URL.Query().Get("Action")
		if action == "" {
			action = req.Header.Get("x-acs-action")
		}
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "StartConfigRuleEvaluation":
			mu.Lock()
			evaluations++
			mu.Unlock()
			startOnce.Do(func() { close(evalStarted) })
			select {
			case <-req.Context().Done():
				cancelOnce.Do(func() { close(evalCancelled) })
			case <-release:
			}
		case "CreateConfigRule":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"ConfigRuleId": ruleID}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		case "GetConfigRule":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"ConfigRule": ruleObject}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		default:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		}
	}))
	defer func() {
		close(release)
		server.Close()
	}()

	client := configRuleUnitTestClient(t, server)
	r := config.ResourceRule()
	ctx := context.Background()

	baseConfig := map[string]interface{}{
		"rule_name":                 "tf-testacc-config-rule-evaluation-timeout",
		"risk_level":                1,
		"resource_types_scope":      []interface{}{"ACS::ECS::Instance"},
		"config_rule_trigger_types": "ConfigurationItemChangeNotification",
		"source_identifier":         "ecs-instances-in-vpc",
		"source_owner":              "ALIYUN",
	}
	createDiff, err := r.Diff(ctx, nil, sdktf.NewResourceConfigRaw(baseConfig), client)
	if err != nil {
		t.Fatalf("diff create: %v", err)
	}
	state, diags := r.Apply(ctx, nil, createDiff, client)
	if diags.HasError() {
		t.Fatalf("create apply: %v", diags)
	}

	config := make(map[string]interface{}, len(baseConfig)+1)
	for key, value := range baseConfig {
		config[key] = value
	}
	config["evaluation_trigger"] = "run-timeout"
	diff, err := r.Diff(ctx, state, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("diff evaluation: %v", err)
	}
	diff.Meta = map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{
			schema.TimeoutUpdate: updateTimeout,
		},
	}
	startedAt := time.Now()
	_, diags = r.Apply(ctx, state, diff, client)
	elapsed := time.Since(startedAt)
	if !diags.HasError() {
		t.Fatal("expected an error once the evaluation request outlived the update timeout")
	}
	if elapsed > 5*time.Second {
		t.Fatalf("apply returned after %s, want a prompt return near the %s update timeout", elapsed, updateTimeout)
	}
	select {
	case <-evalStarted:
	default:
		t.Fatal("StartConfigRuleEvaluation request never reached the server")
	}
	select {
	case <-evalCancelled:
	case <-time.After(3 * time.Second):
		t.Fatal("in-flight StartConfigRuleEvaluation request was not cancelled when the update deadline elapsed")
	}
	time.Sleep(500 * time.Millisecond)
	mu.Lock()
	got := evaluations
	mu.Unlock()
	if got != 1 {
		t.Fatalf("StartConfigRuleEvaluation was requested %d times, want exactly 1", got)
	}
}

func TestUnitAliCloudConfigRuleEvaluationRetryBudget(t *testing.T) {
	const ruleID = "cr-unit-evaluation-retry-budget"
	var (
		mu    sync.Mutex
		calls int
	)
	ruleObject := map[string]interface{}{
		"ConfigRuleId":   ruleID,
		"ConfigRuleName": "tf-testacc-config-rule-retry-budget",
		"RiskLevel":      1,
		"Scope": map[string]interface{}{
			"ComplianceResourceTypes": []interface{}{"ACS::ECS::Instance"},
		},
		"Source": map[string]interface{}{
			"Owner":      "ALIYUN",
			"Identifier": "ecs-instances-in-vpc",
			"SourceDetails": []interface{}{
				map[string]interface{}{"MessageType": "ConfigurationItemChangeNotification"},
			},
		},
		"ConfigRuleState": "ACTIVE",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if _, err := url.ParseQuery(string(raw)); err != nil {
			t.Errorf("parse request body: %v", err)
		}
		action := req.URL.Query().Get("Action")
		if action == "" {
			action = req.Header.Get("x-acs-action")
		}
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "StartConfigRuleEvaluation":
			mu.Lock()
			calls++
			mu.Unlock()
			w.WriteHeader(http.StatusConflict)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":    "IdempotentRequestInProgress",
				"Message": "same ClientToken is still being processed",
			}); err != nil {
				t.Errorf("encode error response: %v", err)
			}
		case "CreateConfigRule":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"ConfigRuleId": ruleID}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		case "GetConfigRule":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"ConfigRule": ruleObject}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		default:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		}
	}))
	defer server.Close()

	r := config.ResourceRule()
	ctx := context.Background()
	baseConfig := map[string]interface{}{
		"rule_name":                 "tf-testacc-config-rule-retry-budget",
		"risk_level":                1,
		"resource_types_scope":      []interface{}{"ACS::ECS::Instance"},
		"config_rule_trigger_types": "ConfigurationItemChangeNotification",
		"source_identifier":         "ecs-instances-in-vpc",
		"source_owner":              "ALIYUN",
	}
	apply := func(c *client.AliyunClient) (int, time.Duration, bool) {
		t.Helper()
		createDiff, err := r.Diff(ctx, nil, sdktf.NewResourceConfigRaw(baseConfig), c)
		if err != nil {
			t.Fatalf("diff create: %v", err)
		}
		state, diags := r.Apply(ctx, nil, createDiff, c)
		if diags.HasError() {
			t.Fatalf("create apply: %v", diags)
		}
		config := make(map[string]interface{}, len(baseConfig)+1)
		for key, value := range baseConfig {
			config[key] = value
		}
		config["evaluation_trigger"] = "run-retry-budget"
		diff, err := r.Diff(ctx, state, sdktf.NewResourceConfigRaw(config), c)
		if err != nil {
			t.Fatalf("diff evaluation: %v", err)
		}
		diff.Meta = map[string]interface{}{
			schema.TimeoutKey: map[string]interface{}{
				schema.TimeoutUpdate: 4 * time.Second,
			},
		}
		startedAt := time.Now()
		_, diags = r.Apply(ctx, state, diff, c)
		elapsed := time.Since(startedAt)
		mu.Lock()
		got := calls
		mu.Unlock()
		return got, elapsed, diags.HasError()
	}
	reset := func() {
		mu.Lock()
		calls = 0
		mu.Unlock()
	}

	overridden := configRuleUnitTestClient(t, server, 1)
	gotOverride, elapsedOverride, errOverride := apply(overridden)
	if !errOverride {
		t.Fatal("expected an error when the rule keeps answering IdempotentRequestInProgress")
	}
	if elapsedOverride > 2500*time.Millisecond {
		t.Fatalf("max_retry_timeout=1s returned after %s, want around 1s", elapsedOverride)
	}
	if gotOverride > 2 {
		t.Fatalf("max_retry_timeout=1s made %d evaluation requests, want at most 2", gotOverride)
	}

	reset()
	plain := configRuleUnitTestClient(t, server)
	gotPlain, elapsedPlain, errPlain := apply(plain)
	if !errPlain {
		t.Fatal("expected an error when the rule keeps answering IdempotentRequestInProgress without max_retry_timeout")
	}
	if elapsedPlain < 2500*time.Millisecond {
		t.Fatalf("without max_retry_timeout returned after %s, want update deadline control (~4s)", elapsedPlain)
	}
	if gotPlain < 2 {
		t.Fatalf("without max_retry_timeout made %d evaluation requests, want at least 2", gotPlain)
	}
	if elapsedPlain < elapsedOverride {
		t.Fatalf("override elapsed %s is not shorter than update deadline elapsed %s", elapsedOverride, elapsedPlain)
	}
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	after := calls
	mu.Unlock()
	if after != gotPlain {
		t.Fatalf("evaluation requests continued after the update deadline: before=%d after=%d", gotPlain, after)
	}
}

func configRuleUnitTestClient(t *testing.T, server *httptest.Server, maxRetrySeconds ...int) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	clientConfig := &tfconfig.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890123456",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
		ClientConnectTimeout: 10000,
		ClientReadTimeout:    10000,
	}
	if len(maxRetrySeconds) > 0 {
		clientConfig.MaxRetryTimeout = maxRetrySeconds[0]
	}
	tfClient, err := client.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("config", endpoint)
	return tfClient
}
