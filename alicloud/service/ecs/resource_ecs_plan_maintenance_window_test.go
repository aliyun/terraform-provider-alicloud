package ecs_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_ecs_plan_maintenance_window",
		&resource.Sweeper{
			Name: "alicloud_ecs_plan_maintenance_window",
			F:    testSweepEcsPlanMaintenanceWindow,
		})
}

// testSweepEcsPlanMaintenanceWindow removes the plan maintenance windows left
// behind by failed or interrupted acceptance runs. DescribePlanMaintenanceWindows
// has no not-found error code, so an empty list simply ends the sweep.
func testSweepEcsPlanMaintenanceWindow(region string) error {
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	windows, err := ecs.NewService(client).ListPlanMaintenanceWindows(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("listing plan maintenance windows failed: %s", err)
	}
	for _, window := range windows {
		swept := false
		for _, prefix := range prefixes {
			if strings.HasPrefix(fmt.Sprint(window["PlanWindowName"]), prefix) {
				swept = true
				break
			}
		}
		if !swept {
			continue
		}
		windowId, _ := window["PlanWindowId"].(string)
		request := map[string]interface{}{
			"PlanWindowId": windowId,
			"RegionId":     client.RegionId,
		}
		action := "DeletePlanMaintenanceWindow"
		if _, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true); err != nil {
			return fmt.Errorf("deleting plan maintenance window %s failed: %s", windowId, err)
		}
	}
	return nil
}

func TestAccAliCloudEcsPlanMaintenanceWindow_basic(t *testing.T) {
	resourceId := "alicloud_ecs_plan_maintenance_window.default"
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
				Config: testAccAliCloudEcsPlanMaintenanceWindowBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "plan_window_id"),
					resource.TestCheckResourceAttr(resourceId, "plan_window_name", name),
					resource.TestCheckResourceAttr(resourceId, "enable", "true"),
					resource.TestCheckResourceAttr(resourceId, "support_maintenance_action", "Redeploy"),
					resource.TestCheckResourceAttr(resourceId, "time_period.0.period_unit", "Daily"),
					resource.TestCheckResourceAttr(resourceId, "time_period.0.range_list.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "time_period.0.range_list.0.start_time", "01:00"),
					resource.TestCheckResourceAttr(resourceId, "time_period.0.range_list.0.end_time", "03:00"),
					resource.TestCheckResourceAttr(resourceId, "target_resource.0.scope", "All"),
					resource.TestCheckResourceAttr(resourceId, "min_maintenance_interval", "24"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "modified_time"),
				),
			},
			{
				Config: testAccAliCloudEcsPlanMaintenanceWindowUpdate(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "plan_window_id"),
					resource.TestCheckResourceAttr(resourceId, "plan_window_name", fmt.Sprintf("%s-upd", name)),
					resource.TestCheckResourceAttr(resourceId, "support_maintenance_action", "PerformanceImpact"),
					resource.TestCheckResourceAttr(resourceId, "time_period.0.period_unit", "Weekly"),
					resource.TestCheckResourceAttr(resourceId, "time_period.0.range_list.0.start_time", "Monday,01:00"),
					resource.TestCheckResourceAttr(resourceId, "time_period.0.range_list.0.end_time", "Monday,03:00"),
					resource.TestCheckResourceAttr(resourceId, "target_resource.0.scope", "Tag"),
					resource.TestCheckResourceAttr(resourceId, "target_resource.0.tags.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "min_maintenance_interval", "48"),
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

func testAccCheckEcsPlanMaintenanceWindowDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ecs_plan_maintenance_window" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		_, err := ecs.NewService(client).DescribePlanMaintenanceWindow(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing plan maintenance window %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("plan maintenance window %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccAliCloudEcsPlanMaintenanceWindowBasic(name string) string {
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

		target_resource = [{
			scope = "All"
		}]

		min_maintenance_interval = 24
	}
	`, name)
}

func testAccAliCloudEcsPlanMaintenanceWindowUpdate(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	resource "alicloud_ecs_plan_maintenance_window" "default" {
		plan_window_name           = "%s-upd"
		enable                     = true
		support_maintenance_action = "PerformanceImpact"

		time_period = [{
			period_unit = "Weekly"
			range_list = [{
				start_time = "Monday,01:00"
				end_time   = "Monday,03:00"
			}]
		}]

		target_resource = [{
			scope = "Tag"
			tags = [{
				key   = "tf-testacc"
				value = var.name
			}]
		}]

		min_maintenance_interval = 48
	}
	`, name, name)
}
