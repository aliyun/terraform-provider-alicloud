package paiworkspace_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiworkspace"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func datasetJobConfigCaptureResourceID(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_pai_workspace_dataset_job_config.default"]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("dataset job config resource not found in state")
		}
		*target = rs.Primary.ID
		return nil
	}
}

func datasetJobConfigAssertResourceIDChanged(previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_pai_workspace_dataset_job_config.default"]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("dataset job config resource not found in state")
		}
		if *previous == "" {
			return fmt.Errorf("previous resource id was not captured")
		}
		if rs.Primary.ID == *previous {
			return fmt.Errorf("resource id did not change after replacement: %s", rs.Primary.ID)
		}
		*previous = rs.Primary.ID
		return nil
	}
}

func datasetJobConfigAssertResourceIDUnchanged(expected *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_pai_workspace_dataset_job_config.default"]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("dataset job config resource not found in state")
		}
		if *expected == "" {
			return fmt.Errorf("expected resource id was not captured")
		}
		if rs.Primary.ID != *expected {
			return fmt.Errorf("resource id changed during in-place update: before=%s after=%s", *expected, rs.Primary.ID)
		}
		return nil
	}
}

func datasetJobConfigResourceHCL(configType, configExpr, datasetVersionExpr string) string {
	return datasetJobConfigResourceHCLWithWorkspace(configType, configExpr, datasetVersionExpr, "defaultWorkspace", "defaultDataset")
}

func datasetJobConfigResourceHCLWithWorkspace(configType, configExpr, datasetVersionExpr, workspaceRef, datasetRef string) string {
	body := fmt.Sprintf(`
resource "alicloud_pai_workspace_dataset_job_config" "default" {
  workspace_id = alicloud_pai_workspace_workspace.%s.id
  dataset_id   = alicloud_pai_workspace_dataset.%s.id
  config_type  = %q
`, workspaceRef, datasetRef, configType)
	if configExpr != "" {
		body += fmt.Sprintf("  config = %s\n", configExpr)
	}
	if datasetVersionExpr != "" {
		body += fmt.Sprintf("  dataset_version = %s\n", datasetVersionExpr)
	}
	return body + "}\n"
}

func TestAccAliCloudPaiWorkspaceDatasetJobConfig_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_pai_workspace_dataset_job_config.default"
	var firstID string
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return paiworkspace.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeDatasetJobConfig")
	name := fmt.Sprintf("tfacc%s", strings.ToLower(tfacctest.RandString(10)))
	dependence := AlicloudDatasetJobConfigBasicDependence(name)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", `{ apiKey = "sk-xxxxxxxxxxxxxxxxxxxxx" }`, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "config_type", "MultimodalIntelligentTag"),
					resource.TestCheckResourceAttr(resourceId, "config.%", "1"),
					resource.TestCheckResourceAttr(resourceId, "config.apiKey", "sk-xxxxxxxxxxxxxxxxxxxxx"),
					resource.TestCheckResourceAttrSet(resourceId, "workspace_id"),
					resource.TestCheckResourceAttrSet(resourceId, "dataset_id"),
					resource.TestCheckResourceAttrSet(resourceId, "dataset_job_config_id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "modify_time"),
					datasetJobConfigCaptureResourceID(&firstID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dataset_version"},
			},
			{
				// Removing config from the configuration keeps the current value;
				// it must not clear the remote configuration or produce a diff.
				Config: dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "config.%", "1"),
					resource.TestCheckResourceAttr(resourceId, "config.apiKey", "sk-xxxxxxxxxxxxxxxxxxxxx"),
				),
			},
			{
				Config: dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", `{ apiKey = "sk-updatedxxxxxxxxxxxxxxx" }`, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "config.%", "1"),
					resource.TestCheckResourceAttr(resourceId, "config.apiKey", "sk-updatedxxxxxxxxxxxxxxx"),
					datasetJobConfigAssertResourceIDUnchanged(&firstID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dataset_version"},
			},
		},
	})
}

func TestAccAliCloudPaiWorkspaceDatasetJobConfig_complete(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_pai_workspace_dataset_job_config.default"
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return paiworkspace.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeDatasetJobConfig")
	name := fmt.Sprintf("tfacc%s", strings.ToLower(tfacctest.RandString(10)))
	dependence := AlicloudDatasetJobConfigCompleteDependence(name)
	version1 := `"v1"`
	version2 := "\"${alicloud_pai_workspace_datasetversion.defaultDatasetVersion.version_name}\""
	var firstID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", `{ apiKey = "sk-xxxxxxxxxxxxxxxxxxxxx" }`, version1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "config_type", "MultimodalIntelligentTag"),
					resource.TestCheckResourceAttr(resourceId, "config.%", "1"),
					resource.TestCheckResourceAttr(resourceId, "config.apiKey", "sk-xxxxxxxxxxxxxxxxxxxxx"),
					resource.TestCheckResourceAttr(resourceId, "dataset_version", "v1"),
					datasetJobConfigCaptureResourceID(&firstID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dataset_version"},
			},
			{
				Config: dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", `{ apiKey = "sk-updatedxxxxxxxxxxxxxxx" }`, version1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "config.apiKey", "sk-updatedxxxxxxxxxxxxxxx"),
					datasetJobConfigAssertResourceIDUnchanged(&firstID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dataset_version"},
			},
			{
				// dataset_version is ForceNew create-only; pointing it at the
				// dataset's own created version replaces the config.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", `{ apiKey = "sk-updatedxxxxxxxxxxxxxxx" }`, version2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "dataset_version", "alicloud_pai_workspace_datasetversion.defaultDatasetVersion", "version_name"),
					datasetJobConfigAssertResourceIDChanged(&firstID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dataset_version"},
			},
			{
				// workspace_id and dataset_id are ForceNew; moving both replaces the config.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: dependence + datasetJobConfigResourceHCLWithWorkspace("MultimodalIntelligentTag", `{ apiKey = "sk-updatedxxxxxxxxxxxxxxx" }`, "", "secondWorkspace", "secondDataset"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "workspace_id", "alicloud_pai_workspace_workspace.secondWorkspace", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "dataset_id", "alicloud_pai_workspace_dataset.secondDataset", "id"),
					resource.TestCheckResourceAttr(resourceId, "config_type", "MultimodalIntelligentTag"),
					resource.TestCheckResourceAttr(resourceId, "config.apiKey", "sk-updatedxxxxxxxxxxxxxxx"),
					datasetJobConfigAssertResourceIDChanged(&firstID),
					resource.TestCheckNoResourceAttr(resourceId, "dataset_version"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dataset_version"},
			},
		},
	})
}

