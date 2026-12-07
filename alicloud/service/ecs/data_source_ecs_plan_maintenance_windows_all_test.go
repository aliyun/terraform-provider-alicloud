package ecs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const planMaintenanceWindowsDataSourceId = "data.alicloud_ecs_plan_maintenance_windows.default"

func TestAccAliCloudECSPlanMaintenanceWindowsDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%secsplanmwds%d", planMaintenanceWindowTestRegion(), rand)
	outputFile := filepath.Join(t.TempDir(), "plan-maintenance-windows.json")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsPlanMaintenanceWindowDestroy,
		Steps: []resource.TestStep{
			{
				// Exact-name query returns the created Tag window and exports the same object.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "", outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "ids.0", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "windows.0.plan_window_id", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.plan_window_name", name),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.enable", "true"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.support_maintenance_action", "Redeploy"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.time_period.period_unit", "Daily"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.time_period.range_list.0.start_time", "01:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.time_period.range_list.0.end_time", "03:00"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.scope", "Tag"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.tags.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(planMaintenanceWindowsDataSourceId, "windows.0.tags.*", map[string]string{
						"key":   "Environment",
						"value": "Production",
					}),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowsDataSourceId, "windows.0.create_time"),
					resource.TestCheckResourceAttrSet(planMaintenanceWindowsDataSourceId, "windows.0.modified_time"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.min_maintenance_interval", "24"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "output_file", outputFile),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "timeouts.read", "2m"),
					testAccCheckPlanMaintenanceWindowsOutputFile(outputFile, name),
				),
			},
			{
				// An explicit empty output_file queries successfully without exporting a file.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "ids.0", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "windows.0.plan_window_id", planMaintenanceWindowResourceId, "id"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.0.plan_window_name", name),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "output_file", ""),
				),
			},
			{
				// A legal but non-matching name regex yields an empty result.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, "^tf-nomatch-"+name+"$", "", outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "0"),
				),
			},
			{
				// enable=true keeps the enabled target.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "true", outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(planMaintenanceWindowsDataSourceId, "ids.0", planMaintenanceWindowResourceId, "id"),
				),
			},
			{
				// enable=false excludes the enabled target, matching the server-side filter.
				Config: testAccPlanMaintenanceWindowsDataSourceConfig(name, name, "false", outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(planMaintenanceWindowsDataSourceId, "windows.#", "0"),
				),
			},
		},
	})
}

