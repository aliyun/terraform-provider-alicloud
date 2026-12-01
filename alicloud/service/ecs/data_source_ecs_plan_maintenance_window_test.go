package ecs_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudEcsPlanMaintenanceWindowsDataSource(t *testing.T) {
	resourceId := "alicloud_ecs_plan_maintenance_window.default"
	dataSourceId := "data.alicloud_ecs_plan_maintenance_windows.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	name := fmt.Sprintf("tf-testAcc%secsplanmw%d", region, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudEcsPlanMaintenanceWindowsDataSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", resourceId, "id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "windows.0.plan_window_id", resourceId, "id"),
					resource.TestCheckResourceAttr(dataSourceId, "windows.0.plan_window_name", name),
					resource.TestCheckResourceAttr(dataSourceId, "windows.0.enable", "true"),
					resource.TestCheckResourceAttr(dataSourceId, "windows.0.support_maintenance_action", "Redeploy"),
					resource.TestCheckResourceAttr(dataSourceId, "windows.0.time_period.period_unit", "Daily"),
					resource.TestCheckResourceAttr(dataSourceId, "windows.0.time_period.range_list.0.start_time", "01:00"),
					resource.TestCheckResourceAttr(dataSourceId, "windows.0.time_period.range_list.0.end_time", "03:00"),
					resource.TestCheckResourceAttr(dataSourceId, "windows.0.scope", "All"),
					resource.TestCheckResourceAttr(dataSourceId, "windows.0.min_maintenance_interval", "24"),
				),
			},
			{
				Config: testAccAliCloudEcsPlanMaintenanceWindowsDataSourceEnableFilter(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", resourceId, "id"),
				),
			},
		},
	})
}

func testAccAliCloudEcsPlanMaintenanceWindowsDataSourceConfig(name string) string {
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
		name_regex  = "^${var.name}$"
		output_file = ""
		depends_on  = [alicloud_ecs_plan_maintenance_window.default]
	}
	`, name)
}

func testAccAliCloudEcsPlanMaintenanceWindowsDataSourceEnableFilter(name string) string {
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
		name_regex = "^${var.name}$"
		enable     = true
		depends_on = [alicloud_ecs_plan_maintenance_window.default]
	}
	`, name)
}
