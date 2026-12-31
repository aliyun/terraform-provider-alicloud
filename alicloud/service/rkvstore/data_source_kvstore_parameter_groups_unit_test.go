package rkvstore

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The data source engine_version wire filter mapping is a private pure helper; its public
// Read entry requires a configured Meta/API client, so the mapping is pinned directly in
// this owner-specific companion unit test file (one <owner>_unit_test.go per implementation).
func TestUnitKvstoreParameterGroupsDataSourceEngineVersionFilter(t *testing.T) {
	cases := []struct {
		name  string
		value types.String
		want  string
	}{
		{name: "null", value: types.StringNull(), want: ""},
		{name: "unknown", value: types.StringUnknown(), want: ""},
		{name: "empty", value: types.StringValue(""), want: ""},
		{name: "short form", value: types.StringValue("5"), want: "5.0"},
		{name: "canonical form", value: types.StringValue("5.0"), want: "5.0"},
		{name: "padded short form", value: types.StringValue(" 6 "), want: "6.0"},
		{name: "padded canonical form", value: types.StringValue(" 1.0 "), want: "1.0"},
	}
	for _, tc := range cases {
		if got := parameterGroupEngineVersionFilter(tc.value); got != tc.want {
			t.Fatalf("%s: parameterGroupEngineVersionFilter(%v) = %q, want %q", tc.name, tc.value, got, tc.want)
		}
	}
}
