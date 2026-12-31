package bastionhost

import (
	"testing"
)

func TestUnitBastionhostUserStatus(t *testing.T) {
	testCases := []struct {
		name     string
		userStat interface{}
		expected string
	}{
		{"Nil", nil, "Normal"},
		{"Empty", []interface{}{}, "Normal"},
		{"NonSlice", "RemoteDNChanged", "Normal"},
		{"NormalOnly", []interface{}{"Normal"}, "Normal"},
		{"FrozenOnly", []interface{}{"Frozen"}, "Frozen"},
		{"ManagedOnly", []interface{}{"RemoteDNChanged"}, "Normal"},
		{"ManagedAndNormal", []interface{}{"RemoteDNChanged", "Normal"}, "Normal"},
		{"FrozenWithManaged", []interface{}{"PasswordExpired", "Frozen"}, "Frozen"},
		{"MultipleManaged", []interface{}{"RemoteDNChanged", "PasswordExpired"}, "Normal"},
		{"UnknownFlag", []interface{}{"RemoteUnfrozen"}, "Normal"},
		{"FrozenWithRemoteDNChanged", []interface{}{"Frozen", "RemoteDNChanged"}, "Frozen"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if actual := bastionhostUserStatus(testCase.userStat); actual != testCase.expected {
				t.Errorf("bastionhostUserStatus(%v) = %q, expected %q", testCase.userStat, actual, testCase.expected)
			}
		})
	}
}

func TestUnitBastionhostUserStatusValidate(t *testing.T) {
	// R-COMPAT-01: the legacy RemoteDNChanged value keeps being accepted so
	// existing configurations keep validating after the upgrade.
	validate := ResourceUser().Schema["status"].ValidateFunc
	for _, value := range []string{"Frozen", "Normal", "RemoteDNChanged"} {
		if _, errs := validate(value, "status"); len(errs) != 0 {
			t.Errorf("status ValidateFunc rejected %q: %v", value, errs)
		}
	}
}

func TestUnitBastionhostUserStatusDiffSuppress(t *testing.T) {
	// The configured value being the server-managed RemoteDNChanged is not a
	// desired change: it is suppressed in every direction so a legacy
	// configuration neither drifts nor triggers LockUsers/UnlockUsers.
	// Directions leaving RemoteDNChanged keep their diff so the lock/unlock
	// control still applies.
	suppress := ResourceUser().Schema["status"].DiffSuppressFunc
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"LegacyConfigAfterRefresh", "Normal", "RemoteDNChanged", true},
		{"LegacyConfigFrozenState", "Frozen", "RemoteDNChanged", true},
		{"LegacyConfigLegacyState", "RemoteDNChanged", "RemoteDNChanged", true},
		{"LegacyConfigOnCreate", "", "RemoteDNChanged", true},
		{"LegacyStateToNormal", "RemoteDNChanged", "Normal", false},
		{"LegacyStateToFrozen", "RemoteDNChanged", "Frozen", false},
		{"NormalToFrozen", "Normal", "Frozen", false},
		{"FrozenToNormal", "Frozen", "Normal", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if actual := suppress("status", testCase.old, testCase.new, nil); actual != testCase.expected {
				t.Errorf("DiffSuppressFunc(status, %q, %q) = %v, expected %v", testCase.old, testCase.new, actual, testCase.expected)
			}
		})
	}
}
