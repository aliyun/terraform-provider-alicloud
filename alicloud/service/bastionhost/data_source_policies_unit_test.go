package bastionhost

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwpath "github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// White-box unit tests for the `ids` filter normalization of
// alicloud_bastionhost_policies. The tests call the unexported helpers
// policyIdForIdsFilter and policyIdsFilterMap, so they live in the internal
// package bastionhost test binary — the data_source_policies_unit complement
// of the external package bastionhost_test companion, per
// scripts/ci/provider-layout.md. They are plain table-driven tests without
// cloud credentials.
//
// The normalization is the fix for the formal-review finding F-14: passing
// the composite resource ID exported by alicloud_bastionhost_policy directly
// to the data source's `ids` filter used to silently match nothing; now the
// policy ID part of a composite element is the value that gets matched.
func TestUnitAliCloudBastionhostPoliciesIdsFilterElement(t *testing.T) {
	testcases := []struct {
		element string
		want    string
	}{
		{"17", "17"},
		{"inst-1:17", "17"},
		// A composite with a nested separator still matches by its last
		// segment, the policy ID part.
		{"inst:1:17", "17"},
		// An empty policy ID part normalizes to empty, which the map builder
		// treats as "no constraint from this element".
		{"inst-1:", ""},
		{"", ""},
	}
	for _, tc := range testcases {
		if got := policyIdForIdsFilter(tc.element); got != tc.want {
			t.Errorf("policyIdForIdsFilter(%q) = %q, want %q", tc.element, got, tc.want)
		}
	}
}

func TestUnitAliCloudBastionhostPoliciesIdsFilterMap(t *testing.T) {
	stringList := func(vs ...string) types.List {
		elements := make([]attr.Value, 0, len(vs))
		for _, v := range vs {
			elements = append(elements, types.StringValue(v))
		}
		list, diags := types.ListValue(types.StringType, elements)
		if diags.HasError() {
			t.Fatalf("building the test list failed: %v", diags)
		}
		return list
	}
	testcases := []struct {
		name string
		list types.List
		want map[string]string
	}{
		{
			name: "bare and composite elements match by policy ID",
			list: stringList("17", "inst-1:18"),
			want: map[string]string{"17": "17", "18": "18"},
		},
		{
			name: "null list is no filter",
			list: types.ListNull(types.StringType),
			want: map[string]string{},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := policyIdsFilterMap(tc.list)
			if len(got) != len(tc.want) {
				t.Fatalf("policyIdsFilterMap returned %v, want %v", got, tc.want)
			}
			for id := range tc.want {
				if _, ok := got[id]; !ok {
					t.Fatalf("policyIdsFilterMap result %v is missing the match for %q", got, id)
				}
			}
		})
	}

	// A list element that is null carries no constraint either; mixed lists
	// keep only the elements with a usable value.
	mixed, diags := types.ListValue(types.StringType, []attr.Value{
		types.StringValue("inst-1:17"),
		types.StringNull(),
	})
	if diags.HasError() {
		t.Fatalf("building the mixed test list failed: %v", diags)
	}
	got := policyIdsFilterMap(mixed)
	if len(got) != 1 || got["17"] != "17" {
		t.Fatalf("policyIdsFilterMap(mixed) = %v, want only the composite's policy ID 17", got)
	}
}

// TestUnitAliCloudBastionhostPoliciesIdsFilterConfigured pins the F-03 rule of
// the formal review (run 106769531, finding 270963916): only a null or unknown
// list means "no ids filter". A configured list — even one whose every element
// normalizes to nothing — must keep filtering, matching no policy, instead of
// widening the result to the instance's whole policy list.
func TestUnitAliCloudBastionhostPoliciesIdsFilterConfigured(t *testing.T) {
	stringList := func(vs ...string) types.List {
		elements := make([]attr.Value, 0, len(vs))
		for _, v := range vs {
			elements = append(elements, types.StringValue(v))
		}
		list, diags := types.ListValue(types.StringType, elements)
		if diags.HasError() {
			t.Fatalf("building the test list failed: %v", diags)
		}
		return list
	}
	testcases := []struct {
		name string
		list types.List
		want bool
	}{
		{"null list is no filter", types.ListNull(types.StringType), false},
		{"unknown list is no filter yet", types.ListUnknown(types.StringType), false},
		{"configured list filters", stringList("17"), true},
		{"configured list whose elements all normalize to nothing still filters", stringList("inst-1:", ""), true},
		{"configured empty list still filters", stringList(), true},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyIdsFilterConfigured(tc.list); got != tc.want {
				t.Errorf("policyIdsFilterConfigured(%v) = %v, want %v", tc.list, got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudBastionhostPoliciesIdsFilterConfiguredEmptyMatchesNothing
// drives the data source's Read against the in-process RPC fixture and pins
// the fail-closed behavior the two helpers combine into: a configured ids
// list whose every element normalizes to nothing returns an empty result —
// not the instance's whole policy list — while the same fixture with no ids
// filter returns both policies.
func TestUnitAliCloudBastionhostPoliciesIdsFilterConfiguredEmptyMatchesNothing(t *testing.T) {
	client, fixture := policyUnitClient(t, func(form url.Values) (int, interface{}) {
		switch form.Get("Action") {
		case "ListPolicies":
			return http.StatusOK, policyUnitListBody(
				policyUnitPolicy("17", "p17", "", 5),
				policyUnitPolicy("18", "p18", "", 6),
			)
		default:
			t.Errorf("unexpected action %q", form.Get("Action"))
			return http.StatusOK, map[string]interface{}{}
		}
	})

	d := NewPoliciesDataSource()
	configurable, ok := d.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", d)
	}
	var configureResp fwdatasource.ConfigureResponse
	configurable.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}

	ctx := context.Background()
	var schemaResp fwdatasource.SchemaResponse
	d.Schema(ctx, fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the data source schema: %v", schemaResp.Diagnostics)
	}
	dsSchema := schemaResp.Schema
	objectType, ok := dsSchema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("data source schema type is %T, want tftypes.Object", dsSchema.Type().TerraformType(ctx))
	}

	readPolicies := func(idsValue tftypes.Value) types.List {
		configValue := policyUnitValue(objectType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, "inst-1"),
			"ids":         idsValue,
		})
		resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: dsSchema}}
		d.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: dsSchema, Raw: configValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned error diagnostics: %v", resp.Diagnostics)
		}
		var policies types.List
		if diags := resp.State.GetAttribute(ctx, fwpath.Root("policies"), &policies); diags.HasError() {
			t.Fatalf("reading the policies attribute: %v", diags)
		}
		return policies
	}

	// A configured ids list whose only element is a composite ID with an empty
	// policy ID part: the match set is empty, and the result must stay empty
	// instead of widening to every policy of the instance.
	idsValue := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
		tftypes.NewValue(tftypes.String, "inst-1:"),
	})
	if got := readPolicies(idsValue); len(got.Elements()) != 0 {
		t.Errorf("a configured ids list that normalizes to nothing returned %d policies, want an empty result", len(got.Elements()))
	}

	// The same fixture without the ids filter returns both policies, so the
	// empty result above is the filter's doing, not the fixture's.
	if got := readPolicies(tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)); len(got.Elements()) != 2 {
		t.Errorf("an unfiltered read returned %d policies, want both fixture policies", len(got.Elements()))
	}

	if got := fixture.count("ListPolicies"); got != 2 {
		t.Errorf("ListPolicies was sent %d times, want one page walk per read", got)
	}
}
