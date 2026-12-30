package polardbx_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardbx"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	testingterraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Drds PolardbXInstance. >>> Resource test cases, automatically generated.
// Case 4504
func TestAccAliCloudDrdsPolardbxInstance_basic4504(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap4504)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sdrdspolardbxinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence4504)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.DRDSPolarDbxSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":  "3azones",
					"vswitch_id":     "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":   "cn-hangzhou-h",
					"cn_node_count":  "2",
					"dn_class":       "mysql.n4.medium.25",
					"cn_class":       "polarx.x4.medium.2e",
					"dn_node_count":  "2",
					"secondary_zone": "cn-hangzhou-g",
					"tertiary_zone":  "cn-hangzhou-k",
					"vpc_id":         "${data.alicloud_vpcs.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"topology_type":  "3azones",
						"vpc_id":         acctest.CHECKSET,
						"vswitch_id":     acctest.CHECKSET,
						"primary_zone":   "cn-hangzhou-h",
						"secondary_zone": "cn-hangzhou-g",
						"tertiary_zone":  "cn-hangzhou-k",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cn_node_count": "3",
					"dn_node_count": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cn_node_count": "3",
						"dn_node_count": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":     "3azones",
					"vswitch_id":        "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":      "cn-hangzhou-h",
					"cn_node_count":     "3",
					"dn_class":          "mysql.n4.medium.25",
					"cn_class":          "polarx.x4.medium.2e",
					"dn_node_count":     "3",
					"secondary_zone":    "cn-hangzhou-g",
					"tertiary_zone":     "cn-hangzhou-k",
					"vpc_id":            "${data.alicloud_vpcs.default.ids.0}",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"topology_type":     "3azones",
						"vswitch_id":        acctest.CHECKSET,
						"primary_zone":      "cn-hangzhou-h",
						"cn_node_count":     "3",
						"dn_class":          "mysql.n4.medium.25",
						"cn_class":          "polarx.x4.medium.2e",
						"dn_node_count":     "3",
						"secondary_zone":    "cn-hangzhou-g",
						"tertiary_zone":     "cn-hangzhou-k",
						"vpc_id":            acctest.CHECKSET,
						"resource_group_id": acctest.CHECKSET,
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

var AlicloudDrdsPolardbxInstanceMap4504 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudDrdsPolardbxInstanceBasicDependence4504(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_zones.default.zones.0.id
}
`, name)
}

// Case polardbx instance单可用区8.0资源创建测试 3 12277
func TestAccAliCloudDrdsPolardbxInstance_basic12277(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap12277)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccdrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence12277)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":            "1azone",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":             "cn-beijing-f",
					"cn_node_count":            "2",
					"dn_class":                 "mysql.x8.large.25",
					"cn_class":                 "polarx.x8.large.2e",
					"dn_node_count":            "2",
					"vpc_id":                   "${data.alicloud_vpcs.default.ids.0}",
					"is_read_db_instance":      "false",
					"primary_db_instance_name": "null",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"engine_version":           "8.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"topology_type":            "1azone",
						"vswitch_id":               acctest.CHECKSET,
						"primary_zone":             "cn-beijing-f",
						"cn_node_count":            acctest.CHECKSET,
						"dn_class":                 "mysql.x8.large.25",
						"cn_class":                 "polarx.x8.large.2e",
						"dn_node_count":            acctest.CHECKSET,
						"vpc_id":                   acctest.CHECKSET,
						"is_read_db_instance":      "false",
						"primary_db_instance_name": acctest.CHECKSET,
						"resource_group_id":        acctest.CHECKSET,
						"engine_version":           acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test_desc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test_desc",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"is_read_db_instance", "primary_db_instance_name"},
			},
		},
	})
}

var AlicloudDrdsPolardbxInstanceMap12277 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudDrdsPolardbxInstanceBasicDependence12277(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
data "alicloud_resource_manager_resource_groups" "default" {}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-beijing-f"
}

`, name)
}

// Case polardbx instance单可用区8.0资源创建测试 4 12278
func TestAccAliCloudDrdsPolardbxInstance_basic12278(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap12278)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccdrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence12278)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":            "1azone",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":             "cn-beijing-f",
					"cn_node_count":            "2",
					"dn_class":                 "mysql.n4.xlarge.25",
					"cn_class":                 "polarx.x4.xlarge.2e",
					"dn_node_count":            "2",
					"vpc_id":                   "${data.alicloud_vpcs.default.ids.0}",
					"is_read_db_instance":      "false",
					"primary_db_instance_name": "null",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"engine_version":           "8.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"topology_type":            "1azone",
						"vswitch_id":               acctest.CHECKSET,
						"primary_zone":             "cn-beijing-f",
						"cn_node_count":            acctest.CHECKSET,
						"dn_class":                 "mysql.n4.xlarge.25",
						"cn_class":                 "polarx.x4.xlarge.2e",
						"dn_node_count":            acctest.CHECKSET,
						"vpc_id":                   acctest.CHECKSET,
						"is_read_db_instance":      "false",
						"primary_db_instance_name": acctest.CHECKSET,
						"resource_group_id":        acctest.CHECKSET,
						"engine_version":           acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test_desc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test_desc",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"is_read_db_instance", "primary_db_instance_name"},
			},
		},
	})
}

var AlicloudDrdsPolardbxInstanceMap12278 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudDrdsPolardbxInstanceBasicDependence12278(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
data "alicloud_resource_manager_resource_groups" "default" {}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-beijing-f"
}

`, name)
}

// Case polardbx instance三可用区5.7资源生命周期测试 12257
func TestAccAliCloudDrdsPolardbxInstance_basic12257(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap12257)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccdrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence12257)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":            "3azones",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":             "cn-beijing-f",
					"cn_node_count":            "2",
					"dn_class":                 "mysql.n4.medium.25",
					"cn_class":                 "polarx.x4.medium.2e",
					"dn_node_count":            "2",
					"vpc_id":                   "${data.alicloud_vpcs.default.ids.0}",
					"is_read_db_instance":      "false",
					"primary_db_instance_name": "null",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"secondary_zone":           "cn-beijing-k",
					"tertiary_zone":            "cn-beijing-h",
					"engine_version":           "5.7",
					"description":              "test57",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"topology_type":            "3azones",
						"vswitch_id":               acctest.CHECKSET,
						"primary_zone":             "cn-beijing-f",
						"cn_node_count":            acctest.CHECKSET,
						"dn_class":                 "mysql.n4.medium.25",
						"cn_class":                 "polarx.x4.medium.2e",
						"dn_node_count":            acctest.CHECKSET,
						"vpc_id":                   acctest.CHECKSET,
						"is_read_db_instance":      "false",
						"primary_db_instance_name": acctest.CHECKSET,
						"resource_group_id":        acctest.CHECKSET,
						"secondary_zone":           "cn-beijing-k",
						"tertiary_zone":            "cn-beijing-h",
						"engine_version":           acctest.CHECKSET,
						"description":              "test57",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cn_node_count": "3",
					"dn_node_count": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cn_node_count": "3",
						"dn_node_count": "3",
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"is_read_db_instance", "primary_db_instance_name"},
			},
		},
	})
}

var AlicloudDrdsPolardbxInstanceMap12257 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudDrdsPolardbxInstanceBasicDependence12257(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
data "alicloud_resource_manager_resource_groups" "default" {}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-beijing-f"
}


`, name)
}

// Case polardbx instance单可用区8.0资源生命周期测试 12261
func TestAccAliCloudDrdsPolardbxInstance_basic12261(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap12261)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccdrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence12261)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":            "1azone",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":             "cn-beijing-f",
					"cn_node_count":            "2",
					"dn_class":                 "mysql.n4.medium.25",
					"cn_class":                 "polarx.x4.medium.2e",
					"dn_node_count":            "2",
					"vpc_id":                   "${data.alicloud_vpcs.default.ids.0}",
					"is_read_db_instance":      "false",
					"primary_db_instance_name": "null",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"engine_version":           "8.0",
					"description":              "test57",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"topology_type":            "1azone",
						"vswitch_id":               acctest.CHECKSET,
						"primary_zone":             "cn-beijing-f",
						"cn_node_count":            acctest.CHECKSET,
						"dn_class":                 "mysql.n4.medium.25",
						"cn_class":                 "polarx.x4.medium.2e",
						"dn_node_count":            acctest.CHECKSET,
						"vpc_id":                   acctest.CHECKSET,
						"is_read_db_instance":      "false",
						"primary_db_instance_name": acctest.CHECKSET,
						"resource_group_id":        acctest.CHECKSET,
						"engine_version":           acctest.CHECKSET,
						"description":              "test57",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test_desc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test_desc",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"is_read_db_instance", "primary_db_instance_name"},
			},
		},
	})
}

var AlicloudDrdsPolardbxInstanceMap12261 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudDrdsPolardbxInstanceBasicDependence12261(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
data "alicloud_resource_manager_resource_groups" "default" {}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-beijing-f"
}


`, name)
}

// Case ModifyDBInstanceClass in-place class upgrade
func TestAccAliCloudDrdsPolardbxInstance_basic83815836(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap83815836)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccdrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence83815836)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":  "1azone",
					"vswitch_id":     "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":   "cn-beijing-f",
					"cn_node_count":  "2",
					"dn_class":       "mysql.n4.medium.25",
					"cn_class":       "polarx.x4.medium.2e",
					"dn_node_count":  "2",
					"vpc_id":         "${data.alicloud_vpcs.default.ids.0}",
					"engine_version": "8.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"topology_type":  "1azone",
						"vswitch_id":     acctest.CHECKSET,
						"primary_zone":   "cn-beijing-f",
						"cn_node_count":  acctest.CHECKSET,
						"dn_class":       "mysql.n4.medium.25",
						"cn_class":       "polarx.x4.medium.2e",
						"dn_node_count":  acctest.CHECKSET,
						"vpc_id":         acctest.CHECKSET,
						"engine_version": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cn_class": "polarx.x4.large.2e",
					"dn_class": "mysql.n4.large.25",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cn_class": "polarx.x4.large.2e",
						"dn_class": "mysql.n4.large.25",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test_modify_class",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test_modify_class",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"specified_dn_scale",
					"specified_dn_spec_map_json",
					"switch_time",
					"switch_time_mode",
				},
			},
		},
	})
}

var AlicloudDrdsPolardbxInstanceMap83815836 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudDrdsPolardbxInstanceBasicDependence83815836(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-beijing-f"
}

`, name)
}

// Case cloud_auto storage + ModifyDBInstanceClass class change with dn_storage_space grow
// Requires a region + class combination that has an active price plan for the c25/c2e cloud-disk family.
// Not part of the default matrix — enable per region when pricing is available.
func TestAccAliCloudDrdsPolardbxInstance_basic83815836_cloudauto(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap83815836)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccdrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence83815836)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
			acctest.PreCheckWithEnvVariable(t, "ALICLOUD_TEST_DRDS_POLARDBX_CLOUDAUTO")
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":              "1azone",
					"vswitch_id":                 "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":               "cn-beijing-f",
					"cn_node_count":              "2",
					"dn_class":                   "polarx.mysql.x4.large.c25",
					"cn_class":                   "polarx.x4.large.c2e",
					"dn_node_count":              "2",
					"vpc_id":                     "${data.alicloud_vpcs.default.ids.0}",
					"engine_version":             "8.0",
					"storage_type":               "cloud_auto",
					"dn_storage_space":           "50",
					"specified_dn_scale":         "false",
					"specified_dn_spec_map_json": "{}",
					"switch_time_mode":           "Immediate",
					"switch_time":                "2029-01-01T00:00:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"storage_type":     "cloud_auto",
						"dn_storage_space": "50",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dn_storage_space": "100",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dn_storage_space": "100",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"specified_dn_scale",
					"specified_dn_spec_map_json",
					"switch_time",
					"switch_time_mode",
				},
			},
		},
	})
}

