package kms

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestUnitBuildKmsListFilters(t *testing.T) {
	dkms := kmsListFilter{Key: "DKMSInstanceId", Values: []string{"kst-123"}}
	secretType := kmsListFilter{Key: "SecretType", Values: []string{"Generic"}}

	testCases := []struct {
		name       string
		rawFilters string
		named      []kmsListFilter
		want       string
		wantExact  string
		wantErr    bool
	}{
		{
			name:       "no_filters",
			rawFilters: "",
			named:      nil,
			want:       "",
		},
		{
			name:       "raw_only_is_passed_through_unchanged",
			rawFilters: `[{"Key":"TagKey","Values":["v"]}]`,
			named:      nil,
			want:       `[{"Key":"TagKey","Values":["v"]}]`,
		},
		{
			name:  "named_only",
			named: []kmsListFilter{dkms},
			want:  `[{"Key":"DKMSInstanceId","Values":["kst-123"]}]`,
		},
		{
			name:       "raw_merged_with_named",
			rawFilters: `[{"Key":"TagKey","Values":["v"]}]`,
			named:      []kmsListFilter{dkms, secretType},
			want:       `[{"Key":"TagKey","Values":["v"]},{"Key":"DKMSInstanceId","Values":["kst-123"]},{"Key":"SecretType","Values":["Generic"]}]`,
		},
		{
			name:       "invalid_raw_with_named_fails",
			rawFilters: `not-json`,
			named:      []kmsListFilter{dkms},
			wantErr:    true,
		},
		{
			name:       "named_replaces_raw_entry_with_same_key",
			rawFilters: `[{"Key":"SecretType","Values":["Rds"]}]`,
			named:      []kmsListFilter{dkms, secretType},
			wantExact:  `[{"Key":"SecretType","Values":["Generic"]},{"Key":"DKMSInstanceId","Values":["kst-123"]}]`,
		},
		{
			name:       "raw_entry_without_values_is_kept_verbatim",
			rawFilters: `[{"Key":"KeyState"}]`,
			named:      []kmsListFilter{dkms},
			wantExact:  `[{"Key":"KeyState"},{"Key":"DKMSInstanceId","Values":["kst-123"]}]`,
		},
		{
			name:       "raw_entry_extra_fields_are_kept_verbatim",
			rawFilters: `[{"Key":"TagKey","Values":["v"],"Extra":1}]`,
			named:      []kmsListFilter{dkms},
			wantExact:  `[{"Key":"TagKey","Values":["v"],"Extra":1},{"Key":"DKMSInstanceId","Values":["kst-123"]}]`,
		},
		{
			name:       "duplicate_raw_entries_of_named_key_collapse",
			rawFilters: `[{"Key":"SecretType","Values":["Rds"]},{"Key":"SecretType","Values":["Redis"]}]`,
			named:      []kmsListFilter{secretType},
			wantExact:  `[{"Key":"SecretType","Values":["Generic"]}]`,
		},
		{
			name:       "replacing_same_key_stays_within_entry_cap",
			rawFilters: `[{"Key":"TagKey1","Values":["v"]},{"Key":"TagKey2","Values":["v"]},{"Key":"TagKey3","Values":["v"]},{"Key":"TagKey4","Values":["v"]},{"Key":"TagKey5","Values":["v"]},{"Key":"TagKey6","Values":["v"]},{"Key":"TagKey7","Values":["v"]},{"Key":"TagKey8","Values":["v"]},{"Key":"TagKey9","Values":["v"]},{"Key":"DKMSInstanceId","Values":["kst-raw"]}]`,
			named:      []kmsListFilter{dkms},
			wantExact:  `[{"Key":"TagKey1","Values":["v"]},{"Key":"TagKey2","Values":["v"]},{"Key":"TagKey3","Values":["v"]},{"Key":"TagKey4","Values":["v"]},{"Key":"TagKey5","Values":["v"]},{"Key":"TagKey6","Values":["v"]},{"Key":"TagKey7","Values":["v"]},{"Key":"TagKey8","Values":["v"]},{"Key":"TagKey9","Values":["v"]},{"Key":"DKMSInstanceId","Values":["kst-123"]}]`,
		},
		{
			name:       "merge_exceeding_entry_cap_fails",
			rawFilters: `[{"Key":"TagKey1","Values":["v"]},{"Key":"TagKey2","Values":["v"]},{"Key":"TagKey3","Values":["v"]},{"Key":"TagKey4","Values":["v"]},{"Key":"TagKey5","Values":["v"]},{"Key":"TagKey6","Values":["v"]},{"Key":"TagKey7","Values":["v"]},{"Key":"TagKey8","Values":["v"]},{"Key":"TagKey9","Values":["v"]},{"Key":"TagKey10","Values":["v"]}]`,
			named:      []kmsListFilter{dkms},
			wantErr:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildKmsListFilters(tc.rawFilters, tc.named)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantExact != "" {
				if got != tc.wantExact {
					t.Fatalf("filters mismatch: want %s, got %s", tc.wantExact, got)
				}
				return
			}
			if tc.want == "" {
				if got != "" {
					t.Fatalf("expected empty filters, got %q", got)
				}
				return
			}
			var wantValues, gotValues []kmsListFilter
			if err := json.Unmarshal([]byte(tc.want), &wantValues); err != nil {
				t.Fatalf("failed to unmarshal want: %v", err)
			}
			if err := json.Unmarshal([]byte(got), &gotValues); err != nil {
				t.Fatalf("failed to unmarshal got %q: %v", got, err)
			}
			if !reflect.DeepEqual(wantValues, gotValues) {
				t.Fatalf("filters mismatch: want %+v, got %+v", wantValues, gotValues)
			}
		})
	}
}