func TestUnitAliCloudEcsPlanMaintenanceWindowsDataSourceResponseDecoding(t *testing.T) {
	tests := []struct {
		name        string
		enable      interface{}
		minInterval interface{}
		wantError   string
	}{
		{name: "json number and string bool", enable: "true", minInterval: json.Number("24")},
		{name: "fractional number", enable: true, minInterval: 2.5, wantError: "MinMaintenanceInterval is float64 (2.5) instead of a whole number"},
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

			dataSource := ecs.NewPlanMaintenanceWindowsDataSource()
			configurable, ok := dataSource.(datasource.DataSourceWithConfigure)
			if !ok {
				t.Fatalf("data source does not support Configure")
			}
			var configureResponse datasource.ConfigureResponse
			configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: newPlanMaintenanceWindowTestClient()}, &configureResponse)
			if configureResponse.Diagnostics.HasError() {
				t.Fatalf("Configure diagnostics: %+v", configureResponse.Diagnostics)
			}

			var schemaResponse datasource.SchemaResponse
			dataSource.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResponse)
			if schemaResponse.Diagnostics.HasError() {
				t.Fatalf("Schema diagnostics: %+v", schemaResponse.Diagnostics)
			}
			objectType, ok := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			if !ok {
				t.Fatalf("unexpected data source schema type %T", schemaResponse.Schema.Type().TerraformType(context.Background()))
			}
			raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
			for name, attributeType := range objectType.AttributeTypes {
				raw[name] = tftypes.NewValue(attributeType, nil)
			}
			response := &datasource.ReadResponse{State: tfsdk.State{
				Schema: schemaResponse.Schema,
				Raw:    tftypes.NewValue(objectType, nil),
			}}
			dataSource.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{
				Schema: schemaResponse.Schema,
				Raw:    tftypes.NewValue(objectType, raw),
			}}, response)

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
			var windows types.List
			if diagnostics := response.State.GetAttribute(context.Background(), path.Root("windows"), &windows); diagnostics.HasError() {
				t.Fatalf("decoding windows: %+v", diagnostics)
			}
			if len(windows.Elements()) != 1 {
				t.Fatalf("decoded %d windows, want 1", len(windows.Elements()))
			}
			window, ok := windows.Elements()[0].(types.Object)
			if !ok {
				t.Fatalf("decoded window has type %T", windows.Elements()[0])
			}
			attributes := window.Attributes()
			enable := attributes["enable"].(types.Bool)
			minInterval := attributes["min_maintenance_interval"].(types.Int64)
			if !enable.ValueBool() || minInterval.ValueInt64() != 24 {
				t.Fatalf("decoded enable/min = %v/%d, want true/24", enable.ValueBool(), minInterval.ValueInt64())
			}
			if calls != 1 {
				t.Fatalf("Read made %d Describe calls, want 1", calls)
			}
		})
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowsDataSourceTimeoutsReachRead(t *testing.T) {
	tests := []struct {
		name         string
		readTimeout  string
		delayedPages bool
		wantDeadline bool
		wantCalls    int
	}{
		{name: "default", wantCalls: 1},
		{name: "configured", readTimeout: "1ns", wantDeadline: true, wantCalls: 0},
		{name: "delayed_second_page_shares_read_deadline", readTimeout: "200ms", delayedPages: true, wantDeadline: true, wantCalls: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dataSource := ecs.NewPlanMaintenanceWindowsDataSource()
			configurable, ok := dataSource.(datasource.DataSourceWithConfigure)
			if !ok {
				t.Fatalf("data source does not support Configure")
			}
			var configureResponse datasource.ConfigureResponse
			configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: newPlanMaintenanceWindowTestClient()}, &configureResponse)
			if configureResponse.Diagnostics.HasError() {
				t.Fatalf("Configure diagnostics: %+v", configureResponse.Diagnostics)
			}

			var schemaResponse datasource.SchemaResponse
			dataSource.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResponse)
			if schemaResponse.Diagnostics.HasError() {
				t.Fatalf("Schema diagnostics: %+v", schemaResponse.Diagnostics)
			}
			objectType, ok := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			if !ok {
				t.Fatalf("unexpected data source schema type %T", schemaResponse.Schema.Type().TerraformType(context.Background()))
			}
			raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
			for name, attributeType := range objectType.AttributeTypes {
				raw[name] = tftypes.NewValue(attributeType, nil)
			}
			if tc.readTimeout != "" {
				timeoutsType := objectType.AttributeTypes["timeouts"].(tftypes.Object)
				raw["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
					"read": tftypes.NewValue(tftypes.String, tc.readTimeout),
				})
			}

			calls := 0
			var delayedDone chan struct{}
			var rpcPatches *gomonkey.Patches
			if tc.delayedPages {
				delayedDone = make(chan struct{}, 2)
				rpcPatches = patchRpcPostPlanMaintenanceWindowsDelayedPages(120*time.Millisecond, 150*time.Millisecond, &calls, delayedDone)
			} else {
				rpcPatches = patchRpcPostPlanMaintenanceWindowsPages(map[string]map[string]interface{}{
					"": {"PlanMaintenanceWindowList": []interface{}{}, "NextToken": ""},
				}, &calls)
			}
			defer rpcPatches.Reset()

			response := &datasource.ReadResponse{State: tfsdk.State{
				Schema: schemaResponse.Schema,
				Raw:    tftypes.NewValue(objectType, nil),
			}}
			dataSource.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{
				Schema: schemaResponse.Schema,
				Raw:    tftypes.NewValue(objectType, raw),
			}}, response)
			if tc.delayedPages {
				for range 2 {
					select {
					case <-delayedDone:
					case <-time.After(time.Second):
						t.Fatal("delayed Describe page did not finish")
					}
				}
			}
			if tc.wantDeadline {
				if !response.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(response.Diagnostics), context.DeadlineExceeded.Error()) {
					t.Fatalf("configured Read diagnostics = %+v, want deadline exceeded", response.Diagnostics)
				}
			} else if response.Diagnostics.HasError() {
				t.Fatalf("default Read diagnostics: %+v", response.Diagnostics)
			}
			if calls != tc.wantCalls {
				t.Fatalf("Read made %d Describe calls, want %d", calls, tc.wantCalls)
			}
		})
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowsDataSourceRepeatedTokenReturnsError(t *testing.T) {
	pages := map[string]map[string]interface{}{
		"": {
			"PlanMaintenanceWindowList": []interface{}{planMaintenanceWindowItemFixture("pw-a", "a")},
			"NextToken":                 "stuck",
		},
		"stuck": {
			"PlanMaintenanceWindowList": []interface{}{planMaintenanceWindowItemFixture("pw-b", "b")},
			"NextToken":                 "stuck",
		},
	}
	calls := 0
	patches := patchRpcPostPlanMaintenanceWindowsPages(pages, &calls)
	defer patches.Reset()

	client := newPlanMaintenanceWindowTestClient()
	dataSource := ecs.NewPlanMaintenanceWindowsDataSource()
	configurable, ok := dataSource.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("data source does not support Configure")
	}
	var configureResponse datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", configureResponse.Diagnostics)
	}

	var schemaResponse datasource.SchemaResponse
	dataSource.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", schemaResponse.Diagnostics)
	}
	objectType, ok := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", schemaResponse.Schema.Type().TerraformType(context.Background()))
	}
	raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		raw[name] = tftypes.NewValue(attributeType, nil)
	}

	response := &datasource.ReadResponse{State: tfsdk.State{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, nil),
	}}
	dataSource.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, raw),
	}}, response)
	if !response.Diagnostics.HasError() {
		t.Fatalf("expected the data source to propagate the repeated-cursor error")
	}
	foundPaginationError := false
	for _, diagnostic := range response.Diagnostics.Errors() {
		if strings.Contains(diagnostic.Detail(), "repeated NextToken") {
			foundPaginationError = true
		}
	}
	if !foundPaginationError {
		t.Fatalf("expected a repeated NextToken diagnostic, got: %+v", response.Diagnostics)
	}
	if calls != 2 {
		t.Fatalf("expected the data source read to stop after 2 calls, made %d", calls)
	}
}

