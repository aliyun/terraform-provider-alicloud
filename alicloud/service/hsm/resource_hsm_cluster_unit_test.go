package hsm

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// hsmListPlanObject builds the minimal object type and value wrapper used to
// drive the membership plan modifier: the modifier only inspects whether the
// plan and state are null and the two list values, so one attribute is enough.
func hsmListPlanObject(t *testing.T, list types.List) tftypes.Value {
	t.Helper()
	listValue, err := list.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatalf("converting the list value: %v", err)
	}
	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"instance_id_list": tftypes.List{ElementType: tftypes.String},
	}}
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"instance_id_list": listValue,
	})
}

// hsmListPlanModify drives the membership modifier once with the given plan
// and state list values.
func hsmListPlanModify(t *testing.T, planValue, stateValue types.List) *planmodifier.ListResponse {
	t.Helper()
	var resp planmodifier.ListResponse
	hsmStringListMembershipRequiresReplace().PlanModifyList(context.Background(), planmodifier.ListRequest{
		Path:       path.Root("instance_id_list"),
		PlanValue:  planValue,
		StateValue: stateValue,
		Plan:       tfsdk.Plan{Raw: hsmListPlanObject(t, planValue)},
		State:      tfsdk.State{Raw: hsmListPlanObject(t, stateValue)},
	}, &resp)
	return &resp
}

// hsmStringList builds one known list value from plain strings.
func hsmStringList(t *testing.T, values ...string) types.List {
	t.Helper()
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	list, diags := types.ListValue(types.StringType, elements)
	if diags.HasError() {
		t.Fatalf("building the list value: %v", diags)
	}
	return list
}

// TestUnitHsmClusterListMembershipModifierSkipsOrderOnlyChange: the deployment
// lists force replacement only on a membership change; an order-only
// difference — for example the state recovered from the Instances and Zones
// collections after an import — must not plan a destructive replacement.
func TestUnitHsmClusterListMembershipModifierSkipsOrderOnlyChange(t *testing.T) {
	resp := hsmListPlanModify(t,
		hsmStringList(t, "hsm-unit-a", "hsm-unit-b"),
		hsmStringList(t, "hsm-unit-b", "hsm-unit-a"))
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if resp.RequiresReplace {
		t.Fatalf("an order-only change must not require replacement")
	}
}

// TestUnitHsmClusterListMembershipModifierReplacesOnMembershipChange: adding,
// removing or swapping a member changes the membership, so the replacement
// stays.
func TestUnitHsmClusterListMembershipModifierReplacesOnMembershipChange(t *testing.T) {
	for name, values := range map[string]struct{ plan, state []string }{
		"added member":     {[]string{"hsm-unit-a", "hsm-unit-b", "hsm-unit-c"}, []string{"hsm-unit-a", "hsm-unit-b"}},
		"removed member":   {[]string{"hsm-unit-a"}, []string{"hsm-unit-a", "hsm-unit-b"}},
		"changed member":   {[]string{"hsm-unit-a", "hsm-unit-c"}, []string{"hsm-unit-a", "hsm-unit-b"}},
		"empty prior list": {[]string{"hsm-unit-a", "hsm-unit-b"}, nil},
	} {
		resp := hsmListPlanModify(t, hsmStringList(t, values.plan...), hsmStringList(t, values.state...))
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: unexpected diagnostics: %v", name, resp.Diagnostics)
		}
		if !resp.RequiresReplace {
			t.Fatalf("%s: a membership change must require replacement", name)
		}
	}
}

// TestUnitHsmClusterListMembershipModifierSkipsEqualValues: equal plan and
// state values never trigger the custom comparison.
func TestUnitHsmClusterListMembershipModifierSkipsEqualValues(t *testing.T) {
	resp := hsmListPlanModify(t,
		hsmStringList(t, "hsm-unit-a", "hsm-unit-b"),
		hsmStringList(t, "hsm-unit-a", "hsm-unit-b"))
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if resp.RequiresReplace {
		t.Fatalf("equal values must not require replacement")
	}
}

