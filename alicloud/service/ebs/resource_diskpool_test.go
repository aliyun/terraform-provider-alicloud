package ebs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ebs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	plancheck "github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const diskPoolResourceId = "alicloud_ebs_disk_pool.default"

const diskPoolDeletedStatus = "Deleted"

const diskPoolAgenticDiskResourceId = "alicloud_ecs_disk.default"

func TestAccAliCloudEbsDiskPool_basic0(t *testing.T) {
	var diskPoolIdBeforeUpdate string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
		},
		IDRefreshName:            diskPoolResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDiskPoolDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDiskPoolBasicConfig(10240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(diskPoolResourceId, "id"),
					resource.TestCheckResourceAttrSet(diskPoolResourceId, "disk_pool_id"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "zone_id", "cn-shanghai-f"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "10240"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "type", "Standard"),
					resource.TestCheckResourceAttrSet(diskPoolResourceId, "region_id"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "status", "Running"),
					captureDiskPoolId(&diskPoolIdBeforeUpdate),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// capacity_gb is updated in place.
				Config: testAccDiskPoolBasicConfig(11264),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "11264"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "status", "Running"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeUpdate),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Shrink the same pool back to its original capacity.
				Config: testAccDiskPoolBasicConfig(10240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "10240"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "status", "Running"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeUpdate),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A timeouts-only change also triggers Update, but no remote
				// change is needed, so the UpdateDiskPool call is skipped and
				// the remote state is refreshed instead of re-requesting the
				// current capacity (AI review 269439787).
				Config: testAccDiskPoolBasicConfigWithTimeouts(10240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "10240"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "status", "Running"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeUpdate),
				),
			},
			{
				ResourceName:            diskPoolResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Shrinking below the minimum capacity the service accepts must
				// be rejected by UpdateDiskPool; the provider keeps the prior
				// state so the next destroy still removes the pool.
				Config:      testAccDiskPoolShrinkBelowMinimumConfig(),
				ExpectError: regexp.MustCompile("calling UpdateDiskPool"),
			},
		},
	})
}

