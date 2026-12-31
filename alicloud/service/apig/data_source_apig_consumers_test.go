package apig_test

import (
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudApigConsumer_dataSource is the companion coverage of
// data_source_apig_consumers.go: the AccTest that reads the
// alicloud_apig_consumers data source lives next to the data source file,
// like the other APIG data sources in this package. The case was moved here
// from resource_apig_consumer_test.go preserving its package, name and
// assertions; it still creates alicloud_apig_consumer.default through the
// shared helpers of the resource test file.
func TestAccAliCloudApigConsumer_dataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-ds-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerDataSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerResourceId, "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.default", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.default", "names.0", name),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_consumers.default", "consumers.0.consumer_id", apigConsumerResourceId, "consumer_id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.default", "consumers.0.name", name),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.default", "consumers.0.description", "consumer for data source test"),
				),
			},
			{
				// name_like + gateway_type filters (server-side) with an ids
				// restriction so other account consumers do not interfere.
				Config: testAccApigConsumerDataSourceFilterConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.filterd", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.filterd", "names.0", name),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_consumers.filterd", "consumers.0.consumer_id", apigConsumerResourceId, "consumer_id"),
				),
			},
			{
				// No-match negative case: an ids filter that matches nothing
				// must return an empty list instead of erroring.
				Config: testAccApigConsumerDataSourceNoMatchConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.default", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.default", "names.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumers.default", "consumers.#", "0"),
				),
			},
		},
	})
}

func testAccApigConsumerDataSourceConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "consumer for data source test"
  gateway_type = "API"

  # CreateConsumer rejects a request without any identity config
  # ("Parameter identityConfig should not be empty").
  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

data "alicloud_apig_consumers" "default" {
  ids        = [alicloud_apig_consumer.default.consumer_id]
  name_regex = "^${var.name}$"
}
`, name)
}

func testAccApigConsumerDataSourceFilterConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "consumer for data source test"
  gateway_type = "API"

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

data "alicloud_apig_consumers" "filterd" {
  ids         = [alicloud_apig_consumer.default.consumer_id]
  name_like   = var.name
  gateway_type = "API"
  output_file = "/tmp/consumers.json"
}
`, name)
}

func testAccApigConsumerDataSourceNoMatchConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "consumer for data source test"
  gateway_type = "API"

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

data "alicloud_apig_consumers" "default" {
  ids        = ["${alicloud_apig_consumer.default.consumer_id}-fake"]
  name_regex = "^${var.name}$"
}
`, name)
}
