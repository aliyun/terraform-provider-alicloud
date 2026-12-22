package cloudmonitorservice_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const cmsMaintainWindowResourceId = "alicloud_cms_maintain_window.default"

// The CMS 2.0 maintain window and workspace APIs are served by the Shanghai CMS
// endpoint; the test pins it the same way the sibling alert rule cases do.
func testAccCmsMaintainWindowRegion() string {
	return "cn-shanghai"
}

const testAccCmsMaintainWindowCmsEndpoint = "metrics.cn-shanghai.aliyuncs.com"

// TestAccAliCloudCmsMaintainWindow_basic covers the plan-time validation and
// the create, update, import and destroy lifecycles of a CMS 2.0 maintain
// window. The first applied step uses the minimal valid configuration (name,
// workspace, one time range argument and one filter condition, with relation
// omitted so the API default is asserted); the following steps configure every
// optional attribute, update them, remove the clearable ones again, update an
// unrelated field, and confirm that removing description, effective, start_time
// and end_time clears them while effect_time_range, which the API cannot clear,
// stays stored.
func TestAccAliCloudCmsMaintainWindow_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cms-maintain-window-%d", rand)
	var initialCreateTime, lastUpdateTime string
	computedCheck := func(expectUpdateChange bool) resource.TestCheckFunc {
		return testAccCmsMaintainWindowComputedCheck(&initialCreateTime, &lastUpdateTime, expectUpdateChange)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsMaintainWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccCmsMaintainWindowNoEffectiveTimeConfig(name + "-no-effective-time"),
				ExpectError: regexp.MustCompile(`Maintain windows require at least one of`),
			},
			{
				Config:      testAccCmsMaintainWindowEffectiveWithoutTimeConfig(name + "-effective-invalid"),
				ExpectError: regexp.MustCompile(`effective requires at least one of`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowInvalidDayConfig(name + "-day-invalid"),
				ExpectError: regexp.MustCompile(`day_in_week must be between 0 and 6`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowInvalidMinuteConfig(name + "-minute-invalid"),
				ExpectError: regexp.MustCompile(`start_time_in_minute must be between 0 and 1438`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowInvalidEndMinuteConfig(name + "-end-minute-invalid"),
				ExpectError: regexp.MustCompile(`end_time_in_minute must be between 0 and 1439`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowEmptyDayConfig(name + "-empty-day"),
				ExpectError: regexp.MustCompile(`day_in_week must contain at least one day`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowNullDayConfig(name + "-null-day"),
				ExpectError: regexp.MustCompile(`Each effect_time_range element must specify day_in_week`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowCrossDayConfig(name + "-cross-day"),
				ExpectError: regexp.MustCompile(`start_time_in_minute must be less than end_time_in_minute`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowMissingFilterConfig(name + "-no-filter"),
				ExpectError: regexp.MustCompile(`filter_setting must be configured`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowMissingConditionsConfig(name + "-no-conditions"),
				ExpectError: regexp.MustCompile(`filter_setting.conditions must be configured`),
				PlanOnly:    true,
			},
			{
				Config:      testAccCmsMaintainWindowLongNameConfig(strings.Repeat("测", 121)),
				ExpectError: regexp.MustCompile(`UTF-8 character count must be between 1 and`),
				PlanOnly:    true,
			},
			{
				Config: testAccCmsMaintainWindowMinimalConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name),
					resource.TestMatchResourceAttr(cmsMaintainWindowResourceId, "workspace", regexp.MustCompile(`^default-cms-[0-9]+-cn-shanghai$`)),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "start_time", "1796868000000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.relation", "AND"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.#", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.0.field", "labels.alertname"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.0.op", "EQ"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.0.value", "CRITICAL"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "description"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "effective"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "end_time"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.#"),
					resource.TestCheckResourceAttrSet(cmsMaintainWindowResourceId, "id"),
					resource.TestCheckResourceAttrSet(cmsMaintainWindowResourceId, "maintain_window_id"),
					resource.TestCheckResourceAttrSet(cmsMaintainWindowResourceId, "region_id"),
					resource.TestCheckResourceAttrSet(cmsMaintainWindowResourceId, "enable"),
					computedCheck(false),
				),
			},
			{
				ResourceName:      cmsMaintainWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccCmsMaintainWindowImportId,
			},
			{
				Config: testAccCmsMaintainWindowExtendedConfig(name + "-extended"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name+"-extended"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "description", "created by terraform acceptance test"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effective", "* * 14-18 ? * *"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "start_time", "1796950800000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "end_time", "1796958000000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.#", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.#", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.0", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.1", "3"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.start_time_in_minute", "60"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.end_time_in_minute", "120"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.relation", "OR"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.#", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.1.field", "labels.severity"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.1.op", "CONTAIN"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.1.value", "high"),
					computedCheck(true),
				),
			},
			{
				ResourceName:      cmsMaintainWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccCmsMaintainWindowImportId,
			},
			{
				Config: testAccCmsMaintainWindowExtendedUpdatedConfig(name + "-extended"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name+"-extended"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "description", "updated by terraform acceptance test"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effective", "* * 9-12 ? * *"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "start_time", "1796954400000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "end_time", "1796961600000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.#", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.#", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.0", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.1", "4"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.start_time_in_minute", "120"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.end_time_in_minute", "240"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.relation", "OR"),
					computedCheck(true),
				),
			},
			{
				ResourceName:      cmsMaintainWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccCmsMaintainWindowImportId,
			},
			{
				// Removing description clears it; removing relation restores the
				// server default AND; the remaining attributes stay as updated.
				Config: testAccCmsMaintainWindowDescriptionRemovedConfig(name + "-extended"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name+"-extended"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "description"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effective", "* * 9-12 ? * *"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "start_time", "1796954400000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "end_time", "1796961600000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.start_time_in_minute", "120"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.relation", "AND"),
					computedCheck(true),
				),
			},
			{
				ResourceName:      cmsMaintainWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccCmsMaintainWindowImportId,
			},
			{
				// Removing effective, start_time, end_time and effect_time_range
				// clears the first three; effect_time_range cannot be cleared by
				// the API, so the stored range is retained.
				Config: testAccCmsMaintainWindowTimeFieldsRemovedConfig(name + "-extended"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name+"-extended"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "description"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "effective"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "start_time"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "end_time"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.#", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.0", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.1", "4"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.start_time_in_minute", "120"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.end_time_in_minute", "240"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.relation", "AND"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.#", "2"),
					computedCheck(true),
				),
			},
			{
				ResourceName:      cmsMaintainWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccCmsMaintainWindowImportId,
			},
			{
				Config: testAccCmsMaintainWindowRenamedConfig(name + "-renamed"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name+"-renamed"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "description"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "effective"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "start_time"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "end_time"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.#", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.start_time_in_minute", "120"),
					computedCheck(true),
				),
			},
			{
				ResourceName:      cmsMaintainWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccCmsMaintainWindowImportId,
			},
			{
				Config: testAccCmsMaintainWindowBasicConfig(name + "-reduced"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name+"-reduced"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "description"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "effective"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "start_time", "1796868000000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "end_time", "1796875200000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.#", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.relation", "AND"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.#", "1"),
					computedCheck(true),
				),
			},
			{
				ResourceName:      cmsMaintainWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccCmsMaintainWindowImportId,
			},
			{
				ResourceName:  cmsMaintainWindowResourceId,
				ImportState:   true,
				ImportStateId: "malformed-without-workspace",
				ExpectError:   regexp.MustCompile(`composite ID`),
			},
		},
	})
}

// TestAccAliCloudCmsMaintainWindow_complete configures every writable
// attribute on create, then updates all of them while switching the filter from
// an expression to a relation, exercising both filter styles.
func TestAccAliCloudCmsMaintainWindow_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-cms-maintain-window-full-%d", rand)
	var initialCreateTime, lastUpdateTime string
	computedCheck := func(expectUpdateChange bool) resource.TestCheckFunc {
		return testAccCmsMaintainWindowComputedCheck(&initialCreateTime, &lastUpdateTime, expectUpdateChange)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsMaintainWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsMaintainWindowCompleteConfig(name, "expression"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "description", "complete configuration"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effective", "* * 14-18 ? * *"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "start_time", "1796868000000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "end_time", "1796875200000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.#", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.#", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.start_time_in_minute", "60"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.end_time_in_minute", "120"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.expression", "1 and 2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.#", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "timeouts.create", "6m"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "timeouts.read", "7m"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "timeouts.update", "8m"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "timeouts.delete", "9m"),
					computedCheck(false),
				),
			},
			{
				ResourceName:            cmsMaintainWindowResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccCmsMaintainWindowImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccCmsMaintainWindowCompleteConfig(name+"-updated", "relation"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "maintain_window_name", name+"-updated"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "description", "updated complete configuration"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effective", "* * 9-12 ? * *"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "start_time", "1796950800000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "end_time", "1796958000000"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.#", "1"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.#", "3"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.0", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.1", "4"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.day_in_week.2", "6"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.start_time_in_minute", "120"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "effect_time_range.0.end_time_in_minute", "240"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.relation", "OR"),
					resource.TestCheckNoResourceAttr(cmsMaintainWindowResourceId, "filter_setting.expression"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.#", "2"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.0.op", "IN"),
					resource.TestCheckResourceAttr(cmsMaintainWindowResourceId, "filter_setting.conditions.0.value", "P1,P2"),
					computedCheck(true),
				),
			},
			{
				ResourceName:            cmsMaintainWindowResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccCmsMaintainWindowImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// testAccCmsMaintainWindowComputedCheck asserts the three public computed
// outputs on every applied resource step: user_id matches the creating account,
// create_time stays stable, and update_time changes after an update. The first
// call records the baseline values into the pointers.
func testAccCmsMaintainWindowComputedCheck(initialCreateTime, lastUpdateTime *string, expectUpdateChange bool) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[cmsMaintainWindowResourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s not found in state", cmsMaintainWindowResourceId)
		}
		account, ok := state.RootModule().Resources["data.alicloud_account.current"]
		if !ok || account.Primary == nil {
			return fmt.Errorf("data.alicloud_account.current not found in state")
		}
		attrs := rs.Primary.Attributes
		userId := attrs["user_id"]
		if userId == "" || userId != account.Primary.Attributes["id"] {
			return fmt.Errorf("user_id = %q, want the account id %q", userId, account.Primary.Attributes["id"])
		}
		createTime := attrs["create_time"]
		updateTime := attrs["update_time"]
		if createTime == "" || updateTime == "" {
			return fmt.Errorf("create_time=%q and update_time=%q must both be reported", createTime, updateTime)
		}
		if *initialCreateTime == "" {
			*initialCreateTime = createTime
			*lastUpdateTime = updateTime
			return nil
		}
		if createTime != *initialCreateTime {
			return fmt.Errorf("create_time changed from %q to %q", *initialCreateTime, createTime)
		}
		if expectUpdateChange && *lastUpdateTime != "" && updateTime == *lastUpdateTime {
			return fmt.Errorf("update_time stayed %q after an update", updateTime)
		}
		*lastUpdateTime = updateTime
		return nil
	}
}

func testAccCmsMaintainWindowImportId(state *terraform.State) (string, error) {
	rs, ok := state.RootModule().Resources[cmsMaintainWindowResourceId]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", cmsMaintainWindowResourceId)
	}
	return rs.Primary.ID, nil
}

func testAccCheckCmsMaintainWindowDestroy(state *terraform.State) error {
	provider := sdkv2.Provider()
	raw := sdkterraform.NewResourceConfigRaw(testAccCmsMaintainWindowProviderConfig())
	if diagnostics := provider.Configure(context.Background(), raw); diagnostics.HasError() {
		return fmt.Errorf("configuring the provider for the maintain window destroy check: %v", diagnostics)
	}
	client := provider.Meta().(*client.AliyunClient)
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "alicloud_cms_maintain_window" {
			continue
		}
		exists, err := cloudmonitorservice.MaintainWindowDestroyCheck(context.Background(), client, rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("checking destroy of maintain window %s failed: %w", rs.Primary.ID, err)
		}
		if exists {
			return fmt.Errorf("CMS maintain window %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testAccCmsMaintainWindowProviderConfig configures the destroy check provider
// with the pinned region and CMS endpoint.
func testAccCmsMaintainWindowProviderConfig() map[string]interface{} {
	return map[string]interface{}{
		"region": testAccCmsMaintainWindowRegion(),
		"endpoints": []interface{}{map[string]interface{}{
			"cms": testAccCmsMaintainWindowCmsEndpoint,
		}},
	}
}

// testAccCmsMaintainWindowProviderHcl pins the region and CMS endpoint the same
// way the sibling alert rule acceptance cases do.
func testAccCmsMaintainWindowProviderHcl() string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "%s"
  endpoints {
    cms = "%s"
  }
}
`, testAccCmsMaintainWindowRegion(), testAccCmsMaintainWindowCmsEndpoint)
}

func testAccCmsMaintainWindowMinimalConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  start_time           = "1796868000000"

  filter_setting {
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

func testAccCmsMaintainWindowBasicConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  start_time           = "1796868000000"
  end_time             = "1796875200000"

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

func testAccCmsMaintainWindowExtendedConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  description          = "created by terraform acceptance test"
  effective            = "* * 14-18 ? * *"
  start_time           = "1796950800000"
  end_time             = "1796958000000"

  effect_time_range = [{
    day_in_week          = [1, 3]
    start_time_in_minute = 60
    end_time_in_minute   = 120
  }]

  filter_setting {
    relation = "OR"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
    conditions {
      field = "labels.severity"
      op    = "CONTAIN"
      value = "high"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowExtendedUpdatedConfig updates every optional
// attribute of the extended configuration.
func testAccCmsMaintainWindowExtendedUpdatedConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  description          = "updated by terraform acceptance test"
  effective            = "* * 9-12 ? * *"
  start_time           = "1796954400000"
  end_time             = "1796961600000"

  effect_time_range = [{
    day_in_week          = [2, 4]
    start_time_in_minute = 120
    end_time_in_minute   = 240
  }]

  filter_setting {
    relation = "OR"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
    conditions {
      field = "labels.severity"
      op    = "CONTAIN"
      value = "high"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowDescriptionRemovedConfig removes description and
// relation while keeping the updated time attributes configured.
func testAccCmsMaintainWindowDescriptionRemovedConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  effective            = "* * 9-12 ? * *"
  start_time           = "1796954400000"
  end_time             = "1796961600000"

  effect_time_range = [{
    day_in_week          = [2, 4]
    start_time_in_minute = 120
    end_time_in_minute   = 240
  }]

  filter_setting {
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
    conditions {
      field = "labels.severity"
      op    = "CONTAIN"
      value = "high"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowTimeFieldsRemovedConfig removes description,
// effective, start_time, end_time, effect_time_range and relation. The clearable
// strings are cleared; effect_time_range is retained by the provider because
// the API cannot clear it.
func testAccCmsMaintainWindowTimeFieldsRemovedConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  filter_setting {
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
    conditions {
      field = "labels.severity"
      op    = "CONTAIN"
      value = "high"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowRenamedConfig updates only the name of the window
// whose optional attributes are already cleared or retained.
func testAccCmsMaintainWindowRenamedConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  filter_setting {
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
    conditions {
      field = "labels.severity"
      op    = "CONTAIN"
      value = "high"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowCompleteConfig builds the full configuration in two
// variants: filterMode=expression configures filter_setting.expression, while
// filterMode=relation configures filter_setting.relation together with the
// fully updated attribute values.
func testAccCmsMaintainWindowCompleteConfig(name, filterMode string) string {
	if filterMode == "expression" {
		return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  description          = "complete configuration"
  effective            = "* * 14-18 ? * *"
  start_time           = "1796868000000"
  end_time             = "1796875200000"

  effect_time_range = [{
    day_in_week          = [1, 3]
    start_time_in_minute = 60
    end_time_in_minute   = 120
  }]

  filter_setting {
    expression = "1 and 2"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
    conditions {
      field = "labels.severity"
      op    = "CONTAIN"
      value = "high"
    }
  }

  timeouts {
    create = "6m"
    read   = "7m"
    update = "8m"
    delete = "9m"
  }
}
`, name)
	}
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  description          = "updated complete configuration"
  effective            = "* * 9-12 ? * *"
  start_time           = "1796950800000"
  end_time             = "1796958000000"

  effect_time_range = [{
    day_in_week          = [2, 4, 6]
    start_time_in_minute = 120
    end_time_in_minute   = 240
  }]

  filter_setting {
    relation = "OR"
    conditions {
      field = "labels.alertname"
      op    = "IN"
      value = "P1,P2"
    }
    conditions {
      field = "labels.service"
      op    = "EQ"
      value = "api"
    }
  }

  timeouts {
    create = "6m"
    read   = "7m"
    update = "8m"
    delete = "9m"
  }
}
`, name)
}

// testAccCmsMaintainWindowEffectiveWithoutTimeConfig configures effective
// without any of the effective time fields, which the provider rejects at plan
// time before calling CreateMaintainWindow.
func testAccCmsMaintainWindowEffectiveWithoutTimeConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  effective            = "* * 14-18 ? * *"

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowInvalidDayConfig configures day_in_week outside the
// documented 0-6 range, which the provider rejects at plan time.
func testAccCmsMaintainWindowInvalidDayConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  effect_time_range = [{
    day_in_week          = [7]
    start_time_in_minute = 60
    end_time_in_minute   = 120
  }]

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowInvalidMinuteConfig configures start_time_in_minute
// above 1438, which the provider rejects at plan time.
func testAccCmsMaintainWindowInvalidMinuteConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  effect_time_range = [{
    day_in_week          = [1]
    start_time_in_minute = 1439
    end_time_in_minute   = 120
  }]

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowMissingFilterConfig omits the required filter_setting
// block, which the provider rejects at plan time.
func testAccCmsMaintainWindowMissingFilterConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  start_time           = "1796868000000"
}
`, name)
}

