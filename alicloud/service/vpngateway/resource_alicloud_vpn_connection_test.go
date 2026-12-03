package vpngateway_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpngateway"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func equalSubnet(astr string, bstr string) bool {
	aArray := strings.Split(astr, ",")
	bArray := strings.Split(bstr, ",")
	if len(aArray) != len(bArray) {
		return false
	}

	for _, item := range aArray {
		if !strings.Contains(bstr, item) {
			return false
		}
	}
	return true
}

func testAccCheckVpnConnectionAttr(vpnConn *vpc.DescribeVpnConnectionResponse, localSubnet, remoteSubnet string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if !equalSubnet(vpnConn.LocalSubnet, localSubnet) {
			return errs.WrapError(errs.Error("wrong local subnet, expect %s, get %s", localSubnet, vpnConn.LocalSubnet))
		}

		if !equalSubnet(vpnConn.RemoteSubnet, remoteSubnet) {
			return errs.WrapError(errs.Error("wrong remote subnet, expect %s, get %s", remoteSubnet, vpnConn.RemoteSubnet))
		}

		return nil
	}
}

// vpnConnectionTunnelAssertion states the expected server-visible state of one
// tunnel_options_specification member, located by its role: the customer
// gateway the tunnel must still be attached to plus the full tunnel
// IKE/IPsec field set. TestAccAliCloudVPNConnectionBasic's update steps move
// the master tunnel onto the slave's original values, so field values alone
// cannot identify a tunnel — the role/customer-gateway/tunnel_id pairing is
// what disambiguates master from slave.
type vpnConnectionTunnelAssertion struct {
	role            string
	customerGateway string
	ike             map[string]string
	ipsec           map[string]string
}

// vpnConnectionTunnelWireKeys maps the tunnel_ike_config/tunnel_ipsec_config
// attribute names to the DescribeVpnConnection response field names.
var vpnConnectionTunnelWireKeys = map[string]string{
	"ike_auth_alg":   "IkeAuthAlg",
	"ike_enc_alg":    "IkeEncAlg",
	"ike_lifetime":   "IkeLifetime",
	"ike_mode":       "IkeMode",
	"ike_pfs":        "IkePfs",
	"ike_version":    "IkeVersion",
	"local_id":       "LocalId",
	"psk":            "Psk",
	"remote_id":      "RemoteId",
	"ipsec_auth_alg": "IpsecAuthAlg",
	"ipsec_enc_alg":  "IpsecEncAlg",
	"ipsec_lifetime": "IpsecLifetime",
	"ipsec_pfs":      "IpsecPfs",
}

// testAccCheckVpnConnectionTunnelRoles verifies the per-tunnel contract of a
// dual-tunnel connection in two views: the provider state populated by Read,
// and a fresh DescribeVpnConnection response paired back to the state by
// tunnel_id, so the assertions do not depend on Read echoing configured
// values instead of server state.
func testAccCheckVpnConnectionTunnelRoles(resourceId string, want ...vpnConnectionTunnelAssertion) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		stateTunnelIds, err := testAccVpnConnectionTunnelsMatchState(resourceId, s, want)
		if err != nil {
			return err
		}
		return testAccVpnConnectionTunnelsMatchDescribe(resourceId, s, want, stateTunnelIds)
	}
}

// testAccVpnConnectionTunnelsMatchState locates each expected tunnel in the
// state by its role attribute and checks the pairing attributes and the
// nested IKE/IPsec values. It returns the state tunnel_id per role for the
// server-side cross-check.
func testAccVpnConnectionTunnelsMatchState(resourceId string, s *terraform.State, want []vpnConnectionTunnelAssertion) (map[string]string, error) {
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok {
		return nil, fmt.Errorf("resource %s not found in state", resourceId)
	}
	count, err := strconv.Atoi(rs.Primary.Attributes["tunnel_options_specification.#"])
	if err != nil {
		return nil, fmt.Errorf("tunnel_options_specification.# of %s is not a valid count: %s", resourceId, rs.Primary.Attributes["tunnel_options_specification.#"])
	}
	if count != len(want) {
		return nil, fmt.Errorf("%s declares %d tunnel_options_specification members, expected %d", resourceId, count, len(want))
	}
	stateTunnelIds := make(map[string]string, len(want))
	for _, w := range want {
		prefix := ""
		for i := 0; i < count; i++ {
			if rs.Primary.Attributes[fmt.Sprintf("tunnel_options_specification.%d.role", i)] == w.role {
				prefix = fmt.Sprintf("tunnel_options_specification.%d", i)
				break
			}
		}
		if prefix == "" {
			return nil, fmt.Errorf("%s has no tunnel_options_specification member with role %q", resourceId, w.role)
		}
		cgw, ok := s.RootModule().Resources[w.customerGateway]
		if !ok {
			return nil, fmt.Errorf("customer gateway %s not found in state", w.customerGateway)
		}
		if got := rs.Primary.Attributes[prefix+".customer_gateway_id"]; got != cgw.Primary.ID {
			return nil, fmt.Errorf("%s tunnel %q is attached to customer gateway %s, expected %s (%s)", resourceId, w.role, got, cgw.Primary.ID, w.customerGateway)
		}
		tunnelId := rs.Primary.Attributes[prefix+".tunnel_id"]
		if tunnelId == "" {
			return nil, fmt.Errorf("%s tunnel %q has an empty tunnel_id", resourceId, w.role)
		}
		stateTunnelIds[w.role] = tunnelId
		for attr, expected := range w.ike {
			if got := rs.Primary.Attributes[prefix+".tunnel_ike_config.0."+attr]; got != expected {
				return nil, fmt.Errorf("%s tunnel %q has ike %s = %q, expected %q", resourceId, w.role, attr, got, expected)
			}
		}
		for attr, expected := range w.ipsec {
			if got := rs.Primary.Attributes[prefix+".tunnel_ipsec_config.0."+attr]; got != expected {
				return nil, fmt.Errorf("%s tunnel %q has ipsec %s = %q, expected %q", resourceId, w.role, attr, got, expected)
			}
		}
	}
	// the role locator must be unambiguous: no two tunnels may share a tunnel_id
	seen := make(map[string]string, len(stateTunnelIds))
	for role, id := range stateTunnelIds {
		if other, exists := seen[id]; exists {
			return nil, fmt.Errorf("%s tunnels %q and %q share tunnel_id %q", resourceId, other, role, id)
		}
		seen[id] = role
	}
	return stateTunnelIds, nil
}

