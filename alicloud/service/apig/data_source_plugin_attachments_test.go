package apig_test

import (
	"encoding/base64"
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const apigPluginAttachmentsDataSourceId = "data.alicloud_apig_plugin_attachments.default"

func TestAccAliCloudApigPluginAttachmentsDataSource(t *testing.T) {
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

	existConfig := testAccApigPluginAttachmentsDataSourceConfig(name, pluginConfig, "ids = [alicloud_apig_plugin_attachment.default.id]")
	filtersConfig := testAccApigPluginAttachmentsDataSourceConfig(name, pluginConfig, `ids = [alicloud_apig_plugin_attachment.default.id]
  plugin_id           = alicloud_apig_plugin.default.id
  gateway_id          = alicloud_apig_gateway.default.id
  environment_id      = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_type = "HttpApi"
  attach_resource_id  = alicloud_apig_http_api.default.id`)
	fakeIdsConfig := testAccApigPluginAttachmentsDataSourceConfig(name, pluginConfig, `ids = ["${alicloud_apig_plugin_attachment.default.id}_fake"]`)
	gatewayFilterConfig := testAccApigPluginAttachmentsDataSourceConfig(name, pluginConfig, `gateway_id = alicloud_apig_gateway.secondary.id`)
	emptyIdsConfig := testAccApigPluginAttachmentsDataSourceConfig(name, pluginConfig, `ids = []`)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPluginAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: existConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "attachments.#", "1"),
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "ids.0", "alicloud_apig_plugin_attachment.default", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "attachments.0.plugin_attachment_id", "alicloud_apig_plugin_attachment.default", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "attachments.0.plugin_id", "alicloud_apig_plugin.default", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "attachments.0.environment_id", "alicloud_apig_gateway.default", "environments.0.environment_id"),
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "attachments.0.attach_resource_type", "HttpApi"),
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "attachments.0.attach_resource_ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "attachments.0.attach_resource_ids.0", "alicloud_apig_http_api.default", "id"),
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "attachments.0.enable", "true"),
					resource.TestCheckResourceAttrSet(apigPluginAttachmentsDataSourceId, "attachments.0.plugin_class_name"),
					resource.TestCheckResourceAttrSet(apigPluginAttachmentsDataSourceId, "attachments.0.plugin_class_type"),
				),
			},
			{
				Config: filtersConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "attachments.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "attachments.0.plugin_attachment_id", "alicloud_apig_plugin_attachment.default", "id"),
				),
			},
			{
				// A same-scope second gateway with its own attachment proves the
				// server-side gateway_id filter returns only the requested
				// gateway's attachment instead of every attachment in the account.
				Config: gatewayFilterConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "attachments.#", "1"),
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "ids.0", "alicloud_apig_plugin_attachment.secondary", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "attachments.0.plugin_attachment_id", "alicloud_apig_plugin_attachment.secondary", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "attachments.0.plugin_id", "alicloud_apig_plugin.secondary", "id"),
					resource.TestCheckResourceAttrPair(apigPluginAttachmentsDataSourceId, "attachments.0.attach_resource_ids.0", "alicloud_apig_http_api.secondary", "id"),
				),
			},
			{
				Config: fakeIdsConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "attachments.#", "0"),
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "ids.#", "0"),
				),
			},
			{
				Config: emptyIdsConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "attachments.#", "0"),
					resource.TestCheckResourceAttr(apigPluginAttachmentsDataSourceId, "ids.#", "0"),
				),
			},
		},
	})
}

func testAccApigPluginAttachmentsDataSourceConfig(name, pluginConfig, dataSourceArguments string) string {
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

data "alicloud_apig_plugin_classes" "plugin_classes" {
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
  plugin_class_id = data.alicloud_apig_plugin_classes.plugin_classes.classes.0.id
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = var.name
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/tfacc"
}

resource "alicloud_apig_gateway" "secondary" {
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
  gateway_name = "${var.name}-secondary"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_plugin" "secondary" {
  gateway_id      = alicloud_apig_gateway.secondary.id
  plugin_class_id = data.alicloud_apig_plugin_classes.plugin_classes.classes.0.id
}

resource "alicloud_apig_http_api" "secondary" {
  http_api_name = "${var.name}-secondary"
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/tfacc-secondary"
}

resource "alicloud_apig_plugin_attachment" "secondary" {
  plugin_id            = alicloud_apig_plugin.secondary.id
  gateway_id           = alicloud_apig_gateway.secondary.id
  attach_resource_ids  = [alicloud_apig_http_api.secondary.id]
  attach_resource_type = "HttpApi"
  environment_id       = alicloud_apig_gateway.secondary.environments.0.environment_id
  enable               = true
}

resource "alicloud_apig_plugin_attachment" "default" {
  plugin_id            = alicloud_apig_plugin.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_ids  = [alicloud_apig_http_api.default.id]
  attach_resource_type = "HttpApi"
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  plugin_config        = "%s"
  enable               = true
}

data "alicloud_apig_plugin_attachments" "default" {
  %s
}
`, name, pluginConfig, dataSourceArguments)
}
