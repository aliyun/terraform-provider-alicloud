package threatdetection_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionNormalizationRules_basic(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc-normalization-rules-%d", rand)
	nameDS := "data.alicloud_threat_detection_normalization_rules.by_name"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckNormalizationRuleDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccNormalizationRulesDataSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					// Matching by name returns only the requested rule and the full output.
					resource.TestCheckResourceAttr(nameDS, "rules.#", "1"),
					resource.TestCheckResourceAttr(nameDS, "ids.#", "1"),
					resource.TestCheckResourceAttrSet(nameDS, "id"),
					resource.TestCheckResourceAttrPair(nameDS, "ids.0", "alicloud_threat_detection_normalization_rule.default", "id"),
					resource.TestCheckResourceAttrPair(nameDS, "rules.0.id", "alicloud_threat_detection_normalization_rule.default", "id"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_rule_name", name),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_rule_type", "custom"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_rule_format", "spl"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_rule_version", "1"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_rule_mode", "both"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_category_id", "NETWORK_CATEGORY"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_schema_id", "HTTP_ACTIVITY"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.vendor_id", "general"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.product_id", "general"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_security_domain_id", "NETWORK_AND_WEB_SECURITY"),
					resource.TestCheckResourceAttr(nameDS, "rules.0.normalization_rule_expression", "* | pack-fields -include='[\\s\\S]+' as extend_content"),

					// Matching by ID returns only that rule.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_ids", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_ids", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_threat_detection_normalization_rules.by_ids", "rules.0.id", "alicloud_threat_detection_normalization_rule.default", "id"),

					// Every supported filter narrows the result to the requested rule.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_type", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_type", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_category", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_category", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_schema", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_schema", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_vendor", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_vendor", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_product", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_product", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_security_domain", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_security_domain", "ids.#", "1"),

					// Non-matching filters return no rules.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.no_match_name", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.no_match_name", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.no_match_type", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.no_match_category", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.no_match_schema", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.no_match_vendor", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.no_match_product", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.no_match_security_domain", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.empty_ids", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.empty_ids", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.ids_no_match", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.ids_no_match", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.ids_no_match", "ids.0", "nr-tfacc-nonexistent-000000"),

					// Multiple IDs return both rules without duplicates.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_ids_multi", "rules.#", "2"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_normalization_rules.by_ids_multi", "ids.#", "2"),
					normalizationRulesNamesEqual("data.alicloud_threat_detection_normalization_rules.by_ids_multi", name, name+"-second"),
				),
			},
		},
	})
}

func normalizationRulesNamesEqual(dataSourceId string, expected ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("data source %s is not in state", dataSourceId)
		}
		names := make([]string, 0, len(expected))
		for key, value := range rs.Primary.Attributes {
			if key == "rules.#" || !strings.HasPrefix(key, "rules.") || !strings.HasSuffix(key, ".normalization_rule_name") {
				continue
			}
			names = append(names, value)
		}
		sort.Strings(names)
		want := append([]string(nil), expected...)
		sort.Strings(want)
		if strings.Join(names, ",") != strings.Join(want, ",") {
			return fmt.Errorf("matched rule names = %v, want %v", names, want)
		}
		return nil
	}
}

func testAccNormalizationRulesDataSourceConfig(name string) string {
	return testAccNormalizationRuleForDataSource(name) + fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "second" {
  normalization_rule_name          = "%s-second"
  normalization_rule_format        = "spl"
  normalization_rule_expression    = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id        = "NETWORK_CATEGORY"
  normalization_schema_id          = "HTTP_ACTIVITY"
  vendor_id                        = "general"
  product_id                       = "general"
  normalization_rule_mode          = "both"
  normalization_security_domain_id = "NETWORK_AND_WEB_SECURITY"
}

data "alicloud_threat_detection_normalization_rules" "by_name" {
  normalization_rule_name = %q
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "by_ids" {
  ids        = [alicloud_threat_detection_normalization_rule.default.id]
  depends_on = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "by_type" {
  normalization_rule_name = %q
  normalization_rule_type = "custom"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "by_category" {
  normalization_rule_name   = %q
  normalization_category_id = "NETWORK_CATEGORY"
  depends_on                = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "by_schema" {
  normalization_rule_name = %q
  normalization_schema_id = "HTTP_ACTIVITY"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "by_vendor" {
  normalization_rule_name = %q
  vendor_id               = "general"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "by_product" {
  normalization_rule_name = %q
  product_id              = "general"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "by_security_domain" {
  normalization_rule_name          = %q
  normalization_security_domain_id = "NETWORK_AND_WEB_SECURITY"
  depends_on                       = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "no_match_name" {
  normalization_rule_name = "%s-no-match"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "no_match_type" {
  normalization_rule_name = %q
  normalization_rule_type = "preset"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "no_match_category" {
  normalization_rule_name   = %q
  normalization_category_id = "HOST_CATEGORY"
  depends_on                = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "no_match_schema" {
  normalization_rule_name = %q
  normalization_schema_id = "NO_SUCH_SCHEMA"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "no_match_vendor" {
  normalization_rule_name = %q
  vendor_id               = "no_such_vendor"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "no_match_product" {
  normalization_rule_name = %q
  product_id              = "no_such_product"
  depends_on              = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "no_match_security_domain" {
  normalization_rule_name          = %q
  normalization_security_domain_id = "NO_SUCH_DOMAIN"
  depends_on                       = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "empty_ids" {
  ids        = []
  depends_on = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "ids_no_match" {
  ids        = ["nr-tfacc-nonexistent-000000"]
  depends_on = [alicloud_threat_detection_normalization_rule.default]
}

data "alicloud_threat_detection_normalization_rules" "by_ids_multi" {
  ids = [
    alicloud_threat_detection_normalization_rule.default.id,
    alicloud_threat_detection_normalization_rule.second.id,
  ]
  depends_on = [
    alicloud_threat_detection_normalization_rule.default,
    alicloud_threat_detection_normalization_rule.second,
  ]
}
`, name, name, name, name, name, name, name, name, name, name, name, name, name, name, name)
}

func testAccNormalizationRuleForDataSource(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name          = %q
  normalization_rule_format        = "spl"
  normalization_rule_expression    = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id        = "NETWORK_CATEGORY"
  normalization_schema_id          = "HTTP_ACTIVITY"
  vendor_id                        = "general"
  product_id                       = "general"
  normalization_rule_mode          = "both"
  normalization_security_domain_id = "NETWORK_AND_WEB_SECURITY"
}
`, name)
}
