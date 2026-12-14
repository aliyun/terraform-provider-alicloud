package dlfnext

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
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
	return permissionDeleteStateValueWithDeleteTimeout(t, ctx, r, "")
}

// permissionDeleteStateValueWithDeleteTimeout additionally overrides the delete
// timeout, so a verification loop can be driven against a deliberately small
// budget without waiting the default interval out.
func permissionDeleteStateValueWithDeleteTimeout(t *testing.T, ctx context.Context, r *permissionResource, deleteTimeout string) tftypes.Value {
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
	if deleteTimeout != "" {
		timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
		if !ok {
			t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
		}
		attributes := map[string]tftypes.Value{}
		for name := range timeoutsType.AttributeTypes {
			attributes[name] = tftypes.NewValue(timeoutsType.AttributeTypes[name], nil)
		}
		if _, ok := timeoutsType.AttributeTypes["delete"]; !ok {
			t.Fatalf("timeouts block has no %q attribute", "delete")
		}
		attributes["delete"] = tftypes.NewValue(tftypes.String, deleteTimeout)
		values["timeouts"] = tftypes.NewValue(timeoutsType, attributes)
	}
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
// revoke whose verification keeps listing the entry while the apply is
// cancelled mid-poll: the poll must report the interruption immediately
// instead of sleeping out the remaining delete budget. (Cancelling before
// Delete starts is the F-04 entry guard's own fast-fail and is covered by the
// budget-exhaustion tests; this case pins the interruption wording the poll
// emits so a cancelled destroy re-runs and reconciles.)
func TestUnitDlfNextPermissionDeletePollStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	currentTime := time.Now()
	listCalls := 0
	revokeCalls := 0
	r := &permissionResource{
		lister: func(_ context.Context, _ string, _ string, _ string, _ int, _ time.Duration) ([]interface{}, string, error) {
			listCalls++
			if listCalls == 2 {
				// The verification re-list races the apply cancellation: the
				// entry is still listed when the context goes away, which is
				// the interruption the poll below must report.
				cancel()
			}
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

// permissionWrappedTypedNotFoundError reproduces a typed 404 answer wrapped
// the way the service wraps its call errors, with a message matching none of
// the absent signatures: an unrelated typed 404 (a wrong path, a gateway
// answer, a 2xx body carrying the literal code "404") that must not be
// classified as catalog-absent (F-05 of
// review_6d4b7104bfbc3cb7b182e840ec17ac70).
func permissionWrappedTypedNotFoundError() error {
	return errs.WrapErrorf(
		&tea.SDKError{
			Code:       tea.String("NotFound"),
			Message:    tea.String("The permission is not found"),
			StatusCode: tea.Int(404),
		},
		errs.DefaultErrorMsg, "clg-test123", "/dlf/v1/auth/permissions/clg-test123/list", errs.AlibabaCloudSdkGoERROR,
	)
}

// TestUnitDlfNextPermissionCatalogAbsentMatcher pins the F-01 fix (matcher):
// the deleted-catalog and not-owned 403 answers, a typed 404 carrying the
// absent phrase, and the provider not-found path prove the catalog is absent;
// an unrelated typed 404 without the phrase, an account-level privilege 403,
// a 500 carrying the same phrase and a plain transport error must not (F-05
// of review_6d4b7104bfbc3cb7b182e840ec17ac70: the typed check alone is not
// proof, because the DlfNext APIs answer the absent catalog with a 403, never
// a bare typed 404).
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
			// F-05: a typed 404 whose message carries the absent signature is
			// proof, exactly like the 403/404 status branch.
			name: "a typed 404 carrying the absent phrase",
			err: &tea.SDKError{
				Code:       tea.String("NotFound"),
				Message:    tea.String("The catalog clg-test123 does not exist or does not belong to you"),
				StatusCode: tea.Int(404),
			},
			want: true,
		},
		{
			// F-05: a typed 404 without the phrase is not proof of absence: the
			// DlfNext APIs never answer a bare typed 404 for an absent catalog.
			name: "a typed 404 answer without the absent phrase",
			err: &tea.SDKError{
				Code:       tea.String("NotFound"),
				StatusCode: tea.Int(404),
			},
			want: false,
		},
		{
			name: "a typed 404 wrapped like the service wraps its call errors",
			err:  permissionWrappedTypedNotFoundError(),
			want: false,
		},
		{
			name: "a typed 404 double-wrapped",
			err:  errs.WrapError(permissionWrappedTypedNotFoundError()),
			want: false,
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

// permissionTestNowQueue returns a clock that yields the given times in order
// and keeps returning the last one afterwards, so a test can drive the budget
// guards deterministically (the same seam as vpcConfigTestNowQueue).
func permissionTestNowQueue(times ...time.Time) func() time.Time {
	index := 0
	return func() time.Time {
		if index >= len(times) {
			return times[len(times)-1]
		}
		current := times[index]
		index++
		return current
	}
}

// TestUnitDlfNextPermissionExpireTimeValue pins the F-09 fix: the remote
// expireTime echo may arrive as a JSON number (the ROA client decodes the body
// with the standard library, no UseNumber, so it lands as float64 — and
// fmt.Sprint renders 1.762398431157e+12 in scientific notation), so every
// numeric representation must normalize to the same fixed-point state string
// instead of drifting against the configured value.
func TestUnitDlfNextPermissionExpireTimeValue(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value interface{}
		want  string
	}{
		{name: "nil", value: nil, want: ""},
		{name: "the string form passes through", value: "1762398431157", want: "1762398431157"},
		{name: "the ISO form passes through", value: "2027-01-01T00:00:00Z", want: "2027-01-01T00:00:00Z"},
		{name: "the JSON-number form decoded as float64", value: 1762398431157.0, want: "1762398431157"},
		{name: "a float64 that fmt.Sprint would render scientifically", value: 1.762398431157e+12, want: "1762398431157"},
		{name: "the JSON-number form kept as json.Number", value: json.Number("1762398431157"), want: "1762398431157"},
		{name: "an int", value: 1762398431157, want: "1762398431157"},
		{name: "an int64", value: int64(1762398431157), want: "1762398431157"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := permissionExpireTimeValue(tc.value); got != tc.want {
				t.Fatalf("permissionExpireTimeValue(%v) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

// permissionStringListValue builds a known types.List of strings.
func permissionStringListValue(t *testing.T, values []string) types.List {
	t.Helper()
	list, diags := types.ListValueFrom(context.Background(), types.StringType, values)
	if diags.HasError() {
		t.Fatalf("building the list value: %v", diags)
	}
	return list
}

// TestUnitDlfNextPermissionConfiguredStringList pins the F-02 fix: the
// validation treats column_names/excluded_column_names order-insensitively,
// so the state must be written in the configured order instead of mirroring
// the remote echo's own order — a re-ordered echo would otherwise surface as a
// permanent diff on every plan. Remote-only values (the import path) are
// appended sorted, and an explicit empty list stays empty.
func TestUnitDlfNextPermissionConfiguredStringList(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name       string
		configured types.List
		remote     []string
		want       []string // nil means the result must be a null list
	}{
		{
			name:       "the configured order is authoritative over a re-ordered echo",
			configured: permissionStringListValue(t, []string{"colA", "colB", "colC"}),
			remote:     []string{"colB", "colC", "colA"},
			want:       []string{"colA", "colB", "colC"},
		},
		{
			name:       "remote-only values are appended sorted for determinism",
			configured: permissionStringListValue(t, []string{"colA"}),
			remote:     []string{"colZ", "colA", "colM"},
			want:       []string{"colA", "colM", "colZ"},
		},
		{
			name:       "configured values absent from the remote are dropped",
			configured: permissionStringListValue(t, []string{"colA", "colB"}),
			remote:     []string{"colA"},
			want:       []string{"colA"},
		},
		{
			// Multiset semantics (review 266068867): the second remote copy of
			// colB is not consumed by any configured entry, so it surfaces as
			// a sorted extra instead of being collapsed away.
			name:       "a repeated remote echo beyond the configured count surfaces as an extra",
			configured: permissionStringListValue(t, []string{"colA", "colB"}),
			remote:     []string{"colB", "colB", "colA"},
			want:       []string{"colA", "colB", "colB"},
		},
		{
			name:       "an explicit empty configured list stays empty",
			configured: permissionStringListValue(t, []string{}),
			remote:     nil,
			want:       []string{},
		},
		{
			name:       "a null configured list keeps the remote order (the import path)",
			configured: types.ListNull(types.StringType),
			remote:     []string{"colB", "colA"},
			want:       []string{"colB", "colA"},
		},
		{
			name:       "a null configured list with an empty remote stays null",
			configured: types.ListNull(types.StringType),
			remote:     nil,
			want:       nil,
		},
		{
			// Review 266068867: a set intersection would collapse the echo to
			// one copy, so the state would not match the configured list and
			// the apply would fail its consistency check.
			name:       "a duplicated remote echo keeps duplicated configured entries",
			configured: permissionStringListValue(t, []string{"colA", "colA"}),
			remote:     []string{"colA", "colA"},
			want:       []string{"colA", "colA"},
		},
		{
			name:       "configured duplicates beyond the remote count collapse to the remote copies",
			configured: permissionStringListValue(t, []string{"colA", "colA"}),
			remote:     []string{"colA"},
			want:       []string{"colA"},
		},
		{
			name:       "remote duplicates beyond the configured count surface as sorted extras",
			configured: permissionStringListValue(t, []string{"colA"}),
			remote:     []string{"colB", "colA", "colB"},
			want:       []string{"colA", "colB", "colB"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, diags := frameworkPermissionConfiguredStringList(ctx, tc.configured, tc.remote)
			if diags.HasError() {
				t.Fatalf("frameworkPermissionConfiguredStringList diagnostics: %v", diags)
			}
			if tc.want == nil {
				if !got.IsNull() {
					t.Fatalf("want a null list, got %v", got)
				}
				return
			}
			if got.IsNull() {
				t.Fatalf("want %v, got a null list", tc.want)
			}
			var gotValues []string
			if diags := got.ElementsAs(ctx, &gotValues, false); diags.HasError() {
				t.Fatalf("reading the list elements: %v", diags)
			}
			if !reflect.DeepEqual(gotValues, tc.want) {
				t.Fatalf("frameworkPermissionConfiguredStringList(%v, %v) = %v, want %v", tc.configured, tc.remote, gotValues, tc.want)
			}
		})
	}
}

// permissionCreatePlanValueWithColumns builds the raw plan of a TABLE-level
// create carrying column_names, so the create flow can be driven with content
// fields the remote echo may re-order or echo numerically.
func permissionCreatePlanValueWithColumns(t *testing.T, ctx context.Context, r *permissionResource, expireTime string, columnNames []string) tftypes.Value {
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
	values["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	values["catalog_id"] = tftypes.NewValue(tftypes.String, "clg-test123")
	values["principal"] = tftypes.NewValue(tftypes.String, "acs:ram::1234567890123456:user/tf-user")
	values["resource_type"] = tftypes.NewValue(tftypes.String, "TABLE")
	values["database"] = tftypes.NewValue(tftypes.String, "db1")
	values["table"] = tftypes.NewValue(tftypes.String, "tbl1")
	values["access"] = tftypes.NewValue(tftypes.String, "SELECT")
	if expireTime != "" {
		values["expire_time"] = tftypes.NewValue(tftypes.String, expireTime)
	}
	if columnNames != nil {
		elements := make([]tftypes.Value, 0, len(columnNames))
		for _, column := range columnNames {
			elements = append(elements, tftypes.NewValue(tftypes.String, column))
		}
		values["column_names"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elements)
	}
	return tftypes.NewValue(objType, values)
}

// TestUnitDlfNextPermissionCreateVerifiesNumericExpireAndConfiguredOrder pins
// F-02 and F-09 end to end on the create flow: a remote echo that answers the
// expireTime as a JSON number (decoded to float64) and re-orders the column
// list must still verify cleanly (the comparisons are representation- and
// order-insensitive), and the state keeps the configured order and the
// configured expire representation so an unchanged plan does not drift.
func TestUnitDlfNextPermissionCreateVerifiesNumericExpireAndConfiguredOrder(t *testing.T) {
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
			// The verification read: the expiry is echoed as a JSON number and
			// the column list in the service's own order.
			return []interface{}{map[string]interface{}{
				"principal":    "acs:ram::1234567890123456:user/tf-user",
				"resourceType": "TABLE",
				"database":     "db1",
				"table":        "tbl1",
				"access":       "SELECT",
				"expireTime":   1762398431157.0,
				"columns": map[string]interface{}{
					"columnNames": []interface{}{"colC", "colA", "colB"},
				},
			}}, "", nil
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

	planValue := permissionCreatePlanValueWithColumns(t, ctx, r, "1762398431157", []string{"colA", "colB", "colC"})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a numeric expiry and a re-ordered column echo must verify cleanly, got: %v", resp.Diagnostics)
	}
	if grants != 1 {
		t.Fatalf("the grant must happen exactly once, got %d", grants)
	}

	var model permissionResourceModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("reading the state after the create: %v", diags)
	}
	wantId := "clg-test123|acs:ram::1234567890123456:user/tf-user|TABLE|db1|tbl1|||SELECT"
	if model.Id.ValueString() != wantId {
		t.Fatalf("id = %q, want %q", model.Id.ValueString(), wantId)
	}
	if model.ExpireTime.ValueString() != "1762398431157" {
		t.Fatalf("expire_time = %q, want the configured %q without scientific notation", model.ExpireTime.ValueString(), "1762398431157")
	}
	var columnNames []string
	if diags := model.ColumnNames.ElementsAs(ctx, &columnNames, false); diags.HasError() {
		t.Fatalf("reading column_names: %v", diags)
	}
	if !reflect.DeepEqual(columnNames, []string{"colA", "colB", "colC"}) {
		t.Fatalf("column_names = %v, want the configured order [colA colB colC]", columnNames)
	}
}

// TestUnitDlfNextPermissionCreateFailsFastOnExhaustedBudget pins the F-04 fix
// on the create path: a budget that is already spent must surface as an
// explicit DeadlineExceeded before any list or grant call, instead of issuing
// reads and writes whose retry loops then read the outer cancel as a business
// failure of the create.
func TestUnitDlfNextPermissionCreateFailsFastOnExhaustedBudget(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	grants := 0
	r := &permissionResource{
		lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
			listCalls++
			return nil, "", nil
		},
		grant: func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
			grants++
			return nil, nil
		},
		// The second clock read (the budget guard) is already past the deadline
		// the first read set, so the remaining budget is spent up front.
		now: permissionTestNowQueue(base, base.Add(10*time.Minute)),
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	planValue := permissionCreatePlanValue(t, ctx, r)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}

	r.Create(ctx, req, resp)

	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "context deadline exceeded") {
		t.Fatalf("an exhausted budget must fail the create with DeadlineExceeded, got: %s", diagnostics)
	}
	if listCalls != 0 || grants != 0 {
		t.Fatalf("no list or grant call may be issued with a spent budget, got list=%d grant=%d", listCalls, grants)
	}
}

// TestUnitDlfNextPermissionUpdateFailsFastOnExhaustedBudget pins the F-04 fix
// on the update path: the spent budget must fail the update with an explicit
// DeadlineExceeded before the upsert grant is issued.
func TestUnitDlfNextPermissionUpdateFailsFastOnExhaustedBudget(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	grants := 0
	r := &permissionResource{
		grant: func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
			grants++
			return nil, nil
		},
		now: permissionTestNowQueue(base, base.Add(10*time.Minute)),
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	// The plan and the state carry the same identity, so the update proceeds
	// past the identity checks to the budget guard.
	planValue := permissionCreatePlanValue(t, ctx, r)
	stateValue := permissionDeleteStateValue(t, ctx, r)
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue},
		State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}

	r.Update(ctx, req, resp)

	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "context deadline exceeded") {
		t.Fatalf("an exhausted budget must fail the update with DeadlineExceeded, got: %s", diagnostics)
	}
	if grants != 0 {
		t.Fatalf("no grant call may be issued with a spent budget, got %d", grants)
	}
}

