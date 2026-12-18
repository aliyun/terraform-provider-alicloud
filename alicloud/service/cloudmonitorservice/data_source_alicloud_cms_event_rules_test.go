package cloudmonitorservice_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudCmsEventRulesDataSource(t *testing.T) {
	rand := tfacctest.RandInt()
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_cms_event_rule.default.id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_cms_event_rule.default.id}_fake"]`,
		}),
	}
	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"name_regex": `"${alicloud_cms_event_rule.default.rule_name}"`,
		}),
		FakeConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"name_regex": `"${alicloud_cms_event_rule.default.rule_name}_fake"`,
		}),
	}
	namePrefixConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"name_prefix": `"${alicloud_cms_event_rule.default.rule_name}"`,
		}),
		FakeConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"name_prefix": `"${alicloud_cms_event_rule.default.rule_name}_fake"`,
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"ids":    `["${alicloud_cms_event_rule.default.id}"]`,
			"status": `"ENABLED"`,
		}),
		FakeConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"ids":    `["${alicloud_cms_event_rule.default.id}_fake"]`,
			"status": `"DISABLED"`,
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"ids":         `["${alicloud_cms_event_rule.default.id}"]`,
			"name_regex":  `"${alicloud_cms_event_rule.default.rule_name}"`,
			"name_prefix": `"tf-testAcc"`,
			"status":      `"ENABLED"`,
		}),
		FakeConfig: testAccCheckAlicloudCmsEventRulesDataSourceName(rand, map[string]string{
			"ids":         `["${alicloud_cms_event_rule.default.id}_fake"]`,
			"name_regex":  `"${alicloud_cms_event_rule.default.rule_name}_fake"`,
			"name_prefix": `"tf-testAcc_fake"`,
			"status":      `"DISABLED"`,
		}),
	}
	var existAlicloudCmsEventRulesDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                   "1",
			"names.#":                 "1",
			"rules.#":                 "1",
			"rules.0.id":              acctest.CHECKSET,
			"rules.0.event_rule_name": acctest.CHECKSET,
			"rules.0.description":     acctest.CHECKSET,
			"rules.0.event_type":      acctest.CHECKSET,
			"rules.0.group_id":        acctest.CHECKSET,
			"rules.0.silence_time":    "100",
			"rules.0.status":          "ENABLED",
			"rules.0.event_pattern.#": "1",
			"rules.0.event_pattern.0.event_type_list.#": "1",
			"rules.0.event_pattern.0.level_list.#":      "1",
			"rules.0.event_pattern.0.name_list.#":       "1",
			"rules.0.event_pattern.0.product":           acctest.CHECKSET,
			"rules.0.event_pattern.0.sql_filter":        acctest.CHECKSET,
			"rules.0.event_pattern.0.keyword_filter.#":  acctest.NOSET,
		}
	}
	var fakeAlicloudCmsEventRulesDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":   "0",
			"names.#": "0",
			"rules.#": "0",
		}
	}
	var alicloudCmsEventRulesCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_cms_event_rules.default",
		ExistMapFunc: existAlicloudCmsEventRulesDataSourceNameMapFunc,
		FakeMapFunc:  fakeAlicloudCmsEventRulesDataSourceNameMapFunc,
	}
	alicloudCmsEventRulesCheckInfo.DataSourceTestCheck(t, rand, idsConf, nameRegexConf, namePrefixConf, statusConf, allConf)
}

func testAccCheckAlicloudCmsEventRulesDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`
	variable "name" {
		default = "tf-testAccCmsEventRuleBisic-%d"
	}
	
	resource "alicloud_cms_monitor_group" "default" {
		monitor_group_name = var.name
	}
	
	resource "alicloud_cms_event_rule" "default" {
		rule_name    = var.name
		group_id     = "${alicloud_cms_monitor_group.default.id}"
		description  = "tf-testAcc"
		status       = "ENABLED"
		silence_time = 100
		event_pattern {
		product         = "ecs"
		event_type_list = ["StatusNotification"]
		level_list      = ["CRITICAL"]
		name_list       = ["test"]
		sql_filter      = "test"
		}
	}
	
	data "alicloud_cms_event_rules" "default" {
		%s
	}
`, rand, strings.Join(pairs, " \n "))
	return config
}