func TestAccAliCloudEbsDiskPool_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccebsdiskpool%d", rand)
	var diskPoolIdBeforeReplace string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
		},
		IDRefreshName:            diskPoolResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDiskPoolDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDiskPoolCompleteConfig(name, 10240, true, 0.2, 0.1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(diskPoolResourceId, "id"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "zone_id", "cn-shanghai-f"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "10240"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "type", "Standard"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "disk_pool_name", name),
					resource.TestCheckResourceAttr(diskPoolResourceId, "enable_auto_expand", "true"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_target_threshold", "0.2"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_trigger_free_threshold", "0.1"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "status", "Running"),
					captureDiskPoolId(&diskPoolIdBeforeReplace),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDiskPoolCompleteConfig(name, 11264, true, 0.2, 0.1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "11264"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeReplace),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDiskPoolsDataSourceByIdsConfig(name, 11264),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "pools.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_ebs_disk_pools.default", "pools.0.id", diskPoolResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_ebs_disk_pools.default", "pools.0.disk_pool_name", diskPoolResourceId, "disk_pool_name"),
					resource.TestCheckResourceAttrPair("data.alicloud_ebs_disk_pools.default", "pools.0.zone_id", diskPoolResourceId, "zone_id"),
					resource.TestCheckResourceAttrPair("data.alicloud_ebs_disk_pools.default", "pools.0.capacity_gb", diskPoolResourceId, "capacity_gb"),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The data source accepts an explicit region_id matching the
				// provider region and backfills each pool's region_id from the
				// request region.
				Config: testAccDiskPoolsDataSourceByRegionIdConfig(name, 11264),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "region_id", "cn-shanghai"),
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "pools.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "pools.0.region_id", "cn-shanghai"),
					resource.TestCheckResourceAttrPair("data.alicloud_ebs_disk_pools.default", "pools.0.id", diskPoolResourceId, "id"),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDiskPoolsDataSourceByNameConfig(name, 11264),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "pools.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_ebs_disk_pools.default", "pools.0.id", diskPoolResourceId, "id"),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDiskPoolsDataSourceByStatusConfig(name, 11264),
				Check:  checkDiskPoolFilter("status"),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDiskPoolsDataSourceByZoneConfig(name, 11264),
				Check:  checkDiskPoolFilter("zone_id"),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A legal filter that matches nothing must return an empty result.
				Config: testAccDiskPoolsDataSourceNoMatchConfig(name, 11264),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "pools.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "ids.#", "0"),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the Optional+Computed attributes keeps the remote
				// values without replacing the pool.
				Config: testAccDiskPoolBasicConfig(11264),
				Check: resource.ComposeTestCheckFunc(
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeReplace),
					resource.TestCheckResourceAttr(diskPoolResourceId, "disk_pool_name", name),
					resource.TestCheckResourceAttr(diskPoolResourceId, "enable_auto_expand", "true"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_target_threshold", "0.2"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_trigger_free_threshold", "0.1"),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing a create-only attribute forces replacement.
				Config: testAccDiskPoolCompleteConfig(name+"x", 11264, true, 0.2, 0.1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "11264"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "disk_pool_name", name+"x"),
					assertDiskPoolIdChanged(&diskPoolIdBeforeReplace),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudEbsDiskPool_complete_autoExpandUpdate(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccebsdiskpool%d", rand)
	var diskPoolIdBeforeUpdate string
	var agenticDiskIdBeforeUpdate string

	autoExpandUpdatePlan := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(diskPoolResourceId, plancheck.ResourceActionUpdate),
		},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
		},
		IDRefreshName:            diskPoolResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDiskPoolDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDiskPoolAutoExpandUpdateConfig(name, 10240, true, 0.2, 0.1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "10240"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "enable_auto_expand", "true"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_target_threshold", "0.2"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_trigger_free_threshold", "0.1"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "status", "Running"),
					resource.TestCheckResourceAttr(diskPoolAgenticDiskResourceId, "category", "cloud_agentic_disk"),
					resource.TestCheckResourceAttrPair(diskPoolAgenticDiskResourceId, "storage_cluster_id", diskPoolResourceId, "id"),
					captureDiskPoolId(&diskPoolIdBeforeUpdate),
					captureAgenticDiskId(&agenticDiskIdBeforeUpdate),
					assertDiskPoolRemoteAutoResizePolicy(true, diskPoolTestFloat64Ptr(0.2), diskPoolTestFloat64Ptr(0.1)),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing only the expansion step ratio keeps the switch and the
				// free-capacity trigger threshold.
				Config:           testAccDiskPoolAutoExpandUpdateConfig(name, 10240, true, 0.3, 0.1),
				ConfigPlanChecks: autoExpandUpdatePlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "enable_auto_expand", "true"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_target_threshold", "0.3"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_trigger_free_threshold", "0.1"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeUpdate),
					assertAgenticDiskIdUnchanged(&agenticDiskIdBeforeUpdate),
					assertDiskPoolRemoteAutoResizePolicy(true, diskPoolTestFloat64Ptr(0.3), diskPoolTestFloat64Ptr(0.1)),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing only the trigger threshold keeps the switch and the
				// expansion step ratio.
				Config:           testAccDiskPoolAutoExpandUpdateConfig(name, 10240, true, 0.3, 0.2),
				ConfigPlanChecks: autoExpandUpdatePlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "enable_auto_expand", "true"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_target_threshold", "0.3"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_trigger_free_threshold", "0.2"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeUpdate),
					assertAgenticDiskIdUnchanged(&agenticDiskIdBeforeUpdate),
					assertDiskPoolRemoteAutoResizePolicy(true, diskPoolTestFloat64Ptr(0.3), diskPoolTestFloat64Ptr(0.2)),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Disabling automatic expansion is an in-place update; the pool and
				// the in-pool disk stay untouched. While the switch is off,
				// GetDiskPool omits both thresholds, so this step asserts the remote
				// switch, and the thresholds are verified again after re-enabling.
				Config:           testAccDiskPoolAutoExpandUpdateConfig(name, 10240, false, 0.3, 0.2),
				ConfigPlanChecks: autoExpandUpdatePlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "enable_auto_expand", "false"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_target_threshold", "0.3"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_trigger_free_threshold", "0.2"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "status", "Running"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeUpdate),
					assertAgenticDiskIdUnchanged(&agenticDiskIdBeforeUpdate),
					assertDiskPoolRemoteAutoResizePolicy(false, nil, nil),
				),
			},
			{
				// A disabled pool has no threshold values in the GetDiskPool
				// response, so the import cannot restore them; the precise ignores
				// keep the import round-trip for every other attribute.
				ResourceName:            diskPoolResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"expand_target_threshold", "expand_trigger_free_threshold"},
			},
			{
				// Re-enabling automatic expansion re-asserts both thresholds
				// through the complete policy submission, and the remote policy
				// echoes them again. The disabled window does not expose the
				// thresholds, so their server-side retention is not observable
				// while the switch stays off.
				Config:           testAccDiskPoolAutoExpandUpdateConfig(name, 10240, true, 0.3, 0.2),
				ConfigPlanChecks: autoExpandUpdatePlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "enable_auto_expand", "true"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_target_threshold", "0.3"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_trigger_free_threshold", "0.2"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeUpdate),
					assertAgenticDiskIdUnchanged(&agenticDiskIdBeforeUpdate),
					assertDiskPoolRemoteAutoResizePolicy(true, diskPoolTestFloat64Ptr(0.3), diskPoolTestFloat64Ptr(0.2)),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Capacity and expansion policy changes in one apply both succeed.
				Config:           testAccDiskPoolAutoExpandUpdateConfig(name, 11264, true, 0.4, 0.1),
				ConfigPlanChecks: autoExpandUpdatePlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolResourceId, "capacity_gb", "11264"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "enable_auto_expand", "true"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_target_threshold", "0.4"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "expand_trigger_free_threshold", "0.1"),
					resource.TestCheckResourceAttr(diskPoolResourceId, "status", "Running"),
					assertDiskPoolIdUnchanged(&diskPoolIdBeforeUpdate),
					assertAgenticDiskIdUnchanged(&agenticDiskIdBeforeUpdate),
					assertDiskPoolRemoteAutoResizePolicy(true, diskPoolTestFloat64Ptr(0.4), diskPoolTestFloat64Ptr(0.1)),
				),
			},
			{
				ResourceName:      diskPoolResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccDiskPoolAutoExpandUpdateConfig(name string, capacityGb int, enableAutoExpand bool, targetThreshold, freeThreshold float64) string {
	return fmt.Sprintf(`
resource "alicloud_ebs_disk_pool" "default" {
  zone_id                       = "cn-shanghai-f"
  capacity_gb                   = %d
  type                          = "Standard"
  disk_pool_name                = "%s"
  enable_auto_expand            = %t
  expand_target_threshold       = %s
  expand_trigger_free_threshold = %s
}

resource "alicloud_ecs_disk" "default" {
  zone_id            = alicloud_ebs_disk_pool.default.zone_id
  category           = "cloud_agentic_disk"
  size               = 20
  storage_cluster_id = alicloud_ebs_disk_pool.default.id
}
`, capacityGb, name, enableAutoExpand, formatDiskPoolFloat(targetThreshold), formatDiskPoolFloat(freeThreshold))
}

func testAccDiskPoolBasicConfig(capacityGb int) string {
	return fmt.Sprintf(`
resource "alicloud_ebs_disk_pool" "default" {
  zone_id     = "cn-shanghai-f"
  capacity_gb = %d
  type        = "Standard"
}
`, capacityGb)
}

func testAccDiskPoolBasicConfigWithTimeouts(capacityGb int) string {
	return fmt.Sprintf(`
resource "alicloud_ebs_disk_pool" "default" {
  zone_id     = "cn-shanghai-f"
  capacity_gb = %d
  type        = "Standard"

  timeouts {
    update = "20m"
  }
}
`, capacityGb)
}

func testAccDiskPoolShrinkBelowMinimumConfig() string {
	return `
resource "alicloud_ebs_disk_pool" "default" {
  zone_id     = "cn-shanghai-f"
  capacity_gb = 1
  type        = "Standard"

  timeouts {
    update = "1m"
  }
}
`
}

func testAccDiskPoolCompleteConfig(name string, capacityGb int, enableAutoExpand bool, targetThreshold, freeThreshold float64) string {
	return fmt.Sprintf(`
resource "alicloud_ebs_disk_pool" "default" {
  zone_id                       = "cn-shanghai-f"
  capacity_gb                   = %d
  type                          = "Standard"
  disk_pool_name                = "%s"
  enable_auto_expand            = %t
  expand_target_threshold       = %s
  expand_trigger_free_threshold = %s
}
`, capacityGb, name, enableAutoExpand, formatDiskPoolFloat(targetThreshold), formatDiskPoolFloat(freeThreshold))
}

func testAccDiskPoolsDataSourceByIdsConfig(name string, capacityGb int) string {
	return testAccDiskPoolCompleteConfig(name, capacityGb, true, 0.2, 0.1) + `
data "alicloud_ebs_disk_pools" "default" {
  ids = [alicloud_ebs_disk_pool.default.id]
}
`
}

func testAccDiskPoolsDataSourceByRegionIdConfig(name string, capacityGb int) string {
	return testAccDiskPoolCompleteConfig(name, capacityGb, true, 0.2, 0.1) + `
data "alicloud_ebs_disk_pools" "default" {
  region_id = "cn-shanghai"
  ids       = [alicloud_ebs_disk_pool.default.id]
}
`
}

func testAccDiskPoolsDataSourceByNameConfig(name string, capacityGb int) string {
	return testAccDiskPoolCompleteConfig(name, capacityGb, true, 0.2, 0.1) + `
data "alicloud_ebs_disk_pools" "default" {
  disk_pool_name = alicloud_ebs_disk_pool.default.disk_pool_name
}
`
}

// Status and zone are shared by other pools in the test account. Verify the
// entire result and the presence of this pool without relying on list order.
func checkDiskPoolFilter(field string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resources := s.RootModule().Resources
		pool, data := resources[diskPoolResourceId], resources[diskPoolsDataSourceId]
		if pool == nil || pool.Primary == nil || data == nil || data.Primary == nil {
			return fmt.Errorf("missing disk pool or data source state")
		}
		want := pool.Primary.Attributes[field]
		attrs := data.Primary.Attributes
		count, err := strconv.Atoi(attrs["pools.#"])
		if err != nil || count < 1 || want == "" || pool.Primary.ID == "" {
			return fmt.Errorf("invalid disk pool result for %s=%q: pools.#=%q, id=%q", field, want, attrs["pools.#"], pool.Primary.ID)
		}
		found := false
		for i := 0; i < count; i++ {
			prefix := fmt.Sprintf("pools.%d.", i)
			if got := attrs[prefix+field]; got != want {
				return fmt.Errorf("%s%s = %q, expected %q", prefix, field, got, want)
			}
			if attrs[prefix+"id"] == pool.Primary.ID {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("disk pool %s missing from %s=%q results", pool.Primary.ID, field, want)
		}
		return nil
	}
}

func testAccDiskPoolsDataSourceByStatusConfig(name string, capacityGb int) string {
	return testAccDiskPoolCompleteConfig(name, capacityGb, true, 0.2, 0.1) + `
data "alicloud_ebs_disk_pools" "default" {
  status = alicloud_ebs_disk_pool.default.status
}
`
}

func testAccDiskPoolsDataSourceByZoneConfig(name string, capacityGb int) string {
	return testAccDiskPoolCompleteConfig(name, capacityGb, true, 0.2, 0.1) + `
data "alicloud_ebs_disk_pools" "default" {
  zone_id = alicloud_ebs_disk_pool.default.zone_id
}
`
}

func testAccDiskPoolsDataSourceNoMatchConfig(name string, capacityGb int) string {
	return testAccDiskPoolCompleteConfig(name, capacityGb, true, 0.2, 0.1) + `
data "alicloud_ebs_disk_pools" "default" {
  disk_pool_name = "tf-acc-nonexistent-diskpool"
}
`
}

func formatDiskPoolFloat(v float64) string {
	return fmt.Sprintf("%g", v)
}

func captureDiskPoolId(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[diskPoolResourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", diskPoolResourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func assertDiskPoolIdUnchanged(previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[diskPoolResourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", diskPoolResourceId)
		}
		if *previous == "" {
			return fmt.Errorf("previous DiskPool ID was not captured")
		}
		if rs.Primary.ID != *previous {
			return fmt.Errorf("expected DiskPool ID to stay %s, got %s", *previous, rs.Primary.ID)
		}
		return nil
	}
}