// TestUnitDlfNextPermissionDeleteFailsFastOnExhaustedBudget pins the F-04 fix
// on the destroy entry: a spent budget must fail the delete with an explicit
// DeadlineExceeded before the existence read and the revoke.
func TestUnitDlfNextPermissionDeleteFailsFastOnExhaustedBudget(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	revokeCalls := 0
	r := &permissionResource{
		lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
			listCalls++
			return []interface{}{permissionTestEntry()}, "", nil
		},
		revoke: func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
			revokeCalls++
			return map[string]interface{}{}, nil
		},
		now: permissionTestNowQueue(base, base.Add(10*time.Minute)),
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	stateValue := permissionDeleteStateValue(t, ctx, r)

	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}, resp)

	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "context deadline exceeded") {
		t.Fatalf("an exhausted budget must fail the delete with DeadlineExceeded, got: %s", diagnostics)
	}
	if listCalls != 0 || revokeCalls != 0 {
		t.Fatalf("no list or revoke call may be issued with a spent budget, got list=%d revoke=%d", listCalls, revokeCalls)
	}
}

// TestUnitDlfNextPermissionDeleteReportsBudgetExhaustionAfterRemoval pins the
// F-04 fix on the destroy verification: when the revoke itself succeeded but
// the budget is spent by the time the removal is to be verified, the delete
// reports an explicit DeadlineExceeded instead of a zero-iteration loop that
// reads as the false "still present" business failure.
func TestUnitDlfNextPermissionDeleteReportsBudgetExhaustionAfterRemoval(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	revokeCalls := 0
	r := &permissionResource{
		lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
			listCalls++
			return []interface{}{permissionTestEntry()}, "", nil
		},
		revoke: func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
			revokeCalls++
			return map[string]interface{}{}, nil
		},
		// deadline, entry guard, existence read, pre-revoke guard — then the
		// clock jumps past the deadline before the removal verification starts.
		now: permissionTestNowQueue(base, base, base, base, base.Add(10*time.Minute)),
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	stateValue := permissionDeleteStateValue(t, ctx, r)

	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}, resp)

	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "context deadline exceeded") {
		t.Fatalf("a spent verification budget must fail the delete with DeadlineExceeded, got: %s", diagnostics)
	}
	if strings.Contains(diagnostics, "still present") {
		t.Fatalf("a successful revoke must not be repudiated as a business failure, got: %s", diagnostics)
	}
	if revokeCalls != 1 || listCalls != 1 {
		t.Fatalf("the precheck list and the revoke must each run exactly once, got list=%d revoke=%d", listCalls, revokeCalls)
	}
}

