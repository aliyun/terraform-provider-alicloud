package oss_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/oss"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Oss BucketWorm. >>> Resource test cases, automatically generated.
// Case 测试BucketWorm锁定 9223
func TestAccAliCloudOssBucketWorm_basic9223(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oss_bucket_worm.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOssBucketWormMap9223)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oss.NewOssServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeOssBucketWorm")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sossbucketworm%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudOssBucketWormBasicDependence9223)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket":                   "${alicloud_oss_bucket.defaulthNMfIF.bucket}",
					"retention_period_in_days": "3",
					"status":                   "InProgress",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                   acctest.CHECKSET,
						"retention_period_in_days": "3",
						"status":                   "InProgress",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":                   "Locked",
					"retention_period_in_days": "4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":                   "Locked",
						"retention_period_in_days": "4",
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

var AlicloudOssBucketWormMap9223 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"worm_id":     acctest.CHECKSET,
}

func AlicloudOssBucketWormBasicDependence9223(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_oss_bucket" "defaulthNMfIF" {
  storage_class = "Standard"
  bucket = var.name
}


`, name)
}

// Case 测试BucketWorm取消 9745
func TestAccAliCloudOssBucketWorm_basic9745(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oss_bucket_worm.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOssBucketWormMap9745)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oss.NewOssServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeOssBucketWorm")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sossbucketworm%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudOssBucketWormBasicDependence9745)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket":                   "${alicloud_oss_bucket.defaulthNMfIF.bucket}",
					"retention_period_in_days": "1",
					"status":                   "Locked",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                   acctest.CHECKSET,
						"retention_period_in_days": "1",
						"status":                   "Locked",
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

var AlicloudOssBucketWormMap9745 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"worm_id":     acctest.CHECKSET,
}

func AlicloudOssBucketWormBasicDependence9745(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_oss_bucket" "defaulthNMfIF" {
  storage_class = "Standard"
  bucket = var.name
}


`, name)
}

// Case 测试BucketWorm锁定2 9746
func TestAccAliCloudOssBucketWorm_basic9746(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oss_bucket_worm.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOssBucketWormMap9746)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oss.NewOssServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeOssBucketWorm")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sossbucketworm%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudOssBucketWormBasicDependence9746)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket":                   "${alicloud_oss_bucket.defaulthNMfIF.bucket}",
					"retention_period_in_days": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                   acctest.CHECKSET,
						"retention_period_in_days": "1",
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

var AlicloudOssBucketWormMap9746 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"worm_id":     acctest.CHECKSET,
}

func AlicloudOssBucketWormBasicDependence9746(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_oss_bucket" "defaulthNMfIF" {
  storage_class = "Standard"
  bucket = var.name
}


`, name)
}

// Test Oss BucketWorm. <<< Resource test cases, automatically generated.
