package ess_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/ess"
	credential "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	essservice "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ess"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfcacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// This subpackage migration is a pure directory move (verbatim schema and
// tests); it does not add or alter any TypeList ordering semantics. The paths
// below are pre-existing stock attributes without reorder coverage.
// collection-order: bypass hybrid_metrics -- pre-existing stock TypeList; member order semantics unchanged by this migration
// collection-order: bypass step_adjustment -- pre-existing stock TypeList; member order semantics unchanged by this migration

// EssInstanceCommonTestCase is an ESS-local copy of EcsInstanceCommonTestCase
// with stricter alicloud_instance_types filters (cpu_core_count + memory_size)
// and alicloud_images bound to the chosen instance_type. Used by the ESS test
// suites instead of the shared EcsInstanceCommonTestCase so that we don't have
// to mutate the cross-product helper. Reused by ess_scaling_rule,
// ess_scheduled_task, ess_suspend_process, ess_notification tests.
const EssInstanceCommonTestCase = `
data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}
data "alicloud_instance_types" "default" {
  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
  cpu_core_count    = 2
  memory_size       = 4
}
data "alicloud_images" "default" {
  name_regex    = "^ubuntu"
  most_recent   = true
  owners        = "system"
  instance_type = "${data.alicloud_instance_types.default.instance_types.0.id}"
}
resource "alicloud_vpc" "default" {
  vpc_name       = "${var.name}"
  cidr_block = "172.16.0.0/16"
}
resource "alicloud_vswitch" "default" {
  vpc_id            = "${alicloud_vpc.default.id}"
  cidr_block        = "172.16.0.0/24"
  zone_id = "${data.alicloud_zones.default.zones.0.id}"
  vswitch_name              = "${var.name}"
}
resource "alicloud_security_group" "default" {
  name   = "${var.name}"
  vpc_id = "${alicloud_vpc.default.id}"
}
resource "alicloud_security_group_rule" "default" {
  	type = "ingress"
  	ip_protocol = "tcp"
  	nic_type = "intranet"
  	policy = "accept"
  	port_range = "22/22"
  	priority = 1
  	security_group_id = "${alicloud_security_group.default.id}"
  	cidr_ip = "172.16.0.0/24"
}
`

func TestAccAliCloudEssScalingRule_basic(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id": acctest.CHECKSET,
		"adjustment_type":  "TotalCapacity",
		"adjustment_value": "1",
		"cooldown":         "0",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssScalingRuleConfig)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id": "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":  "TotalCapacity",
					"adjustment_value": "1",
					"cooldown":         "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id": "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":  "PercentChangeInCapacity",
					"adjustment_value": "1",
					"cooldown":         "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"adjustment_type": "PercentChangeInCapacity",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id": "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":  "PercentChangeInCapacity",
					"adjustment_value": "2",
					"cooldown":         "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"adjustment_value": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":  "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":   "PercentChangeInCapacity",
					"scaling_rule_name": "${var.name}",
					"adjustment_value":  "2",
					"cooldown":          "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scaling_rule_name": fmt.Sprintf("tf-testAccEssScalingRuleConfig-%d", rand),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":  "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":   "PercentChangeInCapacity",
					"scaling_rule_name": "${var.name}",
					"adjustment_value":  "2",
					"cooldown":          "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cooldown": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id": "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":  "TotalCapacity",
					"adjustment_value": "1",
					"cooldown":         "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(basicMap),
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

func TestAccAliCloudEssScalingRule_target_tracking_rule_basic(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":          acctest.CHECKSET,
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              "20.1",
		"disable_scale_in":          "false",
		"estimated_instance_warmup": "200",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssTargetTrackingScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssTargetTrackingScalingRuleConfig)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"metric_name":               "CpuUtilization",
					"target_value":              "20.1",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"metric_name":               "CpuUtilization",
					"target_value":              "20.1",
					"disable_scale_in":          "true",
					"estimated_instance_warmup": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disable_scale_in": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"metric_name":               "CpuUtilization",
					"target_value":              "20.1",
					"disable_scale_in":          "true",
					"estimated_instance_warmup": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"estimated_instance_warmup": "300",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"metric_name":               "CpuUtilization",
					"target_value":              "20.212",
					"disable_scale_in":          "true",
					"estimated_instance_warmup": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_value": "20.212",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"metric_name":               "IntranetRx",
					"target_value":              "20.212",
					"disable_scale_in":          "true",
					"estimated_instance_warmup": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"metric_name": "IntranetRx",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"metric_name":               "CpuUtilization",
					"target_value":              "20.1",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(basicMap),
				),
			},
		},
	})
}

func TestAccAliCloudEssScalingRule_target_tracking_rule_cloudMonitor(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":          acctest.CHECKSET,
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"target_value":              "20.1",
		"disable_scale_in":          "false",
		"estimated_instance_warmup": "200",
		"metric_name":               "CpuUtilization",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssTargetTrackingScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssTargetTrackingScalingRuleConfig)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "20.1",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"metric_name":               "CpuUtilization",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scaling_group_id":          acctest.CHECKSET,
						"scaling_rule_type":         "TargetTrackingScalingRule",
						"target_value":              "20.1",
						"disable_scale_in":          "false",
						"estimated_instance_warmup": "200",
						"metric_name":               "CpuUtilization",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "20.1",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"metric_name":               "CpuUtilization",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(basicMap),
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

func TestAccAliCloudEssScalingRule_predictive_rule_basic(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":            acctest.CHECKSET,
		"scaling_rule_type":           "PredictiveScalingRule",
		"metric_name":                 "CpuUtilization",
		"target_value":                "20.1",
		"predictive_scaling_mode":     "PredictAndScale",
		"initial_max_size":            "1",
		"predictive_value_behavior":   "MaxOverridePredictiveValue",
		"predictive_value_buffer":     "0",
		"predictive_task_buffer_time": "0",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssTargetTrackingScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssTargetTrackingScalingRuleConfig)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":  "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type": "PredictiveScalingRule",
					"metric_name":       "CpuUtilization",
					"target_value":      "20.1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":  "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type": "PredictiveScalingRule",
					"metric_name":       "IntranetRx",
					"target_value":      "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"metric_name":                 "IntranetRx",
						"target_value":                "20",
						"predictive_scaling_mode":     acctest.CHECKSET,
						"initial_max_size":            acctest.CHECKSET,
						"predictive_value_behavior":   acctest.CHECKSET,
						"predictive_value_buffer":     acctest.CHECKSET,
						"predictive_task_buffer_time": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":            "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":           "PredictiveScalingRule",
					"metric_name":                 "IntranetRx",
					"target_value":                "20",
					"predictive_scaling_mode":     "PredictOnly",
					"initial_max_size":            "1",
					"predictive_value_behavior":   "PredictiveValueOverrideMaxWithBuffer",
					"predictive_value_buffer":     "1",
					"predictive_task_buffer_time": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"predictive_scaling_mode":     "PredictOnly",
						"initial_max_size":            "1",
						"predictive_value_behavior":   "PredictiveValueOverrideMaxWithBuffer",
						"predictive_value_buffer":     "1",
						"predictive_task_buffer_time": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":            "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":           "PredictiveScalingRule",
					"metric_name":                 "CpuUtilization",
					"target_value":                "20.1",
					"predictive_scaling_mode":     "PredictAndScale",
					"initial_max_size":            "1",
					"predictive_value_behavior":   "MaxOverridePredictiveValue",
					"predictive_value_buffer":     "0",
					"predictive_task_buffer_time": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(basicMap),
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

