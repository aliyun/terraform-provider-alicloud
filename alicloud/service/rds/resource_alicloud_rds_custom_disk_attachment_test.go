// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package rds_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rds"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Rds CustomDiskAttachment. >>> Resource test cases, automatically generated.
// Case resourceCase_20260407_03_clone_0 12736
func TestAccAliCloudRdsCustomDiskAttachment_basic12736(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_custom_disk_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRdsCustomDiskAttachmentMap12736)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRdsCustomDiskAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRdsCustomDiskAttachmentBasicDependence12736)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": "${alicloud_rds_custom.default.id}",
					//"delete_with_instance": "true",
					"disk_id": "${alicloud_rds_custom_disk.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						//"delete_with_instance": "true",
						"disk_id": acctest.CHECKSET,
						"zone_id": acctest.CHECKSET,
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

func TestAccAliCloudRdsCustomDiskAttachment_basic12736_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_custom_disk_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRdsCustomDiskAttachmentMap12736)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRdsCustomDiskAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRdsCustomDiskAttachmentBasicDependence12736)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":          "${alicloud_rds_custom.default.id}",
					"delete_with_instance": "false",
					"disk_id":              "${alicloud_rds_custom_disk.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":          acctest.CHECKSET,
						"delete_with_instance": "false",
						"disk_id":              acctest.CHECKSET,
						"zone_id":              acctest.CHECKSET,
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

var AliCloudRdsCustomDiskAttachmentMap12736 = map[string]string{
	"region_id":            acctest.CHECKSET,
	"status":               acctest.CHECKSET,
	"delete_with_instance": acctest.CHECKSET,
	"zone_id":              acctest.CHECKSET,
}

func AliCloudRdsCustomDiskAttachmentBasicDependence12736(name string) string {
	return fmt.Sprintf(`
	variable "name" {
    	default = "%s"
	}

	data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-hangzhou-j"
}

resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_rds_custom" "default" {
  zone_id              = data.alicloud_vswitches.default.vswitches.0.zone_id
  instance_charge_type = "PostPaid"
  vswitch_id           = data.alicloud_vswitches.default.ids.0
  amount               = "1"
  security_group_ids   = [alicloud_security_group.default.id]
  system_disk {
    category = "cloud_essd"
    size     = "40"
  }
  force         = true
  instance_type = "mysql.x4.xlarge.6cm"
  spot_strategy = "NoSpot"
}

resource "alicloud_rds_custom_disk" "default" {
  zone_id       = data.alicloud_vswitches.default.vswitches.0.zone_id
  size          = "40"
  disk_category = "cloud_essd"
  auto_pay      = true
  disk_name     = "ran_disk_attach"
}
`, name)
}

// Test Rds CustomDiskAttachment. <<< Resource test cases, automatically generated.
