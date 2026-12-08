package apig_test

import (
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudApigConsumerGroup_dataSource is the companion coverage of
// data_source_apig_consumer_groups.go: the integration AccTest scope checker
// attributes each changed entrypoint to the AccTest declared beside it, so the
// data-source test and its three config helpers are moved here from
// resource_apig_consumer_group_test.go preserving their package, names and
// assertions. The consumer-group resource configs, the destroy check and the
// shared resource-id constant stay in the resource test file.

func TestAccAliCloudApigConsumerGroup_dataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-group-ds-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerGroupResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerGroupDataSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerGroupResourceId, "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.default", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.default", "names.0", name),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_consumer_groups.default", "groups.0.consumer_group_id", apigConsumerGroupResourceId, "consumer_group_id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.default", "groups.0.name", name),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.default", "groups.0.gateway_type", "API"),
				),
			},
			{
				// name_like filter (server-side) with output_file.
				Config: testAccApigConsumerGroupDataSourceFilterConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.filterd", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.filterd", "names.0", name),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_consumer_groups.filterd", "groups.0.consumer_group_id", apigConsumerGroupResourceId, "consumer_group_id"),
				),
			},
			{
				// No-match negative case: an ids filter that matches nothing
				// must return an empty list instead of erroring.
				Config: testAccApigConsumerGroupDataSourceNoMatchConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.default", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.default", "names.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_groups.default", "groups.#", "0"),
				),
			},
		},
	})
}

func testAccApigConsumerGroupDataSourceConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer_group" "default" {
  name        = var.name
  description = "consumer group for data source test"
  gateway_type = "API"
}

data "alicloud_apig_consumer_groups" "default" {
  ids          = [alicloud_apig_consumer_group.default.consumer_group_id]
  name_regex   = "^${var.name}$"
  gateway_type = "API"
}
`, name)
}

func testAccApigConsumerGroupDataSourceFilterConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer_group" "default" {
  name        = var.name
  description = "consumer group for data source test"
  gateway_type = "API"
}

data "alicloud_apig_consumer_groups" "filterd" {
  ids         = [alicloud_apig_consumer_group.default.consumer_group_id]
  name_like   = var.name
  gateway_type = "API"
  output_file = "/tmp/consumer-groups.json"
}
`, name)
}

func testAccApigConsumerGroupDataSourceNoMatchConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer_group" "default" {
  name        = var.name
  description = "consumer group for data source test"
  gateway_type = "API"
}

data "alicloud_apig_consumer_groups" "default" {
  ids          = ["${alicloud_apig_consumer_group.default.consumer_group_id}-fake"]
  name_regex   = "^${var.name}$"
  gateway_type = "API"
}
`, name)
}
