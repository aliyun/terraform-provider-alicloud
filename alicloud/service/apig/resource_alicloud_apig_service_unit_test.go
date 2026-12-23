package apig

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
)

func TestUnitApigServiceUseSocks5ProxyRawConfig(t *testing.T) {
	testCases := []struct {
		name        string
		raw         cty.Value
		wantValue   bool
		wantEnabled bool
	}{
		{"nil value", cty.NilVal, false, false},
		{"null config", cty.NullVal(cty.Object(map[string]cty.Type{"use_socks5_proxy": cty.Bool})), false, false},
		{"null attribute", cty.ObjectVal(map[string]cty.Value{"use_socks5_proxy": cty.NullVal(cty.Bool)}), false, false},
		{"unknown attribute", cty.ObjectVal(map[string]cty.Value{"use_socks5_proxy": cty.UnknownVal(cty.Bool)}), false, false},
		{"missing attribute", cty.ObjectVal(map[string]cty.Value{"other": cty.StringVal("x")}), false, false},
		{"explicit true", cty.ObjectVal(map[string]cty.Value{"use_socks5_proxy": cty.BoolVal(true)}), true, true},
		{"explicit false", cty.ObjectVal(map[string]cty.Value{"use_socks5_proxy": cty.BoolVal(false)}), false, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			value, enabled := apigServiceUseSocks5ProxyRawConfig(tc.raw)
			if value != tc.wantValue || enabled != tc.wantEnabled {
				t.Fatalf("apigServiceUseSocks5ProxyRawConfig() = (%v, %v), want (%v, %v)", value, enabled, tc.wantValue, tc.wantEnabled)
			}
		})
	}
}
