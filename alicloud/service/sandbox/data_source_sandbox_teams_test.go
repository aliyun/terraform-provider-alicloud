package sandbox_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudSandboxDataSourceTeams queries the alicloud_sandbox_teams data
// source against a freshly created team. The exact team_name filter isolates
// that team, and the follow-up steps exercise the remaining documented filters
// and the fixed single-page mode: plan and resource_group_id are each queried
// once with the created team's own value and once with a different value, and
// an explicit page_number pins the fixed-page read. The mismatching steps are
// the regression guards for the filter contract — a dropped or misspelled
// filter key, or a server that stops applying a filter, would let the
// team_name match surface and fail the zero-count assertions. The final
// no-match step doubles as the teardown: dropping the team from the config
// destroys it, so the post-test destroy runs against a config without the
// team and the CheckDestroy func verifies the deletion.
func TestAccAliCloudSandboxDataSourceTeams(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-sbx-dsteam-%d", rand)
	resourceId := "data.alicloud_sandbox_teams.default"
	teamId := "alicloud_sandbox_team.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSandboxTeamDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSandboxDataSourceTeamsConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "teams.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "teams.0.team_name", name),
					resource.TestCheckResourceAttrSet(resourceId, "teams.0.team_id"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "total", "1"),
				),
			},
			{
				// plan filter with the created team's own value (eco).
				Config: testAccSandboxDataSourceTeamsPlanConfig(name, "eco"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "teams.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "teams.0.plan", "eco"),
					resource.TestCheckResourceAttr(resourceId, "total", "1"),
				),
			},
			{
				// plan filter with a mismatching value: a server that ignores
				// the plan filter would still return the team_name match and
				// fail the zero-count assertions.
				Config: testAccSandboxDataSourceTeamsPlanConfig(name, "std"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "teams.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "total", "0"),
				),
			},
			{
				// resource_group_id filter with the created team's own group
				// read back from state.
				Config: testAccSandboxDataSourceTeamsResourceGroupConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "teams.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "teams.0.team_name", name),
					resource.TestCheckResourceAttrPair(resourceId, "teams.0.resource_group_id", teamId, "resource_group_id"),
					resource.TestCheckResourceAttr(resourceId, "total", "1"),
				),
			},
			{
				// resource_group_id filter with a different real group than the
				// team's own: ignoring the filter would surface the team_name
				// match and fail the zero-count assertions.
				Config: testAccSandboxDataSourceTeamsOtherResourceGroupConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "teams.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "total", "0"),
				),
			},
			{
				// Fixed single-page mode: page 1 of a one-match filter with
				// page_size 1 still holds the team.
				Config: testAccSandboxDataSourceTeamsPageConfig(name, 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "teams.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "teams.0.team_name", name),
					resource.TestCheckResourceAttr(resourceId, "total", "1"),
				),
			},
			{
				// Page 2 of a one-match list is empty: proves the fixed-page
				// read stops at the requested page instead of auto-paginating
				// back to page 1.
				Config: testAccSandboxDataSourceTeamsPageConfig(name, 2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "teams.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				),
			},
			{
				// No-match: an unknown team_name returns an empty list.
				Config: testAccSandboxDataSourceTeamsNoMatchConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "teams.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "total", "0"),
				),
			},
		},
	})
}

// testAccSandboxDataSourceTeamsTeamConfig is the resource block shared by the
// data source test steps: a team with a concrete resource_group_id sourced
// from the resource manager resource groups data source — the same source the
// complete resource test uses — so the resource_group_id filter steps have a
// real group to match, distinct from the account default group the omitted
// attribute falls back to.
func testAccSandboxDataSourceTeamsTeamConfig(name string) string {
	return fmt.Sprintf(`
data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_sandbox_team" "default" {
  team_name         = "%s"
  plan              = "eco"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.1
}
`, name)
}

func testAccSandboxDataSourceTeamsConfig(name string) string {
	return fmt.Sprintf(`%s

data "alicloud_sandbox_teams" "default" {
  team_name = alicloud_sandbox_team.default.team_name
}
`, testAccSandboxDataSourceTeamsTeamConfig(name))
}

func testAccSandboxDataSourceTeamsPlanConfig(name, plan string) string {
	return fmt.Sprintf(`%s

data "alicloud_sandbox_teams" "default" {
  team_name = alicloud_sandbox_team.default.team_name
  plan      = "%s"
}
`, testAccSandboxDataSourceTeamsTeamConfig(name), plan)
}

// testAccSandboxDataSourceTeamsResourceGroupConfig filters by the team's own
// resource_group_id read back from state.
func testAccSandboxDataSourceTeamsResourceGroupConfig(name string) string {
	return fmt.Sprintf(`%s

data "alicloud_sandbox_teams" "default" {
  team_name         = alicloud_sandbox_team.default.team_name
  resource_group_id = alicloud_sandbox_team.default.resource_group_id
}
`, testAccSandboxDataSourceTeamsTeamConfig(name))
}

// testAccSandboxDataSourceTeamsOtherResourceGroupConfig filters by a different
// real resource group than the team's own.
func testAccSandboxDataSourceTeamsOtherResourceGroupConfig(name string) string {
	return fmt.Sprintf(`%s

data "alicloud_sandbox_teams" "default" {
  team_name         = alicloud_sandbox_team.default.team_name
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}
`, testAccSandboxDataSourceTeamsTeamConfig(name))
}

// testAccSandboxDataSourceTeamsPageConfig pins the fixed single-page mode with
// an explicit page_number; the team_name filter holds exactly one match so
// page 1 returns it and page 2 is empty.
func testAccSandboxDataSourceTeamsPageConfig(name string, pageNumber int) string {
	return fmt.Sprintf(`%s

data "alicloud_sandbox_teams" "default" {
  team_name   = alicloud_sandbox_team.default.team_name
  page_number = %d
  page_size   = 1
}
`, testAccSandboxDataSourceTeamsTeamConfig(name), pageNumber)
}

func testAccSandboxDataSourceTeamsNoMatchConfig() string {
	return `
data "alicloud_sandbox_teams" "default" {
  team_name = "tf-testAcc-sbx-no-such-team"
}
`
}
