package rkvstore

import (
	"context"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitKvstoreCommunityBackupLogPlan(t *testing.T) {
	r := ResourceAliCloudKvstoreInstance()
	for _, tc := range []struct {
		class   string
		ignored bool
	}{
		{"redis.shard.large.ce", true},
		{"redis.shard.with.proxy.small.ce", true},
		{"redis.amber.master.small.multithread", false},
	} {
		t.Run(tc.class, func(t *testing.T) {
			raw := cty.ObjectVal(map[string]cty.Value{
				"instance_class":    cty.StringVal(tc.class),
				"enable_backup_log": cty.NumberIntVal(1),
			})
			var resp schema.ValidateResourceConfigFuncResponse
			for _, validate := range r.ValidateRawResourceConfigFuncs {
				validate(t.Context(), schema.ValidateResourceConfigFuncRequest{RawConfig: raw}, &resp)
			}
			if tc.ignored {
				if len(resp.Diagnostics) != 1 || resp.Diagnostics[0].Severity != diag.Warning ||
					!resp.Diagnostics[0].AttributePath.Equals(cty.GetAttrPath("enable_backup_log")) {
					t.Errorf("expected a warning for enable_backup_log, got %v", resp.Diagnostics)
				}
			} else if len(resp.Diagnostics) != 0 {
				t.Errorf("unexpected diagnostics: %v", resp.Diagnostics)
			}

			// Read reports the actual cloud value, even if the configuration asks for 1.
			data := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"instance_class": tc.class})
			data.SetId("test-instance")
			if err := data.Set("enable_backup_log", 0); err != nil {
				t.Fatal(err)
			}
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"instance_class": tc.class, "enable_backup_log": 1,
			})
			diff, err := r.Diff(t.Context(), data.State(), config, nil)
			if err != nil {
				t.Fatal(err)
			}
			if changed := diff != nil && diff.Attributes["enable_backup_log"] != nil; changed == tc.ignored {
				t.Errorf("enable_backup_log changed = %t, want %t", changed, !tc.ignored)
			}
		})
	}
}

func TestUnitKvstoreBackupPolicyRequest(t *testing.T) {
	const community = "redis.shard.large.ce"
	const enterprise = "redis.amber.master.small.multithread"
	for _, tc := range []struct {
		name, class string
		flag        interface{}
		schedule    bool
		wantRequest bool
		wantFlag    string
	}{
		{"community flag alone", community, 1, false, false, ""},
		{"community schedule without flag", community, 1, true, true, ""},
		{"enterprise enable", enterprise, 1, false, true, "1"},
		{"enterprise disable", enterprise, 0, false, true, "0"},
		{"enterprise omitted", enterprise, nil, false, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := ResourceAliCloudKvstoreInstance()
			config := map[string]interface{}{"instance_class": tc.class}
			if tc.flag != nil {
				config["enable_backup_log"] = tc.flag
			}
			if tc.schedule {
				config["backup_period"] = []interface{}{"Wednesday"}
				config["backup_time"] = "10:00Z-11:00Z"
			}
			// Exercise the create-time request even when the planned flag was
			// supplied before the instance class became known.
			r.CustomizeDiff = nil
			called := false
			r.Create = func(d *schema.ResourceData, _ interface{}) error {
				called = true
				d.SetId("test-instance")
				req := kvstoreBackupPolicyRequest(d)
				if (req != nil) != tc.wantRequest {
					t.Fatalf("ModifyBackupPolicy request present = %t, want %t", req != nil, tc.wantRequest)
				}
				if req != nil && string(req.EnableBackupLog) != tc.wantFlag {
					t.Errorf("EnableBackupLog = %q, want %q", req.EnableBackupLog, tc.wantFlag)
				}
				if tc.schedule && (req.PreferredBackupPeriod != "Wednesday" || req.PreferredBackupTime != "10:00Z-11:00Z") {
					t.Error("lost the configured backup schedule")
				}
				return nil
			}
			diff, err := r.Diff(t.Context(), nil, terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, diagnostics := r.Apply(t.Context(), nil, diff, nil); diagnostics.HasError() || !called {
				t.Fatalf("create did not complete: %v", diagnostics)
			}
		})
	}
}