// cmsEventRulesTestClient points a credential-free AliyunClient's CMS RPC
// transport at an in-process httptest server, so the data source Read runs
// against canned DescribeEventRuleList responses without touching the cloud.
func cmsEventRulesTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build credential: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatalf("build client: %v", err)
	}
	endpoints.Store("cms", endpoint)
	return client
}

// cmsEventRulesFixtureServer answers every DescribeEventRuleList call with the
// given EventRule list and records how many requests reached the wire.
func cmsEventRulesFixtureServer(t *testing.T, eventRules interface{}) (*tfclient.AliyunClient, *int32) {
	t.Helper()
	var calls int32
	client := cmsEventRulesTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId": "test-request-id",
			"Success":   true,
			"EventRules": map[string]interface{}{
				"EventRule": eventRules,
			},
		}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	})
	return client, &calls
}

// cmsEventRulesDataSource returns the registered SDKv2 data source resource so
// the tests drive the same Read entry the Provider uses.
func cmsEventRulesDataSource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, r := range cloudmonitorservice.ServicePackage().SDKDataSources {
		if r.TypeName == "alicloud_cms_event_rules" {
			return r.Factory()
		}
	}
	t.Fatalf("alicloud_cms_event_rules is not registered in SDKDataSources")
	return nil
}

func readCmsEventRules(t *testing.T, client *tfclient.AliyunClient, raw map[string]interface{}) (*schema.ResourceData, error) {
	t.Helper()
	dataSource := cmsEventRulesDataSource(t)
	d := schema.TestResourceDataRaw(t, dataSource.Schema, raw)
	return d, dataSource.Read(d, client)
}

func cmsEventRulesStringList(t *testing.T, d *schema.ResourceData, key string) []string {
	t.Helper()
	value := d.Get(key)
	if value == nil {
		return nil
	}
	raw, ok := value.([]interface{})
	if !ok {
		t.Fatalf("%s = %#v, want a list", key, value)
	}
	values := make([]string, 0, len(raw))
	for _, item := range raw {
		values = append(values, fmt.Sprint(item))
	}
	return values
}

// TestUnitCmsEventRulesReadMissingPatternLists pins the reported panic: a rule
// whose EventPattern omits NameList/LevelList/EventTypeList must still be read
// with the remaining fields mapped and the missing lists empty.
func TestUnitCmsEventRulesReadMissingPatternLists(t *testing.T) {
	client, calls := cmsEventRulesFixtureServer(t, []interface{}{
		map[string]interface{}{
			"Name":        "rule-missing-lists",
			"Description": "desc",
			"EventType":   "StatusNotification",
			"GroupId":     "group-1",
			"SilenceTime": 100,
			"State":       "DISABLED",
			"EventPattern": map[string]interface{}{
				"Product":   "ecs",
				"SQLFilter": "level = CRITICAL",
			},
		},
	})
	d, err := readCmsEventRules(t, client, map[string]interface{}{})
	if err != nil {
		t.Fatalf("read data source: %v", err)
	}
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("DescribeEventRuleList was called %d times, want 1", got)
	}
	if ids := cmsEventRulesStringList(t, d, "ids"); len(ids) != 1 || ids[0] != "rule-missing-lists" {
		t.Fatalf("ids = %v, want [rule-missing-lists]", ids)
	}
	if got := d.Get("rules.0.event_rule_name"); got != "rule-missing-lists" {
		t.Errorf("rules.0.event_rule_name = %v, want rule-missing-lists", got)
	}
	if got := d.Get("rules.0.status"); got != "DISABLED" {
		t.Errorf("rules.0.status = %v, want DISABLED", got)
	}
	if got := d.Get("rules.0.event_pattern.0.product"); got != "ecs" {
		t.Errorf("rules.0.event_pattern.0.product = %v, want ecs", got)
	}
	if got := d.Get("rules.0.event_pattern.0.sql_filter"); got != "level = CRITICAL" {
		t.Errorf("rules.0.event_pattern.0.sql_filter = %v, want level = CRITICAL", got)
	}
	for _, key := range []string{
		"rules.0.event_pattern.0.event_type_list",
		"rules.0.event_pattern.0.level_list",
		"rules.0.event_pattern.0.name_list",
	} {
		if values := cmsEventRulesStringList(t, d, key); len(values) != 0 {
			t.Errorf("%s = %v, want empty", key, values)
		}
	}
}

