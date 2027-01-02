package helper

import (
	"context"
	"errors"
	"io"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkErrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/denverdino/aliyungo/common"
)

type retryPolicyHTTPStatusError int

func (e retryPolicyHTTPStatusError) Error() string       { return "unreadable response" }
func (e retryPolicyHTTPStatusError) HTTPStatusCode() int { return int(e) }

func TestNeedRetry(t *testing.T) {
	t.Setenv(EnvRetryMax5xx, "")
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"transport failure", errors.New(`Post "https://cs.aliyuncs.com": dial tcp: connection reset`), true},
		{"client timeout", sdkErrors.NewClientError(sdkErrors.TimeoutErrorCode, "timeout", nil), true},
		{"tea throttling code", &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("Requests throttled")}, true},
		{"tea service unavailable", &tea.SDKError{Code: tea.String("ServiceUnavailable"), Message: tea.String("service unavailable")}, true},
		{"tea rejected throttling", &tea.SDKError{Code: tea.String("Rejected.Throttling"), Message: tea.String("request rejected")}, true},
		{"tea server 5xx message", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}, true},
		{"tea client timeout message", &tea.SDKError{Code: tea.String("Timeout"), Message: tea.String("Client.Timeout exceeded while awaiting headers")}, true},
		{"tea excluded already-enabled message", &tea.SDKError{Code: tea.String("OrderFailed"), Message: tea.String("code: 500, 您已开通过")}, false},
		{"tea fatal error", &tea.SDKError{Code: tea.String("ErrorClusterNotFound"), Message: tea.String("cluster not found")}, false},
		{"plain error", errors.New("ErrorClusterNotFound"), false},
	}

	for _, testCase := range testCases {
		if got := NeedRetry(testCase.err); got != testCase.want {
			t.Errorf("case %q: NeedRetry() = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}

func TestIncrementalWait(t *testing.T) {
	firstDuration := 100 * time.Millisecond
	increaseDuration := 50 * time.Millisecond

	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	waitFunc := IncrementalWait(firstDuration, increaseDuration)

	expected := []time.Duration{
		firstDuration,
		firstDuration + increaseDuration,
		firstDuration + 3*increaseDuration,
		firstDuration + 7*increaseDuration,
		firstDuration + 15*increaseDuration,
	}
	const tolerance = 30 * time.Millisecond

	elapsed := make([]time.Duration, len(expected))
	for i := range expected {
		start := time.Now()
		waitFunc()
		elapsed[i] = time.Since(start)
		t.Logf("wait call %d: measured=%v (expected>=%v)", i+1, elapsed[i], expected[i]-tolerance)
	}

	for i := 1; i < len(expected); i++ {
		if elapsed[i] < expected[i]-tolerance {
			t.Errorf("wait call %d: backoff did not accumulate; expected >= %v, measured %v (observed sequence %v)",
				i+1, expected[i]-tolerance, elapsed[i], elapsed)
		}
	}
}

// RetryRpcPost is the shared write path, so a cancelled lifecycle must stop it instead of letting
// the next multi-second backoff run to completion. The first backoff is 3s, which makes the old
// sleep-based behaviour unmistakably slower than the cancellation below.
func TestUnitRetryRpcPostStopsOnCancelledContext(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	done := make(chan error, 1)
	go func() {
		_, err := RetryRpcPost(ctx, "Test", func() (map[string]interface{}, error) {
			calls++
			return nil, errors.New("transient")
		}, time.Minute, func(error) bool { return true })
		done <- err
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("RetryRpcPost returned no error after cancellation")
		}
		if !strings.Contains(err.Error(), context.Canceled.Error()) {
			t.Fatalf("the cancellation was not reported: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RetryRpcPost kept waiting out its backoff after the context was cancelled")
	}
	if calls > 1 {
		t.Fatalf("expected no retry after cancellation, got %d calls", calls)
	}
}

func TestUnitIncrementalWaitContextStopsWhenCancelled(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	if wait := IncrementalWaitContext(ctx, 3*time.Second, 5*time.Second); wait() {
		t.Fatal("IncrementalWaitContext reported a completed wait after cancellation")
	}
	if wait := incrementalWaitContext(ctx, time.Now().Add(time.Minute), 3*time.Second, 5*time.Second); wait() {
		t.Fatal("incrementalWaitContext reported a completed wait after cancellation")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("IncrementalWaitContext slept %s after cancellation", elapsed)
	}
}

// TestUnitRetryRpcPostJoinsInFlightCallOnCancellation covers the bounded join
// of a dispatched call that is still executing when the retry loop returns on
// cancellation: the ROA clients carry no request-level context, so the request
// keeps running and may be applied on the server. The join reports that
// call's own outcome — the response of a write the server did apply, or the
// call's real rejection — instead of a bare cancellation whose server-side
// effect is unknown; when the call does not finish within the grace, the
// cancellation itself is reported and the outcome stays unknown.
func TestUnitRetryRpcPostJoinsInFlightCallOnCancellation(t *testing.T) {
	originalGrace := callJoinGrace
	callJoinGrace = 5 * time.Second
	t.Cleanup(func() { callJoinGrace = originalGrace })
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	t.Run("joined success", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		started := make(chan struct{})
		release := make(chan struct{})
		// release is closed exactly once: the body releases the in-flight call
		// before joining it and the deferred cleanup covers the early-exit path,
		// so a bare deferred close would double-close.
		var releaseOnce sync.Once
		releaseCall := func() { releaseOnce.Do(func() { close(release) }) }
		defer releaseCall()
		finished := make(chan struct{})
		var response map[string]interface{}
		var err error
		go func() {
			defer close(finished)
			response, err = RetryRpcPost(ctx, "Test", func() (map[string]interface{}, error) {
				close(started)
				<-release
				return map[string]interface{}{"policyAttachmentId": "created"}, nil
			}, time.Minute, func(error) bool { return true })
		}()
		<-started
		cancel()
		// Give the retry loop time to return on the cancellation, so the
		// dispatched call is genuinely in flight when the join starts.
		time.Sleep(100 * time.Millisecond)
		releaseCall()
		select {
		case <-finished:
		case <-time.After(2 * time.Second):
			t.Fatal("RetryRpcPost did not join the in-flight call within the grace")
		}
		if err != nil {
			t.Errorf("RetryRpcPost reported %v for a joined in-flight success, want nil", err)
		}
		if response == nil || response["policyAttachmentId"] != "created" {
			t.Errorf("RetryRpcPost returned %v, want the joined call's response", response)
		}
	})

	t.Run("joined failure", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		started := make(chan struct{})
		release := make(chan struct{})
		var releaseOnce sync.Once
		releaseCall := func() { releaseOnce.Do(func() { close(release) }) }
		defer releaseCall()
		finished := make(chan struct{})
		var response map[string]interface{}
		var err error
		go func() {
			defer close(finished)
			response, err = RetryRpcPost(ctx, "Test", func() (map[string]interface{}, error) {
				close(started)
				<-release
				return nil, errors.New("boom rejected")
			}, time.Minute, func(error) bool { return true })
		}()
		<-started
		cancel()
		time.Sleep(100 * time.Millisecond)
		releaseCall()
		select {
		case <-finished:
		case <-time.After(2 * time.Second):
			t.Fatal("RetryRpcPost did not join the in-flight call within the grace")
		}
		if err == nil {
			t.Fatal("RetryRpcPost reported no error for a joined in-flight failure")
		}
		if !strings.Contains(err.Error(), "boom rejected") {
			t.Errorf("the joined call's rejection was not reported: %v", err)
		}
		if strings.Contains(err.Error(), context.Canceled.Error()) {
			t.Errorf("the bare cancellation was reported instead of the joined rejection: %v", err)
		}
		if response != nil {
			t.Errorf("RetryRpcPost returned response %v for a joined failed call, want nil", response)
		}
	})

	t.Run("grace expiry reports the cancellation", func(t *testing.T) {
		originalGrace := callJoinGrace
		callJoinGrace = 50 * time.Millisecond
		t.Cleanup(func() { callJoinGrace = originalGrace })

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		started := make(chan struct{})
		release := make(chan struct{})
		defer close(release)
		finished := make(chan struct{})
		var err error
		go func() {
			defer close(finished)
			_, err = RetryRpcPost(ctx, "Test", func() (map[string]interface{}, error) {
				close(started)
				<-release
				return map[string]interface{}{"policyAttachmentId": "created"}, nil
			}, time.Minute, func(error) bool { return true })
		}()
		<-started
		cancel()
		select {
		case <-finished:
		case <-time.After(2 * time.Second):
			t.Fatal("RetryRpcPost kept waiting for the in-flight call beyond the join grace")
		}
		if err == nil {
			t.Fatal("RetryRpcPost reported no error after the join grace expired")
		}
		if !strings.Contains(err.Error(), context.Canceled.Error()) {
			t.Errorf("the cancellation was not reported after the join grace expired: %v", err)
		}
	})
}

// TestUnitRetryRpcPostReturnsRecordedSuccessAfterCancellation covers the race
// where the last dispatched call completed and recorded a success on its own
// right after the retry loop returned on the lifecycle cancellation: the SDK
// waiter's consumer had already committed to ctx.Done, so the join handshake
// finds no in-flight call, and the already-recorded success must still be
// returned as success — a write the server applied keeps its id persistable
// instead of being wrapped in the stale cancellation, which would leave the
// created object outside the state. The consumer-side wake ordering is forced
// deterministically: with GOMAXPROCS(1) the call cancels the context while it
// itself is running and the waiter's consumer is parked with nothing buffered
// (the loop's own stored result was drained during the call's sleep), so the
// consumer commits to ctx.Done, and the call's recording — return, mutex,
// assignment, channel close, the SDK wrapper's result send — never blocks and
// therefore finishes before the woken consumer can read the shared state.
// With the fix the test is green whichever way that interleaving resolves:
// the join, the recorded-success branch and the loop's own success path all
// report the recorded success.
func TestUnitRetryRpcPostReturnsRecordedSuccessAfterCancellation(t *testing.T) {
	originalProcs := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(originalProcs) })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	finished := make(chan struct{})
	var response map[string]interface{}
	var err error
	go func() {
		defer close(finished)
		response, err = RetryRpcPost(ctx, "Test", func() (map[string]interface{}, error) {
			close(started)
			// Park the call long enough for the waiter's consumer to drain
			// the loop's initial stored result and re-park, so the cancel
			// below wakes a consumer committed to ctx.Done.
			time.Sleep(50 * time.Millisecond)
			cancel()
			return map[string]interface{}{"policyAttachmentId": "created"}, nil
		}, time.Minute, func(error) bool { return true })
	}()
	<-started
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("RetryRpcPost did not return after the cancelled loop")
	}
	if err != nil {
		t.Errorf("RetryRpcPost reported %v for a recorded success, want nil", err)
	}
	if response == nil || response["policyAttachmentId"] != "created" {
		t.Errorf("RetryRpcPost returned %v, want the recorded success response", response)
	}
}

