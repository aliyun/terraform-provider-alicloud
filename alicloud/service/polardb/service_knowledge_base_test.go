package polardb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
)

type knowledgeBaseServiceUnitRecorder struct {
	mu      sync.Mutex
	actions []string
}

func (r *knowledgeBaseServiceUnitRecorder) record(action string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions = append(r.actions, action)
}

func (r *knowledgeBaseServiceUnitRecorder) count(action string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, recorded := range r.actions {
		if recorded == action {
			count++
		}
	}
	return count
}

func knowledgeBaseServiceUnitClient(t *testing.T, handler func(action string, form url.Values) (int, map[string]interface{})) (*tfclient.AliyunClient, *knowledgeBaseServiceUnitRecorder) {
	t.Helper()
	recorder := &knowledgeBaseServiceUnitRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %s", err)
			return
		}
		action := r.Form.Get("Action")
		recorder.record(action)
		status, response := handler(action, r.Form)
		if status == 0 {
			status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if response != nil {
			if err := json.NewEncoder(w).Encode(response); err != nil {
				t.Errorf("encoding response: %s", err)
			}
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build dummy credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatalf("build client: %s", err)
	}
	endpoints.Store("polardb", endpoint)
	return client, recorder
}

func TestUnitPolarDBKnowledgeBaseListPages(t *testing.T) {
	pageOf := func(ids ...string) []interface{} {
		items := make([]interface{}, 0, len(ids))
		for _, id := range ids {
			items = append(items, map[string]interface{}{"KnowledgeBaseId": id})
		}
		return items
	}

	t.Run("normal multi-page covering total", func(t *testing.T) {
		client, recorder := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
			page, _ := strconv.Atoi(form.Get("PageNumber"))
			if page == 1 {
				return 200, map[string]interface{}{"Items": pageOf("pkb-1", "pkb-2"), "TotalRecordCount": 3}
			}
			return 200, map[string]interface{}{"Items": pageOf("pkb-3"), "TotalRecordCount": 3}
		})
		objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{"KnowledgeSpaceId": "pks-1"})
		if err != nil {
			t.Fatalf("normal multi-page list returned error: %v", err)
		}
		if len(objects) != 3 {
			t.Fatalf("normal multi-page list returned %d objects, want 3", len(objects))
		}
		if got := recorder.count("DescribeKnowledgeBases"); got != 2 {
			t.Fatalf("normal multi-page list sent %d requests, want 2", got)
		}
	})

	t.Run("short page without count ends the scan", func(t *testing.T) {
		client, _ := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
			page, _ := strconv.Atoi(form.Get("PageNumber"))
			if page == 1 {
				return 200, map[string]interface{}{"Items": pageOf("pkb-1", "pkb-2")}
			}
			return 200, map[string]interface{}{"Items": pageOf("pkb-3")}
		})
		objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{})
		if err != nil {
			t.Fatalf("short page list returned error: %v", err)
		}
		if len(objects) != 3 {
			t.Fatalf("short page list returned %d objects, want 3", len(objects))
		}
	})

	t.Run("empty page ends the scan", func(t *testing.T) {
		client, _ := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
			page, _ := strconv.Atoi(form.Get("PageNumber"))
			if page == 1 {
				return 200, map[string]interface{}{"Items": pageOf("pkb-1")}
			}
			return 200, map[string]interface{}{"Items": []interface{}{}}
		})
		objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{})
		if err != nil {
			t.Fatalf("empty page list returned error: %v", err)
		}
		if len(objects) != 1 {
			t.Fatalf("empty page list returned %d objects, want 1", len(objects))
		}
	})

	t.Run("missing Items ends as an empty page", func(t *testing.T) {
		client, _ := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
			return 200, map[string]interface{}{"RequestId": "unit"}
		})
		objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{})
		if err != nil {
			t.Fatalf("missing Items list returned error: %v", err)
		}
		if len(objects) != 0 {
			t.Fatalf("missing Items list returned %d objects, want 0", len(objects))
		}
	})

	t.Run("repeated page returns an error instead of partial success", func(t *testing.T) {
		client, _ := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
			return 200, map[string]interface{}{"Items": pageOf("pkb-1")}
		})
		objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{})
		if err == nil {
			t.Fatalf("repeated page list returned %d objects without error", len(objects))
		}
		if objects != nil {
			t.Fatalf("repeated page list returned a partial result: %#v", objects)
		}
		if !strings.Contains(err.Error(), "repeated") || !strings.Contains(err.Error(), "page 2") {
			t.Fatalf("repeated page error lacks page context: %v", err)
		}
	})

	t.Run("overlapping pages complete only after the unique count reaches the total", func(t *testing.T) {
		client, recorder := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
			page, _ := strconv.Atoi(form.Get("PageNumber"))
			switch page {
			case 1:
				return 200, map[string]interface{}{"Items": pageOf("pkb-1", "pkb-2"), "TotalRecordCount": 4}
			case 2:
				return 200, map[string]interface{}{"Items": pageOf("pkb-2", "pkb-3"), "TotalRecordCount": 4}
			default:
				return 200, map[string]interface{}{"Items": pageOf("pkb-4"), "TotalRecordCount": 4}
			}
		})
		objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{})
		if err != nil {
			t.Fatalf("overlapping page list returned error: %v", err)
		}
		if len(objects) != 4 {
			t.Fatalf("overlapping page list returned %d objects, want 4", len(objects))
		}
		if got := recorder.count("DescribeKnowledgeBases"); got != 3 {
			t.Fatalf("overlapping page list sent %d requests, want 3", got)
		}
	})

	t.Run("page without progress returns an error instead of partial success", func(t *testing.T) {
		client, _ := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
			page, _ := strconv.Atoi(form.Get("PageNumber"))
			if page == 1 {
				return 200, map[string]interface{}{"Items": []interface{}{map[string]interface{}{"KnowledgeBaseId": "pkb-1", "Name": "first"}}}
			}
			return 200, map[string]interface{}{"Items": []interface{}{map[string]interface{}{"KnowledgeBaseId": "pkb-1", "Name": "second"}}}
		})
		objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{})
		if err == nil {
			t.Fatalf("no-progress page list returned %d objects without error", len(objects))
		}
		if objects != nil {
			t.Fatalf("no-progress page list returned a partial result: %#v", objects)
		}
		if !strings.Contains(err.Error(), "added no new") || !strings.Contains(err.Error(), "page 2") {
			t.Fatalf("no-progress page error lacks page context: %v", err)
		}
	})

	t.Run("page cap returns an error instead of partial success", func(t *testing.T) {
		client, _ := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
			page, _ := strconv.Atoi(form.Get("PageNumber"))
			return 200, map[string]interface{}{
				"Items":            pageOf(fmt.Sprintf("pkb-%d", page)),
				"TotalRecordCount": 1001,
			}
		})
		objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{})
		if err == nil {
			t.Fatalf("page-capped list returned %d objects without error", len(objects))
		}
		if objects != nil {
			t.Fatalf("page-capped list returned a partial result: %#v", objects)
		}
		if !strings.Contains(err.Error(), "page limit") {
			t.Fatalf("page-capped error lacks page-limit context: %v", err)
		}
	})

	t.Run("abnormal Items shape returns an error", func(t *testing.T) {
		for _, response := range []map[string]interface{}{
			{"Items": map[string]interface{}{"KnowledgeBase": []interface{}{}}},
			{"Items": "unexpected"},
			{"Items": []interface{}{"pkb-1"}},
		} {
			client, _ := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
				return 200, response
			})
			if _, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{}); err == nil {
				t.Fatalf("abnormal Items shape must return an error: %#v", response)
			}
		}
	})

	for _, tc := range []struct {
		name string
		item map[string]interface{}
	}{
		{name: "missing ID", item: map[string]interface{}{"Name": "missing"}},
		{name: "empty ID", item: map[string]interface{}{"KnowledgeBaseId": ""}},
		{name: "whitespace ID", item: map[string]interface{}{"KnowledgeBaseId": " \t "}},
	} {
		t.Run(tc.name+" returns an error before the valid count reaches the total", func(t *testing.T) {
			client, recorder := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
				return 200, map[string]interface{}{
					"Items":            append(pageOf("pkb-valid"), tc.item),
					"TotalRecordCount": 2,
				}
			})
			objects, err := polardb.NewService(client).ListKnowledgeBases(context.Background(), map[string]interface{}{})
			if err == nil {
				t.Fatalf("invalid ID returned %d objects without error", len(objects))
			}
			if objects != nil {
				t.Fatalf("invalid ID returned a partial result: %#v", objects)
			}
			if !strings.Contains(err.Error(), "page 1 item 1") || !strings.Contains(err.Error(), "KnowledgeBaseId") {
				t.Fatalf("invalid ID error lacks page and field context: %v", err)
			}
			if got := recorder.count("DescribeKnowledgeBases"); got != 1 {
				t.Fatalf("invalid ID list sent %d requests, want 1", got)
			}
		})
	}
}
