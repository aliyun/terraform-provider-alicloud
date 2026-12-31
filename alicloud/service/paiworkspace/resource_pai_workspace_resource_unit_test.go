package paiworkspace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	roa "github.com/alibabacloud-go/tea-roa/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitPaiWorkspaceResourceModelFromCreatePlan(t *testing.T) {
	plan := paiWorkspaceResourceResourceModel{
		WorkspaceId:  types.StringValue("ws-1"),
		ResourceType: types.StringValue("DLC"),
		Name:         types.StringValue("configured-name"),
		EnvType:      types.StringValue("prod"),
		GroupName:    types.StringValue("configured-group"),
		Spec:         types.MapValueMust(types.StringType, map[string]attr.Value{"clusterType": types.StringValue("share")}),
	}

	// The public Create response only promises Resources[].Id. Every configured
	// value must still come from the plan.
	idOnly := paiWorkspaceResourceModelFromCreatePlan(plan, "res-1", map[string]interface{}{"Id": "res-1"})
	if idOnly.Id.ValueString() != "ws-1:DLC:res-1" {
		t.Fatalf("unexpected id %q", idOnly.Id.ValueString())
	}
	if idOnly.ResourceId.ValueString() != "res-1" {
		t.Fatalf("unexpected resource_id %q", idOnly.ResourceId.ValueString())
	}
	if idOnly.Name.ValueString() != "configured-name" || idOnly.EnvType.ValueString() != "prod" || idOnly.GroupName.ValueString() != "configured-group" {
		t.Fatalf("configured values were not kept from the plan: %#v", idOnly)
	}
	if !idOnly.Spec.Equal(plan.Spec) {
		t.Fatalf("spec was not kept from the plan: %#v", idOnly.Spec)
	}
	if !idOnly.IsDefault.IsNull() || !idOnly.CreateTime.IsNull() {
		t.Fatalf("computed values should stay unknown for an Id-only response: is_default=%v create_time=%v", idOnly.IsDefault, idOnly.CreateTime)
	}

	// A richer response may fill only computed attributes and must never override
	// the configured ones.
	rich := paiWorkspaceResourceModelFromCreatePlan(plan, "res-1", map[string]interface{}{
		"Id": "res-1", "Name": "server-name", "EnvType": "dev", "GroupName": "server-group",
		"IsDefault": true, "GmtCreateTime": "2026-01-02T03:04:05Z",
	})
	if rich.Name.ValueString() != "configured-name" || rich.EnvType.ValueString() != "prod" || rich.GroupName.ValueString() != "configured-group" {
		t.Fatalf("response values overwrote the plan: %#v", rich)
	}
	if !rich.IsDefault.ValueBool() || rich.CreateTime.ValueString() != "2026-01-02T03:04:05Z" {
		t.Fatalf("computed values were not taken from the response: is_default=%v create_time=%v", rich.IsDefault, rich.CreateTime)
	}

	// When group_name/spec are omitted they are unknown in the plan; group_name
	// may be filled from the response, spec stays null because the configured
	// subset cannot be recovered.
	optionalPlan := plan
	optionalPlan.GroupName = types.StringUnknown()
	optionalPlan.Spec = types.MapUnknown(types.StringType)
	optional := paiWorkspaceResourceModelFromCreatePlan(optionalPlan, "res-1", map[string]interface{}{"Id": "res-1", "GroupName": "server-group"})
	if optional.GroupName.ValueString() != "server-group" {
		t.Fatalf("expected computed group_name from response, got %v", optional.GroupName)
	}
	if !optional.Spec.IsNull() {
		t.Fatalf("expected a null spec when it was omitted, got %v", optional.Spec)
	}
}

func TestUnitPaiWorkspaceResourceModelFromCreateReadback(t *testing.T) {
	plan := paiWorkspaceResourceResourceModel{
		WorkspaceId:  types.StringValue("ws-1"),
		ResourceType: types.StringValue("DLC"),
		Name:         types.StringValue("configured-name"),
		EnvType:      types.StringValue("prod"),
		GroupName:    types.StringUnknown(),
		Spec:         types.MapValueMust(types.StringType, map[string]attr.Value{"clusterType": types.StringValue("share")}),
	}
	readBack := map[string]interface{}{
		"Id": "res-1", "Name": "server-name", "EnvType": "dev", "GroupName": "server-group",
		"IsDefault": true, "GmtCreateTime": "2026-01-02T03:04:05Z",
	}
	model := paiWorkspaceResourceModelFromCreateReadback(plan, "res-1", readBack)
	if model.Id.ValueString() != "ws-1:DLC:res-1" || model.ResourceId.ValueString() != "res-1" {
		t.Fatalf("unexpected identity %q %q", model.Id.ValueString(), model.ResourceId.ValueString())
	}
	if model.Name.ValueString() != "configured-name" || model.EnvType.ValueString() != "prod" {
		t.Fatalf("configured values must stay from the plan: %#v", model)
	}
	if model.GroupName.ValueString() != "server-group" {
		t.Fatalf("expected group_name from the read-back, got %v", model.GroupName)
	}
	if !model.Spec.Equal(plan.Spec) {
		t.Fatalf("expected spec from the plan, got %v", model.Spec)
	}
	if !model.IsDefault.ValueBool() || model.CreateTime.ValueString() != "2026-01-02T03:04:05Z" {
		t.Fatalf("expected computed attributes from the read-back, got is_default=%v create_time=%v", model.IsDefault, model.CreateTime)
	}

	// A configured group_name is never overwritten by the read-back value.
	configured := plan
	configured.GroupName = types.StringValue("configured-group")
	kept := paiWorkspaceResourceModelFromCreateReadback(configured, "res-1", readBack)
	if kept.GroupName.ValueString() != "configured-group" {
		t.Fatalf("configured group_name must stay from the plan, got %v", kept.GroupName)
	}

	// Missing read-back fields stay null when neither the plan nor the read-back
	// provides them; a null group_name in the plan is filled from the read-back.
	nullPlan := plan
	nullPlan.GroupName = types.StringNull()
	onlyGroup := paiWorkspaceResourceModelFromCreateReadback(nullPlan, "res-1", map[string]interface{}{"Id": "res-1", "GroupName": "srv-group"})
	if onlyGroup.GroupName.ValueString() != "srv-group" || !onlyGroup.IsDefault.IsNull() || !onlyGroup.CreateTime.IsNull() {
		t.Fatalf("unexpected read-back fill: %#v", onlyGroup)
	}
}

