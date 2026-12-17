package wafopenapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const wafv3DefenseResourceLogStatusAPITimeout = 5 * time.Minute

// DescribeWafv3DefenseResourceNames lists the protection object names of an
// instance. DescribeResourceLogStatus echoes every requested name with a status,
// including names that are not protection objects of the instance, so existence
// must be checked against the object list before a name is treated as an object.
func (s *WafOpenapiService) DescribeWafv3DefenseResourceNames(ctx context.Context, instanceId string) (map[string]struct{}, error) {
	objects, err := s.DescribeWafv3DefenseResources(ctx, instanceId, Wafv3DefenseResourceQuery{})
	if err != nil {
		if wafv3DefenseResourceLogStatusAbsent(err) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, instanceId)
		}
		return nil, err
	}
	names := make(map[string]struct{}, len(objects))
	for _, object := range objects {
		if name, _ := object["Resource"].(string); name != "" {
			names[name] = struct{}{}
		}
	}
	return names, nil
}

// wafv3DefenseResourceLogStatusAbsentCodes are the service errors that mean the
// parent instance or the protection object behind the switch no longer exists.
// They are terminal: retrying cannot restore the target, so a refresh must drop
// the resource from state and a destroy must treat the switch as already gone.
var wafv3DefenseResourceLogStatusAbsentCodes = []string{
	"Waf.Instance.ValidFaild",
	"Log.Control.ResourceNotExist",
}

// wafv3DefenseResourceLogStatusNoLogServiceCodes are the service errors that
// mean the WAF instance has no log service, so the log switch cannot exist.
// Read and Delete converge on them, but a write reports an actionable
// precondition error instead of pretending the protection object is gone.
var wafv3DefenseResourceLogStatusNoLogServiceCodes = []string{
	"Log.Control.LogServiceNotSupport",
}

// wafv3DefenseResourceLogStatusAbsent reports whether err means the parent
// instance or the protection object behind the switch is absent. Transport and
// permission errors stay ordinary failures.
func wafv3DefenseResourceLogStatusAbsent(err error) bool {
	if err == nil {
		return false
	}
	if errs.NotFoundError(err) {
		return true
	}
	return errs.IsExpectedErrors(err, wafv3DefenseResourceLogStatusAbsentCodes)
}

// wafv3DefenseResourceLogStatusLogServiceDisabled reports whether err means the
// instance has no log service. The condition is reversible outside Terraform,
// so writes describe it instead of classifying it as a missing object.
func wafv3DefenseResourceLogStatusLogServiceDisabled(err error) bool {
	return errs.IsExpectedErrors(err, wafv3DefenseResourceLogStatusNoLogServiceCodes)
}

// wafv3DefenseResourceLogStatusUnavailable reports whether the switch cannot
// exist, either because the target is absent or because the instance has no log
// service. Reads and deletes converge on both cases.
func wafv3DefenseResourceLogStatusUnavailable(err error) bool {
	return wafv3DefenseResourceLogStatusAbsent(err) || wafv3DefenseResourceLogStatusLogServiceDisabled(err)
}

var errWafv3DefenseResourceLogStatusWriteOutcomeUnknown = errors.New("WAF log-status write outcome is unknown")

// wafv3DefenseResourceLogStatusDefinitiveWriteRejection identifies failures that prove no write was applied.
func wafv3DefenseResourceLogStatusDefinitiveWriteRejection(err error) bool {
	for err != nil {
		if errors.Is(err, connectivity.ErrRpcRequestNotSent) || errors.Is(err, connectivity.ErrRpcRejectedResponse) {
			return true
		}
		var sdkErr *tea.SDKError
		if errors.As(err, &sdkErr) {
			status := tea.IntValue(sdkErr.StatusCode)
			return status >= http.StatusBadRequest && status < http.StatusInternalServerError
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return false
		}
	}
	return false
}

// wafv3DefenseResourceLogStatusWriteOutcomeUnknown preserves identity unless rejection is certain.
func wafv3DefenseResourceLogStatusWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errWafv3DefenseResourceLogStatusWriteOutcomeUnknown) {
		return true
	}
	if complexErr, ok := err.(*errs.ComplexError); ok && errors.Is(complexErr.Err, errWafv3DefenseResourceLogStatusWriteOutcomeUnknown) {
		return true
	}
	return !wafv3DefenseResourceLogStatusDefinitiveWriteRejection(err)
}

func wafv3DefenseResourceLogStatusNotFound(err error, instanceId, resource string) error {
	return errs.WrapErrorf(err, errs.NotFoundMsg, wafv3DefenseResourceLogStatusId(instanceId, resource))
}