func TestAccAliCloudPaiWorkspaceDatasetJobConfig_configRequired(t *testing.T) {
	name := fmt.Sprintf("tfacc%s", strings.ToLower(tfacctest.RandString(10)))
	dependence := AlicloudDatasetJobConfigBasicDependence(name)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", "", ""),
				ExpectError: regexp.MustCompile(`Missing required argument|The config attribute is required`),
			},
			{
				Config:      dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", `{}`, ""),
				ExpectError: regexp.MustCompile(`config must not be empty`),
			},
			{
				Config:      dependence + datasetJobConfigResourceHCL("MultimodalIntelligentTag", `{ apiKey = "" }`, ""),
				ExpectError: regexp.MustCompile(`apiKey must not be empty|config for MultimodalIntelligentTag`),
			},
			{
				Config:      dependence + datasetJobConfigResourceHCL("MultimodalSemanticIndex", `{ apiKey = "sk-x" }`, ""),
				ExpectError: regexp.MustCompile(`config for MultimodalSemanticIndex`),
			},
			{
				Config:      dependence + datasetJobConfigResourceHCL("UnsupportedType", `{ apiKey = "sk-x" }`, ""),
				ExpectError: regexp.MustCompile(`must be one of|Invalid Attribute Value`),
			},
		},
	})
}

func AlicloudDatasetJobConfigBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "defaultWorkspace" {
  description    = var.name
  display_name   = var.name
  workspace_name = var.name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_dataset" "defaultDataset" {
  accessibility    = "PRIVATE"
  source_type      = "USER"
  data_type        = "PIC"
  workspace_id     = alicloud_pai_workspace_workspace.defaultWorkspace.id
  options          = jsonencode({ "mountPath" : "/mnt/data/" })
  description      = var.name
  source_id        = "d-xxxxx_v1"
  uri              = "oss://ai4d-q9lgxlpwxzqluij66y.oss-cn-hangzhou.aliyuncs.com/"
  dataset_name     = format("%%s1", var.name)
  data_source_type = "OSS"
  property         = "DIRECTORY"
}

`, name)
}

func AlicloudDatasetJobConfigCompleteDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "defaultWorkspace" {
  description    = var.name
  display_name   = var.name
  workspace_name = var.name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_dataset" "defaultDataset" {
  accessibility    = "PRIVATE"
  source_type      = "USER"
  data_type        = "PIC"
  workspace_id     = alicloud_pai_workspace_workspace.defaultWorkspace.id
  options          = jsonencode({ "mountPath" : "/mnt/data/" })
  description      = var.name
  source_id        = "d-xxxxx_v1"
  uri              = "oss://ai4d-q9lgxlpwxzqluij66y.oss-cn-hangzhou.aliyuncs.com/"
  dataset_name     = format("%%s1", var.name)
  data_source_type = "OSS"
  property         = "DIRECTORY"
}

resource "alicloud_pai_workspace_datasetversion" "defaultDatasetVersion" {
  dataset_id       = alicloud_pai_workspace_dataset.defaultDataset.id
  data_source_type = "OSS"
  source_type      = "USER"
  source_id        = "d-xxxxx_v1"
  uri              = "oss://ai4d-q9lgxlpwxzqluij66y.oss-cn-hangzhou.aliyuncs.com/"
  options          = jsonencode({ "mountPath" : "/mnt/data/" })
  description      = var.name
  property         = "DIRECTORY"
}

resource "alicloud_pai_workspace_workspace" "secondWorkspace" {
  description    = var.name
  display_name   = "${var.name}_second"
  workspace_name = "${var.name}2"
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_dataset" "secondDataset" {
  accessibility    = "PRIVATE"
  source_type      = "USER"
  data_type        = "PIC"
  workspace_id     = alicloud_pai_workspace_workspace.secondWorkspace.id
  options          = jsonencode({ "mountPath" : "/mnt/data/" })
  description      = var.name
  source_id        = "d-xxxxx_v1"
  uri              = "oss://ai4d-q9lgxlpwxzqluij66y.oss-cn-hangzhou.aliyuncs.com/"
  dataset_name     = format("%%s2", var.name)
  data_source_type = "OSS"
  property         = "DIRECTORY"
}

`, name)
}