// testAccPlanMaintenanceWindowsDataSourceConfig builds a target window plus a data
// source filtered by the given name regex and, when enable is non-empty, by
// enablement.
func testAccPlanMaintenanceWindowsDataSourceConfig(windowName, nameRegex, enable, outputFile string) string {
	enableLine := ""
	if enable != "" {
		enableLine = fmt.Sprintf("\n  enable     = %s", enable)
	}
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
  tags = [{
    key   = "Environment"
    value = "Production"
  }]

  min_maintenance_interval = 24
}

data "alicloud_ecs_plan_maintenance_windows" "default" {
  name_regex  = "%s"%s
  output_file = %q
  depends_on  = [alicloud_ecs_plan_maintenance_window.default]

  timeouts {
    read = "2m"
  }
}
`, windowName, nameRegex, enableLine, outputFile)
}

func testAccCheckPlanMaintenanceWindowsOutputFile(outputFile, windowName string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		content, err := os.ReadFile(outputFile)
		if err != nil {
			return fmt.Errorf("reading output_file: %w", err)
		}
		var windows []struct {
			PlanWindowID   string `json:"PlanWindowId"`
			PlanWindowName string `json:"PlanWindowName"`
			CreateTime     string `json:"CreateTime"`
			ModifiedTime   string `json:"ModifiedTime"`
			TargetResource struct {
				Scope string `json:"Scope"`
				Tags  []struct {
					Key   string `json:"Key"`
					Value string `json:"Value"`
				} `json:"Tags"`
			} `json:"TargetResource"`
		}
		if err := json.Unmarshal(content, &windows); err != nil {
			return fmt.Errorf("decoding output_file: %w", err)
		}
		if len(windows) != 1 {
			return fmt.Errorf("output_file contains %d windows, expected 1", len(windows))
		}

		module := state.RootModule()
		resourceState, ok := module.Resources[planMaintenanceWindowResourceId]
		if !ok || resourceState.Primary == nil {
			return fmt.Errorf("resource state %s is missing", planMaintenanceWindowResourceId)
		}
		dataSourceState, ok := module.Resources[planMaintenanceWindowsDataSourceId]
		if !ok || dataSourceState.Primary == nil {
			return fmt.Errorf("data source state %s is missing", planMaintenanceWindowsDataSourceId)
		}

		window := windows[0]
		if window.PlanWindowID != resourceState.Primary.ID || window.PlanWindowName != windowName {
			return fmt.Errorf("output_file identity does not match the created window")
		}
		attributes := dataSourceState.Primary.Attributes
		if window.CreateTime == "" || window.CreateTime != attributes["windows.0.create_time"] {
			return fmt.Errorf("output_file create_time does not match the data source state")
		}
		if window.ModifiedTime == "" || window.ModifiedTime != attributes["windows.0.modified_time"] {
			return fmt.Errorf("output_file modified_time does not match the data source state")
		}
		if window.TargetResource.Scope != "Tag" || len(window.TargetResource.Tags) != 1 {
			return fmt.Errorf("output_file target resource does not contain one Tag scope entry")
		}
		if window.TargetResource.Tags[0].Key != "Environment" || window.TargetResource.Tags[0].Value != "Production" {
			return fmt.Errorf("output_file tag does not match the created window")
		}
		return nil
	}
}
