// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cloudfirewall_test

import (
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test CloudFirewall TlsInspectRule. >>> Resource test cases, automatically generated.
// Case TlsInspectRule 11209
// lintignore: AT001
func TestAccAliCloudCloudFirewallTlsInspectRule_basic11209(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_tls_inspect_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudFirewallTlsInspectRuleMap11209)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallTlsInspectRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudfirewall%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCloudFirewallTlsInspectRuleBasicDependence11209)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"tls_inspect_rule_name":        name,
					"ca_cert_id":                   "${data.alicloud_cloud_firewall_tls_inspect_ca_certificates.default.certificates.0.ca_cert_id}",
					"tls_inspect_rule_description": name + "-description",
					"cert_verify_mode":             "enable",
					"sni_verify_mode":              "strict",
					"handshake_fail_policy":        "businessFirst",
					"handshake_fail_bypass_ttl":    "3600",
					"domain_match_mode":            "exclusion",
					"domains":                      []string{"*.example.com"},
					"exclude_built_in_domains":     "true",
					"tls_inspect_rule_status":      "disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tls_inspect_rule_name":        name,
						"ca_cert_id":                   acctest.CHECKSET,
						"tls_inspect_rule_description": name + "-description",
						"cert_verify_mode":             "enable",
						"sni_verify_mode":              "strict",
						"handshake_fail_policy":        "businessFirst",
						"handshake_fail_bypass_ttl":    "3600",
						"domain_match_mode":            "exclusion",
						"domains.#":                    "1",
						"exclude_built_in_domains":     "true",
						"tls_inspect_rule_status":      "disabled",
						"tls_inspect_rule_id":          acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tls_inspect_rule_name":        name + "-update",
					"tls_inspect_rule_description": name + "-description-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tls_inspect_rule_name":        name + "-update",
						"tls_inspect_rule_description": name + "-description-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cert_verify_mode":          "disable",
					"sni_verify_mode":           "enable",
					"handshake_fail_bypass_ttl": "7200",
					"domain_match_mode":         "inclusion",
					"domains":                   []string{"*.example.com", "*.test.com"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cert_verify_mode":          "disable",
						"sni_verify_mode":           "enable",
						"handshake_fail_bypass_ttl": "7200",
						"domain_match_mode":         "inclusion",
						"domains.#":                 "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"exclude_built_in_domains": "false",
					"tls_inspect_rule_status":  "enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"exclude_built_in_domains": "false",
						"tls_inspect_rule_status":  "enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"domains": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"domains.#": "0",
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

var AlicloudCloudFirewallTlsInspectRuleMap11209 = map[string]string{}

func AlicloudCloudFirewallTlsInspectRuleBasicDependence11209(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_cloud_firewall_tls_inspect_ca_certificates" "default" {
}
`, name)
}

// Test CloudFirewall TlsInspectRule. <<< Resource test cases, automatically generated.
