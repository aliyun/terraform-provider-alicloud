package apig

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfstate "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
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

// TestUnitAliCloudApigPolicyValidatePolicyName covers the conditional
// requirement of policy_name: the v2 CreatePolicy and UpdatePolicy bodies both
// declare name required, so a standalone configuration must carry one on
// every write, while the v1 create-and-attach contract only requires the name
// for IpAccessControl, JWTAuth, OIDCAuth and ExternalZAuth and leaves it
// optional for every other class. The plan-time CustomizeDiff rejects the same
// shapes; this guard is the authoritative backstop for requests that reach
// apply without a plan validation.
func TestUnitAliCloudApigPolicyValidatePolicyName(t *testing.T) {
	testCases := []struct {
		name            string
		attachMode      bool
		policyClassName string
		policyName      string
		wantErr         string
	}{
		{"standalone without policy_name", false, "RateLimit", "", "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"standalone without policy_name for a security class", false, "IpAccessControl", "", "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"standalone with policy_name", false, "RateLimit", "policy-1", ""},
		{"attach mode without policy_name keeps the v1 optional contract for RateLimit", true, "RateLimit", "", ""},
		{"attach mode without policy_name keeps the v1 optional contract for ServiceTls", true, "ServiceTls", "", ""},
		{"attach mode with policy_name", true, "RateLimit", "policy-1", ""},
		{"attach mode without policy_name rejects IpAccessControl", true, "IpAccessControl", "", "is required for policy_class_name \"IpAccessControl\""},
		{"attach mode without policy_name rejects JWTAuth", true, "JWTAuth", "", "is required for policy_class_name \"JWTAuth\""},
		{"attach mode without policy_name rejects OIDCAuth", true, "OIDCAuth", "", "is required for policy_class_name \"OIDCAuth\""},
		{"attach mode without policy_name rejects ExternalZAuth", true, "ExternalZAuth", "", "is required for policy_class_name \"ExternalZAuth\""},
		{"attach mode with policy_name passes for a security class", true, "IpAccessControl", "policy-1", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := policyValidatePolicyName(tc.attachMode, tc.policyClassName, tc.policyName)
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("policyValidatePolicyName(%v, %q, %q) = %v, want nil", tc.attachMode, tc.policyClassName, tc.policyName, err)
				}
				return
			}
			if err == nil {
				t.Errorf("policyValidatePolicyName(%v, %q, %q) = nil, want error containing %q", tc.attachMode, tc.policyClassName, tc.policyName, tc.wantErr)
				return
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("policyValidatePolicyName(%v, %q, %q) = %q, want error containing %q", tc.attachMode, tc.policyClassName, tc.policyName, err.Error(), tc.wantErr)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyValidatePolicyNamePlan covers the CustomizeDiff
// deferral of the policy_name rule. diff.Get reads a plan-time unknown as its
// zero value, so a policy_name the same apply resolves looks empty and the
// plan must not reject it as a nameless configuration; a known-empty name
// with a known security class is rejected right away, even when
// attach_resource_type or attach_resource_ids are unknown, while other classes
// defer on an unknown attach_resource_type or policy_class_name and let the
// create and update guards decide once the values are known.
func TestUnitAliCloudApigPolicyValidatePolicyNamePlan(t *testing.T) {
	testCases := []struct {
		name               string
		policyNameKnown    bool
		attachTypeKnown    bool
		policyClassKnown   bool
		attachResourceType string
		attachResourceIds  []interface{}
		policyClassName    string
		policyName         string
		wantErr            string
	}{
		{"unknown policy_name defers to the apply-time guard", false, true, true, "", nil, "RateLimit", "", ""},
		{"unknown policy_name defers even when the read-back name is empty", false, true, true, "", []interface{}{}, "RateLimit", "", ""},
		{"unknown attach_resource_type defers to the apply-time guard", true, false, true, "", nil, "RateLimit", "", ""},
		{"unknown policy_class_name defers to the apply-time guard in attach mode", true, true, false, "GatewayRoute", []interface{}{"route-1"}, "", "", ""},
		{"standalone without policy_name is rejected at plan time even when policy_class_name is unknown", true, true, false, "", nil, "", "", "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"standalone with policy_name passes even when policy_class_name is unknown", true, true, false, "", nil, "", "policy-1", ""},
		{"both discriminators unknown defer to the apply-time guard", false, false, true, "", nil, "RateLimit", "", ""},
		{"unknown policy_name with a known attach configuration", false, true, true, "HttpApi", []interface{}{"api-1"}, "RateLimit", "", ""},
		{"unknown policy_name with a known attach security class", false, true, true, "GatewayRoute", []interface{}{"route-1"}, "IpAccessControl", "", ""},
		{"known standalone without policy_name is rejected at plan time", true, true, true, "", nil, "RateLimit", "", "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"known standalone with policy_name passes at plan time", true, true, true, "", nil, "RateLimit", "policy-1", ""},
		{"known attach configuration keeps the name optional for RateLimit", true, true, true, "HttpApi", []interface{}{"api-1"}, "RateLimit", "", ""},
		{"known attach configuration keeps the name optional for ServiceTls", true, true, true, "GatewayService", []interface{}{"svc-1"}, "ServiceTls", "", ""},
		{"known attach configuration rejects IpAccessControl without policy_name", true, true, true, "GatewayRoute", []interface{}{"route-1"}, "IpAccessControl", "", "is required for policy_class_name \"IpAccessControl\""},
		{"known attach configuration rejects JWTAuth without policy_name", true, true, true, "Gateway", []interface{}{"gw-1"}, "JWTAuth", "", "is required for policy_class_name \"JWTAuth\""},
		{"known attach configuration rejects OIDCAuth without policy_name", true, true, true, "Gateway", []interface{}{"gw-1"}, "OIDCAuth", "", "is required for policy_class_name \"OIDCAuth\""},
		{"known attach configuration rejects ExternalZAuth without policy_name", true, true, true, "Gateway", []interface{}{"gw-1"}, "ExternalZAuth", "", "is required for policy_class_name \"ExternalZAuth\""},
		{"known attach configuration passes for IpAccessControl with policy_name", true, true, true, "GatewayRoute", []interface{}{"route-1"}, "IpAccessControl", "policy-1", ""},
		{"known empty policy_name and security class reject even when attach_resource_ids is unknown", true, true, true, "GatewayRoute", []interface{}{}, "IpAccessControl", "", "is required for policy_class_name \"IpAccessControl\""},
		{"known empty policy_name and security class reject even when attach_resource_ids is unknown for JWTAuth", true, true, true, "Gateway", []interface{}{}, "JWTAuth", "", "is required for policy_class_name \"JWTAuth\""},
		{"known empty policy_name and security class reject for OIDCAuth with unknown attach ids", true, true, true, "Gateway", []interface{}{}, "OIDCAuth", "", "is required for policy_class_name \"OIDCAuth\""},
		{"known empty policy_name and security class reject for ExternalZAuth with unknown attach ids", true, true, true, "Gateway", []interface{}{}, "ExternalZAuth", "", "is required for policy_class_name \"ExternalZAuth\""},
		{"known empty policy_name and security class reject even when attach_resource_type is unknown", true, false, true, "", nil, "IpAccessControl", "", "is required for policy_class_name \"IpAccessControl\""},
		{"known empty policy_name and security class reject when attach_resource_ids is unknown and type is not yet known", true, false, true, "", []interface{}{}, "JWTAuth", "", "is required for policy_class_name \"JWTAuth\""},
		{"known empty policy_name with a security class in standalone mode is rejected with the standalone rule", true, true, true, "", nil, "IpAccessControl", "", "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"known ids without type stay with the pair validation, not the name rule", true, true, true, "", []interface{}{"api-1"}, "RateLimit", "policy-1", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := policyValidatePolicyNamePlan(tc.policyNameKnown, tc.attachTypeKnown, tc.policyClassKnown, tc.attachResourceType, tc.attachResourceIds, tc.policyClassName, tc.policyName)
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("policyValidatePolicyNamePlan(%v, %v, %v, %q, %v, %q, %q) = %v, want nil", tc.policyNameKnown, tc.attachTypeKnown, tc.policyClassKnown, tc.attachResourceType, tc.attachResourceIds, tc.policyClassName, tc.policyName, err)
				}
				return
			}
			if err == nil {
				t.Errorf("policyValidatePolicyNamePlan(%v, %v, %v, %q, %v, %q, %q) = nil, want error containing %q", tc.policyNameKnown, tc.attachTypeKnown, tc.policyClassKnown, tc.attachResourceType, tc.attachResourceIds, tc.policyClassName, tc.policyName, tc.wantErr)
				return
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("policyValidatePolicyNamePlan(%v, %v, %v, %q, %v, %q, %q) = %q, want error containing %q", tc.policyNameKnown, tc.attachTypeKnown, tc.policyClassKnown, tc.attachResourceType, tc.attachResourceIds, tc.policyClassName, tc.policyName, err.Error(), tc.wantErr)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyConfigDiffSuppress covers the JSON equivalence
// comparison of policy_config: formatting differences (key order, whitespace,
// nested order, numerically equal literals) are suppressed, while member
// additions, removals, value changes and non-JSON input are never swallowed.
func TestUnitAliCloudApigPolicyConfigDiffSuppress(t *testing.T) {
	testCases := []struct {
		name     string
		oldValue string
		newValue string
		want     bool
	}{
		{"identical values", `{"enable":true,"limit":100}`, `{"enable":true,"limit":100}`, true},
		{"key order differs", `{"enable":true,"limit":100,"unit":"Second"}`, `{"limit":100,"unit":"Second","enable":true}`, true},
		{"whitespace differs", `{"enable":true,"limit":100}`, "{\n  \"enable\": true,\n  \"limit\": 100\n}", true},
		{"nested key order and whitespace differ", `{"config":{"a":1,"b":[1,2]}}`, `{"config":{"b":[1,2],"a":1}}`, true},
		{"numerically equal literals", `{"limit":100}`, `{"limit":1e2}`, true},
		{"added member", `{"enable":true}`, `{"enable":true,"limit":100}`, false},
		{"removed member", `{"enable":true,"limit":100}`, `{"enable":true}`, false},
		{"changed value", `{"enable":true,"limit":100}`, `{"enable":true,"limit":1000}`, false},
		{"changed type", `{"enable":true}`, `{"enable":"true"}`, false},
		{"array order changed", `{"list":[1,2]}`, `{"list":[2,1]}`, false},
		{"changed nested member", `{"config":{"a":1}}`, `{"config":{"a":2}}`, false},
		{"empty old and new", "", "", true},
		{"empty old with new value", "", `{"enable":true}`, false},
		{"old value with empty new", `{"enable":true}`, "", false},
		{"invalid old json", `{"enable":true`, `{"enable":true}`, false},
		{"invalid new json", `{"enable":true}`, `{"enable":true`, false},
		{"both invalid and different", `not-json-a`, `not-json-b`, false},
		{"json array input is not compared as an object", `[1,2]`, `[2,1]`, false},
	}

	diffSuppress := ResourcePolicy().Schema["policy_config"].DiffSuppressFunc
	if diffSuppress == nil {
		t.Fatal("policy_config schema is missing DiffSuppressFunc")
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := diffSuppress("policy_config", tc.oldValue, tc.newValue, nil); got != tc.want {
				t.Errorf("policy_config DiffSuppressFunc(%q, %q) = %v, want %v", tc.oldValue, tc.newValue, got, tc.want)
			}
		})
	}
}

func unitPolicyRawConfig(attachType, attachIds, policyName cty.Value) cty.Value {
	return cty.ObjectVal(map[string]cty.Value{
		"attach_resource_type": attachType,
		"attach_resource_ids":  attachIds,
		"policy_name":          policyName,
	})
}

func unitPolicyRawConfigWithClass(attachType, attachIds, policyClassName, policyName cty.Value) cty.Value {
	return cty.ObjectVal(map[string]cty.Value{
		"attach_resource_type": attachType,
		"attach_resource_ids":  attachIds,
		"policy_class_name":    policyClassName,
		"policy_name":          policyName,
	})
}

// TestUnitAliCloudApigPolicyPlanValidation covers the plan-time rules: a known
// one-sided attach pair value is rejected, a configuration that declares
// neither attach field is standalone and requires a policy_name once the name
// is known, and unknown values defer to the apply-time guards. The check reads
// the raw configuration because the attributes are computed: the merged diff
// of an imported or standalone policy falls back to state values that the
// configuration does not declare (R3.3).
func TestUnitAliCloudApigPolicyPlanValidation(t *testing.T) {
	nullString := cty.NullVal(cty.String)
	nullIds := cty.NullVal(cty.List(cty.String))
	oneId := cty.ListVal([]cty.Value{cty.StringVal("api-1")})
	raw := unitPolicyRawConfig
	testCases := []struct {
		name    string
		raw     cty.Value
		wantErr string
	}{
		{"no raw configuration defers to the apply-time guards", cty.NullVal(cty.EmptyObject), ""},
		{"unknown raw configuration defers to the apply-time guards", cty.UnknownVal(cty.EmptyObject), ""},
		{"both attach fields declared keeps the name optional", raw(cty.StringVal("HttpApi"), oneId, nullString), ""},
		{"declared attach fields with unknown values are still declared", raw(cty.UnknownVal(cty.String), cty.UnknownVal(cty.List(cty.String)), nullString), ""},
		{"only attach_resource_type declared defers to RequiredWith", raw(cty.StringVal("HttpApi"), nullIds, nullString), ""},
		{"only attach_resource_ids declared defers to RequiredWith", raw(nullString, oneId, nullString), ""},
		{"type with an explicitly empty ids list is rejected", raw(cty.StringVal("HttpApi"), cty.ListValEmpty(cty.String), nullString), "must be set together"},
		{"explicitly empty type with ids is rejected", raw(cty.StringVal(""), oneId, nullString), "must be set together"},
		{"explicitly empty attach pair follows the standalone name rule", raw(cty.StringVal(""), cty.ListValEmpty(cty.String), nullString), "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"explicitly empty attach pair with a name passes", raw(cty.StringVal(""), cty.ListValEmpty(cty.String), cty.StringVal("policy-1")), ""},
		{"standalone without policy_name is rejected at plan time", raw(nullString, nullIds, nullString), "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"standalone with an empty policy_name is rejected at plan time", raw(nullString, nullIds, cty.StringVal("")), "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"standalone with a policy_name passes at plan time", raw(nullString, nullIds, cty.StringVal("policy-1")), ""},
		{"unknown policy_name defers to the apply-time guard (F-02)", raw(nullString, nullIds, cty.UnknownVal(cty.String)), ""},
		{"security class in attach mode requires policy_name", unitPolicyRawConfigWithClass(cty.StringVal("GatewayRoute"), oneId, cty.StringVal("IpAccessControl"), nullString), "is required for policy_class_name \"IpAccessControl\""},
		{"security class in standalone mode keeps the standalone rule", unitPolicyRawConfigWithClass(nullString, nullIds, cty.StringVal("JWTAuth"), nullString), "is required when 'attach_resource_type' and 'attach_resource_ids' are omitted"},
		{"non-security attach class keeps the name optional", unitPolicyRawConfigWithClass(cty.StringVal("HttpApi"), oneId, cty.StringVal("RateLimit"), nullString), ""},
		{"unknown class in attach mode defers to the apply-time guard", unitPolicyRawConfigWithClass(cty.StringVal("HttpApi"), oneId, cty.UnknownVal(cty.String), nullString), ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := policyPlanValidation(tc.raw)
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("policyPlanValidation = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Errorf("policyPlanValidation = nil, want error containing %q", tc.wantErr)
				return
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("policyPlanValidation = %q, want error containing %q", err.Error(), tc.wantErr)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyRawConfig covers the raw-configuration
// projection: declarations are read from null-ness (unknown values are
// declared), only known values decide emptiness and the id list, and only an
// unknown name defers the standalone name rule.
func TestUnitAliCloudApigPolicyRawConfig(t *testing.T) {
	nullString := cty.NullVal(cty.String)
	nullIds := cty.NullVal(cty.List(cty.String))
	oneId := cty.ListVal([]cty.Value{cty.StringVal("api-1")})
	raw := unitPolicyRawConfig
	testCases := []struct {
		name string
		raw  cty.Value
		want policyRawConfig
	}{
		{"no raw configuration", cty.NullVal(cty.EmptyObject), policyRawConfig{}},
		{"omitted fields are null", raw(nullString, nullIds, nullString), policyRawConfig{available: true, nameKnown: true}},
		{"unknown values are declared", raw(cty.UnknownVal(cty.String), cty.UnknownVal(cty.List(cty.String)), nullString), policyRawConfig{available: true, typeDeclared: true, idsDeclared: true, nameKnown: true}},
		{"known non-empty values", raw(cty.StringVal("HttpApi"), oneId, nullString), policyRawConfig{available: true, typeDeclared: true, idsDeclared: true, typeKnown: true, idsKnown: true, attachResourceType: "HttpApi", ids: []string{"api-1"}, nameKnown: true}},
		{"explicit empty values are declared and empty", raw(cty.StringVal(""), cty.ListValEmpty(cty.String), nullString), policyRawConfig{available: true, typeDeclared: true, idsDeclared: true, typeKnown: true, idsKnown: true, typeEmpty: true, idsEmpty: true, nameKnown: true}},
		{"known name", raw(nullString, nullIds, cty.StringVal("policy-1")), policyRawConfig{available: true, nameKnown: true, name: "policy-1"}},
		{"unknown name defers", raw(nullString, nullIds, cty.UnknownVal(cty.String)), policyRawConfig{available: true}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := readPolicyRawConfig(tc.raw); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("readPolicyRawConfig = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyConfiguredAttachMode covers the CRUD family
// routing from the raw configuration: omitted fields and explicitly empty
// values both route to the standalone family, while declared non-empty or
// unknown values keep the create-and-attach family.
func TestUnitAliCloudApigPolicyConfiguredAttachMode(t *testing.T) {
	nullString := cty.NullVal(cty.String)
	nullIds := cty.NullVal(cty.List(cty.String))
	oneId := cty.ListVal([]cty.Value{cty.StringVal("api-1")})
	raw := func(attachType, attachIds cty.Value) cty.Value {
		return unitPolicyRawConfig(attachType, attachIds, nullString)
	}
	testCases := []struct {
		name string
		raw  cty.Value
		want bool
	}{
		{"both attach fields declared", raw(cty.StringVal("HttpApi"), oneId), true},
		{"both attach fields unknown", raw(cty.UnknownVal(cty.String), cty.UnknownVal(cty.List(cty.String))), true},
		{"both attach fields omitted", raw(nullString, nullIds), false},
		{"explicitly empty attach pair routes to standalone", raw(cty.StringVal(""), cty.ListValEmpty(cty.String)), false},
		{"explicitly empty ids route to standalone", raw(cty.StringVal("HttpApi"), cty.ListValEmpty(cty.String)), false},
		{"one-sided declaration routes to standalone", raw(cty.StringVal("HttpApi"), nullIds), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyConfiguredAttachMode(nil, tc.raw); got != tc.want {
				t.Errorf("policyConfiguredAttachMode = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyListTotalSize covers the optional totalSize of
// the ListPolicies contract: only a parsed positive number counts as a
// completeness signal.
func TestUnitAliCloudApigPolicyListTotalSize(t *testing.T) {
	testCases := []struct {
		name     string
		response map[string]interface{}
		want     int
		wantOK   bool
	}{
		{"missing data", map[string]interface{}{}, 0, false},
		{"missing totalSize", map[string]interface{}{"data": map[string]interface{}{"items": []interface{}{}}}, 0, false},
		{"null totalSize", map[string]interface{}{"data": map[string]interface{}{"totalSize": nil}}, 0, false},
		{"empty totalSize", map[string]interface{}{"data": map[string]interface{}{"totalSize": ""}}, 0, false},
		{"unparsable totalSize", map[string]interface{}{"data": map[string]interface{}{"totalSize": "many"}}, 0, false},
		{"zero totalSize is not a usable total", map[string]interface{}{"data": map[string]interface{}{"totalSize": float64(0)}}, 0, false},
		{"negative totalSize is not a usable total", map[string]interface{}{"data": map[string]interface{}{"totalSize": float64(-1)}}, 0, false},
		{"numeric totalSize", map[string]interface{}{"data": map[string]interface{}{"totalSize": float64(18)}}, 18, true},
		{"string totalSize", map[string]interface{}{"data": map[string]interface{}{"totalSize": "120"}}, 120, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := apigPolicyListTotalSize(tc.response)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("apigPolicyListTotalSize = (%d, %v), want (%d, %v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyListPageVerdict covers the scan termination of
// the ListPolicies paging: a covered reported totalSize completes the scan,
// while a reported totalSize with items still missing keeps paging even
// across a short page (the server may clamp pageSize) and stops as incomplete
// on an empty page. Without a usable totalSize a short page ends the list and
// a full page keeps paging.
func TestUnitAliCloudApigPolicyListPageVerdict(t *testing.T) {
	pageWithTotal := func(total interface{}) map[string]interface{} {
		return map[string]interface{}{"data": map[string]interface{}{"totalSize": total}}
	}
	testCases := []struct {
		name         string
		itemsLen     int
		scanned      int
		response     map[string]interface{}
		wantStop     bool
		wantComplete bool
	}{
		{"full page without totalSize keeps paging", 50, 50, map[string]interface{}{}, false, false},
		{"full page with null totalSize keeps paging", 50, 50, pageWithTotal(nil), false, false},
		{"full page with unparsable totalSize keeps paging", 50, 50, pageWithTotal("?"), false, false},
		{"full page below the reported totalSize keeps paging", 50, 50, pageWithTotal(120), false, false},
		{"full page covering the reported totalSize completes", 50, 100, pageWithTotal(100), true, true},
		{"short page without totalSize completes the scan", 10, 60, map[string]interface{}{}, true, true},
		{"short page below a larger totalSize keeps paging", 10, 60, pageWithTotal(100), false, false},
		{"short page covering the reported totalSize completes", 10, 60, pageWithTotal(60), true, true},
		{"empty page below the reported totalSize stops incomplete", 0, 40, pageWithTotal(100), true, false},
		{"empty page without totalSize completes the scan", 0, 40, map[string]interface{}{}, true, true},
		{"empty page covering the reported totalSize completes", 0, 100, pageWithTotal(100), true, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			stop, complete := apigPolicyListPageVerdict(tc.itemsLen, tc.scanned, tc.response)
			if stop != tc.wantStop || complete != tc.wantComplete {
				t.Errorf("apigPolicyListPageVerdict = (%v, %v), want (%v, %v)", stop, complete, tc.wantStop, tc.wantComplete)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachmentLookupPermissionDenied covers the
// refresh downgrade gate: only an explicit permission refusal keeps the
// current attachment state, while every other lookup failure propagates.
func TestUnitAliCloudApigPolicyAttachmentLookupPermissionDenied(t *testing.T) {
	sdkErr := func(status int, code, message string) error {
		return &tea.SDKError{
			StatusCode: tea.Int(status),
			Code:       tea.String(code),
			Message:    tea.String(message),
			Data:       tea.String(""),
		}
	}
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"plain transport error", errors.New("dial tcp timeout"), false},
		{"transport 403", sdkErr(403, "Forbidden.RAM", "denied"), true},
		{"transport 401", sdkErr(401, "InvalidAccessKeyId.NotFound", "denied"), true},
		{"forbidden code over 400", sdkErr(400, "Forbidden.APIG", "denied"), true},
		{"NoPermission code", sdkErr(400, "NoPermission", "denied"), true},
		{"Unauthorized code", sdkErr(400, "Unauthorized", "denied"), true},
		{"NotAuthorized code", sdkErr(400, "NotAuthorized", "denied"), true},
		{"InvalidOwner code", sdkErr(400, "InvalidOwner", "denied"), true},
		{"throttled request", sdkErr(400, "Throttling", "too many requests"), false},
		{"server error", sdkErr(500, "InternalError", "boom"), false},
		{"business parameter error", sdkErr(400, "InvalidParameter.PageSize", "invalid"), false},
		{"wrapped permission refusal", errs.WrapErrorf(sdkErr(403, "Forbidden.RAM", "denied"), errs.DefaultErrorMsg, "p-1", "/v1/policies", errs.AlibabaCloudSdkGoERROR), true},
		{"wrapped throttling error", errs.WrapErrorf(sdkErr(400, "Throttling", "slow down"), errs.DefaultErrorMsg, "p-1", "/v1/policies", errs.AlibabaCloudSdkGoERROR), false},
		{"wrapped plain error", errs.WrapError(errors.New("network reset")), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := apigPolicyAttachmentLookupPermissionDenied(tc.err); got != tc.want {
				t.Errorf("apigPolicyAttachmentLookupPermissionDenied = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachResourceIdsSubsetOf covers the mixed-mount
// read decision: recorded ids stay while every one of them remains attached,
// and a lost id forces the remote set into the state.
func TestUnitAliCloudApigPolicyAttachResourceIdsSubsetOf(t *testing.T) {
	testCases := []struct {
		name      string
		stateIds  interface{}
		remoteIds []string
		want      bool
	}{
		{"recorded ids are a subset of remote ids", []interface{}{"api-1"}, []string{"api-1", "api-2"}, true},
		{"reordered remote ids still cover the recorded ones", []interface{}{"api-1", "api-2"}, []string{"api-2", "api-1"}, true},
		{"recorded id no longer attached", []interface{}{"api-1"}, []string{"api-2"}, false},
		{"none of the recorded ids attached", []interface{}{"api-1", "api-2"}, []string{"api-3"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := attachResourceIdsSubsetOf(tc.stateIds, tc.remoteIds); got != tc.want {
				t.Errorf("attachResourceIdsSubsetOf = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachResourceIdsSameSet covers the
// order-insensitive list comparison: only a different id multiset plans a
// change.
func TestUnitAliCloudApigPolicyAttachResourceIdsSameSet(t *testing.T) {
	testCases := []struct {
		name       string
		stateValue interface{}
		declared   []string
		want       bool
	}{
		{"identical lists", []interface{}{"api-1", "api-2"}, []string{"api-1", "api-2"}, true},
		{"reordered lists", []interface{}{"api-2", "api-1"}, []string{"api-1", "api-2"}, true},
		{"different ids", []interface{}{"api-1"}, []string{"api-2"}, false},
		{"added id plans a change", []interface{}{"api-1"}, []string{"api-1", "api-2"}, false},
		{"removed id plans a change", []interface{}{"api-1", "api-2"}, []string{"api-1"}, false},
		{"duplicate ids are not collapsed", []interface{}{"api-1"}, []string{"api-1", "api-1"}, false},
		{"string slice state", []string{"api-1", "api-2"}, []string{"api-2", "api-1"}, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyAttachResourceIdsSameSet(tc.stateValue, tc.declared); got != tc.want {
				t.Errorf("policyAttachResourceIdsSameSet = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitApigPolicyAttachResourceIdsOrderSuppress is the bounded-suppressor
// unit net for attach_resource_ids: an order-only change is suppressed, while
// adding, removing or switching a member stays a real difference.
func TestUnitApigPolicyAttachResourceIdsOrderSuppress(t *testing.T) {
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"ReorderOnly", "api-1,api-2", "api-2,api-1", true},
		{"MemberAdded", "api-1,api-2", "api-1,api-2,api-3", false},
		{"MemberRemoved", "api-1,api-2", "api-1", false},
		{"MemberSwapped", "api-1,api-2", "api-1,api-3", false},
	}
	for _, tc := range testCases {
		if got := policyAttachResourceIdsDiffSuppress("attach_resource_ids", tc.old, tc.new, nil); got != tc.expected {
			t.Fatalf("case %s: got %v, expected %v", tc.name, got, tc.expected)
		}
	}
}

// TestUnitApigPolicyAttachmentDiffSuppress covers the plan-side suppression
// against the declared values: a reordered id list plans no change, an added
// or removed id plans one, an unknown declared list keeps its computed diff,
// and an explicitly declared empty pair carries the standalone meaning.
func TestUnitApigPolicyAttachmentDiffSuppress(t *testing.T) {
	nullString := cty.NullVal(cty.String)
	nullIds := cty.NullVal(cty.List(cty.String))
	stateAttributes := func() map[string]string {
		return map[string]string{
			"attach_resource_type":  "HttpApi",
			"attach_resource_ids.#": "2",
			"attach_resource_ids.0": "api-1",
			"attach_resource_ids.1": "api-2",
			"gateway_id":            "gw-1",
			"environment_id":        "env-1",
		}
	}
	testCases := []struct {
		name string
		key  string
		raw  cty.Value
		want bool
	}{
		{"reordered ids are suppressed", "attach_resource_ids.0", unitPolicyRawConfig(cty.StringVal("HttpApi"), cty.ListVal([]cty.Value{cty.StringVal("api-2"), cty.StringVal("api-1")}), nullString), true},
		{"reordered count key is suppressed", "attach_resource_ids.#", unitPolicyRawConfig(cty.StringVal("HttpApi"), cty.ListVal([]cty.Value{cty.StringVal("api-2"), cty.StringVal("api-1")}), nullString), true},
		{"an added id is not suppressed", "attach_resource_ids.0", unitPolicyRawConfig(cty.StringVal("HttpApi"), cty.ListVal([]cty.Value{cty.StringVal("api-1"), cty.StringVal("api-2"), cty.StringVal("api-3")}), nullString), false},
		{"a removed id is not suppressed", "attach_resource_ids.0", unitPolicyRawConfig(cty.StringVal("HttpApi"), cty.ListVal([]cty.Value{cty.StringVal("api-1")}), nullString), false},
		{"an unknown declared list keeps its computed diff", "attach_resource_ids.0", unitPolicyRawConfig(cty.StringVal("HttpApi"), cty.UnknownVal(cty.List(cty.String)), nullString), false},
		{"an omitted declared list does not suppress", "attach_resource_ids.0", unitPolicyRawConfig(cty.StringVal("HttpApi"), nullIds, nullString), false},
		{"an explicitly empty declared list is suppressed", "attach_resource_ids.#", unitPolicyRawConfig(cty.StringVal(""), cty.ListValEmpty(cty.String), nullString), true},
		{"an explicitly empty declared type is suppressed", "attach_resource_type", unitPolicyRawConfig(cty.StringVal(""), cty.ListValEmpty(cty.String), nullString), true},
		{"a declared non-empty type is not suppressed", "attach_resource_type", unitPolicyRawConfig(cty.StringVal("HttpApi"), cty.ListVal([]cty.Value{cty.StringVal("api-1")}), nullString), false},
		{"an unknown declared type is not suppressed", "attach_resource_type", unitPolicyRawConfig(cty.UnknownVal(cty.String), cty.UnknownVal(cty.List(cty.String)), nullString), false},
		{"an unrelated key is not suppressed", "gateway_id", unitPolicyRawConfig(cty.StringVal("HttpApi"), cty.ListVal([]cty.Value{cty.StringVal("api-1")}), nullString), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := newUnitPolicyDataWithRawConfig(t, stateAttributes(), tc.raw)
			var got bool
			if tc.key == "attach_resource_type" {
				got = policyAttachResourceTypeDiffSuppress(tc.key, "HttpApi", "", d)
			} else {
				got = policyAttachResourceIdsDiffSuppress(tc.key, "api-2", "api-1", d)
			}
			if got != tc.want {
				t.Errorf("diff suppress = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyValidateAttachConfig covers the configuration
// guard of the two policy CRUD families: setting only one of
// attach_resource_type and attach_resource_ids is rejected at create time,
// because the v1 create-and-attach APIs need both and the v2 standalone
// APIs accept neither. The plan-time checks reject the declared mismatch
// earlier; this guard stays authoritative for the resolved values.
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

// TestUnitAliCloudApigPolicyAttachmentsFromItems covers the attachment
// collection across the matching ListPolicies items: a policy reported once
// per attachment record contributes every entry, duplicates collapse, and an
// item without a readable attachments array or an entry without a resource id
// resolves to unknown.
func TestUnitAliCloudApigPolicyAttachmentsFromItems(t *testing.T) {
	entry := func(id string) map[string]interface{} {
		return map[string]interface{}{"policyAttachmentId": id, "attachResourceId": "api-" + id}
	}
	testCases := []struct {
		name   string
		items  []map[string]interface{}
		want   int
		wantOK bool
	}{
		{"single item with one entry", []map[string]interface{}{{"attachments": []interface{}{entry("pr-1")}}}, 1, true},
		{"single item with several entries", []map[string]interface{}{{"attachments": []interface{}{entry("pr-1"), entry("pr-2")}}}, 2, true},
		{"one item per attachment record", []map[string]interface{}{
			{"attachments": []interface{}{entry("pr-1")}},
			{"attachments": []interface{}{entry("pr-2")}},
		}, 2, true},
		{"duplicate attachment id collapses", []map[string]interface{}{
			{"attachments": []interface{}{entry("pr-1")}},
			{"attachments": []interface{}{entry("pr-1")}},
		}, 1, true},
		{"item without attachments resolves unknown", []map[string]interface{}{{"policyId": "p-1"}}, 0, false},
		{"item with empty attachments resolves unknown", []map[string]interface{}{{"attachments": []interface{}{}}}, 0, false},
		{"item with non-object entry resolves unknown", []map[string]interface{}{{"attachments": []interface{}{"pr-1"}}}, 0, false},
		{"entry without a resource id resolves unknown", []map[string]interface{}{{"attachments": []interface{}{map[string]interface{}{"policyAttachmentId": "pr-1"}}}}, 0, false},
		{"entry with an empty resource id resolves unknown", []map[string]interface{}{{"attachments": []interface{}{map[string]interface{}{"policyAttachmentId": "pr-1", "attachResourceIds": []interface{}{""}}}}}, 0, false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := apigPolicyAttachmentsFromItems(tc.items)
			if len(got) != tc.want || ok != tc.wantOK {
				t.Errorf("apigPolicyAttachmentsFromItems = (%d, %v), want (%d, %v)", len(got), ok, tc.want, tc.wantOK)
			}
		})
	}
}

func unitPolicyData(t *testing.T, attachType string, attachIds []interface{}, gatewayId, environmentId string) *schema.ResourceData {
	t.Helper()
	d := ResourcePolicy().Data(nil)
	d.SetId("p-unit")
	if err := d.Set("attach_resource_type", attachType); err != nil {
		t.Fatalf("set attach_resource_type: %s", err)
	}
	if err := d.Set("attach_resource_ids", attachIds); err != nil {
		t.Fatalf("set attach_resource_ids: %s", err)
	}
	if err := d.Set("gateway_id", gatewayId); err != nil {
		t.Fatalf("set gateway_id: %s", err)
	}
	if err := d.Set("environment_id", environmentId); err != nil {
		t.Fatalf("set environment_id: %s", err)
	}
	return d
}

func unitPolicyStateIds(d *schema.ResourceData) []string {
	ids := make([]string, 0)
	for _, v := range convert.ConvertToInterfaceArray(d.Get("attach_resource_ids")) {
		ids = append(ids, fmt.Sprint(v))
	}
	return ids
}

func unitPolicySetDeclaredScope(t *testing.T, d *schema.ResourceData, resourceType, gatewayId, environmentId string) {
	t.Helper()
	declared := map[string]string{
		"attach_declared_resource_type":  resourceType,
		"attach_declared_gateway_id":     gatewayId,
		"attach_declared_environment_id": environmentId,
	}
	for key, value := range declared {
		if err := d.Set(key, value); err != nil {
			t.Fatalf("set %s: %s", key, err)
		}
	}
}

// newUnitPolicyDataWithDiff builds a ResourceData shaped like the Read that
// runs inside an apply: the write's diff carries the raw configuration.
func newUnitPolicyDataWithDiff(t *testing.T, attributes map[string]string, raw cty.Value) *schema.ResourceData {
	t.Helper()
	state := &tfstate.InstanceState{ID: "p-unit", Attributes: attributes}
	d, err := schema.InternalMap(ResourcePolicy().Schema).Data(state, &tfstate.InstanceDiff{RawConfig: raw})
	if err != nil {
		t.Fatalf("build unit policy data with diff: %s", err)
	}
	return d
}

// unitPolicyDataFromState builds a ResourceData shaped like a plain plan
// refresh: the state alone, without any configuration.
func unitPolicyDataFromState(t *testing.T, state *tfstate.InstanceState) *schema.ResourceData {
	t.Helper()
	d, err := schema.InternalMap(ResourcePolicy().Schema).Data(state, nil)
	if err != nil {
		t.Fatalf("build unit policy data from state: %s", err)
	}
	return d
}

// newUnitPolicyDataWithRawConfig builds a ResourceData whose state carries the
// given flatmap attributes and whose raw configuration is the given value, so
// the diff-suppress helpers can read the declared values the way the plan
// does.
func newUnitPolicyDataWithRawConfig(t *testing.T, attributes map[string]string, raw cty.Value) *schema.ResourceData {
	t.Helper()
	state := &tfstate.InstanceState{ID: "p-unit", Attributes: attributes, RawConfig: raw}
	d, err := schema.InternalMap(ResourcePolicy().Schema).Data(state, nil)
	if err != nil {
		t.Fatalf("build unit policy data: %s", err)
	}
	return d
}

func unitPolicyAttachment(entryType, gatewayId, environmentId string, ids ...string) map[string]interface{} {
	entry := map[string]interface{}{
		"policyAttachmentId": fmt.Sprintf("pr-%s-%s", entryType, strings.Join(ids, "-")),
		"attachResourceType": entryType,
		"gatewayId":          gatewayId,
		"environmentId":      environmentId,
	}
	if len(ids) > 0 {
		list := make([]interface{}, 0, len(ids))
		for _, id := range ids {
			list = append(list, id)
		}
		entry["attachResourceIds"] = list
	}
	return entry
}

// TestUnitAliCloudApigPolicyAttachmentBackfill covers the scope-preserving
// backfill: a declared scope is binding and another scope's mounts never
// enlarge the state, a scope field the state only backfilled follows a mount
// that moved, a lost declared scope clears the pair while its declared scalars
// stay, and attachments spanning several scopes are never merged into a
// fabricated range.
func TestUnitAliCloudApigPolicyAttachmentBackfill(t *testing.T) {
	testCases := []struct {
		name            string
		stateType       string
		stateIds        []interface{}
		stateGateway    string
		stateEnv        string
		declaredType    string
		declaredGateway string
		declaredEnv     string
		attachments     []interface{}
		wantType        string
		wantIds         []string
		wantGateway     string
		wantEnvironment string
	}{
		{
			name:            "import fills the single listed scope",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1"), unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-2")},
			wantType:        "HttpApi",
			wantIds:         []string{"api-1", "api-2"},
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
		{
			name:            "the environment sentinel is never written",
			attachments:     []interface{}{unitPolicyAttachment("GatewayService", "gw-1", "*", "svc-1")},
			wantType:        "GatewayService",
			wantIds:         []string{"svc-1"},
			wantGateway:     "gw-1",
			wantEnvironment: "",
		},
		{
			name:            "several scopes without a recorded scope stay empty",
			attachments:     []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1"), unitPolicyAttachment("HttpApi", "gw-1", "env-2", "api-1")},
			wantType:        "",
			wantIds:         []string{},
			wantGateway:     "",
			wantEnvironment: "",
		},
		{
			name:            "a declared scope keeps its ids against another scope's mounts",
			stateType:       "GatewayRoute",
			stateIds:        []interface{}{"route-1"},
			stateGateway:    "gw-1",
			stateEnv:        "env-1",
			declaredType:    "GatewayRoute",
			declaredGateway: "gw-1",
			declaredEnv:     "env-1",
			attachments:     []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1"), unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1")},
			wantType:        "GatewayRoute",
			wantIds:         []string{"route-1"},
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
		{
			name:            "a lost recorded id converges to the remote ids",
			stateType:       "GatewayRoute",
			stateIds:        []interface{}{"route-1", "route-2"},
			stateGateway:    "gw-1",
			declaredType:    "GatewayRoute",
			declaredGateway: "gw-1",
			attachments:     []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1")},
			wantType:        "GatewayRoute",
			wantIds:         []string{"route-1"},
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
		{
			name:            "a lost declared scope clears the pair and keeps the declared scalars",
			stateType:       "GatewayRoute",
			stateIds:        []interface{}{"route-1"},
			stateGateway:    "gw-1",
			declaredType:    "GatewayRoute",
			declaredGateway: "gw-1",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-2", "api-1")},
			wantType:        "",
			wantIds:         []string{},
			wantGateway:     "gw-1",
			wantEnvironment: "",
		},
		{
			name:            "a replaced scope with several remote scopes clears the pair",
			stateType:       "GatewayRoute",
			stateIds:        []interface{}{"route-1"},
			stateGateway:    "gw-1",
			declaredType:    "GatewayRoute",
			declaredGateway: "gw-1",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-2", "api-1"), unitPolicyAttachment("GatewayService", "gw-1", "*", "svc-1")},
			wantType:        "",
			wantIds:         []string{},
			wantGateway:     "gw-1",
			wantEnvironment: "",
		},
		{
			name:            "the recorded ids attribute the scope when the environment is not declared",
			stateType:       "GatewayRoute",
			stateIds:        []interface{}{"route-1"},
			stateGateway:    "gw-1",
			declaredType:    "GatewayRoute",
			declaredGateway: "gw-1",
			attachments:     []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-2", "route-2"), unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1")},
			wantType:        "GatewayRoute",
			wantIds:         []string{"route-1"},
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
		{
			name:         "an under-specified declared scope matching several scopes clears the pair",
			stateType:    "GatewayRoute",
			declaredType: "GatewayRoute",
			attachments:  []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1"), unitPolicyAttachment("GatewayRoute", "gw-2", "env-1", "route-2")},
			wantType:     "",
			wantIds:      []string{},
		},
		{
			name:            "a mount of another scope is not combined with the declared scalars",
			stateGateway:    "gw-declared",
			stateEnv:        "env-declared",
			declaredGateway: "gw-declared",
			declaredEnv:     "env-declared",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-live", "env-live", "api-1")},
			wantType:        "",
			wantIds:         []string{},
			wantGateway:     "gw-declared",
			wantEnvironment: "env-declared",
		},
		{
			name:         "a declared type keeps another type's mount out",
			declaredType: "GatewayRoute",
			attachments:  []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1")},
			wantType:     "",
			wantIds:      []string{},
		},
		{
			name:            "a backfilled environment follows the mount that moved",
			stateType:       "HttpApi",
			stateIds:        []interface{}{"api-1"},
			stateGateway:    "gw-1",
			stateEnv:        "env-1",
			declaredType:    "HttpApi",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-2", "api-1")},
			wantType:        "HttpApi",
			wantIds:         []string{"api-1"},
			wantGateway:     "gw-1",
			wantEnvironment: "env-2",
		},
		{
			name:            "a backfilled gateway and environment follow the mount",
			stateType:       "HttpApi",
			stateIds:        []interface{}{"api-1"},
			stateGateway:    "gw-1",
			stateEnv:        "env-1",
			declaredType:    "HttpApi",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-2", "env-2", "api-2")},
			wantType:        "HttpApi",
			wantIds:         []string{"api-2"},
			wantGateway:     "gw-2",
			wantEnvironment: "env-2",
		},
		{
			name:            "a declared environment keeps the pair cleared",
			stateType:       "HttpApi",
			stateIds:        []interface{}{"api-1"},
			stateGateway:    "gw-1",
			stateEnv:        "env-1",
			declaredType:    "HttpApi",
			declaredEnv:     "env-1",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-2", "api-1")},
			wantType:        "",
			wantIds:         []string{},
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
		{
			name:            "a declared gateway keeps the pair cleared",
			stateType:       "HttpApi",
			stateIds:        []interface{}{"api-1"},
			stateGateway:    "gw-1",
			stateEnv:        "env-1",
			declaredType:    "HttpApi",
			declaredGateway: "gw-1",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-2", "env-2", "api-2")},
			wantType:        "",
			wantIds:         []string{},
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
		{
			name:            "duplicate ids within one scope collapse",
			attachments:     []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1"), unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1")},
			wantType:        "HttpApi",
			wantIds:         []string{"api-1"},
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := unitPolicyData(t, tc.stateType, tc.stateIds, tc.stateGateway, tc.stateEnv)
			unitPolicySetDeclaredScope(t, d, tc.declaredType, tc.declaredGateway, tc.declaredEnv)
			applyPolicyAttachmentBackfill(d, tc.attachments)
			if got := d.Get("attach_resource_type").(string); got != tc.wantType {
				t.Errorf("attach_resource_type = %q, want %q", got, tc.wantType)
			}
			if got := unitPolicyStateIds(d); strings.Join(got, ",") != strings.Join(tc.wantIds, ",") {
				t.Errorf("attach_resource_ids = %v, want %v", got, tc.wantIds)
			}
			if got := d.Get("gateway_id").(string); got != tc.wantGateway {
				t.Errorf("gateway_id = %q, want %q", got, tc.wantGateway)
			}
			if got := d.Get("environment_id").(string); got != tc.wantEnvironment {
				t.Errorf("environment_id = %q, want %q", got, tc.wantEnvironment)
			}
		})
	}
}

// TestUnitApigPolicyRecordDeclaredScope covers the declaration record: the
// Read at the end of an apply reads the scope fields the raw configuration
// declares, an omitted field records no declaration, and a Read without a
// configuration keeps the record of the last apply.
func TestUnitApigPolicyRecordDeclaredScope(t *testing.T) {
	nullString := cty.NullVal(cty.String)
	raw := func(resourceType, gateway, environment cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"attach_resource_type": resourceType,
			"attach_resource_ids":  cty.NullVal(cty.List(cty.String)),
			"gateway_id":           gateway,
			"environment_id":       environment,
			"policy_name":          nullString,
		})
	}
	testCases := []struct {
		name            string
		raw             cty.Value
		stateType       string
		stateGateway    string
		stateEnv        string
		wantType        string
		wantGateway     string
		wantEnvironment string
	}{
		{
			name:     "an omitted scope records no declaration",
			raw:      raw(cty.StringVal("HttpApi"), nullString, nullString),
			wantType: "HttpApi",
		},
		{
			name:            "a declared scope is recorded",
			raw:             raw(cty.StringVal("HttpApi"), cty.StringVal("gw-1"), cty.StringVal("env-1")),
			wantType:        "HttpApi",
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
		{
			name:            "a read without a configuration keeps the record",
			raw:             cty.NullVal(cty.EmptyObject),
			stateType:       "HttpApi",
			stateGateway:    "gw-1",
			stateEnv:        "env-1",
			wantType:        "HttpApi",
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
		{
			name:            "an unknown field records nothing",
			raw:             raw(cty.UnknownVal(cty.String), cty.StringVal("gw-2"), cty.UnknownVal(cty.String)),
			stateGateway:    "gw-1",
			stateEnv:        "env-1",
			wantGateway:     "gw-2",
			wantEnvironment: "env-1",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			attributes := map[string]string{
				"attach_declared_resource_type":  tc.stateType,
				"attach_declared_gateway_id":     tc.stateGateway,
				"attach_declared_environment_id": tc.stateEnv,
			}
			d := newUnitPolicyDataWithDiff(t, attributes, tc.raw)
			policyRecordDeclaredScope(d)
			if got := d.Get("attach_declared_resource_type").(string); got != tc.wantType {
				t.Errorf("attach_declared_resource_type = %q, want %q", got, tc.wantType)
			}
			if got := d.Get("attach_declared_gateway_id").(string); got != tc.wantGateway {
				t.Errorf("attach_declared_gateway_id = %q, want %q", got, tc.wantGateway)
			}
			if got := d.Get("attach_declared_environment_id").(string); got != tc.wantEnvironment {
				t.Errorf("attach_declared_environment_id = %q, want %q", got, tc.wantEnvironment)
			}
		})
	}
}

// TestUnitApigPolicyBackfillDeclaredScope covers the declaration record end to
// end: the Read inside an apply records the configured scope, the plan
// refreshes that follow carry no configuration, and the recorded declarations
// decide which scope fields are binding. A scope field the configuration omits
// follows a mount that moved on the first refresh and stays stable on the
// second, while a declared field clears the pair and keeps its value. The
// ownership record never follows the backfill.
func TestUnitApigPolicyBackfillDeclaredScope(t *testing.T) {
	nullString := cty.NullVal(cty.String)
	raw := func(gateway, environment cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"attach_resource_type": cty.StringVal("HttpApi"),
			"attach_resource_ids":  cty.ListVal([]cty.Value{cty.StringVal("api-1")}),
			"gateway_id":           gateway,
			"environment_id":       environment,
			"policy_name":          nullString,
		})
	}
	attributes := func() map[string]string {
		return map[string]string{
			"attach_resource_type":        "HttpApi",
			"attach_resource_ids.#":       "1",
			"attach_resource_ids.0":       "api-1",
			"gateway_id":                  "gw-1",
			"environment_id":              "env-1",
			"attach_managed":              "managed",
			"attach_owned_resource_type":  "HttpApi",
			"attach_owned_resource_ids.#": "1",
			"attach_owned_resource_ids.0": "api-1",
			"attach_owned_gateway_id":     "gw-1",
			"attach_owned_environment_id": "env-1",
		}
	}
	testCases := []struct {
		name            string
		raw             cty.Value
		live            []interface{}
		wantType        string
		wantIds         []string
		wantGateway     string
		wantEnvironment string
	}{
		{
			name:            "an omitted environment follows the mount that moved",
			raw:             raw(nullString, nullString),
			live:            []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-2", "api-1")},
			wantType:        "HttpApi",
			wantIds:         []string{"api-1"},
			wantGateway:     "gw-1",
			wantEnvironment: "env-2",
		},
		{
			name:            "a declared environment keeps the pair cleared",
			raw:             raw(nullString, cty.StringVal("env-1")),
			live:            []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-2", "api-1")},
			wantType:        "",
			wantIds:         []string{},
			wantGateway:     "gw-1",
			wantEnvironment: "env-1",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			applied := newUnitPolicyDataWithDiff(t, attributes(), tc.raw)
			policyRecordDeclaredScope(applied)
			applyPolicyAttachmentBackfill(applied, []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1")})
			state := applied.State()
			for refresh := 1; refresh <= 2; refresh++ {
				refreshed := unitPolicyDataFromState(t, state)
				applyPolicyAttachmentBackfill(refreshed, tc.live)
				if got := refreshed.Get("attach_resource_type").(string); got != tc.wantType {
					t.Fatalf("refresh %d: attach_resource_type = %q, want %q", refresh, got, tc.wantType)
				}
				if got := strings.Join(unitPolicyStateIds(refreshed), ","); got != strings.Join(tc.wantIds, ",") {
					t.Fatalf("refresh %d: attach_resource_ids = %q, want %v", refresh, got, tc.wantIds)
				}
				if got := refreshed.Get("gateway_id").(string); got != tc.wantGateway {
					t.Fatalf("refresh %d: gateway_id = %q, want %q", refresh, got, tc.wantGateway)
				}
				if got := refreshed.Get("environment_id").(string); got != tc.wantEnvironment {
					t.Fatalf("refresh %d: environment_id = %q, want %q", refresh, got, tc.wantEnvironment)
				}
				if got := refreshed.Get("attach_managed").(string); got != "managed" {
					t.Fatalf("refresh %d: attach_managed = %q, want managed", refresh, got)
				}
				if got := refreshed.Get("attach_owned_environment_id").(string); got != "env-1" {
					t.Fatalf("refresh %d: attach_owned_environment_id = %q, want env-1", refresh, got)
				}
				if got := refreshed.Get("attach_owned_resource_type").(string); got != "HttpApi" {
					t.Fatalf("refresh %d: attach_owned_resource_type = %q, want HttpApi", refresh, got)
				}
				if got := refreshed.Get("attach_owned_gateway_id").(string); got != "gw-1" {
					t.Fatalf("refresh %d: attach_owned_gateway_id = %q, want gw-1", refresh, got)
				}
				if got := strings.Join(policyRecordedOwnedScope(refreshed).resourceIds, ","); got != "api-1" {
					t.Fatalf("refresh %d: owned ids = %q, want api-1", refresh, got)
				}
				state = refreshed.State()
			}
		})
	}
}

// TestUnitAliCloudApigPolicyOwnedAttachments covers the owned-scope check:
// only attachments inside the recorded owned scope count as this resource's
// own, the recorded type and gateway must be present and match, an unrecorded
// environment only accepts an empty or "*" entry, and an unreadable or foreign
// attachment forbids the joint detach.
func TestUnitAliCloudApigPolicyOwnedAttachments(t *testing.T) {
	testCases := []struct {
		name        string
		scope       policyOwnedScope
		attachments []interface{}
		want        bool
	}{
		{
			name:        "every live attachment stays inside the owned scope",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1", "route-2"}, gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "*", "route-1")},
			want:        true,
		},
		{
			name:        "a concrete recorded environment matches the live entry",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1", environmentId: "env-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1")},
			want:        true,
		},
		{
			name:        "a foreign resource id forbids the joint detach",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "*", "route-1", "api-9")},
			want:        false,
		},
		{
			name:        "a foreign attachment type forbids the joint detach",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("HttpApi", "gw-1", "*", "route-1")},
			want:        false,
		},
		{
			name:        "a foreign gateway forbids the joint detach",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-2", "*", "route-1")},
			want:        false,
		},
		{
			name:        "a foreign environment forbids the joint detach",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1", environmentId: "env-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-2", "route-1")},
			want:        false,
		},
		{
			name:        "an unrecorded environment rejects a concrete live environment",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-other", "route-1")},
			want:        false,
		},
		{
			name:        "an unrecorded environment accepts an empty live environment",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "", "route-1")},
			want:        true,
		},
		{
			name:        "an unrecorded environment accepts an environment-independent entry",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "*", "route-1")},
			want:        true,
		},
		{
			name:        "an environment-independent entry covers the owned environment",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1", environmentId: "env-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "*", "route-1")},
			want:        true,
		},
		{
			name:        "an unrecorded gateway never owns a mount",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "*", "route-1")},
			want:        false,
		},
		{
			name:        "an unrecorded attachment type never owns a mount",
			scope:       policyOwnedScope{resourceIds: []string{"route-1"}, gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "*", "route-1")},
			want:        false,
		},
		{
			name:        "an attachment without a resource id forbids the joint detach",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1"},
			attachments: []interface{}{map[string]interface{}{"attachResourceType": "GatewayRoute", "gatewayId": "gw-1"}},
			want:        false,
		},
		{
			name:        "an empty owned scope never owns a mount",
			scope:       policyOwnedScope{attachResourceType: "GatewayRoute", gatewayId: "gw-1"},
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "*", "route-1")},
			want:        false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.scope.owns(tc.attachments); got != tc.want {
				t.Errorf("policyOwnedScope.owns = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyDeleteOwnership covers the delete ownership
// decision: the recorded marker is authoritative — "managed" owns the recorded
// scope, "standalone" and "imported" never own anything — while a legacy state
// without the marker is classified from the declared pair or, without a
// readable configuration, from the attach pair the earlier provider recorded.
func TestUnitAliCloudApigPolicyDeleteOwnership(t *testing.T) {
	declared := policyRawConfig{available: true, typeDeclared: true, idsDeclared: true, typeKnown: true, idsKnown: true, ids: []string{"route-1"}}
	omitted := policyRawConfig{available: true, nameKnown: true}
	explicitEmpty := policyRawConfig{available: true, typeDeclared: true, idsDeclared: true, typeKnown: true, idsKnown: true, typeEmpty: true, idsEmpty: true}
	oneSided := policyRawConfig{available: true, typeDeclared: true, typeKnown: true}
	testCases := []struct {
		name      string
		cfg       policyRawConfig
		marker    string
		stateType string
		stateIds  []interface{}
		want      bool
		wantIds   []string
	}{
		{"a managed state owns its recorded scope", policyRawConfig{}, policyAttachOwnershipManaged, "", nil, true, []string{"owned-1"}},
		{"a managed state keeps its scope when the backfilled pair changed", policyRawConfig{}, policyAttachOwnershipManaged, "HttpApi", []interface{}{"foreign-1"}, true, []string{"owned-1"}},
		{"a standalone state never owns a mount", policyRawConfig{}, policyAttachOwnershipStandalone, "GatewayRoute", []interface{}{"route-1"}, false, nil},
		{"an imported state never owns a mount even when the pair is declared", declared, policyAttachOwnershipImported, "GatewayRoute", []interface{}{"route-1"}, false, nil},
		{"a legacy state with a declared pair is managed", declared, "", "GatewayRoute", []interface{}{"route-1"}, true, []string{"route-1"}},
		{"a legacy state without a readable configuration keeps its recorded pair", policyRawConfig{}, "", "GatewayRoute", []interface{}{"route-1"}, true, []string{"route-1"}},
		{"a legacy state with an explicitly empty declaration is standalone", explicitEmpty, "", "GatewayRoute", []interface{}{"route-1"}, false, nil},
		{"a legacy state with a one-sided declaration is standalone", oneSided, "", "GatewayRoute", []interface{}{"route-1"}, false, nil},
		{"a legacy state without any attach pair is standalone", omitted, "", "", nil, false, nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := unitPolicyData(t, tc.stateType, tc.stateIds, "gw-1", "")
			if err := d.Set("attach_managed", tc.marker); err != nil {
				t.Fatalf("set attach_managed: %s", err)
			}
			if tc.marker == policyAttachOwnershipManaged {
				if err := policyRecordOwnedScope(d, policyAttachOwnershipManaged, policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"owned-1"}, gatewayId: "gw-1"}); err != nil {
					t.Fatalf("record owned scope: %s", err)
				}
			}
			got, scope := policyDeleteOwnsAttachment(d, tc.cfg)
			if got != tc.want {
				t.Errorf("policyDeleteOwnsAttachment = %v, want %v", got, tc.want)
			}
			if got && strings.Join(scope.resourceIds, ",") != strings.Join(tc.wantIds, ",") {
				t.Errorf("policyDeleteOwnsAttachment scope ids = %v, want %v", scope.resourceIds, tc.wantIds)
			}
		})
	}
}

// TestUnitApigPolicyDeleteRouting covers the delete decision end to end: the
// joint detach runs only for a managed policy whose live mounts stay inside
// the recorded owned scope, a foreign mount or an unverifiable listing fails
// explicitly, a mount-free policy deletes through the v2 API, and a standalone
// or imported state is never looked up at all. The ownership record is
// separate from the backfilled attachment fields, so a refresh that followed a
// mount swapped out of band cannot widen the scope the delete trusts.
func TestUnitApigPolicyDeleteRouting(t *testing.T) {
	owned := policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1", environmentId: "env-1"}
	testCases := []struct {
		name         string
		marker       string
		stateType    string
		stateIds     []interface{}
		stateGateway string
		stateEnv     string
		owned        *policyOwnedScope
		attachments  []interface{}
		totalSize    interface{}
		plainItem    bool
		wantV1       bool
		wantErr      string
		expectNoCall bool
	}{
		{
			name:         "an owned policy with owned mounts uses the joint detach",
			marker:       policyAttachOwnershipManaged,
			stateType:    "GatewayRoute",
			stateIds:     []interface{}{"route-1"},
			stateGateway: "gw-1",
			stateEnv:     "env-1",
			owned:        &owned,
			attachments:  []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1")},
			totalSize:    1,
			wantV1:       true,
		},
		{
			name:         "a mount swapped out of band never widens the owned scope",
			marker:       policyAttachOwnershipManaged,
			stateType:    "HttpApi",
			stateIds:     []interface{}{"api-9"},
			stateGateway: "gw-2",
			stateEnv:     "env-2",
			owned:        &owned,
			attachments:  []interface{}{unitPolicyAttachment("HttpApi", "gw-2", "env-2", "api-9")},
			totalSize:    1,
			wantErr:      "do not belong to this resource",
		},
		{
			name:         "a foreign environment fails the joint detach",
			marker:       policyAttachOwnershipManaged,
			stateType:    "GatewayRoute",
			stateIds:     []interface{}{"route-1"},
			stateGateway: "gw-1",
			stateEnv:     "env-1",
			owned:        &owned,
			attachments:  []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-2", "route-1")},
			totalSize:    1,
			wantErr:      "do not belong to this resource",
		},
		{
			name:         "a foreign resource id fails the joint detach",
			marker:       policyAttachOwnershipManaged,
			stateType:    "GatewayRoute",
			stateIds:     []interface{}{"route-1"},
			stateGateway: "gw-1",
			stateEnv:     "env-1",
			owned:        &owned,
			attachments:  []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-9")},
			totalSize:    1,
			wantErr:      "do not belong to this resource",
		},
		{
			name:         "an unverifiable attachment listing fails the delete",
			marker:       policyAttachOwnershipManaged,
			stateType:    "GatewayRoute",
			stateIds:     []interface{}{"route-1"},
			stateGateway: "gw-1",
			stateEnv:     "env-1",
			owned:        &owned,
			attachments:  []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1")},
			totalSize:    100,
			wantErr:      "could not be verified",
		},
		{
			name:         "a mount-free owned policy deletes through v2",
			marker:       policyAttachOwnershipManaged,
			stateType:    "GatewayRoute",
			stateIds:     []interface{}{"route-1"},
			stateGateway: "gw-1",
			stateEnv:     "env-1",
			owned:        &owned,
			plainItem:    true,
		},
		{
			name:         "a legacy state without the marker keeps the v1 delete for its recorded mounts",
			marker:       "",
			stateType:    "GatewayRoute",
			stateIds:     []interface{}{"route-1"},
			stateGateway: "gw-1",
			stateEnv:     "env-1",
			attachments:  []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1")},
			totalSize:    1,
			wantV1:       true,
		},
		{
			name:         "a standalone state with backfilled mounts is never looked up",
			marker:       policyAttachOwnershipStandalone,
			stateType:    "GatewayRoute",
			stateIds:     []interface{}{"route-1"},
			stateGateway: "gw-1",
			stateEnv:     "env-1",
			expectNoCall: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.expectNoCall {
					t.Errorf("the attachment lookup must not run for a policy without the recorded ownership")
					writeUnitPolicyListPage(t, w, unitPolicyListPage(1, nil, []interface{}{}))
					return
				}
				withAttachments := r.URL.Query().Get("withAttachments") == "true"
				pageNumber := 1
				if raw := r.URL.Query().Get("pageNumber"); raw != "" {
					if _, err := fmt.Sscanf(raw, "%d", &pageNumber); err != nil {
						t.Errorf("unparsable pageNumber %q: %s", raw, err)
					}
				}
				if withAttachments {
					if len(tc.attachments) == 0 {
						writeUnitPolicyListPage(t, w, unitPolicyListPage(1, nil, []interface{}{}))
						return
					}
					if pageNumber > 1 {
						writeUnitPolicyListPage(t, w, unitPolicyListPage(pageNumber, tc.totalSize, []interface{}{}))
						return
					}
					writeUnitPolicyListPage(t, w, unitPolicyListPage(1, tc.totalSize, []interface{}{unitPolicyListItem("p-unit", tc.attachments...)}))
					return
				}
				if tc.plainItem {
					writeUnitPolicyListPage(t, w, unitPolicyListPage(1, nil, []interface{}{unitPolicyListItem("p-unit")}))
					return
				}
				writeUnitPolicyListPage(t, w, unitPolicyListPage(1, nil, []interface{}{}))
			})
			service := newUnitApigPolicyService(t, handler)
			d := unitPolicyData(t, tc.stateType, tc.stateIds, tc.stateGateway, tc.stateEnv)
			if err := d.Set("attach_managed", tc.marker); err != nil {
				t.Fatalf("set attach_managed: %s", err)
			}
			if tc.owned != nil {
				if err := d.Set("attach_managed", policyAttachOwnershipManaged); err != nil {
					t.Fatalf("set attach_managed: %s", err)
				}
				if err := policyRecordOwnedScope(d, policyAttachOwnershipManaged, *tc.owned); err != nil {
					t.Fatalf("record owned scope: %s", err)
				}
			}
			gotV1, err := policyDeleteAttachMode(d, service, cty.NullVal(cty.EmptyObject))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("policyDeleteAttachMode = (%v, %v), want error containing %q", gotV1, err, tc.wantErr)
				}
				if gotV1 {
					t.Errorf("policyDeleteAttachMode = true with error %v, want false", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("policyDeleteAttachMode = %v, want nil", err)
			}
			if gotV1 != tc.wantV1 {
				t.Errorf("policyDeleteAttachMode = %v, want %v", gotV1, tc.wantV1)
			}
		})
	}
}

// TestUnitApigPolicyDeleteGonePolicy covers the destroy of a policy through
// resourcePolicyDelete: a policy deleted out of band converges on GetPolicy's
// NotFound result before any attachment listing or DELETE request, while a
// policy that still exists keeps the ownership and attachment guards unchanged.
func TestUnitApigPolicyDeleteGonePolicy(t *testing.T) {
	owned := policyOwnedScope{attachResourceType: "GatewayRoute", resourceIds: []string{"route-1"}, gatewayId: "gw-1", environmentId: "env-1"}
	testCases := []struct {
		name           string
		marker         string
		policyGone     bool
		notFoundStatus bool
		attachments    []interface{}
		totalSize      interface{}
		wantErr        string
		wantDeletePath string
	}{
		{
			name:       "a managed policy deleted out of band converges without listing attachments",
			marker:     policyAttachOwnershipManaged,
			policyGone: true,
		},
		{
			name:           "a managed policy reporting HTTP 404 converges too",
			marker:         policyAttachOwnershipManaged,
			policyGone:     true,
			notFoundStatus: true,
		},
		{
			name:       "a legacy state whose policy is gone converges too",
			policyGone: true,
		},
		{
			name:       "a standalone policy deleted out of band converges without a delete request",
			marker:     policyAttachOwnershipStandalone,
			policyGone: true,
		},
		{
			name:        "an existing policy with an unverifiable attachment listing still refuses the delete",
			marker:      policyAttachOwnershipManaged,
			attachments: []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1")},
			totalSize:   100,
			wantErr:     "could not be verified",
		},
		{
			name:           "an existing owned policy with owned mounts still deletes through the v1 API",
			marker:         policyAttachOwnershipManaged,
			attachments:    []interface{}{unitPolicyAttachment("GatewayRoute", "gw-1", "env-1", "route-1")},
			totalSize:      1,
			wantDeletePath: "/v1/policies/p-unit",
		},
		{
			name:           "an existing standalone policy still deletes through the v2 API",
			marker:         policyAttachOwnershipStandalone,
			wantDeletePath: "/v2/policies/p-unit",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var deletes []string
			listed := false
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/v2/policies/p-unit":
					if tc.policyGone {
						if tc.notFoundStatus {
							w.WriteHeader(http.StatusNotFound)
						}
						writeUnitPolicyJSON(t, w, map[string]interface{}{"code": "DatabaseError.RecordNotFound", "message": "Record not found.", "requestId": "req-unit"})
						return
					}
					writeUnitPolicyJSON(t, w, map[string]interface{}{"code": "Ok", "requestId": "req-unit", "data": map[string]interface{}{"policyId": "p-unit", "name": "p-unit"}})
				case r.Method == http.MethodGet && r.URL.Path == "/v1/policies":
					mu.Lock()
					listed = true
					mu.Unlock()
					withAttachments := r.URL.Query().Get("withAttachments") == "true"
					pageNumber := 1
					if raw := r.URL.Query().Get("pageNumber"); raw != "" {
						if _, err := fmt.Sscanf(raw, "%d", &pageNumber); err != nil {
							t.Errorf("unparsable pageNumber %q: %s", raw, err)
						}
					}
					if tc.policyGone {
						writeUnitPolicyListPage(t, w, unitPolicyListPage(pageNumber, nil, []interface{}{}))
						return
					}
					if withAttachments {
						if len(tc.attachments) == 0 {
							writeUnitPolicyListPage(t, w, unitPolicyListPage(1, nil, []interface{}{}))
							return
						}
						if pageNumber > 1 {
							writeUnitPolicyListPage(t, w, unitPolicyListPage(pageNumber, tc.totalSize, []interface{}{}))
							return
						}
						writeUnitPolicyListPage(t, w, unitPolicyListPage(1, tc.totalSize, []interface{}{unitPolicyListItem("p-unit", tc.attachments...)}))
						return
					}
					writeUnitPolicyListPage(t, w, unitPolicyListPage(1, nil, []interface{}{unitPolicyListItem("p-unit")}))
				case r.Method == http.MethodDelete:
					mu.Lock()
					deletes = append(deletes, r.URL.Path)
					mu.Unlock()
					writeUnitPolicyJSON(t, w, map[string]interface{}{"code": "Ok", "requestId": "req-unit"})
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					writeUnitPolicyJSON(t, w, map[string]interface{}{"code": "NotFound", "message": "unexpected request", "requestId": "req-unit"})
				}
			})
			client := newUnitApigPolicyClient(t, handler)
			d := unitPolicyData(t, "GatewayRoute", []interface{}{"route-1"}, "gw-1", "env-1")
			switch tc.marker {
			case policyAttachOwnershipManaged:
				if err := policyRecordOwnedScope(d, policyAttachOwnershipManaged, owned); err != nil {
					t.Fatalf("record owned scope: %s", err)
				}
			case policyAttachOwnershipStandalone:
				if err := d.Set("attach_managed", policyAttachOwnershipStandalone); err != nil {
					t.Fatalf("set attach_managed: %s", err)
				}
			}
			err := resourcePolicyDelete(d, client)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("resourcePolicyDelete = %v, want error containing %q", err, tc.wantErr)
				}
			} else if err != nil {
				t.Fatalf("resourcePolicyDelete = %v, want nil", err)
			}
			if got := strings.Join(deletes, ","); got != tc.wantDeletePath {
				t.Errorf("DELETE requests = %q, want %q", got, tc.wantDeletePath)
			}
			mu.Lock()
			gotListed := listed
			mu.Unlock()
			if tc.policyGone && gotListed {
				t.Errorf("ListPolicies must not be queried when the policy is already gone")
			}
		})
	}
}

// TestUnitAliCloudApigPolicyOwnershipMigration covers the legacy state
// classification: a state written before the marker existed is classified once
// from its recorded attach pair and keeps that classification on later
// refreshes even when the fallback fields change.
func TestUnitAliCloudApigPolicyOwnershipMigration(t *testing.T) {
	testCases := []struct {
		name      string
		stateType string
		stateIds  []interface{}
		want      string
		wantOwned []string
	}{
		{"a legacy attach state becomes managed with its recorded scope", "GatewayRoute", []interface{}{"route-1"}, policyAttachOwnershipManaged, []string{"route-1"}},
		{"a legacy state without mounts becomes standalone", "", nil, policyAttachOwnershipStandalone, nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := unitPolicyData(t, tc.stateType, tc.stateIds, "gw-1", "env-1")
			if err := policyMigrateAttachmentOwnership(d); err != nil {
				t.Fatalf("policyMigrateAttachmentOwnership: %s", err)
			}
			if got := d.Get("attach_managed").(string); got != tc.want {
				t.Errorf("attach_managed = %q, want %q", got, tc.want)
			}
			if got := strings.Join(policyRecordedOwnedScope(d).resourceIds, ","); got != strings.Join(tc.wantOwned, ",") {
				t.Errorf("owned ids = %v, want %v", policyRecordedOwnedScope(d).resourceIds, tc.wantOwned)
			}
			if err := d.Set("attach_resource_ids", []interface{}{}); err != nil {
				t.Fatalf("clear ids: %s", err)
			}
			if err := policyMigrateAttachmentOwnership(d); err != nil {
				t.Fatalf("second policyMigrateAttachmentOwnership: %s", err)
			}
			if got := d.Get("attach_managed").(string); got != tc.want {
				t.Errorf("attach_managed after refresh = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestUnitApigPolicyOwnedScopeSurvivesRefreshSwap chains the scenario the
// ownership record exists for: the resource creates the policy attached to A,
// A is replaced outside Terraform with B and the refresh backfills the foreign
// mount, yet the delete still trusts only the recorded scope A and refuses the
// joint detach instead of detaching B.
func TestUnitApigPolicyOwnedScopeSurvivesRefreshSwap(t *testing.T) {
	d := unitPolicyData(t, "GatewayRoute", []interface{}{"route-a"}, "gw-1", "env-1")
	unitPolicySetDeclaredScope(t, d, "GatewayRoute", "gw-1", "env-1")
	if err := policyRecordOwnedScope(d, policyAttachOwnershipManaged, policyResourceAttachScope(d)); err != nil {
		t.Fatalf("record owned scope: %s", err)
	}
	applyPolicyAttachmentBackfill(d, []interface{}{unitPolicyAttachment("HttpApi", "gw-2", "env-2", "api-b")})
	if got := d.Get("attach_managed").(string); got != policyAttachOwnershipManaged {
		t.Errorf("attach_managed = %q, want %q", got, policyAttachOwnershipManaged)
	}
	if got := strings.Join(unitPolicyStateIds(d), ","); got != "" {
		t.Errorf("attach_resource_ids = %q, want empty after the swap", got)
	}
	if got := strings.Join(policyRecordedOwnedScope(d).resourceIds, ","); got != "route-a" {
		t.Errorf("owned ids = %q, want route-a", got)
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("withAttachments") == "true" {
			writeUnitPolicyListPage(t, w, unitPolicyListPage(1, 1, []interface{}{unitPolicyListItem("p-unit", unitPolicyAttachment("HttpApi", "gw-2", "env-2", "api-b"))}))
			return
		}
		writeUnitPolicyListPage(t, w, unitPolicyListPage(1, nil, []interface{}{}))
	})
	service := newUnitApigPolicyService(t, handler)
	gotV1, err := policyDeleteAttachMode(d, service, cty.NullVal(cty.EmptyObject))
	if err == nil || !strings.Contains(err.Error(), "do not belong to this resource") {
		t.Fatalf("policyDeleteAttachMode = (%v, %v), want the foreign-mount refusal", gotV1, err)
	}
	if gotV1 {
		t.Errorf("policyDeleteAttachMode = true with error %v, want false", err)
	}
}

func newUnitApigPolicyService(t *testing.T, handler http.Handler) *Service {
	t.Helper()
	return NewService(newUnitApigPolicyClient(t, handler))
}

func newUnitApigPolicyClient(t *testing.T, handler http.Handler) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return client
}

func writeUnitPolicyListPage(t *testing.T, w http.ResponseWriter, page map[string]interface{}) {
	t.Helper()
	writeUnitPolicyJSON(t, w, map[string]interface{}{"code": "Ok", "requestId": "req-unit", "data": page})
}

func writeUnitPolicyJSON(t *testing.T, w http.ResponseWriter, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("write unit response: %s", err)
	}
}

func unitPolicyListPage(pageNumber int, totalSize interface{}, items []interface{}) map[string]interface{} {
	page := map[string]interface{}{
		"pageNumber": pageNumber,
		"pageSize":   50,
		"items":      items,
	}
	if totalSize != nil {
		page["totalSize"] = totalSize
	}
	return page
}

func unitPolicyListItem(id string, attachments ...interface{}) map[string]interface{} {
	item := map[string]interface{}{"policyId": id, "name": "p-unit"}
	if attachments != nil {
		item["attachments"] = attachments
	}
	return item
}

// TestUnitApigPolicyDescribeAttachments covers the ListPolicies access of the
// attachment backfill: a complete scan of a single page as well as across
// pages resolves the entries, a truncated scan resolves to unknown even when
// it already matched the policy, a null items page supports no conclusion, and
// the empty-withAttachments plus plain-list pair resolves the positive absence.
func TestUnitApigPolicyDescribeAttachments(t *testing.T) {
	testCases := []struct {
		name      string
		handler   func(t *testing.T, withAttachments bool, pageNumber int) map[string]interface{}
		wantState apigPolicyAttachmentState
		wantCount int
	}{
		{
			name: "a single complete page resolves the entries",
			handler: func(t *testing.T, withAttachments bool, pageNumber int) map[string]interface{} {
				if !withAttachments {
					t.Errorf("the plain list must not be queried when the withAttachments scan matched")
				}
				return unitPolicyListPage(1, 1, []interface{}{unitPolicyListItem("p-unit", unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1"))})
			},
			wantState: apigPolicyAttachmentsRead,
			wantCount: 1,
		},
		{
			name: "a complete scan across pages resolves the entries",
			handler: func(t *testing.T, withAttachments bool, pageNumber int) map[string]interface{} {
				if !withAttachments {
					t.Errorf("the plain list must not be queried when the withAttachments scan matched")
				}
				if pageNumber == 1 {
					return unitPolicyListPage(1, 3, []interface{}{unitPolicyListItem("p-unit", unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1")), unitPolicyListItem("p-other", unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-2"))})
				}
				return unitPolicyListPage(pageNumber, 3, []interface{}{unitPolicyListItem("p-other", unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-3"))})
			},
			wantState: apigPolicyAttachmentsRead,
			wantCount: 1,
		},
		{
			name: "a truncated scan resolves to unknown even after matching the policy",
			handler: func(t *testing.T, withAttachments bool, pageNumber int) map[string]interface{} {
				if !withAttachments {
					t.Errorf("the plain list must not be queried after an inconclusive withAttachments scan")
				}
				if pageNumber == 1 {
					return unitPolicyListPage(1, 100, []interface{}{unitPolicyListItem("p-unit", unitPolicyAttachment("HttpApi", "gw-1", "env-1", "api-1"))})
				}
				return unitPolicyListPage(pageNumber, 100, []interface{}{})
			},
			wantState: apigPolicyAttachmentsUnknown,
			wantCount: 0,
		},
		{
			name: "a null items page supports no conclusion",
			handler: func(t *testing.T, withAttachments bool, pageNumber int) map[string]interface{} {
				if !withAttachments {
					t.Errorf("the plain list must not be queried after a null items page")
				}
				return unitPolicyListPage(1, nil, nil)
			},
			wantState: apigPolicyAttachmentsUnknown,
			wantCount: 0,
		},
		{
			name: "an empty withAttachments list plus the plain list resolves the absence",
			handler: func(t *testing.T, withAttachments bool, pageNumber int) map[string]interface{} {
				if withAttachments {
					return unitPolicyListPage(1, nil, []interface{}{})
				}
				return unitPolicyListPage(1, nil, []interface{}{unitPolicyListItem("p-unit")})
			},
			wantState: apigPolicyAttachmentsNone,
			wantCount: 0,
		},
		{
			name: "an unreadable attachment entry resolves to unknown",
			handler: func(t *testing.T, withAttachments bool, pageNumber int) map[string]interface{} {
				if !withAttachments {
					t.Errorf("the plain list must not be queried when the withAttachments scan matched")
				}
				return unitPolicyListPage(1, 1, []interface{}{unitPolicyListItem("p-unit", map[string]interface{}{"policyAttachmentId": "pr-1", "attachResourceType": "HttpApi"})})
			},
			wantState: apigPolicyAttachmentsUnknown,
			wantCount: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				withAttachments := r.URL.Query().Get("withAttachments") == "true"
				pageNumber := 1
				if raw := r.URL.Query().Get("pageNumber"); raw != "" {
					if _, err := fmt.Sscanf(raw, "%d", &pageNumber); err != nil {
						t.Errorf("unparsable pageNumber %q: %s", raw, err)
					}
				}
				writeUnitPolicyListPage(t, w, tc.handler(t, withAttachments, pageNumber))
			})
			service := newUnitApigPolicyService(t, handler)
			attachments, state, err := service.DescribeApigPolicyAttachments("p-unit")
			if err != nil {
				t.Fatalf("DescribeApigPolicyAttachments = %v, want nil", err)
			}
			if state != tc.wantState || len(attachments) != tc.wantCount {
				t.Errorf("DescribeApigPolicyAttachments = (state %v, %d entries), want (state %v, %d entries)", state, len(attachments), tc.wantState, tc.wantCount)
			}
		})
	}
}

func TestUnitAliCloudApigPolicyConfirmCreatedOwnedScope(t *testing.T) {
	newData := func(values map[string]interface{}) *schema.ResourceData {
		d := schema.TestResourceDataRaw(t, ResourcePolicy().Schema, values)
		return d
	}

	t.Run("fills omitted environment_id from create backfill and rejects foreign env", func(t *testing.T) {
		d := newData(map[string]interface{}{
			"policy_class_name":           "RateLimit",
			"policy_config":               `{"unit":"Hour","limit":10}`,
			"attach_managed":              policyAttachOwnershipManaged,
			"attach_resource_type":        "GatewayRoute",
			"attach_resource_ids":         []interface{}{"rt-1"},
			"gateway_id":                  "gw-1",
			"environment_id":              "env-123",
			"attach_owned_resource_type":  "GatewayRoute",
			"attach_owned_resource_ids":   []interface{}{"rt-1"},
			"attach_owned_gateway_id":     "gw-1",
			"attach_owned_environment_id": "",
		})
		if err := policyConfirmCreatedOwnedScope(d); err != nil {
			t.Fatalf("policyConfirmCreatedOwnedScope = %v, want nil", err)
		}
		if got := d.Get("attach_owned_environment_id").(string); got != "env-123" {
			t.Fatalf("attach_owned_environment_id = %q, want %q", got, "env-123")
		}
		scope := policyRecordedOwnedScope(d)
		if !scope.owns([]interface{}{map[string]interface{}{
			"attachResourceType": "GatewayRoute",
			"attachResourceId":   "rt-1",
			"gatewayId":          "gw-1",
			"environmentId":      "env-123",
		}}) {
			t.Fatalf("owns() = false for server-assigned env-123, want true")
		}
		if scope.owns([]interface{}{map[string]interface{}{
			"attachResourceType": "GatewayRoute",
			"attachResourceId":   "rt-1",
			"gatewayId":          "gw-1",
			"environmentId":      "env-other",
		}}) {
			t.Fatalf("owns() = true for foreign env-other, want false")
		}
	})

	t.Run("does not overwrite declared environment_id or widen resourceIds and type", func(t *testing.T) {
		d := newData(map[string]interface{}{
			"policy_class_name":           "RateLimit",
			"policy_config":               `{"unit":"Hour","limit":10}`,
			"attach_managed":              policyAttachOwnershipManaged,
			"attach_resource_type":        "HttpApi",
			"attach_resource_ids":         []interface{}{"rt-1", "rt-extra"},
			"gateway_id":                  "gw-1",
			"environment_id":              "env-backfilled",
			"attach_owned_resource_type":  "GatewayRoute",
			"attach_owned_resource_ids":   []interface{}{"rt-1"},
			"attach_owned_gateway_id":     "gw-1",
			"attach_owned_environment_id": "env-123",
		})
		if err := policyConfirmCreatedOwnedScope(d); err != nil {
			t.Fatalf("policyConfirmCreatedOwnedScope = %v, want nil", err)
		}
		scope := policyRecordedOwnedScope(d)
		if scope.environmentId != "env-123" {
			t.Fatalf("environmentId = %q, want env-123", scope.environmentId)
		}
		if scope.attachResourceType != "GatewayRoute" {
			t.Fatalf("attachResourceType = %q, want GatewayRoute", scope.attachResourceType)
		}
		if len(scope.resourceIds) != 1 || scope.resourceIds[0] != "rt-1" {
			t.Fatalf("resourceIds = %v, want [rt-1]", scope.resourceIds)
		}
	})
}
