package helper

import (
	"context"
	stdErrors "errors"
	"io"
	"log"
	"math"
	"math/rand"
	"net"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// ServiceUnavailable is a retryable error code returned by several
// Alibaba Cloud APIs.
const ServiceUnavailable = "ServiceUnavailable"

// contractTransientServerCodes lists product-prefixed error codes whose
// contract declares the failure transient, so they are treated as server 5xx
// in every response shape (including a 2xx response-body code).
var contractTransientServerCodes = map[string]bool{
	"APIG.ErrorCode.InternalError": true,
}

// RetryUnlimited marks a RetryPolicy error class budget as unbounded by attempt
// count (still bounded by the operation timeout and context cancellation).
const RetryUnlimited = -1

// EnvRetryMax5xx is an optional environment variable (primarily for ACC test
// runners) that caps MaxServer5xxRetries downward to a non-negative integer.
// It never increases a stricter policy budget (e.g. 0 stays 0).
const EnvRetryMax5xx = "ALICLOUD_RETRY_MAX_5XX"

var (
	retryPostRegex       = regexp.MustCompile(`^Post ["]*https://.*`)
	retryThrottlingRegex = regexp.MustCompile(`Throttling`)
	retryStatusCodeRegex = regexp.MustCompile(`^code:\s*(\d{3})`)
)

// RetryErrorClass categorizes an API error so RetryWithPolicy can apply
// distinct retry budgets to throttling, infrastructure blips, and generic 5xx.
type RetryErrorClass int

const (
	RetryClassNonRetryable RetryErrorClass = iota
	RetryClassCustom
	RetryClassThrottling
	RetryClassTransientInfra
	RetryClassServer5xx
)

func (c RetryErrorClass) String() string {
	switch c {
	case RetryClassNonRetryable:
		return "non_retryable"
	case RetryClassCustom:
		return "custom"
	case RetryClassThrottling:
		return "throttling"
	case RetryClassTransientInfra:
		return "transient_infra"
	case RetryClassServer5xx:
		return "server_5xx"
	default:
		return "unknown"
	}
}

// RetryPolicy configures per-class retry budgets and backoff for RetryWithPolicy.
// For Max*Retries fields:
//   - RetryUnlimited (-1) retries until timeout or ctx cancellation
//   - 0 means no retries (single attempt)
//   - N > 0 means at most N retries (N+1 total attempts) for that error class
type RetryPolicy struct {
	MaxThrottlingRetries     int
	MaxTransientInfraRetries int
	MaxServer5xxRetries      int

	InitialBackoff time.Duration
	BackoffStep    time.Duration
	MaxBackoff     time.Duration

	// ExtraRetryable allows callers to retry domain-specific conflict errors
	// (e.g. IncorrectInstanceStatus) within the operation timeout without
	// consuming the 5xx budget.
	ExtraRetryable func(error) bool

	// MaxCustomRetries bounds retries for errors accepted by ExtraRetryable
	// (RetryClassCustom). A non-positive value keeps the historical
	// unbounded-until-timeout custom budget; a positive value allows at most
	// N retries for that class.
	MaxCustomRetries int

	// RetryActionTimeouts treats HTTP/message 408 action timeouts as bounded
	// transient-infrastructure errors. It is opt-in because the shared default
	// policies are also used by non-idempotent creates that must send at most
	// one request on an ambiguous timeout.
	RetryActionTimeouts bool
}

// DefaultReadPolicy returns the standard retry policy for idempotent read/list
// operations: unbounded throttling retries within timeout, up to 3 retries for
// transient infrastructure/network errors, and up to 2 retries for generic 500s.
func DefaultReadPolicy() RetryPolicy {
	return RetryPolicy{
		MaxThrottlingRetries:     RetryUnlimited,
		MaxTransientInfraRetries: 3,
		MaxServer5xxRetries:      2,
		InitialBackoff:           3 * time.Second,
		BackoffStep:              5 * time.Second,
		MaxBackoff:               20 * time.Second,
	}
}

// DefaultWritePolicy returns the standard retry policy for idempotent write
// operations (e.g. updates, deletes, or creates guarded by ClientToken):
// unbounded throttling retries within timeout, up to 3 retries for transient
// infrastructure errors, and at most 1 retry for generic 500s.
func DefaultWritePolicy() RetryPolicy {
	return RetryPolicy{
		MaxThrottlingRetries:     RetryUnlimited,
		MaxTransientInfraRetries: 3,
		MaxServer5xxRetries:      1,
		InitialBackoff:           3 * time.Second,
		BackoffStep:              5 * time.Second,
		MaxBackoff:               20 * time.Second,
	}
}

// NonIdempotentWritePolicy returns a conservative retry policy for write APIs
// without idempotency protection (e.g. Create without ClientToken): only
// pre-execution throttling rejections (and caller-specified ExtraCodes) are
// retried; 5xx and transport/timeout errors fail immediately to avoid duplicate
// resource creation.
func NonIdempotentWritePolicy() RetryPolicy {
	return RetryPolicy{
		MaxThrottlingRetries:     RetryUnlimited,
		MaxTransientInfraRetries: 0,
		MaxServer5xxRetries:      0,
		InitialBackoff:           3 * time.Second,
		BackoffStep:              5 * time.Second,
		MaxBackoff:               20 * time.Second,
	}
}

// WithExtraRetryable returns a copy of p that additionally retries errors
// accepted by fn as RetryClassCustom.
func (p RetryPolicy) WithExtraRetryable(fn func(error) bool) RetryPolicy {
	if fn == nil {
		return p
	}
	prev := p.ExtraRetryable
	if prev == nil {
		p.ExtraRetryable = fn
		return p
	}
	p.ExtraRetryable = func(err error) bool {
		return prev(err) || fn(err)
	}
	return p
}

// WithActionTimeoutRetries returns a copy of p that treats HTTP/message 408
// action timeouts as bounded RetryClassTransientInfra errors.
func (p RetryPolicy) WithActionTimeoutRetries() RetryPolicy {
	p.RetryActionTimeouts = true
	return p
}

// WithExtraCodes returns a copy of p that additionally retries errors matching
// any of the supplied Alibaba Cloud error codes as RetryClassCustom.
func (p RetryPolicy) WithExtraCodes(codes ...string) RetryPolicy {
	if len(codes) == 0 {
		return p
	}
	copied := append([]string(nil), codes...)
	return p.WithExtraRetryable(func(err error) bool {
		return matchRetryErrorCodes(err, copied)
	})
}

func unwrapComplexError(err error) error {
	for {
		ce, ok := err.(*errs.ComplexError)
		if !ok || ce.Cause == nil {
			return err
		}
		err = ce.Cause
	}
}

func matchRetryErrorCodes(err error, expectCodes []string) bool {
	if err == nil || len(expectCodes) == 0 {
		return false
	}
	err = unwrapComplexError(err)

	switch e := err.(type) {
	case *tea.SDKError:
		codeVal := tea.StringValue(e.Code)
		dataVal := tea.StringValue(e.Data)
		for _, expected := range expectCodes {
			if codeVal == expected || (codeVal != "" && strings.HasPrefix(expected, codeVal)) || (dataVal != "" && strings.Contains(dataVal, expected)) {
				return true
			}
		}
		return false
	case *errors.ServerError:
		for _, expected := range expectCodes {
			if e.ErrorCode() == expected || strings.Contains(e.Message(), expected) {
				return true
			}
		}
		return false
	case *errs.ProviderError:
		for _, expected := range expectCodes {
			if e.ErrorCode() == expected || strings.Contains(e.Message(), expected) {
				return true
			}
		}
		return false
	case *common.Error:
		for _, expected := range expectCodes {
			if e.Code == expected || strconv.Itoa(e.StatusCode) == expected || strings.Contains(e.Message, expected) {
				return true
			}
		}
		return false
	default:
		return errs.IsExpectedErrors(err, expectCodes)
	}
}

func extractStatusCodeFromMessage(msg string) int {
	matches := retryStatusCodeRegex.FindStringSubmatch(msg)
	if len(matches) < 2 {
		return 0
	}
	code, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0
	}
	return code
}

