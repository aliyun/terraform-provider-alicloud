package apig_test

import (
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const apigOperationsDataSourceName = "data.alicloud_apig_operations.default"

func TestAccAliCloudApigOperationsDataSource(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapigopds%d", r)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigOperationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudApigOperationsDataSourceConfig(r, name, fmt.Sprintf("  method = \"GET\"\n  name   = %q", name)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.#", "1"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigOperationsDataSourceName, "ids.0", "alicloud_apig_operation.default", "id"),
					resource.TestCheckResourceAttrPair(apigOperationsDataSourceName, "operations.0.id", "alicloud_apig_operation.default", "id"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.0.operation_name", name),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.0.method", "GET"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.0.path", "/tf-acc-ds-operation"),
					resource.TestCheckResourceAttrPair(apigOperationsDataSourceName, "operations.0.operation_id", "alicloud_apig_operation.default", "operation_id"),
				),
			},
			{
				Config: testAccAliCloudApigOperationsDataSourceConfig(r, name, fmt.Sprintf("  method = \"POST\"\n  name   = %q", name)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.#", "0"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "ids.#", "0"),
				),
			},
			{
				// path_like matches by path prefix.
				Config: testAccAliCloudApigOperationsDataSourceConfig(r, name, "  path_like = \"/tf-acc-ds\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.#", "1"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "ids.#", "1"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.0.operation_name", name),
				),
			},
			{
				// name_like matches by name prefix.
				Config: testAccAliCloudApigOperationsDataSourceConfig(r, name, "  name_like = \"tfaccapigopds\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.#", "1"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "ids.#", "1"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.0.operation_name", name),
				),
			},
			{
				// A non-prefix substring does not match the prefix name_like filter.
				Config: testAccAliCloudApigOperationsDataSourceConfig(r, name, "  name_like = \"apigopds\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.#", "0"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "ids.#", "0"),
				),
			},
			{
				// ids uses the composite <http_api_id>:<operation_id> format.
				Config: testAccAliCloudApigOperationsDataSourceConfig(r, name, "  ids = [alicloud_apig_operation.default.id]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.#", "1"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigOperationsDataSourceName, "ids.0", "alicloud_apig_operation.default", "id"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.0.operation_name", name),
				),
			},
			{
				Config: testAccAliCloudApigOperationsDataSourceConfig(r, name, "  ids = [\"${alicloud_apig_http_api.default.id}:op-not-exist\"]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "operations.#", "0"),
					resource.TestCheckResourceAttr(apigOperationsDataSourceName, "ids.#", "0"),
				),
			},
		},
	})
}

func testAccAliCloudApigOperationsDataSourceConfig(r int, name, filters string) string {
	return fmt.Sprintf(`
resource "alicloud_apig_http_api" "default" {
  http_api_name = "tfaccapigds%d"
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/tf-acc"
}

resource "alicloud_apig_operation" "default" {
  http_api_id    = alicloud_apig_http_api.default.id
  operation_name = %q
  method         = "GET"
  path           = "/tf-acc-ds-operation"
  description    = "tf acc ds operation"
}

data "alicloud_apig_operations" "default" {
  http_api_id = alicloud_apig_http_api.default.id
%s

  depends_on = [alicloud_apig_operation.default]
}
`, r, name, filters)
}