func TestUnitKvstoreBackupLogUnknownClass(t *testing.T) {
	// Terraform can resolve the instance class from another resource during
	// apply. A known 1 in the initial plan would conflict with a .ce result.
	const unknown = "74D93920-ED26-11E3-AC10-0800200C9A66" // SDK v2 unknown value
	r := ResourceAliCloudKvstoreInstance()
	diff, err := r.Diff(t.Context(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"instance_class": unknown, "enable_backup_log": 1,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	if flag := diff.Attributes["enable_backup_log"]; flag == nil || !flag.NewComputed {
		t.Fatalf("expected a deferred enable_backup_log, got %#v", flag)
	}
}

func kvstoreBandwidthTestRawConfig(t *testing.T, overrides map[string]cty.Value) cty.Value {
	t.Helper()
	block := ResourceAliCloudKvstoreInstance().CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range overrides {
		attrs[name] = value
	}
	return cty.ObjectVal(attrs)
}

func kvstoreBandwidthTestAdditionalEntry(t *testing.T, nodeID string, bandwidth int) cty.Value {
	t.Helper()
	block := ResourceAliCloudKvstoreInstance().CoreConfigSchema()
	elemType := block.ImpliedType().AttributeTypes()["additional_bandwidth"].ElementType()
	attrs := map[string]cty.Value{}
	for name, attrType := range elemType.AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["node_id"] = cty.StringVal(nodeID)
	attrs["bandwidth"] = cty.NumberIntVal(int64(bandwidth))
	return cty.ObjectVal(attrs)
}

func TestUnitKvstoreBandwidthArgumentsValidation(t *testing.T) {
	r := ResourceAliCloudKvstoreInstance()
	assert.Empty(t, r.Schema["bandwidth"].ConflictsWith, "bandwidth must stay configurable together with additional_bandwidth")
	assert.Empty(t, r.Schema["additional_bandwidth"].ConflictsWith, "additional_bandwidth must stay configurable together with bandwidth")

	cases := []struct {
		name   string
		config map[string]interface{}
	}{
		{
			name: "both configured",
			config: map[string]interface{}{
				"bandwidth": 96,
				"additional_bandwidth": []interface{}{
					map[string]interface{}{"node_id": "db-0", "bandwidth": 10},
				},
			},
		},
		{
			name:   "bandwidth only",
			config: map[string]interface{}{"bandwidth": 96},
		},
		{
			name: "additional only",
			config: map[string]interface{}{
				"additional_bandwidth": []interface{}{
					map[string]interface{}{"node_id": "db-0", "bandwidth": 10},
				},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diags := r.Validate(terraform.NewResourceConfigRaw(tc.config))
			if diags.HasError() {
				t.Fatalf("the accepted configuration domain must not be narrowed, got diagnostics: %v", diags)
			}
		})
	}
}

func TestUnitKvstoreBandwidthAdditionalBandwidthConfigured(t *testing.T) {
	r := ResourceAliCloudKvstoreInstance()
	block := r.CoreConfigSchema()
	additionalType := block.ImpliedType().AttributeTypes()["additional_bandwidth"]

	both := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
		"bandwidth":            cty.NumberIntVal(96),
		"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 10)}),
	})
	bandwidthOnly := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{"bandwidth": cty.NumberIntVal(96)})
	emptyAdditional := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
		"bandwidth":            cty.NumberIntVal(96),
		"additional_bandwidth": cty.SetValEmpty(additionalType.ElementType()),
	})
	unknownAdditional := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
		"bandwidth":            cty.NumberIntVal(96),
		"additional_bandwidth": cty.UnknownVal(additionalType),
	})
	nullConfig := cty.NullVal(block.ImpliedType())

	cases := []struct {
		name       string
		raw        cty.Value
		configured bool
	}{
		{name: "both configured", raw: both, configured: true},
		{name: "bandwidth only", raw: bandwidthOnly, configured: false},
		{name: "empty additional set", raw: emptyAdditional, configured: false},
		{name: "unknown additional set", raw: unknownAdditional, configured: false},
		{name: "no raw config", raw: nullConfig, configured: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := &terraform.InstanceState{ID: "r-test", RawConfig: tc.raw}
			d, err := schema.InternalMap(r.Schema).Data(state, nil)
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, tc.configured, additionalBandwidthConfigured(d))
		})
	}
}

