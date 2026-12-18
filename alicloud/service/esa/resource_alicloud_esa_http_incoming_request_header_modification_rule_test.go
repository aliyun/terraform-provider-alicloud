// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package esa_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Esa HttpIncomingRequestHeaderModificationRule. >>> Resource test cases, automatically generated.
// Case HttpIncomingRequestHeadermodificationrule_test 11933
func TestAccAliCloudEsaHttpIncomingRequestHeaderModificationRule_basic11933(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_http_incoming_request_header_modification_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudEsaHttpIncomingRequestHeaderModificationRuleMap11933)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaHttpIncomingRequestHeaderModificationRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccesa%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudEsaHttpIncomingRequestHeaderModificationRuleBasicDependence11933)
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
					"site_id":      "${alicloud_esa_site.resource_Site_HttpIncomingRequestHeaderModificationRule_test.id}",
					"rule_enable":  "on",
					"rule":         "(http.host eq \\\"video.example.com\\\")",
					"sequence":     "1",
					"site_version": "0",
					"rule_name":    "test",
					"request_header_modification": []map[string]interface{}{
						{
							"type":      "static",
							"value":     "add",
							"operation": "add",
							"name":      "testadd",
						},
						{
							"type":      "dynamic",
							"value":     "ip.geoip.country",
							"operation": "modify",
							"name":      "testmodify",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"site_id":                       acctest.CHECKSET,
						"rule_enable":                   "on",
						"rule":                          "(http.host eq \"video.example.com\")",
						"sequence":                      "1",
						"site_version":                  "0",
						"rule_name":                     "test",
						"request_header_modification.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name": "test_modify",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": "test_modify",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_enable": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_enable": "off",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule": "(http.request.uri eq \\\"/content?page=1234\\\")",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule": "(http.request.uri eq \"/content?page=1234\")",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"request_header_modification": []map[string]interface{}{
						{
							"type":      "dynamic",
							"value":     "ip.geoip.country",
							"operation": "add",
							"name":      "testadd1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"request_header_modification.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"request_header_modification": []map[string]interface{}{
						{
							"type":      "static",
							"value":     "modify1",
							"operation": "modify",
							"name":      "testmodify1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"request_header_modification.#": "1",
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudEsaHttpIncomingRequestHeaderModificationRuleMap11933 = map[string]string{
	"config_id": acctest.CHECKSET,
}

func AlicloudEsaHttpIncomingRequestHeaderModificationRuleBasicDependence11933(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_esa_rate_plan_instance" "resource_HttpIncomingRequestHeaderModificationRule_test" {
  type         = "NS"
  auto_renew   = false
  period       = "1"
  payment_type = "Subscription"
  coverage     = "overseas"
  auto_pay     = true
  plan_name    = "high"
}

resource "alicloud_esa_site" "resource_Site_HttpIncomingRequestHeaderModificationRule_test" {
  site_name   = "${lower(var.name)}.com"
  instance_id = alicloud_esa_rate_plan_instance.resource_HttpIncomingRequestHeaderModificationRule_test.id
  coverage    = "overseas"
  access_type = "NS"
}


`, name)
}

// Test Esa HttpIncomingRequestHeaderModificationRule. <<< Resource test cases, automatically generated.
