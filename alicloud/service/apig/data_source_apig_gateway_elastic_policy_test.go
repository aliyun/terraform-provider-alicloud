package apig_test

import (
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudApigGatewayElasticPolicyDataSource_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-elastic-ds-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccApigGatewayElasticPolicyDataSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.alicloud_apig_gateway_elastic_policy.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "elastic_enabled", "true"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "elastic_type", "CronHPA"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "time_policy_list.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "time_policy_list.0.units", "2"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "time_policy_list.0.start_time", "09:00"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "time_policy_list.0.end_time", "18:00"),
				),
			},
		},
	})
}

func testAccApigGatewayElasticPolicyDataSourceConfig(name string) string {
	policy := `
resource "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id      = alicloud_apig_gateway.default.id
  elastic_enabled = true
  elastic_type    = "CronHPA"

  time_policy_list {
    units      = 2
    start_time = "09:00"
    end_time   = "18:00"
  }
}

data "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id = alicloud_apig_gateway.default.id

  depends_on = [alicloud_apig_gateway_elastic_policy.default]
}
`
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
%s
`, name, policy)
}