func TestUnitPaiWorkspaceResourceEvaluateGroupGuard(t *testing.T) {
	for _, tc := range []struct {
		name    string
		members paiWorkspaceResourceGroupMembers
		want    paiWorkspaceResourceGroupGuardAction
	}{
		{"target absent with no members", paiWorkspaceResourceGroupMembers{Count: 0, TargetFound: false}, paiWorkspaceResourceGroupGuardTargetAbsent},
		{"target absent with sibling", paiWorkspaceResourceGroupMembers{Count: 1, TargetFound: false}, paiWorkspaceResourceGroupGuardTargetAbsent},
		{"target absent among several", paiWorkspaceResourceGroupMembers{Count: 2, TargetFound: false}, paiWorkspaceResourceGroupGuardTargetAbsent},
		{"target present and sole member", paiWorkspaceResourceGroupMembers{Count: 1, TargetFound: true}, paiWorkspaceResourceGroupGuardAllow},
		{"target present with sibling", paiWorkspaceResourceGroupMembers{Count: 2, TargetFound: true}, paiWorkspaceResourceGroupGuardShared},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := paiWorkspaceResourceEvaluateGroupGuard(tc.members); got != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}

func TestUnitPaiWorkspaceResourceSpecReadbackDrift(t *testing.T) {
	prior := types.MapValueMust(types.StringType, map[string]attr.Value{
		"clusterType": types.StringValue("share"),
		"clusterId":   types.StringValue("old-cluster"),
	})
	got := paiWorkspaceResourceSpecFromObject(map[string]interface{}{"clusterType": "share", "serverKey": "x"}, prior)
	elements := got.Elements()
	if len(elements) != 1 || elements["clusterType"].(types.String).ValueString() != "share" {
		t.Fatalf("expected only the configured key returned by the API, got %#v", elements)
	}
	if _, found := elements["clusterId"]; found {
		t.Fatal("a configured key missing from the API response must be dropped so drift is visible")
	}
	if _, found := elements["serverKey"]; found {
		t.Fatal("server-owned keys must not leak into a configured spec projection")
	}

	imported := paiWorkspaceResourceSpecFromObject(map[string]interface{}{"clusterType": "share", "clusterId": "srv"}, types.MapNull(types.StringType))
	if imported.IsNull() || len(imported.Elements()) != 2 {
		t.Fatalf("a null prior must surface the remote spec, got %v", imported)
	}
	emptyPrior := types.MapValueMust(types.StringType, map[string]attr.Value{})
	emptyState := paiWorkspaceResourceSpecFromObject(map[string]interface{}{"clusterType": "share", "clusterId": "srv"}, emptyPrior)
	if emptyState.IsNull() || len(emptyState.Elements()) != 0 {
		t.Fatalf("an explicit empty spec must stay an empty map even when the API returns server keys, got %v", emptyState)
	}
	emptyRemote := paiWorkspaceResourceSpecFromObject(map[string]interface{}{}, emptyPrior)
	if emptyRemote.IsNull() || len(emptyRemote.Elements()) != 0 {
		t.Fatalf("an empty remote spec must stay an empty map, got %v", emptyRemote)
	}
	unknownPrior := paiWorkspaceResourceSpecFromObject(map[string]interface{}{"clusterType": "share"}, types.MapUnknown(types.StringType))
	if !unknownPrior.IsNull() {
		t.Fatalf("an unknown prior must stay null, got %v", unknownPrior)
	}
}

func TestUnitPaiWorkspaceResourceCreatePlanIgnoresComputedGroupName(t *testing.T) {
	plan := paiWorkspaceResourceResourceModel{GroupName: types.StringValue("server-generated-old")}
	omitted := paiWorkspaceResourceCreatePlan(plan, paiWorkspaceResourceResourceModel{GroupName: types.StringNull()})
	if !omitted.GroupName.IsNull() {
		t.Fatalf("an omitted configured group_name must not replay the computed state value: %v", omitted.GroupName)
	}
	configured := paiWorkspaceResourceCreatePlan(plan, paiWorkspaceResourceResourceModel{GroupName: types.StringValue("configured-group")})
	if configured.GroupName.ValueString() != "configured-group" {
		t.Fatalf("a configured group_name must be sent as configured: %v", configured.GroupName)
	}
}

func TestUnitPaiWorkspaceResourceIdentity(t *testing.T) {
	model := paiWorkspaceResourceResourceModel{
		Id:           types.StringValue("ws-1:DLC:res-1"),
		WorkspaceId:  types.StringValue("ws-1"),
		ResourceType: types.StringValue("DLC"),
		ResourceId:   types.StringValue("res-1"),
	}
	workspaceId, resourceType, resourceId, err := paiWorkspaceResourceIdentity(model)
	if err != nil || workspaceId != "ws-1" || resourceType != "DLC" || resourceId != "res-1" {
		t.Fatalf("unexpected dedicated identity %q %q %q: %v", workspaceId, resourceType, resourceId, err)
	}

	imported := paiWorkspaceResourceResourceModel{Id: types.StringValue("ws-1:DLC:res-1")}
	workspaceId, resourceType, resourceId, err = paiWorkspaceResourceIdentity(imported)
	if err != nil || workspaceId != "ws-1" || resourceType != "DLC" || resourceId != "res-1" {
		t.Fatalf("unexpected imported identity %q %q %q: %v", workspaceId, resourceType, resourceId, err)
	}

	// resource_id may legally contain colons; SplitN keeps them in the last part.
	withColons := paiWorkspaceResourceResourceModel{Id: types.StringValue("ws-1:DLC:res:with:colon")}
	_, _, resourceId, err = paiWorkspaceResourceIdentity(withColons)
	if err != nil || resourceId != "res:with:colon" {
		t.Fatalf("expected the trailing resource_id to keep its colons, got %q: %v", resourceId, err)
	}

	for _, tc := range []struct{ id, missing string }{
		{"ws-1::res-1", "resource_type"},
		{"ws-1:DLC:", "resource_id"},
		{":DLC:res-1", "workspace_id"},
	} {
		_, _, _, err := paiWorkspaceResourceIdentity(paiWorkspaceResourceResourceModel{Id: types.StringValue(tc.id)})
		if err == nil || !strings.Contains(err.Error(), tc.missing) {
			t.Fatalf("id %q: expected an error naming %q, got %v", tc.id, tc.missing, err)
		}
	}

	if _, _, _, err := paiWorkspaceResourceIdentity(paiWorkspaceResourceResourceModel{Id: types.StringValue("ws-1:DLC")}); err == nil {
		t.Fatal("expected an error for a two-part id")
	}
}

func TestUnitPaiWorkspaceResourceFindResourcePagination(t *testing.T) {
	page := func(ids ...string) map[string]interface{} {
		items := make([]interface{}, 0, len(ids))
		for _, id := range ids {
			items = append(items, map[string]interface{}{"Id": id})
		}
		return map[string]interface{}{"Resources": items}
	}
	fullPage := func(prefix string) map[string]interface{} {
		ids := make([]string, paiWorkspaceResourceListPageSize)
		for i := range ids {
			ids[i] = fmt.Sprintf("%s-%d", prefix, i)
		}
		return page(ids...)
	}
	withTotal := func(response map[string]interface{}, total interface{}) map[string]interface{} {
		response["TotalCount"] = total
		return response
	}

	t.Run("later page hit", func(t *testing.T) {
		pages := map[int]map[string]interface{}{
			1: withTotal(fullPage("a"), int64(250)),
			2: withTotal(page("x", "target", "y"), int64(250)),
		}
		object, err := paiWorkspaceResourceFindResource("target", func(number int) (map[string]interface{}, error) {
			return pages[number], nil
		})
		if err != nil || object == nil || object["Id"] != "target" {
			t.Fatalf("expected the target on page 2, got %#v %v", object, err)
		}
	})

	t.Run("complete scan without match", func(t *testing.T) {
		pages := map[int]map[string]interface{}{
			1: withTotal(fullPage("a"), json.Number("202")),
			2: withTotal(fullPage("b"), json.Number("202")),
			3: withTotal(page("c1", "c2"), json.Number("202")),
		}
		object, err := paiWorkspaceResourceFindResource("missing", func(number int) (map[string]interface{}, error) {
			return pages[number], nil
		})
		if err != nil || object != nil {
			t.Fatalf("expected a completed scan without match, got %#v %v", object, err)
		}
	})

	t.Run("empty page ends the scan", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("missing", func(number int) (map[string]interface{}, error) {
			return page(), nil
		})
		if err != nil || object != nil {
			t.Fatalf("expected an empty result, got %#v %v", object, err)
		}
	})

	t.Run("total count missing falls back to a short page", func(t *testing.T) {
		calls := 0
		object, err := paiWorkspaceResourceFindResource("target", func(number int) (map[string]interface{}, error) {
			calls++
			if number == 1 {
				return fullPage("a"), nil
			}
			return page("target"), nil
		})
		if err != nil || object == nil || calls != 2 {
			t.Fatalf("expected the short-page fallback to reach page 2, got %#v %v calls=%d", object, err, calls)
		}
	})

	t.Run("invalid total count falls back to a short page", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("target", func(number int) (map[string]interface{}, error) {
			if number == 1 {
				return withTotal(fullPage("a"), "not-a-number"), nil
			}
			return withTotal(page("target"), ""), nil
		})
		if err != nil || object == nil {
			t.Fatalf("expected the invalid-total fallback to reach page 2, got %#v %v", object, err)
		}
	})

	t.Run("non-empty page contradicting zero total count is an error", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("target", func(int) (map[string]interface{}, error) {
			return withTotal(page("a-1"), 0), nil
		})
		if err == nil || object != nil || !strings.Contains(err.Error(), "smaller than") {
			t.Fatalf("expected a TotalCount contradiction error, got %#v %v", object, err)
		}
	})

	t.Run("total count lower than returned items is an error", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("missing", func(number int) (map[string]interface{}, error) {
			if number == 1 {
				return withTotal(fullPage("a"), int64(250)), nil
			}
			return withTotal(fullPage("b"), int64(150)), nil
		})
		if err == nil || object != nil || !strings.Contains(err.Error(), "smaller than") {
			t.Fatalf("expected a TotalCount contradiction error, got %#v %v", object, err)
		}
	})

	t.Run("decreased total count cannot complete a scan declared larger", func(t *testing.T) {
		calls := 0
		object, err := paiWorkspaceResourceFindResource("missing", func(number int) (map[string]interface{}, error) {
			calls++
			switch number {
			case 1:
				return withTotal(fullPage("a"), int64(250)), nil
			case 2:
				return withTotal(page("b-1", "b-2"), int64(150)), nil
			default:
				return withTotal(page(), int64(150)), nil
			}
		})
		if err == nil || object != nil || !strings.Contains(err.Error(), "empty page") {
			t.Fatalf("expected an incomplete scan error, got %#v %v calls=%d", object, err, calls)
		}
	})

	t.Run("page budget exhaustion is an error", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("missing", func(number int) (map[string]interface{}, error) {
			return withTotal(fullPage("a"), int64(paiWorkspaceResourceListMaxPages*paiWorkspaceResourceListPageSize+1)), nil
		})
		if err == nil || object != nil || !strings.Contains(err.Error(), "did not complete") {
			t.Fatalf("expected a page budget error, got %#v %v", object, err)
		}
	})

	t.Run("empty page contradicting total count is an error", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("missing", func(number int) (map[string]interface{}, error) {
			if number == 1 {
				return withTotal(fullPage("a"), int64(250)), nil
			}
			return withTotal(page(), int64(150)), nil
		})
		if err == nil || object != nil || !strings.Contains(err.Error(), "empty page") {
			t.Fatalf("expected an incomplete scan error, got %#v %v", object, err)
		}
	})

	t.Run("short page with remaining total count keeps scanning", func(t *testing.T) {
		calls := 0
		object, err := paiWorkspaceResourceFindResource("target", func(number int) (map[string]interface{}, error) {
			calls++
			if number == 1 {
				return withTotal(page("a-1"), int64(3)), nil
			}
			return withTotal(page("target"), int64(3)), nil
		})
		if err != nil || object == nil || object["Id"] != "target" || calls != 2 {
			t.Fatalf("expected the target after the short page, got %#v %v calls=%d", object, err, calls)
		}
	})

	t.Run("short page without total count requires an empty confirmation", func(t *testing.T) {
		calls := 0
		object, err := paiWorkspaceResourceFindResource("missing", func(number int) (map[string]interface{}, error) {
			calls++
			switch number {
			case 1:
				return fullPage("a"), nil
			case 2:
				return page("a-1"), nil
			default:
				return page(), nil
			}
		})
		if err != nil || object != nil || calls != 3 {
			t.Fatalf("expected the scan to confirm the end on page 3, got %#v %v calls=%d", object, err, calls)
		}
	})

	t.Run("fetch error is returned", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("target", func(number int) (map[string]interface{}, error) {
			return nil, fmt.Errorf("boom")
		})
		if err == nil || object != nil {
			t.Fatalf("expected the fetch error, got %#v %v", object, err)
		}
	})
}

