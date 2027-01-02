package esa

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func unitWafRuleRawConfig(t *testing.T, overrides map[string]cty.Value) cty.Value {
	t.Helper()
	res := resourceAliCloudEsaWafRule()
	attrs := make(map[string]cty.Value)
	for name, attrType := range res.CoreConfigSchema().ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range overrides {
		if _, ok := attrs[name]; !ok {
			t.Fatalf("unknown schema attribute %q", name)
		}
		attrs[name] = value
	}
	return cty.ObjectVal(attrs)
}

func unitWafRulePriorState(t *testing.T, attrs map[string]interface{}, raw cty.Value) *terraform.InstanceState {
	t.Helper()
	res := resourceAliCloudEsaWafRule()
	data := schema.TestResourceDataRaw(t, res.Schema, attrs)
	data.SetId("waf-rule-unit-test")
	state := data.State()
	state.RawConfig = raw
	return state
}

func TestUnitAliCloudEsaWafRulePositionPhasePlanGuard(t *testing.T) {
	res := resourceAliCloudEsaWafRule()
	cases := []struct {
		name       string
		phase      cty.Value
		position   cty.Value
		config     map[string]interface{}
		wantErrMsg string
	}{
		{
			name:       "unknown position with batch phase rejected",
			phase:      cty.StringVal("http_bot"),
			position:   cty.UnknownVal(cty.Number),
			config:     map[string]interface{}{"site_id": "123456", "phase": "http_bot"},
			wantErrMsg: "position cannot be set for rules in phase http_bot",
		},
		{
			name:       "unknown phase with configured position rejected",
			phase:      cty.UnknownVal(cty.String),
			position:   cty.NumberIntVal(1),
			config:     map[string]interface{}{"site_id": "123456", "phase": "http_custom"},
			wantErrMsg: "position cannot be applied when phase is unknown at plan time",
		},
		{
			name:     "unknown phase without position allowed",
			phase:    cty.UnknownVal(cty.String),
			position: cty.NullVal(cty.Number),
			config:   map[string]interface{}{"site_id": "123456", "phase": "http_custom"},
		},
		{
			name:     "configured position with non-batch phase allowed",
			phase:    cty.StringVal("http_custom"),
			position: cty.NumberIntVal(1),
			config:   map[string]interface{}{"site_id": "123456", "phase": "http_custom"},
		},
		{
			name:     "null position with non-batch phase allowed",
			phase:    cty.StringVal("http_custom"),
			position: cty.NullVal(cty.Number),
			config:   map[string]interface{}{"site_id": "123456", "phase": "http_custom"},
		},
		{
			name:     "null position with batch phase allowed",
			phase:    cty.StringVal("http_anti_scan"),
			position: cty.NullVal(cty.Number),
			config:   map[string]interface{}{"site_id": "123456", "phase": "http_anti_scan"},
		},
		{
			name:       "explicit zero position with batch phase rejected",
			phase:      cty.StringVal("http_anti_scan"),
			position:   cty.NumberIntVal(0),
			config:     map[string]interface{}{"site_id": "123456", "phase": "http_anti_scan", "position": 0},
			wantErrMsg: "position cannot be set for rules in phase http_anti_scan",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := unitWafRuleRawConfig(t, map[string]cty.Value{
				"site_id":  cty.StringVal("123456"),
				"phase":    tc.phase,
				"position": tc.position,
			})
			state := unitWafRulePriorState(t, map[string]interface{}{
				"site_id": "123456",
				"phase":   "http_custom",
			}, raw)
			_, err := res.Diff(context.Background(), state, terraform.NewResourceConfigRaw(tc.config), nil)
			if tc.wantErrMsg == "" {
				if err != nil {
					t.Fatalf("unexpected plan error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErrMsg) {
				t.Fatalf("plan error = %v, want substring %q", err, tc.wantErrMsg)
			}
		})
	}
}
