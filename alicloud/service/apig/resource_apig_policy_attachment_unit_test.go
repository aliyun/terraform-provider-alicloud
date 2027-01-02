package apig

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkErrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestUnitAliCloudApigPolicyAttachmentCreateResponseLost covers the source
// discrimination of the create-conflict resolution path. The flag never
// authorizes taking a conflicting attachment over — it only picks the honest
// wording of the create errors — because a lost response proves the request
// was dispatched, not that the server applied it: a connection refused
// before the request left the client sets the flag exactly like a response
// lost in flight, so nothing server-verifiable ties an exact-match
// attachment to this apply. Errors the server did answer — throttling
// rejections, ServiceUnavailable, 5xx — carry an explicit verdict, so a
// conflict that follows them is reported as one that already existed.
func TestUnitAliCloudApigPolicyAttachmentCreateResponseLost(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"transport failure with quoted url", errors.New(`Post "https://apig.aliyuncs.com": dial tcp: connection reset`), true},
		{"transport failure with bare url", errors.New("Post https://apig.aliyuncs.com: EOF"), true},
		{"client timeout", sdkErrors.NewClientError(sdkErrors.TimeoutErrorCode, "timeout", nil), true},
		{"tea client timeout message", &tea.SDKError{Code: tea.String("Timeout"), Message: tea.String("Client.Timeout exceeded while awaiting headers")}, true},
		{"tea throttling code", &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("Requests throttled")}, false},
		{"tea rejected throttling", &tea.SDKError{Code: tea.String("Rejected.Throttling"), Message: tea.String("request rejected")}, false},
		{"tea service unavailable", &tea.SDKError{Code: tea.String("ServiceUnavailable"), Message: tea.String("service unavailable")}, false},
		{"tea server 5xx message", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}, false},
		{"tea conflict error", &tea.SDKError{Code: tea.String("Conflict.PolicyAttachConflict"), Message: tea.String("conflict")}, false},
		{"tea fatal error", &tea.SDKError{Code: tea.String("ErrorClusterNotFound"), Message: tea.String("cluster not found")}, false},
		{"plain error", errors.New("ErrorClusterNotFound"), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyAttachmentCreateResponseLost(tc.err); got != tc.want {
				t.Errorf("policyAttachmentCreateResponseLost(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachmentMatchesPlan covers the ListPolicies
// attachment matching used by the create-conflict resolution path. The plan
// declares exactly one attached resource — the schema validator rejects a
// comma-joined attach_resource_id — so only an entry that covers that
// resource and no others matches; the entry side is still compared as a
// set, because an entry covering several resources reports them as a
// comma-joined attachResourceId or an attachResourceIds list. The
// environment-independent entries ListPolicies reports with environmentId
// "*" are excluded for a plan that targets a concrete environment:
// GetPolicyAttachment does not document what such an attachment reads back,
// so it cannot be named as the exact-match candidate of the attach point.
func TestUnitAliCloudApigPolicyAttachmentMatchesPlan(t *testing.T) {
	plan := &policyAttachmentResourceModel{
		PolicyId:           types.StringValue("p-test"),
		GatewayId:          types.StringValue("gw-test"),
		EnvironmentId:      types.StringValue("env-test"),
		AttachResourceId:   types.StringValue("api-test"),
		AttachResourceType: types.StringValue("HttpApi"),
	}

	testCases := []struct {
		name       string
		attachment map[string]interface{}
		want       bool
	}{
		{
			name: "exact attach point with singular attachResourceId",
			attachment: map[string]interface{}{
				"policyAttachmentId": "pr-1",
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "exact attach point with attachResourceIds list covering only the plan resource",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceIds":  []interface{}{"api-test"},
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "attachResourceIds list covering resources the plan does not declare does not match: DeletePolicyAttachment removes the whole attachment",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceIds":  []interface{}{"other", "api-test"},
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "comma-joined attachResourceId covering resources the plan does not declare does not match",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test,api-other",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "wildcard environment entry does not match a concrete plan environment (a wildcard plan environment matches it, covered below)",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "*",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "different environment",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-other",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "missing environment",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "empty environment",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "different gateway",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-other",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "different attach resource type",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test",
				"attachResourceType": "Operation",
			},
			want: false,
		},
		{
			name: "different attach resource id in both forms",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-other",
				"attachResourceIds":  []interface{}{"api-third"},
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "duplicate resource in both the singular and the list form covers exactly the declared resource and matches",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test",
				"attachResourceIds":  []interface{}{"api-test"},
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "comma-joined attachResourceId repeating the declared resource covers exactly the declared resource and matches",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test,api-test",
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "contract-drifted empty segment in attachResourceId does not match",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test,",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "contract-drifted empty gateway",
			attachment: map[string]interface{}{
				"gatewayId":          "",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyAttachmentMatchesPlan(tc.attachment, plan); got != tc.want {
				t.Errorf("policyAttachmentMatchesPlan(%v) = %v, want %v", tc.attachment, got, tc.want)
			}
		})
	}

	wildcardPlan := *plan
	wildcardPlan.EnvironmentId = types.StringValue("*")
	wildcardEntry := map[string]interface{}{
		"gatewayId":          "gw-test",
		"environmentId":      "*",
		"attachResourceId":   "api-test",
		"attachResourceType": "HttpApi",
	}
	if !policyAttachmentMatchesPlan(wildcardEntry, &wildcardPlan) {
		t.Errorf("policyAttachmentMatchesPlan(wildcard entry, wildcard plan) = false, want true")
	}

	// An omitted environment_id leaves the mount scope to the server, which
	// reports an environment-independent mount as "*": that entry is what
	// the corresponding create produces and matches, while a concrete
	// environment entry cannot be the attachment the omitted plan creates.
	for _, omitted := range []types.String{types.StringNull(), types.StringUnknown()} {
		omittedPlan := *plan
		omittedPlan.EnvironmentId = omitted
		if !policyAttachmentMatchesPlan(wildcardEntry, &omittedPlan) {
			t.Errorf("policyAttachmentMatchesPlan(wildcard entry, omitted plan %v) = false, want true", omitted)
		}
		concreteEntry := map[string]interface{}{
			"gatewayId":          "gw-test",
			"environmentId":      "env-test",
			"attachResourceId":   "api-test",
			"attachResourceType": "HttpApi",
		}
		if policyAttachmentMatchesPlan(concreteEntry, &omittedPlan) {
			t.Errorf("policyAttachmentMatchesPlan(concrete entry, omitted plan %v) = true, want false", omitted)
		}
	}

	// The plan value is validated to carry no comma, so a comma-joined value
	// reaching the comparison could only originate from a state an older
	// revision recorded. It is one opaque resource id no entry covers — not
	// a scope the matching converges on — so neither an entry covering the
	// same set nor a narrower one matches.
	joinedPlan := *plan
	joinedPlan.AttachResourceId = types.StringValue("api-test,api-other")
	joinedEntry := map[string]interface{}{
		"gatewayId":          "gw-test",
		"environmentId":      "env-test",
		"attachResourceId":   "api-test,api-other",
		"attachResourceType": "HttpApi",
	}
	if policyAttachmentMatchesPlan(joinedEntry, &joinedPlan) {
		t.Errorf("policyAttachmentMatchesPlan(joined entry, joined plan) = true, want false")
	}
	narrowerEntry := map[string]interface{}{
		"gatewayId":          "gw-test",
		"environmentId":      "env-test",
		"attachResourceId":   "api-test",
		"attachResourceType": "HttpApi",
	}
	if policyAttachmentMatchesPlan(narrowerEntry, &joinedPlan) {
		t.Errorf("policyAttachmentMatchesPlan(single entry, joined plan) = true, want false")
	}
}

// TestUnitAliCloudApigPolicyAttachmentWildcardReadback covers the Create
// read-back guard for attachments whose GetPolicyAttachment read-back
// reports the environment-independent environmentId "*". A plan that
// declared a concrete environment diverges from the server on either side,
// so Create must fail explicitly; a plan that omitted environment_id
// accepts the server-assigned mount, as does a plan that itself declares the
// wildcard.
func TestUnitAliCloudApigPolicyAttachmentWildcardReadback(t *testing.T) {
	testCases := []struct {
		name                string
		readbackEnvironment string
		plannedEnvironment  string
		want                bool
	}{
		{"wildcard read-back for a concrete plan names the divergence", "*", "env-test", true},
		{"wildcard read-back for a wildcard plan", "*", "*", false},
		{"wildcard read-back for an omitted plan environment is accepted", "*", "", false},
		{"concrete read-back confirms the declared environment", "env-test", "env-test", false},
		{"concrete read-back for a different environment", "env-other", "env-test", false},
		{"empty read-back", "", "env-test", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyAttachmentWildcardReadback(tc.readbackEnvironment, tc.plannedEnvironment); got != tc.want {
				t.Errorf("policyAttachmentWildcardReadback(%q, %q) = %v, want %v", tc.readbackEnvironment, tc.plannedEnvironment, got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachmentState covers the GetPolicyAttachment
// read-back mapping, in particular the single-binding contract guard: a
// read-back that reports several covered resources — a comma-joined
// attachResourceId or an attachResourceIds list — fails instead of entering
// the state, because DeletePolicyAttachment removes the whole attachment
// and a later destroy of such a state entry would remove policy bindings
// this configuration never declared. The guard covers the Create
// read-back, refresh, import (whose refresh follows the passthrough id) and
// the refresh of a state an older revision recorded. A redundant form that
// still reports exactly one covered resource passes: the record it
// describes is the single binding this resource models.
func TestUnitAliCloudApigPolicyAttachmentState(t *testing.T) {
	readback := func(overrides map[string]interface{}) map[string]interface{} {
		object := map[string]interface{}{
			"policyAttachmentId": "pr-1",
			"policyId":           "p-test",
			"gatewayId":          "gw-test",
			"environmentId":      "env-test",
			"attachResourceId":   "api-test",
			"attachResourceType": "HttpApi",
			"config":             `{"limit":100}`,
		}
		for k, v := range overrides {
			object[k] = v
		}
		return object
	}

	testCases := []struct {
		name          string
		object        map[string]interface{}
		wantErrSubstr string
	}{
		{
			name:   "single binding read-back maps the model",
			object: readback(nil),
		},
		{
			name:   "singular value echoed by a single-entry attachResourceIds list still maps the model",
			object: readback(map[string]interface{}{"attachResourceIds": []interface{}{"api-test"}}),
		},
		{
			name:          "comma-joined attachResourceId is rejected",
			object:        readback(map[string]interface{}{"attachResourceId": "api-test,api-other"}),
			wantErrSubstr: "covers several resources",
		},
		{
			name:          "attachResourceIds list covering several resources is rejected",
			object:        readback(map[string]interface{}{"attachResourceIds": []interface{}{"api-test", "api-other"}}),
			wantErrSubstr: "covers several resources",
		},
		{
			name:          "singular value alongside a list of other resources is rejected",
			object:        readback(map[string]interface{}{"attachResourceIds": []interface{}{"api-other", "api-third"}}),
			wantErrSubstr: "covers several resources",
		},
		{
			name:          "comma-joined attachResourceId repeating the same resource is rejected: the state must record a single id",
			object:        readback(map[string]interface{}{"attachResourceId": "api-test,api-test"}),
			wantErrSubstr: "covers several resources",
		},
		{
			name:          "rejected read-back names the recovery path",
			object:        readback(map[string]interface{}{"attachResourceId": "api-test,api-other"}),
			wantErrSubstr: "terraform state rm",
		},
		{
			name:          "missing attachResourceId fails as contract drift before the guard",
			object:        readback(map[string]interface{}{"attachResourceId": ""}),
			wantErrSubstr: "attach_resource_id is required",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			model, diags := policyAttachmentState(tc.object, "pr-1", nil)
			if tc.wantErrSubstr == "" {
				if diags.HasError() {
					t.Fatalf("policyAttachmentState unexpected error diagnostics: %v", diags)
				}
				if got := model.Id.ValueString(); got != "pr-1" {
					t.Errorf("id = %q, want %q", got, "pr-1")
				}
				if got := model.AttachResourceId.ValueString(); got != "api-test" {
					t.Errorf("attach_resource_id = %q, want %q", got, "api-test")
				}
				if got := model.Config.ValueString(); got != `{"limit":100}` {
					t.Errorf("config = %q, want %q", got, `{"limit":100}`)
				}
				return
			}
			if !diags.HasError() {
				t.Fatalf("policyAttachmentState returned no error, want one containing %q", tc.wantErrSubstr)
			}
			var detail string
			for _, d := range diags {
				if d.Severity() == diag.SeverityError {
					detail = d.Detail()
					break
				}
			}
			if !strings.Contains(detail, tc.wantErrSubstr) {
				t.Errorf("policyAttachmentState error detail %q does not contain %q", detail, tc.wantErrSubstr)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachmentTargetsPlanResource covers the
// environment-agnostic part of the match used to classify the
// environment-independent and scope-mismatch conflicts for the explicit
// fallback errors. The classification must see a declared resource covered
// through a comma-joined attachResourceId or an attachResourceIds list, so
// a wider comma-joined attachment is reported as a scope mismatch instead
// of falling through to the generic no-match error.
func TestUnitAliCloudApigPolicyAttachmentTargetsPlanResource(t *testing.T) {
	plan := &policyAttachmentResourceModel{
		PolicyId:           types.StringValue("p-test"),
		GatewayId:          types.StringValue("gw-test"),
		EnvironmentId:      types.StringValue("env-test"),
		AttachResourceId:   types.StringValue("api-test"),
		AttachResourceType: types.StringValue("HttpApi"),
	}

	testCases := []struct {
		name       string
		attachment map[string]interface{}
		want       bool
	}{
		{
			name: "same target regardless of the environment",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-other",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "wildcard environment entry still targets the resource",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "*",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "comma-joined attachResourceId covering the plan resource plus another one still targets the plan resource",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test,api-other",
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "attachResourceIds list covering the plan resource plus another one still targets the plan resource",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceIds":  []interface{}{"api-other", "api-test"},
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "comma-joined attachResourceId covering only other resources does not target the plan resource",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-other,api-third",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "duplicate resource in both forms still targets the plan resource",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test",
				"attachResourceIds":  []interface{}{"api-test"},
				"attachResourceType": "HttpApi",
			},
			want: true,
		},
		{
			name: "contract-drifted empty segment in attachResourceId does not target the plan resource",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "env-test",
				"attachResourceId":   "api-test,",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "different attach resource id",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-test",
				"environmentId":      "*",
				"attachResourceId":   "api-other",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
		{
			name: "different gateway",
			attachment: map[string]interface{}{
				"gatewayId":          "gw-other",
				"environmentId":      "*",
				"attachResourceId":   "api-test",
				"attachResourceType": "HttpApi",
			},
			want: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyAttachmentTargetsPlanResource(tc.attachment, plan); got != tc.want {
				t.Errorf("policyAttachmentTargetsPlanResource(%v) = %v, want %v", tc.attachment, got, tc.want)
			}
		})
	}

	// A comma-joined plan value could only originate from a state an older
	// revision recorded: it is one opaque resource id, so no entry targets
	// it — not even an entry covering the same set of resources.
	joinedPlan := *plan
	joinedPlan.AttachResourceId = types.StringValue("api-test,api-other")
	joinedEntry := map[string]interface{}{
		"gatewayId":          "gw-test",
		"environmentId":      "env-test",
		"attachResourceId":   "api-test,api-other",
		"attachResourceType": "HttpApi",
	}
	if policyAttachmentTargetsPlanResource(joinedEntry, &joinedPlan) {
		t.Errorf("policyAttachmentTargetsPlanResource(joined entry, joined plan) = true, want false")
	}
}

// TestUnitAliCloudApigPolicyAttachmentLostWritePreexistingNotAdopted models
// the P1 regression at the unit level: an attachment B already covers the
// declared attach point (recorded in another state or on the console), a
// fresh state runs Create, and the first create request fails on the
// transport — either before the request reaches the server (connection
// refused, so no create request was ever applied) or in flight after the
// server already answered it (a 409 whose response was lost). Both failures
// set createResponseLost, the retry meets Conflict.PolicyAttachConflict,
// ListPolicies resolves B, and the conflict resolution must fail without
// adopting B: adopting it would put B's lifecycle under this resource, so a
// later destroy of the fresh state would delete an attachment this
// configuration never declared. The error names B's id and the import
// recovery path instead.
func TestUnitAliCloudApigPolicyAttachmentLostWritePreexistingNotAdopted(t *testing.T) {
	plan := &policyAttachmentResourceModel{
		PolicyId:           types.StringValue("p-test"),
		GatewayId:          types.StringValue("gw-test"),
		EnvironmentId:      types.StringValue("env-test"),
		AttachResourceId:   types.StringValue("api-test"),
		AttachResourceType: types.StringValue("HttpApi"),
	}
	// The pre-existing attachment the ListPolicies lookup resolves: it
	// covers exactly the declared attach point, which is what makes the
	// old adoption path take it.
	preexisting := policyAttachmentConflict{adoptableId: "pr-preexisting"}
	conflict := &tea.SDKError{Code: tea.String("Conflict.PolicyAttachConflict"), Message: tea.String("code: 409, conflict")}

	// The first attempt fails on the transport in both shapes the P1 report
	// describes. Either way the flag is set — a connection refused before
	// the request left the client sets it exactly like a response lost in
	// flight — which is why the flag cannot authorize a takeover.
	firstAttempts := []struct {
		name string
		err  error
	}{
		{"first connection refused: the create request never reached the server", errors.New(`Post "https://apig.aliyuncs.com": dial tcp: connection refused`)},
		{"first response lost in flight: the 409 the server already answered never arrived", errors.New(`Post "https://apig.aliyuncs.com": read tcp 10.0.0.1:443->10.0.0.2:5555: connection reset by peer`)},
	}

	for _, attempt := range firstAttempts {
		t.Run(attempt.name, func(t *testing.T) {
			if !policyAttachmentCreateResponseLost(attempt.err) {
				t.Errorf("policyAttachmentCreateResponseLost(%v) = false, want true: the transport failure sets the flag even when the request never reached the server", attempt.err)
			}
			// The transport failure is retryable, so a retry follows; the
			// conflict it meets is not retried, so the 409 becomes the final
			// error of the Create call with the flag still set.
			if got := helper.ClassifyRetryError(attempt.err, policyAttachmentWritePolicy.ExtraRetryable); got == helper.RetryClassNonRetryable {
				t.Errorf("ClassifyRetryError(%v, write policy) = non-retryable, want retryable: the retry that meets the conflict never happens otherwise", attempt.err)
			}
			if got := helper.ClassifyRetryError(conflict, policyAttachmentWritePolicy.ExtraRetryable); got != helper.RetryClassNonRetryable {
				t.Errorf("ClassifyRetryError(%v, write policy) = %v, want non-retryable: the conflict is the final error the Create call reports", conflict, got)
			}
			if policyAttachmentCreateResponseLost(conflict) {
				t.Error("policyAttachmentCreateResponseLost(conflict) = true, want false: the retried conflict verdict was read, not lost")
			}
			if !policyAttachmentIsConflict(conflict) {
				t.Error("policyAttachmentIsConflict(conflict) = false, want true: the final error takes the conflict-resolution path")
			}

			gotDiags := policyAttachmentResolveConflict(plan, preexisting, nil, true)
			if !gotDiags.HasError() {
				t.Fatal("policyAttachmentResolveConflict(preexisting, lost) returned no error, want the cannot-be-attributed error")
			}
			var summary, detail string
			for _, d := range gotDiags {
				if d.Severity() == diag.SeverityError {
					summary, detail = d.Summary(), d.Detail()
					break
				}
			}
			// The title carries the attribution verdict; the detail carries
			// the unknown write result, the named id and the recovery path.
			if !strings.Contains(summary, "cannot be attributed to this apply") {
				t.Errorf("conflict-resolution error summary %q does not contain %q", summary, "cannot be attributed to this apply")
			}
			for _, wantSubstr := range []string{"the write result is unknown", "pr-preexisting", "does not take it over automatically", "terraform import"} {
				if !strings.Contains(detail, wantSubstr) {
					t.Errorf("conflict-resolution error detail %q does not contain %q", detail, wantSubstr)
				}
			}
			// The non-conflict final error with a lost first attempt records
			// nothing in the state either: its lookup note names B and the
			// import path, but the write result stays unknown.
			note := policyAttachmentUnresolvedLookupNote(preexisting, nil)
			for _, wantSubstr := range []string{"pr-preexisting", "not recorded in the state", "terraform import"} {
				if !strings.Contains(note, wantSubstr) {
					t.Errorf("unresolved-lookup note %q does not contain %q", note, wantSubstr)
				}
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachmentUnresolvedLookupNote covers the
// explanation a create error whose dispatched request lost its response
// appends for the id the state cannot recover: an exact-match entry is
// named with its id but deliberately left out of the state, with the
// import-or-remove recovery path; every other shape names the conflicting
// attachment id when ListPolicies reported one, so the recovery path stays
// actionable.
func TestUnitAliCloudApigPolicyAttachmentUnresolvedLookupNote(t *testing.T) {
	testCases := []struct {
		name       string
		lookup     policyAttachmentConflict
		lookupErr  error
		wantSubstr string
	}{
		{
			name:       "lookup failure reports the wrapped error",
			lookupErr:  errors.New("ListPolicies 503"),
			wantSubstr: "calling ListPolicies withAttachments failed",
		},
		{
			name: "exact-match entry names the attachment id and keeps it out of the state",
			lookup: policyAttachmentConflict{
				adoptableId: "pr-1",
			},
			wantSubstr: "resolved an attachment covering exactly the declared attach point (id pr-1), but it is not recorded in the state",
		},
		{
			name: "exact-match entry directs the import recovery path",
			lookup: policyAttachmentConflict{
				adoptableId: "pr-1",
			},
			wantSubstr: "terraform import",
		},
		{
			name: "wildcard entry names the conflicting attachment id",
			lookup: policyAttachmentConflict{
				environmentIndependent:   true,
				environmentIndependentId: "pr-2",
			},
			wantSubstr: "environment-independent (environmentId \"*\"), which covers every environment",
		},
		{
			name: "wildcard entry without a reported id stays identifiable",
			lookup: policyAttachmentConflict{
				environmentIndependent: true,
			},
			wantSubstr: "(an id ListPolicies did not report) as environment-independent",
		},
		{
			name: "scope mismatch names the conflicting attachment id",
			lookup: policyAttachmentConflict{
				scopeMismatch:   true,
				scopeMismatchId: "pr-3",
			},
			wantSubstr: "covering a different set of resources",
		},
		{
			name: "environment-scoped entry renders the attachment id and its environment",
			lookup: policyAttachmentConflict{
				environmentScoped:            true,
				environmentScopedId:          "pr-4",
				environmentScopedEnvironment: "env-x",
			},
			wantSubstr: "scoped to environment \"env-x\", and this plan omits environment_id",
		},
		{
			name:       "no matching entry reports the generic note",
			lookup:     policyAttachmentConflict{},
			wantSubstr: "no attachment covering exactly the declared attach point",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := policyAttachmentUnresolvedLookupNote(tc.lookup, tc.lookupErr); !strings.Contains(got, tc.wantSubstr) {
				t.Errorf("policyAttachmentUnresolvedLookupNote(...) = %q, want it to contain %q", got, tc.wantSubstr)
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachmentRetryPolicies covers the retry
// classification the policy-attachment call sites run under
// helper.RetryWithPolicy: the shared transient set — transport failures,
// client timeouts, throttling and 5xx — plus Conflict.DomainIsProcessing,
// which the APIG control plane answers while the gateway's policy state is
// converging, for the same verdict the policy resource of this package
// retries. The duplicate-attach conflict is deliberately non-retryable: it
// is a server verdict Create resolves into the conflict-resolution error
// that names the conflicting attachment, and retrying it would only re-ask
// for the same verdict.
func TestUnitAliCloudApigPolicyAttachmentRetryPolicies(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		// wantRetryable is the write policy's verdict; the read policy shares
		// the extra code, so its verdict on these errors is the same.
		wantRetryable bool
	}{
		{"nil error", nil, false},
		{"domain is processing", &tea.SDKError{Code: tea.String("Conflict.DomainIsProcessing"), Message: tea.String("code: 400, domain is processing")}, true},
		{"transport failure with quoted url", errors.New(`Post "https://apig.aliyuncs.com": dial tcp: connection reset`), true},
		{"transport failure with bare url", errors.New("Post https://apig.aliyuncs.com: EOF"), true},
		{"client timeout", sdkErrors.NewClientError(sdkErrors.TimeoutErrorCode, "timeout", nil), true},
		{"tea client timeout message", &tea.SDKError{Code: tea.String("Timeout"), Message: tea.String("Client.Timeout exceeded while awaiting headers")}, true},
		{"tea throttling code", &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("Requests throttled")}, true},
		{"tea service unavailable", &tea.SDKError{Code: tea.String("ServiceUnavailable"), Message: tea.String("service unavailable")}, true},
		{"tea server 5xx message", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}, true},
		{"duplicate-attach conflict is not retried", &tea.SDKError{Code: tea.String("Conflict.PolicyAttachConflict"), Message: tea.String("conflict")}, false},
		{"attachment not found is not retried", &tea.SDKError{Code: tea.String("NotFound.PolicyAttachmentNotFound"), Message: tea.String("not found")}, false},
		{"terminal 400 error", &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("code: 400, bad input")}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			for name, policy := range map[string]helper.RetryPolicy{
				"write": policyAttachmentWritePolicy,
				"read":  policyAttachmentReadPolicy,
			} {
				got := helper.ClassifyRetryError(tc.err, policy.ExtraRetryable)
				if (got != helper.RetryClassNonRetryable) != tc.wantRetryable {
					t.Errorf("ClassifyRetryError(%v, %s policy) = %v, retryable=%v, want retryable=%v", tc.err, name, got, got != helper.RetryClassNonRetryable, tc.wantRetryable)
				}
			}
		})
	}
}

// TestUnitAliCloudApigPolicyAttachmentResolveConflict covers the error a
// Conflict.PolicyAttachConflict fails with. No attachment is ever adopted:
// an exact-match attachment fails whether or not a dispatched create
// request of this very Create call lost its response — with a lost
// response the write result is unknown and the attachment cannot be
// attributed to this apply, without one it already existed on the server —
// and both errors name the conflicting attachment id and the import or
// removal recovery path. Wildcard and scope-mismatch shapes fail the same
// way, regardless of the response provenance.
func TestUnitAliCloudApigPolicyAttachmentResolveConflict(t *testing.T) {
	plan := &policyAttachmentResourceModel{
		PolicyId:           types.StringValue("p-test"),
		GatewayId:          types.StringValue("gw-test"),
		EnvironmentId:      types.StringValue("env-test"),
		AttachResourceId:   types.StringValue("api-test"),
		AttachResourceType: types.StringValue("HttpApi"),
	}

	testCases := []struct {
		name               string
		lookup             policyAttachmentConflict
		lookupErr          error
		createResponseLost bool
		wantErrSubstr      string
	}{
		{
			name:          "lookup failure fails with the unresolved-id error",
			lookupErr:     errors.New("ListPolicies 503"),
			wantErrSubstr: "resolving the existing attachment id failed",
		},
		{
			name: "pre-existing exact attachment is not taken over without a lost response",
			lookup: policyAttachmentConflict{
				adoptableId: "pr-1",
			},
			createResponseLost: false,
			wantErrSubstr:      "already existed on the server",
		},
		{
			name: "exact attachment after a lost create response is not taken over either: it cannot be attributed to this apply",
			lookup: policyAttachmentConflict{
				adoptableId: "pr-1",
			},
			createResponseLost: true,
			wantErrSubstr:      "does not take it over automatically",
		},
		{
			name: "exact attachment after a lost create response names the conflicting attachment id and the import recovery path",
			lookup: policyAttachmentConflict{
				adoptableId: "pr-1",
			},
			createResponseLost: true,
			wantErrSubstr:      "terraform import",
		},
		{
			name: "wildcard conflict names the conflicting attachment id and is not taken over",
			lookup: policyAttachmentConflict{
				environmentIndependent:   true,
				environmentIndependentId: "pr-2",
			},
			wantErrSubstr: "environment-independent attachment (id pr-2)",
		},
		{
			name: "wildcard conflict without a reported id stays identifiable",
			lookup: policyAttachmentConflict{
				environmentIndependent: true,
			},
			wantErrSubstr: "environment-independent attachment (an id ListPolicies did not report)",
		},
		{
			name: "wildcard conflict is not taken over even after a lost response",
			lookup: policyAttachmentConflict{
				environmentIndependent:   true,
				environmentIndependentId: "pr-2",
			},
			createResponseLost: true,
			wantErrSubstr:      "environment-independent attachment (id pr-2)",
		},
		{
			name: "scope mismatch names the conflicting attachment id and is not taken over",
			lookup: policyAttachmentConflict{
				scopeMismatch:   true,
				scopeMismatchId: "pr-3",
			},
			wantErrSubstr: "covers a different set of resources",
		},
		{
			name: "scope mismatch is not taken over even after a lost response",
			lookup: policyAttachmentConflict{
				scopeMismatch:   true,
				scopeMismatchId: "pr-3",
			},
			createResponseLost: true,
			wantErrSubstr:      "covers a different set of resources",
		},
		{
			name: "environment-scoped conflict renders the attachment id, its environment and the import recovery path",
			lookup: policyAttachmentConflict{
				environmentScoped:            true,
				environmentScopedId:          "pr-4",
				environmentScopedEnvironment: "env-x",
			},
			wantErrSubstr: "scoped to environment \"env-x\"",
		},
		{
			name: "environment-scoped conflict without a reported id keeps a usable recovery path",
			lookup: policyAttachmentConflict{
				environmentScoped:            true,
				environmentScopedEnvironment: "env-x",
			},
			wantErrSubstr: "import it once its id is known",
		},
		{
			name:          "unresolved conflict reports the full attach point",
			lookup:        policyAttachmentConflict{},
			wantErrSubstr: "no attachment matching the requested attach point",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotDiags := policyAttachmentResolveConflict(plan, tc.lookup, tc.lookupErr, tc.createResponseLost)
			if tc.wantErrSubstr == "" {
				if gotDiags.HasError() {
					t.Errorf("policyAttachmentResolveConflict unexpected error diagnostics: %v", gotDiags)
				}
				return
			}
			if !gotDiags.HasError() {
				t.Fatalf("policyAttachmentResolveConflict returned no error, want one containing %q", tc.wantErrSubstr)
			}
			var detail string
			for _, d := range gotDiags {
				if d.Severity() == diag.SeverityError {
					detail = d.Detail()
					break
				}
			}
			if !strings.Contains(detail, tc.wantErrSubstr) {
				t.Errorf("policyAttachmentResolveConflict error detail %q does not contain %q", detail, tc.wantErrSubstr)
			}
		})
	}
}

// ---- fault-injection unit tests for the createResponseLost flag ----
//
// The Create path is exercised through the Framework Configure hook against a
// local HTTP endpoint that answers CreatePolicyAttachment, the
// GetPolicyAttachment read-back, and the ListPolicies lookup. The scenarios
// reproduced here decide what an errored apply reports when the create
// timeouts budget is shorter than the server's answer: RetryWithPolicy
// abandons the in-flight create at the deadline and returns a context error,
// and the late answer — carrying either the attachment id (late success) or
// a lost-response-shaped error (late verdict) — arrives after Create has
// already read the flag and returned. The observable contract: the write
// result is unknown (the server may have applied the create), so the error
// must report it honestly instead of taking the plain branch that drops the
// id on the floor. The late scenarios also pin the wall-clock half of the
// data race on the plain flag — Create returned before the server answered,
// so the flag write that follows cannot be ordered before the read — which
// stands in for go test -race, unavailable in the CI quick runner; the
// missing happens-before edge itself is established from the helper's
// source: the abandoned goroutine's result lands in a buffered channel
// nobody drains.
//
// The late-verdict scenario answers with the SDK envelope whose message
// carries the client-timeout marker (the classifier's third documented
// shape) rather than a raw transport error: a plain-http test endpoint's
// transport errors keep the http scheme, which the classifier's prefix
// check does not match, and a self-signed https endpoint fails the
// handshake before any handler can delay. The envelope is a simulated
// service-verdicted stand-in for the documented transport shape, not an
// input the real API is known to produce.

// policyAttachmentCreateRequestLog counts the CreatePolicyAttachment POSTs,
// the GetPolicyAttachment read-backs, and the ListPolicies lookups the
// resource dispatched, so a test can assert the deadline abandoned the only
// in-flight create instead of dispatching a duplicate.
type policyAttachmentCreateRequestLog struct {
	mu      sync.Mutex
	creates int
	reads   int
	lists   int
}

func (l *policyAttachmentCreateRequestLog) recordCreate() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.creates++
}

func (l *policyAttachmentCreateRequestLog) recordRead() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.reads++
}

func (l *policyAttachmentCreateRequestLog) recordList() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lists++
}

func (l *policyAttachmentCreateRequestLog) createCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.creates
}

func (l *policyAttachmentCreateRequestLog) readCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reads
}

func (l *policyAttachmentCreateRequestLog) listCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lists
}

// Bodies the local endpoint answers with. The read-back matches the attach
// point the tests declare, and the lookup reports no attachment, so the
// healthy control converges without a conflict.
const (
	policyAttachmentCreateUnitCreateBody = `{"code":"Ok","data":{"policyAttachmentId":"pa-unit-attachment"}}`
	policyAttachmentCreateUnitReadBack   = `{"code":"Ok","data":{"policyId":"pol-unit","gatewayId":"gw-unit","environmentId":"env-unit","attachResourceId":"res-unit","attachResourceType":"Route","config":"k=v"}}`
	policyAttachmentCreateUnitLookupBody = `{"code":"Ok","data":{"items":[]}}`
)

// newPolicyAttachmentCreateUnitClient builds a real connectivity client
// against a local HTTP server. The create handler defers to the injected
// (status, body, delay) answer and reports when it finished answering on
// the returned channel, so a test can prove the server's verdict arrived
// after Create had already returned.
func newPolicyAttachmentCreateUnitClient(t *testing.T, create func() (int, string, time.Duration)) (*tfclient.AliyunClient, *policyAttachmentCreateRequestLog, <-chan time.Time) {
	t.Helper()
	requests := &policyAttachmentCreateRequestLog{}
	postDone := make(chan time.Time, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/policy-attachments":
			requests.recordCreate()
			status, body, delay := create()
			if delay > 0 {
				time.Sleep(delay)
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			postDone <- time.Now()
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/policy-attachments/"):
			requests.recordRead()
			_, _ = w.Write([]byte(policyAttachmentCreateUnitReadBack))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/policies":
			requests.recordList()
			_, _ = w.Write([]byte(policyAttachmentCreateUnitLookupBody))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	}))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return client, requests, postDone
}

// newPolicyAttachmentCreateUnitResource injects the mock client into the
// resource through the Framework Configure hook and returns the resource
// together with the schema and the object type used to build the plan and
// inspect the written state.
func newPolicyAttachmentCreateUnitResource(t *testing.T, client *tfclient.AliyunClient) (*policyAttachmentResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &policyAttachmentResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return r, schemaResp.Schema, objType
}

// policyAttachmentCreateUnitValue builds the apply-time Config (only the
// configured attributes are concrete) or Plan (Terraform marks every
// computed attribute unknown before apply) as a tftypes value of the
// resource's object type. The create timeouts value the plan carries is the
// budget RetryWithPolicy enforces, so a 1s budget with a 3s server answer
// abandons the in-flight create.
func policyAttachmentCreateUnitValue(t *testing.T, objType tftypes.Object, plan bool, createTimeout string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["policy_id"] = tftypes.NewValue(tftypes.String, "pol-unit")
	values["gateway_id"] = tftypes.NewValue(tftypes.String, "gw-unit")
	values["environment_id"] = tftypes.NewValue(tftypes.String, "env-unit")
	values["attach_resource_id"] = tftypes.NewValue(tftypes.String, "res-unit")
	values["attach_resource_type"] = tftypes.NewValue(tftypes.String, "Route")
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	values["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, createTimeout),
		"delete": tftypes.NewValue(tftypes.String, nil),
	})
	if plan {
		for _, name := range []string{"id", "config"} {
			values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
		}
	}
	return tftypes.NewValue(objType, values)
}

// policyAttachmentCreateUnitRun runs the real Create with the built plan
// against the mock-backed resource and records when Create returned. The
// response state starts as the null object — the state a fresh resource's
// create begins from — so whatever Create leaves there is exactly what an
// errored apply would persist.
func policyAttachmentCreateUnitRun(t *testing.T, r *policyAttachmentResource, schema fwschema.Schema, objType tftypes.Object, createTimeout string) (*fwresource.CreateResponse, time.Time) {
	t.Helper()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: policyAttachmentCreateUnitValue(t, objType, false, createTimeout)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: policyAttachmentCreateUnitValue(t, objType, true, createTimeout)},
	}, resp)
	return resp, time.Now()
}

// policyAttachmentCreateUnitStateString reads one string attribute out of
// the response state, distinguishing a concrete value from null and
// unknown.
func policyAttachmentCreateUnitStateString(t *testing.T, state tfsdk.State, name string) (value string, null, unknown bool) {
	t.Helper()
	var v types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return v.ValueString(), v.IsNull(), v.IsUnknown()
}

// policyAttachmentCreateUnitDetail joins the error details Create reported,
// so a test can assert on the wording of the create failure.
func policyAttachmentCreateUnitDetail(resp *fwresource.CreateResponse) string {
	var sb strings.Builder
	for _, d := range resp.Diagnostics.Errors() {
		sb.WriteString(d.Detail())
		sb.WriteString("\n")
	}
	return sb.String()
}

// TestUnitAliCloudApigPolicyAttachmentCreateHealthyControl is the control:
// the create answer is immediate, the read-back matches the attach point,
// and the lookup reports no conflict. The state must carry the id and the
// read-back values, and exactly one create and one read-back may be
// dispatched.
func TestUnitAliCloudApigPolicyAttachmentCreateHealthyControl(t *testing.T) {
	client, requests, _ := newPolicyAttachmentCreateUnitClient(t, func() (int, string, time.Duration) {
		return http.StatusOK, policyAttachmentCreateUnitCreateBody, 0
	})
	r, schema, objType := newPolicyAttachmentCreateUnitResource(t, client)

	resp, _ := policyAttachmentCreateUnitRun(t, r, schema, objType, "60s")

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("the healthy control must write the state")
	}
	if id, null, unknown := policyAttachmentCreateUnitStateString(t, resp.State, "id"); id != "pa-unit-attachment" || null || unknown {
		t.Fatalf("id = %q (null=%v, unknown=%v), want pa-unit-attachment", id, null, unknown)
	}
	if policyId, null, unknown := policyAttachmentCreateUnitStateString(t, resp.State, "policy_id"); policyId != "pol-unit" || null || unknown {
		t.Fatalf("policy_id = %q (null=%v, unknown=%v), want pol-unit", policyId, null, unknown)
	}
	if config, null, unknown := policyAttachmentCreateUnitStateString(t, resp.State, "config"); config != "k=v" || null || unknown {
		t.Fatalf("config = %q (null=%v, unknown=%v), want k=v", config, null, unknown)
	}
	if got := requests.createCount(); got != 1 {
		t.Fatalf("create requests = %d, want 1", got)
	}
	if got := requests.readCount(); got != 1 {
		t.Fatalf("read-back requests = %d, want 1", got)
	}
	if got := requests.listCount(); got != 0 {
		t.Fatalf("lookup requests = %d, want 0", got)
	}
}

// TestUnitAliCloudApigPolicyAttachmentCreateLateSuccessDropsId reproduces
// the late-success case: the create budget (1s) is shorter than the server's
// answer (3s), so RetryWithPolicy abandons the only in-flight create at the
// deadline while the server goes on to apply it. The late answer carries the
// attachment id, but Create has already returned the plain deadline error
// and never set the flag — the closure's callErr is nil — so the write
// result is not reported as unknown. The server may hold the created
// attachment, yet the state stays null and the error carries neither the id
// nor the resolution path: the honest unknown-write wording must appear.
func TestUnitAliCloudApigPolicyAttachmentCreateLateSuccessDropsId(t *testing.T) {
	client, requests, postDone := newPolicyAttachmentCreateUnitClient(t, func() (int, string, time.Duration) {
		return http.StatusOK, policyAttachmentCreateUnitCreateBody, 3 * time.Second
	})
	r, schema, objType := newPolicyAttachmentCreateUnitResource(t, client)

	resp, createReturned := policyAttachmentCreateUnitRun(t, r, schema, objType, "1s")

	if !resp.Diagnostics.HasError() {
		t.Fatal("the abandoned create must fail")
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the unknown-write path must not record state, got %v", resp.State.Raw)
	}
	detail := policyAttachmentCreateUnitDetail(resp)
	if !strings.Contains(detail, "a create request of this apply lost its response") {
		t.Fatalf("a deadline that abandoned an in-flight create must report the unknown write result, got detail: %s", detail)
	}
	var postCompleted time.Time
	select {
	case postCompleted = <-postDone:
	case <-time.After(10 * time.Second):
		t.Fatal("the create request never completed")
	}
	if !createReturned.Before(postCompleted) {
		t.Fatalf("Create returned at %v but the server only answered at %v: the attachment id the late answer carries was dropped with the response", createReturned, postCompleted)
	}
	if got := requests.createCount(); got != 1 {
		t.Fatalf("create requests = %d, want 1 (the deadline abandoned the only in-flight create)", got)
	}
}

// TestUnitAliCloudApigPolicyAttachmentCreateLateVerdictMissesUnknownWrite
// reproduces the late-verdict case: the server answers the create after the
// budget with an error the lost-response classifier matches, so the
// abandoned closure writes createResponseLost after Create has already read
// the flag. The plain bool has no synchronization edge with the helper's
// abandoned goroutine — the write is a data race under the Go memory model
// even with a seconds-wide wall-clock gap — and its observable defect is
// that the deadline error takes the plain branch, so the honest
// unknown-write wording never appears. The wall-clock half of the race is
// pinned by the ordering assertion: the flag write can only happen after
// the server answered, which is after Create returned.
func TestUnitAliCloudApigPolicyAttachmentCreateLateVerdictMissesUnknownWrite(t *testing.T) {
	client, requests, postDone := newPolicyAttachmentCreateUnitClient(t, func() (int, string, time.Duration) {
		return http.StatusOK, `{"code":"Timeout","message":"Client.Timeout or context deadline exceeded while awaiting response"}`, 3 * time.Second
	})
	r, schema, objType := newPolicyAttachmentCreateUnitResource(t, client)

	resp, createReturned := policyAttachmentCreateUnitRun(t, r, schema, objType, "1s")

	if !resp.Diagnostics.HasError() {
		t.Fatal("the abandoned create must fail")
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the unknown-write path must not record state, got %v", resp.State.Raw)
	}
	detail := policyAttachmentCreateUnitDetail(resp)
	if !strings.Contains(detail, "a create request of this apply lost its response") {
		t.Fatalf("a deadline that abandoned a create whose late verdict says the response was lost must report the unknown write result, got detail: %s", detail)
	}
	var postCompleted time.Time
	select {
	case postCompleted = <-postDone:
	case <-time.After(10 * time.Second):
		t.Fatal("the create request never completed")
	}
	if !createReturned.Before(postCompleted) {
		t.Fatalf("Create returned at %v but the server only answered at %v: the flag write the late verdict triggers happens after Create already read the flag", createReturned, postCompleted)
	}
	if got := requests.createCount(); got != 1 {
		t.Fatalf("create requests = %d, want 1 (the deadline abandoned the only in-flight create)", got)
	}
}

// TestUnitAliCloudApigPolicyAttachmentCreateInTimeLostResponseControl is
// the control for the flag mechanism: the transport fails — the endpoint is
// unreachable — while the retry loop is still listening, so the closure's
// flag write happens before Create reads it (the result channel establishes
// the happens-before edge) and the honest unknown-write error appears on
// this revision already. The connect timeout bounds a filtered port so the
// dial cannot hang past the budget; no request counter applies because no
// server exists to answer.
func TestUnitAliCloudApigPolicyAttachmentCreateInTimeLostResponseControl(t *testing.T) {
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "https",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientConnectTimeout: 3000,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", "127.0.0.1:1")
	r, schema, objType := newPolicyAttachmentCreateUnitResource(t, client)

	resp, _ := policyAttachmentCreateUnitRun(t, r, schema, objType, "60s")

	if !resp.Diagnostics.HasError() {
		t.Fatal("the failed create must report an error")
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the unknown-write path must not record state, got %v", resp.State.Raw)
	}
	detail := policyAttachmentCreateUnitDetail(resp)
	if !strings.Contains(detail, "a create request of this apply lost its response") {
		t.Fatalf("an in-time lost response must take the honest unknown-write branch, got detail: %s", detail)
	}
	if !strings.Contains(detail, "calling ListPolicies withAttachments failed") {
		t.Fatalf("the lookup against the unreachable endpoint must fail into the note, got detail: %s", detail)
	}
}

// TestUnitAliCloudApigPolicyAttachmentResetEnvironmentForReplacement pins the
// replacement reset: an omitted environment_id is carried over from the prior
// state by UseStateForUnknown, so when another RequiresReplace attribute
// changes the replacement plan must send it back to unknown; Create then
// omits environmentId and the server assigns the new mount scope. A
// timeouts-only update keeps the recorded value, and a configured
// environment_id is never touched.
func TestUnitAliCloudApigPolicyAttachmentResetEnvironmentForReplacement(t *testing.T) {
	omittedConfig := policyAttachmentResourceModel{
		PolicyId:           types.StringValue("policy-old"),
		GatewayId:          types.StringValue("gw-1"),
		EnvironmentId:      types.StringNull(),
		AttachResourceId:   types.StringValue("gw-1"),
		AttachResourceType: types.StringValue("Gateway"),
	}
	state := policyAttachmentResourceModel{
		PolicyId:           types.StringValue("policy-old"),
		GatewayId:          types.StringValue("gw-1"),
		EnvironmentId:      types.StringValue("*"),
		AttachResourceId:   types.StringValue("gw-1"),
		AttachResourceType: types.StringValue("Gateway"),
	}
	planFromState := state

	testCases := []struct {
		name        string
		config      policyAttachmentResourceModel
		plan        policyAttachmentResourceModel
		state       policyAttachmentResourceModel
		wantChanged bool
		wantEnv     types.String
	}{
		{
			name:    "timeouts-only update keeps the recorded environment",
			config:  omittedConfig,
			plan:    planFromState,
			state:   state,
			wantEnv: types.StringValue("*"),
		},
		{
			name: "policy replacement resets an omitted environment",
			config: func() policyAttachmentResourceModel {
				config := omittedConfig
				config.PolicyId = types.StringValue("policy-new")
				return config
			}(),
			plan: func() policyAttachmentResourceModel {
				plan := planFromState
				plan.PolicyId = types.StringValue("policy-new")
				return plan
			}(),
			state:       state,
			wantChanged: true,
			wantEnv:     types.StringUnknown(),
		},
		{
			name: "gateway replacement resets an omitted environment",
			config: func() policyAttachmentResourceModel {
				config := omittedConfig
				config.GatewayId = types.StringValue("gw-2")
				config.AttachResourceId = types.StringValue("gw-2")
				return config
			}(),
			plan: func() policyAttachmentResourceModel {
				plan := planFromState
				plan.GatewayId = types.StringValue("gw-2")
				plan.AttachResourceId = types.StringValue("gw-2")
				return plan
			}(),
			state:       state,
			wantChanged: true,
			wantEnv:     types.StringUnknown(),
		},
		{
			name: "attach resource type replacement resets an omitted environment",
			config: func() policyAttachmentResourceModel {
				config := omittedConfig
				config.AttachResourceType = types.StringValue("HttpApi")
				return config
			}(),
			plan: func() policyAttachmentResourceModel {
				plan := planFromState
				plan.AttachResourceType = types.StringValue("HttpApi")
				return plan
			}(),
			state:       state,
			wantChanged: true,
			wantEnv:     types.StringUnknown(),
		},
		{
			name: "configured environment is kept on replacement",
			config: func() policyAttachmentResourceModel {
				config := omittedConfig
				config.EnvironmentId = types.StringValue("env-1")
				config.PolicyId = types.StringValue("policy-new")
				return config
			}(),
			plan: func() policyAttachmentResourceModel {
				plan := planFromState
				plan.EnvironmentId = types.StringValue("env-1")
				plan.PolicyId = types.StringValue("policy-new")
				return plan
			}(),
			state:   state,
			wantEnv: types.StringValue("env-1"),
		},
		{
			name: "configured environment change is kept",
			config: func() policyAttachmentResourceModel {
				config := omittedConfig
				config.EnvironmentId = types.StringValue("env-2")
				return config
			}(),
			plan: func() policyAttachmentResourceModel {
				plan := planFromState
				plan.EnvironmentId = types.StringValue("env-2")
				return plan
			}(),
			state:   state,
			wantEnv: types.StringValue("env-2"),
		},
		{
			name: "upstream attribute planned unknown triggers the reset",
			config: func() policyAttachmentResourceModel {
				config := omittedConfig
				config.GatewayId = types.StringUnknown()
				return config
			}(),
			plan: func() policyAttachmentResourceModel {
				plan := planFromState
				plan.GatewayId = types.StringUnknown()
				return plan
			}(),
			state:       state,
			wantChanged: true,
			wantEnv:     types.StringUnknown(),
		},
		{
			name:   "unknown environment with null configuration is not a change",
			config: omittedConfig,
			plan: func() policyAttachmentResourceModel {
				plan := planFromState
				plan.EnvironmentId = types.StringUnknown()
				return plan
			}(),
			state: func() policyAttachmentResourceModel {
				state := state
				state.EnvironmentId = types.StringNull()
				return state
			}(),
			wantChanged: false,
			wantEnv:     types.StringUnknown(),
		},
		{
			name: "policy replacement with a null prior environment resets it",
			config: func() policyAttachmentResourceModel {
				config := omittedConfig
				config.PolicyId = types.StringValue("policy-new")
				return config
			}(),
			plan: func() policyAttachmentResourceModel {
				plan := planFromState
				plan.PolicyId = types.StringValue("policy-new")
				plan.EnvironmentId = types.StringUnknown()
				return plan
			}(),
			state: func() policyAttachmentResourceModel {
				state := state
				state.EnvironmentId = types.StringNull()
				return state
			}(),
			wantChanged: true,
			wantEnv:     types.StringUnknown(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, changed := policyAttachmentResetEnvironmentForReplacement(tc.config, tc.plan, tc.state)
			if changed != tc.wantChanged {
				t.Fatalf("changed = %v, want %v", changed, tc.wantChanged)
			}
			if !got.EnvironmentId.Equal(tc.wantEnv) {
				t.Fatalf("environment_id = %v, want %v", got.EnvironmentId, tc.wantEnv)
			}
		})
	}
}

func TestUnitAliCloudApigPolicyAttachmentAttachResourceTypeOpenValues(t *testing.T) {
	r := &policyAttachmentResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	typeAttr, ok := schemaResp.Schema.Attributes["attach_resource_type"].(fwschema.StringAttribute)
	if !ok {
		t.Fatalf("attach_resource_type attribute is %T, want fwschema.StringAttribute", schemaResp.Schema.Attributes["attach_resource_type"])
	}
	acceptedValues := []string{
		"AgentApi", "GatewayServicePort",
		"Domain", "Gateway", "GatewayRoute", "GatewayService", "HttpApi",
		"Operation", "Route", "Service", "ServicePort", "LLMApi",
	}
	for _, value := range acceptedValues {
		resp := &validator.StringResponse{}
		for _, v := range typeAttr.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("attach_resource_type"),
				ConfigValue: types.StringValue(value),
			}, resp)
		}
		if resp.Diagnostics.HasError() {
			t.Fatalf("attach_resource_type %q must pass schema validation, got: %v", value, resp.Diagnostics)
		}
	}

	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	objectValue := func(attachResourceType string) tftypes.Value {
		values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for name, attrType := range objType.AttributeTypes {
			values[name] = tftypes.NewValue(attrType, nil)
		}
		values["id"] = tftypes.NewValue(tftypes.String, "pr-agent-api")
		values["policy_id"] = tftypes.NewValue(tftypes.String, "policy-unit")
		values["gateway_id"] = tftypes.NewValue(tftypes.String, "gw-unit")
		values["environment_id"] = tftypes.NewValue(tftypes.String, "env-unit")
		values["attach_resource_id"] = tftypes.NewValue(tftypes.String, "api-unit")
		values["attach_resource_type"] = tftypes.NewValue(tftypes.String, attachResourceType)
		values["config"] = tftypes.NewValue(tftypes.String, "{}")
		timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
		if !ok {
			t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
		}
		values["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, nil),
			"delete": tftypes.NewValue(tftypes.String, nil),
		})
		return tftypes.NewValue(objType, values)
	}

	planResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: objectValue("AgentApi")}}
	r.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: objectValue("AgentApi")},
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: objectValue("AgentApi")},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: objectValue("AgentApi")},
	}, planResp)
	if planResp.Diagnostics.HasError() {
		t.Fatalf("planning an existing attachment with attach_resource_type %q: %v", "AgentApi", planResp.Diagnostics)
	}
	var planned policyAttachmentResourceModel
	if diags := planResp.Plan.Get(context.Background(), &planned); diags.HasError() {
		t.Fatalf("reading the plan: %v", diags)
	}
	if planned.AttachResourceType.ValueString() != "AgentApi" {
		t.Fatalf("planned attach_resource_type = %q, want %q", planned.AttachResourceType.ValueString(), "AgentApi")
	}

	nullObject := tftypes.NewValue(objType, nil)
	destroyResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: nullObject}}
	r.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: nullObject},
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: nullObject},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: objectValue("AgentApi")},
	}, destroyResp)
	if destroyResp.Diagnostics.HasError() {
		t.Fatalf("destroy plan for attach_resource_type %q: %v", "AgentApi", destroyResp.Diagnostics)
	}
}
