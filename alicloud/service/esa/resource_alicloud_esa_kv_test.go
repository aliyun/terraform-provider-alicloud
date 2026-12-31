package esa_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test ESA Kv. >>> Resource test cases, automatically generated.
// Case Kv_test2
func TestAccAliCloudESAKvKv_test2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_kv.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESAKvKv_test2Map)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaKv")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAKv%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESAKvKv_test2BasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"expiration_ttl": "360",
					"expiration":     "1690",
					"namespace":      "${alicloud_esa_kv_namespace.resource_Namespace_Kv_test2.id}",
					"key":            "test_key",
					"url":            esaKvTestFixtureURL,
					"isbase":         "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"isbase": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"expiration": "1691",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"expiration_ttl": "361",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"url": esaKvTestFixtureURL,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"expiration", "expiration_ttl", "isbase", "url"},
			},
		},
	})
}

var AliCloudESAKvKv_test2Map = map[string]string{
	"id": acctest.CHECKSET,
}

const esaKvTestFixtureURL = "https://${alicloud_oss_bucket_object.resource_Bucket_Kv_test2.bucket}.oss-cn-hangzhou.aliyuncs.com/ces1.json"

func AliCloudESAKvKv_test2BasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


resource "alicloud_esa_kv_namespace" "resource_Namespace_Kv_test2" {
  description  = "this is a test namespace."
  kv_namespace = lower(var.name)
}

resource "alicloud_oss_bucket" "resource_Bucket_Kv_test2" {
  bucket = "${lower(var.name)}kv"
  acl    = "public-read"
}

resource "alicloud_oss_bucket_public_access_block" "resource_Bucket_Kv_test2" {
  bucket              = alicloud_oss_bucket.resource_Bucket_Kv_test2.bucket
  block_public_access = false

  lifecycle {
    ignore_changes = [block_public_access]
  }
}

resource "alicloud_oss_bucket_object" "resource_Bucket_Kv_test2" {
  bucket  = alicloud_oss_bucket.resource_Bucket_Kv_test2.bucket
  key     = "ces1.json"
  content = jsonencode({
    Namespace = alicloud_esa_kv_namespace.resource_Namespace_Kv_test2.id
    Key       = "test_key"
    Value     = "example_value"
  })
  acl = "public-read"

  depends_on = [alicloud_oss_bucket_public_access_block.resource_Bucket_Kv_test2]
}

`, name)
}

// Case Kv_test1
func TestAccAliCloudESAKvKv_test1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_kv.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESAKvKv_test1Map)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaKv")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAKv%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESAKvKv_test1BasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"expiration_ttl": "360",
					"value":          "example_value",
					"expiration":     "1690",
					"namespace":      "${alicloud_esa_kv_namespace.resource_Namespace_Kv_test1.id}",
					"key":            "example_key",
					"isbase":         "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"isbase": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"expiration": "1691",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"expiration_ttl": "361",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"value": "test_value1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"expiration", "expiration_ttl", "isbase", "url"},
			},
		},
	})
}

var AliCloudESAKvKv_test1Map = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudESAKvKv_test1BasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


resource "alicloud_esa_kv_namespace" "resource_Namespace_Kv_test1" {
  description  = "this is a example namespace."
  kv_namespace = lower(var.name)
}

`, name)
}

// Case Kv create content source conflict
func TestAccAliCloudESAKvKv_create_content_source_conflict(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAKv%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig("alicloud_esa_kv.default", name, AliCloudESAKvKv_test1BasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"namespace": "${alicloud_esa_kv_namespace.resource_Namespace_Kv_test1.id}",
					"key":       "example_key",
					"value":     "example_value",
					"url":       "https://example.com/esa-kv-value.json",
				}),
				ExpectError: regexp.MustCompile("only one of `url,value` can be specified"),
			},
		},
	})
}

// Case Kv create content source missing
func TestAccAliCloudESAKvKv_create_content_source_missing(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAKv%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig("alicloud_esa_kv.default", name, AliCloudESAKvKv_test1BasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"namespace": "${alicloud_esa_kv_namespace.resource_Namespace_Kv_test1.id}",
					"key":       "example_key",
				}),
				ExpectError: regexp.MustCompile("one of `url,value` must be specified"),
			},
		},
	})
}

// Case Kv existing resource without content source in config
func TestAccAliCloudESAKvKv_content_source_absent_existing(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_kv.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESAKvKv_test1Map)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaKv")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAKv%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESAKvKv_test1BasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"namespace": "${alicloud_esa_kv_namespace.resource_Namespace_Kv_test1.id}",
					"key":       "example_key",
					"value":     "example_value",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"value": "example_value"}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"value": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "value", "example_value"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"expiration", "expiration_ttl", "isbase", "url"},
			},
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

// Test ESA Kv. <<< Resource test cases, automatically generated.
