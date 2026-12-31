package ess

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

func essLifecycleHookUnitTestClient(t *testing.T, maxRetryTimeout int, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		MaxRetryTimeout: maxRetryTimeout,
	}
	c, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ess", endpoint)
	return c
}

func TestUnitEssLifecycleHookStatusModifyIsSingleLayer(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	var hits atomic.Int32
	cl := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "ModifyLifecycleHook" {
			t.Errorf("unexpected Action %q", action)
		}
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"mock failure","RequestId":"req-ess-modify"}`))
	})

	if err := modifyLifecycleHookStatus(cl, "ash-unit-test", "InActive", time.Now().Add(30*time.Second)); err == nil {
		t.Fatal("expected the mocked 500 to fail")
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("expected 2 outer write attempts with one HTTP request each, got %d requests", got)
	}
}

func TestUnitEssLifecycleHookStatusWaitIsSingleLayer(t *testing.T) {
	// Suppress outer 5xx retries so any extra HTTP request comes from the SDK layer.
	t.Setenv(helper.EnvRetryMax5xx, "0")
	var hits atomic.Int32
	cl := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeLifecycleHooks" {
			t.Errorf("unexpected Action %q", action)
		}
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"mock failure","RequestId":"req-ess-describe"}`))
	})

	if err := waitForLifecycleHookStatus(EssService{cl}, "ash-unit-test", "InActive", time.Now().Add(30*time.Second)); err == nil {
		t.Fatal("expected the mocked 500 to fail")
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("expected one HTTP request per outer read attempt, got %d requests", got)
	}
}

func TestUnitEssLifecycleHookStatusWaitHonorsProviderRetryTimeout(t *testing.T) {
	var hits atomic.Int32
	cl := essLifecycleHookUnitTestClient(t, 1, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeLifecycleHooks" {
			t.Errorf("unexpected Action %q", action)
		}
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"LifecycleHooks": map[string]interface{}{
				"LifecycleHook": []interface{}{map[string]interface{}{
					"LifecycleHookId":     "ash-unit-test",
					"LifecycleHookStatus": "Active",
				}},
			},
		})
	})

	start := time.Now()
	err := waitForLifecycleHookStatus(EssService{cl}, "ash-unit-test", "InActive", time.Now().Add(10*time.Second))
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected the pending status wait to fail")
	}
	if elapsed >= 4*time.Second {
		t.Fatalf("expected the 1s provider max_retry_timeout to bound the wait, took %s", elapsed)
	}
	if hits.Load() == 0 {
		t.Fatal("expected at least one DescribeLifecycleHooks request")
	}
}

func TestUnitEssLifecycleHookStatusModifyHonorsProviderRetryTimeout(t *testing.T) {
	var hits atomic.Int32
	cl := essLifecycleHookUnitTestClient(t, 1, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "ModifyLifecycleHook" {
			t.Errorf("unexpected Action %q", action)
		}
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Code": "Throttling", "Message": "Request was denied due to request throttling.", "RequestId": "req-ess-throttle",
		})
	})

	start := time.Now()
	err := modifyLifecycleHookStatus(cl, "ash-unit-test", "InActive", time.Now().Add(10*time.Second))
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected the throttling response to fail")
	}
	if elapsed >= 4*time.Second {
		t.Fatalf("expected the 1s provider max_retry_timeout to bound the retries, took %s", elapsed)
	}
	if hits.Load() == 0 {
		t.Fatal("expected at least one ModifyLifecycleHook request")
	}
}

func TestUnitEssLifecycleHookStatusWaitClampsOversizedProviderOverride(t *testing.T) {
	var describeHits atomic.Int32
	cl := essLifecycleHookUnitTestClient(t, 3, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeLifecycleHooks" {
			t.Errorf("unexpected Action %q", action)
		}
		describeHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"LifecycleHooks": map[string]interface{}{
				"LifecycleHook": []interface{}{map[string]interface{}{
					"LifecycleHookId":     "ash-unit-test",
					"LifecycleHookStatus": "Active",
				}},
			},
		})
	})

	start := time.Now()
	err := waitForLifecycleHookStatus(EssService{cl}, "ash-unit-test", "InActive", time.Now().Add(1*time.Second))
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected the pending status wait to fail")
	}
	if describeHits.Load() == 0 {
		t.Fatal("expected DescribeLifecycleHooks to run under the clamped 1s operation deadline")
	}
	if elapsed >= 2*time.Second {
		t.Fatalf("expected the 1s operation deadline to cap the 3s override, took %s", elapsed)
	}
}

