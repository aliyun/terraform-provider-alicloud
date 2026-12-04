package bssopenapi_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccAliCloudBssOpenApiReportDefinitionsDataSource_basic0 verifies that the
// data source returns the subscription created by the resource for a matching
// report task ID, an empty result for an ID that does not exist, an empty result
// for an explicitly empty list, and an error for a null entry.
func TestAccAliCloudBssOpenApiReportDefinitionsDataSource_basic0(t *testing.T) {
	resourceId := "alicloud_bss_open_api_report_definition.default"
	dataSourceId := "data.alicloud_bss_open_api_report_definitions.default"
	name := fmt.Sprintf("tf-testacc-bss-report-%d", tfacctest.RandIntRange(10000, 99999))
	cycle := bssReportDefinitionTestBillingCycle()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBssOpenApiReportDefinitionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiReportDefinitionsDataSourceBasic0(name, cycle, "ids = [alicloud_bss_open_api_report_definition.default.id]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", resourceId, "id"),
					// Pins what ListReportDefinitions reports for the type: the configured value is
					// returned, so the resource keeps report_type in state and the create reconciler
					// can match a subscription by it.
					resource.TestCheckResourceAttr(dataSourceId, "report_definitions.0.report_type", "costDetailBillV2"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("report_definitions"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				Config: testAccBssOpenApiReportDefinitionsDataSourceBasic0(name, cycle, `ids = ["0"]`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("report_definitions"), knownvalue.ListSizeExact(0)),
				},
			},
			{
				// A configured empty list is a query that matches nothing; it must not widen the
				// read back to every subscription of the account.
				Config: testAccBssOpenApiReportDefinitionsDataSourceBasic0(name, cycle, "ids = []"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("report_definitions"), knownvalue.ListSizeExact(0)),
				},
			},
			{
				Config:      testAccBssOpenApiReportDefinitionsDataSourceBasic0(name, cycle, "ids = [null]"),
				ExpectError: regexp.MustCompile("invalid ids element"),
			},
		},
	})
}

func testAccBssOpenApiReportDefinitionsDataSourceBasic0(name, cycle, filter string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type         = "costDetailBillV2"
  report_source_type  = "OSS"
  begin_billing_cycle = "%s"
  oss_bucket_name     = alicloud_oss_bucket.default.bucket
}

data "alicloud_bss_open_api_report_definitions" "default" {
  %s
}
`, name, cycle, filter)
}
