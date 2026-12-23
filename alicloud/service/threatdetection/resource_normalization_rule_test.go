package threatdetection_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionNormalizationRule_basic(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_normalization_rule.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc-normalization-rule-%d", rand)
	var resourceID string
	var uppercaseState map[string]string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckNormalizationRuleDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccNormalizationRuleBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_format", "spl"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_expression", "* | pack-fields -include='[\\s\\S]+' as extend_content"),
					resource.TestCheckResourceAttr(resourceId, "normalization_category_id", "NETWORK_CATEGORY"),
					resource.TestCheckResourceAttr(resourceId, "normalization_schema_id", "HTTP_ACTIVITY"),
					resource.TestCheckResourceAttr(resourceId, "vendor_id", "general"),
					resource.TestCheckResourceAttr(resourceId, "product_id", "general"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_mode", "both"),
					resource.TestCheckNoResourceAttr(resourceId, "normalization_rule_description"),
					resource.TestCheckResourceAttrSet(resourceId, "normalization_rule_status"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_ids.#", "0"),
					testAccNormalizationRuleRecordID(resourceId, &resourceID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Add every optional attribute that can be configured.
				Config: testAccNormalizationRuleBasicWithOptional(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_description", "tf-testacc normalization rule"),
					resource.TestCheckResourceAttr(resourceId, "normalization_security_domain_id", "NETWORK_AND_WEB_SECURITY"),
					resource.TestCheckResourceAttr(resourceId, "extend_content_packed", "enabled"),
					resource.TestCheckResourceAttr(resourceId, "extend_field_store_mode", "pack"),
					testAccNormalizationRuleKeepID(resourceId, &resourceID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Remove the description (clears it) and omit the other optional
				// arguments (their remote values are retained), while updating
				// the required expression and mode.
				Config: testAccNormalizationRuleBasicRetained(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_name", name),
					resource.TestCheckNoResourceAttr(resourceId, "normalization_rule_description"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_mode", "realtime"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_expression", "*"),
					resource.TestCheckResourceAttr(resourceId, "extend_content_packed", "enabled"),
					resource.TestCheckResourceAttr(resourceId, "extend_field_store_mode", "pack"),
					resource.TestCheckResourceAttr(resourceId, "normalization_security_domain_id", "NETWORK_AND_WEB_SECURITY"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_version", "2"),
					testAccNormalizationRuleKeepID(resourceId, &resourceID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Change the optional values to their other legal values.
				Config: testAccNormalizationRuleBasicUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_name", name+"-update"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_description", "tf-testacc normalization rule updated"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_mode", "both"),
					resource.TestCheckResourceAttr(resourceId, "extend_content_packed", "disabled"),
					resource.TestCheckResourceAttr(resourceId, "extend_field_store_mode", "flat"),
					testAccNormalizationRuleKeepID(resourceId, &resourceID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Invalid enum values are rejected during validation without a cloud call.
				Config:      testAccNormalizationRuleInvalidMode(name),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				// The service stores the rule format in lower case; an upper-case
				// configured value is accepted and kept in state when it matches
				// the stored value case-insensitively.
				Config: testAccNormalizationRuleUppercaseFormat(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_format", "SPL"),
					testAccNormalizationRuleKeepID(resourceId, &resourceID),
					testAccNormalizationRuleCaptureState(resourceId, &uppercaseState),
				),
			},
			{
				ResourceName:     resourceId,
				ImportState:      true,
				ImportStateCheck: testAccNormalizationRuleImportStateEqual(&uppercaseState, "normalization_rule_format"),
			},
			{
				// Restore the last valid configuration so the final destroy runs
				// against a valid configuration.
				Config: testAccNormalizationRuleBasicUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_name", name+"-update"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudThreatDetectionNormalizationRule_complete(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_normalization_rule.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc-normalization-rule-complete-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckNormalizationRuleDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccNormalizationRuleComplete(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_description", "tf-testacc normalization rule complete"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_format", "spl"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_expression", "* | pack-fields -include='[\\s\\S]+' as extend_content"),
					resource.TestCheckResourceAttr(resourceId, "normalization_category_id", "NETWORK_CATEGORY"),
					resource.TestCheckResourceAttr(resourceId, "normalization_schema_id", "HTTP_ACTIVITY"),
					resource.TestCheckResourceAttr(resourceId, "vendor_id", "general"),
					resource.TestCheckResourceAttr(resourceId, "product_id", "general"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_mode", "both"),
					resource.TestCheckResourceAttr(resourceId, "normalization_security_domain_id", "NETWORK_AND_WEB_SECURITY"),
					resource.TestCheckResourceAttr(resourceId, "extend_content_packed", "enabled"),
					resource.TestCheckResourceAttr(resourceId, "extend_field_store_mode", "pack"),
					resource.TestCheckResourceAttr(resourceId, "normalization_field_source", "normalized"),
					resource.TestCheckResourceAttrSet(resourceId, "normalization_rule_version"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccNormalizationRuleCompleteUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_name", name+"-update"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_description", "tf-testacc normalization rule complete updated"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_expression", "*"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_mode", "realtime"),
					resource.TestCheckResourceAttr(resourceId, "extend_content_packed", "disabled"),
					resource.TestCheckResourceAttr(resourceId, "extend_field_store_mode", "flat"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_version", "2"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Move to a second legal catalog combination.
				Config: testAccNormalizationRuleCompleteSecondCatalog(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_category_id", "SECURITY_CATEGORY"),
					resource.TestCheckResourceAttr(resourceId, "normalization_schema_id", "ESA_FIREWALL_ACTIVITY"),
					resource.TestCheckResourceAttr(resourceId, "vendor_id", "alibaba_cloud"),
					resource.TestCheckResourceAttr(resourceId, "product_id", "alibaba_cloud_esa"),
					resource.TestCheckResourceAttr(resourceId, "normalization_security_domain_id", "NETWORK_AND_WEB_SECURITY"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_mode", "both"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudThreatDetectionNormalizationRule_versionSwitch(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_normalization_rule.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc-normalization-rule-version-%d", rand)
	var resourceID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckNormalizationRuleDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccNormalizationRuleVersionOriginal(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_expression", "* | pack-fields -include='[\\s\\S]+' as extend_content"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_version", "1"),
					testAccNormalizationRuleRecordID(resourceId, &resourceID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Updating the rule content makes the service publish the next version.
				Config: testAccNormalizationRuleVersionChanged(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_expression", "*"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_version", "2"),
					testAccNormalizationRuleKeepID(resourceId, &resourceID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Configuring the original version together with its content
				// switches the default version back through SetDefaultNormalizationRuleVersion.
				Config: testAccNormalizationRuleVersionSwitchBack(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_expression", "* | pack-fields -include='[\\s\\S]+' as extend_content"),
					resource.TestCheckResourceAttr(resourceId, "normalization_rule_version", "1"),
					testAccNormalizationRuleKeepID(resourceId, &resourceID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckNormalizationRuleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := threatdetection.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_normalization_rule" {
			continue
		}
		rule, err := service.DescribeNormalizationRule(context.Background(), rs.Primary.ID, "")
		if err != nil {
			return err
		}
		if rule != nil {
			return fmt.Errorf("the normalization rule %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccNormalizationRuleBasic(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name       = %q
  normalization_rule_format     = "spl"
  normalization_rule_expression = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id     = "NETWORK_CATEGORY"
  normalization_schema_id       = "HTTP_ACTIVITY"
  vendor_id                     = "general"
  product_id                    = "general"
  normalization_rule_mode       = "both"
}
`, name)
}

func testAccNormalizationRuleBasicWithOptional(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name          = %q
  normalization_rule_description   = "tf-testacc normalization rule"
  normalization_rule_format        = "spl"
  normalization_rule_expression    = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id        = "NETWORK_CATEGORY"
  normalization_schema_id          = "HTTP_ACTIVITY"
  vendor_id                        = "general"
  product_id                       = "general"
  normalization_rule_mode          = "both"
  normalization_security_domain_id = "NETWORK_AND_WEB_SECURITY"
  extend_content_packed            = "enabled"
  extend_field_store_mode          = "pack"
}
`, name)
}

func testAccNormalizationRuleBasicRetained(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name       = %q
  normalization_rule_format     = "spl"
  normalization_rule_expression = "*"
  normalization_category_id     = "NETWORK_CATEGORY"
  normalization_schema_id       = "HTTP_ACTIVITY"
  vendor_id                     = "general"
  product_id                    = "general"
  normalization_rule_mode       = "realtime"
}
`, name)
}

func testAccNormalizationRuleBasicUpdated(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name        = "%s-update"
  normalization_rule_description = "tf-testacc normalization rule updated"
  normalization_rule_format      = "spl"
  normalization_rule_expression  = "*"
  normalization_category_id      = "NETWORK_CATEGORY"
  normalization_schema_id        = "HTTP_ACTIVITY"
  vendor_id                      = "general"
  product_id                     = "general"
  normalization_rule_mode        = "both"
  extend_content_packed          = "disabled"
  extend_field_store_mode        = "flat"
}
`, name)
}

func testAccNormalizationRuleInvalidMode(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name       = %q
  normalization_rule_format     = "spl"
  normalization_rule_expression = "*"
  normalization_category_id     = "NETWORK_CATEGORY"
  normalization_schema_id       = "HTTP_ACTIVITY"
  vendor_id                     = "general"
  product_id                    = "general"
  normalization_rule_mode       = "invalid"
}
`, name)
}

func testAccNormalizationRuleUppercaseFormat(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name       = %q
  normalization_rule_format     = "SPL"
  normalization_rule_expression = "*"
  normalization_category_id     = "NETWORK_CATEGORY"
  normalization_schema_id       = "HTTP_ACTIVITY"
  vendor_id                     = "general"
  product_id                    = "general"
  normalization_rule_mode       = "both"
}
`, name)
}

func testAccNormalizationRuleComplete(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name          = %q
  normalization_rule_description   = "tf-testacc normalization rule complete"
  normalization_rule_format        = "spl"
  normalization_rule_expression    = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id        = "NETWORK_CATEGORY"
  normalization_schema_id          = "HTTP_ACTIVITY"
  vendor_id                        = "general"
  product_id                       = "general"
  normalization_rule_mode          = "both"
  normalization_security_domain_id = "NETWORK_AND_WEB_SECURITY"
  extend_content_packed            = "enabled"
  extend_field_store_mode          = "pack"
}
`, name)
}

func testAccNormalizationRuleCompleteUpdated(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name          = "%s-update"
  normalization_rule_description   = "tf-testacc normalization rule complete updated"
  normalization_rule_format        = "spl"
  normalization_rule_expression    = "*"
  normalization_category_id        = "NETWORK_CATEGORY"
  normalization_schema_id          = "HTTP_ACTIVITY"
  vendor_id                        = "general"
  product_id                       = "general"
  normalization_rule_mode          = "realtime"
  normalization_security_domain_id = "NETWORK_AND_WEB_SECURITY"
  extend_content_packed            = "disabled"
  extend_field_store_mode          = "flat"
}
`, name)
}

func testAccNormalizationRuleVersionOriginal(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name       = %q
  normalization_rule_format     = "spl"
  normalization_rule_expression = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id     = "NETWORK_CATEGORY"
  normalization_schema_id       = "HTTP_ACTIVITY"
  vendor_id                     = "general"
  product_id                    = "general"
  normalization_rule_mode       = "both"
  normalization_rule_version    = 1
}
`, name)
}

func testAccNormalizationRuleVersionChanged(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name       = %q
  normalization_rule_format     = "spl"
  normalization_rule_expression = "*"
  normalization_category_id     = "NETWORK_CATEGORY"
  normalization_schema_id       = "HTTP_ACTIVITY"
  vendor_id                     = "general"
  product_id                    = "general"
  normalization_rule_mode       = "both"
}
`, name)
}

func testAccNormalizationRuleVersionSwitchBack(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name       = %q
  normalization_rule_format     = "spl"
  normalization_rule_expression = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id     = "NETWORK_CATEGORY"
  normalization_schema_id       = "HTTP_ACTIVITY"
  vendor_id                     = "general"
  product_id                    = "general"
  normalization_rule_mode       = "both"
  normalization_rule_version    = 1
}
`, name)
}

func testAccNormalizationRuleCaptureState(resourceId string, attributes *map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is not in state", resourceId)
		}
		*attributes = make(map[string]string, len(rs.Primary.Attributes))
		for key, value := range rs.Primary.Attributes {
			(*attributes)[key] = value
		}
		return nil
	}
}

func testAccNormalizationRuleImportStateEqual(expected *map[string]string, caseInsensitiveKeys ...string) func([]*terraform.InstanceState) error {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected one imported state, got %d", len(states))
		}
		if expected == nil || *expected == nil {
			return fmt.Errorf("pre-import state was not captured")
		}
		expectedAttributes := *expected
		caseInsensitive := make(map[string]struct{}, len(caseInsensitiveKeys))
		for _, key := range caseInsensitiveKeys {
			caseInsensitive[key] = struct{}{}
		}
		actual := states[0].Attributes
		for key, want := range expectedAttributes {
			got, ok := actual[key]
			if !ok {
				return fmt.Errorf("imported state is missing attribute %q", key)
			}
			_, fold := caseInsensitive[key]
			if fold && !strings.EqualFold(got, want) {
				return fmt.Errorf("imported state attribute %q = %q, want case-insensitive %q", key, got, want)
			}
			if !fold && got != want {
				return fmt.Errorf("imported state attribute %q = %q, want %q", key, got, want)
			}
		}
		for key := range actual {
			if _, ok := expectedAttributes[key]; !ok {
				return fmt.Errorf("imported state has unexpected attribute %q", key)
			}
		}
		return nil
	}
}

func testAccNormalizationRuleRecordID(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is not in state", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty id", resourceId)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func testAccNormalizationRuleKeepID(resourceId string, want *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is not in state", resourceId)
		}
		if rs.Primary.ID != *want {
			return fmt.Errorf("resource %s id changed from %s to %s; the update must be in place", resourceId, *want, rs.Primary.ID)
		}
		return nil
	}
}

func testAccNormalizationRuleCompleteSecondCatalog(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name          = "%s-update"
  normalization_rule_description   = "tf-testacc normalization rule complete updated"
  normalization_rule_format        = "spl"
  normalization_rule_expression    = "*"
  normalization_category_id        = "SECURITY_CATEGORY"
  normalization_schema_id          = "ESA_FIREWALL_ACTIVITY"
  vendor_id                        = "alibaba_cloud"
  product_id                       = "alibaba_cloud_esa"
  normalization_rule_mode          = "both"
  normalization_security_domain_id = "NETWORK_AND_WEB_SECURITY"
  extend_content_packed            = "disabled"
  extend_field_store_mode          = "flat"
}
`, name)
}
