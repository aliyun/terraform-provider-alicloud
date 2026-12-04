package wafopenapi_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/wafopenapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudWafv3CloudResource_ddos(t *testing.T) {
	domain := os.Getenv("ALICLOUD_WAFV3_DDOS_DOMAIN")
	if domain == "" {
		t.Skip("ALICLOUD_WAFV3_DDOS_DOMAIN must be set to a domain already associated with a DDoS high-defense instance in the same account as the WAF instance")
	}

	var v map[string]interface{}
	resourceId := "alicloud_wafv3_cloud_resource.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{})
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return wafopenapi.NewWafv3ServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeWafv3CloudResource")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, domain, wafv3CloudResourceDDoSDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, connectivity.WAFSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": "${data.alicloud_wafv3_instances.default.ids.0}",
					"listen": []map[string]interface{}{
						{
							"resource_product": "ddos",
							"domain":           domain,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":               acctest.CHECKSET,
						"cloud_resource_id":         acctest.CHECKSET,
						"listen.#":                  "1",
						"listen.0.resource_product": "ddos",
						"listen.0.domain":           domain,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func wafv3CloudResourceDDoSDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_wafv3_instances" "default" {}
`, name)
}