func TestUnitPaiWorkspaceResourceInspectGroupMembers(t *testing.T) {
	entry := func(id, group string) map[string]interface{} {
		return map[string]interface{}{"Id": id, "GroupName": group}
	}
	page := func(total int, entries ...map[string]interface{}) map[string]interface{} {
		items := make([]interface{}, 0, len(entries))
		for _, item := range entries {
			items = append(items, item)
		}
		response := map[string]interface{}{"Resources": items}
		if total >= 0 {
			response["TotalCount"] = int64(total)
		}
		return response
	}

	t.Run("target present and sole member", func(t *testing.T) {
		members, err := paiWorkspaceResourceInspectGroupMembers("grp", "target", func(int) (map[string]interface{}, error) {
			return page(1, entry("target", "grp")), nil
		})
		if err != nil || !members.TargetFound || members.Count != 1 {
			t.Fatalf("expected the sole target member, got %#v %v", members, err)
		}
	})

	t.Run("target absent leaves sibling untouched", func(t *testing.T) {
		members, err := paiWorkspaceResourceInspectGroupMembers("grp", "target", func(int) (map[string]interface{}, error) {
			return page(1, entry("sibling", "grp")), nil
		})
		if err != nil || members.TargetFound || members.Count != 1 {
			t.Fatalf("expected the sibling to be counted without the target, got %#v %v", members, err)
		}
	})

	t.Run("sibling on a later page is counted", func(t *testing.T) {
		members, err := paiWorkspaceResourceInspectGroupMembers("grp", "target", func(number int) (map[string]interface{}, error) {
			if number == 1 {
				return page(3, entry("target", "grp"), entry("other", "other")), nil
			}
			return page(3, entry("sibling", "grp")), nil
		})
		if err != nil || !members.TargetFound || members.Count != 2 {
			t.Fatalf("expected two members including the target, got %#v %v", members, err)
		}
	})

	t.Run("short page with remaining total count continues", func(t *testing.T) {
		members, err := paiWorkspaceResourceInspectGroupMembers("grp", "target", func(number int) (map[string]interface{}, error) {
			if number == 1 {
				return page(3, entry("target", "grp")), nil
			}
			return page(3, entry("s1", "grp"), entry("s2", "grp")), nil
		})
		if err != nil || !members.TargetFound || members.Count != 3 {
			t.Fatalf("expected three members across pages, got %#v %v", members, err)
		}
	})

	t.Run("empty page contradicting total count is an error", func(t *testing.T) {
		members, err := paiWorkspaceResourceInspectGroupMembers("grp", "target", func(number int) (map[string]interface{}, error) {
			if number == 1 {
				return page(2, entry("sibling", "grp")), nil
			}
			return page(2), nil
		})
		if err == nil || members.Count != 0 {
			t.Fatalf("expected an incomplete scan error, got %#v %v", members, err)
		}
	})

	t.Run("page budget exhaustion fails closed", func(t *testing.T) {
		members, err := paiWorkspaceResourceInspectGroupMembers("grp", "target", func(int) (map[string]interface{}, error) {
			items := make([]interface{}, 0, paiWorkspaceResourceListPageSize)
			for i := 0; i < paiWorkspaceResourceListPageSize; i++ {
				items = append(items, map[string]interface{}{"Id": fmt.Sprintf("other-%d", i), "GroupName": "other"})
			}
			return map[string]interface{}{
				"Resources":  items,
				"TotalCount": int64(paiWorkspaceResourceListMaxPages*paiWorkspaceResourceListPageSize + 1),
			}, nil
		})
		if err == nil || members.Count != 0 {
			t.Fatalf("expected a fail-closed error, got %#v %v", members, err)
		}
	})

	t.Run("fetch error is returned", func(t *testing.T) {
		if _, err := paiWorkspaceResourceInspectGroupMembers("grp", "target", func(int) (map[string]interface{}, error) {
			return nil, fmt.Errorf("boom")
		}); err == nil {
			t.Fatal("expected the fetch error")
		}
	})
}

func TestUnitPaiWorkspaceResourceCreateOutcomeUncertain(t *testing.T) {
	if !paiWorkspaceResourceCreateOutcomeUncertain(nil) {
		t.Fatal("a missing create id must be treated as an uncertain outcome")
	}
	if !paiWorkspaceResourceCreateOutcomeUncertain(&tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("500")}) {
		t.Fatal("a 5xx create failure must be treated as uncertain")
	}
	if !paiWorkspaceResourceCreateOutcomeUncertain(fmt.Errorf("connection reset")) {
		t.Fatal("a transport error must be treated as uncertain")
	}
	if !paiWorkspaceResourceCreateOutcomeUncertain(&tea.SDKError{StatusCode: tea.Int(408), Code: tea.String("408")}) {
		t.Fatal("a request timeout must be treated as uncertain")
	}
	if paiWorkspaceResourceCreateOutcomeUncertain(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("1101091004")}) {
		t.Fatal("a definitive 4xx business rejection must not be treated as uncertain")
	}
	if paiWorkspaceResourceCreateOutcomeUncertain(&tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("1101091004")}) {
		t.Fatal("a duplicate-name business code must stay definitive even when carried on a 5xx response")
	}
	if paiWorkspaceResourceCreateOutcomeUncertain(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("100700008")}) {
		t.Fatal("a permission rejection must not be treated as uncertain")
	}
}

func TestUnitPaiWorkspaceResourceIsMissing(t *testing.T) {
	notFound := &tea.SDKError{Code: tea.String("100400027"), Message: tea.String("Workspace not exists"), StatusCode: tea.Int(404)}
	if !paiWorkspaceResourceIsMissing(notFound) {
		t.Fatal("expected a 404 workspace error to be treated as missing")
	}
	badRequest := &tea.SDKError{Code: tea.String("400"), Message: tea.String("bad request"), StatusCode: tea.Int(400)}
	if paiWorkspaceResourceIsMissing(badRequest) {
		t.Fatal("a non-404 error must not be treated as missing")
	}
	// The same error code without a 404 status is still the documented
	// parent-workspace-missing code.
	codeOnly := &tea.SDKError{Code: tea.String("100400027"), Message: tea.String("Workspace not exists"), StatusCode: tea.Int(400)}
	if !paiWorkspaceResourceIsMissing(codeOnly) {
		t.Fatal("expected 100400027 to be treated as missing")
	}
	// Permission and workspace-membership failures also return HTTP 404 but must
	// surface as errors instead of dropping live state or hiding a failed delete.
	noPermission := &tea.SDKError{Code: tea.String("100700008"), Message: tea.String("No permission"), StatusCode: tea.Int(404)}
	if paiWorkspaceResourceIsMissing(noPermission) {
		t.Fatal("100700008 (No permission) must not be treated as missing")
	}
	notMember := &tea.SDKError{Code: tea.String("100600006"), Message: tea.String("Workspace member not found"), StatusCode: tea.Int(404)}
	if paiWorkspaceResourceIsMissing(notMember) {
		t.Fatal("100600006 (Workspace member not found) must not be treated as missing")
	}
	genericNotFound := &tea.SDKError{StatusCode: tea.Int(404)}
	if !paiWorkspaceResourceIsMissing(genericNotFound) {
		t.Fatal("a generic 404 without a business code must be treated as missing")
	}
	wrapped := fmt.Errorf("calling ListResources: %w", noPermission)
	if paiWorkspaceResourceIsMissing(wrapped) {
		t.Fatal("a wrapped permission 404 must not be treated as missing")
	}
	if paiWorkspaceResourceIsMissing(nil) {
		t.Fatal("nil must not be treated as missing")
	}
}

