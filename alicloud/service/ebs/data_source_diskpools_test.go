package ebs_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const diskPoolsDataSourceId = "data.alicloud_ebs_disk_pools.default"

func TestAccAliCloudEbsDiskPoolsDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccebsdiskpool%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDiskPoolDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDiskPoolsDataSourceByIdsConfig(name, 10240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolsDataSourceId, "pools.#", "1"),
					resource.TestCheckResourceAttr(diskPoolsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(diskPoolsDataSourceId, "pools.0.id", diskPoolResourceId, "id"),
					resource.TestCheckResourceAttrPair(diskPoolsDataSourceId, "pools.0.disk_pool_id", diskPoolResourceId, "disk_pool_id"),
					resource.TestCheckResourceAttrPair(diskPoolsDataSourceId, "pools.0.capacity_gb", diskPoolResourceId, "capacity_gb"),
					resource.TestCheckResourceAttrPair(diskPoolsDataSourceId, "pools.0.type", diskPoolResourceId, "type"),
					resource.TestCheckResourceAttrPair(diskPoolsDataSourceId, "pools.0.status", diskPoolResourceId, "status"),
				),
			},
			{
				Config: testAccDiskPoolsDataSourceByRegionIdConfig(name, 10240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolsDataSourceId, "region_id", "cn-shanghai"),
					resource.TestCheckResourceAttr(diskPoolsDataSourceId, "pools.#", "1"),
					resource.TestCheckResourceAttr(diskPoolsDataSourceId, "pools.0.region_id", "cn-shanghai"),
					resource.TestCheckResourceAttrPair(diskPoolsDataSourceId, "pools.0.id", diskPoolResourceId, "id"),
				),
			},
			{
				Config: testAccDiskPoolsDataSourceByNameConfig(name, 10240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolsDataSourceId, "pools.#", "1"),
					resource.TestCheckResourceAttrPair(diskPoolsDataSourceId, "pools.0.id", diskPoolResourceId, "id"),
				),
			},
			{
				Config: testAccDiskPoolsDataSourceNoMatchConfig(name, 10240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(diskPoolsDataSourceId, "pools.#", "0"),
					resource.TestCheckResourceAttr(diskPoolsDataSourceId, "ids.#", "0"),
				),
			},
		},
	})
}
