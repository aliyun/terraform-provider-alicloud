// Canonical complementary same-package unit test file for
// service_dataset_job_config.go (provider-layout.md requires a named service's
// same-package tests to stay in the single service_<purpose>_unit_test.go
// file). The datasetJobConfig httptest harness is declared once in
// resource_dataset_job_config_unit_test.go for this entity and reused here.

package paiworkspace

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
)

// TestUnitDatasetJobConfigDegradedListIsUnknown proves a 200 list response
// that omits both the array and a usable TotalCount is treated as degraded,
// not as a completed empty listing.
func TestUnitDatasetJobConfigDegradedListIsUnknown(t *testing.T) {
	cases := []struct {
		name    string
		payload map[string]interface{}
		wantErr bool
	}{
		{name: "missing array and total", payload: map[string]interface{}{"TotalCount": "3"}, wantErr: true},
		{name: "empty listing with request id", payload: map[string]interface{}{"RequestId": "req"}, wantErr: false},
		{name: "missing array and no total", payload: map[string]interface{}{}, wantErr: true},
		{name: "missing array known zero total", payload: map[string]interface{}{"TotalCount": "0"}, wantErr: false},
		{name: "empty array", payload: map[string]interface{}{"TotalCount": float64(0), "DatasetJobConfigs": []interface{}{}}, wantErr: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
				return http.StatusOK, tc.payload
			})
			gone, err := NewService(apiClient).walkDatasetJobConfigContext(context.Background(), "ws-1", "ds-1", func(map[string]interface{}) (bool, error) {
				return false, nil
			})
			if tc.wantErr && err == nil {
				t.Fatal("expected a degraded listing to return an error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gone {
				t.Fatal("parent is not gone in this scenario")
			}
		})
	}
}

// TestUnitDatasetJobConfigDeletePermissionErrorFails proves a refused delete
// is not turned into a false success while the config is still listed.
func TestUnitDatasetJobConfigDeletePermissionErrorFails(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		switch method {
		case http.MethodDelete:
			return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission."}
		case http.MethodGet:
			if path == "/api/v1/workspaces/ws-1" {
				return http.StatusOK, map[string]interface{}{"RequestId": "req", "WorkspaceId": "ws-1"}
			}
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "req",
				"TotalCount": float64(1),
				"DatasetJobConfigs": []interface{}{
					map[string]interface{}{"DatasetJobConfigId": "cfg-1", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-x"}`},
				},
			}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req"}
	})
	err := NewService(apiClient).DeleteDatasetJobConfigContext(context.Background(), "ws-1:ds-1:cfg-1")
	if err == nil {
		t.Fatal("expected a refused delete of a still-listed config to fail")
	}
}

// TestUnitDatasetJobConfigDeleteCompletesWhenListingProvesAbsence proves a
// permission-shaped delete error is settled by a complete listing that no
// longer contains the config.
func TestUnitDatasetJobConfigDeleteCompletesWhenListingProvesAbsence(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		switch method {
		case http.MethodDelete:
			return http.StatusNotFound, map[string]interface{}{"Code": "100700008", "Message": "No permission."}
		case http.MethodGet:
			if path == "/api/v1/workspaces/ws-1" {
				return http.StatusOK, map[string]interface{}{"RequestId": "req", "WorkspaceId": "ws-1"}
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req", "TotalCount": float64(0), "DatasetJobConfigs": []interface{}{}}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req"}
	})
	if err := NewService(apiClient).DeleteDatasetJobConfigContext(context.Background(), "ws-1:ds-1:cfg-1"); err != nil {
		t.Fatalf("expected the completed listing to prove deletion: %v", err)
	}
}

