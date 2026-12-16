package bssopenapi_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// bssBillTestBillingCycle returns the billing cycle before the current one,
// which the expense center has settled: the current cycle is still being
// written to and the answer would depend on the settlement lag.
func bssBillTestBillingCycle() string {
	return time.Now().AddDate(0, -1, 0).Format("2006-01")
}

// bssBillTestBillingDate returns the first day of the settled cycle, which is
// settled with it, so a daily query of that day does not depend on the
// settlement lag either.
func bssBillTestBillingDate() string {
	return fmt.Sprintf("%s-01", bssBillTestBillingCycle())
}

// TestAccAliCloudBssOpenApiAccountBillDataSource_basic0 verifies that the data
// source reads every record of a settled cycle across the service pagination,
// that the product-grouped query carries the same pagination contract, and that
// the daily granularity without a billing date is rejected before the request
// is sent.
func TestAccAliCloudBssOpenApiAccountBillDataSource_basic0(t *testing.T) {
	dataSourceId := "data.alicloud_bss_open_api_account_bill.default"
	cycle := bssBillTestBillingCycle()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiAccountBillDataSourceBasic0(cycle),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "account_id"),
					// The data source reads every page before answering, so the number of
					// records it returns must be the total the service matched.
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
				),
			},
			{
				// QueryAccountBill ignores a product code no product can match and
				// returns the whole bill, so the empty-filter contract cannot be
				// exercised against it. The product-grouped query is the second
				// request shape the data source must carry: its records are
				// regrouped by product, and the read must still collect every
				// record the service matched.
				Config: testAccBssOpenApiAccountBillDataSourceBasic0WithFilter(cycle, "is_group_by_product = true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
				),
			},
			{
				Config: testAccBssOpenApiAccountBillDataSourceBasic0WithFilter(cycle, "granularity = \"DAILY\""),
				ExpectError: regexp.MustCompile(
					"billing_date is required when granularity is \"DAILY\"",
				),
			},
			{
				// A product filter without the product grouping is a query whose
				// records cannot be verified: the service returns the product
				// code of a record only when the query is grouped by product,
				// and it has been observed to answer an ungrouped filtered
				// query with the bill of every product. The configuration is
				// rejected before the request is sent.
				Config: testAccBssOpenApiAccountBillDataSourceBasic0WithFilter(cycle, `product_code = "tf-testacc-nonexistent-product"`),
				ExpectError: regexp.MustCompile(
					`is_group_by_product must be set to true when product_code is set`,
				),
			},
		},
	})
}

func testAccBssOpenApiAccountBillDataSourceBasic0(cycle string) string {
	return testAccBssOpenApiAccountBillDataSourceBasic0WithFilter(cycle, "")
}

func testAccBssOpenApiAccountBillDataSourceBasic0WithFilter(cycle, filter string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_account_bill" "default" {
  billing_cycle = "%s"
  %s
}
`, cycle, filter)
}

// TestAccAliCloudBssOpenApiAccountBillDataSource_filters exercises the
// remaining filters of the data source with values derived from a record the
// settled cycle actually carries, so each query matches at least one record:
// the product and owner filters are queried together on one record of the
// product-grouped bill, and the daily granularity is queried on the first day
// of the cycle.
func TestAccAliCloudBssOpenApiAccountBillDataSource_filters(t *testing.T) {
	dataSourceId := "data.alicloud_bss_open_api_account_bill.filtered"
	cycle := bssBillTestBillingCycle()
	date := bssBillTestBillingDate()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// One record of the product-grouped bill provides the product
				// and owner filter values, so the query narrowed by them must
				// still match a non-empty grouped bill that carries them.
				Config: testAccBssOpenApiAccountBillDataSourceFiltersOwner(cycle),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.product_code"),
					resource.TestCheckResourceAttrSet(dataSourceId, "items.0.owner_id"),
				),
			},
			{
				// The daily granularity is the legal shape the missing-date
				// negative of the basic test rejects: it must answer with the
				// records of that day, each carrying that billing date.
				Config: testAccBssOpenApiAccountBillDataSourceFiltersDaily(cycle, date),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceId, "items.#", dataSourceId, "total_count"),
					resource.TestCheckResourceAttr(dataSourceId, "items.0.billing_date", date),
				),
			},
		},
	})
}

func testAccBssOpenApiAccountBillDataSourceFiltersOwner(cycle string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_account_bill" "base" {
  billing_cycle       = "%[1]s"
  is_group_by_product = true
}

locals {
  sample = [for item in data.alicloud_bss_open_api_account_bill.base.items : item
    if item.product_code != null && item.product_code != ""
      && item.owner_id != null && item.owner_id != ""][0]
}

data "alicloud_bss_open_api_account_bill" "filtered" {
  billing_cycle       = "%[1]s"
  is_group_by_product = true
  product_code        = local.sample.product_code
  bill_owner_id       = tonumber(local.sample.owner_id)
}
`, cycle)
}

