package ecs_test

// Unit tests for the DescribePlanMaintenanceWindows pagination used by
// alicloud_ecs_plan_maintenance_window. Constructing more than one page of real
// windows is impractical in ACC, so the cursor-traversal boundaries (later-page
// hit, traversal end with no match, repeated/cyclic token errors and data-source
// propagation) are pinned here with a patched RpcPost; real cloud behaviour is
// still covered by the ACC.

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func newPlanMaintenanceWindowTestClient() *connectivity.AliyunClient {
	return &connectivity.AliyunClient{RegionId: "cn-test"}
}

func newPlanMaintenanceWindowTestService() *ecs.Service {
	return ecs.NewService(newPlanMaintenanceWindowTestClient())
}

func planMaintenanceWindowItemFixture(id, name string) map[string]interface{} {
	return map[string]interface{}{
		"PlanWindowId":   id,
		"PlanWindowName": name,
	}
}

// patchRpcPostPlanMaintenanceWindowsPages serves the canned page selected by the
// outgoing NextToken ("" for the first page) and counts RpcPost calls.
func patchRpcPostPlanMaintenanceWindowsPages(pages map[string]map[string]interface{}, calls *int) *gomonkey.Patches {
	return gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost",
		func(_ *connectivity.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			*calls = *calls + 1
			token, _ := body["NextToken"].(string)
			response, ok := pages[token]
			if !ok {
				return map[string]interface{}{"PlanMaintenanceWindowList": []interface{}{}}, nil
			}
			return response, nil
		})
}

