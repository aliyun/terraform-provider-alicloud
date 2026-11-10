package expressconnectrouter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
)

// newRouteMapAssociationsPageTestClient builds a client whose ExpressConnectRouter
// endpoint is a local HTTP server, so the page helper can be exercised without
// cloud credentials.
func newRouteMapAssociationsPageTestClient(t *testing.T, handler func(action string, form url.Values) (int, interface{})) *connectivity.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		status, body := handler(r.Form.Get("Action"), r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &connectivity.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := config.Client()
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("expressconnectrouter", endpoint)
	endpoints.Store("ecr", endpoint)
	return client
}

// TestRouteMapAssociationsFetchPageForceDeletingRetry covers the ForceDeleting
// classification on the data-source list path and the NextToken type check.
func TestUnitRouteMapAssociationsFetchPageForceDeletingRetry(t *testing.T) {
	t.Run("transientRetriedThenSucceeds", func(t *testing.T) {
		var calls int32
		client := newRouteMapAssociationsPageTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Errorf("unexpected action %q", action)
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"}
			}
			if atomic.AddInt32(&calls, 1) == 1 {
				return http.StatusBadRequest, map[string]interface{}{
					"Code":      "OperationDenied.ForceDeleting",
					"Message":   "the router is being force deleted",
					"RequestId": "unit-ds-force-deleting-1",
				}
			}
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{
					map[string]interface{}{"EcrId": "ecr-1", "AssociationId": "rma-1", "RouteMapId": "rm-1", "Status": "ACTIVE"},
				},
			}
		})

		items, next, err := routeMapAssociationsFetchPage(context.Background(), client, map[string]interface{}{"EcrId": "ecr-1"})
		if err != nil {
			t.Fatalf("the page after a ForceDeleting retry returned an error: %v", err)
		}
		if len(items) != 1 {
			t.Fatalf("expected 1 item, got %d: %v", len(items), items)
		}
		if next != "" {
			t.Fatalf("expected no NextToken, got %q", next)
		}
		if got := atomic.LoadInt32(&calls); got != 2 {
			t.Fatalf("expected the transient error to be retried once (2 calls), got %d", got)
		}
	})

	t.Run("nonTransientNotRetried", func(t *testing.T) {
		var calls int32
		client := newRouteMapAssociationsPageTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Errorf("unexpected action %q", action)
			}
			atomic.AddInt32(&calls, 1)
			return http.StatusBadRequest, map[string]interface{}{
				"Code":      "InvalidParameter",
				"Message":   "the request is invalid",
				"RequestId": "unit-ds-invalid-parameter-1",
			}
		})

		if _, _, err := routeMapAssociationsFetchPage(context.Background(), client, map[string]interface{}{"EcrId": "ecr-1"}); err == nil {
			t.Fatal("a non-transient error must fail the list")
		}
		if got := atomic.LoadInt32(&calls); got != 1 {
			t.Fatalf("a non-transient error must not be retried, got %d calls", got)
		}
	})

	t.Run("nonStringNextTokenIsError", func(t *testing.T) {
		client := newRouteMapAssociationsPageTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{
					map[string]interface{}{"EcrId": "ecr-1", "AssociationId": "rma-1", "RouteMapId": "rm-1", "Status": "ACTIVE"},
				},
				"NextToken": 123,
			}
		})

		if _, _, err := routeMapAssociationsFetchPage(context.Background(), client, map[string]interface{}{"EcrId": "ecr-1"}); err == nil {
			t.Fatal("a non-string NextToken must be an error instead of a truncated page")
		}
	})
}
