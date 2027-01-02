package epg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func epgUnitClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential: %v", err)
	}
	endpoints := new(sync.Map)
	cli, err := tfclient.NewClient(&tfconfig.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	})
	if err != nil {
		t.Fatalf("build client: %v", err)
	}
	endpoints.Store("epg", strings.TrimPrefix(server.URL, "http://"))
	return cli
}

func epgUnitForm(t *testing.T, r *http.Request) {
	t.Helper()
	if r.Method != http.MethodPost {
		t.Errorf("request method = %s, want POST", r.Method)
	}
	if err := r.ParseForm(); err != nil {
		t.Errorf("parse request form: %v", err)
	}
}

func epgUnitWriteJSON(t *testing.T, w http.ResponseWriter, payload interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("encode response: %v", err)
	}
}

func epgUnitObjectValue(objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func epgUnitIndexedFieldCount(form map[string][]string, prefix, suffix string) int {
	count := 0
	for key := range form {
		if strings.HasPrefix(key, prefix) && strings.HasSuffix(key, suffix) {
			count++
		}
	}
	return count
}

func epgUnitTagKeys(form map[string][]string) []string {
	type entry struct {
		index int
		key   string
	}
	entries := make([]entry, 0)
	for name, values := range form {
		if !strings.HasPrefix(name, "Tag.") || !strings.HasSuffix(name, ".Key") {
			continue
		}
		indexText := strings.TrimSuffix(strings.TrimPrefix(name, "Tag."), ".Key")
		index := 0
		if _, err := fmt.Sscanf(indexText, "%d", &index); err != nil {
			continue
		}
		if len(values) == 0 {
			continue
		}
		entries = append(entries, entry{index: index, key: values[0]})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].index < entries[j].index })
	keys := make([]string, 0, len(entries))
	for _, item := range entries {
		keys = append(keys, item.key)
	}
	return keys
}