func TestAccAliCloudEssScalingRule_target_tracking_rule_alarm_dimension(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":          acctest.CHECKSET,
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              "20.1",
		"disable_scale_in":          "false",
		"estimated_instance_warmup": "200",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssTargetTrackingScalingRuleAlarmDimension-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssTargetTrackingScalingRuleWithAlarmDimension)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "20.1",
					"metric_name":               "CpuUtilization",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "20.1",
					"metric_name":               "LoadBalancerRealServerAverageQps",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"alarm_dimension": []map[string]interface{}{
						{
							"dimension_key":   "rulePool",
							"dimension_value": "${alicloud_alb_server_group.default1.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_dimension.#": "1",
						"metric_name":       "LoadBalancerRealServerAverageQps",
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

func TestAccAliCloudEssScalingRule_target_tracking_rule_alarm_options(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":          acctest.CHECKSET,
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              "20.1",
		"disable_scale_in":          "false",
		"estimated_instance_warmup": "200",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssTargetTrackingScalingRuleAlarmOptions-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssTargetTrackingScalingRuleConfig)
	importStep := resource.TestStep{
		ResourceName:            resourceId,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"alarm_options_configured"},
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "20.1",
					"metric_name":               "CpuUtilization",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"alarm_options": []map[string]interface{}{
						{"period": "300"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_options.#":          "1",
						"alarm_options.0.period":   "300",
						"alarm_options_configured": "true",
					}),
					testAccCheckScalingRuleAlarmOptionsPeriod(resourceId, 300),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "25.5",
					"metric_name":               "CpuUtilization",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"alarm_options": []map[string]interface{}{
						{"period": "300"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_value":           "25.5",
						"alarm_options.0.period": "300",
					}),
					testAccCheckScalingRuleAlarmOptionsPeriod(resourceId, 300),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "25.5",
					"metric_name":               "CpuUtilization",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"alarm_options": []map[string]interface{}{
						{"period": "15"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_options.0.period": "15",
					}),
					testAccCheckScalingRuleAlarmOptionsPeriod(resourceId, 15),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "25.5",
					"metric_name":               "CpuUtilization",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"alarm_options":             []map[string]interface{}{{}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_options.0.period": "60",
					}),
					testAccCheckScalingRuleAlarmOptionsPeriod(resourceId, 60),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "25.5",
					"metric_name":               "CpuUtilization",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"alarm_options": []map[string]interface{}{
						{"period": "300"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_options.0.period": "300",
					}),
					testAccCheckScalingRuleAlarmOptionsPeriod(resourceId, 300),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "25.5",
					"metric_name":               "CpuUtilization",
					"disable_scale_in":          "false",
					"estimated_instance_warmup": "200",
					"alarm_options":             acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_options.#":          "1",
						"alarm_options.0.period":   "60",
						"alarm_options_configured": "false",
					}),
					testAccCheckScalingRuleAlarmOptionsPeriod(resourceId, 60),
				),
			},
			importStep,
		},
	})
}

func testAccCheckScalingRuleAlarmOptionsPeriod(resourceId string, expected int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary.ID == "" {
			return fmt.Errorf("scaling rule %s is not present in state", resourceId)
		}
		essService := essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
		deadline := time.Now().Add(4 * time.Minute)
		observed := "missing"
		for {
			object, err := essService.DescribeEssScalingRuleWithAlarm(rs.Primary.ID)
			if err != nil {
				return err
			}
			observed = "missing"
			if alarms, ok := object["Alarms"].(map[string]interface{}); ok {
				if alarmList, ok := alarms["Alarm"].([]interface{}); ok {
					periods := make([]string, 0, len(alarmList))
					for _, rawAlarm := range alarmList {
						if alarm, ok := rawAlarm.(map[string]interface{}); ok {
							periods = append(periods, fmt.Sprint(alarm["Period"]))
						}
					}
					if len(periods) > 0 {
						observed = strings.Join(periods, ",")
						allMatch := true
						for _, period := range periods {
							if period != fmt.Sprint(expected) {
								allMatch = false
								break
							}
						}
						if allMatch {
							return nil
						}
					}
				}
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("scaling rule %s alarm period = %s, want %d", rs.Primary.ID, observed, expected)
			}
			time.Sleep(5 * time.Second)
		}
	}
}

func scalingRuleUnitResource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, registered := range essservice.ServicePackage().SDKResources {
		if registered.TypeName == "alicloud_ess_scaling_rule" {
			return registered.Factory()
		}
	}
	t.Fatal("alicloud_ess_scaling_rule is not registered")
	return nil
}

func scalingRuleUnitRawConfig(t *testing.T, res *schema.Resource, config map[string]interface{}) cty.Value {
	t.Helper()
	implied := res.CoreConfigSchema().ImpliedType()
	attributes := make(map[string]cty.Value, len(implied.AttributeTypes()))
	for name, attributeType := range implied.AttributeTypes() {
		attributes[name] = cty.NullVal(attributeType)
	}
	for name, rawValue := range config {
		attributeType, ok := implied.AttributeTypes()[name]
		if !ok {
			t.Fatalf("unknown test config attribute %q", name)
		}
		switch value := rawValue.(type) {
		case string:
			attributes[name] = cty.StringVal(value)
		case int:
			attributes[name] = cty.NumberIntVal(int64(value))
		case float64:
			attributes[name] = cty.NumberFloatVal(value)
		case bool:
			attributes[name] = cty.BoolVal(value)
		case []interface{}:
			if name != "alarm_options" {
				t.Fatalf("unsupported list test config attribute %q", name)
			}
			if len(value) == 0 {
				attributes[name] = cty.ListValEmpty(attributeType.ElementType())
				continue
			}
			blocks := make([]cty.Value, 0, len(value))
			for _, rawBlock := range value {
				block := rawBlock.(map[string]interface{})
				blockAttributes := make(map[string]cty.Value)
				for blockName, blockType := range attributeType.ElementType().AttributeTypes() {
					blockAttributes[blockName] = cty.NullVal(blockType)
				}
				if period, exists := block["period"]; exists {
					switch period := period.(type) {
					case int:
						blockAttributes["period"] = cty.NumberIntVal(int64(period))
					case string:
						value, err := strconv.Atoi(period)
						if err != nil {
							t.Fatalf("parse test alarm period: %v", err)
						}
						blockAttributes["period"] = cty.NumberIntVal(int64(value))
					}
				}
				blocks = append(blocks, cty.ObjectVal(blockAttributes))
			}
			attributes[name] = cty.ListVal(blocks)
		default:
			t.Fatalf("unsupported test config type %T for %q", rawValue, name)
		}
	}
	return cty.ObjectVal(attributes)
}

