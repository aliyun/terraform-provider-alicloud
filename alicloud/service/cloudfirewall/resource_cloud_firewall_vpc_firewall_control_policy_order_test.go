package cloudfirewall_test

import (
	"fmt"
	"regexp"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test CloudFirewall VpcFirewallControlPolicyOrder. >>> Resource test cases, automatically generated.
// Case test1 12717
func TestAccAliCloudCloudFirewallVpcFirewallControlPolicyOrder_basic12717(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_vpc_firewall_control_policy_order.test0"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudFirewallVpcFirewallControlPolicyOrderMap12717)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallVpcFirewallControlPolicyOrder")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudfirewall%d", rand)
	acctest.ResourceTestAccConfig(resourceId, name, alicloudCloudFirewallVpcFirewallControlPolicyOrderBasicDependence12717)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: alicloudCloudFirewallVpcFirewallControlPolicyOrderBasicDependence12717(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order":           "1",
						"vpc_firewall_id": acctest.CHECKSET,
						"lang":            "zh",
						"acl_uuid":        acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "vpc_firewall_id", "alicloud_cen_instance.test", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "acl_uuid", "alicloud_cloud_firewall_vpc_firewall_control_policy.test.0", "acl_uuid"),
					resource.TestCheckResourceAttr("alicloud_cloud_firewall_vpc_firewall_control_policy_order.test1", "order", "2"),
					resource.TestCheckResourceAttrPair("alicloud_cloud_firewall_vpc_firewall_control_policy_order.test1", "acl_uuid", "alicloud_cloud_firewall_vpc_firewall_control_policy.test.1", "acl_uuid"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "old_order"},
			},
			{
				// test0 moves from priority 1 to 3 with OldOrder carrying its original priority; test1 moves to priority 1.
				Config: alicloudCloudFirewallVpcFirewallControlPolicyOrderUpdateDependence12717(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order":           "3",
						"vpc_firewall_id": acctest.CHECKSET,
						"lang":            "en",
						"acl_uuid":        acctest.CHECKSET,
						"old_order":       "1",
					}),
					resource.TestCheckResourceAttr("alicloud_cloud_firewall_vpc_firewall_control_policy_order.test1", "order", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "old_order"},
			},
			{
				// Changing only old_order does not open the Modify request; order must stay unchanged.
				Config: alicloudCloudFirewallVpcFirewallControlPolicyOrderOldOrderOnlyDependence12717(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order":     "3",
						"old_order": "2",
					}),
					resource.TestCheckResourceAttr("alicloud_cloud_firewall_vpc_firewall_control_policy_order.test1", "order", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "old_order"},
			},
			{
				// Removing old_order is a local-only change; it must not open the Modify request.
				Config: alicloudCloudFirewallVpcFirewallControlPolicyOrderOldOrderRemovedDependence12717(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order":     "3",
						"old_order": "",
					}),
					resource.TestCheckResourceAttr("alicloud_cloud_firewall_vpc_firewall_control_policy_order.test1", "order", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "old_order"},
			},
			{
				// OldOrder cannot stand in for the unique policy identity.
				Config:      alicloudCloudFirewallVpcFirewallControlPolicyOrderOldOrderWithoutAclUuidDependence12717(name),
				ExpectError: regexp.MustCompile("all of `acl_uuid,old_order` must be specified"),
			},
			{
				// The provider must reject an empty policy identity before any Modify call.
				Config:      alicloudCloudFirewallVpcFirewallControlPolicyOrderMissingAclUuidDependence12717(name),
				ExpectError: regexp.MustCompile("must be specified to identify the target VPC firewall access control policy"),
			},
		},
	})
}

// Test CloudFirewall VpcFirewallControlPolicyOrder Create with a real OldOrder value.
// The Create path sends OldOrder independently from Update, so it needs a config where the
// target policy already has a known priority before the order resource is created.
func TestAccAliCloudCloudFirewallVpcFirewallControlPolicyOrder_oldOrderCreate12717(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_vpc_firewall_control_policy_order.test"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudFirewallVpcFirewallControlPolicyOrderMap12717)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallVpcFirewallControlPolicyOrder")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudfirewall%d", rand)
	acctest.ResourceTestAccConfig(resourceId, name, alicloudCloudFirewallVpcFirewallControlPolicyOrderCreateOldOrderDependence12717)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The policy is created at priority 2, so Create sends OldOrder=2 together with
				// the unique acl_uuid before moving the policy to priority 1.
				Config: alicloudCloudFirewallVpcFirewallControlPolicyOrderCreateOldOrderDependence12717(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order":           "1",
						"old_order":       "2",
						"vpc_firewall_id": acctest.CHECKSET,
						"acl_uuid":        acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "id", "alicloud_cloud_firewall_vpc_firewall_control_policy.test1", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "acl_uuid", "alicloud_cloud_firewall_vpc_firewall_control_policy.test1", "acl_uuid"),
					resource.TestCheckResourceAttrPair(resourceId, "vpc_firewall_id", "alicloud_cen_instance.test", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "old_order"},
			},
		},
	})
}

var AlicloudCloudFirewallVpcFirewallControlPolicyOrderMap12717 = map[string]string{}

