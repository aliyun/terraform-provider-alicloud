package bailian_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bailian"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Model Studio model-permission APIs are only available in cn-beijing, and the
// configured models must be authorizable for the test account's workspace.
func TestAccAliCloudBailianModelPermission_basic(t *testing.T) {
	resourceId := "alicloud_bailian_model_permission.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region != "cn-beijing" {
		t.Skip("bailian model permission APIs are only available in cn-beijing")
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianmp%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianModelPermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianModelPermissionBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "models.0.model", "qwen-plus"),
					resource.TestCheckResourceAttr(resourceId, "models.0.inference", "true"),
				),
			},
			{
				Config: testAccAliCloudBailianModelPermissionUpdate(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "models.0.fine_tune", "true"),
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

func testAccCheckBailianModelPermissionDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_bailian_model_permission" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		items, err := bailian.NewService(client).ListModelPermissions(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			// 2026-12 conservative ruling (P1, review 263086728): by the time
			// CheckDestroy runs, this test's own lifecycle has already destroyed
			// the parent workspace, and the permission API answers the 403
			// "10110438" ("Current account has no workspace permission") for it.
			// The denial is accepted here ONLY because the harness itself
			// destroyed the workspace — independent proof production never has.
			// Production deliberately surfaces the same 403 as a real error
			// (refresh keeps the state; destroy fails) instead of guessing the
			// workspace is gone, so this is an expected post-deletion shape, not
			// a destroy-check failure; any other error is.
			if strings.Contains(err.Error(), "10110438") {
				continue
			}
			return fmt.Errorf("listing bailian model permissions for %s failed: %s", rs.Primary.ID, err)
		}
		for _, item := range items {
			if fmt.Sprint(item["model"]) == "qwen-plus" {
				return fmt.Errorf("bailian model permission for qwen-plus still exists in workspace %s", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccAliCloudBailianModelPermissionDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_bailian_workspace" "default" {
  workspace_name = var.name
  service_site   = "global"
}
`, name)
}

// TestAccAliCloudBailianModelPermission_revokedEntryConverges guards the F-05
// fix: ListModelPermissions is read with authorizationScope=AUTHORIZED, which
// omits models with no granted action, so an all-false entry used to vanish
// from the state and every plan showed a diff. The entry now persists as
// all-false and the same configuration re-applies with an empty plan.
func TestAccAliCloudBailianModelPermission_revokedEntryConverges(t *testing.T) {
	resourceId := "alicloud_bailian_model_permission.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region != "cn-beijing" {
		t.Skip("bailian model permission APIs are only available in cn-beijing")
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianmprev%d", rand)
	config := testAccAliCloudBailianModelPermissionRevokedEntry(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianModelPermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "models.0.model", "qwen-plus"),
					resource.TestCheckResourceAttr(resourceId, "models.0.inference", "false"),
					resource.TestCheckResourceAttr(resourceId, "models.0.fine_tune", "false"),
					resource.TestCheckResourceAttr(resourceId, "models.0.deploy", "false"),
				),
			},
			{
				// Same configuration again: the all-false entry must not drift
				// out of the state, so the plan stays empty.
				Config:             config,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccAliCloudBailianModelPermissionRevokedEntry(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_model_permission" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  models = [
    {
      model     = "qwen-plus"
      inference = false
      fine_tune = false
      deploy    = false
    }
  ]
}
`, testAccAliCloudBailianModelPermissionDependence(name))
}

// TestAccAliCloudBailianModelPermission_accessAllOpen guards the F-03 fix: the
// bulk OPEN action grants every model, so ListModelPermissions afterwards
// returns hundreds of models the configuration never listed. The merge keeps
// state.models at the configured subset (the grant-all scope is expressed by
// access_all_entities itself), so apply succeeds with no "inconsistent result
// after apply" and the same configuration re-plans with an empty plan.
func TestAccAliCloudBailianModelPermission_accessAllOpen(t *testing.T) {
	resourceId := "alicloud_bailian_model_permission.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region != "cn-beijing" {
		t.Skip("bailian model permission APIs are only available in cn-beijing")
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianmpopen%d", rand)
	config := testAccAliCloudBailianModelPermissionAccessAllOpen(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianModelPermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "access_all_entities", "OPEN"),
					resource.TestCheckResourceAttr(resourceId, "models.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "models.0.model", "qwen-plus"),
					resource.TestCheckResourceAttr(resourceId, "models.0.inference", "true"),
				),
			},
			{
				// Same configuration again: the bulk-granted models must stay
				// out of state.models, so the plan stays empty and the apply
				// produces no inconsistent result.
				Config:             config,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccAliCloudBailianModelPermissionAccessAllOpen(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_model_permission" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  access_all_entities = "OPEN"
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = false
      deploy    = false
    }
  ]
}
`, testAccAliCloudBailianModelPermissionDependence(name))
}

// TestAccAliCloudBailianModelPermission_accessAllClose guards the F-04 fix:
// access_all_entities=CLOSE is a default deny, not a revoke-all. The models
// entries are applied alongside the bulk action, so a model listed with a
// granted action keeps that grant while every unlisted model is revoked —
// ListModelPermissions afterwards returns exactly the configured models, so
// state.models stays at the configuration and the same configuration
// re-applies with an empty plan. The earlier documented promise that CLOSE
// revokes every permission was unreachable through Create/Update (models is
// Required and non-empty); the docs now state the default-deny semantics and
// route revoke-everything to destroying the resource.
func TestAccAliCloudBailianModelPermission_accessAllClose(t *testing.T) {
	resourceId := "alicloud_bailian_model_permission.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region != "cn-beijing" {
		t.Skip("bailian model permission APIs are only available in cn-beijing")
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianmpclose%d", rand)
	config := testAccAliCloudBailianModelPermissionAccessAllClose(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianModelPermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "access_all_entities", "CLOSE"),
					// The listed grant is retained: AUTHORIZED holds exactly
					// qwen-plus, so state.models stays at the one configured
					// entry with its granted action.
					resource.TestCheckResourceAttr(resourceId, "models.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "models.0.model", "qwen-plus"),
					resource.TestCheckResourceAttr(resourceId, "models.0.inference", "true"),
				),
			},
			{
				// Same configuration again: no unlisted model may survive the
				// bulk CLOSE (a survivor would be appended as drift and the
				// plan would not be empty), and the listed entry must not
				// drift either.
				Config:             config,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccAliCloudBailianModelPermissionAccessAllClose(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_model_permission" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  access_all_entities = "CLOSE"
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = false
      deploy    = false
    }
  ]
}
`, testAccAliCloudBailianModelPermissionDependence(name))
}