// TestUnitCmsEventRulesReadEmptyPatternLists covers empty wrappers, empty inner
// lists and null list values: none may panic and each must read as an empty list.
func TestUnitCmsEventRulesReadEmptyPatternLists(t *testing.T) {
	client, _ := cmsEventRulesFixtureServer(t, []interface{}{
		map[string]interface{}{
			"Name":  "rule-empty-lists",
			"State": "ENABLED",
			"EventPattern": map[string]interface{}{
				"Product":       "ecs",
				"EventTypeList": map[string]interface{}{"EventTypeList": []interface{}{}},
				"LevelList":     map[string]interface{}{},
				"NameList":      nil,
			},
		},
	})
	d, err := readCmsEventRules(t, client, map[string]interface{}{})
	if err != nil {
		t.Fatalf("read data source: %v", err)
	}
	if ids := cmsEventRulesStringList(t, d, "ids"); len(ids) != 1 || ids[0] != "rule-empty-lists" {
		t.Fatalf("ids = %v, want [rule-empty-lists]", ids)
	}
	for _, key := range []string{
		"rules.0.event_pattern.0.event_type_list",
		"rules.0.event_pattern.0.level_list",
		"rules.0.event_pattern.0.name_list",
	} {
		if values := cmsEventRulesStringList(t, d, key); len(values) != 0 {
			t.Errorf("%s = %v, want empty", key, values)
		}
	}
}

