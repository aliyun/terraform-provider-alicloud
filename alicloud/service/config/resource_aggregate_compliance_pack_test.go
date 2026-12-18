package config_test

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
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

func init() {
	resource.AddTestSweepers("alicloud_config_aggregate_compliance_pack", &resource.Sweeper{
		Name: "alicloud_config_aggregate_compliance_pack",
		F:    testSweepConfigAggregateCompliancePack,
	})
}

func testSweepConfigAggregateCompliancePack(region string) error {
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
					log.Printf("[INFO] Skipping Aggregate: %v (%v)", item["AggregatorName"], item["AggregatorId"])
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

	// Delete Aggregate Compliance Packs
	for _, aggregatorId := range aggregatorIds {
		action := "ListAggregateCompliancePacks"
		request := map[string]interface{}{
			"AggregatorId": aggregatorId,
			"PageSize":     helper.PageSizeLarge,
			"PageNumber":   1,
		}
		compliancePackIds := make([]string, 0)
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
				log.Printf("[ERROR] Failed To List Aggregate Compliance Packs : %s", err)
			}
			resp, err := jsonpath.Get("$.CompliancePacksResult.CompliancePacks", response)
			if err != nil {
				return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.CompliancePacksResult.CompliancePacks", response)
			}
			result, _ := resp.([]interface{})
			for _, v := range result {
				skip := true
				item := v.(map[string]interface{})
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(fmt.Sprint(item["CompliancePackName"])), strings.ToLower(prefix)) {
						skip = false
						break
					}
				}
				if skip {
					log.Printf("[INFO] Skipping Aggregate Compliance Pack: %v (%v)", item["CompliancePackName"], item["CompliancePackId"])
					continue
				}
				compliancePackIds = append(compliancePackIds, fmt.Sprint(item["CompliancePackId"]))
			}
			if len(result) < helper.PageSizeLarge {
				break
			}
			request["PageNumber"] = request["PageNumber"].(int) + 1
		}

		if len(compliancePackIds) > 0 {
			log.Printf("[INFO] Deleting Aggregate Compliance Packs: (%s)", strings.Join(compliancePackIds, ","))
			action = "DeleteAggregateCompliancePacks"
			deleteRequest := map[string]interface{}{
				"CompliancePackIds": strings.Join(compliancePackIds, ","),
				"AggregatorId":      aggregatorId,
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(time.Minute*10, func() *retry.RetryError {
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
				log.Printf("[ERROR] Failed To Delete Aggregate Compliance Packs (%s): %v", strings.Join(compliancePackIds, ","), err)
				continue
			}
		}
	}
	return nil
}

