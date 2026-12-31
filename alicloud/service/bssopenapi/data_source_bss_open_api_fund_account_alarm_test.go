package bssopenapi_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccAliCloudBssOpenApiFundAccountAlarmDataSource_basic is the companion
// case of the data source entrypoint: it reads the alarm state of one explicit
// fund account without writing anything, so it can run beside complete0,
// which owns the write lifecycle of the same singleton alarm. The case asserts
// the identity of the read exactly, but not the alarm state itself: the
// account pool rotates the test between accounts whose fund accounts may
// already carry an alarm, and a data source in the config is read during the
// plan of the apply invocation, before any write of that invocation, so the
// alarm attributes only have a deterministic value on a no-change step that
// follows the write. complete0's final no-change step carries those exact
// alarm assertions for both entrypoints; this case adds the read coverage of
// the data source alone, resolved from the same real fund account.
func TestAccAliCloudBssOpenApiFundAccountAlarmDataSource_basic(t *testing.T) {
	fundAccountId := testAccBssOpenApiFundAccountAlarmRequireFundAccount(t)
	dataSourceId := "data.alicloud_bss_open_api_fund_account_alarm.default"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiFundAccountAlarmDataSourceConfig(fundAccountId),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("id"), knownvalue.StringExact(strconv.FormatInt(fundAccountId, 10))),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("fund_account_id"), knownvalue.Int64Exact(fundAccountId)),
				},
			},
		},
	})
}

func testAccBssOpenApiFundAccountAlarmDataSourceConfig(fundAccountId int64) string {
	return fmt.Sprintf(`
data "alicloud_bss_open_api_fund_account_alarm" "default" {
  fund_account_id = %d
}
`, fundAccountId)
}