// TestUnitDlfNextPermissionCreateFailsFastWhenPreExistenceReadSpendsBudget pins
// the pre-grant guard of review 266068865: when the pre-existence read consumes
// the whole budget, the service-layer guard would answer DeadlineExceeded
// without the grant ever being issued, and the fail-closed recovery would then
// write phantom state for a grant that certainly did not happen. The create
// must fail stateless — no grant call, error attributed to the caller's
// timeout.
func TestUnitDlfNextPermissionCreateFailsFastWhenPreExistenceReadSpendsBudget(t *testing.T) {
	ctx := context.Background()
	base := time.Now()
	listCalls := 0
	grants := 0
	r := &permissionResource{
		lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
			listCalls++
			// The pre-existence read: no such permission yet, so the create
			// proceeds past the identity check to the pre-grant guard.
			return nil, "", nil
		},
		grant: func(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
			grants++
			return nil, nil
		},
		// deadline, entry guard, pre-existence read — then the clock jumps past
		// the deadline before the grant is issued.
		now: permissionTestNowQueue(base, base, base, base.Add(10*time.Minute)),
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	planValue := permissionCreatePlanValue(t, ctx, r)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}

	r.Create(ctx, req, resp)

	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "context deadline exceeded") {
		t.Fatalf("a budget spent by the pre-existence read must fail the create with DeadlineExceeded, got: %s", diagnostics)
	}
	if listCalls != 1 || grants != 0 {
		t.Fatalf("only the pre-existence read may run and no grant may be issued, got list=%d grant=%d", listCalls, grants)
	}
}

