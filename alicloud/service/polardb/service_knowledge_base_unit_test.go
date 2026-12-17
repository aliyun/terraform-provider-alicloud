package polardb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
)

type knowledgeBaseUnitRecorder struct {
	mu      sync.Mutex
	actions []string
}

func (r *knowledgeBaseUnitRecorder) record(action string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions = append(r.actions, action)
}

func (r *knowledgeBaseUnitRecorder) count(action string) int {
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

func knowledgeBaseUnitClient(t *testing.T, handler func(action string, form url.Values) (int, map[string]interface{}, bool)) (*connectivity.AliyunClient, *knowledgeBaseUnitRecorder) {
	t.Helper()
	recorder := &knowledgeBaseUnitRecorder{}
	client := polarDBClusterLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %s", err)
			return
		}
		action := r.Form.Get("Action")
		recorder.record(action)
		status, response, handled := handler(action, r.Form)
		if !handled {
			return
		}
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
	return client, recorder
}

func TestUnitPolarDBKnowledgeBaseSettled(t *testing.T) {
	cases := []struct {
		name     string
		got      interface{}
		want     interface{}
		expected bool
	}{
		{name: "exact string", got: "Demo", want: "Demo", expected: true},
		{name: "case mismatch", got: "demo", want: "Demo", expected: false},
		{name: "nil described never matches requested string", got: nil, want: "Demo", expected: false},
		{name: "bool requested matches string described", got: "true", want: true, expected: true},
		{name: "string requested matches bool described", got: false, want: "false", expected: true},
		{name: "non-exact bool string", got: "TRUE", want: true, expected: false},
		{name: "both nil", got: nil, want: nil, expected: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := knowledgeBaseSettled(tc.got, tc.want); got != tc.expected {
				t.Fatalf("knowledgeBaseSettled(%#v, %#v) = %v, want %v", tc.got, tc.want, got, tc.expected)
			}
		})
	}
}

func TestUnitPolarDBKnowledgeBasePageItems(t *testing.T) {
	valid := []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "missing Items", response: map[string]interface{}{}},
		{name: "nil Items", response: map[string]interface{}{"Items": nil}},
		{name: "empty array", response: map[string]interface{}{"Items": []interface{}{}}},
		{name: "object array", response: map[string]interface{}{"Items": []interface{}{map[string]interface{}{"KnowledgeBaseId": "pkb-1"}}}},
		{name: "typed object array", response: map[string]interface{}{"Items": []map[string]interface{}{{"KnowledgeBaseId": "pkb-1"}}}},
	}
	for _, tc := range valid {
		t.Run("valid "+tc.name, func(t *testing.T) {
			if _, err := knowledgeBasePageItems(tc.response); err != nil {
				t.Fatalf("valid response returned error: %v", err)
			}
		})
	}
	invalid := []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "wrapper object", response: map[string]interface{}{"Items": map[string]interface{}{"KnowledgeBase": []interface{}{}}}},
		{name: "scalar", response: map[string]interface{}{"Items": "unexpected"}},
		{name: "non-object element", response: map[string]interface{}{"Items": []interface{}{"pkb-1"}}},
	}
	for _, tc := range invalid {
		t.Run("invalid "+tc.name, func(t *testing.T) {
			if _, err := knowledgeBasePageItems(tc.response); err == nil {
				t.Fatal("abnormal Items shape must return an error")
			}
		})
	}
}

func TestUnitPolarDBKnowledgeBaseReconcileCreate(t *testing.T) {
	cases := []struct {
		name          string
		objects       []interface{}
		request       map[string]interface{}
		expectedCands []string
	}{
		{
			name: "mismatched explicit description excludes the pre-existing object",
			objects: []interface{}{
				map[string]interface{}{"KnowledgeBaseId": "pkb-old", "Name": "demo", "Description": "old", "KnowledgeBaseType": "PUBLIC"},
			},
			request:       map[string]interface{}{"KnowledgeSpaceId": "pks-1", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PUBLIC"},
			expectedCands: nil,
		},
		{
			name: "mismatched explicit type excludes the pre-existing object",
			objects: []interface{}{
				map[string]interface{}{"KnowledgeBaseId": "pkb-old", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PUBLIC"},
			},
			request:       map[string]interface{}{"KnowledgeSpaceId": "pks-1", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PERSONAL"},
			expectedCands: nil,
		},
		{
			name: "matching explicit distinguishing fields remain recovery hints only",
			objects: []interface{}{
				map[string]interface{}{"KnowledgeBaseId": "pkb-old", "Name": "demo", "Description": "old", "KnowledgeBaseType": "PUBLIC"},
				map[string]interface{}{"KnowledgeBaseId": "pkb-new", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PUBLIC"},
			},
			request:       map[string]interface{}{"KnowledgeSpaceId": "pks-1", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PUBLIC"},
			expectedCands: []string{"pkb-new"},
		},
		{
			name: "request without distinguishing fields returns a unique name match as a hint only",
			objects: []interface{}{
				map[string]interface{}{"KnowledgeBaseId": "pkb-1", "Name": "demo", "Description": "whatever", "KnowledgeBaseType": "PUBLIC"},
			},
			request:       map[string]interface{}{"KnowledgeSpaceId": "pks-1", "Name": "demo"},
			expectedCands: []string{"pkb-1"},
		},
		{
			name: "ambiguous matching objects return all candidates as hints",
			objects: []interface{}{
				map[string]interface{}{"KnowledgeBaseId": "pkb-a", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PUBLIC"},
				map[string]interface{}{"KnowledgeBaseId": "pkb-b", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PUBLIC"},
			},
			request:       map[string]interface{}{"KnowledgeSpaceId": "pks-1", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PUBLIC"},
			expectedCands: []string{"pkb-a", "pkb-b"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := knowledgeBaseUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}, bool) {
				return 200, map[string]interface{}{"Items": tc.objects, "TotalRecordCount": len(tc.objects)}, true
			})
			candidates, err := NewService(client).knowledgeBaseCreateCandidates(context.Background(), tc.request)
			if err != nil {
				t.Fatalf("reconcile returned error: %v", err)
			}
			if strings.Join(candidates, ",") != strings.Join(tc.expectedCands, ",") {
				t.Fatalf("reconcile candidates = %v, want %v", candidates, tc.expectedCands)
			}
			if got := recorder.count("DescribeKnowledgeBases"); got != 1 {
				t.Fatalf("reconcile sent %d DescribeKnowledgeBases requests, want 1", got)
			}
		})
	}
}

func TestUnitPolarDBKnowledgeBaseWaitRemaining(t *testing.T) {
	if got := knowledgeBaseWaitRemaining(context.Background(), 2*time.Minute); got != 2*time.Minute {
		t.Fatalf("wait remaining without deadline = %s, want 2m", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if got := knowledgeBaseWaitRemaining(ctx, 2*time.Minute); got <= 0 || got > 5*time.Second {
		t.Fatalf("wait remaining with deadline = %s, want (0, 5s]", got)
	}
}
