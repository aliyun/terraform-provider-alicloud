package threatdetection_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudThreatDetectionVendorsDataSource_basic(t *testing.T) {
	dataSourceId := "data.alicloud_threat_detection_vendors.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetectionvendords%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionVendorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionVendorsDataSourceByIdsConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "vendors.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "names.0", name),
					resource.TestCheckResourceAttr(dataSourceId, "vendors.0.vendor_name", name),
					resource.TestCheckResourceAttrPair(dataSourceId, "vendors.0.vendor_id", "alicloud_threat_detection_vendor.default", "id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "vendors.0.vendor_type"),
					resource.TestCheckResourceAttrSet(dataSourceId, "vendors.0.create_time"),
					resource.TestCheckResourceAttrSet(dataSourceId, "vendors.0.update_time"),
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
				),
			},
			{
				Config: testAccThreatDetectionVendorsDataSourceByNameRegexAndTypeConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "vendors.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "vendors.0.vendor_name", name),
					resource.TestCheckResourceAttr(dataSourceId, "vendors.0.vendor_type", "custom"),
					resource.TestCheckResourceAttr(dataSourceId, "role_for", "0"),
				),
			},
			{
				// A name_regex that matches nothing returns an empty list.
				Config: testAccThreatDetectionVendorsDataSourceNameRegexNoMatchConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "vendors.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
				),
			},
			{
				// A vendor_type filter that does not match the created vendor returns
				// nothing while the configured ids list is echoed back unchanged.
				Config: testAccThreatDetectionVendorsDataSourceVendorTypeNoMatchConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "vendors.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", "alicloud_threat_detection_vendor.default", "id"),
				),
			},
			{
				// No filters: the data source lists every vendor and fills ids from
				// the matched set.
				Config: testAccThreatDetectionVendorsDataSourceNoFilterConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(dataSourceId, "vendors.#", regexp.MustCompile(`^[1-9][0-9]*$`)),
					resource.TestMatchResourceAttr(dataSourceId, "ids.#", regexp.MustCompile(`^[1-9][0-9]*$`)),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.#", dataSourceId, "vendors.#"),
				),
			},
			{
				// A configured id that does not exist returns no vendors while the
				// configured ids list is echoed back unchanged.
				Config: testAccThreatDetectionVendorsDataSourceNoMatchConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "vendors.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.0", "vd-nonexistent0000000000"),
				),
			},
		},
	})
}

func testAccThreatDetectionVendorsDataSourceByIdsConfig(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = %q
}

data "alicloud_threat_detection_vendors" "default" {
  ids = [alicloud_threat_detection_vendor.default.id]
}
`, name)
}

func testAccThreatDetectionVendorsDataSourceByNameRegexAndTypeConfig(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = %q
}

data "alicloud_threat_detection_vendors" "default" {
  name_regex  = "^%s$"
  vendor_type = "custom"
  role_for    = 0
}
`, name, name)
}

func testAccThreatDetectionVendorsDataSourceNameRegexNoMatchConfig(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = %q
}

data "alicloud_threat_detection_vendors" "default" {
  name_regex  = "^no-such-vendor-name$"
  vendor_type = "custom"
  role_for    = 0
}
`, name)
}

func testAccThreatDetectionVendorsDataSourceVendorTypeNoMatchConfig(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = %q
}

data "alicloud_threat_detection_vendors" "default" {
  ids         = [alicloud_threat_detection_vendor.default.id]
  vendor_type = "preset"
}
`, name)
}

func testAccThreatDetectionVendorsDataSourceNoFilterConfig(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = %q
}

data "alicloud_threat_detection_vendors" "default" {
  depends_on = [alicloud_threat_detection_vendor.default]
}
`, name)
}

func testAccThreatDetectionVendorsDataSourceNoMatchConfig(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = %q
}

data "alicloud_threat_detection_vendors" "default" {
  ids = ["vd-nonexistent0000000000"]
}
`, name)
}
