package paiworkspace_test

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiworkspace"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The resource has no optional attributes: workspace_id and permission_code are
// both required and force replacement, and the remaining attributes are
// computed. The basic and complete configurations are therefore equivalent, so
// a single acceptance case covers the create, read, import and rejection
// behavior.
func TestAccAliCloudPaiWorkspacePermission_basic(t *testing.T) {
	resourceId := "alicloud_pai_workspace_permission.default"
	workspaceId := "alicloud_pai_workspace_workspace.default"
	replacementWorkspaceId := "alicloud_pai_workspace_workspace.replacement"
	name := fmt.Sprintf("tf_testaccpwperm%d", tfacctest.RandIntRange(10000, 99999))
	replacementName := fmt.Sprintf("tf_pwperm_r%d", tfacctest.RandIntRange(10000, 99999))
	var replacementId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspacePermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspacePermissionConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "workspace_id", workspaceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "permission_code", "PaiDLC:ListJobs"),
					testAccCheckPaiWorkspacePermissionId(resourceId, workspaceId),
					testAccCheckPaiWorkspacePermissionRulesParallel(resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing workspace_id is ForceNew: the old state entry is
				// replaced by a read of the same permission code in the second
				// workspace.
				Config: testAccPaiWorkspacePermissionReplacementConfig(name, replacementName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "workspace_id", replacementWorkspaceId, "id"),
					testAccCheckPaiWorkspacePermissionId(resourceId, replacementWorkspaceId),
					testAccCheckPaiWorkspacePermissionRulesParallel(resourceId),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[replacementWorkspaceId]
						if !ok {
							return fmt.Errorf("resource %s not found", replacementWorkspaceId)
						}
						replacementId = rs.Primary.ID
						return nil
					},
				),
			},
			{
				// The replacement identity must round-trip through Import.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the parent workspace outside Terraform must let Read
				// drop the stale permission entry from state after the
				// independent GetWorkspace probe proves the workspace is gone.
				PreConfig: func() {
					if replacementId == "" {
						t.Fatal("replacement workspace id was not captured")
					}
					testAccPaiWorkspacePermissionDeleteWorkspace(t, replacementId)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: func(s *terraform.State) error {
					if _, ok := s.RootModule().Resources[resourceId]; ok {
						return fmt.Errorf("%s still tracked after its workspace was deleted outside Terraform", resourceId)
					}
					return nil
				},
			},
			{
				// GetPermission rejects the invalid permission code with an
				// AIWorkspace RBAC denial. The negative step must match that
				// stable reason, not an unrelated read failure.
				Config:      testAccPaiWorkspacePermissionInvalidConfig(name),
				ExpectError: regexp.MustCompile(`denied by RAM and AIWorkspace Rbac\s+PaiDLC:NotARealPermission`),
			},
			{
				// After the rejected create no permission is tracked in state:
				// the valid configuration plans only a fresh Create.
				Config: testAccPaiWorkspacePermissionConfig(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionCreate),
					},
				},
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func testAccPaiWorkspacePermissionConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.name
  workspace_name = var.name
  display_name   = var.name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_permission" "default" {
  workspace_id    = alicloud_pai_workspace_workspace.default.id
  permission_code = "PaiDLC:ListJobs"
}
`, name)
}

func testAccPaiWorkspacePermissionReplacementConfig(name, replacementName string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "replacement_name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.name
  workspace_name = var.name
  display_name   = var.name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_workspace" "replacement" {
  description    = var.replacement_name
  workspace_name = var.replacement_name
  display_name   = var.replacement_name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_permission" "default" {
  workspace_id    = alicloud_pai_workspace_workspace.replacement.id
  permission_code = "PaiDLC:ListJobs"
}
`, name, replacementName)
}

