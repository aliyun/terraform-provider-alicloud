package rds_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudRdsDbInstanceSecurityGroupRules_basic(t *testing.T) {
	resourceId := "alicloud_rds_db_instance_security_group_rule.default"
	dataSourceId := "data.alicloud_rds_db_instance_security_group_rules.default"
	name := fmt.Sprintf("tf-testAccRdsDbInstanceSgrRules%d", tfacctest.RandIntRange(10000, 999999))
	dependence := resourceRdsDbInstanceSecurityGroupRuleConfigDependence(name)

	// The rule the data source queries; every step keeps it present so the
	// filters and the output shape are the only variables.
	ruleConfig := dependence + fmt.Sprintf(`
resource "alicloud_rds_db_instance_security_group_rule" "default" {
	instance_id = alicloud_db_instance.default.id
	port_range = "2383/2383"
	ip_protocol = "TCP"
	source_cidr_ip = "10.0.0.0/8"
	description = "terraform test rule"
}
`)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: ruleConfig + `
data "alicloud_rds_db_instance_security_group_rules" "default" {
	instance_id = alicloud_db_instance.default.id
	depends_on = [alicloud_rds_db_instance_security_group_rule.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					// The data source reports the bare sgr-xxx ID, the resource ID is
					// the compound <instance>:<sgr-xxx>; the rule's sgr-xxx part matches.
					resource.TestMatchResourceAttr(dataSourceId, "ids.0", regexp.MustCompile(`^sgr-[a-z0-9]+$`)),
					resource.TestMatchResourceAttr(dataSourceId, "rules.0.security_group_rule_id", regexp.MustCompile(`^sgr-[a-z0-9]+$`)),
					resource.TestCheckResourceAttr(dataSourceId, "rules.0.ip_protocol", "TCP"),
					resource.TestCheckResourceAttr(dataSourceId, "rules.0.port_range", "2383/2383"),
					resource.TestCheckResourceAttr(dataSourceId, "rules.0.source_cidr_ip", "10.0.0.0/8"),
					resource.TestCheckResourceAttr(dataSourceId, "rules.0.description", "terraform test rule"),
					resource.TestCheckResourceAttrSet(dataSourceId, "security_group_id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "security_group_name"),
					resource.TestCheckResourceAttrSet(dataSourceId, "region_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: ruleConfig + `
data "alicloud_rds_db_instance_security_group_rules" "default" {
	instance_id = alicloud_db_instance.default.id
	depends_on = [alicloud_rds_db_instance_security_group_rule.default]
	ip_protocol = "TCP"
	port_range = "2383/2383"
	source_cidr_ip = "10.0.0.0/8"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
				),
			},
			{
				// The protocol filter is case-insensitive on the provider side.
				Config: ruleConfig + `
data "alicloud_rds_db_instance_security_group_rules" "default" {
	instance_id = alicloud_db_instance.default.id
	depends_on = [alicloud_rds_db_instance_security_group_rule.default]
	ip_protocol = "tcp"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "rules.#", "1"),
				),
			},
			{
				Config: ruleConfig + `
data "alicloud_rds_db_instance_security_group_rules" "default" {
	instance_id = alicloud_db_instance.default.id
	depends_on = [alicloud_rds_db_instance_security_group_rule.default]
	name_regex = "^terraform test rule$"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "rules.0.description", "terraform test rule"),
				),
			},
			{
				// A description that does not match any rule filters everything out.
				Config: ruleConfig + `
data "alicloud_rds_db_instance_security_group_rules" "default" {
	instance_id = alicloud_db_instance.default.id
	depends_on = [alicloud_rds_db_instance_security_group_rule.default]
	name_regex = "^no such rule$"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "rules.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
				),
			},
			{
				// A port range no rule uses returns an empty list, not an error.
				Config: ruleConfig + `
data "alicloud_rds_db_instance_security_group_rules" "default" {
	instance_id = alicloud_db_instance.default.id
	depends_on = [alicloud_rds_db_instance_security_group_rule.default]
	port_range = "65000/65000"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "rules.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
				),
			},
		},
	})
}

func TestAccAliCloudRdsDbInstanceSecurityGroupRulesNotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "alicloud_rds_db_instance_security_group_rules" "default" {
	instance_id = "rm-bp1%s"
}`, tfacctest.RandString(14)),
				ExpectError: regexp.MustCompile("InvalidDBInstanceId\\.NotFound"),
			},
		},
	})
}