func TestUnitEpgListAllPagination(t *testing.T) {
	const listAction = "ListEgressProxyRuleGroups"
	newRequest := func() map[string]interface{} {
		return map[string]interface{}{
			"EgressProxyRuleGroupNames": []string{"target-name"},
			"Status":                    "Available",
		}
	}
	checkListForm := func(t *testing.T, r *http.Request) {
		t.Helper()
		epgUnitForm(t, r)
		if got := r.Form.Get("Action"); got != listAction {
			t.Errorf("Action = %q, want %q", got, listAction)
		}
		if got := r.Form.Get("Version"); got != apiVersion {
			t.Errorf("Version = %q, want %q", got, apiVersion)
		}
		if got := r.Form.Get("MaxResults"); got != fmt.Sprint(listPageSize) {
			t.Errorf("MaxResults = %q, want %d", got, listPageSize)
		}
		if got := r.Form.Get("EgressProxyRuleGroupNames.1"); got != "target-name" {
			t.Errorf("EgressProxyRuleGroupNames.1 = %q, want target-name", got)
		}
		if _, present := r.Form["EgressProxyRuleGroupNames.2"]; present {
			t.Errorf("EgressProxyRuleGroupNames.2 must not be sent: %v", r.Form["EgressProxyRuleGroupNames.2"])
		}
		if got := r.Form.Get("Status"); got != "Available" {
			t.Errorf("Status = %q, want Available", got)
		}
	}

	t.Run("later_page_hit_and_exhaustion", func(t *testing.T) {
		var requests int32
		cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			checkListForm(t, r)
			atomic.AddInt32(&requests, 1)
			switch r.Form.Get("NextToken") {
			case "":
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"NextToken":             "token-2",
					"EgressProxyRuleGroups": []interface{}{map[string]interface{}{"EgressProxyRuleGroupId": "eprg-1"}},
				})
			case "token-2":
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"NextToken":             "token-3",
					"EgressProxyRuleGroups": []interface{}{map[string]interface{}{"EgressProxyRuleGroupId": "eprg-2"}},
				})
			case "token-3":
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"EgressProxyRuleGroups": []interface{}{map[string]interface{}{"EgressProxyRuleGroupId": "eprg-3"}},
				})
			default:
				t.Errorf("unexpected NextToken %q", r.Form.Get("NextToken"))
				epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRuleGroups": []interface{}{}})
			}
		})
		items, _, err := listAll(context.Background(), cli, egressProxyRuleGroupsDataSourceTypeName, listAction, "EgressProxyRuleGroups", newRequest())
		if err != nil {
			t.Fatalf("listAll: %v", err)
		}
		var ids []string
		for _, item := range items {
			ids = append(ids, objectString(item, "EgressProxyRuleGroupId"))
		}
		if fmt.Sprint(ids) != "[eprg-1 eprg-2 eprg-3]" {
			t.Fatalf("listAll ids = %v, want [eprg-1 eprg-2 eprg-3]", ids)
		}
		if got := atomic.LoadInt32(&requests); got != 3 {
			t.Fatalf("list requests = %d, want 3", got)
		}
		t.Logf("EPG_WIRE_EVIDENCE list_all later_page_hit_and_exhaustion requests=%d ids=%v filters[EgressProxyRuleGroupNames.1=target-name,Status=Available] MaxResults=%d NextToken=token-2,token-3", requests, ids, listPageSize)
	})

	t.Run("empty_intermediate_page", func(t *testing.T) {
		var requests int32
		cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			checkListForm(t, r)
			atomic.AddInt32(&requests, 1)
			switch r.Form.Get("NextToken") {
			case "":
				epgUnitWriteJSON(t, w, map[string]interface{}{"NextToken": "token-2"})
			case "token-2":
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"EgressProxyRuleGroups": []interface{}{map[string]interface{}{"EgressProxyRuleGroupId": "eprg-empty-page"}},
				})
			default:
				t.Errorf("unexpected NextToken %q", r.Form.Get("NextToken"))
				epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRuleGroups": []interface{}{}})
			}
		})
		items, _, err := listAll(context.Background(), cli, egressProxyRuleGroupsDataSourceTypeName, listAction, "EgressProxyRuleGroups", newRequest())
		if err != nil {
			t.Fatalf("listAll: %v", err)
		}
		if len(items) != 1 || objectString(items[0], "EgressProxyRuleGroupId") != "eprg-empty-page" {
			t.Fatalf("listAll items = %v, want single eprg-empty-page after empty intermediate page", items)
		}
		if got := atomic.LoadInt32(&requests); got != 2 {
			t.Fatalf("list requests = %d, want 2", got)
		}
	})

	t.Run("repeated_token_error", func(t *testing.T) {
		var requests int32
		cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			checkListForm(t, r)
			atomic.AddInt32(&requests, 1)
			epgUnitWriteJSON(t, w, map[string]interface{}{
				"NextToken":             "same-token",
				"EgressProxyRuleGroups": []interface{}{},
			})
		})
		_, _, err := listAll(context.Background(), cli, egressProxyRuleGroupsDataSourceTypeName, listAction, "EgressProxyRuleGroups", newRequest())
		if err == nil || !strings.Contains(err.Error(), "repeated NextToken") {
			t.Fatalf("listAll error = %v, want repeated NextToken error", err)
		}
		if got := atomic.LoadInt32(&requests); got != 2 {
			t.Fatalf("list requests = %d, want 2 before repeated-token stop", got)
		}
	})

	t.Run("page_limit_error", func(t *testing.T) {
		var requests int32
		cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			epgUnitForm(t, r)
			next := atomic.AddInt32(&requests, 1)
			epgUnitWriteJSON(t, w, map[string]interface{}{
				"NextToken":             fmt.Sprintf("token-%d", next),
				"EgressProxyRuleGroups": []interface{}{},
			})
		})
		_, _, err := listAll(context.Background(), cli, egressProxyRuleGroupsDataSourceTypeName, listAction, "EgressProxyRuleGroups", newRequest())
		if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("page limit %d reached", listMaxPages)) {
			t.Fatalf("listAll error = %v, want page limit error", err)
		}
		if got := atomic.LoadInt32(&requests); got != listMaxPages {
			t.Fatalf("list requests = %d, want %d", got, listMaxPages)
		}
	})
}