// TestUnitHsmClusterListMembershipModifierSkipsNullStateAndPlan: the create
// (null state) and destroy (null plan) walks must not require replacement.
func TestUnitHsmClusterListMembershipModifierSkipsNullStateAndPlan(t *testing.T) {
	ctx := context.Background()
	createResp := planmodifier.ListResponse{}
	hsmStringListMembershipRequiresReplace().PlanModifyList(ctx, planmodifier.ListRequest{
		Path:       path.Root("instance_id_list"),
		PlanValue:  hsmStringList(t, "hsm-unit-a", "hsm-unit-b"),
		StateValue: types.ListNull(types.StringType),
		Plan:       tfsdk.Plan{Raw: hsmListPlanObject(t, hsmStringList(t, "hsm-unit-a", "hsm-unit-b"))},
		State:      tfsdk.State{Raw: tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"instance_id_list": tftypes.List{ElementType: tftypes.String}}}, nil)},
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", createResp.Diagnostics)
	}
	if createResp.RequiresReplace {
		t.Fatalf("a create walk must not require replacement")
	}

	destroyResp := planmodifier.ListResponse{}
	hsmStringListMembershipRequiresReplace().PlanModifyList(ctx, planmodifier.ListRequest{
		Path:       path.Root("instance_id_list"),
		PlanValue:  types.ListNull(types.StringType),
		StateValue: hsmStringList(t, "hsm-unit-a", "hsm-unit-b"),
		Plan:       tfsdk.Plan{Raw: tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"instance_id_list": tftypes.List{ElementType: tftypes.String}}}, nil)},
		State:      tfsdk.State{Raw: hsmListPlanObject(t, hsmStringList(t, "hsm-unit-a", "hsm-unit-b"))},
	}, &destroyResp)
	if destroyResp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", destroyResp.Diagnostics)
	}
	if destroyResp.RequiresReplace {
		t.Fatalf("a destroy walk must not require replacement")
	}
}

// TestUnitHsmClusterPlanFallbackStateTracksKnownClusterId: a create that fails
// after the deployment was accepted must record the known cluster identity in
// the state even when the remote shape cannot be read or decoded, so the
// cluster stays tracked (tainted) instead of leaking untracked. The fallback
// model carries the planned values, replaces the unknown computed attributes
// with null (a state cannot hold unknown values) and sets the known id.
func TestUnitHsmClusterPlanFallbackStateTracksKnownClusterId(t *testing.T) {
	plan := clusterResourceModel{
		Id:             types.StringUnknown(),
		ClusterName:    types.StringValue("hsm-unit-cluster"),
		InstanceIdList: hsmStringList(t, "hsm-unit-a", "hsm-unit-b"),
		VpcId:          types.StringValue("vpc-unit"),
		VswitchIdList:  hsmStringList(t, "vsw-unit-a", "vsw-unit-b"),
		Whitelist:      hsmStringList(t, "10.0.0.1", "10.0.0.2"),
		CertManaged:    types.BoolValue(true),
		// Computed attributes are still unknown in the plan during a create.
		Status:                  types.StringUnknown(),
		CreateTime:              types.Int64Unknown(),
		RegionId:                types.StringUnknown(),
		DeviceType:              types.StringUnknown(),
		ClusterCsr:              types.StringUnknown(),
		ClusterCertificate:      types.StringUnknown(),
		ClusterOwnerCertificate: types.StringUnknown(),
		Size:                    types.Int64Unknown(),
		ClusterMode:             types.Int64Unknown(),
		EntityCertExpireTime:    types.StringUnknown(),
		KmsInstanceId:           types.StringUnknown(),
		Zones:                   types.ListUnknown(types.StringType),
		Instances:               types.ListUnknown(types.StringType),
	}
	model := hsmPlanFallbackStateModel(&plan, "cluster-unit-id")

	if model.Id.ValueString() != "cluster-unit-id" {
		t.Fatalf("the fallback state must carry the known cluster id, got %q", model.Id.ValueString())
	}
	if model.ClusterName.ValueString() != "hsm-unit-cluster" {
		t.Fatalf("the fallback state must preserve the planned cluster_name, got %q", model.ClusterName.ValueString())
	}
	if model.VpcId.ValueString() != "vpc-unit" {
		t.Fatalf("the fallback state must preserve the planned vpc_id, got %q", model.VpcId.ValueString())
	}
	if model.CertManaged.ValueBool() != true {
		t.Fatalf("the fallback state must preserve the planned cert_managed")
	}
	if len(model.InstanceIdList.Elements()) != 2 || len(model.VswitchIdList.Elements()) != 2 || len(model.Whitelist.Elements()) != 2 {
		t.Fatalf("the fallback state must preserve the planned lists")
	}
	// A state cannot hold unknown values: the unresolved computed attributes
	// are written as null and the next refresh recovers the remote shape.
	for name, unknown := range map[string]bool{
		"status":                    model.Status.IsUnknown(),
		"create_time":               model.CreateTime.IsUnknown(),
		"region_id":                 model.RegionId.IsUnknown(),
		"device_type":               model.DeviceType.IsUnknown(),
		"cluster_csr":               model.ClusterCsr.IsUnknown(),
		"cluster_certificate":       model.ClusterCertificate.IsUnknown(),
		"cluster_owner_certificate": model.ClusterOwnerCertificate.IsUnknown(),
		"size":                      model.Size.IsUnknown(),
		"cluster_mode":              model.ClusterMode.IsUnknown(),
		"entity_cert_expire_time":   model.EntityCertExpireTime.IsUnknown(),
		"kms_instance_id":           model.KmsInstanceId.IsUnknown(),
		"zones":                     model.Zones.IsUnknown(),
		"instances":                 model.Instances.IsUnknown(),
	} {
		if unknown {
			t.Fatalf("the fallback state must not keep an unknown value for %s", name)
		}
	}
	if !model.Zones.IsNull() || !model.Instances.IsNull() {
		t.Fatalf("the fallback state must write the unknown collection attributes as null")
	}
}