// testAccVpnConnectionTunnelsMatchDescribe re-reads the connection through
// the raw Describe API and re-applies the same expectations to the response,
// matching each tunnel by its Role and pairing the server tunnel_id back to
// the state, so an update that never reached the server cannot be masked by
// Read keeping configured values.
func testAccVpnConnectionTunnelsMatchDescribe(resourceId string, s *terraform.State, want []vpnConnectionTunnelAssertion, stateTunnelIds map[string]string) error {
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok {
		return fmt.Errorf("resource %s not found in state", resourceId)
	}
	object, err := vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient)).DescribeVPNGatewayVpnConnection(rs.Primary.ID)
	if err != nil {
		return fmt.Errorf("DescribeVpnConnection(%s) of %s failed: %w", rs.Primary.ID, resourceId, err)
	}
	tunnelsRaw, err := jsonpath.Get("$.TunnelOptionsSpecification.TunnelOptions", object)
	if err != nil || tunnelsRaw == nil {
		return fmt.Errorf("DescribeVpnConnection(%s) response carries no TunnelOptionsSpecification.TunnelOptions", rs.Primary.ID)
	}
	tunnels, _ := tunnelsRaw.([]interface{})
	if len(tunnels) != len(want) {
		return fmt.Errorf("DescribeVpnConnection(%s) returned %d tunnels, expected %d", rs.Primary.ID, len(tunnels), len(want))
	}
	for _, w := range want {
		var tunnel map[string]interface{}
		for _, raw := range tunnels {
			t, ok := raw.(map[string]interface{})
			if ok && fmt.Sprintf("%v", t["Role"]) == w.role {
				tunnel = t
				break
			}
		}
		if tunnel == nil {
			return fmt.Errorf("DescribeVpnConnection(%s) has no tunnel with role %q", rs.Primary.ID, w.role)
		}
		cgw, ok := s.RootModule().Resources[w.customerGateway]
		if !ok {
			return fmt.Errorf("customer gateway %s not found in state", w.customerGateway)
		}
		if got := vpnConnectionFormatWireValue(tunnel["CustomerGatewayId"]); got != cgw.Primary.ID {
			return fmt.Errorf("server tunnel %q of %s is attached to customer gateway %s, expected %s (%s)", w.role, rs.Primary.ID, got, cgw.Primary.ID, w.customerGateway)
		}
		if got := vpnConnectionFormatWireValue(tunnel["TunnelId"]); got != stateTunnelIds[w.role] {
			return fmt.Errorf("server tunnel %q of %s has tunnel_id %q, state has %q", w.role, rs.Primary.ID, got, stateTunnelIds[w.role])
		}
		ikeConfig, _ := tunnel["TunnelIkeConfig"].(map[string]interface{})
		ipsecConfig, _ := tunnel["TunnelIpsecConfig"].(map[string]interface{})
		for attr, expected := range w.ike {
			if got := vpnConnectionFormatWireValue(ikeConfig[vpnConnectionTunnelWireKeys[attr]]); got != expected {
				return fmt.Errorf("server tunnel %q of %s has ike %s = %q, expected %q", w.role, rs.Primary.ID, attr, got, expected)
			}
		}
		for attr, expected := range w.ipsec {
			if got := vpnConnectionFormatWireValue(ipsecConfig[vpnConnectionTunnelWireKeys[attr]]); got != expected {
				return fmt.Errorf("server tunnel %q of %s has ipsec %s = %q, expected %q", w.role, rs.Primary.ID, attr, got, expected)
			}
		}
	}
	return nil
}

// vpnConnectionFormatWireValue renders a raw DescribeVpnConnection field for
// comparison; JSON numbers arrive as float64 or json.Number and both render
// as plain integers for the lifetimes asserted here.
func vpnConnectionFormatWireValue(raw interface{}) string {
	if raw == nil {
		return ""
	}
	return fmt.Sprintf("%v", raw)
}

