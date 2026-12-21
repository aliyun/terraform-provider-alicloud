package live

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	livePrivateLineActionCreate   = "CreateLivePrivateLine"
	livePrivateLineActionDescribe = "DescribeLivePrivateLineAvailGA"
	livePrivateLineActionDelete   = "DeleteLivePrivateLine"

	// IsGaInstance=no asks DescribeLivePrivateLineAvailGA for the binding
	// details of the instance and the live stream; IsGaInstance=yes would
	// return the account's reusable instances instead.
	livePrivateLineIsGaInstanceBinding = "no"

	livePrivateLineCreateTimeout    = 15 * time.Minute
	livePrivateLineReadTimeout      = 2 * time.Minute
	livePrivateLineDeleteTimeout    = 5 * time.Minute
	livePrivateLinePollInterval     = 3 * time.Second
	livePrivateLineSLRRetryAttempts = 3
)

// LivePrivateLineActive is the Status value that reports the acceleration
// instance as usable. The service may take 5 to 10 minutes after Create to
// configure the line and reach it.
const LivePrivateLineActive = "active"

// CreateLivePrivateLine binds a new or reused acceleration instance to a live
// stream. CreateLivePrivateLine has no ClientToken, so the write is never
// replayed by the SDK or by the transport retry budgets; only the documented
// "Create SLR first" (TryAgain) hint is repeated, a small bounded number of
// times, after matching both that error code and its message.
func (s *Service) CreateLivePrivateLine(ctx context.Context, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	request["RegionId"] = s.client.RegionId
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	slrOutcomes := 0
	policy := helper.NonIdempotentWritePolicy().WithExtraRetryable(func(err error) bool {
		if !livePrivateLineIsSLRRetryable(err) {
			return false
		}
		slrOutcomes++
		return slrOutcomes < livePrivateLineSLRRetryAttempts
	})
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcPostWithContext(ctx, "live", "2016-11-01", livePrivateLineActionCreate, map[string]interface{}{}, request)
	})
	logs.AddDebug(livePrivateLineActionCreate, response, request)
	if err != nil {
		return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_live_private_line", livePrivateLineActionCreate, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// livePrivateLineErrorCode returns the Alibaba Cloud error code of err, if any.
func livePrivateLineErrorCode(err error) (string, bool) {
	for err != nil {
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
		case *tea.SDKError:
			code := tea.StringValue(e.Code)
			return code, code != ""
		default:
			coded, ok := err.(interface{ ErrorCode() string })
			if !ok {
				return "", false
			}
			code := coded.ErrorCode()
			return code, code != ""
		}
	}
	return "", false
}

// livePrivateLineIsSLRRetryable reports whether the error is the documented
// "Create SLR first and please try again." rejection. Both the TryAgain code
// and the message substring must match; the generic helper predicates also
// match unrelated message/data substrings, which is not safe for a
// non-idempotent write.
func livePrivateLineIsSLRRetryable(err error) bool {
	const code = "TryAgain"
	const message = "Create SLR first"
	for err != nil {
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
		case *tea.SDKError:
			if tea.StringValue(e.Code) != code {
				return false
			}
			return strings.Contains(tea.StringValue(e.Message), message)
		default:
			coded, ok := err.(interface{ ErrorCode() string })
			if !ok || coded.ErrorCode() != code {
				return false
			}
			return strings.Contains(err.Error(), message)
		}
	}
	return false
}

// DescribeLivePrivateLineWithFilters returns the binding item identified by the
// composite id "domain_name:app_name:stream_name:acceleration_type" and
// selected by acceleration area and live center. The create request names both,
// and the Describe API accepts them as filters, so a response that carries
// several items for the same stream cannot be mistaken for the configured line.
func (s *Service) DescribeLivePrivateLineWithFilters(ctx context.Context, id, accelerationArea, videoCenter string) (map[string]interface{}, error) {
	return s.describeLivePrivateLine(ctx, id, accelerationArea, videoCenter, livePrivateLineReadTimeout)
}