// hsmClusterUnitSchema builds the resource schema for the tests that assert
// state writes.
func hsmClusterUnitSchema(t *testing.T) schema.Schema {
	t.Helper()
	var schemaResp fwresource.SchemaResponse
	(&clusterResource{}).Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}
	return schemaResp.Schema
}

// hsmClusterUnitTimeouts builds the null timeouts value a create plan carries
// when no timeout is configured.
func hsmClusterUnitTimeouts() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	})}
}

// hsmClusterUnitPlan builds a resolved create plan for the state-writing
// recovery paths: computed attributes are still unknown, as during a create.
func hsmClusterUnitPlan(t *testing.T) clusterResourceModel {
	t.Helper()
	return clusterResourceModel{
		Id:                      types.StringUnknown(),
		Timeouts:                hsmClusterUnitTimeouts(),
		ClusterName:             types.StringValue("hsm-unit-cluster"),
		InstanceIdList:          hsmStringList(t, "hsm-unit-a", "hsm-unit-b"),
		VpcId:                   types.StringValue("vpc-unit"),
		VswitchIdList:           hsmStringList(t, "vsw-unit-a", "vsw-unit-b"),
		Whitelist:               hsmStringList(t, "10.0.0.1", "10.0.0.2"),
		CertManaged:             types.BoolValue(true),
		Status:                  types.StringUnknown(),
		CreateTime:              types.Int64Unknown(),
		RegionId:                types.StringUnknown(),
		DeviceType:              types.StringUnknown(),
		ClusterCsr:              types.StringUnknown(),
		ClusterCertificate:      types.StringUnknown(),
		ClusterOwnerCertificate: types.StringUnknown(),
		Size:                    types.Int64Unknown(),
		ClusterMode:             types.Int64Unknown(),
		EntityCertExpireTime:    types.StringUnknown(),
		KmsInstanceId:           types.StringUnknown(),
		Zones:                   types.ListUnknown(hsmZoneObjectType()),
		Instances:               types.ListUnknown(hsmClusterInstanceObjectType()),
	}
}