func TestUnitEpgUpdateTagsBatches(t *testing.T) {
	tagsWithPrefix := func(prefix string, count int) map[string]string {
		tags := make(map[string]string, count)
		for i := 0; i < count; i++ {
			tags[fmt.Sprintf("%s-%02d", prefix, i)] = fmt.Sprintf("value-%02d", i)
		}
		return tags
	}
	changedTags := func(prefix string, count int) (map[string]string, map[string]string) {
		oldTags := make(map[string]string, count)
		newTags := make(map[string]string, count)
		for i := 0; i < count; i++ {
			key := fmt.Sprintf("%s-%02d", prefix, i)
			oldTags[key] = fmt.Sprintf("old-value-%02d", i)
			newTags[key] = fmt.Sprintf("new-value-%02d", i)
		}
		return oldTags, newTags
	}
	change1Old, change1New := changedTags("shared", 1)
	change20Old, change20New := changedTags("shared", 20)
	change21Old, change21New := changedTags("shared", 21)
	cases := []struct {
		name      string
		oldTags   map[string]string
		newTags   map[string]string
		wantTag   []int
		wantUntag []int
	}{
		{
			name:    "add_20",
			newTags: tagsWithPrefix("new", 20),
			wantTag: []int{20},
		},
		{
			name:    "add_21",
			newTags: tagsWithPrefix("new", 21),
			wantTag: []int{20, 1},
		},
		{
			name:      "remove_20",
			oldTags:   tagsWithPrefix("old", 20),
			wantUntag: []int{20},
		},
		{
			name:      "remove_21",
			oldTags:   tagsWithPrefix("old", 21),
			wantUntag: []int{20, 1},
		},
		{
			name:      "add_and_remove_21_each",
			oldTags:   tagsWithPrefix("old", 21),
			newTags:   tagsWithPrefix("new", 21),
			wantTag:   []int{20, 1},
			wantUntag: []int{20, 1},
		},
		{
			name:    "change_single_key",
			oldTags: change1Old,
			newTags: change1New,
			wantTag: []int{1},
		},
		{
			name:    "change_20",
			oldTags: change20Old,
			newTags: change20New,
			wantTag: []int{20},
		},
		{
			name:    "change_21",
			oldTags: change21Old,
			newTags: change21New,
			wantTag: []int{20, 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectedAdded := make(map[string]string)
			for key, value := range tc.newTags {
				if oldValue, ok := tc.oldTags[key]; !ok || oldValue != value {
					expectedAdded[key] = value
				}
			}
			var (
				mu        sync.Mutex
				tagCounts []int
				tagKeys   []string
				untagKeys []string
				requests  int32
			)
			const id = "eprg-unit-tags"
			cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				epgUnitForm(t, r)
				atomic.AddInt32(&requests, 1)
				if got := r.Form.Get("ResourceType"); got != ruleGroupResourceType {
					t.Errorf("ResourceType = %q, want %q", got, ruleGroupResourceType)
				}
				if got := r.Form.Get("ResourceId.1"); got != id {
					t.Errorf("ResourceId.1 = %q, want %q", got, id)
				}
				if got := r.Form.Get("ClientToken"); got == "" {
					t.Errorf("ClientToken must be sent")
				}
				switch r.Form.Get("Action") {
				case "TagResources":
					keys := epgUnitTagKeys(r.Form)
					if len(keys) > tagBatchSize {
						t.Errorf("TagResources batch = %d, want at most %d", len(keys), tagBatchSize)
					}
					if len(keys) == 0 {
						t.Errorf("TagResources batch is empty")
					}
					for i, key := range keys {
						if got := r.Form.Get(fmt.Sprintf("Tag.%d.Key", i+1)); got != key {
							t.Errorf("Tag.%d.Key = %q, want %q", i+1, got, key)
						}
						wantValue, ok := expectedAdded[key]
						if !ok {
							t.Errorf("TagResources sent unexpected key %q", key)
						} else if got := r.Form.Get(fmt.Sprintf("Tag.%d.Value", i+1)); got != wantValue {
							t.Errorf("Tag.%d.Value for %q = %q, want %q", i+1, key, got, wantValue)
						}
					}
					mu.Lock()
					tagCounts = append(tagCounts, len(keys))
					tagKeys = append(tagKeys, keys...)
					mu.Unlock()
				case "UntagResources":
					count := epgUnitIndexedFieldCount(r.Form, "TagKey.", "")
					if count == 0 {
						t.Errorf("UntagResources batch is empty")
					}
					if count > tagBatchSize {
						t.Errorf("UntagResources batch = %d, want at most %d", count, tagBatchSize)
					}
					mu.Lock()
					for i := 1; i <= count; i++ {
						untagKeys = append(untagKeys, r.Form.Get(fmt.Sprintf("TagKey.%d", i)))
					}
					mu.Unlock()
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
				}
				epgUnitWriteJSON(t, w, map[string]interface{}{"RequestId": "unit-tags"})
			})
			if err := updateTags(context.Background(), cli, egressProxyRuleGroupTypeName, ruleGroupResourceType, id, tc.oldTags, tc.newTags); err != nil {
				t.Fatalf("updateTags: %v", err)
			}
			mu.Lock()
			gotTag := append([]int(nil), tagCounts...)
			gotTagKeys := append([]string(nil), tagKeys...)
			gotUntagKeys := append([]string(nil), untagKeys...)
			mu.Unlock()
			if fmt.Sprint(gotTag) != fmt.Sprint(tc.wantTag) {
				t.Fatalf("TagResources batch sizes = %v, want %v", gotTag, tc.wantTag)
			}
			sortedTagKeys := append([]string(nil), gotTagKeys...)
			sort.Strings(sortedTagKeys)
			wantAddedKeys := make([]string, 0, len(expectedAdded))
			for key := range expectedAdded {
				wantAddedKeys = append(wantAddedKeys, key)
			}
			sort.Strings(wantAddedKeys)
			if fmt.Sprint(sortedTagKeys) != fmt.Sprint(wantAddedKeys) {
				t.Fatalf("TagResources keys = %v, want %v", sortedTagKeys, wantAddedKeys)
			}
			if len(tc.wantUntag) > 0 {
				if len(gotUntagKeys) != sumInts(tc.wantUntag) {
					t.Fatalf("UntagResources removed keys = %d, want %d", len(gotUntagKeys), sumInts(tc.wantUntag))
				}
				wantRemoved := make([]string, 0, len(tc.oldTags))
				for key := range tc.oldTags {
					wantRemoved = append(wantRemoved, key)
				}
				sort.Strings(wantRemoved)
				if fmt.Sprint(gotUntagKeys) != fmt.Sprint(wantRemoved) {
					t.Fatalf("UntagResources keys = %v, want sorted %v", gotUntagKeys, wantRemoved)
				}
			} else if len(gotUntagKeys) != 0 {
				t.Fatalf("UntagResources keys = %v, want none", gotUntagKeys)
			}
			expectedRequests := len(tc.wantTag) + len(tc.wantUntag)
			if got := atomic.LoadInt32(&requests); int(got) != expectedRequests {
				t.Fatalf("requests = %d, want %d", got, expectedRequests)
			}
			t.Logf("EPG_WIRE_EVIDENCE update_tags %s tagBatches=%v untagKeys=%v ResourceType=%s ResourceId.1=%s", tc.name, gotTag, gotUntagKeys, ruleGroupResourceType, id)
		})
	}
}