func assertDiskPoolIdChanged(previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[diskPoolResourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", diskPoolResourceId)
		}
		if *previous == "" {
			return fmt.Errorf("previous DiskPool ID was not captured")
		}
		if rs.Primary.ID == *previous {
			return fmt.Errorf("expected DiskPool ID to change after replacing create-only attributes, got %s", rs.Primary.ID)
		}
		return nil
	}
}

func captureAgenticDiskId(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[diskPoolAgenticDiskResourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("%s not found in state", diskPoolAgenticDiskResourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func assertAgenticDiskIdUnchanged(previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[diskPoolAgenticDiskResourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("%s not found in state", diskPoolAgenticDiskResourceId)
		}
		if *previous == "" {
			return fmt.Errorf("previous agentic disk ID was not captured")
		}
		if rs.Primary.ID != *previous {
			return fmt.Errorf("expected agentic disk ID to stay %s, got %s", *previous, rs.Primary.ID)
		}
		return nil
	}
}

// assertDiskPoolRemoteAutoResizePolicy reads the policy directly from the
// GetDiskPool response so a single-attribute update is checked against the
// remote state instead of only against the refreshed Terraform state. The API
// omits both thresholds while automatic expansion is disabled, so a nil
// expected threshold skips that comparison.
func assertDiskPoolRemoteAutoResizePolicy(enableAutoExpand bool, targetThreshold, triggerThreshold *float64) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[diskPoolResourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("%s not found in state", diskPoolResourceId)
		}
		object, err := ebs.NewEbsService(acctest.Provider.Meta().(*client.AliyunClient)).DescribeDiskPool(context.Background(), rs.Primary.ID, acctest.DefaultRegionToTest)
		if err != nil {
			return fmt.Errorf("describing %s: %s", rs.Primary.ID, err)
		}
		policy, err := diskPoolRemoteAutoResizePolicy(object)
		if err != nil {
			return err
		}
		if policy.enableAutoExpand == nil || *policy.enableAutoExpand != enableAutoExpand {
			return fmt.Errorf("remote EnableAutoExpand = %v, want %t", policy.enableAutoExpand, enableAutoExpand)
		}
		if targetThreshold != nil {
			if policy.expandTargetThreshold == nil {
				return fmt.Errorf("GetDiskPool response has no ExpandTargetThreshold, want %v", *targetThreshold)
			}
			if math.Abs(*policy.expandTargetThreshold-*targetThreshold) > 1e-9 {
				return fmt.Errorf("remote ExpandTargetThreshold = %v, want %v", *policy.expandTargetThreshold, *targetThreshold)
			}
		}
		if triggerThreshold != nil {
			if policy.expandTriggerFreeThreshold == nil {
				return fmt.Errorf("GetDiskPool response has no ExpandTriggerFreeThreshold, want %v", *triggerThreshold)
			}
			if math.Abs(*policy.expandTriggerFreeThreshold-*triggerThreshold) > 1e-9 {
				return fmt.Errorf("remote ExpandTriggerFreeThreshold = %v, want %v", *policy.expandTriggerFreeThreshold, *triggerThreshold)
			}
		}
		return nil
	}
}

