package maxcompute_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The pay-as-you-go MaxCompute quota is a per-region singleton that
// alicloud_max_compute_quota creates or adopts; its resource ID is the quota
// nick name, which is also the primary key the data source filters on.
func TestAccAliCloudMaxComputeQuotasDataSource(t *testing.T) {
	resourceId := "data.alicloud_max_compute_quotas.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-shenzhen"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// The minimal query applies no filter, so both billing methods
				// are queried, merged, and reported through the computed ids
				// and names lists.
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrWith(resourceId, "quotas.#", maxComputeQuotasCheckAtLeastInt(1)),
					resource.TestCheckResourceAttrSet(resourceId, "quotas.0.nick_name"),
					resource.TestCheckResourceAttrSet(resourceId, "quotas.0.payment_type"),
					resource.TestCheckResourceAttrWith(resourceId, "ids.#", maxComputeQuotasCheckAtLeastInt(1)),
					resource.TestCheckResourceAttrWith(resourceId, "names.#", maxComputeQuotasCheckAtLeastInt(1)),
				),
			},
			{
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  ids = [alicloud_max_compute_quota.default.id]
}
`,
				Check: resource.ComposeTestCheckFunc(
					maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
						"quotas.#":                       "1",
						"quotas.0.id":                    acctest.CHECKSET,
						"quotas.0.name":                  acctest.CHECKSET,
						"quotas.0.type":                  acctest.CHECKSET,
						"quotas.0.status":                acctest.CHECKSET,
						"quotas.0.region_id":             "cn-shenzhen",
						"quotas.0.tenant_id":             acctest.CHECKSET,
						"quotas.0.cluster":               acctest.CHECKSET,
						"quotas.0.version":               acctest.CHECKSET,
						"quotas.0.payment_type":          "PayAsYouGo",
						"quotas.0.sub_quota_info_list.#": acctest.CHECKSET,
						"ids.#":                          "1",
						"names.#":                        "1",
						"id":                             acctest.CHECKSET,
					}),
					// create_time is validated as a real Unix millisecond
					// timestamp rather than any non-empty value; the exact
					// value is specific to the account and region, and the
					// quota may predate this test run, so only the shape is
					// asserted here while the field mapping is pinned by
					// the fixed-response unit test.
					resource.TestCheckResourceAttrWith(resourceId, "quotas.0.create_time", maxComputeQuotasCheckTimestampMs),
					// The nick name and the billing method in the result
					// come from the real quota backing the test, not from
					// an arbitrary non-empty value: the resource reads the
					// same quota through the independent GetQuota API.
					resource.TestCheckResourceAttrPair(resourceId, "quotas.0.nick_name", "alicloud_max_compute_quota.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "names.0", "alicloud_max_compute_quota.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "quotas.0.payment_type", "alicloud_max_compute_quota.default", "payment_type"),
				),
			},
			{
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  ids = ["${alicloud_max_compute_quota.default.id}-fake"]
}
`,
				Check: maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
					"quotas.#": "0",
					"ids.#":    "1",
					"ids.0":    acctest.CHECKSET,
					"names.#":  "0",
				}),
			},
			{
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  name_regex = "^${alicloud_max_compute_quota.default.id}$"
}
`,
				Check: resource.ComposeTestCheckFunc(
					maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
						"quotas.#": "1",
						"ids.#":    "1",
						"names.#":  "1",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "quotas.0.nick_name", "alicloud_max_compute_quota.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "ids.0", "alicloud_max_compute_quota.default", "id"),
				),
			},
			{
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  name_regex = "^${alicloud_max_compute_quota.default.id}-fake$"
}
`,
				Check: maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
					"quotas.#": "0",
					"ids.#":    "0",
					"names.#":  "0",
				}),
			},
			{
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  payment_type = "PayAsYouGo"
  name_regex   = "^${alicloud_max_compute_quota.default.id}$"
}
`,
				Check: resource.ComposeTestCheckFunc(
					maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
						"quotas.#":              "1",
						"quotas.0.payment_type": "PayAsYouGo",
						"names.#":               "1",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "quotas.0.nick_name", "alicloud_max_compute_quota.default", "id"),
				),
			},
			{
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  payment_type = "PayAsYouGo"
  name_regex   = "^tf-not-exist-quota-[0-9]+$"
}
`,
				Check: maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
					"quotas.#": "0",
					"ids.#":    "0",
					"names.#":  "0",
				}),
			},
			{
				// The pay-as-you-go quota must not appear when the query is
				// restricted to subscription quotas, so the billing method
				// filter really narrows the result.
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  payment_type = "Subscription"
  ids          = [alicloud_max_compute_quota.default.id]
}
`,
				Check: maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
					"quotas.#": "0",
					"ids.#":    "1",
					"names.#":  "0",
				}),
			},
			{
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  ids          = [alicloud_max_compute_quota.default.id]
  name_regex   = "^${alicloud_max_compute_quota.default.id}$"
  payment_type = "PayAsYouGo"
}
`,
				Check: resource.ComposeTestCheckFunc(
					maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
						"quotas.#":              "1",
						"quotas.0.payment_type": "PayAsYouGo",
						"ids.#":                 "1",
						"names.#":               "1",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "quotas.0.nick_name", "alicloud_max_compute_quota.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "ids.0", "alicloud_max_compute_quota.default", "id"),
				),
			},
			{
				Config: testAccMaxComputeQuotasDataSourceDependence() + `
data "alicloud_max_compute_quotas" "default" {
  ids          = ["tf-not-exist-quota"]
  name_regex   = "^${alicloud_max_compute_quota.default.id}-fake$"
  payment_type = "PayAsYouGo"
}
`,
				Check: maxComputeQuotasDataSourceChecks(resourceId, map[string]string{
					"quotas.#": "0",
					"ids.#":    "1",
					"ids.0":    "tf-not-exist-quota",
					"names.#":  "0",
				}),
			},
		},
	})
}

