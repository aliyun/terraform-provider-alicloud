package apig

import (
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// TestUnitAliCloudApigPolicyAttachmentsLookupName covers the name_regex
// fallback of the attachments data source: a policy whose ListPolicies item
// omitted the name is resolved through DescribeApigPolicy before the regex
// runs, and the decision of policyAttachmentsLookupName — which Read turns
// into a failed read — decides what a failed detail lookup means. A lookup
// error other than the policy's absence, the P1's injected 403, must fail
// the read naming the policy ID: with the name unknown, silently skipping
// the policy would drop all of its attachments from the result and make
// for_each consumers plan their deletion. An absent policy and a successful
// lookup of a genuinely unnamed policy both keep the empty name, so only a
// pattern that does not match the empty string skips the policy — an honest
// filter result rather than a swallowed lookup failure. The live 403 itself
// was reproduced by the review that reported the P1; this unit regression
// pins the classification the Read loop runs on.
func TestUnitAliCloudApigPolicyAttachmentsLookupName(t *testing.T) {
	forbidden := errs.WrapErrorf(
		&tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("code: 403, request forbidden"), StatusCode: tea.Int(403)},
		errs.DefaultErrorMsg, "p-1", "/v2/policies/p-1", errs.AlibabaCloudSdkGoERROR)
	gone := errs.WrapErrorf(errs.NotFoundErr("Policy", "p-1"), errs.NotFoundMsg, nil)

	testCases := []struct {
		name          string
		detail        map[string]interface{}
		lookupErr     error
		wantName      string
		wantErrSubstr string
	}{
		{
			name:      "successful lookup returns the detail name the regex matches",
			detail:    map[string]interface{}{"name": "tf-testacc-policy"},
			lookupErr: nil,
			wantName:  "tf-testacc-policy",
		},
		{
			name:      "successful lookup of an unnamed policy keeps the empty name for the regex to match or skip honestly",
			detail:    map[string]interface{}{},
			lookupErr: nil,
			wantName:  "",
		},
		{
			name:      "successful lookup carrying a non-string name keeps the empty name",
			detail:    map[string]interface{}{"name": 42},
			lookupErr: nil,
			wantName:  "",
		},
		{
			name:          "403 detail lookup fails the read and names the policy id",
			detail:        nil,
			lookupErr:     forbidden,
			wantName:      "",
			wantErrSubstr: "p-1",
		},
		{
			name:          "403 read failure keeps the SDK error for diagnosis",
			detail:        nil,
			lookupErr:     forbidden,
			wantName:      "",
			wantErrSubstr: "403",
		},
		{
			name:   "SDK 404 is classified as absence, not a read failure",
			detail: nil,
			lookupErr: errs.WrapErrorf(&tea.SDKError{Code: tea.String("NotFound"), Message: tea.String("code: 404, not found"), StatusCode: tea.Int(404)},
				errs.DefaultErrorMsg, "p-1", "/v2/policies/p-1", errs.AlibabaCloudSdkGoERROR),
			wantName: "",
		},
		{
			name:      "policy not found keeps the empty name for the regex",
			detail:    nil,
			lookupErr: gone,
			wantName:  "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, diags := policyAttachmentsLookupName("p-1", "", tc.detail, tc.lookupErr)
			if tc.wantErrSubstr == "" {
				if diags.HasError() {
					t.Fatalf("policyAttachmentsLookupName unexpected error diagnostics: %v", diags)
				}
				if got != tc.wantName {
					t.Errorf("policyAttachmentsLookupName name = %q, want %q", got, tc.wantName)
				}
				return
			}
			if !diags.HasError() {
				t.Fatalf("policyAttachmentsLookupName returned no error, want one containing %q", tc.wantErrSubstr)
			}
			var summary, detail string
			for _, d := range diags {
				if d.Severity() == diag.SeverityError {
					summary, detail = d.Summary(), d.Detail()
					break
				}
			}
			if !strings.Contains(summary+detail, tc.wantErrSubstr) {
				t.Errorf("policyAttachmentsLookupName error (summary %q, detail %q) does not contain %q", summary, detail, tc.wantErrSubstr)
			}
		})
	}
}