func sumInts(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

func TestUnitEpgSharedNotFoundSurvivesEarlierUnknown(t *testing.T) {
	originalRetry := retryWithPolicy
	originalRPC := rpcPostWithContext
	t.Cleanup(func() { retryWithPolicy = originalRetry; rpcPostWithContext = originalRPC })
	retryWithPolicy = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		if _, err := call(); err == nil {
			t.Fatal("the first read attempt must return the retryable 5xx")
		}
		return call()
	}
	calls := 0
	rpcPostWithContext = func(_ context.Context, _ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return nil, &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("temporary server error"), StatusCode: tea.Int(500)}
		}
		return nil, &tea.SDKError{Code: tea.String("ResourceNotFound.EgressProxyConfiguration"), Message: tea.String("not found"), StatusCode: tea.Int(404)}
	}
	_, err := describeEgressProxyConfiguration(context.Background(), nil, "alicloud_epg_egress_proxy_configuration", "epc-unit-not-found")
	if err == nil || !errs.IsProviderNotFound(err) {
		t.Fatalf("typed NotFound must survive an earlier ambiguous attempt: %v", err)
	}
	if calls != 2 {
		t.Fatalf("read calls = %d, want two", calls)
	}
}

func TestUnitEpgListAllTotalCountGuard(t *testing.T) {
	const listAction = "ListEgressProxyRuleGroups"
	response := func(totalCount int) map[string]interface{} {
		return map[string]interface{}{
			"TotalCount":            totalCount,
			"EgressProxyRuleGroups": []interface{}{map[string]interface{}{"EgressProxyRuleGroupId": "eprg-1"}},
		}
	}
	t.Run("total_count_mismatch_warns_without_failing", func(t *testing.T) {
		cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			epgUnitForm(t, r)
			epgUnitWriteJSON(t, w, response(3))
		})
		items, warning, err := listAll(context.Background(), cli, egressProxyRuleGroupsDataSourceTypeName, listAction, "EgressProxyRuleGroups", map[string]interface{}{})
		if err != nil {
			t.Fatalf("listAll must not fail on TotalCount drift: %v", err)
		}
		if len(items) != 1 {
			t.Fatalf("listAll items = %d, want the delivered item", len(items))
		}
		if !strings.Contains(warning, "TotalCount is 3") || !strings.Contains(warning, "may be incomplete") {
			t.Fatalf("listAll warning = %q, want a non-fatal completeness notice", warning)
		}
	})
	t.Run("total_count_match_has_no_warning", func(t *testing.T) {
		cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			epgUnitForm(t, r)
			epgUnitWriteJSON(t, w, response(1))
		})
		items, warning, err := listAll(context.Background(), cli, egressProxyRuleGroupsDataSourceTypeName, listAction, "EgressProxyRuleGroups", map[string]interface{}{})
		if err != nil {
			t.Fatalf("listAll: %v", err)
		}
		if len(items) != 1 {
			t.Fatalf("listAll items = %d, want 1", len(items))
		}
		if warning != "" {
			t.Fatalf("listAll warning = %q, want none when TotalCount matches", warning)
		}
	})
}