// TestUnitCmsEventRulesReadCompletePattern keeps the normal mapping intact:
// every pattern list and the keyword filter are preserved with their values.
func TestUnitCmsEventRulesReadCompletePattern(t *testing.T) {
	client, _ := cmsEventRulesFixtureServer(t, []interface{}{
		map[string]interface{}{
			"Name":        "rule-complete",
			"Description": "desc",
			"EventType":   "StatusNotification",
			"GroupId":     "group-1",
			"SilenceTime": 100,
			"State":       "ENABLED",
			"EventPattern": map[string]interface{}{
				"Product":       "ecs",
				"SQLFilter":     "level = CRITICAL",
				"EventTypeList": map[string]interface{}{"EventTypeList": []interface{}{"StatusNotification", "StateChange"}},
				"LevelList":     map[string]interface{}{"LevelList": []interface{}{"CRITICAL", "WARN"}},
				"NameList":      map[string]interface{}{"NameList": []interface{}{"rule-a", "rule-b"}},
			},
			"KeywordFilter": map[string]interface{}{
				"Keywords": []interface{}{"error", "timeout"},
				"Relation": "OR",
			},
		},
	})
	d, err := readCmsEventRules(t, client, map[string]interface{}{})
	if err != nil {
		t.Fatalf("read data source: %v", err)
	}
	if got := d.Get("rules.0.description"); got != "desc" {
		t.Errorf("rules.0.description = %v, want desc", got)
	}
	if got := d.Get("rules.0.event_type"); got != "StatusNotification" {
		t.Errorf("rules.0.event_type = %v, want StatusNotification", got)
	}
	if got := d.Get("rules.0.group_id"); got != "group-1" {
		t.Errorf("rules.0.group_id = %v, want group-1", got)
	}
	if got := d.Get("rules.0.silence_time"); got != 100 {
		t.Errorf("rules.0.silence_time = %v, want 100", got)
	}
	if got := d.Get("rules.0.status"); got != "ENABLED" {
		t.Errorf("rules.0.status = %v, want ENABLED", got)
	}
	if got := d.Get("rules.0.event_pattern.0.product"); got != "ecs" {
		t.Errorf("rules.0.event_pattern.0.product = %v, want ecs", got)
	}
	if got := d.Get("rules.0.event_pattern.0.sql_filter"); got != "level = CRITICAL" {
		t.Errorf("rules.0.event_pattern.0.sql_filter = %v, want level = CRITICAL", got)
	}
	if got := strings.Join(cmsEventRulesStringList(t, d, "rules.0.event_pattern.0.event_type_list"), ","); got != "StatusNotification,StateChange" {
		t.Errorf("event_type_list = %s, want StatusNotification,StateChange", got)
	}
	if got := strings.Join(cmsEventRulesStringList(t, d, "rules.0.event_pattern.0.level_list"), ","); got != "CRITICAL,WARN" {
		t.Errorf("level_list = %s, want CRITICAL,WARN", got)
	}
	if got := strings.Join(cmsEventRulesStringList(t, d, "rules.0.event_pattern.0.name_list"), ","); got != "rule-a,rule-b" {
		t.Errorf("name_list = %s, want rule-a,rule-b", got)
	}
	keywordFilter, ok := d.Get("rules.0.event_pattern.0.keyword_filter").(*schema.Set)
	if !ok {
		t.Fatalf("keyword_filter = %#v, want a set", d.Get("rules.0.event_pattern.0.keyword_filter"))
	}
	if keywordFilter.Len() != 1 {
		t.Fatalf("keyword_filter has %d entries, want 1", keywordFilter.Len())
	}
	entry, ok := keywordFilter.List()[0].(map[string]interface{})
	if !ok {
		t.Fatalf("keyword_filter entry = %#v, want a map", keywordFilter.List()[0])
	}
	keywords, ok := entry["key_words"].([]interface{})
	if !ok || len(keywords) != 2 || fmt.Sprint(keywords[0]) != "error" || fmt.Sprint(keywords[1]) != "timeout" {
		t.Errorf("keyword_filter key_words = %#v, want [error timeout]", entry["key_words"])
	}
	if got := fmt.Sprint(entry["relation"]); got != "OR" {
		t.Errorf("keyword_filter relation = %v, want OR", got)
	}
}

