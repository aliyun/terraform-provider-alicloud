package fcv3

import (
	"errors"
	"fmt"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
)

// TestUnitIsSLSLogConfigNotReadyErr pins the error shapes the SLS log_config
// eventual-consistency predicate must classify, so later refactors cannot
// silently break the retry gate wired into resourceFunctionCreate and
// resourceFunctionUpdate: an SDK error carrying the InvalidArgument code plus
// the "project|logstore '<name>' does not exist" message, the tea sdk history
// shape where the payload only lands in Data with an empty Code, and the
// negatives (wrong code, unrelated message, non-SDK errors).
func TestUnitIsSLSLogConfigNotReadyErr(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "code and message: project not yet visible",
			err:  &tea.SDKError{Code: tea.String("InvalidArgument"), Message: tea.String("project 'tf-testacc-project' does not exist")},
			want: true,
		},
		{
			name: "code and message: logstore not yet visible",
			err:  &tea.SDKError{Code: tea.String("InvalidArgument"), Message: tea.String("logstore 'tf-testacc-logstore' does not exist")},
			want: true,
		},
		{
			name: "code and message matching is case-insensitive",
			err:  &tea.SDKError{Code: tea.String("InvalidArgument"), Message: tea.String("Project 'p' Does Not Exist")},
			want: true,
		},
		{
			name: "data-only payload with empty code is still classified",
			err: &tea.SDKError{
				Data: tea.String(`{"code": "InvalidArgument", "message": "project 'tf-testacc-project' does not exist"}`),
			},
			want: true,
		},
		{
			name: "wrapped SDK error is unwrapped by errors.As",
			err: fmt.Errorf("update %q failed: %w", "/2023-03-30/functions/name", &tea.SDKError{
				Code:    tea.String("InvalidArgument"),
				Message: tea.String("logstore 'tf-testacc-logstore' does not exist"),
			}),
			want: true,
		},
		{
			name: "InvalidArgument with an unrelated message is not retried",
			err:  &tea.SDKError{Code: tea.String("InvalidArgument"), Message: tea.String("handler must not be empty")},
			want: false,
		},
		{
			name: "matching message under another code is not retried",
			err:  &tea.SDKError{Code: tea.String("ResourceNotFound"), Message: tea.String("project 'tf-testacc-project' does not exist")},
			want: false,
		},
		{
			name: "data-only payload without the InvalidArgument code is not retried",
			err: &tea.SDKError{
				Data: tea.String(`{"code": "ResourceNotFound", "message": "project 'tf-testacc-project' does not exist"}`),
			},
			want: false,
		},
		{
			name: "data-only payload with an unrelated message is not retried",
			err: &tea.SDKError{
				Data: tea.String(`{"code": "InvalidArgument", "message": "handler must not be empty"}`),
			},
			want: false,
		},
		{
			name: "non-SDK error is not retried",
			err:  errors.New("read tcp 10.0.0.1:443: connection reset by peer"),
			want: false,
		},
		{
			name: "nil error is not retried",
			err:  nil,
			want: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isSLSLogConfigNotReadyErr(tc.err); got != tc.want {
				t.Fatalf("isSLSLogConfigNotReadyErr(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
