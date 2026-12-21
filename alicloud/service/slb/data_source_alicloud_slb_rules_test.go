package slb_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAlicloudSLBRulesDataSource_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	basicConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudSlbRulesDataSourceConfig(rand, map[string]string{
			"load_balancer_id": `"${alicloud_slb_rule.default.load_balancer_id}"`,
			"frontend_port":    `"${alicloud_slb_rule.default.frontend_port}"`,
		}),
	}

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudSlbRulesDataSourceConfig(rand, map[string]string{
			"load_balancer_id": `"${alicloud_slb_rule.default.load_balancer_id}"`,
			"frontend_port":    `"${alicloud_slb_rule.default.frontend_port}"`,
			"name_regex":       `"${alicloud_slb_rule.default.name}"`,
		}),
		FakeConfig: testAccCheckAlicloudSlbRulesDataSourceConfig(rand, map[string]string{
			"load_balancer_id": `"${alicloud_slb_rule.default.load_balancer_id}"`,
			"frontend_port":    `"${alicloud_slb_rule.default.frontend_port}"`,
			"name_regex":       `"${alicloud_slb_rule.default.name}_fake"`,
		}),
	}

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudSlbRulesDataSourceConfig(rand, map[string]string{
			"load_balancer_id": `"${alicloud_slb_rule.default.load_balancer_id}"`,
			"frontend_port":    `"${alicloud_slb_rule.default.frontend_port}"`,
			"ids":              `["${alicloud_slb_rule.default.id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudSlbRulesDataSourceConfig(rand, map[string]string{
			"load_balancer_id": `"${alicloud_slb_rule.default.load_balancer_id}"`,
			"frontend_port":    `"${alicloud_slb_rule.default.frontend_port}"`,
			"ids":              `["${alicloud_slb_rule.default.id}_fake"]`,
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudSlbRulesDataSourceConfig(rand, map[string]string{
			"load_balancer_id": `"${alicloud_slb_rule.default.load_balancer_id}"`,
			"frontend_port":    `"${alicloud_slb_rule.default.frontend_port}"`,
			"ids":              `["${alicloud_slb_rule.default.id}"]`,
			"name_regex":       `"${alicloud_slb_rule.default.name}"`,
		}),
		FakeConfig: testAccCheckAlicloudSlbRulesDataSourceConfig(rand, map[string]string{
			"load_balancer_id": `"${alicloud_slb_rule.default.load_balancer_id}"`,
			"frontend_port":    `"${alicloud_slb_rule.default.frontend_port}"`,
			"ids":              `["${alicloud_slb_rule.default.id}_fake"]`,
			"name_regex":       `"${alicloud_slb_rule.default.name}"`,
		}),
	}

	var existSLBRulesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"slb_rules.#":                 "1",
			"ids.#":                       "1",
			"names.#":                     "1",
			"slb_rules.0.id":              CHECKSET,
			"slb_rules.0.name":            fmt.Sprintf("tf-testaccslbrulesdatasourcebasic%d", rand),
			"slb_rules.0.domain":          "*.aliyun.com",
			"slb_rules.0.url":             "/image",
			"slb_rules.0.server_group_id": CHECKSET,
		}
	}

	var fakeSLBRulesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"slb_rules.#": "0",
			"ids.#":       "0",
			"names.#":     "0",
		}
	}

	var slbRulesCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_slb_rules.default",
		ExistMapFunc: existSLBRulesMapFunc,
		FakeMapFunc:  fakeSLBRulesMapFunc,
	}

	slbRulesCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, func() {
		acctest.PreCheck(t)
		acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
	}, basicConf, nameRegexConf, idsConf, allConf)
}

func TestAccAliCloudSLBRulesDataSource_listenerProtocol(t *testing.T) {
	name := fmt.Sprintf("tf-testaccslbrulesprotocol%d", tfacctest.RandIntRange(10000, 99999))
	dataSourceId := "data.alicloud_slb_rules.default"
	check := resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(dataSourceId, "slb_rules.#", "1"),
		resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
		resource.TestCheckResourceAttr(dataSourceId, "names.#", "1"),
		resource.TestCheckResourceAttrPair(dataSourceId, "slb_rules.0.id", "alicloud_slb_rule.default", "id"),
		resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", "alicloud_slb_rule.default", "id"),
		resource.TestCheckResourceAttr(dataSourceId, "slb_rules.0.name", name+"-http"),
		resource.TestCheckResourceAttr(dataSourceId, "slb_rules.0.domain", "*.aliyun.com"),
		resource.TestCheckResourceAttr(dataSourceId, "slb_rules.0.url", "/image"),
		resource.TestCheckResourceAttrSet(dataSourceId, "slb_rules.0.server_group_id"),
	)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckAlicloudSlbRulesListenerProtocolConfig(name, ""),
				Check:  check,
			},
			{
				Config: testAccCheckAlicloudSlbRulesListenerProtocolConfig(name, `listener_protocol = "http"`),
				Check:  check,
			},
			{
				Config: testAccCheckAlicloudSlbRulesListenerProtocolConfig(name, `listener_protocol = "udp"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "slb_rules.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "0"),
				),
			},
			{
				Config:      testAccCheckAlicloudSlbRulesListenerProtocolConfig(name, `listener_protocol = ""`),
				ExpectError: regexp.MustCompile("listener_protocol.*to be one of"),
			},
			{
				Config: testAccCheckAlicloudSlbRulesListenerProtocolConfig(name, `listener_protocol = "http"`),
				Check:  check,
			},
		},
	})
}

