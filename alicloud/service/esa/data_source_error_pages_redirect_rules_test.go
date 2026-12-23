package esa_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

// TestAccAliCloudEsaErrorPagesRedirectRulesDataSource_basic0 covers every filter of
// ListErrorPagesRedirectRules. The data source is registered through the Framework
// half of the mux server, so the checks run through
// DataSourceTestCheckWithProtoV5PreCheck: the SDKv2 variant resolves against
// SDKProviderFactories and would not see this data source at all.
func TestAccAliCloudEsaErrorPagesRedirectRulesDataSource_basic0(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	resourceId := "data.alicloud_esa_error_pages_redirect_rules.default"
	name := fmt.Sprintf("tf-testAcc-EsaErrorPagesRedirectRule%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourceEsaErrorPagesRedirectRulesConfig)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"site_id": "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"ids":     []string{"${alicloud_esa_error_pages_redirect_rule.default.id}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"site_id": "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"ids":     []string{"${alicloud_esa_error_pages_redirect_rule.default.id}_fake"},
		}),
	}

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"site_id":    "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"name_regex": "${alicloud_esa_error_pages_redirect_rule.default.rule_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"site_id":    "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"name_regex": "${alicloud_esa_error_pages_redirect_rule.default.rule_name}_fake",
		}),
	}

	configIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"site_id":   "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"config_id": "${alicloud_esa_error_pages_redirect_rule.default.config_id}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"site_id":   "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"config_id": "${alicloud_esa_error_pages_redirect_rule.default.config_id}000",
		}),
	}

	configTypeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"site_id":     "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"ids":         []string{"${alicloud_esa_error_pages_redirect_rule.default.id}"},
			"config_type": "rule",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"site_id":     "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"ids":         []string{"${alicloud_esa_error_pages_redirect_rule.default.id}"},
			"config_type": "global",
		}),
	}

	ruleNameConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"site_id":   "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"rule_name": "${alicloud_esa_error_pages_redirect_rule.default.rule_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"site_id":   "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"rule_name": "${alicloud_esa_error_pages_redirect_rule.default.rule_name}_fake",
		}),
	}

	siteVersionConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"site_id":      "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"ids":          []string{"${alicloud_esa_error_pages_redirect_rule.default.id}"},
			"site_version": "${alicloud_esa_error_pages_redirect_rule.default.site_version}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"site_id":      "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"ids":          []string{"${alicloud_esa_error_pages_redirect_rule.default.id}"},
			"site_version": "1",
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"site_id":      "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"ids":          []string{"${alicloud_esa_error_pages_redirect_rule.default.id}"},
			"name_regex":   "${alicloud_esa_error_pages_redirect_rule.default.rule_name}",
			"config_id":    "${alicloud_esa_error_pages_redirect_rule.default.config_id}",
			"config_type":  "rule",
			"rule_name":    "${alicloud_esa_error_pages_redirect_rule.default.rule_name}",
			"site_version": "${alicloud_esa_error_pages_redirect_rule.default.site_version}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"site_id":      "${alicloud_esa_error_pages_redirect_rule.default.site_id}",
			"ids":          []string{"${alicloud_esa_error_pages_redirect_rule.default.id}_fake"},
			"name_regex":   "${alicloud_esa_error_pages_redirect_rule.default.rule_name}_fake",
			"config_id":    "${alicloud_esa_error_pages_redirect_rule.default.config_id}000",
			"config_type":  "global",
			"rule_name":    "${alicloud_esa_error_pages_redirect_rule.default.rule_name}_fake",
			"site_version": "1",
		}),
	}

	var existAliCloudEsaErrorPagesRedirectRulesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                          "1",
			"names.#":                        "1",
			"rules.#":                        "1",
			"rules.0.id":                     acctest.CHECKSET,
			"rules.0.config_id":              acctest.CHECKSET,
			"rules.0.config_type":            acctest.CHECKSET,
			"rules.0.site_version":           acctest.CHECKSET,
			"rules.0.rule_enable":            acctest.CHECKSET,
			"rules.0.rule_name":              acctest.CHECKSET,
			"rules.0.rule":                   acctest.CHECKSET,
			"rules.0.sequence":               acctest.CHECKSET,
			"rules.0.error_pages_redirect.#": "1",
			"rules.0.error_pages_redirect.0.target_url":  acctest.CHECKSET,
			"rules.0.error_pages_redirect.0.status_code": acctest.CHECKSET,
		}
	}

	var fakeAliCloudEsaErrorPagesRedirectRulesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":   "0",
			"names.#": "0",
			"rules.#": "0",
		}
	}

	var aliCloudEsaErrorPagesRedirectRulesInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_esa_error_pages_redirect_rules.default",
		ExistMapFunc: existAliCloudEsaErrorPagesRedirectRulesMapFunc,
		FakeMapFunc:  fakeAliCloudEsaErrorPagesRedirectRulesMapFunc,
	}

	preCheck := func() {
		acctest.PreCheckWithRegions(t, true, connectivity.TestSalveRegions)
	}

	aliCloudEsaErrorPagesRedirectRulesInfo.DataSourceTestCheckWithProtoV5PreCheck(t, rand, preCheck, idsConf, nameRegexConf, configIdConf, configTypeConf, ruleNameConf, siteVersionConf, allConf)
}

func dataSourceEsaErrorPagesRedirectRulesConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

resource "alicloud_esa_error_pages_redirect_rule" "default" {
  site_id      = data.alicloud_esa_sites.default.sites.0.id
  site_version = 0
  rule_enable  = "on"
  rule_name    = var.name
  rule         = "true"
  sequence     = 1
  error_pages_redirect = [
    {
      target_url  = "https://example.com/foo/bar"
      status_code = "500"
    }
  ]
}
`, name)
}