// DescribeWafv3DefenseResourceLogStatus reads the log collection switch of one
// protection object. The target is matched by its exact Resource name so a
// different object returned for a wider request can never be mistaken for the
// one asked about.
func (s *WafOpenapiService) DescribeWafv3DefenseResourceLogStatus(ctx context.Context, instanceId, resource string) (bool, bool, error) {
	statuses, err := s.DescribeWafv3DefenseResourceLogStatuses(ctx, instanceId, []string{resource})
	if err != nil {
		return false, false, err
	}
	status, ok := statuses[resource]
	return status, ok, nil
}

// DescribeWafv3DefenseResourceLogStatuses reads the log collection switches of
// the requested protection objects and returns them by exact Resource name.
// Objects the service does not return are absent from the map instead of being
// invented with a default status.
func (s *WafOpenapiService) DescribeWafv3DefenseResourceLogStatuses(ctx context.Context, instanceId string, resources []string) (map[string]bool, error) {
	action := "DescribeResourceLogStatus"
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"Resources":  strings.Join(resources, ","),
		"RegionId":   s.client.RegionId,
	}

	opCtx, cancel := context.WithTimeout(ctx, wafv3DefenseResourceLogStatusAPITimeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcPostWithContext(opCtx, "waf-openapi", "2021-10-01", action, nil, request)
	})
	if err != nil {
		if wafv3DefenseResourceLogStatusUnavailable(err) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, fmt.Sprintf("%s:%s", instanceId, strings.Join(resources, ",")))
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, strings.Join(resources, ","), action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)

	var items []interface{}
	if raw, ok := response["Result"]; ok && raw != nil {
		var isArray bool
		items, isArray = raw.([]interface{})
		if !isArray {
			return nil, fmt.Errorf("%s returned Result of type %T instead of an array", action, raw)
		}
	}
	statuses := make(map[string]bool, len(resources))
	for _, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok || object == nil {
			continue
		}
		name, _ := object["Resource"].(string)
		if name == "" {
			continue
		}
		status, ok := object["Status"].(bool)
		if !ok {
			return nil, fmt.Errorf("%s returned protection object %q without a boolean Status: %v", action, name, object["Status"])
		}
		statuses[name] = status
	}
	return statuses, nil
}

// ModifyWafv3DefenseResourceLogStatus turns the log collection switch of one
// protection object on or off. Setting a status the object already has is a
// no-op for the service, so the call is safe to retry.
func (s *WafOpenapiService) ModifyWafv3DefenseResourceLogStatus(ctx context.Context, instanceId, resource string, status bool) error {
	action := "ModifyResourceLogStatus"
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"Resource":   resource,
		"Status":     status,
		"RegionId":   s.client.RegionId,
	}

	opCtx, cancel := context.WithTimeout(ctx, wafv3DefenseResourceLogStatusAPITimeout)
	defer cancel()
	var attempted, unknownAttempt atomic.Bool
	response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		attempted.Store(true)
		response, err := s.client.RpcPostWithContext(opCtx, "waf-openapi", "2021-10-01", action, nil, request)
		if err != nil && !wafv3DefenseResourceLogStatusDefinitiveWriteRejection(err) {
			unknownAttempt.Store(true)
		}
		return response, err
	})
	if err != nil {
		var wrapped error
		if wafv3DefenseResourceLogStatusAbsent(err) {
			wrapped = wafv3DefenseResourceLogStatusNotFound(err, instanceId, resource)
		} else if wafv3DefenseResourceLogStatusLogServiceDisabled(err) {
			wrapped = errs.WrapErrorf(err, "Resource %s %s Failed!!! Log service is not enabled for WAF 3.0 instance %q; enable it with ModifyUserWafLogStatus and retry", resource, action, instanceId)
		} else {
			wrapped = errs.WrapErrorf(err, errs.DefaultErrorMsg, resource, action, errs.AlibabaCloudSdkGoERROR)
		}
		if !attempted.Load() && opCtx.Err() != nil {
			return fmt.Errorf("%w: %v", connectivity.ErrRpcRequestNotSent, wrapped)
		}
		if unknownAttempt.Load() {
			return errs.WrapComplexError(wrapped, errWafv3DefenseResourceLogStatusWriteOutcomeUnknown, "wafopenapi", 0)
		}
		return wrapped
	}
	logs.AddDebug(action, response, request)

	if echoed, ok := response["Status"].(bool); ok && echoed != status {
		return fmt.Errorf("%s answered Status=%t for protection object %q after Status=%t was requested", action, echoed, resource, status)
	}
	return nil
}
