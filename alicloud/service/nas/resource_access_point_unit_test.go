package nas

import "testing"

func TestUnitAliCloudNasAccessPointPosixSecondaryGroupIdsOrderSuppress(t *testing.T) {
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"ReorderOnly", "123,345", "345,123", true},
		{"MemberAdded", "123,345", "123,345,678", false},
		{"MemberRemoved", "123,345", "123", false},
		{"MemberChanged", "123,345", "123,456", false},
	}
	for _, tc := range testCases {
		if got := nasAccessPointPosixSecondaryGroupIdsOrderSuppress("posix_user.0.posix_secondary_group_ids.0", tc.old, tc.new, nil); got != tc.expected {
			t.Fatalf("case %s: got %v want %v", tc.name, got, tc.expected)
		}
	}
}
