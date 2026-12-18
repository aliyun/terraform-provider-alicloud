package eventbridge_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/eventbridge"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The targets TypeList is a pre-existing stock field of
// alicloud_event_bridge_rule migrated as-is from the root alicloud package;
// this migration does not add or change its schema. Convergent reorder
// acceptance coverage is tracked separately and is outside this migration
// change, so it is marked as known stock debt per
// scripts/collection-order/README.md.
// collection-order: bypass targets -- pre-existing attribute outside this migration change

func TestAccAliCloudEventBridgeRule_regionPreCheck(t *testing.T) {
	t.Setenv("ALICLOUD_ACCESS_KEY", "test-access-key")
	t.Setenv("ALICLOUD_SECRET_KEY", "test-secret-key")
	t.Setenv("ALICLOUD_REGION", "")

	region := testAccEventBridgeRuleRegion(t)
	if region == "" {
		t.Fatal("testAccEventBridgeRuleRegion returned an empty region")
	}
	if got := os.Getenv("ALICLOUD_REGION"); region != got {
		t.Fatalf("testAccEventBridgeRuleRegion = %q, ALICLOUD_REGION = %q", region, got)
	}
}

func testAccEventBridgeRuleRegion(t *testing.T) string {
	acctest.PreCheckWithRegions(t, true, config.EventBridgeSupportRegions)
	return os.Getenv("ALICLOUD_REGION")
}

