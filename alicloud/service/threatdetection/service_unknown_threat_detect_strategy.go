package threatdetection

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tea "github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	unknownThreatDetectStrategyTypeName   = "alicloud_threat_detection_unknown_threat_detect_strategy"
	unknownThreatDetectStrategyAPIVersion = "2018-12-03"
	// unknownThreatDetectStrategyListMaxPages caps the page walk so a service
	// that keeps returning full pages cannot loop without progress.
	unknownThreatDetectStrategyListMaxPages = 1000
)

var unknownThreatDetectStrategyVisibilityInterval = time.Second

// unknownThreatDetectStrategyCall sends one Sas request under policy. The
// request is bound to ctx through the context-aware client so a cancelled or
// timed-out operation aborts the in-flight HTTP request instead of leaving it
// running in the background. The SDK auto-retry stays disabled so
// helper.RetryWithPolicy owns every retry decision and every page and stage of
// one operation shares a single budget.
func (s *Service) unknownThreatDetectStrategyCall(ctx context.Context, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		// The context ended before any attempt: the request was never sent, so
		// the outcome is a definite non-execution rather than unknown.
		return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
	}

	var mu sync.Mutex
	launched, completed := 0, 0
	var lastErr error
	call := func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
		}
		mu.Lock()
		launched++
		mu.Unlock()
		response, err := s.client.RpcPostWithContext(ctx, "Sas", unknownThreatDetectStrategyAPIVersion, action, nil, request)
		mu.Lock()
		completed++
		lastErr = err
		mu.Unlock()
		logs.AddDebug(action, response, request)
		return response, err
	}

	retryTimeout := time.Duration(0)
	if deadline, ok := ctx.Deadline(); ok {
		retryTimeout = s.client.GetRetryTimeout(time.Until(deadline))
	}
	response, err := helper.RetryWithPolicy(ctx, retryTimeout, policy, call)
	if err == nil {
		return response, nil
	}

	// RetryWithPolicy reports a bare context error when it abandons an in-flight
	// attempt or ends a backoff wait. When every attempt it launched has already
	// completed and the last completion was a definite non-execution (for example
	// a throttled 4xx rejection), that class is authoritative: nothing is still in
	// flight, so surface it instead of misreading the loop's context error as an
	// unknown outcome. When an attempt is still in flight the context error stands.
	mu.Lock()
	launchCount, completeCount, last := launched, completed, lastErr
	mu.Unlock()
	if launchCount == completeCount && last != nil && !unknownThreatDetectStrategyCreateOutcomeUnknown(last) {
		return response, last
	}
	return response, err
}

// maxExactFloatInteger is the largest integer float64 represents without loss;
// a strategy Id above it cannot be recovered from the number form.
const maxExactFloatInteger = 1 << 53

// unknownThreatDetectStrategyId converts a strategy Id from
// CreateUnknownThreatDetectStrategy or ListUnknownThreatDetectStrategy into the
// canonical decimal identity used in state, list filters and delete requests.
// The published response contract declares Id as type integer/format int64 while
// JSON decoding yields float64; some accounts return a numeric string, so both
// are accepted. Containers, fractional numbers, non-finite values and numbers
// outside the lossless integer range are contract drift and are rejected instead
// of being stringified into an id.
func unknownThreatDetectStrategyId(raw interface{}) (string, error) {
	switch v := raw.(type) {
	case string:
		return unknownThreatDetectStrategyDecimalInteger(v)
	case json.Number:
		return unknownThreatDetectStrategyDecimalInteger(v.String())
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", fmt.Errorf("Id %v is not finite", v)
		}
		if v != math.Trunc(v) {
			return "", fmt.Errorf("Id %v is not an integer", v)
		}
		if v <= 0 {
			return "", fmt.Errorf("Id %v is not positive", v)
		}
		if math.Abs(v) > maxExactFloatInteger {
			return "", fmt.Errorf("Id %v exceeds the lossless integer range", v)
		}
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case int:
		return unknownThreatDetectStrategyPositiveInt(int64(v))
	case int64:
		return unknownThreatDetectStrategyPositiveInt(v)
	case uint64:
		if v == 0 || v > uint64(1<<63-1) {
			return "", fmt.Errorf("Id %d is not a positive int64", v)
		}
		return strconv.FormatUint(v, 10), nil
	case nil:
		return "", fmt.Errorf("Id is missing")
	default:
		return "", fmt.Errorf("Id has unexpected type %T", raw)
	}
}

func unknownThreatDetectStrategyPositiveInt(v int64) (string, error) {
	if v <= 0 {
		return "", fmt.Errorf("Id %d is not positive", v)
	}
	return strconv.FormatInt(v, 10), nil
}