func testAccBssOpenApiAccountBillDataSourceFiltersDaily(cycle, date string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_account_bill" "filtered" {
  billing_cycle = "%[1]s"
  granularity   = "DAILY"
  billing_date  = "%[2]s"
}
`, cycle, date)
}

// TestAccAliCloudBssOpenApiAccountBillDataSource_productFilter verifies the
// product filter of the data source against the product-grouped bill of a
// settled cycle that carries at least two products: the query of a product
// returns exactly the records the unfiltered grouped query carries for that
// product, the query of another product answers for its own records, and the
// query of a product code no product can match is answered with the empty
// bill.
func TestAccAliCloudBssOpenApiAccountBillDataSource_productFilter(t *testing.T) {
	groupedId := "data.alicloud_bss_open_api_account_bill.grouped"
	productAId := "data.alicloud_bss_open_api_account_bill.product_a"
	productBId := "data.alicloud_bss_open_api_account_bill.product_b"
	missingId := "data.alicloud_bss_open_api_account_bill.missing"
	cycle := bssBillTestBillingCycle()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiAccountBillDataSourceProductFilter(cycle),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(groupedId, "items.#", groupedId, "total_count"),
					resource.TestCheckResourceAttrPair(productAId, "items.#", productAId, "total_count"),
					resource.TestCheckResourceAttrPair(productBId, "items.#", productBId, "total_count"),
					// A product code no product can match is a query that
					// matched nothing, so it is answered with the empty bill
					// instead of the bill of every product.
					resource.TestCheckResourceAttr(missingId, "items.#", "0"),
					resource.TestCheckResourceAttr(missingId, "total_count", "0"),
					resource.TestCheckResourceAttrSet(missingId, "id"),
					bssBillTestCheckGroupedProducts(groupedId, 2),
					bssBillTestCheckProductFilter(groupedId, productAId),
					bssBillTestCheckProductFilter(groupedId, productBId),
				),
			},
		},
	})
}

func testAccBssOpenApiAccountBillDataSourceProductFilter(cycle string) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_account_bill" "grouped" {
  billing_cycle       = "%[1]s"
  is_group_by_product = true
}

locals {
  products = distinct([for item in data.alicloud_bss_open_api_account_bill.grouped.items : item.product_code])
  # Two different products of the settled cycle drive the comparison; the
  # fallback keeps the configuration evaluable when the cycle carries only
  # one, and the check of the test reports the missing precondition.
  product_a = local.products[0]
  product_b = local.products[length(local.products) > 1 ? 1 : 0]
}

data "alicloud_bss_open_api_account_bill" "product_a" {
  billing_cycle       = "%[1]s"
  is_group_by_product = true
  product_code        = local.product_a
}

data "alicloud_bss_open_api_account_bill" "product_b" {
  billing_cycle       = "%[1]s"
  is_group_by_product = true
  product_code        = local.product_b
}

data "alicloud_bss_open_api_account_bill" "missing" {
  billing_cycle       = "%[1]s"
  is_group_by_product = true
  product_code        = "tf-testacc-nonexistent-product"
}
`, cycle)
}

// bssBillTestStateItems reads the records the named data source returned out
// of the terraform state, so a check can compare a product-filtered query
// against the records the unfiltered grouped query of the same cycle
// returned.
func bssBillTestStateItems(s *terraform.State, resourceId string) ([]map[string]string, error) {
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok {
		return nil, fmt.Errorf("can't find resource by id: %s", resourceId)
	}
	count, err := strconv.Atoi(rs.Primary.Attributes["items.#"])
	if err != nil {
		return nil, fmt.Errorf("the item count of %s is %q: %v", resourceId, rs.Primary.Attributes["items.#"], err)
	}
	items := make([]map[string]string, 0, count)
	for i := 0; i < count; i++ {
		item := map[string]string{}
		prefix := fmt.Sprintf("items.%d.", i)
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, prefix) {
				item[strings.TrimPrefix(key, prefix)] = value
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// bssBillTestCheckGroupedProducts verifies that the product-grouped query of
// the settled cycle carries at least want products, so the product filter of
// the data source is compared across different products.
func bssBillTestCheckGroupedProducts(resourceId string, want int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		items, err := bssBillTestStateItems(s, resourceId)
		if err != nil {
			return err
		}
		products := map[string]bool{}
		for _, item := range items {
			products[item["product_code"]] = true
		}
		if len(products) < want {
			return fmt.Errorf("the product-grouped query of %s carries %d products, want at least %d to compare the product filter", resourceId, len(products), want)
		}
		return nil
	}
}

// bssBillTestCheckProductFilter verifies that the product-filtered query
// returned exactly the records the product-grouped query carries for the
// product the filter named, with every member of every record equal: the
// filtered query must not carry a record of another product, a record of the
// product it dropped, or a record whose members drifted.
func bssBillTestCheckProductFilter(groupedId, filteredId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		grouped, err := bssBillTestStateItems(s, groupedId)
		if err != nil {
			return err
		}
		filtered, err := bssBillTestStateItems(s, filteredId)
		if err != nil {
			return err
		}
		if len(filtered) == 0 {
			return fmt.Errorf("%s returned no records, want the records of the product it filtered", filteredId)
		}
		productCode := filtered[0]["product_code"]
		want := make([]map[string]string, 0, len(grouped))
		for _, item := range grouped {
			if item["product_code"] == productCode {
				want = append(want, item)
			}
		}
		if len(filtered) != len(want) {
			return fmt.Errorf("%s returned %d records for product %q, want the %d records the grouped query carries for it", filteredId, len(filtered), productCode, len(want))
		}
		for i := range filtered {
			if len(filtered[i]) != len(want[i]) {
				return fmt.Errorf("%s record %d carries %d members, want the %d members of the grouped record %d", filteredId, i, len(filtered[i]), len(want[i]), i)
			}
			for key, value := range filtered[i] {
				if want[i][key] != value {
					return fmt.Errorf("%s record %d returned %q for %s, want %q", filteredId, i, value, key, want[i][key])
				}
			}
		}
		return nil
	}
}