// maxComputeQuotasDataSourceChecks returns a check set scoped to a single
// step. The accumulating ResourceAttrMapUpdateSet helper would otherwise
// re-assert keys from earlier steps after the result set has shrunk.
func maxComputeQuotasDataSourceChecks(resourceId string, checks map[string]string) resource.TestCheckFunc {
	return acctest.ResourceAttrInit(resourceId, map[string]string{}).ResourceAttrMapUpdateSet()(checks)
}

// maxComputeQuotasCheckAtLeastInt parses a numeric state value and requires it
// to be at least min, proving the count reflects a real result instead of a
// default.
func maxComputeQuotasCheckAtLeastInt(min int) func(string) error {
	return func(value string) error {
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("expected an integer, got %q: %v", value, err)
		}
		if n < min {
			return fmt.Errorf("expected at least %d, got %d", min, n)
		}
		return nil
	}
}

// maxComputeQuotasCheckTimestampMs requires a plausible Unix timestamp in
// milliseconds, so a missing or unit-confused create_time fails the check
// instead of passing as any non-empty value.
func maxComputeQuotasCheckTimestampMs(value string) error {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fmt.Errorf("expected a Unix timestamp in milliseconds, got %q: %v", value, err)
	}
	if n < 1262275200000 {
		return fmt.Errorf("create_time %d is earlier than 2010-01-01, not a plausible creation timestamp in milliseconds", n)
	}
	if n > time.Now().Add(time.Hour).UnixMilli() {
		return fmt.Errorf("create_time %d is in the future", n)
	}
	return nil
}

func testAccMaxComputeQuotasDataSourceDependence() string {
	return `
resource "alicloud_max_compute_quota" "default" {
  payment_type   = "PayAsYouGo"
  commodity_code = "odps"
}
`
}
