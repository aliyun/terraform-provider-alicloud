package dlfnext

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// vpcConfigExplicitClientErrorValue mirrors the wrapping the service adds to
// a rejected UpdateVpcConfig call: a non-retryable HTTP 403 answer.
func vpcConfigExplicitClientErrorValue() error {
	return vpcConfigSDKErrorValue(403)
}

// vpcConfigSDKErrorValue wraps a tea.SDKError with the given HTTP status code
// exactly the way the service wraps its call errors, so the classification
// tests can drive every status through the real wrapping chain.
func vpcConfigSDKErrorValue(status int) error {
	return errs.WrapErrorf(
		&tea.SDKError{
			Code:       tea.String("InvalidVpcId.NotFound"),
			Message:    tea.String("the VPC does not exist in this account"),
			StatusCode: tea.Int(status),
		},
		errs.DefaultErrorMsg, "vpc-config", vpcConfigAction, errs.AlibabaCloudSdkGoERROR,
	)
}

// TestUnitDlfNextVpcConfigCreateKeepsEntryManagedWhenWriteCallFails pins the
// F-02 fix: the UpdateVpcConfig write of a create may be committed remotely
// even though the call reports an error (a lost response). A re-read that
// still returns the entry keeps it managed, so a retry or refresh converges
// instead of orphaning it behind the failed create. A re-read that itself
// fails — or that succeeds without the entry — also leaves the write outcome
// unknown, so the plan-backed state keeps the entry managed and a later
// refresh removes it when the write truly never landed. A write error that
// proves the server rejected the request before any state changed (a
// non-retryable explicit client error) is decided by a confirming re-read
// (F-11, formal review of review_6d4b7104bfbc3cb7b182e840ec17ac70): an entry
// the re-read still sees — the trusted-VPC set is shared, so another writer
// may have created it — stays managed with its remote values; only a re-read
// without the entry leaves the create stateless.
func TestUnitDlfNextVpcConfigCreateKeepsEntryManagedWhenWriteCallFails(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		name          string
		lister        func(call int) ([]interface{}, error)
		writeErr      error
		wantManaged   bool
		wantCreatedAt string
	}{
		{
			name: "the write failed but the entry is committed",
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					// The pre-existence check: no trusted VPC yet.
					return nil, nil
				}
				return []interface{}{map[string]interface{}{
					"vpcId":           "vpc-test123",
					"createdAt":       "1730000000000",
					"extendedOptions": map[string]interface{}{"key1": "value1"},
				}}, nil
			},
			writeErr:      errors.New("connection reset by peer"),
			wantManaged:   true,
			wantCreatedAt: "1730000000000",
		},
		{
			name: "the write failed and the re-read no longer sees the entry",
			lister: func(call int) ([]interface{}, error) {
				return nil, nil
			},
			writeErr: errors.New("connection reset by peer"),
			// F-02: a re-read absence does not prove the write never landed
			// (a committed entry may not be visible yet), so the plan-backed
			// state keeps the entry managed (created_at stays null until a
			// later refresh reconciles it); otherwise the retry of the failed
			// create is rejected by the pre-existence check with an import
			// demand and the entry is orphaned.
			wantManaged: true,
		},
		{
			name: "the write failed and the re-read is down",
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				return nil, errors.New("GetVpcConfig is down")
			},
			writeErr:    errors.New("connection reset by peer"),
			wantManaged: true,
		},
		{
			name:   "the write was rejected by an explicit client error",
			lister: func(call int) ([]interface{}, error) { return nil, nil },
			writeErr: func() error {
				return vpcConfigExplicitClientErrorValue()
			}(),
			// A non-retryable HTTP 403 proves the server refused the request
			// of this create, and the confirming re-read sees no entry: the
			// create is stateless.
			wantManaged: false,
		},
		{
			// F-11: the rejection only proves this create wrote nothing; the
			// VPC may already hold an entry another writer created, so an
			// entry the re-read still sees stays managed with its remote
			// values instead of being orphaned.
			name: "the write was rejected but the entry is already visible",
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				return []interface{}{map[string]interface{}{
					"vpcId":           "vpc-test123",
					"createdAt":       "1730000000000",
					"extendedOptions": map[string]interface{}{"key1": "value1"},
				}}, nil
			},
			writeErr:      vpcConfigExplicitClientErrorValue(),
			wantManaged:   true,
			wantCreatedAt: "1730000000000",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listCalls := 0
			var updates []interface{}
			r := &vpcConfigResource{
				lister: func(time.Duration) ([]interface{}, error) {
					listCalls++
					return tc.lister(listCalls)
				},
				updater: func(ctx context.Context, ups []interface{}, removals []interface{}, timeout time.Duration) error {
					updates = ups
					// The committed-but-failed write: the server applied the
					// upsert, the client saw a lost response.
					return tc.writeErr
				},
			}

			schemaResp := fwresource.SchemaResponse{}
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			resourceSchema := schemaResp.Schema
			objType, ok := resourceSchema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", resourceSchema.Type().TerraformType(ctx))
			}

			planValue := tftypes.NewValue(objType, map[string]tftypes.Value{
				"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
				"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
				"created_at":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
			})
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(ctx, req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("the failed write call must still surface as a create error")
			}
			if len(updates) != 1 {
				t.Fatalf("the upsert must happen exactly once, got %d", len(updates))
			}
			entry, ok := updates[0].(map[string]interface{})
			if !ok || entry["vpcId"] != "vpc-test123" {
				t.Fatalf("the upsert must carry the planned entry, got %#v", updates[0])
			}

			var model vpcConfigResourceModel
			if diags := resp.State.Get(ctx, &model); diags.HasError() {
				t.Fatalf("reading the state after the failed create: %v", diags)
			}
			if !tc.wantManaged {
				if !model.Id.IsUnknown() {
					t.Fatalf("an entry the re-read does not confirm must not be recorded as managed, got id=%q", model.Id.ValueString())
				}
				return
			}
			if model.Id.ValueString() != "vpc-test123" || model.VpcId.ValueString() != "vpc-test123" {
				t.Fatalf("the failed create must keep the committed entry managed, got id=%q vpc_id=%q", model.Id.ValueString(), model.VpcId.ValueString())
			}
			var gotOptions map[string]string
			if diags := model.ExtendedOptions.ElementsAs(ctx, &gotOptions, false); diags.HasError() {
				t.Fatalf("reading the state options: %v", diags)
			}
			if gotOptions["key1"] != "value1" || len(gotOptions) != 1 {
				t.Fatalf("the managed entry must carry the committed options, got %v (want map[key1:value1])", gotOptions)
			}
			if model.CreatedAt.ValueString() != tc.wantCreatedAt {
				t.Fatalf("created_at = %q, want %q", model.CreatedAt.ValueString(), tc.wantCreatedAt)
			}
			if model.Id.IsUnknown() || model.VpcId.IsUnknown() {
				t.Fatal("the managed identity must be known after the failed create")
			}
		})
	}
}

