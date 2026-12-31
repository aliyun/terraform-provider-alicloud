package cloudmonitorservice

import (
	"errors"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

// TestUnitCmsEntityStoreRateLimitedMatchesOnlyStructuredCode pins the precise
// FrequencyLimit classification: only a structured error code equal to the
// contract code is the account-level rate limit rejection. Code prefixes, error
// payload or message substrings (for example a workspace name containing the
// literal) and transport failures must not be retried as a custom error: on the
// non-idempotent Create that repeats a POST that may already have applied, and
// on Read/Delete it keeps retrying a real rejection until the operation
// deadline.
func TestUnitCmsEntityStoreRateLimitedMatchesOnlyStructuredCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "structured contract code",
			err: tea.NewSDKError(map[string]interface{}{
				"statusCode": 417,
				"code":       "FrequencyLimit",
				"message":    "the request is rate limited",
			}),
			want: true,
		},
		{
			name: "structured payload code",
			err: tea.NewSDKError(map[string]interface{}{
				"statusCode": 417,
				"code":       "InvalidParameter",
				"message":    "the request is rate limited",
				"data":       map[string]interface{}{"Code": "FrequencyLimit"},
			}),
			want: true,
		},
		{
			name: "code prefix",
			err: tea.NewSDKError(map[string]interface{}{
				"statusCode": 417,
				"code":       "Frequency",
				"message":    "the request is rate limited",
			}),
			want: false,
		},
		{
			name: "payload substring from a workspace name",
			err: tea.NewSDKError(map[string]interface{}{
				"statusCode": 403,
				"code":       "Forbidden.RAM",
				"message":    "not authorized",
				"data": map[string]interface{}{
					"Message": "workspace prod-FrequencyLimit-east is not authorized",
				},
			}),
			want: false,
		},
		{
			name: "transport failure naming a workspace",
			err: &client.RoaTransportError{Err: errors.New(
				`Post "https://cms.cn-hangzhou.aliyuncs.com/workspace/prod-FrequencyLimit-east/entitystore": connection reset by peer`,
			)},
			want: false,
		},
		{
			name: "plain error text",
			err:  errors.New("FrequencyLimit"),
			want: false,
		},
		{
			name: "unrelated rejection",
			err: tea.NewSDKError(map[string]interface{}{
				"statusCode": 400,
				"code":       "InvalidParameter",
				"message":    "bad parameter",
			}),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := cmsEntityStoreRateLimited(tc.err); got != tc.want {
				t.Fatalf("cmsEntityStoreRateLimited(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}

	// The retry classifier must route only the structured rejection into the
	// unbounded custom class; the transport failure carrying the workspace name
	// keeps its transport classification instead of being retried as custom.
	structured := tea.NewSDKError(map[string]interface{}{
		"statusCode": 417,
		"code":       "FrequencyLimit",
		"message":    "the request is rate limited",
	})
	if got := helper.ClassifyRetryError(structured, cmsEntityStoreRateLimited); got != helper.RetryClassCustom {
		t.Fatalf("the structured FrequencyLimit rejection must be Custom, got %v", got)
	}
	transport := &client.RoaTransportError{Err: errors.New(
		`Post "https://cms.cn-hangzhou.aliyuncs.com/workspace/prod-FrequencyLimit-east/entitystore": connection reset by peer`,
	)}
	if got := helper.ClassifyRetryError(transport, cmsEntityStoreRateLimited); got == helper.RetryClassCustom {
		t.Fatalf("a transport failure naming a workspace must not be retried as custom, got %v", got)
	}
}
