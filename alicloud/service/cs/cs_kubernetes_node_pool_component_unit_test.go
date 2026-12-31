package cs

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitNodePoolComponentCustomConfig(t *testing.T) {
	tests := []struct {
		name        string
		oldConfig   string
		newConfig   string
		wantEqual   bool
		validateErr bool
	}{
		{
			name:      "same object with different key order and whitespace",
			oldConfig: `{"a":1, "b":{"c":true}}`,
			newConfig: `{"b":{"c":true},"a":1}`,
			wantEqual: true,
		},
		{
			name:      "numeric decimal representation is equivalent",
			oldConfig: `{"n":1}`,
			newConfig: `{"n":1.0}`,
			wantEqual: true,
		},
		{
			name:      "large integer precision is preserved",
			oldConfig: `{"n":9007199254740993}`,
			newConfig: `{"n":9007199254740992}`,
		},
		{
			name:        "string and number are different types",
			oldConfig:   `{"n":"1"}`,
			newConfig:   `{"n":1}`,
			validateErr: false,
		},
		{
			name:        "array order is significant",
			oldConfig:   `{"items":[1,2]}`,
			newConfig:   `{"items":[2,1]}`,
			validateErr: false,
		},
		{
			name:        "top level null is rejected",
			oldConfig:   `null`,
			newConfig:   `{}`,
			validateErr: true,
		},
		{
			name:        "top level array is rejected",
			oldConfig:   `[]`,
			newConfig:   `{}`,
			validateErr: true,
		},
		{
			name:        "top level scalar is rejected",
			oldConfig:   `"value"`,
			newConfig:   `{}`,
			validateErr: true,
		},
		{
			name:        "trailing json value is rejected",
			oldConfig:   `{}{}`,
			newConfig:   `{}`,
			validateErr: true,
		},
		{
			name:        "invalid json is rejected",
			oldConfig:   `{"a":`,
			newConfig:   `{}`,
			validateErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldValue, oldErr := parseNodePoolComponentCustomConfig(tt.oldConfig)
			newValue, newErr := parseNodePoolComponentCustomConfig(tt.newConfig)
			if tt.validateErr {
				assert.Error(t, oldErr)
				return
			}
			require.NoError(t, oldErr)
			require.NoError(t, newErr)
			assert.Equal(t, tt.wantEqual, nodePoolComponentConfigsEqual(oldValue, newValue))
		})
	}
}