// vpcConfigTestNowQueue builds an injectable clock returning the given times in
// order (and the last one forever after), so budget-exhaustion paths can be
// driven deterministically.
func vpcConfigTestNowQueue(times ...time.Time) func() time.Time {
	index := 0
	return func() time.Time {
		if index >= len(times) {
			index = len(times) - 1
			return times[index]
		}
		t := times[index]
		index++
		return t
	}
}

// vpcConfigTestDiagnosticsText renders the diagnostics the way the assertions
// below need them: the detail of every entry, where the resource code puts the
// wrapped error text (diag.Diagnostics itself has no String method).
func vpcConfigTestDiagnosticsText(d diag.Diagnostics) string {
	texts := make([]string, 0, len(d))
	for _, diagnostic := range d {
		if detail := diagnostic.Detail(); detail != "" {
			texts = append(texts, detail)
			continue
		}
		texts = append(texts, diagnostic.Summary())
	}
	return strings.Join(texts, "\n")
}

// vpcConfigTestSchema builds the resource schema and its Terraform type for the
// request harnesses below.
func vpcConfigTestSchema(t *testing.T, ctx context.Context, r *vpcConfigResource) (resourceSchema fwschema.Schema, objType tftypes.Object) {
	t.Helper()
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	resourceSchema = schemaResp.Schema
	objType, ok := resourceSchema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", resourceSchema.Type().TerraformType(ctx))
	}
	return resourceSchema, objType
}