// TestUnitDlfNextPermissionDeleteReportsDeadlineWhenVerificationTimesOut pins
// the post-loop deadline check of review 266068866: a revoke that succeeded but
// whose verification loop exhausted the budget mid-poll must be reported as
// DeadlineExceeded instead of falling through to the false "still present"
// verdict for an entry that merely outlived its verification window.
func TestUnitDlfNextPermissionDeleteReportsDeadlineWhenVerificationTimesOut(t *testing.T) {
	ctx := context.Background()
	listCalls := 0
	revokeCalls := 0
	r := &permissionResource{
		lister: func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
			listCalls++
			// The entry keeps being listed: the verification window is the only
			// thing that runs out.
			return []interface{}{permissionTestEntry()}, "", nil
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
	// A 20ms delete budget on a real clock: the revoke succeeds and the first
	// clamped poll wait spends the rest of the window.
	stateValue := permissionDeleteStateValueWithDeleteTimeout(t, ctx, r, "20ms")

	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}, resp)

	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "context deadline exceeded") {
		t.Fatalf("an exhausted verification window must be reported as DeadlineExceeded, got: %s", diagnostics)
	}
	if strings.Contains(diagnostics, "still present") {
		t.Fatalf("a revoke that only lost its verification window must not be repudiated as a business failure, got: %s", diagnostics)
	}
	if revokeCalls != 1 {
		t.Fatalf("the revoke must run exactly once, got %d", revokeCalls)
	}
	if listCalls < 1 || listCalls > 2 {
		t.Fatalf("the existence read plus at most one verification read, got %d", listCalls)
	}
}