func TestUnitPaiWorkspaceResourceRequestBuilders(t *testing.T) {
	plan := paiWorkspaceResourceResourceModel{
		WorkspaceId:  types.StringValue("ws-1"),
		ResourceType: types.StringValue("DLC"),
		Name:         types.StringValue("name-1"),
		EnvType:      types.StringValue("prod"),
		GroupName:    types.StringValue("grp-1"),
		Spec:         types.MapValueMust(types.StringType, map[string]attr.Value{"clusterType": types.StringValue("share")}),
	}
	body, err := paiWorkspaceResourceCreateBody(plan)
	if err != nil {
		t.Fatal(err)
	}
	if body["Option"] != "CreateAndAttach" {
		t.Fatalf("unexpected DLC option %v", body["Option"])
	}
	resources, ok := body["Resources"].([]interface{})
	if !ok || len(resources) != 1 {
		t.Fatalf("unexpected resources payload %#v", body["Resources"])
	}
	item := resources[0].(map[string]interface{})
	if item["Name"] != "name-1" || item["EnvType"] != "prod" || item["GroupName"] != "grp-1" || item["ResourceType"] != "DLC" || item["WorkspaceId"] != "ws-1" {
		t.Fatalf("unexpected create item %#v", item)
	}
	if spec, _ := item["Spec"].(map[string]interface{}); spec["clusterType"] != "share" {
		t.Fatalf("unexpected create spec %#v", item["Spec"])
	}

	maxComputePlan := plan
	maxComputePlan.ResourceType = types.StringValue("MaxCompute")
	maxComputeBody, err := paiWorkspaceResourceCreateBody(maxComputePlan)
	if err != nil {
		t.Fatal(err)
	}
	if maxComputeBody["Option"] != "Attach" {
		t.Fatalf("unexpected MaxCompute option %v", maxComputeBody["Option"])
	}

	if got := paiWorkspaceResourceListQuery("ws-1", "DLC", 2); mapValue(got, "WorkspaceId") != "ws-1" ||
		mapValue(got, "Option") != "ListResourceByWorkspace" ||
		mapValue(got, "ResourceTypes") != "DLC" ||
		mapValue(got, "PageNumber") != "2" ||
		mapValue(got, "PageSize") != "100" {
		t.Fatalf("unexpected list query values")
	}

	dlcDelete := paiWorkspaceResourceDeleteQuery("DLC", "res-1", "grp-1")
	if mapValue(dlcDelete, "Option") != "DetachAndDelete" || mapValue(dlcDelete, "GroupName") != "grp-1" || dlcDelete["ResourceIds"] != nil {
		t.Fatalf("unexpected DLC delete query")
	}
	attachDelete := paiWorkspaceResourceDeleteQuery("MaxCompute", "res-1", "grp-1")
	if mapValue(attachDelete, "Option") != "Detach" || mapValue(attachDelete, "GroupName") != "grp-1" {
		t.Fatalf("unexpected MaxCompute delete query")
	}
	selfManagedDelete := paiWorkspaceResourceDeleteQuery("SelfManagedAckPro", "res-1", "grp-1")
	if mapValue(selfManagedDelete, "Option") != "Detach" || mapValue(selfManagedDelete, "ResourceIds") != "res-1" || selfManagedDelete["GroupName"] != nil {
		t.Fatalf("unexpected SelfManaged delete query")
	}

	uploadPlan := plan
	uploadPlan.Spec = types.MapValueMust(types.StringType, map[string]attr.Value{"clusterType": types.StringValue("private")})
	dlcUpdate, err := paiWorkspaceResourceUpdateBody(uploadPlan, plan, "DLC", "res-1")
	if err != nil {
		t.Fatal(err)
	}
	if dlcUpdate["ResourceType"] != "DLC" || dlcUpdate["GroupName"] != "grp-1" || dlcUpdate["ResourceIds"] != nil {
		t.Fatalf("unexpected DLC update locator %#v", dlcUpdate)
	}
	if spec, _ := dlcUpdate["Spec"].(map[string]interface{}); spec["clusterType"] != "private" {
		t.Fatalf("unexpected DLC update spec %#v", dlcUpdate["Spec"])
	}

	acsUpdate, err := paiWorkspaceResourceUpdateBody(uploadPlan, plan, "ACS", "res-1")
	if err != nil {
		t.Fatal(err)
	}
	if ids, ok := acsUpdate["ResourceIds"].([]string); !ok || len(ids) != 1 || ids[0] != "res-1" {
		t.Fatalf("unexpected ACS update locator %#v", acsUpdate["ResourceIds"])
	}
	if _, hasGroup := acsUpdate["GroupName"]; hasGroup {
		t.Fatalf("ACS update must not send GroupName: %#v", acsUpdate)
	}

	missingPlan := uploadPlan
	missingPlan.GroupName = types.StringNull()
	missingState := plan
	missingState.GroupName = types.StringNull()
	if _, err := paiWorkspaceResourceUpdateBody(missingPlan, missingState, "DLC", "res-1"); err == nil || !strings.Contains(err.Error(), "group_name") {
		t.Fatalf("expected a group_name locator error, got %v", err)
	}
}

