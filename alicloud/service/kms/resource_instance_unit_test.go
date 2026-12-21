package kms

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// TestUnitKmsInstanceIdsChangeSuppressed bounds the suppression rule on
// vswitch_ids and zone_ids: reordering is not drift, backend-appended standby
// entries are not drift, but removing or switching a configured entry is a
// real difference and must force the ForceNew replacement. applied is the
// configuration recorded at the last apply (zone_ids_last_applied /
// vswitch_ids_last_applied).
func TestUnitKmsInstanceIdsChangeSuppressed(t *testing.T) {
	testCases := []struct {
		name     string
		old      interface{}
		new      interface{}
		applied  interface{}
		expected bool
	}{
		{"ZoneOrderOnly", []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"}, []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, true},
		{"BackendAppendedStandbyZone", []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, []interface{}{"cn-hangzhou-k"}, []interface{}{"cn-hangzhou-k"}, true},
		{"BackendAppendedStandbyVswitch", []interface{}{"vsw-a", "vsw-a-standby"}, []interface{}{"vsw-a"}, []interface{}{"vsw-a"}, true},
		{"Unchanged", []interface{}{"vsw-a", "vsw-b"}, []interface{}{"vsw-a", "vsw-b"}, []interface{}{"vsw-a", "vsw-b"}, true},
		{"ConfiguredZoneAdded", []interface{}{"cn-hangzhou-k"}, []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, []interface{}{"cn-hangzhou-k"}, false},
		{"RemovedConfiguredZone", []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, []interface{}{"cn-hangzhou-k"}, []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, false},
		{"SwitchedConfiguredVswitch", []interface{}{"vsw-a", "vsw-b"}, []interface{}{"vsw-b"}, []interface{}{"vsw-a", "vsw-b"}, false},
		{"LegacyStateWithoutBookkeeping", []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, []interface{}{"cn-hangzhou-k"}, nil, false},
		{"MultipleBackendStandbys", []interface{}{"cn-hangzhou-k", "cn-hangzhou-j", "cn-hangzhou-l"}, []interface{}{"cn-hangzhou-k"}, []interface{}{"cn-hangzhou-k"}, true},
		{"ReorderPlusBackendAppended", []interface{}{"cn-hangzhou-k", "cn-hangzhou-j", "cn-hangzhou-l"}, []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"}, []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, true},
	}

	for _, tc := range testCases {
		if got := kmsInstanceIdsChangeSuppressed(tc.old, tc.new, tc.applied); got != tc.expected {
			t.Fatalf("case %s: got %v, expected %v", tc.name, got, tc.expected)
		}
	}
}

// TestUnitKmsInstanceIdsOrderDiffSuppressFunc bounds the comma-separated
// fallback path: the bounded-suppressor unit net calls the suppressor with a
// nil ResourceData, so without the recorded configuration only order can be
// told apart; removals and additions stay real differences.
func TestUnitKmsInstanceIdsOrderDiffSuppressFunc(t *testing.T) {
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"ZoneOrderOnly", "cn-hangzhou-k,cn-hangzhou-j", "cn-hangzhou-j,cn-hangzhou-k", true},
		{"ConfiguredZoneAdded", "cn-hangzhou-k", "cn-hangzhou-k,cn-hangzhou-j", false},
		{"LegacyStateRemoval", "cn-hangzhou-k,cn-hangzhou-j", "cn-hangzhou-k", false},
	}

	for _, tc := range testCases {
		if got := kmsInstanceIdsOrderDiffSuppressFunc("zone_ids", tc.old, tc.new, nil); got != tc.expected {
			t.Fatalf("case %s: got %v, expected %v", tc.name, got, tc.expected)
		}
	}
}

