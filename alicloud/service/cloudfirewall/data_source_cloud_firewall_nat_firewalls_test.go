package cloudfirewall_test

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAlicloudCloudFirewallNatFirewallDataSource(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	rand := tfacctest.RandIntRange(1000000, 9999999)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids": `["${alicloud_cloud_firewall_nat_firewall.default.id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids": `["${alicloud_cloud_firewall_nat_firewall.default.id}_fake"]`,
		}),
	}

	LangConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":  `["${alicloud_cloud_firewall_nat_firewall.default.id}"]`,
			"lang": `"zh"`,
		}),
		FakeConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":  `["${alicloud_cloud_firewall_nat_firewall.default.id}_fake"]`,
			"lang": `"zh_fake"`,
		}),
	}
	ProxyNameConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":        `["${alicloud_cloud_firewall_nat_firewall.default.id}"]`,
			"proxy_name": `"YQC-防火墙测试"`,
		}),
		FakeConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":        `["${alicloud_cloud_firewall_nat_firewall.default.id}_fake"]`,
			"proxy_name": `"YQC-防火墙测试_fake"`,
		}),
	}
	VpcIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":    `["${alicloud_cloud_firewall_nat_firewall.default.id}"]`,
			"vpc_id": `"${alicloud_vpc.defaultikZ0gD.id}"`,
		}),
		FakeConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":    `["${alicloud_cloud_firewall_nat_firewall.default.id}_fake"]`,
			"vpc_id": `"${alicloud_vpc.defaultikZ0gD.id}_fake"`,
		}),
	}
	NatGatewayIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":            `["${alicloud_cloud_firewall_nat_firewall.default.id}"]`,
			"nat_gateway_id": `"${alicloud_nat_gateway.default2iRZpC.id}"`,
		}),
		FakeConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":            `["${alicloud_cloud_firewall_nat_firewall.default.id}_fake"]`,
			"nat_gateway_id": `"${alicloud_nat_gateway.default2iRZpC.id}_fake"`,
		}),
	}
	StatusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":    `["${alicloud_cloud_firewall_nat_firewall.default.id}"]`,
			"status": `"closed"`,
		}),
		FakeConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":    `["${alicloud_cloud_firewall_nat_firewall.default.id}_fake"]`,
			"status": `"closed_fake"`,
		}),
	}
	RegionNoConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":       `["${alicloud_cloud_firewall_nat_firewall.default.id}"]`,
			"region_no": `"cn-hangzhou"`,
		}),
		FakeConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":       `["${alicloud_cloud_firewall_nat_firewall.default.id}_fake"]`,
			"region_no": `"cn-shenzhen"`,
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":  `["${alicloud_cloud_firewall_nat_firewall.default.id}"]`,
			"lang": `"zh"`,

			"proxy_name": `"YQC-防火墙测试"`,

			"vpc_id": `"${alicloud_vpc.defaultikZ0gD.id}"`,

			"nat_gateway_id": `"${alicloud_nat_gateway.default2iRZpC.id}"`,

			"status": `"closed"`,

			"region_no": `"cn-hangzhou"`,
		}),
		FakeConfig: testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand, map[string]string{
			"ids":  `["${alicloud_cloud_firewall_nat_firewall.default.id}_fake"]`,
			"lang": `"zh_fake"`,

			"proxy_name": `"YQC-防火墙测试_fake"`,

			"vpc_id": `"${alicloud_vpc.defaultikZ0gD.id}_fake"`,

			"nat_gateway_id": `"${alicloud_nat_gateway.default2iRZpC.id}_fake"`,

			"status": `"closed_fake"`,

			"region_no": `"cn-shenzhen"`,
		}),
	}

	steps := []resource.TestStep{
		{
			Config: testAccCheckAlicloudCloudFirewallNatFirewallDependenceConfig(rand),
			Check: func(_ *terraform.State) error {
				// Cloud Firewall syncs a new NAT gateway's EIP and SNAT entries within 1-2 minutes.
				time.Sleep(3 * time.Minute)
				return nil
			},
		},
	}
	steps = append(steps, natFirewallDataSourceSteps(t, &CloudFirewallNatFirewallCheckInfo, rand, idsConf, LangConf, ProxyNameConf, VpcIdConf, NatGatewayIdConf, StatusConf, RegionNoConf, allConf)...)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps:             steps,
	})
}