func TestUnitIncrementalWaitContextHonorsDeadline(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	deadline := time.Now().Add(50 * time.Millisecond)
	wait := incrementalWaitContext(context.Background(), deadline, time.Hour, time.Hour)
	start := time.Now()
	if !wait() {
		t.Fatal("the first wait should complete when capped at the remaining deadline")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("deadline-capped wait took %v", elapsed)
	}
	if wait() {
		t.Fatal("an expired operation deadline must not start another backoff")
	}
}

func TestUnitRetryRpcPostHonorsTimeoutDuringBackoff(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	calls := 0
	start := time.Now()
	_, err := RetryRpcPost(context.Background(), "Test", func() (map[string]interface{}, error) {
		calls++
		return nil, errors.New("transient")
	}, 50*time.Millisecond, func(error) bool { return true })
	if err == nil {
		t.Fatal("RetryRpcPost must return an error after its timeout")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("RetryRpcPost slept past its timeout: %v", elapsed)
	}
	if calls != 1 {
		t.Fatalf("expected no retry after the timeout, got %d calls", calls)
	}
}

func TestUnitRetryRpcPostZeroTimeout(t *testing.T) {
	calls := 0
	start := time.Now()
	_, err := RetryRpcPost(context.Background(), "Test", func() (map[string]interface{}, error) {
		calls++
		return nil, errors.New("transient")
	}, 0, func(error) bool { return true })
	if !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("zero timeout must return DeadlineExceeded, got %v", err)
	}
	if calls != 0 {
		t.Fatalf("zero timeout must not invoke the API, got %d calls", calls)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("zero timeout took %v", elapsed)
	}
}