func (s *Service) describeLivePrivateLine(ctx context.Context, id, accelerationArea, videoCenter string, timeout time.Duration) (object map[string]interface{}, err error) {
	parts, err := livePrivateLineParseId(id)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"DomainName":   parts[0],
		"AppName":      parts[1],
		"StreamName":   parts[2],
		"IsGaInstance": livePrivateLineIsGaInstanceBinding,
	}
	if accelerationArea != "" {
		request["AccelerationArea"] = accelerationArea
	}
	if videoCenter != "" {
		request["VideoCenter"] = videoCenter
	}
	retryBudget := livePrivateLineRemaining(ctx, timeout)
	configuredRetryBudget := s.client.GetRetryTimeout(retryBudget)
	if configuredRetryBudget > 0 && configuredRetryBudget <= retryBudget {
		retryBudget = configuredRetryBudget
	}
	retryCtx := ctx
	retryTimeout := retryBudget
	if retryBudget > 0 {
		var cancel context.CancelFunc
		retryCtx, cancel = context.WithTimeout(ctx, retryBudget)
		defer cancel()
		retryTimeout = 0
	}
	// The inner retry parent preserves deadline errors when backoff expires; the lifecycle parent stays distinct.
	response, err := helper.RetryWithPolicy(retryCtx, retryTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcPostWithContext(ctx, "live", "2016-11-01", livePrivateLineActionDescribe, map[string]interface{}{}, request)
	})
	logs.AddDebug(livePrivateLineActionDescribe, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDomain.NotFound"}) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("LivePrivateLine", id), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, livePrivateLineActionDescribe, errs.AlibabaCloudSdkGoERROR)
	}

	container, ok := response["LivePrivateLineAvailGAs"].(map[string]interface{})
	if !ok {
		if raw, exists := response["LivePrivateLineAvailGAs"]; exists && raw != nil {
			return nil, errs.WrapErrorf(fmt.Errorf("unexpected LivePrivateLineAvailGAs type %T", raw), errs.FailedGetAttributeMsg, id, "$.LivePrivateLineAvailGAs", response)
		}
		return nil, errs.WrapErrorf(errs.NotFoundErr("LivePrivateLine", id), errs.NotFoundMsg, response)
	}
	raw, exists := container["LivePrivateLineAvailGA"]
	if !exists || raw == nil {
		return nil, errs.WrapErrorf(errs.NotFoundErr("LivePrivateLine", id), errs.NotFoundMsg, response)
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, errs.WrapErrorf(fmt.Errorf("unexpected LivePrivateLineAvailGA type %T", raw), errs.FailedGetAttributeMsg, id, "$.LivePrivateLineAvailGAs.LivePrivateLineAvailGA", response)
	}
	return livePrivateLineSelectBinding(items, parts, accelerationArea, videoCenter)
}

// livePrivateLineSelectBinding returns the one response item that represents
// the managed binding. It compares every identity field the service echoes and
// requires BindingStatus=yes, because the resource manages a binding rather
// than any same-type row. When the caller knows the configured acceleration
// area and live center they must match as well; Import has no prior state, so
// it selects the single binding by the four-part identity alone.
//
// A row that omits identity, binding or configured scope fields is contract
// drift, not proof that the binding is gone, so it produces a diagnostic
// instead of a NotFound. Several exact matches are rejected as ambiguous
// rather than resolved arbitrarily.
func livePrivateLineSelectBinding(items []interface{}, parts []string, accelerationArea, videoCenter string) (map[string]interface{}, error) {
	id := strings.Join(parts, ":")
	var matches []map[string]interface{}
	identityUnknown := 0
	for _, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, errs.WrapErrorf(fmt.Errorf("unexpected LivePrivateLineAvailGA item type %T", item), errs.FailedGetAttributeMsg, id, "$.LivePrivateLineAvailGAs.LivePrivateLineAvailGA", items)
		}
		domain, hasDomain := livePrivateLineResponseString(object["DomainName"])
		app, hasApp := livePrivateLineResponseString(object["AppName"])
		stream, hasStream := livePrivateLineResponseString(object["StreamName"])
		accelerationType, hasType := livePrivateLineResponseString(object["AccelerationType"])
		if !hasDomain || !hasApp || !hasStream || !hasType {
			identityUnknown++
			continue
		}
		if domain != parts[0] || app != parts[1] || stream != parts[2] || accelerationType != parts[3] {
			continue
		}
		binding, hasBinding := livePrivateLineResponseString(object["BindingStatus"])
		if !hasBinding {
			return nil, errs.WrapErrorf(fmt.Errorf("the response item for %s omits BindingStatus, so the binding cannot be verified", id), errs.FailedGetAttributeMsg, id, "$.LivePrivateLineAvailGAs.LivePrivateLineAvailGA.BindingStatus", object)
		}
		if binding != "yes" {
			continue
		}
		if accelerationArea != "" || videoCenter != "" {
			area, hasArea := livePrivateLineResponseString(object["AccelerationArea"])
			center, hasCenter := livePrivateLineResponseString(object["VideoCenter"])
			if (accelerationArea != "" && !hasArea) || (videoCenter != "" && !hasCenter) {
				return nil, errs.WrapErrorf(fmt.Errorf("the response item for %s omits AccelerationArea or VideoCenter, so the configured scope cannot be verified", id), errs.FailedGetAttributeMsg, id, "$.LivePrivateLineAvailGAs.LivePrivateLineAvailGA.AccelerationArea", object)
			}
			if area != accelerationArea || center != videoCenter {
				continue
			}
		}
		matches = append(matches, object)
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		if identityUnknown > 0 {
			return nil, errs.WrapErrorf(fmt.Errorf("%d response item(s) omit the identity fields, so the binding of %s cannot be verified", identityUnknown, id), errs.FailedGetAttributeMsg, id, "$.LivePrivateLineAvailGAs.LivePrivateLineAvailGA", items)
		}
		return nil, errs.WrapErrorf(errs.NotFoundErr("LivePrivateLine", id), errs.NotFoundMsg, items)
	default:
		return nil, errs.WrapErrorf(fmt.Errorf("%d response items match %s; the four-part identity is ambiguous, so the binding cannot be selected", len(matches), id), errs.FailedGetAttributeMsg, id, "$.LivePrivateLineAvailGAs.LivePrivateLineAvailGA", items)
	}
}

