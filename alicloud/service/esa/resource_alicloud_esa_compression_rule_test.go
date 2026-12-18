package esa_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test ESA CompressionRule. >>> Resource test cases, automatically generated.
// Case resource_CompressionRule_test
func TestAccAliCloudESACompressionRuleresource_CompressionRule_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_compression_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESACompressionRuleresource_CompressionRule_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaCompressionRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESACompressionRule%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESACompressionRuleresource_CompressionRule_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaCompressionRuleDestroyed(resourceId),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":      "${alicloud_esa_site.resource_Site_test_Compression.id}",
					"zstd":         "off",
					"rule_enable":  "off",
					"gzip":         "off",
					"brotli":       "off",
					"rule":         "http.host eq \\\"video.example.com\\\"",
					"site_version": "0",
					"rule_name":    "rule_example",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zstd":        "off",
					"rule_enable": "on",
					"gzip":        "on",
					"brotli":      "off",
					"rule":        "http.host eq \\\"videoo.example.com\\\"",
					"rule_name":   "rule_viedoo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_enable": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule": "http.host eq \\\"image.example.com\\\"",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name": "rule_image",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gzip": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"brotli": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zstd": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sequence": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sequence": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zstd": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zstd": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zstd":        "off",
					"rule_enable": "off",
					"gzip":        "off",
					"brotli":      "off",
					"rule":        "http.host eq \\\"video.example.com\\\"",
					"rule_name":   "rule_example",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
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

var AliCloudESACompressionRuleresource_CompressionRule_testMap = map[string]string{
	"id": acctest.CHECKSET,
}

// The instance backing the site is purchased inside the test and refunded
// on destroy (alicloud_esa_rate_plan_instance -> RefundInstance), following
// the self-contained template the sibling rule resources already use (e.g.
// esa_redirect_rule). The test account no longer has a pre-provisioned
// enterprise-plan instance, so the former data.alicloud_esa_sites lookup
// resolved to an empty list and failed the plan before reaching the code
// under test.
func AliCloudESACompressionRuleresource_CompressionRule_testBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_esa_rate_plan_instance" "resource_RatePlanInstance_CompressionRule_test" {
  type         = "NS"
  auto_renew   = "false"
  period       = "1"
  payment_type = "Subscription"
  coverage     = "overseas"
  auto_pay     = "true"
  plan_name    = "high"
}

resource "alicloud_esa_site" "resource_Site_test_Compression" {
  site_name   = "${lower(var.name)}.com"
  instance_id = alicloud_esa_rate_plan_instance.resource_RatePlanInstance_CompressionRule_test.id
  coverage    = "overseas"
  access_type = "NS"
  // The site read returns flatten_at_root for newly created sites, so the
  // fixture pins it explicitly; otherwise the leftover diff on the fixture
  // fails the empty-plan assertion before the code under test is reached.
  flatten_mode = "flatten_at_root"
}

