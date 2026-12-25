package autoscaling_test

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/cms"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfcacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const alarmTaskResourceId = "alicloud_auto_scaling_alarm_task.default"

// alarmTaskTestDependencies provisions the scaling group and scaling rules the
// alarm task targets. min_size is 0 so the group does not create ECS instances.
const alarmTaskTestDependencies = `
data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}

resource "alicloud_ess_scaling_group" "default" {
  min_size           = 0
  max_size           = 1
  scaling_group_name = var.name
  removal_policies   = ["OldestInstance", "NewestInstance"]
  vswitch_ids        = [alicloud_vswitch.default.id]
}

resource "alicloud_ess_scaling_group" "new" {
  min_size           = 0
  max_size           = 1
  scaling_group_name = "${var.name}-new"
  removal_policies   = ["OldestInstance", "NewestInstance"]
  vswitch_ids        = [alicloud_vswitch.default.id]
}

resource "alicloud_ess_scaling_rule" "first" {
  scaling_rule_name = "${var.name}-first"
  scaling_group_id  = alicloud_ess_scaling_group.default.id
  adjustment_type   = "TotalCapacity"
  adjustment_value  = 1
  cooldown          = 60
}

resource "alicloud_ess_scaling_rule" "second" {
  scaling_rule_name = "${var.name}-second"
  scaling_group_id  = alicloud_ess_scaling_group.default.id
  adjustment_type   = "TotalCapacity"
  adjustment_value  = 1
  cooldown          = 60
}

resource "alicloud_ess_scaling_rule" "new" {
  scaling_rule_name = "${var.name}-new"
  scaling_group_id  = alicloud_ess_scaling_group.new.id
  adjustment_type   = "TotalCapacity"
  adjustment_value  = 1
  cooldown          = 60
}
`

func alarmTaskTestConfig(name, body string) string {
	return fmt.Sprintf(`variable "name" {
  default = "%s"
}
%s
%s
`, name, alarmTaskTestDependencies, body)
}

func alarmTaskCaptureId(ids *[]string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[alarmTaskResourceId]
		if !ok {
			return fmt.Errorf("%s is not present in state", alarmTaskResourceId)
		}
		*ids = append(*ids, rs.Primary.ID)
		return nil
	}
}

// alarmTaskCheckCreatedId proves an in-place update keeps the alarm task id
// created by the first step, so a replacement cannot be mistaken for an update.
func alarmTaskCheckCreatedId(ids *[]string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		if len(*ids) == 0 {
			return fmt.Errorf("no alarm task id was captured before the in-place update")
		}
		rs, ok := state.RootModule().Resources[alarmTaskResourceId]
		if !ok {
			return fmt.Errorf("%s is not present in state", alarmTaskResourceId)
		}
		if rs.Primary.ID != (*ids)[0] {
			return fmt.Errorf("in-place update changed alarm task id from %s to %s", (*ids)[0], rs.Primary.ID)
		}
		return nil
	}
}

// alarmTaskCheckReplacedId proves a replacement produces a new alarm task id
// instead of reusing an id captured from an earlier step.
func alarmTaskCheckReplacedId(ids *[]string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[alarmTaskResourceId]
		if !ok {
			return fmt.Errorf("%s is not present in state", alarmTaskResourceId)
		}
		for _, id := range *ids {
			if id == rs.Primary.ID {
				return fmt.Errorf("replacement reused alarm task id %s", id)
			}
		}
		return nil
	}
}

func alarmTaskRawListItems(raw interface{}) []interface{} {
	if list, ok := raw.([]interface{}); ok {
		return list
	}
	if object, ok := raw.(map[string]interface{}); ok {
		if list, ok := object["Alarm"].([]interface{}); ok {
			return list
		}
	}
	return nil
}

