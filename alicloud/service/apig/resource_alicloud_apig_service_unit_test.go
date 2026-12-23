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
		applied bool
		wantVal bool
		wantOK  bool
	}{
		{"no raw config", cty.NilVal, true, false, false},
		{"null raw config", cty.NullVal(cty.EmptyObject), true, false, false},
		{"non-object raw config", cty.StringVal("x"), true, false, false},
		{"missing attribute in raw config", cty.EmptyObjectVal, true, false, false},
		{"omitted use_socks5_proxy", withAttr(cty.NullVal(cty.Bool)), true, false, false},
		{"unknown use_socks5_proxy", withAttr(cty.UnknownVal(cty.Bool)), true, false, false},
		{"explicit false", withAttr(cty.False), false, false, true},
		{"explicit true", withAttr(cty.True), true, true, true},
		{"ignore_changes keeps drifted true when raw is false", withAttr(cty.False), true, true, true},
		{"ignore_changes keeps drifted false when raw is true", withAttr(cty.True), false, false, true},
	} {
		gotVal, gotOK := apigServiceUseSocks5ProxyConfigured(tc.raw, tc.applied)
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