func TestUnitDatasetJobConfigCreateDeterministicRejectionNotAdopted(t *testing.T) {
	body := map[string]interface{}{"WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`}
	var mu sync.Mutex
	foreignAdded := false
	apiClient, recorder := datasetJobConfigUnitClient(t, func(method, path string, requestBody map[string]interface{}) (int, interface{}) {
		switch method {
		case http.MethodPost:
			mu.Lock()
			foreignAdded = true
			mu.Unlock()
			return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "bad config", "RequestId": "req-1"}
		case http.MethodGet:
			mu.Lock()
			added := foreignAdded
			mu.Unlock()
			if !added {
				return http.StatusOK, map[string]interface{}{"RequestId": "req", "TotalCount": float64(0), "DatasetJobConfigs": []interface{}{}}
			}
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "req",
				"TotalCount": float64(1),
				"DatasetJobConfigs": []interface{}{
					map[string]interface{}{"DatasetJobConfigId": "cfg-foreign", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`},
				},
			}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "req"}
	})
	if _, err := NewService(apiClient).CreateDatasetJobConfigContext(context.Background(), "ds-1", body); err == nil {
		t.Fatal("expected the Create rejection error to be returned")
	} else if !strings.Contains(err.Error(), "bad config") {
		t.Fatalf("expected the original rejection detail, got %v", err)
	} else if strings.Contains(err.Error(), "cfg-foreign") {
		t.Fatalf("deterministic rejection must not adopt another writer's config: %v", err)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 1 {
		t.Fatalf("deterministic rejection must not run recovery listings, got GETs %v", gets)
	}
}

func TestUnitDatasetJobConfigCreateUnknownOutcomeReportsNewIdsIndependently(t *testing.T) {
	body := map[string]interface{}{"WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`}
	var mu sync.Mutex
	created := false
	apiClient, recorder := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, requestBody map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			mu.Lock()
			created = true
			mu.Unlock()
			time.Sleep(300 * time.Millisecond)
			return http.StatusOK, map[string]interface{}{"DatasetJobConfigId": "cfg-created", "RequestId": "req"}
		}
		mu.Lock()
		isCreated := created
		mu.Unlock()
		if !isCreated {
			return http.StatusOK, map[string]interface{}{"RequestId": "req"}
		}
		if req.URL.Query().Get("PageNumber") != "1" {
			return http.StatusOK, map[string]interface{}{"RequestId": "req", "TotalCount": float64(0), "DatasetJobConfigs": []interface{}{}}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":  "req",
			"TotalCount": float64(1),
			"DatasetJobConfigs": []interface{}{
				map[string]interface{}{"DatasetJobConfigId": "cfg-created", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`},
			},
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := NewService(apiClient).CreateDatasetJobConfigContext(ctx, "ds-1", body)
	if err == nil {
		t.Fatal("expected the timed-out create to fail")
	}
	if !strings.Contains(err.Error(), "cfg-created") {
		t.Fatalf("expected the new config id to be reported for manual inspection, got %v", err)
	}
	if gets := recorder.requests(http.MethodGet); len(gets) < 3 {
		t.Fatalf("expected snapshot, first page and empty closing page GETs, got GETs %v", gets)
	}
}

func TestUnitDatasetJobConfigCreateUnknownOutcomeCancelsWriteWithoutUnchangedClaim(t *testing.T) {
	body := map[string]interface{}{"WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`}
	var mu sync.Mutex
	created := false
	writeCanceled := make(chan struct{})
	var cancelOnce sync.Once
	apiClient, recorder := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, requestBody map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			select {
			case <-time.After(300 * time.Millisecond):
				mu.Lock()
				created = true
				mu.Unlock()
				return http.StatusOK, map[string]interface{}{"DatasetJobConfigId": "cfg-late", "RequestId": "req"}
			case <-req.Context().Done():
				cancelOnce.Do(func() { close(writeCanceled) })
				return http.StatusRequestTimeout, map[string]interface{}{"Code": "RequestCanceled", "RequestId": "req"}
			}
		}
		mu.Lock()
		isCreated := created
		mu.Unlock()
		if !isCreated {
			return http.StatusOK, map[string]interface{}{"RequestId": "req"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":  "req",
			"TotalCount": float64(1),
			"DatasetJobConfigs": []interface{}{
				map[string]interface{}{"DatasetJobConfigId": "cfg-late", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`},
			},
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := NewService(apiClient).CreateDatasetJobConfigContext(ctx, "ds-1", body)
	if err == nil {
		t.Fatal("expected the timed-out create to fail")
	}
	if !strings.Contains(err.Error(), "create outcome is unknown") || !strings.Contains(err.Error(), "server may still complete") {
		t.Fatalf("expected an uncertain outcome without an unchanged claim, got %v", err)
	}
	if strings.Contains(err.Error(), "dataset looks unchanged") {
		t.Fatalf("an empty recovery listing must not claim the dataset is unchanged: %v", err)
	}
	select {
	case <-writeCanceled:
	case <-time.After(time.Second):
		t.Fatal("the in-flight POST was not canceled with the operation context")
	}
	if gets := recorder.requests(http.MethodGet); len(gets) != 2 {
		t.Fatalf("expected one empty snapshot and one empty recovery listing, got GETs %v", gets)
	}
}

func TestUnitDatasetJobConfigCreateSuccessWithoutIdReportsNewIds(t *testing.T) {
	body := map[string]interface{}{"WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`}
	var mu sync.Mutex
	created := false
	apiClient, _ := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, requestBody map[string]interface{}) (int, interface{}) {
		if method == http.MethodPost {
			mu.Lock()
			created = true
			mu.Unlock()
			return http.StatusOK, map[string]interface{}{"RequestId": "req"}
		}
		mu.Lock()
		isCreated := created
		mu.Unlock()
		if !isCreated {
			return http.StatusOK, map[string]interface{}{"RequestId": "req"}
		}
		if req.URL.Query().Get("PageNumber") != "1" {
			return http.StatusOK, map[string]interface{}{"RequestId": "req", "TotalCount": float64(0), "DatasetJobConfigs": []interface{}{}}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":  "req",
			"TotalCount": float64(1),
			"DatasetJobConfigs": []interface{}{
				map[string]interface{}{"DatasetJobConfigId": "cfg-new", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-new"}`},
			},
		}
	})
	_, err := NewService(apiClient).CreateDatasetJobConfigContext(context.Background(), "ds-1", body)
	if err == nil || !strings.Contains(err.Error(), "cfg-new") {
		t.Fatalf("expected the new config id to be reported instead of adopted, got %v", err)
	}
}

// TestUnitDatasetJobConfigListBoundaries covers contradictory pages and page
// exhaustion so absence is never concluded from degraded pagination.
func TestUnitDatasetJobConfigListBoundaries(t *testing.T) {
	t.Run("empty page with positive total", func(t *testing.T) {
		apiClient, _ := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
			if req.URL.Query().Get("PageNumber") == "1" {
				return http.StatusOK, map[string]interface{}{
					"RequestId":  "req",
					"TotalCount": float64(2),
					"DatasetJobConfigs": []interface{}{
						map[string]interface{}{"DatasetJobConfigId": "cfg-1", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-x"}`},
					},
				}
			}
			return http.StatusOK, map[string]interface{}{
				"RequestId":         "req",
				"TotalCount":        float64(2),
				"DatasetJobConfigs": []interface{}{},
			}
		})
		_, err := NewService(apiClient).walkDatasetJobConfigContext(context.Background(), "ws-1", "ds-1", func(map[string]interface{}) (bool, error) {
			return false, nil
		})
		if err == nil || !strings.Contains(err.Error(), "empty page") {
			t.Fatalf("expected empty-page error, got %v", err)
		}
	})
	t.Run("total smaller than yielded ids", func(t *testing.T) {
		apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "req",
				"TotalCount": float64(1),
				"DatasetJobConfigs": []interface{}{
					map[string]interface{}{"DatasetJobConfigId": "cfg-1", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-x"}`},
					map[string]interface{}{"DatasetJobConfigId": "cfg-2", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-y"}`},
				},
			}
		})
		_, err := NewService(apiClient).walkDatasetJobConfigContext(context.Background(), "ws-1", "ds-1", func(map[string]interface{}) (bool, error) {
			return false, nil
		})
		if err == nil || !strings.Contains(err.Error(), "reported TotalCount") {
			t.Fatalf("expected TotalCount mismatch error, got %v", err)
		}
	})
	t.Run("delete settles on proven absence via DatasetJobNoPerm", func(t *testing.T) {
		apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
			if method == http.MethodDelete {
				return http.StatusBadRequest, map[string]interface{}{"Code": "DatasetJobNoPerm", "Message": "Dataset job no perm or not exist: dscfg-1"}
			}
			if path == "/api/v1/workspaces/ws-1" {
				return http.StatusOK, map[string]interface{}{"RequestId": "req", "WorkspaceId": "ws-1"}
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req"}
		})
		if err := NewService(apiClient).DeleteDatasetJobConfigContext(context.Background(), "ws-1:ds-1:cfg-1"); err != nil {
			t.Fatalf("expected proven-absent delete to succeed: %v", err)
		}
	})
}

// TestUnitDatasetJobConfigListRepeatedPageRejected proves a repeated page is
// detected instead of looping until the page cap.
func TestUnitDatasetJobConfigListRepeatedPageRejected(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"RequestId":  "req",
			"TotalCount": float64(4),
			"DatasetJobConfigs": []interface{}{
				map[string]interface{}{"DatasetJobConfigId": "cfg-1", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-x"}`},
				map[string]interface{}{"DatasetJobConfigId": "cfg-2", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-y"}`},
			},
		}
	})
	_, err := NewService(apiClient).walkDatasetJobConfigContext(context.Background(), "ws-1", "ds-1", func(map[string]interface{}) (bool, error) {
		return false, nil
	})
	if err == nil || !strings.Contains(err.Error(), "same page again") {
		t.Fatalf("expected a repeated-page error, got %v", err)
	}
}

// TestUnitDatasetJobConfigLookupMatchesById proves a multi-config listing
// selects the addressed id instead of the first object.
func TestUnitDatasetJobConfigLookupMatchesById(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitClient(t, func(method, path string, body map[string]interface{}) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"RequestId":  "req",
			"TotalCount": float64(2),
			"DatasetJobConfigs": []interface{}{
				map[string]interface{}{"DatasetJobConfigId": "cfg-1", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-1"}`},
				map[string]interface{}{"DatasetJobConfigId": "cfg-2", "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-2"}`},
			},
		}
	})
	object, found, err := NewService(apiClient).lookupDatasetJobConfigContext(context.Background(), "ws-1", "ds-1", "cfg-2")
	if err != nil || !found || object["DatasetJobConfigId"] != "cfg-2" {
		t.Fatalf("lookup = (%v, %v, %v), want cfg-2", object, found, err)
	}
}

// TestUnitDatasetJobConfigPaiDatasetGoneCoverage covers the ListDatasets proof
// branches used when a config list error suggests the parent dataset may be
// gone.
func TestUnitDatasetJobConfigPaiDatasetGoneCoverage(t *testing.T) {
	cases := []struct {
		name    string
		handler func(req *http.Request) (int, interface{})
		want    bool
		wantErr bool
	}{
		{
			name: "workspace gone code",
			handler: func(req *http.Request) (int, interface{}) {
				return http.StatusNotFound, map[string]interface{}{"Code": "100400027", "Message": "Workspace not exists"}
			},
			want: true,
		},
		{
			name: "empty listing",
			handler: func(req *http.Request) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"RequestId": "req", "Datasets": []interface{}{}, "TotalCount": float64(0)}
			},
			want: true,
		},
		{
			name: "dataset present",
			handler: func(req *http.Request) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{
					"RequestId":  "req",
					"TotalCount": float64(1),
					"Datasets":   []interface{}{map[string]interface{}{"DatasetId": "ds-1"}},
				}
			},
			want: false,
		},
		{
			name: "degraded missing array",
			handler: func(req *http.Request) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"RequestId": "req"}
			},
			wantErr: true,
		},
		{
			name: "repeated page",
			handler: func(req *http.Request) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{
					"RequestId":  "req",
					"TotalCount": float64(3),
					"Datasets":   []interface{}{map[string]interface{}{"DatasetId": "ds-other"}},
				}
			},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, _ := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
				return tc.handler(req)
			})
			gone, err := NewService(apiClient).paiDatasetGoneContext(context.Background(), "ws-1", "ds-1")
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gone != tc.want {
				t.Fatalf("gone = %v, want %v", gone, tc.want)
			}
		})
	}
}

// TestUnitDatasetJobConfigPageCapReached proves a never-terminating listing is
// stopped at the page cap instead of looping forever.
func TestUnitDatasetJobConfigPageCapReached(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		page := req.URL.Query().Get("PageNumber")
		return http.StatusOK, map[string]interface{}{
			"RequestId": "req",
			"DatasetJobConfigs": []interface{}{
				map[string]interface{}{"DatasetJobConfigId": "cfg-" + page, "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-x"}`},
			},
		}
	})
	_, err := NewService(apiClient).walkDatasetJobConfigContext(context.Background(), "ws-1", "ds-1", func(map[string]interface{}) (bool, error) {
		return false, nil
	})
	if err == nil || !strings.Contains(err.Error(), "did not terminate within") {
		t.Fatalf("expected page-cap error, got %v", err)
	}
}