func TestUnitAliCloudScalingRuleAlarmOptionsRequest(t *testing.T) {
	res := scalingRuleUnitResource(t)
	client, recorder := newScalingRuleUnitClient(t)
	applyConfig := func(state *sdktf.InstanceState, config map[string]interface{}) *sdktf.InstanceState {
		t.Helper()
		state.RawConfig = scalingRuleUnitRawConfig(t, res, config)
		diff, err := res.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), client)
		if err != nil {
			t.Fatalf("diff scaling rule: %v", err)
		}
		if diff == nil {
			t.Fatal("expected a scaling rule diff")
		}
		appliedState, diags := res.Apply(context.Background(), state, diff, client)
		if diags.HasError() {
			t.Fatalf("apply scaling rule: %v", diags)
		}
		return appliedState
	}

	createState := applyConfig(&sdktf.InstanceState{}, map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
		"alarm_options": []interface{}{
			map[string]interface{}{"period": 300},
		},
	})
	if createState == nil || createState.ID != "asr-mock" || createState.Attributes["alarm_options.0.period"] != "300" {
		t.Fatalf("create state = %#v, want id asr-mock and period 300", createState)
	}
	creates := recorder.callsFor("CreateScalingRule")
	if len(creates) != 1 || creates[0].Get("AlarmOptions.Period") != "300" {
		t.Fatalf("CreateScalingRule calls = %#v, want one request with period 300", creates)
	}

	fifteenState := applyConfig(createState, map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
		"alarm_options": []interface{}{
			map[string]interface{}{"period": 15},
		},
	})
	if fifteenState == nil || fifteenState.Attributes["alarm_options.0.period"] != "15" {
		t.Fatalf("update state = %#v, want period 15", fifteenState)
	}

	emptyBlockState := &sdktf.InstanceState{
		ID: "asr-mock",
		Attributes: map[string]string{
			"scaling_group_id":          "asg-mock",
			"scaling_rule_type":         "TargetTrackingScalingRule",
			"metric_name":               "CpuUtilization",
			"target_value":              "20.1",
			"disable_scale_in":          "false",
			"estimated_instance_warmup": "200",
			"alarm_options.#":           "1",
			"alarm_options.0.period":    "15",
			"alarm_options_configured":  "true",
		},
	}
	emptyBlockConfig := sdktf.NewResourceConfigRaw(map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
		"alarm_options": []interface{}{
			map[string]interface{}{},
		},
	})
	emptyBlockState.RawConfig = scalingRuleUnitRawConfig(t, res, map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
		"alarm_options": []interface{}{
			map[string]interface{}{},
		},
	})
	emptyBlockDiff, err := res.Diff(context.Background(), emptyBlockState, emptyBlockConfig, client)
	if err != nil {
		t.Fatalf("diff empty alarm_options block: %v", err)
	}
	if emptyBlockDiff == nil {
		t.Fatal("expected an empty alarm_options block to produce a diff")
	}
	periodDiff := emptyBlockDiff.Attributes["alarm_options.0.period"]
	if periodDiff == nil || periodDiff.Old != "15" || periodDiff.New != "60" {
		t.Fatalf("empty block period diff = %#v, want 15 -> 60 from the schema default", periodDiff)
	}
	appliedEmptyState, diags := res.Apply(context.Background(), emptyBlockState, emptyBlockDiff, client)
	if diags.HasError() {
		t.Fatalf("apply empty alarm_options block: %v", diags)
	}
	if appliedEmptyState == nil || appliedEmptyState.Attributes["alarm_options.0.period"] != "60" {
		t.Fatalf("empty block applied state = %#v, want period 60", appliedEmptyState)
	}

	removalState := &sdktf.InstanceState{
		ID: "asr-mock",
		Attributes: map[string]string{
			"scaling_group_id":          "asg-mock",
			"scaling_rule_type":         "TargetTrackingScalingRule",
			"metric_name":               "CpuUtilization",
			"target_value":              "20.1",
			"disable_scale_in":          "false",
			"estimated_instance_warmup": "200",
			"alarm_options.#":           "1",
			"alarm_options.0.period":    "300",
			"alarm_options_configured":  "true",
		},
	}
	removalAppliedState := applyConfig(removalState, map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
	})
	if removalAppliedState == nil || removalAppliedState.Attributes["alarm_options.#"] != "1" || removalAppliedState.Attributes["alarm_options.0.period"] != "60" {
		t.Fatalf("removal applied state = %#v, want the computed default alarm period 60", removalAppliedState)
	}
	applyConfig(removalAppliedState, map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              25.5,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
	})

	modifies := recorder.callsFor("ModifyScalingRule")
	wantPeriods := []string{"15", "60", "60"}
	if len(modifies) != len(wantPeriods)+1 {
		t.Fatalf("expected %d ModifyScalingRule calls, got %d", len(wantPeriods)+1, len(modifies))
	}
	for i, want := range wantPeriods {
		got := modifies[i].Get("AlarmOptions.Period")
		if got != want {
			t.Fatalf("ModifyScalingRule call %d AlarmOptions.Period = %q, want %q", i+1, got, want)
		}
	}
	// The second call applies a real empty block through Resource.Diff/Apply,
	// and the third removes the block. Both must send the parameter explicitly.
	// The fourth call updates an unrelated field and must omit the key entirely.
	if modifies[3].Has("AlarmOptions.Period") {
		t.Fatalf("an unrelated update must not send AlarmOptions.Period, got %q", modifies[3].Get("AlarmOptions.Period"))
	}
}

func TestUnitAliCloudScalingRuleAlarmOptionsEmptyRemoval(t *testing.T) {
	res := scalingRuleUnitResource(t)
	client, recorder := newScalingRuleUnitClient(t)
	state := &sdktf.InstanceState{ID: "asr-mock", Attributes: map[string]string{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              "20.1",
		"disable_scale_in":          "false",
		"estimated_instance_warmup": "200",
		"alarm_options.#":           "1",
		"alarm_options.0.period":    "300",
		"alarm_options_configured":  "true",
	}}
	config := map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
		"alarm_options":             []interface{}{},
	}
	state.RawConfig = scalingRuleUnitRawConfig(t, res, config)
	diff, err := res.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), client)
	if err != nil || diff == nil {
		t.Fatalf("diff empty-list alarm options removal: %#v, %v", diff, err)
	}
	periodDiff := diff.Attributes["alarm_options.0.period"]
	if periodDiff == nil || periodDiff.Old != "300" || periodDiff.New != "60" {
		t.Fatalf("empty-list removal diff = %#v, want period 300 -> 60", periodDiff)
	}
	applied, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("apply empty-list alarm options removal: %v", diags)
	}
	if applied.Attributes["alarm_options.0.period"] != "60" {
		t.Fatalf("empty-list removal state = %#v, want reset period 60", applied.Attributes)
	}
	modifies := recorder.callsFor("ModifyScalingRule")
	if len(modifies) != 1 || modifies[0].Get("AlarmOptions.Period") != "60" {
		t.Fatalf("empty-list removal ModifyScalingRule = %#v, want one reset to 60", modifies)
	}
}

func scalingRuleProtocolDynamic(t *testing.T, value cty.Value, valueType cty.Type) *tfprotov5.DynamicValue {
	t.Helper()
	raw, err := msgpack.Marshal(value, valueType)
	if err != nil {
		t.Fatalf("marshal protocol value: %v", err)
	}
	return &tfprotov5.DynamicValue{MsgPack: raw}
}

func TestUnitAliCloudScalingRuleAlarmOptionsProtocolRemoval(t *testing.T) {
	res := scalingRuleUnitResource(t)
	client, recorder := newScalingRuleUnitClient(t)
	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{"alicloud_ess_scaling_rule": res},
		ConfigureContextFunc: func(context.Context, *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdktf.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()

	upgraded, err := server.UpgradeResourceState(context.Background(), &tfprotov5.UpgradeResourceStateRequest{
		TypeName: "alicloud_ess_scaling_rule",
		Version:  0,
		RawState: &tfprotov5.RawState{JSON: []byte(`{"id":"asr-mock","scaling_group_id":"asg-mock","scaling_rule_type":"TargetTrackingScalingRule","metric_name":"CpuUtilization","target_value":20.1,"disable_scale_in":false,"estimated_instance_warmup":200,"alarm_options":[{"period":300}]}`)},
	})
	if err != nil {
		t.Fatalf("UpgradeResourceState: %v", err)
	}
	for _, diagnostic := range upgraded.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("upgrade legacy configured state: %s", diagnostic.Summary)
		}
	}
	prior := upgraded.UpgradedState
	adoptionConfig := scalingRuleUnitRawConfig(t, res, map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
		"alarm_options": []interface{}{
			map[string]interface{}{"period": 300},
		},
	})
	adoptionPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_ess_scaling_rule",
		PriorState:       prior,
		ProposedNewState: prior,
		Config:           scalingRuleProtocolDynamic(t, adoptionConfig, valueType),
	})
	if err != nil {
		t.Fatalf("plan legacy configuration adoption: %v", err)
	}
	for _, diagnostic := range adoptionPlan.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("plan legacy configuration adoption: %s", diagnostic.Summary)
		}
	}
	adoptionState, err := msgpack.Unmarshal(adoptionPlan.PlannedState.MsgPack, valueType)
	if err != nil || !adoptionState.GetAttr("alarm_options_configured").True() {
		t.Fatalf("adoption must record configured intent: %#v, %v", adoptionState, err)
	}
	adoptionPeriod := adoptionState.GetAttr("alarm_options").Index(cty.NumberIntVal(0)).GetAttr("period")
	if !adoptionPeriod.Equals(cty.NumberIntVal(300)).True() {
		t.Fatalf("adoption must preserve matching remote period: %#v", adoptionPeriod)
	}
	adopted, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_ess_scaling_rule",
		PriorState:     prior,
		PlannedState:   adoptionPlan.PlannedState,
		Config:         scalingRuleProtocolDynamic(t, adoptionConfig, valueType),
		PlannedPrivate: adoptionPlan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("apply legacy configuration adoption: %v", err)
	}
	for _, diagnostic := range adopted.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("apply legacy configuration adoption: %s", diagnostic.Summary)
		}
	}
	if len(recorder.callsFor("ModifyScalingRule")) != 0 {
		t.Fatal("marker-only legacy adoption must not issue ModifyScalingRule")
	}
	prior = adopted.NewState
	config := scalingRuleUnitRawConfig(t, res, map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
		"alarm_options":             []interface{}{},
	})
	plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_ess_scaling_rule",
		PriorState:       prior,
		ProposedNewState: prior,
		Config:           scalingRuleProtocolDynamic(t, config, valueType),
	})
	if err != nil {
		t.Fatalf("PlanResourceChange: %v", err)
	}
	for _, diagnostic := range plan.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("plan removal: %s", diagnostic.Summary)
		}
	}
	planned, err := msgpack.Unmarshal(plan.PlannedState.MsgPack, valueType)
	if err != nil {
		t.Fatalf("read planned removal state: %v", err)
	}
	plannedOptions := planned.GetAttr("alarm_options")
	if !plannedOptions.IsKnown() || plannedOptions.IsNull() || plannedOptions.LengthInt() != 1 {
		t.Fatalf("planned alarm_options = %#v, want one block with period 60", plannedOptions)
	}
	plannedPeriod := plannedOptions.Index(cty.NumberIntVal(0)).GetAttr("period")
	if !plannedPeriod.Equals(cty.NumberIntVal(60)).True() {
		t.Fatalf("planned removal period = %#v, want 60", plannedPeriod)
	}

	applied, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_ess_scaling_rule",
		PriorState:     prior,
		PlannedState:   plan.PlannedState,
		Config:         scalingRuleProtocolDynamic(t, config, valueType),
		PlannedPrivate: plan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange: %v", err)
	}
	for _, diagnostic := range applied.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("apply removal: %s", diagnostic.Summary)
		}
	}
	modifies := recorder.callsFor("ModifyScalingRule")
	if len(modifies) != 1 || modifies[0].Get("AlarmOptions.Period") != "60" {
		t.Fatalf("protocol removal ModifyScalingRule = %#v, want one reset to 60", modifies)
	}
	newState, err := msgpack.Unmarshal(applied.NewState.MsgPack, valueType)
	if err != nil {
		t.Fatalf("read applied removal state: %v", err)
	}
	newOptions := newState.GetAttr("alarm_options")
	if !plannedOptions.Equals(newOptions).True() {
		t.Fatalf("planned alarm_options = %#v, applied = %#v", plannedOptions, newOptions)
	}
	if newState.GetAttr("alarm_options_configured").True() {
		t.Fatal("explicitly removed alarm_options must clear the configured marker")
	}

	secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_ess_scaling_rule",
		PriorState:       applied.NewState,
		ProposedNewState: applied.NewState,
		Config:           scalingRuleProtocolDynamic(t, config, valueType),
	})
	if err != nil {
		t.Fatalf("second PlanResourceChange: %v", err)
	}
	for _, diagnostic := range secondPlan.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("second removal plan: %s", diagnostic.Summary)
		}
	}
	secondPlanned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
	if err != nil {
		t.Fatalf("read second planned state: %v", err)
	}
	if !secondPlanned.Equals(newState).True() {
		t.Fatalf("default period removal must converge: prior=%#v planned=%#v", newState, secondPlanned)
	}
}