// TestUnitCmsEventRulesReadRejectsMalformedResponse pins the abnormal-response
// contract: unexpected field types surface as a readable diagnostic error
// instead of panicking or silently dropping the rule.
func TestUnitCmsEventRulesReadRejectsMalformedResponse(t *testing.T) {
	tests := []struct {
		name       string
		eventRules interface{}
		wantError  string
	}{
		{
			name:       "event rule item is not an object",
			eventRules: []interface{}{"not-an-object"},
			wantError:  "$.EventRules.EventRule[0] has unexpected type string",
		},
		{
			name:       "event rule item is null",
			eventRules: []interface{}{nil},
			wantError:  "$.EventRules.EventRule[0] has unexpected type <nil>",
		},
		{
			name:       "event rule list is not an array",
			eventRules: map[string]interface{}{"Name": "rule-not-array"},
			wantError:  "$.EventRules.EventRule has unexpected type",
		},
		{
			name: "event pattern is not an object",
			eventRules: []interface{}{map[string]interface{}{
				"Name":         "rule-bad-pattern",
				"EventPattern": "not-an-object",
			}},
			wantError: "EventPattern has unexpected type",
		},
		{
			name: "event type list wrapper is not an object",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-event-type-list",
				"EventPattern": map[string]interface{}{
					"Product":       "ecs",
					"EventTypeList": []interface{}{"StatusNotification"},
				},
			}},
			wantError: "EventPattern.EventTypeList has unexpected type",
		},
		{
			name: "level list inner value is not a list",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-level-list-value",
				"EventPattern": map[string]interface{}{
					"Product":   "ecs",
					"LevelList": map[string]interface{}{"LevelList": 3},
				},
			}},
			wantError: "EventPattern.LevelList.LevelList has unexpected type",
		},
		{
			name: "name list wrapper is not an object",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-name-list",
				"EventPattern": map[string]interface{}{
					"Product":  "ecs",
					"NameList": "not-an-object",
				},
			}},
			wantError: "EventPattern.NameList has unexpected type",
		},
		{
			name: "name list inner value is not a list",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-name-list-value",
				"EventPattern": map[string]interface{}{
					"Product":  "ecs",
					"NameList": map[string]interface{}{"NameList": "not-a-list"},
				},
			}},
			wantError: "EventPattern.NameList.NameList has unexpected type",
		},
		{
			name: "event type list element is null",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-event-type-element-null",
				"EventPattern": map[string]interface{}{
					"Product":       "ecs",
					"EventTypeList": map[string]interface{}{"EventTypeList": []interface{}{nil}},
				},
			}},
			wantError: "EventPattern.EventTypeList.EventTypeList[0] has unexpected type <nil>",
		},
		{
			name: "event type list element is not a string",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-event-type-element",
				"EventPattern": map[string]interface{}{
					"Product":       "ecs",
					"EventTypeList": map[string]interface{}{"EventTypeList": []interface{}{"StatusNotification", true}},
				},
			}},
			wantError: "EventPattern.EventTypeList.EventTypeList[1] has unexpected type bool",
		},
		{
			name: "level list element is null",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-level-element-null",
				"EventPattern": map[string]interface{}{
					"Product":   "ecs",
					"LevelList": map[string]interface{}{"LevelList": []interface{}{nil}},
				},
			}},
			wantError: "EventPattern.LevelList.LevelList[0] has unexpected type <nil>",
		},
		{
			name: "level list element is not a string",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-level-element",
				"EventPattern": map[string]interface{}{
					"Product":   "ecs",
					"LevelList": map[string]interface{}{"LevelList": []interface{}{"CRITICAL", map[string]interface{}{}}},
				},
			}},
			wantError: "EventPattern.LevelList.LevelList[1] has unexpected type map[string]interface {}",
		},
		{
			name: "name list element is null",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-name-element-null",
				"EventPattern": map[string]interface{}{
					"Product":  "ecs",
					"NameList": map[string]interface{}{"NameList": []interface{}{nil}},
				},
			}},
			wantError: "EventPattern.NameList.NameList[0] has unexpected type <nil>",
		},
		{
			name: "name list element is not a string",
			eventRules: []interface{}{map[string]interface{}{
				"Name": "rule-bad-name-element",
				"EventPattern": map[string]interface{}{
					"Product":  "ecs",
					"NameList": map[string]interface{}{"NameList": []interface{}{"rule-a", false}},
				},
			}},
			wantError: "EventPattern.NameList.NameList[1] has unexpected type bool",
		},
		{
			name: "keyword filter is not an object",
			eventRules: []interface{}{map[string]interface{}{
				"Name":          "rule-bad-keyword-filter",
				"EventPattern":  map[string]interface{}{"Product": "ecs"},
				"KeywordFilter": "not-an-object",
			}},
			wantError: "KeywordFilter has unexpected type",
		},
		{
			name: "keyword filter keywords is not a list",
			eventRules: []interface{}{map[string]interface{}{
				"Name":         "rule-bad-keyword-list",
				"EventPattern": map[string]interface{}{"Product": "ecs"},
				"KeywordFilter": map[string]interface{}{
					"Keywords": "not-a-list",
					"Relation": "OR",
				},
			}},
			wantError: "KeywordFilter.Keywords has unexpected type",
		},
		{
			name: "keyword filter keywords element is not a string",
			eventRules: []interface{}{map[string]interface{}{
				"Name":         "rule-bad-keyword-element",
				"EventPattern": map[string]interface{}{"Product": "ecs"},
				"KeywordFilter": map[string]interface{}{
					"Keywords": []interface{}{"error", 3},
					"Relation": "OR",
				},
			}},
			wantError: "KeywordFilter.Keywords[1] has unexpected type",
		},
		{
			name: "keyword filter relation is not a string",
			eventRules: []interface{}{map[string]interface{}{
				"Name":         "rule-bad-keyword-relation",
				"EventPattern": map[string]interface{}{"Product": "ecs"},
				"KeywordFilter": map[string]interface{}{
					"Keywords": []interface{}{"error"},
					"Relation": 5,
				},
			}},
			wantError: "KeywordFilter.Relation has unexpected type",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := cmsEventRulesFixtureServer(t, tt.eventRules)
			_, err := readCmsEventRules(t, client, map[string]interface{}{})
			if err == nil {
				t.Fatalf("reading a malformed response succeeded, want a diagnostic error")
			}
			if !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.wantError)
			}
		})
	}
}