func natFirewallDataSourceSteps(t *testing.T, info *acctest.DataSourceAttr, rand int, configs ...acctest.DataSourceTestAccConfig) []resource.TestStep {
	t.Helper()
	exist := acctest.ResourceAttrInit(info.ResourceId, info.ExistMapFunc(rand)).ResourceAttrMapUpdateSet()
	empty := acctest.ResourceAttrInit(info.ResourceId, info.FakeMapFunc(rand)).ResourceAttrMapUpdateSet()
	var steps []resource.TestStep
	for _, conf := range configs {
		if conf.ExistConfig != "" {
			steps = append(steps, resource.TestStep{
				Config: conf.ExistConfig,
				Check:  resource.ComposeTestCheckFunc(exist(conf.ExistChangMap)),
			})
		}
		if conf.FakeConfig != "" {
			steps = append(steps, resource.TestStep{
				Config: conf.FakeConfig,
				Check:  resource.ComposeTestCheckFunc(empty(conf.FakeChangMap)),
			})
		}
	}
	return steps
}

var existCloudFirewallNatFirewallMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"firewalls.#":                        "1",
		"firewalls.0.member_uid":             acctest.CHECKSET,
		"firewalls.0.nat_gateway_name":       acctest.CHECKSET,
		"firewalls.0.proxy_id":               acctest.CHECKSET,
		"firewalls.0.strict_mode":            acctest.CHECKSET,
		"firewalls.0.vpc_id":                 acctest.CHECKSET,
		"firewalls.0.proxy_name":             acctest.CHECKSET,
		"firewalls.0.nat_route_entry_list.#": acctest.CHECKSET,
		"firewalls.0.nat_gateway_id":         acctest.CHECKSET,
		"firewalls.0.ali_uid":                acctest.CHECKSET,
		"firewalls.0.region_no":              acctest.CHECKSET,
		"firewalls.0.status":                 acctest.CHECKSET,
	}
}

var fakeCloudFirewallNatFirewallMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"firewalls.#": "0",
	}
}

var CloudFirewallNatFirewallCheckInfo = acctest.DataSourceAttr{
	ResourceId:   "data.alicloud_cloud_firewall_nat_firewalls.default",
	ExistMapFunc: existCloudFirewallNatFirewallMapFunc,
	FakeMapFunc:  fakeCloudFirewallNatFirewallMapFunc,
}

