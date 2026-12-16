package cloudfirewall

import "testing"

func TestUnitAddressBookAddressDiffSuppress(t *testing.T) {
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"ReorderOnly", "443,8100/8110", "8100/8110,443", true},
		{"EquivalentDuplicate", "443/443", "443,443/443", true},
		{"MemberAdded", "443,8100/8110", "443,8100/8110,80", false},
		{"MemberRemoved", "443,80", "443", false},
		{"RemoteDuplicate", "443/443,443/443", "443", false},
		{"RemoteDuplicateWithEquivalentConfig", "443/443,443/443", "443,443/443", false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := addressBookAddressDiffSuppress("address_list", tc.old, tc.new, nil); got != tc.expected {
				t.Fatalf("case %s: got %v, want %v", tc.name, got, tc.expected)
			}
		})
	}
}
