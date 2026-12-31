package polardb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
)

func polarDBLocalClient(t *testing.T, handler http.Handler, maxRetryTimeout ...int) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build dummy credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	maxRetryTimeoutSeconds := 0
	if len(maxRetryTimeout) != 0 {
		maxRetryTimeoutSeconds = maxRetryTimeout[0]
	}
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		MaxRetryTimeout: maxRetryTimeoutSeconds,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatalf("build client: %s", err)
	}
	endpoints.Store("polardb", endpoint)
	return client
}

func TestUnitPolarDBGlobalDatabaseNetworksRetryClassBudgets(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		statusCode int
		code       string
		wantCalls  int
	}{
		{name: "generic server error", statusCode: http.StatusInternalServerError, code: "InternalError", wantCalls: 3},
		{name: "transient infrastructure error", statusCode: http.StatusServiceUnavailable, code: "ServiceUnavailable", wantCalls: 4},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			calls := 0
			client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				calls++
				if calls > testCase.wantCalls {
					if err := json.NewEncoder(w).Encode(map[string]interface{}{
						"GDNId":     "gdn-unit",
						"Labels":    map[string]interface{}{"GDNVersion": "1.0"},
						"RequestId": "test-request-id",
					}); err != nil {
						t.Errorf("write success response: %v", err)
					}
					return
				}
				w.WriteHeader(testCase.statusCode)
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"Code":      testCase.code,
					"Message":   "injected retryable failure",
					"RequestId": "test-request-id",
				}); err != nil {
					t.Errorf("write failure response: %v", err)
				}
			}))
			service := Service{client}
			_, err := service.DescribePolarDBGlobalDatabaseNetworkWithTimeout(context.Background(), "gdn-unit", 90*time.Second)
			if err == nil {
				t.Fatalf("expected the class retry budget to be exhausted, got success after %d calls", calls)
			}
			if calls != testCase.wantCalls {
				t.Fatalf("request calls = %d, want initial call plus bounded retries = %d", calls, testCase.wantCalls)
			}
		})
	}
}

func TestUnitPolarDBGlobalDatabaseNetworksLockTimeoutRetries(t *testing.T) {
	calls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":      "LockTimeout",
				"Message":   "injected lock timeout",
				"RequestId": "test-request-id",
			}); err != nil {
				t.Errorf("write lock timeout response: %v", err)
			}
			return
		}
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"GDNId":     "gdn-unit",
			"Labels":    map[string]interface{}{"GDNVersion": "1.0"},
			"RequestId": "test-request-id",
		}); err != nil {
			t.Errorf("write success response: %v", err)
		}
	}))
	service := Service{client}
	response, err := service.DescribePolarDBGlobalDatabaseNetworkWithTimeout(context.Background(), "gdn-unit", 10*time.Second)
	if err != nil {
		t.Fatalf("expected LockTimeout to use the explicit retry class, got %v", err)
	}
	if calls != 2 || response["GDNId"] != "gdn-unit" {
		t.Fatalf("expected one LockTimeout retry followed by success, got calls=%d response=%#v", calls, response)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworksContextCancellation(t *testing.T) {
	requestStarted := make(chan struct{})
	requestCancelled := make(chan struct{})
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		close(requestStarted)
		select {
		case <-r.Context().Done():
			close(requestCancelled)
		case <-time.After(2 * time.Second):
		}
	}))
	service := Service{client}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-requestStarted
		cancel()
	}()
	_, err := service.DescribePolarDBGlobalDatabaseNetworkWithTimeout(ctx, "gdn-unit", 30*time.Second)
	if err == nil || !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Fatalf("expected cancellation error, got %v", err)
	}
	select {
	case <-requestStarted:
	case <-time.After(time.Second):
		t.Fatal("expected the detail request to start")
	}
	select {
	case <-requestCancelled:
	case <-time.After(time.Second):
		t.Fatal("expected cancellation to reach the in-flight HTTP request")
	}
}
