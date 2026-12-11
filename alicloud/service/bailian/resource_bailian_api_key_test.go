package bailian_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bailian"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudBailianApiKey_basic(t *testing.T) {
	resourceId := "alicloud_bailian_api_key.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianak%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianApiKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianApiKeyBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "auth_type", "Custom"),
					resource.TestCheckResourceAttr(resourceId, "allow_all_models", "false"),
					resource.TestCheckResourceAttr(resourceId, "accessible_models.0", "qwen-plus"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
					resource.TestCheckResourceAttrSet(resourceId, "api_key_value"),
					resource.TestCheckResourceAttrSet(resourceId, "workspace_id"),
				),
			},
			{
				Config: testAccAliCloudBailianApiKeyUpdate(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "true"),
				),
			},
			{
				Config: testAccAliCloudBailianApiKeyReenable(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_key_value", "force_reset"},
			},
		},
	})
}

func testAccCheckBailianApiKeyDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_bailian_api_key" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		_, err := bailian.NewService(client).DescribeApiKey(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing bailian api key %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("bailian api key %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccAliCloudBailianApiKeyDependence(name string) string {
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

func testAccAliCloudBailianApiKeyBasic(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id      = alicloud_bailian_workspace.default.id
  description       = var.name
  auth_type         = "Custom"
  access_ips        = ["10.0.0.0/8"]
  allow_all_models  = false
  accessible_models = ["qwen-plus"]
}
`, testAccAliCloudBailianApiKeyDependence(name))
}

func testAccAliCloudBailianApiKeyUpdate(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id      = alicloud_bailian_workspace.default.id
  description       = "%s-updated"
  auth_type         = "Custom"
  access_ips        = ["10.0.0.0/8"]
  allow_all_models  = false
  accessible_models = ["qwen-plus"]
  disabled          = true
}
`, testAccAliCloudBailianApiKeyDependence(name), name)
}

func testAccAliCloudBailianApiKeyReenable(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id      = alicloud_bailian_workspace.default.id
  description       = "%s-updated"
  auth_type         = "Custom"
  access_ips        = ["10.0.0.0/8"]
  allow_all_models  = false
  accessible_models = ["qwen-plus"]
  disabled          = false
}
`, testAccAliCloudBailianApiKeyDependence(name), name)
}

// TestAccAliCloudBailianApiKey_allowAllModelsDefault guards the F1 fix: when
// allow_all_models is omitted, the API/schema default of true must be honored
// (bailianBuildAuth used to send a hard false and silently revoke all model
// access). The key uses a Custom auth scope with an IP whitelist, so the
// default true keeps all models reachable while the IP restriction applies.
func TestAccAliCloudBailianApiKey_allowAllModelsDefault(t *testing.T) {
	resourceId := "alicloud_bailian_api_key.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianakdef%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianApiKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianApiKeyAllowAllModelsDefault(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "auth_type", "Custom"),
					resource.TestCheckResourceAttr(resourceId, "allow_all_models", "true"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
					resource.TestCheckResourceAttrSet(resourceId, "api_key_value"),
					resource.TestCheckResourceAttrSet(resourceId, "workspace_id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_key_value", "force_reset", "accessible_models"},
			},
		},
	})
}

func testAccAliCloudBailianApiKeyAllowAllModelsDefault(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  description  = var.name
  auth_type    = "Custom"
  access_ips   = ["10.0.0.0/8"]
  # allow_all_models intentionally omitted; the API default is true (F1 guard).
}
`, testAccAliCloudBailianApiKeyDependence(name))
}

