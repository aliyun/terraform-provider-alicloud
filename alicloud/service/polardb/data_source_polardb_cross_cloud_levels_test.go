package polardb_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudPolarDBCrossCloudLevelsDataSource covers the levels query
// error contract without an opened cross-cloud resource pool: the API contract
// only accepts ProjectIds of opened resource pools (InvalidProjectId.NotFound,
// verified against the live API and on the shared test account where
// DescribeCrossCloudRegion returns no pool), so the query path, error wrapping
// and the optional db_version filter are asserted through the forged-ProjectId
// error steps. The valid positive query path, list backfill and output_file
// content are covered deterministically by
// TestUnitPolarDBCrossCloudLevelsDataSourceRead; live positive assertions
// require an account with opened cross-cloud resource pools.
func TestAccAliCloudPolarDBCrossCloudLevelsDataSource(t *testing.T) {
	levelsConfig := func(projectId, extra string) string {
		return fmt.Sprintf(`
data "alicloud_polardb_cross_cloud_levels" "default" {
  project_id   = %q
  db_type      = "MySQL"
  storage_type = "SharedStorage"
%s
}
`, projectId, extra)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			// basic: a forged resource pool ID is rejected by the API.
			{
				Config:      levelsConfig("pj-tf-acc-no-match", ""),
				ExpectError: regexp.MustCompile(`(?i)(notfound|invalidprojectid|notexist)`),
			},
			// db_version optional filter: same forged pool ID with the filter applied.
			{
				Config:      levelsConfig("pj-tf-acc-no-match", `  db_version   = "8.0"`),
				ExpectError: regexp.MustCompile(`(?i)(notfound|invalidprojectid|notexist)`),
			},
		},
	})
}
