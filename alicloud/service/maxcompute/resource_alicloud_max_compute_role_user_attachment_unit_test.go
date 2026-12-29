package maxcompute

import (
	"fmt"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitIsMaxComputeRoleUserAttachmentUserNotReady(t *testing.T) {
	notReady := &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("the user v4_123 does not exist")}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "tenant_registration_is_not_visible_yet", err: notReady, want: true},
		{name: "observed_tenant_registration_message", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("code: 404, the user v4_300300010926039519 does not exist (MC RequestID: test)")}, want: true},
		{name: "standard_unwrap_tenant_registration_is_not_visible_yet", err: fmt.Errorf("describe: %w", notReady), want: true},
		{name: "wrapped_tenant_registration_is_not_visible_yet", err: errs.WrapErrorf(notReady, errs.DefaultErrorMsg, "p&r&u", "/api/v1/projects/p/roles/r/users", errs.AlibabaCloudSdkGoERROR), want: true},
		{name: "role_missing_is_not_user_propagation", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("role does not exist")}, want: false},
		{name: "project_missing_is_not_user_propagation", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("the project does not exist")}, want: false},
		{name: "code_prefix_is_not_exact_object_not_exist", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT"), Message: tea.String("the user v4_123 does not exist")}, want: false},
		{name: "data_mention_does_not_replace_other_code", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("the user v4_123 does not exist"), Data: tea.String("OBJECT_NOT_EXIST")}, want: false},
		{name: "role_clause_is_not_user_absence", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("role does not exist; the user v4_123 is invalid")}, want: false},
		{name: "role_prefix_cannot_be_spliced_with_user_absence", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("role does not exist; the user v4_123 does not exist")}, want: false},
		{name: "project_prefix_cannot_be_spliced_with_user_absence", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("project does not exist; the user v4_123 does not exist")}, want: false},
		{name: "form_feed_is_not_a_valid_user_id", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("the user v4_123\f does not exist")}, want: false},
		{name: "vertical_tab_is_not_a_valid_user_id", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("the user v4_123\v does not exist")}, want: false},
		{name: "nbsp_is_not_a_valid_user_id", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("the user v4_123\u00a0 does not exist")}, want: false},
		{name: "non_v4_user_id_is_not_the_observed_propagation_case", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("the user ram_123 does not exist")}, want: false},
		{name: "other_error_code_is_not_user_propagation", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("the user v4_123 does not exist")}, want: false},
		{name: "non_404_is_not_user_propagation", err: &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("the user v4_123 does not exist")}, want: false},
		{name: "nil_error_is_not_retryable", err: nil, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isMaxComputeRoleUserAttachmentUserNotReady(tc.err); got != tc.want {
				t.Fatalf("isMaxComputeRoleUserAttachmentUserNotReady(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitResourceAliCloudMaxComputeRoleUserAttachmentReadWithDescribe(t *testing.T) {
	const id = "project&role_admin&RAM$user"
	providerNotFound := errs.WrapErrorf(errs.NotFoundErr("RoleUserAttachment", id), errs.NotFoundMsg, map[string]interface{}{})
	cases := []struct {
		name         string
		object       map[string]interface{}
		err          error
		standardWrap bool
		wantErr      bool
		wantID       string
	}{
		{
			name:    "role_error_with_not_found_text_preserves_state",
			err:     &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("NotFound")},
			wantErr: true,
			wantID:  id,
		},
		{
			name:         "role_error_with_not_found_text_standard_wrap_preserves_state",
			err:          &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("NotFound")},
			standardWrap: true,
			wantErr:      true,
			wantID:       id,
		},
		{
			name:    "member_not_found_text_preserves_state",
			err:     &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("ILLEGAL_ARGUMENT"), Message: tea.String("MemberNotFound")},
			wantErr: true,
			wantID:  id,
		},
		{
			name:   "provider_not_found_clears_state",
			err:    providerNotFound,
			wantID: "",
		},
		{
			name:   "typed_not_found_clears_state",
			err:    &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("OBJECT_NOT_EXIST"), Message: tea.String("role does not exist")},
			wantID: "",
		},
		{
			name:   "matching_target_is_read_into_state",
			object: map[string]interface{}{"name": "RAM$user"},
			wantID: id,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudMaxComputeRoleUserAttachment().Schema, map[string]interface{}{})
			d.SetId(id)
			err := resourceAliCloudMaxComputeRoleUserAttachmentReadWithDescribe(d, func(actualID string) (map[string]interface{}, error) {
				if actualID != id {
					t.Fatalf("describe ID = %q, want %q", actualID, id)
				}
				if tc.err != nil {
					if tc.standardWrap {
						return nil, fmt.Errorf("describe: %w", tc.err)
					}
					return nil, errs.WrapErrorf(tc.err, errs.DefaultErrorMsg, id, "/api/v1/projects/project/roles/role_admin/users", errs.AlibabaCloudSdkGoERROR)
				}
				return tc.object, nil
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if d.Id() != tc.wantID {
				t.Fatalf("resource ID = %q, want %q", d.Id(), tc.wantID)
			}
			if tc.object != nil && d.Get("user") != "RAM$user" {
				t.Fatalf("user = %v, want RAM$user", d.Get("user"))
			}
		})
	}
}
