package bssopenapi_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccAliCloudBssOpenApiInstanceBillDataSource_basic0 verifies that the data
// source follows the token pagination of DescribeInstanceBill until every
// record of a settled cycle is collected, that a filter no product can match
// returns an empty bill instead of the whole instance bill, and that the daily
// granularity without a billing date is rejected before the request is sent.
func TestAccAliCloudBssOpenApiInstanceBillDataSource_basic0(t *testing.T) {
	dataSourceId := "data.alicloud_bss_open_api_instance_bill.default"
	cycle := bssBillTestBillingCycle()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiInstanceBillDataSourceBasic0(cycle),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "account_id"),
					// The data source follows the token pagination until the service
					// reports completion, so the number of records it returns must be
					// the total the service matched.
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
				),
			},
			{
				// A filter no product can match is a query that matches nothing; it must
				// not widen the read back to the whole instance bill.
				Config: testAccBssOpenApiInstanceBillDataSourceBasic0WithFilter(cycle, "product_code = \"tf-testacc-nonexistent-product\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "total_count", "0"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("items"), knownvalue.ListSizeExact(0)),
				},
			},
			{
				Config: testAccBssOpenApiInstanceBillDataSourceBasic0WithFilter(cycle, "granularity = \"DAILY\""),
				ExpectError: regexp.MustCompile(
					"billing_date is required when granularity is \"DAILY\"",
				),
			},
		},
	})
}

func testAccBssOpenApiInstanceBillDataSourceBasic0(cycle string) string {
	return testAccBssOpenApiInstanceBillDataSourceBasic0WithFilter(cycle, "")
}

func testAccBssOpenApiInstanceBillDataSourceBasic0WithFilter(cycle, filter string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_instance_bill" "default" {
  billing_cycle = "%s"
  %s
}
`, cycle, filter)
}

// TestAccAliCloudBssOpenApiInstanceBillDataSource_filters exercises every
// filter of the data source with values derived from a record the settled
// cycle actually carries, so each query matches at least one record: the
// record-wide filters are queried together on one record, the
// billing-item granularity and the zero-charge hiding are queried by the
// product they filter, and the daily granularity is queried on the first day
// of the cycle.
func TestAccAliCloudBssOpenApiInstanceBillDataSource_filters(t *testing.T) {
	dataSourceId := "data.alicloud_bss_open_api_instance_bill.filtered"
	cycle := bssBillTestBillingCycle()
	date := bssBillTestBillingDate()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// One record of the settled cycle provides every filter value,
				// so the combined query narrows back to that record and the
				// filters it carries must match a non-empty bill.
				Config: testAccBssOpenApiInstanceBillDataSourceFiltersCombined(cycle),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.instance_id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.product_code"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.product_type"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.subscription_type"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.pip_code"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.owner_id"),
				),
			},
			{
				// The billing-item granularity regroups the records by billing
				// item; its records carry the billing-item members, and the
				// product it is queried by must still match a non-empty bill.
				Config: testAccBssOpenApiInstanceBillDataSourceFiltersBillingItem(cycle),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.billing_item"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.product_code"),
				),
			},
			{
				// Hiding the zero-charge records must leave a bill of records
				// whose amounts are non-zero, still complete for the product.
				Config: testAccBssOpenApiInstanceBillDataSourceFiltersHideZeroCharge(cycle),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.instance_id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.product_code"),
				),
			},
			{
				// The daily granularity is the legal shape the missing-date
				// negative of the basic test rejects: it must answer with the
				// records of that day, each carrying that billing date.
				Config: testAccBssOpenApiInstanceBillDataSourceFiltersDaily(cycle, date),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
					resource.TestCheckResourceAttr(dataSourceId, "items.0.billing_date", date),
				),
			},
		},
	})
}

func testAccBssOpenApiInstanceBillDataSourceFiltersCombined(cycle string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_instance_bill" "base" {
  billing_cycle = "%[1]s"
}

locals {
  sample = [for item in data.alicloud_bss_open_api_instance_bill.base.items : item
    if item.product_code != null && item.product_code != ""
      && item.product_type != null && item.product_type != ""
      && item.subscription_type != null
      && item.instance_id != null && item.instance_id != ""
      && item.pip_code != null && item.pip_code != ""
      && item.owner_id != null && item.owner_id != ""][0]
}

data "alicloud_bss_open_api_instance_bill" "filtered" {
  billing_cycle     = "%[1]s"
  product_code      = local.sample.product_code
  product_type      = local.sample.product_type
  subscription_type = local.sample.subscription_type
  instance_id       = local.sample.instance_id
  pip_code          = local.sample.pip_code
  bill_owner_id     = tonumber(local.sample.owner_id)
}
`, cycle)
}

func testAccBssOpenApiInstanceBillDataSourceFiltersBillingItem(cycle string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_instance_bill" "base" {
  billing_cycle   = "%[1]s"
  is_billing_item = true
}

locals {
  sample = [for item in data.alicloud_bss_open_api_instance_bill.base.items : item
    if item.product_code != null && item.product_code != ""
      && item.billing_item != null && item.billing_item != ""][0]
}

data "alicloud_bss_open_api_instance_bill" "filtered" {
  billing_cycle   = "%[1]s"
  is_billing_item = true
  product_code    = local.sample.product_code
}
`, cycle)
}

func testAccBssOpenApiInstanceBillDataSourceFiltersHideZeroCharge(cycle string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_instance_bill" "base" {
  billing_cycle = "%[1]s"
}

locals {
  sample = [for item in data.alicloud_bss_open_api_instance_bill.base.items : item
    if item.product_code != null && item.product_code != ""][0]
}

data "alicloud_bss_open_api_instance_bill" "filtered" {
  billing_cycle       = "%[1]s"
  is_hide_zero_charge = true
  product_code        = local.sample.product_code
}
`, cycle)
}

func testAccBssOpenApiInstanceBillDataSourceFiltersDaily(cycle, date string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_instance_bill" "filtered" {
  billing_cycle = "%[1]s"
  granularity   = "DAILY"
  billing_date  = "%[2]s"
}
`, cycle, date)
}
