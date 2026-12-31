// The internal package test covers the private pagination, page-parsing and
// filter helpers (normalizationRulesListAll, normalizationRuleParseListPage,
// normalizationRulesFilterAndSort), whose incomplete-listing, contradictory
// TotalCount, token and empty-page branches cannot be reached deterministically
// through the public DataSource.Read ACC path without >50-rule pages or a
// service reporting an inconsistent page. Per directory-standards this is the
// single complementary <owner>_unit_test.go for the data source.
package threatdetection

import (
	"context"
	"testing"
	"time"
)

func TestUnitNormalizationRulesPagination(t *testing.T) {
	pages := map[int][]map[string]interface{}{
		1: {{"NormalizationRuleId": "rule-a"}, {"NormalizationRuleId": "rule-b"}},
		2: {{"NormalizationRuleId": "rule-c"}},
	}
	calls := 0
	rules, err := normalizationRulesListAll(context.Background(), func(_ context.Context, page, pageSize int, nextToken string) ([]map[string]interface{}, int, string, error) {
		calls++
		if pageSize != 2 {
			t.Fatalf("pageSize = %d, want 2", pageSize)
		}
		if nextToken != "" {
			t.Fatalf("nextToken = %q, want empty for a page-number listing", nextToken)
		}
		return pages[page], 3, "", nil
	}, 2)
	if err != nil {
		t.Fatalf("normalizationRulesListAll returned an error: %s", err)
	}
	if calls != 2 || len(rules) != 3 {
		t.Fatalf("calls = %d, rules = %d, want 2 and 3", calls, len(rules))
	}
	if rules[2]["NormalizationRuleId"] != "rule-c" {
		t.Fatalf("last rule = %v, want rule-c", rules[2]["NormalizationRuleId"])
	}
}

func TestUnitNormalizationRulesPaginationReadDeadline(t *testing.T) {
	deadlines := make([]time.Time, 0, 2)
	rules, err := normalizationRulesListAll(context.Background(), func(ctx context.Context, page, pageSize int, nextToken string) ([]map[string]interface{}, int, string, error) {
		deadline, ok := ctx.Deadline()
		if !ok {
			t.Fatal("page context has no deadline; each page could receive a fresh retry budget")
		}
		deadlines = append(deadlines, deadline)
		return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, 2, "", nil
	}, 1)
	if err != nil || len(rules) != 2 {
		t.Fatalf("rules = %v, err = %v; want two pages", rules, err)
	}
	if len(deadlines) != 2 || !deadlines[0].Equal(deadlines[1]) {
		t.Fatalf("page deadlines = %v, want one absolute deadline", deadlines)
	}
}

