package clickhouse

import (
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// TestUnitClickHouseEnterpriseDBClusterAccountCollectedWithCluster covers the
// precise error-code classification used by DeleteAccount: only a SuperAccount
// whose DeleteAccount failure carries the IncorrectAccountType error code is
// treated as collected together with its cluster. Everything else, including
// the same error on a NormalAccount and other error codes on a SuperAccount,
// must keep failing so unexpected API errors are not swallowed.
func TestUnitClickHouseEnterpriseDBClusterAccountCollectedWithCluster(t *testing.T) {
	incorrectAccountTypeErr := &tea.SDKError{
		Code:       tea.String("IncorrectAccountType"),
		Data:       tea.String("IncorrectAccountType"),
		Message:    tea.String("The account type does not support this operation."),
		StatusCode: tea.Int(403),
	}
	incorrectAccountTypeWrapped := errs.WrapErrorf(incorrectAccountTypeErr, errs.DefaultErrorMsg, "db-abc:super", "DeleteAccount", errs.AlibabaCloudSdkGoERROR)

	testCases := []struct {
		name        string
		accountType string
		err         error
		expected    bool
	}{
		{
			name:        "SuperAccount_delete_rejected_with_IncorrectAccountType_is_collected_with_cluster",
			accountType: "SuperAccount",
			err:         incorrectAccountTypeErr,
			expected:    true,
		},
		{
			name:        "SuperAccount_delete_rejected_with_wrapped_IncorrectAccountType_is_collected_with_cluster",
			accountType: "SuperAccount",
			err:         incorrectAccountTypeWrapped,
			expected:    true,
		},
		{
			name:        "NormalAccount_delete_rejected_with_IncorrectAccountType_still_fails",
			accountType: "NormalAccount",
			err:         incorrectAccountTypeErr,
			expected:    false,
		},
		{
			name:        "SuperAccount_delete_rejected_with_other_error_code_still_fails",
			accountType: "SuperAccount",
			err: &tea.SDKError{
				Code:       tea.String("IncorrectAccountStatus"),
				Data:       tea.String("IncorrectAccountStatus"),
				Message:    tea.String("The account status does not support this operation."),
				StatusCode: tea.Int(403),
			},
			expected: false,
		},
		{
			name:        "SuperAccount_delete_rejected_with_unrelated_403_code_still_fails",
			accountType: "SuperAccount",
			err: &tea.SDKError{
				Code:       tea.String("Forbidden.RAM"),
				Data:       tea.String("Forbidden.RAM"),
				Message:    tea.String("Not authorized to perform this operation."),
				StatusCode: tea.Int(403),
			},
			expected: false,
		},
		{
			name:        "SuperAccount_delete_with_nil_error_still_fails",
			accountType: "SuperAccount",
			err:         nil,
			expected:    false,
		},
		{
			name:        "empty_account_type_with_IncorrectAccountType_still_fails",
			accountType: "",
			err:         incorrectAccountTypeErr,
			expected:    false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := clickHouseEnterpriseDBClusterAccountCollectedWithCluster(testCase.accountType, testCase.err)
			if actual != testCase.expected {
				t.Fatalf("clickHouseEnterpriseDBClusterAccountCollectedWithCluster(%q, err) = %v, expected %v", testCase.accountType, actual, testCase.expected)
			}
		})
	}
}

// TestUnitClickHouseEnterpriseDBClusterAccountStandaloneDeleteRejected covers
// the explicit failure of a standalone SuperAccount delete after the
// governance ruling (Aone 89713150): a SuperAccount can only be collected
// together with its cluster, so a delete while the cluster is retained is a
// rejection, not a completed deletion. The rejected DeleteAccount is
// returned as an error that keeps the resource in the Terraform state (the
// account does still exist on the cloud side) and carries the original 403
// rejection, including its RequestId, as the error cause.
func TestUnitClickHouseEnterpriseDBClusterAccountStandaloneDeleteRejected(t *testing.T) {
	deleteErr := errs.WrapErrorf(&tea.SDKError{
		Code:       tea.String("IncorrectAccountType"),
		Data:       tea.String("IncorrectAccountType"),
		Message:    tea.String("The account type does not support this operation."),
		StatusCode: tea.Int(403),
	}, errs.DefaultErrorMsg, "cc-abc:super", "DeleteAccount", errs.AlibabaCloudSdkGoERROR)

	d := schema.TestResourceDataRaw(t, ResourceClickHouseEnterpriseDBClusterAccount().Schema, map[string]interface{}{
		"account_type": "SuperAccount",
	})
	d.SetId("cc-abc:super")

	err := clickHouseEnterpriseDBClusterAccountStandaloneDeleteRejected([]string{"cc-abc", "super"}, deleteErr)
	if err == nil {
		t.Fatalf("expected the standalone SuperAccount delete to fail, got nil")
	}
	if d.Id() != "cc-abc:super" {
		t.Fatalf("expected the resource ID to be kept so the SuperAccount stays in the state, got %q", d.Id())
	}
	// The first three expectations pin the recovery guidance; "DeleteAccount"
	// proves the original 403 rejection, including its RequestId, survives as
	// the error cause instead of being swallowed by the guidance wrapper.
	for _, expected := range []string{"super", "cc-abc", "cannot be deleted on its own", "DeleteAccount"} {
		if !strings.Contains(err.Error(), expected) {
			t.Fatalf("expected the delete error to mention %q, got %q", expected, err.Error())
		}
	}
}