// DeleteLivePrivateLine unbinds the acceleration instance from the live stream.
// The instance itself is kept by the service; callers that created it through
// reuse=no must release it separately.
func (s *Service) DeleteLivePrivateLine(ctx context.Context, id string, timeout time.Duration) error {
	parts, err := livePrivateLineParseId(id)
	if err != nil {
		return errs.WrapError(err)
	}
	request := map[string]interface{}{
		"RegionId":         s.client.RegionId,
		"DomainName":       parts[0],
		"AppName":          parts[1],
		"StreamName":       parts[2],
		"AccelerationType": parts[3],
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcPostWithContext(ctx, "live", "2016-11-01", livePrivateLineActionDelete, map[string]interface{}{}, request)
	})
	logs.AddDebug(livePrivateLineActionDelete, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, livePrivateLineActionDelete, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func livePrivateLineResponseString(raw interface{}) (string, bool) {
	v, ok := raw.(string)
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

// WaitForLivePrivateLineDeleted waits for the exact NotFound result through the
// shared state waiter; every Describe uses the remaining lifecycle budget.
func (s *Service) WaitForLivePrivateLineDeleted(ctx context.Context, id, accelerationArea, videoCenter string, timeout time.Duration) (map[string]interface{}, error) {
	remaining := livePrivateLineRemaining(ctx, timeout)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, errs.WrapErrorf(fmt.Errorf("timeout after %s waiting for LivePrivateLine %s to be deleted", timeout, id), errs.IdMsg, id)
	}
	stateConf := helper.BuildStateConf(
		[]string{"deleting"},
		[]string{"deleted"},
		remaining,
		0,
		func() (interface{}, string, error) {
			object, err := s.describeLivePrivateLine(ctx, id, accelerationArea, videoCenter, livePrivateLineRemaining(ctx, timeout))
			if err != nil {
				if errs.IsProviderNotFound(err) {
					return object, "deleted", nil
				}
				if livePrivateLineContextError(err) != nil {
					if ctx.Err() != nil {
						return nil, "", ctx.Err()
					}
					return map[string]interface{}{}, "deleting", nil
				}
				return nil, "", err
			}
			return object, "deleting", nil
		},
	)
	stateConf.PollInterval = livePrivateLinePollInterval
	_, err := stateConf.WaitForStateContext(ctx)
	return nil, err
}

func (s *Service) WaitForLivePrivateLineActive(ctx context.Context, id, accelerationArea, videoCenter string, timeout time.Duration) (map[string]interface{}, error) {
	return s.waitForLivePrivateLineActive(ctx, id, accelerationArea, videoCenter, timeout, livePrivateLinePollInterval)
}

func (s *Service) waitForLivePrivateLineActive(ctx context.Context, id, accelerationArea, videoCenter string, timeout, pollInterval time.Duration) (map[string]interface{}, error) {
	remaining := livePrivateLineRemaining(ctx, timeout)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, errs.WrapErrorf(fmt.Errorf("timeout after %s waiting for LivePrivateLine %s to become %s", timeout, id, LivePrivateLineActive), errs.IdMsg, id)
	}
	stateConf := helper.BuildStateConf(
		[]string{"inactive"},
		[]string{LivePrivateLineActive},
		remaining,
		0,
		func() (interface{}, string, error) {
			object, err := s.describeLivePrivateLine(ctx, id, accelerationArea, videoCenter, livePrivateLineRemaining(ctx, timeout))
			if err != nil {
				if errs.IsProviderNotFound(err) {
					return map[string]interface{}{}, "inactive", nil
				}
				if livePrivateLineContextError(err) != nil {
					if ctx.Err() != nil {
						return nil, "", ctx.Err()
					}
					return map[string]interface{}{}, "inactive", nil
				}
				return nil, "", err
			}
			if fmt.Sprint(object["Status"]) == LivePrivateLineActive {
				return object, LivePrivateLineActive, nil
			}
			return object, "inactive", nil
		},
	)
	stateConf.MinTimeout = pollInterval
	stateConf.PollInterval = pollInterval
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected LivePrivateLine wait result type %T", raw)
	}
	return object, nil
}

// livePrivateLineContextError finds cancellation through ComplexError, which
// does not implement Unwrap. An inner retry deadline is pending while the
// lifecycle context remains active.
func livePrivateLineContextError(err error) error {
	for err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return err
		}
		ce, ok := err.(*errs.ComplexError)
		if !ok {
			return nil
		}
		err = ce.Cause
	}
	return nil
}

func livePrivateLineRemaining(ctx context.Context, timeout time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if timeout <= 0 || remaining < timeout {
			return remaining
		}
	}
	return timeout
}