// vpcConfigTestTimeoutsValue builds a timeouts object value with every
// attribute null except the given overrides, so a timeouts-only plan can be
// expressed without hard-coding the block's attribute set.
func vpcConfigTestTimeoutsValue(t *testing.T, objType tftypes.Object, overrides map[string]string) tftypes.Value {
	t.Helper()
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	attributes := map[string]tftypes.Value{}
	for name := range timeoutsType.AttributeTypes {
		attributes[name] = tftypes.NewValue(tftypes.String, nil)
	}
	for name, value := range overrides {
		if _, ok := timeoutsType.AttributeTypes[name]; !ok {
			t.Fatalf("timeouts block has no %q attribute", name)
		}
		attributes[name] = tftypes.NewValue(tftypes.String, value)
	}
	return tftypes.NewValue(timeoutsType, attributes)
}

// TestUnitDlfNextVpcConfigCreateFailsFastOnExhaustedBudget pins the F-01 fix:
// a create whose budget is already spent (an operation timeout clamped to 0 by
// an outer deadline) must fail with an explicit DeadlineExceeded before any
// call, instead of issuing a pre-existence read and a write whose retry loops
// then read the outer cancel as a business failure.
func TestUnitDlfNextVpcConfigCreateFailsFastOnExhaustedBudget(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	updateCalls := 0
	r := &vpcConfigResource{
		lister: func(time.Duration) ([]interface{}, error) {
			listCalls++
			return nil, nil
		},
		updater: func(ctx context.Context, ups []interface{}, removals []interface{}, timeout time.Duration) error {
			updateCalls++
			return nil
		},
		now: vpcConfigTestNowQueue(base, base.Add(10*time.Minute)),
	}

	resourceSchema, objType := vpcConfigTestSchema(t, ctx, r)
	planValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
		"created_at":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an exhausted budget must fail the create")
	}
	if !strings.Contains(vpcConfigTestDiagnosticsText(resp.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("the failure must carry an explicit deadline-exceeded cause, got %v", resp.Diagnostics)
	}
	if listCalls != 0 || updateCalls != 0 {
		t.Fatalf("no call may happen behind an exhausted budget, got list=%d update=%d", listCalls, updateCalls)
	}
}

// TestUnitDlfNextVpcConfigCreateFailsFastWhenPreExistenceReadSpendsBudget pins
// the F-07 fix (formal review of review_6d4b7104bfbc3cb7b182e840ec17ac70): the
// pre-existence read consumes budget, so the write carries its own guard. When
// the read spends the budget the create fails with an explicit
// DeadlineExceeded and issues no write; without the guard the service-layer
// budget check would answer DeadlineExceeded for a write that never fired, and
// the fail-closed recovery would record plan-backed phantom state for an entry
// that was certainly never written (the permission analogue is review 266068865).
func TestUnitDlfNextVpcConfigCreateFailsFastWhenPreExistenceReadSpendsBudget(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	updateCalls := 0
	r := &vpcConfigResource{
		lister: func(time.Duration) ([]interface{}, error) {
			listCalls++
			return nil, nil
		},
		updater: func(ctx context.Context, ups []interface{}, removals []interface{}, timeout time.Duration) error {
			updateCalls++
			return nil
		},
		// t0 sets the deadline (base+5m), the F-01 guard and the
		// pre-existence read both see base with budget left, and the F-07
		// write guard then sees a budget clamped to zero.
		now: vpcConfigTestNowQueue(base, base, base, base.Add(10*time.Minute)),
	}

	resourceSchema, objType := vpcConfigTestSchema(t, ctx, r)
	planValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
		"created_at":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a budget spent by the pre-existence read must fail the create")
	}
	if !strings.Contains(vpcConfigTestDiagnosticsText(resp.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("the failure must carry an explicit deadline-exceeded cause, got %v", resp.Diagnostics)
	}
	if listCalls != 1 || updateCalls != 0 {
		t.Fatalf("the pre-existence read runs once and no write may be issued behind a spent budget, got list=%d update=%d", listCalls, updateCalls)
	}
	var model vpcConfigResourceModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("reading the state: %v", diags)
	}
	if !model.Id.IsUnknown() {
		t.Fatalf("a write that never fired must not leave phantom managed state, got id=%q", model.Id.ValueString())
	}
}