func unknownThreatDetectStrategyDecimalInteger(s string) (string, error) {
	if s == "" {
		return "", fmt.Errorf("Id is empty")
	}
	if unknownThreatDetectStrategyHasNonIntegerRune(s) {
		return "", fmt.Errorf("Id %q is not an integer", s)
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return "", fmt.Errorf("Id %q is not an int64: %w", s, err)
	}
	return unknownThreatDetectStrategyPositiveInt(v)
}

func unknownThreatDetectStrategyHasNonIntegerRune(s string) bool {
	for _, c := range s {
		if c == '.' || c == 'e' || c == 'E' || c == '+' {
			return true
		}
	}
	return false
}

// unknownThreatDetectStrategyCanonicalId normalizes id to its decimal form when
// it carries an integer identity, so that an equal-valued but non-canonical
// import (leading zeros, a numeric string) still matches the strategy listed by
// the service. A non-numeric id is returned unchanged; the service decides
// whether such a value exists instead of the client rejecting a legal-looking
// import up front.
func unknownThreatDetectStrategyCanonicalId(id string) string {
	if canonical, err := unknownThreatDetectStrategyId(id); err == nil {
		return canonical
	}
	return id
}

// DescribeUnknownThreatDetectStrategy returns the strategy whose Id equals id.
// ListUnknownThreatDetectStrategy is a collection API, so the target is selected
// by its exact Id instead of the first returned item.
func (s *Service) DescribeUnknownThreatDetectStrategy(id string) (object map[string]interface{}, err error) {
	return s.DescribeUnknownThreatDetectStrategyContext(context.Background(), id)
}

