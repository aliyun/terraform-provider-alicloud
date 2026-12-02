package dlfnext

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// permissionCreatePlanValue builds the raw plan of a CATALOG-level create so
// the internal tests can drive Create without a provider server.
func permissionCreatePlanValue(t *testing.T, ctx context.Context, r *permissionResource) tftypes.Value {
	return permissionCreatePlanValueWithExpire(t, ctx, r, nil)
}

// permissionCreatePlanValueWithExpire additionally sets expire_time, so a
// create whose configured expiry uses one representation can be verified
// against a remote echo in the other.
func permissionCreatePlanValueWithExpire(t *testing.T, ctx context.Context, r *permissionResource, expireTime *string) tftypes.Value {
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
	if expireTime != nil {
		values["expire_time"] = tftypes.NewValue(tftypes.String, *expireTime)
	}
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

// TestUnitDlfNextPermissionExpireTimeEqual pins the expire_time normalization
// (formal review F-02, review_963dab1e): the attribute accepts both the ISO
// and the millisecond representation, and a remote echo in the other
// representation must denote the same instant instead of reading as drift.
func TestUnitDlfNextPermissionExpireTimeEqual(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"", "", true},
		{"", "1798761600000", false},
		{"1798761600000", "", false},
		{"1798761600000", "1798761600000", true},
		{"2027-01-01T00:00:00Z", "2027-01-01T00:00:00Z", true},
		// The same instant in the two accepted representations.
		{"2027-01-01T00:00:00Z", "1798761600000", true},
		{"1798761600000", "2027-01-01T00:00:00Z", true},
		// Different instants stay different in every representation.
		{"2027-01-01T00:00:00Z", "1798761601000", false},
		{"2026-01-01T00:00:00Z", "1798761600000", false},
		// A value matching neither known form falls back to a raw comparison.
		{"soon", "soon", true},
		{"soon", "1798761600000", false},
	} {
		if got := permissionExpireTimeEqual(tc.a, tc.b); got != tc.want {
			t.Errorf("permissionExpireTimeEqual(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

// TestUnitDlfNextPermissionConfiguredExpireTime pins the state side of the
// same fix: when the configured expire_time denotes the same instant the
// remote echoes, the state keeps the configured representation so an
// unchanged plan does not read as drift.
func TestUnitDlfNextPermissionConfiguredExpireTime(t *testing.T) {
	for _, tc := range []struct {
		name       string
		configured types.String
		remote     string
		want       types.String
	}{
		{
			name:       "the remote echo normalizes to the other representation",
			configured: types.StringValue("2027-01-01T00:00:00Z"),
			remote:     "1798761600000",
			want:       types.StringValue("2027-01-01T00:00:00Z"),
		},
		{
			name:       "the remote echo keeps the configured representation",
			configured: types.StringValue("1798761600000"),
			remote:     "1798761600000",
			want:       types.StringValue("1798761600000"),
		},
		{
			name:       "a genuinely different instant keeps the remote value visible",
			configured: types.StringValue("2027-01-01T00:00:00Z"),
			remote:     "1798761601000",
			want:       types.StringValue("1798761601000"),
		},
		{
			name:       "an explicit configured value with no remote expiry stays empty",
			configured: types.StringValue(""),
			remote:     "",
			want:       types.StringValue(""),
		},
		{
			name:       "a null configured value keeps the remote value (the import path)",
			configured: types.StringNull(),
			remote:     "1798761600000",
			want:       types.StringValue("1798761600000"),
		},
		{
			name:       "a null configured value with no remote expiry stays null",
			configured: types.StringNull(),
			remote:     "",
			want:       types.StringNull(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := permissionConfiguredExpireTime(tc.configured, tc.remote)
			if !got.Equal(tc.want) {
				t.Fatalf("permissionConfiguredExpireTime(%v, %q) = %v, want %v", tc.configured, tc.remote, got, tc.want)
			}
		})
	}
}

// TestUnitDlfNextPermissionCreateVerifiesExpireTimeAcrossRepresentations pins
// the create verification of the same fix: a grant whose configured expiry is
// ISO and whose remote echo is the millisecond form of the same instant must
// verify cleanly (no error, no drift) and keep the configured representation
// in the state.
func TestUnitDlfNextPermissionCreateVerifiesExpireTimeAcrossRepresentations(t *testing.T) {
	ctx := context.Background()

	listCalls := 0
	grants := 0
	r := &permissionResource{
		lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
			listCalls++
			if listCalls == 1 {
				// The pre-existence check: no such permission yet.
				return nil, "", nil
			}
			// The verification read: the entry is visible, its expiry echoed
			// as the millisecond form of the configured instant.
			entry := permissionTestEntry()
			entry["expireTime"] = "1798761600000"
			return []interface{}{entry}, "", nil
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

	planExpire := "2027-01-01T00:00:00Z"
	planValue := permissionCreatePlanValueWithExpire(t, ctx, r, &planExpire)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a remote expiry in the other representation must verify cleanly, got: %v", resp.Diagnostics)
	}
	if grants != 1 {
		t.Fatalf("the grant must happen exactly once, got %d", grants)
	}

	var model permissionResourceModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("reading the state after the create: %v", diags)
	}
	if model.ExpireTime.ValueString() != "2027-01-01T00:00:00Z" {
		t.Fatalf("expire_time = %q, want the configured %q so an unchanged plan does not drift", model.ExpireTime.ValueString(), "2027-01-01T00:00:00Z")
	}
}

// permissionDeleteStateValue builds the raw state of a CATALOG-level entry so
// internal tests can drive Delete without a provider server.
func permissionDeleteStateValue(t *testing.T, ctx context.Context, r *permissionResource) tftypes.Value {
	t.Helper()
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	values := map[string]tftypes.Value{}
	for name := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(objType.AttributeTypes[name], nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, "clg-test123|acs:ram::1234567890123456:user/tf-user|CATALOG|||||SELECT")
	values["catalog_id"] = tftypes.NewValue(tftypes.String, "clg-test123")
	values["principal"] = tftypes.NewValue(tftypes.String, "acs:ram::1234567890123456:user/tf-user")
	values["resource_type"] = tftypes.NewValue(tftypes.String, "CATALOG")
	values["access"] = tftypes.NewValue(tftypes.String, "SELECT")
	return tftypes.NewValue(objType, values)
}

// TestUnitDlfNextPermissionPollWaitStopsOnCancellation pins the QA-R4-02 fix
// (permission resource): the delete-verification poll sleep must honor ctx
// cancellation instead of sleeping through it.
func TestUnitDlfNextPermissionPollWaitStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if err := permissionPollWait(ctx, permissionDeletePollInterval); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled ctx must return context.Canceled, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("cancelled ctx must not sleep the poll interval, slept %v", elapsed)
	}
	if err := permissionPollWait(context.Background(), 10*time.Millisecond); err != nil {
		t.Fatalf("live ctx must wait the interval and return nil, got %v", err)
	}
}