// Case polardbx instance包年包月创建、导入与退订测试 12279
func TestAccAliCloudDrdsPolardbxInstance_prepay12279(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap12279)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccdrds%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence12279)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":  "1azone",
					"vswitch_id":     "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":   "cn-beijing-f",
					"cn_node_count":  "2",
					"dn_class":       "mysql.x8.large.25",
					"cn_class":       "polarx.x8.large.2e",
					"dn_node_count":  "2",
					"vpc_id":         "${data.alicloud_vpcs.default.ids.0}",
					"engine_version": "8.0",
					"pay_type":       "PREPAY",
					"period":         "Month",
					"used_time":      "1",
					"auto_renew":     "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"topology_type":  "1azone",
						"vswitch_id":     acctest.CHECKSET,
						"primary_zone":   "cn-beijing-f",
						"cn_node_count":  acctest.CHECKSET,
						"dn_class":       "mysql.x8.large.25",
						"cn_class":       "polarx.x8.large.2e",
						"dn_node_count":  acctest.CHECKSET,
						"vpc_id":         acctest.CHECKSET,
						"engine_version": acctest.CHECKSET,
						"pay_type":       "PREPAY",
						"expire_date":    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "used_time"},
			},
		},
	})
}

var AlicloudDrdsPolardbxInstanceMap12279 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
	"expire_date": acctest.CHECKSET,
}

func AlicloudDrdsPolardbxInstanceBasicDependence12279(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-beijing-f"
}

