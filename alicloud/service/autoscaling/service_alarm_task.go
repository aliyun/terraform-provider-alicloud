package autoscaling

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	alarmTaskProductCode = "Ess"
	alarmTaskAPIVersion  = "2014-08-28"
	// DescribeAlarms is read through the 2022-02-22 API: its public response
	// definition documents Effective as a generally available field, while the
	// legacy 2014-08-28 definition still marks that response field as
	// invitation-only.
	alarmTaskDescribeAPIVersion = "2022-02-22"

	alarmTaskDescribePageSize    = 50
	alarmTaskDescribeMaxPages    = 40
	alarmTaskAbsentConfirmations = 2

	// DescribeAlarms defaults MetricType to system, so an alarm created with
	// CustomMetricType is invisible to a plain query. Read query the supported
	// metric types in turn and stop at the first match.
	alarmTaskMetricTypeSystem = "system"
	alarmTaskMetricTypeCustom = "custom"
)

// alarmTaskWaitMarker is a non-nil placeholder for wait states that are not
// backed by a live object. retry.StateChangeConf treats a nil refresh result as
// "resource not found" and fails the wait after 21 polls even when nil is the
// requested target state, so absent-object states return this marker instead.
type alarmTaskWaitMarker struct{}

// alarmTaskSDKError unwraps the provider error wrapper to the Alibaba Cloud
// SDK error so its response code and status can be inspected.
func alarmTaskSDKError(err error) *tea.SDKError {
	for err != nil {
		if sdkErr, ok := err.(*tea.SDKError); ok {
			return sdkErr
		}
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		return nil
	}
	return nil
}

// alarmTaskIsExplicitNotFound reports whether err carries an explicit
// not-found response for this alarm task: the provider's own not-found wrap or
// an SDK error code that names the missing alarm task. A generic HTTP 404 or an
// unrelated code that merely contains "notfound" (for example an
// authentication or routing error) is not accepted as proof of absence.
func alarmTaskIsExplicitNotFound(err error) bool {
	if err == nil {
		return false
	}
	if complexErr, ok := err.(*errs.ComplexError); ok {
		if complexErr.Err != nil && strings.HasPrefix(complexErr.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return alarmTaskIsExplicitNotFound(complexErr.Cause)
	}
	if sdkErr := alarmTaskSDKError(err); sdkErr != nil {
		code := strings.ToLower(strings.TrimSpace(tea.StringValue(sdkErr.Code)))
		switch code {
		case "invalidalarmtaskid.notfound", "invalidalarmtask.notfound", "alarmtaskid.notfound", "alarmtask.notfound":
			return true
		}
		return strings.Contains(code, "alarmtask") &&
			(strings.Contains(code, "notfound") || strings.Contains(code, "not_found"))
	}
	return false
}

// alarmTaskIsNotFound reports whether err proves the alarm task does not
// exist. In addition to the explicit not-found responses, DescribeAlarms
// answers a missing AlarmTaskId with the message "couldn't find resource" and
// a generic 400 code, so that exact phrase is also matched for read probes.
// Writes never treat the message alone as proof of absence.
func alarmTaskIsNotFound(err error) bool {
	if alarmTaskIsExplicitNotFound(err) {
		return true
	}
	if err == nil {
		return false
	}
	if sdkErr := alarmTaskSDKError(err); sdkErr != nil {
		status := tea.IntValue(sdkErr.StatusCode)
		if status != http.StatusBadRequest && status != http.StatusNotFound {
			return false
		}
		return strings.Contains(strings.ToLower(tea.StringValue(sdkErr.Message)), "couldn't find resource")
	}
	return false
}

// alarmTaskWaitTimeout returns the remaining operation budget for a wait. The
// caller derives one deadline per CRUD operation and every stage shares it.
func alarmTaskWaitTimeout(ctx context.Context) (time.Duration, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return 0, context.DeadlineExceeded
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		return 0, context.DeadlineExceeded
	}
	return remaining, nil
}

// alarmTaskCallTimeout converts the remaining operation budget into the retry
// budget of a single API call. GetRetryTimeout only applies the provider
// max_retry_timeout override; the parent operation deadline still bounds the
// request.
func (s *Service) alarmTaskCallTimeout(ctx context.Context) (time.Duration, error) {
	remaining, err := alarmTaskWaitTimeout(ctx)
	if err != nil {
		return 0, err
	}
	return s.client.GetRetryTimeout(remaining), nil
}

