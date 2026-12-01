package ecs_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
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

const planMaintenanceWindowResourceId = "alicloud_ecs_plan_maintenance_window.default"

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

func planMaintenanceWindowTestRegion() string {
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	return region
}

// TestAccAliCloudECSPlanMaintenanceWindow_basic covers the minimal legal config
// (scope=All, optional attributes omitted) and the server default for the
// optional+computed minimum interval, then the toggle of enable.
func TestAccAliCloudECSPlanMaintenanceWindow_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmw%d", planMaintenanceWindowTestRegion(), rand)
	var windowId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPlanMaintenanceWindowConfigBasic(name),
				Check: resource.ComposeTestCheckFunc(
					capturePlanMaintenanceWindowId(&windowId),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowResourceId, "id", planMaintenanceWindowResourceId, "plan_window_id"),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowResourceId, "plan_window_id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "plan_window_name", name),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "enable", "true"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "support_maintenance_action", "Redeploy"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.period_unit", "Daily"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.#", "1"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.0.start_time", "01:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.0.end_time", "03:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "All"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "tags.#"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "resource_group_id"),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowResourceId, "create_time"),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowResourceId, "modified_time"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPlanMaintenanceWindowConfigBasicDisabled(name),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "enable", "false"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "All"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudECSPlanMaintenanceWindow_complete covers the full legal config
// (scope=Tag with tags, Weekly period with two ranges, explicit min interval on
// Reboot) and in-place updates of min interval and tags, then an in-place change
// of the target scope from Tag to All while keeping the window identity. The
// last step is the same-version evidence that DescribePlanMaintenanceWindows
// reflects a ModifyPlanMaintenanceWindow TargetResource change on the same window.
func TestAccAliCloudECSPlanMaintenanceWindow_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwcmp%d", planMaintenanceWindowTestRegion(), rand)
	var windowId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPlanMaintenanceWindowConfigComplete(name),
				Check: resource.ComposeTestCheckFunc(
					capturePlanMaintenanceWindowId(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "enable", "true"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "support_maintenance_action", "Reboot"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.period_unit", "Weekly"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.#", "2"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.0.start_time", "Monday,01:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.1.start_time", "Monday,04:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "Tag"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "tags.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowResourceId, "tags.*", map[string]string{
						"key":   "Environment",
						"value": "Production",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowResourceId, "tags.*", map[string]string{
						"key":   "Team",
						"value": "Platform",
					}),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "48"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPlanMaintenanceWindowConfigCompleteUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "plan_window_name", name+"-upd"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "12"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "tags.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowResourceId, "tags.*", map[string]string{
						"key":   "Team",
						"value": "CoreInfra",
					}),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPlanMaintenanceWindowConfigCompleteScopeAll(name),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "All"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "tags.#"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudECSPlanMaintenanceWindow_complete_resourceGroup covers the
// ResourceGroup target type, which no other scenario exercises.
func TestAccAliCloudECSPlanMaintenanceWindow_complete_resourceGroup(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwrg%d", planMaintenanceWindowTestRegion(), rand)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPlanMaintenanceWindowConfigResourceGroup(name, "first"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "ResourceGroup"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.first", "id"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "tags.#"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "12"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Change the resource group the window targets, in place.
				Config: testAccPlanMaintenanceWindowConfigResourceGroup(name, "second"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "ResourceGroup"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.second", "id"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudECSPlanMaintenanceWindow_invalidTargets covers the plan-time
// rejections for illegal target/action combinations. These never reach the API.
func TestAccAliCloudECSPlanMaintenanceWindow_invalidTargets(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwinv%d", planMaintenanceWindowTestRegion(), rand)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidAllWithTags(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "All", tags must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTagMissingTags(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "Tag", tags must contain at least one`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTagWithRG(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "Tag", resource_group_id must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidRGWithTags(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "ResourceGroup", tags must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidPerformanceInterval(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`min_maintenance_interval is only supported when support_maintenance_action`),
			},
		},
	})
}

