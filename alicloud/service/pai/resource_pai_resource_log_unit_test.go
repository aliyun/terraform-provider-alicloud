package pai

import (
	"errors"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
)

func TestUnitPAIResourceLogHelpers(t *testing.T) {
	t.Run("resourceLogClosed", func(t *testing.T) {
		cases := []struct {
			name   string
			object map[string]interface{}
			want   bool
		}{
			{name: "nil object", object: nil, want: true},
			{name: "inactive", object: map[string]interface{}{"Status": "Inactive"}, want: true},
			{name: "ready", object: map[string]interface{}{"Status": "Ready"}, want: false},
			{name: "creating", object: map[string]interface{}{"Status": "Creating"}, want: false},
			{name: "deleting", object: map[string]interface{}{"Status": "Deleting"}, want: false},
			{name: "missing status", object: map[string]interface{}{"Project": "p"}, want: false},
		}
		for _, tc := range cases {
			if got := resourceLogClosed(tc.object); got != tc.want {
				t.Fatalf("%s: resourceLogClosed() = %v, want %v", tc.name, got, tc.want)
			}
		}
	})

	t.Run("resourceLogNotFound", func(t *testing.T) {
		cases := []struct {
			name string
			err  error
			want bool
		}{
			{name: "nil", err: nil, want: false},
			{name: "expected code", err: &tea.SDKError{Code: tea.String("InvalidResource.NotFound")}, want: true},
			{name: "generic http 404", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("InvalidResource.NotFound")}, want: true},
			{name: "other 404 code", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("Forbidden.Resource")}, want: true},
			{name: "400 expected code", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidResource.NotFound")}, want: true},
			{name: "500 with not found message", err: &tea.SDKError{StatusCode: tea.Int(500), Message: tea.String("record NotFound")}, want: false},
			{name: "code prefix only", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidResource")}, want: false},
			{name: "data contains expected code", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Other"), Data: tea.String("InvalidResource.NotFound")}, want: false},
			{name: "throttling", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Throttling.User")}, want: false},
			{name: "plain error", err: errors.New("connection reset"), want: false},
		}
		for _, tc := range cases {
			if got := resourceLogNotFound(tc.err); got != tc.want {
				t.Fatalf("%s: resourceLogNotFound() = %v, want %v", tc.name, got, tc.want)
			}
		}
	})

	t.Run("resourceLogIdentityValidation", func(t *testing.T) {
		if _, _, err := parseResourceLogId("cn-hangzhou:eas-r-abc"); err != nil {
			t.Fatalf("valid import ID rejected: %v", err)
		}
		for _, bad := range []string{"a:b:eas-r-x", "cn-hangzhou:eas-r-x/y", "cn hangzhou:eas-r-x", "cn-hangzhou:eas-r-x?y"} {
			if _, _, err := parseResourceLogId(bad); err == nil {
				t.Fatalf("invalid import ID %q accepted", bad)
			}
		}
		if got := resourceLogPath("cn-hangzhou", "eas-r-x/y"); got != "/api/v2/resources/cn-hangzhou/eas-r-x%2Fy/log" {
			t.Fatalf("resourceLogPath() = %q, want escaped resource id", got)
		}
	})

	t.Run("resourceLogProjectNameAndLogStore", func(t *testing.T) {
		cases := []struct {
			name    string
			object  map[string]interface{}
			project string
			store   string
		}{
			{
				name:    "live response keys",
				object:  map[string]interface{}{"Project": "proj-live", "ProjectName": "proj-doc", "LogStore": "store-live"},
				project: "proj-live",
				store:   "store-live",
			},
			{
				name:    "documented project key fallback",
				object:  map[string]interface{}{"ProjectName": "proj-doc", "LogStore": "store-doc"},
				project: "proj-doc",
				store:   "store-doc",
			},
			{
				name:    "empty values",
				object:  map[string]interface{}{"Project": "", "ProjectName": "", "LogStore": ""},
				project: "",
				store:   "",
			},
			{name: "nil object", object: nil, project: "", store: ""},
		}
		for _, tc := range cases {
			if got := resourceLogProjectName(tc.object); got != tc.project {
				t.Fatalf("%s: resourceLogProjectName() = %q, want %q", tc.name, got, tc.project)
			}
			if got := resourceLogLogStore(tc.object); got != tc.store {
				t.Fatalf("%s: resourceLogLogStore() = %q, want %q", tc.name, got, tc.store)
			}
		}
	})
}