func alarmTaskRawInt(raw interface{}) (int, bool) {
	switch value := raw.(type) {
	case float64:
		return int(value), true
	case int:
		return value, true
	case int64:
		return int(value), true
	case string:
		var parsed int
		if _, err := fmt.Sscanf(value, "%d", &parsed); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

// alarmTaskRawListAlarmTasks walks DescribeAlarms for a scaling group through
// the raw client, independently of the resource implementation under test.
func alarmTaskRawListAlarmTasks(ctx context.Context, client *tfclient.AliyunClient, scalingGroupId, metricType string) ([]interface{}, error) {
	var items []interface{}
	for page := 1; page <= 40; page++ {
		request := map[string]interface{}{
			"RegionId":       client.RegionId,
			"ScalingGroupId": scalingGroupId,
			"MetricType":     metricType,
			"PageNumber":     page,
			"PageSize":       50,
		}
		response, err := client.RpcPostWithContext(ctx, "Ess", "2022-02-22", "DescribeAlarms", nil, request)
		if err != nil {
			return nil, err
		}
		pageItems := alarmTaskRawListItems(response["AlarmList"])
		items = append(items, pageItems...)
		if len(pageItems) == 0 {
			return items, nil
		}
		pageSize, pageSizeOK := alarmTaskRawInt(response["PageSize"])
		if !pageSizeOK || pageSize <= 0 {
			pageSize = 50
		}
		if total, totalOK := alarmTaskRawInt(response["TotalCount"]); totalOK {
			if page*pageSize >= total {
				return items, nil
			}
		} else if len(pageItems) < pageSize {
			return items, nil
		}
	}
	return nil, fmt.Errorf("raw DescribeAlarms for scaling group %s did not finish within 40 pages", scalingGroupId)
}

// alarmTaskCheckDestroy lists every alarm task of each scaling group through
// the raw client instead of reusing the resource's own lookup, so cleanup is
// proven independently of the code under test. When a step failed before the
// capture check ran, the pre-destroy state still names the created tasks.
func alarmTaskCheckDestroy(ids *[]string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		targets := append([]string{}, (*ids)...)
		if state != nil {
			for _, module := range state.Modules {
				if module == nil {
					continue
				}
				for _, resource := range module.Resources {
					if resource == nil || resource.Type != "alicloud_auto_scaling_alarm_task" {
						continue
					}
					if resource.Primary != nil && resource.Primary.ID != "" {
						targets = append(targets, resource.Primary.ID)
					}
				}
			}
		}
		if len(targets) == 0 {
			// Nothing was created by this test (for example a failed first apply),
			// so there is no alarm task to verify after destroy.
			return nil
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		seen := map[string]struct{}{}
		for _, id := range targets {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			scalingGroupId := id
			if index := strings.Index(id, "_"); index > 0 {
				scalingGroupId = id[:index]
			}
			for _, metricType := range []string{"system", "custom"} {
				items, err := alarmTaskRawListAlarmTasks(ctx, client, scalingGroupId, metricType)
				if err != nil {
					return fmt.Errorf("listing alarm tasks of scaling group %s: %w", scalingGroupId, err)
				}
				for _, item := range items {
					entry, ok := item.(map[string]interface{})
					if !ok {
						continue
					}
					if value, _ := entry["AlarmTaskId"].(string); value == id {
						return fmt.Errorf("alarm task %s still exists", id)
					}
				}
			}
		}
		return nil
	}
}

func TestAccAliCloudAutoScalingAlarmTask_basic(t *testing.T) {
	rand := tfcacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testAccAutoScalingAlarmTask-%d", rand)
	updatedName := fmt.Sprintf("tf-testAccAutoScalingAlarmTask-upd-%d", rand)
	var createdIds []string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             alarmTaskCheckDestroy(&createdIds),
		Steps: []resource.TestStep{
			{
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc alarm task"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "CpuUtilization"
  threshold           = 200.3
  comparison_operator = ">="
  evaluation_count    = 2
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "scaling_group_id", "alicloud_ess_scaling_group.default", "id"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "name", name),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc alarm task"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "alarm_actions.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(alarmTaskResourceId, "alarm_actions.*", "alicloud_ess_scaling_rule.first", "ari"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_type", "system"),
					resource.TestCheckResourceAttrSet(alarmTaskResourceId, "group_id"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_name", "CpuUtilization"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "period", "300"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "statistics", "Average"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "200.3"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", ">="),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "2"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "true"),
					resource.TestCheckResourceAttrSet(alarmTaskResourceId, "alarm_trigger_state"),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc alarm task updated"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 80.5
  comparison_operator = ">"
  evaluation_count    = 3
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc alarm task updated"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "period", "60"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "statistics", "Maximum"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "80.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", ">"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "3"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc alarm task updated"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari, alicloud_ess_scaling_rule.second.ari]
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 80.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions = {
    device = "eth0"
  }
  enable = false
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "alarm_actions.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(alarmTaskResourceId, "alarm_actions.*", "alicloud_ess_scaling_rule.first", "ari"),
					resource.TestCheckTypeSetElemAttrPair(alarmTaskResourceId, "alarm_actions.*", "alicloud_ess_scaling_rule.second", "ari"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.%", "1"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.device", "eth0"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "false"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 80.5
  comparison_operator = ">"
  evaluation_count    = 5
  enable              = true
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "alarm_actions.#", "1"),
					// description and dimensions cannot be cleared by the API, so
					// omitting them from the configuration retains the prior values.
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.%", "1"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.device", "eth0"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc alarm task updated"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "true"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Enable-only update: nothing else changes, so no ModifyAlarm is
				// needed and only DisableAlarm is called.
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 80.5
  comparison_operator = ">"
  evaluation_count    = 5
  enable              = false
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "false"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.%", "1"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Omitting every optional argument that was configured earlier keeps
				// its prior state value; only the threshold changes, which still
				// triggers an in-place ModifyAlarm.
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  alarm_actions    = [alicloud_ess_scaling_rule.first.ari]
  metric_name      = "CpuUtilization"
  threshold        = 81.5
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc alarm task updated"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "period", "60"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "statistics", "Maximum"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "81.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", ">"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.%", "1"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.device", "eth0"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "false"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Explicitly configuring the omitted arguments applies new values in
				// place, proving the retained values were not the service defaults.
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = "${var.name}-set"
  description         = "Acc alarm task set"
  alarm_actions       = [alicloud_ess_scaling_rule.second.ari]
  metric_name         = "CpuUtilization"
  period              = 120
  statistics          = "Minimum"
  threshold           = 82.5
  comparison_operator = "<="
  evaluation_count    = 2
  dimensions = {
    device = "eth0"
  }
  enable = true
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "name", updatedName+"-set"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc alarm task set"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "alarm_actions.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(alarmTaskResourceId, "alarm_actions.*", "alicloud_ess_scaling_rule.second", "ari"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "period", "120"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "statistics", "Minimum"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "82.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", "<="),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "2"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.%", "1"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.device", "eth0"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "true"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// The service cannot clear existing dimensions, so dropping a key
				// is rejected at plan time instead of never converging.
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 80.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions          = {}
  enable              = true
}
`),
				ExpectError: regexp.MustCompile("Removing dimensions is not supported"),
			},
			{
				// Dropping one existing key (and adding another) is also a removal.
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 80.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions = {
    state = "TCP_TOTAL"
  }
  enable = true
}
`),
				ExpectError: regexp.MustCompile("Removing dimensions is not supported"),
			},
			{
				// group_id is only supported for custom metric alarm tasks.
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 80.5
  comparison_operator = ">"
  evaluation_count    = 3
  group_id            = 12345
  enable              = true
}
`),
				ExpectError: regexp.MustCompile("group_id requires metric_type = custom"),
			},
			{
				// expressions_logic_operator is only valid together with expressions.
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id           = alicloud_ess_scaling_group.default.id
  name                       = var.name
  alarm_actions              = [alicloud_ess_scaling_rule.first.ari]
  metric_name                = "CpuUtilization"
  period                     = 60
  statistics                 = "Maximum"
  threshold                  = 80.5
  comparison_operator        = ">"
  evaluation_count           = 3
  enable                     = true
  expressions_logic_operator = "||"
}
`),
				ExpectError: regexp.MustCompile("expressions_logic_operator requires expressions"),
			},
			{
				// Converting an existing single-metric alarm task into a
				// multi-metric alarm task in place is rejected at plan time.
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  name             = var.name
  alarm_actions    = [alicloud_ess_scaling_rule.first.ari]
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Average"
    threshold           = 60
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 90
  }
}
`),
				ExpectError: regexp.MustCompile("Converting a single-metric alarm task to multi-metric is not supported"),
			},
			{
				Config: alarmTaskTestConfig(updatedName, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.new.id
  name                = var.name
  description         = "Acc alarm task updated"
  alarm_actions       = [alicloud_ess_scaling_rule.new.ari]
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 80.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions = {
    device = "eth0"
  }
  enable = true
}
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(alarmTaskResourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "scaling_group_id", "alicloud_ess_scaling_group.new", "id"),
					resource.TestCheckTypeSetElemAttrPair(alarmTaskResourceId, "alarm_actions.*", "alicloud_ess_scaling_rule.new", "ari"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.device", "eth0"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc alarm task updated"),
					alarmTaskCheckReplacedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
		},
	})
}

func TestAccAliCloudAutoScalingAlarmTask_complete(t *testing.T) {
	rand := tfcacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testAccAutoScalingAlarmTaskComplete-%d", rand)
	var createdIds []string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             alarmTaskCheckDestroy(&createdIds),
		Steps: []resource.TestStep{
			{
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc complete alarm task"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari, alicloud_ess_scaling_rule.second.ari]
  metric_type         = "system"
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 75.5
  comparison_operator = ">"
  evaluation_count    = 5
  effective           = "* * 1-2 * * ?"
  dimensions = {
    device = "eth0"
  }
  enable = false
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc complete alarm task"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "alarm_actions.#", "2"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_type", "system"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "period", "60"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "statistics", "Maximum"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "75.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", ">"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "effective", "* * 1-2 * * ?"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.%", "1"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.device", "eth0"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "false"),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc complete alarm task"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari, alicloud_ess_scaling_rule.second.ari]
  metric_type         = "system"
  metric_name         = "CpuUtilization"
  period              = 120
  statistics          = "Minimum"
  threshold           = 60
  comparison_operator = "<="
  evaluation_count    = 4
  effective           = "* * 2-3 * * ?"
  dimensions = {
    device = "eth0"
  }
  enable = true
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "period", "120"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "statistics", "Minimum"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "60"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", "<="),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "4"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "effective", "* * 2-3 * * ?"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "true"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Omitting effective keeps the applied period from state while the
				// threshold change still runs an in-place ModifyAlarm.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari, alicloud_ess_scaling_rule.second.ari]
  metric_type         = "system"
  metric_name         = "CpuUtilization"
  period              = 120
  statistics          = "Minimum"
  threshold           = 65
  comparison_operator = "<="
  evaluation_count    = 4
  dimensions = {
    device = "eth0"
  }
  enable = true
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "effective", "* * 2-3 * * ?"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc complete alarm task"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "65"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "true"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Explicitly configuring effective applies the new period and
				// description in place.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc complete alarm task set"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari, alicloud_ess_scaling_rule.second.ari]
  metric_type         = "system"
  metric_name         = "CpuUtilization"
  period              = 60
  statistics          = "Maximum"
  threshold           = 66
  comparison_operator = ">"
  evaluation_count    = 5
  effective           = "* * 4-5 * * ?"
  dimensions = {
    device = "eth0"
  }
  enable = true
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "effective", "* * 4-5 * * ?"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc complete alarm task set"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "period", "60"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "statistics", "Maximum"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "66"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", ">"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "true"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
		},
	})
}

func TestAccAliCloudAutoScalingAlarmTask_expression(t *testing.T) {
	rand := tfcacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testAccAutoScalingAlarmTaskExpr-%d", rand)
	var createdIds []string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             alarmTaskCheckDestroy(&createdIds),
		Steps: []resource.TestStep{
			{
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id           = alicloud_ess_scaling_group.default.id
  name                       = var.name
  alarm_actions              = [alicloud_ess_scaling_rule.first.ari]
  expressions_logic_operator = "||"
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Average"
    threshold           = 60
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 90
  }
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "expressions.#", "2"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "expressions_logic_operator", "||"),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "CpuUtilization",
						"comparison_operator": ">=",
						"period":              "300",
						"statistics":          "Average",
						"threshold":           "60",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "MemoryUtilization",
						"comparison_operator": ">",
						"period":              "300",
						"statistics":          "Average",
						"threshold":           "90",
					}),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// The high-precision threshold proves an update keeps the configured
				// float64 precision instead of rounding it to six decimals.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id           = alicloud_ess_scaling_group.default.id
  name                       = var.name
  alarm_actions              = [alicloud_ess_scaling_rule.first.ari]
  expressions_logic_operator = "&&"
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Maximum"
    threshold           = 0.0012345678
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 85
  }
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "expressions_logic_operator", "&&"),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "CpuUtilization",
						"comparison_operator": ">=",
						"period":              "300",
						"statistics":          "Maximum",
						"threshold":           "0.0012345678",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "MemoryUtilization",
						"comparison_operator": ">",
						"period":              "300",
						"statistics":          "Average",
						"threshold":           "85",
					}),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Operator-only update: the expressions stay the same, including the
				// high-precision threshold, and only the logic operator changes.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id           = alicloud_ess_scaling_group.default.id
  name                       = var.name
  alarm_actions              = [alicloud_ess_scaling_rule.first.ari]
  expressions_logic_operator = "||"
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Maximum"
    threshold           = 0.0012345678
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 85
  }
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "expressions_logic_operator", "||"),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "CpuUtilization",
						"comparison_operator": ">=",
						"period":              "300",
						"statistics":          "Maximum",
						"threshold":           "0.0012345678",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "MemoryUtilization",
						"comparison_operator": ">",
						"period":              "300",
						"statistics":          "Average",
						"threshold":           "85",
					}),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Expressions-only update: the operator stays while the expressions change.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id           = alicloud_ess_scaling_group.default.id
  name                       = var.name
  alarm_actions              = [alicloud_ess_scaling_rule.first.ari]
  expressions_logic_operator = "||"
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Maximum"
    threshold           = 70
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 80
  }
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "expressions_logic_operator", "||"),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "CpuUtilization",
						"comparison_operator": ">=",
						"period":              "300",
						"statistics":          "Maximum",
						"threshold":           "70",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "MemoryUtilization",
						"comparison_operator": ">",
						"period":              "300",
						"statistics":          "Average",
						"threshold":           "80",
					}),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Omitting expressions_logic_operator keeps the applied operator
				// while the expressions change still runs an in-place ModifyAlarm.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  name             = var.name
  alarm_actions    = [alicloud_ess_scaling_rule.first.ari]
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Maximum"
    threshold           = 71
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 81
  }
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "expressions_logic_operator", "||"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "name", name),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "CpuUtilization",
						"comparison_operator": ">=",
						"period":              "300",
						"statistics":          "Maximum",
						"threshold":           "71",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "MemoryUtilization",
						"comparison_operator": ">",
						"period":              "300",
						"statistics":          "Average",
						"threshold":           "81",
					}),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Explicitly configuring expressions_logic_operator applies the new
				// operator in place.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id           = alicloud_ess_scaling_group.default.id
  name                       = var.name
  alarm_actions              = [alicloud_ess_scaling_rule.first.ari]
  expressions_logic_operator = "&&"
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Maximum"
    threshold           = 72
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 82
  }
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "expressions_logic_operator", "&&"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "name", name),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "CpuUtilization",
						"comparison_operator": ">=",
						"period":              "300",
						"statistics":          "Maximum",
						"threshold":           "72",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(alarmTaskResourceId, "expressions.*", map[string]string{
						"metric_name":         "MemoryUtilization",
						"comparison_operator": ">",
						"period":              "300",
						"statistics":          "Average",
						"threshold":           "82",
					}),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// A single condition must use the single-metric fields; the block
				// requires at least two expressions so an import cannot confuse a
				// one-condition multi-metric alarm with the synthesized mirror.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id           = alicloud_ess_scaling_group.default.id
  name                       = var.name
  alarm_actions              = [alicloud_ess_scaling_rule.first.ari]
  expressions_logic_operator = "||"
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Maximum"
    threshold           = 70
  }
}
`),
				ExpectError: regexp.MustCompile("at least 2 elements"),
			},
			{
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "CpuUtilization"
  comparison_operator = ">="
  threshold           = 70
}
`),
				ExpectError: regexp.MustCompile("Removing expressions is not supported"),
			},
			{
				// A configuration without any metric condition is rejected at plan time.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  name             = var.name
  alarm_actions    = [alicloud_ess_scaling_rule.first.ari]
}
`),
				ExpectError: regexp.MustCompile("At least one of these attributes must be configured"),
			},
			{
				// metric_name and threshold must be configured together.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  name             = var.name
  alarm_actions    = [alicloud_ess_scaling_rule.first.ari]
  metric_name      = "CpuUtilization"
}
`),
				ExpectError: regexp.MustCompile("must be configured together"),
			},
			{
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  name             = var.name
  alarm_actions    = [alicloud_ess_scaling_rule.first.ari]
  metric_name      = "CpuUtilization"
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Average"
    threshold           = 60
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 90
  }
}
`),
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
			{
				// End with a valid configuration so the post-test destroy is not
				// blocked by the conflict validator of the negative step above.
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id           = alicloud_ess_scaling_group.default.id
  name                       = var.name
  alarm_actions              = [alicloud_ess_scaling_rule.first.ari]
  expressions_logic_operator = "||"
  expressions {
    metric_name         = "CpuUtilization"
    comparison_operator = ">="
    period              = 300
    statistics          = "Maximum"
    threshold           = 70
  }
  expressions {
    metric_name         = "MemoryUtilization"
    comparison_operator = ">"
    period              = 300
    statistics          = "Average"
    threshold           = 85
  }
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "expressions_logic_operator", "||"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Replacing a multi-metric alarm task with a single-metric task
				// must not carry the prior expressions_logic_operator into
				// CreateAlarm (which has no Expression in that case).
				Config: alarmTaskTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.new.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.new.ari]
  metric_name         = "CpuUtilization"
  comparison_operator = ">="
  threshold           = 70
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "scaling_group_id", "alicloud_ess_scaling_group.new", "id"),
					resource.TestCheckTypeSetElemAttrPair(alarmTaskResourceId, "alarm_actions.*", "alicloud_ess_scaling_rule.new", "ari"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_name", "CpuUtilization"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "70"),
					alarmTaskCheckReplacedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Changing metric_type replaces the alarm task, so removing the
				// expressions block in the same configuration must not trigger the
				// in-place removal guard. Plan only: this step asserts the planned
				// replacement and performs no cloud write.
				Config: alarmTaskCustomTestConfig(name, `
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_type         = "custom"
  metric_name         = "CpuUtilization"
  group_id            = tonumber(alicloud_cms_monitor_group.first.id)
  comparison_operator = ">="
  threshold           = 70
  dimensions = {
    key1 = "value1"
  }
}
`),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(alarmTaskResourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
		},
	})
}