// TestUnitDlfNextPermissionDeletePollStopsOnCancellation drives Delete with a
// revoke whose verification keeps listing the entry while ctx is cancelled:
// the poll must report the interruption immediately instead of sleeping out
// the remaining delete budget.
func TestUnitDlfNextPermissionDeletePollStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	currentTime := time.Now()
	listCalls := 0
	revokeCalls := 0
	r := &permissionResource{
		lister: func(_ context.Context, _ string, _ string, _ string, _ int, _ time.Duration) ([]interface{}, string, error) {
			listCalls++
			return []interface{}{permissionTestEntry()}, "", nil
		},
		revoke: func(_ context.Context, _ string, _ []interface{}, _ time.Duration) (map[string]interface{}, error) {
			revokeCalls++
			return map[string]interface{}{}, nil
		},
		now: func() time.Time { return currentTime },
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	stateValue := permissionDeleteStateValue(t, ctx, r)

	cancel()
	start := time.Now()
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}, resp)

	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "interrupted before completion") {
		t.Fatalf("a cancelled apply must report the interrupted revoke verification: %s", diagnostics)
	}
	if revokeCalls != 1 || listCalls != 2 {
		t.Fatalf("the cancelled poll must precheck, revoke and re-list exactly once: revoke=%d list=%d", revokeCalls, listCalls)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("the cancelled poll must not sleep the delete poll interval, slept %v", elapsed)
	}
}