func diskPoolTestFloat64Ptr(v float64) *float64 {
	return &v
}

type diskPoolRemoteAutoResizePolicyValue struct {
	enableAutoExpand           *bool
	expandTargetThreshold      *float64
	expandTriggerFreeThreshold *float64
}

func diskPoolRemoteAutoResizePolicy(object map[string]interface{}) (diskPoolRemoteAutoResizePolicyValue, error) {
	var result diskPoolRemoteAutoResizePolicyValue
	policy := struct {
		EnableAutoExpand           *bool    `json:"enableAutoExpand"`
		ExpandTargetThreshold      *float64 `json:"expandTargetThreshold"`
		ExpandTriggerFreeThreshold *float64 `json:"expandTriggerFreeThreshold"`
	}{}
	if raw, ok := object["AutoResizePolicy"]; ok && raw != nil {
		text, ok := raw.(string)
		if !ok {
			return result, fmt.Errorf("unexpected AutoResizePolicy value %T", raw)
		}
		if text != "" {
			if err := json.Unmarshal([]byte(text), &policy); err != nil {
				return result, fmt.Errorf("parsing AutoResizePolicy: %s", err)
			}
		}
	}
	result.enableAutoExpand = policy.EnableAutoExpand
	if raw, ok := object["EnableAutoExpand"]; ok && raw != nil {
		switch v := raw.(type) {
		case bool:
			result.enableAutoExpand = &v
		case string:
			parsed, err := strconv.ParseBool(v)
			if err != nil {
				return result, fmt.Errorf("parsing EnableAutoExpand: %s", err)
			}
			result.enableAutoExpand = &parsed
		default:
			return result, fmt.Errorf("unexpected EnableAutoExpand value %T", raw)
		}
	}
	if result.enableAutoExpand == nil {
		return result, fmt.Errorf("GetDiskPool response has no EnableAutoExpand")
	}
	result.expandTargetThreshold = policy.ExpandTargetThreshold
	if raw, ok := object["ExpandTargetThreshold"]; ok && raw != nil {
		parsed, err := strconv.ParseFloat(fmt.Sprint(raw), 64)
		if err != nil {
			return result, fmt.Errorf("parsing ExpandTargetThreshold: %s", err)
		}
		result.expandTargetThreshold = &parsed
	}
	result.expandTriggerFreeThreshold = policy.ExpandTriggerFreeThreshold
	if raw, ok := object["ExpandTriggerFreeThreshold"]; ok && raw != nil {
		parsed, err := strconv.ParseFloat(fmt.Sprint(raw), 64)
		if err != nil {
			return result, fmt.Errorf("parsing ExpandTriggerFreeThreshold: %s", err)
		}
		result.expandTriggerFreeThreshold = &parsed
	}
	return result, nil
}