// TestAccAliCloudBailianApiKey_forceReset guards the force_reset rotation
// semantics: only a false/absent → true change rotates the api_key_value, the
// planned force_reset value is persisted as-is (no post-apply flip to false,
// which used to produce "Provider produced inconsistent result after apply"),
// and an explicit false clears the trigger without rotating.
func TestAccAliCloudBailianApiKey_forceReset(t *testing.T) {
	resourceId := "alicloud_bailian_api_key.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianakrot%d", rand)

	var created, rotated string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianApiKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianApiKeyForceReset(name, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "force_reset", "false"),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						created = value
						if value == "" {
							return fmt.Errorf("api_key_value is empty at create")
						}
						return nil
					}),
				),
			},
			{
				Config: testAccAliCloudBailianApiKeyForceReset(name, "  force_reset = true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "force_reset", "true"),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						rotated = value
						if value == "" {
							return fmt.Errorf("api_key_value is empty after reset")
						}
						if value == created {
							return fmt.Errorf("api_key_value was not rotated by force_reset = true")
						}
						return nil
					}),
				),
			},
			// Keeping force_reset = true must not rotate again: only the
			// false→true change is a trigger.
			{
				Config: testAccAliCloudBailianApiKeyForceReset(name, "  force_reset = true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "force_reset", "true"),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						if value != rotated {
							return fmt.Errorf("api_key_value changed while force_reset stayed true")
						}
						return nil
					}),
				),
			},
			// An explicit false clears the trigger without rotating.
			{
				Config: testAccAliCloudBailianApiKeyForceReset(name, "  force_reset = false"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "force_reset", "false"),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						if value != rotated {
							return fmt.Errorf("api_key_value rotated on force_reset = false")
						}
						return nil
					}),
				),
			},
			// A false→true change rotates once more.
			{
				Config: testAccAliCloudBailianApiKeyForceReset(name, "  force_reset = true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "force_reset", "true"),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						if value == "" || value == rotated {
							return fmt.Errorf("api_key_value was not rotated by the second false-to-true change")
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_key_value", "force_reset"},
			},
		},
	})
}

func testAccAliCloudBailianApiKeyForceReset(name, forceReset string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id     = alicloud_bailian_workspace.default.id
  description      = var.name
  auth_type        = "Custom"
  access_ips       = ["10.0.0.0/8"]
  allow_all_models = false
  accessible_models = ["qwen-plus"]
%s
}
`, testAccAliCloudBailianApiKeyDependence(name), forceReset)
}

// TestAccAliCloudBailianApiKey_authUnsetUpdate guards the update path when the
// auth fields are absent from the configuration: Optional+Computed attributes
// arrive as unknown in the update plan, so the update must fall back to the
// persisted state instead of re-sending the defaults (which used to silently
// rewrite the Custom scope to all-open: auth_type=All, no access_ips,
// allow_all_models=true) and must not re-enable/disable the key either.
func TestAccAliCloudBailianApiKey_authUnsetUpdate(t *testing.T) {
	resourceId := "alicloud_bailian_api_key.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianakauth%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianApiKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianApiKeyAuthUnsetCreate(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "auth_type", "Custom"),
					resource.TestCheckResourceAttr(resourceId, "access_ips.0", "10.0.0.0/8"),
					resource.TestCheckResourceAttr(resourceId, "allow_all_models", "false"),
					resource.TestCheckResourceAttr(resourceId, "accessible_models.0", "qwen-plus"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
				),
			},
			{
				// All auth fields intentionally omitted: the update must keep
				// the persisted Custom scope, not rewrite it to all-open.
				Config: testAccAliCloudBailianApiKeyAuthUnsetUpdate(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "auth_type", "Custom"),
					resource.TestCheckResourceAttr(resourceId, "access_ips.0", "10.0.0.0/8"),
					resource.TestCheckResourceAttr(resourceId, "allow_all_models", "false"),
					resource.TestCheckResourceAttr(resourceId, "accessible_models.0", "qwen-plus"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
					resource.TestCheckResourceAttrSet(resourceId, "api_key_value"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_key_value", "force_reset", "accessible_models"},
			},
		},
	})
}

func testAccAliCloudBailianApiKeyAuthUnsetCreate(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id      = alicloud_bailian_workspace.default.id
  description       = var.name
  auth_type         = "Custom"
  access_ips        = ["10.0.0.0/8"]
  allow_all_models  = false
  accessible_models = ["qwen-plus"]
}
`, testAccAliCloudBailianApiKeyDependence(name))
}