// TestUnitDlfNextPermissionAccessResourceTypePairing pins the plan-time
// pairing: a column masking grant must carry COLUMN_MASKING in both the
// resource type and the access. The reverse combination is intentionally not
// rejected, because the API accepts a non-masking resource type whose access
// is COLUMN_MASKING (Sonus F-08 of review_bd74070ef0163b71bb287c2b23ea4f48).
func TestUnitDlfNextPermissionAccessResourceTypePairing(t *testing.T) {
	for _, tc := range []struct {
		name         string
		resourceType string
		access       string
		wantError    bool
	}{
		{name: "column masking pairs with the masking access", resourceType: "COLUMN_MASKING", access: "COLUMN_MASKING"},
		{name: "table keeps its ordinary access", resourceType: "TABLE", access: "SELECT"},
		{name: "catalog keeps its ordinary access", resourceType: "CATALOG", access: "ALL"},
		{name: "the masking resource type requires the masking access", resourceType: "COLUMN_MASKING", access: "SELECT", wantError: true},
		{name: "the masking access on another resource type is passed through", resourceType: "TABLE", access: "COLUMN_MASKING"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := permissionAccessPairingError(tc.resourceType, tc.access)
			if (err != nil) != tc.wantError {
				t.Fatalf("permissionAccessPairingError(%q, %q) = %v, want error = %v", tc.resourceType, tc.access, err, tc.wantError)
			}
		})
	}
}