func TestUnitEpgGatewayCreateReplayKeepsPriorUnknownState(t *testing.T) {
	cases := []struct {
		name   string
		second error
	}{
		{
			name:   "rejected response after unknown outcome",
			second: fmt.Errorf("%w: status 400: undecodable response", tfclient.ErrRpcRejectedResponse),
		},
		{
			name:   "not sent after unknown outcome",
			second: fmt.Errorf("%w: %v", tfclient.ErrRpcRequestNotSent, context.Canceled),
		},
		{
			name:   "explicit quota rejection after unknown outcome",
			second: &tea.SDKError{Code: tea.String("QuotaExceeded.GatewayNum"), Message: tea.String("code: 400, quota exceeded"), StatusCode: tea.Int(400)},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			originalRPC := rpcPostWithContext
			t.Cleanup(func() { rpcPostWithContext = originalRPC })
			calls := 0
			rpcPostWithContext = func(_ context.Context, _ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				calls++
				if calls == 1 {
					return nil, &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("temporary server error"), StatusCode: tea.Int(500)}
				}
				return nil, tt.second
			}
			_, _, err := egressProxyGatewayCreateWithReplay(context.Background(), nil, map[string]interface{}{"ClientToken": "token-unit"})
			if err == nil || !epgCreateErrorIs(err, errRequestOutcomeUnknown) {
				t.Fatalf("error = %v, want an unknown-outcome error after a prior unknown attempt", err)
			}
			if calls != 2 {
				t.Fatalf("CreateEgressProxyGateway calls = %d, want 2", calls)
			}
		})
	}
}

