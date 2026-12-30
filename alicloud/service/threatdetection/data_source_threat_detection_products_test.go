package threatdetection_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudThreatDetectionProductsDataSource(t *testing.T) {
	resourceId := "alicloud_threat_detection_product.default"
	dataSourceId := "data.alicloud_threat_detection_products.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetectionproductd%d", rand)
	vendor := fmt.Sprintf("tfaccvendor%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionProductDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionProductsConfigByIds(name, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "products.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", resourceId, "product_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "products.0.product_id", resourceId, "product_id"),
					resource.TestCheckResourceAttr(dataSourceId, "products.0.product_type", "custom"),
					resource.TestCheckResourceAttrPair(dataSourceId, "products.0.product_name", resourceId, "product_name"),
				),
			},
			{
				Config: testAccThreatDetectionProductsConfigByName(name, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "products.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "products.0.product_id", resourceId, "product_id"),
				),
			},
			{
				Config: testAccThreatDetectionProductsConfigByFilters(name, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "products.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", resourceId, "product_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "products.0.product_id", resourceId, "product_id"),
					resource.TestCheckResourceAttr(dataSourceId, "products.0.product_type", "custom"),
					resource.TestCheckResourceAttrPair(dataSourceId, "products.0.vendor_id", resourceId, "vendor_id"),
				),
			},
			{
				// product_type mismatch must exclude the custom product.
				Config: testAccThreatDetectionProductsConfigNameAndType(name, vendor, "preset"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "products.#", "0"),
				),
			},
			{
				// vendor_id mismatch must exclude the product.
				Config: testAccThreatDetectionProductsConfigNameAndVendor(name, vendor, "vd-tfatccmissing"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "products.#", "0"),
				),
			},
			{
				// A product_name that matches no product returns zero results.
				Config: testAccThreatDetectionProductsConfigNameMismatch(name, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "products.#", "0"),
				),
			},
			{
				Config: testAccThreatDetectionProductsConfigNotFound(name, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "products.#", "0"),
				),
			},
		},
	})
}

func testAccThreatDetectionProductsConfigBase(name, vendor, filters string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_product" "default" {
  product_name = var.name
  vendor_name  = "%s"
}

data "alicloud_threat_detection_products" "default" {
%s
}
`, name, vendor, filters)
}

func testAccThreatDetectionProductsConfigByIds(name, vendor string) string {
	return testAccThreatDetectionProductsConfigBase(name, vendor,
		"  product_ids = [alicloud_threat_detection_product.default.product_id]")
}

func testAccThreatDetectionProductsConfigByName(name, vendor string) string {
	return testAccThreatDetectionProductsConfigBase(name, vendor,
		"  product_name = alicloud_threat_detection_product.default.product_name")
}

func testAccThreatDetectionProductsConfigByFilters(name, vendor string) string {
	return testAccThreatDetectionProductsConfigBase(name, vendor,
		"  product_name = alicloud_threat_detection_product.default.product_name\n  product_type = \"custom\"\n  vendor_id    = alicloud_threat_detection_product.default.vendor_id")
}

func testAccThreatDetectionProductsConfigNameAndType(name, vendor, productType string) string {
	return testAccThreatDetectionProductsConfigBase(name, vendor,
		fmt.Sprintf("  product_name = alicloud_threat_detection_product.default.product_name\n  product_type = \"%s\"", productType))
}

func testAccThreatDetectionProductsConfigNameAndVendor(name, vendor, vendorId string) string {
	return testAccThreatDetectionProductsConfigBase(name, vendor,
		fmt.Sprintf("  product_name = alicloud_threat_detection_product.default.product_name\n  vendor_id    = \"%s\"", vendorId))
}

func testAccThreatDetectionProductsConfigNameMismatch(name, vendor string) string {
	return testAccThreatDetectionProductsConfigBase(name, vendor,
		"  product_name = \"tfacc-not-exist-product-name\"")
}

func testAccThreatDetectionProductsConfigNotFound(name, vendor string) string {
	return testAccThreatDetectionProductsConfigBase(name, vendor,
		"  product_ids = [\"tfacc-not-exist-0\"]")
}