// TestUnitKmsInstanceRenewPeriodChangeSuppressed bounds the renew_period
// drift rule: the order query reports RenewalDuration = 0 under manual
// renewal, and that zero only masks the difference while the configuration
// still equals the period recorded at the last apply
// (renew_period_last_applied). An explicit change to the period under
// ManualRenewal stays a real difference so SetRenewal submits it; any other
// backend value is a real difference too.
func TestUnitKmsInstanceRenewPeriodChangeSuppressed(t *testing.T) {
	testCases := []struct {
		name        string
		paymentType interface{}
		renewStatus interface{}
		applied     interface{}
		old         string
		new         string
		expected    bool
	}{
		{"PayAsYouGoAlways", "PayAsYouGo", "AutoRenewal", 0, "0", "3", true},
		{"ManualRenewalUnchangedConfig", "Subscription", "ManualRenewal", 3, "0", "3", true},
		{"ManualRenewalUnchangedConfigNoPayment", nil, "ManualRenewal", 3, "0", "3", true},
		{"ManualRenewalExplicitChange", "Subscription", "ManualRenewal", 0, "0", "24", false},
		{"ManualRenewalExplicitChangeFromApplied", "Subscription", "ManualRenewal", 3, "0", "6", false},
		{"ManualRenewalImportedSeedStillMasksZeroConfig", "Subscription", "ManualRenewal", 0, "0", "0", true},
		{"AutoRenewalBackendZero", "Subscription", "AutoRenewal", 3, "0", "3", false},
		{"ManualRenewalRealBackendValue", "Subscription", "ManualRenewal", 3, "2", "3", false},
		{"SubscriptionUnchangedLook", "Subscription", nil, 3, "0", "3", false},
	}

	for _, tc := range testCases {
		if got := kmsInstanceRenewPeriodChangeSuppressed(tc.paymentType, tc.renewStatus, tc.applied, tc.old, tc.new); got != tc.expected {
			t.Fatalf("case %s: got %v, expected %v", tc.name, got, tc.expected)
		}
	}
}

// TestUnitKmsInstancePeriodChangeSuppressed bounds the period drift rule: the
// duration is only submitted on create and the update request never carries
// it, so an imported state without a recorded period must not surface the
// schema default as an in-place change, while a real backend period keeps
// comparing against the configuration.
func TestUnitKmsInstancePeriodChangeSuppressed(t *testing.T) {
	testCases := []struct {
		name        string
		paymentType interface{}
		old         string
		expected    bool
	}{
		{"PayAsYouGoAlways", "PayAsYouGo", "", true},
		{"PayAsYouGoBackendValue", "PayAsYouGo", "3", true},
		{"ImportedSubscriptionNoPeriod", "Subscription", "", true},
		{"NoPaymentTypeImported", nil, "", true},
		{"AppliedSubscriptionPeriod", "Subscription", "1", false},
		{"ChangedSubscriptionPeriod", "Subscription", "3", false},
	}

	for _, tc := range testCases {
		if got := kmsInstancePeriodChangeSuppressed(tc.paymentType, tc.old); got != tc.expected {
			t.Fatalf("case %s: got %v, expected %v", tc.name, got, tc.expected)
		}
	}
}

// TestUnitKmsInstancePeriodDiffSuppressFunc bounds the resource guard around
// the period drift rule: a create diff also compares against the empty old
// value, and suppressing it would drop the duration from the planned
// instance, so the create request would omit it. Only a resource that
// already has an ID (an imported state) is suppressed.
func TestUnitKmsInstancePeriodDiffSuppressFunc(t *testing.T) {
	testCases := []struct {
		name     string
		payment  string
		old      string
		setID    bool
		expected bool
	}{
		{"CreateSubscriptionNotSuppressed", "Subscription", "", false, false},
		{"CreatePayAsYouGoNotSuppressed", "PayAsYouGo", "", false, false},
		{"ImportedSubscriptionSuppressed", "Subscription", "", true, true},
		{"NilResourceDataNotSuppressed", "Subscription", "", false, false},
	}

	for _, tc := range testCases {
		var d *schema.ResourceData
		if tc.name != "NilResourceDataNotSuppressed" {
			d = schema.TestResourceDataRaw(t, map[string]*schema.Schema{
				"payment_type": {Type: schema.TypeString, Optional: true},
				"period":       {Type: schema.TypeInt, Optional: true},
			}, map[string]interface{}{"payment_type": tc.payment})
			if tc.setID {
				d.SetId("kst-imported")
			}
		}
		if got := kmsInstancePeriodDiffSuppressFunc("period", tc.old, "1", d); got != tc.expected {
			t.Fatalf("case %s: got %v, expected %v", tc.name, got, tc.expected)
		}
	}
}

