package ecs_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// DisableUpgrade is account-wide, applies to every ECS instance in the account,
// and has no per-instance exemption; region identity does not isolate it. Run
// both cases serially (--test-concurrency 1), do not run another workspace or
// example that manages this switch concurrently, and restore defaults last.

func TestAccAliCloudECSServiceSettings_basic0(t *testing.T) {
	resourceId := "alicloud_ecs_service_settings.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccEcsServiceSettingsRegisterCleanup(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsServiceSettingsDestroy,
		Steps: []resource.TestStep{
			{
				// Minimal legal configuration: every argument is optional, so
				// only the region identity is managed and API defaults are read.
				Config: testAccAliCloudECSServiceSettingsEmpty,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
					resource.TestCheckResourceAttrSet(resourceId, "agent_upgrade_disable_upgrade"),
					resource.TestCheckResourceAttrSet(resourceId, "agent_upgrade_bootstrap_upgrade"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_usage_cpu_limit"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_usage_memory_limit"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_usage_overload_limit"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_usage_log_file_count_limit"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_usage_log_size_limit"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_usage_keep_script_file"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudECSServiceSettingsBasic0,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "true"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "30"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "200MB"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudECSServiceSettingsEmpty,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "true"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "30"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "200MB"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Updating CpuLimit while memory and both agent attributes are absent
				// must retain the non-default memory limit and agent values.
				Config: testAccAliCloudECSServiceSettingsAgentAbsentResourceUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "true"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "40"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "200MB"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Updating AgentUpgradeConfig while the resource usage attributes are
				// absent must not reset the retained CPU limit.
				Config: testAccAliCloudECSServiceSettingsResourceAbsentAgentUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "40"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "200MB"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudECSServiceSettingsBasic0Update,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "true"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "50"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "300MB"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudECSServiceSettingsDefaults,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "true"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "20"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "50MB"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_overload_limit", "3"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_log_file_count_limit", "30"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_log_size_limit", "100MB"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_keep_script_file", "false"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSServiceSettings_complete0(t *testing.T) {
	resourceId := "alicloud_ecs_service_settings.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccEcsServiceSettingsRegisterCleanup(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsServiceSettingsDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudECSServiceSettingsComplete0,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "true"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "50"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "200MB"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_overload_limit", "5"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_log_file_count_limit", "60"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_log_size_limit", "200MB"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_keep_script_file", "true"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudECSServiceSettingsComplete0Update,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "true"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "60"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "300MB"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_overload_limit", "6"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_log_file_count_limit", "90"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_log_size_limit", "300MB"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_keep_script_file", "false"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudECSServiceSettingsDefaults,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_disable_upgrade", "false"),
					resource.TestCheckResourceAttr(resourceId, "agent_upgrade_bootstrap_upgrade", "true"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_cpu_limit", "20"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_memory_limit", "50MB"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_overload_limit", "3"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_log_file_count_limit", "30"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_log_size_limit", "100MB"),
					resource.TestCheckResourceAttr(resourceId, "resource_usage_keep_script_file", "false"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccEcsServiceSettingsRegisterCleanup(t *testing.T) {
	t.Helper()
	region := acctest.DefaultRegionToTest
	t.Cleanup(func() {
		t.Logf("restoring ECS service settings in %s to documented defaults", region)
		cloudClient, ok := acctest.Provider.Meta().(*client.AliyunClient)
		if !ok || cloudClient == nil {
			t.Errorf("restore ECS service settings in %s: provider client is unavailable", region)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		restoreFailed := false
		settings := []struct {
			settingType string
			payload     string
		}{
			{"AgentUpgradeConfig", `{"DisableUpgrade":false,"BootstrapUpgrade":true}`},
			{"ResourceUsageConfig", `{"CpuLimit":20,"MemoryLimit":"50MB","OverloadLimit":3,"LogFileCountLimit":30,"LogSizeLimit":"100MB","KeepScriptFile":false}`},
		}
		for _, setting := range settings {
			request := map[string]interface{}{
				"RegionId":          region,
				"SettingType":       setting.settingType,
				setting.settingType: setting.payload,
			}
			if _, err := cloudClient.RpcPostWithContext(ctx, "Ecs", "2014-05-26", "ModifyCloudAssistantSettings", nil, request); err != nil {
				restoreFailed = true
				t.Errorf("restore ECS service settings %s in %s: %s", setting.settingType, region, err)
			}
		}
		request := map[string]interface{}{
			"RegionId":    region,
			"SettingType": []string{"AgentUpgradeConfig", "ResourceUsageConfig"},
		}
		response, err := cloudClient.RpcPostWithContext(ctx, "Ecs", "2014-05-26", "DescribeCloudAssistantSettings", nil, request)
		if err != nil {
			t.Errorf("read restored ECS service settings in %s: %s", region, err)
			return
		}
		if err := testAccCheckEcsServiceSettingsDefaults(response, region); err != nil {
			restoreFailed = true
			t.Errorf("restore ECS service settings in %s: %s", region, err)
		}
		if !restoreFailed {
			t.Logf("restored and verified ECS service settings in %s", region)
		}
	})
}

// testAccCheckEcsServiceSettingsDestroy verifies that the final test step
// restored the documented defaults. Delete itself only removes the resource
// from state, so the settings must be restored through configuration.
func testAccCheckEcsServiceSettingsDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ecs_service_settings" {
			continue
		}
		cloudClient := acctest.Provider.Meta().(*client.AliyunClient)
		region := rs.Primary.Attributes["region_id"]
		if region == "" {
			region = rs.Primary.ID
		}
		if region == "" {
			continue
		}
		request := map[string]interface{}{
			"RegionId":    region,
			"SettingType": []string{"AgentUpgradeConfig", "ResourceUsageConfig"},
		}
		response, err := cloudClient.RpcPost("Ecs", "2014-05-26", "DescribeCloudAssistantSettings", nil, request, false)
		if err != nil {
			return fmt.Errorf("describing ECS service settings in %s failed: %s", region, err)
		}
		if err := testAccCheckEcsServiceSettingsDefaults(response, region); err != nil {
			return err
		}
	}
	return nil
}

func testAccCheckEcsServiceSettingsDefaults(response map[string]interface{}, region string) error {
	agentUpgrade := serviceSettingsTestObject(response["AgentUpgradeConfig"])
	if serviceSettingsTestBool(agentUpgrade, "DisableUpgrade", false) {
		return fmt.Errorf("service settings in %s were not restored: AgentUpgradeConfig.DisableUpgrade is still true", region)
	}
	if !serviceSettingsTestBool(agentUpgrade, "BootstrapUpgrade", true) {
		return fmt.Errorf("service settings in %s were not restored: AgentUpgradeConfig.BootstrapUpgrade is still false", region)
	}
	resourceUsage := serviceSettingsTestObject(response["ResourceUsageConfig"])
	if got := serviceSettingsTestInt64(resourceUsage, "CpuLimit", 20); got != 20 {
		return fmt.Errorf("service settings in %s were not restored: ResourceUsageConfig.CpuLimit is %d", region, got)
	}
	if got := serviceSettingsTestString(resourceUsage, "MemoryLimit", "50MB"); got != "50MB" {
		return fmt.Errorf("service settings in %s were not restored: ResourceUsageConfig.MemoryLimit is %s", region, got)
	}
	if got := serviceSettingsTestInt64(resourceUsage, "OverloadLimit", 3); got != 3 {
		return fmt.Errorf("service settings in %s were not restored: ResourceUsageConfig.OverloadLimit is %d", region, got)
	}
	if got := serviceSettingsTestInt64(resourceUsage, "LogFileCountLimit", 30); got != 30 {
		return fmt.Errorf("service settings in %s were not restored: ResourceUsageConfig.LogFileCountLimit is %d", region, got)
	}
	if got := serviceSettingsTestString(resourceUsage, "LogSizeLimit", "100MB"); got != "100MB" {
		return fmt.Errorf("service settings in %s were not restored: ResourceUsageConfig.LogSizeLimit is %s", region, got)
	}
	if serviceSettingsTestBool(resourceUsage, "KeepScriptFile", false) {
		return fmt.Errorf("service settings in %s were not restored: ResourceUsageConfig.KeepScriptFile is still true", region)
	}
	return nil
}

func serviceSettingsTestObject(value interface{}) map[string]interface{} {
	if object, ok := value.(map[string]interface{}); ok {
		return object
	}
	return nil
}

func serviceSettingsTestBool(object map[string]interface{}, key string, defaultValue bool) bool {
	if value, ok := object[key].(bool); ok {
		return value
	}
	return defaultValue
}

func serviceSettingsTestInt64(object map[string]interface{}, key string, defaultValue int64) int64 {
	switch value := object[key].(type) {
	case float64:
		return int64(value)
	case int:
		return int64(value)
	case int64:
		return value
	}
	return defaultValue
}

func serviceSettingsTestString(object map[string]interface{}, key, defaultValue string) string {
	if value, ok := object[key].(string); ok && value != "" {
		return value
	}
	return defaultValue
}

const testAccAliCloudECSServiceSettingsEmpty = `
resource "alicloud_ecs_service_settings" "default" {
}
`

const testAccAliCloudECSServiceSettingsBasic0 = `
resource "alicloud_ecs_service_settings" "default" {
  agent_upgrade_disable_upgrade   = true
  agent_upgrade_bootstrap_upgrade = false
  resource_usage_cpu_limit        = 30
  resource_usage_memory_limit     = "200MB"
}
`

const testAccAliCloudECSServiceSettingsBasic0Update = `
resource "alicloud_ecs_service_settings" "default" {
  agent_upgrade_disable_upgrade   = false
  agent_upgrade_bootstrap_upgrade = true
  resource_usage_cpu_limit        = 50
  resource_usage_memory_limit     = "300MB"
}
`

const testAccAliCloudECSServiceSettingsComplete0 = `
resource "alicloud_ecs_service_settings" "default" {
  agent_upgrade_disable_upgrade       = false
  agent_upgrade_bootstrap_upgrade     = true
  resource_usage_cpu_limit            = 50
  resource_usage_memory_limit         = "200MB"
  resource_usage_overload_limit       = 5
  resource_usage_log_file_count_limit = 60
  resource_usage_log_size_limit       = "200MB"
  resource_usage_keep_script_file     = true
}
`

const testAccAliCloudECSServiceSettingsComplete0Update = `
resource "alicloud_ecs_service_settings" "default" {
  agent_upgrade_disable_upgrade       = true
  agent_upgrade_bootstrap_upgrade     = false
  resource_usage_cpu_limit            = 60
  resource_usage_memory_limit         = "300MB"
  resource_usage_overload_limit       = 6
  resource_usage_log_file_count_limit = 90
  resource_usage_log_size_limit       = "300MB"
  resource_usage_keep_script_file     = false
}
`

const testAccAliCloudECSServiceSettingsAgentAbsentResourceUpdate = `
resource "alicloud_ecs_service_settings" "default" {
  resource_usage_cpu_limit = 40
}
`

const testAccAliCloudECSServiceSettingsResourceAbsentAgentUpdate = `
resource "alicloud_ecs_service_settings" "default" {
  agent_upgrade_disable_upgrade = false
}
`

const testAccAliCloudECSServiceSettingsDefaults = `
resource "alicloud_ecs_service_settings" "default" {
  agent_upgrade_disable_upgrade       = false
  agent_upgrade_bootstrap_upgrade     = true
  resource_usage_cpu_limit            = 20
  resource_usage_memory_limit         = "50MB"
  resource_usage_overload_limit       = 3
  resource_usage_log_file_count_limit = 30
  resource_usage_log_size_limit       = "100MB"
  resource_usage_keep_script_file     = false
}
`
