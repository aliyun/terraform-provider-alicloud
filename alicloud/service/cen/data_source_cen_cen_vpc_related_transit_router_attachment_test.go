package cen_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudCenCenVpcRelatedTransitRouterAttachmentDataSource_basic0(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-CenVpcRelatedTrAttachment-%d", rand)
	dataSourceId := "data.alicloud_cen_cen_vpc_related_transit_router_attachment.default"
	attachmentA := "alicloud_cen_transit_router_vpc_attachment.default"
	attachmentB := "alicloud_cen_transit_router_vpc_attachment.second"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCenVpcRelatedTransitRouterAttachmentDataSourceConfig(name, `
data "alicloud_cen_cen_vpc_related_transit_router_attachment" "default" {
  vpc_id = alicloud_cen_transit_router_vpc_attachment.default.vpc_id
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "region_id", "cn-hangzhou"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", attachmentA, "transit_router_attachment_id"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "attachments.0.transit_router_attachment_id", attachmentA, "transit_router_attachment_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "attachments.0.transit_router_id", attachmentA, "transit_router_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "attachments.0.cen_id", attachmentA, "cen_id"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.0.status", "Attached"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.0.resource_type", "VPC"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.0.transit_router_attachment_name", name),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.0.transit_router_attachment_description", name),
					resource.TestCheckResourceAttrSet(dataSourceId, "attachments.0.creation_time"),
					resource.TestCheckResourceAttrSet(dataSourceId, "attachments.0.cen_owner_id"),
					resource.TestCheckResourceAttr(dataSourceId, "total_count", "1"),
				),
			},
			{
				Config: testAccCenVpcRelatedTransitRouterAttachmentDataSourceConfig(name, `
data "alicloud_cen_cen_vpc_related_transit_router_attachment" "default" {
  vpc_id                       = alicloud_cen_transit_router_vpc_attachment.default.vpc_id
  region_id                    = "cn-hangzhou"
  transit_router_id            = alicloud_cen_transit_router.default.transit_router_id
  status                       = "Attached"
  transit_router_attachment_id = alicloud_cen_transit_router_vpc_attachment.default.transit_router_attachment_id
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "region_id", "cn-hangzhou"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", attachmentA, "transit_router_attachment_id"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "attachments.0.transit_router_attachment_id", attachmentA, "transit_router_attachment_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "attachments.0.transit_router_id", attachmentA, "transit_router_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "attachments.0.cen_id", attachmentA, "cen_id"),
				),
			},
			{
				Config: testAccCenVpcRelatedTransitRouterAttachmentDataSourceConfig(name, `
data "alicloud_cen_cen_vpc_related_transit_router_attachment" "default" {
  vpc_id = alicloud_cen_transit_router_vpc_attachment.second.vpc_id
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", attachmentB, "transit_router_attachment_id"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "attachments.0.transit_router_attachment_id", attachmentB, "transit_router_attachment_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "attachments.0.transit_router_id", attachmentB, "transit_router_id"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.0.transit_router_attachment_name", name+"-second"),
					resource.TestCheckResourceAttr(dataSourceId, "total_count", "1"),
				),
			},
			{
				Config: testAccCenVpcRelatedTransitRouterAttachmentDataSourceConfig(name, `
data "alicloud_cen_cen_vpc_related_transit_router_attachment" "default" {
  vpc_id                       = alicloud_cen_transit_router_vpc_attachment.second.vpc_id
  transit_router_attachment_id = alicloud_cen_transit_router_vpc_attachment.default.transit_router_attachment_id
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.#", "0"),
				),
			},
			{
				Config: testAccCenVpcRelatedTransitRouterAttachmentDataSourceConfig(name, `
data "alicloud_cen_cen_vpc_related_transit_router_attachment" "default" {
  vpc_id = alicloud_cen_transit_router_vpc_attachment.default.vpc_id
  status = "Attaching"
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "attachments.#", "0"),
				),
			},
		},
	})
}

func testAccCenVpcRelatedTransitRouterAttachmentDataSourceConfig(name, dataSourceConfig string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_cen_transit_router_available_resources" "default" {
}

locals {
  master_zone = data.alicloud_cen_transit_router_available_resources.default.resources[0].master_zones[1]
  slave_zone  = data.alicloud_cen_transit_router_available_resources.default.resources[0].slave_zones[2]
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vpc" "second" {
  vpc_name   = "${var.name}-second"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default_master" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.1.0/24"
  zone_id      = local.master_zone
  vswitch_name = "${var.name}-master"
}

resource "alicloud_vswitch" "default_slave" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.2.0/24"
  zone_id      = local.slave_zone
  vswitch_name = "${var.name}-slave"
}

resource "alicloud_vswitch" "second_master" {
  vpc_id       = alicloud_vpc.second.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = local.master_zone
  vswitch_name = "${var.name}-second-master"
}

resource "alicloud_vswitch" "second_slave" {
  vpc_id       = alicloud_vpc.second.id
  cidr_block   = "172.16.2.0/24"
  zone_id      = local.slave_zone
  vswitch_name = "${var.name}-second-slave"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
  protection_level  = "REDUCED"
}

resource "alicloud_cen_transit_router" "default" {
  cen_id = alicloud_cen_instance.default.id
}

resource "alicloud_cen_transit_router_vpc_attachment" "default" {
  cen_id                                = alicloud_cen_instance.default.id
  vpc_id                                = alicloud_vpc.default.id
  transit_router_id                     = alicloud_cen_transit_router.default.transit_router_id
  transit_router_vpc_attachment_name    = var.name
  transit_router_attachment_description = var.name
  zone_mappings {
    vswitch_id = alicloud_vswitch.default_master.id
    zone_id    = alicloud_vswitch.default_master.zone_id
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.default_slave.id
    zone_id    = alicloud_vswitch.default_slave.zone_id
  }
}

resource "alicloud_cen_transit_router_vpc_attachment" "second" {
  cen_id                                = alicloud_cen_instance.default.id
  vpc_id                                = alicloud_vpc.second.id
  transit_router_id                     = alicloud_cen_transit_router.default.transit_router_id
  transit_router_vpc_attachment_name    = "${var.name}-second"
  transit_router_attachment_description = "${var.name}-second"
  zone_mappings {
    vswitch_id = alicloud_vswitch.second_master.id
    zone_id    = alicloud_vswitch.second_master.zone_id
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.second_slave.id
    zone_id    = alicloud_vswitch.second_slave.zone_id
  }
}
%s
`, name, dataSourceConfig)
}