func TestUnitAliCloudScalingRuleAlarmOptionsValidation(t *testing.T) {
	res := scalingRuleUnitResource(t)
	for _, ruleType := range []string{"SimpleScalingRule", "StepScalingRule", "PredictiveScalingRule"} {
		t.Run(ruleType, func(t *testing.T) {
			client, recorder := newScalingRuleUnitClient(t)
			config := map[string]interface{}{
				"scaling_group_id":  "asg-mock",
				"scaling_rule_type": ruleType,
				"alarm_options": []interface{}{
					map[string]interface{}{"period": 300},
				},
			}
			state := &sdktf.InstanceState{RawConfig: scalingRuleUnitRawConfig(t, res, config)}
			_, err := res.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), client)
			if err == nil || !strings.Contains(err.Error(), "`alarm_options`") || !strings.Contains(err.Error(), "TargetTrackingScalingRule") {
				t.Fatalf("expected the alarm_options target-tracking constraint, got %v", err)
			}
			if len(recorder.callsFor("CreateScalingRule")) != 0 || len(recorder.callsFor("ModifyScalingRule")) != 0 {
				t.Fatal("invalid alarm_options configuration must not issue a write request")
			}
		})
	}
	t.Run("unknown plan resolves to SimpleScalingRule at apply", func(t *testing.T) {
		client, recorder := newScalingRuleUnitClient(t)
		resolvedConfig := map[string]interface{}{
			"scaling_group_id":  "asg-mock",
			"scaling_rule_type": "SimpleScalingRule",
			"alarm_options": []interface{}{
				map[string]interface{}{"period": 300},
			},
		}
		resolvedRaw := scalingRuleUnitRawConfig(t, res, resolvedConfig)
		rawAttributes := resolvedRaw.AsValueMap()
		rawAttributes["scaling_rule_type"] = cty.UnknownVal(cty.String)
		unknownRaw := cty.ObjectVal(rawAttributes)
		resourceConfig := sdktf.NewResourceConfigShimmed(unknownRaw, res.CoreConfigSchema())
		state := &sdktf.InstanceState{RawConfig: unknownRaw}
		diff, err := res.Diff(context.Background(), state, resourceConfig, client)
		if err != nil || diff == nil {
			t.Fatalf("diff unknown scaling_rule_type: %#v, %v", diff, err)
		}
		typeDiff := diff.Attributes["scaling_rule_type"]
		if typeDiff == nil {
			t.Fatal("expected a scaling_rule_type diff for the unknown plan value")
		}
		typeDiff.New = "SimpleScalingRule"
		typeDiff.NewComputed = false
		diff.RawConfig = resolvedRaw
		_, diags := res.Apply(context.Background(), state, diff, client)
		if !diags.HasError() || !strings.Contains(diags[0].Summary, "alarm_options") {
			t.Fatalf("apply resolved non-target alarm options: %v", diags)
		}
		if len(recorder.callsFor("CreateScalingRule")) != 0 {
			t.Fatal("resolved invalid alarm_options configuration must not issue CreateScalingRule")
		}
	})
}

func TestUnitAliCloudScalingRuleAlarmOptionsDefault(t *testing.T) {
	res := scalingRuleUnitResource(t)
	client, recorder := newScalingRuleUnitClient(t)
	config := map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
	}
	state := &sdktf.InstanceState{RawConfig: scalingRuleUnitRawConfig(t, res, config)}
	diff, err := res.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), client)
	if err != nil || diff == nil {
		t.Fatalf("diff default scaling rule: %#v, %v", diff, err)
	}
	normalState, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("apply default scaling rule: %v", diags)
	}
	if normalState.Attributes["alarm_options.#"] != "1" || normalState.Attributes["alarm_options.0.period"] != "60" {
		t.Fatalf("normal state = %#v, want default alarm period 60", normalState.Attributes)
	}

	data := res.Data(nil)
	data.SetId("asr-mock")
	imported, err := res.Importer.State(data, client)
	if err != nil || len(imported) != 1 {
		t.Fatalf("unexpected import result: %#v, %v", imported, err)
	}
	importedState, diags := res.RefreshWithoutUpgrade(context.Background(), imported[0].State(), client)
	if diags.HasError() {
		t.Fatalf("refresh default imported scaling rule: %v", diags)
	}
	for _, key := range []string{"alarm_options.#", "alarm_options.0.period"} {
		if importedState.Attributes[key] != normalState.Attributes[key] {
			t.Fatalf("imported %s = %q, normal state = %q", key, importedState.Attributes[key], normalState.Attributes[key])
		}
	}
	normalState.RawConfig = scalingRuleUnitRawConfig(t, res, config)
	diff, err = res.Diff(context.Background(), normalState, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("diff default alarm options: %v", err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("unconfigured computed default must not produce a diff: %#v", diff)
	}
	creates := recorder.callsFor("CreateScalingRule")
	if len(creates) != 1 || creates[0].Has("AlarmOptions.Period") {
		t.Fatalf("default create calls = %#v, want no AlarmOptions.Period override", creates)
	}
}