func testAccCheckDiskPoolDestroy(s *terraform.State) error {
	apiClient := acctest.Provider.Meta().(*client.AliyunClient)
	return testAccCheckDiskPoolDestroyWithDescribe(s, acctest.DefaultRegionToTest, func(id, region string) (map[string]interface{}, error) {
		return ebs.NewEbsService(apiClient).DescribeDiskPool(context.Background(), id, region)
	})
}

// testAccCheckDiskPoolDestroyWithDescribe matches the delete waiter: a missing
// DiskPool or the soft-deleted Deleted terminal status counts as destroyed,
// while any still-existing status or classification error fails.
func testAccCheckDiskPoolDestroyWithDescribe(s *terraform.State, region string, describe func(id, region string) (map[string]interface{}, error)) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ebs_disk_pool" || rs.Primary == nil || rs.Primary.ID == "" {
			continue
		}
		object, err := describe(rs.Primary.ID, region)
		if err != nil {
			if !errs.IsProviderNotFound(err) {
				return fmt.Errorf("describing diskpool %s failed: %s", rs.Primary.ID, err)
			}
			continue
		}
		if status := fmt.Sprint(object["Status"]); status != diskPoolDeletedStatus {
			return fmt.Errorf("diskpool %s still exists with status %q", rs.Primary.ID, status)
		}
	}
	return nil
}

