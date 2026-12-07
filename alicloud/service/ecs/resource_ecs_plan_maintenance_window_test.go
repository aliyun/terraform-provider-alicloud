package ecs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	providerframework "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/framework"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	planMaintenanceWindowResourceId                 = "alicloud_ecs_plan_maintenance_window.default"
	planMaintenanceWindowsResourceGroupDataSourceId = "data.alicloud_ecs_plan_maintenance_windows.by_name"
)

func init() {
	resource.AddTestSweepers("alicloud_ecs_plan_maintenance_window",
		&resource.Sweeper{
			Name: "alicloud_ecs_plan_maintenance_window",
			F:    testSweepEcsPlanMaintenanceWindow,
		})
}

// testSweepEcsPlanMaintenanceWindow removes the plan maintenance windows left
// behind by failed or interrupted acceptance runs. DescribePlanMaintenanceWindows
// has no not-found error code, so an empty list simply ends the sweep.
func testSweepEcsPlanMaintenanceWindow(region string) error {
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	windows, err := ecs.NewService(client).ListPlanMaintenanceWindows(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("listing plan maintenance windows failed: %s", err)
	}
	for _, window := range windows {
		swept := false
		for _, prefix := range prefixes {
			if strings.HasPrefix(fmt.Sprint(window["PlanWindowName"]), prefix) {
				swept = true
				break
			}
		}
		if !swept {
			continue
		}
		windowId, _ := window["PlanWindowId"].(string)
		request := map[string]interface{}{
			"PlanWindowId": windowId,
			"RegionId":     client.RegionId,
		}
		action := "DeletePlanMaintenanceWindow"
		if _, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true); err != nil {
			return fmt.Errorf("deleting plan maintenance window %s failed: %s", windowId, err)
		}
	}
	return nil
}

func planMaintenanceWindowTestRegion() string {
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	return region
}

// TestAccAliCloudECSPlanMaintenanceWindow_basic covers the minimal legal config
// (scope=All, optional attributes omitted) and the server default for the
// optional+computed minimum interval, then the toggle of enable.
func TestAccAliCloudECSPlanMaintenanceWindow_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmw%d", planMaintenanceWindowTestRegion(), rand)
	var windowId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPlanMaintenanceWindowConfigBasic(name),
				Check: resource.ComposeTestCheckFunc(
					capturePlanMaintenanceWindowId(&windowId),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowResourceId, "id", planMaintenanceWindowResourceId, "plan_window_id"),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowResourceId, "plan_window_id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "plan_window_name", name),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "enable", "true"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "support_maintenance_action", "Redeploy"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.period_unit", "Daily"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.#", "1"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.0.start_time", "01:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.0.end_time", "03:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "All"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "1"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "tags.#"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "resource_group_id"),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowResourceId, "create_time"),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowResourceId, "modified_time"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPlanMaintenanceWindowConfigBasicDisabled(name),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "enable", "false"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "All"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudECSPlanMaintenanceWindow_complete covers the full legal config
