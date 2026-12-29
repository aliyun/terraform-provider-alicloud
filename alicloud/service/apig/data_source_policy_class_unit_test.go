package apig

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
)

func TestUnitListAllPolicyClasses(t *testing.T) {
	t.Run("pages until empty page", func(t *testing.T) {
		pages := map[int][]interface{}{
			1: {map[string]interface{}{"classId": "pc-1"}},
			2: {},
			3: {map[string]interface{}{"classId": "pc-should-not-fetch"}},
		}
		calls := 0
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			data := map[string]interface{}{"items": pages[pageNumber]}
			if pageNumber == 2 {
				data["totalSize"] = json.Number("2")
			}
			return map[string]interface{}{"data": data}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("expected the collected policy class, got %d", len(got))
		}
		if calls != 2 {
			t.Fatalf("expected 2 fetches without paging past the empty page, got %d", calls)
		}
	})

	t.Run("deduplicates repeated class ids across pages", func(t *testing.T) {
		pages := map[int][]interface{}{
			1: {map[string]interface{}{"classId": "pc-1"}, map[string]interface{}{"classId": "pc-2"}},
			2: {map[string]interface{}{"classId": "pc-2"}, map[string]interface{}{"classId": "pc-3"}},
			3: {},
		}
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			return map[string]interface{}{"data": map[string]interface{}{"items": pages[pageNumber]}}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("expected 3 unique policy classes, got %d", len(got))
		}
		seen := make(map[string]int)
		for _, item := range got {
			seen[item["classId"].(string)]++
		}
		for _, id := range []string{"pc-1", "pc-2", "pc-3"} {
			if seen[id] != 1 {
				t.Fatalf("expected classId %q exactly once, got %d", id, seen[id])
			}
		}
	})

	t.Run("keeps paging when duplicate entries leave unique count below total size", func(t *testing.T) {
		pages := map[int][]interface{}{
			1: {map[string]interface{}{"classId": "pc-1"}, map[string]interface{}{"classId": "pc-1"}, "ignored"},
			2: {map[string]interface{}{"classId": "pc-2"}},
			3: {},
		}
		calls := 0
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"data": map[string]interface{}{
				"items":     pages[pageNumber],
				"totalSize": json.Number("2"),
			}}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("expected 2 unique policy classes, got %d", len(got))
		}
		seen := make(map[string]int)
		for _, item := range got {
			seen[item["classId"].(string)]++
		}
		for _, id := range []string{"pc-1", "pc-2"} {
			if seen[id] != 1 {
				t.Fatalf("expected classId %q exactly once, got %d", id, seen[id])
			}
		}
		if calls != 2 {
			t.Fatalf("expected 2 fetches (total size reached by unique entries), got %d", calls)
		}
	})

	t.Run("stops when total size reached", func(t *testing.T) {
		calls := 0
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"data": map[string]interface{}{
				"items":     []interface{}{map[string]interface{}{"classId": "pc-1"}, map[string]interface{}{"classId": "pc-2"}},
				"totalSize": json.Number("2"),
			}}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("expected 2 policy classes, got %d", len(got))
		}
		if calls != 1 {
			t.Fatalf("expected 1 fetch, got %d", calls)
		}
	})

	t.Run("handles total size boundaries", func(t *testing.T) {
		testCases := []struct {
			name         string
			totalSize    interface{}
			includeTotal bool
		}{
			{name: "missing total"},
			{name: "empty total", totalSize: "", includeTotal: true},
			{name: "invalid total", totalSize: "invalid", includeTotal: true},
		}
		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				calls := 0
				got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
					calls++
					data := map[string]interface{}{}
					if pageNumber == 1 {
						data["items"] = []interface{}{map[string]interface{}{"classId": "pc-1"}}
					} else {
						data["items"] = []interface{}{}
					}
					if testCase.includeTotal {
						data["totalSize"] = testCase.totalSize
					}
					return map[string]interface{}{"data": data}, nil
				})
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(got) != 1 || got[0]["classId"] != "pc-1" {
					t.Fatalf("expected the single visible item, got %#v", got)
				}
				if calls != 2 {
					t.Fatalf("expected paging to the empty second page, got %d fetches", calls)
				}
			})
		}
	})

	t.Run("stops on a real zero empty response", func(t *testing.T) {
		calls := 0
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"data": map[string]interface{}{
				"items":     []interface{}{},
				"totalSize": json.Number("0"),
			}}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected an empty result, got %#v", got)
		}
		if calls != 1 {
			t.Fatalf("expected the zero empty response to finish after one fetch, got %d", calls)
		}
	})

	t.Run("succeeds beyond one hundred pages", func(t *testing.T) {
		calls := 0
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"data": map[string]interface{}{
				"items":     []interface{}{map[string]interface{}{"classId": fmt.Sprintf("pc-%d", calls)}},
				"totalSize": json.Number("150"),
			}}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 150 {
			t.Fatalf("expected 150 unique policy classes, got %d", len(got))
		}
		if calls != 150 {
			t.Fatalf("expected 150 fetches, got %d", calls)
		}
	})

	t.Run("stops after repeated pages without progress", func(t *testing.T) {
		calls := 0
		_, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"data": map[string]interface{}{
				"items": []interface{}{map[string]interface{}{"classId": "pc-1"}},
			}}, nil
		})
		if err == nil || !strings.Contains(err.Error(), "no progress for 100 consecutive pages") {
			t.Fatalf("expected a no-progress error, got %v", err)
		}
		if calls != policyClassMaxStagnantPages+1 {
			t.Fatalf("expected %d fetches, got %d", policyClassMaxStagnantPages+1, calls)
		}
	})

	t.Run("resets the no progress counter after a new class id", func(t *testing.T) {
		calls := 0
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			items := []interface{}{map[string]interface{}{"classId": "pc-repeat"}}
			if calls == policyClassMaxStagnantPages {
				items = []interface{}{map[string]interface{}{"classId": "pc-new"}}
			} else if calls >= 2*policyClassMaxStagnantPages {
				items = []interface{}{}
			}
			return map[string]interface{}{"data": map[string]interface{}{"items": items}}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("expected the repeated and new class ids, got %d", len(got))
		}
		if calls != 2*policyClassMaxStagnantPages {
			t.Fatalf("expected progress reset before the empty page, got %d fetches", calls)
		}
	})

	t.Run("rejects missing data object", func(t *testing.T) {
		_, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			return map[string]interface{}{}, nil
		})
		if err == nil || !strings.Contains(err.Error(), "no data object") {
			t.Fatalf("expected a missing data error, got %v", err)
		}
	})

	t.Run("rejects malformed items", func(t *testing.T) {
		_, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			return map[string]interface{}{"data": map[string]interface{}{"items": "not-a-list"}}, nil
		})
		if err == nil || !strings.Contains(err.Error(), "non-array data.items") {
			t.Fatalf("expected a malformed items error, got %v", err)
		}
	})

	t.Run("treats missing items as empty", func(t *testing.T) {
		calls := 0
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			data := map[string]interface{}{"totalSize": json.Number("2")}
			if calls == 1 {
				data["items"] = []interface{}{map[string]interface{}{"classId": "pc-1"}}
			}
			return map[string]interface{}{"data": data}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("expected the collected policy class, got %d", len(got))
		}
		if calls != 2 {
			t.Fatalf("expected 2 fetches without paging past the missing items page, got %d", calls)
		}
	})

	t.Run("treats null items as empty", func(t *testing.T) {
		calls := 0
		got, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
			calls++
			data := map[string]interface{}{"totalSize": json.Number("2")}
			if calls == 1 {
				data["items"] = []interface{}{map[string]interface{}{"classId": "pc-1"}}
			} else {
				data["items"] = nil
			}
			return map[string]interface{}{"data": data}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("expected the collected policy class, got %d", len(got))
		}
		if calls != 2 {
			t.Fatalf("expected 2 fetches without paging past the null items page, got %d", calls)
		}
	})
}

