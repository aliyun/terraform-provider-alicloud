package alb_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudALBRulesDataSource(t *testing.T) {
	rand := tfacctest.RandInt()
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_alb_rule.default.id}"]`,
		}),
		FakeConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_alb_rule.default.id}_fake"]`,
		}),
	}
	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"name_regex": `"${alicloud_alb_rule.default.rule_name}"`,
		}),
		FakeConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"name_regex": `"${alicloud_alb_rule.default.rule_name}_fake"`,
		}),
	}
	loadBalancerIdsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"load_balancer_ids": `["${alicloud_alb_load_balancer.default.id}"]`,
		}),
		FakeConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"load_balancer_ids": `["${alicloud_alb_load_balancer.default.id}_fake"]`,
		}),
	}
	listenerIdsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"listener_ids": `["${alicloud_alb_listener.default.id}"]`,
		}),
		FakeConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"listener_ids": `["${alicloud_alb_listener.default.id}_fake"]`,
		}),
	}
	ruleIdsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"rule_ids": `["${alicloud_alb_rule.default.id}"]`,
		}),
		FakeConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"rule_ids": `["${alicloud_alb_rule.default.id}_fake"]`,
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"status": `"Available"`,
		}),
		FakeConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"status": `"Provisioning"`,
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_alb_rule.default.id}"]`,
			"name_regex":        `"${alicloud_alb_rule.default.rule_name}"`,
			"load_balancer_ids": `["${alicloud_alb_load_balancer.default.id}"]`,
			"listener_ids":      `["${alicloud_alb_listener.default.id}"]`,
			"rule_ids":          `["${alicloud_alb_rule.default.id}"]`,
			"status":            `"Available"`,
		}),
		FakeConfig: testAccCheckAliCloudAlbRuleDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_alb_rule.default.id}_fake"]`,
			"name_regex":        `"${alicloud_alb_rule.default.rule_name}_fake"`,
			"load_balancer_ids": `["${alicloud_alb_load_balancer.default.id}_fake"]`,
			"listener_ids":      `["${alicloud_alb_listener.default.id}_fake"]`,
			"rule_ids":          `["${alicloud_alb_rule.default.id}_fake"]`,
			"status":            `"Provisioning"`,
		}),
	}

	var existDataAliCloudAlbRulesSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                        "1",
			"names.#":                      "1",
			"rules.#":                      "1",
			"rules.0.rule_name":            fmt.Sprintf("tf-testAccAlbRule%d", rand),
			"rules.0.status":               "Available",
			"rules.0.direction":            "Request",
			"rules.0.listener_id":          acctest.CHECKSET,
			"rules.0.priority":             "555",
			"rules.0.rule_actions.#":       "4",
			"rules.0.rule_actions.0.order": acctest.CHECKSET,
			"rules.0.rule_actions.0.type":  acctest.CHECKSET,
			"rules.0.rule_actions.0.traffic_limit_config.#":                                       "1",
			"rules.0.rule_actions.0.traffic_limit_config.0.qps":                                   "120",
			"rules.0.rule_actions.1.order":                                                        acctest.CHECKSET,
			"rules.0.rule_actions.1.type":                                                         "Cors",
			"rules.0.rule_actions.1.cors_config.#":                                                "1",
			"rules.0.rule_actions.1.cors_config.0.allow_origin.#":                                 "3",
			"rules.0.rule_actions.1.cors_config.0.allow_methods.#":                                "3",
			"rules.0.rule_actions.1.cors_config.0.allow_headers.#":                                "3",
			"rules.0.rule_actions.1.cors_config.0.expose_headers.#":                               "3",
			"rules.0.rule_actions.1.cors_config.0.allow_credentials":                              "on",
			"rules.0.rule_actions.1.cors_config.0.max_age":                                        "10",
			"rules.0.rule_actions.2.order":                                                        acctest.CHECKSET,
			"rules.0.rule_actions.2.type":                                                         acctest.CHECKSET,
			"rules.0.rule_actions.2.redirect_config.#":                                            "1",
			"rules.0.rule_actions.2.redirect_config.0.port":                                       "10",
			"rules.0.rule_actions.3.order":                                                        acctest.CHECKSET,
			"rules.0.rule_actions.3.type":                                                         "ForwardGroup",
			"rules.0.rule_actions.3.forward_group_config.#":                                       "1",
			"rules.0.rule_actions.3.forward_group_config.0.server_group_tuples.#":                 "1",
			"rules.0.rule_actions.3.forward_group_config.0.server_group_tuples.0.server_group_id": acctest.CHECKSET,
			"rules.0.rule_conditions.#":                                                           "1",
			"rules.0.rule_conditions.0.type":                                                      "SourceIp",
			"rules.0.rule_conditions.0.source_ip_config.#":                                        "1",
			"rules.0.rule_conditions.0.source_ip_config.0.values.#":                               "1",
			"rules.0.rule_conditions.0.source_ip_config.0.values.0":                               "192.168.0.0/24",
		}
	}
	var fakeDataAliCloudAlbRulesSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":   "0",
			"names.#": "0",
			"rules.#": "0",
		}
	}
	var alicloudAlbRuleCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_alb_rules.default",
		ExistMapFunc: existDataAliCloudAlbRulesSourceNameMapFunc,
		FakeMapFunc:  fakeDataAliCloudAlbRulesSourceNameMapFunc,
	}
	preCheck := func() {
		acctest.PreCheckWithRegions(t, true, connectivity.AlbSupportRegions)
	}
	alicloudAlbRuleCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, ruleIdsConf, idsConf, nameRegexConf, listenerIdsConf, statusConf, loadBalancerIdsConf, allConf)
}

