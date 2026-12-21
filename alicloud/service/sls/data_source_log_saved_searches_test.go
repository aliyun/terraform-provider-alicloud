package sls_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudLogSavedSearchesDataSource_basic(t *testing.T) {
	resourceId := "alicloud_log_saved_search.default"
	dataSourceId := "data.alicloud_log_saved_searches.default"
	// SLS saved search names only accept lowercase characters, and project
	// names are globally unique, so both are randomized per test run.
	savedSearchName := fmt.Sprintf("tf-testacc-savedsearch-%d", tfacctest.RandIntRange(1000000, 9999999))
	projectName := fmt.Sprintf("tf-testacc-savedsearch-%d", tfacctest.RandIntRange(1000000, 9999999))
	outputPath := filepath.Join(t.TempDir(), "saved-searches.json")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccLogSavedSearchesDataSourceIdsConfig(projectName, savedSearchName, outputPath),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "id", dataSourceId, "saved_searches.0.id"),
					resource.TestCheckResourceAttr(resourceId, "name", savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.0", savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "names.0", savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.name", savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.logstore", "tf-testacc-store"),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.search_query", "* and Status: 200"),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.display_name", "tf-testacc-display"),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.topic", ""),
					testAccLogSavedSearchesOutputFileContains(outputPath, savedSearchName),
				),
			},
			{
				// ids also accepts the resource id form exported as
				// saved_searches[*].id.
				Config: testAccLogSavedSearchesDataSourceIdsResourceIDConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.id", projectName+":"+savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.name", savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "names.0", savedSearchName),
				),
			},
			{
				Config: testAccLogSavedSearchesDataSourceRegexConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.name", savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "names.0", savedSearchName),
				),
			},
			{
				// Two saved searches exist; the anchored regex must return
				// only the exact target and discard the sibling.
				Config: testAccLogSavedSearchesDataSourceTwoItemsRegexConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.0.name", savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "names.0", savedSearchName),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.0", savedSearchName),
				),
			},
			{
				// A valid regex that matches neither existing saved search
				// returns an empty result.
				Config: testAccLogSavedSearchesDataSourceTwoItemsNoMatchConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
				),
			},
		},
	})
}

func TestAccAliCloudLogSavedSearchesDataSource_empty(t *testing.T) {
	dataSourceId := "data.alicloud_log_saved_searches.default"
	// SLS saved search names only accept lowercase characters, and project
	// names are globally unique, so both are randomized per test run.
	savedSearchName := fmt.Sprintf("tf-testacc-savedsearch-%d", tfacctest.RandIntRange(1000000, 9999999))
	projectName := fmt.Sprintf("tf-testacc-savedsearch-%d", tfacctest.RandIntRange(1000000, 9999999))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccLogSavedSearchesDataSourceEmptyConfig(projectName, savedSearchName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "saved_searches.#", "0"),
				),
			},
		},
	})
}

func testAccLogSavedSearchesDataSourceIdsConfig(project, name, outputPath string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display"
}

data "alicloud_log_saved_searches" "default" {
  project     = alicloud_log_project.default.name
  ids         = [alicloud_log_saved_search.default.name]
  output_file = "%s"
}
`, name, project, outputPath)
}

func testAccLogSavedSearchesDataSourceIdsResourceIDConfig(project, name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display"
}

data "alicloud_log_saved_searches" "default" {
  project = alicloud_log_project.default.name
  ids     = ["${alicloud_log_project.default.name}:${alicloud_log_saved_search.default.name}"]
}
`, name, project)
}

func testAccLogSavedSearchesOutputFileContains(path, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading output_file %s: %s", path, err)
		}
		if !strings.Contains(string(data), want) {
			return fmt.Errorf("output_file %s does not contain %q: %s", path, want, string(data))
		}
		return nil
	}
}

func testAccLogSavedSearchesDataSourceTwoItemsRegexConfig(project, name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display"
}

resource "alicloud_log_saved_search" "other" {
  project      = alicloud_log_project.default.name
  name         = "${var.name}-other"
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display-other"
}

data "alicloud_log_saved_searches" "default" {
  project    = alicloud_log_project.default.name
  name_regex = "^${var.name}$"
}
`, name, project)
}

func testAccLogSavedSearchesDataSourceTwoItemsNoMatchConfig(project, name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display"
}

resource "alicloud_log_saved_search" "other" {
  project      = alicloud_log_project.default.name
  name         = "${var.name}-other"
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display-other"
}

data "alicloud_log_saved_searches" "default" {
  project    = alicloud_log_project.default.name
  name_regex = "^tf-testacc-no-such-saved-search-.*$"
}
`, name, project)
}

func testAccLogSavedSearchesDataSourceRegexConfig(project, name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display"
}

data "alicloud_log_saved_searches" "default" {
  project    = alicloud_log_project.default.name
  name_regex = "^${var.name}$"
}
`, name, project)
}

func testAccLogSavedSearchesDataSourceEmptyConfig(project, name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  name        = "%s"
  description = "Created by Terraform for saved search acceptance test"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "tf-testacc-store"
}

resource "alicloud_log_saved_search" "default" {
  project      = alicloud_log_project.default.name
  name         = var.name
  logstore     = alicloud_log_store.default.name
  search_query = "* and Status: 200"
  display_name = "tf-testacc-display"
}

data "alicloud_log_saved_searches" "default" {
  project = alicloud_log_project.default.name
  ids     = ["nonexistent-saved-search"]
}
`, name, project)
}
