package cloudfirewall_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	connectivity "github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	ecssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	eipsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/eip"
	vpcsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpc"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const cloudFirewallAssetTestResourceId = "alicloud_cloud_firewall_asset.default"
const cloudFirewallAssetIPv6TestResourceId = "alicloud_cloud_firewall_asset.ipv6"

// cloudFirewallAssetTestAccountId is the UID the mock client reports for the
// account that runs Terraform, so a member scope can be told apart from it.
const cloudFirewallAssetTestAccountId = "1000000000000001"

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
				Config: testAccCloudFirewallAssetReplacementConfig("default"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "id", "alicloud_eip_address.default", "ip_address"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "internet_address", "alicloud_eip_address.default", "ip_address"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "resource_type"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "region_id"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "resource_instance_id"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "sync_status"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "ali_uid", "data.alicloud_account.current", "id"),
					// The status fields are asserted as contract enums rather than
					// as one observed value: the listing may report any member.
					resource.TestMatchResourceAttr(cloudFirewallAssetTestResourceId, "region_status", regexp.MustCompile(`^(enable|disable)$`)),
					resource.TestMatchResourceAttr(cloudFirewallAssetTestResourceId, "sg_status", regexp.MustCompile(`^(pass|block|unsupport)$`)),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "sg_status_time"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "type", "eip"),
				),
			},
			{
				ResourceName:      cloudFirewallAssetTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Changing the address forces a real replacement while member_uid is
			// absent from config and its Computed value comes from the prior state.
			{
				Config: testAccCloudFirewallAssetReplacementConfig("replacement"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "id", "alicloud_eip_address.replacement", "ip_address"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetTestResourceId, "internet_address", "alicloud_eip_address.replacement", "ip_address"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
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
	var expectedIPv6Attributes map[string]string
	var alternateIPv6Literal string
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
					resource.TestMatchResourceAttr(cloudFirewallAssetTestResourceId, "region_status", regexp.MustCompile(`^(enable|disable)$`)),
					resource.TestMatchResourceAttr(cloudFirewallAssetTestResourceId, "sg_status", regexp.MustCompile(`^(pass|block|unsupport)$`)),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetTestResourceId, "sg_status_time"),
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "type", "eip"),
				),
			},
			{
				ResourceName:      cloudFirewallAssetTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// An explicitly configured running account UID is rejected before
			// replacement; unit regressions separately assert zero cloud requests.
			{
				Config:      testAccCloudFirewallAssetOwnAccountReplacementConfig(),
				ExpectError: regexp.MustCompile(`belongs to the account running Terraform`),
			},
			// Removing the invalid explicit UID returns to the running account scope.
			{
				Config: testAccCloudFirewallAssetConfig(""),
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
			// timeouts is the only mutable argument: changing it reaches Update,
			// which must read the live asset instead of persisting the Computed
			// attributes of the plan.
			{
				Config: testAccCloudFirewallAssetConfig(`
  timeouts {
    create = "10m"
    delete = "10m"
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
			{
				Config: testAccCloudFirewallAssetWithIPv6Config(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cloudFirewallAssetTestResourceId, "protect_status", "open"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetIPv6TestResourceId, "id", "data.alicloud_vpc_ipv6_addresses.default", "addresses.0.ipv6_address"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetIPv6TestResourceId, "internet_address", "data.alicloud_vpc_ipv6_addresses.default", "addresses.0.ipv6_address"),
					resource.TestCheckResourceAttr(cloudFirewallAssetIPv6TestResourceId, "ip_version", "6"),
					resource.TestCheckResourceAttr(cloudFirewallAssetIPv6TestResourceId, "protect_status", "open"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetIPv6TestResourceId, "resource_type"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetIPv6TestResourceId, "region_id"),
					resource.TestCheckResourceAttrSet(cloudFirewallAssetIPv6TestResourceId, "resource_instance_id"),
					resource.TestCheckResourceAttrPair(cloudFirewallAssetIPv6TestResourceId, "ali_uid", "data.alicloud_account.current", "id"),
				),
			},
			{
				ResourceName:      cloudFirewallAssetTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      cloudFirewallAssetIPv6TestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName: cloudFirewallAssetIPv6TestResourceId,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[cloudFirewallAssetIPv6TestResourceId]
					if !ok || rs.Primary == nil {
						return "", fmt.Errorf("resource %s is missing from state", cloudFirewallAssetIPv6TestResourceId)
					}
					expectedIPv6Attributes = make(map[string]string, len(rs.Primary.Attributes))
					for key, value := range rs.Primary.Attributes {
						expectedIPv6Attributes[key] = value
					}
					alternate, err := testAccCloudFirewallAssetAlternateIPv6Literal(rs.Primary.ID)
					if err != nil {
						return "", err
					}
					alternateIPv6Literal = alternate
					return alternate, nil
				},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 || states[0] == nil {
						return fmt.Errorf("expected one imported IPv6 state, got %d", len(states))
					}
					imported := states[0]
					if imported.ID != alternateIPv6Literal || imported.Attributes["internet_address"] != alternateIPv6Literal {
						return fmt.Errorf("import did not preserve the equivalent IPv6 literal %q", alternateIPv6Literal)
					}
					if !cloudFirewallAssetSameAddress(imported.ID, expectedIPv6Attributes["id"]) {
						return fmt.Errorf("imported IPv6 %q does not equal %q", imported.ID, expectedIPv6Attributes["id"])
					}
					if len(imported.Attributes) != len(expectedIPv6Attributes) {
						return fmt.Errorf("imported attribute count = %d, want %d", len(imported.Attributes), len(expectedIPv6Attributes))
					}
					for key, expected := range expectedIPv6Attributes {
						if key == "id" || key == "internet_address" {
							if !cloudFirewallAssetSameAddress(imported.Attributes[key], expected) {
								return fmt.Errorf("imported %s = %q, want an address equal to %q", key, imported.Attributes[key], expected)
							}
							continue
						}
						if actual := imported.Attributes[key]; actual != expected {
							return fmt.Errorf("imported %s = %q, want %q", key, actual, expected)
						}
					}
					return nil
				},
			},
		},
	})
}

// testAccCheckCloudFirewallAssetDestroy requires every target asset to be absent
// or closed. The running account UID is not a member scope.
func testAccCheckCloudFirewallAssetDestroy(s *terraform.State) error {
	return testAccCheckCloudFirewallAssetDestroyWithClient(s, acctest.Provider.Meta().(*connectivity.AliyunClient))
}

func testAccCheckCloudFirewallAssetDestroyWithClient(s *terraform.State, client *connectivity.AliyunClient) error {
	ecsService := ecssvc.NewService(client)
	eipService := eipsvc.NewService(client)
	vpcService := vpcsvc.NewVpcService(client)
	vpcServiceV2 := vpcsvc.NewVpcServiceV2(client)
	verifyAbsent := func(resourceType, id string, err error) error {
		if errs.NotFoundError(err) || (resourceType == "alicloud_vswitch" && errs.IsExpectedErrors(err, []string{"InvalidVSwitchId.NotFound", "InvalidVswitchID.NotFound"})) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("checking destroy of %s %s: %w", resourceType, id, err)
		}
		return fmt.Errorf("%s %s still exists after destroy", resourceType, id)
	}
	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "alicloud_cloud_firewall_asset":
			accountId, err := client.AccountId()
			if err != nil {
				return fmt.Errorf("checking destroy of %s %s: retrieving the account ID: %w", rs.Type, rs.Primary.ID, err)
			}
			ipVersion := rs.Primary.Attributes["ip_version"]
			if ipVersion == "" {
				if ip := net.ParseIP(rs.Primary.ID); ip != nil && ip.To4() == nil {
					ipVersion = "6"
				} else {
					ipVersion = "4"
				}
			}
			seen := 0
			for page := 1; ; page++ {
				request := map[string]interface{}{
					"CurrentPage": page,
					"PageSize":    50,
					"SearchItem":  rs.Primary.ID,
					"IpVersion":   ipVersion,
				}
				if memberUid := rs.Primary.Attributes["member_uid"]; memberUid != "" && memberUid != "0" && memberUid != accountId {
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
					if status, _ := asset["ProtectStatus"].(string); status != "closed" {
						return fmt.Errorf("the asset %s is not closed: ProtectStatus is %q", rs.Primary.ID, status)
					}
				}
				seen += len(items)
				if total, ok := cloudFirewallAssetTotalCount(response); ok {
					if seen >= total {
						break
					}
				} else if len(items) < 50 {
					break
				}
			}
		case "alicloud_eip_address":
			_, err := eipService.DescribeEipAddress(rs.Primary.ID)
			if err := verifyAbsent(rs.Type, rs.Primary.ID, err); err != nil {
				return err
			}
		case "alicloud_instance":
			_, err := ecsService.DescribeInstance(rs.Primary.ID)
			if err := verifyAbsent(rs.Type, rs.Primary.ID, err); err != nil {
				return err
			}
		case "alicloud_security_group":
			_, err := ecsService.DescribeSecurityGroup(rs.Primary.ID)
			if err := verifyAbsent(rs.Type, rs.Primary.ID, err); err != nil {
				return err
			}
		case "alicloud_vpc":
			_, err := vpcService.DescribeVpc(rs.Primary.ID)
			if err := verifyAbsent(rs.Type, rs.Primary.ID, err); err != nil {
				return err
			}
		case "alicloud_vswitch":
			_, err := vpcService.DescribeVSwitch(rs.Primary.ID)
			if err := verifyAbsent(rs.Type, rs.Primary.ID, err); err != nil {
				return err
			}
		case "alicloud_vpc_ipv6_gateway":
			_, err := vpcServiceV2.DescribeVpcIpv6Gateway(rs.Primary.ID)
			if err := verifyAbsent(rs.Type, rs.Primary.ID, err); err != nil {
				return err
			}
		case "alicloud_vpc_ipv6_internet_bandwidth":
			_, err := vpcServiceV2.DescribeVpcIpv6InternetBandwidth(rs.Primary.ID)
			if err := verifyAbsent(rs.Type, rs.Primary.ID, err); err != nil {
				return err
			}
		case "alicloud_vpc_ipv6_addresses":
			for i := 0; ; i++ {
				id := rs.Primary.Attributes[fmt.Sprintf("addresses.%d.id", i)]
				if id == "" {
					break
				}
				_, err := vpcServiceV2.DescribeVpcIpv6Address(id)
				if err := verifyAbsent(rs.Type, id, err); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func TestUnitAliCloudCloudFirewallAssetCheckDestroy(t *testing.T) {
	const (
		address   = "203.0.113.10"
		ownUid    = int64(1000000000000001)
		memberUid = int64(1511928242963727)
	)
	for _, test := range []struct {
		name          string
		address       string
		status        string
		memberUid     string
		wantScope     string
		wantIpVersion string
		wantErr       bool
	}{
		{name: "closed", status: "closed", wantIpVersion: "4"},
		{name: "closing is not cleaned", status: "closing", wantIpVersion: "4", wantErr: true},
		{name: "open is not cleaned", status: "open", wantIpVersion: "4", wantErr: true},
		{name: "unknown is not cleaned", status: "unknown", wantIpVersion: "4", wantErr: true},
		{name: "running account uid is not a member scope", status: "closed", memberUid: fmt.Sprint(ownUid), wantIpVersion: "4"},
		{name: "member scope is preserved", status: "closed", memberUid: fmt.Sprint(memberUid), wantScope: fmt.Sprint(memberUid), wantIpVersion: "4"},
		{name: "ipv6 closed", address: "2001:db8::10", status: "closed", wantIpVersion: "6"},
	} {
		t.Run(test.name, func(t *testing.T) {
			resourceAddress := test.address
			if resourceAddress == "" {
				resourceAddress = address
			}
			apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				asset := cloudFirewallAssetAsset(resourceAddress, test.status)
				return http.StatusOK, cloudFirewallAssetPage(1, asset)
			})
			state := &terraform.State{Modules: []*terraform.ModuleState{{
				Path: []string{"root"},
				Resources: map[string]*terraform.ResourceState{
					"alicloud_cloud_firewall_asset.default": {
						Type: "alicloud_cloud_firewall_asset",
						Primary: &terraform.InstanceState{
							ID: resourceAddress,
							Attributes: map[string]string{
								"member_uid": test.memberUid,
							},
						},
					},
				},
			}}}

			err := testAccCheckCloudFirewallAssetDestroyWithClient(state, apiClient)

			if test.wantErr && err == nil {
				t.Fatalf("ProtectStatus %q must fail cleanup", test.status)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("ProtectStatus %q must pass cleanup: %v", test.status, err)
			}
			forms := recorder.formsByAction("DescribeAssetList")
			if len(forms) != 1 {
				t.Fatalf("DescribeAssetList calls = %d, want 1", len(forms))
			}
			if got := forms[0].Get("MemberUid"); got != test.wantScope {
				t.Fatalf("MemberUid = %q, want %q", got, test.wantScope)
			}
			if got := forms[0].Get("IpVersion"); got != test.wantIpVersion {
				t.Fatalf("IpVersion = %q, want %q", got, test.wantIpVersion)
			}
		})
	}
	t.Run("short pages are exhaustively checked", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			if attempt == 1 {
				return http.StatusOK, cloudFirewallAssetPage(60, cloudFirewallAssetAsset("198.51.100.1", "closed"))
			}
			return http.StatusOK, cloudFirewallAssetPage(60, cloudFirewallAssetAsset(address, "open"))
		})
		state := &terraform.State{Modules: []*terraform.ModuleState{{
			Path: []string{"root"},
			Resources: map[string]*terraform.ResourceState{
				"alicloud_cloud_firewall_asset.default": {
					Type: "alicloud_cloud_firewall_asset",
					Primary: &terraform.InstanceState{
						ID:         address,
						Attributes: map[string]string{},
					},
				},
			},
		}}}

		err := testAccCheckCloudFirewallAssetDestroyWithClient(state, apiClient)

		if err == nil {
			t.Fatal("an open target after a short non-target page must fail cleanup")
		}
		forms := recorder.formsByAction("DescribeAssetList")
		if len(forms) != 2 || forms[0].Get("CurrentPage") != "1" || forms[1].Get("CurrentPage") != "2" {
			t.Fatalf("CheckDestroy must inspect the later target page: %v", forms)
		}
	})
	for _, test := range []struct {
		name  string
		total interface{}
	}{
		{name: "null", total: nil},
		{name: "empty string", total: ""},
	} {
		t.Run("invalid total "+test.name, func(t *testing.T) {
			apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				if attempt == 1 {
					assets := make([]map[string]interface{}, 0, 50)
					for i := 1; i <= 50; i++ {
						assets = append(assets, cloudFirewallAssetAsset(fmt.Sprintf("198.51.100.%d", i), "closed"))
					}
					return http.StatusOK, cloudFirewallAssetPage(test.total, assets...)
				}
				return http.StatusOK, cloudFirewallAssetPage(test.total, cloudFirewallAssetAsset(address, "open"))
			})
			state := &terraform.State{Modules: []*terraform.ModuleState{{
				Path: []string{"root"},
				Resources: map[string]*terraform.ResourceState{
					"alicloud_cloud_firewall_asset.default": {
						Type: "alicloud_cloud_firewall_asset",
						Primary: &terraform.InstanceState{
							ID:         address,
							Attributes: map[string]string{},
						},
					},
				},
			}}}

			err := testAccCheckCloudFirewallAssetDestroyWithClient(state, apiClient)

			if err == nil {
				t.Fatal("an open target after an invalid TotalCount must fail cleanup")
			}
			forms := recorder.formsByAction("DescribeAssetList")
			if len(forms) != 2 || forms[0].Get("CurrentPage") != "1" || forms[1].Get("CurrentPage") != "2" {
				t.Fatalf("CheckDestroy must use the short-page fallback for an invalid TotalCount: %v", forms)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallAssetCheckDestroyVSwitch(t *testing.T) {
	for _, test := range []struct {
		name    string
		status  int
		body    map[string]interface{}
		wantErr bool
	}{
		{name: "not found", status: http.StatusBadRequest, body: map[string]interface{}{"Code": "InvalidVSwitchId.NotFound", "Message": "the VSwitch does not exist"}},
		{name: "still exists", status: http.StatusOK, body: map[string]interface{}{"VSwitchId": "vsw-test"}, wantErr: true},
		{name: "other error", status: http.StatusBadRequest, body: map[string]interface{}{"Code": "InvalidParameter", "Message": "invalid request"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				return test.status, test.body
			}, func(config *connectivity.Config, serverURL string) {
				config.Endpoints.Store("vpc", strings.TrimPrefix(serverURL, "http://"))
			})
			state := &terraform.State{Modules: []*terraform.ModuleState{{
				Path: []string{"root"},
				Resources: map[string]*terraform.ResourceState{
					"alicloud_vswitch.default": {
						Type:    "alicloud_vswitch",
						Primary: &terraform.InstanceState{ID: "vsw-test", Attributes: map[string]string{}},
					},
				},
			}}}

			err := testAccCheckCloudFirewallAssetDestroyWithClient(state, apiClient)
			if test.wantErr && err == nil {
				t.Fatal("the VSwitch cleanup check must fail")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("the VSwitch NotFound response must pass cleanup: %v", err)
			}
			forms := recorder.formsByAction("DescribeVSwitchAttributes")
			if len(forms) != 1 || forms[0].Get("VSwitchId") != "vsw-test" {
				t.Fatalf("DescribeVSwitchAttributes forms = %v, want one request for vsw-test", forms)
			}
		})
	}
}

func cloudFirewallAssetTotalCount(response map[string]interface{}) (int, bool) {
	raw, ok := response["TotalCount"]
	if !ok || raw == nil {
		return 0, false
	}
	if text, isString := raw.(string); isString && text == "" {
		return 0, false
	}
	total, err := convert.FormatInt(raw)
	return total, err == nil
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

func testAccCloudFirewallAssetReplacementConfig(addressResource string) string {
	return fmt.Sprintf(`
data "alicloud_account" "current" {
}

resource "alicloud_eip_address" "default" {
}

resource "alicloud_eip_address" "replacement" {
}

resource "alicloud_cloud_firewall_asset" "default" {
  internet_address = alicloud_eip_address.%s.ip_address
}
`, addressResource)
}

func testAccCloudFirewallAssetOwnAccountReplacementConfig() string {
	return `
data "alicloud_account" "current" {
}

resource "alicloud_eip_address" "default" {
}

resource "alicloud_eip_address" "replacement" {
}

resource "alicloud_cloud_firewall_asset" "default" {
  internet_address = alicloud_eip_address.replacement.ip_address
  ip_version = "4"
  member_uid = data.alicloud_account.current.id
}
`
}

func testAccCloudFirewallAssetWithIPv6Config() string {
	return testAccCloudFirewallAssetConfig("") + `
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_instance_types" "default" {
  availability_zone                 = data.alicloud_zones.default.zones.0.id
  system_disk_category              = "cloud_efficiency"
  cpu_core_count                    = 1
  memory_size                       = 1
  minimum_eni_ipv6_address_quantity = 1
}

data "alicloud_images" "default" {
  name_regex    = "^ubuntu_22_04_x64"
  most_recent   = true
  owners        = "system"
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
}

resource "alicloud_vpc" "default" {
  cidr_block  = "172.16.0.0/12"
  enable_ipv6 = true
}

resource "alicloud_vswitch" "default" {
  vpc_id               = alicloud_vpc.default.id
  cidr_block           = "172.16.0.0/21"
  zone_id              = data.alicloud_zones.default.zones.0.id
  ipv6_cidr_block_mask = "64"
}

resource "alicloud_security_group" "default" {
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  availability_zone          = data.alicloud_zones.default.zones.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  system_disk_category       = "cloud_efficiency"
  image_id                   = data.alicloud_images.default.images.0.id
  instance_charge_type       = "PostPaid"
  vswitch_id                 = alicloud_vswitch.default.id
  security_groups            = [alicloud_security_group.default.id]
  ipv6_address_count         = 1
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = 1
}

resource "alicloud_vpc_ipv6_gateway" "default" {
  vpc_id = alicloud_vpc.default.id
}

data "alicloud_vpc_ipv6_addresses" "default" {
  associated_instance_id = alicloud_instance.default.id
  status                 = "Available"
}

resource "alicloud_vpc_ipv6_internet_bandwidth" "default" {
  ipv6_address_id      = data.alicloud_vpc_ipv6_addresses.default.addresses.0.id
  ipv6_gateway_id      = alicloud_vpc_ipv6_gateway.default.ipv6_gateway_id
  internet_charge_type = "PayByTraffic"
  bandwidth            = 1
}

resource "alicloud_cloud_firewall_asset" "ipv6" {
  internet_address = data.alicloud_vpc_ipv6_addresses.default.addresses.0.ipv6_address
  ip_version       = "6"
  depends_on       = [alicloud_vpc_ipv6_internet_bandwidth.default]
}
`
}

func testAccCloudFirewallAssetAlternateIPv6Literal(address string) (string, error) {
	parsed := net.ParseIP(address)
	if parsed == nil || parsed.To4() != nil {
		return "", fmt.Errorf("%q is not an IPv6 address", address)
	}
	ip := parsed.To16()
	if ip == nil {
		return "", fmt.Errorf("%q is not an IPv6 address", address)
	}
	groups := make([]string, 8)
	for i := range groups {
		groups[i] = fmt.Sprintf("%04x", uint16(ip[2*i])<<8|uint16(ip[2*i+1]))
	}
	expanded := strings.Join(groups, ":")
	alternate := expanded
	if alternate == address {
		alternate = parsed.String()
	}
	if alternate == address {
		alternate = strings.ToUpper(expanded)
	}
	if alternate == address {
		return "", fmt.Errorf("cannot produce an equivalent but distinct literal for %q", address)
	}
	return alternate, nil
}

// ---- unit test scaffolding ----
//
// The resource is exercised through the public factory and the Framework
// Configure hook against a local HTTP endpoint, so the assertions cover the
// parameters that are signed and sent and the response shape that is mapped
// back into the state.

type cloudFirewallAssetRecorder struct {
	mu      sync.Mutex
	actions []string
	forms   []url.Values
}

func (r *cloudFirewallAssetRecorder) record(action string, form url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions = append(r.actions, action)
	r.forms = append(r.forms, form)
}

func (r *cloudFirewallAssetRecorder) actionList() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.actions...)
}

func (r *cloudFirewallAssetRecorder) formsByAction(action string) []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []url.Values
	for i, recorded := range r.actions {
		if recorded == action {
			result = append(result, r.forms[i])
		}
	}
	return result
}

// cloudFirewallAssetTestClient builds a real connectivity client against a
// local HTTP server. The handler receives the 1-based attempt number of the
// action so a test can fail a call and then let the retry succeed.
func cloudFirewallAssetTestClient(t *testing.T, handler func(action string, form url.Values, attempt int) (int, interface{}), configure ...func(*connectivity.Config, string)) (*connectivity.AliyunClient, *cloudFirewallAssetRecorder) {
	t.Helper()
	return cloudFirewallAssetTestClientWithRequest(t, func(action string, form url.Values, attempt int, request *http.Request) (int, interface{}) {
		return handler(action, form, attempt)
	}, configure...)
}

func cloudFirewallAssetTestClientWithRequest(t *testing.T, handler func(action string, form url.Values, attempt int, request *http.Request) (int, interface{}), configure ...func(*connectivity.Config, string)) (*connectivity.AliyunClient, *cloudFirewallAssetRecorder) {
	t.Helper()
	recorder := &cloudFirewallAssetRecorder{}
	attempts := map[string]int{}
	var attemptsMu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		recorder.record(action, r.Form)
		attemptsMu.Lock()
		attempts[action]++
		attempt := attempts[action]
		attemptsMu.Unlock()
		status, body := handler(action, r.Form, attempt, r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		switch body := body.(type) {
		case nil:
		case string:
			// A raw string is written verbatim so a test can return a body that
			// cannot be decoded.
			if _, err := w.Write([]byte(body)); err != nil {
				t.Error(err)
			}
		default:
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &connectivity.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		AccountId: cloudFirewallAssetTestAccountId,
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	for _, apply := range configure {
		apply(config, server.URL)
	}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cloudfw", endpoint)
	return client, recorder
}

func newCloudFirewallAssetUnitResource(t *testing.T, apiClient *connectivity.AliyunClient, readTimeout ...time.Duration) fwresource.Resource {
	t.Helper()
	r := cloudfirewall.NewAssetResource()
	if len(readTimeout) > 0 {
		r = cloudfirewall.NewAssetResourceWithReadTimeout(readTimeout[0])
	}
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func cloudFirewallAssetSchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}

// cloudFirewallAssetValue builds a plan/state value: every attribute is null
// unless overridden.
func cloudFirewallAssetValue(objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func cloudFirewallAssetTimeoutsValue(t *testing.T, objType tftypes.Object, create string) tftypes.Value {
	t.Helper()
	attrType, ok := objType.AttributeTypes["timeouts"]
	if !ok {
		t.Fatal("the schema has no timeouts block")
	}
	timeoutsType, ok := attrType.(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts is %T, want tftypes.Object", attrType)
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, inner := range timeoutsType.AttributeTypes {
		values[name] = tftypes.NewValue(inner, nil)
	}
	if _, ok := timeoutsType.AttributeTypes["create"]; !ok {
		t.Fatal("the timeouts block has no create attribute")
	}
	values["create"] = tftypes.NewValue(tftypes.String, create)
	return tftypes.NewValue(timeoutsType, values)
}

func cloudFirewallAssetDeleteTimeoutsValue(t *testing.T, objType tftypes.Object, delete string) tftypes.Value {
	t.Helper()
	attrType, ok := objType.AttributeTypes["timeouts"]
	if !ok {
		t.Fatal("the schema has no timeouts block")
	}
	timeoutsType, ok := attrType.(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts is %T, want tftypes.Object", attrType)
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, inner := range timeoutsType.AttributeTypes {
		values[name] = tftypes.NewValue(inner, nil)
	}
	if _, ok := timeoutsType.AttributeTypes["delete"]; !ok {
		t.Fatal("the timeouts block has no delete attribute")
	}
	values["delete"] = tftypes.NewValue(tftypes.String, delete)
	return tftypes.NewValue(timeoutsType, values)
}

func cloudFirewallAssetStateString(t *testing.T, state tfsdk.State, name string) (value string, isNull bool) {
	t.Helper()
	var v types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if v.IsNull() || v.IsUnknown() {
		return "", true
	}
	return v.ValueString(), false
}

func cloudFirewallAssetStateInt64(t *testing.T, state tfsdk.State, name string) (value int64, isNull bool) {
	t.Helper()
	var v types.Int64
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if v.IsNull() || v.IsUnknown() {
		return 0, true
	}
	return v.ValueInt64(), false
}

// cloudFirewallAssetFormList returns the values of a repeated RPC parameter,
// whatever suffix the flattener gave its elements.
func cloudFirewallAssetFormList(form url.Values, name string) []string {
	var values []string
	for key, list := range form {
		if key == name || strings.HasPrefix(key, name+".") {
			values = append(values, list...)
		}
	}
	return values
}

func cloudFirewallAssetAsset(address, status string) map[string]interface{} {
	return map[string]interface{}{
		"InternetAddress": address,
		"ProtectStatus":   status,
		"RegionID":        "cn-hangzhou",
	}
}

func cloudFirewallAssetPage(total interface{}, assets ...map[string]interface{}) map[string]interface{} {
	items := make([]interface{}, 0, len(assets))
	for _, asset := range assets {
		items = append(items, asset)
	}
	return map[string]interface{}{"TotalCount": total, "Assets": items}
}

// The collection read retries the transient ErrorDBSelect.

func TestUnitAliCloudCloudFirewallAssetReadRetriesDatabaseError(t *testing.T) {
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		if attempt == 1 {
			return http.StatusBadRequest, map[string]interface{}{
				"Code": "ErrorDBSelect", "Message": "internal database error", "RequestId": "req-db-1",
			}
		}
		return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset("203.0.113.10", "open"))
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "203.0.113.10"),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read must recover from ErrorDBSelect: %v", readResp.Diagnostics)
	}
	if got := len(recorder.formsByAction("DescribeAssetList")); got != 2 {
		t.Fatalf("DescribeAssetList calls = %d, want 2", got)
	}
	if status, _ := cloudFirewallAssetStateString(t, readResp.State, "protect_status"); status != "open" {
		t.Fatalf("protect_status = %q, want open", status)
	}
}

func TestUnitAliCloudCloudFirewallAssetReadDoesNotRetryOtherClientErrors(t *testing.T) {
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		return http.StatusBadRequest, map[string]interface{}{
			"Code": "InvalidParameter", "Message": "the request is not valid", "RequestId": "req-bad-1",
		}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "203.0.113.10"),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if !readResp.Diagnostics.HasError() {
		t.Fatal("a decoded 400 that is not ErrorDBSelect must fail the read")
	}
	if got := len(recorder.formsByAction("DescribeAssetList")); got != 1 {
		t.Fatalf("DescribeAssetList calls = %d, want 1 (other 4xx are not retried)", got)
	}
}

func TestUnitAliCloudCloudFirewallAssetReadCancelsRequestAtDeadline(t *testing.T) {
	const address = "203.0.113.10"
	for _, operation := range []string{"read", "update"} {
		t.Run(operation, func(t *testing.T) {
			requestCancelled := make(chan struct{}, 1)
			apiClient, _ := cloudFirewallAssetTestClientWithRequest(t, func(action string, form url.Values, attempt int, request *http.Request) (int, interface{}) {
				if action != "DescribeAssetList" {
					return http.StatusOK, map[string]interface{}{}
				}
				select {
				case <-request.Context().Done():
					requestCancelled <- struct{}{}
					return http.StatusRequestTimeout, map[string]interface{}{"Code": "RequestTimeout", "Message": "cancelled"}
				case <-time.After(5 * time.Second):
					return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(address, "open"))
				}
			})
			r := newCloudFirewallAssetUnitResource(t, apiClient, 20*time.Millisecond)
			resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
			stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
				"id":               tftypes.NewValue(tftypes.String, address),
				"internet_address": tftypes.NewValue(tftypes.String, address),
				"ip_version":       tftypes.NewValue(tftypes.String, "4"),
			})
			started := time.Now()
			if operation == "read" {
				resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
				r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
				if !resp.Diagnostics.HasError() {
					t.Fatal("the read must fail at the actual HTTP deadline")
				}
			} else {
				resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
				r.Update(context.Background(), fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: stateValue}, State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
				if !resp.Diagnostics.HasError() {
					t.Fatal("the update must fail at the actual HTTP deadline")
				}
			}
			if elapsed := time.Since(started); elapsed > time.Second {
				t.Fatalf("the request outlasted the 20ms deadline: %s", elapsed)
			}
			select {
			case <-requestCancelled:
			case <-time.After(time.Second):
				t.Fatal("the HTTP request was not cancelled at the deadline")
			}
		})
	}
}

// ---- Create: request shape (wire) and unknown write outcome ----

func TestUnitAliCloudCloudFirewallAssetCreateRequestShape(t *testing.T) {
	const (
		address   = "203.0.113.10"
		memberUid = int64(1511928242963727)
	)
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		switch action {
		case "PutEnableFwSwitch":
			return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
		case "DescribeAssetList":
			asset := cloudFirewallAssetAsset(address, "open")
			asset["IpVersion"] = 4
			asset["MemberUid"] = memberUid
			asset["ResourceInstanceId"] = "eip-test"
			return http.StatusOK, cloudFirewallAssetPage(1, asset)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"internet_address": tftypes.NewValue(tftypes.String, address),
		"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		"member_uid":       tftypes.NewValue(tftypes.Number, memberUid),
	})
	req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	enableForms := recorder.formsByAction("PutEnableFwSwitch")
	if len(enableForms) != 1 {
		t.Fatalf("PutEnableFwSwitch calls = %v", recorder.actionList())
	}
	enable := enableForms[0]
	if got := cloudFirewallAssetFormList(enable, "IpaddrList"); len(got) != 1 || got[0] != address {
		t.Fatalf("IpaddrList = %v, want [%s]", got, address)
	}
	if got := enable.Get("IpVersion"); got != "4" {
		t.Fatalf("IpVersion = %q, want 4", got)
	}
	if got := enable.Get("MemberUid"); got != fmt.Sprint(memberUid) {
		t.Fatalf("MemberUid = %q, want %d", got, memberUid)
	}
	if enable.Get("ClientToken") == "" {
		t.Fatal("ClientToken is missing")
	}
	describeForms := recorder.formsByAction("DescribeAssetList")
	if len(describeForms) == 0 {
		t.Fatalf("DescribeAssetList was not called: %v", recorder.actionList())
	}
	if got := describeForms[0].Get("SearchItem"); got != address {
		t.Fatalf("SearchItem = %q, want %s", got, address)
	}
	if got := describeForms[0].Get("MemberUid"); got != fmt.Sprint(memberUid) {
		t.Fatalf("DescribeAssetList MemberUid = %q, want %d", got, memberUid)
	}
	if got := describeForms[0].Get("IpVersion"); got != "4" {
		t.Fatalf("DescribeAssetList IpVersion = %q, want 4", got)
	}
	if got, _ := cloudFirewallAssetStateString(t, resp.State, "ip_version"); got != "4" {
		t.Fatalf("state ip_version = %q, want 4", got)
	}
	if got, _ := cloudFirewallAssetStateInt64(t, resp.State, "member_uid"); got != memberUid {
		t.Fatalf("state member_uid = %d, want %d", got, memberUid)
	}
	if got, _ := cloudFirewallAssetStateString(t, resp.State, "resource_instance_id"); got != "eip-test" {
		t.Fatalf("state resource_instance_id = %q", got)
	}
}

func TestUnitAliCloudCloudFirewallAssetCreateUnknownOutcomeKeepsIdentity(t *testing.T) {
	const address = "203.0.113.10"

	t.Run("undecodable response", func(t *testing.T) {
		apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			if action == "PutEnableFwSwitch" {
				// A 5xx body that cannot be decoded: the switch may or may not
				// have been applied.
				return http.StatusServiceUnavailable, "proxy error"
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, address),
		})
		req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(context.Background(), req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the failed switch")
		}
		if got, _ := cloudFirewallAssetStateString(t, resp.State, "id"); got != address {
			t.Fatalf("a failed write with an unknown outcome must keep the planned identity, id = %q", got)
		}
		if got, _ := cloudFirewallAssetStateString(t, resp.State, "internet_address"); got != address {
			t.Fatalf("internet_address = %q, want %s", got, address)
		}
	})

	t.Run("decoded rejection keeps no identity", func(t *testing.T) {
		apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			if action == "PutEnableFwSwitch" {
				// A terminal business code proves that the switch was not applied.
				return http.StatusBadRequest, map[string]interface{}{
					"Code": "ErrorInstanceStatusNotNormal", "Message": "instance status is not normal",
				}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, address),
		})
		req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(context.Background(), req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the rejected switch")
		}
		if got, isNull := cloudFirewallAssetStateString(t, resp.State, "id"); !isNull {
			t.Fatalf("an explicit rejection must not persist an identity, id = %q", got)
		}
	})

	for name, terminal := range map[string]struct {
		status int
		body   interface{}
	}{
		"decoded rejection after earlier unknown": {
			status: http.StatusBadRequest,
			body:   map[string]interface{}{"Code": "ErrorInstanceStatusNotNormal", "Message": "instance status is not normal"},
		},
		"abnormal response after earlier unknown": {
			status: http.StatusOK,
			body:   map[string]interface{}{"AbnormalResourceStatusList": []string{"ErrorInstanceStatusNotNormal"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				if action == "PutEnableFwSwitch" {
					if attempt == 1 {
						return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
					}
					return terminal.status, terminal.body
				}
				return http.StatusOK, map[string]interface{}{}
			})
			r := newCloudFirewallAssetUnitResource(t, apiClient)
			resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
			planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
				"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"internet_address": tftypes.NewValue(tftypes.String, address),
			})
			req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("Create must report the terminal rejection")
			}
			if got := len(recorder.formsByAction("PutEnableFwSwitch")); got != 2 {
				t.Fatalf("PutEnableFwSwitch calls = %d, want 2", got)
			}
			if got, _ := cloudFirewallAssetStateString(t, resp.State, "id"); got != address {
				t.Fatalf("an earlier unknown outcome must survive the terminal rejection, id = %q", got)
			}
		})
	}

	// The two short-budget cases below keep the identity whatever the terminal
	// error is: with the write budget tied to the operation deadline the last
	// error is either the transient business code or the context deadline, and
	// both mean the switch may have been applied.
	t.Run("exhausted write budget", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			if action == "PutEnableFwSwitch" {
				return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"timeouts":         cloudFirewallAssetTimeoutsValue(t, objType, "1s"),
		})
		req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(context.Background(), req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the exhausted budget")
		}
		if len(recorder.formsByAction("PutEnableFwSwitch")) == 0 {
			t.Fatal("the switch request was never sent")
		}
		if got, _ := cloudFirewallAssetStateString(t, resp.State, "id"); got != address {
			t.Fatalf("an exhausted write budget must keep the planned identity, id = %q", got)
		}
	})

	t.Run("idempotent token still processing", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			if action == "PutEnableFwSwitch" {
				// The earlier attempt is still being processed, so the switch may
				// already be applied even though the budget runs out.
				return http.StatusConflict, map[string]interface{}{
					"Code": "IdempotentToken.Processing", "Message": "the request is still being processed",
				}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"timeouts":         cloudFirewallAssetTimeoutsValue(t, objType, "1s"),
		})
		req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(context.Background(), req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the failed switch")
		}
		if len(recorder.formsByAction("PutEnableFwSwitch")) == 0 {
			t.Fatal("the switch request was never sent")
		}
		if got, _ := cloudFirewallAssetStateString(t, resp.State, "id"); got != address {
			t.Fatalf("a still-processing token must keep the planned identity, id = %q", got)
		}
	})
}

func TestUnitAliCloudCloudFirewallAssetCreateUnknownOutcomePreservesDiagnostics(t *testing.T) {
	const address = "203.0.113.10"
	for name, terminal := range map[string]struct {
		status int
		body   interface{}
	}{
		"decoded rejection": {
			status: http.StatusBadRequest,
			body:   map[string]interface{}{"Code": "ErrorInstanceStatusNotNormal", "Message": "instance status is not normal"},
		},
		"abnormal response": {
			status: http.StatusOK,
			body:   map[string]interface{}{"AbnormalResourceStatusList": []string{"ErrorInstanceStatusNotNormal"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				if action == "PutEnableFwSwitch" {
					if attempt == 1 {
						return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
					}
					return terminal.status, terminal.body
				}
				return http.StatusOK, map[string]interface{}{}
			})
			r := newCloudFirewallAssetUnitResource(t, apiClient)
			resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
			planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
				"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"internet_address": tftypes.NewValue(tftypes.String, address),
			})
			req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
			resp.State.Schema = fwschema.Schema{}

			r.Create(context.Background(), req, resp)

			if got := resp.Diagnostics.ErrorsCount(); got < 2 {
				t.Fatalf("state and terminal RPC failures must both be reported, got %d diagnostics: %v", got, resp.Diagnostics)
			}
			if diagnostics := fmt.Sprint(resp.Diagnostics); !strings.Contains(diagnostics, "PutEnableFwSwitch") {
				t.Fatalf("the terminal RPC diagnostic was suppressed: %v", resp.Diagnostics)
			}
		})
	}
}

// A transient switch failure is retried with the same logical request, so the
// classification that keeps the identity on a final transient failure shares
// its predicate with this path.
func TestUnitAliCloudCloudFirewallAssetCreateRetriesTransientFailure(t *testing.T) {
	const address = "203.0.113.10"
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		switch action {
		case "PutEnableFwSwitch":
			if attempt == 1 {
				return http.StatusConflict, map[string]interface{}{
					"Code": "IdempotentToken.Processing", "Message": "the request is still being processed",
				}
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
		case "DescribeAssetList":
			return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(address, "open"))
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"internet_address": tftypes.NewValue(tftypes.String, address),
	})
	req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must retry a still-processing token: %v", resp.Diagnostics)
	}
	forms := recorder.formsByAction("PutEnableFwSwitch")
	if len(forms) != 2 {
		t.Fatalf("PutEnableFwSwitch calls = %d, want 2", len(forms))
	}
	if forms[0].Get("ClientToken") != forms[1].Get("ClientToken") {
		t.Fatal("a retried attempt must repeat the same ClientToken")
	}
	if got, _ := cloudFirewallAssetStateString(t, resp.State, "id"); got != address {
		t.Fatalf("state id = %q, want %s", got, address)
	}
}

// The collection read has discrimination.

func TestUnitAliCloudCloudFirewallAssetReadSelectsExactAssetAcrossPages(t *testing.T) {
	const target = "203.0.113.77"
	other := func(i int) map[string]interface{} {
		return map[string]interface{}{
			"InternetAddress":    fmt.Sprintf("198.51.100.%d", i),
			"ProtectStatus":      "open",
			"ResourceInstanceId": fmt.Sprintf("eip-other-%d", i),
		}
	}
	targetAsset := map[string]interface{}{
		"InternetAddress":    target,
		"ProtectStatus":      "open",
		"ResourceInstanceId": "eip-target",
	}
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		if attempt == 1 {
			// A full page of other assets: the target is not on it.
			assets := make([]map[string]interface{}, 0, 50)
			for i := 1; i <= 50; i++ {
				assets = append(assets, other(i))
			}
			return http.StatusOK, cloudFirewallAssetPage(60, assets...)
		}
		return http.StatusOK, cloudFirewallAssetPage(60, other(51), targetAsset)
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, target),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", readResp.Diagnostics)
	}
	if got, _ := cloudFirewallAssetStateString(t, readResp.State, "resource_instance_id"); got != "eip-target" {
		t.Fatalf("the read must return the asset whose address equals the id, got resource_instance_id %q", got)
	}
	forms := recorder.formsByAction("DescribeAssetList")
	if len(forms) != 2 {
		t.Fatalf("DescribeAssetList calls = %d, want 2 (a full page must not stop the read)", len(forms))
	}
	if forms[0].Get("CurrentPage") != "1" || forms[1].Get("CurrentPage") != "2" {
		t.Fatalf("pages = %q, %q", forms[0].Get("CurrentPage"), forms[1].Get("CurrentPage"))
	}
	if forms[0].Get("SearchItem") != target {
		t.Fatalf("SearchItem = %q, want %s", forms[0].Get("SearchItem"), target)
	}
}

func TestUnitAliCloudCloudFirewallAssetReadIgnoresInvalidTotalCount(t *testing.T) {
	const target = "203.0.113.77"
	for _, test := range []struct {
		name  string
		total interface{}
	}{
		{name: "null", total: nil},
		{name: "empty string", total: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				if action != "DescribeAssetList" {
					return http.StatusOK, map[string]interface{}{}
				}
				if attempt == 1 {
					assets := make([]map[string]interface{}, 0, 50)
					for i := 1; i <= 50; i++ {
						assets = append(assets, cloudFirewallAssetAsset(fmt.Sprintf("198.51.100.%d", i), "open"))
					}
					return http.StatusOK, cloudFirewallAssetPage(test.total, assets...)
				}
				return http.StatusOK, cloudFirewallAssetPage(test.total, cloudFirewallAssetAsset(target, "open"))
			})
			r := newCloudFirewallAssetUnitResource(t, apiClient)
			resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
			stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, target),
			})
			readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			r.Read(context.Background(), readReq, readResp)

			if readResp.Diagnostics.HasError() {
				t.Fatalf("an invalid TotalCount must not hide a target on a later page: %v", readResp.Diagnostics)
			}
			if got, _ := cloudFirewallAssetStateString(t, readResp.State, "internet_address"); got != target {
				t.Fatalf("internet_address = %q, want %s", got, target)
			}
			forms := recorder.formsByAction("DescribeAssetList")
			if len(forms) != 2 || forms[0].Get("CurrentPage") != "1" || forms[1].Get("CurrentPage") != "2" {
				t.Fatalf("the read must use the short-page fallback for an invalid TotalCount: %v", forms)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallAssetReadContinuesAfterShortPage(t *testing.T) {
	const target = "203.0.113.77"
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		switch attempt {
		case 1:
			return http.StatusOK, cloudFirewallAssetPage(60, cloudFirewallAssetAsset("198.51.100.1", "open"))
		case 2:
			assets := make([]map[string]interface{}, 0, 50)
			for i := 2; i <= 51; i++ {
				assets = append(assets, cloudFirewallAssetAsset(fmt.Sprintf("198.51.100.%d", i), "open"))
			}
			return http.StatusOK, cloudFirewallAssetPage(60, assets...)
		default:
			return http.StatusOK, cloudFirewallAssetPage(60, cloudFirewallAssetAsset(target, "open"))
		}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, target),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("short-page history must not hide a target on a later page: %v", readResp.Diagnostics)
	}
	if got, _ := cloudFirewallAssetStateString(t, readResp.State, "internet_address"); got != target {
		t.Fatalf("internet_address = %q, want %s", got, target)
	}
	forms := recorder.formsByAction("DescribeAssetList")
	if len(forms) != 3 || forms[0].Get("CurrentPage") != "1" || forms[1].Get("CurrentPage") != "2" || forms[2].Get("CurrentPage") != "3" {
		t.Fatalf("the read must exhaust the pages indicated by TotalCount: %v", forms)
	}
}

func TestUnitAliCloudCloudFirewallAssetReadNotFoundAfterShortPageHistory(t *testing.T) {
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		return http.StatusOK, cloudFirewallAssetPage(2, cloudFirewallAssetAsset("198.51.100.9", "open"))
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "203.0.113.99"),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("a missing target after complete traversal is not an error: %v", readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatal("a missing target must be removed only after the short-page history is exhausted")
	}
	forms := recorder.formsByAction("DescribeAssetList")
	if len(forms) != 2 || forms[0].Get("CurrentPage") != "1" || forms[1].Get("CurrentPage") != "2" {
		t.Fatalf("the read must stop after consuming TotalCount rows: %v", forms)
	}
}

func TestUnitAliCloudCloudFirewallAssetReadNotFoundWithOtherAssets(t *testing.T) {
	apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset("198.51.100.9", "open"))
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "203.0.113.99"),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("a missing target is not an error: %v", readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatal("a missing target must be removed from the state even when other assets are listed")
	}
}

// The computed attributes are mapped, including the empty ones.

func TestUnitAliCloudCloudFirewallAssetReadMapsOptionalAttributes(t *testing.T) {
	const address = "203.0.113.10"
	full := map[string]interface{}{
		"InternetAddress":    address,
		"ProtectStatus":      "open",
		"AliUid":             int64(1511928242963727),
		"BindInstanceId":     "i-bp1example",
		"BindInstanceName":   "web-server",
		"IntranetAddress":    "10.0.0.5",
		"Name":               "asset-name",
		"Note":               "asset-note",
		"RegionID":           "cn-hangzhou",
		"RegionStatus":       "enable",
		"ResourceInstanceId": "eip-bp1example",
		"ResourceType":       "EIP",
		"SgStatus":           "unsupport",
		"SgStatusTime":       int64(1712345678),
		"SyncStatus":         "enable",
		"Type":               "eip",
		"IpVersion":          4,
	}

	read := func(t *testing.T, asset map[string]interface{}) tfsdk.State {
		t.Helper()
		apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			if action != "DescribeAssetList" {
				return http.StatusOK, map[string]interface{}{}
			}
			return http.StatusOK, cloudFirewallAssetPage(1, asset)
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, address),
		})
		req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		return resp.State
	}

	t.Run("populated", func(t *testing.T) {
		state := read(t, full)
		want := map[string]string{
			"bind_instance_id":     "i-bp1example",
			"bind_instance_name":   "web-server",
			"intranet_address":     "10.0.0.5",
			"name":                 "asset-name",
			"note":                 "asset-note",
			"region_status":        "enable",
			"sg_status":            "unsupport",
			"sync_status":          "enable",
			"type":                 "eip",
			"resource_type":        "EIP",
			"region_id":            "cn-hangzhou",
			"resource_instance_id": "eip-bp1example",
			"protect_status":       "open",
		}
		for name, expected := range want {
			if got, isNull := cloudFirewallAssetStateString(t, state, name); isNull || got != expected {
				t.Fatalf("%s = %q (null=%v), want %q", name, got, isNull, expected)
			}
		}
		if got, isNull := cloudFirewallAssetStateInt64(t, state, "sg_status_time"); isNull || got != 1712345678 {
			t.Fatalf("sg_status_time = %d (null=%v)", got, isNull)
		}
		if got, isNull := cloudFirewallAssetStateInt64(t, state, "ali_uid"); isNull || got != 1511928242963727 {
			t.Fatalf("ali_uid = %d (null=%v)", got, isNull)
		}
	})

	t.Run("returned empty stays empty", func(t *testing.T) {
		empty := map[string]interface{}{
			"InternetAddress": address, "ProtectStatus": "open",
			"BindInstanceId": "", "BindInstanceName": "", "IntranetAddress": "", "Name": "", "Note": "",
		}
		state := read(t, empty)
		for _, name := range []string{"bind_instance_id", "bind_instance_name", "intranet_address", "name", "note"} {
			if got, isNull := cloudFirewallAssetStateString(t, state, name); isNull {
				t.Fatalf("%s is null, but the response returned it as an empty string", name)
			} else if got != "" {
				t.Fatalf("%s = %q, want an empty string", name, got)
			}
		}
	})

	t.Run("omitted stays null", func(t *testing.T) {
		omitted := map[string]interface{}{"InternetAddress": address, "ProtectStatus": "open"}
		state := read(t, omitted)
		for _, name := range []string{"bind_instance_id", "bind_instance_name", "intranet_address", "name", "note"} {
			if got, isNull := cloudFirewallAssetStateString(t, state, name); !isNull {
				t.Fatalf("%s = %q, want null because the response omitted it", name, got)
			}
		}
	})
}

// ---- int64 UIDs retain digits beyond the float64 exact range ----

func TestUnitAliCloudCloudFirewallAssetReadPreservesLargeUids(t *testing.T) {
	const (
		address  = "203.0.113.10"
		largeUid = int64(9007199254740993)
	)
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		return http.StatusOK, fmt.Sprintf(`{"TotalCount":1,"Assets":[{"InternetAddress":%q,"ProtectStatus":"open","AliUid":%d,"MemberUid":%d,"IpVersion":4}]}`, address, largeUid, largeUid)
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, address),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", readResp.Diagnostics)
	}
	if got, isNull := cloudFirewallAssetStateInt64(t, readResp.State, "ali_uid"); isNull || got != largeUid {
		t.Fatalf("ali_uid = %d (null=%v), want %d", got, isNull, largeUid)
	}
	if got, isNull := cloudFirewallAssetStateInt64(t, readResp.State, "member_uid"); isNull || got != largeUid {
		t.Fatalf("member_uid = %d (null=%v), want %d", got, isNull, largeUid)
	}

	secondReq := fwresource.ReadRequest{State: readResp.State}
	secondResp := &fwresource.ReadResponse{State: readResp.State}
	r.Read(context.Background(), secondReq, secondResp)
	if secondResp.Diagnostics.HasError() {
		t.Fatalf("the read in the returned member scope failed: %v", secondResp.Diagnostics)
	}
	forms := recorder.formsByAction("DescribeAssetList")
	if len(forms) != 2 {
		t.Fatalf("DescribeAssetList calls = %d, want 2", len(forms))
	}
	if got := forms[1].Get("MemberUid"); got != fmt.Sprint(largeUid) {
		t.Fatalf("the next read sent MemberUid %q, want %d", got, largeUid)
	}
}

// An equivalent IPv6 literal keeps its identity.

func TestUnitAliCloudCloudFirewallAssetImportEquivalentIpv6(t *testing.T) {
	const configured = "2001:0db8::1"
	const canonical = "2001:db8::1"
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(canonical, "open"))
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	// The state right after ImportStatePassthroughID: only id is known.
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, configured),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", readResp.Diagnostics)
	}
	if got, _ := cloudFirewallAssetStateString(t, readResp.State, "id"); got != configured {
		t.Fatalf("id = %q, want the import literal %q", got, configured)
	}
	if got, _ := cloudFirewallAssetStateString(t, readResp.State, "internet_address"); got != configured {
		t.Fatalf("internet_address = %q, want the import literal %q: a canonical rewrite would plan a replacement", got, configured)
	}
	forms := recorder.formsByAction("DescribeAssetList")
	if len(forms) == 0 || forms[0].Get("SearchItem") != canonical {
		t.Fatalf("SearchItem must use the canonical form, got %v", forms)
	}
}

func TestUnitAliCloudCloudFirewallAssetRejectsInvalidAddressConfiguration(t *testing.T) {
	apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"AccountId": cloudFirewallAssetTestAccountId}
	}, func(config *connectivity.Config, endpoint string) {
		config.AccountId = ""
		config.StsEndpoint = strings.TrimPrefix(endpoint, "http://")
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	planner := r.(fwresource.ResourceWithModifyPlan)
	for name, test := range map[string]struct {
		address string
		version tftypes.Value
	}{
		"not an IP":             {address: "not-an-ip", version: tftypes.NewValue(tftypes.String, nil)},
		"private address":       {address: "10.0.0.1", version: tftypes.NewValue(tftypes.String, nil)},
		"family does not match": {address: "203.0.113.10", version: tftypes.NewValue(tftypes.String, "6")},
	} {
		t.Run(name, func(t *testing.T) {
			value := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
				"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"internet_address": tftypes.NewValue(tftypes.String, test.address),
				"ip_version":       test.version,
				"member_uid":       tftypes.NewValue(tftypes.Number, int64(1511928242963727)),
			})
			planningValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
				"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"internet_address": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"ip_version":       test.version,
				"member_uid":       tftypes.NewValue(tftypes.Number, int64(1511928242963727)),
			})
			req := fwresource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: resourceSchema, Raw: planningValue},
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: value},
			}
			resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: value}}
			planner.ModifyPlan(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("an unresolved address must be allowed to reach apply: %v", resp.Diagnostics)
			}
			applyClient, applyRecorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"AccountId": cloudFirewallAssetTestAccountId}
			}, func(config *connectivity.Config, endpoint string) {
				config.AccountId = ""
				config.StsEndpoint = strings.TrimPrefix(endpoint, "http://")
			})
			applyR := newCloudFirewallAssetUnitResource(t, applyClient)
			createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: value}}
			applyR.Create(context.Background(), fwresource.CreateRequest{
				Config: tfsdk.Config{Schema: resourceSchema, Raw: value},
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: value},
			}, createResp)
			if !createResp.Diagnostics.HasError() {
				t.Fatal("an invalid address or address family must be rejected during apply")
			}
			if calls := applyRecorder.actionList(); len(calls) != 0 {
				t.Fatalf("no RPC may be sent for invalid address configuration, got %v", calls)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallAssetImportRejectsInvalidAddress(t *testing.T) {
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	importResource, ok := r.(fwresource.ResourceWithImportState)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
	}
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	for name, test := range map[string]struct {
		address string
		version tftypes.Value
	}{
		"private address": {address: "10.0.0.1", version: tftypes.NewValue(tftypes.String, nil)},
		"not an IP":       {address: "not-an-ip", version: tftypes.NewValue(tftypes.String, nil)},
	} {
		t.Run(name, func(t *testing.T) {
			resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema}}
			importResource.ImportState(context.Background(), fwresource.ImportStateRequest{ID: test.address}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("an invalid import ID must be rejected before any RPC")
			}
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: cloudFirewallAssetValue(objType, map[string]tftypes.Value{
				"id":         tftypes.NewValue(tftypes.String, test.address),
				"ip_version": test.version,
			})}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: cloudFirewallAssetValue(objType, map[string]tftypes.Value{
				"id":         tftypes.NewValue(tftypes.String, test.address),
				"ip_version": test.version,
			})}}, readResp)
			if !readResp.Diagnostics.HasError() {
				t.Fatal("an invalid imported ID must not reach DescribeAssetList")
			}
			if got := len(recorder.actionList()); got != 0 {
				t.Fatalf("no RPC may be sent for an invalid import, got %v", got)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallAssetRequestNotFoundIsAnError(t *testing.T) {
	const address = "203.0.113.10"
	t.Run("read keeps state", func(t *testing.T) {
		apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			return http.StatusNotFound, map[string]interface{}{"Code": "InvalidAction.NotFound", "Message": "the action does not exist"}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, address),
		})
		req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), req, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a request-level 404 must be returned as an error")
		}
		if resp.State.Raw.IsNull() {
			t.Fatal("a request-level 404 must not remove the asset state")
		}
	})

	t.Run("delete does not succeed", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			return http.StatusNotFound, map[string]interface{}{"Code": "InvalidAction.NotFound", "Message": "the action does not exist"}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, address),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		})
		req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Delete(context.Background(), req, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a request-level 404 must not confirm deletion")
		}
		if got := len(recorder.formsByAction("PutDisableFwSwitch")); got != 1 {
			t.Fatalf("PutDisableFwSwitch calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("DescribeAssetList")); got != 1 {
			t.Fatalf("a rejected disable must confirm absence before failing, calls = %d", got)
		}
	})

	t.Run("delete succeeds after absence is confirmed", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutDisableFwSwitch":
				return http.StatusNotFound, map[string]interface{}{"Code": "InvalidAction.NotFound", "Message": "the action does not exist"}
			case "DescribeAssetList":
				return http.StatusOK, cloudFirewallAssetPage(0)
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, address),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		})
		req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Delete(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("a confirmed absent asset must complete deletion: %v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("PutDisableFwSwitch")); got != 1 {
			t.Fatalf("PutDisableFwSwitch calls = %d, want 1 before absence confirmation", got)
		}
		if got := len(recorder.formsByAction("DescribeAssetList")); got != 1 {
			t.Fatalf("the disable result must be reconciled by one listing, calls = %d", got)
		}
	})
}

func TestUnitAliCloudCloudFirewallAssetOwnAccountUidIsNotMemberScope(t *testing.T) {
	const (
		address = "203.0.113.10"
		ownUid  = int64(1000000000000001)
	)
	t.Run("read", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(address, "open"))
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, address),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"member_uid":       tftypes.NewValue(tftypes.Number, ownUid),
		})
		req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
		}
		forms := recorder.formsByAction("DescribeAssetList")
		if len(forms) != 1 || forms[0].Get("MemberUid") != "" {
			t.Fatalf("the running account UID must not be sent as MemberUid: %v", forms)
		}
	})

	t.Run("delete", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutDisableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-disable"}
			case "DescribeAssetList":
				return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(address, "closed"))
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, address),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
			"member_uid":       tftypes.NewValue(tftypes.Number, ownUid),
		})
		req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Delete(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete returned diagnostics: %v", resp.Diagnostics)
		}
		if got := recorder.formsByAction("PutDisableFwSwitch")[0].Get("MemberUid"); got != "" {
			t.Fatalf("the running account UID must not be sent as MemberUid: %q", got)
		}
	})

	t.Run("account identity error is returned", func(t *testing.T) {
		apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			if action == "GetCallerIdentity" {
				return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "identity unavailable"}
			}
			return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(address, "open"))
		}, func(config *connectivity.Config, endpoint string) {
			config.AccountId = ""
			config.StsEndpoint = strings.TrimPrefix(endpoint, "http://")
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, address),
		})
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("an account identity failure must be returned instead of writing an incomplete state")
		}
	})

	t.Run("identity failure happens before enable", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			if action == "GetCallerIdentity" {
				return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "identity unavailable"}
			}
			return http.StatusOK, map[string]interface{}{}
		}, func(config *connectivity.Config, endpoint string) {
			config.AccountId = ""
			config.StsEndpoint = strings.TrimPrefix(endpoint, "http://")
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, address),
		})
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
		r.Create(context.Background(), fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("an account identity failure must stop Create before enabling protection")
		}
		if got := len(recorder.formsByAction("PutEnableFwSwitch")); got != 0 {
			t.Fatalf("PutEnableFwSwitch calls = %d, want 0 before identity resolution", got)
		}
	})
}

// ---- Delete: the disable request carries the same scope ----

func TestUnitAliCloudCloudFirewallAssetDeleteRequestShape(t *testing.T) {
	const (
		address   = "203.0.113.10"
		memberUid = int64(1511928242963727)
	)
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		switch action {
		case "PutDisableFwSwitch":
			return http.StatusOK, map[string]interface{}{"RequestId": "req-disable"}
		case "DescribeAssetList":
			return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(address, "closed"))
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, address),
		"internet_address": tftypes.NewValue(tftypes.String, address),
		"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		"member_uid":       tftypes.NewValue(tftypes.Number, memberUid),
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v", resp.Diagnostics)
	}
	forms := recorder.formsByAction("PutDisableFwSwitch")
	if len(forms) != 1 {
		t.Fatalf("PutDisableFwSwitch calls = %v", recorder.actionList())
	}
	if got := cloudFirewallAssetFormList(forms[0], "IpaddrList"); len(got) != 1 || got[0] != address {
		t.Fatalf("IpaddrList = %v, want [%s]", got, address)
	}
	if got := forms[0].Get("IpVersion"); got != "4" {
		t.Fatalf("IpVersion = %q, want 4", got)
	}
	if got := forms[0].Get("MemberUid"); got != fmt.Sprint(memberUid) {
		t.Fatalf("MemberUid = %q, want %d", got, memberUid)
	}
}

func TestUnitAliCloudCloudFirewallAssetDeleteHonorsConfiguredTimeout(t *testing.T) {
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "203.0.113.10"),
		"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
		"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		"timeouts":         cloudFirewallAssetDeleteTimeoutsValue(t, objType, "1ns"),
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a 1ns delete timeout must fail before the disable request")
	}
	if got := len(recorder.formsByAction("PutDisableFwSwitch")); got != 0 {
		t.Fatalf("the 1ns timeout must prevent PutDisableFwSwitch, got %d calls", got)
	}
}

// ---- the account that runs Terraform is not a member scope ----

func TestUnitAliCloudCloudFirewallAssetOwnAccountMemberUid(t *testing.T) {
	const (
		ownUid    = int64(1000000000000001)
		memberUid = int64(1511928242963727)
	)
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	planner, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}

	planFor := func(uid tftypes.Value) tftypes.Value {
		return cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"member_uid":       uid,
		})
	}
	modifyPlan := func(t *testing.T, configValue, planValue tftypes.Value) *fwresource.ModifyPlanResponse {
		t.Helper()
		req := fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		}
		resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		planner.ModifyPlan(context.Background(), req, resp)
		return resp
	}

	t.Run("plan rejects an explicitly configured own account", func(t *testing.T) {
		own := tftypes.NewValue(tftypes.Number, ownUid)
		resp := modifyPlan(t, planFor(own), planFor(own))

		if !resp.Diagnostics.HasError() {
			t.Fatal("an explicitly configured running account UID must be rejected")
		}
		if got := resp.Diagnostics.Errors(); len(got) != 1 || !strings.Contains(got[0].Detail(), "belongs to the account running Terraform") {
			t.Fatalf("unexpected plan diagnostics: %v", resp.Diagnostics)
		}
		if got := recorder.actionList(); len(got) != 0 {
			t.Fatalf("plan rejection must not issue cloud requests: %v", got)
		}
	})

	t.Run("import-generated configuration for the same identity is accepted", func(t *testing.T) {
		own := tftypes.NewValue(tftypes.Number, ownUid)
		sameIdentity := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
			"member_uid":       own,
		})
		req := fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: sameIdentity},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: sameIdentity},
			State:  tfsdk.State{Schema: resourceSchema, Raw: sameIdentity},
		}
		resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: sameIdentity}}
		planner.ModifyPlan(context.Background(), req, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("import-generated configuration for the same identity must not be rejected: %v", resp.Diagnostics)
		}
	})

	t.Run("same identity no-op inherits the prior ip version", func(t *testing.T) {
		own := tftypes.NewValue(tftypes.Number, ownUid)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
			"member_uid":       own,
		})
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"ip_version":       tftypes.NewValue(tftypes.String, nil),
			"member_uid":       own,
		})
		req := fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: stateValue},
			State:  tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		}
		resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: stateValue}}
		planner.ModifyPlan(context.Background(), req, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a same-identity no-op with inherited ip_version must not be rejected: %v", resp.Diagnostics)
		}
	})

	t.Run("equivalent IPv6 text replacement rejects an own account", func(t *testing.T) {
		own := tftypes.NewValue(tftypes.Number, ownUid)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "2001:db8::1"),
			"internet_address": tftypes.NewValue(tftypes.String, "2001:db8::1"),
			"ip_version":       tftypes.NewValue(tftypes.String, "6"),
			"member_uid":       own,
		})
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, "2001:0db8::1"),
			"ip_version":       tftypes.NewValue(tftypes.String, "6"),
			"member_uid":       own,
		})
		req := fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: configValue},
			State:  tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		}
		resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: configValue}}
		planner.ModifyPlan(context.Background(), req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("an equivalent-but-textually-different IPv6 replacement must reject an own account during planning")
		}
		if got := recorder.actionList(); len(got) != 0 {
			t.Fatalf("IPv6 replacement rejection must not issue cloud requests: %v", got)
		}
	})

	t.Run("replacement rejects an own account already stored in state", func(t *testing.T) {
		own := tftypes.NewValue(tftypes.Number, ownUid)
		stateValue := planFor(own)
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.11"),
			"member_uid":       own,
		})
		req := fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: configValue},
			State:  tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		}
		resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: configValue}}
		planner.ModifyPlan(context.Background(), req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("replacement with an explicitly configured running account UID must be rejected")
		}
		if got := recorder.actionList(); len(got) != 0 {
			t.Fatalf("replacement rejection must not issue cloud requests: %v", got)
		}
	})

	t.Run("plan accepts a member account", func(t *testing.T) {
		member := tftypes.NewValue(tftypes.Number, memberUid)
		resp := modifyPlan(t, planFor(member), planFor(member))

		if resp.Diagnostics.HasError() {
			t.Fatalf("a member account UID must pass planning: %v", resp.Diagnostics)
		}
	})

	t.Run("a computed state value is not a configured scope", func(t *testing.T) {
		unset := planFor(tftypes.NewValue(tftypes.Number, nil))
		computed := planFor(tftypes.NewValue(tftypes.Number, ownUid))
		req := fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: unset},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: computed},
			State:  tfsdk.State{Schema: resourceSchema, Raw: computed},
		}
		resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: computed}}
		planner.ModifyPlan(context.Background(), req, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a member_uid read back into the state must not be treated as configured: %v", resp.Diagnostics)
		}
		if len(resp.RequiresReplace) != 0 {
			t.Fatalf("the running account's Computed UID must not force replacement: %v", resp.RequiresReplace)
		}
	})

	t.Run("removing a member scope plans and applies the running account scope", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutEnableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
			case "DescribeAssetList":
				asset := cloudFirewallAssetAsset("203.0.113.12", "open")
				asset["MemberUid"] = ownUid
				asset["IpVersion"] = 4
				return http.StatusOK, cloudFirewallAssetPage(1, asset)
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		planner := r.(fwresource.ResourceWithModifyPlan)
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.12"),
			"member_uid":       tftypes.NewValue(tftypes.Number, nil),
		})
		priorValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.12"),
			"member_uid":       tftypes.NewValue(tftypes.Number, memberUid),
		})
		planReq := fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: priorValue},
			State:  tfsdk.State{Schema: resourceSchema, Raw: priorValue},
		}
		planResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: priorValue}}
		planner.ModifyPlan(context.Background(), planReq, planResp)
		if planResp.Diagnostics.HasError() {
			t.Fatalf("removing a member scope must be planned: %v", planResp.Diagnostics)
		}
		var plannedMemberUid types.Int64
		if diags := planResp.Plan.GetAttribute(context.Background(), path.Root("member_uid"), &plannedMemberUid); diags.HasError() {
			t.Fatalf("reading the planned member scope: %v", diags)
		}
		if !plannedMemberUid.IsUnknown() {
			t.Fatalf("the removed member scope must be unknown after apply, got %v", plannedMemberUid)
		}
		replacement := false
		for _, p := range planResp.RequiresReplace {
			if p.String() == "member_uid" {
				replacement = true
			}
		}
		if !replacement {
			t.Fatalf("removing a member scope must force replacement: %v", planResp.RequiresReplace)
		}

		createReq := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}, Plan: planResp.Plan}
		createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planResp.Plan.Raw}}
		r.Create(context.Background(), createReq, createResp)
		if createResp.Diagnostics.HasError() {
			t.Fatalf("the replacement must apply the running account scope: %v", createResp.Diagnostics)
		}
		enableForms := recorder.formsByAction("PutEnableFwSwitch")
		if len(enableForms) != 1 || enableForms[0].Get("MemberUid") != "" {
			t.Fatalf("the replacement must not send the removed member scope: %v", enableForms)
		}
		if got, _ := cloudFirewallAssetStateInt64(t, createResp.State, "member_uid"); got != ownUid {
			t.Fatalf("state member_uid = %d, want the running account UID %d", got, ownUid)
		}
	})

	t.Run("replacement create ignores an inherited computed scope", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutEnableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
			case "DescribeAssetList":
				asset := cloudFirewallAssetAsset("203.0.113.11", "open")
				asset["MemberUid"] = ownUid
				asset["IpVersion"] = 4
				return http.StatusOK, cloudFirewallAssetPage(1, asset)
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.11"),
			"member_uid":       tftypes.NewValue(tftypes.Number, nil),
		})
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.11"),
			"member_uid":       tftypes.NewValue(tftypes.Number, ownUid),
		})
		req := fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(context.Background(), req, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("an inherited Computed member_uid must not reject replacement: %v", resp.Diagnostics)
		}
		enableForms := recorder.formsByAction("PutEnableFwSwitch")
		if len(enableForms) != 1 {
			t.Fatalf("PutEnableFwSwitch calls = %v", recorder.actionList())
		}
		if got := enableForms[0].Get("MemberUid"); got != "" {
			t.Fatalf("replacement must not send the inherited MemberUid, got %q", got)
		}
		describeForms := recorder.formsByAction("DescribeAssetList")
		if len(describeForms) == 0 || describeForms[0].Get("MemberUid") != "" {
			t.Fatalf("replacement must read in the running account scope, got %v", describeForms)
		}
	})

	t.Run("create rejects an explicitly configured own account before writing", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"member_uid":       tftypes.NewValue(tftypes.Number, ownUid),
		})
		req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(context.Background(), req, resp)

		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must reject an explicitly configured running account UID")
		}
		if got := resp.Diagnostics.Errors(); len(got) != 1 || !strings.Contains(got[0].Detail(), "belongs to the account running Terraform") {
			t.Fatalf("unexpected create diagnostics: %v", resp.Diagnostics)
		}
		if got := recorder.actionList(); len(got) != 0 {
			t.Fatalf("create rejection must not issue cloud requests: %v", got)
		}
	})

	t.Run("omitted own uid uses the running account uid", func(t *testing.T) {
		apiClient, _ := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutEnableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
			case "DescribeAssetList":
				asset := cloudFirewallAssetAsset("203.0.113.10", "open")
				asset["IpVersion"] = 4
				return http.StatusOK, cloudFirewallAssetPage(1, asset)
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"member_uid":       tftypes.NewValue(tftypes.Number, nil),
		})
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"member_uid":       tftypes.NewValue(tftypes.Number, ownUid),
		})
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
		r.Create(context.Background(), fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("an omitted member_uid with an inherited Computed UID must not be rejected: %v", resp.Diagnostics)
		}
		if got, isNull := cloudFirewallAssetStateInt64(t, resp.State, "member_uid"); isNull || got != ownUid {
			t.Fatalf("an omitted own UID must use the running account UID %d, got %d (null=%v)", ownUid, got, isNull)
		}
	})
}

// An IPv6 asset is requested and read back as version 6.

func TestUnitAliCloudCloudFirewallAssetIpv6RequestShape(t *testing.T) {
	const address = "2001:db8::10"
	t.Run("create", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutEnableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
			case "DescribeAssetList":
				asset := cloudFirewallAssetAsset(address, "open")
				asset["IpVersion"] = 6
				return http.StatusOK, cloudFirewallAssetPage(1, asset)
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, "6"),
		})
		req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

		r.Create(context.Background(), req, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
		}
		forms := recorder.formsByAction("PutEnableFwSwitch")
		if len(forms) != 1 || forms[0].Get("IpVersion") != "6" {
			t.Fatalf("PutEnableFwSwitch must send IpVersion=6, got %v", forms)
		}
		describeForms := recorder.formsByAction("DescribeAssetList")
		if len(describeForms) == 0 || describeForms[0].Get("IpVersion") != "6" {
			t.Fatalf("DescribeAssetList must send IpVersion=6, got %v", describeForms)
		}
		if got, _ := cloudFirewallAssetStateString(t, resp.State, "ip_version"); got != "6" {
			t.Fatalf("state ip_version = %q, want 6", got)
		}
	})

	t.Run("create infers the address family", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutEnableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
			case "DescribeAssetList":
				asset := cloudFirewallAssetAsset(address, "open")
				asset["IpVersion"] = 6
				return http.StatusOK, cloudFirewallAssetPage(1, asset)
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, nil),
		})
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		})
		priorValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		})
		planner := r.(fwresource.ResourceWithModifyPlan)
		planReq := fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
			State:  tfsdk.State{Schema: resourceSchema, Raw: priorValue},
		}
		planResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		planner.ModifyPlan(context.Background(), planReq, planResp)
		if planResp.Diagnostics.HasError() {
			t.Fatalf("planning the address family replacement: %v", planResp.Diagnostics)
		}
		var plannedVersion types.String
		if diags := planResp.Plan.GetAttribute(context.Background(), path.Root("ip_version"), &plannedVersion); diags.HasError() {
			t.Fatalf("reading the planned ip_version: %v", diags)
		}
		if !plannedVersion.IsUnknown() {
			t.Fatalf("an inherited address family must be unknown after apply, got %v", plannedVersion)
		}
		replacement := false
		for _, p := range planResp.RequiresReplace {
			if p.String() == "ip_version" {
				replacement = true
			}
		}
		if !replacement {
			t.Fatalf("the inherited address family must require replacement: %v", planResp.RequiresReplace)
		}
		req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}, Plan: planResp.Plan}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planResp.Plan.Raw}}
		r.Create(context.Background(), req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
		}
		forms := recorder.formsByAction("PutEnableFwSwitch")
		if len(forms) != 1 || forms[0].Get("IpVersion") != "6" {
			t.Fatalf("an omitted ip_version must replace the inherited IPv4 value with 6 for IPv6, got %v", forms)
		}
		if got, _ := cloudFirewallAssetStateString(t, resp.State, "ip_version"); got != "6" {
			t.Fatalf("state ip_version = %q, want 6", got)
		}
	})

	t.Run("null prior family becomes unknown before replacement", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutEnableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
			case "DescribeAssetList":
				return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(address, "open"))
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, nil),
		})
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, nil),
		})
		priorValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"ip_version":       tftypes.NewValue(tftypes.String, nil),
		})
		planner := r.(fwresource.ResourceWithModifyPlan)
		planResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		planner.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
			State:  tfsdk.State{Schema: resourceSchema, Raw: priorValue},
		}, planResp)
		if planResp.Diagnostics.HasError() {
			t.Fatalf("planning a null prior family: %v", planResp.Diagnostics)
		}
		var plannedVersion types.String
		if diags := planResp.Plan.GetAttribute(context.Background(), path.Root("ip_version"), &plannedVersion); diags.HasError() {
			t.Fatalf("reading the planned ip_version: %v", diags)
		}
		if !plannedVersion.IsUnknown() {
			t.Fatalf("a null prior family must become unknown before replacement, got %v", plannedVersion)
		}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planResp.Plan.Raw}}
		r.Create(context.Background(), fwresource.CreateRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}, Plan: planResp.Plan}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
		}
		forms := recorder.formsByAction("PutEnableFwSwitch")
		if len(forms) != 1 || forms[0].Get("IpVersion") != "6" {
			t.Fatalf("the null prior replacement must send IpVersion=6, got %v", forms)
		}
		if got, _ := cloudFirewallAssetStateString(t, resp.State, "ip_version"); got != "6" {
			t.Fatalf("state ip_version = %q, want the inferred value 6", got)
		}
	})

	t.Run("unknown replacement address does not preserve the prior family", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutEnableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-enable"}
			case "DescribeAssetList":
				asset := cloudFirewallAssetAsset(address, "open")
				asset["IpVersion"] = 6
				return http.StatusOK, cloudFirewallAssetPage(1, asset)
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		configValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"internet_address": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"ip_version":       tftypes.NewValue(tftypes.String, nil),
		})
		planValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"internet_address": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		})
		priorValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"internet_address": tftypes.NewValue(tftypes.String, "203.0.113.10"),
			"ip_version":       tftypes.NewValue(tftypes.String, "4"),
		})
		planner := r.(fwresource.ResourceWithModifyPlan)
		planResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		planner.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
			State:  tfsdk.State{Schema: resourceSchema, Raw: priorValue},
		}, planResp)
		if planResp.Diagnostics.HasError() {
			t.Fatalf("planning an unknown replacement address: %v", planResp.Diagnostics)
		}
		var plannedVersion types.String
		if diags := planResp.Plan.GetAttribute(context.Background(), path.Root("ip_version"), &plannedVersion); diags.HasError() {
			t.Fatalf("reading the planned ip_version: %v", diags)
		}
		if !plannedVersion.IsUnknown() {
			t.Fatalf("an unknown replacement address must not preserve the prior family, got %v", plannedVersion)
		}
		applyConfig := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, nil),
		})
		if diags := planResp.Plan.SetAttribute(context.Background(), path.Root("internet_address"), types.StringValue(address)); diags.HasError() {
			t.Fatalf("resolving the apply address: %v", diags)
		}
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planResp.Plan.Raw}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: applyConfig},
			Plan:   planResp.Plan,
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
		}
		if got, _ := cloudFirewallAssetStateString(t, resp.State, "ip_version"); got != "6" {
			t.Fatalf("state ip_version = %q, want 6", got)
		}
		forms := recorder.formsByAction("PutEnableFwSwitch")
		if len(forms) != 1 || forms[0].Get("IpVersion") != "6" {
			t.Fatalf("the resolved IPv6 replacement must send IpVersion=6, got %v", forms)
		}
	})

	t.Run("delete", func(t *testing.T) {
		apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
			switch action {
			case "PutDisableFwSwitch":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-disable"}
			case "DescribeAssetList":
				return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(address, "closed"))
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newCloudFirewallAssetUnitResource(t, apiClient)
		resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
		stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, address),
			"internet_address": tftypes.NewValue(tftypes.String, address),
			"ip_version":       tftypes.NewValue(tftypes.String, "6"),
		})
		req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

		r.Delete(context.Background(), req, resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete returned diagnostics: %v", resp.Diagnostics)
		}
		forms := recorder.formsByAction("PutDisableFwSwitch")
		if len(forms) != 1 || forms[0].Get("IpVersion") != "6" {
			t.Fatalf("PutDisableFwSwitch must send IpVersion=6, got %v", forms)
		}
	})
}

// Delete can be reached without a known ip_version (for example right after an
// import). The read that fills it must use the same address space.
func TestUnitAliCloudCloudFirewallAssetDeleteReadsMissingIpVersion(t *testing.T) {
	const address = "2001:db8::10"
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		switch action {
		case "PutDisableFwSwitch":
			return http.StatusOK, map[string]interface{}{"RequestId": "req-disable"}
		case "DescribeAssetList":
			asset := cloudFirewallAssetAsset(address, "open")
			if attempt > 1 {
				asset["ProtectStatus"] = "closed"
			}
			asset["IpVersion"] = 6
			return http.StatusOK, cloudFirewallAssetPage(1, asset)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, address),
		"internet_address": tftypes.NewValue(tftypes.String, address),
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v", resp.Diagnostics)
	}
	forms := recorder.formsByAction("PutDisableFwSwitch")
	if len(forms) != 1 || forms[0].Get("IpVersion") != "6" {
		t.Fatalf("the disable request must use the version read from the asset, got %v", forms)
	}
}

func TestUnitAliCloudCloudFirewallAssetDeleteInfersMissingIpVersion(t *testing.T) {
	const address = "2001:db8::10"
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		switch action {
		case "PutDisableFwSwitch":
			return http.StatusOK, map[string]interface{}{}
		case "DescribeAssetList":
			asset := cloudFirewallAssetAsset(address, "open")
			if attempt > 1 {
				asset["ProtectStatus"] = "closed"
			}
			delete(asset, "IpVersion")
			return http.StatusOK, cloudFirewallAssetPage(1, asset)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, address),
		"internet_address": tftypes.NewValue(tftypes.String, address),
		"ip_version":       tftypes.NewValue(tftypes.String, nil),
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v", resp.Diagnostics)
	}
	forms := recorder.formsByAction("PutDisableFwSwitch")
	if len(forms) != 1 || forms[0].Get("IpVersion") != "6" {
		t.Fatalf("the disable request must infer IPv6 when state and response omit the version, got %v", forms)
	}
}

// The stored form of an address is not documented, so a read that finds nothing
// with the canonical spelling repeats the search with the configured literal.
func TestUnitAliCloudCloudFirewallAssetReadFallsBackToConfiguredLiteral(t *testing.T) {
	const configured = "2001:0db8::1"
	const canonical = "2001:db8::1"
	apiClient, recorder := cloudFirewallAssetTestClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		if action != "DescribeAssetList" {
			return http.StatusOK, map[string]interface{}{}
		}
		if form.Get("SearchItem") == canonical {
			return http.StatusOK, cloudFirewallAssetPage(0)
		}
		return http.StatusOK, cloudFirewallAssetPage(1, cloudFirewallAssetAsset(canonical, "open"))
	})
	r := newCloudFirewallAssetUnitResource(t, apiClient)
	resourceSchema, objType := cloudFirewallAssetSchemaAndType(t, r)
	stateValue := cloudFirewallAssetValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, configured),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", readResp.Diagnostics)
	}
	if got, isNull := cloudFirewallAssetStateString(t, readResp.State, "id"); isNull {
		t.Fatal("the read must not remove a resource that the literal search finds")
	} else if got != configured {
		t.Fatalf("id = %q, want the configured literal %q", got, configured)
	}
	forms := recorder.formsByAction("DescribeAssetList")
	if len(forms) != 2 {
		t.Fatalf("DescribeAssetList calls = %d, want 2 (canonical then literal)", len(forms))
	}
	if forms[0].Get("SearchItem") != canonical || forms[1].Get("SearchItem") != configured {
		t.Fatalf("search terms = %q, %q", forms[0].Get("SearchItem"), forms[1].Get("SearchItem"))
	}
}
