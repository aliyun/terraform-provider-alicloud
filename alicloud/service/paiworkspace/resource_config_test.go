package paiworkspace_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiworkspace"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// These tests use the documented tempStoragePath key under CommonResourceConfig.
// Its value must be an OSS bucket URI, and PAI validates the URI format only,
// not bucket existence, so a static URI keeps the tests independent of the ACC
// account's OSS service.
const (
	paiWorkspaceConfigTestCategory = "CommonResourceConfig"
	paiWorkspaceConfigTestKey      = "tempStoragePath"
	paiWorkspaceConfigTestOSSHost  = "test.oss-cn-hangzhou.aliyuncs.com"
	paiWorkspaceConfigTestResource = "alicloud_pai_workspace_config.default"
)

// testAccCheckPaiWorkspaceConfigDestroy verifies every config created by the
// test is gone by re-reading it through the same GetConfig path Read relies on.
func testAccCheckPaiWorkspaceConfigDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_pai_workspace_config" {
			continue
		}
		object, err := paiworkspace.DescribeConfig(context.Background(), client, rs.Primary.ID, time.Minute)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				continue
			}
			return fmt.Errorf("checking alicloud_pai_workspace_config %s destroy: %s", rs.Primary.ID, err)
		}
		if object != nil {
			return fmt.Errorf("alicloud_pai_workspace_config %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func paiWorkspaceConfigTestValue(path string) string {
	return fmt.Sprintf("oss://%s/%s/", paiWorkspaceConfigTestOSSHost, path)
}

func paiWorkspaceConfigTestValueNoSlash(path string) string {
	return fmt.Sprintf("oss://%s/%s", paiWorkspaceConfigTestOSSHost, path)
}

// testAccPaiWorkspaceConfigWorkspace creates the workspace the config is scoped
// to. The config depends on an existing workspace and PAI has no workspace data
// source, so the workspace is created inline.
func testAccPaiWorkspaceConfigWorkspace(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_pai_workspace_workspace" "default" {
  workspace_name = "tf_testacc_config_%[1]d"
  description    = "workspace for the config resource"
  env_types      = ["prod"]
}
`, rand)
}

func testAccPaiWorkspaceConfigBasic(rand int, value string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = %[3]q
  config_value  = %[4]q
}
`, testAccPaiWorkspaceConfigWorkspace(rand), paiWorkspaceConfigTestCategory, paiWorkspaceConfigTestKey, value)
}

// TestAccAliCloudPaiWorkspaceConfig_basic covers Create, Read, Update of
// config_value and Import on the Framework resource.
func TestAccAliCloudPaiWorkspaceConfig_basic(t *testing.T) {
	r := tfacctest.RandIntRange(100000, 999999)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspaceConfigBasic(r, paiWorkspaceConfigTestValue("test")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(paiWorkspaceConfigTestResource, "id"),
					resource.TestMatchResourceAttr(paiWorkspaceConfigTestResource, "id", regexp.MustCompile(`^[^:]+:[^:]+:[^:]+$`)),
					resource.TestCheckResourceAttrSet(paiWorkspaceConfigTestResource, "workspace_id"),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "category_name", paiWorkspaceConfigTestCategory),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "config_key", paiWorkspaceConfigTestKey),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "config_value", paiWorkspaceConfigTestValue("test")),
					resource.TestCheckResourceAttrSet(paiWorkspaceConfigTestResource, "gmt_create_time"),
					resource.TestCheckResourceAttrSet(paiWorkspaceConfigTestResource, "gmt_modified_time"),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Update config_value; the identity fields are ForceNew.
				Config: testAccPaiWorkspaceConfigBasic(r, paiWorkspaceConfigTestValue("updated")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "config_value", paiWorkspaceConfigTestValue("updated")),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "category_name", paiWorkspaceConfigTestCategory),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "config_key", paiWorkspaceConfigTestKey),
					resource.TestCheckResourceAttrSet(paiWorkspaceConfigTestResource, "gmt_modified_time"),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The service must store the value verbatim when it has no
				// trailing slash; a normalization here would be a permanent diff.
				Config: testAccPaiWorkspaceConfigBasic(r, paiWorkspaceConfigTestValueNoSlash("plain")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "config_value", paiWorkspaceConfigTestValueNoSlash("plain")),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccPaiWorkspaceConfigComplete(rand int, labels string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = %[3]q
  config_value  = %[4]q
%[5]s
}
`, testAccPaiWorkspaceConfigWorkspace(rand), paiWorkspaceConfigTestCategory, paiWorkspaceConfigTestKey, paiWorkspaceConfigTestValue("test"), labels)
}

func paiWorkspaceConfigTestLabels(kind string) string {
	switch kind {
	case "two":
		// The system. prefixed key is a regular user label: PAI stores and
		// returns it like any other key.
		return `
  labels = [
    {
      key   = "env"
      value = "prod"
    },
    {
      key   = "system.team"
      value = "tf"
    },
  ]
