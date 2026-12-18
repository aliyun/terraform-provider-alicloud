package agentloop_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/agentloop"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Agentloop Evaluator. >>> Resource test cases, automatically generated.
// Case Evaluator全生命周期 11082
func TestAccAliCloudAgentloopEvaluator_basic11082(t *testing.T) {
	resourceId := "alicloud_agentloop_evaluator.default"
	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, AlicloudAgentloopEvaluatorMap11082)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return agentloop.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEvaluator")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tftestaccevaluator%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudAgentloopEvaluatorBasicDependence11082)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"agent_space":         "${alicloud_agentloop_agent_space.default.agent_space}",
					"name":                name,
					"type":                "AGENT",
					"metric_name":         "tf_test_metric",
					"version":             "v1",
					"version_description": "初始版本描述",
					"display_name":        name,
					"description":         "terraform自动化测试描述",
					// Deliberately reverse-sorted: the Read flattens annotations in
					// whatever order the API returns, so a non-lexicographic
					// configuration order fails the post-step plan check if the
					// API reorders them.
					"annotations": []string{"anno2", "anno1"},
					"config": map[string]interface{}{
						"config1": "value1",
					},
					"properties": map[string]interface{}{
						"property1": "value1",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"agent_space":   name + "-as",
						"name":          name,
						"type":          "AGENT",
						"metric_name":   "tf_test_metric",
						"version":       "v1",
						"display_name":  name,
						"description":   "terraform自动化测试描述",
						"annotations.#": "2",
					}),
				),
			},
			{
				// TypeList order coverage: a reorder-only plan against the
				// previous apply must produce a non-empty plan.
				Config: testAccConfig(map[string]interface{}{
					"annotations": []string{"anno1", "anno2"},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// Applying the reordered annotations must then converge with an
				// empty post-apply plan, proving the API preserves the order.
				Config: testAccConfig(map[string]interface{}{
					"annotations": []string{"anno1", "anno2"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"annotations.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"version":             "v2",
					"version_description": "更新版本描述",
					"display_name":        name + "update",
					"description":         "terraform自动化测试描述更新",
					"annotations":         []string{"anno3"},
					"config": map[string]interface{}{
						"config1": "value2",
					},
					"properties": map[string]interface{}{
						"property1": "value2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"version":             "v2",
						"version_description": "更新版本描述",
						"display_name":        name + "update",
						"description":         "terraform自动化测试描述更新",
						"annotations.#":       "1",
					}),
				),
			},
			{
				// Strict import check: the Read restores version from currentVersion
				// and version_description from the matching entry of versions[], so
				// the imported state must match the applied state attribute-for-
				// attribute and the post-import plan stays empty.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var AlicloudAgentloopEvaluatorMap11082 = map[string]string{
	"created_at":      acctest.CHECKSET,
	"updated_at":      acctest.CHECKSET,
	"current_version": acctest.CHECKSET,
}

func AlicloudAgentloopEvaluatorBasicDependence11082(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_agentloop_agent_space" "default" {
  agent_space = "${var.name}-as"
}`, name)
}

// Test Agentloop Evaluator. <<< Resource test cases, automatically generated.
