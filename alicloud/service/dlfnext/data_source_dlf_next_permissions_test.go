package dlfnext_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudDlfNextPermissionsDataSource_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Set TF_ACC to run this acceptance test")
	}
	catalogId := testAccDlfNextPermissionCatalogFixture(t)
	principal := testAccDlfNextPermissionPrincipal(t)
	permissionId := fmt.Sprintf("%s|%s|CATALOG|||||SELECT", catalogId, principal)
	dataSourceId := "data.alicloud_dlf_next_permissions.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextPermissionDestroy,
		Steps: []resource.TestStep{
			{
				// The principal and access filters narrow the page to the entry
				// this config grants.
				Config: testAccDlfNextPermissionWithDataSourceConfig(catalogId, principal, "", fmt.Sprintf("  principal = %q\n  access = \"SELECT\"", principal)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "permissions.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "permissions.0.id", permissionId),
					resource.TestCheckResourceAttr(dataSourceId, "permissions.0.principal", principal),
					resource.TestCheckResourceAttr(dataSourceId, "permissions.0.access", "SELECT"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.0", permissionId),
				),
			},
		},
	})
}