func TestUnitEssLifecycleHookStatusNegativeProviderOverrideFallsBack(t *testing.T) {
	var modifyHits, describeHits atomic.Int32
	cl := essLifecycleHookUnitTestClient(t, -5, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ModifyLifecycleHook":
			modifyHits.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "req-ess-modify"})
		case "DescribeLifecycleHooks":
			describeHits.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"LifecycleHooks": map[string]interface{}{
					"LifecycleHook": []interface{}{map[string]interface{}{
						"LifecycleHookId":     "ash-unit-test",
						"LifecycleHookStatus": "Active",
					}},
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	start := time.Now()
	err := modifyLifecycleHookStatus(cl, "ash-unit-test", "InActive", time.Now().Add(1*time.Second))
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected the pending status wait to fail")
	}
	if modifyHits.Load() == 0 {
		t.Fatal("a negative max_retry_timeout must fall back to the remaining operation budget, not skip ModifyLifecycleHook")
	}
	if describeHits.Load() == 0 {
		t.Fatal("a negative max_retry_timeout must fall back to the remaining operation budget, not skip the status wait")
	}
	if elapsed >= 2*time.Second {
		t.Fatalf("expected the 1s operation deadline to bound the fallback, took %s", elapsed)
	}
}

func TestUnitEssLifecycleHookStatusModifyAndWaitStayUnderDeadline(t *testing.T) {
	var modifyHits, describeHits atomic.Int32
	cl := essLifecycleHookUnitTestClient(t, 3, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ModifyLifecycleHook":
			modifyHits.Add(1)
			time.Sleep(400 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "req-ess-modify"})
		case "DescribeLifecycleHooks":
			describeHits.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"LifecycleHooks": map[string]interface{}{
					"LifecycleHook": []interface{}{map[string]interface{}{
						"LifecycleHookId":     "ash-unit-test",
						"LifecycleHookStatus": "Active",
					}},
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	start := time.Now()
	err := modifyLifecycleHookStatus(cl, "ash-unit-test", "InActive", time.Now().Add(1*time.Second))
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected the pending status wait to fail")
	}
	if modifyHits.Load() == 0 {
		t.Fatal("expected ModifyLifecycleHook to run under the shared deadline")
	}
	if describeHits.Load() == 0 {
		t.Fatal("expected the status wait to run with the remaining shared deadline after Modify")
	}
	if elapsed >= 2*time.Second {
		t.Fatalf("expected Modify and wait to share the 1s operation deadline, took %s", elapsed)
	}
}

func TestUnitEssLifecycleHookDescribeWireAndIdentity(t *testing.T) {
	testCases := []struct {
		name       string
		queryId    string
		responseId []string
		notFound   bool
	}{
		{"selects_target_B_when_A_and_B_present", "ash-b", []string{"ash-a", "ash-b"}, false},
		{"absent_target_C_is_not_found_when_A_present", "ash-c", []string{"ash-a"}, true},
		{"deleted_target_B_is_not_found_when_A_remains", "ash-b", []string{"ash-a"}, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var wireHookId string
			cl := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("cannot parse the provider request: %s", err)
				}
				if action := r.Form.Get("Action"); action != "DescribeLifecycleHooks" {
					t.Errorf("unexpected Action %q", action)
				}
				wireHookId = r.Form.Get("LifecycleHookId.1")
				hooks := make([]interface{}, 0, len(tc.responseId))
				for _, id := range tc.responseId {
					hooks = append(hooks, map[string]interface{}{
						"LifecycleHookId":     id,
						"LifecycleHookName":   id + "-name",
						"LifecycleHookStatus": "Active",
					})
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"LifecycleHooks": map[string]interface{}{"LifecycleHook": hooks},
				})
			})

			hook, err := NewEssService(cl).DescribeEssLifecycleHook(tc.queryId)
			if wireHookId != tc.queryId {
				t.Errorf("expected LifecycleHookId.1 to equal %q, got %q", tc.queryId, wireHookId)
			}
			if tc.notFound {
				if err == nil || !errs.NotFoundError(err) {
					t.Fatalf("expected NotFound for %q, got err=%v hook=%v", tc.queryId, err, hook)
				}
				if hook.LifecycleHookId != "" {
					t.Fatalf("absent target must not bind another object, got %q", hook.LifecycleHookId)
				}
				return
			}
			if err != nil {
				t.Fatalf("DescribeEssLifecycleHook failed: %s", err)
			}
			if hook.LifecycleHookId != tc.queryId || hook.LifecycleHookName != tc.queryId+"-name" {
				t.Fatalf("expected exact target %q, got id=%q name=%q", tc.queryId, hook.LifecycleHookId, hook.LifecycleHookName)
			}
		})
	}
}