// TestUnitPaiWorkspaceResourceWireSerialization sends the exact maps built for
// Create, List and Delete through tea-roa v1.3.4 to a local capture server, so the
// final HTTP method, path, query and JSON body are observed instead of the
// pre-serialization request map.
func TestUnitPaiWorkspaceResourceWireSerialization(t *testing.T) {
	t.Setenv("HTTP_PROXY", "")
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("NO_PROXY", "*")

	type wireRequest struct {
		method string
		path   string
		query  url.Values
		body   map[string]interface{}
	}
	var captured []wireRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		request := wireRequest{method: r.Method, path: r.URL.Path, query: r.URL.Query()}
		if r.Body != nil {
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err.Error() != "EOF" {
				t.Errorf("decoding request body: %v", err)
			}
			request.body = body
		}
		captured = append(captured, request)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"r-1","Resources":[{"Id":"res-1"}],"TotalCount":1}`))
	}))
	defer server.Close()

	config := &roa.Config{}
	config.SetAccessKeyId("test-access-key")
	config.SetAccessKeySecret("test-secret-key")
	config.SetProtocol("HTTP")
	config.SetEndpoint(strings.TrimPrefix(server.URL, "http://"))
	client, err := roa.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	runtime := &util.RuntimeOptions{Autoretry: tea.Bool(false)}

	plan := paiWorkspaceResourceResourceModel{
		WorkspaceId:  types.StringValue("ws-1"),
		ResourceType: types.StringValue("DLC"),
		Name:         types.StringValue("name-1"),
		EnvType:      types.StringValue("prod"),
		GroupName:    types.StringValue("grp-1"),
		Spec:         types.MapValueMust(types.StringType, map[string]attr.Value{"clusterType": types.StringValue("share")}),
	}
	createBody, err := paiWorkspaceResourceCreateBody(plan)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.DoRequestWithAction(tea.String("CreateWorkspaceResource"), tea.String("2021-02-04"), nil,
		tea.String(http.MethodPost), tea.String("AK"), tea.String("/api/v1/workspaces/ws-1/resources"),
		nil, nil, createBody, runtime); err != nil {
		t.Fatal(err)
	}
	if _, err := client.DoRequestWithAction(tea.String("ListResources"), tea.String("2021-02-04"), nil,
		tea.String(http.MethodGet), tea.String("AK"), tea.String("/api/v1/resources"),
		paiWorkspaceResourceListQuery("ws-1", "DLC", 2), nil, nil, runtime); err != nil {
		t.Fatal(err)
	}
	deleteQuery := paiWorkspaceResourceDeleteQuery("DLC", "res-1", "grp-1")
	if _, err := client.DoRequestWithAction(tea.String("DeleteWorkspaceResource"), tea.String("2021-02-04"), nil,
		tea.String(http.MethodDelete), tea.String("AK"), tea.String("/api/v1/workspaces/ws-1/resources"),
		deleteQuery, nil, nil, runtime); err != nil {
		t.Fatal(err)
	}
	updatePlan := plan
	updatePlan.Spec = types.MapValueMust(types.StringType, map[string]attr.Value{"clusterType": types.StringValue("private")})
	updateBody, err := paiWorkspaceResourceUpdateBody(updatePlan, plan, "DLC", "res-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.DoRequestWithAction(tea.String("UpdateWorkspaceResource"), tea.String("2021-02-04"), nil,
		tea.String(http.MethodPut), tea.String("AK"), tea.String("/api/v1/workspaces/ws-1/resources"),
		nil, nil, updateBody, runtime); err != nil {
		t.Fatal(err)
	}

	if len(captured) != 4 {
		t.Fatalf("expected 4 captured requests, got %d", len(captured))
	}

	create := captured[0]
	if create.method != http.MethodPost || create.path != "/api/v1/workspaces/ws-1/resources" {
		t.Fatalf("unexpected create wire %s %s", create.method, create.path)
	}
	if create.body["Option"] != "CreateAndAttach" {
		t.Fatalf("create wire Option = %v", create.body["Option"])
	}
	resources, _ := create.body["Resources"].([]interface{})
	if len(resources) != 1 {
		t.Fatalf("create wire Resources = %#v", create.body["Resources"])
	}
	item, _ := resources[0].(map[string]interface{})
	spec, _ := item["Spec"].(map[string]interface{})
	if spec["clusterType"] != "share" || item["GroupName"] != "grp-1" {
		t.Fatalf("create wire item = %#v", item)
	}

	list := captured[1]
	if list.method != http.MethodGet || list.path != "/api/v1/resources" {
		t.Fatalf("unexpected list wire %s %s", list.method, list.path)
	}
	for key, want := range map[string]string{
		"WorkspaceId": "ws-1", "Option": "ListResourceByWorkspace",
		"ResourceTypes": "DLC", "PageNumber": "2", "PageSize": "100",
	} {
		if got := list.query.Get(key); got != want {
			t.Fatalf("list wire %s = %q, want %q", key, got, want)
		}
	}

	del := captured[2]
	if del.method != http.MethodDelete || del.path != "/api/v1/workspaces/ws-1/resources" {
		t.Fatalf("unexpected delete wire %s %s", del.method, del.path)
	}
	for key, want := range map[string]string{
		"Option": "DetachAndDelete", "ResourceType": "DLC", "GroupName": "grp-1",
	} {
		if got := del.query.Get(key); got != want {
			t.Fatalf("delete wire %s = %q, want %q", key, got, want)
		}
	}
	if del.query.Get("ResourceIds") != "" {
		t.Fatalf("delete wire must not send ResourceIds for DLC: %q", del.query.Get("ResourceIds"))
	}

	upd := captured[3]
	if upd.method != http.MethodPut || upd.path != "/api/v1/workspaces/ws-1/resources" {
		t.Fatalf("unexpected update wire %s %s", upd.method, upd.path)
	}
	if upd.body["ResourceType"] != "DLC" || upd.body["GroupName"] != "grp-1" || upd.body["ResourceIds"] != nil {
		t.Fatalf("update wire locator = %#v", upd.body)
	}
	updateSpec, _ := upd.body["Spec"].(map[string]interface{})
	if updateSpec["clusterType"] != "private" {
		t.Fatalf("update wire spec = %#v", upd.body["Spec"])
	}
}

func TestUnitPaiWorkspaceResourceSchemaPlanModifiers(t *testing.T) {
	var response resource.SchemaResponse
	(&paiWorkspaceResourceResource{}).Schema(context.Background(), resource.SchemaRequest{}, &response)
	planModifierTypes := func(name string) []string {
		attribute, ok := response.Schema.Attributes[name]
		if !ok {
			t.Fatalf("attribute %q is missing from the schema", name)
		}
		var modifiers []string
		switch typed := attribute.(type) {
		case schema.StringAttribute:
			for _, modifier := range typed.PlanModifiers {
				modifiers = append(modifiers, fmt.Sprintf("%T", modifier))
			}
		case schema.MapAttribute:
			for _, modifier := range typed.PlanModifiers {
				modifiers = append(modifiers, fmt.Sprintf("%T", modifier))
			}
		default:
			t.Fatalf("attribute %q has unexpected type %T", name, attribute)
		}
		return modifiers
	}
	hasRequiresReplace := func(modifiers []string) bool {
		for _, modifier := range modifiers {
			if strings.Contains(modifier, "requiresReplace") {
				return true
			}
		}
		return false
	}
	for _, name := range []string{"workspace_id", "resource_type", "name", "env_type", "group_name"} {
		if !hasRequiresReplace(planModifierTypes(name)) {
			t.Fatalf("attribute %q must stay create-only (RequiresReplace)", name)
		}
	}
	// spec is updated in place through UpdateWorkspaceResource instead of being
	// replaced, so it must not carry RequiresReplace.
	if hasRequiresReplace(planModifierTypes("spec")) {
		t.Fatalf("spec must not be RequiresReplace: %v", planModifierTypes("spec"))
	}
	groupName, ok := response.Schema.Attributes["group_name"].(schema.StringAttribute)
	if !ok || len(groupName.Validators) == 0 {
		t.Fatal("group_name must validate an explicit empty string")
	}
}

func TestUnitPaiWorkspaceResourceGroupNameValidator(t *testing.T) {
	validatorInstance := paiWorkspaceResourceNonEmptyStringValidator{}
	for _, tc := range []struct {
		name        string
		value       types.String
		expectError bool
	}{
		{"empty string", types.StringValue(""), true},
		{"whitespace only", types.StringValue("   "), true},
		{"non-empty", types.StringValue("grp-1"), false},
		{"omitted", types.StringNull(), false},
		{"unknown computed", types.StringUnknown(), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := validator.StringRequest{ConfigValue: tc.value}
			response := &validator.StringResponse{}
			validatorInstance.ValidateString(context.Background(), request, response)
			if response.Diagnostics.HasError() != tc.expectError {
				t.Fatalf("expected error=%v, got diagnostics %v", tc.expectError, response.Diagnostics)
			}
		})
	}
}

func paiWorkspaceResourceUnitSpec(t *testing.T, values map[string]string) tftypes.Value {
	t.Helper()
	elements := make(map[string]attr.Value, len(values))
	for key, value := range values {
		elements[key] = types.StringValue(value)
	}
	spec := types.MapValueMust(types.StringType, elements)
	raw, err := spec.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatalf("building spec value: %v", err)
	}
	return raw
}

func paiWorkspaceResourceUnitResource(t *testing.T, apiClient *client.AliyunClient) resource.Resource {
	t.Helper()
	r := NewPaiWorkspaceResourceResource()
	configurable, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp resource.ConfigureResponse
	configurable.Configure(context.Background(), resource.ConfigureRequest{ProviderData: apiClient}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func paiWorkspaceResourceUnitObject(t *testing.T, objType tftypes.Object, id string, spec map[string]string) tftypes.Value {
	t.Helper()
	identity := interface{}(configUnitUnknown{})
	resourceIdentity := interface{}(configUnitUnknown{})
	if id != "" {
		identity = id
		resourceIdentity = "res-1"
	}
	attributes := map[string]interface{}{
		"id": identity, "workspace_id": "ws-1", "resource_type": "DLC", "resource_id": resourceIdentity,
		"name": "name-1", "env_type": "prod", "group_name": "grp-1",
	}
	if spec != nil {
		attributes["spec"] = paiWorkspaceResourceUnitSpec(t, spec)
	} else {
		attributes["spec"] = nil
	}
	return configUnitObject(t, objType, attributes)
}

func paiWorkspaceResourceUnitCreate(t *testing.T, r resource.Resource) *resource.CreateResponse {
	t.Helper()
	s, objType := configUnitSchema(t, r)
	raw := paiWorkspaceResourceUnitObject(t, objType, "", map[string]string{"clusterType": "share"})
	req := resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: raw}, Config: tfsdk.Config{Schema: s, Raw: raw}}
	resp := &resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: raw}}
	r.Create(context.Background(), req, resp)
	return resp
}

func paiWorkspaceResourceUnitUpdate(t *testing.T, r resource.Resource, oldSpec, newSpec map[string]string) *resource.UpdateResponse {
	t.Helper()
	s, objType := configUnitSchema(t, r)
	stateRaw := paiWorkspaceResourceUnitObject(t, objType, "ws-1:DLC:res-1", oldSpec)
	planRaw := paiWorkspaceResourceUnitObject(t, objType, "ws-1:DLC:res-1", newSpec)
	req := resource.UpdateRequest{Plan: tfsdk.Plan{Schema: s, Raw: planRaw}, State: tfsdk.State{Schema: s, Raw: stateRaw}}
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: stateRaw}}
	r.Update(context.Background(), req, resp)
	return resp
}

func paiWorkspaceResourceUnitDelete(t *testing.T, r resource.Resource) *resource.DeleteResponse {
	t.Helper()
	s, objType := configUnitSchema(t, r)
	stateRaw := paiWorkspaceResourceUnitObject(t, objType, "ws-1:DLC:res-1", map[string]string{"clusterType": "share"})
	resp := &resource.DeleteResponse{State: tfsdk.State{Schema: s, Raw: stateRaw}}
	r.Delete(context.Background(), resource.DeleteRequest{State: tfsdk.State{Schema: s, Raw: stateRaw}}, resp)
	return resp
}

func paiWorkspaceResourceUnitStateSpec(t *testing.T, state tfsdk.State) types.Map {
	t.Helper()
	var spec types.Map
	if diags := state.GetAttribute(context.Background(), path.Root("spec"), &spec); diags.HasError() {
		t.Fatalf("reading state spec: %v", diags)
	}
	return spec
}

func paiWorkspaceResourceUnitExpectedModel(id string, specValues map[string]string) paiWorkspaceResourceResourceModel {
	spec := types.MapNull(types.StringType)
	if specValues != nil {
		elements := make(map[string]attr.Value, len(specValues))
		for key, value := range specValues {
			elements[key] = types.StringValue(value)
		}
		spec = types.MapValueMust(types.StringType, elements)
	}
	return paiWorkspaceResourceResourceModel{
		Id:           types.StringValue(id),
		WorkspaceId:  types.StringValue("ws-1"),
		ResourceType: types.StringValue("DLC"),
		ResourceId:   types.StringValue("res-1"),
		Name:         types.StringValue("name-1"),
		EnvType:      types.StringValue("prod"),
		GroupName:    types.StringValue("grp-1"),
		Spec:         spec,
		IsDefault:    types.BoolNull(),
		CreateTime:   types.StringNull(),
	}
}

func paiWorkspaceResourceUnitStateModel(t *testing.T, state tfsdk.State) paiWorkspaceResourceResourceModel {
	t.Helper()
	var model paiWorkspaceResourceResourceModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading the full state model: %v", diags)
	}
	return model
}

func TestUnitPaiWorkspaceResourceCreateReadbackErrorKeepsIdentity(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"Resources": []interface{}{map[string]interface{}{"Id": "res-1"}}}
		}
		return http.StatusForbidden, map[string]interface{}{"Code": "100700008", "Message": "No permission"}
	})
	resp := paiWorkspaceResourceUnitCreate(t, paiWorkspaceResourceUnitResource(t, apiClient))
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "100700008") {
		t.Fatalf("expected the ListResources permission error, got %v", resp.Diagnostics)
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:DLC:res-1" {
		t.Fatalf("state id = %q, want the confirmed created identity", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "resource_id").ValueString(); got != "res-1" {
		t.Fatalf("state resource_id = %q, want res-1", got)
	}
	expected := paiWorkspaceResourceUnitExpectedModel("ws-1:DLC:res-1", map[string]string{"clusterType": "share"})
	if got := paiWorkspaceResourceUnitStateModel(t, resp.State); !reflect.DeepEqual(got, expected) {
		t.Fatalf("full state mismatch after read-back error:\n got: %#v\nwant: %#v", got, expected)
	}
	if posts := recorder.requests(http.MethodPost); len(posts) != 1 {
		t.Fatalf("POST requests = %#v, want exactly one create", posts)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GET requests = %#v, want one read-back", gets)
	}
}

func TestUnitPaiWorkspaceResourceCreateReadbackMissingKeepsIdentity(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"Resources": []interface{}{map[string]interface{}{"Id": "res-1"}}}
		}
		return http.StatusOK, map[string]interface{}{"Resources": []interface{}{}, "TotalCount": 0}
	})
	resp := paiWorkspaceResourceUnitCreate(t, paiWorkspaceResourceUnitResource(t, apiClient))
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "not returned by ListResources") {
		t.Fatalf("expected a missing read-back error, got %v", resp.Diagnostics)
	}
	expected := paiWorkspaceResourceUnitExpectedModel("ws-1:DLC:res-1", map[string]string{"clusterType": "share"})
	if got := paiWorkspaceResourceUnitStateModel(t, resp.State); !reflect.DeepEqual(got, expected) {
		t.Fatalf("full state mismatch after missing read-back:\n got: %#v\nwant: %#v", got, expected)
	}
	if posts := recorder.requests(http.MethodPost); len(posts) != 1 {
		t.Fatalf("POST requests = %#v, want exactly one create", posts)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("GET requests = %#v, want one complete read-back scan", gets)
	}
}

func TestUnitPaiWorkspaceResourceCreateUncertainDoesNotAdoptExternalBinding(t *testing.T) {
	for _, tc := range []struct {
		name       string
		postStatus int
		postBody   map[string]interface{}
	}{
		{"server error", http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "timeout"}},
		{"missing id", http.StatusOK, map[string]interface{}{"Resources": []interface{}{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				if method == http.MethodPost {
					return tc.postStatus, tc.postBody
				}
				return http.StatusOK, map[string]interface{}{
					"Resources":  []interface{}{map[string]interface{}{"Id": "external-res", "Name": "name-1", "EnvType": "prod", "GroupName": "external-group"}},
					"TotalCount": 1,
				}
			})
			r := paiWorkspaceResourceUnitResource(t, apiClient)
			resp := paiWorkspaceResourceUnitCreate(t, r)
			_, objType := configUnitSchema(t, r)
			expectedRaw := paiWorkspaceResourceUnitObject(t, objType, "", map[string]string{"clusterType": "share"})
			if !reflect.DeepEqual(resp.State.Raw, expectedRaw) {
				t.Fatal("an uncertain Create must not copy any external binding data into state")
			}
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "explicitly import") {
				t.Fatalf("expected an actionable ownership error, got %v", resp.Diagnostics)
			}
			id := configUnitStringAttribute(t, resp.State, "id")
			if !id.IsUnknown() && !id.IsNull() {
				t.Fatalf("an external binding must not be adopted into state, got id %q", id.ValueString())
			}
			if posts := recorder.requests(http.MethodPost); len(posts) != 1 {
				t.Fatalf("POST requests = %#v, want exactly one create attempt", posts)
			}
			if gets := recorder.requests(http.MethodGet); len(gets) != 0 {
				t.Fatalf("an unverified name match must not trigger adoption reads, got %#v", gets)
			}
		})
	}
}

func TestUnitPaiWorkspaceResourceReadMatchesScalarResourceId(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   interface{}
	}{
		{"string", "101"},
		{"json number", json.Number("101")},
		{"float64", float64(101)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{
					"Resources": []interface{}{map[string]interface{}{
						"Id": tc.id, "Name": "name-1", "EnvType": "prod", "GroupName": "grp-1",
						"Spec": map[string]interface{}{"clusterType": "share"},
					}},
					"TotalCount": 1,
				}
			})
			r := paiWorkspaceResourceUnitResource(t, apiClient)
			s, objType := configUnitSchema(t, r)
			stateRaw := configUnitObject(t, objType, map[string]interface{}{
				"id": "ws-1:DLC:101", "workspace_id": "ws-1", "resource_type": "DLC", "resource_id": "101",
				"name": "name-1", "env_type": "prod", "group_name": "grp-1",
				"spec": paiWorkspaceResourceUnitSpec(t, map[string]string{"clusterType": "share"}),
			})
			resp := &resource.ReadResponse{State: tfsdk.State{Schema: s, Raw: stateRaw}}
			r.Read(context.Background(), resource.ReadRequest{State: tfsdk.State{Schema: s, Raw: stateRaw}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics = %v", resp.Diagnostics)
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("a numeric wire Id must not remove an existing binding from state")
			}
			expected := paiWorkspaceResourceUnitExpectedModel("ws-1:DLC:101", map[string]string{"clusterType": "share"})
			expected.ResourceId = types.StringValue("101")
			if got := paiWorkspaceResourceUnitStateModel(t, resp.State); !reflect.DeepEqual(got, expected) {
				t.Fatalf("full Read state mismatch for %T Id:\n got: %#v\nwant: %#v", tc.id, got, expected)
			}
			if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
				t.Fatalf("GET requests = %#v, want one read", gets)
			}
		})
	}
}

func TestUnitPaiWorkspaceResourceUpdateReadbackPreservesPlan(t *testing.T) {
	for _, tc := range []struct {
		name        string
		remoteSpec  map[string]interface{}
		expectError bool
	}{
		{"matching remote", map[string]interface{}{"clusterType": "private", "displayName": "planned", "serverOwned": "ignored"}, false},
		{"normalized remote value", map[string]interface{}{"clusterType": "private", "displayName": "normalized"}, true},
		{"missing configured key", map[string]interface{}{"clusterType": "private"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gets := 0
			apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				switch method {
				case http.MethodPut:
					return http.StatusOK, map[string]interface{}{"ResourceIds": []string{"res-1"}}
				case http.MethodGet:
					gets++
					if gets == 1 {
						return http.StatusOK, map[string]interface{}{
							"Resources":  []interface{}{map[string]interface{}{"Id": "res-1", "GroupName": "grp-1", "Spec": map[string]interface{}{"clusterType": "share"}}},
							"TotalCount": 1,
						}
					}
					return http.StatusOK, map[string]interface{}{"Resources": []interface{}{map[string]interface{}{
						"Id": "res-1", "GroupName": "grp-1", "IsDefault": true, "GmtCreateTime": "2026-01-02T03:04:05Z", "Spec": tc.remoteSpec,
					}}, "TotalCount": 1}
				default:
					return http.StatusBadRequest, nil
				}
			})
			oldSpec := map[string]string{"clusterType": "share"}
			newSpec := map[string]string{"clusterType": "private", "displayName": "planned"}
			resp := paiWorkspaceResourceUnitUpdate(t, paiWorkspaceResourceUnitResource(t, apiClient), oldSpec, newSpec)
			if resp.Diagnostics.HasError() != tc.expectError {
				t.Fatalf("Update error = %v, want error=%v; diagnostics: %v", resp.Diagnostics.HasError(), tc.expectError, resp.Diagnostics)
			}
			spec := paiWorkspaceResourceUnitStateSpec(t, resp.State).Elements()
			if got := spec["displayName"].(types.String).ValueString(); got != "planned" {
				t.Fatalf("state displayName = %q, want the plan value preserved", got)
			}
			if _, found := spec["serverOwned"]; found {
				t.Fatal("server-owned keys must not leak into configured state")
			}
			if got := configUnitStringAttribute(t, resp.State, "create_time"); !got.IsNull() {
				t.Fatalf("known null create_time must stay null, got %v", got)
			}
			var isDefault types.Bool
			if diags := resp.State.GetAttribute(context.Background(), path.Root("is_default"), &isDefault); diags.HasError() {
				t.Fatalf("reading is_default: %v", diags)
			}
			if !isDefault.IsNull() {
				t.Fatalf("known null is_default must stay null, got %v", isDefault)
			}
			expected := paiWorkspaceResourceUnitExpectedModel("ws-1:DLC:res-1", newSpec)
			if got := paiWorkspaceResourceUnitStateModel(t, resp.State); !reflect.DeepEqual(got, expected) {
				t.Fatalf("full Update state does not preserve the plan:\n got: %#v\nwant: %#v", got, expected)
			}
			if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
				t.Fatalf("PUT requests = %#v, want exactly one update", puts)
			}
			if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
				t.Fatalf("GET requests = %#v, want the guard read and result read-back", gets)
			}
		})
	}
}

func TestUnitPaiWorkspaceResourceUpdatePreservesNullIdentity(t *testing.T) {
	for _, tc := range []struct {
		name       string
		attributes map[string]interface{}
		nullField  string
	}{
		{"null resource_id", map[string]interface{}{"id": "ws-1:DLC:res-1", "resource_id": nil}, "resource_id"},
		{"null id", map[string]interface{}{"id": nil, "resource_id": "res-1"}, "id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gets := 0
			apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				switch method {
				case http.MethodPut:
					return http.StatusOK, map[string]interface{}{"ResourceIds": []string{"res-1"}}
				case http.MethodGet:
					gets++
					spec := map[string]interface{}{"clusterType": "share"}
					if gets > 1 {
						spec = map[string]interface{}{"clusterType": "private"}
					}
					return http.StatusOK, map[string]interface{}{"Resources": []interface{}{map[string]interface{}{"Id": "res-1", "GroupName": "grp-1", "Spec": spec}}, "TotalCount": 1}
				default:
					return http.StatusBadRequest, nil
				}
			})
			r := paiWorkspaceResourceUnitResource(t, apiClient)
			s, objType := configUnitSchema(t, r)
			attributes := map[string]interface{}{
				"workspace_id": "ws-1", "resource_type": "DLC", "name": "name-1", "env_type": "prod", "group_name": "grp-1",
				"spec": paiWorkspaceResourceUnitSpec(t, map[string]string{"clusterType": "private"}),
			}
			for key, value := range tc.attributes {
				attributes[key] = value
			}
			raw := configUnitObject(t, objType, attributes)
			resp := &resource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: raw}}
			r.Update(context.Background(), resource.UpdateRequest{Plan: tfsdk.Plan{Schema: s, Raw: raw}, State: tfsdk.State{Schema: s, Raw: raw}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Update diagnostics = %v", resp.Diagnostics)
			}
			expected := paiWorkspaceResourceUnitExpectedModel("ws-1:DLC:res-1", map[string]string{"clusterType": "private"})
			switch tc.nullField {
			case "id":
				expected.Id = types.StringNull()
			case "resource_id":
				expected.ResourceId = types.StringNull()
			}
			if got := paiWorkspaceResourceUnitStateModel(t, resp.State); !reflect.DeepEqual(got, expected) {
				t.Fatalf("null identity was not preserved:\n got: %#v\nwant: %#v", got, expected)
			}
			if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
				t.Fatalf("PUT requests = %#v, want exactly one update", puts)
			}
			if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
				t.Fatalf("GET requests = %#v, want guard and result read-back", gets)
			}
		})
	}
}

func TestUnitPaiWorkspaceResourceUpdateReadbackFillsUnknownComputed(t *testing.T) {
	gets := 0
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		switch method {
		case http.MethodPut:
			return http.StatusOK, map[string]interface{}{"ResourceIds": []string{"res-1"}}
		case http.MethodGet:
			gets++
			return http.StatusOK, map[string]interface{}{"Resources": []interface{}{map[string]interface{}{
				"Id": "res-1", "GroupName": "grp-1", "IsDefault": true, "GmtCreateTime": "2026-01-02T03:04:05Z",
				"Spec": map[string]interface{}{"clusterType": "private"},
			}}, "TotalCount": 1}
		default:
			return http.StatusBadRequest, nil
		}
	})
	r := paiWorkspaceResourceUnitResource(t, apiClient)
	s, objType := configUnitSchema(t, r)
	stateRaw := paiWorkspaceResourceUnitObject(t, objType, "ws-1:DLC:res-1", map[string]string{"clusterType": "share"})
	planRaw := configUnitObject(t, objType, map[string]interface{}{
		"id": configUnitUnknown{}, "workspace_id": "ws-1", "resource_type": "DLC", "resource_id": configUnitUnknown{},
		"name": "name-1", "env_type": "prod", "group_name": configUnitUnknown{}, "is_default": configUnitUnknown{}, "create_time": configUnitUnknown{},
		"spec": paiWorkspaceResourceUnitSpec(t, map[string]string{"clusterType": "private"}),
	})
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: stateRaw}}
	r.Update(context.Background(), resource.UpdateRequest{Plan: tfsdk.Plan{Schema: s, Raw: planRaw}, State: tfsdk.State{Schema: s, Raw: stateRaw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics = %v", resp.Diagnostics)
	}
	if got := configUnitStringAttribute(t, resp.State, "group_name").ValueString(); got != "grp-1" {
		t.Fatalf("unknown group_name = %q, want read-back grp-1", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "create_time").ValueString(); got != "2026-01-02T03:04:05Z" {
		t.Fatalf("unknown create_time = %q, want the read-back value", got)
	}
	var isDefault types.Bool
	if diags := resp.State.GetAttribute(context.Background(), path.Root("is_default"), &isDefault); diags.HasError() {
		t.Fatalf("reading is_default: %v", diags)
	}
	if !isDefault.ValueBool() {
		t.Fatal("unknown is_default must be filled from the read-back")
	}
	expected := paiWorkspaceResourceUnitExpectedModel("ws-1:DLC:res-1", map[string]string{"clusterType": "private"})
	expected.IsDefault = types.BoolValue(true)
	expected.CreateTime = types.StringValue("2026-01-02T03:04:05Z")
	if got := paiWorkspaceResourceUnitStateModel(t, resp.State); !reflect.DeepEqual(got, expected) {
		t.Fatalf("unknown fields were not filled without changing other plan fields:\n got: %#v\nwant: %#v", got, expected)
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:DLC:res-1" {
		t.Fatalf("unknown id = %q, want the confirmed composite identity", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "resource_id").ValueString(); got != "res-1" {
		t.Fatalf("unknown resource_id = %q, want res-1", got)
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("PUT requests = %#v, want exactly one update", puts)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
		t.Fatalf("GET requests = %#v, want guard and result read-back", gets)
	}
}

func TestUnitPaiWorkspaceResourceUpdateReadbackErrorKeepsIdentity(t *testing.T) {
	gets := 0
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		switch method {
		case http.MethodPut:
			return http.StatusOK, map[string]interface{}{"ResourceIds": []string{"res-1"}}
		case http.MethodGet:
			gets++
			if gets == 1 {
				return http.StatusOK, map[string]interface{}{"Resources": []interface{}{map[string]interface{}{"Id": "res-1", "GroupName": "grp-1"}}, "TotalCount": 1}
			}
			return http.StatusForbidden, map[string]interface{}{"Code": "100700008", "Message": "No permission"}
		default:
			return http.StatusBadRequest, nil
		}
	})
	resp := paiWorkspaceResourceUnitUpdate(t, paiWorkspaceResourceUnitResource(t, apiClient), map[string]string{"clusterType": "share"}, map[string]string{"clusterType": "private"})
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "100700008") {
		t.Fatalf("expected the update read-back error, got %v", resp.Diagnostics)
	}
	if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:DLC:res-1" {
		t.Fatalf("state id = %q, want the updated identity preserved", got)
	}
	expected := paiWorkspaceResourceUnitExpectedModel("ws-1:DLC:res-1", map[string]string{"clusterType": "private"})
	if got := paiWorkspaceResourceUnitStateModel(t, resp.State); !reflect.DeepEqual(got, expected) {
		t.Fatalf("read-back error changed the plan state:\n got: %#v\nwant: %#v", got, expected)
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("PUT requests = %#v, want exactly one update", puts)
	}
}

func TestUnitPaiWorkspaceResourceUpdateTargetAbsentAfterWrite(t *testing.T) {
	gets := 0
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		switch method {
		case http.MethodPut:
			return http.StatusOK, map[string]interface{}{"ResourceIds": []string{"res-1"}}
		case http.MethodGet:
			gets++
			if gets == 1 {
				return http.StatusOK, map[string]interface{}{"Resources": []interface{}{map[string]interface{}{"Id": "res-1", "GroupName": "grp-1"}}, "TotalCount": 1}
			}
			return http.StatusOK, map[string]interface{}{"Resources": []interface{}{}, "TotalCount": 0}
		default:
			return http.StatusBadRequest, nil
		}
	})
	resp := paiWorkspaceResourceUnitUpdate(t, paiWorkspaceResourceUnitResource(t, apiClient), map[string]string{"clusterType": "share"}, map[string]string{"clusterType": "private"})
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "not returned") {
		t.Fatalf("expected a missing-target read-back error, got %v", resp.Diagnostics)
	}
	expected := paiWorkspaceResourceUnitExpectedModel("ws-1:DLC:res-1", map[string]string{"clusterType": "private"})
	if got := paiWorkspaceResourceUnitStateModel(t, resp.State); !reflect.DeepEqual(got, expected) {
		t.Fatalf("target absence changed the plan state:\n got: %#v\nwant: %#v", got, expected)
	}
	if puts := recorder.requests(http.MethodPut); len(puts) != 1 {
		t.Fatalf("PUT requests = %#v, want exactly one update", puts)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
		t.Fatalf("GET requests = %#v, want guard and result read-back", gets)
	}
}

func TestUnitPaiWorkspaceResourceUpdateGroupGuardRefusesWrite(t *testing.T) {
	for _, tc := range []struct {
		name      string
		resources []interface{}
		want      string
	}{
		{"shared group", []interface{}{map[string]interface{}{"Id": "res-1", "GroupName": "grp-1"}, map[string]interface{}{"Id": "sibling", "GroupName": "grp-1"}}, "shared"},
		{"target absent", []interface{}{map[string]interface{}{"Id": "sibling", "GroupName": "grp-1"}}, "not present"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"Resources": tc.resources, "TotalCount": len(tc.resources)}
			})
			r := paiWorkspaceResourceUnitResource(t, apiClient)
			_, objType := configUnitSchema(t, r)
			priorRaw := paiWorkspaceResourceUnitObject(t, objType, "ws-1:DLC:res-1", map[string]string{"clusterType": "share"})
			resp := paiWorkspaceResourceUnitUpdate(t, r, map[string]string{"clusterType": "share"}, map[string]string{"clusterType": "private"})
			if !reflect.DeepEqual(resp.State.Raw, priorRaw) {
				t.Fatal("a refused update must preserve the complete prior state")
			}
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), tc.want) {
				t.Fatalf("expected a %s diagnostic, got %v", tc.want, resp.Diagnostics)
			}
			if puts := recorder.requests(http.MethodPut); len(puts) != 0 {
				t.Fatalf("a refused update must not send PUT, got %#v", puts)
			}
			if got := configUnitStringAttribute(t, resp.State, "id").ValueString(); got != "ws-1:DLC:res-1" {
				t.Fatalf("state id = %q, want the tracked identity preserved", got)
			}
			spec := paiWorkspaceResourceUnitStateSpec(t, resp.State).Elements()
			if got := spec["clusterType"].(types.String).ValueString(); got != "share" {
				t.Fatalf("a refused update must keep the prior spec, got clusterType %q", got)
			}
			if got := configUnitStringAttribute(t, resp.State, "group_name").ValueString(); got != "grp-1" {
				t.Fatalf("a refused update must keep group_name, got %q", got)
			}
			if got := configUnitStringAttribute(t, resp.State, "create_time"); !got.IsNull() {
				t.Fatalf("a refused update must keep create_time null, got %v", got)
			}
			var isDefault types.Bool
			if diags := resp.State.GetAttribute(context.Background(), path.Root("is_default"), &isDefault); diags.HasError() {
				t.Fatalf("reading is_default: %v", diags)
			}
			if !isDefault.IsNull() {
				t.Fatalf("a refused update must keep is_default null, got %v", isDefault)
			}
		})
	}
}

func TestUnitPaiWorkspaceResourceDeleteSharedGroupRefusesWrite(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"Resources": []interface{}{
			map[string]interface{}{"Id": "res-1", "GroupName": "grp-1"},
			map[string]interface{}{"Id": "sibling", "GroupName": "grp-1"},
		}, "TotalCount": 2}
	})
	r := paiWorkspaceResourceUnitResource(t, apiClient)
	_, objType := configUnitSchema(t, r)
	priorRaw := paiWorkspaceResourceUnitObject(t, objType, "ws-1:DLC:res-1", map[string]string{"clusterType": "share"})
	resp := paiWorkspaceResourceUnitDelete(t, r)
	if !reflect.DeepEqual(resp.State.Raw, priorRaw) {
		t.Fatal("a shared-group delete must preserve the complete prior state")
	}
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "shared") {
		t.Fatalf("expected a shared-group delete error, got %v", resp.Diagnostics)
	}
	if deletes := recorder.requests(http.MethodDelete); len(deletes) != 0 {
		t.Fatalf("a shared group must not send DELETE, got %#v", deletes)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("a refused delete must preserve the original state")
	}
	spec := paiWorkspaceResourceUnitStateSpec(t, resp.State).Elements()
	if got := spec["clusterType"].(types.String).ValueString(); got != "share" {
		t.Fatalf("a refused delete must keep the prior spec, got %q", got)
	}
	if got := configUnitStringAttribute(t, resp.State, "group_name").ValueString(); got != "grp-1" {
		t.Fatalf("a refused delete must keep group_name, got %q", got)
	}
	var isDefault types.Bool
	if diags := resp.State.GetAttribute(context.Background(), path.Root("is_default"), &isDefault); diags.HasError() {
		t.Fatalf("reading is_default: %v", diags)
	}
	if !isDefault.IsNull() {
		t.Fatalf("a refused delete must keep is_default null, got %v", isDefault)
	}
}

func TestUnitPaiWorkspaceResourceDeleteTargetAbsentDoesNotWrite(t *testing.T) {
	apiClient, recorder := configUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"Resources": []interface{}{
			map[string]interface{}{"Id": "sibling", "GroupName": "grp-1"},
		}, "TotalCount": 1}
	})
	r := paiWorkspaceResourceUnitResource(t, apiClient)
	_, objType := configUnitSchema(t, r)
	priorRaw := paiWorkspaceResourceUnitObject(t, objType, "ws-1:DLC:res-1", map[string]string{"clusterType": "share"})
	resp := paiWorkspaceResourceUnitDelete(t, r)
	if resp.Diagnostics.HasError() {
		t.Fatalf("target-absent delete diagnostics = %v", resp.Diagnostics)
	}
	if deletes := recorder.requests(http.MethodDelete); len(deletes) != 0 {
		t.Fatalf("a target-absent delete must not send DELETE, got %#v", deletes)
	}
	if !reflect.DeepEqual(resp.State.Raw, priorRaw) {
		t.Fatal("the Delete method must not mutate state before the framework removes it")
	}
}

// TestUnitPaiWorkspaceResourceCollectionIdentity proves the in-page selection
// returns the requested binding, not the first object of the same scope. The
// same-workspace A/B live scenario is blocked by the service quota
// (100800022: one ECS-type resource per workspace), so the discriminating cases
// run against fixed pages.
func TestUnitPaiWorkspaceResourceCollectionIdentity(t *testing.T) {
	item := func(id, name string) map[string]interface{} {
		return map[string]interface{}{"Id": id, "Name": name}
	}
	page := func(items ...map[string]interface{}) map[string]interface{} {
		raw := make([]interface{}, 0, len(items))
		for _, entry := range items {
			raw = append(raw, entry)
		}
		return map[string]interface{}{"Resources": raw, "TotalCount": int64(len(raw))}
	}

	t.Run("same scope A and B returns B", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("b", func(int) (map[string]interface{}, error) {
			return page(item("a", "a-name"), item("b", "b-name")), nil
		})
		if err != nil || object == nil || object["Id"] != "b" || object["Name"] != "b-name" {
			t.Fatalf("expected binding b, got %#v %v", object, err)
		}
	})

	t.Run("other objects exist but the target does not", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("missing", func(int) (map[string]interface{}, error) {
			return page(item("a", "a-name"), item("b", "b-name")), nil
		})
		if err != nil || object != nil {
			t.Fatalf("expected no match, got %#v %v", object, err)
		}
	})

	t.Run("target on a later page with other objects on the first page", func(t *testing.T) {
		object, err := paiWorkspaceResourceFindResource("b", func(number int) (map[string]interface{}, error) {
			response := page(item("b", "b-name"))
			if number == 1 {
				response = page(item("a1", "a1"), item("a2", "a2"))
			}
			response["TotalCount"] = int64(3)
			return response, nil
		})
		if err != nil || object == nil || object["Id"] != "b" {
			t.Fatalf("expected binding b on page 2, got %#v %v", object, err)
		}
	})
}

func TestUnitPaiWorkspaceResourceTypeMapping(t *testing.T) {
	// Attach types need group_name and are only detached on delete.
	for _, resourceType := range []string{"MaxCompute", "SelfManagedAckPro", "SelfManagedAckLingjun", "SelfManagedASI"} {
		if !paiWorkspaceResourceRequiresGroupName(resourceType) {
			t.Fatalf("%s must require group_name", resourceType)
		}
		if got := paiWorkspaceResourceCreateOption(resourceType); got != paiWorkspaceResourceOptionAttach {
			t.Fatalf("%s create option = %q, want Attach", resourceType, got)
		}
		if got := paiWorkspaceResourceDeleteOption(resourceType); got != paiWorkspaceResourceOptionDetach {
			t.Fatalf("%s delete option = %q, want Detach", resourceType, got)
		}
	}
	// CreateAndAttach types are detached and deleted.
	for _, resourceType := range []string{"DLC", "ECS", "Lingjun", "ACS", "FLINK"} {
		if got := paiWorkspaceResourceCreateOption(resourceType); got != paiWorkspaceResourceOptionCreateAndAttach {
			t.Fatalf("%s create option = %q, want CreateAndAttach", resourceType, got)
		}
		if got := paiWorkspaceResourceDeleteOption(resourceType); got != paiWorkspaceResourceOptionDetachAndDelete {
			t.Fatalf("%s delete option = %q, want DetachAndDelete", resourceType, got)
		}
	}
	// group_name is required for the paid create types too, but DLC lets the
	// server generate it.
	for _, resourceType := range []string{"ECS", "Lingjun", "ACS", "FLINK"} {
		if !paiWorkspaceResourceRequiresGroupName(resourceType) {
			t.Fatalf("%s must require group_name", resourceType)
		}
	}
	if paiWorkspaceResourceRequiresGroupName("DLC") {
		t.Fatal("DLC must not require group_name")
	}
}

func mapValue(values map[string]*string, key string) string {
	if value, ok := values[key]; ok && value != nil {
		return *value
	}
	return ""
}
