package ecs

// White-box unit tests for the DescribePlanMaintenanceWindows pagination used by
// alicloud_ecs_plan_maintenance_window. Constructing more than one page of real
// windows is impractical in ACC, so the cursor-traversal boundaries (later-page
// hit, traversal end with no match, repeated token termination) are pinned here
// with a patched RpcPost; real cloud behaviour is still covered by the ACC.

import (
	"context"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
)

func newPlanMaintenanceWindowTestService() *Service {
	return NewService(&connectivity.AliyunClient{RegionId: "cn-test"})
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
	if !NotFoundError(err) {
		t.Fatalf("expected a NotFound error, got: %s", err)
	}
}

func TestUnitAliCloudEcsPlanMaintenanceWindowListRepeatedTokenStops(t *testing.T) {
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
	if err != nil {
		t.Fatalf("expected the repeated-token traversal to stop cleanly, got error: %s", err)
	}
	if len(objects) != 2 {
		t.Fatalf("expected 2 windows across the two read pages, got %d", len(objects))
	}
	if calls != 2 {
		t.Fatalf("expected a repeated cursor to stop after 2 calls, made %d", calls)
	}
}