func testAccCheckAlicloudCloudFirewallNatFirewallDependenceConfig(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default = "tf-testAccCloudFirewallNatFirewall%d"
}
data "alicloud_regions" "current" {
  current = true
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultikZ0gD" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "defaultp4O7qi" {
  vpc_id       = alicloud_vpc.defaultikZ0gD.id
  cidr_block   = "172.16.6.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_nat_gateway" "default2iRZpC" {
  eip_bind_mode    = "MULTI_BINDED"
  vpc_id           = alicloud_vpc.defaultikZ0gD.id
  nat_gateway_name = var.name
  payment_type     = "PayAsYouGo"
  vswitch_id       = alicloud_vswitch.defaultp4O7qi.id
  nat_type         = "Enhanced"
  network_type = "internet"
}

resource "alicloud_eip_address" "defaultyiRwgs" {
  address_name = var.name
}

resource "alicloud_eip_association" "defaults2MTuO" {
  instance_id   = alicloud_nat_gateway.default2iRZpC.id
  allocation_id = alicloud_eip_address.defaultyiRwgs.id
  mode          = "NAT"
  instance_type = "Nat"
}

resource "alicloud_snat_entry" "defaultAKE43g" {
  snat_ip           = alicloud_eip_address.defaultyiRwgs.ip_address
  snat_table_id     = alicloud_nat_gateway.default2iRZpC.snat_table_ids
  source_vswitch_id = alicloud_vswitch.defaultp4O7qi.id
}
`, rand)
}

func testAccCheckAlicloudCloudFirewallNatFirewallSourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`%s
resource "alicloud_cloud_firewall_nat_firewall" "default" {
  vswitch_cidr = "172.16.5.0/24"
  region_no = "${data.alicloud_regions.current.ids.0}"
  nat_gateway_id = "${alicloud_nat_gateway.default2iRZpC.id}"
  vswitch_id = "${alicloud_snat_entry.defaultAKE43g.source_vswitch_id}"
  vswitch_auto = "true"
  strict_mode = "0"
  vpc_id = "${alicloud_vpc.defaultikZ0gD.id}"
  nat_route_entry_list {
    nexthop_id = "${alicloud_nat_gateway.default2iRZpC.id}"
    destination_cidr = "0.0.0.0/0"
    nexthop_type = "NatGateway"
    route_table_id = "${alicloud_vpc.defaultikZ0gD.route_table_id}"
  }
  
  proxy_name = "YQC-防火墙测试"
  status = "closed"
  firewall_switch = "close"
}

data "alicloud_cloud_firewall_nat_firewalls" "default" {
%s
}
`, testAccCheckAlicloudCloudFirewallNatFirewallDependenceConfig(rand), strings.Join(pairs, "\n   "))
	return config
}

func TestUnitCloudFirewallNatFirewallsDataSourcePageNoPagination(t *testing.T) {
	var pageNos []string
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Form.Get("Action"); got != "DescribeNatFirewallList" {
			t.Errorf("unexpected action %q", got)
		}
		if got := r.Form.Get("PageNumber"); got != "" {
			t.Errorf("data source must send PageNo instead of PageNumber, got PageNumber=%q", got)
		}
		pageNos = append(pageNos, r.Form.Get("PageNo"))
		switch r.Form.Get("PageNo") {
		case "1":
			items := make([]interface{}, helper.PageSizeLarge)
			for i := range items {
				items[i] = map[string]interface{}{"ProxyId": fmt.Sprintf("proxy-%d", i), "ProxyName": fmt.Sprintf("name-%d", i)}
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 51, "NatFirewallList": items})
		case "2":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 51, "NatFirewallList": []interface{}{
				map[string]interface{}{"ProxyId": "proxy-50", "ProxyName": "name-50"},
			}})
		default:
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 51, "NatFirewallList": []interface{}{}})
		}
	})
	ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("data source read failed: %v", err)
	}
	if len(pageNos) != 3 || pageNos[0] != "1" || pageNos[1] != "2" || pageNos[2] != "3" {
		t.Fatalf("Describe PageNo sequence = %v, want [1 2 3] including the empty terminal page", pageNos)
	}
	if got := len(d.Get("ids").([]interface{})); got != 51 {
		t.Fatalf("data source collected %d ids, want 51", got)
	}
}

func TestUnitCloudFirewallNatFirewallsDataSourceFailsOnRepeatedPage(t *testing.T) {
	requests := 0
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		items := natFirewallUnitItems(0, helper.PageSizeLarge)
		writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100, "NatFirewallList": items})
	})
	ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
	err := ds.Read(d, client)
	if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "repeats page 1") {
		t.Fatalf("repeated page error = %v, want an explicit incomplete pagination error", err)
	}
	if requests != 2 {
		t.Fatalf("repeated page must stop after 2 requests, got %d", requests)
	}
}

func TestUnitCloudFirewallNatFirewallsDataSourceRejectsIncompletePaginationVariants(t *testing.T) {
	t.Run("missing total count fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			if r.Form.Get("PageNo") == "1" {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"NatFirewallList": natFirewallUnitItems(0, helper.PageSizeLarge)})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"NatFirewallList": []interface{}{}})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "missing or invalid TotalCount") {
			t.Fatalf("missing total count error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 1 {
			t.Fatalf("requests=%d, want 1 before failing on the missing TotalCount", requests)
		}
	})

	t.Run("underreported total count with repeated page fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 40, "NatFirewallList": natFirewallUnitItems(0, helper.PageSizeLarge)})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "page 2 repeats page 1") {
			t.Fatalf("underreported total count error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 2 {
			t.Fatalf("requests=%d, want 2 before failing on the repeated page", requests)
		}
	})

	t.Run("empty page before total count coverage fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			if r.Form.Get("PageNo") == "1" {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100, "NatFirewallList": natFirewallUnitItems(0, helper.PageSizeLarge)})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100, "NatFirewallList": []interface{}{}})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "empty page 2 after 50 of 100") {
			t.Fatalf("early empty page error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 2 {
			t.Fatalf("requests=%d, want 2 before failing on the early empty page", requests)
		}
	})

	t.Run("empty page before overreported total count coverage fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			switch r.Form.Get("PageNo") {
			case "1":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 200, "NatFirewallList": natFirewallUnitItems(0, helper.PageSizeLarge)})
			case "2":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 200, "NatFirewallList": natFirewallUnitItems(helper.PageSizeLarge, helper.PageSizeLarge)})
			default:
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 200, "NatFirewallList": []interface{}{}})
			}
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "empty page 3 after 100 of 200") {
			t.Fatalf("overreported total count error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 3 {
			t.Fatalf("requests=%d, want 3 before failing on the early empty page", requests)
		}
	})

	t.Run("underreported total count with empty page returns collected items", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			if r.Form.Get("PageNo") == "1" {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 40, "NatFirewallList": natFirewallUnitItems(0, helper.PageSizeLarge)})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 40, "NatFirewallList": []interface{}{}})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		if err := ds.Read(d, client); err != nil {
			t.Fatalf("total below scanned items must not fail the read: %v", err)
		}
		if requests != 2 || len(d.Get("ids").([]interface{})) != helper.PageSizeLarge {
			t.Fatalf("requests=%d ids=%d, want 2 requests and %d items", requests, len(d.Get("ids").([]interface{})), helper.PageSizeLarge)
		}
	})

	t.Run("invalid total count fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			if r.Form.Get("PageNo") == "1" {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": "invalid", "NatFirewallList": natFirewallUnitItems(0, 1)})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": "invalid", "NatFirewallList": []interface{}{}})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "missing or invalid TotalCount") {
			t.Fatalf("invalid total count error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 1 {
			t.Fatalf("requests=%d, want 1 before failing on the invalid TotalCount", requests)
		}
	})

	t.Run("non adjacent repeated page fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			switch r.Form.Get("PageNo") {
			case "1", "3":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 150, "NatFirewallList": natFirewallUnitItems(0, helper.PageSizeLarge)})
			default:
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 150, "NatFirewallList": natFirewallUnitItems(helper.PageSizeLarge, helper.PageSizeLarge)})
			}
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "page 3 repeats page 1") {
			t.Fatalf("non adjacent repeated page error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 3 {
			t.Fatalf("requests=%d, want 3 before failing on the repeated page", requests)
		}
	})

	t.Run("clamped repeated page fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 2, "NatFirewallList": natFirewallUnitItems(0, 1)})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "page 2 repeats page 1") {
			t.Fatalf("clamped repeated page error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 2 {
			t.Fatalf("requests=%d, want 2 before failing on the clamped repeated page", requests)
		}
	})

	t.Run("clamped repeat after collecting reported total succeeds", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 1, "NatFirewallList": natFirewallUnitItems(0, 1)})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		if err := ds.Read(d, client); err != nil {
			t.Fatalf("clamped repeat after full coverage must not fail the read: %v", err)
		}
		if requests != 2 || len(d.Get("ids").([]interface{})) != 1 {
			t.Fatalf("requests=%d ids=%d, want 2 requests and 1 collected item", requests, len(d.Get("ids").([]interface{})))
		}
	})

	t.Run("adjacent repeat after total count shrinks fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			switch r.Form.Get("PageNo") {
			case "1":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 4, "NatFirewallList": []interface{}{
					map[string]interface{}{"ProxyId": "proxy-x", "ProxyName": "name-x"},
					map[string]interface{}{"ProxyId": "proxy-a", "ProxyName": "name-a"},
				}})
			case "2", "3":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 3, "NatFirewallList": []interface{}{
					map[string]interface{}{"ProxyId": "proxy-a", "ProxyName": "name-a"},
					map[string]interface{}{"ProxyId": "proxy-b", "ProxyName": "name-b"},
				}})
			default:
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 4, "NatFirewallList": []interface{}{}})
			}
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "page 3 repeats page 2") {
			t.Fatalf("shrinking total count error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 3 {
			t.Fatalf("requests=%d, want 3 before failing on the repeated page", requests)
		}
	})

	t.Run("page limit reached fails read", func(t *testing.T) {
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			page, err := strconv.Atoi(r.Form.Get("PageNo"))
			if err != nil {
				t.Errorf("unexpected PageNo %q", r.Form.Get("PageNo"))
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100000, "NatFirewallList": natFirewallUnitItems(page-1, 1)})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "page limit 1000 reached after 1000 items") {
			t.Fatalf("page limit error = %v, want an explicit incomplete pagination error", err)
		}
	})
}

func TestUnitCloudFirewallNatFirewallsDataSourceDoesNotStopAtTotalCount(t *testing.T) {
	t.Run("items beyond underreported total count are collected", func(t *testing.T) {
		var pageNos []string
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			page := r.Form.Get("PageNo")
			pageNos = append(pageNos, page)
			switch page {
			case "1":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 10, "NatFirewallList": natFirewallUnitItems(0, 10)})
			case "2":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 10, "NatFirewallList": natFirewallUnitItems(10, 1)})
			default:
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 10, "NatFirewallList": []interface{}{}})
			}
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		if err := ds.Read(d, client); err != nil {
			t.Fatalf("data source read failed: %v", err)
		}
		if len(pageNos) != 3 || pageNos[0] != "1" || pageNos[1] != "2" || pageNos[2] != "3" {
			t.Fatalf("Describe PageNo sequence = %v, want [1 2 3]", pageNos)
		}
		ids := d.Get("ids").([]interface{})
		if len(ids) != 11 || ids[10] != "proxy-10" {
			t.Fatalf("collected %d ids, want 11 items including proxy-10", len(ids))
		}
	})

	t.Run("full pages beyond low total count are collected", func(t *testing.T) {
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.Form.Get("PageNo") {
			case "1":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 50, "NatFirewallList": natFirewallUnitItems(0, helper.PageSizeLarge)})
			case "2":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 50, "NatFirewallList": natFirewallUnitItems(helper.PageSizeLarge, helper.PageSizeLarge)})
			default:
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 50, "NatFirewallList": []interface{}{}})
			}
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		if err := ds.Read(d, client); err != nil {
			t.Fatalf("data source read failed: %v", err)
		}
		if got := len(d.Get("ids").([]interface{})); got != 2*helper.PageSizeLarge {
			t.Fatalf("collected %d ids, want %d items across two pages", got, 2*helper.PageSizeLarge)
		}
	})
}

func TestUnitCloudFirewallNatFirewallsDataSourceRequiresTotalCount(t *testing.T) {
	t.Run("short pages without total count fail read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			page := r.Form.Get("PageNo")
			switch page {
			case "1":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"NatFirewallList": natFirewallUnitItems(0, 20)})
			case "2":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"NatFirewallList": natFirewallUnitItems(20, 20)})
			default:
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"NatFirewallList": []interface{}{}})
			}
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "missing or invalid TotalCount") {
			t.Fatalf("missing total count error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 1 {
			t.Fatalf("requests=%d, want 1 before failing on the missing TotalCount", requests)
		}
	})

	t.Run("empty first page without total count fails read", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"NatFirewallList": []interface{}{}})
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "missing or invalid TotalCount") {
			t.Fatalf("missing total count error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 1 {
			t.Fatalf("requests=%d, want 1 before failing on the missing TotalCount", requests)
		}
	})
}

func TestUnitCloudFirewallNatFirewallsDataSourceShortPagesWithTotalCount(t *testing.T) {
	var pageNos []string
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		page := r.Form.Get("PageNo")
		pageNos = append(pageNos, page)
		start := 0
		switch page {
		case "1":
			start = 0
		case "2":
			start = 20
		case "3":
			start = 40
		case "4":
			start = 60
		case "5":
			start = 80
		default:
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100, "NatFirewallList": []interface{}{}})
			return
		}
		writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100, "NatFirewallList": natFirewallUnitItems(start, 20)})
	})
	ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("data source read failed: %v", err)
	}
	if len(pageNos) != 6 || pageNos[0] != "1" || pageNos[4] != "5" || pageNos[5] != "6" {
		t.Fatalf("Describe PageNo sequence = %v, want [1 2 3 4 5 6] with verification page after TotalCount", pageNos)
	}
	ids := d.Get("ids").([]interface{})
	if len(ids) != 100 || ids[0] != "proxy-0" || ids[99] != "proxy-99" {
		t.Fatalf("collected %d ids, want 100 items proxy-0..proxy-99", len(ids))
	}
}

func natFirewallUnitItems(start, count int) []interface{} {
	items := make([]interface{}, count)
	for i := range items {
		items[i] = map[string]interface{}{"ProxyId": fmt.Sprintf("proxy-%d", start+i), "ProxyName": fmt.Sprintf("name-%d", start+i)}
	}
	return items
}

func TestUnitCloudFirewallNatFirewallsDataSourceFiltersIdsAcrossPages(t *testing.T) {
	var pageNos []string
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		pageNos = append(pageNos, r.Form.Get("PageNo"))
		switch r.Form.Get("PageNo") {
		case "1":
			items := make([]interface{}, helper.PageSizeLarge)
			for i := range items {
				items[i] = map[string]interface{}{"ProxyId": fmt.Sprintf("proxy-%d", i), "ProxyName": fmt.Sprintf("name-%d", i)}
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 52, "NatFirewallList": items})
		case "2":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 52, "NatFirewallList": []interface{}{
				map[string]interface{}{"ProxyId": "proxy-50", "ProxyName": "name-50"},
				map[string]interface{}{"ProxyId": "proxy-51", "ProxyName": "name-51"},
			}})
		default:
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 52, "NatFirewallList": []interface{}{}})
		}
	})
	ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"region_no": "cn-hangzhou",
		"ids":       []interface{}{"proxy-0", "proxy-51"},
	})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("data source read failed: %v", err)
	}
	if len(pageNos) != 3 || pageNos[0] != "1" || pageNos[1] != "2" || pageNos[2] != "3" {
		t.Fatalf("Describe PageNo sequence = %v, want [1 2 3]", pageNos)
	}
	ids := d.Get("ids").([]interface{})
	if len(ids) != 2 || ids[0] != "proxy-0" || ids[1] != "proxy-51" {
		t.Fatalf("filtered ids = %v, want [proxy-0 proxy-51]", ids)
	}
}

func TestUnitCloudFirewallNatFirewallsDataSourceDeduplicatesByProxyId(t *testing.T) {
	t.Run("changed duplicate across pages keeps one entry per proxy id", func(t *testing.T) {
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.Form.Get("PageNo") {
			case "1":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 3, "NatFirewallList": []interface{}{
					map[string]interface{}{"ProxyId": "proxy-f22-a", "ProxyName": "name-a"},
					map[string]interface{}{"ProxyId": "proxy-f22-b", "ProxyName": "name-b-v1"},
				}})
			case "2":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 3, "NatFirewallList": []interface{}{
					map[string]interface{}{"ProxyId": "proxy-f22-b", "ProxyName": "name-b-v2"},
					map[string]interface{}{"ProxyId": "proxy-f22-d", "ProxyName": "name-d"},
				}})
			default:
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 3, "NatFirewallList": []interface{}{}})
			}
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		if err := ds.Read(d, client); err != nil {
			t.Fatalf("data source read failed: %v", err)
		}
		ids := d.Get("ids").([]interface{})
		if len(ids) != 3 || ids[0] != "proxy-f22-a" || ids[1] != "proxy-f22-b" || ids[2] != "proxy-f22-d" {
			t.Fatalf("ids = %v, want unique [proxy-f22-a proxy-f22-b proxy-f22-d]", ids)
		}
		if firewalls := d.Get("firewalls").([]interface{}); len(firewalls) != 3 {
			t.Fatalf("firewalls count = %d, want 3 unique entries", len(firewalls))
		}
	})

	t.Run("changed duplicate versions do not inflate total count coverage", func(t *testing.T) {
		requests := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			switch r.Form.Get("PageNo") {
			case "1":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 4, "NatFirewallList": []interface{}{
					map[string]interface{}{"ProxyId": "proxy-f22-a", "ProxyName": "name-a"},
					map[string]interface{}{"ProxyId": "proxy-f22-b", "ProxyName": "name-b-v1"},
				}})
			case "2":
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 4, "NatFirewallList": []interface{}{
					map[string]interface{}{"ProxyId": "proxy-f22-b", "ProxyName": "name-b-v2"},
					map[string]interface{}{"ProxyId": "proxy-f22-d", "ProxyName": "name-d"},
				}})
			default:
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 4, "NatFirewallList": []interface{}{}})
			}
		})
		ds := cloudfirewall.DataSourceCloudFirewallNatFirewalls()
		d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"region_no": "cn-hangzhou"})
		err := ds.Read(d, client)
		if err == nil || !strings.Contains(err.Error(), "incomplete DescribeNatFirewallList pagination") || !strings.Contains(err.Error(), "empty page 3 after 3 of 4") {
			t.Fatalf("inflated coverage error = %v, want an explicit incomplete pagination error", err)
		}
		if requests != 3 {
			t.Fatalf("requests=%d, want 3 before failing on the early empty page", requests)
		}
	})
}