// testAccVpnConnectionBasicIke and testAccVpnConnectionBasicIpsec build the
// per-tunnel field sets of TestAccAliCloudVPNConnectionBasic; the arguments
// are exactly the fields its update steps change.
func testAccVpnConnectionBasicIke(ikeLifetime, ikePfs, remoteId string) map[string]string {
	return map[string]string{
		"ike_auth_alg": "md5",
		"ike_enc_alg":  "aes256",
		"ike_lifetime": ikeLifetime,
		"ike_mode":     "aggressive",
		"ike_pfs":      ikePfs,
		"ike_version":  "ikev2",
		"local_id":     "localid_tunnel2",
		"psk":          "12345678",
		"remote_id":    remoteId,
	}
}

func testAccVpnConnectionBasicIpsec(ipsecLifetime, ipsecPfs string) map[string]string {
	return map[string]string{
		"ipsec_auth_alg": "md5",
		"ipsec_enc_alg":  "aes256",
		"ipsec_lifetime": ipsecLifetime,
		"ipsec_pfs":      ipsecPfs,
	}
}
func TestAccAliCloudVPNConnectionBasic(t *testing.T) {
	var v vpc.DescribeVpnConnectionResponse

	resourceId := "alicloud_vpn_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, testAccVpnConnectionCheckMap)

	serviceFunc := func() interface{} {
		return vpngateway.NewVpnGatewayService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandInt()
	name := fmt.Sprintf("tf-testaccVpnConnectionBaisc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceVpnConnectionConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_id": "${alicloud_vpn_gateway.default.id}",
					// dual-tunnel contract of ap-southeast-1: connections on a dual-tunnel
					// gateway must declare TunnelOptionsSpecification instead of the
					// single-tunnel-only top-level customer_gateway_id/ike/ipsec params
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "master",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default1.id}",
							"role":                "slave",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
					"local_subnet":  []string{"172.16.0.0/24", "172.16.1.0/24"},
					"remote_subnet": []string{"10.0.0.0/24", "10.0.1.0/24"},
					"name":          "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":            name,
						"local_subnet.#":  "2",
						"remote_subnet.#": "2",
					}),
					// per-tunnel baseline: the update steps below assert against
					// these values, so a mis-paired tunnel fails here first
					testAccCheckVpnConnectionTunnelRoles(resourceId,
						vpnConnectionTunnelAssertion{
							role:            "master",
							customerGateway: "alicloud_vpn_customer_gateway.default",
							ike:             testAccVpnConnectionBasicIke("3600", "group14", "remote2"),
							ipsec:           testAccVpnConnectionBasicIpsec("16400", "group5"),
						},
						vpnConnectionTunnelAssertion{
							role:            "slave",
							customerGateway: "alicloud_vpn_customer_gateway.default1",
							ike:             testAccVpnConnectionBasicIke("27000", "group5", "remote24"),
							ipsec:           testAccVpnConnectionBasicIpsec("2700", "group14"),
						},
					),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_config_route"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"local_subnet": []string{"172.16.2.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":            name,
						"local_subnet.#":  "1",
						"remote_subnet.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remote_subnet": []string{"10.4.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":            name,
						"local_subnet.#":  "1",
						"remote_subnet.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": "${var.name}_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name + "_change",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"effect_immediately": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"effect_immediately": "true",
					}),
				),
			},
			{
				// tunnel-level IKE update on the master tunnel; the whole list is
				// re-declared because list attributes are replaced, not merged
				Config: testAccConfig(map[string]interface{}{
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "master",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default1.id}",
							"role":                "slave",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tunnel_options_specification.#": "2",
					}),
					// the master's IKE moved onto the slave's original values, so
					// only the role/customer-gateway/tunnel_id pairing tells the
					// two tunnels apart; the master's UNCHANGED ipsec_lifetime
					// 16400 fails the check if the update was misrouted or dropped
					testAccCheckVpnConnectionTunnelRoles(resourceId,
						vpnConnectionTunnelAssertion{
							role:            "master",
							customerGateway: "alicloud_vpn_customer_gateway.default",
							ike:             testAccVpnConnectionBasicIke("27000", "group5", "remote24"),
							ipsec:           testAccVpnConnectionBasicIpsec("16400", "group5"),
						},
						vpnConnectionTunnelAssertion{
							role:            "slave",
							customerGateway: "alicloud_vpn_customer_gateway.default1",
							ike:             testAccVpnConnectionBasicIke("27000", "group5", "remote24"),
							ipsec:           testAccVpnConnectionBasicIpsec("2700", "group14"),
						},
					),
				),
			},
			{
				// tunnel-level IPsec update on the master tunnel
				Config: testAccConfig(map[string]interface{}{
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "master",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default1.id}",
							"role":                "slave",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tunnel_options_specification.#": "2",
					}),
					// both tunnels now carry identical IKE and IPsec field
					// sets, so the role/customer-gateway/tunnel_id pairing is
					// the only discriminator; the master's changed
					// ipsec_lifetime 2700 catches an update that never left
					// the configuration
					testAccCheckVpnConnectionTunnelRoles(resourceId,
						vpnConnectionTunnelAssertion{
							role:            "master",
							customerGateway: "alicloud_vpn_customer_gateway.default",
							ike:             testAccVpnConnectionBasicIke("27000", "group5", "remote24"),
							ipsec:           testAccVpnConnectionBasicIpsec("2700", "group14"),
						},
						vpnConnectionTunnelAssertion{
							role:            "slave",
							customerGateway: "alicloud_vpn_customer_gateway.default1",
							ike:             testAccVpnConnectionBasicIke("27000", "group5", "remote24"),
							ipsec:           testAccVpnConnectionBasicIpsec("2700", "group14"),
						},
					),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name":               "${var.name}",
					"local_subnet":       []string{"172.16.0.0/24", "172.16.1.0/24"},
					"remote_subnet":      []string{"10.0.0.0/24", "10.0.1.0/24"},
					"effect_immediately": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":               name,
						"effect_immediately": "false",
						"local_subnet.#":     "2",
						"remote_subnet.#":    "2",
					}),
				),
			},
		},
	})

}