`
	case "three":
		// Reordered (system.team before env) plus one appended label: PAI does
		// not honor a client-requested label order, so the reorder must be a
		// no-op while the new member is added.
		return `
  labels = [
    {
      key   = "system.team"
      value = "tf"
    },
    {
      key   = "env"
      value = "prod"
    },
    {
      key   = "owner"
      value = "qa"
    },
  ]
`
	case "changed":
		return `
  labels = [
    {
      key   = "system.team"
      value = "tf"
    },
    {
      key   = "env"
      value = "prod"
    },
    {
      key   = "owner"
      value = "release"
    },
  ]
`
	case "empty":
		return `
  labels = []
`
	}
	return ""
}

// TestAccAliCloudPaiWorkspaceConfig_complete covers the labels collection with
// all configurable attributes: create with labels, add a label while reordering
// the existing ones, change a label value, omit the attribute to keep labels,
// and Import. A configured set that drops a label is rejected when applied.
func TestAccAliCloudPaiWorkspaceConfig_complete(t *testing.T) {
	r := tfacctest.RandIntRange(100000, 999999)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspaceConfigComplete(r, paiWorkspaceConfigTestLabels("two")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "labels.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(paiWorkspaceConfigTestResource, "labels.*", map[string]string{
						"key":   "env",
						"value": "prod",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(paiWorkspaceConfigTestResource, "labels.*", map[string]string{
						"key":   "system.team",
						"value": "tf",
					}),
					resource.TestCheckResourceAttrSet(paiWorkspaceConfigTestResource, "gmt_modified_time"),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPaiWorkspaceConfigComplete(r, paiWorkspaceConfigTestLabels("three")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "labels.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(paiWorkspaceConfigTestResource, "labels.*", map[string]string{
						"key":   "env",
						"value": "prod",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(paiWorkspaceConfigTestResource, "labels.*", map[string]string{
						"key":   "system.team",
						"value": "tf",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(paiWorkspaceConfigTestResource, "labels.*", map[string]string{
						"key":   "owner",
						"value": "qa",
					}),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Change one label value; the set keeps three members.
				Config: testAccPaiWorkspaceConfigComplete(r, paiWorkspaceConfigTestLabels("changed")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "labels.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(paiWorkspaceConfigTestResource, "labels.*", map[string]string{
						"key":   "owner",
						"value": "release",
					}),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Omitting the attribute keeps the current labels; this step must
				// converge without an update.
				Config: testAccPaiWorkspaceConfigComplete(r, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "labels.#", "3"),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// UpdateConfig merges labels and cannot remove one; a list that
				// drops a current label is rejected when the update applies.
				Config:      testAccPaiWorkspaceConfigComplete(r, paiWorkspaceConfigTestLabels("two")),
				ExpectError: regexp.MustCompile(`(?i)cannot be removed`),
			},
			{
				// Clearing all labels is rejected for the same reason.
				Config:      testAccPaiWorkspaceConfigComplete(r, paiWorkspaceConfigTestLabels("empty")),
				ExpectError: regexp.MustCompile(`(?i)cannot be removed`),
			},
		},
	})
}

func testAccPaiWorkspaceConfigWithTimeouts(rand int, value string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = %[3]q
  config_value  = %[4]q

  timeouts {
    create = "10m"
    read   = "8m"
    update = "9m"
    delete = "7m"
  }
}
`, testAccPaiWorkspaceConfigWorkspace(rand), paiWorkspaceConfigTestCategory, paiWorkspaceConfigTestKey, value)
}

// TestAccAliCloudPaiWorkspaceConfig_noop verifies that re-applying an unchanged
// configuration produces an empty plan and that a configured timeouts block
// survives create, import, refresh and the following plan.
func TestAccAliCloudPaiWorkspaceConfig_noop(t *testing.T) {
	r := tfacctest.RandIntRange(100000, 999999)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspaceConfigWithTimeouts(r, paiWorkspaceConfigTestValue("test")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "config_value", paiWorkspaceConfigTestValue("test")),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "timeouts.create", "10m"),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "timeouts.read", "8m"),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "timeouts.update", "9m"),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "timeouts.delete", "7m"),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccPaiWorkspaceConfigWithTimeouts(r, paiWorkspaceConfigTestValue("test")),
				PlanOnly: true,
			},
		},
	})
}