// alarmTaskTestCmsGroups provisions the CloudMonitor application groups that
// own the custom metric of a custom metric alarm task.
const alarmTaskTestCmsGroups = `
resource "alicloud_cms_monitor_group" "first" {
  monitor_group_name = "${var.name}-cms-first"
}

resource "alicloud_cms_monitor_group" "second" {
  monitor_group_name = "${var.name}-cms-second"
}
`

func alarmTaskCustomTestConfig(name, body string) string {
	return fmt.Sprintf(`variable "name" {
  default = "%s"
}
%s
%s
%s
`, name, alarmTaskTestDependencies, alarmTaskTestCmsGroups, body)
}

// alarmTaskScalingGroupIds resolves the scaling group ids by name so the
// custom metric data can carry the scaling group dimension the alarm service
// fills in when it looks the metric up.
func alarmTaskScalingGroupIds(client *tfclient.AliyunClient, name string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	result := map[string]string{}
	for _, entry := range []struct{ key, groupName string }{
		{"default", name},
		{"new", name + "-new"},
	} {
		response, err := client.RpcPostWithContext(ctx, "Ess", "2014-08-28", "DescribeScalingGroups", nil, map[string]interface{}{
			"RegionId":         client.RegionId,
			"ScalingGroupName": entry.groupName,
			"PageSize":         50,
		})
		if err != nil {
			return nil, err
		}
		groups, _ := response["ScalingGroups"].(map[string]interface{})
		list, _ := groups["ScalingGroup"].([]interface{})
		id := ""
		for _, item := range list {
			group, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if name, _ := group["ScalingGroupName"].(string); name == entry.groupName {
				id, _ = group["ScalingGroupId"].(string)
				break
			}
		}
		if id == "" {
			return nil, fmt.Errorf("scaling group %s not found", entry.groupName)
		}
		result[entry.key] = id
	}
	return result, nil
}