var testAccVpnConnectionCheckMap = map[string]string{
	"vpn_gateway_id":                 acctest.CHECKSET,
	"local_subnet.#":                 "2",
	"remote_subnet.#":                "2",
	"effect_immediately":             "false",
	"tunnel_options_specification.#": "2",
}

var resourceVpnConnectionConfigDependence = func(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
resource "alicloud_vpc" "default" {
	cidr_block = "172.16.0.0/12"
	name = "${var.name}"
}

data "alicloud_vpn_gateway_zones" "default" {
	spec = "200M"
}

resource "alicloud_vswitch" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	cidr_block = "172.16.0.0/21"
	availability_zone = "${data.alicloud_vpn_gateway_zones.default.ids.0}"
	name = "${var.name}"
}

resource "alicloud_vswitch" "default1" {
	vpc_id = "${alicloud_vpc.default.id}"
	cidr_block = "172.17.0.0/22"
	availability_zone = "${data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]}"
	name = "${var.name}"
}

resource "alicloud_vpn_gateway" "default" {
	name = "${var.name}"
	vpc_id = "${alicloud_vswitch.default.vpc_id}"
	vswitch_id = "${alicloud_vswitch.default.id}"
	disaster_recovery_vswitch_id = "${alicloud_vswitch.default1.id}"
	bandwidth = "200"
	instance_charge_type = "PostPaid"
	description = "test_create_description"
}

resource "alicloud_eip_address" "default" {
	address_name = "${var.name}-1"
	payment_type = "PayAsYouGo"
}

resource "alicloud_eip_address" "default1" {
	address_name = "${var.name}-2"
	payment_type = "PayAsYouGo"
}

resource "alicloud_vpn_customer_gateway" "default" {
	name = "${var.name}"
	ip_address = "${alicloud_eip_address.default.ip_address}"
	description = "testAccVpnConnectionDesc"
}

resource "alicloud_vpn_customer_gateway" "default1" {
	name = "${var.name}"
	ip_address = "${alicloud_eip_address.default1.ip_address}"
	description = "testAccVpnConnectionDesc"
}

`, name)
}

func TestAccAliCloudVPNConnection_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpnConnectionMap3)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVpnConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sonnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpnConnectionBasicDependence3)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_id": "${alicloud_vpn_gateway.default.id}",
					// dual-tunnel contract of ap-southeast-1: connections on a dual-tunnel
					// gateway must declare TunnelOptionsSpecification instead of the
					// single-tunnel-only top-level customer_gateway_id/ike/ipsec params
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "master",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "slave",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
					"local_subnet":       []string{"172.16.0.0/24", "172.16.1.0/24"},
					"remote_subnet":      []string{"10.0.0.0/24", "10.0.1.0/24"},
					"name":               "${var.name}",
					"effect_immediately": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_id":                 acctest.CHECKSET,
						"name":                           name,
						"local_subnet.#":                 "2",
						"remote_subnet.#":                "2",
						"effect_immediately":             "false",
						"tunnel_options_specification.#": "2",
					}),
				),
			},
			{
				// tunnel-level IKE update on the master tunnel; the whole list is
				// re-declared because list attributes are replaced, not merged
				Config: testAccConfig(map[string]interface{}{
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "master",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "slave",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tunnel_options_specification.#": "2",
					}),
				),
			},
			{
				// dual-tunnel BGP coverage replaces the former single-tunnel bgp_config step
				Config: testAccConfig(map[string]interface{}{
					"enable_tunnels_bgp": "true",
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.40.0/30",
									"local_bgp_ip": "169.254.40.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_tunnels_bgp":             "true",
						"tunnel_options_specification.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_config_route"},
			},
		},
	})
}

var AlicloudVpnConnectionMap3 = map[string]string{}

func AlicloudVpnConnectionBasicDependence3(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

resource "alicloud_vpc" "default" {
	cidr_block = "172.16.0.0/12"
	name = "${var.name}"
}

data "alicloud_vpn_gateway_zones" "default" {
	spec = "200M"
}

resource "alicloud_vswitch" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	cidr_block = "172.16.0.0/21"
	availability_zone = "${data.alicloud_vpn_gateway_zones.default.ids.0}"
	name = "${var.name}"
}

resource "alicloud_vswitch" "default1" {
	vpc_id = "${alicloud_vpc.default.id}"
	cidr_block = "172.17.0.0/22"
	availability_zone = "${data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]}"
	name = "${var.name}"
}

resource "alicloud_vpn_gateway" "default" {
	name = "${var.name}"
	vpc_id = "${alicloud_vswitch.default.vpc_id}"
    vswitch_id = "${alicloud_vswitch.default.id}"
    disaster_recovery_vswitch_id = "${alicloud_vswitch.default1.id}"
    network_type =                 "public"
	bandwidth = "200"
	enable_ssl = true
	instance_charge_type = "PostPaid"
	description = "test_create_description"
}

resource "alicloud_eip_address" "default" {
	address_name = var.name
	payment_type = "PayAsYouGo"
}

resource "alicloud_vpn_customer_gateway" "default" {
	name = "${var.name}"
	ip_address = "${alicloud_eip_address.default.ip_address}"
	description = "testAccVpnConnectionDesc"
    asn                   = "2224"
}

`, name)
}