func (s *Service) DescribeUnknownThreatDetectStrategyContext(ctx context.Context, id string) (object map[string]interface{}, err error) {
	action := "ListUnknownThreatDetectStrategy"
	targetId := unknownThreatDetectStrategyCanonicalId(id)
	// One read budget covers every page, and the walk stops only when the
	// service reports its last page, so a strategy past page one is never
	// classified as NotFound.
	opCtx, cancel := customCheckItemReadContext(ctx)
	defer cancel()

	reportedPageSize := 0
	var lastResponse map[string]interface{}
	for pageNum := 1; pageNum <= unknownThreatDetectStrategyListMaxPages; pageNum++ {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return object, ctxErr
		}
		request := map[string]interface{}{
			"Id":          targetId,
			"CurrentPage": pageNum,
			"PageSize":    helper.PageSizeXLarge,
		}

		response, callErr := s.unknownThreatDetectStrategyCall(opCtx, action, request, helper.DefaultReadPolicy())
		lastResponse = response
		if callErr != nil {
			// The service answers an Id filter that matches no strategy with
			// NoPermission instead of an empty list, so an absent id is
			// indistinguishable from a denied one. Re-scan without the Id filter to
			// tell a real absence (NotFound) from a genuine permission loss.
			if unknownThreatDetectStrategyNoPermission(callErr) {
				return s.describeUnknownThreatDetectStrategyWithoutId(opCtx, id, targetId)
			}
			// A typed 404, or a decoded 2xx body carrying Code 404, is a confirmed
			// absence. The context-aware client surfaces the latter as an error and
			// drops the body, so the container is not re-validated here.
			if errs.IsTypedNotFound(callErr) || errs.IsResponseCodeNotFound(callErr) {
				return object, errs.WrapErrorf(errs.NotFoundErr("UnknownThreatDetectStrategy", id), errs.NotFoundMsg, callErr)
			}
			return object, errs.WrapErrorf(callErr, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		code, _ := jsonpath.Get("$.Code", response)

		// The documented contract returns Data as an array. Validate the container
		// before any NotFound classification: a null, scalar or object shape is a
		// malformed response, not evidence that the strategy no longer exists. Only
		// a confirmed array that is empty or lacks the requested Id means the
		// strategy is gone.
		raw, err := jsonpath.Get("$.Data", response)
		if err != nil {
			return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Data", response)
		}
		list, ok := raw.([]interface{})
		if !ok {
			return object, errs.WrapErrorf(fmt.Errorf("unexpected Data response type %T", raw), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		if fmt.Sprint(code) == "404" || len(list) == 0 {
			return object, errs.WrapErrorf(errs.NotFoundErr("UnknownThreatDetectStrategy", id), errs.NotFoundMsg, response)
		}

		for _, item := range list {
			strategy, ok := item.(map[string]interface{})
			if !ok {
				return object, errs.WrapErrorf(fmt.Errorf("unexpected Data element type %T", item), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
			}
			itemId, idErr := unknownThreatDetectStrategyId(strategy["Id"])
			if idErr != nil {
				return object, errs.WrapErrorf(idErr, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
			}
			// Compare on the decimal identity so a numeric-but-non-canonical
			// import id (for example "0042") matches the listed strategy "42".
			if itemId == targetId {
				return strategy, nil
			}
		}

		if size := unknownThreatDetectStrategyPageSize(response); size > 0 {
			reportedPageSize = size
		}
		// Stop only when the server reports a page size and returns fewer items, or
		// when an empty page proves the end. A short page with no reported size is
		// not proof of the last page, so keep walking to avoid a false NotFound.
		if reportedPageSize > 0 && len(list) < reportedPageSize {
			break
		}
		if pageNum == unknownThreatDetectStrategyListMaxPages {
			return object, errs.WrapErrorf(fmt.Errorf("%s exceeded %d pages while looking up strategy %s", action, unknownThreatDetectStrategyListMaxPages, id), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return object, errs.WrapErrorf(errs.NotFoundErr("UnknownThreatDetectStrategy", id), errs.NotFoundMsg, lastResponse)
}

// unknownThreatDetectStrategyNoPermission reports a NoPermission business error,
// which the List API returns when an Id filter matches no visible strategy.
func unknownThreatDetectStrategyNoPermission(err error) bool {
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		return tea.StringValue(sdkErr.Code) == "NoPermission"
	}
	return false
}

// describeUnknownThreatDetectStrategyWithoutId scans every page without an Id
// filter and returns the strategy whose canonical Id matches. It is the disproof
// path for an Id filter the service rejected with NoPermission: an empty match
// proves the strategy is absent (NotFound) while a second NoPermission proves a
// genuine permission loss.
func (s *Service) describeUnknownThreatDetectStrategyWithoutId(ctx context.Context, id, targetId string) (map[string]interface{}, error) {
	action := "ListUnknownThreatDetectStrategy"
	reportedPageSize := 0
	var lastResponse map[string]interface{}
	for pageNum := 1; pageNum <= unknownThreatDetectStrategyListMaxPages; pageNum++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		request := map[string]interface{}{
			"CurrentPage": pageNum,
			"PageSize":    helper.PageSizeXLarge,
		}
		response, callErr := s.unknownThreatDetectStrategyCall(ctx, action, request, helper.DefaultReadPolicy())
		lastResponse = response
		if callErr != nil {
			return nil, errs.WrapErrorf(callErr, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		raw, err := jsonpath.Get("$.Data", response)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Data", response)
		}
		list, ok := raw.([]interface{})
		if !ok {
			return nil, errs.WrapErrorf(fmt.Errorf("unexpected Data response type %T", raw), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		for _, item := range list {
			strategy, ok := item.(map[string]interface{})
			if !ok {
				return nil, errs.WrapErrorf(fmt.Errorf("unexpected Data element type %T", item), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
			}
			itemId, idErr := unknownThreatDetectStrategyId(strategy["Id"])
			if idErr != nil {
				return nil, errs.WrapErrorf(idErr, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
			}
			if itemId == targetId {
				return strategy, nil
			}
		}
		if len(list) == 0 {
			return nil, errs.WrapErrorf(errs.NotFoundErr("UnknownThreatDetectStrategy", id), errs.NotFoundMsg, response)
		}
		if size := unknownThreatDetectStrategyPageSize(response); size > 0 {
			reportedPageSize = size
		}
		if reportedPageSize > 0 && len(list) < reportedPageSize {
			break
		}
		if pageNum == unknownThreatDetectStrategyListMaxPages {
			return nil, errs.WrapErrorf(fmt.Errorf("%s exceeded %d pages while scanning for strategy %s", action, unknownThreatDetectStrategyListMaxPages, id), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("UnknownThreatDetectStrategy", id), errs.NotFoundMsg, lastResponse)
}

// unknownThreatDetectStrategyPageSize reads the server-reported page size from
// PageInfo so a service that clamps the requested page size still terminates
// only on its own last page. Zero reports an absent or unusable value.
func unknownThreatDetectStrategyPageSize(response map[string]interface{}) int {
	raw, err := jsonpath.Get("$.PageInfo.PageSize", response)
	if err != nil || raw == nil {
		return 0
	}
	v, ok := unknownThreatDetectStrategyIntValue(raw)
	if !ok || v <= 0 {
		return 0
	}
	return int(v)
}

// unknownThreatDetectStrategyCreateOutcomeUnknown reports whether a failed
// CreateUnknownThreatDetectStrategy call leaves the remote outcome unknown. The
// context-aware client proves a request that was never sent (ErrRpcRequestNotSent)
// or one the service explicitly rejected (ErrRpcRejectedResponse, including an
// undecodable 4xx/3xx body), and those prove the write did not commit. A dial or
// DNS failure also proves the request never reached the service. Everything that
// may have reached it and cannot be decided - a 5xx, an unreadable 2xx/5xx body,
// an abandoned in-flight attempt (context ended mid-request) or a truncated
// stream - is unknown and must be reconciled by the user without adopting an
// unverifiable object.
func unknownThreatDetectStrategyCreateOutcomeUnknown(err error) bool {
	for err != nil {
		if stderrors.Is(err, tfclient.ErrRpcRequestNotSent) || stderrors.Is(err, tfclient.ErrRpcRejectedResponse) {
			return false
		}
		if stderrors.Is(err, tfclient.ErrUnreadableResponse) {
			return true
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			status := tea.IntValue(sdkErr.StatusCode)
			if status == 0 {
				// A response without a status proves nothing about execution.
				return true
			}
			return status >= 500 && status < 600
		}
		// A dial or DNS failure proves no connection was established, so the
		// request was not sent and cannot have been executed.
		if unknownThreatDetectStrategyConnectionNotEstablished(err) {
			return false
		}
		if stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled) ||
			stderrors.Is(err, io.EOF) || stderrors.Is(err, io.ErrUnexpectedEOF) {
			return true
		}
		// A request that reached the transport and then failed while awaiting or
		// reading the response (read timeout, connection reset after send) may
		// have committed.
		var urlErr *url.Error
		if stderrors.As(err, &urlErr) {
			return true
		}
		var netErr net.Error
		if stderrors.As(err, &netErr) {
			return true
		}
		var complexErr *errs.ComplexError
		if stderrors.As(err, &complexErr) && complexErr.Cause != nil {
			err = complexErr.Cause
			continue
		}
		return false
	}
	return false
}

// unknownThreatDetectStrategyConnectionNotEstablished reports whether err is a
// dial or DNS failure, which proves the HTTP request never reached the service.
func unknownThreatDetectStrategyConnectionNotEstablished(err error) bool {
	var dnsErr *net.DNSError
	if stderrors.As(err, &dnsErr) {
		return true
	}
	var opErr *net.OpError
	if stderrors.As(err, &opErr) && opErr.Op == "dial" {
		return true
	}
	return false
}

func (s *Service) waitUnknownThreatDetectStrategyVisible(ctx context.Context, deadline time.Time, id string) (map[string]interface{}, error) {
	budget := time.Until(deadline)
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"visible"}, budget, unknownThreatDetectStrategyVisibilityInterval, func() (interface{}, string, error) {
		object, err := s.DescribeUnknownThreatDetectStrategyContext(ctx, id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "pending", nil
			}
			return nil, "", err
		}
		return object, "visible", nil
	})
	stateConf.PollInterval = unknownThreatDetectStrategyVisibilityInterval
	stateConf.NotFoundChecks = unknownThreatDetectStrategyVisibilityNotFoundChecks(budget, unknownThreatDetectStrategyVisibilityInterval)
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	visible, _ := result.(map[string]interface{})
	return visible, nil
}

// unknownThreatDetectStrategyVisibilityNotFoundChecks scales the SDK not-found
// allowance to the whole create budget so the waiter cannot stop at the SDK
// default of 20 checks before the configured timeout.
func unknownThreatDetectStrategyVisibilityNotFoundChecks(budget, interval time.Duration) int {
	if interval <= 0 {
		return 21
	}
	checks := int(budget/interval) + 2
	if checks < 21 {
		checks = 21
	}
	return checks
}

func unknownThreatDetectStrategyIntValue(raw interface{}) (int64, bool) {
	switch v := raw.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) {
			return 0, false
		}
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case int32:
		return int64(v), true
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

// DeleteUnknownThreatDetectStrategyContext deletes one strategy through the
// repeatList IdList parameter and waits for the read path to confirm absence.
func (s *Service) DeleteUnknownThreatDetectStrategyContext(ctx context.Context, id string) error {
	action := "DeleteUnknownThreatDetectStrategy"
	deadline, _ := ctx.Deadline()
	request := map[string]interface{}{
		"IdList.1": unknownThreatDetectStrategyCanonicalId(id),
	}

	_, err := s.unknownThreatDetectStrategyCall(ctx, action, request, helper.DefaultWritePolicy())
	if err != nil {
		if errs.IsTypedNotFound(err) || errs.IsResponseCodeNotFound(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	// Confirm the strategy is gone so a repeated destroy or a lost response
	// converges: an accepted delete is not proof the object is already absent.
	if err := s.waitUnknownThreatDetectStrategyDeleted(ctx, deadline, id); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func (s *Service) waitUnknownThreatDetectStrategyDeleted(ctx context.Context, deadline time.Time, id string) error {
	stateConf := helper.BuildStateConf([]string{"present"}, []string{"deleted"}, time.Until(deadline), unknownThreatDetectStrategyVisibilityInterval, func() (interface{}, string, error) {
		_, err := s.DescribeUnknownThreatDetectStrategyContext(ctx, id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return "deleted", "deleted", nil
			}
			return nil, "", err
		}
		return "present", "present", nil
	})
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}
