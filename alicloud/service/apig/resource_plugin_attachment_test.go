package apig_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	apigPluginAttachmentResourceId         = "alicloud_apig_plugin_attachment.default"
	apigPluginAttachmentDefaultsResourceId = "alicloud_apig_plugin_attachment.defaults"
)

// TestAccAliCloudApigPluginAttachment_basic covers the create, update, import
// and read-back lifecycles of a plugin attachment. The first step configures
// every writable attribute, so it also serves as the complete case: the second
// HTTP API created below varies attach_resource_ids in place, an explicit empty
// plugin_config clears the remote configuration, and the last step removes the
// optional plugin_config and enable attributes to prove that the stored
// server-side values are kept instead of being cleared.
func TestAccAliCloudApigPluginAttachment_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	pluginConfig := base64.StdEncoding.EncodeToString([]byte(`timeout: 5000
endpoint: /graphql
domain: api.github.com
gql: |
  query {
    repository(owner: "alibaba", name: "higress") {
      name
    }
  }
`))
	updatedPluginConfig := base64.StdEncoding.EncodeToString([]byte(`timeout: 3000
endpoint: /graphql
domain: api.github.com
gql: |
  query {
    repository(owner: "alibaba", name: "higress") {
      name
      description
    }
  }
`))
	resetPluginConfig := base64.StdEncoding.EncodeToString([]byte(`timeout: 4000
endpoint: /graphql
domain: api.github.com
gql: |
  query {
    repository(owner: "alibaba", name: "higress") {
      name
    }
  }
`))
	plaintextConfigValue := "timeout: 2000\nendpoint: /graphql\ndomain: api.github.com\ngql: |\n  query {\n    repository(owner: \"alibaba\", name: \"higress\") {\n      name\n    }\n  }\n"
	plaintextConfig := testAccApigHCLString(plaintextConfigValue)
	plaintextConfigEncoded := base64.StdEncoding.EncodeToString([]byte(plaintextConfigValue))
	updatedPlaintextConfigValue := "timeout: 2500\nendpoint: /graphql\ndomain: api.github.com\ngql: |\n  query {\n    repository(owner: \"alibaba\", name: \"higress\") {\n      name\n      description\n    }\n  }\n"
	updatedPlaintextConfig := testAccApigHCLString(updatedPlaintextConfigValue)
	updatedPlaintextConfigEncoded := base64.StdEncoding.EncodeToString([]byte(updatedPlaintextConfigValue))
	var defaultAttachmentId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPluginAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config = "%s"
  enable        = true`, pluginConfig)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigPluginAttachmentResourceId, "id"),
					captureApigPluginAttachmentId(&defaultAttachmentId),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "plugin_id", "alicloud_apig_plugin.default", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "gateway_id", "alicloud_apig_gateway.default", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "environment_id", "alicloud_apig_gateway.default", "environments.0.environment_id"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_type", "HttpApi"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "attach_resource_ids.0", "alicloud_apig_http_api.default", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "attach_resource_id", "alicloud_apig_http_api.default", "id"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_names.#", "1"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", pluginConfig),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_class_info.#", "1"),
					resource.TestCheckResourceAttrSet(apigPluginAttachmentResourceId, "plugin_class_info.0.name"),
					resource.TestCheckResourceAttrSet(apigPluginAttachmentResourceId, "plugin_class_info.0.type"),
					// The defaults attachment omits plugin_config and enable, so apply
					// succeeds only when the planned unknown values settle to known
					// state values before they are persisted.
					resource.TestCheckResourceAttrSet(apigPluginAttachmentDefaultsResourceId, "id"),
					resource.TestCheckResourceAttrSet(apigPluginAttachmentDefaultsResourceId, "enable"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentDefaultsResourceId, "attach_resource_ids.0", "alicloud_apig_http_api.defaults", "id"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      apigPluginAttachmentDefaultsResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config = "%s"
  enable        = false`, updatedPluginConfig)),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", updatedPluginConfig),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_ids.#", "1"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicit empty plugin_config clears the remote configuration;
				// the import after the step proves the empty value round-trips
				// without a diff.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", `plugin_config = ""
  enable        = false`),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", ""),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.secondary.id", fmt.Sprintf(`plugin_config = "%s"
  enable        = false`, updatedPluginConfig)),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "attach_resource_ids.0", "alicloud_apig_http_api.secondary", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "attach_resource_id", "alicloud_apig_http_api.secondary", "id"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_names.#", "1"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The list accepts several targets of the same type; the
				// returned order is not asserted because the API owns it.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id, alicloud_apig_http_api.secondary.id", fmt.Sprintf(`plugin_config = "%s"
  enable        = false`, updatedPluginConfig)),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_ids.#", "2"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_names.#", "2"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the optional attributes keeps the values stored on the
				// server: plugin_config stays at the last configured value and
				// enable keeps the value the read-back reports.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.secondary.id", ""),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", updatedPluginConfig),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing optional attributes keeps the stored values; a later
				// in-place update of another attribute while they stay omitted
				// must not clear or rewrite them.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", ""),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "attach_resource_ids.0", "alicloud_apig_http_api.default", "id"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", updatedPluginConfig),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Setting the optional attributes explicitly again after the
				// omitted-attribute update closes the set A -> remove -> update
				// other attribute -> set B cycle.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config = "%s"
  enable        = true`, resetPluginConfig)),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", resetPluginConfig),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "attach_resource_ids.0", "alicloud_apig_http_api.default", "id"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// plugin_config_plaintext carries the configuration in plain
				// text: the provider base64-encodes it for the API, the
				// read-back encoded value is stored in plugin_config and the
				// plain text value is kept in the state without being masked.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config_plaintext = "%s"
  enable        = true`, plaintextConfig)),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config_plaintext", plaintextConfigValue),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", plaintextConfigEncoded),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// plugin_config_plaintext is a write-only input: the API
				// reports the encoded configuration only, so the imported
				// state cannot carry the plain text value.
				ImportStateVerifyIgnore: []string{"plugin_config_plaintext"},
			},
			{
				// Updating the plain text rewrites the encoded configuration in
				// place and the plain text diff stays readable.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config_plaintext = "%s"
  enable        = true`, updatedPlaintextConfig)),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config_plaintext", updatedPlaintextConfigValue),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", updatedPlaintextConfigEncoded),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:            apigPluginAttachmentResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"plugin_config_plaintext"},
			},
			{
				// Removing plugin_config_plaintext keeps the stored
				// configuration: the encoded value stays in plugin_config and
				// the plain text input leaves the state.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", `enable        = true`),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckNoResourceAttr(apigPluginAttachmentResourceId, "plugin_config_plaintext"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", updatedPlaintextConfigEncoded),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicit empty plain text clears the remote configuration
				// like an explicit empty plugin_config does.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", `plugin_config_plaintext = ""
  enable        = true`),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config_plaintext", ""),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", ""),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:            apigPluginAttachmentResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"plugin_config_plaintext"},
			},
			{
				// plugin_config and plugin_config_plaintext are mutually
				// exclusive and rejected at plan time.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config = "%s"
  plugin_config_plaintext = "%s"
  enable        = true`, resetPluginConfig, plaintextConfig)),
				ExpectError: regexp.MustCompile(`(?s)cannot be configured together.*plugin_config.*plugin_config_plaintext`),
			},
			{
				// Back to the base64-only configuration so the following steps
				// keep their original baseline.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config = "%s"
  enable        = true`, resetPluginConfig)),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckNoResourceAttr(apigPluginAttachmentResourceId, "plugin_config_plaintext"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", resetPluginConfig),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Custom operation timeouts are planned, applied and stored in
				// the state without disturbing the attachment attributes.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config = "%s"
  enable        = true`, resetPluginConfig), `
  timeouts {
    create = "10m"
  }`),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&defaultAttachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", resetPluginConfig),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "timeouts.create", "10m"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The timeouts block is local operation configuration, not part
				// of the API attachment response; the imported state therefore
				// cannot carry it and this step ignores only that block.
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func TestAccAliCloudApigPluginAttachment_plaintextCreate(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	plaintextConfigValue := "timeout: 2000\nendpoint: /graphql"
	plaintextConfig := testAccApigHCLString(plaintextConfigValue)
	plaintextConfigEncoded := base64.StdEncoding.EncodeToString([]byte(plaintextConfigValue))
	updatedPlaintextConfigValue := "timeout: 2500\nendpoint: /graphql"
	updatedPlaintextConfig := testAccApigHCLString(updatedPlaintextConfigValue)
	updatedPlaintextConfigEncoded := base64.StdEncoding.EncodeToString([]byte(updatedPlaintextConfigValue))
	var attachmentId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPluginAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config_plaintext = "%s"
  enable        = true`, plaintextConfig)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigPluginAttachmentResourceId, "id"),
					captureApigPluginAttachmentId(&attachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config_plaintext", plaintextConfigValue),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", plaintextConfigEncoded),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:            apigPluginAttachmentResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"plugin_config_plaintext"},
				ImportStateCheck:        testAccCheckApigPluginAttachmentPlaintextImportState(plaintextConfigEncoded),
			},
			{
				// Pinning plugin_config through ignore_changes keeps the stored
				// value in the plan while plugin_config_plaintext changes, so the
				// plan refuses the conflicting resolved configuration before any
				// write.
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config_plaintext = "%s"
  enable        = true`, updatedPlaintextConfig), `
  lifecycle {
    ignore_changes = [plugin_config]
  }`),
				ExpectError: regexp.MustCompile(`(?s)resolve\s+to\s+different\s+configuration\s+values`),
			},
			{
				Config: testAccApigPluginAttachmentConfig(name, "alicloud_apig_http_api.default.id", fmt.Sprintf(`plugin_config_plaintext = "%s"
  enable        = true`, updatedPlaintextConfig)),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&attachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config_plaintext", updatedPlaintextConfigValue),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "plugin_config", updatedPlaintextConfigEncoded),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:            apigPluginAttachmentResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"plugin_config_plaintext"},
				ImportStateCheck:        testAccCheckApigPluginAttachmentPlaintextImportState(updatedPlaintextConfigEncoded),
			},
		},
	})
}

