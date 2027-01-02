package paiworkspace_test

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiworkspace"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	defaultWorkspaceTestResourceId = "alicloud_pai_workspace_default_workspace.default"
	// The default workspace is an account-level singleton. The cases run in cn-shenzhen so they do
	// not contend with the PAI tests that create or replace the default workspace in the default
	// region; a pre-existing workspace in this region is adopted when its environments match.
	defaultWorkspaceTestRegion = "cn-shenzhen"
	// The external switch case changes the account default workspace. Acceptance cases run
	// concurrently, so it uses its own region to avoid disturbing the other cases.
	defaultWorkspaceSwitchTestRegion = "cn-heyuan"
)

var defaultWorkspaceTestEnvTypes = []string{"prod"}

// testAccDefaultWorkspacePrepare gates the discovery read on TF_ACC and runs it before the test
// steps are built, because a TestStep.Config is a plain string evaluated before the framework runs
// PreCheck.
func testAccDefaultWorkspacePrepare(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	defaultWorkspaceTestEnvTypes = testAccDefaultWorkspaceEnvTypes(t, defaultWorkspaceTestRegion)
}

// testAccDefaultWorkspaceEnvTypes uses the account's existing default workspace when one is
// present, so the adoption case configures its environments. When none exists, the fixed test value
// is used and the first apply exercises the create path. The API has no delete operation for the
// default workspace, so a created singleton stays in the account.
func testAccDefaultWorkspaceEnvTypes(t *testing.T, region string) []string {
	acctest.PreCheck(t)
	client := testAccDefaultWorkspaceClientForRegion(t, region)
	object, err := client.RoaGetNoRetry("AIWorkSpace", "2021-02-04", "/api/v1/defaultWorkspaces", map[string]*string{
		"Verbose": helper.StringPointer("false"),
	}, nil, nil)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"100400020"}) {
			return []string{"prod"}
		}
		t.Fatalf("reading the default workspace in %s: %s", region, err)
	}
	envTypes := make([]string, 0)
	if raw, ok := object["EnvTypes"].([]interface{}); ok {
		for _, item := range raw {
			if value, ok := item.(string); ok {
				envTypes = append(envTypes, value)
			}
		}
	}
	if workspaceId, _ := object["WorkspaceId"].(string); workspaceId == "" || len(envTypes) == 0 {
		t.Fatalf("unexpected empty default workspace response in %s", region)
	}
	return envTypes
}

func testAccDefaultWorkspaceClientForRegion(t *testing.T, region string) *tfclient.AliyunClient {
	t.Helper()
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Fatalf("creating the test client for %s: %s", region, err)
	}
	client, ok := rawClient.(*tfclient.AliyunClient)
	if !ok {
		t.Fatalf("unexpected test client type %T", rawClient)
	}
	return client
}

func testAccDefaultWorkspaceConfig(envTypes []string) string {
	return testAccDefaultWorkspaceConfigInRegion(defaultWorkspaceTestRegion, envTypes)
}

