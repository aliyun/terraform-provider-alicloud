package cs

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type capturedNodePoolComponentRequest struct {
	method string
	path   string
	query  string
	body   map[string]interface{}
	raw    string
}

func TestUnitNodePoolComponentOperatorRequestsAndTask(t *testing.T) {
	tests := []struct {
		name          string
		call          func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error
		wantMethod    string
		wantPath      string
		wantBody      map[string]interface{}
		wantEmptyBody bool
	}{
		{
			name: "create installs components for all nodes",
			call: func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error {
				return operator.CreateInstances(d, []map[string]interface{}{{
					"name": "component-a", "version": "1.0.0",
					"config": map[string]interface{}{
						"custom_config": map[string]interface{}{"enabled": true},
					},
				}}, time.Now().Add(time.Minute))
			},
			wantMethod: http.MethodPost,
			wantPath:   "/clusters/c1/nodepools/np1/component_instances",
			wantBody: map[string]interface{}{
				"components": []interface{}{map[string]interface{}{
					"name": "component-a", "version": "1.0.0",
					"config": map[string]interface{}{
						"custom_config": map[string]interface{}{"enabled": true},
					},
				}},
			},
		},
		{
			name: "update sends version and custom config",
			call: func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error {
				return operator.UpdateInstance(d, "component-a", map[string]interface{}{
					"version": "2.0.0",
					"config": map[string]interface{}{
						"custom_config": map[string]interface{}{"a": json.Number("2")},
					},
				}, time.Now().Add(time.Minute))
			},
			wantMethod: http.MethodPut,
			wantPath:   "/clusters/c1/nodepools/np1/component_instances/component-a",
			wantBody: map[string]interface{}{
				"version": "2.0.0",
				"config": map[string]interface{}{
					"custom_config": map[string]interface{}{"a": json.Number("2")},
				},
			},
		},
		{
			name: "delete uninstalls component without body",
			call: func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error {
				return operator.DeleteInstance(d, "component-a", time.Now().Add(time.Minute))
			},
			wantMethod:    http.MethodDelete,
			wantPath:      "/clusters/c1/nodepools/np1/component_instances/component-a",
			wantEmptyBody: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			var requests []capturedNodePoolComponentRequest
			taskCalls := 0
			client := newCSRoaTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet && r.URL.Path == "/tasks/T-task" {
					mu.Lock()
					taskCalls++
					mu.Unlock()
					_, _ = w.Write([]byte(`{"task_id":"T-task","state":"success"}`))
					return
				}
				rawBody, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("read request body: %v", err)
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				captured := capturedNodePoolComponentRequest{
					method: r.Method,
					path:   r.URL.Path,
					query:  r.URL.RawQuery,
					raw:    string(rawBody),
				}
				if len(rawBody) > 0 {
					decoder := json.NewDecoder(bytes.NewReader(rawBody))
					decoder.UseNumber()
					if err := decoder.Decode(&captured.body); err != nil {
						t.Errorf("decode request body %q: %v", rawBody, err)
					}
				}
				mu.Lock()
				requests = append(requests, captured)
				mu.Unlock()
				_, _ = w.Write([]byte(`{"task_id":"T-task"}`))
			})

			d := schema.TestResourceDataRaw(t, ResourceAckNodepool().Schema, map[string]interface{}{})
			d.SetId("c1:np1")
			operator := &ackNodePoolComponentOperator{client: client}
			require.NoError(t, tt.call(operator, d))

			mu.Lock()
			defer mu.Unlock()
			require.Len(t, requests, 1)
			assert.Equal(t, tt.wantMethod, requests[0].method)
			assert.Equal(t, tt.wantPath, requests[0].path)
			assert.Empty(t, requests[0].query)
			if tt.wantEmptyBody {
				assert.Empty(t, requests[0].raw)
			} else {
				assert.Equal(t, tt.wantBody, requests[0].body)
			}
			for _, forbidden := range []string{"node_names", "disable_rolling", "rolling_only"} {
				assert.NotContains(t, requests[0].body, forbidden)
				assert.NotContains(t, requests[0].query, forbidden)
			}
			assert.Equal(t, 1, taskCalls)
		})
	}
}

func TestUnitNodePoolComponentOperatorTaskErrors(t *testing.T) {
	tests := []struct {
		name       string
		handler    func(w http.ResponseWriter, r *http.Request)
		call       func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error
		wantErr    string
		wantAction int
	}{
		{
			name: "task failure fails the operation",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/tasks/T-fail" {
					_, _ = w.Write([]byte(`{"task_id":"T-fail","state":"failed"}`))
					return
				}
				_, _ = w.Write([]byte(`{"task_id":"T-fail"}`))
			},
			call: func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error {
				return operator.CreateInstances(d, []map[string]interface{}{{"name": "component-a", "version": "1.0.0"}}, time.Now().Add(time.Minute))
			},
			wantErr:    "failed",
			wantAction: 1,
		},
		{
			name: "missing task id fails immediately",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			},
			call: func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error {
				return operator.CreateInstances(d, []map[string]interface{}{{"name": "component-a", "version": "1.0.0"}}, time.Now().Add(time.Minute))
			},
			wantErr:    "missing task_id",
			wantAction: 1,
		},
		{
			name: "expired deadline skips request",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			},
			call: func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error {
				return operator.CreateInstances(d, []map[string]interface{}{{"name": "component-a", "version": "1.0.0"}}, time.Now().Add(-time.Second))
			},
			wantErr:    "timeout",
			wantAction: 0,
		},
		{
			name: "expired deadline before task polling fails immediately",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			},
			call: func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error {
				return operator.waitForTask(d, map[string]interface{}{"task_id": "T-task"}, time.Now().Add(-time.Second))
			},
			wantErr:    "timeout",
			wantAction: 0,
		},
		{
			name: "api error is returned",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"code":"InvalidParameter","message":"component denied"}`))
			},
			call: func(operator *ackNodePoolComponentOperator, d *schema.ResourceData) error {
				return operator.DeleteInstance(d, "component-a", time.Now().Add(time.Minute))
			},
			wantErr:    "InvalidParameter",
			wantAction: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			actionCalls := 0
			client := newCSRoaTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && r.URL.Path == "/tasks/T-fail" {
					tt.handler(w, r)
					return
				}
				mu.Lock()
				actionCalls++
				mu.Unlock()
				tt.handler(w, r)
			})
			d := schema.TestResourceDataRaw(t, ResourceAckNodepool().Schema, map[string]interface{}{})
			d.SetId("c1:np1")
			operator := &ackNodePoolComponentOperator{client: client}
			err := tt.call(operator, d)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
			assert.NotContains(t, err.Error(), "%!")
			mu.Lock()
			assert.Equal(t, tt.wantAction, actionCalls)
			mu.Unlock()
		})
	}
}