func TestUnitNeedRetryNilSafe(t *testing.T) {
	// tea.SDKError fields can be nil; NeedRetry must not dereference them.
	if NeedRetry(&tea.SDKError{}) {
		t.Fatalf("all-nil SDKError must not be retryable")
	}
	if !NeedRetry(&tea.SDKError{Code: tea.String("Throttling.User"), Message: tea.String("throttled")}) {
		t.Fatalf("throttling error must be retryable")
	}
}

func TestUnitClassifyRetryError(t *testing.T) {
	testCases := []struct {
		name  string
		err   error
		extra func(error) bool
		want  RetryErrorClass
	}{
		{
			name: "nil error",
			err:  nil,
			want: RetryClassNonRetryable,
		},
		{
			name: "throttling by code",
			err:  &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Throttling.User"), Message: tea.String("code: 400, throttled")},
			want: RetryClassThrottling,
		},
		{
			name: "rejected throttling",
			err:  &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Rejected.Throttling"), Message: tea.String("rejected")},
			want: RetryClassThrottling,
		},
		{
			name: "http 429 status code",
			err:  &tea.SDKError{StatusCode: tea.Int(429), Code: tea.String("TooManyRequests"), Message: tea.String("too many requests")},
			want: RetryClassThrottling,
		},
		{
			name: "http 429 in message only",
			err:  &tea.SDKError{Code: tea.String("FlowControl"), Message: tea.String("code: 429, slow down")},
			want: RetryClassThrottling,
		},
		{
			name: "service unavailable code",
			err:  &tea.SDKError{StatusCode: tea.Int(503), Code: tea.String("ServiceUnavailable"), Message: tea.String("code: 503, unavailable")},
			want: RetryClassTransientInfra,
		},
		{
			name: "http 502 bad gateway",
			err:  &tea.SDKError{StatusCode: tea.Int(502), Code: tea.String("BadGateway"), Message: tea.String("code: 502, bad gateway")},
			want: RetryClassTransientInfra,
		},
		{
			name: "http 504 gateway timeout in message",
			err:  &tea.SDKError{Code: tea.String("GatewayTimeout"), Message: tea.String("code: 504, gateway timeout")},
			want: RetryClassTransientInfra,
		},
		{
			name: "client timeout in tea message",
			err:  &tea.SDKError{Code: tea.String("Timeout"), Message: tea.String("Client.Timeout exceeded while awaiting headers")},
			want: RetryClassTransientInfra,
		},
		{
			name: "coded action timeout on http 408 stays non-retryable by default",
			err:  &tea.SDKError{StatusCode: tea.Int(408), Code: tea.String("DescribeLiveAIStudio.Timeout"), Message: tea.String("code: 408, the request timed out")},
			want: RetryClassNonRetryable,
		},
		{
			name: "coded action timeout on http 408 without status code stays non-retryable by default",
			err:  &tea.SDKError{Code: tea.String("ModifyLiveAIStudio.Timeout"), Message: tea.String("code: 408, the request timed out")},
			want: RetryClassNonRetryable,
		},
		{
			name: "transport post failure",
			err:  errors.New(`Post "https://adb.aliyuncs.com": dial tcp: connection reset`),
			want: RetryClassTransientInfra,
		},
		{
			name: "sdk client timeout error",
			err:  sdkErrors.NewClientError(sdkErrors.TimeoutErrorCode, "timeout", nil),
			want: RetryClassTransientInfra,
		},
		{
			name: "generic 500 MDS.InternalError",
			err:  &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("MDS.InternalError"), Message: tea.String("code: 500, internal error")},
			want: RetryClassServer5xx,
		},
		{
			name: "generic 500 parsed from message without StatusCode",
			err:  &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")},
			want: RetryClassServer5xx,
		},
		{
			name: "tea HTTP 400 preserves leading message 500",
			err:  &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")},
			want: RetryClassServer5xx,
		},
		{
			name: "tea HTTP 400 message 503 remains transient infrastructure",
			err:  &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalError"), Message: tea.String("code: 503, temporarily unavailable")},
			want: RetryClassTransientInfra,
		},
		{
			name: "SDK server HTTP 400 preserves leading message 500",
			err:  sdkErrors.NewServerError(400, `{"Code":"InternalError","Message":"code: 500, internal error"}`, ""),
			want: RetryClassServer5xx,
		},
		{
			name: "common HTTP 400 preserves leading message 500",
			err:  &common.Error{StatusCode: 400, ErrorResponse: common.ErrorResponse{Code: "InternalError", Message: "code: 500, internal error"}},
			want: RetryClassServer5xx,
		},
		{
			name: "tea HTTP 400 InternalError without a 5xx message uses server_5xx",
			err:  &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalError"), Message: tea.String("task not found")},
			want: RetryClassServer5xx,
		},
		{
			name: "excluded already-enabled 500",
			err:  &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("OrderFailed"), Message: tea.String("code: 500, 您已开通过")},
			want: RetryClassNonRetryable,
		},
		{
			name: "terminal 400 error",
			err:  &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter"), Message: tea.String("code: 400, bad input")},
			want: RetryClassNonRetryable,
		},
		{
			name: "unreadable 503 exposes HTTP status",
			err:  retryPolicyHTTPStatusError(503),
			want: RetryClassTransientInfra,
		},
		{
			name: "unreadable 500 exposes HTTP status",
			err:  retryPolicyHTTPStatusError(500),
			want: RetryClassServer5xx,
		},
		{
			name: "unreadable 400 remains terminal",
			err:  retryPolicyHTTPStatusError(400),
			want: RetryClassNonRetryable,
		},
		{
			name: "unexpected EOF is transient infrastructure",
			err:  io.ErrUnexpectedEOF,
			want: RetryClassTransientInfra,
		},
		{
			name: "caller cancellation is terminal",
			err:  context.Canceled,
			want: RetryClassNonRetryable,
		},
		{
			name: "operation deadline is terminal",
			err:  context.DeadlineExceeded,
			want: RetryClassNonRetryable,
		},
		{
			name: "per request deadline is transient infrastructure",
			err:  &url.Error{Op: "Get", URL: "https://example.invalid", Err: context.DeadlineExceeded},
			want: RetryClassTransientInfra,
		},
		{
			name:  "custom extra retryable overrides 400",
			err:   &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("IncorrectDBClusterStatus"), Message: tea.String("code: 400, updating")},
			extra: func(err error) bool { return matchRetryErrorCodes(err, []string{"IncorrectDBClusterStatus"}) },
			want:  RetryClassCustom,
		},
		{
			name: "nil fields on tea.SDKError do not panic",
			err:  &tea.SDKError{},
			want: RetryClassNonRetryable,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyRetryError(tc.err, tc.extra); got != tc.want {
				t.Errorf("ClassifyRetryError() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitRetryTerminalContextBeforeExtra(t *testing.T) {
	for _, err := range []error{context.Canceled, context.DeadlineExceeded} {
		if got := ClassifyRetryError(err, func(error) bool {
			t.Error("extra called for terminal context")
			return true
		}); got != RetryClassNonRetryable {
			t.Errorf("%v classified as %v", err, got)
		}
	}
}

func TestUnitNeedRetryServerCap(t *testing.T) {
	for _, raw := range []string{"", "bad", "-1", "1", " 00 "} {
		t.Setenv(EnvRetryMax5xx, raw)
		if NeedRetry(&tea.SDKError{Message: tea.String("code: 500, failure")}) != (raw != " 00 ") {
			t.Errorf("unexpected 500 decision for %q", raw)
		}
	}
	for _, err := range []error{
		&tea.SDKError{Code: tea.String("Throttling")},
		&tea.SDKError{Message: tea.String("code: 502")},
		&tea.SDKError{Message: tea.String("code: 503")},
		&tea.SDKError{Message: tea.String("code: 504")},
		&tea.SDKError{Message: tea.String("Client.Timeout")},
		errors.New("Post https://example.com: connection reset"),
	} {
		if !NeedRetry(err) {
			t.Errorf("zero cap suppressed %v", err)
		}
	}
}

func TestUnitRetryWriteAttempts(t *testing.T) {
	for _, tc := range []struct {
		code   string
		status int
		cap    string
		policy RetryPolicy
		want   int
	}{
		{"InternalError", 200, "", DefaultWritePolicy(), 2},
		{"Other.InternalError", 200, "", DefaultWritePolicy(), 1},
		{"SocketTimeout.Exception", 500, "", DefaultWritePolicy(), 4},
		{"SocketTimeout.Exception", 200, "", NonIdempotentWritePolicy(), 1},
		{"", 502, "", DefaultWritePolicy(), 4},
		{"", 503, "", DefaultWritePolicy(), 4},
		{"", 504, "", DefaultWritePolicy(), 4},
		{"", 500, "0", DefaultWritePolicy(), 1},
		{"", 503, "0", DefaultWritePolicy(), 4},
		{"Throttling", 500, "0", DefaultWritePolicy(), 5},
	} {
		t.Setenv(EnvRetryMax5xx, tc.cap)
		attempts := 0
		err := Retry(context.Background(), time.Second, fastPolicy(tc.policy), func() error {
			attempts++
			if attempts == 5 {
				return nil
			}
			return &tea.SDKError{Code: tea.String(tc.code), StatusCode: tea.Int(tc.status)}
		})
		if attempts != tc.want || (err == nil) != (tc.want == 5) {
			t.Errorf("%q status %d cap %q got %d attempts, want %d, err %v", tc.code, tc.status, tc.cap, attempts, tc.want, err)
		}
	}
}

func TestUnitRetryContractTransientServerCodes(t *testing.T) {
	t.Setenv(EnvRetryMax5xx, "")
	transient := &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("APIG.ErrorCode.InternalError")}
	if got := ClassifyRetryError(transient, nil); got != RetryClassServer5xx {
		t.Fatalf("ClassifyRetryError(APIG.ErrorCode.InternalError status 200) = %v, want %v", got, RetryClassServer5xx)
	}
	unrelated := &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("Other.InternalError")}
	if got := ClassifyRetryError(unrelated, nil); got != RetryClassNonRetryable {
		t.Fatalf("ClassifyRetryError(Other.InternalError status 200) = %v, want %v", got, RetryClassNonRetryable)
	}
}