// hsmStringListStrings reads a known list of strings into a plain slice, for
// order-sensitive assertions.
func hsmStringListStrings(t *testing.T, list types.List) []string {
	t.Helper()
	values, err := hsmStringListValue(list)
	if err != nil {
		t.Fatalf("reading the list value: %v", err)
	}
	return values
}

// TestUnitHsmClusterUncertainCreateDoesNotTakeOverSameNameCluster: an
// uncertain QuickDeployCluster failure (transport loss, timeout, 5xx) carries
// no request correlation or idempotency token, so a same-name cluster cannot
// be proven to belong to this request. The provider must not write it into
// the create state — a framework create keeps state written before an error
// and Terraform would taint the resource, so the next apply would destroy a
// cluster that may belong to another request. The error must list the
// candidate id and the import guidance instead.
func TestUnitHsmClusterUncertainCreateDoesNotTakeOverSameNameCluster(t *testing.T) {
	resp := &fwresource.CreateResponse{}
	hsmReportUncertainCreate(resp, errors.New("dial tcp: i/o timeout"), "hsm-unit-cluster", "cluster-unit-id")
	if len(resp.Diagnostics) != 1 {
		t.Fatalf("the uncertain create must report exactly one diagnostic, got %d: %v", len(resp.Diagnostics), resp.Diagnostics)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatalf("the uncertain create must report an error diagnostic")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "cluster-unit-id") {
		t.Fatalf("the diagnostic must list the candidate cluster id, got %q", detail)
	}
	if !strings.Contains(detail, "terraform import alicloud_hsm_cluster.<name> cluster-unit-id") {
		t.Fatalf("the diagnostic must carry the import guidance for the candidate, got %q", detail)
	}
	// No state write: the zero-value state must stay untouched. An accidental
	// Set would append diagnostics (caught by the count check above) or
	// populate Raw.
	if resp.State.Raw.Type() != nil {
		t.Fatalf("the uncertain create must not write the create state")
	}
}

// TestUnitHsmClusterExhaustedBudgetRecordsTrustedCluster: the deployment job
// succeeded and the cluster id is trusted, so an operation-budget exhaustion
// before the visibility wait must record the cluster in the state before
// raising the error — the resource stays tracked (tainted) instead of
// leaking an unmanaged cluster — whether the confirmation read succeeds or
// fails.
func TestUnitHsmClusterExhaustedBudgetRecordsTrustedCluster(t *testing.T) {
	ctx := context.Background()
	getters := map[string]hsmClusterGetter{
		"read fails": func(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error) {
			return nil, errors.New("read failed")
		},
		"read succeeds": func(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error) {
			return map[string]interface{}{
				"ClusterId":   "cluster-unit-id",
				"ClusterName": "hsm-unit-cluster",
				"Status":      "NEW",
			}, nil
		},
	}
	for name, getter := range getters {
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: hsmClusterUnitSchema(t)}}
		plan := hsmClusterUnitPlan(t)
		hsmReportExhaustedBeforeConfirmation(ctx, ctx, resp, &plan, getter, "cluster-unit-id", errors.New("the operation timeout is exhausted"))
		if len(resp.Diagnostics) != 1 {
			t.Fatalf("%s: the budget exhaustion must raise exactly one diagnostic, got %d: %v", name, len(resp.Diagnostics), resp.Diagnostics)
		}
		if !resp.Diagnostics.HasError() {
			t.Fatalf("%s: the budget exhaustion must still raise the create error", name)
		}
		var id types.String
		if diags := resp.State.GetAttribute(ctx, path.Root("id"), &id); diags.HasError() {
			t.Fatalf("%s: reading the recorded state: %v", name, diags)
		}
		if id.ValueString() != "cluster-unit-id" {
			t.Fatalf("%s: the trusted cluster id must be recorded in the state, got %q", name, id.ValueString())
		}
		var clusterName types.String
		if diags := resp.State.GetAttribute(ctx, path.Root("cluster_name"), &clusterName); diags.HasError() {
			t.Fatalf("%s: reading the recorded state: %v", name, diags)
		}
		if clusterName.ValueString() != "hsm-unit-cluster" {
			t.Fatalf("%s: the recorded state must preserve the planned cluster_name, got %q", name, clusterName.ValueString())
		}
	}
}

