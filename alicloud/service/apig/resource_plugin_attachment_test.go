package apig_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"regexp"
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

// TestAccAliCloudApigPluginAttachment_existingLLMApi exercises attachment
// identity with an installed CORS plugin and a dedicated, unbound test API.
// Only the disabled attachment is managed by this test.
func TestAccAliCloudApigPluginAttachment_existingLLMApi(t *testing.T) {
	input := func(key, prefix string) string {
		t.Helper()
		key = "ALICLOUD_APIG_TEST_" + key
		value := os.Getenv(key)
		if value == "" {
			t.Skipf("Set %s for the existing LLM API fixture", key)
		}
		if !regexp.MustCompile("^" + prefix + "[a-zA-Z0-9-]+$").MatchString(value) {
			t.Fatalf("Invalid ID for %s", key)
		}
		return value
	}
	gateway := input("GATEWAY_ID", "gw-")
	env := input("ENVIRONMENT_ID", "env-")
	plugin := input("CORS_PLUGIN_ID", "pl-")
	api := input("LLM_API_ID", "api-")
	const addr = apigPluginAttachmentResourceId
	const list = apigPluginAttachmentsDataSourceId
	lookup := fmt.Sprintf(`
data "alicloud_apig_plugin_attachments" "default" {
  gateway_id         = "%s"
  plugin_id          = "%s"
  attach_resource_id = "%s"
}
`, gateway, plugin, api)
	configValue := func(age int) string {
		return base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf(`{"allow_origins":["https://example.invalid"],"allow_methods":["POST"],"allow_headers":["Content-Type"],"allow_credentials":false,"max_age":%d}`, age)))
	}
	config := func(age int) string {
		return fmt.Sprintf(`
resource "alicloud_apig_plugin_attachment" "default" {
  gateway_id           = "%s"
  environment_id       = "%s"
  plugin_id            = "%s"
  attach_resource_type = "LLMApi"
  attach_resource_ids  = ["%s"]
  enable               = false
  plugin_config        = "%s"
}

data "alicloud_apig_plugin_attachments" "default" {
  ids        = [alicloud_apig_plugin_attachment.default.id]
  depends_on = [alicloud_apig_plugin_attachment.default]
}
`, gateway, env, plugin, api, configValue(age))
	}
	var id string
	check := func(age int, identity resource.TestCheckFunc) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			identity,
			resource.TestCheckResourceAttr(addr, "plugin_config", configValue(age)),
			resource.TestCheckResourceAttr(addr, "gateway_id", gateway),
			resource.TestCheckResourceAttr(addr, "environment_id", env),
			resource.TestCheckResourceAttr(addr, "plugin_id", plugin),
			resource.TestCheckResourceAttr(addr, "attach_resource_type", "LLMApi"),
			resource.TestCheckResourceAttr(addr, "attach_resource_ids.#", "1"),
			resource.TestCheckResourceAttr(addr, "attach_resource_ids.0", api),
			resource.TestCheckResourceAttr(addr, "enable", "false"),
			resource.TestCheckResourceAttr(list, "attachments.#", "1"),
			resource.TestCheckResourceAttrPair(list, "attachments.0.plugin_attachment_id", addr, "id"),
			resource.TestCheckResourceAttr(list, "attachments.0.attach_resource_ids.0", api),
			resource.TestCheckResourceAttr(list, "attachments.0.plugin_id", plugin),
			resource.TestCheckResourceAttr(list, "attachments.0.enable", "false"),
		)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPluginAttachmentDestroy,
		Steps: []resource.TestStep{
			{Config: lookup, Check: resource.TestCheckResourceAttr(list, "attachments.#", "0")},
			{Config: config(600), Check: check(600, captureApigPluginAttachmentId(&id))},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{Config: config(900), Check: check(900, checkApigPluginAttachmentIdUnchanged(&id))},
			{Config: config(900), PlanOnly: true},
		},
	})
}
