package config_test

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

// collection-order: bypass resource_types_scope -- pre-existing attribute outside this change
// collection-order: bypass exclude_tags_scope -- pre-existing attribute outside this change

func init() {
	resource.AddTestSweepers("alicloud_config_aggregate_config_rule", &resource.Sweeper{
		Name: "alicloud_config_aggregate_config_rule",
		F:    testSweepConfigAggregateConfigRule,
	})
}

func testSweepConfigAggregateConfigRule(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	// Get all AggregatorId
	aggregatorIds := make([]string, 0)
	action := "ListAggregators"
	request := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
	}
	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcGet("Config", "2020-09-07", action, request, nil)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Println("List Config Aggregator Failed!", err)
			return nil
		}
		resp, err := jsonpath.Get("$.AggregatorsResult.Aggregators", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.AggregatorsResult.Aggregators", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			if !sweep.SweepAll() {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(fmt.Sprint(item["AggregatorName"])), strings.ToLower(prefix)) {
						skip = false
						break
					}
				}
				if skip {
					log.Printf("[INFO] Skipping Config Aggregator: %v (%v)", item["AggregatorName"], item["AggregatorId"])
					continue
				}
			}
			aggregatorIds = append(aggregatorIds, fmt.Sprint(item["AggregatorId"]))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}

	for _, aggregatorId := range aggregatorIds {
		configRuleIds := make([]string, 0)
		action := "ListAggregateConfigRules"
		var response map[string]interface{}
		request := map[string]interface{}{
			"AggregatorId": aggregatorId,
			"PageSize":     helper.PageSizeLarge,
			"PageNumber":   1,
		}
		for {
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(5*time.Minute, func() *retry.RetryError {
				response, err = client.RpcGet("Config", "2020-09-07", action, request, nil)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			resp, err := jsonpath.Get("$.ConfigRules.ConfigRuleList", response)
			if err != nil {
				return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.ConfigRules.ConfigRuleList", response)
			}
			result, _ := resp.([]interface{})
			for _, v := range result {
				skip := true
				item := v.(map[string]interface{})
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(fmt.Sprint(item["ConfigRuleName"])), strings.ToLower(prefix)) {
						skip = false
						break
					}
				}
				if skip {
					log.Printf("[INFO] Skipping Aggregate Config Rule: %v (%v)", item["ConfigRuleName"], item["ConfigRuleId"])
					continue
				}
				configRuleIds = append(configRuleIds, fmt.Sprint(item["ConfigRuleId"]))
			}
			if len(result) < helper.PageSizeLarge {
				break
			}
			request["PageNumber"] = request["PageNumber"].(int) + 1
		}

		if len(configRuleIds) > 0 {
			log.Printf("[INFO] Deleting Aggregate Config Rules: (%s)", strings.Join(configRuleIds, ","))
			action = "DeleteAggregateConfigRules"
			deleteRequest := map[string]interface{}{
				"AggregatorId":  aggregatorId,
				"ConfigRuleIds": strings.Join(configRuleIds, ","),
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(5*time.Minute, func() *retry.RetryError {
				response, err = client.RpcPost("Config", "2020-09-07", action, nil, deleteRequest, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			if err != nil {
				log.Printf("[ERROR] Failed To Delete Aggregate Config Rules (%s): %v", strings.Join(configRuleIds, ","), err)
				continue
			}
		}
	}
	return nil
}

func TestAccAliCloudConfigAggregateConfigRule_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregate_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregateConfigRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregateConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigaggregateconfigrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregateConfigRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, tfconfig.TestSalveRegions)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregate_config_rule_name": "${var.name}",
					"aggregator_id":              "${alicloud_config_aggregator.default.id}",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"source_owner":               "ALIYUN",
					"source_identifier":          "required-tags",
					"risk_level":                 `1`,
					"resource_types_scope":       []string{"ACS::ECS::Instance", "ACS::ECS::Disk"},
					"input_parameters": map[string]string{
						"tag1Key":   "terraform",
						"tag1Value": "terraform",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregate_config_rule_name": name,
						"risk_level":                 "1",
						"resource_types_scope.#":     "2",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"source_owner":               "ALIYUN",
						"source_identifier":          "required-tags",
						"input_parameters.%":         "2",
						"input_parameters.tag1Key":   "terraform",
						"input_parameters.tag1Value": "terraform",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"input_parameters": map[string]string{
						"tag1Key":   "terraform",
						"tag1Value": "update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"input_parameters.%":         "2",
						"input_parameters.tag1Key":   "terraform",
						"input_parameters.tag1Value": "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"risk_level": `2`,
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
					"resource_group_ids_scope": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_ids_scope": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_key_scope": "tfTest_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_key_scope": "tfTest_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope": "tfTest 123 update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope": "tfTest 123 update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"input_parameters": map[string]string{
						"tag1Key":   "terraform",
						"tag1Value": "terraform",
					},
					"description":                name,
					"risk_level":                 `1`,
					"exclude_resource_ids_scope": "${alicloud_instance.default.id}",
					"region_ids_scope":           "cn-shanghai",
					"resource_group_ids_scope":   "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"tag_key_scope":              "tftest",
					"tag_value_scope":            "tfTest 123",
					"resource_types_scope":       []string{"ACS::ECS::Instance", "ACS::ECS::Disk"},
					"exclude_tags_scope": []map[string]interface{}{
						{"tag_key": "tftest", "tag_value": "tfTest 123"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"input_parameters.%":             "2",
						"input_parameters.tag1Key":       "terraform",
						"input_parameters.tag1Value":     "terraform",
						"description":                    name,
						"risk_level":                     "1",
						"exclude_resource_ids_scope":     acctest.CHECKSET,
						"region_ids_scope":               "cn-shanghai",
						"resource_group_ids_scope":       acctest.CHECKSET,
						"tag_key_scope":                  "tftest",
						"tag_value_scope":                "tfTest 123",
						"resource_types_scope.#":         "2",
						"exclude_tags_scope.#":           "1",
						"exclude_tags_scope.0.tag_key":   "tftest",
						"exclude_tags_scope.0.tag_value": "tfTest 123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rule_trigger_types":   "ConfigurationItemChangeNotification,ScheduledNotification",
					"maximum_execution_frequency": "Twelve_Hours",
					"resource_types_scope":        []string{"ACS::ECS::Instance"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rule_trigger_types":   "ConfigurationItemChangeNotification,ScheduledNotification",
						"maximum_execution_frequency": "Twelve_Hours",
						"resource_types_scope.#":      "1",
					}),
				),
			},
			{
				// UpdateAggregateConfigRule requires MaximumExecutionFrequency
				// when ConfigRuleTriggerTypes contains ScheduledNotification,
				// so a description-only change must still send the current value.
				Config: testAccConfig(map[string]interface{}{
					"description": name + " update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                 name + " update",
						"config_rule_trigger_types":   "ConfigurationItemChangeNotification,ScheduledNotification",
						"maximum_execution_frequency": "Twelve_Hours",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudConfigAggregateConfigRule_status(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregate_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregateConfigRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregateConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigaggregateconfigrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregateConfigRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, tfconfig.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregate_config_rule_name": "${var.name}",
					"aggregator_id":              "${alicloud_config_aggregator.default.id}",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"source_owner":               "ALIYUN",
					"source_identifier":          "ecs-cpu-min-count-limit",
					"risk_level":                 `1`,
					"resource_types_scope":       []string{"ACS::ECS::Instance"},
					"input_parameters": map[string]string{
						"cpuCount": "4",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregate_config_rule_name": name,
						"risk_level":                 "1",
						"resource_types_scope.#":     "1",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"source_owner":               "ALIYUN",
						"source_identifier":          "ecs-cpu-min-count-limit",
						"input_parameters.%":         "1",
						"input_parameters.cpuCount":  "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rule_trigger_types": "ConfigurationItemChangeNotification,ScheduledNotification",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rule_trigger_types": "ConfigurationItemChangeNotification,ScheduledNotification",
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
				ImportStateVerify: true,
			},
		},
	})
}

var AliCloudConfigAggregateConfigRuleMap0 = map[string]string{
	"aggregate_config_rule_name": acctest.CHECKSET,
	"aggregator_id":              acctest.CHECKSET,
}

func AliCloudConfigAggregateConfigRuleBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
  		status = "OK"
	}

	data "alicloud_resource_manager_accounts" "default" {
  		status = "CreateSuccess"
	}

	data "alicloud_zones" "default" {
  		available_disk_category     = "cloud_efficiency"
  		available_resource_creation = "VSwitch"
	}

	data "alicloud_images" "default" {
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

	resource "alicloud_config_aggregator" "default" {
  		aggregator_name = var.name
  		description     = var.name
  		aggregator_accounts {
    		account_id   = data.alicloud_resource_manager_accounts.default.accounts.1.account_id
    		account_name = data.alicloud_resource_manager_accounts.default.accounts.1.display_name
    		account_type = "ResourceDirectory"
  		}
}
`, name)
}

// Test this case need use a custom `source_identifier`
func SkipTestAccAliCloudConfigAggregateConfigRule_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregate_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregateConfigRuleMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregateConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigaggregateconfigrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregateConfigRuleBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckEnterpriseAccountEnabled(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregate_config_rule_name": "${var.name}",
					"aggregator_id":              "${alicloud_config_aggregator.default.id}",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"source_owner":               "CUSTOM_FC",
					"source_identifier":          "*** your_fc_function_arn ***",
					"risk_level":                 `1`,
					"resource_types_scope":       []string{"ACS::ECS::Instance"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregate_config_rule_name": name,
						"risk_level":                 "1",
						"resource_types_scope.#":     "1",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"source_owner":               "CUSTOM_FC",
						"source_identifier":          "*** your_fc_function_arn ***",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"risk_level": `2`,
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
					"resource_group_ids_scope": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_ids_scope": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_key_scope": "tfTest_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_key_scope": "tfTest_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_value_scope": "tfTest 123 update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_value_scope": "tfTest 123 update",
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
					"maximum_execution_frequency": "Six_Hours",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maximum_execution_frequency": "Six_Hours",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_types_scope": []string{"ACS::VPC::VSwitch"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_types_scope.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                 name,
					"risk_level":                  `1`,
					"exclude_resource_ids_scope":  "${alicloud_instance.default.id}",
					"region_ids_scope":            "cn-shanghai",
					"resource_group_ids_scope":    "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"tag_key_scope":               "tftest",
					"tag_value_scope":             "tfTest 123",
					"maximum_execution_frequency": "Three_Hours",
					"config_rule_trigger_types":   "ConfigurationItemChangeNotification",
					"resource_types_scope":        []string{"ACS::ECS::Instance"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                 name,
						"risk_level":                  "1",
						"exclude_resource_ids_scope":  acctest.CHECKSET,
						"region_ids_scope":            "cn-shanghai",
						"resource_group_ids_scope":    acctest.CHECKSET,
						"tag_key_scope":               "tftest",
						"tag_value_scope":             "tfTest 123",
						"maximum_execution_frequency": "Three_Hours",
						"config_rule_trigger_types":   "ConfigurationItemChangeNotification",
						"resource_types_scope.#":      "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var AliCloudConfigAggregateConfigRuleMap1 = map[string]string{
	"aggregate_config_rule_name":  acctest.CHECKSET,
	"aggregator_id":               acctest.CHECKSET,
	"config_rule_trigger_types":   "ConfigurationItemChangeNotification",
	"description":                 "",
	"source_owner":                "ALIYUN",
	"source_identifier":           "*** your_fc_function_arn ***",
	"region_ids_scope":            "",
	"resource_group_ids_scope":    "",
	"risk_level":                  "1",
	"exclude_resource_ids_scope":  "",
	"resource_types_scope.#":      "1",
	"maximum_execution_frequency": "",
	"tag_key_scope":               "",
	"tag_value_scope":             "",
	"status":                      "ACTIVE",
}

func AliCloudConfigAggregateConfigRuleBasicDependence1(name string) string {
	return fmt.Sprintf(`
variable "name" {
			default = "%s"
		}

data "alicloud_instances" "default" {}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_resource_manager_accounts" "default" {
  status = "CreateSuccess"
}
resource "alicloud_config_aggregator" "default" {
  aggregator_accounts {
    account_id   = data.alicloud_resource_manager_accounts.default.accounts.1.account_id
    account_name = data.alicloud_resource_manager_accounts.default.accounts.1.display_name
    account_type = "ResourceDirectory"
  }
  aggregator_name = var.name
  description     = var.name
}

`, name)
}

// lintignore: R001
func TestUnitAliCloudConfigAggregateConfigRule(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"aggregate_config_rule_name":  "CreateAggregateConfigRuleValue",
		"aggregator_id":               "CreateAggregateConfigRuleValue",
		"config_rule_trigger_types":   "CreateAggregateConfigRuleValue",
		"description":                 "CreateAggregateConfigRuleValue",
		"exclude_resource_ids_scope":  "CreateAggregateConfigRuleValue",
		"maximum_execution_frequency": "CreateAggregateConfigRuleValue",
		"region_ids_scope":            "CreateAggregateConfigRuleValue",
		"resource_group_ids_scope":    "CreateAggregateConfigRuleValue",
		"source_owner":                "CreateAggregateConfigRuleValue",
		"source_identifier":           "CreateAggregateConfigRuleValue",
		"risk_level":                  1,
		"resource_types_scope":        []string{"CreateAggregateConfigRuleValue"},
		"input_parameters": map[string]string{
			"cpuCount": "4",
		},
		"tag_key_scope":   "CreateAggregateConfigRuleValue",
		"tag_value_scope": "CreateAggregateConfigRuleValue",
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
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetAggregateConfigRule
		"ConfigRule": map[string]interface{}{
			"AggregatorId":              "CreateAggregateConfigRuleValue",
			"ConfigRuleId":              "CreateAggregateConfigRuleValue",
			"ConfigRuleName":            "CreateAggregateConfigRuleValue",
			"ConfigRuleTriggerTypes":    "CreateAggregateConfigRuleValue",
			"Description":               "CreateAggregateConfigRuleValue",
			"ExcludeResourceIdsScope":   "CreateAggregateConfigRuleValue",
			"InputParameters":           "CreateAggregateConfigRuleValue",
			"MaximumExecutionFrequency": "CreateAggregateConfigRuleValue",
			"RegionIdsScope":            "CreateAggregateConfigRuleValue",
			"ResourceGroupIdsScope":     "CreateAggregateConfigRuleValue",
			"Scope": map[string]interface{}{
				"ComplianceResourceTypes": "CreateAggregateConfigRuleValue",
			},
			"RiskLevel": 1,
			"Source": map[string]interface{}{
				"Identifier": "CreateAggregateConfigRuleValue",
				"Owner":      "CreateAggregateConfigRuleValue",
			},
			"ConfigRuleState": "INACTIVE",
			"TagKeyScope":     "CreateAggregateConfigRuleValue",
			"TagValueScope":   "CreateAggregateConfigRuleValue",
		},
		"ConfigRuleId": "CreateAggregateConfigRuleValue",
	}
	CreateMockResponse := map[string]interface{}{
		//CreateAggregateConfigRule
		"ConfigRuleId": "CreateAggregateConfigRuleValue",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_config_aggregate_config_rule", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewConfigClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceAggregateConfigRuleCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// GetConfigRule Response
		"ConfigRuleId": "CreateAggregateConfigRuleValue",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateAggregateConfigRule" {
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
		err := config.ResourceAggregateConfigRuleCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewConfigClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceAggregateConfigRuleUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	//UpdateAggregateConfigRule
	attributesDiff := map[string]interface{}{
		"config_rule_trigger_types":  "UpdateAggregateConfigRuleValue",
		"resource_types_scope":       []string{"UpdateAggregateConfigRuleValue"},
		"risk_level":                 2,
		"description":                "UpdateAggregateConfigRuleValue",
		"exclude_resource_ids_scope": "UpdateAggregateConfigRuleValue",
		"input_parameters": map[string]string{
			"cpuCount": "8",
		},
		"maximum_execution_frequency": "UpdateAggregateConfigRuleValue",
		"region_ids_scope":            "UpdateAggregateConfigRuleValue",
		"resource_group_ids_scope":    "UpdateAggregateConfigRuleValue",
		"tag_key_scope":               "UpdateAggregateConfigRuleValue",
		"tag_value_scope":             "UpdateAggregateConfigRuleValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_config_aggregate_config_rule", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetAggregateConfigRule Response
		"ConfigRule": map[string]interface{}{
			"ConfigRuleTriggerTypes": "UpdateAggregateConfigRuleValue",
			"Scope": map[string]interface{}{
				"ComplianceResourceTypes": "UpdateAggregateConfigRuleValue",
			},
			"RiskLevel":                 2,
			"Description":               "UpdateAggregateConfigRuleValue",
			"ExcludeResourceIdsScope":   "UpdateAggregateConfigRuleValue",
			"InputParameters":           "UpdateAggregateConfigRuleValue",
			"MaximumExecutionFrequency": "UpdateAggregateConfigRuleValue",
			"RegionIdsScope":            "UpdateAggregateConfigRuleValue",
			"ResourceGroupIdsScope":     "UpdateAggregateConfigRuleValue",
			"TagKeyScope":               "UpdateAggregateConfigRuleValue",
			"TagValueScope":             "UpdateAggregateConfigRuleValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateAggregateConfigRule" {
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
		err := config.ResourceAggregateConfigRuleUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	//ActiveAggregateConfigRules
	attributesDiff = map[string]interface{}{
		"status": "ACTIVE",
	}
	diff, err = acctest.NewInstanceDiff("alicloud_config_aggregate_config_rule", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetAggregateConfigRule Response
		"ConfigRule": map[string]interface{}{
			"ConfigRuleState": "ACTIVE",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ActiveAggregateConfigRules" {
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
		err := config.ResourceAggregateConfigRuleUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	//DeactiveAggregateConfigRules
	attributesDiff = map[string]interface{}{
		"status": "INACTIVE",
	}
	diff, err = acctest.NewInstanceDiff("alicloud_config_aggregate_config_rule", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetAggregateConfigRule Response
		"ConfigRule": map[string]interface{}{
			"ConfigRuleState": "INACTIVE",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeactiveAggregateConfigRules" {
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
		err := config.ResourceAggregateConfigRuleUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	//Read
	attributesDiff = map[string]interface{}{}
	diff, err = acctest.NewInstanceDiff("alicloud_config_aggregate_config_rule", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetAggregateConfigRule" {
				switch errorCode {
				case "{}":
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
		err := config.ResourceAggregateConfigRuleRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewConfigClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = config.ResourceAggregateConfigRuleDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = acctest.NewInstanceDiff("alicloud_config_aggregate_config_rule", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_config_rule"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteAggregateConfigRules" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{
							"Success": true,
						}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceAggregateConfigRuleDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

// Representative ACC that does NOT create a new aggregator: it reads the
// account's existing aggregator via the alicloud_config_aggregators data
// source and creates an aggregate config rule against it. Same
// TestSalveRegions PreCheck as basic; avoids the aggregator-create
// account-state collision without changing Schema/CRUD or deleting the
// existing basic assertions.
func TestAccAliCloudConfigAggregateConfigRule_basic_readonlyAggregator(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregate_config_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregateConfigRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregateConfigRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigaggcfgrlero%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregateConfigRuleBasicDependenceReadOnly)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, tfconfig.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregate_config_rule_name": "${var.name}",
					"aggregator_id":              "${data.alicloud_config_aggregators.existing.ids.0}",
					"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
					"source_owner":               "ALIYUN",
					"source_identifier":          "required-tags",
					"risk_level":                 "1",
					"resource_types_scope":       []string{"ACS::ECS::Instance", "ACS::ECS::Disk"},
					"input_parameters": map[string]string{
						"tag1Key":   "terraform",
						"tag1Value": "terraform",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregate_config_rule_name": name,
						"risk_level":                 "1",
						"resource_types_scope.#":     "2",
						"config_rule_trigger_types":  "ConfigurationItemChangeNotification",
						"source_owner":               "ALIYUN",
						"source_identifier":          "required-tags",
						"input_parameters.%":         "2",
						"input_parameters.tag1Key":   "terraform",
						"input_parameters.tag1Value": "terraform",
						"aggregator_id":              acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

// AliCloudConfigAggregateConfigRuleBasicDependenceReadOnly only reads the
// account's existing aggregator; no aggregator is created, no resource
// manager accounts / organization permissions are required.
func AliCloudConfigAggregateConfigRuleBasicDependenceReadOnly(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_config_aggregators" "existing" {}
`, name)
}