// TestUnitHsmClusterWhitelistEmptyRemotePreservesConfiguredEmptyList: an
// explicitly configured `whitelist = []` must survive a remote that reports
// the empty whitelist as an empty string or by omitting the field, on the
// apply confirmation and on every following refresh: flipping to null would
// either break the apply (a null state against a known empty plan) or leave a
// permanent diff. A non-empty prior list is still cleared on a refresh, so a
// whitelist emptied outside Terraform shows up as drift, and preserved on an
// apply confirmation, so the written state matches the applied plan.
func TestUnitHsmClusterWhitelistEmptyRemotePreservesConfiguredEmptyList(t *testing.T) {
	ctx := context.Background()
	emptyObjects := map[string]map[string]interface{}{
		"empty string":  {"ClusterId": "cluster-unit-id", "Whitelist": ""},
		"omitted field": {"ClusterId": "cluster-unit-id"},
	}
	prior := hsmClusterUnitPlan(t)
	prior.Whitelist = hsmStringList(t)
	for name, object := range emptyObjects {
		for _, refresh := range []bool{false, true} {
			model, err := hsmClusterStateModel(ctx, object, &prior, refresh)
			if err != nil {
				t.Fatalf("%s (refresh=%v): %v", name, refresh, err)
			}
			if model.Whitelist.IsNull() || model.Whitelist.IsUnknown() || len(model.Whitelist.Elements()) != 0 {
				t.Fatalf("%s (refresh=%v): the configured empty whitelist must stay an empty list, got %v", name, refresh, model.Whitelist)
			}
		}
	}
	// Consecutive refreshes converge on the empty list: each refresh takes the
	// previous refresh output as the prior, and none of them flips to null.
	refreshed, err := hsmClusterStateModel(ctx, emptyObjects["empty string"], &prior, true)
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	again, err := hsmClusterStateModel(ctx, emptyObjects["omitted field"], &refreshed, true)
	if err != nil {
		t.Fatalf("second refresh: %v", err)
	}
	if again.Whitelist.IsNull() || len(again.Whitelist.Elements()) != 0 {
		t.Fatalf("the second refresh must keep the empty list, got %v", again.Whitelist)
	}

	// A non-empty prior list is cleared to null on a refresh so the drift
	// stays visible, and preserved on an apply confirmation so the applied
	// plan and the written state stay consistent.
	nonEmptyPrior := hsmClusterUnitPlan(t)
	nonEmptyPrior.Whitelist = hsmStringList(t, "10.0.0.1")
	applyModel, err := hsmClusterStateModel(ctx, emptyObjects["empty string"], &nonEmptyPrior, false)
	if err != nil {
		t.Fatalf("apply confirmation with a non-empty plan: %v", err)
	}
	if applyModel.Whitelist.IsNull() || len(applyModel.Whitelist.Elements()) != 1 {
		t.Fatalf("the apply confirmation must preserve the planned non-empty whitelist, got %v", applyModel.Whitelist)
	}
	refreshModel, err := hsmClusterStateModel(ctx, emptyObjects["empty string"], &nonEmptyPrior, true)
	if err != nil {
		t.Fatalf("refresh with a non-empty prior: %v", err)
	}
	if !refreshModel.Whitelist.IsNull() {
		t.Fatalf("the refresh must clear a non-empty prior whitelist to null so the drift stays visible, got %v", refreshModel.Whitelist)
	}
}

