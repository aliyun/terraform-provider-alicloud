package apig

import (
	"strings"
	"testing"
)

// TestUnitAliCloudApigPolicyAttachMode covers the branch discrimination
// between the two policy CRUD families. A configuration that sets both
// attach fields keeps the original create-and-attach behavior (v1
// CreateAndAttachPolicy / UpdateAndAttachPolicy / DetachAndDeletePolicy); a
// configuration that omits both uses the standalone v2 CRUD APIs and leaves
// the mounts to alicloud_apig_policy_attachment.
func TestUnitAliCloudApigPolicyAttachMode(t *testing.T) {
	testCases := []struct {
		name               string
		attachResourceType string
		attachResourceIds  []interface{}
		want               bool
	}{
		{"both attach fields set", "HttpApi", []interface{}{"api-1"}, true},
		{"both attach fields set with several ids", "GatewayService", []interface{}{"svc-1", "svc-2"}, true},
		{"both attach fields empty", "", nil, false},
		{"empty attach_resource_ids list", "", []interface{}{}, false},
		{"type without ids falls back to standalone", "HttpApi", nil, false},
		{"ids without type fall back to standalone", "", []interface{}{"api-1"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyAttachMode(tc.attachResourceType, tc.attachResourceIds); got != tc.want {
				t.Errorf("policyAttachMode(%q, %v) = %v, want %v", tc.attachResourceType, tc.attachResourceIds, got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyValidateStandaloneName covers the conditional
// requirement of policy_name: the v2 CreatePolicy and UpdatePolicy bodies both
// declare name required, so a standalone configuration must carry one on
// every write, while the v1 create-and-attach APIs accept a request without a
// name. The plan-time CustomizeDiff rejects the same shapes; this guard is
// the authoritative backstop for requests that reach apply without a plan
// validation.
func TestUnitAliCloudApigPolicyValidateStandaloneName(t *testing.T) {
	testCases := []struct {
		name       string
		attachMode bool
		policyName string
		wantErr    string
	}{
		{"standalone without policy_name", false, "", "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"standalone with policy_name", false, "policy-1", ""},
		{"attach mode without policy_name keeps the v1 optional contract", true, "", ""},
		{"attach mode with policy_name", true, "policy-1", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := policyValidateStandaloneName(tc.attachMode, tc.policyName)
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("policyValidateStandaloneName(%v, %q) = %v, want nil", tc.attachMode, tc.policyName, err)
				}
				return
			}
			if err == nil {
				t.Errorf("policyValidateStandaloneName(%v, %q) = nil, want error containing %q", tc.attachMode, tc.policyName, tc.wantErr)
				return
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("policyValidateStandaloneName(%v, %q) = %q, want error containing %q", tc.attachMode, tc.policyName, err.Error(), tc.wantErr)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyValidateStandaloneNamePlan covers the CustomizeDiff
// deferral of the standalone name rule. diff.Get reads a plan-time unknown as
// its zero value, so a policy_name the same apply resolves looks empty and the
// plan must not reject it as a nameless standalone configuration (F-02, review
// 260598050); the create and update guards decide once the value is known.
func TestUnitAliCloudApigPolicyValidateStandaloneNamePlan(t *testing.T) {
	testCases := []struct {
		name               string
		policyNameKnown    bool
		attachTypeKnown    bool
		attachResourceType string
		attachResourceIds  []interface{}
		policyName         string
		wantErr            string
	}{
		{"unknown policy_name defers to the apply-time guard", false, true, "", nil, "", ""},
		{"unknown policy_name defers even when the read-back name is empty", false, true, "", []interface{}{}, "", ""},
		{"unknown attach_resource_type defers to the apply-time guard", true, false, "", nil, "", ""},
		{"both discriminators unknown defer to the apply-time guard", false, false, "", nil, "", ""},
		{"unknown policy_name with a known attach configuration", false, true, "HttpApi", []interface{}{"api-1"}, "", ""},
		{"known standalone without policy_name is rejected at plan time", true, true, "", nil, "", "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"known standalone with policy_name passes at plan time", true, true, "", nil, "policy-1", ""},
		{"known attach configuration keeps the name optional", true, true, "HttpApi", []interface{}{"api-1"}, "", ""},
		{"known ids without type stay with the pair validation, not the name rule", true, true, "", []interface{}{"api-1"}, "policy-1", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := policyValidateStandaloneNamePlan(tc.policyNameKnown, tc.attachTypeKnown, tc.attachResourceType, tc.attachResourceIds, tc.policyName)
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("policyValidateStandaloneNamePlan(%v, %v, %q, %v, %q) = %v, want nil", tc.policyNameKnown, tc.attachTypeKnown, tc.attachResourceType, tc.attachResourceIds, tc.policyName, err)
				}
				return
			}
			if err == nil {
				t.Errorf("policyValidateStandaloneNamePlan(%v, %v, %q, %v, %q) = nil, want error containing %q", tc.policyNameKnown, tc.attachTypeKnown, tc.attachResourceType, tc.attachResourceIds, tc.policyName, tc.wantErr)
				return
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("policyValidateStandaloneNamePlan(%v, %v, %q, %v, %q) = %q, want error containing %q", tc.policyNameKnown, tc.attachTypeKnown, tc.attachResourceType, tc.attachResourceIds, tc.policyName, err.Error(), tc.wantErr)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyValidateAttachConfig covers the configuration
// guard of the two policy CRUD families: setting only one of
// attach_resource_type and attach_resource_ids is rejected at create time,
// because the v1 create-and-attach APIs need both and the v2 standalone
// APIs accept neither. The schema's RequiredWith enforces the ordinary
// mismatch already at plan time; this guard remains authoritative for an
// explicitly empty attach_resource_ids, which RequiredWith counts as set.
func TestUnitAliCloudApigPolicyValidateAttachConfig(t *testing.T) {
	testCases := []struct {
		name               string
		attachResourceType string
		attachResourceIds  []interface{}
		wantErr            string
	}{
		{"both attach fields set", "HttpApi", []interface{}{"api-1"}, ""},
		{"both attach fields empty", "", nil, ""},
		{"type without ids", "HttpApi", nil, "must be set together"},
		{"ids without type", "", []interface{}{"api-1"}, "must be set together"},
		{"type with explicitly empty ids list passes the plan-time RequiredWith and is rejected here", "HttpApi", []interface{}{}, "must be set together"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := policyValidateAttachConfig(tc.attachResourceType, tc.attachResourceIds)
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("policyValidateAttachConfig(%q, %v) = %v, want nil", tc.attachResourceType, tc.attachResourceIds, err)
				}
				return
			}
			if err == nil {
				t.Errorf("policyValidateAttachConfig(%q, %v) = nil, want error containing %q", tc.attachResourceType, tc.attachResourceIds, tc.wantErr)
				return
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("policyValidateAttachConfig(%q, %v) = %q, want error containing %q", tc.attachResourceType, tc.attachResourceIds, err.Error(), tc.wantErr)
			}
		})
	}
}
