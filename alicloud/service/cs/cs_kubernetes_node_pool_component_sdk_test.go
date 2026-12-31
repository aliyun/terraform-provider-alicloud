package cs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func nodePoolComponentsStateData(t *testing.T, components []interface{}) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, ResourceAckNodepool().Schema, map[string]interface{}{
		"cluster_id":                "c1",
		"node_components":           components,
		"auto_mode":                 []interface{}{},
		"instance_metadata_options": []interface{}{},
		"tee_config":                []interface{}{},
	})
	d.SetId("c1:np1")
	return d
}

func nodePoolComponentsState(t *testing.T, d *schema.ResourceData) *terraform.InstanceState {
	t.Helper()
	state := d.State()
	if state.Attributes == nil {
		state.Attributes = map[string]string{}
	}
	for _, key := range []string{"auto_mode.#", "instance_metadata_options.#", "tee_config.#"} {
		if _, exists := state.Attributes[key]; !exists {
			state.Attributes[key] = "0"
		}
	}
	return state
}

func TestUnitNodePoolComponentsResourceDiff(t *testing.T) {
	resource := ResourceAckNodepool()

	tests := []struct {
		name        string
		state       []interface{}
		config      []interface{}
		wantChanged bool
	}{
		{
			name: "equivalent json config has no diff",
			state: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"a":1,"b":{"c":2}}`}},
			}},
			config: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"b":{"c":2.0},"a":1}`}},
			}},
		},
		{
			name: "omitted config matches state without config",
			state: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
			}},
			config: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
			}},
		},
		{
			name: "empty config matches empty json object",
			state: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{}`}},
			}},
			config: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": ""}},
			}},
		},
		{
			name: "version change is in place",
			state: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
			}},
			config: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "2.0.0",
			}},
			wantChanged: true,
		},
		{
			name: "config change is in place",
			state: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"a":1}`}},
			}},
			config: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"a":2}`}},
			}},
			wantChanged: true,
		},
		{
			name: "component removal is in place",
			state: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
			}},
			config:      []interface{}{},
			wantChanged: true,
		},
		{
			name:  "component addition is in place",
			state: []interface{}{},
			config: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
			}},
			wantChanged: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := nodePoolComponentsStateData(t, tt.state)
			cfg := map[string]interface{}{
				"cluster_id":      "c1",
				"node_components": tt.config,
			}
			diff, err := resource.Diff(context.Background(), nodePoolComponentsState(t, d), terraform.NewResourceConfigRaw(cfg), nil)
			require.NoError(t, err)
			if diff != nil {
				requiresNew := make([]string, 0)
				for key, attr := range diff.Attributes {
					if attr.RequiresNew {
						requiresNew = append(requiresNew, key)
					}
				}
				assert.False(t, diff.RequiresNew(), "node component changes must not recreate the node pool; requiresNew=%v attrs=%#v", requiresNew, diff.Attributes)
			}
			changed := false
			if diff != nil {
				for key := range diff.Attributes {
					if strings.HasPrefix(key, "node_components") {
						changed = true
					}
				}
			}
			assert.Equal(t, tt.wantChanged, changed)
		})
	}
}

func TestUnitNodePoolComponentReadNodeComponents(t *testing.T) {
	tests := []struct {
		name      string
		state     []interface{}
		response  map[string]interface{}
		wantNames []string
		wantConf  map[string]string
	}{
		{
			name: "keeps managed order and fields and ignores unmanaged and missing components",
			state: []interface{}{
				map[string]interface{}{
					"name": "managed-with-config", "version": "1.0.0",
					"config": []interface{}{map[string]interface{}{"custom_config": `{"a":1}`}},
				},
				map[string]interface{}{"name": "managed-version-only", "version": "1.0.0"},
				map[string]interface{}{"name": "managed-missing", "version": "1.0.0"},
			},
			response: map[string]interface{}{
				"node_components": []interface{}{
					map[string]interface{}{
						"name": "managed-version-only", "version": "2.0.0",
						"config": map[string]interface{}{"custom_config": map[string]interface{}{"remote": "default"}},
					},
					map[string]interface{}{
						"name": "managed-with-config", "version": "1.1.0",
						"config": map[string]interface{}{"custom_config": map[string]interface{}{
							"b": map[string]interface{}{"c": true}, "a": json.Number("1"),
						}},
					},
					map[string]interface{}{"name": "unmanaged", "version": "9.0.0"},
				},
			},
			wantNames: []string{"managed-with-config", "managed-version-only"},
			wantConf: map[string]string{
				"managed-with-config": `{"a":1,"b":{"c":true}}`,
			},
		},
		{
			name:  "import without managed names leaves node components empty",
			state: []interface{}{},
			response: map[string]interface{}{
				"node_components": []interface{}{
					map[string]interface{}{"name": "remote-default", "version": "1.0.0"},
				},
			},
			wantNames: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newCSRoaTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/clusters/c1/nodepools/np1", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				response := map[string]interface{}{
					"nodepool_info": map[string]interface{}{
						"nodepool_id": "np1", "name": "test-node-pool", "type": "ess",
					},
				}
				if tt.response != nil {
					response["node_components"] = tt.response["node_components"]
				}
				_ = json.NewEncoder(w).Encode(response)
			})
			d := nodePoolComponentsStateData(t, tt.state)
			require.NoError(t, resourceAckNodepoolRead(d, client))

			components := d.Get("node_components").([]interface{})
			gotNames := make([]string, 0, len(components))
			for i, raw := range components {
				component := raw.(map[string]interface{})
				name := component["name"].(string)
				gotNames = append(gotNames, name)
				prefix := fmt.Sprintf("node_components.%d", i)
				if want, ok := tt.wantConf[name]; ok {
					configs := d.Get(prefix + ".config").([]interface{})
					require.Len(t, configs, 1)
					assert.Equal(t, want, configs[0].(map[string]interface{})["custom_config"])
				} else {
					assert.Equal(t, 0, d.Get(prefix+".config.#").(int))
				}
			}
			assert.Equal(t, tt.wantNames, gotNames)
		})
	}
}