func fastPolicy(p RetryPolicy) RetryPolicy {
	p.InitialBackoff = time.Millisecond
	p.BackoffStep = time.Millisecond
	p.MaxBackoff = 2 * time.Millisecond
	return p
}

func TestUnitRetryWithPolicy5xxBudgets(t *testing.T) {
	t.Setenv(EnvRetryMax5xx, "")
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 0.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	persistent500 := &tea.SDKError{
		StatusCode: tea.Int(500),
		Code:       tea.String("MDS.InternalError"),
		Message:    tea.String("code: 500, internal error"),
	}

	testCases := []struct {
		name         string
		policy       RetryPolicy
		wantAttempts int
	}{
		{
			name:         "DefaultReadPolicy allows 2 retries (3 attempts)",
			policy:       fastPolicy(DefaultReadPolicy()),
			wantAttempts: 3,
		},
		{
			name:         "DefaultWritePolicy allows 1 retry (2 attempts)",
			policy:       fastPolicy(DefaultWritePolicy()),
			wantAttempts: 2,
		},
		{
			name:         "NonIdempotentWritePolicy allows 0 retries (1 attempt)",
			policy:       fastPolicy(NonIdempotentWritePolicy()),
			wantAttempts: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			attempts := 0
			_, err := RetryWithPolicy(context.Background(), 10*time.Second, tc.policy, func() (map[string]interface{}, error) {
				attempts++
				return nil, persistent500
			})
			if err == nil {
				t.Fatal("expected error on persistent 500")
			}
			if attempts != tc.wantAttempts {
				t.Fatalf("got %d attempts, want %d", attempts, tc.wantAttempts)
			}
		})
	}
}