func TestUnitKvstoreBandwidthAdditionalBandwidthPlan(t *testing.T) {
	r := ResourceAliCloudKvstoreInstance()
	block := r.CoreConfigSchema()
	additionalType := block.ImpliedType().AttributeTypes()["additional_bandwidth"]
	priorState := func(attrs map[string]interface{}, raw cty.Value) *terraform.InstanceState {
		data := schema.TestResourceDataRaw(t, r.Schema, attrs)
		data.SetId("r-test")
		state := data.State()
		state.RawConfig = raw
		return state
	}
	additionalAttrs := func(additionalBandwidth, bandwidth int) map[string]interface{} {
		return map[string]interface{}{
			"additional_bandwidth": []interface{}{
				map[string]interface{}{"node_id": "db-0", "bandwidth": additionalBandwidth},
			},
			"bandwidth": bandwidth,
		}
	}

	steadyRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
		"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 10)}),
	})
	changedRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
		"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 30)}),
	})
	bandwidthOnlyRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{"bandwidth": cty.NumberIntVal(96)})

	t.Run("steady additional_bandwidth config plans no bandwidth diff", func(t *testing.T) {
		diff, err := r.Diff(context.Background(), priorState(additionalAttrs(10, 116), steadyRaw), terraform.NewResourceConfigShimmed(steadyRaw, block), nil)
		assert.NoError(t, err)
		if diff != nil {
			if attr, ok := diff.GetAttribute("bandwidth"); ok {
				t.Fatalf("bandwidth must not be planned for a steady additional_bandwidth config, got %#v", attr)
			}
		}
	})

	t.Run("node_type alias steady additional_bandwidth config plans no bandwidth diff", func(t *testing.T) {
		aliasRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
			"node_type":            cty.StringVal("MASTER_SLAVE"),
			"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 10)}),
		})
		attrs := additionalAttrs(10, 116)
		attrs["node_type"] = "double"
		diff, err := r.Diff(context.Background(), priorState(attrs, aliasRaw), terraform.NewResourceConfigShimmed(aliasRaw, block), nil)
		assert.NoError(t, err)
		if diff != nil {
			if attr, ok := diff.GetAttribute("bandwidth"); ok {
				t.Fatalf("bandwidth must not be planned for a steady additional_bandwidth config with a node_type alias, got %#v", attr)
			}
		}
	})

	t.Run("unrelated change keeps bandwidth untouched", func(t *testing.T) {
		nameRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
			"db_instance_name":     cty.StringVal("renamed"),
			"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 10)}),
		})
		attrs := additionalAttrs(10, 116)
		attrs["db_instance_name"] = "before"
		diff, err := r.Diff(context.Background(), priorState(attrs, nameRaw), terraform.NewResourceConfigShimmed(nameRaw, block), nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a diff for the renamed instance")
		}
		if attr, ok := diff.GetAttribute("bandwidth"); ok {
			t.Fatalf("an unrelated change must not mark bandwidth as computed, got %#v", attr)
		}
	})

	t.Run("changing additional_bandwidth marks bandwidth computed", func(t *testing.T) {
		diff, err := r.Diff(context.Background(), priorState(additionalAttrs(10, 116), changedRaw), terraform.NewResourceConfigShimmed(changedRaw, block), nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a diff when additional_bandwidth changes")
		}
		attr, ok := diff.GetAttribute("bandwidth")
		if !ok || !attr.NewComputed {
			t.Fatalf("bandwidth must be planned as computed when additional_bandwidth changes, got %#v", attr)
		}
	})

	t.Run("unknown additional_bandwidth with shard_count change marks bandwidth computed", func(t *testing.T) {
		shardRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
			"shard_count":          cty.NumberIntVal(3),
			"additional_bandwidth": cty.UnknownVal(additionalType),
		})
		attrs := additionalAttrs(10, 116)
		attrs["shard_count"] = 2
		diff, err := r.Diff(context.Background(), priorState(attrs, shardRaw), terraform.NewResourceConfigShimmed(shardRaw, block), nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a diff when shard_count changes with unknown additional_bandwidth")
		}
		attr, ok := diff.GetAttribute("bandwidth")
		if !ok || !attr.NewComputed {
			t.Fatalf("bandwidth must be planned as computed when shard_count changes and additional_bandwidth is unknown, got %#v", attr)
		}
	})

	t.Run("changing shard_count marks bandwidth computed", func(t *testing.T) {
		shardRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
			"shard_count":          cty.NumberIntVal(3),
			"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 10)}),
		})
		attrs := additionalAttrs(10, 116)
		attrs["shard_count"] = 2
		diff, err := r.Diff(context.Background(), priorState(attrs, shardRaw), terraform.NewResourceConfigShimmed(shardRaw, block), nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a diff when shard_count changes")
		}
		attr, ok := diff.GetAttribute("bandwidth")
		if !ok || !attr.NewComputed {
			t.Fatalf("bandwidth must be planned as computed when shard_count changes, got %#v", attr)
		}
	})

	bandwidthResetFields := []struct {
		name string
		old  string
		new  string
	}{
		{name: "zone_id", old: "cn-hangzhou-a", new: "cn-hangzhou-b"},
		{name: "availability_zone", old: "cn-hangzhou-a", new: "cn-hangzhou-b"},
		{name: "secondary_zone_id", old: "cn-hangzhou-c", new: "cn-hangzhou-d"},
		{name: "vswitch_id", old: "vsw-old", new: "vsw-new"},
		{name: "engine_version", old: "5.0", new: "6.0"},
	}
	for _, field := range bandwidthResetFields {
		t.Run("changing "+field.name+" marks bandwidth computed", func(t *testing.T) {
			raw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
				field.name:             cty.StringVal(field.new),
				"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 10)}),
			})
			attrs := additionalAttrs(10, 116)
			attrs[field.name] = field.old
			diff, err := r.Diff(context.Background(), priorState(attrs, raw), terraform.NewResourceConfigShimmed(raw, block), nil)
			assert.NoError(t, err)
			if diff == nil {
				t.Fatalf("expected a diff when %s changes", field.name)
			}
			attr, ok := diff.GetAttribute("bandwidth")
			if !ok || !attr.NewComputed {
				t.Fatalf("bandwidth must be planned as computed when %s changes, got %#v", field.name, attr)
			}
		})
	}

	t.Run("unknown additional_bandwidth keeps configured bandwidth plan", func(t *testing.T) {
		unknownRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
			"bandwidth":            cty.NumberIntVal(96),
			"additional_bandwidth": cty.UnknownVal(additionalType),
		})
		diff, err := r.Diff(context.Background(), priorState(map[string]interface{}{"bandwidth": 116}, unknownRaw), terraform.NewResourceConfigShimmed(unknownRaw, block), nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a diff for configured bandwidth when additional_bandwidth is unknown")
		}
		attr, ok := diff.GetAttribute("bandwidth")
		if !ok || attr.New != "96" || attr.NewComputed {
			t.Fatalf("configured bandwidth must be planned without being discarded while additional_bandwidth is unknown, got %#v", attr)
		}
	})

	t.Run("bandwidth alone still plans its change", func(t *testing.T) {
		diff, err := r.Diff(context.Background(), priorState(additionalAttrs(10, 116), bandwidthOnlyRaw), terraform.NewResourceConfigShimmed(bandwidthOnlyRaw, block), nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a bandwidth diff when only bandwidth is configured")
		}
		attr, ok := diff.GetAttribute("bandwidth")
		if !ok || attr.New != "96" {
			t.Fatalf("bandwidth change must be planned when additional_bandwidth is not configured, got %#v", attr)
		}
	})

	t.Run("create with additional_bandwidth marks bandwidth computed", func(t *testing.T) {
		state := &terraform.InstanceState{RawConfig: steadyRaw}
		diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigShimmed(steadyRaw, block), nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a diff for a new resource configured with additional_bandwidth")
		}
		attr, ok := diff.GetAttribute("bandwidth")
		if !ok || !attr.NewComputed {
			t.Fatalf("bandwidth must be planned as computed when created with additional_bandwidth, got %#v", attr)
		}
	})

	t.Run("create with unknown additional_bandwidth keeps configured bandwidth", func(t *testing.T) {
		unknownRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
			"bandwidth":            cty.NumberIntVal(96),
			"additional_bandwidth": cty.UnknownVal(additionalType),
		})
		state := &terraform.InstanceState{RawConfig: unknownRaw}
		diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigShimmed(unknownRaw, block), nil)
		assert.NoError(t, err)
		if diff == nil {
			t.Fatal("expected a diff for configured bandwidth when additional_bandwidth is unknown")
		}
		attr, ok := diff.GetAttribute("bandwidth")
		if !ok || attr.New != "96" || attr.NewComputed {
			t.Fatalf("configured bandwidth must not be planned as computed when additional_bandwidth is unknown, got %#v", attr)
		}
	})
}

