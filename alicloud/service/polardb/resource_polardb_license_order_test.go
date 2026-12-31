package polardb_test

import (
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The license order is free of charge, CreateOrGetVirtualLicenseOrder is
// idempotent per account and engine, and the resource delete is a documented
// no-op, so the orders the tests use stay in the account and no CheckDestroy
// applies.
func TestAccAliCloudPolarDBLicenseOrder_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccPolarDbLicenseOrderConfig("PG"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_polardb_license_order.default", "id"),
					resource.TestCheckResourceAttr("alicloud_polardb_license_order.default", "engine", "PG"),
					resource.TestCheckResourceAttr("alicloud_polardb_license_order.default", "package_type", "pre_generation_long_term"),
					resource.TestCheckResourceAttr("alicloud_polardb_license_order.default", "package_validity", "30 years"),
					resource.TestCheckResourceAttr("alicloud_polardb_license_order.default", "purchase_channel", "aliyun_market"),
					// The counters describe the order's usage in the shared
					// account; the create is idempotent per account and engine,
					// so an existing order can carry a non-zero count.
					resource.TestCheckResourceAttrSet("alicloud_polardb_license_order.default", "activated_code_count"),
					resource.TestCheckResourceAttrSet("alicloud_polardb_license_order.default", "activation_code_quota"),
					resource.TestCheckResourceAttr("alicloud_polardb_license_order.default", "allow_empty_system_identifier", "true"),
					resource.TestCheckResourceAttr("alicloud_polardb_license_order.default", "is_virtual_order", "true"),
					resource.TestCheckResourceAttr("alicloud_polardb_license_order.default", "is_virtual_order_frozen", "false"),
					resource.TestCheckResourceAttrSet("alicloud_polardb_license_order.default", "gmt_created"),
					resource.TestCheckResourceAttrSet("alicloud_polardb_license_order.default", "gmt_modified"),
					// virtual_order_id comes from the DescribeLicenseOrders
					// element, which carries VirtualAliyunOrderId.
					resource.TestCheckResourceAttrSet("alicloud_polardb_license_order.default", "virtual_order_id"),
				),
			},
			{
				// Import by the bare AliyunOrderId; the same attributes must come
				// back through the DescribeLicenseOrderDetails read path.
				ResourceName:      "alicloud_polardb_license_order.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// engine is replacement-only: a new value must plan a replace
				// instead of an update, and the MySQL order is a different one.
				Config: testAccPolarDbLicenseOrderConfig("MySQL"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_polardb_license_order.default", "engine", "MySQL"),
					resource.TestCheckResourceAttrSet("alicloud_polardb_license_order.default", "id"),
				),
			},
			{
				// The replaced order must also import cleanly by the bare
				// AliyunOrderId.
				ResourceName:      "alicloud_polardb_license_order.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Importing an order the service answers with
				// InvalidLicenseOrderId.NotFound removes the imported state and
				// makes the import fail instead of saving a phantom resource.
				Config:        testAccPolarDbLicenseOrderConfig("MySQL"),
				ResourceName:  "alicloud_polardb_license_order.default",
				ImportState:   true,
				ImportStateId: "202611000000000999",
				ExpectError:   regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}

func testAccPolarDbLicenseOrderConfig(engine string) string {
	return `
resource "alicloud_polardb_license_order" "default" {
  engine = "` + engine + `"
}
`
}