// (scope=Tag with tags, Weekly period with two ranges, explicit min interval on
// Reboot) and in-place updates of min interval and tags. It then changes the
// action and time period, removes the explicit interval to verify the default,
// and changes the target scope from Tag to All while keeping the window identity.
// The last step is the same-version evidence that DescribePlanMaintenanceWindows
// reflects a ModifyPlanMaintenanceWindow TargetResource change on the same window.
func TestAccAliCloudECSPlanMaintenanceWindow_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwcmp%d", planMaintenanceWindowTestRegion(), rand)
	var windowId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPlanMaintenanceWindowConfigComplete(name),
				Check: resource.ComposeTestCheckFunc(
					capturePlanMaintenanceWindowId(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "enable", "true"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "support_maintenance_action", "Reboot"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.period_unit", "Weekly"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.#", "2"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.0.start_time", "Monday,01:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.1.start_time", "Monday,04:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "Tag"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "tags.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowResourceId, "tags.*", map[string]string{
						"key":   "Environment",
						"value": "Production",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowResourceId, "tags.*", map[string]string{
						"key":   "Team",
						"value": "Platform",
					}),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "48"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "timeouts.create", "10m"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "timeouts.read", "2m"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "timeouts.update", "10m"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "timeouts.delete", "10m"),
				),
			},
			{
				ResourceName:            planMaintenanceWindowResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccPlanMaintenanceWindowConfigCompleteUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "plan_window_name", name+"-upd"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "12"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "timeouts.read", "2m"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "timeouts.update", "10m"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "tags.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowResourceId, "tags.*", map[string]string{
						"key":   "Team",
						"value": "CoreInfra",
					}),
				),
			},
			{
				ResourceName:            planMaintenanceWindowResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccPlanMaintenanceWindowConfigCompleteActionPeriodDefaults(name),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "support_maintenance_action", "Redeploy"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.period_unit", "Daily"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.#", "1"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.0.start_time", "02:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "time_period.0.range_list.0.end_time", "05:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowResourceId, "tags.*", map[string]string{
						"key":   "Team",
						"value": "CoreInfra",
					}),
				),
			},
			{
				ResourceName:            planMaintenanceWindowResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccPlanMaintenanceWindowConfigCompleteScopeAll(name),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "All"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "1"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "tags.#"),
				),
			},
			{
				ResourceName:            planMaintenanceWindowResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// TestAccAliCloudECSPlanMaintenanceWindow_complete_resourceGroup covers the
// ResourceGroup target type, which no other scenario exercises.
func TestAccAliCloudECSPlanMaintenanceWindow_complete_resourceGroup(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwrg%d", planMaintenanceWindowTestRegion(), rand)
	var windowId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPlanMaintenanceWindowConfigResourceGroup(name, "first"),
				Check: resource.ComposeTestCheckFunc(
					capturePlanMaintenanceWindowId(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "ResourceGroup"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.first", "id"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "tags.#"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "12"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.plan_window_id", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.scope", "ResourceGroup"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.resource_group_id", "alicloud_resource_manager_resource_group.first", "id"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Change the resource group the window targets, in place.
				Config: testAccPlanMaintenanceWindowConfigResourceGroup(name, "second"),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "ResourceGroup"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.second", "id"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.plan_window_id", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.scope", "ResourceGroup"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.resource_group_id", "alicloud_resource_manager_resource_group.second", "id"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPlanMaintenanceWindowConfigResourceGroupScopeAll(name),
				Check: resource.ComposeTestCheckFunc(
					checkPlanMaintenanceWindowIdStable(&windowId),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "scope", "All"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowResourceId, "resource_group_id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowResourceId, "min_maintenance_interval", "12"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.plan_window_id", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.scope", "All"),
					resource.TestCheckNoResourceAttr(planMaintenanceWindowsResourceGroupDataSourceId, "windows.0.resource_group_id"),
				),
			},
			{
				ResourceName:      planMaintenanceWindowResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudECSPlanMaintenanceWindow_invalidTargets covers the plan-time
// rejections for illegal target/action combinations. These never reach the API.
func TestAccAliCloudECSPlanMaintenanceWindow_invalidTargets(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwinv%d", planMaintenanceWindowTestRegion(), rand)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidAllWithTags(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "All", tags must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTargetFields(name, "scope = \"All\"\n  tags  = []"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "All", tags must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTargetFields(name, "scope = \"All\"\n  resource_group_id = \"\""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "All", resource_group_id must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTargetFields(name, "scope = \"ResourceGroup\"\n  resource_group_id = \"rg-unused\"\n  tags = []"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "ResourceGroup", tags must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTargetFields(name, "scope = \"ResourceGroup\"\n  resource_group_id = \"\""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "ResourceGroup", resource_group_id is required`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTagMissingTags(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "Tag", tags must contain at least one`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTagWithRG(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "Tag", resource_group_id must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidRGWithTags(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`When scope is "ResourceGroup", tags must not be set`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidPerformanceInterval(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`min_maintenance_interval is only supported when support_maintenance_action`),
			},
			{
				Config:      testAccPlanMaintenanceWindowConfigInvalidTargetFields(name, "scope = \"All\"\n  timeouts {\n    create = \"not-a-duration\"\n  }"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Invalid Attribute Value Time Duration`),
			},
		},
	})
}

// TestAccAliCloudECSPlanMaintenanceWindow_identity proves that a collection-backed
// Read returns the requested window and not another one: two windows coexist in
// the same scope, each resource and the name-filtered data source point at the
// correct one, and after one is destroyed the other still resolves while the
// destroyed one reports NotFound.
func TestAccAliCloudECSPlanMaintenanceWindow_identity(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	base := fmt.Sprintf("tf-testAcc%secsplanmwid%d", planMaintenanceWindowTestRegion(), rand)
	nameA := base + "a"
	nameB := base + "b"
	var idA, idB string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPlanMaintenanceWindowConfigTwoWindows(nameA, nameB),
				Check: resource.ComposeTestCheckFunc(
					capturePlanMaintenanceWindowIdOf("alicloud_ecs_plan_maintenance_window.a", &idA),
					capturePlanMaintenanceWindowIdOf("alicloud_ecs_plan_maintenance_window.b", &idB),
					func(*terraform.State) error {
						if idA == "" || idB == "" {
							return fmt.Errorf("expected two distinct window ids, got %q and %q", idA, idB)
						}
						if idA == idB {
							return fmt.Errorf("expected distinct window ids, both are %q", idA)
						}
						return nil
					},
					resource.TestCheckResourceAttr("alicloud_ecs_plan_maintenance_window.a", "plan_window_name", nameA),
					resource.TestCheckResourceAttr("alicloud_ecs_plan_maintenance_window.b", "plan_window_name", nameB),
					// The name-filtered data source must return only B, not the coexisting A.
					resource.TestCheckResourceAttr("data.alicloud_ecs_plan_maintenance_windows.by_name", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_ecs_plan_maintenance_windows.by_name", "ids.0", "alicloud_ecs_plan_maintenance_window.b", "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_ecs_plan_maintenance_windows.by_name", "windows.0.plan_window_id", "alicloud_ecs_plan_maintenance_window.b", "id"),
					resource.TestCheckResourceAttr("data.alicloud_ecs_plan_maintenance_windows.by_name", "windows.0.plan_window_name", nameB),
				),
			},
			{
				ResourceName:      "alicloud_ecs_plan_maintenance_window.a",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "alicloud_ecs_plan_maintenance_window.b",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Remove A from configuration; A is destroyed while B remains.
				Config: testAccPlanMaintenanceWindowConfigOneWindow(nameB),
				Check: func(*terraform.State) error {
					client := acctest.Provider.Meta().(*connectivity.AliyunClient)
					service := ecs.NewService(client)
					if _, err := service.DescribePlanMaintenanceWindow(context.Background(), idA); err == nil {
						return fmt.Errorf("expected window %s to be not found after destroy, but it still exists", idA)
					} else if !errs.NotFoundError(err) {
						return fmt.Errorf("expected NotFound for destroyed window %s, got: %s", idA, err)
					}
					object, err := service.DescribePlanMaintenanceWindow(context.Background(), idB)
					if err != nil {
						return fmt.Errorf("expected surviving window %s to still exist, got: %s", idB, err)
					}
					if got := fmt.Sprint(object["PlanWindowName"]); got != nameB {
						return fmt.Errorf("surviving window %s has name %q, expected %q", idB, got, nameB)
					}
					return nil
				},
			},
		},
	})
}

type planMaintenanceWindowProtocolProvider struct {
	fwprovider.Provider
	client *connectivity.AliyunClient
}

func (p *planMaintenanceWindowProtocolProvider) Metadata(_ context.Context, _ fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *planMaintenanceWindowProtocolProvider) Configure(_ context.Context, _ fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *planMaintenanceWindowProtocolProvider) Resources(context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{ecs.NewPlanMaintenanceWindowResource}
}

func (p *planMaintenanceWindowProtocolProvider) DataSources(context.Context) []func() fwdatasource.DataSource {
	return nil
}

func planMaintenanceWindowProtocolDynamic(t *testing.T, objectType tftypes.Object, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(objectType, value)
	if err != nil {
		t.Fatalf("encoding protocol value: %s", err)
	}
	return &dynamic
}

func TestUnitAliCloudEcsPlanMaintenanceWindowResponseDecoding(t *testing.T) {
	tests := []struct {
		name        string
		enable      interface{}
		minInterval interface{}
		wantEnable  bool
		wantMin     int64
		wantError   string
	}{
		{name: "json number and string bool", enable: "true", minInterval: json.Number("12"), wantEnable: true, wantMin: 12},
		{name: "string number and bool", enable: false, minInterval: "24", wantEnable: false, wantMin: 24},
		{name: "whole float", enable: true, minInterval: float64(36), wantEnable: true, wantMin: 36},
		{name: "integer", enable: false, minInterval: int(48), wantEnable: false, wantMin: 48},
		{name: "fractional number", enable: true, minInterval: 1.5, wantError: "MinMaintenanceInterval is float64 (1.5) instead of a whole number"},
		{name: "malformed bool", enable: "not-a-bool", minInterval: 1, wantError: "Enable is string (not-a-bool) instead of a boolean"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			item := planMaintenanceWindowItemFixture("pw-decode", "decode")
			item["Enable"] = tc.enable
			item["MinMaintenanceInterval"] = tc.minInterval
			item["SupportMaintenanceAction"] = "Reboot"
			calls := 0
			patches := patchRpcPostPlanMaintenanceWindowsPages(map[string]map[string]interface{}{
				"": {
					"PlanMaintenanceWindowList": []interface{}{item},
					"NextToken":                 "",
				},
			}, &calls)
			defer patches.Reset()

			resourceImpl := ecs.NewPlanMaintenanceWindowResource()
			configurable, ok := resourceImpl.(fwresource.ResourceWithConfigure)
			if !ok {
				t.Fatalf("resource does not support Configure")
			}
			var configureResponse fwresource.ConfigureResponse
			configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newPlanMaintenanceWindowTestClient()}, &configureResponse)
			if configureResponse.Diagnostics.HasError() {
				t.Fatalf("Configure diagnostics: %+v", configureResponse.Diagnostics)
			}

			var schemaResponse fwresource.SchemaResponse
			resourceImpl.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
			if schemaResponse.Diagnostics.HasError() {
				t.Fatalf("Schema diagnostics: %+v", schemaResponse.Diagnostics)
			}
			objectType, ok := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			if !ok {
				t.Fatalf("unexpected resource schema type %T", schemaResponse.Schema.Type().TerraformType(context.Background()))
			}
			raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
			for name, attributeType := range objectType.AttributeTypes {
				raw[name] = tftypes.NewValue(attributeType, nil)
			}
			raw["id"] = tftypes.NewValue(tftypes.String, "pw-decode")
			state := tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, raw)}
			response := &fwresource.ReadResponse{State: state}
			resourceImpl.Read(context.Background(), fwresource.ReadRequest{State: state}, response)

			if tc.wantError != "" {
				found := false
				for _, diagnostic := range response.Diagnostics.Errors() {
					if strings.Contains(diagnostic.Detail(), tc.wantError) {
						found = true
					}
				}
				if !found {
					t.Fatalf("expected malformed-value diagnostic %q, got: %+v", tc.wantError, response.Diagnostics)
				}
				return
			}
			if response.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics: %+v", response.Diagnostics)
			}
			var enable types.Bool
			var minInterval types.Int64
			diagnostics := response.State.GetAttribute(context.Background(), path.Root("enable"), &enable)
			diagnostics.Append(response.State.GetAttribute(context.Background(), path.Root("min_maintenance_interval"), &minInterval)...)
			if diagnostics.HasError() {
				t.Fatalf("decoding enable/min: %+v", diagnostics)
			}
			if enable.ValueBool() != tc.wantEnable || minInterval.ValueInt64() != tc.wantMin {
				t.Fatalf("decoded enable/min = %v/%d, want %v/%d", enable.ValueBool(), minInterval.ValueInt64(), tc.wantEnable, tc.wantMin)
			}
			if calls != 1 {
				t.Fatalf("Read made %d Describe calls, want 1", calls)
			}
		})
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowProtocolCreateReadFailurePreservesId(t *testing.T) {
	client := newPlanMaintenanceWindowTestClient()
	createCalls, describeCalls := 0, 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost",
		func(_ *connectivity.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch action {
			case "CreatePlanMaintenanceWindow":
				createCalls++
				return map[string]interface{}{"PlanWindowId": "pw-created"}, nil
			case "DescribePlanMaintenanceWindows":
				describeCalls++
				return nil, fmt.Errorf("injected read failure")
			default:
				return nil, fmt.Errorf("unexpected action %s", action)
			}
		})
	defer patches.Reset()

	resourceImpl := ecs.NewPlanMaintenanceWindowResource()
	var schemaResponse fwresource.SchemaResponse
	resourceImpl.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", schemaResponse.Diagnostics)
	}
	objectType, ok := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected resource schema type %T", schemaResponse.Schema.Type().TerraformType(context.Background()))
	}

	periodListType := objectType.AttributeTypes["time_period"].(tftypes.List)
	periodObjectType := periodListType.ElementType.(tftypes.Object)
	rangeListType := periodObjectType.AttributeTypes["range_list"].(tftypes.List)
	rangeObjectType := rangeListType.ElementType.(tftypes.Object)
	rangeValue := tftypes.NewValue(rangeObjectType, map[string]tftypes.Value{
		"start_time": tftypes.NewValue(tftypes.String, "01:00"),
		"end_time":   tftypes.NewValue(tftypes.String, "03:00"),
	})
	periodValue := tftypes.NewValue(periodObjectType, map[string]tftypes.Value{
		"period_unit": tftypes.NewValue(tftypes.String, "Daily"),
		"range_list":  tftypes.NewValue(rangeListType, []tftypes.Value{rangeValue}),
	})

	configAttributes := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		configAttributes[name] = tftypes.NewValue(attributeType, nil)
	}
	configAttributes["plan_window_name"] = tftypes.NewValue(tftypes.String, "tf-testAcc-protocol-create")
	configAttributes["enable"] = tftypes.NewValue(tftypes.Bool, true)
	configAttributes["support_maintenance_action"] = tftypes.NewValue(tftypes.String, "Redeploy")
	configAttributes["time_period"] = tftypes.NewValue(periodListType, []tftypes.Value{periodValue})
	configAttributes["scope"] = tftypes.NewValue(tftypes.String, "All")
	planAttributes := make(map[string]tftypes.Value, len(configAttributes))
	for name, value := range configAttributes {
		planAttributes[name] = value
	}
	for _, name := range []string{"id", "plan_window_id", "create_time", "modified_time", "min_maintenance_interval"} {
		planAttributes[name] = tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue)
	}

	server := providerserver.NewProtocol5(&planMaintenanceWindowProtocolProvider{
		Provider: providerframework.NewProvider(&sdkschema.Provider{}),
		client:   client,
	})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	providerConfig, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatalf("encoding provider config: %s", err)
	}
	configureResponse, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &providerConfig})
	if err != nil {
		t.Fatalf("ConfigureProvider: %s", err)
	}
	for _, diagnostic := range configureResponse.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("ConfigureProvider: %s: %s", diagnostic.Summary, diagnostic.Detail)
		}
	}

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_ecs_plan_maintenance_window",
		PriorState:   planMaintenanceWindowProtocolDynamic(t, objectType, tftypes.NewValue(objectType, nil)),
		PlannedState: planMaintenanceWindowProtocolDynamic(t, objectType, tftypes.NewValue(objectType, planAttributes)),
		Config:       planMaintenanceWindowProtocolDynamic(t, objectType, tftypes.NewValue(objectType, configAttributes)),
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange: %s", err)
	}
	foundReadFailure := false
	for _, diagnostic := range response.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError && strings.Contains(diagnostic.Detail, "injected read failure") {
			foundReadFailure = true
		}
	}
	if !foundReadFailure {
		t.Fatalf("expected the injected read failure, got: %+v", response.Diagnostics)
	}
	if createCalls != 1 || describeCalls != 1 {
		t.Fatalf("expected one Create and one Describe call, got %d and %d", createCalls, describeCalls)
	}
	if response.NewState == nil {
		t.Fatalf("expected failed Apply to return the early state with the created identity")
	}
	newState, err := response.NewState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding new state: %s", err)
	}
	var values map[string]tftypes.Value
	if err := newState.As(&values); err != nil {
		t.Fatalf("decoding new state attributes: %s", err)
	}
	for name, value := range values {
		if !value.IsKnown() {
			t.Errorf("failed Apply state attribute %s is unknown", name)
		}
	}
	for _, name := range []string{"id", "plan_window_id"} {
		var value string
		if err := values[name].As(&value); err != nil {
			t.Fatalf("decoding %s: %s", name, err)
		}
		if value != "pw-created" {
			t.Errorf("%s = %q, want pw-created", name, value)
		}
	}
	for _, name := range []string{"create_time", "modified_time", "min_maintenance_interval"} {
		if !values[name].IsNull() {
			t.Errorf("failed Apply state attribute %s must be a known null", name)
		}
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowTimeoutsReachOperations(t *testing.T) {
	client := newPlanMaintenanceWindowTestClient()
	resourceImpl := ecs.NewPlanMaintenanceWindowResource()
	configurable, ok := resourceImpl.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not support Configure")
	}
	var configureResponse fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", configureResponse.Diagnostics)
	}

	var schemaResponse fwresource.SchemaResponse
	resourceImpl.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", schemaResponse.Diagnostics)
	}
	objectType, ok := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected resource schema type %T", schemaResponse.Schema.Type().TerraformType(context.Background()))
	}

	periodListType := objectType.AttributeTypes["time_period"].(tftypes.List)
	periodObjectType := periodListType.ElementType.(tftypes.Object)
	rangeListType := periodObjectType.AttributeTypes["range_list"].(tftypes.List)
	rangeObjectType := rangeListType.ElementType.(tftypes.Object)
	rangeValue := tftypes.NewValue(rangeObjectType, map[string]tftypes.Value{
		"start_time": tftypes.NewValue(tftypes.String, "01:00"),
		"end_time":   tftypes.NewValue(tftypes.String, "03:00"),
	})
	periodValue := tftypes.NewValue(periodObjectType, map[string]tftypes.Value{
		"period_unit": tftypes.NewValue(tftypes.String, "Daily"),
		"range_list":  tftypes.NewValue(rangeListType, []tftypes.Value{rangeValue}),
	})

	planAttributes := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planAttributes[name] = tftypes.NewValue(attributeType, nil)
	}
	planAttributes["plan_window_name"] = tftypes.NewValue(tftypes.String, "tf-testAcc-timeouts")
	planAttributes["enable"] = tftypes.NewValue(tftypes.Bool, true)
	planAttributes["support_maintenance_action"] = tftypes.NewValue(tftypes.String, "Redeploy")
	planAttributes["time_period"] = tftypes.NewValue(periodListType, []tftypes.Value{periodValue})
	planAttributes["scope"] = tftypes.NewValue(tftypes.String, "All")
	timeoutsType := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	planAttributes["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, "1ns"),
		"read":   tftypes.NewValue(tftypes.String, "1ns"),
		"update": tftypes.NewValue(tftypes.String, "1ns"),
		"delete": tftypes.NewValue(tftypes.String, "1ns"),
	})
	stateAttributes := make(map[string]tftypes.Value, len(planAttributes))
	for name, value := range planAttributes {
		stateAttributes[name] = value
	}
	stateAttributes["id"] = tftypes.NewValue(tftypes.String, "pw-timeouts")
	stateAttributes["plan_window_id"] = tftypes.NewValue(tftypes.String, "pw-timeouts")

	responseItem := planMaintenanceWindowItemFixture("pw-timeouts", "tf-testAcc-timeouts")
	responseItem["Enable"] = true
	responseItem["SupportMaintenanceAction"] = "Redeploy"
	responseItem["MinMaintenanceInterval"] = 1
	responseItem["TimePeriod"] = map[string]interface{}{
		"PeriodUnit": "Daily",
		"RangeList":  []interface{}{map[string]interface{}{"StartTime": "01:00", "EndTime": "03:00"}},
	}
	responseItem["TargetResource"] = map[string]interface{}{"Scope": "All"}
	responseItem["CreateTime"] = "2026-12-05T00:00:00Z"
	responseItem["ModifiedTime"] = "2026-12-05T00:00:00Z"
	deleted := false
	var describeDelay time.Duration
	var describeDone chan struct{}
	rpcCalls := make(map[string]int)
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost",
		func(_ *connectivity.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			rpcCalls[action]++
			switch action {
			case "CreatePlanMaintenanceWindow":
				return map[string]interface{}{"PlanWindowId": "pw-timeouts"}, nil
			case "ModifyPlanMaintenanceWindow", "DeletePlanMaintenanceWindow":
				if action == "DeletePlanMaintenanceWindow" {
					deleted = true
				}
				return map[string]interface{}{}, nil
			case "DescribePlanMaintenanceWindows":
				if describeDelay > 0 {
					time.Sleep(describeDelay)
					describeDone <- struct{}{}
				}
				if deleted {
					return map[string]interface{}{"PlanMaintenanceWindowList": []interface{}{}, "NextToken": ""}, nil
				}
				return map[string]interface{}{"PlanMaintenanceWindowList": []interface{}{responseItem}, "NextToken": ""}, nil
			default:
				return nil, fmt.Errorf("unexpected action %s", action)
			}
		})
	defer rpcPatches.Reset()
	nullState := tftypes.NewValue(objectType, nil)

	createResponse := fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
	resourceImpl.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, planAttributes),
	}}, &createResponse)
	if !createResponse.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(createResponse.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("configured Create diagnostics = %+v, want deadline exceeded", createResponse.Diagnostics)
	}

	readResponse := fwresource.ReadResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, stateAttributes)}}
	resourceImpl.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, stateAttributes),
	}}, &readResponse)
	if !readResponse.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(readResponse.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("configured Read diagnostics = %+v, want deadline exceeded", readResponse.Diagnostics)
	}

	updateResponse := fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
	resourceImpl.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, planAttributes)},
		State: tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, stateAttributes)},
	}, &updateResponse)
	if !updateResponse.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(updateResponse.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("configured Update diagnostics = %+v, want deadline exceeded", updateResponse.Diagnostics)
	}

	deleteResponse := fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
	resourceImpl.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, stateAttributes),
	}}, &deleteResponse)
	if !deleteResponse.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(deleteResponse.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("configured Delete diagnostics = %+v, want deadline exceeded", deleteResponse.Diagnostics)
	}

	// Once the operation deadline expires, Delete compensation must not start a
	// fresh Describe budget; the writes and all four operations issue no RPC.
	wantConfiguredCalls := map[string]int{}
	if !reflect.DeepEqual(rpcCalls, wantConfiguredCalls) {
		t.Fatalf("configured operation RPC calls = %v, want no RPC after the deadlines expire", rpcCalls)
	}

	rpcCalls = make(map[string]int)
	deleted = false
	defaultPlanAttributes := make(map[string]tftypes.Value, len(planAttributes))
	for name, value := range planAttributes {
		defaultPlanAttributes[name] = value
	}
	defaultPlanAttributes["timeouts"] = tftypes.NewValue(timeoutsType, nil)
	defaultStateAttributes := make(map[string]tftypes.Value, len(stateAttributes))
	for name, value := range stateAttributes {
		defaultStateAttributes[name] = value
	}
	defaultStateAttributes["timeouts"] = tftypes.NewValue(timeoutsType, nil)

	defaultCreateResponse := fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
	resourceImpl.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, defaultPlanAttributes),
	}}, &defaultCreateResponse)
	if defaultCreateResponse.Diagnostics.HasError() {
		t.Fatalf("default Create diagnostics: %+v", defaultCreateResponse.Diagnostics)
	}
	defaultReadResponse := fwresource.ReadResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, defaultStateAttributes)}}
	resourceImpl.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, defaultStateAttributes),
	}}, &defaultReadResponse)
	if defaultReadResponse.Diagnostics.HasError() {
		t.Fatalf("default Read diagnostics: %+v", defaultReadResponse.Diagnostics)
	}
	defaultUpdateResponse := fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
	resourceImpl.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, defaultPlanAttributes)},
		State: tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, defaultStateAttributes)},
	}, &defaultUpdateResponse)
	if defaultUpdateResponse.Diagnostics.HasError() {
		t.Fatalf("default Update diagnostics: %+v", defaultUpdateResponse.Diagnostics)
	}
	defaultDeleteResponse := fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
	resourceImpl.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, defaultStateAttributes),
	}}, &defaultDeleteResponse)
	if defaultDeleteResponse.Diagnostics.HasError() {
		t.Fatalf("default Delete diagnostics: %+v", defaultDeleteResponse.Diagnostics)
	}
	wantCalls := map[string]int{
		"CreatePlanMaintenanceWindow":    1,
		"ModifyPlanMaintenanceWindow":    1,
		"DeletePlanMaintenanceWindow":    1,
		"DescribePlanMaintenanceWindows": 4,
	}
	if !reflect.DeepEqual(rpcCalls, wantCalls) {
		t.Fatalf("default operation RPC calls = %v, want %v", rpcCalls, wantCalls)
	}

	// The write succeeds, but its delayed readback outlives the configured Create
	// budget. A fresh wait/read timeout would incorrectly let this Create succeed.
	delayedPlanAttributes := make(map[string]tftypes.Value, len(defaultPlanAttributes))
	for name, value := range defaultPlanAttributes {
		delayedPlanAttributes[name] = value
	}
	delayedPlanAttributes["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, "100ms"),
		"read":   tftypes.NewValue(tftypes.String, nil),
		"update": tftypes.NewValue(tftypes.String, nil),
		"delete": tftypes.NewValue(tftypes.String, nil),
	})
	rpcCalls = make(map[string]int)
	deleted = false
	describeDelay = 150 * time.Millisecond
	describeDone = make(chan struct{}, 1)
	delayedCreateResponse := fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
	resourceImpl.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, delayedPlanAttributes),
	}}, &delayedCreateResponse)
	select {
	case <-describeDone:
	case <-time.After(time.Second):
		t.Fatal("delayed Describe did not finish")
	}
	if !delayedCreateResponse.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(delayedCreateResponse.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("delayed-readback Create diagnostics = %+v, want the original Create deadline", delayedCreateResponse.Diagnostics)
	}
	wantDelayedCalls := map[string]int{"CreatePlanMaintenanceWindow": 1, "DescribePlanMaintenanceWindows": 1}
	if !reflect.DeepEqual(rpcCalls, wantDelayedCalls) {
		t.Fatalf("delayed-readback Create RPC calls = %v, want %v", rpcCalls, wantDelayedCalls)
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowPreCancelledContextSkipsRpc(t *testing.T) {
	client := newPlanMaintenanceWindowTestClient()
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost",
		func(_ *connectivity.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			calls++
			return nil, fmt.Errorf("pre-cancelled context must not reach RpcPost")
		})
	defer patches.Reset()

	resourceImpl := ecs.NewPlanMaintenanceWindowResource()
	configurable, ok := resourceImpl.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not support Configure")
	}
	var configureResponse fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", configureResponse.Diagnostics)
	}

	var schemaResponse fwresource.SchemaResponse
	resourceImpl.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", schemaResponse.Diagnostics)
	}
	objectType, ok := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected resource schema type %T", schemaResponse.Schema.Type().TerraformType(context.Background()))
	}

	periodListType := objectType.AttributeTypes["time_period"].(tftypes.List)
	periodObjectType := periodListType.ElementType.(tftypes.Object)
	rangeListType := periodObjectType.AttributeTypes["range_list"].(tftypes.List)
	rangeObjectType := rangeListType.ElementType.(tftypes.Object)
	rangeValue := tftypes.NewValue(rangeObjectType, map[string]tftypes.Value{
		"start_time": tftypes.NewValue(tftypes.String, "01:00"),
		"end_time":   tftypes.NewValue(tftypes.String, "03:00"),
	})
	periodValue := tftypes.NewValue(periodObjectType, map[string]tftypes.Value{
		"period_unit": tftypes.NewValue(tftypes.String, "Daily"),
		"range_list":  tftypes.NewValue(rangeListType, []tftypes.Value{rangeValue}),
	})

	planAttributes := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planAttributes[name] = tftypes.NewValue(attributeType, nil)
	}
	planAttributes["plan_window_name"] = tftypes.NewValue(tftypes.String, "tf-testAcc-pre-cancel")
	planAttributes["enable"] = tftypes.NewValue(tftypes.Bool, true)
	planAttributes["support_maintenance_action"] = tftypes.NewValue(tftypes.String, "Redeploy")
	planAttributes["time_period"] = tftypes.NewValue(periodListType, []tftypes.Value{periodValue})
	planAttributes["scope"] = tftypes.NewValue(tftypes.String, "All")

	stateAttributes := make(map[string]tftypes.Value, len(planAttributes))
	for name, value := range planAttributes {
		stateAttributes[name] = value
	}
	stateAttributes["id"] = tftypes.NewValue(tftypes.String, "pw-pre-cancel")
	stateAttributes["plan_window_id"] = tftypes.NewValue(tftypes.String, "pw-pre-cancel")
	updateAttributes := make(map[string]tftypes.Value, len(stateAttributes))
	for name, value := range stateAttributes {
		updateAttributes[name] = value
	}
	updateAttributes["plan_window_name"] = tftypes.NewValue(tftypes.String, "tf-testAcc-pre-cancel-updated")

	nullState := tftypes.NewValue(objectType, nil)
	operations := []struct {
		name string
		run  func(context.Context) (bool, string)
	}{
		{
			name: "create",
			run: func(ctx context.Context) (bool, string) {
				response := fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
				resourceImpl.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{
					Schema: schemaResponse.Schema,
					Raw:    tftypes.NewValue(objectType, planAttributes),
				}}, &response)
				return response.Diagnostics.HasError(), fmt.Sprint(response.Diagnostics)
			},
		},
		{
			name: "update",
			run: func(ctx context.Context) (bool, string) {
				response := fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
				resourceImpl.Update(ctx, fwresource.UpdateRequest{
					Plan:  tfsdk.Plan{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, updateAttributes)},
					State: tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, stateAttributes)},
				}, &response)
				return response.Diagnostics.HasError(), fmt.Sprint(response.Diagnostics)
			},
		},
		{
			name: "delete",
			run: func(ctx context.Context) (bool, string) {
				response := fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: nullState}}
				resourceImpl.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{
					Schema: schemaResponse.Schema,
					Raw:    tftypes.NewValue(objectType, stateAttributes),
				}}, &response)
				return response.Diagnostics.HasError(), fmt.Sprint(response.Diagnostics)
			},
		},
	}

	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			hasError, diagnostics := operation.run(ctx)
			if !hasError || !strings.Contains(diagnostics, context.Canceled.Error()) {
				t.Fatalf("expected context cancellation diagnostics, got %s", diagnostics)
			}
			if calls != 0 {
				t.Fatalf("pre-cancelled %s made %d RPC calls", operation.name, calls)
			}
		})
	}
}

func capturePlanMaintenanceWindowId(id *string) resource.TestCheckFunc {
	return capturePlanMaintenanceWindowIdOf(planMaintenanceWindowResourceId, id)
}

func capturePlanMaintenanceWindowIdOf(address string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("resource %s not found in state", address)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty id", address)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func checkPlanMaintenanceWindowIdStable(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[planMaintenanceWindowResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", planMaintenanceWindowResourceId)
		}
		if *id == "" {
			return fmt.Errorf("reference id was not captured in a previous step")
		}
		if rs.Primary.ID != *id {
			return fmt.Errorf("plan maintenance window was replaced: id changed from %s to %s", *id, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckEcsPlanMaintenanceWindowDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ecs_plan_maintenance_window" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		_, err := ecs.NewService(client).DescribePlanMaintenanceWindow(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing plan maintenance window %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("plan maintenance window %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccPlanMaintenanceWindowConfigBasic(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "All"

}
`, name)
}

func testAccPlanMaintenanceWindowConfigBasicDisabled(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = false
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "All"

}
`, name)
}

func testAccPlanMaintenanceWindowConfigComplete(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Weekly"
    range_list = [{
      start_time = "Monday,01:00"
      end_time   = "Monday,03:00"
      }, {
      start_time = "Monday,04:00"
      end_time   = "Monday,06:00"
    }]
  }]

  scope = "Tag"
  tags = [{
    key   = "Environment"
    value = "Production"
    }, {
    key   = "Team"
    value = "Platform"
  }]

  min_maintenance_interval = 48

  timeouts {
    create = "10m"
    read   = "2m"
    update = "10m"
    delete = "10m"
  }
}
`, name)
}

func testAccPlanMaintenanceWindowConfigCompleteUpdated(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = "${var.name}-upd"
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Weekly"
    range_list = [{
      start_time = "Monday,01:00"
      end_time   = "Monday,03:00"
      }, {
      start_time = "Monday,04:00"
      end_time   = "Monday,06:00"
    }]
  }]

  scope = "Tag"
  tags = [{
    key   = "Environment"
    value = "Production"
    }, {
    key   = "Team"
    value = "CoreInfra"
  }]

  min_maintenance_interval = 12

  timeouts {
    create = "10m"
    read   = "2m"
    update = "10m"
    delete = "10m"
  }
}
`, name)
}

func testAccPlanMaintenanceWindowConfigCompleteActionPeriodDefaults(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = "${var.name}-upd"
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "02:00"
      end_time   = "05:00"
    }]
  }]

  scope = "Tag"
  tags = [{
    key   = "Environment"
    value = "Production"
    }, {
    key   = "Team"
    value = "CoreInfra"
  }]

  timeouts {
    create = "10m"
    read   = "2m"
    update = "10m"
    delete = "10m"
  }
}
`, name)
}

func testAccPlanMaintenanceWindowConfigCompleteScopeAll(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = "${var.name}-upd"
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "02:00"
      end_time   = "05:00"
    }]
  }]

  scope = "All"

  timeouts {
    create = "10m"
    read   = "2m"
    update = "10m"
    delete = "10m"
  }
}
`, name)
}

func testAccPlanMaintenanceWindowConfigResourceGroup(name, target string) string {
	groupRef := "alicloud_resource_manager_resource_group.first.id"
	if target == "second" {
		groupRef = "alicloud_resource_manager_resource_group.second.id"
	}
	rgName := strings.ToLower(name)
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_resource_manager_resource_group" "first" {
  display_name        = "${var.name}-1"
  resource_group_name = "%s-1"
}

resource "alicloud_resource_manager_resource_group" "second" {
  display_name        = "${var.name}-2"
  resource_group_name = "%s-2"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope             = "ResourceGroup"
  resource_group_id = %s

  min_maintenance_interval = 12
}

data "alicloud_ecs_plan_maintenance_windows" "by_name" {
  name_regex = alicloud_ecs_plan_maintenance_window.default.plan_window_name
}
`, name, rgName, rgName, groupRef)
}

