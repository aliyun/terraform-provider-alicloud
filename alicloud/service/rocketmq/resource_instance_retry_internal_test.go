package rocketmq

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

// instanceIpWhitelistWritePolicy is the same retry policy composition the
// whitelist reconciliation in resourceInstanceUpdate wires into
// helper.RetryWithPolicy; the tests in this file pin the classification and
// cancellation behaviour of that exact composition, including the package
// private RequestConflict predicate.
func instanceIpWhitelistWritePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraRetryable(isInstanceIpWhitelistRequestConflict)
}

// TestUnitInstanceIpWhitelistRetryPolicyClassification pins the error classes
// the whitelist write policy assigns: only a real RequestConflict code becomes
// RetryClassCustom, which retries within the update budget; throttling and 5xx
// fall to their DefaultWritePolicy classes; a 423 without the business code
// and any ordinary business error are non-retryable and fail fast.
func TestUnitInstanceIpWhitelistRetryPolicyClassification(t *testing.T) {
	extra := instanceIpWhitelistWritePolicy().ExtraRetryable

	for _, tc := range []struct {
		name string
		err  error
		want helper.RetryErrorClass
	}{
		{
			name: "423 carrying the RequestConflict code",
			err:  &tea.SDKError{StatusCode: tea.Int(423), Code: tea.String("RequestConflict"), Message: tea.String("conflict")},
			want: helper.RetryClassCustom,
		},
		{
			name: "423 RequestConflict wrapped in a ComplexError",
			err:  &errs.ComplexError{Cause: &tea.SDKError{StatusCode: tea.Int(423), Code: tea.String("RequestConflict"), Message: tea.String("conflict")}},
			want: helper.RetryClassCustom,
		},
		{
			name: "423 without a business code",
			err:  &tea.SDKError{StatusCode: tea.Int(423), Message: tea.String("conflict without a code")},
			want: helper.RetryClassNonRetryable,
		},
		{
			name: "throttling rejection",
			err:  &tea.SDKError{StatusCode: tea.Int(429), Code: tea.String("Throttling.User"), Message: tea.String("throttled")},
			want: helper.RetryClassThrottling,
		},
		{
			name: "server 5xx",
			err:  &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")},
			want: helper.RetryClassServer5xx,
		},
		{
			name: "ordinary business error",
			err:  &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter"), Message: tea.String("bad parameter")},
			want: helper.RetryClassNonRetryable,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(tc.err, extra); got != tc.want {
				t.Fatalf("got class %v, want %v", got, tc.want)
			}
		})
	}

	if !isInstanceIpWhitelistRequestConflict(&errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("RequestConflict")}}) {
		t.Fatal("a wrapped RequestConflict must still be detected")
	}
	if isInstanceIpWhitelistRequestConflict(&tea.SDKError{StatusCode: tea.Int(423), Message: tea.String("codeless")}) {
		t.Fatal("a codeless 423 must not be treated as a conflict")
	}
}

// TestUnitInstanceIpWhitelistRetryStopsOnCancelledContext drives the policy
// composition used by the whitelist writes, with the SDK auto-retry disabled,
// against a server that keeps answering RequestConflict: the conflict class
// would otherwise retry until the update budget ends, and cancelling the
// context must stop that loop promptly instead of blocking on the next
// backoff, with no further wire requests afterwards.
func TestUnitInstanceIpWhitelistRetryStopsOnCancelledContext(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusLocked)
		fmt.Fprint(w, `{"code":"RequestConflict","message":"fixture persistent conflict","requestId":"fixture"}`)
	}))
	t.Cleanup(server.Close)

	client := rocketmqWireClient(t, strings.TrimPrefix(server.URL, "http://"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := helper.RetryWithPolicy(ctx, time.Minute, instanceIpWhitelistWritePolicy(), func() (map[string]interface{}, error) {
			return client.RoaPost("RocketMQ", "2022-08-01", "/instances/rmq-fixture-instance/ip/whitelist", nil, nil, map[string]interface{}{"ipWhitelists": []interface{}{"10.0.0.0/8"}}, false)
		})
		done <- err
	}()

	// Let the first request fail and the loop enter its backoff, then cancel.
	time.Sleep(200 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation was not reported, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the conflict retry loop kept waiting after the context was cancelled")
	}

	stopped := atomic.LoadInt32(&requests)
	time.Sleep(300 * time.Millisecond)
	if after := atomic.LoadInt32(&requests); after != stopped {
		t.Fatalf("requests continued after cancellation: %d -> %d", stopped, after)
	}
}
