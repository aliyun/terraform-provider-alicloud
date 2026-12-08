package cloudmonitorservice_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const cmsContactGroupsDataSourceId = "data.alicloud_cms_contact_groups.default"

// TestAccAliCloudCmsContactGroups_basic queries the contact groups data
// source with a name filter, a name_regex filter, the ids filter, and the
// workspace filter against one known group. The ids step exercises the
// server-side contactGroupIds branch, and the workspace step proves a
// workspace that holds no matching group yields an empty result instead of
// the unfiltered set.
func TestAccAliCloudCmsContactGroups_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccCmsContactGroups%d", rand)
	workspace := fmt.Sprintf("tf-testacc-no-such-workspace%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsContactGroupsConfig(name, "name"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "groups.#", "1"),
					resource.TestCheckResourceAttrSet(cmsContactGroupsDataSourceId, "groups.0.contact_group_id"),
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "groups.0.name", name),
				),
			},
			{
				Config: testAccCmsContactGroupsConfig(name, "name_regex"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "groups.#", "1"),
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "groups.0.name", name),
				),
			},
			{
				Config: testAccCmsContactGroupsConfigIdsFilter(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "groups.#", "1"),
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "groups.0.name", name),
				),
			},
			{
				Config: testAccCmsContactGroupsConfigWorkspaceFilter(name, workspace),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "groups.#", "0"),
				),
			},
		},
	})
}

// TestAccAliCloudCmsContactGroups_empty asserts a filter that matches nothing
// yields an empty result instead of an error.
func TestAccAliCloudCmsContactGroups_empty(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_cms_contact_groups" "default" {
  name_regex = "^tf-testacc-no-such-contact-group$"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsContactGroupsDataSourceId, "groups.#", "0"),
				),
			},
		},
	})
}

// testAccCmsContactGroupsConfig builds a contact group plus the data source
// filtered either by the exact name or by a name_regex anchored to that name.
// The filters reference the resource attribute instead of the literal name so
// the data source is read after the group is applied: with a literal value
// the read happens at plan time, before the group exists, and the first step
// of the test would see no results.
func testAccCmsContactGroupsConfig(name, filter string) string {
	filterBlock := "  name = alicloud_cms_contact_group.default.name"
	if filter == "name_regex" {
		filterBlock = "  name_regex = \"^${alicloud_cms_contact_group.default.name}$\""
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cms_contact_group" "default" {
  name = var.name
}

data "alicloud_cms_contact_groups" "default" {
%s
}
`, name, filterBlock)
}

// testAccCmsContactGroupsConfigIdsFilter builds the group plus the data
// source filtered by the id of the just-created group, so the server-side
// contactGroupIds branch of the listing is exercised with a real value.
func testAccCmsContactGroupsConfigIdsFilter(name string) string {
	return fmt.Sprintf(`
resource "alicloud_cms_contact_group" "default" {
  name = %q
}

data "alicloud_cms_contact_groups" "default" {
  ids = [alicloud_cms_contact_group.default.contact_group_id]
}
`, name)
}

// testAccCmsContactGroupsConfigWorkspaceFilter builds the group, which is
// created in the default workspace, plus the data source filtered by a
// workspace that holds no group of that name. A workspace filter that matches
// nothing must yield an empty result, which proves the filter is sent and
// honored instead of being ignored server-side.
func testAccCmsContactGroupsConfigWorkspaceFilter(name, workspace string) string {
	return fmt.Sprintf(`
resource "alicloud_cms_contact_group" "default" {
  name = %q
}

data "alicloud_cms_contact_groups" "default" {
  name = %q
  workspace = %q
}
`, name, name, workspace)
}
