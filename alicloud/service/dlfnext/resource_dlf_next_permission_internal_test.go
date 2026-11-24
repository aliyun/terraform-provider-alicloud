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

// permissionCreatePlanValue builds the raw plan of a CATALOG-level create so
// the internal tests can drive Create without a provider server.
func permissionCreatePlanValue(t *testing.T, ctx context.Context, r *permissionResource) tftypes.Value {
	t.Helper()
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
	values := map[string]tftypes.Value{}
	for name := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(objType.AttributeTypes[name], nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	values["catalog_id"] = tftypes.NewValue(tftypes.String, "clg-test123")
	values["principal"] = tftypes.NewValue(tftypes.String, "acs:ram::1234567890123456:user/tf-user")
	values["resource_type"] = tftypes.NewValue(tftypes.String, "CATALOG")
	values["access"] = tftypes.NewValue(tftypes.String, "SELECT")
	return tftypes.NewValue(objType, values)
}

func permissionTestEntry() map[string]interface{} {
	return map[string]interface{}{
		"principal":     "acs:ram::1234567890123456:user/tf-user",
		"resourceType":  "CATALOG",
		"access":        "SELECT",
		"expireTime":    "1730000000000",
		"columnMasking": map[string]interface{}{},
	}
}

// TestUnitDlfNextPermissionCreateKeepsGrantedPermissionManaged pins the F-01
// fix (permission resource): after BatchGrant succeeded and reported no
// per-entry failure, the verification read of a create can still fail or not
// see the entry yet. The granted permission must be recorded in the state so
// the failed create keeps it managed (tainted, retried or refreshed) instead
// of orphaning the grant behind the error, where a retry would be rejected by
// the pre-existence check and need a manual import.
func TestUnitDlfNextPermissionCreateKeepsGrantedPermissionManaged(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		name          string
		lister        func(call int) ([]interface{}, error)
		wantExpire    string
		wantManageSrc string // "plan" or "remote"
	}{
		{
			name: "the verification read fails and the re-read is down",
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					// The pre-existence check: no such permission yet.
					return nil, nil
				}
				return nil, errors.New("ListPermissions is down")
			},
			wantExpire:    "",
			wantManageSrc: "plan",
		},
		{
			name: "the entry is not visible yet and the re-read finds it",
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				if call == 2 {
					// The verification read: the grant is not visible yet.
					return nil, nil
				}
				return []interface{}{permissionTestEntry()}, nil
			},
			wantExpire:    "1730000000000",
			wantManageSrc: "remote",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listCalls := 0
			grants := 0
			r := &permissionResource{
				lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
					listCalls++
					objects, err := tc.lister(listCalls)
					return objects, "", err
				},
				grant: func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
					grants++
					return nil, nil
				},
			}

			schemaResp := fwresource.SchemaResponse{}
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			resourceSchema := schemaResp.Schema

			planValue := permissionCreatePlanValue(t, ctx, r)
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(ctx, req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("the failed verification read must still surface as a create error")
			}
			if grants != 1 {
				t.Fatalf("the grant must happen exactly once, got %d", grants)
			}

			var model permissionResourceModel
			if diags := resp.State.Get(ctx, &model); diags.HasError() {
				t.Fatalf("reading the state after the failed create: %v", diags)
			}
			wantId := "clg-test123|acs:ram::1234567890123456:user/tf-user|CATALOG|||||SELECT"
			if model.Id.ValueString() != wantId {
				t.Fatalf("the failed create must keep the granted permission managed, got id=%q (want %q)", model.Id.ValueString(), wantId)
			}
			if model.ExpireTime.ValueString() != tc.wantExpire {
				t.Fatalf("expire_time = %q, want %q (managed from %s)", model.ExpireTime.ValueString(), tc.wantExpire, tc.wantManageSrc)
			}
			if model.Id.IsUnknown() {
				t.Fatal("the managed identity must be known after the failed create")
			}
		})
	}
}
