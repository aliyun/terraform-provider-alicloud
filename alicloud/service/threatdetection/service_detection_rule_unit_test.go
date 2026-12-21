package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestUnitDetectDetectionRuleByPages(t *testing.T) {
	t.Run("target on a later page is returned", func(t *testing.T) {
		pageOne := make([]map[string]interface{}, 100)
		for index := range pageOne {
			pageOne[index] = map[string]interface{}{"DetectionRuleId": fmt.Sprintf("other-%d", index)}
		}
		pageTwo := []map[string]interface{}{
			{"DetectionRuleId": "rule-target"},
			{"DetectionRuleId": "other-tail"},
		}
		calls := 0
		rule, err := detectDetectionRuleByPages("rule-target", func(page int) ([]map[string]interface{}, int, error) {
			calls++
			if page == 1 {
				return pageOne, 102, nil
			}
			return pageTwo, 102, nil
		})
		if err != nil {
			t.Fatalf("detectDetectionRuleByPages returned an error: %s", err)
		}
		if calls != 2 || rule == nil || rule["DetectionRuleId"] != "rule-target" {
			t.Fatalf("calls = %d, rule = %v, want 2 and rule-target", calls, rule)
		}
	})

	t.Run("target absent among other rules returns nil", func(t *testing.T) {
		rule, err := detectDetectionRuleByPages("rule-target", func(page int) ([]map[string]interface{}, int, error) {
			return []map[string]interface{}{
				{"DetectionRuleId": "rule-a"},
				{"DetectionRuleId": "rule-b"},
			}, 2, nil
		})
		if err != nil {
			t.Fatalf("detectDetectionRuleByPages returned an error: %s", err)
		}
		if rule != nil {
			t.Fatalf("rule = %v, want nil", rule)
		}
	})

	t.Run("target is selected by exact id, not by position", func(t *testing.T) {
		rule, err := detectDetectionRuleByPages("rule-b", func(page int) ([]map[string]interface{}, int, error) {
			return []map[string]interface{}{
				{"DetectionRuleId": "rule-a", "DetectionRuleName": "a"},
				{"DetectionRuleId": "rule-b", "DetectionRuleName": "b"},
			}, 2, nil
		})
		if err != nil {
			t.Fatalf("detectDetectionRuleByPages returned an error: %s", err)
		}
		if rule == nil || rule["DetectionRuleName"] != "b" {
			t.Fatalf("rule = %v, want rule-b", rule)
		}
	})

	t.Run("fetch error is propagated", func(t *testing.T) {
		want := fmt.Errorf("list failed")
		if _, err := detectDetectionRuleByPages("rule-target", func(page int) ([]map[string]interface{}, int, error) {
			return nil, 0, want
		}); err == nil || err.Error() != want.Error() {
			t.Fatalf("err = %v, want %v", err, want)
		}
	})
}

func TestUnitDetectDetectionRuleTemplateByPages(t *testing.T) {
	rule, err := detectDetectionRuleByPagesWithVersion("template-a", "v2", func(page int) ([]map[string]interface{}, int, error) {
		if page == 1 {
			rules := make([]map[string]interface{}, 100)
			for index := range rules {
				rules[index] = map[string]interface{}{"DetectionRuleId": "template-a", "DetectionRuleTemplateVersion": "v1"}
			}
			return rules, 101, nil
		}
		return []map[string]interface{}{{"DetectionRuleId": "template-a", "DetectionRuleTemplateVersion": "v2"}}, 101, nil
	})
	if err != nil || rule == nil || rule["DetectionRuleTemplateVersion"] != "v2" {
		t.Fatalf("rule = %v, err = %v; want template v2", rule, err)
	}
	rule, err = detectDetectionRuleByPagesWithVersion("template-a", "v3", func(page int) ([]map[string]interface{}, int, error) {
		return []map[string]interface{}{{"DetectionRuleId": "template-a", "DetectionRuleTemplateVersion": "v2"}}, 1, nil
	})
	if err != nil || rule != nil {
		t.Fatalf("rule = %v, err = %v; want no matching template", rule, err)
	}
}