// ClassifyRetryError classifies err into a RetryErrorClass.
// Precedence: cancellation -> extra predicate -> transport/client-timeout -> structured API error
// (explicit terminal exclusions -> throttling -> transient infra -> generic 5xx).
func ClassifyRetryError(err error, extra func(error) bool) RetryErrorClass {
	if err == nil {
		return RetryClassNonRetryable
	}

	unwrapped := unwrapComplexError(err)
	if stdErrors.Is(unwrapped, context.Canceled) {
		return RetryClassNonRetryable
	}
	if stdErrors.Is(unwrapped, context.DeadlineExceeded) {
		var urlErr *url.Error
		if !stdErrors.As(unwrapped, &urlErr) {
			return RetryClassNonRetryable
		}
	}
	if extra != nil && (extra(err) || (unwrapped != err && extra(unwrapped))) {
		return RetryClassCustom
	}
	if stdErrors.Is(unwrapped, io.EOF) || stdErrors.Is(unwrapped, io.ErrUnexpectedEOF) || stdErrors.Is(unwrapped, syscall.ECONNRESET) {
		return RetryClassTransientInfra
	}
	var netErr net.Error
	if stdErrors.As(unwrapped, &netErr) && (netErr.Timeout() || netErr.Temporary()) {
		return RetryClassTransientInfra
	}
	if retryPostRegex.MatchString(unwrapped.Error()) {
		return RetryClassTransientInfra
	}

	if e, ok := unwrapped.(*errors.ClientError); ok && e.ErrorCode() == errors.TimeoutErrorCode {
		return RetryClassTransientInfra
	}

	var code, msg string
	var statusCode int
	var matched bool

	switch e := unwrapped.(type) {
	case *tea.SDKError:
		matched = true
		code = tea.StringValue(e.Code)
		msg = tea.StringValue(e.Message)
		statusCode = tea.IntValue(e.StatusCode)
	case *errors.ServerError:
		matched = true
		code = e.ErrorCode()
		msg = e.Message()
		statusCode = e.HttpStatus()
	case *common.Error:
		matched = true
		code = e.Code
		msg = e.Message
		statusCode = e.StatusCode
	}

	if !matched {
		if e, ok := unwrapped.(interface{ HTTPStatusCode() int }); ok {
			matched = true
			statusCode = e.HTTPStatusCode()
		}
	}
	if !matched {
		return RetryClassNonRetryable
	}

	messageStatusCode := extractStatusCodeFromMessage(msg)
	if statusCode == 0 {
		statusCode = messageStatusCode
	}

	if strings.Contains(msg, "code: 500, 您已开通过") {
		return RetryClassNonRetryable
	}

	if statusCode == 429 || code == "Rejected.Throttling" || retryThrottlingRegex.MatchString(code) {
		return RetryClassThrottling
	}

	if code == "SocketTimeout.Exception" || code == ServiceUnavailable || statusCode == 502 || statusCode == 503 || statusCode == 504 || messageStatusCode == 502 || messageStatusCode == 503 || messageStatusCode == 504 || strings.Contains(msg, "Client.Timeout") {
		return RetryClassTransientInfra
	}

	if code == "InternalError" || contractTransientServerCodes[code] || messageStatusCode >= 500 && messageStatusCode <= 599 {
		return RetryClassServer5xx
	}

	if statusCode >= 500 && statusCode <= 599 {
		return RetryClassServer5xx
	}

	return RetryClassNonRetryable
}