// TestUnitCmsEventRulesReadNullEventPatternIsAbsent pins that a null
// EventPattern is treated as an absent optional field, matching KeywordFilter
// null handling, instead of failing the whole read.
func TestUnitCmsEventRulesReadNullEventPatternIsAbsent(t *testing.T) {
	client, _ := cmsEventRulesFixtureServer(t, []interface{}{
		map[string]interface{}{
			"Name":         "rule-null-pattern",
			"State":        "ENABLED",
			"EventPattern": nil,
		},
	})
	d, err := readCmsEventRules(t, client, map[string]interface{}{})
	if err != nil {
		t.Fatalf("read data source: %v", err)
	}
	if ids := cmsEventRulesStringList(t, d, "ids"); len(ids) != 1 || ids[0] != "rule-null-pattern" {
		t.Fatalf("ids = %v, want [rule-null-pattern]", ids)
	}
	patterns, ok := d.Get("rules.0.event_pattern").([]interface{})
	if !ok || len(patterns) != 0 {
		t.Fatalf("rules.0.event_pattern = %#v, want an empty list", d.Get("rules.0.event_pattern"))
	}
}

// TestUnitCmsEventRulesReadKeywordFilterInEventPattern covers the documented
// KeywordFilter placement inside EventPattern and the wrapped Keywords list.
func TestUnitCmsEventRulesReadKeywordFilterInEventPattern(t *testing.T) {
	client, _ := cmsEventRulesFixtureServer(t, []interface{}{
		map[string]interface{}{
			"Name":  "rule-event-pattern-keyword-filter",
			"State": "ENABLED",
			"EventPattern": map[string]interface{}{
				"Product": "ecs",
				"KeywordFilter": map[string]interface{}{
					"Keywords": map[string]interface{}{
						"Keywords": []interface{}{"error", "timeout"},
					},
					"Relation": "OR",
				},
			},
		},
	})
	d, err := readCmsEventRules(t, client, map[string]interface{}{})
	if err != nil {
		t.Fatalf("read data source: %v", err)
	}
	keywordFilter, ok := d.Get("rules.0.event_pattern.0.keyword_filter").(*schema.Set)
	if !ok {
		t.Fatalf("keyword_filter = %#v, want a set", d.Get("rules.0.event_pattern.0.keyword_filter"))
	}
	if keywordFilter.Len() != 1 {
		t.Fatalf("keyword_filter has %d entries, want 1", keywordFilter.Len())
	}
	entry, ok := keywordFilter.List()[0].(map[string]interface{})
	if !ok {
		t.Fatalf("keyword_filter entry = %#v, want a map", keywordFilter.List()[0])
	}
	keywords, ok := entry["key_words"].([]interface{})
	if !ok || len(keywords) != 2 || fmt.Sprint(keywords[0]) != "error" || fmt.Sprint(keywords[1]) != "timeout" {
		t.Errorf("keyword_filter key_words = %#v, want [error timeout]", entry["key_words"])
	}
	if got := fmt.Sprint(entry["relation"]); got != "OR" {
		t.Errorf("keyword_filter relation = %v, want OR", got)
	}
}