// TestUnitDlfNextPermissionQualifierIncludesColumnMasking pins the qualifier
// set of the new type: a column masking permission targets a table, like a
// TABLE grant.
func TestUnitDlfNextPermissionQualifierIncludesColumnMasking(t *testing.T) {
	valid := permissionIdentity{catalogId: "clg-test123", principal: "p", resourceType: "COLUMN_MASKING", database: "db1", table: "tbl1", access: "COLUMN_MASKING"}
	if err := permissionQualifierError(valid); err != nil {
		t.Fatalf("permissionQualifierError(%+v) = %v, want no error", valid, err)
	}
	for name, identity := range map[string]permissionIdentity{
		"missing table":    {catalogId: "clg-test123", principal: "p", resourceType: "COLUMN_MASKING", database: "db1", access: "COLUMN_MASKING"},
		"missing database": {catalogId: "clg-test123", principal: "p", resourceType: "COLUMN_MASKING", table: "tbl1", access: "COLUMN_MASKING"},
		"carries a view":   {catalogId: "clg-test123", principal: "p", resourceType: "COLUMN_MASKING", database: "db1", table: "tbl1", view: "v1", access: "COLUMN_MASKING"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := permissionQualifierError(identity); err == nil {
				t.Fatalf("permissionQualifierError(%+v) = nil, want an error", identity)
			}
		})
	}
	err := permissionQualifierError(permissionIdentity{catalogId: "clg-test123", principal: "p", resourceType: "COLUMN", access: "COLUMN_MASKING"})
	if err == nil || !strings.Contains(err.Error(), "COLUMN_MASKING") {
		t.Fatalf("the unmodeled type message must list COLUMN_MASKING, got %v", err)
	}
}

