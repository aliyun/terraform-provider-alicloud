package sae_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudSAELoadBalancerNlbDataSource_basic(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.NLBSupportRegions)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tfaccds%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.NLBSupportRegions)
			acctest.PreCheckWithRegions(t, true, connectivity.SaeSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// The application does not exist, so the query must report the documented NotFound
				// instead of returning an empty or unrelated result.
				Config: `
data "alicloud_sae_load_balancer_nlb" "default" {
  app_id = "00000000-0000-0000-0000-000000000000"
}
`,
				ExpectError: regexp.MustCompile(`does not exist`),
			},
			{
				// The application exists but no NLB instance is bound to it yet, so the
				// documented result is an empty instance list, not an error.
				Config: AlicloudSAELoadBalancerNlbBasicDependence0(name) + `
data "alicloud_sae_load_balancer_nlb" "default" {
  app_id = alicloud_sae_application.default.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.#", "0"),
				),
			},
			{
				Config: AlicloudSAELoadBalancerNlbBasicDependence0(name) + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8080
        protocol    = "TCP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.#", "1"),
					resource.TestCheckResourceAttrPair(saeLoadBalancerNlbDataSourceId, "id", "alicloud_sae_application.default", "id"),
					resource.TestCheckResourceAttrPair(saeLoadBalancerNlbDataSourceId, "instances.0.nlb_id", "alicloud_nlb_load_balancer.default", "id"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbDataSourceId, "instances.0.dns_name"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbDataSourceId, "instances.0.created_by_sae"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "TCP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.port", "80"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.target_port", "8080"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
		},
	})
}