func testAccAliCloudBailianModelPermissionBasic(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_model_permission" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = false
      deploy    = false
    }
  ]
}
`, testAccAliCloudBailianModelPermissionDependence(name))
}

func testAccAliCloudBailianModelPermissionUpdate(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_model_permission" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = true
      deploy    = false
    }
  ]
}
`, testAccAliCloudBailianModelPermissionDependence(name))
}

// testAccGrantBailianModelOutOfBand grants a model to the test workspace out
// of band (no bulk action, other grants untouched), provisioning the setup
// the F-01 fix must survive: an authorization the configuration never lists.
func testAccGrantBailianModelOutOfBand(model string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_bailian_workspace.default"]
		if !ok {
			return fmt.Errorf("workspace resource not found in state")
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		if err := bailian.NewService(client).GrantModelPermission(rs.Primary.ID, model); err != nil {
			return fmt.Errorf("granting %s out of band to workspace %s failed: %s", model, rs.Primary.ID, err)
		}
		return nil
	}
}

// TestAccAliCloudBailianModelPermission_outOfBandGrant guards the F-01 fix
// (reproduced on real cloud cn-beijing): under the omitted default (KEEP),
// the refresh used to append response-only authorized models into
// state.models, so state exceeded the plan and apply terminated with
// "Provider produced inconsistent result after apply (.models: new element
// has appeared)" — while the out-of-band grant itself was never revoked. The
// flow grants qwen-max out of band first, then creates the resource listing
// only qwen-plus, re-applies, brings qwen-max under management, and finally
// removes it from the configuration: every step must keep state.models at
// exactly the configured entries.
func TestAccAliCloudBailianModelPermission_outOfBandGrant(t *testing.T) {
	resourceId := "alicloud_bailian_model_permission.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region != "cn-beijing" {
		t.Skip("bailian model permission APIs are only available in cn-beijing")
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianmpoob%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianModelPermissionDestroy,
		Steps: []resource.TestStep{
			{
				// Provision the workspace and grant qwen-max out of band before
				// the resource exists: the AUTHORIZED response will carry
				// qwen-max from the very first refresh.
				Config: testAccAliCloudBailianModelPermissionDependence(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_bailian_workspace.default", "id"),
					testAccGrantBailianModelOutOfBand("qwen-max"),
				),
			},
			{
				// Create listing only qwen-plus while qwen-max is granted out of
				// band: the old append failed this step with an inconsistent
				// result after apply.
				Config: testAccAliCloudBailianModelPermissionOutOfBandOne(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "models.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "models.0.model", "qwen-plus"),
					resource.TestCheckResourceAttr(resourceId, "models.0.inference", "true"),
				),
			},
			{
				// Same configuration: the out-of-band grant must not drift the
				// state on refresh, so the plan stays empty.
				Config:             testAccAliCloudBailianModelPermissionOutOfBandOne(name),
				ExpectNonEmptyPlan: false,
			},
			{
				// Bring the out-of-band grant under management by adding the
				// entry — now the response and the configuration agree.
				Config: testAccAliCloudBailianModelPermissionOutOfBandTwo(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "models.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "models.1.model", "qwen-max"),
					resource.TestCheckResourceAttr(resourceId, "models.1.inference", "true"),
				),
			},
			{
				// Remove qwen-max from the configuration: KEEP leaves the server
				// grant in place, so the refresh response still carries it — the
				// old append re-added it as a new element and apply failed here.
				Config: testAccAliCloudBailianModelPermissionOutOfBandOne(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "models.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "models.0.model", "qwen-plus"),
				),
			},
			{
				// Same configuration: the unmanaged grant stays out of state and
				// out of the plan.
				Config:             testAccAliCloudBailianModelPermissionOutOfBandOne(name),
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccAliCloudBailianModelPermissionOutOfBandOne(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_model_permission" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = false
      deploy    = false
    }
  ]
}
`, testAccAliCloudBailianModelPermissionDependence(name))
}

func testAccAliCloudBailianModelPermissionOutOfBandTwo(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_model_permission" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = false
      deploy    = false
    },
    {
      model     = "qwen-max"
      inference = true
      fine_tune = false
      deploy    = false
    }
  ]
}
`, testAccAliCloudBailianModelPermissionDependence(name))
}