func TestUnitKvstoreBandwidthUpdateDecision(t *testing.T) {
	r := ResourceAliCloudKvstoreInstance()
	block := r.CoreConfigSchema()
	additionalType := block.ImpliedType().AttributeTypes()["additional_bandwidth"]
	resourceData := func(raw cty.Value) *schema.ResourceData {
		state := &terraform.InstanceState{
			ID:         "r-test",
			Attributes: map[string]string{"id": "r-test", "bandwidth": "96"},
			RawConfig:  raw,
		}
		diff := &terraform.InstanceDiff{
			RawConfig: raw,
			Attributes: map[string]*terraform.ResourceAttrDiff{
				"bandwidth": {Old: "96", New: "200"},
			},
		}
		d, err := schema.InternalMap(r.Schema).Data(state, diff)
		assert.NoError(t, err)
		return d
	}

	bothRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
		"bandwidth":            cty.NumberIntVal(200),
		"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 10)}),
	})
	additionalOnlyRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
		"additional_bandwidth": cty.SetVal([]cty.Value{kvstoreBandwidthTestAdditionalEntry(t, "db-0", 10)}),
	})
	bandwidthOnlyRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{"bandwidth": cty.NumberIntVal(200)})
	unknownRaw := kvstoreBandwidthTestRawConfig(t, map[string]cty.Value{
		"bandwidth":            cty.NumberIntVal(200),
		"additional_bandwidth": cty.UnknownVal(additionalType),
	})

	assert.False(t, kvstoreShouldApplyBandwidth(resourceData(additionalOnlyRaw)), "bandwidth update must be skipped when additional_bandwidth is configured")
	assert.True(t, kvstoreShouldApplyBandwidth(resourceData(bandwidthOnlyRaw)), "bandwidth update must be sent when only bandwidth is configured")
	assert.True(t, kvstoreShouldApplyBandwidth(resourceData(unknownRaw)), "unknown additional_bandwidth must not skip the configured bandwidth update")
	assert.False(t, kvstoreShouldApplyBandwidth(resourceData(bothRaw)), "bandwidth update must be skipped when additional_bandwidth is configured")
}
