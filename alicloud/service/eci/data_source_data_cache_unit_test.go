package eci

import "testing"

func TestUnitEciDataCacheFilterComparisons(t *testing.T) {
	tests := []struct {
		name   string
		filter string
		value  string
		path   bool
		want   bool
	}{
		{name: "bucket ignores case", filter: "My-Bucket", value: "my-bucket", want: true},
		{name: "bucket rejects different value", filter: "bucket-a", value: "bucket-b", want: false},
		{name: "bucket preserves whitespace", filter: " bucket-a ", value: "bucket-a", want: false},
		{name: "path ignores case", filter: "/Eci/DC", value: "/eci/dc", path: true, want: true},
		{name: "path rejects trailing slash variant", filter: "/eci/dc/", value: "/eci/dc", path: true, want: false},
		{name: "path rejects leading slash variant", filter: "eci/dc", value: "/eci/dc", path: true, want: false},
		{name: "path preserves whitespace", filter: " /eci/dc ", value: "/eci/dc", path: true, want: false},
		{name: "path rejects different value", filter: "/eci/a", value: "/eci/b", path: true, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := dataCacheFilterValueEqual(test.filter, test.value)
			if test.path {
				got = dataCacheFilterPathEqual(test.filter, test.value)
			}
			if got != test.want {
				t.Fatalf("filter %q value %q: got %t, want %t", test.filter, test.value, got, test.want)
			}
		})
	}
}
