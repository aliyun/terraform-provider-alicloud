package maxcompute

import (
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// TestUnitDescribeMaxComputeRoleUserAttachment covers target identity and error
// classification of DescribeMaxComputeRoleUserAttachment:
//   - a role-level list error (for example another member was deleted
//     externally) must not be converted into "this attachment is gone", so a
//     refresh of a still-existing target keeps its state;
//   - only an empty list or a list without the target maps to NotFound;
//   - malformed IDs fail with an error instead of a slice out-of-range panic.
func TestUnitDescribeMaxComputeRoleUserAttachment(t *testing.T) {
	const (
		ramID    = "default_project&role_project_admin&RAM$openapiautomation@test.aliyunid.com"
		aliyunID = "default_project&role_project_admin&ALIYUN$openapiautomation@test.aliyunid.com"
		otherID  = "default_project&role_project_admin&ALIYUN$other@test.aliyunid.com"
	)

	roaGetFunc := func(err error) func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
		return func(string, string, string, map[string]*string, map[string]*string, interface{}) (map[string]interface{}, error) {
			return nil, err
		}
	}

	usersResponse := func(names ...string) func(string, string, string, map[string]*string, map[string]*string, interface{}) (map[string]interface{}, error) {
		users := make([]interface{}, 0, len(names))
		for _, name := range names {
			users = append(users, map[string]interface{}{"name": name})
		}
		return func(string, string, string, map[string]*string, map[string]*string, interface{}) (map[string]interface{}, error) {
			return map[string]interface{}{
				"data": map[string]interface{}{
					"users": users,
				},
			}, nil
		}
	}

	cases := []struct {
		name         string
		id           string
		roaGet       func(string, string, string, map[string]*string, map[string]*string, interface{}) (map[string]interface{}, error)
		wantNotFound bool
		wantErr      bool
	}{
		{
			name: "role_level_error_is_not_target_not_found",
			id:   ramID,
			roaGet: roaGetFunc(&tea.SDKError{
				StatusCode: tea.Int(400),
				Code:       tea.String("ODPS-0000001"),
				Message:    tea.String("baseId and tenantId do not match"),
			}),
			wantNotFound: false,
			wantErr:      true,
		},
		{
			name: "role_level_error_with_stable_code_is_not_target_not_found",
			id:   aliyunID,
			roaGet: roaGetFunc(&tea.SDKError{
				StatusCode: tea.Int(400),
				Code:       tea.String("InternalError.Project.User.BaseIdNotMatch"),
				Message:    tea.String("ODPS request failed"),
				Data:       tea.String(`{"message":"baseId and tenantId do not match"}`),
			}),
			wantNotFound: false,
			wantErr:      true,
		},
		{
			name: "unrelated_auth_error_does_not_match",
			id:   ramID,
			roaGet: roaGetFunc(&tea.SDKError{
				StatusCode: tea.Int(403),
				Code:       tea.String("Forbidden.Access"),
				Message:    tea.String("Access denied"),
			}),
			wantNotFound: false,
			wantErr:      true,
		},
		{
			name:         "empty_users_response_is_notfound",
			id:           ramID,
			roaGet:       usersResponse(),
			wantNotFound: true,
			wantErr:      true,
		},
		{
			name:         "other_members_present_target_absent_is_notfound",
			id:           ramID,
			roaGet:       usersResponse("ALIYUN$other@test.aliyunid.com"),
			wantNotFound: true,
			wantErr:      true,
		},
		{
			name:         "matching_aliyun_user_response_succeeds",
			id:           aliyunID,
			roaGet:       usersResponse("ALIYUN$other@test.aliyunid.com", "ALIYUN$openapiautomation@test.aliyunid.com"),
			wantNotFound: false,
			wantErr:      false,
		},
		{
			name:         "hyphen_separated_id_does_not_panic",
			id:           "default_project-role_project_admin-ALIYUN$openapiautomation@test.aliyunid.com",
			roaGet:       usersResponse(otherID, aliyunID),
			wantNotFound: false,
			wantErr:      true,
		},
		{
			name:         "two_segment_id_does_not_panic",
			id:           "default_project&role_project_admin",
			roaGet:       usersResponse(aliyunID),
			wantNotFound: false,
			wantErr:      true,
		},
		{
			name:         "four_segment_id_does_not_panic",
			id:           "default_project&role_project_admin&user&extra",
			roaGet:       usersResponse(aliyunID),
			wantNotFound: false,
			wantErr:      true,
		},
	}

	s := &MaxComputeServiceV2{}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.describeMaxComputeRoleUserAttachmentWithRoaGet(c.id, c.roaGet)
			if (err != nil) != c.wantErr {
				t.Fatalf("expected err != nil = %v, got err = %v", c.wantErr, err)
			}
			if errs.NotFoundError(err) != c.wantNotFound {
				t.Fatalf("expected errs.NotFoundError = %v, got %v. err: %v", c.wantNotFound, errs.NotFoundError(err), err)
			}
			if c.wantNotFound && !strings.Contains(err.Error(), c.id) {
				t.Fatalf("expected errs.NotFoundError to contain resource ID %q, got %v", c.id, err)
			}
		})
	}
}