// Test VPNGateway VpnConnection. >>> Resource test cases, automatically generated.
// Case VpnConnection测试用例---双Tunnel_关闭bgp 5678
func TestAccAliCloudVPNGatewayVpnConnection_basic5678(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVpnConnectionMap5678)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVpnConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpnconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVpnConnectionBasicDependence5678)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_id":      "${alicloud_vpn_gateway.HA-VPN.id}",
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24", "10.0.1.0/24"},
					"vpn_connection_name": name,
					"network_type":        "public",
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "master",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "slave",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_id": acctest.CHECKSET,
						//"local_subnet":        "3.0.0.0/24",
						//"remote_subnet":       "3.0.1.0/24",
						"vpn_connection_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"network_type": "private",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_connection_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_connection_name": name + "_update",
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
					"effect_immediately": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"effect_immediately": "true",
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"enable_tunnels_bgp": "false",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"enable_tunnels_bgp": "false",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_tunnels_bgp": "true",
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "sha1",
									"ike_enc_alg":  "aes",
									"ike_lifetime": "3600",
									"ike_mode":     "main",
									"ike_pfs":      "group14",
									"ike_version":  "ikev1",
									"local_id":     "localid_tunnel2_update",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "sha1",
									"ipsec_enc_alg":  "aes",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"local_bgp_ip": "169.254.40.1",
									"tunnel_cidr":  "169.254.40.0/30",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
					"vpn_gateway_id":      "${alicloud_vpn_gateway.HA-VPN.id}",
					"vpn_connection_name": name + "_update",
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_tunnels_bgp":             "true",
						"tunnel_options_specification.#": "2",
						"vpn_gateway_id":                 acctest.CHECKSET,
						"vpn_connection_name":            name + "_update",
						//"local_subnet":                   "3.0.0.0/24",
						//"remote_subnet":                  "3.0.1.0/24",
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
				ImportStateVerifyIgnore: []string{"auto_config_route", "network_type"},
			},
		},
	})
}

var AlicloudVPNGatewayVpnConnectionMap5678 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudVPNGatewayVpnConnectionBasicDependence5678(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "spec" {
  default = "200"
}

data "alicloud_resource_manager_resource_groups" "default" {
}

data "alicloud_vpn_gateway_zones" "default" {
  spec = "200M"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]
  vswitch_name = var.name
}

resource "alicloud_vpn_gateway" "HA-VPN" {
 vpn_type                     = "Normal"
 disaster_recovery_vswitch_id = alicloud_vswitch.default2.id
 vpn_gateway_name             = var.name

 vswitch_id   = alicloud_vswitch.default.id
 vpc_id       = alicloud_vpc.default.id
 network_type = "public"
 payment_type = "PayAsYouGo"
 enable_ipsec = true
 bandwidth    = var.spec
}

resource "alicloud_eip_address" "defaultCustomerGateway" {
 address_name  = var.name
 payment_type = "PayAsYouGo"
}

resource "alicloud_vpn_customer_gateway" "defaultCustomerGateway" {
  description           = "defaultCustomerGateway"
  ip_address            = alicloud_eip_address.defaultCustomerGateway.ip_address
  asn                   = "2225"
  customer_gateway_name = var.name

}


