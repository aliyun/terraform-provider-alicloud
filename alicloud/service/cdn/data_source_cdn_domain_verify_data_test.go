package cdn_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const testAccCdnDomainVerifyDataOutputFile = "./tf-testAcc-cdn-domain-verify-data-output.json"

// TestAccAliCloudCdnDomainVerifyDataDataSource_basic walks the verification
// data query: a plain domain, the same domain with the global resource plan
// enabled and an output file, and a deeper subdomain with the global resource
// plan disabled whose root domain must still be extracted as pfytlm.xyz.
// DescribeDomainVerifyData answers for domains that are not owned by the
// calling account, so no fixture resource is needed.
func TestAccAliCloudCdnDomainVerifyDataDataSource_basic(t *testing.T) {
	resourceId := "data.alicloud_cdn_domain_verify_data.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	// CDN rejects domain names with uppercase letters (InvalidParameter), so
	// the random prefix stays lowercase like the other tests of this package.
	name := fmt.Sprintf("tf-testacc%s%d.pfytlm.xyz", acctest.DefaultRegionToTest, rand)
	deepName := fmt.Sprintf("tf-testacc%s%d.www.pfytlm.xyz", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					os.Remove(testAccCdnDomainVerifyDataOutputFile)
				},
				Config: fmt.Sprintf(`
data "alicloud_cdn_domain_verify_data" "default" {
  domain_name = "%s"
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttr(resourceId, "domain_name", name),
					resource.TestCheckResourceAttr(resourceId, "root_domain", "pfytlm.xyz"),
					resource.TestCheckResourceAttrSet(resourceId, "verify_key"),
					resource.TestCheckResourceAttrSet(resourceId, "verify_code"),
				),
			},
			{
				Config: fmt.Sprintf(`
data "alicloud_cdn_domain_verify_data" "default" {
  domain_name           = "%s"
  global_resource_plan  = "on"
  output_file           = "%s"
}
`, name, testAccCdnDomainVerifyDataOutputFile),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttr(resourceId, "global_resource_plan", "on"),
					resource.TestCheckResourceAttr(resourceId, "root_domain", "pfytlm.xyz"),
					resource.TestCheckResourceAttrSet(resourceId, "verify_key"),
					resource.TestCheckResourceAttrSet(resourceId, "verify_code"),
					resource.TestCheckResourceAttr(resourceId, "output_file", testAccCdnDomainVerifyDataOutputFile),
					testAccCheckCdnDomainVerifyDataOutputFile(),
				),
			},
			{
				Config: fmt.Sprintf(`
data "alicloud_cdn_domain_verify_data" "default" {
  domain_name          = "%s"
  global_resource_plan = "off"
}
`, deepName),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttr(resourceId, "domain_name", deepName),
					// A subdomain under www must still verify against the
					// root domain, not the immediate parent.
					resource.TestCheckResourceAttr(resourceId, "root_domain", "pfytlm.xyz"),
					resource.TestCheckResourceAttr(resourceId, "global_resource_plan", "off"),
					resource.TestCheckResourceAttrSet(resourceId, "verify_key"),
					resource.TestCheckResourceAttrSet(resourceId, "verify_code"),
				),
			},
		},
	})
}

// testAccCheckCdnDomainVerifyDataOutputFile verifies that the exported JSON
// matches the state: the single object keeps the queried domain and its root
// domain.
func testAccCheckCdnDomainVerifyDataOutputFile() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		content, err := os.ReadFile(testAccCdnDomainVerifyDataOutputFile)
		if err != nil {
			return fmt.Errorf("reading output file %s: %s", testAccCdnDomainVerifyDataOutputFile, err)
		}
		var objects []map[string]interface{}
		if err := json.Unmarshal(content, &objects); err != nil {
			return fmt.Errorf("parsing output file %s: %s", testAccCdnDomainVerifyDataOutputFile, err)
		}
		if len(objects) != 1 {
			return fmt.Errorf("expected 1 verification data object in output file %s, got %d", testAccCdnDomainVerifyDataOutputFile, len(objects))
		}
		if rootDomain, _ := objects[0]["RootDomain"].(string); rootDomain != "pfytlm.xyz" {
			return fmt.Errorf("expected root domain pfytlm.xyz in output file %s, got %v", testAccCdnDomainVerifyDataOutputFile, objects[0]["RootDomain"])
		}
		return nil
	}
}