// TestUnitDatasetJobConfigPaginationTotalCountUnderestimate proves a listing is
// only complete at the empty page: the real service answers TotalCount with the
// current page size once a dataset exceeds one page, so stopping at
// seenIds >= TotalCount would miss configs on later pages.
func TestUnitDatasetJobConfigPaginationTotalCountUnderestimate(t *testing.T) {
	allIds := make([]string, 22)
	for i := range allIds {
		allIds[i] = "cfg-" + strconv.Itoa(i+1)
	}
	apiClient, _ := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		page, _ := strconv.Atoi(req.URL.Query().Get("PageNumber"))
		start := (page - 1) * 20
		end := start + 20
		if start > len(allIds) {
			start = len(allIds)
		}
		if end > len(allIds) {
			end = len(allIds)
		}
		items := make([]interface{}, 0, end-start)
		for _, id := range allIds[start:end] {
			items = append(items, map[string]interface{}{
				"DatasetJobConfigId": id, "WorkspaceId": "ws-1", "ConfigType": "MultimodalIntelligentTag", "Config": `{"apiKey":"sk-x"}`,
			})
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":         "req",
			"TotalCount":        float64(len(items)),
			"DatasetJobConfigs": items,
		}
	})
	service := NewService(apiClient)
	object, found, err := service.lookupDatasetJobConfigContext(context.Background(), "ws-1", "ds-1", "cfg-21")
	if err != nil || !found || object["DatasetJobConfigId"] != "cfg-21" {
		t.Fatalf("lookup cfg-21 = (%v, %v, %v), want found on page 2", object, found, err)
	}
	configs, err := service.listDatasetJobConfigContext(context.Background(), "ws-1", "ds-1")
	if err != nil || len(configs) != len(allIds) {
		t.Fatalf("list = (%d configs, %v), want %d configs", len(configs), err, len(allIds))
	}
}

