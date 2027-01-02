package apig_test

import (
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudApigGatewayFeatures_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-gateway-features-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccApigGatewayFeaturesConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.alicloud_apig_gateway_features.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "names.0", "enable-gzip"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "features.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "features.0.name", "enable-gzip"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "features.0.value", "true"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "features.0.read_only", "false"),
					resource.TestCheckResourceAttrSet("data.alicloud_apig_gateway_features.default", "features.0.display_name"),
					resource.TestCheckResourceAttrSet("data.alicloud_apig_gateway_features.default", "features.0.value_type"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.by_ids", "features.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.by_ids", "features.0.name", "enable-gzip"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.none", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.none", "features.#", "0"),
				),
			},
		},
	})
}

func testAccApigGatewayFeaturesConfig(name string) string {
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

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "API"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }

  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_apig_gateway_feature" "default" {
  gateway_id   = alicloud_apig_gateway.default.id
  feature_name = "enable-gzip"
  value        = "true"
}

data "alicloud_apig_gateway_features" "default" {
  gateway_id = alicloud_apig_gateway.default.id
  name_regex = "^enable-gzip$"

  depends_on = [alicloud_apig_gateway_feature.default]
}

data "alicloud_apig_gateway_features" "by_ids" {
  gateway_id = alicloud_apig_gateway.default.id
  ids        = ["enable-gzip"]

  depends_on = [alicloud_apig_gateway_feature.default]
}

data "alicloud_apig_gateway_features" "none" {
  gateway_id = alicloud_apig_gateway.default.id
  name_regex = "^no-such-gateway-feature$"

  depends_on = [alicloud_apig_gateway_feature.default]
}
`, name)
}