func testAccAliCloudBailianApiKeyAuthUnsetUpdate(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  description  = "%s-updated"
}
`, testAccAliCloudBailianApiKeyDependence(name), name)
}

// TestAccAliCloudBailianApiKey_workspaceIdOmitted guards the F-01 fix: when
// workspace_id is omitted the key is created in the default workspace. The
// attribute is Optional+Computed, so the effective workspace id echoed by
// GetApiKey is persisted in the state instead of diverging from the (null)
// configuration, which used to fail apply with "Provider produced inconsistent
// result after apply" and propose a destroy/recreate (implicitly rotating the
// key) on the next plan. Re-applying the same configuration and updating the
// description with workspace_id still omitted must keep the id and
// api_key_value unchanged.
func TestAccAliCloudBailianApiKey_workspaceIdOmitted(t *testing.T) {
	resourceId := "alicloud_bailian_api_key.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianakws%d", rand)

	var createdId, createdValue string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianApiKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianApiKeyWorkspaceIdOmitted(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					// workspace_id is computed from the echoed effective
					// workspace: the key belongs to the default workspace.
					resource.TestCheckResourceAttrSet(resourceId, "workspace_id"),
					resource.TestCheckResourceAttrSet(resourceId, "workspace_name"),
					resource.TestCheckResourceAttrSet(resourceId, "api_key_value"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						createdId = value
						return nil
					}),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						createdValue = value
						if value == "" {
							return fmt.Errorf("api_key_value is empty at create")
						}
						return nil
					}),
				),
			},
			{
				// Same configuration again: the plan must stay empty (no
				// replacement) and neither the id nor the api_key_value may
				// change, so the key is not implicitly rotated.
				Config: testAccAliCloudBailianApiKeyWorkspaceIdOmitted(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "workspace_id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != createdId {
							return fmt.Errorf("api key was replaced while workspace_id stayed omitted: id %s became %s", createdId, value)
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						if value != createdValue {
							return fmt.Errorf("api_key_value rotated while workspace_id stayed omitted")
						}
						return nil
					}),
				),
			},
			{
				// An update with workspace_id still omitted must not require
				// replacement either: only the description changes.
				Config: testAccAliCloudBailianApiKeyWorkspaceIdOmitted(name + "-updated"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", name+"-updated"),
					resource.TestCheckResourceAttrSet(resourceId, "workspace_id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != createdId {
							return fmt.Errorf("api key was replaced on a description update with workspace_id omitted: id %s became %s", createdId, value)
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						if value != createdValue {
							return fmt.Errorf("api_key_value rotated on a description update with workspace_id omitted")
						}
						return nil
					}),
				),
			},
		},
	})
}

func testAccAliCloudBailianApiKeyWorkspaceIdOmitted(name string) string {
	return fmt.Sprintf(`
