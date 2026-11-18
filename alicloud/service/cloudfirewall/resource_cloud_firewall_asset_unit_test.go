package cloudfirewall

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

func TestUnitAliCloudCloudFirewallAssetWriteOutcome(t *testing.T) {
	transport := &url.Error{Op: "Post", URL: "https://cloudfw.cn-hangzhou.aliyuncs.com", Err: errors.New("connection reset by peer")}
	unreadable503 := &connectivity.UnreadableResponseError{StatusCode: 503, Cause: fmt.Errorf("%w: status 503: unexpected EOF", connectivity.ErrUnreadableResponse)}

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil keeps the state", err: nil, want: false},
		{name: "explicit rejection keeps the state", err: fmt.Errorf("%w: status 400", connectivity.ErrRpcRejectedResponse), want: false},
		{name: "undecodable 4xx keeps the state", err: fmt.Errorf("%w: status 400: unexpected EOF", connectivity.ErrRpcRejectedResponse), want: false},
		{name: "decoded business error keeps the state", err: errors.New("code: 400, ErrorInstanceStatusNotNormal"), want: false},
		{name: "unreadable response is unknown", err: unreadable503, want: true},
		{name: "transport failure is unknown", err: transport, want: true},
		{name: "wrapped transport failure is unknown", err: errs.WrapErrorf(transport, "calling PutEnableFwSwitch failed"), want: true},
		{name: "exhausted write budget is unknown", err: errs.WrapErrorf(errors.New("timeout while waiting for state to become 'success' (last error: connection reset by peer)"), "calling PutEnableFwSwitch failed"), want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := assetWriteOutcomeUnknown(c.err); got != c.want {
				t.Fatalf("assetWriteOutcomeUnknown() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallAssetReadRetryable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "decoded 4xx is not retried", err: errors.New("code: 400, ErrorInstanceStatusNotNormal"), want: false},
		{name: "undecodable 503 is retried", err: &connectivity.UnreadableResponseError{StatusCode: 503, Cause: fmt.Errorf("%w: status 503: unexpected EOF", connectivity.ErrUnreadableResponse)}, want: true},
		{name: "undecodable 400 is not retried", err: &connectivity.UnreadableResponseError{StatusCode: 400, Cause: fmt.Errorf("%w: status 400: unexpected EOF", connectivity.ErrUnreadableResponse)}, want: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := assetReadRetryable(c.err); got != c.want {
				t.Fatalf("assetReadRetryable() = %v, want %v", got, c.want)
			}
		})
	}
}