// TestAccAliCloudECSPlanMaintenanceWindow_identity proves that a collection-backed
// Read returns the requested window and not another one: two windows coexist in
// the same scope, each resource and the name-filtered data source point at the
// correct one, and after one is destroyed the other still resolves while the
// destroyed one reports NotFound.
func TestAccAliCloudECSPlanMaintenanceWindow_identity(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	base := fmt.Sprintf("tf-testAcc%secsplanmwid%d", planMaintenanceWindowTestRegion(), rand)
	nameA := base + "a"
	nameB := base + "b"
	var idA, idB string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPlanMaintenanceWindowConfigTwoWindows(nameA, nameB),
				Check: resource.ComposeTestCheckFunc(
					capturePlanMaintenanceWindowIdOf("alicloud_ecs_plan_maintenance_window.a", &idA),
					capturePlanMaintenanceWindowIdOf("alicloud_ecs_plan_maintenance_window.b", &idB),
					func(*terraform.State) error {
						if idA == "" || idB == "" {
							return fmt.Errorf("expected two distinct window ids, got %q and %q", idA, idB)
						}
						if idA == idB {
							return fmt.Errorf("expected distinct window ids, both are %q", idA)
						}
						return nil
					},
					resource.TestCheckResourceAttr("alicloud_ecs_plan_maintenance_window.a", "plan_window_name", nameA),
					resource.TestCheckResourceAttr("alicloud_ecs_plan_maintenance_window.b", "plan_window_name", nameB),
					// The name-filtered data source must return only B, not the coexisting A.
					resource.TestCheckResourceAttr("data.alicloud_ecs_plan_maintenance_windows.by_name", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_ecs_plan_maintenance_windows.by_name", "ids.0", "alicloud_ecs_plan_maintenance_window.b", "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_ecs_plan_maintenance_windows.by_name", "windows.0.plan_window_id", "alicloud_ecs_plan_maintenance_window.b", "id"),
					resource.TestCheckResourceAttr("data.alicloud_ecs_plan_maintenance_windows.by_name", "windows.0.plan_window_name", nameB),
				),
			},
			{
				ResourceName:      "alicloud_ecs_plan_maintenance_window.a",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "alicloud_ecs_plan_maintenance_window.b",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Remove A from configuration; A is destroyed while B remains.
				Config: testAccPlanMaintenanceWindowConfigOneWindow(nameB),
				Check: func(*terraform.State) error {
					client := acctest.Provider.Meta().(*connectivity.AliyunClient)
					service := ecs.NewService(client)
					if _, err := service.DescribePlanMaintenanceWindow(context.Background(), idA); err == nil {
						return fmt.Errorf("expected window %s to be not found after destroy, but it still exists", idA)
					} else if !errs.NotFoundError(err) {
						return fmt.Errorf("expected NotFound for destroyed window %s, got: %s", idA, err)
					}
					object, err := service.DescribePlanMaintenanceWindow(context.Background(), idB)
					if err != nil {
						return fmt.Errorf("expected surviving window %s to still exist, got: %s", idB, err)
					}
					if got := fmt.Sprint(object["PlanWindowName"]); got != nameB {
						return fmt.Errorf("surviving window %s has name %q, expected %q", idB, got, nameB)
					}
					return nil
				},
			},
		},
	})
}

func capturePlanMaintenanceWindowId(id *string) resource.TestCheckFunc {
	return capturePlanMaintenanceWindowIdOf(planMaintenanceWindowResourceId, id)
}

func capturePlanMaintenanceWindowIdOf(address string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("resource %s not found in state", address)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty id", address)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func checkPlanMaintenanceWindowIdStable(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[planMaintenanceWindowResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", planMaintenanceWindowResourceId)
		}
		if *id == "" {
			return fmt.Errorf("reference id was not captured in a previous step")
		}
		if rs.Primary.ID != *id {
			return fmt.Errorf("plan maintenance window was replaced: id changed from %s to %s", *id, rs.Primary.ID)
		}
		return nil
	}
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

func testAccPlanMaintenanceWindowConfigBasic(name string) string {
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
}
`, name)
}

func testAccPlanMaintenanceWindowConfigBasicDisabled(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = false
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "All"
}
`, name)
}