// TestUnitClickHouseEnterpriseDBClusterAccountDeleteAbandonSkipsDeleteAccount
// is the request-level proof of the provider-local deletion_policy: Delete
// with an explicit ABANDON recorded in the prior state must return success
// before the DeleteAccount request is built, while the default DELETE and a
// legacy state missing the field must still enter the DeleteAccount request
// path. The meta is deliberately nil for the non-ABANDON cases: the very
// first statement of the request path dereferences the client
// (meta.(*connectivity.AliyunClient)) and panics, so a recovered panic proves
// execution proceeded past the policy check toward DeleteAccount, and a nil
// error without a panic proves the request was skipped.
func TestUnitClickHouseEnterpriseDBClusterAccountDeleteAbandonSkipsDeleteAccount(t *testing.T) {
	testCases := []struct {
		name           string
		deletionPolicy interface{}
		expectSkip     bool
	}{
		{
			name:           "explicit ABANDON in prior state returns success before DeleteAccount",
			deletionPolicy: "ABANDON",
			expectSkip:     true,
		},
		{
			name:           "explicit DELETE in prior state still enters the DeleteAccount request path",
			deletionPolicy: "DELETE",
			expectSkip:     false,
		},
		{
			name:           "legacy prior state without deletion_policy still enters the DeleteAccount request path",
			deletionPolicy: "",
			expectSkip:     false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, ResourceClickHouseEnterpriseDBClusterAccount().Schema, map[string]interface{}{
				"account_type":    "SuperAccount",
				"deletion_policy": testCase.deletionPolicy,
			})
			d.SetId("cc-abc:super")

			var panicked bool
			func() {
				defer func() {
					if r := recover(); r != nil {
						panicked = true
					}
				}()
				err := resourceAliCloudClickHouseEnterpriseDBClusterAccountDelete(d, nil)
				if testCase.expectSkip && err != nil {
					t.Fatalf("expected the ABANDON delete to return success without calling DeleteAccount, got error: %v", err)
				}
				if !testCase.expectSkip {
					t.Fatalf("expected the delete to enter the DeleteAccount request path instead of returning %v", err)
				}
			}()
			if testCase.expectSkip && panicked {
				t.Fatalf("expected the ABANDON delete to skip the DeleteAccount request, but execution reached the client")
			}
			if !testCase.expectSkip && !panicked {
				t.Fatalf("expected the delete to enter the DeleteAccount request path, but it was skipped")
			}
		})
	}
}

// TestUnitClickHouseEnterpriseDBClusterAccountImportSeedsDefaultDeletionPolicy
// pins the importer seeding of the provider-local deletion_policy: the API
// never returns the policy, so without seeding the default an imported state
// carries no value and a post-import plan reports a spurious update, which
// is exactly the DocsExampleTest import-verify failure fixed here.
func TestUnitClickHouseEnterpriseDBClusterAccountImportSeedsDefaultDeletionPolicy(t *testing.T) {
	importer := ResourceClickHouseEnterpriseDBClusterAccount().Importer
	if importer == nil || importer.State == nil {
		t.Fatalf("expected the resource to declare a custom importer state function")
	}

	d := schema.TestResourceDataRaw(t, ResourceClickHouseEnterpriseDBClusterAccount().Schema, map[string]interface{}{})
	d.SetId("cc-abc:super")

	results, err := importer.State(d, nil)
	if err != nil {
		t.Fatalf("expected the importer state function to succeed, got error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected the importer to return exactly one resource, got %d", len(results))
	}
	if got := results[0].Get("deletion_policy"); got != "DELETE" {
		t.Fatalf("expected the importer to seed the default deletion_policy DELETE, got %v", got)
	}
}