// alarmTaskMetricTypeOrder is the probe order used when the caller does not know
// the metric type (for example after an import).
var alarmTaskMetricTypeOrder = []string{
	alarmTaskMetricTypeSystem,
	alarmTaskMetricTypeCustom,
}

// DescribeAlarmTask returns the alarm task with the requested id, or nil when it
// does not exist. metricType narrows the first query; an empty value probes every
// supported metric type. The returned object is exactly the AlarmList entry whose
// AlarmTaskId matches id, so a non-matching neighbour can never be mistaken for
// the target.
func (s *Service) DescribeAlarmTask(ctx context.Context, id, metricType string) (map[string]interface{}, error) {
	for _, candidate := range alarmTaskDescribeMetricTypes(metricType) {
		object, err := s.describeAlarmTaskOnce(ctx, id, candidate)
		if err != nil {
			if alarmTaskIsNotFound(err) {
				continue
			}
			return nil, err
		}
		if object != nil {
			return object, nil
		}
	}
	return nil, nil
}

func alarmTaskDescribeMetricTypes(metricType string) []string {
	order := make([]string, 0, len(alarmTaskMetricTypeOrder)+1)
	seen := map[string]struct{}{}
	if metricType != "" {
		order = append(order, metricType)
		seen[metricType] = struct{}{}
	}
	for _, candidate := range alarmTaskMetricTypeOrder {
		if _, ok := seen[candidate]; ok {
			continue
		}
		order = append(order, candidate)
	}
	return order
}

func (s *Service) describeAlarmTaskOnce(ctx context.Context, id, metricType string) (map[string]interface{}, error) {
	const action = "DescribeAlarms"
	return alarmTaskFindInPages(id, action, func(page int) (map[string]interface{}, error) {
		request := map[string]interface{}{
			"RegionId":    s.client.RegionId,
			"AlarmTaskId": id,
			"PageNumber":  page,
			"PageSize":    alarmTaskDescribePageSize,
		}
		if metricType != "" {
			request["MetricType"] = metricType
		}
		return s.describeAlarmTasksRequest(ctx, action, id, request)
	})
}

// alarmTaskFindInPages scans DescribeAlarms pages for the entry whose
// AlarmTaskId equals id. An entry returned by another page never satisfies the
// lookup, a finished scan without a match is reported as absence (nil, nil),
// and hitting the page guard is an incomplete scan returned as an error rather
// than proof of absence.
func alarmTaskFindInPages(id, action string, fetch func(page int) (map[string]interface{}, error)) (map[string]interface{}, error) {
	for page := 1; page <= alarmTaskDescribeMaxPages; page++ {
		response, err := fetch(page)
		if err != nil {
			return nil, err
		}
		if object := alarmTaskFind(response, id); object != nil {
			return object, nil
		}
		items := alarmTaskList(response["AlarmList"], "Alarm")
		if len(items) == 0 {
			return nil, nil
		}
		if alarmTaskPageComplete(response, page, len(items)) {
			return nil, nil
		}
	}
	// Page-guard exhaustion is an incomplete scan, never proof of absence.
	return nil, errs.WrapErrorf(
		fmt.Errorf("alarm task %s lookup did not finish within %d pages of DescribeAlarms", id, alarmTaskDescribeMaxPages),
		errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR,
	)
}

// alarmTaskPageComplete reports whether a page finished the scan, based on the
// page size the service actually used and the reported total when present.
func alarmTaskPageComplete(response map[string]interface{}, page, itemCount int) bool {
	pageSize := alarmTaskResponsePageSize(response)
	if total, ok := alarmTaskTotalCount(response); ok {
		return page*pageSize >= total
	}
	return itemCount < pageSize
}

// alarmTaskResponsePageSize returns the page size used by the service response,
// falling back to the requested size when the response omits it.
func alarmTaskResponsePageSize(response map[string]interface{}) int {
	if value, ok := alarmTaskResponseInt(response["PageSize"]); ok && value > 0 {
		return value
	}
	return alarmTaskDescribePageSize
}