// alarmTaskCmsGroupIds resolves the CloudMonitor application group ids by name
// so the custom metric fixture can report data before the alarm task exists.
func alarmTaskCmsGroupIds(cmsClient *cms.Client, name string) (map[string]string, error) {
	groups := map[string]string{}
	for _, entry := range []struct{ key, suffix string }{
		{"first", "-cms-first"},
		{"second", "-cms-second"},
	} {
		groupName := name + entry.suffix
		req := cms.CreateDescribeMonitorGroupsRequest()
		req.GroupName = groupName
		resp, err := cmsClient.DescribeMonitorGroups(req)
		if err != nil {
			return nil, err
		}
		id := ""
		for _, resource := range resp.Resources.Resource {
			if resource.GroupName == groupName && resource.GroupId > 0 {
				id = strconv.FormatInt(resource.GroupId, 10)
				break
			}
		}
		if id == "" {
			return nil, fmt.Errorf("cms monitor group %s not found", groupName)
		}
		groups[entry.key] = id
	}
	return groups, nil
}

// alarmTaskReportCustomMetric reports a custom metric to CloudMonitor in both
// application groups, which CreateAlarm requires before a custom metric alarm
// task can be created.
func alarmTaskReportCustomMetric(t *testing.T, name, metricName string, groupIds *map[string]string) {
	t.Helper()
	if *groupIds == nil {
		*groupIds = map[string]string{}
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	accountID, err := client.AccountId()
	if err != nil {
		t.Fatalf("reading the account id for the custom metric fixture: %v", err)
	}
	scalingGroups, err := alarmTaskScalingGroupIds(client, name)
	if err != nil {
		t.Fatalf("reading the scaling group ids for the custom metric fixture: %v", err)
	}
	_, err = client.WithCmsClient(func(cmsClient *cms.Client) (interface{}, error) {
		groups, err := alarmTaskCmsGroupIds(cmsClient, name)
		if err != nil {
			return nil, err
		}
		// Clear a series that an earlier attempt of this run may have reported.
		_ = alarmTaskDeleteCustomMetricGroups(cmsClient, groups, metricName)
		now := strconv.FormatInt(time.Now().UnixMilli(), 10)
		for _, groupKey := range []string{"first", "second"} {
			groupID := groups[groupKey]
			// The alarm service fills the scaling group and account dimensions
			// when it looks the custom metric up (and may also project the
			// application group), so report the metric with each documented
			// dimension spelling and scope.
			dimensions := []string{`{"key1":"value1"}`}
			for _, scalingKey := range []string{"default", "new"} {
				scalingGroupID := scalingGroups[scalingKey]
				dimensions = append(dimensions,
					fmt.Sprintf(`{"key1":"value1","scaling_group":"%s","userId":"%s"}`, scalingGroupID, accountID),
					fmt.Sprintf(`{"key1":"value1","scaling_group":"%s","user_id":"%s"}`, scalingGroupID, accountID),
				)
			}
			// Record the group before reporting so a partial failure still has a
			// cleanup target.
			(*groupIds)[groupKey] = groupID
			for _, dimension := range dimensions {
				metricList := []cms.PutCustomMetricMetricList{{
					MetricName: metricName,
					GroupId:    groupID,
					Type:       "0",
					Values:     `{"value":10.5}`,
					Dimensions: dimension,
					Time:       now,
				}}
				req := cms.CreatePutCustomMetricRequest()
				req.MetricList = &metricList
				resp, err := cmsClient.PutCustomMetric(req)
				if err != nil {
					return nil, fmt.Errorf("PutCustomMetric group %s dimension %s: %w", groupID, dimension, err)
				}
				if resp.Code != "" && resp.Code != "200" {
					return nil, fmt.Errorf("PutCustomMetric group %s dimension %s failed: %s %s", groupID, dimension, resp.Code, resp.Message)
				}
				time.Sleep(200 * time.Millisecond)
			}
			deadline := time.Now().Add(150 * time.Second)
			var visible []string
			for {
				listReq := cms.CreateDescribeCustomMetricListRequest()
				listReq.GroupId = groupID
				listReq.MetricName = metricName
				listReq.PageSize = "100"
				listResp, listErr := cmsClient.DescribeCustomMetricList(listReq)
				if listErr != nil {
					return nil, fmt.Errorf("DescribeCustomMetricList group %s: %w", groupID, listErr)
				}
				if listResp.Code != "" && listResp.Code != "200" {
					return nil, fmt.Errorf("DescribeCustomMetricList group %s failed: %s %s", groupID, listResp.Code, listResp.Message)
				}
				var result struct {
					List []struct {
						Dimension string `json:"dimension"`
					} `json:"list"`
				}
				if strings.TrimSpace(listResp.Result) != "" {
					if err := json.Unmarshal([]byte(listResp.Result), &result); err != nil {
						return nil, fmt.Errorf("decoding custom metric list for group %s: %w", groupID, err)
					}
				}
				visible = visible[:0]
				seen := map[string]struct{}{}
				for _, item := range result.List {
					visible = append(visible, item.Dimension)
					seen[alarmTaskCanonicalDimension(item.Dimension)] = struct{}{}
				}
				var missing []string
				for _, dimension := range dimensions {
					if _, ok := seen[alarmTaskCanonicalDimension(dimension)]; !ok {
						missing = append(missing, dimension)
					}
				}
				if len(missing) == 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Logf("custom metric %s in group %s still misses %v after 150s (visible: %v)", metricName, groupID, missing, visible)
					break
				}
				for _, dimension := range missing {
					metricList := []cms.PutCustomMetricMetricList{{
						MetricName: metricName,
						GroupId:    groupID,
						Type:       "0",
						Values:     `{"value":10.5}`,
						Dimensions: dimension,
						Time:       strconv.FormatInt(time.Now().UnixMilli(), 10),
					}}
					req := cms.CreatePutCustomMetricRequest()
					req.MetricList = &metricList
					resp, err := cmsClient.PutCustomMetric(req)
					if err != nil {
						return nil, fmt.Errorf("re-PutCustomMetric group %s dimension %s: %w", groupID, dimension, err)
					}
					if resp.Code != "" && resp.Code != "200" {
						return nil, fmt.Errorf("re-PutCustomMetric group %s dimension %s failed: %s %s", groupID, dimension, resp.Code, resp.Message)
					}
					time.Sleep(200 * time.Millisecond)
				}
				time.Sleep(2 * time.Second)
			}
			t.Logf("custom metric %s visible in group %s with %d series: %v", metricName, groupID, len(visible), visible)
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("reporting custom metric %s: %v", metricName, err)
	}
}

// alarmTaskCanonicalDimension normalizes the two dimension spellings the
// service uses (JSON objects in requests and k=v&k=v strings in metadata) into
// a sorted key=value&key=value form for comparison.
func alarmTaskCanonicalDimension(raw string) string {
	values := map[string]string{}
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "{") {
		_ = json.Unmarshal([]byte(trimmed), &values)
	} else {
		for _, pair := range strings.Split(trimmed, "&") {
			parts := strings.SplitN(pair, "=", 2)
			if len(parts) == 2 {
				values[parts[0]] = parts[1]
			}
		}
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+values[key])
	}
	return strings.Join(parts, "&")
}

