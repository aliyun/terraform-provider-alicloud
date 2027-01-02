package threatdetection

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestUnitNormalizationRuleVersionItemsContainerStrict(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		wantErr  bool
	}{
		{name: "empty array container", response: map[string]interface{}{"NormalizationRuleVersions": []interface{}{}}, wantErr: false},
		{name: "missing container", response: map[string]interface{}{}, wantErr: true},
		{name: "null container", response: map[string]interface{}{"NormalizationRuleVersions": nil}, wantErr: true},
		{name: "nil response", response: nil, wantErr: true},
		{name: "non-array container", response: map[string]interface{}{"NormalizationRuleVersions": "invalid"}, wantErr: true},
		{name: "non-object element", response: map[string]interface{}{"NormalizationRuleVersions": []interface{}{"invalid"}}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := normalizationRuleVersionItems(tc.response)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got items=%v", items)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(items) != 0 {
				t.Fatalf("expected 0 items, got %d", len(items))
			}
		})
	}
}

func TestUnitNormalizationRuleVersionInt32Strict(t *testing.T) {
	item := map[string]interface{}{
		"integer_float":   2.0,
		"fraction_float":  2.5,
		"integer_string":  "3",
		"fraction_string": "3.5",
		"empty_string":    "",
		"null":            nil,
		"json_number":     json.Number("4"),
		"json_fraction":   json.Number("4.5"),
		"max_value":       2147483647.0,
		"out_of_range":    2147483648.0,
		"negative_oob":    -2147483649.0,
	}
	cases := []struct {
		name    string
		key     string
		want    int32
		wantErr bool
	}{
		{name: "missing field", key: "missing", wantErr: true},
		{name: "null field", key: "null", wantErr: true},
		{name: "integer float", key: "integer_float", want: 2},
		{name: "fractional float", key: "fraction_float", wantErr: true},
		{name: "integer string", key: "integer_string", want: 3},
		{name: "fractional string", key: "fraction_string", wantErr: true},
		{name: "empty string", key: "empty_string", wantErr: true},
		{name: "json integer", key: "json_number", want: 4},
		{name: "json fraction", key: "json_fraction", wantErr: true},
		{name: "max int32", key: "max_value", want: 2147483647},
		{name: "above max", key: "out_of_range", wantErr: true},
		{name: "below min", key: "negative_oob", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizationRuleVersionInt32(item, tc.key)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestUnitNormalizationRuleVersionInt64Strict(t *testing.T) {
	item := map[string]interface{}{
		"timestamp":      float64(1735000000000),
		"fraction":       1.5,
		"numeric_string": "1735000000000",
		"bad_string":     "invalid",
		"null":           nil,
	}
	cases := []struct {
		name    string
		key     string
		want    int64
		wantErr bool
	}{
		{name: "missing field", key: "missing", want: 0},
		{name: "null field", key: "null", want: 0},
		{name: "timestamp float", key: "timestamp", want: 1735000000000},
		{name: "fractional float", key: "fraction", wantErr: true},
		{name: "numeric string", key: "numeric_string", want: 1735000000000},
		{name: "bad string", key: "bad_string", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizationRuleVersionInt64(item, tc.key)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestUnitNormalizationRuleVersionCollectPages(t *testing.T) {
	request := map[string]interface{}{
		"Lang":                "zh",
		"NormalizationRuleId": "rule-1",
	}
	pageItem := func(version int) map[string]interface{} {
		return map[string]interface{}{
			"NormalizationRuleId":      "rule-1",
			"NormalizationRuleVersion": version,
		}
	}

	t.Run("single page without token", func(t *testing.T) {
		calls := 0
		items, err := normalizationRuleVersionCollectPages(request, 1000, func(pageRequest map[string]interface{}) ([]map[string]interface{}, string, error) {
			calls++
			if _, ok := pageRequest["NextToken"]; ok {
				t.Fatalf("first page request must not carry NextToken")
			}
			return []map[string]interface{}{pageItem(1)}, "", nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 1 || len(items) != 1 {
			t.Fatalf("got calls=%d items=%d, want 1 and 1", calls, len(items))
		}
	})

	t.Run("follows NextToken across pages", func(t *testing.T) {
		calls := 0
		items, err := normalizationRuleVersionCollectPages(request, 1000, func(pageRequest map[string]interface{}) ([]map[string]interface{}, string, error) {
			calls++
			token, hasToken := pageRequest["NextToken"]
			if calls == 1 {
				if hasToken {
					t.Fatalf("first page request must not carry NextToken")
				}
				return []map[string]interface{}{pageItem(1)}, "page-2", nil
			}
			if token != "page-2" {
				t.Fatalf("second page request NextToken is %v, want page-2", token)
			}
			if pageRequest["Lang"] != "zh" || pageRequest["NormalizationRuleId"] != "rule-1" {
				t.Fatalf("second page request lost the shared filters: %v", pageRequest)
			}
			return []map[string]interface{}{pageItem(2)}, "", nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 2 || len(items) != 2 {
			t.Fatalf("got calls=%d items=%d, want 2 and 2", calls, len(items))
		}
		if _, ok := request["NextToken"]; ok {
			t.Fatalf("base request must not be mutated with NextToken")
		}
	})

	t.Run("rejects repeated token", func(t *testing.T) {
		calls := 0
		items, err := normalizationRuleVersionCollectPages(request, 1000, func(pageRequest map[string]interface{}) ([]map[string]interface{}, string, error) {
			calls++
			return []map[string]interface{}{pageItem(calls)}, "stuck-token", nil
		})
		if err == nil {
			t.Fatalf("expected error, got items=%v", items)
		}
		if calls != 2 {
			t.Fatalf("got calls=%d, want 2", calls)
		}
	})

	t.Run("errors at page cap", func(t *testing.T) {
		calls := 0
		items, err := normalizationRuleVersionCollectPages(request, 2, func(pageRequest map[string]interface{}) ([]map[string]interface{}, string, error) {
			calls++
			return []map[string]interface{}{pageItem(calls)}, fmt.Sprintf("token-%d", calls), nil
		})
		if err == nil {
			t.Fatalf("expected error, got items=%v", items)
		}
		if calls != 2 {
			t.Fatalf("got calls=%d, want 2", calls)
		}
	})

	t.Run("propagates fetch error", func(t *testing.T) {
		calls := 0
		items, err := normalizationRuleVersionCollectPages(request, 1000, func(pageRequest map[string]interface{}) ([]map[string]interface{}, string, error) {
			calls++
			if calls == 1 {
				return []map[string]interface{}{pageItem(1)}, "page-2", nil
			}
			return nil, "", fmt.Errorf("page fetch failed")
		})
		if err == nil {
			t.Fatalf("expected error, got items=%v", items)
		}
		if calls != 2 {
			t.Fatalf("got calls=%d, want 2", calls)
		}
	})
}