// TestUnitHsmClusterWhitelistReportedValueFollowsThePlanOrder: a reported
// whitelist whose entries match the prior list keeps the requested order, so
// the applied value stays identical to the plan; a different set of entries
// follows the server's order.
func TestUnitHsmClusterWhitelistReportedValueFollowsThePlanOrder(t *testing.T) {
	ctx := context.Background()
	prior := hsmClusterUnitPlan(t)
	prior.Whitelist = hsmStringList(t, "10.0.0.1", "10.0.0.2")
	model, err := hsmClusterStateModel(ctx, map[string]interface{}{
		"ClusterId": "cluster-unit-id",
		"Whitelist": "10.0.0.2,10.0.0.1",
	}, &prior, false)
	if err != nil {
		t.Fatalf("matching entries: %v", err)
	}
	if got := hsmStringListStrings(t, model.Whitelist); !reflect.DeepEqual(got, []string{"10.0.0.1", "10.0.0.2"}) {
		t.Fatalf("matching entries must keep the planned order, got %v", got)
	}

	model, err = hsmClusterStateModel(ctx, map[string]interface{}{
		"ClusterId": "cluster-unit-id",
		"Whitelist": "10.0.0.2,10.0.0.3",
	}, &prior, false)
	if err != nil {
		t.Fatalf("changed entries: %v", err)
	}
	if got := hsmStringListStrings(t, model.Whitelist); !reflect.DeepEqual(got, []string{"10.0.0.2", "10.0.0.3"}) {
		t.Fatalf("changed entries must follow the server order, got %v", got)
	}
}

// TestUnitHsmClusterListMembershipModifierToleratesUnknownElements: a list
// whose length is known but whose elements include unknowns — for example
// [var.existing_vsw, alicloud_vswitch.new.id] during a create — must not
// error during the plan. The comparison is skipped: a create (null state)
// does not require a replacement, while a non-empty tracked list
// conservatively does.
func TestUnitHsmClusterListMembershipModifierToleratesUnknownElements(t *testing.T) {
	partiallyUnknown, diags := types.ListValue(types.StringType, []attr.Value{
		types.StringValue("hsm-unit-a"),
		types.StringUnknown(),
	})
	if diags.HasError() {
		t.Fatalf("building the partially unknown list: %v", diags)
	}

	createResp := hsmListPlanModify(t, partiallyUnknown, types.ListNull(types.StringType))
	if createResp.Diagnostics.HasError() {
		t.Fatalf("a create walk with an unknown element must not error: %v", createResp.Diagnostics)
	}
	if createResp.RequiresReplace {
		t.Fatalf("a create walk with an unknown element must not require replacement")
	}

	updateResp := hsmListPlanModify(t, partiallyUnknown, hsmStringList(t, "hsm-unit-a", "hsm-unit-b"))
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("a plan with an unknown element must not error: %v", updateResp.Diagnostics)
	}
	if !updateResp.RequiresReplace {
		t.Fatalf("a non-empty tracked list must conservatively require replacement while an element is unknown")
	}

	unknownResp := hsmListPlanModify(t, types.ListUnknown(types.StringType), hsmStringList(t, "hsm-unit-a"))
	if unknownResp.Diagnostics.HasError() {
		t.Fatalf("a wholly unknown plan value must not error: %v", unknownResp.Diagnostics)
	}
	if unknownResp.RequiresReplace {
		t.Fatalf("a wholly unknown plan value must not require replacement")
	}
}

// hsmUnitExpiredContext builds an operation context whose budget is already
// spent, as it is when hsmBudgetForCall fails fast at a create stage.
func hsmUnitExpiredContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 0)
}