func TestAccAliCloudALBRulesDataSourceDirection(t *testing.T) {
	rand := tfacctest.RandInt()
	directionConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudAlbRuleDataSourceDirection(rand, map[string]string{
			"direction": `"Response"`,
			"ids":       `["${alicloud_alb_rule.default.id}"]`,
		}),
		FakeConfig: testAccCheckAliCloudAlbRuleDataSourceDirection(rand, map[string]string{
			"direction": `"Request"`,
			"ids":       `["${alicloud_alb_rule.default.id}"]`,
		}),
	}

	var existDataAliCloudAlbRulesDirectionMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                          "1",
			"names.#":                        "1",
			"rules.#":                        "1",
			"rules.0.rule_name":              fmt.Sprintf("tf-testAccAlbRule%d", rand),
			"rules.0.status":                 "Available",
			"rules.0.direction":              "Response",
			"rules.0.listener_id":            acctest.CHECKSET,
			"rules.0.priority":               "666",
			"rules.0.rule_conditions.#":      "2",
			"rules.0.rule_conditions.0.type": "ResponseStatusCode",
			"rules.0.rule_conditions.0.response_status_code_config.#":          "1",
			"rules.0.rule_conditions.0.response_status_code_config.0.values.#": "1",
			"rules.0.rule_conditions.0.response_status_code_config.0.values.0": "500",
			"rules.0.rule_conditions.1.type":                                   "ResponseHeader",
			"rules.0.rule_conditions.1.response_header_config.#":               "1",
			"rules.0.rule_conditions.1.response_header_config.0.key":           "tf-response-header",
			"rules.0.rule_conditions.1.response_header_config.0.values.#":      "1",
			"rules.0.rule_conditions.1.response_header_config.0.values.0":      "tf-test-value",
			"rules.0.rule_actions.#":                                           "2",
			"rules.0.rule_actions.0.order":                                     acctest.CHECKSET,
			"rules.0.rule_actions.0.type":                                      "RemoveHeader",
			"rules.0.rule_actions.0.remove_header_config.#":                    "1",
			"rules.0.rule_actions.0.remove_header_config.0.key":                "tf-remove-header",
			"rules.0.rule_actions.1.order":                                     acctest.CHECKSET,
			"rules.0.rule_actions.1.type":                                      "FixedResponse",
			"rules.0.rule_actions.1.fixed_response_config.#":                   "1",
			"rules.0.rule_actions.1.fixed_response_config.0.http_code":         "200",
		}
	}
	var fakeDataAliCloudAlbRulesDirectionMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":   "0",
			"names.#": "0",
			"rules.#": "0",
		}
	}
	var alicloudAlbRulesDirectionCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_alb_rules.default",
		ExistMapFunc: existDataAliCloudAlbRulesDirectionMapFunc,
		FakeMapFunc:  fakeDataAliCloudAlbRulesDirectionMapFunc,
	}
	preCheck := func() {
		acctest.PreCheckWithRegions(t, true, connectivity.AlbSupportRegions)
	}
	alicloudAlbRulesDirectionCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, directionConf)
}

