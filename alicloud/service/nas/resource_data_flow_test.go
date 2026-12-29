package nas_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nas"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudNASDataFlow_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nas_data_flow.default"
	acctest.CheckoutSupportedRegions(t, true, config.NASCPFSSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNASDataFlowMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nas.NewNasService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNasDataFlow")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snasdataflow%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNASDataFlowBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"fset_id":        "${alicloud_nas_fileset.default.fileset_id}",
					"throughput":     "600",
					"source_storage": "oss://${alicloud_oss_bucket.default.bucket}",
					"file_system_id": "${alicloud_nas_file_system.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"fset_id":        acctest.CHECKSET,
						"throughput":     "600",
						"source_storage": acctest.CHECKSET,
						"file_system_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.name}_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"throughput": "1200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"throughput": "1200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.name}_stopped_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_stopped_update",
						"status":      "Stopped",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}
func TestAccAliCloudNASDataFlow_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nas_data_flow.default"
	acctest.CheckoutSupportedRegions(t, true, config.NASCPFSSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNASDataFlowMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nas.NewNasService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNasDataFlow")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snasdataflow%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNASDataFlowBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"fset_id":              "${alicloud_nas_fileset.default.fileset_id}",
					"description":          "${var.name}",
					"throughput":           "600",
					"source_storage":       "oss://${alicloud_oss_bucket.default.bucket}",
					"source_security_type": "SSL",
					"file_system_id":       "${alicloud_nas_file_system.default.id}",
					"dry_run":              "false",
					"status":               "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"fset_id":              acctest.CHECKSET,
						"description":          name,
						"throughput":           "600",
						"source_storage":       acctest.CHECKSET,
						"source_security_type": "SSL",
						"file_system_id":       acctest.CHECKSET,
						"status":               "Running",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

var AlicloudNASDataFlowMap0 = map[string]string{
	"status":         acctest.CHECKSET,
	"file_system_id": acctest.CHECKSET,
	"data_flow_id":   acctest.CHECKSET,
}

func AlicloudNASDataFlowBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}

data "alicloud_nas_zones" "default" {
  file_system_type = "cpfs"
}

locals {
  zone_id = data.alicloud_nas_zones.default.zones[0].zone_id
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = local.zone_id
}

resource "alicloud_nas_file_system" "default" {
  protocol_type    = "cpfs"
  storage_type     = "advance_100"
  file_system_type = "cpfs"
  capacity         = 3600
  description      = "tf-testacc"
  zone_id          = local.zone_id
  vpc_id           = data.alicloud_vpcs.default.ids.0
  vswitch_id       = data.alicloud_vswitches.default.ids.0
}

resource "alicloud_nas_mount_target" "default" {
	file_system_id = "${alicloud_nas_file_system.default.id}"
	vswitch_id = data.alicloud_vswitches.default.ids.0
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
  acl    = "private"
  tags   = {
    cpfs-dataflow = "true"
  }
}

