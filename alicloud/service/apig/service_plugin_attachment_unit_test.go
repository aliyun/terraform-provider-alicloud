package apig

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type pluginAttachmentPaginationRequest struct {
	pageNumber int
	pageSize   int
	query      url.Values
}

func pluginAttachmentPaginationItem(id, target string) map[string]interface{} {
	return map[string]interface{}{
		"pluginAttachmentId": id,
		"pluginId":           "pl-unit",
		"environmentInfo": map[string]interface{}{
			"environmentId": "env-unit",
			"gatewayInfo":   map[string]interface{}{"gatewayId": "gw-unit"},
		},
		"resourceInfos": []interface{}{
			map[string]interface{}{"resourceId": target, "resourceName": target + "-name", "resourceType": "HttpApi"},
		},
	}
}

func pluginAttachmentPaginationPage(items []map[string]interface{}, total interface{}, includeTotal bool, pageSize interface{}) string {
	data := map[string]interface{}{
		"items":    items,
		"pageSize": pageSize,
	}
	if includeTotal {
		data["totalSize"] = total
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"code":      "Ok",
		"message":   "success",
		"requestId": "r",
		"data":      data,
	})
	return string(payload)
}

func newPluginAttachmentPaginationClient(t *testing.T, handler func(request pluginAttachmentPaginationRequest) (int, string)) (*tfclient.AliyunClient, func() []pluginAttachmentPaginationRequest) {
	t.Helper()
	var (
		mu       sync.Mutex
		requests []pluginAttachmentPaginationRequest
	)
	client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet || r.URL.Path != "/v1/plugin-attachments" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
			return
		}
		query := r.URL.Query()
		request := pluginAttachmentPaginationRequest{query: query}
		request.pageNumber, _ = strconv.Atoi(query.Get("pageNumber"))
		request.pageSize, _ = strconv.Atoi(query.Get("pageSize"))
		mu.Lock()
		requests = append(requests, request)
		mu.Unlock()
		status, body := handler(request)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	return client, func() []pluginAttachmentPaginationRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]pluginAttachmentPaginationRequest(nil), requests...)
	}
}

func pluginAttachmentPaginationIds(items []map[string]interface{}) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, pluginAttachmentIDFromObject(item))
	}
	return ids
}

// TestUnitAliCloudApigPluginAttachmentListPagination covers the page traversal
// of ListApigPluginAttachments: the next page is requested when totalSize
// reports more items even from a short page, traversal stops on the reported
// total or an exhausted page, numeric/string/missing totalSize forms are
// handled consistently, every request sends pageNumber/pageSize, and the page
// guard returns an error instead of a silently truncated list.
func TestUnitAliCloudApigPluginAttachmentListPagination(t *testing.T) {
	cases := []struct {
		name        string
		handler     func(request pluginAttachmentPaginationRequest) (int, string)
		wantIDs     []string
		wantPages   []int
		wantErrPart string
	}{
		{
			name: "second page is fetched when totalSize exceeds the short page",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				switch request.pageNumber {
				case 1:
					return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, 2, true, 100)
				case 2:
					return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-2", "api-2")}, 2, true, 100)
				default:
					return http.StatusOK, pluginAttachmentPaginationPage(nil, 2, true, 100)
				}
			},
			wantIDs:   []string{"pa-1", "pa-2"},
			wantPages: []int{1, 2},
		},
		{
			name: "stops once the reported total is reached",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, 1, true, 100)
			},
			wantIDs:   []string{"pa-1"},
			wantPages: []int{1},
		},
		{
			name: "missing totalSize stops on a short page",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, nil, false, 100)
			},
			wantIDs:   []string{"pa-1"},
			wantPages: []int{1},
		},
		{
			name: "empty totalSize behaves as zero and keeps paging a full page",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				if request.pageNumber == 1 {
					return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, "", true, 1)
				}
				return http.StatusOK, pluginAttachmentPaginationPage(nil, "", true, 1)
			},
			wantIDs:   []string{"pa-1"},
			wantPages: []int{1, 2},
		},
		{
			name: "numeric zero totalSize keeps paging a full page",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				if request.pageNumber == 1 {
					return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, 0, true, 1)
				}
				return http.StatusOK, pluginAttachmentPaginationPage(nil, 0, true, 1)
			},
			wantIDs:   []string{"pa-1"},
			wantPages: []int{1, 2},
		},
		{
			name: "invalid totalSize behaves as zero and stops on a short page",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, "not-a-number", true, 100)
			},
			wantIDs:   []string{"pa-1"},
			wantPages: []int{1},
		},
		{
			name: "numeric totalSize is honored across pages",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				switch request.pageNumber {
				case 1:
					return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, 2, true, 100)
				case 2:
					return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-2", "api-2")}, 2, true, 100)
				default:
					return http.StatusOK, pluginAttachmentPaginationPage(nil, 2, true, 100)
				}
			},
			wantIDs:   []string{"pa-1", "pa-2"},
			wantPages: []int{1, 2},
		},
		{
			name: "missing totalSize with a full capped page continues to the next page",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				if request.pageNumber == 1 {
					return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{
						pluginAttachmentPaginationItem("pa-1", "api-1"),
						pluginAttachmentPaginationItem("pa-2", "api-2"),
					}, nil, false, 2)
				}
				return http.StatusOK, pluginAttachmentPaginationPage(nil, nil, false, 2)
			},
			wantIDs:   []string{"pa-1", "pa-2"},
			wantPages: []int{1, 2},
		},
		{
			name: "page guard fails instead of returning a truncated list",
			handler: func(request pluginAttachmentPaginationRequest) (int, string) {
				return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, 5000, true, 1)
			},
			wantErrPart: "page guard",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, recorded := newPluginAttachmentPaginationClient(t, tc.handler)
			items, err := NewService(client).ListApigPluginAttachments(context.Background(), map[string]*string{})
			if tc.wantErrPart != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErrPart) {
					t.Fatalf("ListApigPluginAttachments error = %v, want containing %q", err, tc.wantErrPart)
				}
				return
			}
			if err != nil {
				t.Fatalf("ListApigPluginAttachments error: %v", err)
			}
			if strings.Join(pluginAttachmentPaginationIds(items), ",") != strings.Join(tc.wantIDs, ",") {
				t.Errorf("items ids = %v, want %v", pluginAttachmentPaginationIds(items), tc.wantIDs)
			}
			requests := recorded()
			if len(requests) != len(tc.wantPages) {
				t.Fatalf("requests = %d, want %d: %+v", len(requests), len(tc.wantPages), requests)
			}
			for i, request := range requests {
				if request.pageNumber != tc.wantPages[i] {
					t.Errorf("request %d pageNumber = %d, want %d", i, request.pageNumber, tc.wantPages[i])
				}
				if request.pageSize != 100 {
					t.Errorf("request %d pageSize = %d, want 100", i, request.pageSize)
				}
			}
		})
	}
}