func TestUnitDetectDetectionRuleIncompletePages(t *testing.T) {
	t.Run("an empty intermediate page does not stop the lookup", func(t *testing.T) {
		calls := 0
		rule, err := detectDetectionRuleByPages("rule-target", func(page int) ([]map[string]interface{}, int, error) {
			calls++
			if page == 1 {
				return nil, 1, nil
			}
			return []map[string]interface{}{{"DetectionRuleId": "rule-target"}}, 1, nil
		})
		if err != nil || rule == nil || rule["DetectionRuleId"] != "rule-target" || calls != 2 {
			t.Fatalf("rule = %v, calls = %d, err = %v; want target after two pages", rule, calls, err)
		}
	})

	t.Run("an empty page without a total is inconclusive", func(t *testing.T) {
		rule, err := detectDetectionRuleByPages("rule-target", func(page int) ([]map[string]interface{}, int, error) {
			return nil, -1, nil
		})
		if err == nil || rule != nil {
			t.Fatalf("rule = %v, err = %v; want an inconclusive-page error", rule, err)
		}
	})

	t.Run("a total smaller than the visited rows is inconsistent", func(t *testing.T) {
		rule, err := detectDetectionRuleByPages("rule-target", func(page int) ([]map[string]interface{}, int, error) {
			return []map[string]interface{}{{"DetectionRuleId": "rule-other"}}, 0, nil
		})
		if err == nil || rule != nil {
			t.Fatalf("rule = %v, err = %v; want an inconsistent-total error", rule, err)
		}
	})

	t.Run("the page guard remains inconclusive", func(t *testing.T) {
		page := make([]map[string]interface{}, 100)
		for index := range page {
			page[index] = map[string]interface{}{"DetectionRuleId": fmt.Sprintf("other-%d", index)}
		}
		calls := 0
		rule, err := detectDetectionRuleByPages("rule-target", func(int) ([]map[string]interface{}, int, error) {
			calls++
			return page, 100001, nil
		})
		if err == nil || rule != nil || calls != 1000 {
			t.Fatalf("rule = %v, calls = %d, err = %v; want the 1000-page guard", rule, calls, err)
		}
	})
}

func TestUnitDetectDetectionRuleAbsenceRecheck(t *testing.T) {
	t.Run("a rule visible on recheck is preserved", func(t *testing.T) {
		calls := 0
		rule, err := detectDetectionRuleWithAbsenceRecheck(context.Background(), func(context.Context) (map[string]interface{}, error) {
			calls++
			if calls == 1 {
				return nil, nil
			}
			return map[string]interface{}{"DetectionRuleId": "rule-target"}, nil
		}, 0)
		if err != nil || rule == nil || calls != 2 {
			t.Fatalf("rule = %v, calls = %d, err = %v; want the rechecked rule", rule, calls, err)
		}
	})

	t.Run("two complete absence results confirm deletion", func(t *testing.T) {
		calls := 0
		rule, err := detectDetectionRuleWithAbsenceRecheck(context.Background(), func(context.Context) (map[string]interface{}, error) {
			calls++
			return nil, nil
		}, 0)
		if err != nil || rule != nil || calls != 2 {
			t.Fatalf("rule = %v, calls = %d, err = %v; want confirmed absence", rule, calls, err)
		}
	})

	t.Run("a present rule needs no recheck", func(t *testing.T) {
		calls := 0
		rule, err := detectDetectionRuleWithAbsenceRecheck(context.Background(), func(context.Context) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"DetectionRuleId": "rule-target"}, nil
		}, 0)
		if err != nil || rule == nil || calls != 1 {
			t.Fatalf("rule = %v, calls = %d, err = %v; want one read", rule, calls, err)
		}
	})

	t.Run("a recheck error prevents absence confirmation", func(t *testing.T) {
		calls := 0
		want := fmt.Errorf("recheck failed")
		rule, err := detectDetectionRuleWithAbsenceRecheck(context.Background(), func(context.Context) (map[string]interface{}, error) {
			calls++
			if calls == 1 {
				return nil, nil
			}
			return nil, want
		}, 0)
		if rule != nil || err != want || calls != 2 {
			t.Fatalf("rule = %v, calls = %d, err = %v; want %v", rule, calls, err, want)
		}
	})
}