resource "alicloud_nas_fileset" "default" {
  depends_on       = ["alicloud_nas_mount_target.default"]
  file_system_id   = alicloud_nas_file_system.default.id
  description      = var.name
  file_system_path = "/tf-testAcc-Path/"
}
`, name)
}

func TestAccAliCloudNASDataFlow_complete(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nas_data_flow.default"
	acctest.CheckoutSupportedRegions(t, true, config.NASCPFSSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNASDataFlowMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nas.NewNasService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNasDataFlow")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snasdataflow%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNASDataFlowBasicDependence0)
	refreshPath := "/tf-testAcc-Path/"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"fset_id":               "${alicloud_nas_fileset.default.fileset_id}",
					"throughput":            "600",
					"source_storage":        "oss://${alicloud_oss_bucket.default.bucket}",
					"file_system_id":        "${alicloud_nas_file_system.default.id}",
					"file_system_path":      refreshPath,
					"auto_refresh_interval": "10",
					"auto_refresh_policy":   "ImportChanged",
					"auto_refresh": []map[string]interface{}{
						{"refresh_path": refreshPath},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_system_path":      refreshPath,
						"auto_refresh_interval": "10",
						"auto_refresh_policy":   "ImportChanged",
					}),
					resource.TestCheckResourceAttr(resourceId, "auto_refresh.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "auto_refresh.*", map[string]string{
						"refresh_path": refreshPath,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_refresh_policy":   "None",
					"auto_refresh_interval": "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_refresh_interval": "5",
						"auto_refresh_policy":   "None",
					}),
					resource.TestCheckResourceAttr(resourceId, "auto_refresh.#", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_refresh_policy":   "ImportChanged",
					"auto_refresh_interval": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":                "Stopped",
						"auto_refresh_policy":   "ImportChanged",
						"auto_refresh_interval": "10",
					}),
					resource.TestCheckResourceAttr(resourceId, "auto_refresh.#", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_refresh_policy":   "None",
					"auto_refresh_interval": "10",
					"auto_refresh":          acctest.CLEARLIST,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":                "Stopped",
						"auto_refresh_policy":   "None",
						"auto_refresh_interval": "10",
					}),
					resource.TestCheckResourceAttr(resourceId, "auto_refresh.#", "0"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_refresh_interval": "5",
					"auto_refresh": []map[string]interface{}{
						{"refresh_path": refreshPath},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":                "Stopped",
						"auto_refresh_interval": "5",
					}),
					resource.TestCheckResourceAttr(resourceId, "auto_refresh.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "auto_refresh.*", map[string]string{
						"refresh_path": refreshPath,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dry_run": "true",
				}),
				ExpectError: regexp.MustCompile(`dry_run = true is not supported`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dry_run": "false",
				}),
			},
		},
	})
}

func TestAccAliCloudNASDataFlow_configValidation(t *testing.T) {
	acctest.PreCheck(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "alicloud_nas_data_flow" "default" {
  fset_id        = "fset-0000000000000000"
  file_system_id = "cpfs-0000000000000000"
  source_storage = "oss://example-bucket-example"
  throughput     = 600
  auto_refresh {}
}
`,
				ExpectError: regexp.MustCompile(`auto_refresh.refresh_path must be set for each auto_refresh block`),
			},
			{
				Config: `
resource "alicloud_nas_data_flow" "default" {
  fset_id             = "fset-0000000000000000"
  file_system_id      = "cpfs-0000000000000000"
  source_storage      = "oss://example-bucket-example"
  throughput          = 600
  source_storage_path = "/data/"
}
`,
				ExpectError: regexp.MustCompile(`source_storage_path is only supported for CPFS for LINGJUN`),
			},
			{
				Config: `
resource "alicloud_nas_data_flow" "default" {
  fset_id        = "fset-0000000000000000"
  file_system_id = "cpfs-0000000000000000"
  source_storage = "oss://example-bucket-example"
  throughput     = 600
  auto_refresh {
    refresh_path = "prefix/"
  }
}
`,
				ExpectError: regexp.MustCompile(`must start and end with a slash`),
			},
			{
				Config: `
resource "alicloud_nas_data_flow" "default" {
  fset_id               = "fset-0000000000000000"
  file_system_id        = "cpfs-0000000000000000"
  source_storage        = "oss://example-bucket-example"
  throughput            = 600
  auto_refresh_interval = 4
}
`,
				ExpectError: regexp.MustCompile(`expected auto_refresh_interval to be in the range \(5 - 525600\)`),
			},
			{
				Config: `
resource "alicloud_nas_data_flow" "default" {
  fset_id        = "fset-0000000000000000"
  file_system_id = "bmcpfs-0000000000000000"
  source_storage = "oss://example-bucket-example"
  throughput     = 600
}
`,
				ExpectError: regexp.MustCompile(`file_system_path is required when file_system_id is a CPFS for LINGJUN`),
			},
			{
				Config: `
resource "alicloud_nas_data_flow" "default" {
  fset_id               = "fset-0000000000000000"
  file_system_id        = "cpfs-0000000000000000"
  source_storage        = "oss://example-bucket-example"
  throughput            = 600
  auto_refresh_interval = 5
}
`,
				ExpectError: regexp.MustCompile(`auto_refresh_interval requires at least one auto_refresh directory`),
			},
			{
				Config: `
resource "alicloud_nas_data_flow" "default" {
  fset_id             = "fset-0000000000000000"
  file_system_id      = "cpfs-0000000000000000"
  source_storage      = "oss://example-bucket-example"
  throughput          = 600
  auto_refresh_policy = "ImportChanged"
}
`,
				ExpectError: regexp.MustCompile(`auto_refresh_policy requires at least one auto_refresh directory`),
			},
		},
	})
}