// TestUnitDlfNextPermissionValidateConfigPairing drives the framework hook
// itself, so a mismatched resource_type/access pair is rejected at plan time
// and a matching pair (or an unknown value) is not.
func TestUnitDlfNextPermissionValidateConfigPairing(t *testing.T) {
	ctx := context.Background()
	r := &permissionResource{}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	build := func(resourceType, access tftypes.Value) tftypes.Value {
		values := map[string]tftypes.Value{}
		for name := range objType.AttributeTypes {
			values[name] = tftypes.NewValue(objType.AttributeTypes[name], nil)
		}
		values["catalog_id"] = tftypes.NewValue(tftypes.String, "clg-test123")
		values["principal"] = tftypes.NewValue(tftypes.String, "acs:ram::1234567890123456:user/tf-user")
		values["resource_type"] = resourceType
		values["access"] = access
		return tftypes.NewValue(objType, values)
	}
	for _, tc := range []struct {
		name         string
		resourceType tftypes.Value
		access       tftypes.Value
		wantError    bool
	}{
		{name: "matching masking pair", resourceType: tftypes.NewValue(tftypes.String, "COLUMN_MASKING"), access: tftypes.NewValue(tftypes.String, "COLUMN_MASKING")},
		{name: "ordinary table pair", resourceType: tftypes.NewValue(tftypes.String, "TABLE"), access: tftypes.NewValue(tftypes.String, "SELECT")},
		{name: "mismatched masking access", resourceType: tftypes.NewValue(tftypes.String, "COLUMN_MASKING"), access: tftypes.NewValue(tftypes.String, "SELECT"), wantError: true},
		{name: "masking access on another resource type is passed through", resourceType: tftypes.NewValue(tftypes.String, "TABLE"), access: tftypes.NewValue(tftypes.String, "COLUMN_MASKING")},
		{name: "unknown resource type is deferred", resourceType: tftypes.NewValue(tftypes.String, tftypes.UnknownValue), access: tftypes.NewValue(tftypes.String, "COLUMN_MASKING")},
		{name: "unknown access is deferred", resourceType: tftypes.NewValue(tftypes.String, "COLUMN_MASKING"), access: tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		{name: "null access is deferred to core", resourceType: tftypes.NewValue(tftypes.String, "COLUMN_MASKING"), access: tftypes.NewValue(tftypes.String, nil)},
		{name: "null resource type is deferred to core", resourceType: tftypes.NewValue(tftypes.String, nil), access: tftypes.NewValue(tftypes.String, "COLUMN_MASKING")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := &fwresource.ValidateConfigResponse{}
			r.ValidateConfig(ctx, fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: build(tc.resourceType, tc.access)}}, resp)
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("ValidateConfig diagnostics error = %v, want %v (%v)", resp.Diagnostics.HasError(), tc.wantError, resp.Diagnostics)
			}
		})
	}
}