func TestUnitNormalizationRulesPaginationNextToken(t *testing.T) {
	t.Run("a returned NextToken is followed until it is empty", func(t *testing.T) {
		tokens := make([]string, 0, 3)
		rules, err := normalizationRulesListAll(context.Background(), func(_ context.Context, _ int, _ int, nextToken string) ([]map[string]interface{}, int, string, error) {
			tokens = append(tokens, nextToken)
			switch nextToken {
			case "":
				return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, -1, "token-1", nil
			case "token-1":
				return []map[string]interface{}{{"NormalizationRuleId": "rule-b"}}, -1, "token-2", nil
			default:
				return []map[string]interface{}{{"NormalizationRuleId": "rule-c"}}, -1, "", nil
			}
		}, 2)
		if err != nil {
			t.Fatalf("token pagination returned an error: %s", err)
		}
		if len(rules) != 3 {
			t.Fatalf("rules = %d, want 3", len(rules))
		}
		want := []string{"", "token-1", "token-2"}
		if len(tokens) != len(want) {
			t.Fatalf("tokens = %v, want %v", tokens, want)
		}
		for index := range want {
			if tokens[index] != want[index] {
				t.Fatalf("tokens = %v, want %v", tokens, want)
			}
		}
	})

	t.Run("a repeated NextToken is rejected instead of looping", func(t *testing.T) {
		calls := 0
		_, err := normalizationRulesListAll(context.Background(), func(_ context.Context, _ int, _ int, _ string) ([]map[string]interface{}, int, string, error) {
			calls++
			return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, -1, "token-1", nil
		}, 2)
		if err == nil {
			t.Fatal("expected an error when the service repeats the same NextToken")
		}
		if calls != 2 {
			t.Fatalf("calls = %d, want 2 (first page and one repeated token)", calls)
		}
	})

	t.Run("a non-consecutive repeated NextToken is rejected", func(t *testing.T) {
		calls := 0
		_, err := normalizationRulesListAll(context.Background(), func(_ context.Context, _ int, _ int, nextToken string) ([]map[string]interface{}, int, string, error) {
			calls++
			switch nextToken {
			case "":
				return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, -1, "token-a", nil
			case "token-a":
				return []map[string]interface{}{{"NormalizationRuleId": "rule-b"}}, -1, "token-b", nil
			default:
				return []map[string]interface{}{{"NormalizationRuleId": "rule-c"}}, -1, "token-a", nil
			}
		}, 2)
		if err == nil {
			t.Fatal("expected an error when a previously seen NextToken comes back")
		}
		if calls != 3 {
			t.Fatalf("calls = %d, want 3", calls)
		}
	})

	t.Run("token pages ending before TotalCount are rejected", func(t *testing.T) {
		calls := 0
		_, err := normalizationRulesListAll(context.Background(), func(_ context.Context, _ int, _ int, nextToken string) ([]map[string]interface{}, int, string, error) {
			calls++
			if nextToken == "" {
				return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, 3, "token-1", nil
			}
			return []map[string]interface{}{{"NormalizationRuleId": "rule-b"}}, 3, "", nil
		}, 1)
		if err == nil {
			t.Fatal("expected an error when token pages end before the reported TotalCount")
		}
		if calls != 2 {
			t.Fatalf("calls = %d, want 2", calls)
		}
	})

	t.Run("a TotalCount reported on an earlier page is enforced after a later page omits it", func(t *testing.T) {
		calls := 0
		_, err := normalizationRulesListAll(context.Background(), func(_ context.Context, _ int, _ int, nextToken string) ([]map[string]interface{}, int, string, error) {
			calls++
			if nextToken == "" {
				return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, 3, "token-1", nil
			}
			return []map[string]interface{}{{"NormalizationRuleId": "rule-b"}}, -1, "", nil
		}, 1)
		if err == nil {
			t.Fatal("expected an error when the earlier TotalCount is not covered")
		}
		if calls != 2 {
			t.Fatalf("calls = %d, want 2", calls)
		}
	})
}

func TestUnitNormalizationRulesPaginationRejectsIncompleteListing(t *testing.T) {
	t.Run("a short page without TotalCount ends the listing", func(t *testing.T) {
		calls := 0
		rules, err := normalizationRulesListAll(context.Background(), func(context.Context, int, int, string) ([]map[string]interface{}, int, string, error) {
			calls++
			return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, -1, "", nil
		}, 2)
		if err != nil || len(rules) != 1 || calls != 1 {
			t.Fatalf("rules = %v, calls = %d, err = %v; want a one-page listing", rules, calls, err)
		}
	})

	t.Run("TotalCount smaller than the rows read is rejected", func(t *testing.T) {
		_, err := normalizationRulesListAll(context.Background(), func(context.Context, int, int, string) ([]map[string]interface{}, int, string, error) {
			return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}, {"NormalizationRuleId": "rule-b"}}, 1, "", nil
		}, 2)
		if err == nil {
			t.Fatal("expected an error when TotalCount is smaller than the rows read")
		}
	})

	t.Run("pages continue until TotalCount is covered", func(t *testing.T) {
		calls := 0
		rules, err := normalizationRulesListAll(context.Background(), func(_ context.Context, page, _ int, _ string) ([]map[string]interface{}, int, string, error) {
			calls++
			if page == 1 {
				return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, 2, "", nil
			}
			return []map[string]interface{}{
				{"NormalizationRuleId": "rule-b"},
			}, 2, "", nil
		}, 1)
		if err != nil || calls != 2 || len(rules) != 2 {
			t.Fatalf("rules = %v, calls = %d, err = %v; want two pages and two rules", rules, calls, err)
		}
	})
}