func TestUnitParseNodePoolComponents(t *testing.T) {
	tests := []struct {
		name    string
		raw     interface{}
		want    []nodePoolComponent
		wantErr bool
	}{
		{
			name: "nil and empty input returns empty list",
			raw:  nil,
			want: []nodePoolComponent{},
		},
		{
			name: "component without config",
			raw: []interface{}{map[string]interface{}{
				"name":    "component-a",
				"version": "1.0.0",
				"config":  []interface{}{},
			}},
			want: []nodePoolComponent{{Name: "component-a", Version: "1.0.0"}},
		},
		{
			name: "component with custom config",
			raw: []interface{}{map[string]interface{}{
				"name":    "component-a",
				"version": "1.0.0",
				"config": []interface{}{map[string]interface{}{
					"custom_config": `{"enabled":true,"nested":{"count":2}}`,
				}},
			}},
			want: []nodePoolComponent{{
				Name:         "component-a",
				Version:      "1.0.0",
				HasConfig:    true,
				CustomConfig: map[string]interface{}{"enabled": true, "nested": map[string]interface{}{"count": json.Number("2")}},
			}},
		},
		{
			name: "empty config block is managed as empty object",
			raw: []interface{}{map[string]interface{}{
				"name":    "component-a",
				"version": "1.0.0",
				"config": []interface{}{map[string]interface{}{
					"custom_config": "",
				}},
			}},
			want: []nodePoolComponent{{
				Name:         "component-a",
				Version:      "1.0.0",
				HasConfig:    true,
				CustomConfig: map[string]interface{}{},
			}},
		},
		{
			name: "empty name is rejected",
			raw: []interface{}{map[string]interface{}{
				"name":    "",
				"version": "1.0.0",
			}},
			wantErr: true,
		},
		{
			name: "empty version is rejected",
			raw: []interface{}{map[string]interface{}{
				"name":    "component-a",
				"version": "",
			}},
			wantErr: true,
		},
		{
			name: "duplicate name is rejected",
			raw: []interface{}{
				map[string]interface{}{"name": "component-a", "version": "1.0.0"},
				map[string]interface{}{"name": "component-a", "version": "2.0.0"},
			},
			wantErr: true,
		},
		{
			name: "invalid custom config is rejected",
			raw: []interface{}{map[string]interface{}{
				"name":    "component-a",
				"version": "1.0.0",
				"config": []interface{}{map[string]interface{}{
					"custom_config": `[]`,
				}},
			}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNodePoolComponents(tt.raw)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestUnitExpandNodePoolComponents(t *testing.T) {
	raw := []interface{}{
		map[string]interface{}{
			"name":    "component-a",
			"version": "1.0.0",
		},
		map[string]interface{}{
			"name":    "component-b",
			"version": "2.0.0",
			"config": []interface{}{map[string]interface{}{
				"custom_config": `{"n":9007199254740993}`,
			}},
		},
	}
	got, err := expandNodePoolComponents(raw)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "component-a", got[0]["name"])
	assert.Equal(t, "1.0.0", got[0]["version"])
	_, hasConfig := got[0]["config"]
	assert.False(t, hasConfig)
	assert.Equal(t, "component-b", got[1]["name"])
	assert.Equal(t, map[string]interface{}{
		"custom_config": map[string]interface{}{"n": json.Number("9007199254740993")},
	}, got[1]["config"])
}

func TestUnitDiffNodePoolComponents(t *testing.T) {
	tests := []struct {
		name    string
		oldRaw  interface{}
		newRaw  interface{}
		want    nodePoolComponentChanges
		wantErr bool
	}{
		{
			name: "add component",
			newRaw: []interface{}{map[string]interface{}{
				"name":    "component-a",
				"version": "1.0.0",
			}},
			want: nodePoolComponentChanges{Add: []nodePoolComponent{{Name: "component-a", Version: "1.0.0"}}},
		},
		{
			name: "remove component",
			oldRaw: []interface{}{map[string]interface{}{
				"name":    "component-a",
				"version": "1.0.0",
			}},
			want: nodePoolComponentChanges{Remove: []string{"component-a"}},
		},
		{
			name: "version update",
			oldRaw: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
			}},
			newRaw: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "2.0.0",
			}},
			want: nodePoolComponentChanges{Update: []nodePoolComponentUpdate{{
				Old: nodePoolComponent{Name: "component-a", Version: "1.0.0"},
				New: nodePoolComponent{Name: "component-a", Version: "2.0.0"},
			}}},
		},
		{
			name: "equivalent json config has no changes",
			oldRaw: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"a":1,"b":2}`}},
			}},
			newRaw: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"b":2.0,"a":1}`}},
			}},
			want: nodePoolComponentChanges{},
		},
		{
			name: "config update",
			oldRaw: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"a":1}`}},
			}},
			newRaw: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"a":2}`}},
			}},
			want: nodePoolComponentChanges{Update: []nodePoolComponentUpdate{{
				Old: nodePoolComponent{Name: "component-a", Version: "1.0.0", HasConfig: true, CustomConfig: map[string]interface{}{"a": json.Number("1")}},
				New: nodePoolComponent{Name: "component-a", Version: "1.0.0", HasConfig: true, CustomConfig: map[string]interface{}{"a": json.Number("2")}},
			}}},
		},
		{
			name: "removing config marks update",
			oldRaw: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
				"config": []interface{}{map[string]interface{}{"custom_config": `{"a":1}`}},
			}},
			newRaw: []interface{}{map[string]interface{}{
				"name": "component-a", "version": "1.0.0",
			}},
			want: nodePoolComponentChanges{Update: []nodePoolComponentUpdate{{
				Old: nodePoolComponent{Name: "component-a", Version: "1.0.0", HasConfig: true, CustomConfig: map[string]interface{}{"a": json.Number("1")}},
				New: nodePoolComponent{Name: "component-a", Version: "1.0.0"},
			}}},
		},
		{
			name: "reorder has no changes",
			oldRaw: []interface{}{
				map[string]interface{}{"name": "component-a", "version": "1.0.0"},
				map[string]interface{}{"name": "component-b", "version": "1.0.0"},
			},
			newRaw: []interface{}{
				map[string]interface{}{"name": "component-b", "version": "1.0.0"},
				map[string]interface{}{"name": "component-a", "version": "1.0.0"},
			},
			want: nodePoolComponentChanges{},
		},
		{
			name: "mixed changes preserve new order for add and update and old order for remove",
			oldRaw: []interface{}{
				map[string]interface{}{"name": "remove-first", "version": "1.0.0"},
				map[string]interface{}{"name": "update", "version": "1.0.0"},
				map[string]interface{}{"name": "remove-second", "version": "1.0.0"},
			},
			newRaw: []interface{}{
				map[string]interface{}{"name": "add", "version": "1.0.0"},
				map[string]interface{}{"name": "update", "version": "2.0.0"},
			},
			want: nodePoolComponentChanges{
				Add: []nodePoolComponent{{Name: "add", Version: "1.0.0"}},
				Update: []nodePoolComponentUpdate{{
					Old: nodePoolComponent{Name: "update", Version: "1.0.0"},
					New: nodePoolComponent{Name: "update", Version: "2.0.0"},
				}},
				Remove: []string{"remove-first", "remove-second"},
			},
		},
		{
			name: "duplicate new name is rejected",
			newRaw: []interface{}{
				map[string]interface{}{"name": "component-a", "version": "1.0.0"},
				map[string]interface{}{"name": "component-a", "version": "2.0.0"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := diffNodePoolComponents(tt.oldRaw, tt.newRaw)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestUnitNodePoolComponentUpdatePayload(t *testing.T) {
	tests := []struct {
		name   string
		update nodePoolComponentUpdate
		want   map[string]interface{}
	}{
		{
			name: "version-only update omits config",
			update: nodePoolComponentUpdate{
				Old: nodePoolComponent{Name: "component-a", Version: "1.0.0"},
				New: nodePoolComponent{Name: "component-a", Version: "2.0.0"},
			},
			want: map[string]interface{}{"version": "2.0.0"},
		},
		{
			name: "config update sends new object",
			update: nodePoolComponentUpdate{
				Old: nodePoolComponent{Name: "component-a", Version: "1.0.0", HasConfig: true, CustomConfig: map[string]interface{}{"a": json.Number("1")}},
				New: nodePoolComponent{Name: "component-a", Version: "1.0.0", HasConfig: true, CustomConfig: map[string]interface{}{"a": json.Number("2")}},
			},
			want: map[string]interface{}{
				"version": "1.0.0",
				"config":  map[string]interface{}{"custom_config": map[string]interface{}{"a": json.Number("2")}},
			},
		},
		{
			name: "removing config sends empty object",
			update: nodePoolComponentUpdate{
				Old: nodePoolComponent{Name: "component-a", Version: "1.0.0", HasConfig: true, CustomConfig: map[string]interface{}{"a": json.Number("1")}},
				New: nodePoolComponent{Name: "component-a", Version: "1.0.0"},
			},
			want: map[string]interface{}{
				"version": "1.0.0",
				"config":  map[string]interface{}{"custom_config": map[string]interface{}{}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, nodePoolComponentUpdatePayload(tt.update))
		})
	}
}

func TestUnitNodePoolComponentSchema(t *testing.T) {
	resource := ResourceAckNodepool()
	componentSchema := resource.Schema["node_components"]
	require.NotNil(t, componentSchema)
	assert.Equal(t, schema.TypeList, componentSchema.Type)
	assert.True(t, componentSchema.Optional)
	assert.False(t, componentSchema.Computed)
	assert.False(t, componentSchema.ForceNew)

	elem := componentSchema.Elem.(*schema.Resource).Schema
	assert.Equal(t, schema.TypeString, elem["name"].Type)
	assert.True(t, elem["name"].Required)
	assert.Equal(t, schema.TypeString, elem["version"].Type)
	assert.True(t, elem["version"].Required)
	assert.False(t, elem["version"].ForceNew)

	config := elem["config"]
	assert.Equal(t, schema.TypeList, config.Type)
	assert.True(t, config.Optional)
	assert.False(t, config.Computed)
	assert.False(t, config.ForceNew)
	assert.Equal(t, 1, config.MaxItems)

	customConfig := config.Elem.(*schema.Resource).Schema["custom_config"]
	require.NotNil(t, customConfig)
	assert.Equal(t, schema.TypeString, customConfig.Type)
	assert.True(t, customConfig.Optional)
	assert.False(t, customConfig.Computed)
	assert.False(t, customConfig.ForceNew)
	assert.NotNil(t, customConfig.ValidateFunc)
	assert.NotNil(t, customConfig.DiffSuppressFunc)

	_, errors := validateNodePoolComponentCustomConfig(`{"nested":{"enabled":true}}`, "custom_config")
	assert.Empty(t, errors)
	_, errors = validateNodePoolComponentCustomConfig(`[]`, "custom_config")
	assert.NotEmpty(t, errors)
}

func TestUnitNodePoolComponentConfigDiffSuppress(t *testing.T) {
	tests := []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{name: "equivalent objects", old: `{"a":1,"b":2}`, new: `{"b":2.0,"a":1}`, want: true},
		{name: "empty matches empty object", old: "", new: `{}`, want: true},
		{name: "type difference is a diff", old: `{"a":"1"}`, new: `{"a":1}`},
		{name: "invalid json is a diff", old: `{"a":1}`, new: `invalid`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, nodePoolComponentConfigDiffSuppress("", tt.old, tt.new, nil))
		})
	}
}

