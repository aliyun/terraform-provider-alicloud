package eip_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	eip "github.com/aliyun/terraform-provider-alicloud/alicloud/service/eip"
	"github.com/stretchr/testify/assert"
)

// unitTestMockClient uses fake credentials and a cached VPC endpoint so tests
// never perform endpoint discovery or depend on a real cloud account.
func unitTestMockClient(t *testing.T, endpoint string) *tfclient.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	t.Setenv("no_proxy", "127.0.0.1,localhost")
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("vpc", strings.TrimPrefix(endpoint, "http://"))
	clientConfig := &config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	meta, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	return meta
}

// Missing token matches baseline behavior; empty/non-string tokens test new guards because baseline only checked nil.
func TestUnitServiceListTagResources(t *testing.T) {
	tagPage := func(prefix string, count int) []interface{} {
		items := make([]interface{}, 0, count)
		for i := 1; i <= count; i++ {
			items = append(items, map[string]interface{}{
				"ResourceId":   "eip-mock",
				"ResourceType": "EIP",
				"TagKey":       fmt.Sprintf("%s-key-%02d", prefix, i),
				"TagValue":     fmt.Sprintf("%s-value-%02d", prefix, i),
			})
		}
		return items
	}
	snapshotRequest := func(t *testing.T, r *http.Request) map[string]interface{} {
		t.Helper()
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return nil
		}
		snapshot := make(map[string]interface{}, len(r.PostForm))
		for key, values := range r.PostForm {
			if len(values) == 1 {
				snapshot[key] = values[0]
			} else {
				snapshot[key] = values
			}
		}
		return snapshot
	}
	writeResponse := func(t *testing.T, w http.ResponseWriter, response map[string]interface{}) {
		t.Helper()
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("write response: %v", err)
		}
	}
	newTestService := func(t *testing.T, handler http.HandlerFunc) *eip.Service {
		t.Helper()
		server := httptest.NewServer(handler)
		t.Cleanup(server.Close)
		return eip.NewService(unitTestMockClient(t, server.URL))
	}

	t.Run("AccumulatesTagsAcrossPages", func(t *testing.T) {
		call := 0
		var requestBodies []map[string]interface{}
		service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
			requestBodies = append(requestBodies, snapshotRequest(t, r))
			call++
			if call == 1 {
				writeResponse(t, w, map[string]interface{}{
					"NextToken": "page-2",
					"TagResources": map[string]interface{}{
						"TagResource": tagPage("page1", 10),
					},
				})
				return
			}
			writeResponse(t, w, map[string]interface{}{
				"TagResources": map[string]interface{}{
					"TagResource": tagPage("page2", 3),
				},
			})
		})

		object, err := service.ListTagResources("eip-mock", "EIP")
		assert.Nil(t, err)
		items, ok := object.([]interface{})
		assert.True(t, ok)
		assert.Equal(t, 13, len(items))
		assert.Equal(t, 2, call)
		if assert.Equal(t, 2, len(requestBodies)) {
			assert.Equal(t, "EIP", requestBodies[0]["ResourceType"])
			assert.Equal(t, "eip-mock", requestBodies[0]["ResourceId.1"])
			assert.NotContains(t, requestBodies[0], "NextToken")
			assert.Equal(t, "page-2", requestBodies[1]["NextToken"])
		}
	})

	t.Run("DoesNotStartNextPageAfterCancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		call := 0
		service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
			call++
			cancel()
			writeResponse(t, w, map[string]interface{}{
				"NextToken": "page-2",
				"TagResources": map[string]interface{}{
					"TagResource": []interface{}{},
				},
			})
		})

		_, err := service.ListTagResourcesWithContext(ctx, "eip-mock", "EIP")
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), context.Canceled.Error())
		}
		assert.Equal(t, 1, call)
	})

	t.Run("SinglePageWithoutNextToken", func(t *testing.T) {
		call := 0
		var requestBodies []map[string]interface{}
		service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
			requestBodies = append(requestBodies, snapshotRequest(t, r))
			call++
			writeResponse(t, w, map[string]interface{}{
				"TagResources": map[string]interface{}{
					"TagResource": tagPage("only", 10),
				},
			})
		})

		object, err := service.ListTagResources("eip-mock", "EIP")
		assert.Nil(t, err)
		items, ok := object.([]interface{})
		assert.True(t, ok)
		assert.Equal(t, 10, len(items))
		assert.Equal(t, 1, call)
		if assert.Equal(t, 1, len(requestBodies)) {
			assert.NotContains(t, requestBodies[0], "NextToken")
		}
	})

	t.Run("TerminatesOnEmptyNextToken", func(t *testing.T) {
		call := 0
		var requestBodies []map[string]interface{}
		service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
			requestBodies = append(requestBodies, snapshotRequest(t, r))
			call++
			writeResponse(t, w, map[string]interface{}{
				"NextToken": "",
				"TagResources": map[string]interface{}{
					"TagResource": tagPage("last", 10),
				},
			})
		})

		object, err := service.ListTagResources("eip-mock", "EIP")
		assert.Nil(t, err)
		items, ok := object.([]interface{})
		assert.True(t, ok)
		assert.Equal(t, 10, len(items))
		assert.Equal(t, 1, call)
		if assert.Equal(t, 1, len(requestBodies)) {
			assert.NotContains(t, requestBodies[0], "NextToken")
		}
	})

	t.Run("TerminatesOnNonStringNextToken", func(t *testing.T) {
		call := 0
		var requestBodies []map[string]interface{}
		service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
			requestBodies = append(requestBodies, snapshotRequest(t, r))
			call++
			writeResponse(t, w, map[string]interface{}{
				"NextToken": 12345,
				"TagResources": map[string]interface{}{
					"TagResource": tagPage("weird", 10),
				},
			})
		})

		object, err := service.ListTagResources("eip-mock", "EIP")
		assert.Nil(t, err)
		items, ok := object.([]interface{})
		assert.True(t, ok)
		assert.Equal(t, 10, len(items))
		assert.Equal(t, 1, call)
		if assert.Equal(t, 1, len(requestBodies)) {
			assert.NotContains(t, requestBodies[0], "NextToken")
		}
	})

	for _, tc := range []struct {
		name            string
		newContext      func() (context.Context, context.CancelFunc)
		cancelOnRequest bool
		wantError       string
	}{
		{
			name: "CancellationStopsInFlightRequest",
			newContext: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
			cancelOnRequest: true,
			wantError:       context.Canceled.Error(),
		},
		{
			name: "DeadlineStopsInFlightRequest",
			newContext: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 250*time.Millisecond)
			},
			wantError: context.DeadlineExceeded.Error(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			started := make(chan struct{}, 1)
			finished := make(chan struct{}, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				started <- struct{}{}
				if err := r.ParseForm(); err != nil && r.Context().Err() == nil {
					t.Errorf("parse in-flight request: %v", err)
				}
				<-r.Context().Done()
				finished <- struct{}{}
			}))
			t.Cleanup(func() {
				server.CloseClientConnections()
				server.Close()
			})
			service := eip.NewService(unitTestMockClient(t, server.URL))
			ctx, cancel := tc.newContext()
			defer cancel()
			result := make(chan error, 1)
			go func() {
				_, err := service.ListTagResourcesWithContext(ctx, "eip-mock", "EIP")
				result <- err
			}()

			select {
			case <-started:
			case <-time.After(5 * time.Second):
				t.Fatal("the request never reached the server")
			}
			if tc.cancelOnRequest {
				cancel()
			}
			select {
			case err := <-result:
				if assert.Error(t, err) {
					assert.Contains(t, err.Error(), tc.wantError)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("the service call did not honor the operation context")
			}
			select {
			case <-finished:
			case <-time.After(5 * time.Second):
				t.Fatal("the in-flight HTTP request did not stop")
			}
			assert.Equal(t, int32(1), requests.Load())
		})
	}
}
