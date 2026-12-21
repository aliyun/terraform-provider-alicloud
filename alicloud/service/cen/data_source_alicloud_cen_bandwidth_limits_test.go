package cen_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The fixture below needs a cross-region bandwidth package, a paid product
// the test account cannot purchase, so the case skips at runtime.
func TestAccAlicloudCenBandwidthLimitsDataSource(t *testing.T) {
	SkipTestAccAlicloudCenBandwidthLimitsDataSource(t)
}

// Skip this testcase because of the account cannot purchase non-internal products.
func SkipTestAccAlicloudCenBandwidthLimitsDataSource(t *testing.T) {
	t.Skip("Skip this testcase because of the account cannot purchase non-internal products.")
	rand := tfacctest.RandIntRange(1000000, 99999999)
	idConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCenBandwidthLimitsDataSourceConfig(rand, map[string]string{
			"instance_ids": `["${alicloud_cen_bandwidth_limit.default.instance_id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudCenBandwidthLimitsDataSourceConfig(rand, map[string]string{
			"instance_ids": `["${alicloud_cen_bandwidth_limit.default.instance_id}-fake"]`,
		}),
	}

	existUpdate := acctest.ResourceAttrInit(cenBandwidthLimitsCheckInfo.ResourceId, cenBandwidthLimitsCheckInfo.ExistMapFunc(rand)).ResourceAttrMapUpdateSet()
	emptyUpdate := acctest.ResourceAttrInit(cenBandwidthLimitsCheckInfo.ResourceId, cenBandwidthLimitsCheckInfo.FakeMapFunc(rand)).ResourceAttrMapUpdateSet()
	var steps []resource.TestStep
	if idConf.ExistConfig != "" {
		steps = append(steps, resource.TestStep{Config: idConf.ExistConfig, Check: resource.ComposeTestCheckFunc(existUpdate(idConf.ExistChangMap))})
	}
	if idConf.FakeConfig != "" {
		steps = append(steps, resource.TestStep{Config: idConf.FakeConfig, Check: resource.ComposeTestCheckFunc(emptyUpdate(idConf.FakeChangMap))})
	}

	// multi provideris
	var providers []*schema.Provider
	providerFactories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			p := acctest.Provider
			providers = append(providers, p)
			return p, nil
		},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, config.CenNoSkipRegions)
		},

		// module name
		ProviderFactories: providerFactories,
		CheckDestroy:      testAccCheckCenBandwidthLimitDestroyWithProviders(&providers),
		Steps:             steps,
	})
}

func testAccCheckAlicloudCenBandwidthLimitsDataSourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`

variable "name" {
	  default = "tf-testAcc%sCenBandwidthLimitsDataSource-%d"
	}

provider "alicloud" {
  alias = "bj"
  region = "cn-beijing"
}

provider "alicloud" {
  alias = "us"
  region = "us-west-1"
}

data "alicloud_vpcs" "default" {
    provider = "alicloud.bj"
	name_regex = "default-NODELETING"
}

data "alicloud_vpcs" "default1" {
	provider = "alicloud.us"
	name_regex = "default-NODELETING"
}

resource "alicloud_cen_instance" "default" {
     name = "${var.name}"
     description = "tf-testAccTerraform01"
}

resource "alicloud_cen_bandwidth_package" "default" {
    name = "${var.name}"
    bandwidth = 20
    geographic_region_ids = [
		"China",
		"North-America"]
}

resource "alicloud_cen_bandwidth_package_attachment" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    bandwidth_package_id = "${alicloud_cen_bandwidth_package.default.id}"
}

resource "alicloud_cen_instance_attachment" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = data.alicloud_vpcs.default.ids.0
    child_instance_type = "VPC""
    child_instance_region_id = "cn-beijing"
}

resource "alicloud_cen_instance_attachment" "default1" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = data.alicloud_vpcs.default1.ids.0
    child_instance_type = "VPC""
    child_instance_region_id = "us-west-1"
}

resource "alicloud_cen_bandwidth_limit" "default" {
     instance_id = "${alicloud_cen_instance.default.id}"
     region_ids = ["cn-beijing",
                   "us-west-1"]
     bandwidth_limit = 15
     depends_on = [
        "alicloud_cen_bandwidth_package_attachment.default",
        "alicloud_cen_instance_attachment.default",
        "alicloud_cen_instance_attachment.default1"]
}

data "alicloud_cen_bandwidth_limits" "default" {
	%s
}
`, acctest.DefaultRegionToTest, rand, strings.Join(pairs, "\n  "))
	return config
}

var existCenBandwidthLimitsMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"instance_ids.#":                        "1",
		"limits.#":                              "1",
		"limits.0.local_region_id":              "cn-beijing",
		"limits.0.opposite_region_id":           "us-west-1",
		"limits.0.status":                       "Active",
		"limits.0.bandwidth_limit":              "15",
		"limits.0.transit_router_attachment_id": acctest.CHECKSET,
		"limits.0.bandwidth_package_id":         acctest.CHECKSET,
		"limits.0.bandwidth_type":               "BandwidthPackage",
		"limits.0.cen_id":                       acctest.CHECKSET,
		"limits.0.geographic_span_id":           acctest.CHECKSET,
	}
}

var fakeCenBandwidthLimitsMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"limits.#": "0",
	}
}

var cenBandwidthLimitsCheckInfo = acctest.DataSourceAttr{
	ResourceId:   "data.alicloud_cen_bandwidth_limits.default",
	ExistMapFunc: existCenBandwidthLimitsMapFunc,
	FakeMapFunc:  fakeCenBandwidthLimitsMapFunc,
}