func testAccPlanMaintenanceWindowConfigResourceGroupScopeAll(name string) string {
	rgName := strings.ToLower(name)
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_resource_manager_resource_group" "first" {
  display_name        = "${var.name}-1"
  resource_group_name = "%s-1"
}

resource "alicloud_resource_manager_resource_group" "second" {
  display_name        = "${var.name}-2"
  resource_group_name = "%s-2"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "All"

  min_maintenance_interval = 12
}

data "alicloud_ecs_plan_maintenance_windows" "by_name" {
  name_regex = alicloud_ecs_plan_maintenance_window.default.plan_window_name
}
`, name, rgName, rgName)
}

func testAccPlanMaintenanceWindowConfigInvalidTargetFields(name, targetFields string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  %s
}
`, name, targetFields)
}

func testAccPlanMaintenanceWindowConfigInvalidAllWithTags(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "All"
  tags = [{
    key   = "Environment"
    value = "Production"
  }]
}
`, name)
}

func testAccPlanMaintenanceWindowConfigInvalidTagMissingTags(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "Tag"
}
`, name)
}

func testAccPlanMaintenanceWindowConfigInvalidTagWithRG(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope             = "Tag"
  resource_group_id = "rg-not-used-for-tag-scope"
  tags = [{
    key   = "Environment"
    value = "Production"
  }]
}
`, name)
}

func testAccPlanMaintenanceWindowConfigInvalidRGWithTags(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope             = "ResourceGroup"
  resource_group_id = "rg-not-used-for-rg-check"
  tags = [{
    key   = "Environment"
    value = "Production"
  }]
}
`, name)
}