// TestUnitDlfNextVpcConfigUpdateSkipsRemoteWriteWhenOptionsUnchanged pins the
// F-03 fix: UpdateVpcConfig replaces the entry wholesale and resets created_at
// on every write, so a plan whose extended options equal the state (a
// timeouts-only update) must not touch the remote at all — the entry, and its
// creation timestamp, stay untouched.
func TestUnitDlfNextVpcConfigUpdateSkipsRemoteWriteWhenOptionsUnchanged(t *testing.T) {
	ctx := context.Background()
	listCalls := 0
	updateCalls := 0
	r := &vpcConfigResource{
		lister: func(time.Duration) ([]interface{}, error) {
			listCalls++
			return nil, nil
		},
		updater: func(ctx context.Context, ups []interface{}, removals []interface{}, timeout time.Duration) error {
			updateCalls++
			return nil
		},
		now: vpcConfigTestNowQueue(time.Now()),
	}

	resourceSchema, objType := vpcConfigTestSchema(t, ctx, r)
	stateValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "vpc-test123"),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
		"created_at":       tftypes.NewValue(tftypes.String, "1730000000000"),
		"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
	})
	// The plan differs from the state only in the timeouts block.
	planValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "vpc-test123"),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
		"created_at":       tftypes.NewValue(tftypes.String, "1730000000000"),
		"timeouts":         vpcConfigTestTimeoutsValue(t, objType, map[string]string{"update": "6m"}),
	})
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Update(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a timeouts-only update must succeed without any remote write: %v", resp.Diagnostics)
	}
	if updateCalls != 0 {
		t.Fatalf("a timeouts-only update must not call UpdateVpcConfig, got %d calls", updateCalls)
	}
	if listCalls != 0 {
		t.Fatalf("a timeouts-only update must not read GetVpcConfig, got %d calls", listCalls)
	}
	var model vpcConfigResourceModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("reading the state after the update: %v", diags)
	}
	if model.CreatedAt.ValueString() != "1730000000000" {
		t.Fatalf("created_at must keep the stored value when no write happened, got %q", model.CreatedAt.ValueString())
	}
	if model.Id.ValueString() != "vpc-test123" || model.VpcId.ValueString() != "vpc-test123" {
		t.Fatalf("the state must keep the entry identity, got id=%q vpc_id=%q", model.Id.ValueString(), model.VpcId.ValueString())
	}
	var gotOptions map[string]string
	if diags := model.ExtendedOptions.ElementsAs(ctx, &gotOptions, false); diags.HasError() {
		t.Fatalf("reading the state options: %v", diags)
	}
	if gotOptions["key1"] != "value1" || len(gotOptions) != 1 {
		t.Fatalf("the state must keep the options, got %v", gotOptions)
	}
}

// TestUnitDlfNextVpcConfigUpdateFailsFastOnExhaustedBudget pins the F-01 fix
// on the update path: a real options change behind an already-spent budget
// must fail with an explicit DeadlineExceeded before the write.
func TestUnitDlfNextVpcConfigUpdateFailsFastOnExhaustedBudget(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	updateCalls := 0
	r := &vpcConfigResource{
		lister: func(time.Duration) ([]interface{}, error) {
			listCalls++
			return nil, nil
		},
		updater: func(ctx context.Context, ups []interface{}, removals []interface{}, timeout time.Duration) error {
			updateCalls++
			return nil
		},
		now: vpcConfigTestNowQueue(base, base.Add(10*time.Minute)),
	}

	resourceSchema, objType := vpcConfigTestSchema(t, ctx, r)
	stateValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "vpc-test123"),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
		"created_at":       tftypes.NewValue(tftypes.String, "1730000000000"),
		"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
	})
	planValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "vpc-test123"),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key2": tftypes.NewValue(tftypes.String, "value2")}),
		"created_at":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
	})
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Update(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an exhausted budget must fail the update")
	}
	if !strings.Contains(vpcConfigTestDiagnosticsText(resp.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("the failure must carry an explicit deadline-exceeded cause, got %v", resp.Diagnostics)
	}
	if updateCalls != 0 || listCalls != 0 {
		t.Fatalf("no call may happen behind an exhausted budget, got update=%d list=%d", updateCalls, listCalls)
	}
}

