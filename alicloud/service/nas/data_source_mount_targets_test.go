package nas_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudNASMountTargetDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(100000, 999999)
	fileSystemIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
		}),
	}
	accessGroupNameConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id":    `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"access_group_name": `"${alicloud_nas_access_group.default.access_group_name}"`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id":    `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"access_group_name": `"${alicloud_nas_access_group.default.access_group_name}_fake"`,
		}),
	}
	typeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"type":           `"${alicloud_nas_access_group.default.type}"`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"type":           `"${alicloud_nas_access_group.default.type}_fake"`,
		}),
	}
	netWorkTypeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"network_type":   `"${alicloud_nas_access_group.default.access_group_type}"`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"network_type":   `"${alicloud_nas_access_group.default.access_group_type}_fake"`,
		}),
	}
	mountTargetDomainConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id":      `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"mount_target_domain": `split(":",alicloud_nas_mount_target.default.id)[1]`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id":      `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"mount_target_domain": `"fake"`,
		}),
	}
	vpcIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"vpc_id":         `"${data.alicloud_vpcs.default.vpcs.0.id}"`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"vpc_id":         `"${data.alicloud_vpcs.default.vpcs.0.id}_fake"`,
		}),
	}
	vswitchIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"vswitch_id":     `"${alicloud_nas_mount_target.default.vswitch_id}"`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"vswitch_id":     `"fake"`,
		}),
	}
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"ids":            `[split(":",alicloud_nas_mount_target.default.id)[1]]`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"ids":            `["fake"]`,
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"status":         `"Active"`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id": `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"status":         `"Inactive"`,
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id":      `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"access_group_name":   `"${alicloud_nas_mount_target.default.access_group_name}"`,
			"vswitch_id":          `"${alicloud_nas_mount_target.default.vswitch_id}"`,
			"type":                `"${alicloud_nas_access_group.default.type}"`,
			"network_type":        `"${alicloud_nas_access_group.default.access_group_type}"`,
			"vpc_id":              `"${data.alicloud_vpcs.default.vpcs.0.id}"`,
			"mount_target_domain": `split(":",alicloud_nas_mount_target.default.id)[1]`,
			"status":              `"Active"`,
		}),
		FakeConfig: testAccCheckAlicloudMountTargetDataSourceConfig(rand, map[string]string{
			"file_system_id":      `"${alicloud_nas_mount_target.default.file_system_id}"`,
			"access_group_name":   `"${alicloud_nas_mount_target.default.access_group_name}"`,
			"vswitch_id":          `"${alicloud_nas_mount_target.default.vswitch_id}_fake"`,
			"type":                `"${alicloud_nas_access_group.default.type}_fake"`,
			"network_type":        `"${alicloud_nas_access_group.default.access_group_type}_fake}"`,
			"vpc_id":              `"${data.alicloud_vpcs.default.vpcs.0.id}_fake"`,
			"mount_target_domain": `"fake"`,
			"status":              `"Inactive"`,
		}),
	}
	mountTargetCheckInfo.DataSourceTestCheck(t, rand, fileSystemIdConf, accessGroupNameConf, typeConf, netWorkTypeConf, mountTargetDomainConf, vpcIdConf, vswitchIdConf, idsConf, statusConf, allConf)
}

func TestAccAliCloudNASMountTargetDataSource_dualStack(t *testing.T) {
	rand := tfacctest.RandIntRange(100000, 999999)
	resourceId := "data.alicloud_nas_mount_targets.default"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckAlicloudMountTargetDataSourceDualStackConfig(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "targets.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "targets.0.ip_version", "DualStack"),
					resource.TestCheckResourceAttrSet(resourceId, "targets.0.dual_stack_mount_target_domain"),
					resource.TestCheckResourceAttrSet(resourceId, "targets.0.mount_target_domain"),
					resource.TestCheckResourceAttr(resourceId, "targets.0.status", "Active"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "ids.0"),
				),
			},
		},
	})
}