func testAccCheckAlicloudSlbRulesListenerProtocolConfig(name, protocolFilter string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_slb_rule" "default" {
  load_balancer_id  = alicloud_slb_load_balancer.default.id
  frontend_port     = alicloud_slb_listener.default.frontend_port
  listener_protocol = "http"
  name              = "${var.name}-http"
  domain            = "*.aliyun.com"
  url               = "/image"
  server_group_id   = alicloud_slb_server_group.default.id
}

data "alicloud_slb_rules" "default" {
  load_balancer_id = alicloud_slb_rule.default.load_balancer_id
  frontend_port    = alicloud_slb_rule.default.frontend_port
  %s
}
`, resourceSlbRuleListenerProtocolDependence(name), protocolFilter)
}

func testAccCheckAlicloudSlbRulesDataSourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`
variable "name" {
	default = "tf-testaccslbrulesdatasourcebasic%d"
}

data "alicloud_images" "default" {
  name_regex = "^ubuntu"
  most_recent = true
  owners = "system"
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
}
data "alicloud_instance_types" "default" {
	instance_type_family = "ecs.g7"
	system_disk_category = "cloud_essd"
}

resource "alicloud_vpc" "default" {
	vpc_name   = var.name
	cidr_block = "172.16.0.0/16"
}

data "alicloud_slb_zones" "default" {
	available_slb_address_type = "vpc"
}

resource "alicloud_vswitch" "default" {
	vswitch_name = var.name
	vpc_id       = alicloud_vpc.default.id
	cidr_block   = "172.16.0.0/24"
	zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
}

resource "alicloud_security_group" "default" {
	name = "${var.name}"
	vpc_id = alicloud_vpc.default.id
}

resource "alicloud_slb_load_balancer" "default" {
  load_balancer_name = "${var.name}"
  vswitch_id = alicloud_vswitch.default.id
  load_balancer_spec = "slb.s1.small"
}

resource "alicloud_slb_listener" "default" {
  load_balancer_id = "${alicloud_slb_load_balancer.default.id}"
  backend_port = 80
  frontend_port = 80
  protocol = "http"
  sticky_session = "on"
  sticky_session_type = "insert"
  cookie = "${var.name}"
  cookie_timeout = 86400
  health_check = "on"
  health_check_uri = "/cons"
  health_check_connect_port = 20
  healthy_threshold = 8
  unhealthy_threshold = 8
  health_check_timeout = 8
  health_check_interval = 5
  health_check_http_code = "http_2xx,http_3xx"
  bandwidth = 10
  x_forwarded_for  {
    retrive_slb_ip = true
    retrive_slb_id = true
  }
}

resource "alicloud_instance" "default" {
  image_id = "${data.alicloud_images.default.images.0.id}"
  availability_zone = "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"
  instance_type = "${data.alicloud_instance_types.default.instance_types.0.id}"
  internet_charge_type = "PayByTraffic"
  system_disk_category = "cloud_essd"

  security_groups = ["${alicloud_security_group.default.id}"]
  instance_name = "${var.name}"
  vswitch_id = alicloud_vswitch.default.id
}

resource "alicloud_slb_server_group" "default" {
  load_balancer_id = "${alicloud_slb_load_balancer.default.id}"
  servers {
      server_ids = ["${alicloud_instance.default.id}"]
      port = 80
      weight = 100
    }
}

resource "alicloud_slb_rule" "default" {
  load_balancer_id = "${alicloud_slb_load_balancer.default.id}"
  frontend_port = "${alicloud_slb_listener.default.frontend_port}"
  name = "${var.name}"
  domain = "*.aliyun.com"
  url = "/image"
  server_group_id = "${alicloud_slb_server_group.default.id}"
}

data "alicloud_slb_rules" "default" {
  %s
}
`, rand, strings.Join(pairs, "\n  "))
	return config
}
