package dlfnext_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudDlfNextCatalogsDataSource_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_dlf_next_catalog.default"
	dataSourceId := "data.alicloud_dlf_next_catalogs.default"
	catalogName := fmt.Sprintf("tf-testAccDlfCatalogs%d", tfacctest.RandIntRange(1000, 9999))

	t.Cleanup(func() { testAccDlfNextCatalogBestEffortCleanup(t, catalogName) })

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextCatalogDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{"comment": "c1"}, "  catalog_name_pattern = alicloud_dlf_next_catalog.default.name\n  output_file = \"/tmp/dlf-next-catalogs-data-source.json\""),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.name", catalogName),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.id", catalogName),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.type", "PAIMON"),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.options.comment", "c1"),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.status", "RUNNING"),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.is_shared", "false"),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.share_id", ""),
					resource.TestCheckResourceAttrSet(dataSourceId, "catalogs.0.owner"),
					resource.TestCheckResourceAttrSet(dataSourceId, "catalogs.0.created_at"),
					resource.TestCheckResourceAttrSet(dataSourceId, "catalogs.0.created_by"),
					resource.TestCheckResourceAttrSet(dataSourceId, "catalogs.0.updated_at"),
					resource.TestCheckResourceAttrSet(dataSourceId, "catalogs.0.updated_by"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.0", catalogName),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "names.0", catalogName),
					testAccDlfNextCatalogsOutputFileContents("/tmp/dlf-next-catalogs-data-source.json", catalogName),
				),
			},
			{
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{"comment": "c1"}, fmt.Sprintf("  ids = [%q]", catalogName)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.name", catalogName),
				),
			},
			{
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{"comment": "c1"}, fmt.Sprintf("  name_regex = %q", "^"+catalogName+"$")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.0.name", catalogName),
				),
			},
			{
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{"comment": "c1"}, "  name_regex = \"^no-such-dlf-catalog-.*$\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "0"),
				),
			},
			{
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{"comment": "c1"}, "  catalog_name_pattern = \"no-such-dlf-catalog-pattern\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "catalogs.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
				),
			},
			{
				Config:      testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{"comment": "c1"}, "  name_regex = \"[\""),
				ExpectError: regexp.MustCompile("Invalid name_regex"),
			},
			{
				Config: testAccDlfNextCatalogMinimalConfig(catalogName),
			},
		},
	})
}
