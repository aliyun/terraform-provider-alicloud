package apig

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
)

// TestUnitApigRouteDomainIdsConfigured guards the publish-time distinction
// between an omitted `domain_ids` and an explicitly configured one (including
// an explicit empty list, which clears the route's domains). An empty list
// must NOT be treated as "not configured", otherwise the default sub-domain
// auto-binding silently re-binds domains the user just removed.
func TestUnitApigRouteDomainIdsConfigured(t *testing.T) {
	domainIds := func(v cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"domain_ids": v})
	}
	for _, tc := range []struct {
		name string
		raw  cty.Value
		want bool
	}{
		{"no raw config", cty.NilVal, false},
		{"null raw config", cty.NullVal(cty.EmptyObject), false},
		{"omitted domain_ids", domainIds(cty.NullVal(cty.List(cty.String))), false},
		{"unknown domain_ids", domainIds(cty.UnknownVal(cty.List(cty.String))), false},
		{"explicit empty list", domainIds(cty.ListValEmpty(cty.String)), true},
		{"explicit non-empty list", domainIds(cty.ListVal([]cty.Value{cty.StringVal("d-1")})), true},
	} {
		if got := apigRouteDomainIdsConfigured(tc.raw); got != tc.want {
			t.Errorf("%s: apigRouteDomainIdsConfigured() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