func testAccPlanMaintenanceWindowConfigComplete(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Weekly"
    range_list = [{
      start_time = "Monday,01:00"
      end_time   = "Monday,03:00"
      }, {
      start_time = "Monday,04:00"
      end_time   = "Monday,06:00"
    }]
  }]

  scope = "Tag"
  tags = [{
    key   = "Environment"
    value = "Production"
    }, {
    key   = "Team"
    value = "Platform"
  }]

  min_maintenance_interval = 48
}
`, name)
}

func testAccPlanMaintenanceWindowConfigCompleteUpdated(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = "${var.name}-upd"
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Weekly"
    range_list = [{
      start_time = "Monday,01:00"
      end_time   = "Monday,03:00"
      }, {
      start_time = "Monday,04:00"
      end_time   = "Monday,06:00"
    }]
  }]

  scope = "Tag"
  tags = [{
    key   = "Environment"
    value = "Production"
    }, {
    key   = "Team"
    value = "CoreInfra"
  }]

  min_maintenance_interval = 12
}
`, name)
}

func testAccPlanMaintenanceWindowConfigCompleteScopeAll(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = "${var.name}-upd"
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Weekly"
    range_list = [{
      start_time = "Monday,01:00"
      end_time   = "Monday,03:00"
      }, {
      start_time = "Monday,04:00"
      end_time   = "Monday,06:00"
    }]
  }]

  scope = "All"

  min_maintenance_interval = 12
}
`, name)
}

func testAccPlanMaintenanceWindowConfigResourceGroup(name, target string) string {
	groupRef := "alicloud_resource_manager_resource_group.first.id"
	if target == "second" {
		groupRef = "alicloud_resource_manager_resource_group.second.id"
	}
	rgName := strings.ToLower(name)
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_resource_manager_resource_group" "first" {
  display_name        = "${var.name}-1"
  resource_group_name = "%s-1"
}

resource "alicloud_resource_manager_resource_group" "second" {
  display_name        = "${var.name}-2"
  resource_group_name = "%s-2"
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

  scope             = "ResourceGroup"
  resource_group_id = %s

  min_maintenance_interval = 12
}
`, name, rgName, rgName, groupRef)
}

func testAccPlanMaintenanceWindowConfigInvalidAllWithTags(name string) string {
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
  tags = [{
    key   = "Environment"
    value = "Production"
  }]
}
`, name)
}

func testAccPlanMaintenanceWindowConfigInvalidTagMissingTags(name string) string {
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
}
`, name)
}

func testAccPlanMaintenanceWindowConfigInvalidTagWithRG(name string) string {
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

  scope             = "Tag"
  resource_group_id = "rg-not-used-for-tag-scope"
  tags = [{
    key   = "Environment"
    value = "Production"
  }]
}
`, name)
}

func testAccPlanMaintenanceWindowConfigInvalidRGWithTags(name string) string {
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

  scope             = "ResourceGroup"
  resource_group_id = "rg-not-used-for-rg-check"
  tags = [{
    key   = "Environment"
    value = "Production"
  }]
}
`, name)
}

func testAccPlanMaintenanceWindowConfigInvalidPerformanceInterval(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "PerformanceImpact"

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
`, name)
}

func testAccPlanMaintenanceWindowConfigTwoWindows(nameA, nameB string) string {
	return fmt.Sprintf(`
variable "name_a" {
  default = "%s"
}

variable "name_b" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "a" {
  plan_window_name           = var.name_a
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
}

resource "alicloud_ecs_plan_maintenance_window" "b" {
  plan_window_name           = var.name_b
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "04:00"
      end_time   = "06:00"
    }]
  }]

  scope = "All"
}

data "alicloud_ecs_plan_maintenance_windows" "by_name" {
  name_regex = "^${var.name_b}$"
  depends_on = [alicloud_ecs_plan_maintenance_window.a, alicloud_ecs_plan_maintenance_window.b]
}
`, nameA, nameB)
}

func testAccPlanMaintenanceWindowConfigOneWindow(nameB string) string {
	return fmt.Sprintf(`
variable "name_b" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "b" {
  plan_window_name           = var.name_b
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "04:00"
      end_time   = "06:00"
    }]
  }]

  scope = "All"
}

data "alicloud_ecs_plan_maintenance_windows" "by_name" {
  name_regex = "^${var.name_b}$"
  depends_on = [alicloud_ecs_plan_maintenance_window.b]
}
`, nameB)
}
