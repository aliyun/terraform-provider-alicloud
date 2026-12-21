package threatdetection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitDetectionRulesPagination(t *testing.T) {
	pages := map[int][]map[string]interface{}{
		1: {{"DetectionRuleId": "rule-a"}, {"DetectionRuleId": "rule-b"}},
		2: {{"DetectionRuleId": "rule-c"}},
	}
	calls := 0
	rules, err := detectionRulesListAll(context.Background(), func(_ context.Context, page, pageSize int) ([]map[string]interface{}, int, error) {
		calls++
		if pageSize != 2 {
			t.Fatalf("pageSize = %d, want 2", pageSize)
		}
		return pages[page], 3, nil
	}, 2)
	if err != nil {
		t.Fatalf("detectionRulesListAll returned an error: %s", err)
	}
	if calls != 2 || len(rules) != 3 {
		t.Fatalf("calls = %d, rules = %d, want 2 and 3", calls, len(rules))
	}
	if rules[2]["DetectionRuleId"] != "rule-c" {
		t.Fatalf("last rule = %v, want rule-c", rules[2]["DetectionRuleId"])
	}
}

func TestUnitDetectionRulesPaginationReadDeadline(t *testing.T) {
	t.Run("pages share one default deadline", func(t *testing.T) {
		deadlines := make([]time.Time, 0, 2)
		remaining := make([]time.Duration, 0, 2)
		rules, err := detectionRulesListAll(context.Background(), func(ctx context.Context, page, pageSize int) ([]map[string]interface{}, int, error) {
			deadline, ok := ctx.Deadline()
			if !ok {
				t.Fatal("page context has no deadline; each page could receive a fresh retry budget")
			}
			deadlines = append(deadlines, deadline)
			remaining = append(remaining, time.Until(deadline))
			return []map[string]interface{}{{"DetectionRuleId": "rule-a"}}, 2, nil
		}, 1)
		if err != nil || len(rules) != 2 {
			t.Fatalf("rules = %v, err = %v; want two pages", rules, err)
		}
		if len(deadlines) != 2 || !deadlines[0].Equal(deadlines[1]) {
			t.Fatalf("page deadlines = %v, want one absolute deadline", deadlines)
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
		_, err := detectionRulesListAll(ctx, func(fetchCtx context.Context, page, pageSize int) ([]map[string]interface{}, int, error) {
			calls++
			got, ok := fetchCtx.Deadline()
			if !ok || !got.Equal(want) {
				t.Fatalf("page deadline = %v, %v; want caller deadline %v", got, ok, want)
			}
			return []map[string]interface{}{{"DetectionRuleId": "rule-a"}}, 2, nil
		}, 1)
		if err != nil || calls != 2 {
			t.Fatalf("calls = %d, err = %v; want two pages under the caller deadline", calls, err)
		}
	})
}

func TestUnitDetectionRulesPaginationShortPage(t *testing.T) {
	calls := 0
	rules, err := detectionRulesListAll(context.Background(), func(_ context.Context, page, pageSize int) ([]map[string]interface{}, int, error) {
		calls++
		return []map[string]interface{}{{"DetectionRuleId": "rule-a"}}, 1, nil
	}, 2)
	if err != nil {
		t.Fatalf("detectionRulesListAll returned an error: %s", err)
	}
	if calls != 1 || len(rules) != 1 {
		t.Fatalf("calls = %d, rules = %d, want 1 and 1", calls, len(rules))
	}
}

func TestUnitDetectionRulesPaginationEmptyPage(t *testing.T) {
	calls := 0
	rules, err := detectionRulesListAll(context.Background(), func(_ context.Context, page, pageSize int) ([]map[string]interface{}, int, error) {
		calls++
		if page == 1 {
			return nil, 1, nil
		}
		return []map[string]interface{}{{"DetectionRuleId": "rule-a"}}, 1, nil
	}, 2)
	if err != nil || calls != 2 || len(rules) != 1 || rules[0]["DetectionRuleId"] != "rule-a" {
		t.Fatalf("rules = %v, calls = %d, err = %v; want the rule after an empty intermediate page", rules, calls, err)
	}
}

func TestUnitDetectionRulesPaginationRejectsPartialResults(t *testing.T) {
	for _, test := range []struct {
		name  string
		items []map[string]interface{}
		total int
	}{
		{name: "missing total", items: nil, total: -1},
		{name: "total smaller than results", items: []map[string]interface{}{{"DetectionRuleId": "rule-a"}}, total: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			rules, err := detectionRulesListAll(context.Background(), func(_ context.Context, page, pageSize int) ([]map[string]interface{}, int, error) {
				return test.items, test.total, nil
			}, 2)
			if err == nil || rules != nil {
				t.Fatalf("rules = %v, err = %v; want no partial results and an error", rules, err)
			}
		})
	}
}