// TestUnitDlfNextVpcConfigDeleteReportsBudgetExhaustionAfterRemoval pins the
// F-01 fix on the delete verify loop: once the removal has succeeded, a budget
// that is already spent must surface as an explicit DeadlineExceeded instead of
// a zero-iteration loop that reads as the false "still present" business
// failure.
func TestUnitDlfNextVpcConfigDeleteReportsBudgetExhaustionAfterRemoval(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	var removals []interface{}
	r := &vpcConfigResource{
		lister: func(time.Duration) ([]interface{}, error) {
			listCalls++
			return nil, nil
		},
		updater: func(ctx context.Context, ups []interface{}, rem []interface{}, timeout time.Duration) error {
			removals = rem
			return nil
		},
		// deadline, entry guard, write budget, then the pre-loop clock at
		// base+10m: the deadline (base+5m) has passed after the write.
		now: vpcConfigTestNowQueue(base, base.Add(time.Minute), base.Add(time.Minute), base.Add(10*time.Minute)),
	}

	resourceSchema, objType := vpcConfigTestSchema(t, ctx, r)
	stateValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "vpc-test123"),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
		"created_at":       tftypes.NewValue(tftypes.String, "1730000000000"),
		"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a spent verification budget must fail the delete")
	}
	if !strings.Contains(vpcConfigTestDiagnosticsText(resp.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("the failure must carry an explicit deadline-exceeded cause, got %v", resp.Diagnostics)
	}
	if strings.Contains(vpcConfigTestDiagnosticsText(resp.Diagnostics), "still present") {
		t.Fatalf("budget exhaustion must not read as the entry being still present, got %v", resp.Diagnostics)
	}
	if len(removals) != 1 || removals[0] != "vpc-test123" {
		t.Fatalf("the removal must have been issued exactly once, got %v", removals)
	}
	if listCalls != 0 {
		t.Fatalf("a spent verification budget must not issue verification reads, got %d", listCalls)
	}
}

// TestUnitDlfNextVpcConfigDeleteFailsFastOnExhaustedBudget pins the F-01 entry
// guard on the delete path: an already-spent budget removes nothing.
func TestUnitDlfNextVpcConfigDeleteFailsFastOnExhaustedBudget(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	updateCalls := 0
	r := &vpcConfigResource{
		lister: func(time.Duration) ([]interface{}, error) {
			listCalls++
			return nil, nil
		},
		updater: func(ctx context.Context, ups []interface{}, removals []interface{}, timeout time.Duration) error {
			updateCalls++
			return nil
		},
		now: vpcConfigTestNowQueue(base, base.Add(10*time.Minute)),
	}

	resourceSchema, objType := vpcConfigTestSchema(t, ctx, r)
	stateValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "vpc-test123"),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
		"created_at":       tftypes.NewValue(tftypes.String, "1730000000000"),
		"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(ctx, req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an exhausted budget must fail the delete")
	}
	if !strings.Contains(vpcConfigTestDiagnosticsText(resp.Diagnostics), context.DeadlineExceeded.Error()) {
		t.Fatalf("the failure must carry an explicit deadline-exceeded cause, got %v", resp.Diagnostics)
	}
	if updateCalls != 0 || listCalls != 0 {
		t.Fatalf("no call may happen behind an exhausted budget, got update=%d list=%d", updateCalls, listCalls)
	}
}

// TestUnitDlfNextVpcConfigWaitForEntryFailsFastOnExhaustedBudget pins the F-01
// guard of the post-write verification: a non-positive budget reports an
// explicit DeadlineExceeded without a single read, instead of running zero
// iterations and reading as "the write is not visible yet" — a false failure
// after a write that already succeeded.
func TestUnitDlfNextVpcConfigWaitForEntryFailsFastOnExhaustedBudget(t *testing.T) {
	ctx := context.Background()
	listCalls := 0
	r := &vpcConfigResource{
		lister: func(time.Duration) ([]interface{}, error) {
			listCalls++
			return nil, nil
		},
		now: vpcConfigTestNowQueue(time.Now()),
	}

	_, err := r.waitForVpcConfigEntry(ctx, "vpc-test123", map[string]string{"key1": "value1"}, 0)

	if err == nil {
		t.Fatal("a zero verification budget must fail")
	}
	if !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("the failure must carry an explicit deadline-exceeded cause, got %v", err)
	}
	if listCalls != 0 {
		t.Fatalf("a zero verification budget must not issue reads, got %d", listCalls)
	}
}