`, name)
}

// Test Drds PolardbxInstance. <<< Resource test cases, automatically generated.

// polardbxFixtureInstanceId is the instance ID used by the polardbx billing
// request serialization fixture.
const polardbxFixtureInstanceId = "pxc-fixture-instance"

// polardbxFixtureCommodityCode is the CommodityCode DescribeDBInstanceAttribute
// returns for a domestic prepaid PolarDB-X 2.0 instance; it becomes the
// RefundInstance ProductType.
const polardbxFixtureCommodityCode = "drds_polarxpre_public_cn"

type polardbxFixtureCapturedRequest struct {
	method string
	path   string
	body   []byte
	query  string
}

// polardbxRefundFixture serves the polardbx and BssOpenApi RPC endpoints used
// by the drds_polardbx_instance resource. Both products are POSTed to "/" and
// are distinguished by the Action parameter. The instance disappears once it
// is released (refund success, idempotent refund or postpaid delete), which
// the delete wait loops observe through a DBInstance.NotFound Describe.
type polardbxRefundFixture struct {
	mu       sync.Mutex
	requests []polardbxFixtureCapturedRequest
	// refundRequests captures the BssOpenApi RefundInstance calls.
	refundRequests []polardbxFixtureCapturedRequest
	// released marks the instance as gone so DescribeDBInstanceAttribute and
	// DescribeTasks answer DBInstance.NotFound, letting the delete wait loops
	// terminate instead of polling forever.
	released bool
	// payType is the raw Describe PayType: Postpaid (default) or Prepaid.
	payType string
	// payTypeNull renders PayType as a JSON null, exercising the Read guard
	// that keeps the configured pay_type instead of materializing "<nil>",
	// and the delete guard that refuses an unknown billing identity.
	payTypeNull bool
	// commodityCode is the Describe CommodityCode used as the refund
	// ProductType; an empty value exercises the missing billing identity
	// guard.
	commodityCode string
	// commodityCodeNull renders CommodityCode as a JSON null, exercising the
	// guard against materializing a nil into a "<nil>" ProductType.
	commodityCodeNull bool
	// storageType is the raw Describe StorageType; "local_ssd" exercises the
	// Read normalization that maps the legacy local disk value to the
	// schema-accepted custom_local_ssd.
	storageType string
	// status is the Describe Status, Running by default so create waits end.
	status string
	// refundErrorCode simulates a BssOpenApi RefundInstance business error:
	// an empty code succeeds and releases; ResourceNotExists/
	// ExistRefundingOrderError exercise the idempotent delete path;
	// InternalError, SystemBusyError and ResourceStatusError fail the first
	// attempt and are retried; any other code leaves the instance in place
	// so the Provider retains the Terraform state.
	refundErrorCode string
	// bssRenewStatus is the RenewStatus served by QueryAvailableInstances;
	// the empty default behaves like AutoRenewal.
	bssRenewStatus string
	// bssInstanceID overrides the InstanceID in the QueryAvailableInstances
	// billing entry. A value different from polardbxFixtureInstanceId makes
	// the BSS service return its instance-not-found error without the
	// international-endpoint fallback, exercising the Read soft-skip.
	bssInstanceID string
	// refundNotExistsKeepsInstance serves the RefundInstance ResourceNotExists
	// error WITHOUT releasing the instance, exercising the disambiguation that
	// keeps the ResourceNotExists code a hard failure while the instance is
	// still present (a billing-row conflict), instead of a silent success.
	refundNotExistsKeepsInstance bool
	// bssQueryErrorCode fails the FIRST QueryAvailableInstances call with this
	// business code; the resource-level backfill retry retries transient codes
	// and the second call succeeds.
	bssQueryErrorCode string
	// bssQueryPersistentErrorCode fails EVERY QueryAvailableInstances call with
	// this business code; a non-transient code surfaces after the first attempt
	// and the Read soft-skips the backfill.
	bssQueryPersistentErrorCode string
	// bssQueryCalls counts the QueryAvailableInstances requests, so tests can
	// assert the backfill retried a transient billing error exactly once.
	bssQueryCalls int
	// updateErrorCode makes UpdatePolarDBXInstanceNode return this business
	// error so tests can assert the serialized node update request without
	// entering the post-update wait loop.
	updateErrorCode string
}

func (f *polardbxRefundFixture) serveHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	params, _ := url.ParseQuery(r.URL.RawQuery + "&" + string(body))
	action := params.Get("Action")
	w.Header().Set("Content-Type", "application/json")

	if action == "RefundInstance" {
		f.mu.Lock()
		f.refundRequests = append(f.refundRequests, polardbxFixtureCapturedRequest{
			method: r.Method, path: r.URL.Path, body: body, query: r.URL.RawQuery,
		})
		count := len(f.refundRequests)
		code := f.refundErrorCode
		// InternalError simulates a transient BssOpenApi server fault, and
		// SystemBusyError/ResourceStatusError the contract-declared transient
		// 400 codes, on the first attempt; the production delete retries
		// within the delete budget, so the second attempt succeeds and
		// releases the instance.
		if (code == "InternalError" || code == "SystemBusyError" || code == "ResourceStatusError") && count == 1 {
			f.mu.Unlock()
			fmt.Fprintf(w, `{"Code":%q,"Message":"fixture transient refund error, please retry.","Success":false,"RequestId":"fixture"}`, code)
			return
		}
		// A successful refund, or an already-absent/already-refunding order,
		// means the instance is released; mark it so the delete wait loop
		// observes NotFound instead of polling Running forever. A
		// ResourceNotExists refund error only means absence when
		// refundNotExistsKeepsInstance is unset: with it set, the error is a
		// billing-row conflict reported for an instance that still exists.
		if code == "" || code == "InternalError" || code == "SystemBusyError" || code == "ResourceStatusError" || (code == "ResourceNotExists" && !f.refundNotExistsKeepsInstance) || code == "ExistRefundingOrderError" {
			f.released = true
		}
		f.mu.Unlock()
		if code == "ResourceNotExists" || code == "ExistRefundingOrderError" {
			fmt.Fprintf(w, `{"Code":%q,"Message":"fixture refund already in progress","Success":false,"RequestId":"fixture"}`, code)
			return
		}
		if code != "" && code != "InternalError" && code != "SystemBusyError" && code != "ResourceStatusError" {
			fmt.Fprintf(w, `{"Code":%q,"Message":"fixture refund rejected","Success":false,"RequestId":"fixture"}`, code)
			return
		}
		fmt.Fprint(w, `{"Code":"Success","Success":true,"RequestId":"fixture","Data":{"HostId":"cn-hangzhou","OrderId":2100000000001}}`)
		return
	}

	f.mu.Lock()
	f.requests = append(f.requests, polardbxFixtureCapturedRequest{
		method: r.Method, path: r.URL.Path, body: body, query: r.URL.RawQuery,
	})
	f.mu.Unlock()

	switch action {
	case "CreateDBInstance":
		fmt.Fprintf(w, `{"RequestId":"fixture","DBInstanceName":%q}`, polardbxFixtureInstanceId)
	case "DescribeDBInstanceAttribute":
		if f.released {
			// The Message carries "NotFound" so both the IsExpectedErrors and
			// the NotFoundError classifiers recognize the release.
			fmt.Fprintf(w, `{"Code":"DBInstance.NotFound","Message":"The DBInstance %s does not exist. NotFound.","Success":false,"RequestId":"fixture"}`, polardbxFixtureInstanceId)
			return
		}
		payType := f.payType
		if payType == "" {
			payType = "Postpaid"
		}
		status := f.status
		if status == "" {
			status = "Running"
		}
		expireDate := ""
		if payType == "Prepaid" {
			expireDate = "2027-01-01T00:00:00Z"
		}
		commodityCode := fmt.Sprintf("%q", f.commodityCode)
		if f.commodityCodeNull {
			commodityCode = "null"
		}
		if f.payTypeNull {
			// A missing PayType must not be materialized into "<nil>": the
			// Read guard keeps the configured value and the delete guard
			// refuses the unknown billing identity.
			fmt.Fprintf(w, `{"RequestId":"fixture","DBInstance":{"DBInstanceName":%q,"Status":%q,"PayType":null,"CommodityCode":%s,"ExpireDate":%q,"CreateTime":"2026-12-22T00:00:00Z","Description":"fixture","EngineVersion":"5.7","RegionId":"cn-hangzhou","PrimaryZone":"cn-hangzhou-f","SecondaryZone":"","TertiaryZone":"","TopologyType":"1azone","CnNodeClassCode":"polarx.x4.medium.2e","CnNodeCount":2,"DnNodeClassCode":"mysql.n4.medium.25","DnNodeCount":2,"DnStorageSpace":"","ResourceGroupId":"","StorageType":%q,"VPCId":"vpc-fixture","VSwitchId":"vsw-fixture"}}`,
				polardbxFixtureInstanceId, status, commodityCode, expireDate, f.storageType)
			return
		}
		fmt.Fprintf(w, `{"RequestId":"fixture","DBInstance":{"DBInstanceName":%q,"Status":%q,"PayType":%q,"CommodityCode":%s,"ExpireDate":%q,"CreateTime":"2026-12-22T00:00:00Z","Description":"fixture","EngineVersion":"5.7","RegionId":"cn-hangzhou","PrimaryZone":"cn-hangzhou-f","SecondaryZone":"","TertiaryZone":"","TopologyType":"1azone","CnNodeClassCode":"polarx.x4.medium.2e","CnNodeCount":2,"DnNodeClassCode":"mysql.n4.medium.25","DnNodeCount":2,"DnStorageSpace":"","ResourceGroupId":"","StorageType":%q,"VPCId":"vpc-fixture","VSwitchId":"vsw-fixture"}}`,
			polardbxFixtureInstanceId, status, payType, commodityCode, expireDate, f.storageType)
	case "UpdatePolarDBXInstanceNode":
		if f.updateErrorCode != "" {
			fmt.Fprintf(w, `{"Code":%q,"Message":"fixture update error","Success":false,"RequestId":"fixture"}`, f.updateErrorCode)
			return
		}
		fmt.Fprint(w, `{"RequestId":"fixture"}`)
	case "DeleteDBInstance":
		// A postpaid delete releases the instance synchronously; mark it
		// released so the DescribeTasks wait loop observes NotFound.
		f.mu.Lock()
		f.released = true
		f.mu.Unlock()
		fmt.Fprint(w, `{"RequestId":"fixture"}`)
	case "DescribeTasks":
		if f.released {
			fmt.Fprintf(w, `{"Code":"DBInstance.NotFound","Message":"The DBInstance %s does not exist. NotFound.","Success":false,"RequestId":"fixture"}`, polardbxFixtureInstanceId)
			return
		}
		fmt.Fprint(w, `{"RequestId":"fixture","Items":[]}`)
	case "QueryAvailableInstances":
		// The billing view always returns a NON-EMPTY list: an empty domestic
		// list would make the production BSS service fall back to the real
		// international endpoint, which a local fixture cannot intercept. The
		// not-found path is exercised instead by serving a different
		// InstanceID (bssInstanceID), which the service reports as an
		// instance-not-found error without any fallback.
		f.mu.Lock()
		f.bssQueryCalls++
		calls := f.bssQueryCalls
		// bssQueryPersistentErrorCode fails every attempt, exercising the
		// Read soft-skip when the billing view is durably unavailable;
		// bssQueryErrorCode fails only the first attempt, exercising the
		// resource-level backfill retry for transient BSS codes.
		errCode := f.bssQueryPersistentErrorCode
		if errCode == "" && f.bssQueryErrorCode != "" && calls == 1 {
			errCode = f.bssQueryErrorCode
		}
		f.mu.Unlock()
		if errCode != "" {
			fmt.Fprintf(w, `{"Code":%q,"Message":"fixture billing view error","Success":false,"RequestId":"fixture"}`, errCode)
			return
		}
		renewStatus := f.bssRenewStatus
		if renewStatus == "" {
			renewStatus = "AutoRenewal"
		}
		instanceID := f.bssInstanceID
		if instanceID == "" {
			instanceID = polardbxFixtureInstanceId
		}
		fmt.Fprintf(w, `{"Code":"Success","Success":true,"RequestId":"fixture","Data":{"InstanceList":[{"InstanceID":%q,"RenewStatus":%q,"ProductCode":"drds","ProductType":%q}]}}`,
			instanceID, renewStatus, polardbxFixtureCommodityCode)
	default:
		fmt.Fprint(w, `{"RequestId":"fixture"}`)
	}
}

// captured returns the merged query+body form values of the polardbx requests
// issued for the given action, so tests can assert request serialization and
// that unwanted actions were never called.
func (f *polardbxRefundFixture) captured(action string) []url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]url.Values, 0)
	for _, request := range f.requests {
		values, _ := url.ParseQuery(request.query + "&" + string(request.body))
		if values.Get("Action") == action {
			out = append(out, values)
		}
	}
	return out
}

// capturedRefund returns the merged query+body form values of the BssOpenApi
// RefundInstance requests, so tests can assert the ProductCode, ProductType
// and ImmediatelyRelease parameters.
func (f *polardbxRefundFixture) capturedRefund() []url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]url.Values, 0)
	for _, request := range f.refundRequests {
		values, _ := url.ParseQuery(request.query + "&" + string(request.body))
		out = append(out, values)
	}
	return out
}

// bssQueryRequestCount returns how many QueryAvailableInstances requests the
// fixture served, so tests can assert the backfill retry count.
func (f *polardbxRefundFixture) bssQueryRequestCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bssQueryCalls
}

func newPolardbxRefundFixture(t *testing.T) (*polardbxRefundFixture, *client.AliyunClient) {
	t.Helper()
	fixture := &polardbxRefundFixture{}
	server := httptest.NewServer(http.HandlerFunc(fixture.serveHTTP))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("failed to build the fixture credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		AccountId: "1234567890123456",
		RegionId:  "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatalf("failed to build the fixture client: %s", err)
	}
	endpoints.Store("polardbx", endpoint)
	endpoints.Store("bssopenapi", endpoint)
	return fixture, client
}

func polardbxRefundFixtureRawConfig(payType string) map[string]interface{} {
	raw := map[string]interface{}{
		"cn_class":      "polarx.x4.medium.2e",
		"cn_node_count": 2,
		"dn_class":      "mysql.n4.medium.25",
		"dn_node_count": 2,
		"primary_zone":  "cn-hangzhou-f",
		"topology_type": "1azone",
		"vpc_id":        "vpc-fixture",
		"vswitch_id":    "vsw-fixture",
	}
	if payType != "" {
		raw["pay_type"] = payType
	}
	if payType == "PREPAY" {
		// The plan-phase PREPAY validation (CustomizeDiff) rejects a prepaid
		// configuration without period/used_time, and building the fixture
		// resource data goes through r.Diff, which runs it. Prepaid fixtures
		// therefore carry the minimal valid subscription parameters.
		raw["period"] = "Month"
		raw["used_time"] = 1
	}
	return raw
}

func polardbxRefundFixtureNewResourceData(t *testing.T, r *schema.Resource, raw map[string]interface{}) *schema.ResourceData {
	t.Helper()
	diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(raw), nil)
	if err != nil {
		t.Fatalf("failed to build the diff: %s", err)
	}
	d, err := schema.InternalMap(r.Schema).Data(nil, diff)
	if err != nil {
		t.Fatalf("failed to build the resource data: %s", err)
	}
	return d
}

func TestUnitDrdsPolardbxInstancePrepayCreateRequest(t *testing.T) {
	// A PREPAY create serializes PayType=PREPAY together with Period,
	// UsedTime and AutoRenew, and the post-create read normalizes the
	// Describe PayType (Prepaid) and exposes the ExpireDate.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payType = "Prepaid"
	cloud.commodityCode = polardbxFixtureCommodityCode
	r := polardbx.ResourceDrdsPolardbxInstance()
	raw := polardbxRefundFixtureRawConfig("PREPAY")
	raw["period"] = "Month"
	raw["used_time"] = 1
	raw["auto_renew"] = false
	d := polardbxRefundFixtureNewResourceData(t, r, raw)
	d.MarkNewResource()
	if err := r.Create(d, client); err != nil {
		t.Fatalf("prepaid create should succeed, got %v", err)
	}
	if d.Id() != polardbxFixtureInstanceId {
		t.Fatalf("create should set the instance id, got %q", d.Id())
	}
	creates := cloud.captured("CreateDBInstance")
	if len(creates) != 1 {
		t.Fatalf("expected one CreateDBInstance call, got %d", len(creates))
	}
	q := creates[0]
	if got := q.Get("PayType"); got != "PREPAY" {
		t.Errorf("PayType=%q, want PREPAY", got)
	}
	if got := q.Get("Period"); got != "Month" {
		t.Errorf("Period=%q, want Month", got)
	}
	if got := q.Get("UsedTime"); got != "1" {
		t.Errorf("UsedTime=%q, want 1", got)
	}
	if got := q.Get("AutoRenew"); got != "false" {
		t.Errorf("AutoRenew=%q, want false", got)
	}
	if got := d.Get("pay_type").(string); got != "PREPAY" {
		t.Errorf("read should normalize the prepaid pay_type, got %q", got)
	}
	if got := d.Get("expire_date").(string); got == "" {
		t.Error("read should expose the prepaid expire_date")
	}
}

func TestUnitDrdsPolardbxInstancePostpayCreateRequestDefault(t *testing.T) {
	// Without pay_type the create stays POSTPAY and sends no subscription
	// billing parameters, keeping the pre-existing behavior.
	cloud, client := newPolardbxRefundFixture(t)
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig(""))
	d.MarkNewResource()
	if err := r.Create(d, client); err != nil {
		t.Fatalf("postpaid create should succeed, got %v", err)
	}
	creates := cloud.captured("CreateDBInstance")
	if len(creates) != 1 {
		t.Fatalf("expected one CreateDBInstance call, got %d", len(creates))
	}
	q := creates[0]
	if got := q.Get("PayType"); got != "POSTPAY" {
		t.Errorf("PayType=%q, want the POSTPAY default", got)
	}
	for _, param := range []string{"Period", "UsedTime", "AutoRenew"} {
		if got := q.Get(param); got != "" {
			t.Errorf("%s=%q, want it unset for a postpaid create", param, got)
		}
	}
	if got := d.Get("pay_type").(string); got != "POSTPAY" {
		t.Errorf("pay_type=%q, want the POSTPAY default", got)
	}
	if got := d.Get("expire_date").(string); got != "" {
		t.Errorf("expire_date=%q, want empty for a postpaid instance", got)
	}
}

func TestUnitDrdsPolardbxInstancePrepayCreateRequiresPeriodAndUsedTime(t *testing.T) {
	// A PREPAY configuration without period or used_time is rejected in the
	// plan (Diff) phase, before a replacement destroys the old instance, and
	// Create keeps the same check as a defense for callers that bypass the
	// plan.
	r := polardbx.ResourceDrdsPolardbxInstance()
	for field := range map[string]struct{}{"period": {}, "used_time": {}} {
		t.Run(field, func(t *testing.T) {
			raw := polardbxRefundFixtureRawConfig("PREPAY")
			delete(raw, "period")
			delete(raw, "used_time")
			if field == "period" {
				raw["used_time"] = 1
			} else {
				raw["period"] = "Month"
			}
			_, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(raw), nil)
			if err == nil {
				t.Fatalf("the plan should reject a prepaid configuration without %s", field)
			}
			if !strings.Contains(err.Error(), field) {
				t.Errorf("error should mention %q, got %v", field, err)
			}
		})
	}
	for field := range map[string]struct{}{"period": {}, "used_time": {}} {
		t.Run("create-"+field, func(t *testing.T) {
			cloud, client := newPolardbxRefundFixture(t)
			raw := polardbxRefundFixtureRawConfig("PREPAY")
			d := polardbxRefundFixtureNewResourceData(t, r, raw)
			d.MarkNewResource()
			if err := d.Set(field, map[bool]interface{}{true: "", false: 0}[field == "period"]); err != nil {
				t.Fatalf("failed to clear %s: %s", field, err)
			}
			err := r.Create(d, client)
			if err == nil {
				t.Fatalf("create should fail without %s", field)
			}
			if !strings.Contains(err.Error(), field) {
				t.Errorf("error should mention %q, got %v", field, err)
			}
			if len(cloud.captured("CreateDBInstance")) != 0 {
				t.Error("no API call should be issued when the billing parameters are invalid")
			}
		})
	}
}

func TestUnitDrdsPolardbxInstancePostpayRejectsPrepayBilling(t *testing.T) {
	// period/used_time are prepaid-only billing parameters: a postpaid plan
	// (pay_type POSTPAY, or the POSTPAY default when the configuration omits
	// pay_type) must reject them instead of silently dropping values the user
	// believes are in effect.
	r := polardbx.ResourceDrdsPolardbxInstance()
	for field := range map[string]struct{}{"period": {}, "used_time": {}} {
		t.Run(field, func(t *testing.T) {
			raw := polardbxRefundFixtureRawConfig("POSTPAY")
			if field == "period" {
				raw["period"] = "Month"
			} else {
				raw["used_time"] = 1
			}
			_, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(raw), nil)
			if err == nil {
				t.Fatalf("the plan should reject a postpaid configuration with %s", field)
			}
			if !strings.Contains(err.Error(), field) {
				t.Errorf("error should mention %q, got %v", field, err)
			}
		})
	}
	// The same rejection applies when the configuration omits pay_type and
	// the create would apply the POSTPAY default.
	t.Run("default-pay-type", func(t *testing.T) {
		raw := polardbxRefundFixtureRawConfig("")
		raw["used_time"] = 1
		_, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(raw), nil)
		if err == nil {
			t.Fatal("the plan should reject subscription parameters when pay_type defaults to POSTPAY")
		}
		if !strings.Contains(err.Error(), "used_time") {
			t.Errorf("error should mention used_time, got %v", err)
		}
	})
	// Replacing a postpaid instance while adding subscription parameters is
	// rejected too: the pay_type falls back to the prior POSTPAY value, so
	// the create would silently drop them.
	t.Run("postpay-replacement", func(t *testing.T) {
		state := &terraform.InstanceState{
			ID: polardbxFixtureInstanceId,
			Attributes: map[string]string{
				"id":            polardbxFixtureInstanceId,
				"pay_type":      "POSTPAY",
				"cn_class":      "polarx.x4.medium.2e",
				"cn_node_count": "2",
				"dn_class":      "mysql.n4.medium.25",
				"dn_node_count": "2",
				"primary_zone":  "cn-hangzhou-f",
				"topology_type": "1azone",
				"vpc_id":        "vpc-fixture",
				"vswitch_id":    "vsw-fixture",
			},
		}
		raw := polardbxRefundFixtureRawConfig("")
		raw["period"] = "Month"
		_, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil)
		if err == nil {
			t.Fatal("replacing a postpaid instance with period set should be rejected in the plan")
		}
		if !strings.Contains(err.Error(), "period") {
			t.Errorf("error should mention period, got %v", err)
		}
	})
	// Create keeps the same check as a defense for callers that bypass the
	// plan, including the POSTPAY default for an unset pay_type.
	for field := range map[string]struct{}{"period": {}, "used_time": {}} {
		t.Run("create-"+field, func(t *testing.T) {
			cloud, client := newPolardbxRefundFixture(t)
			raw := polardbxRefundFixtureRawConfig("PREPAY")
			d := polardbxRefundFixtureNewResourceData(t, r, raw)
			d.MarkNewResource()
			if err := d.Set("pay_type", "POSTPAY"); err != nil {
				t.Fatalf("failed to switch pay_type: %s", err)
			}
			if field == "period" {
				if err := d.Set("used_time", 0); err != nil {
					t.Fatalf("failed to clear used_time: %s", err)
				}
			} else {
				if err := d.Set("period", ""); err != nil {
					t.Fatalf("failed to clear period: %s", err)
				}
			}
			err := r.Create(d, client)
			if err == nil {
				t.Fatalf("create should reject %s for a postpaid instance", field)
			}
			if !strings.Contains(err.Error(), field) {
				t.Errorf("error should mention %q, got %v", field, err)
			}
			if len(cloud.captured("CreateDBInstance")) != 0 {
				t.Error("no API call should be issued when the billing parameters are invalid")
			}
		})
	}
	t.Run("create-default-pay-type", func(t *testing.T) {
		cloud, client := newPolardbxRefundFixture(t)
		raw := polardbxRefundFixtureRawConfig("PREPAY")
		d := polardbxRefundFixtureNewResourceData(t, r, raw)
		d.MarkNewResource()
		if err := d.Set("pay_type", ""); err != nil {
			t.Fatalf("failed to clear pay_type: %s", err)
		}
		err := r.Create(d, client)
		if err == nil {
			t.Fatal("create should reject subscription parameters when pay_type defaults to POSTPAY")
		}
		if !strings.Contains(err.Error(), "period") {
			t.Errorf("error should mention period, got %v", err)
		}
		if len(cloud.captured("CreateDBInstance")) != 0 {
			t.Error("no API call should be issued when the billing parameters are invalid")
		}
	})
}

func TestUnitDrdsPolardbxInstancePrepayDeleteRefund(t *testing.T) {
	// A PREPAY destroy refunds through BssOpenApi RefundInstance with
	// ProductCode=drds, ProductType read from the Describe CommodityCode and
	// ImmediatelyRelease=1, then confirms the release; the postpaid
	// DeleteDBInstance is not called.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payType = "Prepaid"
	cloud.commodityCode = polardbxFixtureCommodityCode
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
	d.SetId(polardbxFixtureInstanceId)
	if err := r.Delete(d, client); err != nil {
		t.Fatalf("prepaid delete should refund via RefundInstance, got %v", err)
	}
	refunds := cloud.capturedRefund()
	if len(refunds) != 1 {
		t.Fatalf("expected one RefundInstance call, got %d", len(refunds))
	}
	q := refunds[0]
	if got := q.Get("ProductCode"); got != "drds" {
		t.Errorf("ProductCode=%q, want drds", got)
	}
	if got := q.Get("ImmediatelyRelease"); got != "1" {
		t.Errorf("ImmediatelyRelease=%q, want 1", got)
	}
	if got := q.Get("ProductType"); got != polardbxFixtureCommodityCode {
		t.Errorf("ProductType=%q, want the Describe commodityCode", got)
	}
	if got := q.Get("InstanceId"); got != polardbxFixtureInstanceId {
		t.Errorf("InstanceId=%q, want %q", got, polardbxFixtureInstanceId)
	}
	if q.Get("ClientToken") == "" {
		t.Error("ClientToken should be set for idempotent refund")
	}
	if !cloud.released {
		t.Error("the instance should be released after a successful refund")
	}
	if len(cloud.captured("DeleteDBInstance")) != 0 {
		t.Error("prepaid delete must not call the postpaid DeleteDBInstance")
	}
}

func TestUnitDrdsPolardbxInstancePrepayRefundIdempotent(t *testing.T) {
	for _, code := range []string{"ResourceNotExists", "ExistRefundingOrderError"} {
		t.Run(code, func(t *testing.T) {
			// An already-absent or already-refunding order is treated as a
			// successful delete so a repeated terraform destroy is idempotent.
			cloud, client := newPolardbxRefundFixture(t)
			cloud.payType = "Prepaid"
			cloud.commodityCode = polardbxFixtureCommodityCode
			cloud.refundErrorCode = code
			r := polardbx.ResourceDrdsPolardbxInstance()
			d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
			d.SetId(polardbxFixtureInstanceId)
			if err := r.Delete(d, client); err != nil {
				t.Fatalf("idempotent refund code %s should succeed, got %v", code, err)
			}
			if len(cloud.capturedRefund()) != 1 {
				t.Fatalf("expected one RefundInstance call, got %d", len(cloud.capturedRefund()))
			}
			if !cloud.released {
				t.Errorf("the instance should be released after idempotent refund %s", code)
			}
		})
	}
}

func TestUnitDrdsPolardbxInstancePrepayRefundInternalErrorRetries(t *testing.T) {
	// A transient BssOpenApi InternalError is retried within the delete
	// budget instead of failing the refund; the second attempt succeeds and
	// releases the instance.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payType = "Prepaid"
	cloud.commodityCode = polardbxFixtureCommodityCode
	cloud.refundErrorCode = "InternalError"
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
	d.SetId(polardbxFixtureInstanceId)
	if err := r.Delete(d, client); err != nil {
		t.Fatalf("transient InternalError should retry to a successful refund, got %v", err)
	}
	if refunds := cloud.capturedRefund(); len(refunds) != 2 {
		t.Fatalf("expected the transient InternalError to trigger a retry, got %d refund calls", len(refunds))
	}
	if !cloud.released {
		t.Error("the instance should be released after the retried refund succeeds")
	}
}

func TestUnitDrdsPolardbxInstancePrepayRefundTransientContractErrorRetries(t *testing.T) {
	for _, code := range []string{"SystemBusyError", "ResourceStatusError"} {
		t.Run(code, func(t *testing.T) {
			// The RefundInstance contract-declared transient 400 codes are
			// retried within the delete budget instead of failing the
			// refund; the second attempt succeeds and releases the instance.
			cloud, client := newPolardbxRefundFixture(t)
			cloud.payType = "Prepaid"
			cloud.commodityCode = polardbxFixtureCommodityCode
			cloud.refundErrorCode = code
			r := polardbx.ResourceDrdsPolardbxInstance()
			d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
			d.SetId(polardbxFixtureInstanceId)
			if err := r.Delete(d, client); err != nil {
				t.Fatalf("transient %s should retry to a successful refund, got %v", code, err)
			}
			if refunds := cloud.capturedRefund(); len(refunds) != 2 {
				t.Fatalf("expected the transient %s to trigger a retry, got %d refund calls", code, len(refunds))
			}
			if !cloud.released {
				t.Errorf("the instance should be released after the retried refund for %s succeeds", code)
			}
		})
	}
}

func TestUnitDrdsPolardbxInstancePrepayRefundFailureRetainsState(t *testing.T) {
	// A refund failure retains the Terraform state so a subsequent destroy
	// can retry the refund; the instance is not released and no postpaid
	// DeleteDBInstance is issued (the F-18 class of defect).
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payType = "Prepaid"
	cloud.commodityCode = polardbxFixtureCommodityCode
	cloud.refundErrorCode = "CommodityNotSupported"
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
	d.SetId(polardbxFixtureInstanceId)
	if err := r.Delete(d, client); err == nil {
		t.Fatal("refund failure should retain the Terraform state")
	}
	if cloud.released {
		t.Fatal("a failed refund must not release the instance")
	}
	if d.Id() != polardbxFixtureInstanceId {
		t.Fatalf("state identity should be retained, got %q", d.Id())
	}
	if refunds := cloud.capturedRefund(); len(refunds) != 1 {
		t.Fatalf("expected one RefundInstance attempt, got %d", len(refunds))
	}
	if len(cloud.captured("DeleteDBInstance")) != 0 {
		t.Fatal("a failed refund must not fall through to the postpaid DeleteDBInstance")
	}
}

func TestUnitDrdsPolardbxInstancePrepayMissingCommodityCodeRetainsState(t *testing.T) {
	// A prepaid instance whose Describe does not carry a CommodityCode has
	// no refundable billing identity: the destroy errors, retains the state
	// and issues no refund.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payType = "Prepaid"
	cloud.commodityCode = ""
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
	d.SetId(polardbxFixtureInstanceId)
	err := r.Delete(d, client)
	if err == nil {
		t.Fatal("a prepaid destroy without CommodityCode should fail")
	}
	if !strings.Contains(err.Error(), "CommodityCode") {
		t.Errorf("error should mention CommodityCode, got %v", err)
	}
	if d.Id() != polardbxFixtureInstanceId {
		t.Fatalf("state identity should be retained, got %q", d.Id())
	}
	if len(cloud.capturedRefund()) != 0 {
		t.Fatal("no refund should be attempted without a billing identity")
	}
	if len(cloud.captured("DeleteDBInstance")) != 0 {
		t.Fatal("no postpaid delete should be attempted without a billing identity")
	}
}

func TestUnitDrdsPolardbxInstancePrepayNullCommodityCodeRetainsState(t *testing.T) {
	// A prepaid instance whose Describe carries a JSON null CommodityCode has
	// no refundable billing identity: the destroy errors, retains the state
	// and issues no refund, instead of materializing the nil into a "<nil>"
	// ProductType.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payType = "Prepaid"
	cloud.commodityCodeNull = true
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
	d.SetId(polardbxFixtureInstanceId)
	err := r.Delete(d, client)
	if err == nil {
		t.Fatal("a prepaid destroy with a null CommodityCode should fail")
	}
	if !strings.Contains(err.Error(), "CommodityCode") {
		t.Errorf("error should mention CommodityCode, got %v", err)
	}
	if d.Id() != polardbxFixtureInstanceId {
		t.Fatalf("state identity should be retained, got %q", d.Id())
	}
	if len(cloud.capturedRefund()) != 0 {
		t.Fatal("no refund should be attempted without a billing identity")
	}
	if len(cloud.captured("DeleteDBInstance")) != 0 {
		t.Fatal("no postpaid delete should be attempted without a billing identity")
	}
}

func TestUnitDrdsPolardbxInstanceNullPayTypeReadKeepsConfiguredValue(t *testing.T) {
	// A Describe response whose PayType is a JSON null must not materialize
	// "<nil>" into the state: the read guard keeps the configured pay_type so
	// the next plan does not show a spurious ForceNew diff.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payTypeNull = true
	r := polardbx.ResourceDrdsPolardbxInstance()
	raw := polardbxRefundFixtureRawConfig("PREPAY")
	raw["period"] = "Month"
	raw["used_time"] = 1
	d := polardbxRefundFixtureNewResourceData(t, r, raw)
	d.SetId(polardbxFixtureInstanceId)
	if err := r.Read(d, client); err != nil {
		t.Fatalf("read with a null PayType should succeed, got %v", err)
	}
	if got := d.Get("pay_type").(string); got != "PREPAY" {
		t.Errorf("pay_type=%q, want the configured PREPAY kept instead of a materialized nil", got)
	}
}

func TestUnitDrdsPolardbxInstanceLocalSsdStorageTypeNormalized(t *testing.T) {
	// DescribeDBInstanceAttribute reports the legacy "local_ssd" for local
	// disk instances created without an explicit StorageType, while the
	// schema only accepts custom_local_ssd and cloud_auto: the Read
	// normalization maps it so imported state passes schema validation and
	// does not drift against a configured custom_local_ssd.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.storageType = "local_ssd"
	r := polardbx.ResourceDrdsPolardbxInstance()
	raw := polardbxRefundFixtureRawConfig("POSTPAY")
	d := polardbxRefundFixtureNewResourceData(t, r, raw)
	d.SetId(polardbxFixtureInstanceId)
	if err := r.Read(d, client); err != nil {
		t.Fatalf("read with a local_ssd StorageType should succeed, got %v", err)
	}
	if got := d.Get("storage_type").(string); got != "custom_local_ssd" {
		t.Errorf("storage_type=%q, want the normalized custom_local_ssd", got)
	}
}

func TestUnitDrdsPolardbxInstanceNullPayTypeDeleteRetainsState(t *testing.T) {
	// A destroy whose Describe carries a JSON null PayType has no billing
	// identity: the destroy errors mentioning the PayType, retains the state
	// and issues neither a refund nor a postpaid DeleteDBInstance, instead of
	// silently sending the instance down the postpaid release path.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payTypeNull = true
	r := polardbx.ResourceDrdsPolardbxInstance()
	raw := polardbxRefundFixtureRawConfig("PREPAY")
	raw["period"] = "Month"
	raw["used_time"] = 1
	d := polardbxRefundFixtureNewResourceData(t, r, raw)
	d.SetId(polardbxFixtureInstanceId)
	err := r.Delete(d, client)
	if err == nil {
		t.Fatal("a destroy with a null PayType should fail")
	}
	if !strings.Contains(err.Error(), "PayType") {
		t.Errorf("error should mention PayType, got %v", err)
	}
	if d.Id() != polardbxFixtureInstanceId {
		t.Fatalf("state identity should be retained, got %q", d.Id())
	}
	if len(cloud.capturedRefund()) != 0 {
		t.Fatal("no refund should be attempted without a billing identity")
	}
	if len(cloud.captured("DeleteDBInstance")) != 0 {
		t.Fatal("no postpaid delete should be attempted without a billing identity")
	}
}

func TestUnitDrdsPolardbxInstanceDeletePostpaid(t *testing.T) {
	// A postpaid destroy keeps using the polardbx DeleteDBInstance; the
	// RefundInstance path is not taken.
	cloud, client := newPolardbxRefundFixture(t)
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig(""))
	d.SetId(polardbxFixtureInstanceId)
	if err := r.Delete(d, client); err != nil {
		t.Fatalf("postpaid delete should release via DeleteDBInstance, got %v", err)
	}
	if deletes := cloud.captured("DeleteDBInstance"); len(deletes) != 1 {
		t.Fatalf("postpaid delete must call DeleteDBInstance, got %d calls", len(deletes))
	}
	if refunds := cloud.capturedRefund(); len(refunds) != 0 {
		t.Fatalf("postpaid delete must not call RefundInstance, got %d calls", len(refunds))
	}
	if !cloud.released {
		t.Error("the instance should be released after DeleteDBInstance")
	}
}

func TestUnitDrdsPolardbxInstanceDeleteAlreadyReleased(t *testing.T) {
	// Destroying an instance that no longer exists succeeds without any
	// write call.
	cloud, client := newPolardbxRefundFixture(t)
	cloud.released = true
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig(""))
	d.SetId(polardbxFixtureInstanceId)
	if err := r.Delete(d, client); err != nil {
		t.Fatalf("deleting an already-released instance should succeed, got %v", err)
	}
	if len(cloud.captured("DeleteDBInstance")) != 0 {
		t.Error("an already-released instance must not be deleted again")
	}
	if len(cloud.capturedRefund()) != 0 {
		t.Error("an already-released instance must not be refunded")
	}
}

func TestUnitDrdsPolardbxInstancePrepayYearUsedTimePlanValidation(t *testing.T) {
	// A Year subscription longer than three years is rejected in the plan
	// phase, matching the CreateDBInstance contract for the Year period.
	r := polardbx.ResourceDrdsPolardbxInstance()
	raw := polardbxRefundFixtureRawConfig("PREPAY")
	raw["period"] = "Year"
	raw["used_time"] = 4
	_, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(raw), nil)
	if err == nil {
		t.Fatal("the plan should reject a Year subscription longer than 3 years")
	}
	if !strings.Contains(err.Error(), "used_time") {
		t.Errorf("error should mention used_time, got %v", err)
	}
}

func TestUnitDrdsPolardbxInstanceImportedPrepayWithoutPayTypeKeepsInstance(t *testing.T) {
	// pay_type is Optional+Computed: for an imported prepaid instance whose
	// configuration omits pay_type, the plan reads the value back from the
	// state instead of planning a POSTPAY value that would force a
	// refund-and-recreate replacement. The subscription duration is not
	// reported by DescribeDBInstanceAttribute, so a freshly imported prepaid
	// instance carries no period/used_time in its state either.
	r := polardbx.ResourceDrdsPolardbxInstance()
	state := &terraform.InstanceState{
		ID: polardbxFixtureInstanceId,
		Attributes: map[string]string{
			"id":            polardbxFixtureInstanceId,
			"pay_type":      "PREPAY",
			"auto_renew":    "false",
			"cn_class":      "polarx.x4.medium.2e",
			"cn_node_count": "2",
			"dn_class":      "mysql.n4.medium.25",
			"dn_node_count": "2",
			"primary_zone":  "cn-hangzhou-f",
			"topology_type": "1azone",
			"vpc_id":        "vpc-fixture",
			"vswitch_id":    "vsw-fixture",
		},
	}
	// The configuration omits pay_type, the subscription parameters and
	// auto_renew (a manual-renewal imported instance), so nothing drifts.
	raw := polardbxRefundFixtureRawConfig("")
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil)
	if err != nil {
		t.Fatalf("an imported prepaid instance without billing attributes should plan cleanly, got %v", err)
	}
	// A no-change plan is reported as a nil diff with a nil error in SDK v2,
	// which is the cleanest form of "no replacement": only a non-nil diff
	// carries attributes worth asserting against.
	if diff != nil {
		if diff.RequiresNew() {
			t.Fatalf("an unchanged imported instance must not plan a replacement, got %v", diff.Attributes)
		}
		if attr, ok := diff.Attributes["pay_type"]; ok && attr != nil && attr.RequiresNew {
			t.Fatalf("pay_type must not force a replacement when the configuration omits it, got %+v", attr)
		}
	}

	// Dropping period/used_time from the configuration while the state still
	// records them plans a replacement without the subscription parameters,
	// which the plan-phase validation must reject instead of refunding the
	// instance and failing the prepaid create.
	dropped := &terraform.InstanceState{
		ID: polardbxFixtureInstanceId,
		Attributes: map[string]string{
			"id":            polardbxFixtureInstanceId,
			"pay_type":      "PREPAY",
			"period":        "Month",
			"used_time":     "1",
			"auto_renew":    "true",
			"cn_class":      "polarx.x4.medium.2e",
			"cn_node_count": "2",
			"dn_class":      "mysql.n4.medium.25",
			"dn_node_count": "2",
			"primary_zone":  "cn-hangzhou-f",
			"topology_type": "1azone",
			"vpc_id":        "vpc-fixture",
			"vswitch_id":    "vsw-fixture",
		},
	}
	_, err = r.Diff(context.Background(), dropped, terraform.NewResourceConfigRaw(raw), nil)
	if err == nil {
		t.Fatalf("dropping the subscription parameters from a prepaid configuration should fail the plan, got no error")
	}
}

func TestUnitDrdsPolardbxInstanceImportedPrepayForceNewChangeRequiresBilling(t *testing.T) {
	// Replacing a prepaid instance destroys the old one through a refund:
	// when another ForceNew attribute changes and the configuration omits the
	// subscription parameters, the plan rejects the change instead of
	// destroying the old instance and failing the prepaid create.
	r := polardbx.ResourceDrdsPolardbxInstance()
	state := &terraform.InstanceState{
		ID: polardbxFixtureInstanceId,
		Attributes: map[string]string{
			"id":            polardbxFixtureInstanceId,
			"pay_type":      "PREPAY",
			"period":        "Month",
			"used_time":     "1",
			"auto_renew":    "true",
			"cn_class":      "polarx.x4.medium.2e",
			"cn_node_count": "2",
			"dn_class":      "mysql.n4.medium.25",
			"dn_node_count": "2",
			"primary_zone":  "cn-hangzhou-f",
			"topology_type": "1azone",
			"vpc_id":        "vpc-fixture",
			"vswitch_id":    "vsw-fixture",
		},
	}
	raw := polardbxRefundFixtureRawConfig("")
	raw["vswitch_id"] = "vsw-fixture-2"
	_, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil)
	if err == nil {
		t.Fatal("replacing an imported prepaid instance without period should be rejected in the plan")
	}
	if !strings.Contains(err.Error(), "period") {
		t.Errorf("error should mention period, got %v", err)
	}
}

func TestUnitDrdsPolardbxInstancePrepayCreateAutoRenewDefault(t *testing.T) {
	// CreateDBInstance defaults AutoRenew to true for a prepaid instance when
	// the parameter is omitted: the create sends that remote default
	// explicitly and persists it into the state, so the local view matches the
	// instance instead of silently diverging (and a later read keeps agreeing).
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payType = "Prepaid"
	cloud.commodityCode = polardbxFixtureCommodityCode
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
	d.MarkNewResource()
	if err := r.Create(d, client); err != nil {
		t.Fatalf("prepaid create without auto_renew should succeed, got %v", err)
	}
	creates := cloud.captured("CreateDBInstance")
	if len(creates) != 1 {
		t.Fatalf("expected one CreateDBInstance call, got %d", len(creates))
	}
	if got := creates[0].Get("AutoRenew"); got != "true" {
		t.Errorf("AutoRenew=%q, want the remote default true sent explicitly", got)
	}
	if got := d.Get("auto_renew").(bool); !got {
		t.Error("auto_renew should be persisted as true in the state")
	}
	// The billing view is not consulted during the create's read: billing
	// data can lag for a just-created instance.
	if len(cloud.captured("QueryAvailableInstances")) != 0 {
		t.Error("a new resource must not query the BSS billing view")
	}
}

func TestUnitDrdsPolardbxInstancePrepayReadBackfillsAutoRenew(t *testing.T) {
	// DescribeDBInstanceAttribute does not report the renewal status of a
	// prepaid instance: the Read backfills auto_renew from the BSS billing
	// view so imported instances and out-of-band renewal changes are reflected
	// in the state instead of silently planning a replacement.
	for _, tc := range []struct {
		name        string
		renewStatus string
		want        bool
	}{
		{name: "auto renewal", renewStatus: "AutoRenewal", want: true},
		{name: "manual renewal", renewStatus: "ManualRenewal", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cloud, client := newPolardbxRefundFixture(t)
			cloud.payType = "Prepaid"
			cloud.bssRenewStatus = tc.renewStatus
			r := polardbx.ResourceDrdsPolardbxInstance()
			// Configure the opposite value to prove the read backfill
			// overrides the stale local view.
			raw := polardbxRefundFixtureRawConfig("PREPAY")
			raw["auto_renew"] = !tc.want
			d := polardbxRefundFixtureNewResourceData(t, r, raw)
			d.SetId(polardbxFixtureInstanceId)
			if err := r.Read(d, client); err != nil {
				t.Fatalf("read should succeed, got %v", err)
			}
			if got := d.Get("auto_renew").(bool); got != tc.want {
				t.Errorf("auto_renew=%v, want the backfilled %v", got, tc.want)
			}
			if len(cloud.captured("QueryAvailableInstances")) != 1 {
				t.Fatalf("expected one QueryAvailableInstances call, got %d", len(cloud.captured("QueryAvailableInstances")))
			}
		})
	}
	t.Run("billing entry missing keeps the current value", func(t *testing.T) {
		// A billing entry for a different instance reports instance-not-found
		// without an international fallback: the read soft-skips and keeps the
		// current auto_renew instead of failing.
		cloud, client := newPolardbxRefundFixture(t)
		cloud.payType = "Prepaid"
		cloud.bssInstanceID = "pxc-other-instance"
		r := polardbx.ResourceDrdsPolardbxInstance()
		raw := polardbxRefundFixtureRawConfig("PREPAY")
		raw["auto_renew"] = true
		d := polardbxRefundFixtureNewResourceData(t, r, raw)
		d.SetId(polardbxFixtureInstanceId)
		if err := r.Read(d, client); err != nil {
			t.Fatalf("a missing billing entry should not fail the read, got %v", err)
		}
		if got := d.Get("auto_renew").(bool); !got {
			t.Error("auto_renew should keep the current value when the billing entry is missing")
		}
	})
	t.Run("postpaid instance skips the billing view", func(t *testing.T) {
		cloud, client := newPolardbxRefundFixture(t)
		r := polardbx.ResourceDrdsPolardbxInstance()
		d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("POSTPAY"))
		d.SetId(polardbxFixtureInstanceId)
		if err := r.Read(d, client); err != nil {
			t.Fatalf("read should succeed, got %v", err)
		}
		if len(cloud.captured("QueryAvailableInstances")) != 0 {
			t.Error("a postpaid instance must not query the BSS billing view")
		}
	})
	t.Run("new resource skips the billing view", func(t *testing.T) {
		cloud, client := newPolardbxRefundFixture(t)
		cloud.payType = "Prepaid"
		r := polardbx.ResourceDrdsPolardbxInstance()
		d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
		d.SetId(polardbxFixtureInstanceId)
		d.MarkNewResource()
		if err := r.Read(d, client); err != nil {
			t.Fatalf("read should succeed, got %v", err)
		}
		if len(cloud.captured("QueryAvailableInstances")) != 0 {
			t.Error("a new resource must not query the BSS billing view")
		}
	})
}

// polardbxUnknownPlanValue is the hcl2shim.UnknownVariableValue sentinel an
// unknown configuration value carries into the plan, letting raw-config
// fixtures exercise the CustomizeDiff handling of not-yet-known billing
// parameters.
const polardbxUnknownPlanValue = "74D93920-ED26-11E3-AC10-0800200C9A66"

func TestUnitDrdsPolardbxInstancePrepayRefundConflictRetainsState(t *testing.T) {
	// A RefundInstance ResourceNotExists error for an instance that still
	// exists is a terminal billing-row conflict, not an idempotent absence:
	// the destroy fails fast with the original refund error, retains the
	// state and never falls through to the postpaid delete, instead of
	// masking the conflict behind the release-wait timeout (F-15).
	cloud, client := newPolardbxRefundFixture(t)
	cloud.payType = "Prepaid"
	cloud.commodityCode = polardbxFixtureCommodityCode
	cloud.refundErrorCode = "ResourceNotExists"
	cloud.refundNotExistsKeepsInstance = true
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxRefundFixtureNewResourceData(t, r, polardbxRefundFixtureRawConfig("PREPAY"))
	d.SetId(polardbxFixtureInstanceId)
	err := r.Delete(d, client)
	if err == nil {
		t.Fatal("a ResourceNotExists refund for a live instance must fail the destroy")
	}
	if !strings.Contains(err.Error(), "ResourceNotExists") {
		t.Errorf("error should mention ResourceNotExists, got %v", err)
	}
	if !strings.Contains(err.Error(), "billing record") {
		t.Errorf("error should explain the billing record conflict, got %v", err)
	}
	if cloud.released {
		t.Fatal("a conflicted refund must not release the instance")
	}
	if d.Id() != polardbxFixtureInstanceId {
		t.Fatalf("state identity should be retained, got %q", d.Id())
	}
	if refunds := cloud.capturedRefund(); len(refunds) != 1 {
		t.Fatalf("expected one RefundInstance attempt, got %d", len(refunds))
	}
	// The delete describes the billing identity once and the disambiguation
	// describes the instance again; at least two Describe calls prove the
	// existence check actually ran.
	if describes := cloud.captured("DescribeDBInstanceAttribute"); len(describes) < 2 {
		t.Fatalf("expected the ResourceNotExists disambiguation to describe the instance, got %d DescribeDBInstanceAttribute calls", len(describes))
	}
	if len(cloud.captured("DeleteDBInstance")) != 0 {
		t.Fatal("a conflicted refund must not fall through to the postpaid DeleteDBInstance")
	}
}

func TestUnitDrdsPolardbxInstancePrepayUnknownBillingValuesPlanCleanly(t *testing.T) {
	// period/used_time can still be unknown at plan time when they are driven
	// by a computed value: ResourceDiff.Get then reports the zero values,
	// which the prepaid plan validation must not mistake for a missing
	// configuration. The checks are skipped for unknown values and Create
	// validates the final values at apply time (F-10).
	r := polardbx.ResourceDrdsPolardbxInstance()
	t.Run("create", func(t *testing.T) {
		raw := polardbxRefundFixtureRawConfig("PREPAY")
		raw["period"] = polardbxUnknownPlanValue
		raw["used_time"] = polardbxUnknownPlanValue
		if _, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(raw), nil); err != nil {
			t.Fatalf("a prepaid plan with unknown period/used_time should not be rejected, got %v", err)
		}
	})
	t.Run("replacement", func(t *testing.T) {
		state := &terraform.InstanceState{
			ID: polardbxFixtureInstanceId,
			Attributes: map[string]string{
				"id":            polardbxFixtureInstanceId,
				"pay_type":      "PREPAY",
				"period":        "Month",
				"used_time":     "1",
				"auto_renew":    "true",
				"cn_class":      "polarx.x4.medium.2e",
				"cn_node_count": "2",
				"dn_class":      "mysql.n4.medium.25",
				"dn_node_count": "2",
				"primary_zone":  "cn-hangzhou-f",
				"topology_type": "1azone",
				"vpc_id":        "vpc-fixture",
				"vswitch_id":    "vsw-fixture",
			},
		}
		raw := polardbxRefundFixtureRawConfig("PREPAY")
		raw["period"] = polardbxUnknownPlanValue
		raw["used_time"] = polardbxUnknownPlanValue
		raw["vswitch_id"] = "vsw-fixture-2"
		if _, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil); err != nil {
			t.Fatalf("a replacement with unknown period/used_time should not be rejected, got %v", err)
		}
	})
}

func TestUnitDrdsPolardbxInstanceImportedPrepayAutoRenewNoDrift(t *testing.T) {
	// auto_renew is Optional+Computed like pay_type: the remote default and
	// the BSS renewal status are maintained server-side, so a configuration
	// that omits auto_renew must keep the state value instead of planning a
	// false that would ForceNew a refund-and-replacement of the prepaid
	// instance on every plan (F-01).
	r := polardbx.ResourceDrdsPolardbxInstance()
	state := &terraform.InstanceState{
		ID: polardbxFixtureInstanceId,
		Attributes: map[string]string{
			"id":            polardbxFixtureInstanceId,
			"pay_type":      "PREPAY",
			"period":        "Month",
			"used_time":     "1",
			"auto_renew":    "true",
			"cn_class":      "polarx.x4.medium.2e",
			"cn_node_count": "2",
			"dn_class":      "mysql.n4.medium.25",
			"dn_node_count": "2",
			"primary_zone":  "cn-hangzhou-f",
			"topology_type": "1azone",
			"vpc_id":        "vpc-fixture",
			"vswitch_id":    "vsw-fixture",
		},
	}
	// The configuration omits only auto_renew: the plan must stay clean.
	raw := polardbxRefundFixtureRawConfig("PREPAY")
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil)
	if err != nil {
		t.Fatalf("an imported prepaid instance whose configuration omits auto_renew should plan cleanly, got %v", err)
	}
	if diff != nil {
		if diff.RequiresNew() {
			t.Fatalf("omitting auto_renew must not plan a replacement, got %v", diff.Attributes)
		}
		if attr, ok := diff.Attributes["auto_renew"]; ok && attr != nil && (attr.RequiresNew || attr.Old != attr.New) {
			t.Fatalf("auto_renew must not drift when the configuration omits it, got %+v", attr)
		}
	}
}

func TestUnitDrdsPolardbxInstancePrepayReadBillingBackfillResilience(t *testing.T) {
	// The BSS billing view is a separate service that can fail transiently:
	// a transient SystemBusyError is retried within the backfill budget and
	// the renewal status still lands in the state, while a durable
	// non-transient error surfaces after a single attempt and the Read
	// soft-skips, keeping the current auto_renew (F-08).
	t.Run("transient billing error is retried", func(t *testing.T) {
		cloud, client := newPolardbxRefundFixture(t)
		cloud.payType = "Prepaid"
		cloud.bssQueryErrorCode = "SystemBusyError"
		cloud.bssRenewStatus = "ManualRenewal"
		r := polardbx.ResourceDrdsPolardbxInstance()
		raw := polardbxRefundFixtureRawConfig("PREPAY")
		raw["auto_renew"] = true
		d := polardbxRefundFixtureNewResourceData(t, r, raw)
		d.SetId(polardbxFixtureInstanceId)
		if err := r.Read(d, client); err != nil {
			t.Fatalf("read should succeed past a transient billing error, got %v", err)
		}
		if got := d.Get("auto_renew").(bool); got {
			t.Error("auto_renew should be backfilled to false from ManualRenewal after the retry")
		}
		if n := cloud.bssQueryRequestCount(); n != 2 {
			t.Fatalf("expected the transient billing error to trigger one retry, got %d billing queries", n)
		}
	})
	t.Run("durable billing error keeps the current value", func(t *testing.T) {
		cloud, client := newPolardbxRefundFixture(t)
		cloud.payType = "Prepaid"
		cloud.bssQueryPersistentErrorCode = "NotAuthorized"
		r := polardbx.ResourceDrdsPolardbxInstance()
		raw := polardbxRefundFixtureRawConfig("PREPAY")
		raw["auto_renew"] = true
		d := polardbxRefundFixtureNewResourceData(t, r, raw)
		d.SetId(polardbxFixtureInstanceId)
		if err := r.Read(d, client); err != nil {
			t.Fatalf("a durable billing error should not fail the read, got %v", err)
		}
		if got := d.Get("auto_renew").(bool); !got {
			t.Error("auto_renew should keep the current value when the billing view is durably unavailable")
		}
		if n := cloud.bssQueryRequestCount(); n != 1 {
			t.Fatalf("a non-transient billing error must not be retried, got %d billing queries", n)
		}
	})
}

func polardbxUpdateResourceData(t *testing.T, r *schema.Resource, priorRaw, newRaw map[string]interface{}) *schema.ResourceData {
	t.Helper()
	prior := schema.TestResourceDataRaw(t, r.Schema, priorRaw)
	prior.SetId(polardbxFixtureInstanceId)
	state := prior.State()
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(newRaw), nil)
	if err != nil {
		t.Fatalf("failed to build the update diff: %s", err)
	}
	d, err := schema.InternalMap(r.Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("failed to build the update resource data: %s", err)
	}
	return d
}

func polardbxScaleDownRawConfig(dnNodeCount int) map[string]interface{} {
	raw := polardbxRefundFixtureRawConfig("")
	raw["dn_node_count"] = dnNodeCount
	return raw
}

func polardbxScaleDownRequest(t *testing.T, priorRaw, nextRaw map[string]interface{}, failWrite bool) (url.Values, error, *polardbxRefundFixture, *schema.ResourceData) {
	t.Helper()
	cloud, client := newPolardbxRefundFixture(t)
	if failWrite {
		cloud.updateErrorCode = "InvalidParameter"
	}
	r := polardbx.ResourceDrdsPolardbxInstance()
	d := polardbxUpdateResourceData(t, r, priorRaw, nextRaw)
	err := r.Update(d, client)
	updates := cloud.captured("UpdatePolarDBXInstanceNode")
	var request url.Values
	if len(updates) > 0 {
		request = updates[0]
	}
	return request, err, cloud, d
}

func TestUnitDrdsPolardbxInstanceScaleUpSendsNoDeleteDnIds(t *testing.T) {
	next := polardbxScaleDownRawConfig(3)
	next["delete_dn_ids"] = []interface{}{"pxc-xdb-c"}
	next["storage_pool_name"] = "custom-pool"
	request, err, cloud, _ := polardbxScaleDownRequest(t, polardbxScaleDownRawConfig(2), next, true)
	if err == nil {
		t.Fatal("expected the injected terminal write error")
	}
	if request == nil {
		t.Fatal("expected one UpdatePolarDBXInstanceNode request")
	}
	if got := request.Get("DNNodeCount"); got != "3" {
		t.Errorf("DNNodeCount=%q, want 3", got)
	}
	if got := request.Get("DeleteDNIds"); got != "" {
		t.Errorf("a scale-up must not send DeleteDNIds, got %q", got)
	}
	if got := request.Get("StoragePoolName"); got != "" {
		t.Errorf("a scale-up must not send StoragePoolName, got %q", got)
	}
	if n := len(cloud.captured("UpdatePolarDBXInstanceNode")); n != 1 {
		t.Errorf("UpdatePolarDBXInstanceNode attempts = %d, want 1", n)
	}
}

func TestUnitDrdsPolardbxInstanceScaleDownExplicitDeleteDnIds(t *testing.T) {
	next := polardbxScaleDownRawConfig(2)
	next["delete_dn_ids"] = []interface{}{"pxc-xdb-c"}
	next["storage_pool_name"] = "custom-pool"
	request, err, cloud, _ := polardbxScaleDownRequest(t, polardbxScaleDownRawConfig(3), next, true)
	if err == nil {
		t.Fatal("expected the injected terminal write error")
	}
	if request == nil {
		t.Fatal("expected one UpdatePolarDBXInstanceNode request")
	}
	if got := request.Get("DeleteDNIds"); got != "pxc-xdb-c" {
		t.Errorf("DeleteDNIds=%q, want pxc-xdb-c", got)
	}
	if got := request.Get("StoragePoolName"); got != "custom-pool" {
		t.Errorf("StoragePoolName=%q, want custom-pool", got)
	}
	if got := request.Get("DNNodeCount"); got != "2" {
		t.Errorf("DNNodeCount=%q, want 2", got)
	}
	if n := len(cloud.captured("UpdatePolarDBXInstanceNode")); n != 1 {
		t.Errorf("UpdatePolarDBXInstanceNode attempts = %d, want 1", n)
	}
}

func TestUnitDrdsPolardbxInstanceScaleDownNormalizesExplicitDeleteDnIds(t *testing.T) {
	next := polardbxScaleDownRawConfig(2)
	next["delete_dn_ids"] = []interface{}{" pxc-xdb-b ", "pxc-xdb-a"}
	request, err, _, _ := polardbxScaleDownRequest(t, polardbxScaleDownRawConfig(4), next, true)
	if err == nil {
		t.Fatal("expected the injected terminal write error")
	}
	if request == nil {
		t.Fatal("expected one UpdatePolarDBXInstanceNode request")
	}
	if got := request.Get("DeleteDNIds"); got != "pxc-xdb-b,pxc-xdb-a" {
		t.Errorf("DeleteDNIds=%q, want trimmed configured order", got)
	}
}

func TestUnitDrdsPolardbxInstanceScaleDownOmittedDeleteDnIdsKeepsBaseRequest(t *testing.T) {
	request, err, cloud, _ := polardbxScaleDownRequest(t, polardbxScaleDownRawConfig(3), polardbxScaleDownRawConfig(2), true)
	if err == nil {
		t.Fatal("expected the injected terminal write error")
	}
	if request == nil {
		t.Fatal("expected one UpdatePolarDBXInstanceNode request")
	}
	if got := request.Get("DNNodeCount"); got != "2" {
		t.Errorf("DNNodeCount=%q, want 2", got)
	}
	if got := request.Get("DeleteDNIds"); got != "" {
		t.Errorf("omitting delete_dn_ids must preserve the base request, got DeleteDNIds=%q", got)
	}
	if got := request.Get("StoragePoolName"); got != "" {
		t.Errorf("omitting delete_dn_ids must not send StoragePoolName, got %q", got)
	}
	if n := len(cloud.captured("DescribeDBInstanceAttribute")); n != 0 {
		t.Errorf("omitting delete_dn_ids must not add a pre-write read guard, got %d calls", n)
	}
}

func TestUnitDrdsPolardbxInstanceScaleDownWithCnDecrease(t *testing.T) {
	prior := polardbxScaleDownRawConfig(3)
	prior["cn_node_count"] = 4
	next := polardbxScaleDownRawConfig(2)
	next["cn_node_count"] = 2
	next["delete_dn_ids"] = []interface{}{"pxc-xdb-c"}
	request, err, _, _ := polardbxScaleDownRequest(t, prior, next, true)
	if err == nil {
		t.Fatal("expected the injected terminal write error")
	}
	if request == nil {
		t.Fatal("expected one UpdatePolarDBXInstanceNode request")
	}
	if got := request.Get("CNNodeCount"); got != "2" {
		t.Errorf("CNNodeCount=%q, want 2", got)
	}
	if got := request.Get("DNNodeCount"); got != "2" {
		t.Errorf("DNNodeCount=%q, want 2", got)
	}
	if got := request.Get("DeleteDNIds"); got != "pxc-xdb-c" {
		t.Errorf("DeleteDNIds=%q, want pxc-xdb-c", got)
	}
}

func TestUnitDrdsPolardbxInstanceScaleDownDeleteDnIdsValidation(t *testing.T) {
	for _, test := range []struct {
		name         string
		priorDnCount int
		nextDnCount  int
		deleteDnIds  []interface{}
		wantError    string
	}{
		{
			name:         "count mismatch",
			priorDnCount: 3,
			nextDnCount:  2,
			deleteDnIds:  []interface{}{"pxc-xdb-a", "pxc-xdb-b"},
			wantError:    "delete_dn_ids must contain exactly 1 storage node ID",
		},
		{
			name:         "duplicate entries",
			priorDnCount: 4,
			nextDnCount:  2,
			deleteDnIds:  []interface{}{"pxc-xdb-a", "pxc-xdb-a"},
			wantError:    `duplicate "pxc-xdb-a"`,
		},
		{
			name:         "duplicate after trimming whitespace",
			priorDnCount: 4,
			nextDnCount:  2,
			deleteDnIds:  []interface{}{"pxc-xdb-a", " pxc-xdb-a "},
			wantError:    `duplicate "pxc-xdb-a"`,
		},
		{
			name:         "blank entry",
			priorDnCount: 3,
			nextDnCount:  2,
			deleteDnIds:  []interface{}{"   "},
			wantError:    "must not contain an empty storage node ID",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			next := polardbxScaleDownRawConfig(test.nextDnCount)
			next["delete_dn_ids"] = test.deleteDnIds
			request, err, cloud, d := polardbxScaleDownRequest(t, polardbxScaleDownRawConfig(test.priorDnCount), next, false)
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error must contain %q, got %v", test.wantError, err)
			}
			if request != nil {
				t.Fatal("no node update may be sent when delete_dn_ids is invalid")
			}
			if n := len(cloud.captured("DescribeDBInstanceAttribute")); n != 0 {
				t.Errorf("invalid delete_dn_ids must fail before any read or write, got %d Describe calls", n)
			}
			if d.Id() != polardbxFixtureInstanceId {
				t.Errorf("state identity must be retained, got %q", d.Id())
			}
		})
	}
}

func TestUnitDrdsPolardbxInstanceScaleDownExplicitListRejectionRetainsState(t *testing.T) {
	cloud, client := newPolardbxRefundFixture(t)
	cloud.updateErrorCode = "MalformedParameter.DeleteDnIds"
	next := polardbxScaleDownRawConfig(2)
	next["delete_dn_ids"] = []interface{}{"pxc-xdb-other-pool"}
	next["storage_pool_name"] = "pool-1"
	r := polardbx.ResourceDrdsPolardbxInstance()
	prior := schema.TestResourceDataRaw(t, r.Schema, polardbxScaleDownRawConfig(3))
	prior.SetId(polardbxFixtureInstanceId)
	state := prior.State()
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(next), nil)
	if err != nil {
		t.Fatalf("failed to build the update diff: %s", err)
	}
	if diff.Meta == nil {
		diff.Meta = map[string]interface{}{}
	}
	diff.Meta[schema.TimeoutKey] = map[string]interface{}{schema.TimeoutUpdate: 5 * time.Minute}
	newState, diags := r.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a service rejection of the explicit removal list must fail the apply")
	}
	messages := make([]string, 0, len(diags)*2)
	for _, diagnostic := range diags {
		messages = append(messages, diagnostic.Summary, diagnostic.Detail)
	}
	if combined := strings.Join(messages, " "); !strings.Contains(combined, "MalformedParameter.DeleteDnIds") {
		t.Fatalf("the service rejection must surface the original error, got %q", combined)
	}
	updates := cloud.captured("UpdatePolarDBXInstanceNode")
	if len(updates) != 1 {
		t.Fatalf("UpdatePolarDBXInstanceNode attempts = %d, want 1", len(updates))
	}
	if got := updates[0].Get("DeleteDNIds"); got != "pxc-xdb-other-pool" {
		t.Errorf("DeleteDNIds=%q, want pxc-xdb-other-pool", got)
	}
	if got := updates[0].Get("StoragePoolName"); got != "pool-1" {
		t.Errorf("StoragePoolName=%q, want pool-1", got)
	}
	if n := len(cloud.captured("DescribeDBInstanceAttribute")); n != 0 {
		t.Errorf("DescribeDBInstanceAttribute calls = %d, want 0 (failed write returns before read)", n)
	}
	if newState == nil || newState.ID != polardbxFixtureInstanceId {
		t.Fatalf("the failed apply must keep the state identity, got %v", newState)
	}
	if got := newState.Attributes["dn_node_count"]; got != "3" {
		t.Errorf("dn_node_count state = %q, want unchanged 3", got)
	}
}

func TestUnitDrdsPolardbxInstanceScaleDownRepeatedPlanNoDiff(t *testing.T) {
	cloud, client := newPolardbxRefundFixture(t)
	next := polardbxScaleDownRawConfig(2)
	next["description"] = "fixture"
	next["delete_dn_ids"] = []interface{}{"pxc-xdb-c"}
	next["storage_pool_name"] = "_default"
	r := polardbx.ResourceDrdsPolardbxInstance()
	priorRaw := polardbxScaleDownRawConfig(3)
	priorRaw["description"] = "fixture"
	prior := schema.TestResourceDataRaw(t, r.Schema, priorRaw)
	prior.SetId(polardbxFixtureInstanceId)
	state := prior.State()
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(next), nil)
	if err != nil {
		t.Fatalf("failed to build the update diff: %s", err)
	}
	if diff.Meta == nil {
		diff.Meta = map[string]interface{}{}
	}
	diff.Meta[schema.TimeoutKey] = map[string]interface{}{schema.TimeoutUpdate: 5 * time.Minute}
	newState, diags := r.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("scale-down update should succeed, got %v", diags)
	}
	if got := newState.Attributes["dn_node_count"]; got != "2" {
		t.Errorf("dn_node_count state = %q, want 2", got)
	}
	if got := newState.Attributes["delete_dn_ids.#"]; got != "1" {
		t.Errorf("delete_dn_ids count = %q, want 1", got)
	}
	if n := len(cloud.captured("UpdatePolarDBXInstanceNode")); n != 1 {
		t.Errorf("UpdatePolarDBXInstanceNode attempts = %d, want 1", n)
	}
	replan, err := r.Diff(context.Background(), newState, terraform.NewResourceConfigRaw(next), nil)
	if err != nil {
		t.Fatalf("repeated plan should succeed, got %v", err)
	}
	if replan != nil && !replan.Empty() {
		t.Fatalf("repeated plan for the applied configuration must have no diff, got %v", replan.Attributes)
	}
}

func polardbxAccStoragePool(instanceId, poolName string) ([]string, []string, error) {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	request := map[string]interface{}{
		"DBInstanceName": instanceId,
		"RegionId":       client.RegionId,
	}
	response, err := client.RpcPost("polardbx", "2020-02-02", "DescribeStoragePoolInfo", nil, request, false)
	if err != nil {
		return nil, nil, err
	}
	data, ok := response["Data"].(map[string]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("DescribeStoragePoolInfo response has no Data for %s", instanceId)
	}
	rawPools, ok := data["StoragePools"].([]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("DescribeStoragePoolInfo response has no StoragePools for %s", instanceId)
	}
	for _, raw := range rawPools {
		pool, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := pool["Name"].(string)
		if name != poolName {
			continue
		}
		ids := make([]string, 0)
		if rawIds, ok := pool["DnIdList"].([]interface{}); ok {
			for _, rawId := range rawIds {
				if id, ok := rawId.(string); ok && id != "" {
					ids = append(ids, id)
				}
			}
		}
		if len(ids) == 0 {
			if dnIdString, ok := pool["DnIdString"].(string); ok {
				for _, id := range strings.Split(dnIdString, ",") {
					if trimmed := strings.TrimSpace(id); trimmed != "" {
						ids = append(ids, trimmed)
					}
				}
			}
		}
		excluded := make(map[string]bool)
		if undeletable, ok := pool["UnDeletableDNId"].(string); ok && undeletable != "" {
			excluded[undeletable] = true
		}
		if rawIdles, ok := pool["IdleDNIdList"].([]interface{}); ok {
			for _, rawId := range rawIdles {
				if id, ok := rawId.(string); ok && id != "" {
					excluded[id] = true
				}
			}
		}
		removable := make([]string, 0, len(ids))
		for _, id := range ids {
			if !excluded[id] {
				removable = append(removable, id)
			}
		}
		return ids, removable, nil
	}
	return nil, nil, fmt.Errorf("storage pool %q was not reported for %s", poolName, instanceId)
}

func TestAccAliCloudDrdsPolardbxInstance_explicitDeleteDnIdsScaleDown(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap4504)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sdrdspolardbxexplicitdn%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence4504)
	var steps []resource.TestStep
	var selectedDeleteDnIds []string
	var poolNodeIdsBefore []string
	prepareExplicitDelete := func(s *testingterraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is missing from the state", resourceId)
		}
		all, removable, err := polardbxAccStoragePool(rs.Primary.ID, "_default")
		if err != nil {
			return err
		}
		if len(removable) < 2 {
			return fmt.Errorf("the _default storage pool reports %d removable node(s), want at least 2: %v", len(removable), removable)
		}
		poolNodeIdsBefore = all
		selectedDeleteDnIds = removable[:2]
		steps[4].Config = testAccConfig(map[string]interface{}{
			"dn_node_count":     "2",
			"delete_dn_ids":     selectedDeleteDnIds,
			"storage_pool_name": "_default",
		})
		return nil
	}
	checkExplicitDeleteResult := func(s *testingterraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is missing from the state", resourceId)
		}
		after, _, err := polardbxAccStoragePool(rs.Primary.ID, "_default")
		if err != nil {
			return err
		}
		remaining := make(map[string]bool, len(after))
		for _, id := range after {
			remaining[id] = true
		}
		for _, id := range selectedDeleteDnIds {
			if remaining[id] {
				return fmt.Errorf("the explicitly removed storage node %s is still reported in the _default pool: %v", id, after)
			}
		}
		if len(after) != len(poolNodeIdsBefore)-2 {
			return fmt.Errorf("the _default storage pool has %d node(s) after explicitly removing 2, want %d (before: %v, after: %v)", len(after), len(poolNodeIdsBefore)-2, poolNodeIdsBefore, after)
		}
		return nil
	}
	steps = []resource.TestStep{
		{
			Config: testAccConfig(map[string]interface{}{
				"topology_type":  "3azones",
				"vswitch_id":     "${data.alicloud_vswitches.default.ids.0}",
				"primary_zone":   "cn-hangzhou-h",
				"cn_node_count":  "2",
				"dn_class":       "mysql.n4.medium.25",
				"cn_class":       "polarx.x4.medium.2e",
				"dn_node_count":  "2",
				"secondary_zone": "cn-hangzhou-g",
				"tertiary_zone":  "cn-hangzhou-k",
				"vpc_id":         "${data.alicloud_vpcs.default.ids.0}",
			}),
			Check: resource.ComposeTestCheckFunc(
				testAccCheck(map[string]string{
					"topology_type":  "3azones",
					"vpc_id":         acctest.CHECKSET,
					"vswitch_id":     acctest.CHECKSET,
					"primary_zone":   "cn-hangzhou-h",
					"secondary_zone": "cn-hangzhou-g",
					"tertiary_zone":  "cn-hangzhou-k",
					"dn_node_count":  "2",
				}),
			),
		},
		{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			Config: testAccConfig(map[string]interface{}{
				"dn_node_count": "4",
			}),
			Check: resource.ComposeTestCheckFunc(
				testAccCheck(map[string]string{
					"dn_node_count": "4",
				}),
				prepareExplicitDelete,
			),
		},
		{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			Config: testAccConfig(map[string]interface{}{
				"dn_node_count":     "2",
				"delete_dn_ids":     []string{"pxc-xdb-pending-a", "pxc-xdb-pending-b"},
				"storage_pool_name": "_default",
			}),
			Check: resource.ComposeTestCheckFunc(
				testAccCheck(map[string]string{
					"dn_node_count": "2",
				}),
				resource.TestCheckResourceAttr(resourceId, "delete_dn_ids.#", "2"),
				checkExplicitDeleteResult,
			),
		},
		{
			ResourceName:            resourceId,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"delete_dn_ids", "storage_pool_name"},
		},
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.DRDSPolarDbxSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps:             steps,
	})
}

// TypeListOrderCoverage: delete_dn_ids is an ordered TypeList, so reordering
// its members must converge to an empty post-apply plan.
func TestAccAliCloudDrdsPolardbxInstance_deleteDnIdsMemberOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_drds_polardbx_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudDrdsPolardbxInstanceMap4504)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardbx.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDrdsPolardbxInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sdrdspolardbxorder%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudDrdsPolardbxInstanceBasicDependence4504)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.DRDSPolarDbxSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":  "3azones",
					"vswitch_id":     "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":   "cn-hangzhou-h",
					"cn_node_count":  "2",
					"dn_class":       "mysql.n4.medium.25",
					"cn_class":       "polarx.x4.medium.2e",
					"dn_node_count":  "2",
					"secondary_zone": "cn-hangzhou-g",
					"tertiary_zone":  "cn-hangzhou-k",
					"vpc_id":         "${data.alicloud_vpcs.default.ids.0}",
					"delete_dn_ids":  []string{"pxc-xdb-order-a", "pxc-xdb-order-b"},
				}),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"topology_type":  "3azones",
					"vswitch_id":     "${data.alicloud_vswitches.default.ids.0}",
					"primary_zone":   "cn-hangzhou-h",
					"cn_node_count":  "2",
					"dn_class":       "mysql.n4.medium.25",
					"cn_class":       "polarx.x4.medium.2e",
					"dn_node_count":  "2",
					"secondary_zone": "cn-hangzhou-g",
					"tertiary_zone":  "cn-hangzhou-k",
					"vpc_id":         "${data.alicloud_vpcs.default.ids.0}",
					"delete_dn_ids":  []string{"pxc-xdb-order-b", "pxc-xdb-order-a"},
				}),
			},
		},
	})
}