func TestUnitEpgGatewayCreateReplayNotSentBeforeAnyAttemptStaysDefinitive(t *testing.T) {
	originalRPC := rpcPostWithContext
	t.Cleanup(func() { rpcPostWithContext = originalRPC })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	rpcPostWithContext = func(_ context.Context, _ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		calls++
		cancel()
		return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled)
	}
	_, _, err := egressProxyGatewayCreateWithReplay(ctx, nil, map[string]interface{}{"ClientToken": "token-unit"})
	if err == nil || !epgCreateErrorIs(err, tfclient.ErrRpcRequestNotSent) {
		t.Fatalf("error = %v, want the definitive not-sent error", err)
	}
	if epgCreateOutcomeUnknown(err) {
		t.Fatalf("error %v must not be classified as an unknown outcome when no request was sent", err)
	}
	if calls != 1 {
		t.Fatalf("CreateEgressProxyGateway calls = %d, want 1", calls)
	}
}

func TestUnitEpgGatewayCreateReplayStartWindowAfterUnknownStaysAmbiguous(t *testing.T) {
	originalRetry := retryWithPolicy
	originalRPC := rpcPostWithContext
	t.Cleanup(func() { retryWithPolicy = originalRetry; rpcPostWithContext = originalRPC })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	retryWithPolicy = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		if _, err := call(); err == nil {
			t.Fatal("the first attempt must fail")
		}
		cancel()
		return call()
	}
	calls := 0
	rpcPostWithContext = func(_ context.Context, _ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		calls++
		return nil, &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("temporary server error"), StatusCode: tea.Int(500)}
	}
	_, _, err := egressProxyGatewayCreateWithReplay(ctx, nil, map[string]interface{}{"ClientToken": "token-unit"})
	if err == nil || !epgCreateErrorIs(err, errRequestOutcomeUnknown) {
		t.Fatalf("error = %v, want an unknown-outcome error when the context ends before the replay starts", err)
	}
	if calls != 1 {
		t.Fatalf("CreateEgressProxyGateway calls = %d, want 1 (the second start must not send a request)", calls)
	}
}

func TestUnitEpgRPCPostPreCancelIsNotSent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	response, err := rpcPost(ctx, nil, egressProxyConfigurationRuleGroupAttachmentTypeName, "AttachEgressProxyRuleGroupsToConfiguration", map[string]interface{}{}, true)
	if response != nil {
		t.Fatalf("response = %v, want nil", response)
	}
	cause := err
	for {
		complex, ok := cause.(*errs.ComplexError)
		if !ok || complex.Cause == nil {
			break
		}
		cause = complex.Cause
	}
	if !errors.Is(cause, tfclient.ErrRpcRequestNotSent) || !errors.Is(cause, context.Canceled) {
		t.Fatalf("error = %v, want ErrRpcRequestNotSent wrapping context.Canceled", err)
	}
	if tfclient.RpcWriteOutcomeUnknown(ctx, err) {
		t.Fatalf("pre-send cancellation must not be classified as an unknown write: %v", err)
	}
}