// TestUnitDlfNextVpcConfigCreateKeepsEntryManagedWhenVerificationFails pins
// the F-01 fix: the upsert of a create has already taken effect when the
// verification read fails, so the written entry must be recorded in the state
// instead of being orphaned behind the failed create (whose retry would then
// be rejected by the pre-existence check and need a manual import).
func TestUnitDlfNextVpcConfigCreateKeepsEntryManagedWhenVerificationFails(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		name           string
		lister         func(call int) ([]interface{}, error)
		wantCreatedAt  string
		wantManageFrom string // "plan" or "remote"
	}{
		{
			name: "every verification read fails",
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					// The pre-existence check: no trusted VPC yet.
					return nil, nil
				}
				return nil, errors.New("GetVpcConfig is down")
			},
			wantCreatedAt:  "",
			wantManageFrom: "plan",
		},
		{
			name: "the verification read fails but a re-read returns the entry",
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				if call == 2 {
					return nil, errors.New("GetVpcConfig is flaky")
				}
				return []interface{}{map[string]interface{}{
					"vpcId":           "vpc-test123",
					"createdAt":       "1730000000000",
					"extendedOptions": map[string]interface{}{"key1": "value1"},
				}}, nil
			},
			wantCreatedAt:  "1730000000000",
			wantManageFrom: "remote",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listCalls := 0
			var updates []interface{}
			r := &vpcConfigResource{
				lister: func(time.Duration) ([]interface{}, error) {
					listCalls++
					return tc.lister(listCalls)
				},
				updater: func(ctx context.Context, ups []interface{}, removals []interface{}, timeout time.Duration) error {
					updates = ups
					return nil
				},
			}

			schemaResp := fwresource.SchemaResponse{}
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			resourceSchema := schemaResp.Schema
			objType, ok := resourceSchema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", resourceSchema.Type().TerraformType(ctx))
			}

			planValue := tftypes.NewValue(objType, map[string]tftypes.Value{
				"id":               tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
				"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
				"created_at":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
			})
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(ctx, req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("the failed verification read must still surface as a create error")
			}
			if len(updates) != 1 {
				t.Fatalf("the upsert must happen exactly once, got %d", len(updates))
			}
			entry, ok := updates[0].(map[string]interface{})
			if !ok || entry["vpcId"] != "vpc-test123" {
				t.Fatalf("the upsert must carry the planned entry, got %#v", updates[0])
			}

			// The entry stays managed: the state carries the identity and the
			// options even though the create reported an error.
			var model vpcConfigResourceModel
			if diags := resp.State.Get(ctx, &model); diags.HasError() {
				t.Fatalf("reading the state after the failed create: %v", diags)
			}
			if model.Id.ValueString() != "vpc-test123" || model.VpcId.ValueString() != "vpc-test123" {
				t.Fatalf("the failed create must keep the written entry managed, got id=%q vpc_id=%q", model.Id.ValueString(), model.VpcId.ValueString())
			}
			var gotOptions map[string]string
			if diags := model.ExtendedOptions.ElementsAs(ctx, &gotOptions, false); diags.HasError() {
				t.Fatalf("reading the state options: %v", diags)
			}
			if gotOptions["key1"] != "value1" || len(gotOptions) != 1 {
				t.Fatalf("the managed entry must carry the written options (from %s), got %v (want map[key1:value1])", tc.wantManageFrom, gotOptions)
			}
			if model.CreatedAt.ValueString() != tc.wantCreatedAt {
				t.Fatalf("created_at = %q, want %q", model.CreatedAt.ValueString(), tc.wantCreatedAt)
			}
			if model.Id.IsUnknown() || model.VpcId.IsUnknown() {
				t.Fatal("the managed identity must be known after the failed create")
			}
		})
	}
}

