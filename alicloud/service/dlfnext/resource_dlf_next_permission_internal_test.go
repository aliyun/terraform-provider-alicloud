package dlfnext

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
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

// permissionDeletedCatalogError reproduces the ListPermissions failure of a
// catalog that has been deleted (formal review F-01, RequestId
// 01A2348F-46FE-56BB-97F5-2D0D7CA0CC5A): the service answers HTTP 403 "has
// already been deleted" without a dedicated error code, wrapped exactly like
// ListPermissionsWithTimeout wraps its call errors.
func permissionDeletedCatalogError() error {
	return errs.WrapErrorf(
		&tea.SDKError{
			Code:       tea.String("Forbidden"),
			Message:    tea.String("The catalog clg-test123 has already been deleted, please create it first"),
			StatusCode: tea.Int(403),
		},
		errs.DefaultErrorMsg, "clg-test123", "/dlf/v1/auth/permissions/clg-test123/list", errs.AlibabaCloudSdkGoERROR,
	)
}

// TestUnitDlfNextPermissionCatalogAbsentMatcher pins the F-01 fix (matcher):
// the deleted-catalog and not-owned 403 answers, and the typed/provider
// not-found paths, prove the catalog is absent; an account-level privilege
// 403, a 500 carrying the same phrase and a plain transport error must not.
func TestUnitDlfNextPermissionCatalogAbsentMatcher(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "nil",
			err:  nil,
			want: false,
		},
		{
			name: "the deleted-catalog 403 exactly as the service wraps it",
			err:  permissionDeletedCatalogError(),
			want: true,
		},
		{
			name: "a double-wrapped deleted-catalog 403",
			err:  errs.WrapError(permissionDeletedCatalogError()),
			want: true,
		},
		{
			name: "the raw not-owned 403",
			err: &tea.SDKError{
				Code:       tea.String("Forbidden"),
				Message:    tea.String("The catalog does not exist or does not belong to you"),
				StatusCode: tea.Int(403),
			},
			want: true,
		},
		{
			name: "a typed 404 answer",
			err: &tea.SDKError{
				Code:       tea.String("NotFound"),
				StatusCode: tea.Int(404),
			},
			want: true,
		},
		{
			name: "the provider not-found path",
			err:  errs.WrapErrorf(errs.NotFoundErr("DlfNextPermission", "clg-test123"), errs.NotFoundMsg, nil),
			want: true,
		},
		{
			name: "the account-level privilege 403",
			err: &tea.SDKError{
				Code:       tea.String("Forbidden"),
				Message:    tea.String("You don't have privilege on any resource"),
				StatusCode: tea.Int(403),
			},
			want: false,
		},
		{
			name: "a privilege 403 wrapped like the service",
			err: errs.WrapErrorf(
				&tea.SDKError{
					Code:       tea.String("Forbidden"),
					Message:    tea.String("You don't have privilege on any resource"),
					StatusCode: tea.Int(403),
				},
				errs.DefaultErrorMsg, "clg-test123", "/dlf/v1/auth/permissions/clg-test123/list", errs.AlibabaCloudSdkGoERROR,
			),
			want: false,
		},
		{
			name: "a 500 carrying the deleted phrase",
			err: &tea.SDKError{
				Code:       tea.String("InternalError"),
				Message:    tea.String("the catalog has already been deleted"),
				StatusCode: tea.Int(500),
			},
			want: false,
		},
		{
			name: "a plain error carrying the deleted phrase",
			err:  errors.New("the catalog has already been deleted"),
			want: false,
		},
		{
			name: "a transport error without a status code",
			err: &tea.SDKError{
				Message: tea.String("connection reset by peer"),
			},
			want: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isPermissionCatalogAbsentError(tc.err); got != tc.want {
				t.Fatalf("isPermissionCatalogAbsentError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// TestUnitDlfNextPermissionCreateGrantErrorFailsClosed pins the F-02 fix
// (permission resource): a grant call that fails without proving the catalog
// absent falls back to a recovery read, and unless the entry is proven absent
// the failed create writes it to the state (fail closed) so the grant stays
// managed instead of being orphaned behind the error, where a retry would be
// rejected by the pre-existence check and need a manual import.
func TestUnitDlfNextPermissionCreateGrantErrorFailsClosed(t *testing.T) {
	ctx := context.Background()
	wantId := "clg-test123|acs:ram::1234567890123456:user/tf-user|CATALOG|||||SELECT"

	planExpire := "1730000000000"
	for _, tc := range []struct {
		name        string
		planExpire  *string
		grantErr    error
		lister      func(call int) ([]interface{}, error)
		wantError   bool
		wantManaged bool
		wantExpire  string
		wantCalls   int
	}{
		{
			name:        "the grant error proves the catalog is absent",
			grantErr:    permissionDeletedCatalogError(),
			wantError:   true,
			wantManaged: false,
			// Only the pre-existence check runs; a proven-absent catalog skips
			// the recovery read and leaves nothing in the state.
			wantCalls: 1,
		},
		{
			name:     "the recovery read fails with the catalog gone",
			grantErr: errors.New("BatchGrantPermissions transport failure"),
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				return nil, permissionDeletedCatalogError()
			},
			wantError:   true,
			wantManaged: false,
			wantCalls:   2,
		},
		{
			name:     "the recovery read fails without proving anything",
			grantErr: errors.New("BatchGrantPermissions transport failure"),
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				return nil, errors.New("ListPermissions is down")
			},
			wantError:   true,
			wantManaged: true,
			// The planned content is what the upsert sent, so it is recorded.
			wantExpire: "",
			wantCalls:  2,
		},
		{
			name:        "the entry is not visible to the recovery read",
			grantErr:    errors.New("BatchGrantPermissions transport failure"),
			lister:      func(call int) ([]interface{}, error) { return nil, nil },
			wantError:   true,
			wantManaged: true,
			wantExpire:  "",
			wantCalls:   2,
		},
		{
			name:       "the recovery read proves the exact entry took effect",
			planExpire: &planExpire,
			grantErr:   errors.New("BatchGrantPermissions transport failure"),
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				return []interface{}{permissionTestEntry()}, nil
			},
			wantError:   false,
			wantManaged: true,
			wantExpire:  "1730000000000",
			wantCalls:   2,
		},
		{
			name:       "the recovery read sees a different content",
			planExpire: &planExpire,
			grantErr:   errors.New("BatchGrantPermissions transport failure"),
			lister: func(call int) ([]interface{}, error) {
				if call == 1 {
					return nil, nil
				}
				entry := permissionTestEntry()
				entry["expireTime"] = "9999999999999"
				return []interface{}{entry}, nil
			},
			wantError:   true,
			wantManaged: true,
			// The remote content is recorded so the next plan exposes the
			// remaining difference instead of repudiating the granted entry.
			wantExpire: "9999999999999",
			wantCalls:  2,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listCalls := 0
			grants := 0
			r := &permissionResource{
				lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
					listCalls++
					if tc.lister != nil {
						objects, err := tc.lister(listCalls)
						return objects, "", err
					}
					return nil, "", nil
				},
				grant: func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
					grants++
					return nil, tc.grantErr
				},
			}

			schemaResp := fwresource.SchemaResponse{}
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			resourceSchema := schemaResp.Schema

			planValue := permissionCreatePlanValueWithExpire(t, ctx, r, tc.planExpire)
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(ctx, req, resp)

			if grants != 1 {
				t.Fatalf("the grant must be attempted exactly once, got %d", grants)
			}
			if tc.wantError && !resp.Diagnostics.HasError() {
				t.Fatal("the failed grant must still surface as a create error")
			}
			if !tc.wantError && resp.Diagnostics.HasError() {
				t.Fatalf("a proven granted entry must not surface as a create error, got: %v", resp.Diagnostics)
			}
			if listCalls != tc.wantCalls {
				t.Fatalf("ListPermissions calls = %d, want %d", listCalls, tc.wantCalls)
			}

			var model permissionResourceModel
			if diags := resp.State.Get(ctx, &model); diags.HasError() {
				t.Fatalf("reading the state after the failed grant: %v", diags)
			}
			if tc.wantManaged {
				if model.Id.ValueString() != wantId {
					t.Fatalf("the failed create must keep the granted permission managed, got id=%q (want %q)", model.Id.ValueString(), wantId)
				}
				if model.ExpireTime.ValueString() != tc.wantExpire {
					t.Fatalf("expire_time = %q, want %q", model.ExpireTime.ValueString(), tc.wantExpire)
				}
			} else if !model.Id.IsUnknown() {
				t.Fatalf("a proven-absent catalog must leave the create without state, got id=%q", model.Id.ValueString())
			}
		})
	}
}

