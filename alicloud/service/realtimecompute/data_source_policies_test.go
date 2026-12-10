package realtimecompute_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudRealtimeComputePoliciesDataSource_basic0(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	resourceId := "data.alicloud_realtime_compute_policies.default"
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourceRealtimeComputePoliciesConfig)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"workspace": "${data.alicloud_realtime_compute_policies.ids.workspace}",
			"ids":       []string{"${data.alicloud_realtime_compute_policies.ids.policies.0.id}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"workspace": "${data.alicloud_realtime_compute_policies.ids.workspace}",
			"ids":       []string{"${data.alicloud_realtime_compute_policies.ids.policies.0.id}_fake"},
		}),
	}

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"workspace":  "${data.alicloud_realtime_compute_policies.ids.workspace}",
			"name_regex": "${data.alicloud_realtime_compute_policies.ids.policies.0.policy_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"workspace":  "${data.alicloud_realtime_compute_policies.ids.workspace}",
			"name_regex": "${data.alicloud_realtime_compute_policies.ids.policies.0.policy_name}_fake",
		}),
	}

	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"workspace":  "${data.alicloud_realtime_compute_policies.ids.workspace}",
			"name_regex": "${data.alicloud_realtime_compute_policies.ids.policies.0.policy_name}",
			"status":     "ENABLE",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"workspace": "${data.alicloud_realtime_compute_policies.ids.workspace}",
			"status":    "DISABLE",
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"workspace":  "${data.alicloud_realtime_compute_policies.ids.workspace}",
			"name_regex": "${data.alicloud_realtime_compute_policies.ids.policies.0.policy_name}",
			"status":     "ENABLE",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"workspace":  "${data.alicloud_realtime_compute_policies.ids.workspace}",
			"name_regex": "${data.alicloud_realtime_compute_policies.ids.policies.0.policy_name}_fake",
			"status":     "DISABLE",
		}),
	}

	var existAliCloudRealtimeComputePoliciesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                     "1",
			"names.#":                   "1",
			"policies.#":                "1",
			"policies.0.id":             acctest.CHECKSET,
			"policies.0.workspace":      acctest.CHECKSET,
			"policies.0.policy_id":      acctest.CHECKSET,
			"policies.0.policy_name":    acctest.CHECKSET,
			"policies.0.status":         acctest.CHECKSET,
			"policies.0.sub_policies.#": acctest.CHECKSET,
		}
	}

	var fakeAliCloudRealtimeComputePoliciesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":      "0",
			"names.#":    "0",
			"policies.#": "0",
		}
	}

	var aliCloudRealtimeComputePoliciesInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_realtime_compute_policies.default",
		ExistMapFunc: existAliCloudRealtimeComputePoliciesMapFunc,
		FakeMapFunc:  fakeAliCloudRealtimeComputePoliciesMapFunc,
	}

	preCheck := func() {
		acctest.PreCheckWithRegions(t, true, connectivity.TestSalveRegions)
	}

	aliCloudRealtimeComputePoliciesInfo.DataSourceTestCheckWithProtoV5PreCheck(t, rand, preCheck, idsConf, nameRegexConf, statusConf, allConf)
}

func dataSourceRealtimeComputePoliciesConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_oss_buckets" "default" {
}

resource "alicloud_vpc" "default" {
  is_default = false
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  is_default   = false
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-i"
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  vvp_instance_name = var.name
  storage {
    oss {
      bucket = data.alicloud_oss_buckets.default.buckets.0.name
    }
  }
  vpc_id      = alicloud_vpc.default.id
  vswitch_ids = [alicloud_vswitch.default.id]
  resource_spec {
    cpu       = "8"
    memory_gb = "32"
  }
  payment_type = "PayAsYouGo"
  zone_id      = alicloud_vswitch.default.zone_id
}

data "alicloud_realtime_compute_policies" "ids" {
  workspace = alicloud_realtime_compute_vvp_instance.default.resource_id
}
`, name)
}
