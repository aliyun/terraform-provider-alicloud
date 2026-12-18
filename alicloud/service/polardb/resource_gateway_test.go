package polardb_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	polardb "github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudPolarDBGateway_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_polardb_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"status": CHECKSET,
	})
	serviceFunc := func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribePolarDBGatewayAttribute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccPolarDBGateway-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePolarDBGatewayConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Beijing})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":           "${alicloud_vswitch.default.zone_id}",
					"db_cluster_class":  "polar.app.g2.small",
					"pay_type":          "Prepaid",
					"auto_renew":        "false",
					"period":            "Month",
					"used_time":         "1",
					"vpc_id":            "${data.alicloud_vpcs.default.ids.0}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"security_group_id": "${alicloud_security_group.default.id}",
					"db_type":           "PostgreSQL",
				}),
				ExpectNonEmptyPlan: true,
				PlanOnly:           true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":           "${alicloud_vswitch.default.zone_id}",
					"db_cluster_class":  "polar.app.g2.small",
					"pay_type":          "Postpaid",
					"auto_renew":        "false",
					"vpc_id":            "${data.alicloud_vpcs.default.ids.0}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"security_group_id": "${alicloud_security_group.default.id}",
					"db_type":           "PostgreSQL",
				}),
				Check: resource.ComposeTestCheckFunc(
					rac.ResourceAttrMapUpdateSet()(map[string]string{
						"region_id": CHECKSET, "zone_id": CHECKSET, "db_cluster_class": "polar.app.g2.small",
						"pay_type": "Postpaid", "auto_renew": "false", "vpc_id": CHECKSET,
						"vswitch_id": CHECKSET, "security_group_id": CHECKSET, "db_type": "PostgreSQL",
						"status": CHECKSET, "create_time": CHECKSET, "expired": CHECKSET,
						"endpoints.#": "2", "endpoints.0.address": CHECKSET, "endpoints.0.port": CHECKSET,
						"security_ip_arrays.#": "0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"zone_id", "auto_renew", "period", "used_time",
					"security_group_id", "modify_time",
				},
			},
		},
	})
}

func resourcePolarDBGatewayConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  is_default = true
}

resource "alicloud_vswitch" "default" {
  vpc_id       = data.alicloud_vpcs.default.ids.0
  zone_id      = "cn-beijing-i"
  cidr_block   = "172.25.253.0/24"
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = data.alicloud_vpcs.default.ids.0
}
`, name)
}
