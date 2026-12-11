package dlfnext_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudDlfNextVpcConfigsDataSource_basic(t *testing.T) {
	vpcName := fmt.Sprintf("tf-testAccDlfVpcConfigDs%d", tfacctest.RandIntRange(1000, 9999))
	dataSourceId := "data.alicloud_dlf_next_vpc_configs.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextVpcConfigDestroy,
		Steps: []resource.TestStep{
			{
				// The data source filters by the VPC id, so it returns exactly
				// the trusted entry this config creates.
				Config: testAccDlfNextVpcConfigWithDataSourceConfig(vpcName, `  extended_options = {
    key1 = "value1"
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "vpc_configs.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "vpc_configs.0.vpc_id", "alicloud_vpc.default", "id"),
					resource.TestCheckResourceAttr(dataSourceId, "vpc_configs.0.extended_options.key1", "value1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
				),
			},
		},
	})
}