// TestUnitDatasetJobConfigPaiDatasetGoneUnderestimatedTotal proves the dataset
// walk also continues past a page whose TotalCount equals the page size.
func TestUnitDatasetJobConfigPaiDatasetGoneUnderestimatedTotal(t *testing.T) {
	apiClient, _ := datasetJobConfigUnitRequestClient(t, func(req *http.Request, method, path string, body map[string]interface{}) (int, interface{}) {
		if req.URL.Query().Get("PageNumber") == "1" {
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "req",
				"TotalCount": float64(1),
				"Datasets":   []interface{}{map[string]interface{}{"DatasetId": "ds-other"}},
			}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId":  "req",
			"TotalCount": float64(1),
			"Datasets":   []interface{}{map[string]interface{}{"DatasetId": "ds-1"}},
		}
	})
	gone, err := NewService(apiClient).paiDatasetGoneContext(context.Background(), "ws-1", "ds-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gone {
		t.Fatal("dataset present on page 2 must not be reported gone")
	}
}

// TestUnitDatasetJobConfigCreateOutcomeUnknownClassifier covers the reachable
// ROA error families classified as explicit refusal versus unknown outcome.
func TestUnitDatasetJobConfigCreateOutcomeUnknownClassifier(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "deadline", err: context.DeadlineExceeded, want: true},
		{name: "canceled", err: context.Canceled, want: true},
		{name: "sdk 4xx", err: &tea.SDKError{StatusCode: tea.Int(400)}, want: false},
		{name: "sdk 5xx", err: &tea.SDKError{StatusCode: tea.Int(503)}, want: true},
		{name: "sdk missing status", err: &tea.SDKError{}, want: true},
		{name: "decode 2xx", err: &tfclient.RoaResponseDecodeError{StatusCode: 200, Err: io.ErrUnexpectedEOF}, want: true},
		{name: "decode 4xx", err: &tfclient.RoaResponseDecodeError{StatusCode: 400, Err: io.ErrUnexpectedEOF}, want: false},
		{name: "decode 5xx", err: &tfclient.RoaResponseDecodeError{StatusCode: 502}, want: true},
		{name: "decode unknown status", err: &tfclient.RoaResponseDecodeError{Err: io.ErrUnexpectedEOF}, want: true},
		{name: "request config", err: &tfclient.RoaRequestConfigError{Err: errors.New("missing endpoint")}, want: false},
		{name: "transport", err: &tfclient.RoaTransportError{Err: io.EOF}, want: true},
		{name: "generic", err: errors.New("unknown"), want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := datasetJobConfigCreateOutcomeUnknown(tc.err); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