func unitNodePoolComponentConfigRaw(customConfig string) cty.Value {
	return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		"custom_config": cty.StringVal(customConfig),
	})})
}

func unitNodePoolComponentRaw(name, version string, config cty.Value) cty.Value {
	attrs := map[string]cty.Value{
		"name":    cty.StringVal(name),
		"version": cty.StringVal(version),
	}
	if !config.IsNull() {
		attrs["config"] = config
	}
	return cty.ObjectVal(attrs)
}

func unitNodePoolComponentsRaw(items ...cty.Value) cty.Value {
	return cty.ListVal(items)
}

func unitNodePoolRawConfigWithComponents(components cty.Value, extra map[string]cty.Value) cty.Value {
	attrs := map[string]cty.Value{"node_components": components}
	for key, value := range extra {
		attrs[key] = value
	}
	return cty.ObjectVal(attrs)
}

func TestUnitValidateNodePoolNodeComponentsConfig(t *testing.T) {
	nullConfig := cty.NullVal(cty.List(cty.Object(map[string]cty.Type{"custom_config": cty.String})))
	emptyOldConfig := cty.ListVal([]cty.Value{cty.EmptyObjectVal})
	componentWithConfig := unitNodePoolComponentConfigRaw(`{}`)
	componentWithoutConfig := cty.NullVal(cty.List(cty.Object(map[string]cty.Type{"custom_config": cty.String})))

	tests := []struct {
		name      string
		raw       cty.Value
		wantError int
	}{
		{
			name: "no components",
			raw:  cty.ObjectVal(map[string]cty.Value{}),
		},
		{
			name: "unique names",
			raw: unitNodePoolRawConfigWithComponents(unitNodePoolComponentsRaw(
				unitNodePoolComponentRaw("component-a", "1.0.0", componentWithoutConfig),
				unitNodePoolComponentRaw("component-b", "1.0.0", componentWithoutConfig),
			), nil),
		},
		{
			name: "duplicate names rejected",
			raw: unitNodePoolRawConfigWithComponents(unitNodePoolComponentsRaw(
				unitNodePoolComponentRaw("component-a", "1.0.0", componentWithoutConfig),
				unitNodePoolComponentRaw("component-a", "2.0.0", componentWithoutConfig),
			), nil),
			wantError: 1,
		},
		{
			name: "kubelet config conflicts with kubelet component config",
			raw: unitNodePoolRawConfigWithComponents(unitNodePoolComponentsRaw(
				unitNodePoolComponentRaw("kubelet", "1.0.0", componentWithConfig),
			), map[string]cty.Value{"kubelet_configuration": emptyOldConfig}),
			wantError: 1,
		},
		{
			name: "kubelet version-only does not conflict with kubelet_configuration",
			raw: unitNodePoolRawConfigWithComponents(unitNodePoolComponentsRaw(
				unitNodePoolComponentRaw("kubelet", "1.0.0", nullConfig),
			), map[string]cty.Value{"kubelet_configuration": emptyOldConfig}),
		},
		{
			name: "containerd config conflicts with containerd_config",
			raw: unitNodePoolRawConfigWithComponents(unitNodePoolComponentsRaw(
				unitNodePoolComponentRaw("containerd", "1.0.0", componentWithConfig),
			), map[string]cty.Value{"containerd_config": emptyOldConfig}),
			wantError: 1,
		},
		{
			name: "other component config does not conflict with old config fields",
			raw: unitNodePoolRawConfigWithComponents(unitNodePoolComponentsRaw(
				unitNodePoolComponentRaw("component-a", "1.0.0", componentWithConfig),
			), map[string]cty.Value{"kubelet_configuration": emptyOldConfig, "containerd_config": emptyOldConfig}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &schema.ValidateResourceConfigFuncResponse{}
			validateNodePoolNodeComponentsConfig()(context.Background(), schema.ValidateResourceConfigFuncRequest{RawConfig: tt.raw}, resp)
			require.Len(t, resp.Diagnostics, tt.wantError)
			for _, diagnostic := range resp.Diagnostics {
				assert.Equal(t, diag.Error, diagnostic.Severity)
			}
		})
	}
}