// isActionTimeoutError reports whether err is an HTTP or message-level 408
// action timeout (for example an Action.Timeout error).
func isActionTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	unwrapped := unwrapComplexError(err)
	var msg string
	var statusCode int
	switch e := unwrapped.(type) {
	case *tea.SDKError:
		msg = tea.StringValue(e.Message)
		statusCode = tea.IntValue(e.StatusCode)
	case *errors.ServerError:
		msg = e.Message()
		statusCode = e.HttpStatus()
	case *common.Error:
		msg = e.Message
		statusCode = e.StatusCode
	}
	if statusCode == 0 {
		var statusErr interface{ HTTPStatusCode() int }
		if stdErrors.As(err, &statusErr) {
			statusCode = statusErr.HTTPStatusCode()
		}
	}
	return statusCode == 408 || extractStatusCodeFromMessage(msg) == 408
}

func effectiveServer5xxBudget(policyBudget int) int {
	raw, ok := os.LookupEnv(EnvRetryMax5xx)
	if !ok || strings.TrimSpace(raw) == "" {
		return policyBudget
	}
	override, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || override < 0 {
		return policyBudget
	}
	if policyBudget < 0 || override < policyBudget {
		return override
	}
	return policyBudget
}

func (p RetryPolicy) budgetForClass(class RetryErrorClass) int {
	switch class {
	case RetryClassCustom:
		if p.MaxCustomRetries > 0 {
			return p.MaxCustomRetries
		}
		return RetryUnlimited
	case RetryClassThrottling:
		return p.MaxThrottlingRetries
	case RetryClassTransientInfra:
		return p.MaxTransientInfraRetries
	case RetryClassServer5xx:
		return effectiveServer5xxBudget(p.MaxServer5xxRetries)
	default:
		return 0
	}
}