func TestAccAliCloudEventBridgeRule_basic0(t *testing.T) {
	var v map[string]interface{}
	region := testAccEventBridgeRuleRegion(t)
	ResourceId := "alicloud_event_bridge_rule.default"
	ra := acctest.ResourceAttrInit(ResourceId, AliCloudEventBridgeRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(ResourceId, &v, func() interface{} {
		return eventbridge.NewEventbridgeService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEventBridgeRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%seventbridgerule%d", region, rand)
	testAccConfig := acctest.ResourceTestAccConfig(ResourceId, name, func(name string) string {
		return AliCloudEventBridgeRuleBasicDependence0(name, region)
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"event_bus_name": "${alicloud_event_bridge_event_bus.default.event_bus_name}",
					"rule_name":      name,
					"filter_pattern": `{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\", \"UserLogin\"]}`,
					"targets": []map[string]interface{}{
						{
							"target_id": name,
							"type":      "acs.mns.queue",
							"endpoint":  "${local.mns_endpoint}",
							"param_list": []map[string]interface{}{
								{
									"resource_key": "Body",
									"form":         "ORIGINAL",
								},
								{
									"resource_key": "queue",
									"form":         "CONSTANT",
									"value":        name,
								},
								{
									"resource_key": "IsBase64Encode",
									"form":         "CONSTANT",
									"value":        "true",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":      acctest.CHECKSET,
						"event_bus_name": name,
						"filter_pattern": "{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\", \"UserLogin\"]}",
						"targets.#":      "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"filter_pattern": `{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\"]}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"filter_pattern": "{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\"]}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "DISABLE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "DISABLE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "ENABLE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "ENABLE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"targets": []map[string]interface{}{
						{
							"target_id":           name,
							"type":                "acs.fnf",
							"endpoint":            "${local.fnf_endpoint}",
							"push_retry_strategy": "BACKOFF_RETRY",
							"param_list": []map[string]interface{}{
								{
									"resource_key": "Input",
									"form":         "JSONPATH",
									"value":        "$.data.name",
								},
								{
									"resource_key": "FlowName",
									"form":         "CONSTANT",
									"value":        "demoFlow",
								},
								{
									"resource_key": "RoleName",
									"form":         "CONSTANT",
									"value":        "roleToEB",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"targets.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"targets": []map[string]interface{}{
						{
							"target_id":           name,
							"type":                "http",
							"endpoint":            "http://www.aliyun.com",
							"push_retry_strategy": "EXPONENTIAL_DECAY_RETRY",
							"dead_letter_queue": []map[string]interface{}{
								{
									"arn": "${local.mns_endpoint}",
								},
							},
							"param_list": []map[string]interface{}{
								{
									"resource_key": "Body",
									"form":         "TEMPLATE",
									"template":     "This is $${v1}",
									"value":        `{\n \"v1\":\"$.source\" \n}`,
								},
								{
									"resource_key": "url",
									"form":         "CONSTANT",
									"value":        "http://www.aliyun.com",
								},
								{
									"resource_key": "Network",
									"form":         "CONSTANT",
									"value":        "PublicNetwork",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"targets.#": "1",
					}),
				),
			},
			{
				ResourceName:      ResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudEventBridgeRule_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	region := testAccEventBridgeRuleRegion(t)
	ResourceId := "alicloud_event_bridge_rule.default"
	ra := acctest.ResourceAttrInit(ResourceId, AliCloudEventBridgeRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(ResourceId, &v, func() interface{} {
		return eventbridge.NewEventbridgeService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEventBridgeRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%seventbridgerule%d", region, rand)
	testAccConfig := acctest.ResourceTestAccConfig(ResourceId, name, func(name string) string {
		return AliCloudEventBridgeRuleBasicDependence0(name, region)
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"event_bus_name": "${alicloud_event_bridge_event_bus.default.event_bus_name}",
					"rule_name":      name,
					"filter_pattern": `{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\", \"UserLogin\"]}`,
					"description":    name,
					"status":         "ENABLE",
					"targets": []map[string]interface{}{
						{
							"target_id":           name,
							"type":                "http",
							"endpoint":            "http://www.aliyun.com",
							"push_retry_strategy": "EXPONENTIAL_DECAY_RETRY",
							"dead_letter_queue": []map[string]interface{}{
								{
									"arn": "${local.mns_endpoint}",
								},
							},
							"param_list": []map[string]interface{}{
								{
									"resource_key": "Body",
									"form":         "TEMPLATE",
									"template":     "This is $${v1}",
									"value":        `{\n \"v1\":\"$.source\" \n}`,
								},
								{
									"resource_key": "url",
									"form":         "CONSTANT",
									"value":        "http://www.aliyun.com",
								},
								{
									"resource_key": "Network",
									"form":         "CONSTANT",
									"value":        "PublicNetwork",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":      acctest.CHECKSET,
						"event_bus_name": name,
						"filter_pattern": "{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\", \"UserLogin\"]}",
						"description":    name,
						"status":         "ENABLE",
						"targets.#":      "1",
					}),
				),
			},
			{
				ResourceName:      ResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var AliCloudEventBridgeRuleMap0 = map[string]string{
	"status": acctest.CHECKSET,
}

func AliCloudEventBridgeRuleBasicDependence0(name, region string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%[1]s"
	}

	data "alicloud_account" "default" {
	}

	resource "alicloud_event_bridge_event_bus" "default" {
  		event_bus_name = var.name
	}

	resource "alicloud_mns_queue" "default" {
  		name = var.name
	}

	locals {
  		mns_endpoint = format("acs:mns:%[2]s:%%s:queues/%%s", data.alicloud_account.default.id, alicloud_mns_queue.default.name)
  		fnf_endpoint   = format("acs:fnf:%[2]s:%%s:flow/$${flow}", data.alicloud_account.default.id)
	}
`, name, region)
}

func TestAccAliCloudEventBridgeRule_apacheKafkaSelf(t *testing.T) {
	var v map[string]interface{}
	region := testAccEventBridgeRuleRegion(t)
	ResourceId := "alicloud_event_bridge_rule.default"
	ra := acctest.ResourceAttrInit(ResourceId, AliCloudEventBridgeRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(ResourceId, &v, func() interface{} {
		return eventbridge.NewEventbridgeService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEventBridgeRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%seventbridgerule%d", region, rand)
	testAccConfig := acctest.ResourceTestAccConfig(ResourceId, name, func(name string) string {
		return AliCloudEventBridgeRuleBasicDependence0(name, region)
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"event_bus_name": "${alicloud_event_bridge_event_bus.default.event_bus_name}",
					"rule_name":      name,
					"filter_pattern": `{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\", \"UserLogin\"]}`,
					"targets": []map[string]interface{}{
						{
							"target_id": name,
							"type":      "ApacheKafkaSelf",
							"endpoint":  "192.168.0.1:9092",
							"param_list": []map[string]interface{}{
								{
									"resource_key": "Bootstraps",
									"form":         "CONSTANT",
									"value":        "192.168.0.1:9092",
								},
								{
									"resource_key": "Topic",
									"form":         "CONSTANT",
									"value":        name,
								},
								{
									"resource_key": "NetworkType",
									"form":         "CONSTANT",
									"value":        "PublicNetwork",
								},
								{
									"resource_key": "SecurityProtocol",
									"form":         "CONSTANT",
									"value":        "SASL_PLAINTEXT",
								},
								{
									"resource_key": "SaslMechanism",
									"form":         "CONSTANT",
									"value":        "PLAIN",
								},
								{
									"resource_key": "SaslUser",
									"form":         "CONSTANT",
									"value":        "kafkaUser",
								},
								{
									"resource_key": "SaslPassword",
									"form":         "CONSTANT",
									"value":        "kafkaPassword",
								},
								{
									"resource_key": "Key",
									"form":         "CONSTANT",
									"value":        "eventKey",
								},
								{
									"resource_key": "Value",
									"form":         "ORIGINAL",
								},
								{
									"resource_key": "Acks",
									"form":         "CONSTANT",
									"value":        "1",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":      acctest.CHECKSET,
						"event_bus_name": name,
						"filter_pattern": "{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\", \"UserLogin\"]}",
						"targets.#":      "1",
						"targets.0.type": "ApacheKafkaSelf",
					}),
				),
			},
			{
				ResourceName:      ResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudEventBridgeRule_fcTargetParamList(t *testing.T) {
	var v map[string]interface{}
	region := testAccEventBridgeRuleRegion(t)
	ResourceId := "alicloud_event_bridge_rule.default"
	ra := acctest.ResourceAttrInit(ResourceId, AliCloudEventBridgeRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(ResourceId, &v, func() interface{} {
		return eventbridge.NewEventbridgeService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEventBridgeRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%seventbridgerule%d", region, rand)
	testAccConfig := acctest.ResourceTestAccConfig(ResourceId, name, func(name string) string {
		return AliCloudEventBridgeRuleFcTargetDependence(name, region)
	})
	fcTarget := map[string]interface{}{
		"event_bus_name": "${alicloud_event_bridge_event_bus.default.event_bus_name}",
		"rule_name":      name,
		"filter_pattern": `{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\", \"UserLogin\"]}`,
		"targets": []map[string]interface{}{
			{
				"target_id": name,
				"type":      "acs.fc.function",
				"endpoint":  "${local.fc_endpoint}",
				"param_list": []map[string]interface{}{
					{
						"resource_key": "serviceName",
						"form":         "CONSTANT",
						"value":        "nonexistent-fc-service",
					},
					{
						"resource_key": "functionName",
						"form":         "CONSTANT",
						"value":        "nonexistent-fc-function",
					},
					{
						"resource_key": "Body",
						"form":         "ORIGINAL",
					},
				},
			},
		},
	}
	fcTargetWithDefaults := map[string]interface{}{
		"event_bus_name": fcTarget["event_bus_name"],
		"rule_name":      fcTarget["rule_name"],
		"filter_pattern": fcTarget["filter_pattern"],
		"targets": []map[string]interface{}{
			{
				"target_id": name,
				"type":      "acs.fc.function",
				"endpoint":  "${local.fc_endpoint}",
				// The SDKv2 flatmap serialization of a TypeSet cannot express
				// null attributes: the import path zero-fills template/value
				// as "" on every param element, and an update that keeps
				// existing params null-izes their read-back "" when the config
				// omits the attribute. Writing the explicit empty strings here
				// (the same convention as the doc NOTE on server-side completed
				// defaults) keeps the planned values "" instead of null, so the
				// post-apply state matches the zero-filled import state.
				"param_list": []map[string]interface{}{
					{
						"resource_key": "InvocationType",
						"form":         "CONSTANT",
						"value":        "Sync",
						"template":     "",
					},
					{
						"resource_key": "DataFormat",
						"form":         "CONSTANT",
						"value":        "Object",
						"template":     "",
					},
					{
						"resource_key": "serviceName",
						"form":         "CONSTANT",
						"value":        "nonexistent-fc-service",
						"template":     "",
					},
					{
						"resource_key": "functionName",
						"form":         "CONSTANT",
						"value":        "nonexistent-fc-function",
						"template":     "",
					},
					{
						"resource_key": "Body",
						"form":         "ORIGINAL",
						"value":        "",
						"template":     "",
					},
				},
			},
		},
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(fcTarget),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":      acctest.CHECKSET,
						"event_bus_name": name,
						"filter_pattern": "{\"source\":[\"crmabc.newsletter\"],\"type\":[\"UserSignUp\", \"UserLogin\"]}",
						"targets.#":      "1",
						// The service completes the FC target param list with
						// InvocationType=Sync and DataFormat=Object defaults;
						// only the configured params may land in state.
						"targets.0.param_list.#": "3",
						"targets.0.type":         "acs.fc.function",
					}),
				),
			},
			{
				// Re-applying the identical config must produce an empty
				// plan: the completed defaults must not be written back to
				// state as perpetual in-place updates.
				Config: testAccConfig(fcTarget),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"targets.0.param_list.#": "3",
					}),
				),
			},
			{
				// Configuring the completed default values explicitly must
				// keep them in state instead of dropping them (the old
				// filter dropped a configured IsBase64Encode=false as well).
				Config: testAccConfig(fcTargetWithDefaults),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"targets.0.param_list.#": "5",
					}),
				),
			},
			{
				// The import state must reflect the remote rule: all
				// server-returned params are kept when the prior state is
				// empty, so it matches the explicitly configured defaults.
				ResourceName:      ResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func AliCloudEventBridgeRuleFcTargetDependence(name, region string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%[1]s"
	}

	data "alicloud_account" "default" {
	}

	resource "alicloud_event_bridge_event_bus" "default" {
		event_bus_name = var.name
	}

	locals {
		fc_endpoint = format("acs:fc:%[2]s:%%s:services/nonexistent-fc-service.LATEST/functions/nonexistent-fc-function", data.alicloud_account.default.id)
	}
`, name, region)
}
