package polardb_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// TestAccAliCloudPolarDBCrossCloud_basic covers the minimal non-timeout
// configuration of the proxy invocation resource: the initial create captures
// the invocation snapshot, the unchanged step verifies the Read no-op keeps the
// snapshot stable, invalid proxy_info values are rejected at plan time
// (including JSON null), adding and changing only timeouts.create after a
// basic creation stays an in-place update that keeps id/proxy_data/request_id
// unchanged and converges, and changing proxy_info replaces the resource and
// re-executes the proxy with a new invocation snapshot. The resource manages no
// backend object, so there is no CheckDestroy.
func TestAccAliCloudPolarDBCrossCloud_basic(t *testing.T) {
	resourceId := "alicloud_polardb_cross_cloud.default"
	basicProxyInfo := `{"Action":"DescribeDBClusters"}`
	replacementProxyInfo := `{"Action":"DescribeDBClusters","RegionId":"cn-hangzhou"}`
	var initialId, initialProxyData, initialRequestId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			// basic: minimal configuration without timeouts.
			{
				Config: crossCloudProxyConfig(basicProxyInfo, ""),
				Check: resource.ComposeTestCheckFunc(
					crossCloudCaptureAttr(resourceId, "id", &initialId),
					crossCloudCaptureAttr(resourceId, "proxy_data", &initialProxyData),
					crossCloudCaptureAttr(resourceId, "request_id", &initialRequestId),
					resource.TestCheckResourceAttr(resourceId, "proxy_info", basicProxyInfo),
				),
			},
			// unchanged: Read is a no-op, the snapshot must not drift.
			{
				Config: crossCloudProxyConfig(basicProxyInfo, ""),
				Check: resource.ComposeTestCheckFunc(
					crossCloudExpectAttrValue(resourceId, "id", &initialId),
					crossCloudExpectAttrValue(resourceId, "proxy_data", &initialProxyData),
					crossCloudExpectAttrValue(resourceId, "request_id", &initialRequestId),
				),
			},
			// a proxy_info that is not a JSON object is rejected at plan time.
			// These steps stay before the later valid steps: the post-test
			// destroy replans the last step's config, and an invalid proxy_info
			// would fail that plan.
			{
				Config:      crossCloudProxyRawConfig("not-a-json-object"),
				ExpectError: regexp.MustCompile(`Invalid proxy_info`),
			},
			// JSON null is not a JSON object and must also fail at plan time.
			{
				Config:      crossCloudProxyRawConfig("null"),
				ExpectError: regexp.MustCompile(`Invalid proxy_info`),
			},
			// complete: adding only timeouts.create is the in-place update path;
			// it must keep id and the create-time snapshot intact and converge.
			{
				Config: crossCloudProxyConfig(basicProxyInfo, `  timeouts {
    create = "10m"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "10m"),
					crossCloudExpectAttrValue(resourceId, "id", &initialId),
					crossCloudExpectAttrValue(resourceId, "proxy_data", &initialProxyData),
					crossCloudExpectAttrValue(resourceId, "request_id", &initialRequestId),
				),
			},
			// changing only timeouts.create again stays in place and keeps the
			// create-time snapshot.
			{
				Config: crossCloudProxyConfig(basicProxyInfo, `  timeouts {
    create = "15m"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "15m"),
					crossCloudExpectAttrValue(resourceId, "id", &initialId),
					crossCloudExpectAttrValue(resourceId, "proxy_data", &initialProxyData),
					crossCloudExpectAttrValue(resourceId, "request_id", &initialRequestId),
				),
			},
			// a real proxy_info value change requires replacement: the plan
			// action is replace, the hash id changes and a new request id
			// proves the proxy was invoked again.
			{
				Config: crossCloudProxyConfig(replacementProxyInfo, `  timeouts {
    create = "15m"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "proxy_info", replacementProxyInfo),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "15m"),
					crossCloudExpectChangedAttr(resourceId, "id", &initialId),
					crossCloudExpectChangedAttr(resourceId, "request_id", &initialRequestId),
					resource.TestCheckResourceAttrSet(resourceId, "proxy_data"),
				),
			},
		},
	})
}

// TestAccAliCloudPolarDBCrossCloud_complete covers the complete configuration
// with the optional operation timeouts block from the first step. A
// timeouts-only change is an in-place update that must keep id and the
// create-time snapshot intact and converge.
func TestAccAliCloudPolarDBCrossCloud_complete(t *testing.T) {
	resourceId := "alicloud_polardb_cross_cloud.default"
	proxyInfo := `{"Action":"DescribeDBClusters"}`
	var initialId, initialProxyData, initialRequestId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			// complete: create with the timeouts block configured.
			{
				Config: crossCloudProxyConfig(proxyInfo, `  timeouts {
    create = "10m"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "10m"),
					crossCloudCaptureAttr(resourceId, "id", &initialId),
					crossCloudCaptureAttr(resourceId, "proxy_data", &initialProxyData),
					crossCloudCaptureAttr(resourceId, "request_id", &initialRequestId),
				),
			},
			// changing only timeouts.create stays in place and keeps the snapshot.
			{
				Config: crossCloudProxyConfig(proxyInfo, `  timeouts {
    create = "20m"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "20m"),
					crossCloudExpectAttrValue(resourceId, "id", &initialId),
					crossCloudExpectAttrValue(resourceId, "proxy_data", &initialProxyData),
					crossCloudExpectAttrValue(resourceId, "request_id", &initialRequestId),
				),
			},
		},
	})
}

func crossCloudProxyConfig(proxyInfo, extra string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_cross_cloud" "default" {
  proxy_info = jsonencode(%s)
%s}
`, proxyInfo, extra)
}

func crossCloudProxyRawConfig(proxyInfo string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_cross_cloud" "default" {
  proxy_info = %q
}
`, proxyInfo)
}

func crossCloudCaptureAttr(resourceId, key string, target *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		value, err := crossCloudStateAttr(state, resourceId, key)
		if err != nil {
			return err
		}
		if value == "" {
			return fmt.Errorf("%s attribute %q is empty", resourceId, key)
		}
		*target = value
		return nil
	}
}

// crossCloudExpectAttrValue compares the attribute against the captured value
// at check time; the captured value is not known when the TestCase is built.
func crossCloudExpectAttrValue(resourceId, key string, want *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		got, err := crossCloudStateAttr(state, resourceId, key)
		if err != nil {
			return err
		}
		if got != *want {
			return fmt.Errorf("%s attribute %q = %q, want %q", resourceId, key, got, *want)
		}
		return nil
	}
}

func crossCloudExpectChangedAttr(resourceId, key string, previous *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		got, err := crossCloudStateAttr(state, resourceId, key)
		if err != nil {
			return err
		}
		if got == "" {
			return fmt.Errorf("%s attribute %q is empty", resourceId, key)
		}
		if got == *previous {
			return fmt.Errorf("%s attribute %q = %q, expected a new value after replacement", resourceId, key, got)
		}
		return nil
	}
}

func crossCloudStateAttr(state *terraform.State, resourceId, key string) (string, error) {
	rs, ok := state.RootModule().Resources[resourceId]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", resourceId)
	}
	if rs.Primary == nil {
		return "", fmt.Errorf("resource %s has no primary instance", resourceId)
	}
	value, ok := rs.Primary.Attributes[key]
	if !ok {
		return "", fmt.Errorf("%s attribute %q not found in state", resourceId, key)
	}
	return value, nil
}