func TestUnitParseNodePoolComponentTaskID(t *testing.T) {
	tests := []struct {
		name     string
		response map[string]interface{}
		want     string
		wantErr  bool
	}{
		{name: "missing task_id", response: map[string]interface{}{}, wantErr: true},
		{name: "empty task_id", response: map[string]interface{}{"task_id": ""}, wantErr: true},
		{name: "non-string task_id", response: map[string]interface{}{"task_id": 1}, wantErr: true},
		{name: "valid task_id", response: map[string]interface{}{"task_id": "T-1"}, want: "T-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNodePoolComponentTaskID(tt.response)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

type nodePoolComponentOperatorCall struct {
	action     string
	name       string
	components []map[string]interface{}
	payload    map[string]interface{}
	deadline   time.Time
}

type fakeNodePoolComponentOperator struct {
	calls     []nodePoolComponentOperatorCall
	createErr error
	updateErr error
	deleteErr error
}

func (f *fakeNodePoolComponentOperator) CreateInstances(_ *schema.ResourceData, components []map[string]interface{}, deadline time.Time) error {
	f.calls = append(f.calls, nodePoolComponentOperatorCall{action: "create", components: components, deadline: deadline})
	return f.createErr
}

func (f *fakeNodePoolComponentOperator) UpdateInstance(_ *schema.ResourceData, name string, payload map[string]interface{}, deadline time.Time) error {
	f.calls = append(f.calls, nodePoolComponentOperatorCall{action: "update", name: name, payload: payload, deadline: deadline})
	return f.updateErr
}

func (f *fakeNodePoolComponentOperator) DeleteInstance(_ *schema.ResourceData, name string, deadline time.Time) error {
	f.calls = append(f.calls, nodePoolComponentOperatorCall{action: "delete", name: name, deadline: deadline})
	return f.deleteErr
}

func TestUnitReconcileNodePoolComponents(t *testing.T) {
	oldRaw := []interface{}{
		map[string]interface{}{"name": "remove-first", "version": "1.0.0"},
		map[string]interface{}{
			"name": "update", "version": "1.0.0",
			"config": []interface{}{map[string]interface{}{"custom_config": `{"a":1}`}},
		},
		map[string]interface{}{"name": "remove-second", "version": "1.0.0"},
	}
	newRaw := []interface{}{
		map[string]interface{}{"name": "add-one", "version": "1.0.0"},
		map[string]interface{}{
			"name": "update", "version": "2.0.0",
			"config": []interface{}{map[string]interface{}{"custom_config": `{"a":2}`}},
		},
		map[string]interface{}{"name": "add-two", "version": "1.0.0"},
		map[string]interface{}{"name": "last", "version": "1.0.0"},
	}

	t.Run("install update remove are sequential and preserve action order", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, ResourceAckNodepool().Schema, map[string]interface{}{})
		operator := &fakeNodePoolComponentOperator{}
		deadline := time.Now().Add(time.Minute)
		require.NoError(t, reconcileNodePoolComponents(d, operator, oldRaw, newRaw, deadline))
		require.Len(t, operator.calls, 4)
		assert.Equal(t, "create", operator.calls[0].action)
		assert.Equal(t, []map[string]interface{}{
			{"name": "add-one", "version": "1.0.0"},
			{"name": "add-two", "version": "1.0.0"},
			{"name": "last", "version": "1.0.0"},
		}, operator.calls[0].components)
		assert.Equal(t, "update", operator.calls[1].action)
		assert.Equal(t, "update", operator.calls[1].name)
		assert.Equal(t, map[string]interface{}{
			"version": "2.0.0",
			"config": map[string]interface{}{
				"custom_config": map[string]interface{}{"a": json.Number("2")},
			},
		}, operator.calls[1].payload)
		assert.Equal(t, "delete", operator.calls[2].action)
		assert.Equal(t, "remove-first", operator.calls[2].name)
		assert.Equal(t, "delete", operator.calls[3].action)
		assert.Equal(t, "remove-second", operator.calls[3].name)
		for _, call := range operator.calls {
			assert.Equal(t, deadline, call.deadline)
		}
	})

	t.Run("no changes makes no calls", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, ResourceAckNodepool().Schema, map[string]interface{}{})
		operator := &fakeNodePoolComponentOperator{}
		require.NoError(t, reconcileNodePoolComponents(d, operator, oldRaw, oldRaw, time.Now().Add(time.Minute)))
		assert.Empty(t, operator.calls)
	})

	t.Run("install failure stops later actions", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, ResourceAckNodepool().Schema, map[string]interface{}{})
		operator := &fakeNodePoolComponentOperator{createErr: errors.New("install failed")}
		err := reconcileNodePoolComponents(d, operator, oldRaw, newRaw, time.Now().Add(time.Minute))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "install failed")
		require.Len(t, operator.calls, 1)
		assert.Equal(t, "create", operator.calls[0].action)
	})

	t.Run("update failure stops before removals", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, ResourceAckNodepool().Schema, map[string]interface{}{})
		operator := &fakeNodePoolComponentOperator{updateErr: errors.New("update failed")}
		err := reconcileNodePoolComponents(d, operator, oldRaw, newRaw, time.Now().Add(time.Minute))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "update failed")
		require.Len(t, operator.calls, 2)
		assert.Equal(t, "update", operator.calls[1].action)
	})

	t.Run("expired deadline prevents requests", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, ResourceAckNodepool().Schema, map[string]interface{}{})
		operator := &fakeNodePoolComponentOperator{}
		err := reconcileNodePoolComponents(d, operator, oldRaw, newRaw, time.Now().Add(-time.Second))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "timeout")
		assert.Empty(t, operator.calls)
	})
}