// Server5xxRetriesSuppressed reports whether ALICLOUD_RETRY_MAX_5XX=0 is set.
// When true, RetryWithPolicy, legacy NeedRetry loops, and SDK-layer autoRetry
// suppress 5xx / SDK automatic retries (e.g. during ACC or defect-reproduction runs).
func Server5xxRetriesSuppressed() bool {
	return effectiveServer5xxBudget(1) == 0
}

// NeedRetry reports whether err is transient and the caller should retry.
// A zero environment cap also suppresses generic 5xx retries in legacy loops.
// NeedRetry and IncrementalWait lived in the deleted package
// alicloud/retry, whose name collided with the SDK helper/retry and forced
// a sdkretry alias at every call site; they live in this package so
// service packages can import the SDK helper/retry under its natural name.
func NeedRetry(err error) bool {
	if err == nil || (Server5xxRetriesSuppressed() && ClassifyRetryError(err, nil) == RetryClassServer5xx) {
		return false
	}

	postRegex := regexp.MustCompile("^Post [\"]*https://.*")
	if postRegex.MatchString(err.Error()) {
		return true
	}

	if e, ok := err.(*errors.ClientError); ok && e.ErrorCode() == errors.TimeoutErrorCode {
		return true
	}

	throttlingRegex := regexp.MustCompile("Throttling")
	codeRegex := regexp.MustCompile("^code: 5[\\d]{2}")

	if e, ok := err.(*tea.SDKError); ok {
		// tea.StringValue keeps classification nil-safe: an SDK error can
		// carry a status code while Code/Message are unset.
		msg := tea.StringValue(e.Message)
		code := tea.StringValue(e.Code)
		if strings.Contains(msg, "code: 500, 您已开通过") {
			return false
		}
		if strings.Contains(msg, "Client.Timeout") {
			return true
		}
		if code == ServiceUnavailable || code == "Rejected.Throttling" || throttlingRegex.MatchString(code) || codeRegex.MatchString(msg) {
			return true
		}
	}

	if e, ok := err.(*errors.ServerError); ok {
		return e.ErrorCode() == ServiceUnavailable || e.ErrorCode() == "Rejected.Throttling" || throttlingRegex.MatchString(e.ErrorCode()) || codeRegex.MatchString(e.Message())
	}

	if e, ok := err.(*common.Error); ok {
		return e.Code == ServiceUnavailable || e.Code == "Rejected.Throttling" || throttlingRegex.MatchString(e.Code) || codeRegex.MatchString(e.Message)
	}

	return false
}

// MessageClassServer5xx reports whether err is a structured API error whose
// Message carries the product-style "code: 5xx" prefix — the error class the
// legacy NeedRetry loops kept retrying for the caller's whole budget. A write
// migrating a legacy auto-retry loop onto RetryWithPolicy can OR it into
// ExtraRetryable to preserve that behaviour: the class then falls under the
// unlimited custom budget instead of the bounded MaxServer5xxRetries budget
// that structured 5xx codes (a 5xx Code or HTTP status) get, and the SDK-level
// auto-retry stays off.
func MessageClassServer5xx(err error) bool {
	if err == nil {
		return false
	}
	err = unwrapComplexError(err)

	codeRegex := regexp.MustCompile("^code: 5[\\d]{2}")
	msg := ""
	switch e := err.(type) {
	case *tea.SDKError:
		msg = tea.StringValue(e.Message)
	case *errors.ServerError:
		msg = e.Message()
	case *common.Error:
		msg = e.Message
	}
	if msg == "" {
		return false
	}
	if strings.Contains(msg, "code: 500, 您已开通过") {
		return false
	}
	return codeRegex.MatchString(msg)
}

