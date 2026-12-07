// The port range comparison helpers are unexported, so their boundary cases
// live in this internal test; the external tests exercise the validator end
// to end through the public Schema method and the match through the
// acceptance tests.
package rds

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestUnitDbInstanceSecurityGroupRuleNormalizePortRange(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  string
	}{
		{value: "1/200", want: "1/200"},
		{value: "2383/2383", want: "2383/2383"},
		{value: "02383/02383", want: "2383/2383"},
		{value: "0080/90", want: "80/90"},
		{value: "80/+90", want: "80/90"},
		// Values that do not parse into two in-range ports are compared
		// as-is; the schema validators have already rejected such a value
		// on the config side.
		{value: "80", want: "80"},
		{value: "80/90/100", want: "80/90/100"},
		{value: "70000/80", want: "70000/80"},
		{value: "0/80", want: "0/80"},
		{value: "", want: ""},
	} {
		assert.Equal(t, tc.want, dbInstanceSecurityGroupRuleNormalizePortRange(tc.value), "value: %q", tc.value)
	}
}

func TestUnitDbInstanceSecurityGroupRuleMatchesPortRange(t *testing.T) {
	plan := &dbInstanceSecurityGroupRuleResourceModel{
		IpProtocol:   types.StringValue("TCP"),
		PortRange:    types.StringValue("2383/2383"),
		SourceCidrIp: types.StringValue("10.0.0.0/8"),
		Description:  types.StringNull(),
	}
	for _, tc := range []struct {
		name        string
		portRange   string
		wantMatched bool
	}{
		{name: "canonical echo", portRange: "2383/2383", wantMatched: true},
		{name: "leading zero echo", portRange: "02383/02383", wantMatched: true},
		{name: "other ports", portRange: "2384/2384", wantMatched: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			permission := &dbInstanceSecurityGroupRulePermission{}
			permission.Rule.IpProtocol = "TCP"
			permission.Rule.PortRange = tc.portRange
			permission.Rule.SourceCidrIp = "10.0.0.0/8"
			assert.Equal(t, tc.wantMatched, dbInstanceSecurityGroupRuleMatches(permission, plan))
		})
	}
}