func TestUnitFlattenNodePoolComponents(t *testing.T) {
	raw := []interface{}{
		map[string]interface{}{
			"name":    "component-b",
			"version": "2.0.0",
			"config":  map[string]interface{}{"custom_config": map[string]interface{}{"remote": json.Number("2")}},
		},
		map[string]interface{}{
			"name":    "component-c",
			"version": "1.0.0",
		},
		map[string]interface{}{
			"name":    "component-a",
			"version": "1.0.0",
			"config":  map[string]interface{}{"custom_config": map[string]interface{}{"nested": map[string]interface{}{"enabled": true}}},
		},
	}
	tests := []struct {
		name    string
		raw     interface{}
		managed []nodePoolComponent
		want    []map[string]interface{}
	}{
		{
			name:    "no managed components ignores all remote components",
			raw:     raw,
			managed: nil,
			want:    []map[string]interface{}{},
		},
		{
			name: "managed order and config scope are preserved",
			raw:  raw,
			managed: []nodePoolComponent{
				{Name: "component-a", Version: "1.0.0", HasConfig: true, CustomConfig: map[string]interface{}{"ignored": true}},
				{Name: "component-b", Version: "2.0.0"},
				{Name: "missing", Version: "1.0.0"},
			},
			want: []map[string]interface{}{
				{
					"name":    "component-a",
					"version": "1.0.0",
					"config": []interface{}{map[string]interface{}{
						"custom_config": `{"nested":{"enabled":true}}`,
					}},
				},
				{
					"name":    "component-b",
					"version": "2.0.0",
				},
			},
		},
		{
			name: "managed empty config remains an empty config block",
			raw: []interface{}{map[string]interface{}{
				"name":    "component-a",
				"version": "1.0.0",
			}},
			managed: []nodePoolComponent{
				{Name: "component-a", Version: "1.0.0", HasConfig: true, CustomConfig: map[string]interface{}{}},
			},
			want: []map[string]interface{}{{
				"name":    "component-a",
				"version": "1.0.0",
				"config": []interface{}{map[string]interface{}{
					"custom_config": `{}`,
				}},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := flattenNodePoolComponents(tt.raw, tt.managed)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