func TestUnitAliCloudScalingRuleAlarmOptionsStateUpgradeV0(t *testing.T) {
	res := scalingRuleUnitResource(t)
	if res.SchemaVersion != 1 || len(res.StateUpgraders) != 1 || res.StateUpgraders[0].Version != 0 {
		t.Fatalf("unexpected scaling rule state version: %#v", res.StateUpgraders)
	}
	for _, testCase := range []struct {
		name         string
		alarmOptions interface{}
		marker       interface{}
		want         bool
	}{
		{name: "preserves configured", alarmOptions: []interface{}{map[string]interface{}{"period": 300}}, marker: true, want: true},
		{name: "preserves unconfigured", alarmOptions: []interface{}{map[string]interface{}{"period": 15}}, marker: false, want: false},
		{name: "ambiguous legacy state defaults to unconfigured", alarmOptions: []interface{}{map[string]interface{}{"period": 300}}, want: false},
		{name: "unconfigured", alarmOptions: nil, want: false},
		{name: "empty list", alarmOptions: []interface{}{}, want: false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			rawState := map[string]interface{}{}
			if testCase.alarmOptions != nil {
				rawState["alarm_options"] = testCase.alarmOptions
			}
			if testCase.marker != nil {
				rawState["alarm_options_configured"] = testCase.marker
			}
			upgraded, err := res.StateUpgraders[0].Upgrade(context.Background(), rawState, nil)
			if err != nil {
				t.Fatalf("upgrade state: %v", err)
			}
			if upgraded["alarm_options_configured"] != testCase.want {
				t.Fatalf("upgraded marker = %#v, want %t", upgraded["alarm_options_configured"], testCase.want)
			}
		})
	}
}

func TestUnitAliCloudScalingRuleAlarmOptionsUnconfiguredImport(t *testing.T) {
	res := scalingRuleUnitResource(t)
	client, recorder := newScalingRuleUnitClient(t)
	recorder.setAlarmPeriods(15)

	data := res.Data(nil)
	data.SetId("asr-mock")
	imported, err := res.Importer.State(data, client)
	if err != nil || len(imported) != 1 {
		t.Fatalf("unexpected import result: %#v, %v", imported, err)
	}
	state, diags := res.RefreshWithoutUpgrade(context.Background(), imported[0].State(), client)
	if diags.HasError() {
		t.Fatalf("refresh imported scaling rule: %v", diags)
	}
	if state.Attributes["alarm_options.0.period"] != "15" || state.Attributes["alarm_options_configured"] != "false" {
		t.Fatalf("imported state = %#v, want unconfigured period 15", state.Attributes)
	}

	config := map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              25.5,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
	}
	state.RawConfig = scalingRuleUnitRawConfig(t, res, config)
	diff, err := res.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), client)
	if err != nil || diff == nil {
		t.Fatalf("diff unrelated update: %#v, %v", diff, err)
	}
	if periodDiff := diff.Attributes["alarm_options.0.period"]; periodDiff != nil {
		t.Fatalf("unconfigured import must preserve period 15, got %#v", periodDiff)
	}
	applied, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("apply unrelated update: %v", diags)
	}
	if applied.Attributes["alarm_options.0.period"] != "15" || applied.Attributes["alarm_options_configured"] != "false" {
		t.Fatalf("applied state = %#v, want unconfigured period 15", applied.Attributes)
	}
	modifies := recorder.callsFor("ModifyScalingRule")
	if len(modifies) != 1 || modifies[0].Get("TargetValue") != "25.500000" {
		t.Fatalf("ModifyScalingRule calls = %#v, want one target value update", modifies)
	}
	if modifies[0].Has("AlarmOptions.Period") {
		t.Fatalf("unconfigured import must not reset AlarmOptions.Period, got %q", modifies[0].Get("AlarmOptions.Period"))
	}
}

func TestUnitAliCloudScalingRuleAlarmOptionsProtocolUpgradeUnconfigured(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		setMarker bool
	}{
		{name: "absent marker"},
		{name: "existing false marker", setMarker: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			res := scalingRuleUnitResource(t)
			client, recorder := newScalingRuleUnitClient(t)
			recorder.setAlarmPeriods(15)
			provider := &schema.Provider{
				ResourcesMap: map[string]*schema.Resource{"alicloud_ess_scaling_rule": res},
				ConfigureContextFunc: func(context.Context, *schema.ResourceData) (interface{}, diag.Diagnostics) {
					return client, nil
				},
			}
			if diags := provider.Configure(context.Background(), sdktf.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
				t.Fatalf("configure provider: %v", diags)
			}
			server := schema.NewGRPCProviderServer(provider)
			valueType := res.CoreConfigSchema().ImpliedType()
			rawState := map[string]interface{}{
				"id":                        "asr-mock",
				"scaling_group_id":          "asg-mock",
				"scaling_rule_type":         "TargetTrackingScalingRule",
				"metric_name":               "CpuUtilization",
				"target_value":              20.1,
				"disable_scale_in":          false,
				"estimated_instance_warmup": 200,
				"alarm_options": []interface{}{
					map[string]interface{}{"period": 15},
				},
			}
			if testCase.setMarker {
				rawState["alarm_options_configured"] = false
			}
			rawJSON, err := json.Marshal(rawState)
			if err != nil {
				t.Fatalf("marshal legacy state: %v", err)
			}
			upgraded, err := server.UpgradeResourceState(context.Background(), &tfprotov5.UpgradeResourceStateRequest{
				TypeName: "alicloud_ess_scaling_rule",
				Version:  0,
				RawState: &tfprotov5.RawState{JSON: rawJSON},
			})
			if err != nil {
				t.Fatalf("UpgradeResourceState: %v", err)
			}
			for _, diagnostic := range upgraded.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					t.Fatalf("upgrade unconfigured state: %s", diagnostic.Summary)
				}
			}
			upgradedState, err := msgpack.Unmarshal(upgraded.UpgradedState.MsgPack, valueType)
			if err != nil {
				t.Fatalf("read upgraded state: %v", err)
			}
			proposedAttributes := upgradedState.AsValueMap()
			proposedAttributes["target_value"] = cty.NumberFloatVal(25.5)
			proposed := cty.ObjectVal(proposedAttributes)
			config := scalingRuleUnitRawConfig(t, res, map[string]interface{}{
				"scaling_group_id":          "asg-mock",
				"scaling_rule_type":         "TargetTrackingScalingRule",
				"metric_name":               "CpuUtilization",
				"target_value":              25.5,
				"disable_scale_in":          false,
				"estimated_instance_warmup": 200,
			})
			plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_ess_scaling_rule",
				PriorState:       upgraded.UpgradedState,
				ProposedNewState: scalingRuleProtocolDynamic(t, proposed, valueType),
				Config:           scalingRuleProtocolDynamic(t, config, valueType),
			})
			if err != nil {
				t.Fatalf("plan unrelated update: %v", err)
			}
			for _, diagnostic := range plan.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					t.Fatalf("plan unrelated update: %s", diagnostic.Summary)
				}
			}
			planned, err := msgpack.Unmarshal(plan.PlannedState.MsgPack, valueType)
			if err != nil {
				t.Fatalf("read planned state: %v", err)
			}
			plannedOptions := planned.GetAttr("alarm_options")
			plannedPeriod := plannedOptions.Index(cty.NumberIntVal(0)).GetAttr("period")
			if !plannedPeriod.Equals(cty.NumberIntVal(15)).True() || planned.GetAttr("alarm_options_configured").True() {
				t.Fatalf("unconfigured upgrade must preserve period 15 and false marker: %#v", planned)
			}
			if !planned.GetAttr("target_value").Equals(cty.NumberFloatVal(25.5)).True() {
				t.Fatalf("unrelated target_value update missing from plan: %#v", planned)
			}
			applied, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName:       "alicloud_ess_scaling_rule",
				PriorState:     upgraded.UpgradedState,
				PlannedState:   plan.PlannedState,
				Config:         scalingRuleProtocolDynamic(t, config, valueType),
				PlannedPrivate: plan.PlannedPrivate,
			})
			if err != nil {
				t.Fatalf("apply unrelated update: %v", err)
			}
			for _, diagnostic := range applied.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					t.Fatalf("apply unrelated update: %s", diagnostic.Summary)
				}
			}
			modifies := recorder.callsFor("ModifyScalingRule")
			if len(modifies) != 1 || modifies[0].Get("TargetValue") != "25.500000" || modifies[0].Has("AlarmOptions.Period") {
				t.Fatalf("unconfigured upgrade ModifyScalingRule = %#v, want target value only", modifies)
			}
			secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_ess_scaling_rule",
				PriorState:       applied.NewState,
				ProposedNewState: applied.NewState,
				Config:           scalingRuleProtocolDynamic(t, config, valueType),
			})
			if err != nil {
				t.Fatalf("second PlanResourceChange: %v", err)
			}
			for _, diagnostic := range secondPlan.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					t.Fatalf("second unrelated plan: %s", diagnostic.Summary)
				}
			}
			secondPlanned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
			if err != nil {
				t.Fatalf("read second planned state: %v", err)
			}
			appliedState, err := msgpack.Unmarshal(applied.NewState.MsgPack, valueType)
			if err != nil || !secondPlanned.Equals(appliedState).True() {
				t.Fatalf("unconfigured upgrade must converge: applied=%#v planned=%#v, err=%v", appliedState, secondPlanned, err)
			}
		})
	}
}