func TestAccAliCloudConfigAggregateCompliancePack_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregate_compliance_pack.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregateCompliancePackMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregateCompliancePack")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigaggregatecompliancepack%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregateCompliancePackBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_id":                  "${alicloud_config_aggregator.default.id}",
					"aggregate_compliance_pack_name": name,
					"description":                    name,
					"risk_level":                     "1",
					"config_rules": []map[string]interface{}{
						{
							"managed_rule_identifier": "oss-bucket-public-read-prohibited",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_id":                  acctest.CHECKSET,
						"aggregate_compliance_pack_name": name,
						"description":                    name,
						"risk_level":                     "1",
						"config_rules.#":                 "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregate_compliance_pack_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregate_compliance_pack_name": name + "_update",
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
					"config_rules": []map[string]interface{}{
						{
							"managed_rule_identifier": "ecs-snapshot-retention-days",
							"config_rule_parameters": []map[string]interface{}{
								{
									"parameter_name":  "days",
									"parameter_value": "7",
								},
							},
						},
						{
							"managed_rule_identifier": "ecs-instance-expired-check",
							"config_rule_parameters": []map[string]interface{}{
								{
									"parameter_name":  "days",
									"parameter_value": "60",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rules.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rules": []map[string]interface{}{
						{
							"managed_rule_identifier": "ecs-snapshot-retention-days",
							"config_rule_parameters": []map[string]interface{}{
								{
									"parameter_name":  "days",
									"parameter_value": "7",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rules.#": "1",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudConfigAggregateCompliancePack_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregate_compliance_pack.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregateCompliancePackMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregateCompliancePack")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigaggregatecompliancepack%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregateCompliancePackBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_id":                  "${alicloud_config_aggregator.default.id}",
					"aggregate_compliance_pack_name": name,
					"description":                    name,
					"risk_level":                     "1",
					"compliance_pack_template_id":    "${var.compliance_pack_template_id}",
					"config_rules": []map[string]interface{}{
						{
							"managed_rule_identifier": "ecs-snapshot-retention-days",
							"config_rule_parameters": []map[string]interface{}{
								{
									"parameter_name":  "days",
									"parameter_value": "7",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_id":                  acctest.CHECKSET,
						"aggregate_compliance_pack_name": name,
						"description":                    name,
						"risk_level":                     "1",
						"compliance_pack_template_id":    acctest.CHECKSET,
						"config_rules.#":                 "1",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudConfigAggregateCompliancePack_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregate_compliance_pack.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregateCompliancePackMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregateCompliancePack")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigaggregatecompliancepack%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregateCompliancePackBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_id":                  "${alicloud_config_aggregator.default.id}",
					"aggregate_compliance_pack_name": name,
					"description":                    name,
					"risk_level":                     "1",
					"config_rule_ids": []map[string]interface{}{
						{
							"config_rule_id": "${alicloud_config_aggregate_config_rule.default.0.config_rule_id}",
						},
						{
							"config_rule_id": "${alicloud_config_aggregate_config_rule.default.1.config_rule_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_id":                  acctest.CHECKSET,
						"aggregate_compliance_pack_name": name,
						"description":                    name,
						"risk_level":                     "1",
						"config_rule_ids.#":              "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rule_ids": []map[string]interface{}{
						{
							"config_rule_id": "${alicloud_config_aggregate_config_rule.default.0.config_rule_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rule_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rule_ids": []map[string]interface{}{
						{
							"config_rule_id": "${alicloud_config_aggregate_config_rule.default.0.config_rule_id}",
						},
						{
							"config_rule_id": "${alicloud_config_aggregate_config_rule.default.1.config_rule_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rule_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rule_ids": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rule_ids.#": "0",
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

var AliCloudConfigAggregateCompliancePackMap0 = map[string]string{
	"aggregator_compliance_pack_id": acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
}

func AliCloudConfigAggregateCompliancePackBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}
	
	variable "compliance_pack_template_id" {
		default = "ct-3d20ff4e06a30027f76e"
	}

	data "alicloud_resource_manager_accounts" "default" {
	  status = "CreateSuccess"
	}

	resource "alicloud_config_aggregator" "default" {
	  aggregator_accounts {
		account_id   = data.alicloud_resource_manager_accounts.default.accounts.0.account_id
		account_name = data.alicloud_resource_manager_accounts.default.accounts.0.display_name
		account_type = "ResourceDirectory"
	  }
	  aggregator_name = var.name
	  description     = var.name
	  aggregator_type = "CUSTOM"
	}
	
	resource "alicloud_config_aggregate_config_rule" "default" {
	  aggregate_config_rule_name = "contains-tag"
	  aggregator_id              = alicloud_config_aggregator.default.id
	  config_rule_trigger_types  = "ConfigurationItemChangeNotification"
	  source_owner               = "ALIYUN"
	  source_identifier          = "contains-tag"
	  description                = var.name
	  risk_level                 = 1
	  resource_types_scope       = ["ACS::ECS::Instance"]
	  input_parameters = {
		key   = "example"
		value = "example"
	  }
	}
`, name)
}

func AliCloudConfigAggregateCompliancePackBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_resource_manager_accounts" "default" {
	  status = "CreateSuccess"
	}

	resource "alicloud_config_aggregator" "default" {
	  aggregator_accounts {
		account_id   = data.alicloud_resource_manager_accounts.default.accounts.0.account_id
		account_name = data.alicloud_resource_manager_accounts.default.accounts.0.display_name
		account_type = "ResourceDirectory"
	  }
	  aggregator_name = var.name
	  description     = var.name
	  aggregator_type = "CUSTOM"
	}

	data "alicloud_zones" "default" {
  		available_disk_category     = "cloud_efficiency"
  		available_resource_creation = "VSwitch"
	}

	data "alicloud_instance_types" "default" {
  		availability_zone    = data.alicloud_zones.default.zones.0.id
  		instance_type_family = "ecs.sn1ne"
	}

	data "alicloud_images" "default" {
  		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent = true
  		owners      = "system"
	}

	data "alicloud_vpcs" "default" {
  		name_regex = "default-NODELETING"
	}

	data "alicloud_vswitches" "default" {
  		vpc_id  = data.alicloud_vpcs.default.ids.0
  		zone_id = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = data.alicloud_vpcs.default.ids.0
	}

	resource "alicloud_instance" "default" {
  		image_id                   = data.alicloud_images.default.images.0.id
  		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  		instance_name              = var.name
  		security_groups            = alicloud_security_group.default.*.id
  		internet_charge_type       = "PayByTraffic"
  		internet_max_bandwidth_out = "10"
  		availability_zone          = data.alicloud_zones.default.zones.0.id
  		instance_charge_type       = "PostPaid"
  		password                   = "YourPassword12345!"
  		system_disk_category       = "cloud_efficiency"
  		vswitch_id                 = data.alicloud_vswitches.default.ids.0
	}

	resource "alicloud_config_aggregate_config_rule" "default" {
  		count                      = 2
  		aggregator_id              = alicloud_config_aggregator.default.id
  		aggregate_config_rule_name = var.name
  		source_owner               = "ALIYUN"
  		source_identifier          = "ecs-cpu-min-count-limit"
  		config_rule_trigger_types  = "ConfigurationItemChangeNotification"
  		resource_types_scope       = ["ACS::ECS::Instance"]
  		risk_level                 = 1
  		description                = var.name
  		exclude_resource_ids_scope = alicloud_instance.default.id
  		input_parameters = {
    		cpuCount = "4",
  		}
  		region_ids_scope         = "%s"
  		resource_group_ids_scope = data.alicloud_resource_manager_resource_groups.default.ids.0
  		tag_key_scope            = "tFTest"
  		tag_value_scope          = "forTF 123"
	}
`, name, acctest.DefaultRegionToTest)
}

func TestUnitAliCloudConfigAggregateCompliancePack(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"aggregate_compliance_pack_name": "CreateAggregateCompliancePackValue",
		"aggregator_id":                  "CreateAggregateCompliancePackValue",
		"compliance_pack_template_id":    "CreateAggregateCompliancePackValue",
		"config_rules": []map[string]interface{}{
			{
				"managed_rule_identifier": "CreateAggregateCompliancePackValue",
				"config_rule_parameters": []map[string]interface{}{
					{
						"parameter_name":  "CreateAggregateCompliancePackValue",
						"parameter_value": "CreateAggregateCompliancePackValue",
					},
				},
			},
		},
		"description": "CreateAggregateCompliancePackValue",
		"risk_level":  1,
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
	rawClient := newAggregateCompliancePackTestClient(t, "config.aliyuncs.com")
	ReadMockResponse := map[string]interface{}{
		// GetAggregateCompliancePack
		"CompliancePack": map[string]interface{}{
			"AggregatorId":             "CreateAggregateCompliancePackValue",
			"CompliancePackName":       "CreateAggregateCompliancePackValue",
			"CompliancePackTemplateId": "CreateAggregateCompliancePackValue",
			"ConfigRules": []interface{}{
				map[string]interface{}{
					"ConfigRuleParameters": []interface{}{
						map[string]interface{}{
							"ParameterName":  "CreateAggregateCompliancePackValue",
							"ParameterValue": "CreateAggregateCompliancePackValue",
						},
					},
					"ManagedRuleIdentifier": "CreateAggregateCompliancePackValue",
				},
			},
			"Description": "CreateAggregateCompliancePackValue",
			"RiskLevel":   1,
			"Status":      "ACTIVE",
		},
		"CompliancePackId": "CreateAggregateCompliancePackValue",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateAggregateCompliancePack
		"CompliancePackId": "CreateAggregateCompliancePackValue",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_config_aggregate_compliance_pack", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	var err error
	ReadMockResponseDiff := map[string]interface{}{
		// GetAggregateCompliancePack Response
		"CompliancePackId": "CreateAggregateCompliancePackValue",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateAggregateCompliancePack" {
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
		err := config.ResourceAggregateCompliancePackCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(dInit.State(), nil)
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
	// UpdateAggregateCompliancePack
	attributesDiff := map[string]interface{}{
		"config_rules": []map[string]interface{}{
			{
				"managed_rule_identifier": "UpdateAggregateCompliancePackValue",
				"config_rule_parameters": []map[string]interface{}{
					{
						"parameter_name":  "UpdateAggregateCompliancePackValue",
						"parameter_value": "UpdateAggregateCompliancePackValue",
					},
				},
			},
		},
		"description":                    "UpdateAggregateCompliancePackValue",
		"risk_level":                     2,
		"aggregate_compliance_pack_name": "UpdateAggregateCompliancePackValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_config_aggregate_compliance_pack", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetAggregateCompliancePack Response
		"CompliancePack": map[string]interface{}{
			"ConfigRules": []interface{}{
				map[string]interface{}{
					"ConfigRuleParameters": []interface{}{
						map[string]interface{}{
							"ParameterName":  "UpdateAggregateCompliancePackValue",
							"ParameterValue": "UpdateAggregateCompliancePackValue",
						},
					},
					"ManagedRuleIdentifier": "UpdateAggregateCompliancePackValue",
				},
			},

			"Description":        "UpdateAggregateCompliancePackValue",
			"RiskLevel":          2,
			"CompliancePackName": "UpdateAggregateCompliancePackValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "CompliancePackAlreadyPending", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		updateCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateAggregateCompliancePack" {
				updateCalls++
				switch errorCode {
				case "NonRetryableError":
					t.Logf("Update request %d returns NonRetryableError", updateCalls)
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						t.Logf("Update request %d returns success", updateCalls)
						return successResponseMock(ReadMockResponseDiff)
					}
					t.Logf("Update request %d returns %s", updateCalls, errorCodes[retryIndex])
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := config.ResourceAggregateCompliancePackUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
			assert.Equal(t, 1, updateCalls)
		default:
			assert.Nil(t, err)
			assert.Equal(t, 3, updateCalls)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// AttachAggregateConfigRuleToCompliancePack
	attributesDiff = map[string]interface{}{
		"config_rule_ids": []map[string]interface{}{
			{
				"config_rule_id": "AttachAggregateConfigRuleToCompliancePackValue",
			},
		},
	}
	diff, err = acctest.NewInstanceDiff("alicloud_config_aggregate_compliance_pack", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetAggregateCompliancePack Response
		"CompliancePack": map[string]interface{}{
			"ConfigRules": []interface{}{
				map[string]interface{}{
					"ConfigRuleId": "AttachAggregateConfigRuleToCompliancePackValue",
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "AttachAggregateConfigRuleToCompliancePack" {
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
		err := config.ResourceAggregateCompliancePackUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	attributesDiff = map[string]interface{}{}
	diff, err = acctest.NewInstanceDiff("alicloud_config_aggregate_compliance_pack", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetAggregateCompliancePack" {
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
		err := config.ResourceAggregateCompliancePackRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	attributesDiff = map[string]interface{}{}
	diff, err = acctest.NewInstanceDiff("alicloud_config_aggregate_compliance_pack", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_config_aggregate_compliance_pack"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "Invalid.AggregatorId.Value", "Invalid.CompliancePackId.Value"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteAggregateCompliancePacks" {
				switch errorCode {
				case "NonRetryableError", "Invalid.AggregatorId.Value", "Invalid.CompliancePackId.Value":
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
		err := config.ResourceAggregateCompliancePackDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "Invalid.AggregatorId.Value", "Invalid.CompliancePackId.Value":
			assert.Nil(t, err)
		}
	}
}

type aggregateCompliancePackTestRule struct {
	ManagedRuleIdentifier string
	ConfigRuleParameters  []struct {
		ParameterName  string
		ParameterValue string
	}
}

type aggregateCompliancePackTestFixture struct {
	mu             sync.Mutex
	readRules      []aggregateCompliancePackTestRule
	createPayloads []string
	updatePayloads []string
	getPayloads    []string
}

func (f *aggregateCompliancePackTestFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	var response map[string]interface{}
	switch action := r.FormValue("Action"); action {
	case "CreateAggregateCompliancePack":
		f.createPayloads = append(f.createPayloads, r.FormValue("ConfigRules"))
		response = map[string]interface{}{"CompliancePackId": "pack-test", "RequestId": "create-test"}
	case "UpdateAggregateCompliancePack":
		f.updatePayloads = append(f.updatePayloads, r.FormValue("ConfigRules"))
		response = map[string]interface{}{"RequestId": "update-test"}
	case "GetAggregateCompliancePack":
		response = map[string]interface{}{
			"CompliancePackId": "pack-test",
			"RequestId":        fmt.Sprintf("get-test-%d", len(f.getPayloads)+1),
			"CompliancePack": map[string]interface{}{
				"AggregatorId":       "aggregator-test",
				"CompliancePackId":   "pack-test",
				"CompliancePackName": "pack-test",
				"Description":        "pack-test",
				"RiskLevel":          1,
				"Status":             "ACTIVE",
				"ConfigRules":        f.readRules,
			},
		}
	default:
		http.Error(w, "unexpected action "+action, http.StatusBadRequest)
		return
	}

	payload, err := json.Marshal(response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if r.FormValue("Action") == "GetAggregateCompliancePack" {
		f.getPayloads = append(f.getPayloads, string(payload))
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(payload)
}

func (f *aggregateCompliancePackTestFixture) setReadRules(rules []aggregateCompliancePackTestRule) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.readRules = rules
}

func (f *aggregateCompliancePackTestFixture) requestPayloads(action string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var payloads []string
	switch action {
	case "CreateAggregateCompliancePack":
		payloads = f.createPayloads
	case "UpdateAggregateCompliancePack":
		payloads = f.updatePayloads
	}
	return append([]string(nil), payloads...)
}

func (f *aggregateCompliancePackTestFixture) rawGetPayloads() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.getPayloads...)
}

func TestUnitAggregateCompliancePackConfigRuleParameters(t *testing.T) {
	fixture := &aggregateCompliancePackTestFixture{}
	fixture.setReadRules(aggregateCompliancePackTestRules("example-key", "example-value"))
	server := httptest.NewServer(fixture)
	t.Cleanup(server.Close)
	rawClient := newAggregateCompliancePackTestClient(t, strings.TrimPrefix(server.URL, "http://"))

	resourceSchema := config.ResourceAggregateCompliancePack().Schema
	d, _ := schema.InternalMap(resourceSchema).Data(nil, nil)
	d.MarkNewResource()
	attributes := map[string]interface{}{
		"aggregator_id":                  "aggregator-test",
		"aggregate_compliance_pack_name": "pack-test",
		"description":                    "pack-test",
		"risk_level":                     1,
		"config_rules": []map[string]interface{}{
			{
				"managed_rule_identifier": "contains-tag",
				"config_rule_parameters": []map[string]interface{}{
					{"parameter_name": "key", "parameter_value": "example-key"},
					{"parameter_name": "value", "parameter_value": "example-value"},
				},
			},
		},
	}
	if err := d.Set("aggregator_id", "aggregator-test"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("aggregate_compliance_pack_name", "pack-test"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("description", "pack-test"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("risk_level", 1); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("config_rules", attributes["config_rules"]); err != nil {
		t.Fatal(err)
	}

	if err := config.ResourceAggregateCompliancePackCreate(d, rawClient); err != nil {
		t.Fatalf("public Create failed: %v", err)
	}
	createPayloads := fixture.requestPayloads("CreateAggregateCompliancePack")
	if len(createPayloads) != 1 {
		t.Fatalf("expected one Create ConfigRules request, got %d", len(createPayloads))
	}
	createRules := decodeAggregateCompliancePackRequestRules(t, createPayloads[0])
	assertAggregateCompliancePackTestRules(t, createRules, []string{"key=example-key", "value=example-value"})
	t.Logf("CreateAggregateCompliancePack serialized ConfigRules request: %s", createPayloads[0])

	fixture.setReadRules(aggregateCompliancePackTestRules("example-key", "updated-value"))
	getOffset := len(fixture.rawGetPayloads())
	diff, err := acctest.NewInstanceDiff("alicloud_config_aggregate_compliance_pack", attributes, map[string]interface{}{
		"config_rules": []map[string]interface{}{
			{
				"managed_rule_identifier": "contains-tag",
				"config_rule_parameters": []map[string]interface{}{
					{"parameter_name": "key", "parameter_value": "example-key"},
					{"parameter_name": "value", "parameter_value": "updated-value"},
				},
			},
		},
	}, d.State())
	if err != nil {
		t.Fatalf("build Update diff: %v", err)
	}
	updated, _ := schema.InternalMap(resourceSchema).Data(d.State(), diff)
	if err := config.ResourceAggregateCompliancePackUpdate(updated, rawClient); err != nil {
		t.Fatalf("public Update failed: %v", err)
	}

	updatePayloads := fixture.requestPayloads("UpdateAggregateCompliancePack")
	if len(updatePayloads) != 1 {
		t.Fatalf("expected one Update ConfigRules request, got %d", len(updatePayloads))
	}
	updateRules := decodeAggregateCompliancePackRequestRules(t, updatePayloads[0])
	assertAggregateCompliancePackTestRules(t, updateRules, []string{"key=example-key", "value=updated-value"})
	t.Logf("UpdateAggregateCompliancePack serialized ConfigRules request: %s", updatePayloads[0])

	getPayloads := fixture.rawGetPayloads()
	if len(getPayloads) <= getOffset {
		t.Fatal("public Update did not issue an independent GetAggregateCompliancePack request")
	}
	rawGet := getPayloads[len(getPayloads)-1]
	getRules := decodeAggregateCompliancePackGetRules(t, rawGet)
	assertAggregateCompliancePackTestRules(t, getRules, []string{"key=example-key", "value=updated-value"})
	t.Logf("GetAggregateCompliancePack isolated raw response after Update: %s", rawGet)
}

func newAggregateCompliancePackTestClient(t *testing.T, endpoint string) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build test credential: %v", err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("Config", endpoint)
	endpoints.Store("config", endpoint)
	t.Setenv("NO_PROXY", endpoint)
	rawClient, err := tfclient.NewClient(&tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "HTTP",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatalf("build test client: %v", err)
	}
	return rawClient
}

func aggregateCompliancePackTestRules(keyValue, valueValue string) []aggregateCompliancePackTestRule {
	rules := make([]aggregateCompliancePackTestRule, 1)
	rules[0].ManagedRuleIdentifier = "contains-tag"
	rules[0].ConfigRuleParameters = make([]struct {
		ParameterName  string
		ParameterValue string
	}, 2)
	rules[0].ConfigRuleParameters[0].ParameterName = "key"
	rules[0].ConfigRuleParameters[0].ParameterValue = keyValue
	rules[0].ConfigRuleParameters[1].ParameterName = "value"
	rules[0].ConfigRuleParameters[1].ParameterValue = valueValue
	return rules
}

func decodeAggregateCompliancePackRequestRules(t *testing.T, payload string) []aggregateCompliancePackTestRule {
	t.Helper()
	var rules []aggregateCompliancePackTestRule
	if err := json.Unmarshal([]byte(payload), &rules); err != nil {
		t.Fatalf("decode ConfigRules request %q: %v", payload, err)
	}
	return rules
}

func decodeAggregateCompliancePackGetRules(t *testing.T, payload string) []aggregateCompliancePackTestRule {
	t.Helper()
	var response struct {
		CompliancePack struct {
			ConfigRules []aggregateCompliancePackTestRule
		}
	}
	if err := json.Unmarshal([]byte(payload), &response); err != nil {
		t.Fatalf("decode Get response %q: %v", payload, err)
	}
	return response.CompliancePack.ConfigRules
}

func assertAggregateCompliancePackTestRules(t *testing.T, rules []aggregateCompliancePackTestRule, expected []string) {
	t.Helper()
	if len(rules) != 1 {
		t.Fatalf("expected one ConfigRules element, got %d", len(rules))
	}
	assert.Equal(t, "contains-tag", rules[0].ManagedRuleIdentifier)
	actual := make([]string, 0, len(rules[0].ConfigRuleParameters))
	for _, parameter := range rules[0].ConfigRuleParameters {
		actual = append(actual, parameter.ParameterName+"="+parameter.ParameterValue)
	}
	assert.ElementsMatch(t, expected, actual)
}

// Representative ACC that does NOT create a new aggregator: it reads the
// account's existing aggregator via the alicloud_config_aggregators data
// source and creates a compliance pack against it. Avoids the
// RDAggregatorAlreadyExist/AggregatorAccountListDuplicated account-state
// collision of the Dependence0 fixture without changing Schema/CRUD or
// deleting the existing basic0 assertions.
func TestAccAliCloudConfigAggregateCompliancePack_basic_readonlyAggregator(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_config_aggregate_compliance_pack.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudConfigAggregateCompliancePackMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return config.NewConfigService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeConfigAggregateCompliancePack")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sconfigaggcompackro%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudConfigAggregateCompliancePackBasicDependenceReadOnly)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"aggregator_id":                  "${data.alicloud_config_aggregators.existing.ids.0}",
					"aggregate_compliance_pack_name": name,
					"description":                    name,
					"risk_level":                     "1",
					"config_rules": []map[string]interface{}{
						{
							"managed_rule_identifier": "contains-tag",
							"config_rule_parameters": []map[string]interface{}{
								{
									"parameter_name":  "key",
									"parameter_value": "example",
								},
								{
									"parameter_name":  "value",
									"parameter_value": "example",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"aggregator_id":                  acctest.CHECKSET,
						"aggregate_compliance_pack_name": name,
						"description":                    name,
						"risk_level":                     "1",
						"config_rules.#":                 "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "config_rules.*.config_rule_parameters.*", map[string]string{
						"parameter_name":  "key",
						"parameter_value": "example",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "config_rules.*.config_rule_parameters.*", map[string]string{
						"parameter_name":  "value",
						"parameter_value": "example",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config_rules": []map[string]interface{}{
						{
							"managed_rule_identifier": "contains-tag",
							"config_rule_parameters": []map[string]interface{}{
								{
									"parameter_name":  "key",
									"parameter_value": "example",
								},
								{
									"parameter_name":  "value",
									"parameter_value": "updated",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_rules.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "config_rules.*.config_rule_parameters.*", map[string]string{
						"parameter_name":  "key",
						"parameter_value": "example",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "config_rules.*.config_rule_parameters.*", map[string]string{
						"parameter_name":  "value",
						"parameter_value": "updated",
					}),
				),
			},
		},
	})
}

// AliCloudConfigAggregateCompliancePackBasicDependenceReadOnly only reads the
// account's existing aggregator; no aggregator is created, no resource
// manager accounts / organization permissions are required.
func AliCloudConfigAggregateCompliancePackBasicDependenceReadOnly(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_config_aggregators" "existing" {}
`, name)
}