var incrementalWaitJitter = rand.Float64

// incrementalBackoff returns the jittered wait before the (retryCount+1)-th retry.
func incrementalBackoff(retryCount int, firstDuration time.Duration, increaseDuration time.Duration) time.Duration {
	return incrementalBackoffWithCap(retryCount, firstDuration, increaseDuration, 20*time.Second, incrementalWaitJitter)
}

func incrementalBackoffWithCap(retryCount int, firstDuration time.Duration, increaseDuration time.Duration, maxDuration time.Duration, jitter func() float64) time.Duration {
	if maxDuration <= 0 {
		maxDuration = 20 * time.Second
	}
	upper := float64(firstDuration) + (math.Pow(2, float64(retryCount))-1)*float64(increaseDuration)
	if upper > float64(maxDuration) {
		upper = float64(maxDuration)
	}
	if upper < 0 {
		upper = 0
	}
	return time.Duration(upper * jitter())
}

// IncrementalWait returns a wait function with incremental backoff; it is
// reused verbatim from the root package (alicloud/common.go).
func IncrementalWait(firstDuration time.Duration, increaseDuration time.Duration) func() {
	retryCount := 0
	return func() {
		time.Sleep(incrementalBackoff(retryCount, firstDuration, increaseDuration))
		retryCount++
	}
}

// IncrementalWaitContext is IncrementalWait for a lifecycle operation: the backoff sleep is
// abandoned as soon as ctx is done and the function reports that it did not wait, so a cancelled
// Terraform operation stops retrying instead of blocking on the next backoff. Unlike
// incrementalWaitContext there is no deadline cap; the caller bounds the total
// budget through retry.RetryContext or its own context.
func IncrementalWaitContext(ctx context.Context, firstDuration time.Duration, increaseDuration time.Duration) func() bool {
	retryCount := 0
	return func() bool {
		timer := time.NewTimer(incrementalBackoff(retryCount, firstDuration, increaseDuration))
		defer timer.Stop()
		retryCount++
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return true
		}
	}
}

// incrementalWaitContext is IncrementalWait for a lifecycle operation: the backoff sleep is
// abandoned as soon as ctx is done and capped at the operation deadline.
func incrementalWaitContext(ctx context.Context, deadline time.Time, firstDuration time.Duration, increaseDuration time.Duration) func() bool {
	// The SDK callback may outlive its caller on cancellation.
	jitter := incrementalWaitJitter
	retryCount := 0
	return func() bool {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false
		}
		sleep := incrementalBackoffWithCap(retryCount, firstDuration, increaseDuration, 20*time.Second, jitter)
		if sleep > remaining {
			sleep = remaining
		}
		timer := time.NewTimer(sleep)
		defer timer.Stop()
		retryCount++
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return true
		}
	}
}

// incrementalWaitContextWithCap backs RetryWithPolicy with context-aware,
// capped exponential backoff.
func incrementalWaitContextWithCap(ctx context.Context, firstDuration time.Duration, increaseDuration time.Duration, maxDuration time.Duration) func() bool {
	retryCount := 0
	return func() bool {
		delay := incrementalBackoffWithCap(retryCount, firstDuration, increaseDuration, maxDuration, incrementalWaitJitter)
		retryCount++
		if delay <= 0 {
			return ctx.Err() == nil
		}
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return true
		}
	}
}

// retryContextError is the error reported when the caller's context ended before a retry could run.
func retryContextError(ctx context.Context, fallback error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fallback
}

// callJoinGrace bounds how long RetryRpcPost waits for a call that is still
// in flight after the retry loop returned on cancellation. It matches the
// SDK waiter's refreshGracePeriod, which the timeout branch already uses to
// join an in-flight refresh.
var callJoinGrace = 30 * time.Second

