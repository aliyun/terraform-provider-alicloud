package vpc_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Vpc HaVip. >>> Resource test cases, automatically generated.
// Case 2535
func TestAccAliCloudVpcHaVip_basic2535(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_ha_vip.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcHaVipMap2535)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcHaVip")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sVpcHaVip%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcHaVipBasicDependence2535)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id":  "${alicloud_vswitch.defaultVswitch.id}",
					"ha_vip_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch_id":  acctest.CHECKSET,
						"ha_vip_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ha_vip_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ha_vip_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ha_vip_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ha_vip_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "test",
					"vswitch_id":        "${alicloud_vswitch.defaultVswitch.id}",
					"ha_vip_name":       name + "_update",
					"ip_address":        "192.168.1.101",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "test",
						"vswitch_id":        acctest.CHECKSET,
						"ha_vip_name":       name + "_update",
						"ip_address":        "192.168.1.101",
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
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

var AlicloudVpcHaVipMap2535 = map[string]string{}

func AlicloudVpcHaVipBasicDependence2535(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultVpc" {
  description = "tf-test-acc-vpc"
  vpc_name    = var.name
  cidr_block  = "192.168.0.0/16"
}

resource "alicloud_vswitch" "defaultVswitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  cidr_block   = "192.168.0.0/21"
  vswitch_name = "${var.name}1"
  zone_id      = data.alicloud_zones.default.zones.0.id
  description  = "tf-testacc-vswitch"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}


`, name)
}

// Case 2535  twin
func TestAccAliCloudVpcHaVip_basic2535_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_ha_vip.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcHaVipMap2535)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcHaVip")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sVpcHaVip%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcHaVipBasicDependence2535)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "test-update",
					"vswitch_id":        "${alicloud_vswitch.defaultVswitch.id}",
					"ha_vip_name":       name,
					"ip_address":        "192.168.1.101",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       "test-update",
						"vswitch_id":        acctest.CHECKSET,
						"ha_vip_name":       name,
						"ip_address":        "192.168.1.101",
						"resource_group_id": acctest.CHECKSET,
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "Test",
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

// Test Vpc HaVip. >>> Resource description length boundary cases.
// The CreateHaVip/ModifyHaVipAttribute Description contract is 1 to 255 characters,
// so the plan-time schema validation must reject 256 characters with a clear error.
func TestAccAliCloudVpcHaVip_descriptionLengthBoundary(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_ha_vip.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcHaVipMap2535)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcHaVip")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sVpcHaVip%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcHaVipBasicDependence2535)
	descriptionOne := "d"
	description255 := strings.Repeat("a", 255)
	description255Update := strings.Repeat("b", 255)
	description256 := strings.Repeat("c", 256)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id":  "${alicloud_vswitch.defaultVswitch.id}",
					"description": description255,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": description255,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": descriptionOne,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": descriptionOne,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": description255Update,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": description255Update,
					}),
				),
			},
			{
				Config:      testAccConfig(map[string]interface{}{"description": description256}),
				ExpectError: regexp.MustCompile(`invalid value for description \(The description of the HaVip instance\. The length must be 1 to 255 characters\.\)`),
			},
			// A trailing valid step restores a plan-valid config so the
			// post-test destroy does not re-validate the rejected 256-char
			// description of the ExpectError step.
			{
				Config: testAccConfig(map[string]interface{}{
					"description": descriptionOne,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": descriptionOne,
					}),
				),
			},
		},
	})
}

// Test the deprecated alias alicloud_havip, which shares the
// ResourceAliCloudVpcHaVip factory and therefore the same description validation.
func TestAccAliCloudHavip_descriptionLengthBoundary(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_havip.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcHaVipMap2535)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcHaVip")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sHavip%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcHaVipBasicDependence2535)
	descriptionOne := "d"
	description255 := strings.Repeat("a", 255)
	description256 := strings.Repeat("c", 256)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id":  "${alicloud_vswitch.defaultVswitch.id}",
					"description": description255,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": description255,
					}),
				),
			},
			{
				Config:      testAccConfig(map[string]interface{}{"description": description256}),
				ExpectError: regexp.MustCompile(`invalid value for description \(The description of the HaVip instance\. The length must be 1 to 255 characters\.\)`),
			},
			// Trailing valid step for the same reason as above: the
			// post-test destroy must not re-validate the rejected config.
			{
				Config: testAccConfig(map[string]interface{}{
					"description": descriptionOne,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": descriptionOne,
					}),
				),
			},
		},
	})
}

// Test Vpc HaVip. <<< Resource test cases, automatically generated.