func TestUnitDetectionRulesFilterAndSort(t *testing.T) {
	rules := []map[string]interface{}{
		{"DetectionRuleId": "rule-c", "DetectionRuleName": "c"},
		{"DetectionRuleId": "rule-a", "DetectionRuleName": "a"},
		{"DetectionRuleId": "rule-c", "DetectionRuleName": "c-duplicate"},
		{"DetectionRuleId": "rule-b", "DetectionRuleName": "b"},
	}
	sortedIDs := func(rules []map[string]interface{}) []string {
		ids := make([]string, len(rules))
		for index, rule := range rules {
			ids[index] = rule["DetectionRuleId"].(string)
		}
		return ids
	}

	all := detectionRulesFilterAndSort(rules, nil, nil)
	if got, want := sortedIDs(all), []string{"rule-a", "rule-b", "rule-c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("unfiltered ids = %v, want %v", got, want)
	}

	filtered := detectionRulesFilterAndSort(rules, map[string]struct{}{"rule-b": {}, "rule-c": {}}, nil)
	if got, want := sortedIDs(filtered), []string{"rule-b", "rule-c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("filtered ids = %v, want %v", got, want)
	}

	none := detectionRulesFilterAndSort(rules, map[string]struct{}{"rule-missing": {}}, nil)
	if len(none) != 0 {
		t.Fatalf("unmatched ids = %v, want none", sortedIDs(none))
	}

	configuredEmpty := detectionRulesFilterAndSort(rules, map[string]struct{}{}, nil)
	if len(configuredEmpty) != 0 {
		t.Fatalf("configured empty ids = %v, want none", sortedIDs(configuredEmpty))
	}

	logRules := []map[string]interface{}{
		{"DetectionRuleId": "rule-a", "LogCategoryId": "cat-a", "LogSchemaId": "schema-a"},
		{"DetectionRuleId": "rule-b", "LogCategoryId": "cat-b", "LogSchemaId": "schema-a"},
		{"DetectionRuleId": "rule-c", "LogCategoryId": "cat-a"},
	}
	logFiltered := detectionRulesFilterAndSort(logRules, nil, map[string]string{"LogCategoryId": "cat-a", "LogSchemaId": "schema-a"})
	if got, want := sortedIDs(logFiltered), []string{"rule-a"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("log-filtered ids = %v, want %v", got, want)
	}

	for _, test := range []struct {
		name   string
		field  string
		value  string
		rules  []map[string]interface{}
		wantID string
	}{
		{
			name: "schema is independently required", field: "LogSchemaId", value: "schema-a",
			rules: []map[string]interface{}{
				{"DetectionRuleId": "rule-target", "LogCategoryId": "cat-a", "LogSchemaId": "schema-a"},
				{"DetectionRuleId": "rule-other-schema", "LogCategoryId": "cat-a", "LogSchemaId": "schema-b"},
			},
			wantID: "rule-target",
		},
		{
			name: "category is independently required", field: "LogCategoryId", value: "cat-a",
			rules: []map[string]interface{}{
				{"DetectionRuleId": "rule-target", "LogCategoryId": "cat-a", "LogSchemaId": "schema-a"},
				{"DetectionRuleId": "rule-other-category", "LogCategoryId": "cat-b", "LogSchemaId": "schema-a"},
			},
			wantID: "rule-target",
		},
		{
			name: "schema match is exact not substring", field: "LogSchemaId", value: "schema-a",
			rules: []map[string]interface{}{
				{"DetectionRuleId": "rule-target", "LogSchemaId": "schema-a"},
				{"DetectionRuleId": "rule-prefix", "LogSchemaId": "schema-a-extra"},
			},
			wantID: "rule-target",
		},
		{
			name: "category match is exact not substring", field: "LogCategoryId", value: "cat-a",
			rules: []map[string]interface{}{
				{"DetectionRuleId": "rule-target", "LogCategoryId": "cat-a"},
				{"DetectionRuleId": "rule-prefix", "LogCategoryId": "cat-a-extra"},
			},
			wantID: "rule-target",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := detectionRulesFilterAndSort(test.rules, nil, map[string]string{test.field: test.value})
			if len(got) != 1 || got[0]["DetectionRuleId"] != test.wantID {
				t.Fatalf("filtered ids = %v, want only %s", sortedIDs(got), test.wantID)
			}
		})
	}

	for _, rule := range all {
		if rule["DetectionRuleId"] == "rule-c" && rule["DetectionRuleName"] != "c" {
			t.Fatalf("duplicate rule was not dropped: %v", rule)
		}
	}
}

