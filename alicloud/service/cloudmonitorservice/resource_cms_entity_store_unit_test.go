package cloudmonitorservice

import (
	"context"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// TestUnitCmsEntityStoreReadBackInconclusive pins the read-back classification:
// an absence answer or an expired read-back budget leaves visibility
// unconfirmed (Create keeps the identity and warns), while a cancelled parent
// context or a real error stays an error.
func TestUnitCmsEntityStoreReadBackInconclusive(t *testing.T) {
	notFound := errs.WrapErrorf(errs.NotFoundErr("Cms:EntityStore", "ws"), errs.NotFoundMsg, nil)
	realErr := errs.WrapErrorf(tea.NewSDKError(map[string]interface{}{
		"statusCode": 403,
		"code":       "Forbidden.RAM",
		"message":    "not authorized",
	}), errs.DefaultErrorMsg, "ws", "/workspace/ws/entitystore", errs.AlibabaCloudSdkGoERROR)

	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	deadlineCtx, deadlineCancel := context.WithTimeout(context.Background(), 0)
	defer deadlineCancel()
	<-deadlineCtx.Done()

	tests := []struct {
		name string
		ctx  context.Context
		err  error
		want bool
	}{
		{name: "absence answer", ctx: context.Background(), err: notFound, want: true},
		{name: "read-back budget expiry", ctx: context.Background(), err: context.DeadlineExceeded, want: true},
		{name: "no read-back error", ctx: context.Background(), err: nil, want: true},
		{name: "real error", ctx: context.Background(), err: realErr, want: false},
		{name: "cancelled parent", ctx: canceled, err: notFound, want: false},
		{name: "cancelled parent with deadline error", ctx: canceled, err: context.DeadlineExceeded, want: false},
		{name: "expired ctx without deadline error", ctx: deadlineCtx, err: realErr, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := cmsEntityStoreReadBackInconclusive(tc.ctx, tc.err); got != tc.want {
				t.Fatalf("cmsEntityStoreReadBackInconclusive(%v, %v) = %v, want %v", tc.ctx.Err(), tc.err, got, tc.want)
			}
		})
	}
}