// RetryWithPolicy executes call with per-class retry budgets and context-aware
// exponential backoff bounded by timeout. Callers should disable SDK-layer
// autoRetry (e.g. RpcPost(..., false) or RpcGetNoRetry) so RetryWithPolicy is the
// single owner of retry decisions.
//
// call runs asynchronously and the timeout bounds how long RetryWithPolicy
// waits for it: an attempt still in flight when the context ends (parent
// cancellation or the timeout deadline) is abandoned and the context error is
// returned, while an attempt that already completed wins over the deadline
// and is judged by the normal retry rules. An abandoned attempt may still be
// running under the caller's own I/O — make the underlying request
// context-aware if it must stop with the retry.
//
// Unlike RetryRpcPost, RetryWithPolicy returns the raw response and error so
// callers retain full control over errs.WrapErrorf and NotFound checks.
func RetryWithPolicy[T any](ctx context.Context, timeout time.Duration, policy RetryPolicy, call func() (T, error)) (T, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	opCtx := ctx
	var cancel context.CancelFunc
	if timeout > 0 {
		opCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	initial := policy.InitialBackoff
	if initial <= 0 {
		initial = 3 * time.Second
	}
	step := policy.BackoffStep
	if step <= 0 {
		step = 5 * time.Second
	}
	maxBackoff := policy.MaxBackoff
	if maxBackoff <= 0 {
		maxBackoff = 20 * time.Second
	}

	wait := incrementalWaitContextWithCap(opCtx, initial, step, maxBackoff)
	retriesUsed := map[RetryErrorClass]int{}

	var response T
	for {
		// Do not launch a new attempt after the operation context ended: an
		// attempt started anyway could be a non-idempotent write that
		// succeeds server-side while the caller only sees the context error.
		if err := opCtx.Err(); err != nil {
			return response, err
		}

		// call() may ignore every context (a raw RPC stuck on I/O), so it
		// runs in its own goroutine and the select below bounds how long
		// this loop waits for it. The channel is buffered: a late
		// completion never blocks its goroutine.
		results := make(chan retryCallResult[T], 1)
		go func() {
			resp, err := call()
			results <- retryCallResult[T]{resp: resp, err: err}
		}()

		var res retryCallResult[T]
		select {
		case res = <-results:
		case <-opCtx.Done():
			// The context ended while the attempt was in flight. A result
			// that already completed wins over the deadline; only an
			// attempt with nothing to show is abandoned to the context
			// error.
			select {
			case res = <-results:
			default:
				return response, opCtx.Err()
			}
		}
		resp, err := res.resp, res.err
		response = resp
		if err == nil {
			return response, nil
		}

		class := ClassifyRetryError(err, policy.ExtraRetryable)
		if class == RetryClassNonRetryable && policy.RetryActionTimeouts && isActionTimeoutError(err) {
			class = RetryClassTransientInfra
		}
		if class == RetryClassNonRetryable {
			return response, err
		}

		budget := policy.budgetForClass(class)
		if budget >= 0 && retriesUsed[class] >= budget {
			log.Printf("[WARN] RetryWithPolicy: %s retry budget exhausted (%d/%d retries); stopping retry. Last error: %v",
				class, retriesUsed[class], budget, err)
			return response, err
		}

		retriesUsed[class]++
		if !wait() {
			if ctx.Err() != nil {
				return response, ctx.Err()
			}
			return response, err
		}
	}
}

// retryCallResult carries one asynchronous call() outcome back to
// RetryWithPolicy.
type retryCallResult[T any] struct {
	resp T
	err  error
}

// Retry is a convenience wrapper around RetryWithPolicy for calls that do not
// return a response value.
func Retry(ctx context.Context, timeout time.Duration, policy RetryPolicy, call func() error) error {
	_, err := RetryWithPolicy(ctx, timeout, policy, func() (struct{}, error) {
		return struct{}{}, call()
	})
	return err
}

// RetryRpcPost runs call under retry.RetryContext with the shared incremental backoff, then wraps
// the final error with the action name. retryable decides which errors are transient. The call closure
// keeps the client, endpoint and request in the calling package, so this shared wrapper does not
// depend on connectivity and product packages keep one retrying write path instead of one each.
// ctx is the lifecycle context: cancelling it aborts the backoff and prevents further calls. A
// cancellation that lands while a call is in flight is additionally joined within callJoinGrace,
// and a success the last dispatched call recorded — joined, or already recorded when the loop
// returned on the cancellation — is returned as success either way:
// the call closures wrap ROA clients that carry no request-level context, so the dispatched request
// keeps running and its result is the trackable outcome of the write — reporting it keeps the write
// followable by the caller (an id can be persisted, a conflict adopted) instead of collapsing into
// a bare cancellation whose server-side outcome is unknown.
//
// Deprecated: Use RetryWithPolicy with DefaultReadPolicy/DefaultWritePolicy/NonIdempotentWritePolicy instead.
func RetryRpcPost(ctx context.Context, action string, call func() (map[string]interface{}, error), timeout time.Duration, retryable func(error) bool) (map[string]interface{}, error) {
	var (
		response map[string]interface{}
		callErr  error
		mu       sync.Mutex
		// inFlight is closed once the dispatched call returned and its result
		// was recorded, and holds nil while no call is executing: the retry
		// loop's waiter returns on ctx.Done without joining an in-flight
		// refresh, so the result of a request whose response has not arrived
		// yet would be lost without this handshake.
		inFlight chan struct{}
	)
	if timeout <= 0 {
		return response, errs.WrapErrorf(context.DeadlineExceeded, "calling %s failed", action)
	}
	wait := incrementalWaitContext(ctx, time.Now().Add(timeout), 3*time.Second, 5*time.Second)
	err := retry.RetryContext(ctx, timeout, func() *retry.RetryError {
		done := make(chan struct{})
		mu.Lock()
		inFlight = done
		mu.Unlock()
		resp, e := call()
		// RetryContext can return on cancellation while this callback is still
		// running, so the shared response is guarded instead of being written
		// and read without synchronisation.
		mu.Lock()
		response = resp
		callErr = e
		inFlight = nil
		mu.Unlock()
		// Signal the return of the dispatched call before handing its result
		// back to the retry loop: the loop can already have exited on
		// cancellation, and its goroutine would then be left blocked on a
		// channel send nobody drains, so the join below must not wait for
		// that send.
		close(done)
		if e != nil {
			if retryable(e) {
				if !wait() {
					return retry.NonRetryableError(retryContextError(ctx, e))
				}
				return retry.RetryableError(e)
			}
			return retry.NonRetryableError(e)
		}
		return nil
	})
	if err != nil {
		// The retry loop can have returned on cancellation while a call was
		// still executing, or right after a call completed on its own and
		// recorded its outcome; either way that call is the last one
		// dispatched and nothing else runs after it. An executing call is
		// joined within the bounded grace and its outcome reported instead of
		// the cancellation; once the grace expires the outcome is unknown and
		// the cancellation is reported as before. A call that already
		// recorded a success is that write's authoritative result: reporting
		// it as success keeps the caller persisting the id from the response,
		// while wrapping the stale cancellation around it would fail a write
		// the server did apply and leave the created object outside the state.
		if ctx.Err() != nil {
			mu.Lock()
			done := inFlight
			mu.Unlock()
			if done != nil {
				select {
				case <-done:
					mu.Lock()
					resp, e := response, callErr
					mu.Unlock()
					if e != nil {
						return resp, errs.WrapErrorf(e, "calling %s failed", action)
					}
					return resp, nil
				case <-time.After(callJoinGrace):
				}
			} else {
				// The last dispatched call completed and recorded its outcome
				// on its own right after the loop returned on the
				// cancellation, so there is nothing to join: a recorded
				// success is returned as success (resp != nil keeps the
				// never-dispatched case, where nothing was written, on the
				// error path below); any other recorded outcome keeps
				// reporting the loop's error as before.
				mu.Lock()
				resp, e := response, callErr
				mu.Unlock()
				if e == nil && resp != nil {
					return resp, nil
				}
			}
		}
		mu.Lock()
		defer mu.Unlock()
		return response, errs.WrapErrorf(err, "calling %s failed", action)
	}
	mu.Lock()
	defer mu.Unlock()
	return response, nil
}
