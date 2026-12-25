package cs

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitNodePoolComponentUpdateContinuesAfterShrink(t *testing.T) {
	var mu sync.Mutex
	var operations []string
	installed := false
	record := func(operation string) {
		mu.Lock()
		operations = append(operations, operation)
		mu.Unlock()
	}
	client := newCSRoaTLSClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/clusters/c1/nodes":
			record("list-nodes")
			_, _ = w.Write([]byte(`{"nodes":[{"node_name":"node-1","instance_id":"i-1"}],"page":{"page_number":1,"page_size":100,"total_count":1}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/clusters/c1/nodes/remove":
			record("remove-nodes")
			_, _ = w.Write([]byte(`{"request_id":"unit-test"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/clusters/c1/nodepools/np1":
			record("nodepool")
			mu.Lock()
			isInstalled := installed
			mu.Unlock()
			nodeComponents := []interface{}{}
			if isInstalled {
				nodeComponents = append(nodeComponents, map[string]interface{}{
					"name": "component-a", "version": "1.0.0",
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"nodepool_info": map[string]interface{}{
					"nodepool_id": "np1", "name": "test-node-pool", "type": "ess",
				},
				"status":          map[string]interface{}{"state": "active", "total_nodes": 2},
				"node_components": nodeComponents,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/clusters/c1/nodepools/np1/component_instances":
			record("install-components")
			mu.Lock()
			installed = true
			mu.Unlock()
			_, _ = w.Write([]byte(`{"task_id":"T-install"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/tasks/T-install":
			record("task")
			_, _ = w.Write([]byte(`{"task_id":"T-install","state":"success"}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":"InvalidParameter","message":"unexpected request"}`))
		}
	})

	state := &terraform.InstanceState{
		ID: "c1:np1",
		Attributes: map[string]string{
			"id":                "c1:np1",
			"cluster_id":        "c1",
			"node_count":        "3",
			"node_components.#": "0",
		},
	}
	diff := &terraform.InstanceDiff{
		Attributes: map[string]*terraform.ResourceAttrDiff{
			"node_count":             {Old: "3", New: "2"},
			"node_components.#":      {Old: "0", New: "1"},
			"node_components.0.name": {Old: "", New: "component-a"},
			"node_components.0.version": {
				Old: "", New: "1.0.0",
			},
		},
	}
	d, err := schema.InternalMap(ResourceAckNodepool().Schema).Data(state, diff)
	require.NoError(t, err)

	require.NoError(t, resourceAckNodepoolUpdate(d, client))

	assert.Equal(t, []string{
		"list-nodes", "remove-nodes", "nodepool", "install-components", "task", "nodepool",
	}, operations)
	components := d.Get("node_components").([]interface{})
	require.Len(t, components, 1)
	component := components[0].(map[string]interface{})
	assert.Equal(t, "component-a", component["name"])
	assert.Equal(t, "1.0.0", component["version"])
}