func alicloudCloudFirewallVpcFirewallControlPolicyOrderDependence12717(name, orderPolicies string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_account" "test" {
}

resource "alicloud_cen_instance" "test" {
  cen_instance_name = var.name
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy" "test" {
  count            = 3
  order            = "-1"
  destination      = "127.0.0.2/32"
  application_name = "ANY"
  description      = "example_value"
  source_type      = "net"
  dest_port        = "80/88"
  acl_action       = "accept"
  lang             = "zh"
  destination_type = "net"
  source           = "127.0.0.1/32"
  dest_port_type   = "port"
  proto            = "TCP"
  release          = true
  vpc_firewall_id  = alicloud_cen_instance.test.id
  lifecycle {
    ignore_changes = [order]
  }
}

%s`, name, orderPolicies)
}

func alicloudCloudFirewallVpcFirewallControlPolicyOrderBasicDependence12717(name string) string {
	return alicloudCloudFirewallVpcFirewallControlPolicyOrderDependence12717(name, `
resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test0" {
  order           = "1"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "zh"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[0].id)[1]
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test1" {
  order           = "2"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "zh"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[1].id)[1]
  depends_on      = [alicloud_cloud_firewall_vpc_firewall_control_policy_order.test0]
}`)
}

func alicloudCloudFirewallVpcFirewallControlPolicyOrderUpdateDependence12717(name string) string {
	return alicloudCloudFirewallVpcFirewallControlPolicyOrderDependence12717(name, `
resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test0" {
  order           = "3"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  old_order       = "1"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[0].id)[1]
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test1" {
  order           = "1"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[1].id)[1]
  depends_on      = [alicloud_cloud_firewall_vpc_firewall_control_policy_order.test0]
}`)
}

func alicloudCloudFirewallVpcFirewallControlPolicyOrderOldOrderOnlyDependence12717(name string) string {
	return alicloudCloudFirewallVpcFirewallControlPolicyOrderDependence12717(name, `
resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test0" {
  order           = "3"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  old_order       = "2"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[0].id)[1]
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test1" {
  order           = "1"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[1].id)[1]
  depends_on      = [alicloud_cloud_firewall_vpc_firewall_control_policy_order.test0]
}`)
}

func alicloudCloudFirewallVpcFirewallControlPolicyOrderOldOrderRemovedDependence12717(name string) string {
	return alicloudCloudFirewallVpcFirewallControlPolicyOrderDependence12717(name, `
resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test0" {
  order           = "3"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[0].id)[1]
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test1" {
  order           = "1"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[1].id)[1]
  depends_on      = [alicloud_cloud_firewall_vpc_firewall_control_policy_order.test0]
}`)
}

func alicloudCloudFirewallVpcFirewallControlPolicyOrderOldOrderWithoutAclUuidDependence12717(name string) string {
	return alicloudCloudFirewallVpcFirewallControlPolicyOrderDependence12717(name, `
resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test0" {
  order           = "3"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  old_order       = "1"
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test1" {
  order           = "1"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[1].id)[1]
}`)
}

func alicloudCloudFirewallVpcFirewallControlPolicyOrderMissingAclUuidDependence12717(name string) string {
	return alicloudCloudFirewallVpcFirewallControlPolicyOrderDependence12717(name, `
resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test0" {
  order           = "3"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[0].id)[1]
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test1" {
  order           = "1"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "en"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test[1].id)[1]
  depends_on      = [alicloud_cloud_firewall_vpc_firewall_control_policy_order.test0]
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "guard" {
  order           = "2"
  vpc_firewall_id = alicloud_cen_instance.test.id
}`)
}

func alicloudCloudFirewallVpcFirewallControlPolicyOrderCreateOldOrderDependence12717(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cen_instance" "test" {
  cen_instance_name = var.name
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy" "test0" {
  order            = 1
  destination      = "127.0.0.2/32"
  application_name = "ANY"
  description      = "example_value"
  source_type      = "net"
  dest_port        = "80/88"
  acl_action       = "accept"
  lang             = "zh"
  destination_type = "net"
  source           = "127.0.0.1/32"
  dest_port_type   = "port"
  proto            = "TCP"
  release          = true
  vpc_firewall_id  = alicloud_cen_instance.test.id
  lifecycle {
    ignore_changes = [order]
  }
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy" "test1" {
  order            = 2
  destination      = "127.0.0.2/32"
  application_name = "ANY"
  description      = "example_value"
  source_type      = "net"
  dest_port        = "80/88"
  acl_action       = "accept"
  lang             = "zh"
  destination_type = "net"
  source           = "127.0.0.1/32"
  dest_port_type   = "port"
  proto            = "TCP"
  release          = true
  vpc_firewall_id  = alicloud_cen_instance.test.id
  depends_on       = [alicloud_cloud_firewall_vpc_firewall_control_policy.test0]
  lifecycle {
    ignore_changes = [order]
  }
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "test" {
  order           = "1"
  old_order       = "2"
  vpc_firewall_id = alicloud_cen_instance.test.id
  lang            = "zh"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.test1.id)[1]
}
`, name)
}

// Test CloudFirewall VpcFirewallControlPolicyOrder. <<< Resource test cases, automatically generated.
