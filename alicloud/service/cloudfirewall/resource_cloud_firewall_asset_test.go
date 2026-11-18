package cloudfirewall_test

import (
	"fmt"
	"net"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	connectivity "github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const cloudFirewallAssetTestResourceId = "alicloud_cloud_firewall_asset.default"

func TestAccAliCloudCloudFirewallAsset_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCloudFirewallAssetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFirewallAssetConfig(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "id", "alicloud_eip_address.default", "ip_address"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "internet_address", "alicloud_eip_address.default", "ip_address"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "resource_type"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "region_id"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "resource_instance_id"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "sync_status"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "ali_uid", "data.alicloud_account.current", "id"),
				),
			},
			{
				ResourceName:      cloudFirewallAssetTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudCloudFirewallAsset_complete(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCloudFirewallAssetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFirewallAssetConfig(`
  ip_version = "4"
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "internet_address", "alicloud_eip_address.default", "ip_address"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "ip_version", "4"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
				),
			},
			{
				ResourceName:      cloudFirewallAssetTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Dropping the Optional+Computed argument neither replaces the asset
			// nor clears it: the known value stays in place.
			{
				Config: testAccCloudFirewallAssetConfig(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "ip_version", "4"),
				),
			},
			// timeouts is the only mutable argument: changing it reaches Update,
			// which must read the live asset instead of persisting the Computed
			// attributes of the plan.
			{
				Config: testAccCloudFirewallAssetConfig(`
  timeouts {
    create = "10m"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "ip_version", "4"),
				),
			},
			{
				ResourceName:      cloudFirewallAssetTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudCloudFirewallAsset_complete_memberUid covers member_uid on its
// own. It is the member-account scope of the requests rather than a property of
// the asset: DescribeAssetList reports the scope of the account itself as 0, so
// a read of the account's own asset cannot report the configured scope back and
// the case runs without an import step.
func TestAccAliCloudCloudFirewallAsset_complete_memberUid(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCloudFirewallAssetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFirewallAssetConfig(`
  ip_version = "4"
  member_uid = data.alicloud_account.current.id
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "internet_address", "alicloud_eip_address.default", "ip_address"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "ip_version", "4"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "member_uid", "data.alicloud_account.current", "id"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
				),
			},
			// Dropping member_uid keeps the known scope: the read cannot report
			// it back for the assets of the account itself.
			{
				Config: testAccCloudFirewallAssetConfig(`
  ip_version = "4"
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "member_uid", "data.alicloud_account.current", "id"),
				),
			},
		},
	})
}

// testAccCheckCloudFirewallAssetDestroy verifies that no asset of the test is
// left with its protection switched on. The listing filter is fuzzy, so the
// matches are paged through and the identity is proven by the address.
func testAccCheckCloudFirewallAssetDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cloud_firewall_asset" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		for page := 1; ; page++ {
			request := map[string]interface{}{
				"CurrentPage": page,
				"PageSize":    50,
				"SearchItem":  rs.Primary.ID,
			}
			if memberUid := rs.Primary.Attributes["member_uid"]; memberUid != "" && memberUid != "0" {
				request["MemberUid"] = memberUid
			}
			response, err := client.RpcPost("Cloudfw", "2017-12-07", "DescribeAssetList", nil, request, true)
			if err != nil {
				return fmt.Errorf("checking destroy of %s %s: %w", rs.Type, rs.Primary.ID, err)
			}
			items, _ := response["Assets"].([]interface{})
			for _, item := range items {
				asset, _ := item.(map[string]interface{})
				if address, _ := asset["InternetAddress"].(string); !cloudFirewallAssetSameAddress(address, rs.Primary.ID) {
					continue
				}
				if status, _ := asset["ProtectStatus"].(string); status == "open" || status == "opening" {
					return fmt.Errorf("the asset %s is still protected: ProtectStatus is %q", rs.Primary.ID, status)
				}
			}
			if len(items) < 50 {
				break
			}
			if total, ok := response["TotalCount"].(float64); ok && page*50 >= int(total) {
				break
			}
		}
	}
	return nil
}

func cloudFirewallAssetSameAddress(a, b string) bool {
	if a == b {
		return true
	}
	ipA, ipB := net.ParseIP(a), net.ParseIP(b)
	return ipA != nil && ipB != nil && ipA.Equal(ipB)
}

func testAccCloudFirewallAssetConfig(extra string) string {
	return fmt.Sprintf(`
data "alicloud_account" "current" {
}

resource "alicloud_eip_address" "default" {
}

resource "alicloud_cloud_firewall_asset" "default" {
  internet_address = alicloud_eip_address.default.ip_address
%s}
`, extra)
}
