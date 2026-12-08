package rds_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rds"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwpath "github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudRdsDbInstanceSecurityGroupRules_basic(t *testing.T) {
	resourceId := "alicloud_rds_db_instance_security_group_rule.default"
	dataSourceId := "data.alicloud_rds_db_instance_security_group_rules.default"
	name := fmt.Sprintf("tf-testAccRdsDbInstanceSgrRules%d", tfacctest.RandIntRange(10000, 999999))
	dependence := resourceRdsDbInstanceSecurityGroupRuleConfigDependence(name)

	// The rule the data source queries; every step keeps it present so the
	// filters and the output shape are the only variables. Every data source
	// block also filters on the rule's own port and source CIDR: the security
	// group the rule APIs manage is VPC-scoped, so rules created on other
	// instances of the shared default VPC are visible in this instance's rule
	// list while their instances live, and the unfiltered count would depend
	// on whichever sibling test holds rules at read time. The filters select
	// this suite's own rule tuple (2383/2383 TCP from 10.0.0.0/8), which no
	// sibling case uses.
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
	port_range = "2383/2383"
	source_cidr_ip = "10.0.0.0/8"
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
	port_range = "2383/2383"
	source_cidr_ip = "10.0.0.0/8"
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
	port_range = "2383/2383"
	source_cidr_ip = "10.0.0.0/8"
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
	port_range = "2383/2383"
	source_cidr_ip = "10.0.0.0/8"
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
	source_cidr_ip = "10.0.0.0/8"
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

// dbInstanceSecurityGroupRulesFilterValidators returns the plan-stage
// validators declared on the named filter attribute, read through the public
// Schema method of the factory.
func dbInstanceSecurityGroupRulesFilterValidators(t *testing.T, attributeName string) []validator.String {
	t.Helper()
	response := datasource.SchemaResponse{}
	rds.NewDbInstanceSecurityGroupRulesDataSource().Schema(context.Background(), datasource.SchemaRequest{}, &response)
	attribute, ok := response.Schema.Attributes[attributeName].(dsschema.StringAttribute)
	if !assert.True(t, ok, "%s must be a string attribute", attributeName) {
		return nil
	}
	if !assert.NotEmpty(t, attribute.Validators, "%s must declare a plan-stage validator", attributeName) {
		return nil
	}
	return attribute.Validators
}

func dbInstanceSecurityGroupRulesFilterValues(t *testing.T, attributeName string, cases []struct {
	name    string
	value   string
	wantErr bool
}) {
	validators := dbInstanceSecurityGroupRulesFilterValidators(t, attributeName)
	if validators == nil {
		return
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var diagnostics diag.Diagnostics
			for _, filterValidator := range validators {
				response := validator.StringResponse{}
				filterValidator.ValidateString(context.Background(), validator.StringRequest{
					Path:        fwpath.Root(attributeName),
					ConfigValue: types.StringValue(tc.value),
				}, &response)
				diagnostics = append(diagnostics, response.Diagnostics...)
			}
			if !tc.wantErr {
				assert.False(t, diagnostics.HasError(), "diagnostics: %+v", diagnostics)
				return
			}
			assert.True(t, diagnostics.HasError(), "expected the validator to reject %q", tc.value)
		})
	}
}

func TestUnitRdsDbInstanceSecurityGroupRulesIpProtocolFilterValidator(t *testing.T) {
	dbInstanceSecurityGroupRulesFilterValues(t, "ip_protocol", []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "upper case", value: "TCP"},
		{name: "lower case", value: "udp"},
		{name: "mixed case", value: "Tcp"},
		{name: "unsupported protocol", value: "ICMP", wantErr: true},
		{name: "typo", value: "TCPP", wantErr: true},
		{name: "empty value", value: "", wantErr: true},
	})
}

func TestUnitRdsDbInstanceSecurityGroupRulesPortRangeFilterValidator(t *testing.T) {
	dbInstanceSecurityGroupRulesFilterValues(t, "port_range", []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "single port", value: "2383/2383"},
		{name: "range", value: "1/200"},
		{name: "leading zeros", value: "02383/02383", wantErr: true},
		{name: "start after end", value: "200/1", wantErr: true},
		{name: "port above range", value: "1/65536", wantErr: true},
		{name: "missing end port", value: "80", wantErr: true},
	})
}