func TestUnitRetryWithPolicyTransientInfraAndThrottlingAndExtraCodes(t *testing.T) {
	t.Setenv(EnvRetryMax5xx, "")
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 0.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	t.Run("transient 503 respects budget of 3 retries (4 attempts)", func(t *testing.T) {
		attempts := 0
		err503 := &tea.SDKError{StatusCode: tea.Int(503), Code: tea.String("ServiceUnavailable"), Message: tea.String("code: 503, busy")}
		_, err := RetryWithPolicy(context.Background(), 10*time.Second, fastPolicy(DefaultWritePolicy()), func() (string, error) {
			attempts++
			return "", err503
		})
		if err == nil {
			t.Fatal("expected error")
		}
		if attempts != 4 {
			t.Fatalf("got %d attempts, want 4", attempts)
		}
	})

	t.Run("throttling retries beyond 5xx/infra budgets until recovery", func(t *testing.T) {
		attempts := 0
		throttled := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Throttling.User"), Message: tea.String("code: 400, throttled")}
		resp, err := RetryWithPolicy(context.Background(), 10*time.Second, fastPolicy(NonIdempotentWritePolicy()), func() (string, error) {
			attempts++
			if attempts <= 8 {
				return "", throttled
			}
			return "ok", nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp != "ok" || attempts != 9 {
			t.Fatalf("got resp=%q attempts=%d, want resp=\"ok\" attempts=9", resp, attempts)
		}
	})

	t.Run("WithExtraCodes retries domain conflicts without consuming 5xx budget", func(t *testing.T) {
		attempts := 0
		conflict := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("IncorrectDBClusterStatus"), Message: tea.String("updating")}
		policy := fastPolicy(DefaultWritePolicy()).WithExtraCodes("IncorrectDBClusterStatus")
		resp, err := RetryWithPolicy(context.Background(), 10*time.Second, policy, func() (string, error) {
			attempts++
			if attempts <= 5 {
				return "", conflict
			}
			return "ready", nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp != "ready" || attempts != 6 {
			t.Fatalf("got resp=%q attempts=%d, want resp=\"ready\" attempts=6", resp, attempts)
		}
	})

	t.Run("transient 500 recovers within budget", func(t *testing.T) {
		attempts := 0
		err500 := &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Message: tea.String("code: 500, blip")}
		resp, err := RetryWithPolicy(context.Background(), 10*time.Second, fastPolicy(DefaultWritePolicy()), func() (string, error) {
			attempts++
			if attempts == 1 {
				return "", err500
			}
			return "recovered", nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp != "recovered" || attempts != 2 {
			t.Fatalf("got resp=%q attempts=%d, want resp=\"recovered\" attempts=2", resp, attempts)
		}
	})
}

func TestUnitRetryWithPolicyActionTimeoutsUseBoundedInfraBudget(t *testing.T) {
	t.Setenv(EnvRetryMax5xx, "")
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 0.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	testCases := []struct {
		name         string
		code         string
		policy       RetryPolicy
		messageOnly  bool
		wantAttempts int
	}{
		{name: "describe timeout follows the read transient-infra budget", code: "DescribeLiveAIStudio.Timeout", policy: DefaultReadPolicy().WithActionTimeoutRetries(), wantAttempts: 4},
		{name: "modify timeout follows the write transient-infra budget", code: "ModifyLiveAIStudio.Timeout", policy: DefaultWritePolicy().WithActionTimeoutRetries(), wantAttempts: 4},
		{name: "delete timeout follows the write transient-infra budget", code: "DeleteLiveAIStudio.Timeout", policy: DefaultWritePolicy().WithActionTimeoutRetries(), wantAttempts: 4},
		{name: "default write policy keeps non-idempotent creates at a single attempt", code: "CreateSavedQuery.Timeout", policy: DefaultWritePolicy(), wantAttempts: 1},
		{name: "default write policy keeps action timeouts at a single attempt without status code", code: "CreateMailAddress.Timeout", policy: DefaultWritePolicy(), messageOnly: true, wantAttempts: 1},
		{name: "non-idempotent write policy keeps timeouts at a single attempt", code: "CreateSavedQuery.Timeout", policy: NonIdempotentWritePolicy(), wantAttempts: 1},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			timeoutErr := &tea.SDKError{
				StatusCode: tea.Int(408),
				Code:       tea.String(tc.code),
				Message:    tea.String("code: 408, the request timed out"),
			}
			if tc.messageOnly {
				timeoutErr.StatusCode = nil
			}
			attempts := 0
			_, err := RetryWithPolicy(context.Background(), 10*time.Second, fastPolicy(tc.policy), func() (string, error) {
				attempts++
				return "", timeoutErr
			})
			if err == nil {
				t.Fatal("expected the timeout error to be returned")
			}
			if attempts != tc.wantAttempts {
				t.Fatalf("got %d attempts, want %d", attempts, tc.wantAttempts)
			}
		})
	}
}

func TestUnitRetryWithPolicyUndecodable408ActionTimeouts(t *testing.T) {
	t.Setenv(EnvRetryMax5xx, "")
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 0.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	err408 := retryPolicyHTTPStatusError(408)
	if got := ClassifyRetryError(err408, nil); got != RetryClassNonRetryable {
		t.Fatalf("undecodable 408 classification = %s, want %s", got, RetryClassNonRetryable)
	}

	t.Run("default policy keeps undecodable 408 at a single attempt", func(t *testing.T) {
		attempts := 0
		_, err := RetryWithPolicy(context.Background(), 10*time.Second, fastPolicy(DefaultWritePolicy()), func() (string, error) {
			attempts++
			return "", err408
		})
		if err == nil {
			t.Fatal("expected the 408 error to be returned")
		}
		if attempts != 1 {
			t.Fatalf("got %d attempts, want 1", attempts)
		}
	})

	t.Run("opt-in policy retries undecodable 408 within the transient budget", func(t *testing.T) {
		attempts := 0
		_, err := RetryWithPolicy(context.Background(), 10*time.Second, fastPolicy(DefaultReadPolicy().WithActionTimeoutRetries()), func() (string, error) {
			attempts++
			return "", err408
		})
		if err == nil {
			t.Fatal("expected the 408 error to be returned")
		}
		if attempts != 4 {
			t.Fatalf("got %d attempts, want 4", attempts)
		}
	})
}

func TestUnitRetryWithPolicyEnvCapOnlyTightens(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 0.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	err500 := &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("MDS.InternalError"), Message: tea.String("code: 500, boom")}

	t.Run("ALICLOUD_RETRY_MAX_5XX=0 caps DefaultReadPolicy to 1 attempt", func(t *testing.T) {
		t.Setenv(EnvRetryMax5xx, "0")
		attempts := 0
		err := Retry(context.Background(), 10*time.Second, fastPolicy(DefaultReadPolicy()), func() error {
			attempts++
			return err500
		})
		if err == nil {
			t.Fatal("expected error")
		}
		if attempts != 1 {
			t.Fatalf("got %d attempts, want 1", attempts)
		}
	})

	t.Run("ALICLOUD_RETRY_MAX_5XX=5 never loosens NonIdempotentWritePolicy (0 retries)", func(t *testing.T) {
		t.Setenv(EnvRetryMax5xx, "5")
		attempts := 0
		err := Retry(context.Background(), 10*time.Second, fastPolicy(NonIdempotentWritePolicy()), func() error {
			attempts++
			return err500
		})
		if err == nil {
			t.Fatal("expected error")
		}
		if attempts != 1 {
			t.Fatalf("got %d attempts, want 1", attempts)
		}
	})
}

func TestUnitRetryWithPolicyStopsOnCancelledContext(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	done := make(chan error, 1)
	go func() {
		err := Retry(ctx, time.Minute, DefaultReadPolicy(), func() error {
			calls++
			return &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Throttling.User"), Message: tea.String("throttled")}
		})
		done <- err
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Retry returned no error after cancellation")
		}
		if !strings.Contains(err.Error(), context.Canceled.Error()) {
			t.Fatalf("cancellation was not reported: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Retry kept waiting out its backoff after context cancellation")
	}
	if calls > 1 {
		t.Fatalf("expected no retry after cancellation, got %d calls", calls)
	}
}

func TestUnitRetryWithPolicyTimeoutReturnsLastError(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	throttled := &tea.SDKError{
		StatusCode: tea.Int(400),
		Code:       tea.String("Throttling.User"),
		Message:    tea.String("throttled"),
	}
	policy := DefaultReadPolicy()
	policy.InitialBackoff = 50 * time.Millisecond
	policy.BackoffStep = 50 * time.Millisecond
	policy.MaxBackoff = 100 * time.Millisecond

	attempts := 0
	err := Retry(context.Background(), 120*time.Millisecond, policy, func() error {
		attempts++
		return throttled
	})
	if err != throttled {
		t.Fatalf("expected last API error on timeout, got: %v", err)
	}
	if attempts < 2 {
		t.Fatalf("expected at least 2 attempts before timeout, got %d", attempts)
	}
}

// Aone 89821681 P-03: a call that ignores every context and blocks on I/O
// must not hold RetryWithPolicy past its deadline. The timeout bounds the
// wait, the stuck attempt is abandoned, and the context error is returned.
func TestUnitRetryWithPolicyAbandonsCallThatIgnoresDeadline(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	release := make(chan struct{})
	t.Cleanup(func() { close(release) })

	done := make(chan error, 1)
	go func() {
		_, err := RetryWithPolicy(context.Background(), 80*time.Millisecond, fastPolicy(DefaultReadPolicy()), func() (struct{}, error) {
			<-release
			return struct{}{}, nil
		})
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected DeadlineExceeded from the abandoned attempt, got: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RetryWithPolicy stayed blocked on a call that ignores the deadline")
	}
}

// Aone 89821681 P-03: a parent cancellation while the call is in flight is
// reported the same way instead of blocking until the call returns.
func TestUnitRetryWithPolicyAbandonsCallOnParentCancellation(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })

	done := make(chan error, 1)
	go func() {
		_, err := RetryWithPolicy(ctx, time.Minute, fastPolicy(DefaultReadPolicy()), func() (struct{}, error) {
			<-release
			return struct{}{}, nil
		})
		done <- err
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected Canceled from the abandoned attempt, got: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RetryWithPolicy stayed blocked on a call ignoring the cancelled parent")
	}
}