func testAccDefaultWorkspaceConfigInRegion(region string, envTypes []string) string {
	quoted := make([]string, 0, len(envTypes))
	for _, value := range envTypes {
		quoted = append(quoted, strconv.Quote(value))
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = %s
}

resource "alicloud_pai_workspace_default_workspace" "default" {
  env_types = [%s]
}
`, strconv.Quote(region), strings.Join(quoted, ", "))
}

// testAccDefaultWorkspaceUnknownEnvTypesConfig drives env_types from a computed value that is
// unknown at plan time and resolves to `input` during apply.
func testAccDefaultWorkspaceUnknownEnvTypesConfig(input string, known []string) string {
	quoted := make([]string, 0, len(known)+1)
	for _, value := range known {
		quoted = append(quoted, strconv.Quote(value))
	}
	quoted = append(quoted, "terraform_data.env.output")
	return fmt.Sprintf(`
provider "alicloud" {
  region = %s
}

resource "terraform_data" "env" {
  input = %s
}

resource "alicloud_pai_workspace_default_workspace" "default" {
  env_types = toset([%s])
}
`, strconv.Quote(defaultWorkspaceTestRegion), strconv.Quote(input), strings.Join(quoted, ", "))
}

func testAccDefaultWorkspaceCheckEnvTypes(envTypes []string) resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(defaultWorkspaceTestResourceId, "env_types.#", strconv.Itoa(len(envTypes))),
	}
	for _, value := range envTypes {
		checks = append(checks, resource.TestCheckTypeSetElemAttr(defaultWorkspaceTestResourceId, "env_types.*", value))
	}
	return resource.ComposeTestCheckFunc(checks...)
}

func testAccDefaultWorkspaceCheckWorkspaceId(s *terraform.State) error {
	rs, ok := s.RootModule().Resources[defaultWorkspaceTestResourceId]
	if !ok {
		return fmt.Errorf("resource %s not found in state", defaultWorkspaceTestResourceId)
	}
	id := rs.Primary.Attributes["id"]
	workspaceId := rs.Primary.Attributes["workspace_id"]
	if workspaceId == "" {
		return fmt.Errorf("resource %s has no workspace_id in state", defaultWorkspaceTestResourceId)
	}
	if workspaceId != id {
		return fmt.Errorf("resource %s workspace_id = %q, want the same value as id %q", defaultWorkspaceTestResourceId, workspaceId, id)
	}
	return nil
}

func testAccDefaultWorkspaceAlternativeEnvTypes(actual []string) []string {
	for _, value := range actual {
		if value == "dev" {
			return []string{"prod"}
		}
	}
	return []string{"dev", "prod"}
}

func testAccDefaultWorkspaceImportStateIdFunc(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources[defaultWorkspaceTestResourceId]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", defaultWorkspaceTestResourceId)
	}
	id := rs.Primary.Attributes["id"]
	if id == "" {
		return "", fmt.Errorf("resource %s has no id in state", defaultWorkspaceTestResourceId)
	}
	return id, nil
}

func TestAccAliCloudPaiWorkspaceDefaultWorkspace_basic(t *testing.T) {
	testAccDefaultWorkspacePrepare(t)
	// The account can have only one default workspace per region and the API cannot delete it,
	// so basic and complete share the same single legal configuration: env_types is the only
	// configurable attribute and it is immutable.
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccDefaultWorkspaceConfig(defaultWorkspaceTestEnvTypes),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "description"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "id"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "workspace_id"),
					testAccDefaultWorkspaceCheckWorkspaceId,
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "workspace_name"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "display_name"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "creator"),
					resource.TestCheckResourceAttr(defaultWorkspaceTestResourceId, "status", "ENABLED"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "gmt_create_time"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "gmt_modified_time"),
					testAccDefaultWorkspaceCheckEnvTypes(defaultWorkspaceTestEnvTypes),
				),
			},
			{
				ResourceName:      defaultWorkspaceTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccDefaultWorkspaceImportStateIdFunc,
			},
			{
				Config: testAccDefaultWorkspaceConfig(testAccDefaultWorkspaceAlternativeEnvTypes(defaultWorkspaceTestEnvTypes)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(defaultWorkspaceTestResourceId, plancheck.ResourceActionReplace),
					},
				},
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccAliCloudPaiWorkspaceDefaultWorkspace_adoptionMismatch(t *testing.T) {
	testAccDefaultWorkspacePrepare(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccDefaultWorkspaceConfig(defaultWorkspaceTestEnvTypes),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(defaultWorkspaceTestResourceId, "status", "ENABLED"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "workspace_id"),
					testAccDefaultWorkspaceCheckWorkspaceId,
				),
			},
			{
				ResourceName:      defaultWorkspaceTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccDefaultWorkspaceImportStateIdFunc,
			},
			{
				Config:      testAccDefaultWorkspaceConfig(testAccDefaultWorkspaceAlternativeEnvTypes(defaultWorkspaceTestEnvTypes)),
				ExpectError: regexp.MustCompile(`already has a default workspace`),
			},
		},
	})
}

func TestAccAliCloudPaiWorkspaceDefaultWorkspace_invalidEnvTypes(t *testing.T) {
	testAccDefaultWorkspacePrepare(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config:      testAccDefaultWorkspaceConfig([]string{"staging"}),
				ExpectError: regexp.MustCompile(`env_types`),
			},
		},
	})
}

// TestAccAliCloudPaiWorkspaceDefaultWorkspace_unknownEnvTypes covers an env_types value that is
// unknown at plan time: the replacement must still be planned (RequiresReplace has no unknown
// exemption), and the resolved value must be validated again before any create request.
func TestAccAliCloudPaiWorkspaceDefaultWorkspace_unknownEnvTypes(t *testing.T) {
	testAccDefaultWorkspacePrepare(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccDefaultWorkspaceConfig(defaultWorkspaceTestEnvTypes),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(defaultWorkspaceTestResourceId, "status", "ENABLED"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "workspace_id"),
					testAccDefaultWorkspaceCheckWorkspaceId,
				),
			},
			{
				ResourceName:      defaultWorkspaceTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccDefaultWorkspaceImportStateIdFunc,
			},
			{
				// The resolved value equals the state value, but the plan cannot prove that.
				Config: testAccDefaultWorkspaceUnknownEnvTypesConfig(defaultWorkspaceTestEnvTypes[0], defaultWorkspaceTestEnvTypes),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(defaultWorkspaceTestResourceId, plancheck.ResourceActionReplace),
					},
				},
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// The resolved value is an invalid combination, so Create must reject it.
				Config:      testAccDefaultWorkspaceUnknownEnvTypesConfig("dev", nil),
				ExpectError: regexp.MustCompile(`env_types must be`),
			},
			{
				Config: testAccDefaultWorkspaceConfig(defaultWorkspaceTestEnvTypes),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(defaultWorkspaceTestResourceId, "status", "ENABLED"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "workspace_id"),
					testAccDefaultWorkspaceCheckWorkspaceId,
				),
			},
			{
				ResourceName:      defaultWorkspaceTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccDefaultWorkspaceImportStateIdFunc,
			},
		},
	})
}

// TestAccAliCloudPaiWorkspaceDefaultWorkspace_externalSwitch changes the account default workspace
// outside Terraform and verifies that refresh drops the stale identity instead of silently
// managing the other workspace. The second workspace is an API fixture so it can be removed after
// the original default is restored.
func TestAccAliCloudPaiWorkspaceDefaultWorkspace_externalSwitch(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	switchEnvTypes := testAccDefaultWorkspaceEnvTypes(t, defaultWorkspaceSwitchTestRegion)
	client := testAccDefaultWorkspaceClientForRegion(t, defaultWorkspaceSwitchTestRegion)

	var originalDefaultId, secondWorkspaceId string
	t.Cleanup(func() {
		if originalDefaultId != "" {
			if err := testAccDefaultWorkspaceSetDefault(client, originalDefaultId); err != nil {
				t.Errorf("restoring the original default workspace %s: %s", originalDefaultId, err)
			}
		}
		if secondWorkspaceId != "" {
			if err := testAccDefaultWorkspaceDeleteWorkspace(client, secondWorkspaceId); err != nil {
				t.Errorf("deleting the switch fixture workspace %s: %s", secondWorkspaceId, err)
			}
		}
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccDefaultWorkspaceConfigInRegion(defaultWorkspaceSwitchTestRegion, switchEnvTypes),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(defaultWorkspaceTestResourceId, "status", "ENABLED"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "workspace_id"),
					testAccDefaultWorkspaceCheckWorkspaceId,
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[defaultWorkspaceTestResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", defaultWorkspaceTestResourceId)
						}
						originalDefaultId = rs.Primary.Attributes["id"]
						return nil
					},
				),
			},
			{
				ResourceName:      defaultWorkspaceTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccDefaultWorkspaceImportStateIdFunc,
			},
			{
				PreConfig: func() {
					secondWorkspaceId = testAccDefaultWorkspaceCreateWorkspace(t, client)
					testAccDefaultWorkspaceWaitWorkspaceEnabled(t, client, secondWorkspaceId)
					if err := testAccDefaultWorkspaceSetDefault(client, secondWorkspaceId); err != nil {
						t.Fatalf("switching the default workspace to the fixture: %s", err)
					}
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: func(s *terraform.State) error {
					if _, ok := s.RootModule().Resources[defaultWorkspaceTestResourceId]; ok {
						return fmt.Errorf("state still tracks the previous default workspace after an external switch")
					}
					return nil
				},
			},
			{
				PreConfig: func() {
					if err := testAccDefaultWorkspaceSetDefault(client, originalDefaultId); err != nil {
						t.Fatalf("restoring the original default workspace: %s", err)
					}
				},
				Config: testAccDefaultWorkspaceConfigInRegion(defaultWorkspaceSwitchTestRegion, switchEnvTypes),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(defaultWorkspaceTestResourceId, "status", "ENABLED"),
					resource.TestCheckResourceAttrSet(defaultWorkspaceTestResourceId, "workspace_id"),
					testAccDefaultWorkspaceCheckWorkspaceId,
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[defaultWorkspaceTestResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", defaultWorkspaceTestResourceId)
						}
						if got := rs.Primary.Attributes["id"]; got != originalDefaultId {
							return fmt.Errorf("resource tracks workspace %q after restore, want %q", got, originalDefaultId)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      defaultWorkspaceTestResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccDefaultWorkspaceImportStateIdFunc,
			},
		},
	})
}

func testAccDefaultWorkspaceCreateWorkspace(t *testing.T, client *tfclient.AliyunClient) string {
	t.Helper()
	name := fmt.Sprintf("tfaccswitch%d", time.Now().UnixNano()%1000000000)
	response, err := client.RoaPost("AIWorkSpace", "2021-02-04", "/api/v1/workspaces", nil, nil, map[string]interface{}{
		"WorkspaceName": name,
		"Description":   "Acceptance fixture for the default workspace external switch",
		"EnvTypes":      []string{"dev", "prod"},
	}, false)
	if err != nil {
		t.Fatalf("creating the switch fixture workspace: %s", err)
	}
	id := fmt.Sprint(response["WorkspaceId"])
	if id == "" || id == "<nil>" {
		t.Fatalf("the switch fixture workspace has no ID: %v", response)
	}
	return id
}

func testAccDefaultWorkspaceWaitWorkspaceEnabled(t *testing.T, client *tfclient.AliyunClient, workspaceId string) {
	t.Helper()
	service := paiworkspace.NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"ENABLED"}, 10*time.Minute, 5*time.Second, service.PaiWorkspaceWorkspaceStateRefreshFunc(workspaceId, "Status", nil))
	if _, err := stateConf.WaitForState(); err != nil {
		t.Fatalf("waiting for the switch fixture workspace %s to become enabled: %s", workspaceId, err)
	}
}

func testAccDefaultWorkspaceSetDefault(client *tfclient.AliyunClient, workspaceId string) error {
	if _, err := client.RoaPut("AIWorkSpace", "2021-02-04", "/api/v1/defaultWorkspaces", nil, nil, map[string]interface{}{
		"WorkspaceId": workspaceId,
	}, false); err != nil {
		return err
	}
	object, err := client.RoaGetNoRetry("AIWorkSpace", "2021-02-04", "/api/v1/defaultWorkspaces", map[string]*string{
		"Verbose": helper.StringPointer("false"),
	}, nil, nil)
	if err != nil {
		return err
	}
	if actual := fmt.Sprint(object["WorkspaceId"]); actual != workspaceId {
		return fmt.Errorf("the default workspace is %q, want %q", actual, workspaceId)
	}
	return nil
}

func testAccDefaultWorkspaceDeleteWorkspace(client *tfclient.AliyunClient, workspaceId string) error {
	action := fmt.Sprintf("/api/v1/workspaces/%s", workspaceId)
	if _, err := client.RoaDelete("AIWorkSpace", "2021-02-04", action, nil, nil, nil, false); err != nil && !errs.NotFoundError(err) {
		return err
	}
	service := paiworkspace.NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{""}, 10*time.Minute, 5*time.Second, service.PaiWorkspaceWorkspaceStateRefreshFunc(workspaceId, "Status", nil))
	if _, err := stateConf.WaitForState(); err != nil {
		return err
	}
	return nil
}