func testAccCheckAliCloudAlbRuleDataSourceDirection(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
	variable "name" {
		default = "tf-testAccAlbRule%d"
	}

	data "alicloud_alb_zones" "default" {
	}

	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "vswitch_1" {
		vpc_id       = alicloud_vpc.default.id
		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
		zone_id      = data.alicloud_alb_zones.default.zones.0.id
		vswitch_name = var.name
	}

	resource "alicloud_vswitch" "vswitch_2" {
		vpc_id       = alicloud_vpc.default.id
		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
		zone_id      = data.alicloud_alb_zones.default.zones.1.id
		vswitch_name = var.name
	}

	resource "alicloud_alb_load_balancer" "default" {
		vpc_id                 = alicloud_vpc.default.id
		address_type           = "Internet"
		address_allocated_mode = "Fixed"
		load_balancer_name     = var.name
		load_balancer_edition  = "Standard"
		load_balancer_billing_config {
			pay_type = "PayAsYouGo"
		}
		zone_mappings {
			vswitch_id = alicloud_vswitch.vswitch_1.id
			zone_id    = data.alicloud_alb_zones.default.zones.0.id
		}
		zone_mappings {
			vswitch_id = alicloud_vswitch.vswitch_2.id
			zone_id    = data.alicloud_alb_zones.default.zones.1.id
		}
	}

	resource "alicloud_alb_server_group" "default" {
		protocol          = "HTTP"
		vpc_id            = alicloud_vpc.default.id
		server_group_name = var.name
		health_check_config {
			health_check_enabled = "false"
		}
		sticky_session_config {
			sticky_session_enabled = "false"
		}
	}

	resource "alicloud_alb_listener" "default" {
		load_balancer_id     = alicloud_alb_load_balancer.default.id
		listener_protocol    = "HTTP"
		listener_port        = 8080
		listener_description = var.name
		default_actions {
			type = "ForwardGroup"
			forward_group_config {
				server_group_tuples {
					server_group_id = alicloud_alb_server_group.default.id
				}
			}
		}
	}

	resource "alicloud_alb_rule" "default" {
		rule_name   = var.name
		listener_id = alicloud_alb_listener.default.id
		priority    = "666"
		direction   = "Response"
		rule_conditions {
			response_status_code_config {
				values = ["500"]
			}
			type = "ResponseStatusCode"
		}
		rule_conditions {
			response_header_config {
				key    = "tf-response-header"
				values = ["tf-test-value"]
			}
			type = "ResponseHeader"
		}
		rule_actions {
			remove_header_config {
				key = "tf-remove-header"
			}
			order = 1
			type  = "RemoveHeader"
		}
		rule_actions {
			fixed_response_config {
				content      = "tf-testAcc"
				content_type = "application/json"
				http_code    = "200"
			}
			order = 2
			type  = "FixedResponse"
		}
	}

	data "alicloud_alb_rules" "default" {
	%s
	}
`, rand, strings.Join(pairs, " \n "))
	return config
}

func testAccCheckAliCloudAlbRuleDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
	variable "name" {
  		default = "tf-testAccAlbRule%d"
	}

	data "alicloud_alb_zones" "default" {
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "vswitch_1" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_alb_zones.default.zones.0.id
  		vswitch_name = var.name
	}

	resource "alicloud_vswitch" "vswitch_2" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
  		zone_id      = data.alicloud_alb_zones.default.zones.1.id
  		vswitch_name = var.name
	}

	resource "alicloud_alb_load_balancer" "default" {
  		vpc_id                 = alicloud_vpc.default.id
  		address_type           = "Internet"
  		address_allocated_mode = "Fixed"
  		load_balancer_name     = var.name
  		load_balancer_edition  = "Standard"
  		load_balancer_billing_config {
    		pay_type = "PayAsYouGo"
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_1.id
    		zone_id    = data.alicloud_alb_zones.default.zones.0.id
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_2.id
    		zone_id    = data.alicloud_alb_zones.default.zones.1.id
  		}
	}

	resource "alicloud_alb_server_group" "default" {
  		protocol          = "HTTP"
  		vpc_id            = alicloud_vpc.default.id
  		server_group_name = var.name
  		health_check_config {
    		health_check_enabled = "false"
  		}
  		sticky_session_config {
    		sticky_session_enabled = "false"
  		}
	}

	resource "alicloud_alb_listener" "default" {
  		load_balancer_id     = alicloud_alb_load_balancer.default.id
  		listener_protocol    = "HTTP"
  		listener_port        = 8080
  		listener_description = var.name
  		default_actions {
    		type = "ForwardGroup"
    		forward_group_config {
      			server_group_tuples {
        			server_group_id = alicloud_alb_server_group.default.id
      			}
			}
  		}
	}

	resource "alicloud_alb_rule" "default" {
  		rule_name   = var.name
  		listener_id = alicloud_alb_listener.default.id
  		priority    = "555"
  		rule_conditions {
    		source_ip_config {
      			values = ["192.168.0.0/24"]
    		}
    		type = "SourceIp"
		}
  		rule_actions {
    		traffic_limit_config {
      			qps        = "120"
      			per_ip_qps = "120"
    		}
    		order = 1
    		type  = "TrafficLimit"
  		}
  		rule_actions {
    		cors_config {
      			allow_origin      = ["http://test1.com", "http://test2.com", "http://test3.com"]
      			allow_methods     = ["GET", "POST", "PUT"]
      			allow_headers     = ["tf_test", "tf_test2", "tf_test3"]
      			expose_headers    = ["tf_test", "tf_test2", "tf_test3"]
      			allow_credentials = "on"
      			max_age           = 10
    		}
    		order = 2
    		type  = "Cors"
  		}
  		rule_actions {
    		redirect_config {
      			host      = "ww.ali.com"
      			http_code = "301"
      			path      = "/test"
      			port      = "10"
      			protocol  = "HTTP"
      			query     = "query"
    		}
    		order = 3
    		type  = "Redirect"
  		}
    		rule_actions {
    			forward_group_config {
    				server_group_tuples {
    					server_group_id = alicloud_alb_server_group.default.id
    				}
    			}
    			order = 9
    		type  = "ForwardGroup"
    		}
	}

	data "alicloud_alb_rules" "default" {
	%s
	}
`, rand, strings.Join(pairs, " \n "))
	return config
}