func TestUnitDetectionRuleRequestedIDs(t *testing.T) {
	valid := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("rule-b"), types.StringValue("rule-a"), types.StringValue("rule-b")})
	requested, unique, err := detectionRuleRequestedIDs(context.Background(), valid)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(unique, []string{"rule-b", "rule-a"}) || len(requested) != 2 {
		t.Fatalf("requested = %v, unique = %v", requested, unique)
	}

	for _, test := range []struct {
		name string
		ids  []attr.Value
	}{
		{name: "all empty", ids: []attr.Value{types.StringValue("")}},
		{name: "mixed empty", ids: []attr.Value{types.StringValue("rule-a"), types.StringValue("")}},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := types.ListValueMust(types.StringType, test.ids)
			if _, _, err := detectionRuleRequestedIDs(context.Background(), value); err == nil {
				t.Fatalf("expected an empty-ID error")
			}
		})
	}

	unconfigured, unique, err := detectionRuleRequestedIDs(context.Background(), types.ListNull(types.StringType))
	if err != nil || unconfigured != nil || unique != nil {
		t.Fatalf("unconfigured ids = %v, %v, %v; want nil, nil, nil", unconfigured, unique, err)
	}
}

func TestUnitDetectionRulesIdsWire(t *testing.T) {
	var captured url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		captured = r.Form
		detectionRuleWireWriteJSON(w, map[string]interface{}{
			"DetectionRules": []interface{}{
				map[string]interface{}{"DetectionRuleId": "rule-c", "DetectionRuleName": "other"},
				map[string]interface{}{"DetectionRuleId": "rule-b", "DetectionRuleName": "b"},
				map[string]interface{}{"DetectionRuleId": "rule-a", "DetectionRuleName": "a"},
			},
			"TotalCount": 3,
		})
	}))
	defer server.Close()
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := detectionRuleEndpoint
	detectionRuleEndpoint = func(string) string { return endpoint }
	t.Cleanup(func() { detectionRuleEndpoint = previousEndpoint })
	client := newDetectionRuleWireClient(t)
	ctx := context.Background()
	dataSource := &detectionRulesDataSource{}
	var configureResponse datasource.ConfigureResponse
	dataSource.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", configureResponse.Diagnostics)
	}
	var schemaResponse datasource.SchemaResponse
	dataSource.Schema(ctx, datasource.SchemaRequest{}, &schemaResponse)
	model := detectionRulesDataSourceModel{
		Ids:   types.ListValueMust(types.StringType, []attr.Value{types.StringValue("rule-b"), types.StringValue("rule-a"), types.StringValue("rule-b")}),
		Rules: types.ListNull(detectionRulesItemObjectType()),
	}
	configValue := tfsdk.State{Schema: schemaResponse.Schema}
	if diags := configValue.Set(ctx, model); diags.HasError() {
		t.Fatalf("build config: %v", diags)
	}
	config := tfsdk.Config{Schema: schemaResponse.Schema, Raw: configValue.Raw}
	response := datasource.ReadResponse{State: tfsdk.State{Schema: schemaResponse.Schema}}
	dataSource.Read(ctx, datasource.ReadRequest{Config: config}, &response)
	if response.Diagnostics.HasError() {
		t.Fatalf("read: %v", response.Diagnostics)
	}
	if got := captured["DetectionRuleIds"]; len(got) != 1 || got[0] != "rule-b,rule-a" {
		t.Fatalf("DetectionRuleIds = %v, want one simple-style value", captured["DetectionRuleIds"])
	}
	for key := range captured {
		if strings.HasPrefix(key, "DetectionRuleIds.") {
			t.Fatalf("unexpected indexed ID parameter %q in %v", key, captured)
		}
	}
	var state detectionRulesDataSourceModel
	if diags := response.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("read state: %v", diags)
	}
	var ids []string
	if diags := state.Ids.ElementsAs(ctx, &ids, false); diags.HasError() {
		t.Fatalf("read ids: %v", diags)
	}
	if !reflect.DeepEqual(ids, []string{"rule-a", "rule-b"}) {
		t.Fatalf("state ids = %v, want rule-a and rule-b", ids)
	}
}
