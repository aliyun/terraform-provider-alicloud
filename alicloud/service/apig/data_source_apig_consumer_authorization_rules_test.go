package apig_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// TestAccAliCloudApigConsumerAuthorizationRule_dataSource is the companion
// coverage of data_source_apig_consumer_authorization_rules.go: the AccTest
// that reads the alicloud_apig_consumer_authorization_rules data source lives
// next to the data source file, like the other APIG data sources in this
// package. The case was moved here from
// resource_apig_consumer_authorization_rule_test.go preserving its package,
// name and assertions; the consumer fixture, the dependence block, the destroy
// check and the rule resource configs stay in the resource test file.

func TestAccAliCloudApigConsumerAuthorizationRule_dataSource(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	acctest.PreCheck(t)

	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-auth-rule-ds-%d", rand)
	consumerId := testAccApigConsumerAuthorizationRuleCreateConsumer(t, fmt.Sprintf("%sconsumer", name))
	t.Cleanup(func() {
		testAccApigConsumerAuthorizationRuleDeleteConsumer(t, consumerId)
	})

	// The output_file filter writes into a per-test scratch directory
	// instead of a shared /tmp path, so parallel or repeated runs cannot
	// collide and nothing is left behind (271065976).
	outputFile := filepath.Join(t.TempDir(), "consumer_authorization_rules.json")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerAuthorizationRuleResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerAuthorizationRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerAuthorizationRuleDataSourceConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerAuthorizationRuleResourceId, "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.default", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.default", "names.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_consumer_authorization_rules.default", "rules.0.id", apigConsumerAuthorizationRuleResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_consumer_authorization_rules.default", "rules.0.resource_id", "alicloud_apig_route.default", "route_id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.default", "rules.0.resource_type", "HttpApiRoute"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.default", "rules.0.api_name", fmt.Sprintf("%sapi", name)),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.default", "rules.0.expire_mode", "LongTerm"),
				),
			},
			{
				Config: testAccApigConsumerAuthorizationRuleDataSourceFilteredConfig(name, consumerId, outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.filtered", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.filtered", "rules.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_consumer_authorization_rules.filtered", "rules.0.id", apigConsumerAuthorizationRuleResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_consumer_authorization_rules.filtered", "rules.0.resource_id", "alicloud_apig_route.default", "route_id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.filtered", "rules.0.api_name", fmt.Sprintf("%sapi", name)),
					testAccCheckApigConsumerAuthorizationRulesOutputFile(outputFile),
				),
			},
			{
				Config: testAccApigConsumerAuthorizationRuleDataSourceEmptyConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.empty", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.empty", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_consumer_authorization_rules.empty", "names.#", "0"),
				),
			},
		},
	})
}

func testAccApigConsumerAuthorizationRuleDataSourceConfig(name, consumerId string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = "%s"
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_route.default.route_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"
}

data "alicloud_apig_consumer_authorization_rules" "default" {
  consumer_id = alicloud_apig_consumer_authorization_rule.default.consumer_id
  ids         = [alicloud_apig_consumer_authorization_rule.default.id]
}
`, testAccApigConsumerAuthorizationRuleDependence(name), consumerId)
}

// testAccApigConsumerAuthorizationRuleDataSourceFilteredConfig combines the
// api_name_like, name_regex and output_file filters with the ids filter. The
// output file lives in the per-test scratch directory chosen by the caller,
// not in a shared /tmp path.
func testAccApigConsumerAuthorizationRuleDataSourceFilteredConfig(name, consumerId, outputFile string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = "%s"
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_route.default.route_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"
}

data "alicloud_apig_consumer_authorization_rules" "filtered" {
  consumer_id   = "%s"
  api_name_like = "api"
  name_regex    = "^%sapi$"
  ids           = [alicloud_apig_consumer_authorization_rule.default.id]
  output_file   = "%s"
}
`, testAccApigConsumerAuthorizationRuleDependence(name), consumerId, consumerId, name, outputFile)
}

// testAccCheckApigConsumerAuthorizationRulesOutputFile asserts the data
// source actually wrote the filtered result to the output file.
func testAccCheckApigConsumerAuthorizationRulesOutputFile(outputFile string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		info, err := os.Stat(outputFile)
		if err != nil {
			return fmt.Errorf("output file %s: %s", outputFile, err)
		}
		if info.Size() == 0 {
			return fmt.Errorf("output file %s is empty", outputFile)
		}
		return nil
	}
}

// testAccApigConsumerAuthorizationRuleDataSourceEmptyConfig requests an id
// that does not exist: the result set must be empty instead of erroring.
func testAccApigConsumerAuthorizationRuleDataSourceEmptyConfig(name, consumerId string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = "%s"
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_route.default.route_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"
}

data "alicloud_apig_consumer_authorization_rules" "empty" {
  consumer_id = "%s"
  ids         = ["${alicloud_apig_consumer_authorization_rule.default.id}-fake"]
}
`, testAccApigConsumerAuthorizationRuleDependence(name), consumerId, consumerId)
}