func TestUnitAliCloudEcsPlanMaintenanceWindowDescribePreCancelledContextSkipsRpc(t *testing.T) {
	calls := 0
	patches := patchRpcPostPlanMaintenanceWindowsPages(nil, &calls)
	defer patches.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := newPlanMaintenanceWindowTestService().ListPlanMaintenanceWindows(ctx, nil)
	var complexErr *errs.ComplexError
	if !errors.As(err, &complexErr) || !errors.Is(complexErr.Cause, context.Canceled) {
		t.Fatalf("expected wrapped context cancellation, got: %v", err)
	}
	if calls != 0 {
		t.Fatalf("pre-cancelled Describe made %d RPC calls", calls)
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowDescribePaginationLaterPage(t *testing.T) {
	pages := map[string]map[string]interface{}{
		"": {
			"PlanMaintenanceWindowList": []interface{}{
				planMaintenanceWindowItemFixture("pw-a", "a"),
				planMaintenanceWindowItemFixture("pw-b", "b"),
			},
			"NextToken": "page-2",
		},
		"page-2": {
			"PlanMaintenanceWindowList": []interface{}{
				planMaintenanceWindowItemFixture("pw-c", "c"),
			},
			"NextToken": "",
		},
	}
	calls := 0
	patches := patchRpcPostPlanMaintenanceWindowsPages(pages, &calls)
	defer patches.Reset()

	object, err := newPlanMaintenanceWindowTestService().DescribePlanMaintenanceWindow(context.Background(), "pw-c")
	if err != nil {
		t.Fatalf("expected the window on the later page to be found, got error: %s", err)
	}
	if got := object["PlanWindowId"]; got != "pw-c" {
		t.Fatalf("expected later-page window pw-c, got %v", got)
	}
	if calls != 2 {
		t.Fatalf("expected the traversal to read 2 pages, read %d", calls)
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowDescribePaginationEndNotFound(t *testing.T) {
	pages := map[string]map[string]interface{}{
		"": {
			"PlanMaintenanceWindowList": []interface{}{
				planMaintenanceWindowItemFixture("pw-a", "a"),
			},
			"NextToken": "",
		},
	}
	calls := 0
	patches := patchRpcPostPlanMaintenanceWindowsPages(pages, &calls)
	defer patches.Reset()

	_, err := newPlanMaintenanceWindowTestService().DescribePlanMaintenanceWindow(context.Background(), "pw-missing")
	if err == nil {
		t.Fatalf("expected NotFound when the target is absent from every page")
	}
	if !errs.NotFoundError(err) {
		t.Fatalf("expected a NotFound error, got: %s", err)
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowListRepeatedTokenReturnsError(t *testing.T) {
	pages := map[string]map[string]interface{}{
		"": {
			"PlanMaintenanceWindowList": []interface{}{
				planMaintenanceWindowItemFixture("pw-a", "a"),
			},
			"NextToken": "stuck",
		},
		"stuck": {
			"PlanMaintenanceWindowList": []interface{}{
				planMaintenanceWindowItemFixture("pw-b", "b"),
			},
			"NextToken": "stuck",
		},
	}
	calls := 0
	patches := patchRpcPostPlanMaintenanceWindowsPages(pages, &calls)
	defer patches.Reset()

	objects, err := newPlanMaintenanceWindowTestService().ListPlanMaintenanceWindows(context.Background(), nil)
	if err == nil {
		t.Fatalf("expected a repeated cursor to return an error instead of partial success")
	}
	if errs.NotFoundError(err) {
		t.Fatalf("a repeated cursor must not be classified as NotFound: %s", err)
	}
	if len(objects) != 0 {
		t.Fatalf("expected no partial result on a repeated cursor, got %d windows", len(objects))
	}
	if calls != 2 {
		t.Fatalf("expected a repeated cursor to stop after 2 calls, made %d", calls)
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowDescribePaginationCycleIsNotNotFound(t *testing.T) {
	pages := map[string]map[string]interface{}{
		"": {
			"PlanMaintenanceWindowList": []interface{}{planMaintenanceWindowItemFixture("pw-a", "a")},
			"NextToken":                 "page-2",
		},
		"page-2": {
			"PlanMaintenanceWindowList": []interface{}{planMaintenanceWindowItemFixture("pw-b", "b")},
			"NextToken":                 "page-3",
		},
		"page-3": {
			"PlanMaintenanceWindowList": []interface{}{planMaintenanceWindowItemFixture("pw-c", "c")},
			"NextToken":                 "page-2",
		},
		"page-4": {
			"PlanMaintenanceWindowList": []interface{}{planMaintenanceWindowItemFixture("pw-target", "target")},
			"NextToken":                 "",
		},
	}
	calls := 0
	patches := patchRpcPostPlanMaintenanceWindowsPages(pages, &calls)
	defer patches.Reset()

	_, err := newPlanMaintenanceWindowTestService().DescribePlanMaintenanceWindow(context.Background(), "pw-target")
	if err == nil {
		t.Fatalf("expected a cursor cycle before the target page to return an error")
	}
	if errs.NotFoundError(err) {
		t.Fatalf("an unread target page must not become NotFound: %s", err)
	}
	if calls != 3 {
		t.Fatalf("expected the cycle to be detected after 3 calls, made %d", calls)
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowDescribePaginationLimitIsNotNotFound(t *testing.T) {
	pages := make(map[string]map[string]interface{}, 101)
	token := ""
	for page := 1; page <= 100; page++ {
		nextToken := fmt.Sprintf("page-%d", page+1)
		pages[token] = map[string]interface{}{
			"PlanMaintenanceWindowList": []interface{}{
				planMaintenanceWindowItemFixture(fmt.Sprintf("pw-%d", page), "other"),
			},
			"NextToken": nextToken,
		}
		token = nextToken
	}
	pages[token] = map[string]interface{}{
		"PlanMaintenanceWindowList": []interface{}{
			planMaintenanceWindowItemFixture("pw-target", "target"),
		},
		"NextToken": "",
	}
	calls := 0
	patches := patchRpcPostPlanMaintenanceWindowsPages(pages, &calls)
	defer patches.Reset()

	object, err := newPlanMaintenanceWindowTestService().DescribePlanMaintenanceWindow(context.Background(), "pw-target")
	if err == nil {
		t.Fatalf("expected the page limit before the target page to return an error")
	}
	if errs.NotFoundError(err) {
		t.Fatalf("an unread target beyond the page limit must not become NotFound: %s", err)
	}
	if !strings.Contains(err.Error(), "100 pages") {
		t.Fatalf("expected the 100-page guard error, got: %s", err)
	}
	if len(object) != 0 {
		t.Fatalf("expected no partial result after the page limit, got %d fields", len(object))
	}
	if calls != 100 {
		t.Fatalf("expected the traversal to stop after 100 pages, made %d calls", calls)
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