func testAccCheckApigPluginAttachmentPlaintextImportState(expectedConfig string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected one imported state, got %d", len(states))
		}
		if got := states[0].Attributes["plugin_config"]; got != expectedConfig {
			return fmt.Errorf("imported plugin_config does not match the expected encoded configuration")
		}
		if got := states[0].Attributes["plugin_config_plaintext"]; got != "" {
			return fmt.Errorf("imported state must not carry plugin_config_plaintext")
		}
		return nil
	}
}

func captureApigPluginAttachmentId(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigPluginAttachmentResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigPluginAttachmentResourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty id", apigPluginAttachmentResourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func checkApigPluginAttachmentIdUnchanged(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigPluginAttachmentResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigPluginAttachmentResourceId)
		}
		if *target == "" {
			return fmt.Errorf("attachment id was not captured by an earlier step")
		}
		if rs.Primary.ID != *target {
			return fmt.Errorf("attachment id changed from %s to %s during an in-place update", *target, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckApigPluginAttachmentDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	service := apig.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_plugin_attachment" {
			continue
		}
		object, err := service.DescribeApigPluginAttachment(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing APIG plugin attachment %s failed: %s", rs.Primary.ID, err)
		}
		if object != nil {
			return fmt.Errorf("APIG plugin attachment %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccApigPluginAttachmentConfig(name, attachResourceId, optionalArguments string, extras ...string) string {
	extra := ""
	if len(extras) > 0 {
		extra = extras[0]
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_apig_plugin_classes" "default" {
  name_regex = "DeGraphQL"
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = var.name
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_plugin" "default" {
  gateway_id      = alicloud_apig_gateway.default.id
  plugin_class_id = data.alicloud_apig_plugin_classes.default.classes.0.id
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = var.name
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/tfacc"
}

resource "alicloud_apig_http_api" "secondary" {
  http_api_name = "%s-secondary"
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/tfacc-secondary"
}

resource "alicloud_apig_http_api" "defaults" {
  http_api_name = "%s-defaults"
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/tfacc-defaults"
}

resource "alicloud_apig_plugin_attachment" "default" {
  plugin_id            = alicloud_apig_plugin.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_ids  = [%s]
  attach_resource_type = "HttpApi"
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  %s%s
}

resource "alicloud_apig_plugin_attachment" "defaults" {
  plugin_id            = alicloud_apig_plugin.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_ids  = [alicloud_apig_http_api.defaults.id]
  attach_resource_type = "HttpApi"
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
}
`, name, name, name, attachResourceId, optionalArguments, extra)
}

// TestAccAliCloudApigPluginAttachment_gateway attaches the plugin to the
// gateway itself: an attachment that omits enable is created disabled, the
// enable toggle converges in place, every successful step survives import and
// an attach_resource_type outside the CreatePluginAttachment value set is
// rejected at plan time.
func TestAccAliCloudApigPluginAttachment_gateway(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	var attachmentId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPluginAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPluginAttachmentGatewayConfig(name, "Gateway", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigPluginAttachmentResourceId, "id"),
					captureApigPluginAttachmentId(&attachmentId),
					checkApigPluginAttachmentEnvironmentNotReported(),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_type", "Gateway"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "attach_resource_ids.0", "alicloud_apig_gateway.default", "id"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// GetPluginAttachment does not report the environment of a
				// Gateway attachment, so the imported state cannot carry it.
				ImportStateVerifyIgnore: []string{"environment_id"},
			},
			{
				// `Domain` is a policy attachment value, not a plugin attachment
				// value: the plan must reject it and list the five valid values.
				// The rejected plan is never applied, so the following steps keep
				// the created attachment; the last step stays a valid one so the
				// teardown plan passes validation.
				Config:      testAccApigPluginAttachmentGatewayConfig(name, "Domain", "enable = false"),
				ExpectError: regexp.MustCompile(`(?s)Attribute attach_resource_type value must be one of:.*"HttpApi".*"Operation".*"GatewayRoute".*"Gateway".*"GatewayDomain".*got: "Domain"`),
			},
			{
				Config: testAccApigPluginAttachmentGatewayConfig(name, "Gateway", "enable = true"),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&attachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_type", "Gateway"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:            apigPluginAttachmentResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"environment_id"},
			},
			{
				Config: testAccApigPluginAttachmentGatewayConfig(name, "Gateway", "enable = false"),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&attachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_type", "Gateway"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
				),
			},
			{
				ResourceName:            apigPluginAttachmentResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"environment_id"},
			},
		},
	})
}

func checkApigPluginAttachmentEnvironmentNotReported() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigPluginAttachmentResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigPluginAttachmentResourceId)
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		object, err := apig.NewService(client).DescribeApigPluginAttachment(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("describing plugin attachment %s: %s", rs.Primary.ID, err)
		}
		if envId, _ := object["environmentId"].(string); envId != "" {
			return fmt.Errorf("GetPluginAttachment reported an environment for attachment %s", rs.Primary.ID)
		}
		if envInfo, ok := object["environmentInfo"].(map[string]interface{}); ok {
			if envId, _ := envInfo["environmentId"].(string); envId != "" {
				return fmt.Errorf("GetPluginAttachment reported an environment for attachment %s", rs.Primary.ID)
			}
		}
		return nil
	}
}

func testAccApigHCLString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	return value
}

func testAccApigPluginAttachmentGatewayConfig(name, attachResourceType, optionalArguments string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_apig_plugin_classes" "default" {
  name_regex = "DeGraphQL"
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = var.name
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_plugin" "default" {
  gateway_id      = alicloud_apig_gateway.default.id
  plugin_class_id = data.alicloud_apig_plugin_classes.default.classes.0.id
}

resource "alicloud_apig_plugin_attachment" "default" {
  plugin_id            = alicloud_apig_plugin.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_ids  = [alicloud_apig_gateway.default.id]
  attach_resource_type = "%s"
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  %s
}
`, name, attachResourceType, optionalArguments)
}

// TestAccAliCloudApigPluginAttachment_gatewayDomain attaches the plugin to a
// gateway domain bound to a route: the enable toggle converges in place, every
// successful step survives import and the destroy leg removes the attachment
// together with the route and domain it was attached to.
func TestAccAliCloudApigPluginAttachment_gatewayDomain(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	var attachmentId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPluginAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPluginAttachmentGatewayDomainConfig(name, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigPluginAttachmentResourceId, "id"),
					captureApigPluginAttachmentId(&attachmentId),
					checkApigPluginAttachmentEnvironmentNotReported(),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_type", "GatewayDomain"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentResourceId, "attach_resource_ids.0", "alicloud_apig_domain.default", "id"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
				),
			},
			{
				ResourceName:      apigPluginAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// GetPluginAttachment does not report the environment of a
				// GatewayDomain attachment, so the imported state cannot carry it.
				ImportStateVerifyIgnore: []string{"environment_id"},
			},
			{
				Config: testAccApigPluginAttachmentGatewayDomainConfig(name, "enable = true"),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&attachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_type", "GatewayDomain"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "true"),
				),
			},
			{
				ResourceName:            apigPluginAttachmentResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"environment_id"},
			},
			{
				Config: testAccApigPluginAttachmentGatewayDomainConfig(name, "enable = false"),
				Check: resource.ComposeTestCheckFunc(
					checkApigPluginAttachmentIdUnchanged(&attachmentId),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "attach_resource_type", "GatewayDomain"),
					resource.TestCheckResourceAttr(apigPluginAttachmentResourceId, "enable", "false"),
				),
			},
			{
				ResourceName:            apigPluginAttachmentResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"environment_id"},
			},
		},
	})
}

