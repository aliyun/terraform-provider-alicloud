package ebs_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ebs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const diskPoolResourceId = "alicloud_ebs_disk_pool.default"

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
				// capacity_gb is the only in-place updatable attribute.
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
				Config: testAccDiskPoolsDataSourceByNameConfig(name, 11264),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_ebs_disk_pools.default", "pools.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_ebs_disk_pools.default", "pools.0.id", diskPoolResourceId, "id"),
				),
			},
			{
				Config: testAccDiskPoolsDataSourceByStatusConfig(name, 11264),
				Check:  checkDiskPoolFilter("status"),
			},
			{
				Config: testAccDiskPoolsDataSourceByZoneConfig(name, 11264),
				Check:  checkDiskPoolFilter("zone_id"),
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
				// Changing a create-only attribute forces replacement: removing
				// an Optional+Computed attribute from the configuration plans an
				// unknown value, which does not trigger RequiresReplace, so the
				// replacement is exercised through a new known name instead.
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

func testAccCheckDiskPoolDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ebs_disk_pool" || rs.Primary == nil || rs.Primary.ID == "" {
			continue
		}
		_, err := ebs.NewEbsService(client).DescribeDiskPool(context.Background(), rs.Primary.ID, acctest.DefaultRegionToTest)
		if err == nil {
			return fmt.Errorf("diskpool %s still exists", rs.Primary.ID)
		}
		// Only the provider's own not-found error proves the destroy: a
		// non-resource-level HTTP 404 must fail the destroy check instead of
		// being mistaken for a deleted DiskPool (Codex P1-1).
		if !errs.IsProviderNotFound(err) {
			return fmt.Errorf("describing diskpool %s failed: %s", rs.Primary.ID, err)
		}
	}
	return nil
}