// TestUnitAliCloudApigPluginAttachmentFindCreatedAcrossPages verifies the
// unknown-outcome lookup follows pagination, passes the configured filters on
// every page, returns the unique match found on a later page, and reports no
// match when every page is inspected without a target-set match.
func TestUnitAliCloudApigPluginAttachmentFindCreatedAcrossPages(t *testing.T) {
	plan := pluginAttachmentResourceModel{
		PluginId:           types.StringValue("pl-unit"),
		GatewayId:          types.StringValue("gw-unit"),
		EnvironmentId:      types.StringValue("env-unit"),
		AttachResourceType: types.StringValue("HttpApi"),
		AttachResourceIds:  pluginAttachmentListValue(context.Background(), []string{"api-match"}),
	}

	t.Run("unique match on the second page", func(t *testing.T) {
		client, recorded := newPluginAttachmentPaginationClient(t, func(request pluginAttachmentPaginationRequest) (int, string) {
			if request.pageNumber == 1 {
				return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-other", "api-other")}, 2, true, 100)
			}
			return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-match", "api-match")}, 2, true, 100)
		})
		recovered, err := pluginAttachmentFindCreated(context.Background(), client, plan, []string{"api-match"})
		if err != nil {
			t.Fatalf("pluginAttachmentFindCreated error: %v", err)
		}
		if recovered != "pa-match" {
			t.Fatalf("recovered = %q, want pa-match", recovered)
		}
		requests := recorded()
		if len(requests) != 2 {
			t.Fatalf("requests = %d, want 2", len(requests))
		}
		for i, request := range requests {
			for key, want := range map[string]string{"pluginId": "pl-unit", "gatewayId": "gw-unit", "environmentId": "env-unit"} {
				if got := request.query.Get(key); got != want {
					t.Errorf("request %d query %s = %q, want %q", i, key, got, want)
				}
			}
		}
	})

	t.Run("matching row with invalid ID prevents adoption", func(t *testing.T) {
		client, _ := newPluginAttachmentPaginationClient(t, func(request pluginAttachmentPaginationRequest) (int, string) {
			return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{
				pluginAttachmentPaginationItem("pa-valid", "api-match"),
				pluginAttachmentPaginationItem("pa/other", "api-match"),
			}, 2, true, 100)
		})
		recovered, err := pluginAttachmentFindCreated(context.Background(), client, plan, []string{"api-match"})
		if err != nil || recovered != "" {
			t.Fatalf("ambiguous result returned %q, err=%v", recovered, err)
		}
	})

	t.Run("no match after every page", func(t *testing.T) {
		client, recorded := newPluginAttachmentPaginationClient(t, func(request pluginAttachmentPaginationRequest) (int, string) {
			if request.pageNumber == 1 {
				return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-1", "api-1")}, 2, true, 100)
			}
			return http.StatusOK, pluginAttachmentPaginationPage([]map[string]interface{}{pluginAttachmentPaginationItem("pa-2", "api-2")}, 2, true, 100)
		})
		recovered, err := pluginAttachmentFindCreated(context.Background(), client, plan, []string{"api-match"})
		if err != nil {
			t.Fatalf("pluginAttachmentFindCreated error: %v", err)
		}
		if recovered != "" {
			t.Fatalf("recovered = %q, want empty when no page matches", recovered)
		}
		if got := len(recorded()); got != 2 {
			t.Fatalf("requests = %d, want 2", got)
		}
	})
}