func testAccApigPluginAttachmentGatewayDomainConfig(name, optionalArguments string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_apig_plugin_classes" "default" {
  name_regex = "DeGraphQL"
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = var.name
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_plugin" "default" {
  gateway_id      = alicloud_apig_gateway.default.id
  plugin_class_id = data.alicloud_apig_plugin_classes.default.classes.0.id
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = var.name
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/tfacc"
}

resource "alicloud_apig_domain" "default" {
  domain_name  = format("%%s.example.com", var.name)
  gateway_type = "API"
  protocol     = "HTTP"
  force_https  = false
}

resource "alicloud_apig_route" "default" {
  backend {
    scene = "Mock"
  }
  description = "plugin attachment gateway domain"
  route_name  = var.name
  http_api_id = alicloud_apig_http_api.default.id
  environment_info {
    environment_id = alicloud_apig_gateway.default.environments.0.environment_id
  }
  match {
    path {
      type  = "Prefix"
      value = "/tfacc"
    }
    methods         = ["GET"]
    ignore_uri_case = false
  }
  domain_ids = [alicloud_apig_domain.default.id]
}

resource "alicloud_apig_plugin_attachment" "default" {
  plugin_id            = alicloud_apig_plugin.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_ids  = [alicloud_apig_domain.default.id]
  attach_resource_type = "GatewayDomain"
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  depends_on           = [alicloud_apig_route.default]
  %s
}
`, name, optionalArguments)
}
