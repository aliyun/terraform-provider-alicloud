package polardb

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestUnitPolarDBGlobalDatabaseNetworksSharedReadTimeout(t *testing.T) {
	detailCalls := 0
	secondDetailCalled := false
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != "DescribeGlobalDatabaseNetwork" {
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
		}
		detailCalls++
		if r.Form.Get("GDNId") == "gdn-1" {
			time.Sleep(600 * time.Millisecond)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"GDNId":     "gdn-1",
				"Labels":    map[string]interface{}{"GDNVersion": "1.0"},
				"RequestId": "test-request-id",
			}); err != nil {
				t.Errorf("write first detail response: %v", err)
			}
			return
		}
		secondDetailCalled = true
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":      "Throttling",
			"Message":   "request throttled",
			"RequestId": "test-request-id",
		}); err != nil {
			t.Errorf("write second detail response: %v", err)
		}
	}))
	service := Service{client}
	objects := []map[string]interface{}{{"GDNId": "gdn-1"}, {"GDNId": "gdn-2"}}
	started := time.Now()
	networks, err := readGlobalDatabaseNetworkDetails(context.Background(), &service, objects, time.Second)
	elapsed := time.Since(started)
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("expected the shared deadline error, got %v", err)
	}
	if networks != nil {
		t.Fatalf("expected no partial result on budget exhaustion, got %#v", networks)
	}
	if !secondDetailCalled {
		t.Fatal("expected the second detail read to consume the remaining shared budget")
	}
	if elapsed < 900*time.Millisecond || elapsed > 1500*time.Millisecond {
		t.Fatalf("expected one shared one-second budget, got %s after %d detail calls", elapsed, detailCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworksListConsumesSharedReadBudget(t *testing.T) {
	listCalls := 0
	detailCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetworks":
			listCalls++
			time.Sleep(600 * time.Millisecond)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": []interface{}{map[string]interface{}{
					"GDNId":          "gdn-1",
					"GDNDescription": "shared budget regression",
					"GDNStatus":      "active",
				}},
				"RequestId": "test-request-id",
			}); err != nil {
				t.Errorf("write list response: %v", err)
			}
		case "DescribeGlobalDatabaseNetwork":
			detailCalls++
			w.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":      "Throttling",
				"Message":   "consume the remaining detail budget",
				"RequestId": "test-request-id",
			}); err != nil {
				t.Errorf("write detail response: %v", err)
			}
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
		}
	}))

	resource := DataSourceGlobalDatabaseNetworks()
	if resource.Timeouts == nil {
		resource.Timeouts = &schema.ResourceTimeout{}
	}
	readTimeout := time.Second
	resource.Timeouts.Read = &readTimeout
	d := resource.Data(&terraform.InstanceState{Attributes: map[string]string{}})
	started := time.Now()
	err := dataSourceGlobalDatabaseNetworksRead(d, client)
	elapsed := time.Since(started)
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("expected the shared deadline error, got %v", err)
	}
	if listCalls != 1 || detailCalls == 0 {
		t.Fatalf("expected one list call and detail retries within the remaining budget, got list=%d detail=%d", listCalls, detailCalls)
	}
	if elapsed < 900*time.Millisecond || elapsed > 1500*time.Millisecond {
		t.Fatalf("expected the 600ms list call plus only the remaining detail budget, got total %s", elapsed)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworksDetailFailureReturnsError(t *testing.T) {
	for _, code := range []string{"GDN.InternalError", "NoPermission"} {
		t.Run(code, func(t *testing.T) {
			client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				if r.Form.Get("GDNId") == "gdn-1" {
					if err := json.NewEncoder(w).Encode(map[string]interface{}{
						"GDNId":     "gdn-1",
						"Labels":    map[string]interface{}{"GDNVersion": "1.0"},
						"RequestId": "test-request-id",
					}); err != nil {
						t.Errorf("write first detail response: %v", err)
					}
					return
				}
				w.WriteHeader(http.StatusBadRequest)
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"Code":      code,
					"Message":   "injected detail failure",
					"RequestId": "test-request-id",
				}); err != nil {
					t.Errorf("write second detail response: %v", err)
				}
			}))
			service := Service{client}
			objects := []map[string]interface{}{{"GDNId": "gdn-1"}, {"GDNId": "gdn-2"}}
			networks, err := readGlobalDatabaseNetworkDetails(context.Background(), &service, objects, time.Second)
			if err == nil || !strings.Contains(err.Error(), code) {
				t.Fatalf("expected %s to be returned, got %v", code, err)
			}
			if networks != nil {
				t.Fatalf("expected no partial result after a non-NotFound failure, got %#v", networks)
			}
		})
	}
}

func TestUnitPolarDBGlobalDatabaseNetworksDetailNotFoundSkipsItem(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("GDNId") == "gdn-1" {
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"GDNId":     "gdn-1",
				"Labels":    map[string]interface{}{"GDNVersion": "1.0"},
				"RequestId": "test-request-id",
			}); err != nil {
				t.Errorf("write first detail response: %v", err)
			}
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":      "GDN.NotFound",
			"Message":   "injected deleted detail",
			"RequestId": "test-request-id",
		}); err != nil {
			t.Errorf("write second detail response: %v", err)
		}
	}))
	service := Service{client}
	objects := []map[string]interface{}{{"GDNId": "gdn-1"}, {"GDNId": "gdn-2"}}
	networks, err := readGlobalDatabaseNetworkDetails(context.Background(), &service, objects, time.Second)
	if err != nil {
		t.Fatalf("expected a deleted detail to be skipped, got %v", err)
	}
	if len(networks) != 1 || networks[0]["id"] != "gdn-1" {
		t.Fatalf("expected only the remaining object, got %#v", networks)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworksResourceGroupNotExposed(t *testing.T) {
	networks := DataSourceGlobalDatabaseNetworks().Schema["networks"].Elem.(*schema.Resource)
	if _, ok := networks.Schema["resource_group_id"]; ok {
		t.Fatal("data source networks schema still exposes resource_group_id")
	}
}
