package bastionhost_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

// The policies data source is a Framework data source, so the test runs
// through the muxed ProtoV5 variant of the shared data source test helper:
// the SDKv2 factories alone cannot see a data source registered under the
// Framework slices.
func TestAccAliCloudBastionhostPoliciesDataSource(t *testing.T) {
	resourceId := "data.alicloud_bastionhost_policies.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccBastionhostPoliciesTest%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourceBastionhostPoliciesDependence)

	// policy_name is a server-side filter of ListPolicies; name_regex and ids
	// are client-side ones.
	policyNameConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"instance_id": "${alicloud_bastionhost_policy.default.instance_id}",
			"policy_name": "${alicloud_bastionhost_policy.default.policy_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"instance_id": "${alicloud_bastionhost_policy.default.instance_id}",
			"policy_name": "${alicloud_bastionhost_policy.default.policy_name}" + "fake",
		}),
	}
	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"instance_id": "${alicloud_bastionhost_policy.default.instance_id}",
			"name_regex":  "${alicloud_bastionhost_policy.default.policy_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"instance_id": "${alicloud_bastionhost_policy.default.instance_id}",
			"name_regex":  "${alicloud_bastionhost_policy.default.policy_name}" + "fake",
		}),
	}
	// The ids filter accepts the bare policy ID and the composite
	// "<instance_id>:<policy_id>" ID the resource exports (the policy ID part
	// is matched), so the ExistConfig step wires the resource ID directly —
	// the cloud regression for the composite-ID normalization (formal review
	// F-14) — while the FakeConfig step keeps covering the zero-match branch.
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"instance_id": "${alicloud_bastionhost_policy.default.instance_id}",
			"ids":         []string{"${alicloud_bastionhost_policy.default.id}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"instance_id": "${alicloud_bastionhost_policy.default.instance_id}",
			"ids":         []string{"${alicloud_bastionhost_policy.default.id}-fake"},
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"instance_id": "${alicloud_bastionhost_policy.default.instance_id}",
			"policy_name": "${alicloud_bastionhost_policy.default.policy_name}",
			"name_regex":  name,
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"instance_id": "${alicloud_bastionhost_policy.default.instance_id}",
			"policy_name": "${alicloud_bastionhost_policy.default.policy_name}" + "fake",
			"name_regex":  name + "fake",
			"ids":         []string{"${alicloud_bastionhost_policy.default.id}-fake"},
		}),
	}
	var existBastionhostPoliciesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                  "1",
			"ids.0":                  acctest.CHECKSET,
			"names.#":                "1",
			"names.0":                name,
			"policies.#":             "1",
			"policies.0.comment":     name,
			"policies.0.id":          acctest.CHECKSET,
			"policies.0.instance_id": acctest.CHECKSET,
			"policies.0.policy_id":   acctest.CHECKSET,
			"policies.0.policy_name": name,
			"policies.0.priority":    "5",
		}
	}

	var fakeBastionhostPoliciesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":      "0",
			"names.#":    "0",
			"policies.#": "0",
		}
	}

	var BastionhostPoliciesInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existBastionhostPoliciesMapFunc,
		FakeMapFunc:  fakeBastionhostPoliciesMapFunc,
	}

	BastionhostPoliciesInfo.DataSourceTestCheckWithProtoV5(t, 0, policyNameConf, nameRegexConf, idsConf, allConf)
}

func dataSourceBastionhostPoliciesDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_bastionhost_instances" "default" {}

data "alicloud_vpcs" "default" {
	name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
	vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_security_group" "default" {
	count  = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? 0 : 1
	vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_bastionhost_instance" "default" {
	count              = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? 0 : 1
	description        = var.name
	license_code       = "bhah_ent_50_asset"
	plan_code          = "cloudbastion"
	storage            = "5"
	bandwidth          = "5"
	period             = "1"
	vswitch_id         = data.alicloud_vswitches.default.ids.0
	security_group_ids = [alicloud_security_group.default.0.id]
}

locals {
	instance_id = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? data.alicloud_bastionhost_instances.default.ids.0 : alicloud_bastionhost_instance.default.0.id
}

resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = var.name
	comment     = var.name
	priority    = 5
}
`, name)
}