// TestUnitHsmClusterUnfollowableJobRecordsVisibleCluster: a job that cannot
// be followed — an unreadable job answer, a missing JobId, or an operation
// budget that ran out before the job wait could start — still had its
// QuickDeployCluster request accepted, so the deployment may have run. The
// cluster name must be looked up once in a detached context (the operation
// budget is spent, but the caller is still live), and a visible cluster is
// recorded in the state (tainted) before the error is raised, whether the
// confirmation read succeeds or fails. When nothing is visible, or the
// lookup itself fails, no state is written and the error carries the
// refresh-and-resolve-ownership guidance.
func TestUnitHsmClusterUnfollowableJobRecordsVisibleCluster(t *testing.T) {
	ctx := context.Background()
	getters := map[string]hsmClusterGetter{
		"read fails": func(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error) {
			return nil, errors.New("read failed")
		},
		"read succeeds": func(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error) {
			return map[string]interface{}{
				"ClusterId":   "cluster-unit-id",
				"ClusterName": "hsm-unit-cluster",
				"Status":      "NEW",
			}, nil
		},
	}
	for name, getter := range getters {
		// The operation budget is already spent, so the recovery must detach
		// from the expired operation context to run its lookup at all.
		expiredCtx, cancel := hsmUnitExpiredContext()
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: hsmClusterUnitSchema(t)}}
		plan := hsmClusterUnitPlan(t)
		hsmReportUnfollowableJob(ctx, expiredCtx, resp, &plan,
			func(ctx context.Context, name string, timeout time.Duration) (string, error) {
				if ctx.Err() != nil {
					return "", fmt.Errorf("the lookup context is already dead")
				}
				return "cluster-unit-id", nil
			}, getter, "hsm-unit-cluster", "its operation budget ran out before the job wait could start")
		cancel()
		if len(resp.Diagnostics) != 1 {
			t.Fatalf("%s: the unfollowable job must raise exactly one diagnostic, got %d: %v", name, len(resp.Diagnostics), resp.Diagnostics)
		}
		if !resp.Diagnostics.HasError() {
			t.Fatalf("%s: the unfollowable job must still raise the create error", name)
		}
		var id types.String
		if diags := resp.State.GetAttribute(ctx, path.Root("id"), &id); diags.HasError() {
			t.Fatalf("%s: reading the recorded state: %v", name, diags)
		}
		if id.ValueString() != "cluster-unit-id" {
			t.Fatalf("%s: the visible cluster id must be recorded in the state, got %q", name, id.ValueString())
		}
	}

	// Nothing is visible yet: the deployment result is unknown, so no state
	// is written and the error carries the refresh guidance.
	resp := &fwresource.CreateResponse{}
	plan := hsmClusterUnitPlan(t)
	hsmReportUnfollowableJob(ctx, ctx, resp, &plan,
		func(ctx context.Context, name string, timeout time.Duration) (string, error) {
			return "", nil
		}, nil, "hsm-unit-cluster", "its operation budget ran out before the job wait could start")
	if len(resp.Diagnostics) != 1 || !resp.Diagnostics.HasError() {
		t.Fatalf("an invisible cluster must raise exactly one error diagnostic, got %v", resp.Diagnostics)
	}
	if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, "Run terraform refresh") {
		t.Fatalf("the diagnostic must carry the refresh guidance, got %q", detail)
	}
	if resp.State.Raw.Type() != nil {
		t.Fatalf("an invisible cluster must not be written into the create state")
	}

	// The lookup itself fails: same unknown outcome, no state write.
	resp = &fwresource.CreateResponse{}
	hsmReportUnfollowableJob(ctx, ctx, resp, &plan,
		func(ctx context.Context, name string, timeout time.Duration) (string, error) {
			return "", errors.New("lookup failed")
		}, nil, "hsm-unit-cluster", "its operation budget ran out before the job wait could start")
	if len(resp.Diagnostics) != 1 || !resp.Diagnostics.HasError() {
		t.Fatalf("a failed lookup must raise exactly one error diagnostic, got %v", resp.Diagnostics)
	}
	if resp.State.Raw.Type() != nil {
		t.Fatalf("a failed lookup must not write the create state")
	}
}