// describeAlarmTasksRequest issues one bounded DescribeAlarms read request.
func (s *Service) describeAlarmTasksRequest(ctx context.Context, action, id string, request map[string]interface{}) (map[string]interface{}, error) {
	timeout, err := s.alarmTaskCallTimeout(ctx)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	attemptDeadline := time.Now().Add(timeout)
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		callCtx, cancel := context.WithDeadline(ctx, attemptDeadline)
		defer cancel()
		if err := callCtx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcPostWithContext(callCtx, alarmTaskProductCode, alarmTaskDescribeAPIVersion, action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// alarmTaskTotalCount reads the reported total and distinguishes a missing or
// unreadable value from a genuine zero, so pagination never stops early on an
// absent total.
func alarmTaskTotalCount(response map[string]interface{}) (int, bool) {
	for _, raw := range []interface{}{response["TotalCount"], response["Total"]} {
		if value, ok := alarmTaskResponseInt(raw); ok {
			return value, true
		}
	}
	return 0, false
}

func alarmTaskResponseInt(raw interface{}) (int, bool) {
	switch value := raw.(type) {
	case float64:
		return int(value), true
	case int:
		return value, true
	case int64:
		return int(value), true
	case json.Number:
		if parsed, err := value.Int64(); err == nil {
			return int(parsed), true
		}
	case string:
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

// ListAlarmTasks returns every alarm task of the scaling group for the metric
// type, walking all pages of DescribeAlarms. Hitting the page guard returns an
// error instead of a silently truncated list.
func (s *Service) ListAlarmTasks(ctx context.Context, scalingGroupId, metricType string) ([]map[string]interface{}, error) {
	const action = "DescribeAlarms"
	return alarmTaskListInPages(scalingGroupId, action, func(page int) (map[string]interface{}, error) {
		request := map[string]interface{}{
			"RegionId":       s.client.RegionId,
			"ScalingGroupId": scalingGroupId,
			"PageNumber":     page,
			"PageSize":       alarmTaskDescribePageSize,
		}
		if metricType != "" {
			request["MetricType"] = metricType
		}
		return s.describeAlarmTasksRequest(ctx, action, scalingGroupId, request)
	})
}

// alarmTaskListInPages collects every AlarmList entry across the DescribeAlarms
// pages of one scaling group, stopping on an empty page or a completed scan.
// Exhausting the page guard returns an error rather than a truncated list.
func alarmTaskListInPages(scalingGroupId, action string, fetch func(page int) (map[string]interface{}, error)) ([]map[string]interface{}, error) {
	var objects []map[string]interface{}
	for page := 1; page <= alarmTaskDescribeMaxPages; page++ {
		response, err := fetch(page)
		if err != nil {
			return nil, err
		}
		items := alarmTaskList(response["AlarmList"], "Alarm")
		for _, item := range items {
			if object, ok := item.(map[string]interface{}); ok {
				objects = append(objects, object)
			}
		}
		if len(items) == 0 || alarmTaskPageComplete(response, page, len(items)) {
			return objects, nil
		}
	}
	return nil, errs.WrapErrorf(
		fmt.Errorf("alarm task list for scaling group %s did not finish within %d pages of DescribeAlarms", scalingGroupId, alarmTaskDescribeMaxPages),
		errs.DefaultErrorMsg, scalingGroupId, action, errs.AlibabaCloudSdkGoERROR,
	)
}

// alarmTaskAbsenceResult carries the terminal outcome of an absence probe.
type alarmTaskAbsenceResult struct {
	absent bool
}

// ConfirmAlarmTaskAbsent reports absence only after several independent,
// paginated DescribeAlarms rounds all miss the alarm task. A single empty page
// is not enough to declare a failed delete successful, while finding the task
// is terminal and returns promptly instead of polling until the delete budget
// expires.
func (s *Service) ConfirmAlarmTaskAbsent(ctx context.Context, id, metricType string) (bool, error) {
	timeout, err := alarmTaskWaitTimeout(ctx)
	if err != nil {
		return false, err
	}
	absentPolls := 0
	stateConf := helper.BuildStateConf([]string{"checking"}, []string{"present", "absent"}, timeout, 500*time.Millisecond, func() (interface{}, string, error) {
		object, err := s.DescribeAlarmTask(ctx, id, metricType)
		if err != nil {
			absentPolls = 0
			return nil, "", err
		}
		if object != nil {
			absentPolls = 0
			return alarmTaskAbsenceResult{absent: false}, "present", nil
		}
		absentPolls++
		if absentPolls >= alarmTaskAbsentConfirmations {
			return alarmTaskAbsenceResult{absent: true}, "absent", nil
		}
		return alarmTaskWaitMarker{}, "checking", nil
	})
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return false, err
	}
	result, ok := raw.(alarmTaskAbsenceResult)
	return ok && result.absent, nil
}

// alarmTaskFind returns the AlarmList entry whose AlarmTaskId equals id. The
// 2022-02-22 JSON response exposes AlarmList as an array; the legacy
// 2014-08-28 JSON response nests the array under Alarm, so both forms are
// accepted.
func alarmTaskFind(response map[string]interface{}, id string) map[string]interface{} {
	for _, item := range alarmTaskList(response["AlarmList"], "Alarm") {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if value, ok := object["AlarmTaskId"].(string); ok && value == id {
			return object
		}
	}
	return nil
}

// alarmTaskList normalizes a repeatList response that may be a plain array or an
// object wrapping the array under a legacy key.
func alarmTaskList(raw interface{}, legacyKey string) []interface{} {
	if list, ok := raw.([]interface{}); ok {
		return list
	}
	if object, ok := raw.(map[string]interface{}); ok {
		if list, ok := object[legacyKey].([]interface{}); ok {
			return list
		}
	}
	return nil
}

// CreateAlarmTask calls CreateAlarm. CreateAlarm has no ClientToken, so the
// conservative non-idempotent policy governs retries: only pre-execution
// throttling rejections retry, and a lost response fails instead of risking a
// duplicate alarm.
func (s *Service) CreateAlarmTask(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
	return s.writeAlarmTask(ctx, "CreateAlarm", request, helper.NonIdempotentWritePolicy())
}

// ModifyAlarmTask calls ModifyAlarm. The caller sends only the changed fields,
// matching the partial-update semantics of the API.
func (s *Service) ModifyAlarmTask(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
	return s.writeAlarmTask(ctx, "ModifyAlarm", request, helper.DefaultWritePolicy())
}

// EnableAlarmTask calls EnableAlarm, which is idempotent for an enabled alarm.
func (s *Service) EnableAlarmTask(ctx context.Context, id string) (map[string]interface{}, error) {
	return s.writeAlarmTask(ctx, "EnableAlarm", map[string]interface{}{"AlarmTaskId": id}, helper.DefaultWritePolicy())
}

// DisableAlarmTask calls DisableAlarm, which is idempotent for a disabled alarm.
func (s *Service) DisableAlarmTask(ctx context.Context, id string) (map[string]interface{}, error) {
	return s.writeAlarmTask(ctx, "DisableAlarm", map[string]interface{}{"AlarmTaskId": id}, helper.DefaultWritePolicy())
}

// DeleteAlarmTask calls DeleteAlarm, which is idempotent: deleting a missing
// alarm is reported as a not-found error that the resource treats as success.
func (s *Service) DeleteAlarmTask(ctx context.Context, id string) (map[string]interface{}, error) {
	return s.writeAlarmTask(ctx, "DeleteAlarm", map[string]interface{}{"AlarmTaskId": id}, helper.DefaultWritePolicy())
}

// writeAlarmTask issues one Ess RPC with the business parameters in the body
// slot, matching DescribeAlarms and the R2.4 parameter-slot standard. The
// parameter set is bounded by the API (at most 5 alarm actions, 5 dimensions
// and 10 expressions).
func (s *Service) writeAlarmTask(ctx context.Context, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if request == nil {
		request = map[string]interface{}{}
	}
	if _, ok := request["RegionId"]; !ok {
		request["RegionId"] = s.client.RegionId
	}
	timeout, err := s.alarmTaskCallTimeout(ctx)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, fmt.Sprint(request["AlarmTaskId"]), action, errs.AlibabaCloudSdkGoERROR)
	}
	attemptDeadline := time.Now().Add(timeout)
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		callCtx, cancel := context.WithDeadline(ctx, attemptDeadline)
		defer cancel()
		if err := callCtx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcPostWithContext(callCtx, alarmTaskProductCode, alarmTaskAPIVersion, action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, fmt.Sprint(request["AlarmTaskId"]), action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// WaitForAlarmTask polls DescribeAlarms until the created alarm is visible.
// CreateAlarm is asynchronous enough that the first read can miss the object.
func (s *Service) WaitForAlarmTask(ctx context.Context, id string) (map[string]interface{}, error) {
	timeout, err := alarmTaskWaitTimeout(ctx)
	if err != nil {
		return nil, err
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"found"}, timeout, 2*time.Second, func() (interface{}, string, error) {
		object, err := s.DescribeAlarmTask(ctx, id, "")
		if err != nil {
			return nil, "", err
		}
		if object == nil {
			return alarmTaskWaitMarker{}, "pending", nil
		}
		return object, "found", nil
	})
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	return object, nil
}

// WaitForAlarmTaskDeleted polls DescribeAlarms until the alarm is gone, so
// Terraform does not release dependents (for example the scaling group) while
// the alarm task still exists.
func (s *Service) WaitForAlarmTaskDeleted(ctx context.Context, id string) error {
	timeout, err := alarmTaskWaitTimeout(ctx)
	if err != nil {
		return err
	}
	absentPolls := 0
	stateConf := helper.BuildStateConf([]string{"exists"}, []string{"deleted"}, timeout, 1*time.Second, func() (interface{}, string, error) {
		object, err := s.DescribeAlarmTask(ctx, id, "")
		if err != nil {
			absentPolls = 0
			return nil, "", err
		}
		if object == nil {
			absentPolls++
			if absentPolls >= alarmTaskAbsentConfirmations {
				return alarmTaskWaitMarker{}, "deleted", nil
			}
			return alarmTaskWaitMarker{}, "exists", nil
		}
		absentPolls = 0
		return object, "exists", nil
	})
	_, err = stateConf.WaitForStateContext(ctx)
	return err
}

// WaitForAlarmTaskConverged polls DescribeAlarms until converged reports that
// the read-back reflects the applied write, so an asynchronous ModifyAlarm that
// is accepted slightly before it is visible does not produce a state that
// disagrees with the plan.
func (s *Service) WaitForAlarmTaskConverged(ctx context.Context, id, metricType string, converged func(map[string]interface{}) bool) (map[string]interface{}, error) {
	timeout, err := alarmTaskWaitTimeout(ctx)
	if err != nil {
		return nil, err
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"converged"}, timeout, 1*time.Second, func() (interface{}, string, error) {
		object, err := s.DescribeAlarmTask(ctx, id, metricType)
		if err != nil {
			return nil, "", err
		}
		if object == nil {
			return nil, "", fmt.Errorf("alarm task %s does not exist", id)
		}
		if converged(object) {
			return object, "converged", nil
		}
		return object, "pending", nil
	})
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	return object, nil
}

// WaitForAlarmTaskEnableState polls DescribeAlarms until the alarm task reports
// the requested Enable value. EnableAlarm and DisableAlarm may take a moment to
// be reflected by DescribeAlarms, so the resource waits before trusting the
// read-back state.
func (s *Service) WaitForAlarmTaskEnableState(ctx context.Context, id, metricType string, enabled bool) (map[string]interface{}, error) {
	target := "disabled"
	if enabled {
		target = "enabled"
	}
	timeout, err := alarmTaskWaitTimeout(ctx)
	if err != nil {
		return nil, err
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{target}, timeout, 1*time.Second, func() (interface{}, string, error) {
		object, err := s.DescribeAlarmTask(ctx, id, metricType)
		if err != nil {
			return nil, "", err
		}
		if object == nil {
			return nil, "", fmt.Errorf("alarm task %s does not exist", id)
		}
		current, ok := object["Enable"].(bool)
		if !ok {
			return nil, "", fmt.Errorf("alarm task %s returned a non-boolean Enable value %v", id, object["Enable"])
		}
		if current == enabled {
			return object, target, nil
		}
		return object, "pending", nil
	})
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	return object, nil
}