func testAccPaiWorkspacePermissionDeleteWorkspace(t *testing.T, workspaceId string) {
	t.Helper()
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	action := fmt.Sprintf("/api/v1/workspaces/%s", workspaceId)
	if _, err := client.RoaDelete("AIWorkSpace", "2021-02-04", action, nil, nil, nil, false); err != nil && !errs.NotFoundError(err) {
		t.Fatalf("deleting workspace %s: %s", workspaceId, err)
	}
	service := paiworkspace.NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{""}, 10*time.Minute, 5*time.Second, service.PaiWorkspaceWorkspaceStateRefreshFunc(workspaceId, "Status", nil))
	if _, err := stateConf.WaitForState(); err != nil {
		t.Fatalf("waiting for workspace %s deletion: %s", workspaceId, err)
	}
}

func testAccPaiWorkspacePermissionInvalidConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.name
  workspace_name = var.name
  display_name   = var.name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_permission" "default" {
  workspace_id    = alicloud_pai_workspace_workspace.default.id
  permission_code = "PaiDLC:NotARealPermission"
}
`, name)
}

// testAccCheckPaiWorkspacePermissionId verifies the documented compound
// identity. permission_code contains a colon, so the ID keeps both colons.
func testAccCheckPaiWorkspacePermissionId(resourceId, workspaceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		workspace, ok := s.RootModule().Resources[workspaceId]
		if !ok {
			return fmt.Errorf("resource %s not found", workspaceId)
		}
		expected := workspace.Primary.ID + ":PaiDLC:ListJobs"
		if rs.Primary.ID != expected {
			return fmt.Errorf("expected %s ID %q, got %q", resourceId, expected, rs.Primary.ID)
		}
		if rs.Primary.Attributes["id"] != expected {
			return fmt.Errorf("expected %s id attribute %q, got %q", resourceId, expected, rs.Primary.Attributes["id"])
		}
		return nil
	}
}

// testAccCheckPaiWorkspacePermissionRulesParallel verifies that the two
// computed list attributes stay paired and that each list carries its own value
// domain. Checking the domains catches a swapped Accessibility/EntityAccessType
// mapping, which a plain count comparison cannot.
func testAccCheckPaiWorkspacePermissionRulesParallel(resourceId string) resource.TestCheckFunc {
	validAccessibilities := map[string]bool{"PUBLIC": true, "PRIVATE": true, "ANY": true}
	validEntityAccessTypes := map[string]bool{"CREATOR": true, "ANY": true, "OTHERS": true, "ALL": true}

	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}

		accessibilityCount, err := strconv.Atoi(rs.Primary.Attributes["permission_rule_accessibilities.#"])
		if err != nil {
			return fmt.Errorf("reading permission_rule_accessibilities.#: %s", err)
		}
		entityAccessTypeCount, err := strconv.Atoi(rs.Primary.Attributes["permission_rule_entity_access_types.#"])
		if err != nil {
			return fmt.Errorf("reading permission_rule_entity_access_types.#: %s", err)
		}
		if accessibilityCount != entityAccessTypeCount {
			return fmt.Errorf("permission rule lists are not parallel: accessibilities=%d, entity_access_types=%d", accessibilityCount, entityAccessTypeCount)
		}
		if accessibilityCount == 0 {
			return fmt.Errorf("expected at least one permission rule, got 0")
		}

		for i := 0; i < accessibilityCount; i++ {
			accessibility := rs.Primary.Attributes[fmt.Sprintf("permission_rule_accessibilities.%d", i)]
			if !validAccessibilities[accessibility] {
				return fmt.Errorf("unexpected Accessibility %q at index %d", accessibility, i)
			}
			entityAccessType := rs.Primary.Attributes[fmt.Sprintf("permission_rule_entity_access_types.%d", i)]
			if !validEntityAccessTypes[entityAccessType] {
				return fmt.Errorf("unexpected EntityAccessType %q at index %d", entityAccessType, i)
			}
		}
		return nil
	}
}

// The permission resource never creates a cloud object, so only the workspace
// created by the test configuration has something to delete.
func testAccCheckPaiWorkspacePermissionDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	paiWorkspaceService := paiworkspace.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_pai_workspace_workspace" {
			continue
		}
		if _, err := paiWorkspaceService.DescribePaiWorkspaceWorkspace(rs.Primary.ID); err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
		return fmt.Errorf("PAI workspace %s still exists", rs.Primary.ID)
	}
	return nil
}