func TestUnitDetectionRuleReadContext(t *testing.T) {
	t.Run("absence rechecks share one default deadline", func(t *testing.T) {
		deadlines := make([]time.Time, 0, 2)
		remaining := make([]time.Duration, 0, 2)
		_, err := detectDetectionRuleWithAbsenceRecheck(context.Background(), func(ctx context.Context) (map[string]interface{}, error) {
			deadline, ok := ctx.Deadline()
			if !ok {
				t.Fatal("fetch context has no deadline; each request could receive a fresh retry budget")
			}
			deadlines = append(deadlines, deadline)
			remaining = append(remaining, time.Until(deadline))
			return nil, nil
		}, 0)
		if err != nil {
			t.Fatalf("absence recheck returned an error: %s", err)
		}
		if len(deadlines) != 2 || !deadlines[0].Equal(deadlines[1]) {
			t.Fatalf("fetch deadlines = %v, want one absolute deadline", deadlines)
		}
		if len(remaining) != 2 || remaining[0] <= 0 || remaining[0] > detectionRuleReadBudget || remaining[1] > remaining[0] {
			t.Fatalf("remaining budgets = %v, want a positive non-increasing share of %v", remaining, detectionRuleReadBudget)
		}
	})

	t.Run("an existing caller deadline is preserved", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		want, _ := ctx.Deadline()
		calls := 0
		_, err := detectDetectionRuleWithAbsenceRecheck(ctx, func(fetchCtx context.Context) (map[string]interface{}, error) {
			calls++
			got, ok := fetchCtx.Deadline()
			if !ok || !got.Equal(want) {
				t.Fatalf("fetch deadline = %v, %v; want caller deadline %v", got, ok, want)
			}
			return nil, nil
		}, 0)
		if err != nil || calls != 2 {
			t.Fatalf("calls = %d, err = %v; want two fetches under the caller deadline", calls, err)
		}
	})
}

func TestUnitDetectionRuleParseListPage(t *testing.T) {
	rules, total, err := detectionRuleParseListPage(map[string]interface{}{
		"DetectionRules": []interface{}{map[string]interface{}{"DetectionRuleId": "rule-a"}},
		"TotalCount":     json.Number("1"),
	})
	if err != nil || len(rules) != 1 || total != 1 {
		t.Fatalf("rules = %v, total = %d, err = %v; want one rule and json.Number total", rules, total, err)
	}
	if _, _, err := detectionRuleParseListPage(map[string]interface{}{"TotalCount": 0}); err == nil {
		t.Fatal("missing DetectionRules must be an error, not confirmed absence")
	}
	if _, _, err := detectionRuleParseListPage(map[string]interface{}{"DetectionRules": []interface{}{"invalid"}, "TotalCount": 1}); err == nil {
		t.Fatal("a non-object rule must be an error")
	}
	rules, total, err = detectionRuleParseListPage(map[string]interface{}{"DetectionRules": []interface{}{}})
	if err != nil || len(rules) != 0 || total != -1 {
		t.Fatalf("rules = %v, total = %d, err = %v; want unknown total", rules, total, err)
	}
}

func TestUnitDetectionRuleRetryBudget(t *testing.T) {
	if got := detectionRuleRetryBudget(context.Background(), detectionRuleReadBudget); got != detectionRuleReadBudget {
		t.Fatalf("fallback budget = %v, want %v", got, detectionRuleReadBudget)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if got := detectionRuleRetryBudget(ctx, detectionRuleWriteBudget); got != 0 {
		t.Fatalf("deadline retry budget = %v, want 0 so the caller context owns the timeout", got)
	}
}