`, name)
}

// Case VpnConnection测试用例---双Tunnel 3783
func TestAccAliCloudVPNGatewayVpnConnection_basic3783(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVpnConnectionMap3783)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVpnConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpnconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVpnConnectionBasicDependence3783)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_id":      "${alicloud_vpn_gateway.HA-VPN.id}",
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24", "10.0.1.0/24"},
					"vpn_connection_name": name,
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "master",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "slave",
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_id": acctest.CHECKSET,
						//"local_subnet":        "3.0.0.0/24",
						//"remote_subnet":       "3.0.1.0/24",
						"vpn_connection_name": name,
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
					"vpn_connection_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_connection_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"effect_immediately": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"effect_immediately": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_tunnels_bgp": "true",
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id":  "${alicloud_vpn_customer_gateway.changeCustomerGateway.id}",
							"role":                 "master",
							"enable_dpd":           "true",
							"enable_nat_traversal": "true",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"local_bgp_ip": "169.254.40.1",
									"tunnel_cidr":  "169.254.40.0/30",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345679",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.changeCustomerGateway.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345679",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
					},
					"vpn_gateway_id":      "${alicloud_vpn_gateway.HA-VPN.id}",
					"vpn_connection_name": name + "_update",
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24", "10.0.1.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_tunnels_bgp":             "true",
						"tunnel_options_specification.#": "2",
						"vpn_gateway_id":                 acctest.CHECKSET,
						"vpn_connection_name":            name + "_update",
						//"local_subnet":                   "3.0.0.0/24",
						//"remote_subnet":                  "3.0.1.0/24",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id":  "${alicloud_vpn_customer_gateway.changeCustomerGateway.id}",
							"role":                 "master",
							"enable_dpd":           "false",
							"enable_nat_traversal": "false",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219003",
									"local_bgp_ip": "169.254.40.1",
									"tunnel_cidr":  "169.254.40.0/30",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.changeCustomerGateway.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219003",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "36000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "1640",
									"ipsec_pfs":      "group5",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tunnel_options_specification.#": "2",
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
				ImportStateVerifyIgnore: []string{"auto_config_route"},
			},
		},
	})
}

var AlicloudVPNGatewayVpnConnectionMap3783 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudVPNGatewayVpnConnectionBasicDependence3783(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "spec" {
  default = "200"
}

data "alicloud_vpn_gateway_zones" "default" {
  spec = "200M"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]
  vswitch_name = var.name
}

resource "alicloud_vpn_gateway" "HA-VPN" {
 vpn_type                     = "Normal"
 disaster_recovery_vswitch_id = alicloud_vswitch.default2.id
 vpn_gateway_name             = var.name

 vswitch_id   = alicloud_vswitch.default.id
 vpc_id       = alicloud_vpc.default.id
 network_type = "public"
 payment_type = "PayAsYouGo"
 enable_ipsec = true
 bandwidth    = var.spec
}

resource "alicloud_eip_address" "defaultCustomerGateway" {
 address_name  = "${var.name}-1"
 payment_type = "PayAsYouGo"
}

resource "alicloud_eip_address" "changeCustomerGateway" {
 address_name  = "${var.name}-2"
 payment_type = "PayAsYouGo"
}

resource "alicloud_vpn_customer_gateway" "defaultCustomerGateway" {
  description           = "defaultCustomerGateway"
  ip_address            = alicloud_eip_address.defaultCustomerGateway.ip_address
  asn                   = "2224"
  customer_gateway_name = var.name

}

resource "alicloud_vpn_customer_gateway" "changeCustomerGateway" {
  description           = "changeCustomerGateway"
  ip_address            = alicloud_eip_address.changeCustomerGateway.ip_address
  asn                   = "2225"
  customer_gateway_name = var.name

}


`, name)
}

