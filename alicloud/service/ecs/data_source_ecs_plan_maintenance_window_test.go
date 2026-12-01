package ecs_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const planMaintenanceWindowsDataSourceId = "data.alicloud_ecs_plan_maintenance_windows.default"

func TestAccAliCloudECSPlanMaintenanceWindowsDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwds%d", planMaintenanceWindowTestRegion(), rand)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				// Exact-name query returns the created window with its key fields.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, ""),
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
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.scope", "All"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.min_maintenance_interval", "24"),
				),
			},
			{
				// A legal but non-matching name regex yields an empty result.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, "^tf-nomatch-"+name+"$", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "0"),
				),
			},
			{
				// enable=true keeps the enabled target.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "ids.0", planMaintenanceWindowResourceId, "id"),
				),
			},
			{
				// enable=false excludes the enabled target, matching the server-side filter.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "false"),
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
func testAccPlanMaintenanceWindowsDataSourceConfig(windowName, nameRegex, enable string) string {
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

  scope = "All"

  min_maintenance_interval = 24
}

data "alicloud_ecs_plan_maintenance_windows" "default" {
  name_regex  = "%s"%s
  output_file = ""
  depends_on  = [alicloud_ecs_plan_maintenance_window.default]
}
`, windowName, nameRegex, enableLine)
}