// TestUnitDlfNextVpcConfigExplicitClientError pins the review 266068859 fix:
// every non-throttling 4xx answer proves the write was refused before any
// state changed — 404/409/422-class rejections are just as conclusive as
// 400/401/403 — while 429, 5xx and transport failures keep the write outcome
// unknown.
func TestUnitDlfNextVpcConfigExplicitClientError(t *testing.T) {
	for _, tc := range []struct {
		name       string
		err        error
		wantClient bool
	}{
		{name: "nil is never a client error", err: nil, wantClient: false},
		{name: "400", err: vpcConfigSDKErrorValue(400), wantClient: true},
		{name: "401", err: vpcConfigSDKErrorValue(401), wantClient: true},
		{name: "403", err: vpcConfigSDKErrorValue(403), wantClient: true},
		{name: "404", err: vpcConfigSDKErrorValue(404), wantClient: true},
		{name: "409", err: vpcConfigSDKErrorValue(409), wantClient: true},
		{name: "422", err: vpcConfigSDKErrorValue(422), wantClient: true},
		{name: "429 throttling leaves the outcome unknown", err: vpcConfigSDKErrorValue(429), wantClient: false},
		{name: "500 leaves the outcome unknown", err: vpcConfigSDKErrorValue(500), wantClient: false},
		{name: "a plain transport failure leaves the outcome unknown", err: errors.New("connection reset by peer"), wantClient: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := vpcConfigExplicitClientError(tc.err); got != tc.wantClient {
				t.Fatalf("vpcConfigExplicitClientError(%v) = %v, want %v", tc.err, got, tc.wantClient)
			}
		})
	}
}

// TestUnitDlfNextVpcConfigPollWait pins the review 266068863 wait: the
// verification poll pauses at most one interval, never past the deadline, and
// stops immediately when the apply is cancelled.
func TestUnitDlfNextVpcConfigPollWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := &vpcConfigResource{}
	start := time.Now()
	if err := r.vpcConfigPollWait(ctx, time.Now().Add(5*time.Minute)); !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled apply must return context.Canceled, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("a cancelled apply must not sleep the poll interval, slept %v", elapsed)
	}

	current := time.Now()
	frozen := &vpcConfigResource{now: func() time.Time { return current }}
	if err := frozen.vpcConfigPollWait(context.Background(), current.Add(-time.Millisecond)); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("a spent budget must return DeadlineExceeded without sleeping, got %v", err)
	}

	if err := r.vpcConfigPollWait(context.Background(), time.Now().Add(20*time.Millisecond)); err != nil {
		t.Fatalf("a live budget within the deadline must wait and return nil, got %v", err)
	}
}

// TestUnitDlfNextVpcConfigDeletePollStopsOnCancellation drives Delete with a
// removal whose verification keeps listing the entry while the apply is
// cancelled mid-poll (review 266068863): the interruption must be reported
// immediately instead of sleeping out the remaining delete budget, and the
// wording must tell the user the removal may still be applied.
func TestUnitDlfNextVpcConfigDeletePollStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	currentTime := time.Now()
	listCalls := 0
	updateCalls := 0
	r := &vpcConfigResource{
		lister: func(time.Duration) ([]interface{}, error) {
			listCalls++
			cancel()
			return []interface{}{map[string]interface{}{
				"vpcId":           "vpc-test123",
				"createdAt":       "1730000000000",
				"extendedOptions": map[string]interface{}{"key1": "value1"},
			}}, nil
		},
		updater: func(ctx context.Context, updates []interface{}, removals []interface{}, timeout time.Duration) error {
			updateCalls++
			return nil
		},
		now: func() time.Time { return currentTime },
	}

	resourceSchema, objType := vpcConfigTestSchema(t, ctx, r)
	stateValue := tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "vpc-test123"),
		"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
		"extended_options": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")}),
		"created_at":       tftypes.NewValue(tftypes.String, "1730000000000"),
		"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	start := time.Now()
	r.Delete(ctx, req, resp)

	diagnostics := vpcConfigTestDiagnosticsText(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "interrupted before completion") {
		t.Fatalf("a cancelled apply must report the interrupted removal verification: %s", diagnostics)
	}
	if updateCalls != 1 || listCalls != 1 {
		t.Fatalf("the cancelled poll must remove once and re-list once: update=%d list=%d", updateCalls, listCalls)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("the cancelled poll must not sleep the delete poll interval, slept %v", elapsed)
	}
}

