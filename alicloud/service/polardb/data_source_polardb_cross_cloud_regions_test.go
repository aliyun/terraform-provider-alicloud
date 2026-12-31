package polardb_test

import (
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudPolarDBCrossCloudRegionsDataSource covers the live behaviour
// of the regions data source on the shared test account. The account has no
// opened cross-cloud resource pools: DescribeCrossCloudRegion returns an empty
// CrossCloudRegionList for every CloudProvider/DBType combination on this
// account (verified against the live API), so live positive region and nested
// zone assertions are not constructible here. This case keeps the live
// query path, the omitted-optional-filter default path, each optional filter
// and the no-match result; positive parsing with nested zone identity, the
// omitted-versus-explicit filter request wiring and output_file content are
// covered deterministically by TestUnitPolarDBCrossCloudRegionsDataSourceRead.
func TestAccAliCloudPolarDBCrossCloudRegionsDataSource(t *testing.T) {
	resourceId := "data.alicloud_polardb_cross_cloud_regions.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			// basic: explicit cloud provider and engine filters.
			{
				Config: `
data "alicloud_polardb_cross_cloud_regions" "default" {
  cloud_provider = "HuaweiCloud"
  db_type        = "MySQL"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "regions.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				),
			},
			// default: both optional filters omitted.
			{
				Config: `
data "alicloud_polardb_cross_cloud_regions" "default" {
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "regions.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				),
			},
			// cloud_provider only.
			{
				Config: `
data "alicloud_polardb_cross_cloud_regions" "default" {
  cloud_provider = "HuaweiCloud"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "regions.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				),
			},
			// db_type only.
			{
				Config: `
data "alicloud_polardb_cross_cloud_regions" "default" {
  db_type = "MySQL"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "regions.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				),
			},
			// no match: a legal region ID that matches no opened region.
			{
				Config: `
data "alicloud_polardb_cross_cloud_regions" "default" {
  cloud_provider        = "HuaweiCloud"
  db_type               = "MySQL"
  cross_cloud_region_id = "cn-tf-acc-no-match"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "regions.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				),
			},
		},
	})
}
