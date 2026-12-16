package cen_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// The CEN transit router service is opened once per account and cannot be closed once it is
// opened, so this test does not restore a pre-test baseline: an account that had not opened the
// service ends the run with it opened, which is the state every other CEN transit router test
// needs and the only stable state the service has.
var cenTransitRouterServiceAccountId string

func TestAccAlicloudCenTransitRouterService_basic(t *testing.T) {
	resourceId := "alicloud_cen_transit_router_service.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			// PreCheck runs before any Terraform command, so the shared provider has not been
			// configured yet and Meta() is nil; configure it from the environment once so the
			// account ID can be resolved for the state checks.
			if acctest.Provider.Meta() == nil {
				raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{})
				if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
					t.Fatalf("configuring the provider for the account ID read: %v", diagnostics)
				}
			}
			client := acctest.Provider.Meta().(*connectivity.AliyunClient)
			accountId, err := client.AccountId()
			if err != nil {
				t.Fatalf("resolving the account ID: %v", err)
			}
			cenTransitRouterServiceAccountId = accountId
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCenTransitRouterServiceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCenTransitRouterServiceBasic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenTransitRouterServiceId(resourceId),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// The service is also queried through the existing data source after a successful
			// configuration step; with the service opened it must report status Opened.
			{
				Config: testAccCenTransitRouterServiceWithDataSource(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenTransitRouterServiceId(resourceId),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("data.alicloud_cen_transit_router_service.open", tfjsonpath.New("status"), knownvalue.StringExact("Opened")),
				},
			},
			// Import after the data source step: the imported state is rebuilt from the live
			// service, so enabled must round-trip through Read with the updated configuration.
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// timeouts is the only mutable argument: changing it reaches Update, which must read
			// the live service instead of persisting the Computed enabled as an unknown value.
			{
				Config: testAccCenTransitRouterServiceWithCreateTimeout("10m"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenTransitRouterServiceId(resourceId),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			// Import after the timeouts change: only the id survives the import and the rest of
			// the state is rebuilt from the live service; the timeouts block is configuration,
			// not remote state, so it is excluded from the import verification.
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			// Removing timeouts must also reach Update and restore the default create budget,
			// covering the removal transition of the only mutable argument.
			{
				Config: testAccCenTransitRouterServiceBasic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenTransitRouterServiceId(resourceId),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// testAccCheckCenTransitRouterServiceId verifies the resource ID is the account ID. It reads the
// captured account ID when the check runs, because the steps are built before PreCheck resolves it.
func testAccCheckCenTransitRouterServiceId(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}
		if rs.Primary.Attributes["id"] != cenTransitRouterServiceAccountId {
			return fmt.Errorf("the resource %s has ID %q, but the account ID is %q", resourceName, rs.Primary.Attributes["id"], cenTransitRouterServiceAccountId)
		}
		return nil
	}
}

// testAccCheckCenTransitRouterServiceDestroy verifies the documented destroy behavior: deleting
// the resource only removes it from the state, and the account-level service stays opened.
func testAccCheckCenTransitRouterServiceDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cen_transit_router_service" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		request := map[string]interface{}{
			"ClientToken": helper.BuildClientToken("CheckTransitRouterService"),
		}
		response, err := client.RpcPost("Cbn", "2017-09-12", "CheckTransitRouterService", nil, request, true)
		if err != nil {
			return fmt.Errorf("checking destroy of %s %s: %w", rs.Type, rs.Primary.ID, err)
		}
		// The published contract reports Enabled as a string ("true") while the
		// SDK surface may return a bool; both forms mean the service stays opened.
		enabled := false
		switch v := response["Enabled"].(type) {
		case bool:
			enabled = v
		case string:
			enabled, _ = strconv.ParseBool(v)
		}
		if !enabled {
			return fmt.Errorf("the CEN transit router service was closed after destroying %s %s, but destroy must only remove the resource from the state", rs.Type, rs.Primary.ID)
		}
	}
	return nil
}

func testAccCenTransitRouterServiceBasic() string {
	return fmt.Sprintf(`
resource "alicloud_cen_transit_router_service" "default" {
}
`)
}

func testAccCenTransitRouterServiceWithDataSource() string {
	return fmt.Sprintf(`
resource "alicloud_cen_transit_router_service" "default" {
}

data "alicloud_cen_transit_router_service" "open" {
  enable = "On"
}
`)
}

func testAccCenTransitRouterServiceWithCreateTimeout(create string) string {
	return fmt.Sprintf(`
resource "alicloud_cen_transit_router_service" "default" {
  timeouts {
    create = %q
  }
}
`, create)
}