// TestUnitDlfNextPermissionReadRemovesStateWhenCatalogDeleted pins the other
// half of the F-01 fix (permission resource): a refresh whose ListPermissions
// answers the deleted-catalog 403 removes the resource from the state instead
// of failing, because the permission cannot outlive its catalog.
func TestUnitDlfNextPermissionReadRemovesStateWhenCatalogDeleted(t *testing.T) {
	ctx := context.Background()
	r := &permissionResource{
		lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
			return nil, "", permissionDeletedCatalogError()
		},
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	stateValue := permissionDeleteStateValue(t, ctx, r)

	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}
	r.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("the deleted-catalog 403 must not fail the refresh: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the deleted catalog must remove the permission from the state, got %v", resp.State.Raw)
	}
}

// TestUnitDlfNextPermissionDeleteSucceedsWhenCatalogDeleted pins the F-01 fix
// on the destroy path: the deleted-catalog 403 during the precheck is a
// completed destroy (the permission cannot outlive its catalog), reported
// without error and without issuing a revoke against the gone catalog.
func TestUnitDlfNextPermissionDeleteSucceedsWhenCatalogDeleted(t *testing.T) {
	ctx := context.Background()
	listCalls := 0
	revokeCalls := 0
	r := &permissionResource{
		lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
			listCalls++
			return nil, "", permissionDeletedCatalogError()
		},
		revoke: func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
			revokeCalls++
			return map[string]interface{}{}, nil
		},
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	stateValue := permissionDeleteStateValue(t, ctx, r)

	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a deleted catalog is a completed destroy, got: %v", resp.Diagnostics)
	}
	if revokeCalls != 0 {
		t.Fatalf("no revoke may be issued against a deleted catalog, got %d", revokeCalls)
	}
	if listCalls != 1 {
		t.Fatalf("the precheck must be the only list call, got %d", listCalls)
	}
}