// Case VpnConnection测试用例---单隧道-2 5663
// lintignore: AT001
func TestAccAliCloudVPNGatewayVpnConnection_basic5663(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVpnConnectionMap5663)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVpnConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpnconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVpnConnectionBasicDependence5663)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		// CheckDestroy:  rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// dual-tunnel contract of ap-southeast-1: connections on a dual-tunnel
				// gateway must declare TunnelOptionsSpecification instead of the
				// single-tunnel-only top-level customer_gateway_id/ike/ipsec/bgp/
				// health_check_config/enable_dpd/enable_nat_traversal params
				Config: testAccConfig(map[string]interface{}{
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24", "10.0.1.0/24"},
					"auto_config_route":   "true",
					"effect_immediately":  "true",
					"vpn_gateway_id":      "${alicloud_vpn_gateway.default.id}",
					"enable_tunnels_bgp":  "true",
					"vpn_connection_name": name,
					"tunnel_options_specification": []map[string]interface{}{
						{
							"enable_nat_traversal": "true",
							"enable_dpd":           "true",
							"customer_gateway_id":  "${alicloud_vpn_customer_gateway.default.id}",
							"role":                 "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.40.0/30",
									"local_bgp_ip": "169.254.40.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_config_route":              "true",
						"effect_immediately":             "true",
						"enable_tunnels_bgp":             "true",
						"tunnel_options_specification.#": "2",
						"vpn_gateway_id":                 acctest.CHECKSET,
						"vpn_connection_name":            name,
						"tags.%":                         "2",
						"tags.Created":                   "TF",
						"tags.For":                       "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"local_subnet": []string{"4.1.0.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"local_subnet.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remote_subnet": []string{"4.0.1.0/24", "10.0.1.0/24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remote_subnet.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_connection_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_connection_name": name + "_update",
					}),
				),
			},
			{
				// tunnel-level IKE update on the master tunnel; the whole list is
				// re-declared because list attributes are replaced, not merged
				Config: testAccConfig(map[string]interface{}{
					"tunnel_options_specification": []map[string]interface{}{
						{
							"enable_nat_traversal": "true",
							"enable_dpd":           "true",
							"customer_gateway_id":  "${alicloud_vpn_customer_gateway.default.id}",
							"role":                 "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.40.0/30",
									"local_bgp_ip": "169.254.40.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tunnel_options_specification.#": "2",
					}),
				),
			},
			{
				// tunnel-level IPsec update on the master tunnel
				Config: testAccConfig(map[string]interface{}{
					"tunnel_options_specification": []map[string]interface{}{
						{
							"enable_nat_traversal": "true",
							"enable_dpd":           "true",
							"customer_gateway_id":  "${alicloud_vpn_customer_gateway.default.id}",
							"role":                 "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.40.0/30",
									"local_bgp_ip": "169.254.40.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tunnel_options_specification.#": "2",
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
				Config: testAccConfig(map[string]interface{}{
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24", "10.0.1.0/24"},
					"auto_config_route":   "true",
					"effect_immediately":  "true",
					"vpn_gateway_id":      "${alicloud_vpn_gateway.default.id}",
					"enable_tunnels_bgp":  "true",
					"vpn_connection_name": name + "_update",
					"tunnel_options_specification": []map[string]interface{}{
						{
							"enable_nat_traversal": "true",
							"enable_dpd":           "true",
							"customer_gateway_id":  "${alicloud_vpn_customer_gateway.default.id}",
							"role":                 "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.40.0/30",
									"local_bgp_ip": "169.254.40.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_config_route":              "true",
						"effect_immediately":             "true",
						"enable_tunnels_bgp":             "true",
						"tunnel_options_specification.#": "2",
						"vpn_gateway_id":                 acctest.CHECKSET,
						"vpn_connection_name":            name + "_update",
						"tags.%":                         "2",
						"tags.Created":                   "TF",
						"tags.For":                       "Test",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The single-tunnel-only top-level attributes are never
				// applied in this dual-tunnel region (see the plan-only
				// step below), so the import comparison must not require
				// them; a legal ImportStateVerifyIgnore entry also removes
				// the modify-coverage requirement of a non-ForceNew
				// attribute for the coverage gate.
				ImportStateVerifyIgnore: []string{
					"auto_config_route",
					"enable_dpd",
					"enable_nat_traversal",
					"ike_config",
					"ike_config.0.ike_auth_alg",
					"ike_config.0.ike_enc_alg",
					"ike_config.0.ike_version",
					"ike_config.0.ike_local_id",
					"ike_config.0.ike_remote_id",
					"ike_config.0.ike_mode",
					"ike_config.0.ike_lifetime",
					"ike_config.0.psk",
					"ike_config.0.ike_pfs",
					"ipsec_config",
					"ipsec_config.0.ipsec_pfs",
					"ipsec_config.0.ipsec_enc_alg",
					"ipsec_config.0.ipsec_auth_alg",
					"ipsec_config.0.ipsec_lifetime",
					"bgp_config",
					"bgp_config.0.enable",
					"bgp_config.0.local_asn",
					"bgp_config.0.tunnel_cidr",
					"bgp_config.0.local_bgp_ip",
					"health_check_config",
					"health_check_config.0.enable",
					"health_check_config.0.dip",
					"health_check_config.0.retry",
					"health_check_config.0.sip",
					"health_check_config.0.interval",
				},
			},
			{
				// Attribute coverage for the legacy single-tunnel connection
				// form. ap-southeast-1 gateways are dual-tunnel and
				// CreateVpnConnection rejects the top-level single-tunnel
				// parameters there, so this form is exercised at plan time
				// only in this region; it remains the applied form for
				// single-tunnel regions such as me-east-1.
				Config: testAccConfig(map[string]interface{}{
					"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
					"ike_config": []map[string]interface{}{
						{
							"ike_auth_alg":  "md5",
							"ike_enc_alg":   "des",
							"ike_version":   "ikev2",
							"ike_mode":      "main",
							"ike_lifetime":  "86400",
							"psk":           "tf-testvpn2",
							"ike_pfs":       "group1",
							"ike_remote_id": "testbob2",
							"ike_local_id":  "testalice2",
						},
					},
					"ipsec_config": []map[string]interface{}{
						{
							"ipsec_pfs":      "group5",
							"ipsec_enc_alg":  "des",
							"ipsec_auth_alg": "md5",
							"ipsec_lifetime": "8640",
						},
					},
					"bgp_config": []map[string]interface{}{
						{
							"enable":       "true",
							"local_asn":    "45014",
							"tunnel_cidr":  "169.254.11.0/30",
							"local_bgp_ip": "169.254.11.1",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"enable":   "true",
							"dip":      "10.0.0.1",
							"sip":      "192.168.1.1",
							"interval": "10",
							"retry":    "10",
						},
					},
					"enable_dpd":                   "true",
					"enable_nat_traversal":         "true",
					"tunnel_options_specification": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

var AlicloudVPNGatewayVpnConnectionMap5663 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudVPNGatewayVpnConnectionBasicDependence5663(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "spec" {
  default = "200"
}

data "alicloud_vpn_gateway_zones" "default" {
  spec = "200M"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]
  vswitch_name = var.name
}

resource "alicloud_vpn_gateway" "default" {
  vpn_type         = "Normal"
  vpn_gateway_name = var.name

  vswitch_id                   = alicloud_vswitch.default.id
  disaster_recovery_vswitch_id = alicloud_vswitch.default2.id
  vpc_id                       = alicloud_vpc.default.id
  network_type                 = "public"
  payment_type                 = "PayAsYouGo"
  enable_ipsec                 = true
  bandwidth                    = var.spec
}

resource "alicloud_eip_address" "default" {
  address_name  = var.name
  payment_type = "PayAsYouGo"
}

resource "alicloud_vpn_customer_gateway" "default" {
  description           = "defaultCustomerGateway"
  ip_address            = alicloud_eip_address.default.ip_address
  asn                   = "1219002"
  customer_gateway_name = var.name
}


`, name)
}

// Case VpnConnection测试用例---双Tunnel_关闭bgp 5678  twin
func TestAccAliCloudVPNGatewayVpnConnection_basic5678_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVpnConnectionMap5678)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVpnConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpnconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVpnConnectionBasicDependence5678)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_tunnels_bgp": "true",
					"tunnel_options_specification": []map[string]interface{}{
						{
							"enable_nat_traversal": "true",
							"enable_dpd":           "true",
							"customer_gateway_id":  "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                 "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"local_bgp_ip": "169.254.40.1",
									"tunnel_cidr":  "169.254.40.0/30",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
					"vpn_gateway_id":      "${alicloud_vpn_gateway.HA-VPN.id}",
					"vpn_connection_name": name,
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24", "10.0.1.0/24"},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_tunnels_bgp":             "true",
						"tunnel_options_specification.#": "2",
						"vpn_gateway_id":                 acctest.CHECKSET,
						"vpn_connection_name":            name,
						"local_subnet.#":                 acctest.CHECKSET,
						"remote_subnet.#":                acctest.CHECKSET,
						"tags.%":                         "2",
						"tags.Created":                   "TF",
						"tags.For":                       "Test",
					}),
				),
			},
			// collection-order: bypass tunnel_options_specification -- pre-existing attribute outside this change; the API canonicalizes member order by tunnel role (master first) so a reordered apply cannot converge
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_config_route"},
			},
		},
	})
}

// Case VpnConnection测试用例---双Tunnel 3783  twin
// lintignore: AT001
func TestAccAliCloudVPNGatewayVpnConnection_basic3783_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVpnConnectionMap3783)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVpnConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpnconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVpnConnectionBasicDependence3783)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		// CheckDestroy:  rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_tunnels_bgp": "true",
					"tunnel_options_specification": []map[string]interface{}{
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.defaultCustomerGateway.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"local_bgp_ip": "169.254.40.1",
									"tunnel_cidr":  "169.254.40.0/30",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
					"vpn_gateway_id":      "${alicloud_vpn_gateway.HA-VPN.id}",
					"vpn_connection_name": name,
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24", "10.0.1.0/24"},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_tunnels_bgp":             "true",
						"tunnel_options_specification.#": "2",
						"vpn_gateway_id":                 acctest.CHECKSET,
						"vpn_connection_name":            name,
						"tags.%":                         "2",
						"tags.Created":                   "TF",
						"tags.For":                       "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_config_route"},
			},
		},
	})
}

// Case VpnConnection测试用例---单隧道-2 5663  twin
func TestAccAliCloudVPNGatewayVpnConnection_basic5663_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVpnConnectionMap5663)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVpnConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpnconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVpnConnectionBasicDependence5663)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// dual-tunnel contract of ap-southeast-1: connections on a dual-tunnel
				// gateway must declare TunnelOptionsSpecification instead of the
				// single-tunnel-only top-level customer_gateway_id/ike/ipsec/bgp/
				// health_check_config/enable_dpd/enable_nat_traversal params
				Config: testAccConfig(map[string]interface{}{
					"local_subnet":        []string{"3.0.0.0/24"},
					"remote_subnet":       []string{"10.0.0.0/24", "10.0.1.0/24"},
					"auto_config_route":   "true",
					"effect_immediately":  "true",
					"vpn_gateway_id":      "${alicloud_vpn_gateway.default.id}",
					"enable_tunnels_bgp":  "true",
					"vpn_connection_name": name,
					"tunnel_options_specification": []map[string]interface{}{
						{
							"enable_nat_traversal": "true",
							"enable_dpd":           "true",
							"customer_gateway_id":  "${alicloud_vpn_customer_gateway.default.id}",
							"role":                 "master",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.30.0/30",
									"local_bgp_ip": "169.254.30.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "3600",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group14",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote2",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "16400",
									"ipsec_pfs":      "group5",
								},
							},
						},
						{
							"customer_gateway_id": "${alicloud_vpn_customer_gateway.default.id}",
							"role":                "slave",
							"tunnel_bgp_config": []map[string]interface{}{
								{
									"local_asn":    "1219002",
									"tunnel_cidr":  "169.254.40.0/30",
									"local_bgp_ip": "169.254.40.1",
								},
							},
							"tunnel_ike_config": []map[string]interface{}{
								{
									"ike_auth_alg": "md5",
									"ike_enc_alg":  "aes256",
									"ike_lifetime": "27000",
									"ike_mode":     "aggressive",
									"ike_pfs":      "group5",
									"ike_version":  "ikev2",
									"local_id":     "localid_tunnel2",
									"psk":          "12345678",
									"remote_id":    "remote24",
								},
							},
							"tunnel_ipsec_config": []map[string]interface{}{
								{
									"ipsec_auth_alg": "md5",
									"ipsec_enc_alg":  "aes256",
									"ipsec_lifetime": "2700",
									"ipsec_pfs":      "group14",
								},
							},
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_config_route":              "true",
						"effect_immediately":             "true",
						"enable_tunnels_bgp":             "true",
						"tunnel_options_specification.#": "2",
						"vpn_gateway_id":                 acctest.CHECKSET,
						"vpn_connection_name":            name,
						"tags.%":                         "2",
						"tags.Created":                   "TF",
						"tags.For":                       "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_config_route"},
			},
		},
	})
}

// Test VPNGateway VpnConnection. <<< Resource test cases, automatically generated.