// TestUnitKmsInstanceSeedAppliedIds bounds the import fallback: without a
// recorded configuration the backend deployment seeds the bookkeeping
// attributes so they are not empty after an import, and an already recorded
// configuration is never overwritten by the backend deployment.
func TestUnitKmsInstanceSeedAppliedIds(t *testing.T) {
	testCases := []struct {
		name            string
		recorded        map[string][]interface{}
		backendVswitch  []interface{}
		backendZone     []interface{}
		expectedVswitch []interface{}
		expectedZone    []interface{}
	}{
		{
			name:            "ImportSeedsBookkeepingFromBackend",
			backendVswitch:  []interface{}{"vsw-j"},
			backendZone:     []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
			expectedVswitch: []interface{}{"vsw-j"},
			expectedZone:    []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
		},
		{
			name:            "RecordedConfigurationKept",
			recorded:        map[string][]interface{}{"vswitch_ids_last_applied": {"vsw-a"}, "zone_ids_last_applied": {"cn-hangzhou-k"}},
			backendVswitch:  []interface{}{"vsw-a", "vsw-a-standby"},
			backendZone:     []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"},
			expectedVswitch: []interface{}{"vsw-a"},
			expectedZone:    []interface{}{"cn-hangzhou-k"},
		},
		{
			name:            "EmptyBackendLeavesValuesUnset",
			backendVswitch:  nil,
			backendZone:     nil,
			expectedVswitch: []interface{}{},
			expectedZone:    []interface{}{},
		},
	}

	for _, tc := range testCases {
		d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
			"vswitch_ids_last_applied": {Type: schema.TypeList, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}},
			"zone_ids_last_applied":    {Type: schema.TypeList, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}},
		}, map[string]interface{}{})
		for attr, value := range tc.recorded {
			if err := d.Set(attr, value); err != nil {
				t.Fatalf("case %s: set %s: %v", tc.name, attr, err)
			}
		}
		kmsInstanceSeedAppliedIds(d, tc.backendVswitch, tc.backendZone)
		for attr, expected := range map[string][]interface{}{"vswitch_ids_last_applied": tc.expectedVswitch, "zone_ids_last_applied": tc.expectedZone} {
			got, _ := d.Get(attr).([]interface{})
			if len(got) != len(expected) {
				t.Fatalf("case %s: attr %s got %v, expected %v", tc.name, attr, got, expected)
			}
			for i := range got {
				if got[i] != expected[i] {
					t.Fatalf("case %s: attr %s got %v, expected %v", tc.name, attr, got, expected)
				}
			}
		}
	}
}

// TestUnitKmsInstanceSeedAppliedRenewPeriod bounds the import fallback: with
// no recorded configuration the value the order query reported seeds
// renew_period_last_applied, and an already recorded configuration — a zero
// included — is never overwritten by the backend value.
func TestUnitKmsInstanceSeedAppliedRenewPeriod(t *testing.T) {
	testCases := []struct {
		name       string
		recorded   interface{}
		renewQuery int
		expected   int
	}{
		{"ImportSeedsFromOrderQuery", nil, 0, 0},
		{"ImportSeedsFromOrderQueryRealValue", nil, 3, 3},
		{"RecordedConfigurationKept", 3, 0, 3},
		{"RecordedZeroKept", 0, 3, 0},
	}

	for _, tc := range testCases {
		d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
			"renew_period":              {Type: schema.TypeInt, Computed: true},
			"renew_period_last_applied": {Type: schema.TypeInt, Computed: true},
		}, map[string]interface{}{})
		if err := d.Set("renew_period", tc.renewQuery); err != nil {
			t.Fatalf("case %s: set renew_period: %v", tc.name, err)
		}
		if tc.recorded != nil {
			if err := d.Set("renew_period_last_applied", tc.recorded); err != nil {
				t.Fatalf("case %s: set renew_period_last_applied: %v", tc.name, err)
			}
		}
		kmsInstanceSeedAppliedRenewPeriod(d)
		if got := d.Get("renew_period_last_applied"); got.(int) != tc.expected {
			t.Fatalf("case %s: got %v, expected %v", tc.name, got, tc.expected)
		}
	}
}