func TestUnitAliCloudScalingRuleAlarmOptionsNonTargetImport(t *testing.T) {
	res := scalingRuleUnitResource(t)
	for _, periods := range [][]int{{300}, {15, 300}} {
		t.Run(fmt.Sprint(periods), func(t *testing.T) {
			client, recorder := newScalingRuleUnitClient(t)
			recorder.setScalingRuleType("SimpleScalingRule")
			recorder.setAlarmPeriods(periods...)
			data := res.Data(nil)
			data.SetId("asr-mock")
			imported, err := res.Importer.State(data, client)
			if err != nil || len(imported) != 1 {
				t.Fatalf("unexpected import result: %#v, %v", imported, err)
			}
			state, diags := res.RefreshWithoutUpgrade(context.Background(), imported[0].State(), client)
			if diags.HasError() {
				t.Fatalf("refresh non-target scaling rule: %v", diags)
			}
			assertNoAlarmOptions := func(state *sdktf.InstanceState) {
				t.Helper()
				for key := range state.Attributes {
					if key == "alarm_options.#" || strings.HasPrefix(key, "alarm_options.") {
						t.Fatalf("ordinary alarms must not populate target-only alarm_options: %#v", state.Attributes)
					}
				}
			}
			assertNoAlarmOptions(state)
			describes := recorder.callsFor("DescribeScalingRules")
			if len(describes) != 1 || describes[0].Get("ShowAlarmRules") != "true" {
				t.Fatalf("import DescribeScalingRules calls = %#v, want an alarm-aware read", describes)
			}
			state, diags = res.RefreshWithoutUpgrade(context.Background(), state, client)
			if diags.HasError() {
				t.Fatalf("second non-target refresh: %v", diags)
			}
			assertNoAlarmOptions(state)
		})
	}
}

func TestUnitAliCloudScalingRuleAlarmOptionsRead(t *testing.T) {
	res := scalingRuleUnitResource(t)
	client, recorder := newScalingRuleUnitClient(t)
	recorder.setAlarmPeriods(300)

	data := res.Data(nil)
	data.SetId("asr-mock")
	imported, err := res.Importer.State(data, client)
	if err != nil || len(imported) != 1 {
		t.Fatalf("unexpected import result: %#v, %v", imported, err)
	}
	state := imported[0].State()
	state, diags := res.RefreshWithoutUpgrade(context.Background(), state, client)
	if diags.HasError() {
		t.Fatalf("refresh imported scaling rule: %v", diags)
	}
	if state.Attributes["alarm_options.#"] != "1" || state.Attributes["alarm_options.0.period"] != "300" {
		t.Fatalf("imported state = %#v, want alarm period 300", state.Attributes)
	}
	describes := recorder.callsFor("DescribeScalingRules")
	if len(describes) != 1 || describes[0].Get("ShowAlarmRules") != "true" {
		t.Fatalf("DescribeScalingRules calls = %#v, want one alarm-aware read", describes)
	}

	recorder.setAlarmPeriods(15)
	state, diags = res.RefreshWithoutUpgrade(context.Background(), state, client)
	if diags.HasError() {
		t.Fatalf("refresh drifted scaling rule: %v", diags)
	}
	if state.Attributes["alarm_options.0.period"] != "15" {
		t.Fatalf("drifted state = %#v, want alarm period 15", state.Attributes)
	}
	config := map[string]interface{}{
		"scaling_group_id":          "asg-mock",
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              20.1,
		"disable_scale_in":          false,
		"estimated_instance_warmup": 200,
		"alarm_options": []interface{}{
			map[string]interface{}{"period": 300},
		},
	}
	state.RawConfig = scalingRuleUnitRawConfig(t, res, config)
	diff, err := res.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("diff drifted scaling rule: %v", err)
	}
	if diff == nil {
		t.Fatal("expected remote alarm period drift to produce a diff")
	}
	periodDiff := diff.Attributes["alarm_options.0.period"]
	if periodDiff == nil || periodDiff.Old != "15" || periodDiff.New != "300" {
		t.Fatalf("drift period diff = %#v, want 15 -> 300", periodDiff)
	}

	recorder.setAlarmPeriods(15, 300)
	state, diags = res.RefreshWithoutUpgrade(context.Background(), state, client)
	if diags.HasError() {
		t.Fatalf("refresh mixed alarm periods: %v", diags)
	}
	if state.Attributes["alarm_options.#"] != "0" {
		t.Fatalf("mixed periods must not select an arbitrary alarm: %#v", state.Attributes)
	}

	for _, responseMode := range []string{"missing_alarms", "empty_alarms", "missing_periods"} {
		state.Attributes["alarm_options.#"] = "1"
		state.Attributes["alarm_options.0.period"] = "300"
		recorder.setAlarmResponseMode(responseMode)
		state, diags = res.RefreshWithoutUpgrade(context.Background(), state, client)
		if diags.HasError() {
			t.Fatalf("refresh %s response: %v", responseMode, diags)
		}
		if state.Attributes["alarm_options.#"] != "0" {
			t.Fatalf("%s response left stale alarm options: %#v", responseMode, state.Attributes)
		}
	}
}

type scalingRuleRequestRecorder struct {
	mu                sync.Mutex
	calls             []url.Values
	alarmPeriods      []int
	alarmResponseMode string
	scalingRuleType   string
}

func cloneScalingRuleValues(call url.Values) url.Values {
	clone := make(url.Values, len(call))
	for key, values := range call {
		clone[key] = append([]string(nil), values...)
	}
	return clone
}

func (r *scalingRuleRequestRecorder) add(call url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, cloneScalingRuleValues(call))
}

func (r *scalingRuleRequestRecorder) callsFor(action string) []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	calls := make([]url.Values, 0)
	for _, call := range r.calls {
		if call.Get("Action") == action {
			calls = append(calls, cloneScalingRuleValues(call))
		}
	}
	return calls
}

func (r *scalingRuleRequestRecorder) setAlarmPeriods(periods ...int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.alarmPeriods = append([]int(nil), periods...)
	r.alarmResponseMode = ""
}

func (r *scalingRuleRequestRecorder) setAlarmResponseMode(mode string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.alarmResponseMode = mode
}

func (r *scalingRuleRequestRecorder) currentAlarmResponse() ([]int, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]int(nil), r.alarmPeriods...), r.alarmResponseMode
}

func (r *scalingRuleRequestRecorder) setScalingRuleType(ruleType string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.scalingRuleType = ruleType
}

func (r *scalingRuleRequestRecorder) currentScalingRuleType() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.scalingRuleType
}