`, name)
}

// Case globalRuleEnableSeed — regression for the reported global-config
// update loop (Aone 86947866).
//
// A global configuration omits the rule/rule_name/rule_enable triplet, but
// the API accepts and persists a RuleEnable written onto it out of band and
// returns it on every later read. Once that value is in the server state,
// the refresh stores it while the configuration stays silent: rule_enable is
// Optional-only, so the planned value normalizes to the zero value, every
// update then plans a rule_enable change and sends the attribute as an
// empty string, which the API rejects with InvalidRuleEnable — the
// permanent update loop from the report.
//
// Marking rule_enable Optional+Computed makes Terraform retain the state
// value when the configuration omits the attribute: the plan carries only
// the compression switches, the request omits RuleEnable, and the update
// succeeds in place.
//
// The test creates a clean global configuration, writes RuleEnable=on onto
// it through the API, verifies the read-back, and imports the resource with
// the whole triplet omitted from the configuration. Changing only gzip then
// has to update the configuration in place: on the unfixed provider the
// apply sends RuleEnable="" and fails with InvalidRuleEnable; with
// rule_enable Optional+Computed the apply succeeds with the same resource
// ID, the value stays "on", and the subsequent plan stays empty.
func TestAccAliCloudESACompressionRule_globalRuleEnableSeed(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_compression_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESACompressionRule_globalRuleEnableSeedMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaCompressionRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESACompressionRule%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESACompressionRule_globalRuleEnableSeedDependence)

	var seededId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaCompressionRuleDestroyed(resourceId),
		Steps: []resource.TestStep{
			{
				// A clean global configuration: the rule triplet is omitted
				// from the configuration.
				Config: testAccConfig(map[string]interface{}{
					"site_id": "${alicloud_esa_site.resource_Site_test_CompressionSeed.id}",
					"gzip":    "on",
					"zstd":    "off",
					"brotli":  "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				// Write RuleEnable=on onto the existing global configuration
				// through the API — the out-of-band update the reported case
				// had persisted server-side — verify it reads back as "on",
				// and import the resource with the whole triplet still
				// omitted from the configuration.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"rule", "rule_name", "rule_enable"},
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceId]
					if !ok || rs.Primary == nil || rs.Primary.ID == "" {
						return "", fmt.Errorf("compression rule state not found before import")
					}
					seededId = rs.Primary.ID
					if err := testAccSeedEsaCompressionRuleRuleEnable(seededId, "on"); err != nil {
						return "", err
					}
					return seededId, nil
				},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected one imported compression rule state, got %d", len(states))
					}
					if got := states[0].Attributes["rule_enable"]; got != "on" {
						return fmt.Errorf("expected the seeded RuleEnable to read back %q, got %q", "on", got)
					}
					return nil
				},
			},
			{
				// Change only gzip. The seeded RuleEnable is in the state
				// while the configuration keeps omitting the triplet: the
				// update request has to carry gzip alone. On the unfixed
				// provider this apply fails with InvalidRuleEnable; on the
				// fixed one it succeeds keeping the same resource ID.
				Config: testAccConfig(map[string]interface{}{
					"gzip": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
					resource.TestCheckResourceAttr(resourceId, "gzip", "off"),
					resource.TestCheckResourceAttr(resourceId, "rule_enable", "on"),
					resource.TestCheckResourceAttrPtr(resourceId, "id", &seededId),
				),
			},
			{
				// The subsequent plan has to stay empty.
				Config: testAccConfig(map[string]interface{}{
					"gzip": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
					resource.TestCheckResourceAttr(resourceId, "gzip", "off"),
					resource.TestCheckResourceAttr(resourceId, "rule_enable", "on"),
					resource.TestCheckResourceAttrPtr(resourceId, "id", &seededId),
				),
			},
		},
	})
}

var AliCloudESACompressionRule_globalRuleEnableSeedMap = map[string]string{
	"id": acctest.CHECKSET,
}

// The seed regression buys its own instance and site: the dependence matches
// the basic test's self-contained fixture (purchased and refunded on
// destroy), so the case does not depend on any pre-provisioned resource and
// can run alongside it.
func AliCloudESACompressionRule_globalRuleEnableSeedDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_esa_rate_plan_instance" "resource_RatePlanInstance_CompressionRule_test" {
  type         = "NS"
  auto_renew   = "false"
  period       = "1"
  payment_type = "Subscription"
  coverage     = "overseas"
  auto_pay     = "true"
  plan_name    = "high"
}

resource "alicloud_esa_site" "resource_Site_test_CompressionSeed" {
  site_name   = "${lower(var.name)}.com"
  instance_id = alicloud_esa_rate_plan_instance.resource_RatePlanInstance_CompressionRule_test.id
  coverage    = "overseas"
  access_type = "NS"
  flatten_mode = "flatten_at_root"
}

`, name)
}

// testAccSeedEsaCompressionRuleRuleEnable writes RuleEnable onto an existing
// global compression configuration through the UpdateCompressionRule API and
// verifies the read-back. A global configuration holds no triplet, but the
// API accepts and persists a RuleEnable written out of band — the reported
// case looped exactly on this server-side state.
func testAccSeedEsaCompressionRuleRuleEnable(id, ruleEnable string) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid compression rule id %q, expected site:config", id)
	}
	request := map[string]interface{}{
		"ConfigId":   parts[1],
		"SiteId":     parts[0],
		"RuleEnable": ruleEnable,
	}
	if _, err := client.RpcPost("ESA", "2024-09-10", "UpdateCompressionRule", map[string]interface{}{}, request, true); err != nil {
		return fmt.Errorf("seeding RuleEnable=%q on %q failed: %w", ruleEnable, id, err)
	}
	object, err := esa.NewService(client).DescribeEsaCompressionRule(id)
	if err != nil {
		return fmt.Errorf("reading %q back after seeding RuleEnable=%q failed: %w", id, ruleEnable, err)
	}
	if got := fmt.Sprint(object["RuleEnable"]); got != ruleEnable {
		return fmt.Errorf("expected RuleEnable to read back %q after seeding, got %q (rule: %v)", ruleEnable, got, object)
	}
	return nil
}

// GetCompressionRule answers a deleted ConfigId with HTTP 200 and an empty
// body instead of a 404, so the generated CheckResourceDestroy — which
// expects a NotFound error — cannot recognize the deletion. The service-side
// handling of that quirk is a separate issue from the InvalidRuleEnable fix
// and stays out of this change; both tests check the deletion directly: the
// rule is destroyed once the read no longer returns the configuration.
func testAccCheckEsaCompressionRuleDestroyed(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return nil
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		object, err := esa.NewService(client).DescribeEsaCompressionRule(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return fmt.Errorf("checking the destroyed compression rule %s failed: %w", rs.Primary.ID, err)
		}
		if object["ConfigId"] != nil {
			return fmt.Errorf("compression rule %s was not destroyed: %v", rs.Primary.ID, object)
		}
		return nil
	}
}

// Test ESA CompressionRule. <<< Resource test cases, automatically generated.
