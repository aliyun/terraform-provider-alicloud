package polardb

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitPolarDBCrossCloudProxyInfoValidator(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "valid object", value: `{"Action":"DescribeDBClusters"}`},
		{name: "empty object", value: `{}`},
		{name: "json null is not an object", value: `null`, wantErr: true},
		{name: "not a json object", value: `not-a-json-object`, wantErr: true},
		{name: "json array is not an object", value: `[]`, wantErr: true},
		{name: "json string is not an object", value: `"null"`, wantErr: true},
		{name: "json number is not an object", value: `123`, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var resp validator.StringResponse
			crossCloudProxyInfoValidator{}.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("proxy_info"),
				ConfigValue: types.StringValue(tc.value),
			}, &resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("ValidateString(%q) hasError = %v, want %v (diagnostics: %+v)", tc.value, resp.Diagnostics.HasError(), tc.wantErr, resp.Diagnostics)
			}
			if tc.wantErr && resp.Diagnostics.Errors()[0].Summary() != "Invalid proxy_info" {
				t.Fatalf("ValidateString(%q) summary = %q, want Invalid proxy_info", tc.value, resp.Diagnostics.Errors()[0].Summary())
			}
		})
	}

	t.Run("null and unknown values are skipped", func(t *testing.T) {
		for _, value := range []types.String{types.StringNull(), types.StringUnknown()} {
			var resp validator.StringResponse
			crossCloudProxyInfoValidator{}.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("proxy_info"),
				ConfigValue: value,
			}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("ValidateString(%v) diagnostics: %+v", value, resp.Diagnostics)
			}
		}
	})
}

func TestUnitPolarDBCrossCloudResponseValue(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		want     string
		wantErr  string
	}{
		{
			name:     "string value preserved",
			response: map[string]interface{}{"ProxyData": `{"DBCluster":[]}`},
			want:     `{"DBCluster":[]}`,
		},
		{
			name:     "object value encoded as json",
			response: map[string]interface{}{"ProxyData": map[string]interface{}{"DBCluster": []interface{}{}}},
			want:     `{"DBCluster":[]}`,
		},
		{
			name:     "number value encoded as json",
			response: map[string]interface{}{"ProxyData": float64(42)},
			want:     "42",
		},
		{
			name:     "missing key is an error",
			response: map[string]interface{}{},
			wantErr:  "response is missing ProxyData",
		},
		{
			name:     "null value is an error",
			response: map[string]interface{}{"ProxyData": nil},
			wantErr:  "response is missing ProxyData",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := crossCloudResponseValue(tc.response, "ProxyData")
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("crossCloudResponseValue error = %v, want %q", err, tc.wantErr)
				}
				if !got.IsNull() {
					t.Fatalf("crossCloudResponseValue value = %v, want null", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("crossCloudResponseValue error = %v", err)
			}
			if got.IsNull() || got.ValueString() != tc.want {
				t.Fatalf("crossCloudResponseValue = %q, want %q", got.ValueString(), tc.want)
			}
		})
	}
}