// TestUnitHsmClusterExhaustedBeforeLocatingRecordsVisibleCluster: the
// deployment job succeeded (so this request owns the cluster) but its
// payload carried no cluster id and the operation budget ran out before the
// name lookup. The recovery must look the name up in a detached context and
// record a visible cluster in the state (tainted) before raising the error,
// whether the confirmation read succeeds or fails; when the cluster is not
// visible or the lookup fails, no state is written and the error carries the
// recovery guidance instead of leaking the deployed cluster untracked.
func TestUnitHsmClusterExhaustedBeforeLocatingRecordsVisibleCluster(t *testing.T) {
	ctx := context.Background()
	getters := map[string]hsmClusterGetter{
		"read fails": func(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error) {
			return nil, errors.New("read failed")
		},
		"read succeeds": func(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error) {
			return map[string]interface{}{
				"ClusterId":   "cluster-unit-id",
				"ClusterName": "hsm-unit-cluster",
				"Status":      "NEW",
			}, nil
		},
	}
	for name, getter := range getters {
		// The operation budget is already spent, so the recovery must detach
		// from the expired operation context to run its lookup at all.
		expiredCtx, cancel := hsmUnitExpiredContext()
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: hsmClusterUnitSchema(t)}}
		plan := hsmClusterUnitPlan(t)
		hsmReportExhaustedBeforeLocating(ctx, expiredCtx, resp, &plan,
			func(ctx context.Context, name string, timeout time.Duration) (string, error) {
				if ctx.Err() != nil {
					return "", fmt.Errorf("the lookup context is already dead")
				}
				return "cluster-unit-id", nil
			}, getter, "hsm-unit-cluster", "job-unit", errors.New("the operation timeout is exhausted"))
		cancel()
		if len(resp.Diagnostics) != 1 {
			t.Fatalf("%s: the budget exhaustion must raise exactly one diagnostic, got %d: %v", name, len(resp.Diagnostics), resp.Diagnostics)
		}
		if !resp.Diagnostics.HasError() {
			t.Fatalf("%s: the budget exhaustion must still raise the create error", name)
		}
		var id types.String
		if diags := resp.State.GetAttribute(ctx, path.Root("id"), &id); diags.HasError() {
			t.Fatalf("%s: reading the recorded state: %v", name, diags)
		}
		if id.ValueString() != "cluster-unit-id" {
			t.Fatalf("%s: the located cluster id must be recorded in the state, got %q", name, id.ValueString())
		}
		var clusterName types.String
		if diags := resp.State.GetAttribute(ctx, path.Root("cluster_name"), &clusterName); diags.HasError() {
			t.Fatalf("%s: reading the recorded state: %v", name, diags)
		}
		if clusterName.ValueString() != "hsm-unit-cluster" {
			t.Fatalf("%s: the recorded state must preserve the planned cluster_name, got %q", name, clusterName.ValueString())
		}
		if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, "job-unit") || !strings.Contains(detail, "tainted") {
			t.Fatalf("%s: the diagnostic must name the succeeded job and the tainting, got %q", name, detail)
		}
	}

	// Nothing is visible yet: the deployment result is not confirmed, so no
	// state is written and the error carries the recovery guidance.
	resp := &fwresource.CreateResponse{}
	plan := hsmClusterUnitPlan(t)
	hsmReportExhaustedBeforeLocating(ctx, ctx, resp, &plan,
		func(ctx context.Context, name string, timeout time.Duration) (string, error) {
			return "", nil
		}, nil, "hsm-unit-cluster", "job-unit", errors.New("the operation timeout is exhausted"))
	if len(resp.Diagnostics) != 1 || !resp.Diagnostics.HasError() {
		t.Fatalf("an invisible cluster must raise exactly one error diagnostic, got %v", resp.Diagnostics)
	}
	if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, "Run terraform refresh") {
		t.Fatalf("the diagnostic must carry the refresh guidance, got %q", detail)
	}
	if resp.State.Raw.Type() != nil {
		t.Fatalf("an invisible cluster must not be written into the create state")
	}

	// The lookup itself fails: the outcome is unknown, no state write, and
	// the diagnostic reports the failed confirmation.
	resp = &fwresource.CreateResponse{}
	hsmReportExhaustedBeforeLocating(ctx, ctx, resp, &plan,
		func(ctx context.Context, name string, timeout time.Duration) (string, error) {
			return "", errors.New("lookup failed")
		}, nil, "hsm-unit-cluster", "job-unit", errors.New("the operation timeout is exhausted"))
	if len(resp.Diagnostics) != 1 || !resp.Diagnostics.HasError() {
		t.Fatalf("a failed lookup must raise exactly one error diagnostic, got %v", resp.Diagnostics)
	}
	if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, "lookup failed") {
		t.Fatalf("the diagnostic must report the failed lookup, got %q", detail)
	}
	if resp.State.Raw.Type() != nil {
		t.Fatalf("a failed lookup must not write the create state")
	}
}