resource "alicloud_bailian_api_key" "default" {
  description = "%s"
}
`, name)
}

// TestAccAliCloudBailianApiKey_disabledUpdate guards the F-03 fix: an update
// that keeps the key disabled while changing the description or auth must
// succeed — the service rejects UpdateApiKey on a disabled key
// (KEY_ALREADY_BLOCKED, 160012), so the update temporarily enables the key and
// re-disables it afterwards. The final state must stay disabled, and the
// api_key_value must not rotate (force_reset is never set).
func TestAccAliCloudBailianApiKey_disabledUpdate(t *testing.T) {
	resourceId := "alicloud_bailian_api_key.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianakdis%d", rand)

	var createdId, createdValue string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianApiKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianApiKeyDisabledUpdate(name, name, "10.0.0.0/8", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
					resource.TestCheckResourceAttr(resourceId, "access_ips.0", "10.0.0.0/8"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						createdId = value
						return nil
					}),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						createdValue = value
						if value == "" {
							return fmt.Errorf("api_key_value is empty at create")
						}
						return nil
					}),
				),
			},
			{
				// Disable the key (false→true migration).
				Config: testAccAliCloudBailianApiKeyDisabledUpdate(name, name, "10.0.0.0/8", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "disabled", "true"),
				),
			},
			{
				// F-03: keep disabled=true and change only the description. The
				// apply must succeed (temp enable → UpdateApiKey → re-disable)
				// and the key must stay disabled.
				Config: testAccAliCloudBailianApiKeyDisabledUpdate(name, name+"-updated", "10.0.0.0/8", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "access_ips.0", "10.0.0.0/8"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != createdId {
							return fmt.Errorf("api key was replaced on a disabled-key description update: id %s became %s", createdId, value)
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						if value != createdValue {
							return fmt.Errorf("api_key_value rotated on a disabled-key description update")
						}
						return nil
					}),
				),
			},
			{
				// F-03 again with an auth change: keep disabled=true and change
				// only the access_ips whitelist.
				Config: testAccAliCloudBailianApiKeyDisabledUpdate(name, name+"-updated", "192.168.0.0/16", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "disabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "access_ips.0", "192.168.0.0/16"),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-updated"),
					resource.TestCheckResourceAttrWith(resourceId, "api_key_value", func(value string) error {
						if value != createdValue {
							return fmt.Errorf("api_key_value rotated on a disabled-key auth update")
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_key_value", "force_reset"},
			},
		},
	})
}

func testAccAliCloudBailianApiKeyDisabledUpdate(name, description, accessIps string, disabled bool) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id      = alicloud_bailian_workspace.default.id
  description       = "%s"
  auth_type         = "Custom"
  access_ips        = ["%s"]
  allow_all_models  = false
  accessible_models = ["qwen-plus"]
  disabled          = %t
}
`, testAccAliCloudBailianApiKeyDependence(name), description, accessIps, disabled)
}

// TestAccAliCloudBailianApiKey_descriptionClearedOnRemoval guards the F-01
// description-clearing branch: removing the attribute from the configuration
// must converge in a single apply (the service clears it, the read-back maps
// the cleared value to null and the state matches the plan). The form
// counterpart — description = "" — is rejected at plan time by the
// bailianNoEmptyString validator because the read-back can never match it
// (bailianString maps the service's empty value to null), so this test also
// asserts the validator holds the line: an empty string must fail planning,
// not produce a permanently diverging apply.
func TestAccAliCloudBailianApiKey_descriptionClearedOnRemoval(t *testing.T) {
	resourceId := "alicloud_bailian_api_key.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailiandsc%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianApiKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianApiKeyDescription(name, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "description", name),
				),
			},
			{
				// Removing the attribute clears the description and converges.
				Config: testAccAliCloudBailianApiKeyDescription(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceId, "description"),
				),
			},
			{
				// An explicitly empty description is rejected at plan time with
				// an actionable error instead of silently diverging.
				Config:      testAccAliCloudBailianApiKeyDescriptionEmpty(name),
				ExpectError: regexp.MustCompile(`cannot be set to an empty string`),
			},
			{
				// The post-test destroy plans against the last step's
				// configuration, so a rejected plan like the one above must not
				// be the last step: finish on the valid removal configuration
				// (a no-op apply that re-asserts the converged state) and let
				// the destroy plan cleanly from there.
				Config: testAccAliCloudBailianApiKeyDescription(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceId, "description"),
				),
			},
		},
	})
}

func testAccAliCloudBailianApiKeyDescription(name string, withDescription bool) string {
	description := ""
	if withDescription {
		description = fmt.Sprintf("  description       = var.name\n")
	}
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id      = alicloud_bailian_workspace.default.id
%s  auth_type         = "Custom"
  access_ips        = ["10.0.0.0/8"]
  allow_all_models  = false
  accessible_models = ["qwen-plus"]
}
`, testAccAliCloudBailianApiKeyDependence(name), description)
}

func testAccAliCloudBailianApiKeyDescriptionEmpty(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_bailian_api_key" "default" {
  workspace_id      = alicloud_bailian_workspace.default.id
  description       = ""
  auth_type         = "Custom"
  access_ips        = ["10.0.0.0/8"]
  allow_all_models  = false
  accessible_models = ["qwen-plus"]
}
`, testAccAliCloudBailianApiKeyDependence(name))
}
