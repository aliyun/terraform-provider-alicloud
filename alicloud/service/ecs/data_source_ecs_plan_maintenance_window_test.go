package ecs_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const planMaintenanceWindowsDataSourceId = "data.alicloud_ecs_plan_maintenance_windows.default"

func TestAccAliCloudECSPlanMaintenanceWindowsDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwds%d", planMaintenanceWindowTestRegion(), rand)
	outputFile := filepath.Join(t.TempDir(), "plan-maintenance-windows.json")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				// Exact-name query returns the created Tag window and exports the same object.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "", outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "ids.0", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "windows.0.plan_window_id", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.plan_window_name", name),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.enable", "true"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.support_maintenance_action", "Redeploy"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.time_period.period_unit", "Daily"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.time_period.range_list.0.start_time", "01:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.time_period.range_list.0.end_time", "03:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.scope", "Tag"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.tags.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowsDataSourceId, "windows.0.tags.*", map[string]string{
						"key":   "Environment",
						"value": "Production",
					}),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowsDataSourceId, "windows.0.create_time"),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowsDataSourceId, "windows.0.modified_time"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.min_maintenance_interval", "24"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "output_file", outputFile),
					testAccCheckPlanMaintenanceWindowsOutputFile(outputFile, name),
				),
			},
			{
				// An explicit empty output_file queries successfully without exporting a file.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "ids.0", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "windows.0.plan_window_id", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.plan_window_name", name),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "output_file", ""),
				),
			},
			{
				// A legal but non-matching name regex yields an empty result.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, "^tf-nomatch-"+name+"$", "", outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "0"),
				),
			},
			{
				// enable=true keeps the enabled target.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "true", outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "ids.0", planMaintenanceWindowResourceId, "id"),
				),
			},
			{
				// enable=false excludes the enabled target, matching the server-side filter.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "false", outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "0"),
				),
			},
		},
	})
}

// testAccPlanMaintenanceWindowsDataSourceConfig builds a target window plus a data
// source filtered by the given name regex and, when enable is non-empty, by
// enablement.
func testAccPlanMaintenanceWindowsDataSourceConfig(windowName, nameRegex, enable, outputFile string) string {
	enableLine := ""
	if enable != "" {
		enableLine = fmt.Sprintf("\n  enable     = %s", enable)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "Tag"
  tags = [{
    key   = "Environment"
    value = "Production"
  }]

  min_maintenance_interval = 24
}

data "alicloud_ecs_plan_maintenance_windows" "default" {
  name_regex  = "%s"%s
  output_file = %q
  depends_on  = [alicloud_ecs_plan_maintenance_window.default]
}
`, windowName, nameRegex, enableLine, outputFile)
}

func testAccCheckPlanMaintenanceWindowsOutputFile(outputFile, windowName string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		content, err := os.ReadFile(outputFile)
		if err != nil {
			return fmt.Errorf("reading output_file: %w", err)
		}
		var windows []struct {
			PlanWindowID   string `json:"PlanWindowId"`
			PlanWindowName string `json:"PlanWindowName"`
			CreateTime     string `json:"CreateTime"`
			ModifiedTime   string `json:"ModifiedTime"`
			TargetResource struct {
				Scope string `json:"Scope"`
				Tags  []struct {
					Key   string `json:"Key"`
					Value string `json:"Value"`
				} `json:"Tags"`
			} `json:"TargetResource"`
		}
		if err := json.Unmarshal(content, &windows); err != nil {
			return fmt.Errorf("decoding output_file: %w", err)
		}
		if len(windows) != 1 {
			return fmt.Errorf("output_file contains %d windows, expected 1", len(windows))
		}

		module := state.RootModule()
		resourceState, ok := module.Resources[planMaintenanceWindowResourceId]
		if !ok || resourceState.Primary == nil {
			return fmt.Errorf("resource state %s is missing", planMaintenanceWindowResourceId)
		}
		dataSourceState, ok := module.Resources[planMaintenanceWindowsDataSourceId]
		if !ok || dataSourceState.Primary == nil {
			return fmt.Errorf("data source state %s is missing", planMaintenanceWindowsDataSourceId)
		}

		window := windows[0]
		if window.PlanWindowID != resourceState.Primary.ID || window.PlanWindowName != windowName {
			return fmt.Errorf("output_file identity does not match the created window")
		}
		attributes := dataSourceState.Primary.Attributes
		if window.CreateTime == "" || window.CreateTime != attributes["windows.0.create_time"] {
			return fmt.Errorf("output_file create_time does not match the data source state")
		}
		if window.ModifiedTime == "" || window.ModifiedTime != attributes["windows.0.modified_time"] {
			return fmt.Errorf("output_file modified_time does not match the data source state")
		}
		if window.TargetResource.Scope != "Tag" || len(window.TargetResource.Tags) != 1 {
			return fmt.Errorf("output_file target resource does not contain one Tag scope entry")
		}
		if window.TargetResource.Tags[0].Key != "Environment" || window.TargetResource.Tags[0].Value != "Production" {
			return fmt.Errorf("output_file tag does not match the created window")
		}
		return nil
	}
}