// TestUnitDlfNextVpcConfigCreatedAtModifierTreatsNullAndEmptyOptionsAsEqual
// pins the review 266068864 fix: the created_at plan modifier compares the
// extended options through the same nil/empty-equivalent normalization as the
// apply-side fast path. The raw types.Map.Equal treats null and {} as
// different, which planned an unknown timestamp for a no-op update and failed
// the post-apply consistency check.
func TestUnitDlfNextVpcConfigCreatedAtModifierTreatsNullAndEmptyOptionsAsEqual(t *testing.T) {
	ctx := context.Background()
	r := &vpcConfigResource{}
	resourceSchema, objType := vpcConfigTestSchema(t, ctx, r)

	nullOptions := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, nil)
	emptyOptions := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{})
	filledOptions := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, "value1")})
	// Sonus review F-01 of review_89e5540eb7cc3c3792fa62edc28987e4: a plan whose
	// extended_options are wholly (or partially) unknown must not have its
	// created_at pinned to the stored timestamp — vpcConfigOptionsFromModel
	// normalizes both unknown forms to nil, which would compare equal to an old
	// null/{} while apply can still resolve the map non-empty and reset the
	// timestamp, failing the post-apply consistency check.
	unknownOptions := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, tftypes.UnknownValue)
	partiallyUnknownOptions := tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{"key1": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)})

	modelValue := func(extendedOptions tftypes.Value) tftypes.Value {
		return tftypes.NewValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "vpc-test123"),
			"vpc_id":           tftypes.NewValue(tftypes.String, "vpc-test123"),
			"extended_options": extendedOptions,
			"created_at":       tftypes.NewValue(tftypes.String, "1730000000000"),
			"timeouts":         tftypes.NewValue(objType.AttributeTypes["timeouts"], nil),
		})
	}

	for _, tc := range []struct {
		name         string
		planOptions  tftypes.Value
		stateOptions tftypes.Value
		wantKept     bool
	}{
		{name: "a plan null over a state empty map keeps the stored timestamp", planOptions: nullOptions, stateOptions: emptyOptions, wantKept: true},
		{name: "a plan empty map over a state null keeps the stored timestamp", planOptions: emptyOptions, stateOptions: nullOptions, wantKept: true},
		{name: "unchanged empty options keep the stored timestamp", planOptions: emptyOptions, stateOptions: emptyOptions, wantKept: true},
		{name: "a changed options map plans an unknown timestamp", planOptions: filledOptions, stateOptions: nullOptions, wantKept: false},
		{name: "a wholly unknown plan over a state null plans an unknown timestamp", planOptions: unknownOptions, stateOptions: nullOptions, wantKept: false},
		{name: "a wholly unknown plan over a state empty map plans an unknown timestamp", planOptions: unknownOptions, stateOptions: emptyOptions, wantKept: false},
		{name: "a partially unknown plan over a state filled map plans an unknown timestamp", planOptions: partiallyUnknownOptions, stateOptions: filledOptions, wantKept: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			modifier := vpcConfigCreatedAtResetsOnUpdate{}
			req := planmodifier.StringRequest{
				Plan:       tfsdk.Plan{Schema: resourceSchema, Raw: modelValue(tc.planOptions)},
				State:      tfsdk.State{Schema: resourceSchema, Raw: modelValue(tc.stateOptions)},
				Path:       path.Root("created_at"),
				PlanValue:  types.StringValue("1730000000000"),
				StateValue: types.StringValue("1730000000000"),
			}
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			modifier.PlanModifyString(ctx, req, resp)
			if tc.wantKept {
				if !resp.PlanValue.Equal(types.StringValue("1730000000000")) {
					t.Fatalf("equivalent options must keep the stored timestamp, got %v", resp.PlanValue)
				}
			} else if !resp.PlanValue.IsUnknown() {
				t.Fatalf("a changed options map must plan an unknown timestamp, got %v", resp.PlanValue)
			}
		})
	}
}