func newScalingRuleUnitClient(t *testing.T) (*client.AliyunClient, *scalingRuleRequestRecorder) {
	t.Helper()
	recorder := &scalingRuleRequestRecorder{
		alarmPeriods:    []int{60, 60},
		scalingRuleType: "TargetTrackingScalingRule",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		recorder.add(r.Form)
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateScalingRule":
			if rawPeriod := r.Form.Get("AlarmOptions.Period"); rawPeriod != "" {
				period, err := strconv.Atoi(rawPeriod)
				if err != nil {
					t.Errorf("parse alarm period: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				recorder.setAlarmPeriods(period)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "mock", "ScalingRuleId": "asr-mock"})
		case "ModifyScalingRule":
			if r.Form.Has("AlarmOptions.Period") {
				period, err := strconv.Atoi(r.Form.Get("AlarmOptions.Period"))
				if err != nil {
					t.Errorf("parse alarm period: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				recorder.setAlarmPeriods(period)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "mock"})
		case "DescribeScalingRules":
			rule := map[string]interface{}{
				"ScalingRuleId":   "asr-mock",
				"ScalingGroupId":  "asg-mock",
				"ScalingRuleType": recorder.currentScalingRuleType(),
			}
			if r.Form.Get("ShowAlarmRules") == "true" {
				periods, responseMode := recorder.currentAlarmResponse()
				switch responseMode {
				case "missing_alarms":
				case "empty_alarms":
					rule["Alarms"] = map[string]interface{}{"Alarm": []map[string]interface{}{}}
				case "missing_periods":
					rule["Alarms"] = map[string]interface{}{"Alarm": []map[string]interface{}{{}, {}}}
				default:
					alarms := make([]map[string]interface{}, 0, len(periods))
					for _, period := range periods {
						alarms = append(alarms, map[string]interface{}{"Period": period})
					}
					rule["Alarms"] = map[string]interface{}{"Alarm": alarms}
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "mock",
				"ScalingRules": map[string]interface{}{
					"ScalingRule": []map[string]interface{}{rule},
				},
			})
		default:
			t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unit-test"}`))
		}
	}))
	t.Cleanup(server.Close)
	endpoints := &sync.Map{}
	endpoints.Store("ess", strings.TrimPrefix(server.URL, "http://"))
	staticCredential, err := credential.NewCredential(new(credential.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	config := &tfconfig.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	return client, recorder
}

func TestAccAliCloudEssScalingRule_target_tracking_rule_alarm_hybrid_metrics_update(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":          acctest.CHECKSET,
		"scaling_rule_type":         "TargetTrackingScalingRule",
		"metric_name":               "CpuUtilization",
		"target_value":              "20.1",
		"metric_type":               "system",
		"disable_scale_in":          "false",
		"estimated_instance_warmup": "200",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssTargetTrackingScalingRuleAlarmDimension-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssTargetTrackingScalingRuleWithHybridMetrics)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"target_value":              "20.1",
					"metric_name":               "CpuUtilization",
					"disable_scale_in":          "false",
					"metric_type":               "system",
					"estimated_instance_warmup": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":         "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":        "TargetTrackingScalingRule",
					"target_value":             "20.1",
					"hybrid_monitor_namespace": "${alicloud_cms_namespace.default.id}",
					"metric_type":              "hybrid",
					"hybrid_metrics": []map[string]interface{}{
						{
							"id":          "a",
							"metric_name": "AliyunEcs_CPUUtilization",
							"statistic":   "Average",
							"dimensions": []map[string]interface{}{
								{
									"dimension_key":   "rmgroup_id",
									"dimension_value": "rg-acfmzzcoi46voaq",
								},
								{
									"dimension_key":   "tag_ESS",
									"dimension_value": "ESS",
								},
								{
									"dimension_key":   "regionId",
									"dimension_value": "cn-beijing",
								},
							},
						},
						{
							"id":         "Expression",
							"expression": "a*2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"metric_type":              "hybrid",
						"hybrid_monitor_namespace": acctest.CHECKSET,
						"hybrid_metrics.#":         "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":         "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":        "TargetTrackingScalingRule",
					"target_value":             "20.1",
					"metric_type":              "hybrid",
					"hybrid_monitor_namespace": "${alicloud_cms_namespace.default1.id}",
					"hybrid_metrics": []map[string]interface{}{
						{
							"id":          "a",
							"metric_name": "AliyunEcs_CPUUtilization",
							"statistic":   "Average",
							"dimensions": []map[string]interface{}{
								{
									"dimension_key":   "rmgroup_id",
									"dimension_value": "rg-acfmzzcoi46voaq",
								},
								{
									"dimension_key":   "tag_ESS",
									"dimension_value": "ESS",
								},
								{
									"dimension_key":   "regionId",
									"dimension_value": "cn-beijing",
								},
							},
						},
						{
							"id":          "b",
							"metric_name": "AliyunEcs_DiskReadBPS",
							"statistic":   "Average",
							"dimensions": []map[string]interface{}{
								{
									"dimension_key":   "regionId",
									"dimension_value": "cn-hongkong",
								},
								{
									"dimension_key":   "rmgroup_name",
									"dimension_value": "ESS",
								},
								{
									"dimension_key":   "tag_ESS",
									"dimension_value": "cn-beijing",
								},
							},
						},
						{
							"id":         "Expression",
							"expression": "(a+b)*2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"metric_type":              "hybrid",
						"hybrid_monitor_namespace": acctest.CHECKSET,
						"hybrid_metrics.#":         "3",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudEssScalingRule_target_tracking_rule_alarm_hybrid_metrics_create(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":         acctest.CHECKSET,
		"scaling_rule_type":        "TargetTrackingScalingRule",
		"target_value":             "20.1",
		"disable_scale_in":         "false",
		"hybrid_monitor_namespace": acctest.CHECKSET,
		"metric_type":              "hybrid",
		"hybrid_metrics.#":         "2",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssTargetTrackingScalingRuleAlarmDimension-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssTargetTrackingScalingRuleWithHybridMetrics)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":         "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":        "TargetTrackingScalingRule",
					"target_value":             "20.1",
					"hybrid_monitor_namespace": "${alicloud_cms_namespace.default.id}",
					"metric_type":              "hybrid",
					"hybrid_metrics": []map[string]interface{}{
						{
							"id":          "a",
							"metric_name": "AliyunEcs_CPUUtilization",
							"statistic":   "Average",
							"dimensions": []map[string]interface{}{
								{
									"dimension_key":   "rmgroup_id",
									"dimension_value": "rg-acfmzzcoi46voaq1",
								},
								{
									"dimension_key":   "tag_ESS1",
									"dimension_value": "ESS",
								},
								{
									"dimension_key":   "regionId1",
									"dimension_value": "cn-beijing",
								},
							},
						},
						{
							"id":         "Expression",
							"expression": "a*2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

func TestAccAliCloudEssScalingRule_step_rule_basic(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":  acctest.CHECKSET,
		"scaling_rule_type": "StepScalingRule",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssStepScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssStepScalingRuleUpdate_step)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "StepScalingRule",
					"adjustment_type":           "TotalCapacity",
					"estimated_instance_warmup": "200",
					"step_adjustment": []map[string]interface{}{
						{
							"metric_interval_lower_bound": "10.3",
							"metric_interval_upper_bound": "20.1",
							"scaling_adjustment":          "1",
						},
						{
							"metric_interval_lower_bound": "20.1",
							"scaling_adjustment":          "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"step_adjustment"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "StepScalingRule",
					"adjustment_type":           "TotalCapacity",
					"estimated_instance_warmup": "200",
					"step_adjustment": []map[string]interface{}{
						{
							"metric_interval_lower_bound": "5.32",
							"metric_interval_upper_bound": "20.1",
							"scaling_adjustment":          "1",
						},
						{
							"metric_interval_lower_bound": "20.1",
							"metric_interval_upper_bound": "22.1",
							"scaling_adjustment":          "2",
						},
						{
							"metric_interval_lower_bound": "22.1",
							"scaling_adjustment":          "3",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"step_adjustment.#": "3",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudEssScalingRuleMulti(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default.9"
	basicMap := map[string]string{
		"scaling_group_id": acctest.CHECKSET,
		"adjustment_type":  "TotalCapacity",
		"adjustment_value": "1",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssScalingRuleConfigMulti)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"count":            "10",
					"scaling_group_id": "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":  "TotalCapacity",
					"adjustment_value": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}
func TestAccAliCloudEssScalingSimpleRule_minAdjustmentMagnitude(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":         acctest.CHECKSET,
		"adjustment_type":          "PercentChangeInCapacity",
		"adjustment_value":         "2",
		"min_adjustment_magnitude": "2",
		"cooldown":                 "0",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssScalingRuleConfig)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":         "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":          "PercentChangeInCapacity",
					"min_adjustment_magnitude": "2",
					"adjustment_value":         "2",
					"cooldown":                 "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":         "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":          "PercentChangeInCapacity",
					"adjustment_value":         "1",
					"min_adjustment_magnitude": "1",
					"cooldown":                 "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"min_adjustment_magnitude": "1",
						"adjustment_value":         "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":         "${alicloud_ess_scaling_group.default.id}",
					"adjustment_type":          "PercentChangeInCapacity",
					"adjustment_value":         "2",
					"cooldown":                 "0",
					"min_adjustment_magnitude": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(basicMap),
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
func TestAccAliCloudEssScalingStepRule_minAdjustmentMagnitude(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":  acctest.CHECKSET,
		"scaling_rule_type": "StepScalingRule",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssStepScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssStepScalingRuleUpdate_step)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "StepScalingRule",
					"min_adjustment_magnitude":  "2",
					"adjustment_type":           "PercentChangeInCapacity",
					"estimated_instance_warmup": "200",
					"step_adjustment": []map[string]interface{}{
						{
							"metric_interval_lower_bound": "10.3",
							"metric_interval_upper_bound": "20.1",
							"scaling_adjustment":          "1",
						},
						{
							"metric_interval_lower_bound": "20.1",
							"scaling_adjustment":          "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "StepScalingRule",
					"adjustment_type":           "PercentChangeInCapacity",
					"min_adjustment_magnitude":  "1",
					"estimated_instance_warmup": "200",
					"step_adjustment": []map[string]interface{}{
						{
							"metric_interval_lower_bound": "10.3",
							"metric_interval_upper_bound": "20.1",
							"scaling_adjustment":          "1",
						},
						{
							"metric_interval_lower_bound": "20.1",
							"scaling_adjustment":          "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"min_adjustment_magnitude": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"step_adjustment"},
			},
		},
	})
}

func TestAccAliCloudEssScalingTargetRule_scaleInEvaluationCountAndScaleOutEvaluationCount(t *testing.T) {
	var v ess.ScalingRule
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_scaling_rule.default"
	basicMap := map[string]string{
		"scaling_group_id":           acctest.CHECKSET,
		"scaling_rule_type":          "TargetTrackingScalingRule",
		"metric_name":                "CpuUtilization",
		"target_value":               "20.1",
		"estimated_instance_warmup":  "200",
		"scale_in_evaluation_count":  "15",
		"scale_out_evaluation_count": "3",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssTargetTrackingScalingRuleConfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssTargetTrackingScalingRuleConfig)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssScalingRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"metric_name":               "CpuUtilization",
					"target_value":              "20.1",
					"estimated_instance_warmup": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":          "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":         "TargetTrackingScalingRule",
					"metric_name":               "CpuUtilization",
					"target_value":              "20.1",
					"estimated_instance_warmup": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scale_in_evaluation_count":  acctest.CHECKSET,
						"scale_out_evaluation_count": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":           "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":          "TargetTrackingScalingRule",
					"metric_name":                "CpuUtilization",
					"target_value":               "20.1",
					"estimated_instance_warmup":  "200",
					"scale_in_evaluation_count":  "5",
					"scale_out_evaluation_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scale_in_evaluation_count":  "5",
						"scale_out_evaluation_count": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scaling_group_id":           "${alicloud_ess_scaling_group.default.id}",
					"scaling_rule_type":          "TargetTrackingScalingRule",
					"metric_name":                "CpuUtilization",
					"target_value":               "20.1",
					"estimated_instance_warmup":  "200",
					"scale_in_evaluation_count":  "15",
					"scale_out_evaluation_count": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(basicMap),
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
func testAccCheckEssScalingRuleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	essService := essservice.NewEssService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ess_scaling_rule" {
			continue
		}

		_, err := essService.DescribeEssScalingRule(rs.Primary.ID)

		// Verify the error is what we want
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
		return fmt.Errorf("Scaling rule %s still exists.", rs.Primary.ID)
	}

	return nil
}

func testAccEssScalingRuleConfig(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}
	data "alicloud_images" "default1" {
		name_regex  = "^centos.*_64"
  		most_recent = true
  		owners      = "system"
  		instance_type = "${data.alicloud_instance_types.default.instance_types.0.id}"
	}
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		vswitch_ids = ["${alicloud_vswitch.default.id}"]
		removal_policies = ["OldestInstance", "NewestInstance"]
	}

	resource "alicloud_ess_scaling_configuration" "default" {
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"

		image_id = "${data.alicloud_images.default1.images.0.id}"
		instance_type = "${data.alicloud_instance_types.default.instance_types.0.id}"
		security_group_id = "${alicloud_security_group.default.id}"
		force_delete = "true"
		system_disk_category = "cloud_efficiency"
	}
	`, EssInstanceCommonTestCase, name)
}

func testAccEssScalingRuleConfigMulti(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}
    data "alicloud_images" "default1" {
		name_regex  = "^centos.*_64"
  		most_recent = true
  		owners      = "system"
  		instance_type = "${data.alicloud_instance_types.default.instance_types.0.id}"
	}
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		vswitch_ids = ["${alicloud_vswitch.default.id}"]
		removal_policies = ["OldestInstance", "NewestInstance"]
	}

	resource "alicloud_ess_scaling_configuration" "default" {
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"

		image_id = "${data.alicloud_images.default1.images.0.id}"
		instance_type = "${data.alicloud_instance_types.default.instance_types.0.id}"
		security_group_id = "${alicloud_security_group.default.id}"
		force_delete = "true"
		system_disk_category = "cloud_efficiency"
	}

	`, EssInstanceCommonTestCase, name)
}

func testAccEssTargetTrackingScalingRuleConfig(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}

	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		vswitch_ids = ["${alicloud_vswitch.default.id}"]
	}
	`, EssInstanceCommonTestCase, name)
}

func testAccEssTargetTrackingScalingRuleWithAlarmDimension(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}

	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		vswitch_ids = ["${alicloud_vswitch.default.id}"]
	}

    resource "alicloud_alb_server_group" "default" {
		server_group_name = "test"
		vpc_id = "${alicloud_vpc.default.id}"
		health_check_config {
		  health_check_enabled = "false"
		}
		slow_start_config {
		  slow_start_duration = 30
		  slow_start_enabled  = "true"
	    }
       connection_drain_config {
		  connection_drain_enabled = "true"
		  connection_drain_timeout = 300
       }
		sticky_session_config {
		  sticky_session_enabled = true
		  cookie                 = "tf-testAcc"
		  sticky_session_type    = "Server"
	  }
	}
	
	resource "alicloud_alb_server_group" "default1" {
		server_group_name = "test1"
		vpc_id = "${alicloud_vpc.default.id}"
		health_check_config {
		  health_check_enabled = "false"
		}
		slow_start_config {
		  slow_start_duration = 30
		  slow_start_enabled  = "true"
	    }
       connection_drain_config {
		  connection_drain_enabled = "true"
		  connection_drain_timeout = 300
       }
		sticky_session_config {
		  sticky_session_enabled = true
		  cookie                 = "tf-testAcc"
		  sticky_session_type    = "Server"
	  }
	}
	`, EssInstanceCommonTestCase, name)
}

func testAccEssTargetTrackingScalingRuleWithHybridMetrics(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}

	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		vswitch_ids = ["${alicloud_vswitch.default.id}"]
	}
    data "alicloud_account" "default" {}

	resource "alicloud_cms_namespace" "default" {
	  description   = "ttt"
	  namespace     = "ttt"
	  specification = "cms.s1.large"
	}
	resource "alicloud_cms_namespace" "default1" {
	  description   = "ttt1"
	  namespace     = "ttt1"
	  specification = "cms.s1.large"
	}
	
resource "alicloud_cms_hybrid_monitor_fc_task" "default" {
  namespace      = alicloud_cms_namespace.default.id
  yarm_config    = <<EOF
---
products:
- namespace: "acs_ecs_dashboard"
  metric_info:
  - metric_list:
    - "CPUUtilization"
    - "DiskReadBPS"
    - "InternetOut"
    - "IntranetOut"
    - "cpu_idle"
    - "cpu_system"
    - "cpu_total"
    - "diskusage_utilization"
- namespace: "acs_rds_dashboard"
  metric_info:
  - metric_list:
    - "MySQL_QPS"
    - "MySQL_TPS"
EOF
  target_user_id = data.alicloud_account.default.id
}
	`, EssInstanceCommonTestCase, name)
}

func testAccEssStepScalingRuleUpdate_step(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}

	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		vswitch_ids = ["${alicloud_vswitch.default.id}"]
	}

	`, EssInstanceCommonTestCase, name)
}