func TestUnitNormalizationRulesFilterAndSort(t *testing.T) {
	rules := []map[string]interface{}{
		{"NormalizationRuleId": "rule-b", "NormalizationRuleType": "custom", "NormalizationRuleName": "b"},
		{"NormalizationRuleId": "rule-a", "NormalizationRuleType": "custom", "NormalizationRuleName": "a"},
		{"NormalizationRuleId": "rule-a", "NormalizationRuleType": "custom", "NormalizationRuleName": "a"},
		{"NormalizationRuleId": "rule-c", "NormalizationRuleType": "preset", "NormalizationRuleName": "c"},
		{"NormalizationRuleId": "", "NormalizationRuleType": "custom"},
	}

	t.Run("no filters deduplicates and sorts by rule id", func(t *testing.T) {
		got := normalizationRulesFilterAndSort(rules, nil, nil)
		if len(got) != 3 {
			t.Fatalf("len = %d, want 3", len(got))
		}
		for index, want := range []string{"rule-a", "rule-b", "rule-c"} {
			if got[index]["NormalizationRuleId"] != want {
				t.Fatalf("got[%d] = %v, want %s", index, got[index]["NormalizationRuleId"], want)
			}
		}
	})

	t.Run("explicit empty id filter matches nothing", func(t *testing.T) {
		got := normalizationRulesFilterAndSort(rules, map[string]struct{}{}, nil)
		if len(got) != 0 {
			t.Fatalf("len = %d, want 0", len(got))
		}
	})

	t.Run("id filter keeps only requested rules", func(t *testing.T) {
		got := normalizationRulesFilterAndSort(rules, map[string]struct{}{"rule-b": {}}, nil)
		if len(got) != 1 || got[0]["NormalizationRuleId"] != "rule-b" {
			t.Fatalf("got = %v, want only rule-b", got)
		}
	})

	t.Run("field filter keeps only exact matches", func(t *testing.T) {
		got := normalizationRulesFilterAndSort(rules, nil, map[string]string{"NormalizationRuleType": "custom"})
		if len(got) != 2 {
			t.Fatalf("len = %d, want 2", len(got))
		}
		for _, rule := range got {
			if rule["NormalizationRuleType"] != "custom" {
				t.Fatalf("unexpected rule %v", rule)
			}
		}
	})

	t.Run("a rule missing the filtered field is excluded", func(t *testing.T) {
		got := normalizationRulesFilterAndSort(rules, nil, map[string]string{"NormalizationRuleName": "a"})
		if len(got) != 1 || got[0]["NormalizationRuleId"] != "rule-a" {
			t.Fatalf("got = %v, want only rule-a", got)
		}
	})
}

func TestUnitNormalizationRulesListPageParsing(t *testing.T) {
	rules, total, nextToken, err := normalizationRuleParseListPage(map[string]interface{}{"TotalCount": 0})
	if err != nil || len(rules) != 0 || total != 0 || nextToken != "" {
		t.Fatalf("rules = %v, total = %d, nextToken = %q, err = %v; want an empty page with total 0", rules, total, nextToken, err)
	}

	rules, total, nextToken, err = normalizationRuleParseListPage(map[string]interface{}{"NormalizationRules": nil, "TotalCount": 5})
	if err != nil || len(rules) != 0 || total != 5 || nextToken != "" {
		t.Fatalf("rules = %v, total = %d, nextToken = %q, err = %v; want an empty page with total 5", rules, total, nextToken, err)
	}

	rules, total, nextToken, err = normalizationRuleParseListPage(map[string]interface{}{
		"NormalizationRules": []interface{}{map[string]interface{}{"NormalizationRuleId": "rule-a"}},
		"NextToken":          " token-1 ",
	})
	if err != nil || len(rules) != 1 || total != -1 || nextToken != "token-1" {
		t.Fatalf("rules = %v, total = %d, nextToken = %q, err = %v; want one rule, total -1 and token-1", rules, total, nextToken, err)
	}
}

func TestUnitNormalizationRulesPaginationEmptyPage(t *testing.T) {
	t.Run("an empty page without TotalCount ends the listing", func(t *testing.T) {
		calls := 0
		rules, err := normalizationRulesListAll(context.Background(), func(context.Context, int, int, string) ([]map[string]interface{}, int, string, error) {
			calls++
			return []map[string]interface{}{}, -1, "", nil
		}, 50)
		if err != nil || len(rules) != 0 || calls != 1 {
			t.Fatalf("rules = %v, calls = %d, err = %v; want an empty complete listing in one call", rules, calls, err)
		}
	})

	t.Run("an empty page ahead of TotalCount fails immediately", func(t *testing.T) {
		calls := 0
		_, err := normalizationRulesListAll(context.Background(), func(context.Context, int, int, string) ([]map[string]interface{}, int, string, error) {
			calls++
			if calls == 1 {
				return []map[string]interface{}{{"NormalizationRuleId": "rule-a"}}, 2, "", nil
			}
			return []map[string]interface{}{}, 2, "", nil
		}, 1)
		if err == nil {
			t.Fatal("expected an error for an empty page while TotalCount is still ahead")
		}
		if calls != 2 {
			t.Fatalf("calls = %d, want 2", calls)
		}
	})
}