// TestUnitCmsEventRulesReadEmptyKeywordFilterIsIgnored pins the empty
// KeywordFilter shape observed on live responses: an object without keywords
// must not produce an empty set element (which makes SDKv2 d.Set panic).
func TestUnitCmsEventRulesReadEmptyKeywordFilterIsIgnored(t *testing.T) {
	client, _ := cmsEventRulesFixtureServer(t, []interface{}{
		map[string]interface{}{
			"Name":  "rule-empty-keyword-filter",
			"State": "ENABLED",
			"EventPattern": map[string]interface{}{
				"Product": "ecs",
				"KeywordFilter": map[string]interface{}{
					"Keywords": map[string]interface{}{"Keywords": []interface{}{}},
					"Relation": "",
				},
			},
		},
	})
	d, err := readCmsEventRules(t, client, map[string]interface{}{})
	if err != nil {
		t.Fatalf("read data source: %v", err)
	}
	if ids := cmsEventRulesStringList(t, d, "ids"); len(ids) != 1 || ids[0] != "rule-empty-keyword-filter" {
		t.Fatalf("ids = %v, want [rule-empty-keyword-filter]", ids)
	}
	if set, ok := d.Get("rules.0.event_pattern.0.keyword_filter").(*schema.Set); ok && set.Len() != 0 {
		t.Fatalf("keyword_filter has %d entries, want none for an empty filter", set.Len())
	}
}

// TestUnitCmsEventRulesReadStatusFilterToleratesMissingState covers the
// adjacent State assertion: the status filter must not panic when a rule omits
// State and must keep only rules whose State matches.
func TestUnitCmsEventRulesReadStatusFilterToleratesMissingState(t *testing.T) {
	client, _ := cmsEventRulesFixtureServer(t, []interface{}{
		map[string]interface{}{"Name": "rule-without-state"},
		map[string]interface{}{"Name": "rule-enabled", "State": "ENABLED"},
	})
	d, err := readCmsEventRules(t, client, map[string]interface{}{"status": "ENABLED"})
	if err != nil {
		t.Fatalf("read data source: %v", err)
	}
	if ids := cmsEventRulesStringList(t, d, "ids"); len(ids) != 1 || ids[0] != "rule-enabled" {
		t.Fatalf("ids = %v, want [rule-enabled]", ids)
	}
}

// TestUnitCmsEventRulesReadPropagatesServiceError pins the error contract: an
// API failure returns the DescribeEventRuleList diagnostic instead of an empty
// successful result.
func TestUnitCmsEventRulesReadPropagatesServiceError(t *testing.T) {
	var calls int32
	client := cmsEventRulesTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":      "InvalidParameter",
			"Message":   "bad request from unit test",
			"RequestId": "mock-request-id",
		}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	})
	_, err := readCmsEventRules(t, client, map[string]interface{}{})
	if err == nil {
		t.Fatalf("reading a failed DescribeEventRuleList response succeeded, want the service error")
	}
	if got := err.Error(); !strings.Contains(got, "alicloud_cms_event_rules") || !strings.Contains(got, "DescribeEventRuleList") {
		t.Fatalf("error %q does not identify the DescribeEventRuleList failure", got)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("DescribeEventRuleList was called %d times for a non-retryable 400, want 1", got)
	}
}