// TestUnitDlfNextPermissionResourceTypeAcceptsColumnMasking pins the schema
// enumerations: the resource and its data source both accept COLUMN_MASKING
// and still reject the unmodeled COLUMN type.
func TestUnitDlfNextPermissionResourceTypeAcceptsColumnMasking(t *testing.T) {
	ctx := context.Background()
	check := func(t *testing.T, validators []validator.String, value string, wantError bool) {
		t.Helper()
		hasError := false
		for _, attributeValidator := range validators {
			resp := validator.StringResponse{}
			attributeValidator.ValidateString(ctx, validator.StringRequest{Path: path.Root("resource_type"), ConfigValue: types.StringValue(value)}, &resp)
			hasError = hasError || resp.Diagnostics.HasError()
		}
		if hasError != wantError {
			t.Fatalf("resource_type %q validation error = %v, want %v", value, hasError, wantError)
		}
	}

	resourceSchemaResp := fwresource.SchemaResponse{}
	(&permissionResource{}).Schema(ctx, fwresource.SchemaRequest{}, &resourceSchemaResp)
	resourceAttribute, ok := resourceSchemaResp.Schema.Attributes["resource_type"].(schema.StringAttribute)
	if !ok {
		t.Fatal("resource_type must be a string attribute")
	}
	check(t, resourceAttribute.Validators, "COLUMN_MASKING", false)
	check(t, resourceAttribute.Validators, "COLUMN", true)

	dataSchemaResp := datasource.SchemaResponse{}
	NewPermissionsDataSource().Schema(ctx, datasource.SchemaRequest{}, &dataSchemaResp)
	dataAttribute, ok := dataSchemaResp.Schema.Attributes["resource_type"].(datasourceschema.StringAttribute)
	if !ok {
		t.Fatal("the data source resource_type must be a string attribute")
	}
	check(t, dataAttribute.Validators, "COLUMN_MASKING", false)
	check(t, dataAttribute.Validators, "COLUMN", true)
}

// TestUnitDlfNextPermissionMaskingExpressionValidation pins the plan-time
// requirement the API enforces: every configured masking rule must carry a
// non-empty expression, while unknown expressions are deferred to apply.
func TestUnitDlfNextPermissionMaskingExpressionValidation(t *testing.T) {
	ruleType := permissionMaskingRuleObjectType()
	rule := func(column string, expression attr.Value) attr.Value {
		t.Helper()
		object, diags := types.ObjectValue(ruleType.AttrTypes, map[string]attr.Value{
			"column":     types.StringValue(column),
			"expression": expression,
			"transform":  types.StringNull(),
		})
		if diags.HasError() {
			t.Fatalf("building the masking rule: %v", diags)
		}
		return object
	}
	set := func(elements ...attr.Value) types.Set {
		t.Helper()
		value, diags := types.SetValue(ruleType, elements)
		if diags.HasError() {
			t.Fatalf("building the masking set: %v", diags)
		}
		return value
	}
	for _, tc := range []struct {
		name      string
		rules     types.Set
		wantError bool
	}{
		{name: "omitted block", rules: types.SetNull(ruleType)},
		{name: "expression set", rules: set(rule("phone", types.StringValue("CONCAT('***-**-****')")))},
		{name: "expression unknown is deferred", rules: set(rule("phone", types.StringUnknown()))},
		{name: "expression null is rejected", rules: set(rule("phone", types.StringNull())), wantError: true},
		{name: "expression empty is rejected", rules: set(rule("phone", types.StringValue(""))), wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := permissionMaskingExpressionError(tc.rules)
			if (err != nil) != tc.wantError {
				t.Fatalf("permissionMaskingExpressionError() = %v, want error = %v", err, tc.wantError)
			}
		})
	}
}
