package threatdetection

import (
	"context"
	"net/url"
	"testing"
	"time"

	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwdatasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitThreatDetectionVendorsDataSourceRoleFor(t *testing.T) {
	if got := vendorsDataSourceRoleFor(vendorsDataSourceModel{RoleFor: types.Int64Null()}); got != nil {
		t.Fatalf("null role_for = %v, want nil", *got)
	}
	if got := vendorsDataSourceRoleFor(vendorsDataSourceModel{RoleFor: types.Int64Value(0)}); got != nil {
		t.Fatalf("zero role_for = %v, want nil", *got)
	}
	role := vendorsDataSourceRoleFor(vendorsDataSourceModel{RoleFor: types.Int64Value(42)})
	if role == nil || *role != 42 {
		t.Fatalf("non-zero role_for = %v, want 42", role)
	}
}

func TestUnitThreatDetectionVendorsSort(t *testing.T) {
	vendors := []map[string]interface{}{
		{"VendorId": "vd-b", "VendorName": "beta"},
		{"VendorId": "vd-a", "VendorName": "alpha"},
	}
	sortThreatDetectionVendors(vendors)
	if threatDetectionVendorString(vendors[0]["VendorId"]) != "vd-a" {
		t.Fatalf("first vendor = %v, want vd-a", vendors[0]["VendorId"])
	}
}

func TestUnitThreatDetectionVendorsDataSourceListForwardsRoleFor(t *testing.T) {
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		return 200, vendorUnitListBody(nil, "")
	}, nil)

	member := vendorsDataSourceModel{RoleFor: types.Int64Value(42)}
	if _, err := listThreatDetectionVendors(context.Background(), client, threatDetectionVendorBaseRequest(client, vendorsDataSourceRoleFor(member)), 30*time.Second); err != nil {
		t.Fatalf("listing with member role_for: %v", err)
	}
	zero := vendorsDataSourceModel{RoleFor: types.Int64Value(0)}
	if _, err := listThreatDetectionVendors(context.Background(), client, threatDetectionVendorBaseRequest(client, vendorsDataSourceRoleFor(zero)), 30*time.Second); err != nil {
		t.Fatalf("listing with zero role_for: %v", err)
	}

	forms := recorder.formsFor("ListVendors")
	if len(forms) != 2 {
		t.Fatalf("ListVendors forms = %d, want 2", len(forms))
	}
	if got := forms[0].Get("RoleFor"); got != "42" {
		t.Fatalf("member RoleFor = %q, want 42", got)
	}
	if _, present := forms[1]["RoleFor"]; present {
		t.Fatalf("zero role_for sent RoleFor=%q, want absent", forms[1].Get("RoleFor"))
	}
	if got := forms[0].Get("Lang"); got != "en" {
		t.Fatalf("Lang = %q, want en", got)
	}
}

func TestUnitThreatDetectionVendorsDataSourceRoleForSchemaValidators(t *testing.T) {
	d := &vendorsDataSource{}
	var schemaResp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building data source schema: %v", schemaResp.Diagnostics)
	}
	roleFor, ok := schemaResp.Schema.Attributes["role_for"].(fwdatasourceschema.Int64Attribute)
	if !ok {
		t.Fatal("role_for is not an Int64Attribute")
	}
	if len(roleFor.Validators) == 0 {
		t.Fatal("role_for has no validators")
	}
	for _, tc := range []struct {
		value   int64
		wantErr bool
	}{
		{value: -1, wantErr: true},
		{value: 0},
		{value: 42},
	} {
		if got := validateResourceInt64Attribute(t, roleFor.Validators, tc.value); got != tc.wantErr {
			t.Fatalf("role_for %d diagnostics.HasError() = %t, want %t", tc.value, got, tc.wantErr)
		}
	}
}
