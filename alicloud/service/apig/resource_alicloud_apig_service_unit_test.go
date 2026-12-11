package apig

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitApigServiceUseSocks5ProxyConfigured(t *testing.T) {
	withAttr := func(v cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"use_socks5_proxy": v})
	}
	for _, tc := range []struct {
		name    string
		raw     cty.Value
		wantVal bool
		wantOK  bool
	}{
		{"no raw config", cty.NilVal, false, false},
		{"null raw config", cty.NullVal(cty.EmptyObject), false, false},
		{"omitted use_socks5_proxy", withAttr(cty.NullVal(cty.Bool)), false, false},
		{"unknown use_socks5_proxy", withAttr(cty.UnknownVal(cty.Bool)), false, false},
		{"explicit false", withAttr(cty.False), false, true},
		{"explicit true", withAttr(cty.True), true, true},
	} {
		gotVal, gotOK := apigServiceUseSocks5ProxyConfigured(tc.raw)
		if gotVal != tc.wantVal || gotOK != tc.wantOK {
			t.Errorf("%s: apigServiceUseSocks5ProxyConfigured() = (%v, %v), want (%v, %v)",
				tc.name, gotVal, gotOK, tc.wantVal, tc.wantOK)
		}
	}
}

func TestUnitApigServiceUseSocks5ProxySchema(t *testing.T) {
	s, ok := ResourceService().Schema["use_socks5_proxy"]
	if !ok {
		t.Fatal("use_socks5_proxy attribute missing from ResourceService schema")
	}
	if s.Type != schema.TypeBool {
		t.Errorf("use_socks5_proxy Type = %v, want TypeBool", s.Type)
	}
	if !s.Optional || !s.Computed {
		t.Errorf("use_socks5_proxy Optional=%v Computed=%v, want Optional=true Computed=true", s.Optional, s.Computed)
	}
	if s.ForceNew {
		t.Errorf("use_socks5_proxy ForceNew = true, want false (updatable via UpdateService)")
	}
}