// testAccCmsMaintainWindowMissingConditionsConfig configures filter_setting
// without conditions, which the provider rejects at plan time.
func testAccCmsMaintainWindowMissingConditionsConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  start_time           = "1796868000000"

  filter_setting {
    relation = "AND"
  }
}
`, name)
}

// testAccCmsMaintainWindowLongNameConfig configures a maintain window name of
// 121 CJK characters, which exceeds the 120-character limit counted in runes.
func testAccCmsMaintainWindowLongNameConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  start_time           = "1796868000000"

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowNoEffectiveTimeConfig configures no effective time
// field at all. ModifyPlan rejects it at plan time before the API is called
// (Create keeps the same local guard at apply time).
func testAccCmsMaintainWindowNoEffectiveTimeConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowInvalidEndMinuteConfig configures
// end_time_in_minute above 1439, which the provider rejects at plan time.
func testAccCmsMaintainWindowInvalidEndMinuteConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  effect_time_range = [{
    day_in_week          = [1]
    start_time_in_minute = 60
    end_time_in_minute   = 1440
  }]

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowEmptyDayConfig configures an empty day_in_week list,
// which the provider rejects at plan time because each element must name at
// least one day.
func testAccCmsMaintainWindowEmptyDayConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  effect_time_range = [{
    day_in_week          = []
    start_time_in_minute = 60
    end_time_in_minute   = 120
  }]

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowNullDayConfig configures day_in_week as an explicit
// null, which the provider rejects at plan time because every element must
// specify all three subfields.
func testAccCmsMaintainWindowNullDayConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  effect_time_range = [{
    day_in_week          = null
    start_time_in_minute = 60
    end_time_in_minute   = 120
  }]

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}

// testAccCmsMaintainWindowCrossDayConfig configures start_time_in_minute equal
// to end_time_in_minute (or later), which the provider rejects at plan time
// because the range must stay within one day.
func testAccCmsMaintainWindowCrossDayConfig(name string) string {
	return testAccCmsMaintainWindowProviderHcl() + fmt.Sprintf(`
data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = "%s"
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"

  effect_time_range = [{
    day_in_week          = [1]
    start_time_in_minute = 120
    end_time_in_minute   = 60
  }]

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
`, name)
}