func testAccPlanMaintenanceWindowConfigInvalidPerformanceInterval(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "PerformanceImpact"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "All"

  min_maintenance_interval = 24
}
`, name)
}

func testAccPlanMaintenanceWindowConfigTwoWindows(nameA, nameB string) string {
	return fmt.Sprintf(`
variable "name_a" {
  default = "%s"
}

variable "name_b" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "a" {
  plan_window_name           = var.name_a
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  scope = "All"
}

resource "alicloud_ecs_plan_maintenance_window" "b" {
  plan_window_name           = var.name_b
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "04:00"
      end_time   = "06:00"
    }]
  }]

  scope = "All"
}

data "alicloud_ecs_plan_maintenance_windows" "by_name" {
  name_regex = "^${var.name_b}$"
  depends_on = [alicloud_ecs_plan_maintenance_window.a, alicloud_ecs_plan_maintenance_window.b]
}
`, nameA, nameB)
}

func testAccPlanMaintenanceWindowConfigOneWindow(nameB string) string {
	return fmt.Sprintf(`
variable "name_b" {
  default = "%s"
}

resource "alicloud_ecs_plan_maintenance_window" "b" {
  plan_window_name           = var.name_b
  enable                     = true
  support_maintenance_action = "Reboot"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "04:00"
      end_time   = "06:00"
    }]
  }]

  scope = "All"
}

data "alicloud_ecs_plan_maintenance_windows" "by_name" {
  name_regex = "^${var.name_b}$"
  depends_on = [alicloud_ecs_plan_maintenance_window.b]
}
`, nameB)
}