// TestAccAliCloudPaiWorkspaceConfig_managedSystemLabel covers E-01: PAI adds
// system.categoryName itself and UpdateConfig rejects a request that carries
// both CategoryName and a system.categoryName label (verified live on
// 2026-12-20 with code 200500008), so configuring that key is rejected at plan
// time with an actionable diagnostic instead of reaching the API.
func TestAccAliCloudPaiWorkspaceConfig_managedSystemLabel(t *testing.T) {
	r := tfacctest.RandIntRange(100000, 999999)
	config := fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = %[3]q
  config_value  = %[4]q

  labels = [
    {
      key   = "system.categoryName"
      value = "tf-custom-category"
    },
    {
      key   = "env"
      value = "prod"
    },
  ]
}
`, testAccPaiWorkspaceConfigWorkspace(r), paiWorkspaceConfigTestCategory, paiWorkspaceConfigTestKey, paiWorkspaceConfigTestValue("test"))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config:      config,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?i)system\.categoryName`),
			},
		},
	})
}

// TestAccAliCloudPaiWorkspaceConfig_secondCategory covers E-02: a configuration
// in a second supported category must keep exactly the configured labels after
// the service-injected labels are read back, without a perpetual diff. The
// predefinedTags value follows the documented CommonTagConfig JSON array form.
func TestAccAliCloudPaiWorkspaceConfig_secondCategory(t *testing.T) {
	r := tfacctest.RandIntRange(100000, 999999)
	const (
		category = "CommonTagConfig"
		key      = "predefinedTags"
		value    = `[{"Type":"Tag","Key":"scene","Value":"{\"Products\":\"DLC,DSW,EAS\",\"Values\":\"train,eval,infer\",\"ValueFlexible\":false,\"Description\":\"select scene\"}"}]`
	)
	config := func() string {
		return fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = %[3]q
  config_value  = %[4]q

  labels = [
    {
      key   = "env"
      value = "prod"
    },
  ]
}
`, testAccPaiWorkspaceConfigWorkspace(r), category, key, value)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: config(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "category_name", category),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "config_key", key),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "config_value", value),
					resource.TestCheckResourceAttr(paiWorkspaceConfigTestResource, "labels.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(paiWorkspaceConfigTestResource, "labels.*", map[string]string{
						"key":   "env",
						"value": "prod",
					}),
				),
			},
			{
				ResourceName:      paiWorkspaceConfigTestResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   config(),
				PlanOnly: true,
			},
		},
	})
}

func testAccPaiWorkspaceConfigMissingRequired(rand int) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = %[3]q
}
`, testAccPaiWorkspaceConfigWorkspace(rand), paiWorkspaceConfigTestCategory, paiWorkspaceConfigTestKey)
}

// TestAccAliCloudPaiWorkspaceConfig_missingRequired verifies that omitting the
// Required config_value argument is rejected by schema validation before any
// API call.
func TestAccAliCloudPaiWorkspaceConfig_missingRequired(t *testing.T) {
	r := tfacctest.RandIntRange(100000, 999999)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccPaiWorkspaceConfigMissingRequired(r),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?i)config_value`),
			},
		},
	})
}

func testAccPaiWorkspaceConfigInvalidKey(rand int) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = "bad:key"
  config_value  = %[3]q
}
`, testAccPaiWorkspaceConfigWorkspace(rand), paiWorkspaceConfigTestCategory, paiWorkspaceConfigTestValue("test"))
}

func testAccPaiWorkspaceConfigNullLabelValue(rand int) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = %[3]q
  config_value  = %[4]q

  labels = [
    {
      key   = "owner"
      value = null
    },
  ]
}
`, testAccPaiWorkspaceConfigWorkspace(rand), paiWorkspaceConfigTestCategory, paiWorkspaceConfigTestKey, paiWorkspaceConfigTestValue("test"))
}

func testAccPaiWorkspaceConfigDuplicateLabelKey(rand int) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = %[2]q
  config_key    = %[3]q
  config_value  = %[4]q

  labels = [
    {
      key   = "dup"
      value = "a"
    },
    {
      key   = "dup"
      value = "b"
    },
  ]
}
`, testAccPaiWorkspaceConfigWorkspace(rand), paiWorkspaceConfigTestCategory, paiWorkspaceConfigTestKey, paiWorkspaceConfigTestValue("test"))
}

// TestAccAliCloudPaiWorkspaceConfig_invalidInput verifies identity and label
// validation happens at plan time, before any API call.
func TestAccAliCloudPaiWorkspaceConfig_invalidInput(t *testing.T) {
	r := tfacctest.RandIntRange(100000, 999999)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccPaiWorkspaceConfigInvalidKey(r),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?i)config_key|must not contain`),
			},
			{
				Config:      testAccPaiWorkspaceConfigNullLabelValue(r),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?i)invalid label`),
			},
			{
				Config:      testAccPaiWorkspaceConfigDuplicateLabelKey(r),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?i)duplicate label`),
			},
		},
	})
}
