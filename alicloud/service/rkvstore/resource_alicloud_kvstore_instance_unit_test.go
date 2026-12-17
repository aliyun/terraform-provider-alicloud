package rkvstore

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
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
