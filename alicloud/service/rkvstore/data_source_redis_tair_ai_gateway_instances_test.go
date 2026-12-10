package rkvstore_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The Tair AI gateway data source tests create one gateway instance through the resource and then
// read it back with different filter combinations. The data source declares the ids, status,
// charge_type, vpc_id, v_switch_id and zone_id filters as server-side (with a provider-side
// re-filter) and name_regex, resource_group_id and tags as provider-side only, so one step per
// filter class exercises both paths.

func TestAccAliCloudRedisTairAIGatewayInstances_basic(t *testing.T) {
	resourceId := "data.alicloud_redis_tair_ai_gateway_instances.default"
	testAccCheck := acctest.ResourceAttrInit(resourceId, map[string]string{}).ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%d-TairAIGatewayDS", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRedisTairAIGatewayInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRedisTairAIGatewayInstanceConfig(name, "") + `
data "alicloud_redis_tair_ai_gateway_instances" "default" {
  ids = [alicloud_redis_tair_ai_gateway_instance.default.id]
}
`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ids.#":                         "1",
						"names.#":                       "1",
						"names.0":                       name,
						"instances.#":                   "1",
						"instances.0.instance_id":       acctest.CHECKSET,
						"instances.0.instance_name":     name,
						"instances.0.status":            "Normal",
						"instances.0.region_id":         acctest.CHECKSET,
						"instances.0.charge_type":       acctest.CHECKSET,
						"instances.0.vpc_id":            acctest.CHECKSET,
						"instances.0.v_switch_id":       acctest.CHECKSET,
						"instances.0.zone_id":           acctest.CHECKSET,
						"instances.0.create_time":       acctest.CHECKSET,
						"instances.0.resource_group_id": acctest.CHECKSET,
						"id":                            acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "instances.0.instance_id", "alicloud_redis_tair_ai_gateway_instance.default", "id"),
				),
			},
		},
	})
}

func TestAccAliCloudRedisTairAIGatewayInstances_nameRegex(t *testing.T) {
	resourceId := "data.alicloud_redis_tair_ai_gateway_instances.default"
	testAccCheck := acctest.ResourceAttrInit(resourceId, map[string]string{}).ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%d-TairAIGatewayDS", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRedisTairAIGatewayInstanceDestroy,
		Steps: []resource.TestStep{
			{
				// name_regex and status are applied on the provider side; status is also sent
				// to the server as InstanceStatus. depends_on defers the read to apply time:
				// the config references only var.name, so without it Terraform reads the data
				// source at plan time, before the gateway exists, and the result is empty.
				Config: testAccRedisTairAIGatewayInstanceConfig(name, "") + `
data "alicloud_redis_tair_ai_gateway_instances" "default" {
  name_regex = "^${var.name}$"
  status     = "Normal"

  depends_on = [alicloud_redis_tair_ai_gateway_instance.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ids.#":       "1",
						"names.#":     "1",
						"names.0":     name,
						"instances.#": "1",
						"id":          acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "instances.0.instance_id", "alicloud_redis_tair_ai_gateway_instance.default", "id"),
				),
			},
			{
				// A regex that matches nothing must empty the result instead of failing. The
				// depends_on keeps the read at apply time like the step above, so the empty
				// result is produced by the regex and not by a plan-time read. names.0 is
				// removed explicitly because ResourceAttrMapUpdateSet merges the map across
				// steps: without the removal the first step's names.0 assertion would still
				// run against the now-empty result.
				Config: testAccRedisTairAIGatewayInstanceConfig(name, "") + `
data "alicloud_redis_tair_ai_gateway_instances" "default" {
  name_regex = "^${var.name}-absent$"

  depends_on = [alicloud_redis_tair_ai_gateway_instance.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ids.#":       "0",
						"names.#":     "0",
						"names.0":     acctest.REMOVEKEY,
						"instances.#": "0",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudRedisTairAIGatewayInstances_multiFilters(t *testing.T) {
	resourceId := "data.alicloud_redis_tair_ai_gateway_instances.default"
	testAccCheck := acctest.ResourceAttrInit(resourceId, map[string]string{}).ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%d-TairAIGatewayDS", rand)
	// tags force the gateway replacement, so the resource carrying tags is created directly by
	// this test instead of reusing the untagged config of the other steps.
	resourceConfig := testAccRedisTairAIGatewayInstanceConfig(name, `
  tags = {
    Created = "TF"
    For     = "Test"
  }`)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRedisTairAIGatewayInstanceDestroy,
		Steps: []resource.TestStep{
			{
				// ids, status and charge_type go to the server (and are re-filtered on the
				// provider side); vpc_id, v_switch_id and zone_id use the same values as the
				// resource; tags is provider-side only.
				Config: resourceConfig + `
data "alicloud_redis_tair_ai_gateway_instances" "default" {
  ids         = [alicloud_redis_tair_ai_gateway_instance.default.id]
  status      = "Normal"
  charge_type = "PostPaid"
  vpc_id      = local.vpc_id
  v_switch_id = local.vswitch_id
  zone_id     = local.zone_id
  tags = {
    Created = "TF"
  }
}
`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ids.#":                    "1",
						"names.#":                  "1",
						"names.0":                  name,
						"instances.#":              "1",
						"instances.0.status":       "Normal",
						"instances.0.tags.%":       "2",
						"instances.0.tags.Created": "TF",
						"instances.0.tags.For":     "Test",
						"id":                       acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "instances.0.instance_id", "alicloud_redis_tair_ai_gateway_instance.default", "id"),
				),
			},
		},
	})
}
