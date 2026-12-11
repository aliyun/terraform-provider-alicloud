package dlfnext

import (
	"context"
	"errors"
	"testing"
	"time"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestUnitDlfNextVpcConfigCreateKeepsEntryManagedWhenWriteCallFails pins the
// F-02 fix: the UpdateVpcConfig write of a create may be committed remotely
// even though the call reports an error (a lost response). A re-read that
// still returns the entry keeps it managed, so a retry or refresh converges
// instead of orphaning it behind the failed create. A re-read that itself
// fails leaves the write outcome unknown, so the plan-backed state still keeps
// the entry managed; only a re-read that succeeds without the entry writes no
// state, because claiming an entry the service confirms to be absent would
// fabricate management.
func TestUnitDlfNextVpcConfigCreateKeepsEntryManagedWhenWriteCallFails(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		name          string
		lister        func(call int) ([]interface{}, error)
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
			wantManaged:   true,
			wantCreatedAt: "1730000000000",
		},
		{
			name: "the write failed and the entry never landed",
			lister: func(call int) ([]interface{}, error) {
				return nil, nil
			},
			wantManaged: false,
		},
		{
			name: "the write failed and the re-read is down",
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				return nil, errors.New("GetVpcConfig is down")
			},
			// The re-read failure leaves the write outcome unknown, so the
			// plan-backed state keeps the entry managed (created_at stays null
			// until a later refresh reconciles it) instead of orphaning it.
			wantManaged: true,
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
					return errors.New("connection reset by peer")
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
