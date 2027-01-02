package apig_test

import (
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudApigGatewayQuotaRulesDataSource_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-quota-ds-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccApigGatewayQuotaRulesDataSourceConfig(name, "enabled", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.alicloud_apig_gateway_quota_rules.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "names.0", name),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.0.rule_name", name),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.0.quota_dimension", "token"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.0.quota_limit", "500"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.0.rule_status", "enabled"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.0.period_type", "day"),
					resource.TestCheckNoResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.0.period_multiplier"),
				),
			},
			{
				Config: testAccApigGatewayQuotaRulesDataSourceConfig(name, "disabled", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.#", "0"),
				),
			},
			{
				Config: testAccApigGatewayQuotaRulesDataSourceConfig(name, "", name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "names.0", name),
				),
			},
			{
				Config: testAccApigGatewayQuotaRulesDataSourceConfig(name, "", "no-such-quota-rule"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "ids.#", "0"),
				),
			},
		},
	})
}

func testAccApigGatewayQuotaRulesDataSourceConfig(name, ruleStatus, keyword string) string {
	keywordLine := ""
	if keyword != "" {
		keywordLine = fmt.Sprintf("\n  keyword     = %q", keyword)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "aigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "AI"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }

  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_apig_consumer_group" "default" {
  name         = var.name
  gateway_type = "AI"
}

resource "alicloud_apig_gateway_quota_rule" "default" {
  gateway_id         = alicloud_apig_gateway.default.id
  rule_name          = var.name
  quota_dimension    = "token"
  quota_limit        = 500
  window_alignment   = "calendar"
  period_type        = "day"
  subject_type       = "consumer_group"
  consumer_group_ids = [alicloud_apig_consumer_group.default.id]
}

data "alicloud_apig_gateway_quota_rules" "default" {
  gateway_id  = alicloud_apig_gateway.default.id
  rule_status = "%s"%s

  depends_on = [alicloud_apig_gateway_quota_rule.default]
}
`, name, ruleStatus, keywordLine)
}