func testAccCheckAlicloudMountTargetDataSourceDualStackConfig(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default = "tf-testAccNasMountTargetDS-%d"
}
data "alicloud_nas_zones" "default" {
  file_system_type = "extreme"
}
locals {
  count_size = length(data.alicloud_nas_zones.default.zones)
  zone_id    = data.alicloud_nas_zones.default.zones[local.count_size - 1].zone_id
}
resource "alicloud_vpc" "default" {
  cidr_block  = "192.168.0.0/16"
  vpc_name    = var.name
  enable_ipv6 = true
}
resource "alicloud_nas_file_system" "default" {
  description      = "tf-testAccNasMountTargetDS"
  storage_type     = "advance"
  zone_id          = local.zone_id
  encrypt_type     = 0
  capacity         = 100
  protocol_type    = "NFS"
  file_system_type = "extreme"
}
resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.default.id
}
resource "alicloud_nas_access_group" "default" {
  access_group_type = "Vpc"
  description       = "tf-testAccNasMountTargetDS"
  access_group_name = var.name
  file_system_type  = "extreme"
}
resource "alicloud_vswitch" "default" {
  ipv6_cidr_block_mask = 38
  vpc_id               = alicloud_vpc.default.id
  zone_id              = local.zone_id
  cidr_block           = "192.168.0.0/24"
  vswitch_name         = var.name
  enable_ipv6          = true
}
resource "alicloud_nas_mount_target" "default" {
  file_system_id    = alicloud_nas_file_system.default.id
  access_group_name = alicloud_nas_access_group.default.access_group_name
  vpc_id            = alicloud_vpc.default.id
  vswitch_id        = alicloud_vswitch.default.id
  security_group_id = alicloud_security_group.default.id
  network_type      = "Vpc"
  dual_stack        = true
}
data "alicloud_nas_mount_targets" "default" {
	file_system_id = alicloud_nas_file_system.default.id
	depends_on     = [alicloud_nas_mount_target.default]
}`, rand)
}

func testAccCheckAlicloudMountTargetDataSourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
variable "name" {
			default = "tf-testAccVswitch"
}
variable "description" {
  default = "tf-testAccCheckAlicloudFileSystemsDataSource"
}
data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}
variable "storage_type" {
  default = "Capacity"
}
data "alicloud_nas_protocols" "default" {
        type = "${var.storage_type}"
}
resource "alicloud_nas_file_system" "default" {
  description = "${var.description}"
  storage_type = "${var.storage_type}"
  protocol_type = "${data.alicloud_nas_protocols.default.protocols.0}"
}
resource "alicloud_nas_access_group" "default" {
			access_group_name = "tf-testAccNasConfig-%d"
			access_group_type = "Vpc"
			description = "tf-testAccNasConfig"
}
resource "alicloud_security_group" "default" {
			security_group_name = "tf-testAccNasConfigSG-%d"
			vpc_id = "${data.alicloud_vpcs.default.vpcs.0.id}"
}
resource "alicloud_nas_mount_target" "default" {
			file_system_id = "${alicloud_nas_file_system.default.id}"
			access_group_name = "${alicloud_nas_access_group.default.access_group_name}"
			vswitch_id = "${data.alicloud_vpcs.default.vpcs.0.vswitch_ids.0}"
			security_group_id = "${alicloud_security_group.default.id}"
}
data "alicloud_nas_mount_targets" "default" {
		%s
}`, rand, rand, strings.Join(pairs, "\n  "))
	return config
}

var existMountTargetMapCheck = func(rand int) map[string]string {
	return map[string]string{
		"targets.0.type":                           "Vpc",
		"targets.0.network_type":                   "Vpc",
		"targets.0.status":                         "Active",
		"targets.0.vpc_id":                         acctest.CHECKSET,
		"targets.0.mount_target_domain":            acctest.CHECKSET,
		"targets.0.vswitch_id":                     acctest.CHECKSET,
		"targets.0.access_group_name":              fmt.Sprintf("tf-testAccNasConfig-%d", rand),
		"targets.0.ip_version":                     "IPv4",
		"targets.0.dual_stack_mount_target_domain": "",
		"ids.#": "1",
		"ids.0": acctest.CHECKSET,
	}
}

var fakeMountTargetMapCheck = func(rand int) map[string]string {
	return map[string]string{
		"targets.#": "0",
		"ids.#":     "0",
	}
}

var mountTargetCheckInfo = acctest.DataSourceAttr{
	ResourceId:   "data.alicloud_nas_mount_targets.default",
	ExistMapFunc: existMountTargetMapCheck,
	FakeMapFunc:  fakeMountTargetMapCheck,
}