// Aone 89821681 P-03: an attempt that already completed wins over the ended
// context. The call is released and its result queued before the parent is
// cancelled, so whichever arm the select takes, the success must be returned
// rather than the context error. Repeated because the select may legally
// resolve either arm when both are ready.
func TestUnitRetryWithPolicyCompletedResultWinsOverEndedContext(t *testing.T) {
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 1.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	for i := 0; i < 20; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		proceed := make(chan struct{})

		done := make(chan struct{})
		var value string
		var err error
		go func() {
			value, err = RetryWithPolicy(ctx, time.Minute, fastPolicy(DefaultReadPolicy()), func() (string, error) {
				<-proceed
				return "done", nil
			})
			close(done)
		}()

		time.Sleep(20 * time.Millisecond)
		close(proceed)
		// The attempt has completed and its result is queued in the buffered
		// results channel. Cancelling now can only race the select that is
		// about to (or already did) observe the result: whichever arm wins,
		// the completed result must be the outcome.
		time.Sleep(10 * time.Millisecond)
		cancel()

		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("iteration %d: RetryWithPolicy did not return", i)
		}
		if err != nil || value != "done" {
			t.Fatalf("iteration %d: completed result must win over the ended context, got (%q, %v)", i, value, err)
		}
	}
}

// Aone 89821681 P-03 (AI review): entering the loop with an already-ended
// context must not launch a new attempt at all — an attempt fired anyway
// could be a non-idempotent write that succeeds server-side while the
// caller only sees the context error.
func TestUnitRetryWithPolicyNoNewAttemptAfterContextEnd(t *testing.T) {
	preCancelled, preCancel := context.WithCancel(context.Background())
	preCancel()

	var attempts int32
	_, err := RetryWithPolicy(preCancelled, time.Minute, fastPolicy(DefaultReadPolicy()), func() (string, error) {
		atomic.AddInt32(&attempts, 1)
		return "done", nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected Canceled without launching an attempt, got: %v", err)
	}
	if attempts != 0 {
		t.Fatalf("no attempt may be launched after the context ended, got %d", attempts)
	}
}

// MessageClassServer5xx isolates the product's
// "code: 5xx" message-class server errors — the legacy NeedRetry loops kept
// retrying those for the caller's whole budget — so a RetryWithPolicy
// migration can OR it into ExtraRetryable instead of losing them to the
// bounded structured-5xx budget. Structured 5xx carriers (a 5xx Code or HTTP
// status without the message prefix) stay outside the class.
func TestUnitMessageClassServer5xx(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"plain error", errors.New("code: 500, internal error"), false},
		{"tea message 500", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}, true},
		{"tea message 503 without code", &tea.SDKError{Message: tea.String("code: 503, service unavailable")}, true},
		{"tea message 4xx", &tea.SDKError{Message: tea.String("code: 400, bad request")}, false},
		{"tea structured 5xx without message prefix", &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}, false},
		{"tea message without prefix", &tea.SDKError{Message: tea.String("internal error")}, false},
		{"tea excluded already-enabled message", &tea.SDKError{Message: tea.String("code: 500, 您已开通过")}, false},
		{"sdk server error message 502", sdkErrors.NewServerError(400, `{"Code":"InternalError","Message":"code: 502, gateway"}`, ""), true},
		{"sdk server error without prefix", sdkErrors.NewServerError(400, `{"Code":"InternalError","Message":"bad gateway"}`, ""), false},
		{"common error message 500", &common.Error{StatusCode: 400, ErrorResponse: common.ErrorResponse{Code: "InternalError", Message: "code: 500, internal error"}}, true},
		{"common error without prefix", &common.Error{StatusCode: 400, ErrorResponse: common.ErrorResponse{Code: "InternalError", Message: "internal error"}}, false},
	}

	for _, testCase := range testCases {
		if got := MessageClassServer5xx(testCase.err); got != testCase.want {
			t.Errorf("case %q: MessageClassServer5xx() = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}

// With MessageClassServer5xx ORed into
// ExtraRetryable, message-class 5xx errors ride the unlimited custom budget
// and survive past the structured 5xx budget, while structured 5xx codes keep
// the bounded MaxServer5xxRetries budget (1 retry = 2 attempts here).
func TestUnitRetryWithPolicyMessageClass5xxBudget(t *testing.T) {
	t.Setenv(EnvRetryMax5xx, "")
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 0.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	message5xx := &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}
	structured5xx := &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}

	bounded := fastPolicy(RetryPolicy{MaxServer5xxRetries: 1}.WithExtraRetryable(MessageClassServer5xx))

	attempts := 0
	_, err := RetryWithPolicy(context.Background(), 10*time.Second, bounded, func() (map[string]interface{}, error) {
		attempts++
		if attempts < 3 {
			return nil, message5xx
		}
		return map[string]interface{}{"RuleId": "rule-1"}, nil
	})
	if err != nil || attempts != 3 {
		t.Fatalf("message-class 5xx must stay retryable past the structured 5xx budget: attempts=%d err=%v", attempts, err)
	}

	structuredAttempts := 0
	_, structuredErr := RetryWithPolicy(context.Background(), 10*time.Second, bounded, func() (map[string]interface{}, error) {
		structuredAttempts++
		return nil, structured5xx
	})
	if structuredErr == nil || structuredAttempts != 2 {
		t.Fatalf("structured 5xx must keep the bounded budget: attempts=%d err=%v", structuredAttempts, structuredErr)
	}
}

// MaxCustomRetries makes the custom class bounded while leaving the legacy
// zero value unbounded within the operation timeout.
func TestUnitRetryWithPolicyCustomBudget(t *testing.T) {
	t.Setenv(EnvRetryMax5xx, "")
	originalJitter := incrementalWaitJitter
	incrementalWaitJitter = func() float64 { return 0.0 }
	t.Cleanup(func() { incrementalWaitJitter = originalJitter })

	customErr := &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("InvalidStatus.ResourceGroup")}
	match := func(err error) bool {
		sdkErr, ok := err.(*tea.SDKError)
		return ok && tea.StringValue(sdkErr.Code) == "InvalidStatus.ResourceGroup"
	}

	bounded := fastPolicy(RetryPolicy{MaxServer5xxRetries: 1, MaxCustomRetries: 2}.WithExtraRetryable(match))
	attempts := 0
	_, err := RetryWithPolicy(context.Background(), 10*time.Second, bounded, func() (map[string]interface{}, error) {
		attempts++
		return nil, customErr
	})
	if err == nil || attempts != 3 {
		t.Fatalf("bounded custom budget must stop after 2 retries: attempts=%d err=%v", attempts, err)
	}

	legacy := fastPolicy(RetryPolicy{MaxServer5xxRetries: 1}.WithExtraRetryable(match))
	legacyAttempts := 0
	_, legacyErr := RetryWithPolicy(context.Background(), 200*time.Millisecond, legacy, func() (map[string]interface{}, error) {
		legacyAttempts++
		if legacyAttempts < 4 {
			return nil, customErr
		}
		return map[string]interface{}{"ok": true}, nil
	})
	if legacyErr != nil || legacyAttempts != 4 {
		t.Fatalf("zero MaxCustomRetries must keep the unbounded custom budget: attempts=%d err=%v", legacyAttempts, legacyErr)
	}
}