func TestUnitPolicyClassListPageUsesRemainingBudget(t *testing.T) {
	requests := make(chan struct{}, 20)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- struct{}{}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"Code":"Throttling","Message":"test throttling"}`))
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	client := newPolicyClassTestClient(t, server.URL)
	deadline := time.Now().Add(3500 * time.Millisecond)
	started := time.Now()
	_, err := policyClassListPage(context.Background(), client, deadline, "/v1/policy-classes", nil)
	if err == nil {
		t.Fatal("continuous throttling must return an error after the remaining budget")
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("request budget lasted %s instead of the remaining deadline", elapsed)
	}
	firstPageRequests := len(requests)
	if firstPageRequests < 2 {
		t.Fatalf("expected a throttled request and at least one retry, got %d request", firstPageRequests)
	}
	started = time.Now()
	_, err = policyClassListPage(context.Background(), client, deadline, "/v1/policy-classes", nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second page error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("expired page budget took %s before returning", elapsed)
	}
	if len(requests) != firstPageRequests {
		t.Fatalf("expired page budget issued %d additional requests", len(requests)-firstPageRequests)
	}
}

func TestUnitPolicyClassListPageCancellation(t *testing.T) {
	started := make(chan struct{})
	requestFinished := make(chan struct{})
	requests := make(chan struct{}, 5)
	var startOnce sync.Once
	var finishOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- struct{}{}
		startOnce.Do(func() { close(started) })
		<-r.Context().Done()
		finishOnce.Do(func() { close(requestFinished) })
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	client := newPolicyClassTestClient(t, server.URL)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := policyClassListPage(ctx, client, time.Now().Add(time.Minute), "/v1/policy-classes", nil)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("the local ROA request did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled in its chain", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the ROA request did not return after cancellation")
	}
	select {
	case <-requestFinished:
	case <-time.After(3 * time.Second):
		t.Fatal("the server-side request context was not cancelled")
	}
	if len(requests) != 1 {
		t.Fatalf("cancellation triggered %d HTTP requests, want exactly one", len(requests))
	}
}

func newPolicyClassTestClient(t *testing.T, endpoint string) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("creating test credential: %v", err)
	}
	endpoints := new(sync.Map)
	host := strings.TrimPrefix(endpoint, "http://")
	t.Setenv("NO_PROXY", host)
	t.Setenv("no_proxy", host)
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientReadTimeout: 60000, ClientConnectTimeout: 60000,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("creating test client: %v", err)
	}
	endpoints.Store("apig", host)
	return client
}