func alarmTaskDeleteCustomMetricGroups(cmsClient *cms.Client, groups map[string]string, metricName string) error {
	for _, key := range []string{"first", "second"} {
		groupID := groups[key]
		if groupID == "" {
			continue
		}
		listRequest := cms.CreateDescribeCustomMetricListRequest()
		listRequest.GroupId = groupID
		listRequest.MetricName = metricName
		listRequest.PageSize = "100"
		listResponse, err := cmsClient.DescribeCustomMetricList(listRequest)
		if err != nil {
			return fmt.Errorf("DescribeCustomMetricList group %s: %w", groupID, err)
		}
		if listResponse.Code != "" && listResponse.Code != "200" {
			return fmt.Errorf("DescribeCustomMetricList group %s failed: %s %s", groupID, listResponse.Code, listResponse.Message)
		}
		var result struct {
			List []struct {
				Md5 string `json:"md5"`
			} `json:"list"`
		}
		if strings.TrimSpace(listResponse.Result) != "" {
			if err := json.Unmarshal([]byte(listResponse.Result), &result); err != nil {
				return fmt.Errorf("decoding custom metric list for group %s: %w", groupID, err)
			}
		}
		for _, item := range result.List {
			if item.Md5 == "" {
				continue
			}
			req := cms.CreateDeleteCustomMetricRequest()
			req.GroupId = groupID
			req.MetricName = metricName
			req.Md5 = item.Md5
			resp, err := cmsClient.DeleteCustomMetric(req)
			if err != nil {
				return fmt.Errorf("DeleteCustomMetric group %s: %w", groupID, err)
			}
			if resp.Code != "" && resp.Code != "200" {
				return fmt.Errorf("DeleteCustomMetric group %s failed: %s %s", groupID, resp.Code, resp.Message)
			}
		}
	}
	return nil
}