func TestUnitDiskPoolCheckDestroyTerminalStatus(t *testing.T) {
	state := &terraform.State{Modules: []*terraform.ModuleState{{
		Path: []string{"root"},
		Resources: map[string]*terraform.ResourceState{
			diskPoolResourceId: {
				Type:    "alicloud_ebs_disk_pool",
				Primary: &terraform.InstanceState{ID: "dp-unit-test"},
			},
		},
	}}}
	cases := []struct {
		name          string
		object        map[string]interface{}
		describeErr   error
		wantErrorPart string
	}{
		{name: "soft-deleted terminal status counts as destroyed", object: map[string]interface{}{"Status": diskPoolDeletedStatus}},
		{name: "provider not found counts as destroyed", describeErr: errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil)},
		{name: "running pool still exists", object: map[string]interface{}{"Status": "Running"}, wantErrorPart: "still exists"},
		{name: "deleting pool still exists", object: map[string]interface{}{"Status": "Deleting"}, wantErrorPart: "still exists"},
		{name: "missing status still exists", object: map[string]interface{}{}, wantErrorPart: "still exists"},
		{name: "unrelated describe error fails", describeErr: fmt.Errorf("gateway failed"), wantErrorPart: "describing diskpool"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var gotID, gotRegion string
			err := testAccCheckDiskPoolDestroyWithDescribe(state, "cn-shanghai", func(id, region string) (map[string]interface{}, error) {
				gotID, gotRegion = id, region
				return c.object, c.describeErr
			})
			if gotID != "dp-unit-test" || gotRegion != "cn-shanghai" {
				t.Fatalf("describe called with (%q, %q), want (%q, %q)", gotID, gotRegion, "dp-unit-test", "cn-shanghai")
			}
			if c.wantErrorPart == "" {
				if err != nil {
					t.Fatalf("expected destroy check to pass, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.wantErrorPart) {
				t.Fatalf("expected error containing %q, got %v", c.wantErrorPart, err)
			}
		})
	}
}
