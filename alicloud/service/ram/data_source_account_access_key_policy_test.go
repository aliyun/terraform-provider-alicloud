package ram_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudRamAccountAccessKeyPolicyDataSource(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_ram_account_access_key_policy.default"
	dataSourceId := "data.alicloud_ram_account_access_key_policy.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRamAccountAccessKeyPolicyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudRamAccountAccessKeyPolicyDataSourceConfig("Active"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
					testAccCheckAccountAccessKeyPolicyDataSourceMatch(resourceId, dataSourceId),
					resource.TestCheckResourceAttrPair(dataSourceId, "id", resourceId, "id"),
				),
			},
			{
				Config:  testAccAliCloudRamAccountAccessKeyPolicyDataSourceConfig("Active"),
				Destroy: true,
				Check:   testAccCheckRamAccountAccessKeyPolicyDestroy,
			},
			{
				Config: testAccAliCloudRamAccountAccessKeyPolicyDataSourceOnlyConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
					resource.TestCheckResourceAttr(dataSourceId, "access_key_policy", ""),
				),
			},
		},
	})
}

func testAccAliCloudRamAccountAccessKeyPolicyDataSourceConfig(status string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_account_access_key_policy" "default" {
  access_key_policy = jsonencode({
    Version = 1
    Status  = %q
    Statements = [
      {
        Type   = "ClassicWhiteList"
        IPList = ["0.0.0.0/0", "::/0"]
      },
      {
        Type   = "VPCWhiteList"
        Value  = "AllowAllVPC"
        IPList = ["0.0.0.0/0", "::/0"]
      },
    ]
  })
}

data "alicloud_ram_account_access_key_policy" "default" {
  depends_on = [alicloud_ram_account_access_key_policy.default]
}
`, status)
}

const testAccAliCloudRamAccountAccessKeyPolicyDataSourceOnlyConfig = `
data "alicloud_ram_account_access_key_policy" "default" {}
`
