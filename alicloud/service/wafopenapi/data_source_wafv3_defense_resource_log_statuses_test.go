package wafopenapi_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccAliCloudWafv3DefenseResourceLogStatuses_datasource0 verifies that the
// data source returns the requested object with its real switch, omits a
// requested object the service does not return instead of inventing one, and
// answers an empty list when nothing matches.
func TestAccAliCloudWafv3DefenseResourceLogStatuses_datasource0(t *testing.T) {
	dataSourceId := "data.alicloud_wafv3_defense_resource_log_statuses.default"
	instanceId, resourceName, _ := testAccWafv3DefenseResourceLogStatusObject(t)
	missing := "tfacc-wafv3-log-status-missing.example.com"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccWafv3DefenseResourceLogStatusesDataSourcesConfig(instanceId, []string{resourceName, missing}),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("statuses"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("statuses").AtSliceIndex(0).AtMapKey("resource"), knownvalue.StringExact(resourceName)),
				},
			},
			{
				Config: testAccWafv3DefenseResourceLogStatusesDataSourcesConfig(instanceId, []string{missing}),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("statuses"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func testAccWafv3DefenseResourceLogStatusesDataSourcesConfig(instanceId string, resources []string) string {
	quoted := make([]string, 0, len(resources))
	for _, name := range resources {
		quoted = append(quoted, fmt.Sprintf("%q", name))
	}
	return fmt.Sprintf(`
data "alicloud_wafv3_defense_resource_log_statuses" "default" {
  instance_id = %q
  resources   = [%s]
}
`, instanceId, strings.Join(quoted, ", "))
}
