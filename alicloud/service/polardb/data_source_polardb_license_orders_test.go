package polardb_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudPolarDBLicenseOrdersDataSource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			// The service returns an empty list for an unfiltered query, so the
			// data source is queried by the AliyunOrderId of the created order.
			{
				Config: testAccPolarDbLicenseOrdersConfig("alicloud_polardb_license_order.default.id", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "total_record_count", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_polardb_license_orders.default", "orders.0.aliyun_order_id", "alicloud_polardb_license_order.default", "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_polardb_license_orders.default", "orders.0.virtual_order_id", "alicloud_polardb_license_order.default", "virtual_order_id"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.0.engine", "PG"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.0.package_type", "pre_generation_long_term"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.0.package_validity", "30 years"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.0.purchase_channel", "aliyun_market"),
					// The counters describe the order's usage in the shared
					// account; the create is idempotent per account and engine,
					// so an existing order can carry a non-zero count.
					resource.TestCheckResourceAttrSet("data.alicloud_polardb_license_orders.default", "orders.0.activated_code_count"),
					resource.TestCheckResourceAttrSet("data.alicloud_polardb_license_orders.default", "orders.0.activation_code_quota"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.0.allow_empty_system_identifier", "true"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.0.is_virtual_order", "true"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.0.is_virtual_order_frozen", "false"),
					resource.TestCheckResourceAttrSet("data.alicloud_polardb_license_orders.default", "orders.0.gmt_created"),
					resource.TestCheckResourceAttrSet("data.alicloud_polardb_license_orders.default", "orders.0.gmt_modified"),
				),
			},
			// The matching filters keep the created order visible.
			{
				Config: testAccPolarDbLicenseOrdersConfig("alicloud_polardb_license_order.default.id", `
  virtual_order    = true
  purchase_channel = "aliyun_market"
  package_type     = "pre_generation_long_term"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "total_record_count", "1"),
				),
			},
			// Each filter narrows the result: a value the order does not have
			// returns no rows, so these steps prove the filters are sent and
			// applied rather than ignored.
			{
				Config: testAccPolarDbLicenseOrdersConfig("alicloud_polardb_license_order.default.id", `
  virtual_order = false`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "total_record_count", "0"),
				),
			},
			{
				Config: testAccPolarDbLicenseOrdersConfig("alicloud_polardb_license_order.default.id", `
  purchase_channel = "aliyun_public"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "total_record_count", "0"),
				),
			},
			{
				Config: testAccPolarDbLicenseOrdersConfig("alicloud_polardb_license_order.default.id", `
  package_type = "single_node_subscribe"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "total_record_count", "0"),
				),
			},
			// The pagination arithmetic still walks to the reported total: a
			// page size of 1 reads the whole result and stops once the rows
			// cover TotalRecordCount.
			{
				Config: testAccPolarDbLicenseOrdersConfig("alicloud_polardb_license_order.default.id", `
  page_size = 1`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "total_record_count", "1"),
				),
			},
			// A start page past the result reads nothing: the service answers an
			// out-of-range page with an empty list while still reporting the
			// total (probed with PageSize=1, PageNumber=2).
			{
				Config: testAccPolarDbLicenseOrdersConfig("alicloud_polardb_license_order.default.id", `
  page_size   = 1
  page_number = 2`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "total_record_count", "1"),
				),
			},
			// No match: the service answers a filtered query for an unknown
			// order with an empty list instead of an error.
			{
				Config: testAccPolarDbLicenseOrdersConfig(`"202611000000000999"`, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "orders.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_polardb_license_orders.default", "total_record_count", "0"),
				),
			},
		},
	})
}

func testAccPolarDbLicenseOrdersConfig(orderId string, extra string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_license_order" "default" {
  engine = "PG"
}
data "alicloud_polardb_license_orders" "default" {
  aliyun_order_id = %s%s
}
`, orderId, extra)
}