// alarmTaskDeleteCustomMetric removes the reported custom metric data from each
// application group on the success path.
func alarmTaskDeleteCustomMetric(t *testing.T, groups map[string]string, metricName string) {
	t.Helper()
	if len(groups) == 0 {
		return
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	_, err := client.WithCmsClient(func(cmsClient *cms.Client) (interface{}, error) {
		return nil, alarmTaskDeleteCustomMetricGroups(cmsClient, groups, metricName)
	})
	if err != nil {
		t.Fatalf("deleting custom metric %s: %v", metricName, err)
	}
}

// alarmTaskDeleteCustomMetricBestEffort removes leftover custom metric data
// when a test step fails before the success-path cleanup runs.
func alarmTaskDeleteCustomMetricBestEffort(t *testing.T, groups map[string]string, metricName string) {
	if len(groups) == 0 {
		return
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	_, err := client.WithCmsClient(func(cmsClient *cms.Client) (interface{}, error) {
		return nil, alarmTaskDeleteCustomMetricGroups(cmsClient, groups, metricName)
	})
	if err != nil {
		t.Logf("cleanup of custom metric %s left data: %v", metricName, err)
	}
}

// TestAccAliCloudAutoScalingAlarmTask_custom exercises the metric_type=custom
// write path with an explicit group_id: the custom metric is reported to
// CloudMonitor first, group_id is sent on CreateAlarm and ModifyAlarm, and it
// is read back from the groupId dimension.
func TestAccAliCloudAutoScalingAlarmTask_custom(t *testing.T) {
	rand := tfcacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testAccAutoScalingAlarmTaskCustom-%d", rand)
	metricName := fmt.Sprintf("tfCustom%d", rand)
	var createdIds []string
	var cmsGroupIds map[string]string
	customConfig := func(body string) string {
		return alarmTaskCustomTestConfig(name, body)
	}
	t.Cleanup(func() { alarmTaskDeleteCustomMetricBestEffort(t, cmsGroupIds, metricName) })

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             alarmTaskCheckDestroy(&createdIds),
		Steps: []resource.TestStep{
			{
				// Provision the shared dependencies and CloudMonitor application
				// groups first so the custom metric fixture can be reported before
				// the alarm task is created.
				Config: customConfig(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_cms_monitor_group.first", "id"),
					resource.TestCheckResourceAttrSet("alicloud_cms_monitor_group.second", "id"),
				),
			},
			{
				PreConfig: func() { alarmTaskReportCustomMetric(t, name, metricName, &cmsGroupIds) },
				Config: customConfig(fmt.Sprintf(`
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc custom metric alarm task"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_type         = "custom"
  metric_name         = "%s"
  group_id            = tonumber(alicloud_cms_monitor_group.first.id)
  period              = 60
  statistics          = "Average"
  threshold           = 80.5
  comparison_operator = ">="
  evaluation_count    = 2
  dimensions = {
    key1 = "value1"
  }
}
`, metricName)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc custom metric alarm task"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_type", "custom"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_name", metricName),
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "group_id", "alicloud_cms_monitor_group.first", "id"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "period", "60"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "statistics", "Average"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "80.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", ">="),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "2"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.%", "1"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.key1", "value1"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "enable", "true"),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Update moves the custom alarm task to the second CloudMonitor
				// application group, so ModifyAlarm carries GroupId and the read-back
				// proves the group change took effect in place.
				Config: customConfig(fmt.Sprintf(`
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc custom metric alarm task updated"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_type         = "custom"
  metric_name         = "%s"
  group_id            = tonumber(alicloud_cms_monitor_group.second.id)
  period              = 60
  statistics          = "Average"
  threshold           = 90.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions = {
    key1 = "value1"
  }
}
`, metricName)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc custom metric alarm task updated"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_type", "custom"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_name", metricName),
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "group_id", "alicloud_cms_monitor_group.second", "id"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "90.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "comparison_operator", ">"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "evaluation_count", "3"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.key1", "value1"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Omitting group_id and metric_type keeps the prior values while
				// the threshold change still runs an in-place ModifyAlarm (no
				// replacement).
				Config: customConfig(fmt.Sprintf(`
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc custom metric alarm task updated"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_name         = "%s"
  period              = 60
  statistics          = "Average"
  threshold           = 95.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions = {
    key1 = "value1"
  }
}
`, metricName)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_type", "custom"),
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "group_id", "alicloud_cms_monitor_group.second", "id"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "95.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.key1", "value1"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Explicitly configuring group_id applies the first CloudMonitor
				// application group in place.
				Config: customConfig(fmt.Sprintf(`
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = var.name
  description         = "Acc custom metric alarm task set"
  alarm_actions       = [alicloud_ess_scaling_rule.first.ari]
  metric_type         = "custom"
  metric_name         = "%s"
  group_id            = tonumber(alicloud_cms_monitor_group.first.id)
  period              = 60
  statistics          = "Average"
  threshold           = 96.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions = {
    key1 = "value1"
  }
}
`, metricName)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc custom metric alarm task set"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_type", "custom"),
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "group_id", "alicloud_cms_monitor_group.first", "id"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "96.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.key1", "value1"),
					alarmTaskCheckCreatedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Replacing the custom alarm task on a new scaling group builds
				// the new task from the configured custom metric settings.
				Config: customConfig(fmt.Sprintf(`
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.new.id
  name                = var.name
  description         = "Acc custom metric alarm task replaced"
  alarm_actions       = [alicloud_ess_scaling_rule.new.ari]
  metric_type         = "custom"
  metric_name         = "%s"
  group_id            = tonumber(alicloud_cms_monitor_group.first.id)
  period              = 60
  statistics          = "Average"
  threshold           = 97.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions = {
    key1 = "value1"
  }
}
`, metricName)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(alarmTaskResourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "scaling_group_id", "alicloud_ess_scaling_group.new", "id"),
					resource.TestCheckTypeSetElemAttrPair(alarmTaskResourceId, "alarm_actions.*", "alicloud_ess_scaling_rule.new", "ari"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_type", "custom"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "metric_name", metricName),
					resource.TestCheckResourceAttrPair(alarmTaskResourceId, "group_id", "alicloud_cms_monitor_group.first", "id"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "description", "Acc custom metric alarm task replaced"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "threshold", "97.5"),
					resource.TestCheckResourceAttr(alarmTaskResourceId, "dimensions.key1", "value1"),
					alarmTaskCheckReplacedId(&createdIds),
					alarmTaskCaptureId(&createdIds),
				),
			},
			{
				ResourceName:            alarmTaskResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts", "alarm_trigger_state"},
			},
			{
				// Remove the reported custom metric data before the shared destroy
				// tears down the application groups.
				PreConfig: func() { alarmTaskDeleteCustomMetric(t, cmsGroupIds, metricName) },
				Config: customConfig(fmt.Sprintf(`
resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.new.id
  name                = var.name
  description         = "Acc custom metric alarm task replaced"
  alarm_actions       = [alicloud_ess_scaling_rule.new.ari]
  metric_type         = "custom"
  metric_name         = "%s"
  group_id            = tonumber(alicloud_cms_monitor_group.first.id)
  period              = 60
  statistics          = "Average"
  threshold           = 97.5
  comparison_operator = ">"
  evaluation_count    = 3
  dimensions = {
    key1 = "value1"
  }
}
`, metricName)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(alarmTaskResourceId, "id"),
				),
			},
		},
	})
}
