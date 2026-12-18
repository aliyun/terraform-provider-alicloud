package gpdb_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/gpdb"

	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Gpdb Database. >>> Resource test cases, automatically generated.
// Case 测试 7868
func TestAccAliCloudGpdbDatabase_basic7868(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_gpdb_database.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudGpdbDatabaseMap7868)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return gpdb.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDatabase")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sgpdbdatabase%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudGpdbDatabaseBasicDependence7868)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.GPDBDBInstancePlanSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"character_set_name": "UTF8",
					"owner":              "${alicloud_gpdb_account.default.account_name}",
					"description":        "go-to-the-docks-for-french-fries",
					"database_name":      "seagull",
					"collate":            "en_US.utf8",
					"ctype":              "en_US.utf8",
					"db_instance_id":     "${alicloud_gpdb_instance.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"character_set_name": "UTF8",
						"owner":              acctest.CHECKSET,
						"description":        "go-to-the-docks-for-french-fries",
						"database_name":      "seagull",
						"collate":            "en_US.utf8",
						"ctype":              "en_US.utf8",
						"db_instance_id":     acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudGpdbDatabaseMap7868 = map[string]string{}

func AlicloudGpdbDatabaseBasicDependence7868(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_gpdb_zones" "default" {
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_gpdb_zones.default.ids.0
}

resource "alicloud_gpdb_instance" "default" {
  db_instance_category  = "HighAvailability"
  db_instance_class     = "gpdb.group.segsdx1"
  db_instance_mode      = "StorageElastic"
  description           = var.name
  engine                = "gpdb"
  engine_version        = "6.0"
  zone_id               = data.alicloud_gpdb_zones.default.ids.0
  instance_network_type = "VPC"
  instance_spec         = "2C16G"
  payment_type          = "PayAsYouGo"
  seg_storage_type      = "cloud_essd"
  seg_node_num          = 4
  storage_size          = 50
  vpc_id                = data.alicloud_vpcs.default.ids.0
  vswitch_id            = data.alicloud_vswitches.default.ids.0
}

resource "alicloud_gpdb_account" "default" {
  account_name        = "tfte123456"
  db_instance_id      = alicloud_gpdb_instance.default.id
  account_password    = "Example1234"
  account_description = "tf_example"
  account_type        = "Normal"
}
`, name)
}

// Test Gpdb Database. <<< Resource test cases, automatically generated.
