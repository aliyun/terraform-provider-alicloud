package ecs

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// DescribePlanMaintenanceWindow <<< Encapsulated get interface for Ecs PlanMaintenanceWindow.

const planMaintenanceWindowReadTimeout = 1 * time.Minute

func planMaintenanceWindowRemainingTimeout(ctx context.Context, fallback time.Duration) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return fallback
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return 0
	}
	return remaining
}

// DescribePlanMaintenanceWindow finds a single window by ID. DescribePlanMaintenanceWindows
// paginates with NextToken and does not guarantee the requested PlanWindowId is on the
// first page, so the whole cursor chain is walked and the item is matched by ID; a
// window that is absent from every page is reported as NotFound.
func (s *Service) DescribePlanMaintenanceWindow(ctx context.Context, id string) (object map[string]interface{}, err error) {
	return s.DescribePlanMaintenanceWindowWithTimeout(ctx, id, planMaintenanceWindowReadTimeout)
}

func (s *Service) DescribePlanMaintenanceWindowWithTimeout(ctx context.Context, id string, timeout time.Duration) (object map[string]interface{}, err error) {
	object = map[string]interface{}{}
	items, err := s.listPlanMaintenanceWindows(ctx, map[string]interface{}{"PlanWindowId": id}, timeout)
	if err != nil {
		return object, err
	}
	for _, item := range items {
		if fmt.Sprint(item["PlanWindowId"]) == id {
			return item, nil
		}
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("PlanMaintenanceWindow", id), errs.NotFoundMsg, id)
}

// DescribePlanMaintenanceWindow >>>

// ListPlanMaintenanceWindows <<< Encapsulated list interface for Ecs PlanMaintenanceWindow.

// DescribePlanMaintenanceWindows has no documented not-found error code; an empty
// PlanMaintenanceWindowList means no window matches the filters.
const planMaintenanceWindowMaxPages = 100

// ListPlanMaintenanceWindows returns every plan maintenance window matching the
// given filters.
func (s *Service) ListPlanMaintenanceWindows(ctx context.Context, filters map[string]interface{}) (objects []map[string]interface{}, err error) {
	return s.ListPlanMaintenanceWindowsWithTimeout(ctx, filters, planMaintenanceWindowReadTimeout)
}

func (s *Service) ListPlanMaintenanceWindowsWithTimeout(ctx context.Context, filters map[string]interface{}, timeout time.Duration) (objects []map[string]interface{}, err error) {
	return s.listPlanMaintenanceWindows(ctx, filters, timeout)
}

// listPlanMaintenanceWindows follows the whole NextToken cursor chain. Only an
// empty token is a normal end; a repeated token or the page guard returns an
// error so incomplete results cannot be mistaken for a complete collection.
func (s *Service) listPlanMaintenanceWindows(ctx context.Context, filters map[string]interface{}, timeout time.Duration) (objects []map[string]interface{}, err error) {
	operationCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	client := s.client
	action := "DescribePlanMaintenanceWindows"
	request := make(map[string]interface{})
	for key, value := range filters {
		request[key] = value
	}
	request["RegionId"] = client.RegionId
	request["MaxResults"] = 100
	objects = make([]map[string]interface{}, 0)

	nextToken := ""
	seenTokens := make(map[string]struct{})
	for page := 0; page < planMaintenanceWindowMaxPages; page++ {
		if nextToken == "" {
			delete(request, "NextToken")
		} else {
			request["NextToken"] = nextToken
		}
		var response map[string]interface{}
		response, err = helper.RetryWithPolicy(operationCtx, planMaintenanceWindowRemainingTimeout(operationCtx, timeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if err := operationCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "list", action, errs.AlibabaCloudSdkGoERROR)
		}

		v, err := jsonpath.Get("$.PlanMaintenanceWindowList[*]", response)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, "list", "$.PlanMaintenanceWindowList[*]", response)
		}
		for _, row := range v.([]interface{}) {
			if item, ok := row.(map[string]interface{}); ok {
				objects = append(objects, item)
			}
		}

		reported, _ := response["NextToken"].(string)
		if reported == "" {
			return objects, nil
		}
		if _, seen := seenTokens[reported]; seen {
			return nil, errs.WrapErrorf(fmt.Errorf("pagination returned repeated NextToken %q", reported), errs.DefaultErrorMsg, "list", action, errs.AlibabaCloudSdkGoERROR)
		}
		seenTokens[reported] = struct{}{}
		nextToken = reported
	}
	return nil, errs.WrapErrorf(fmt.Errorf("the pagination did not end within %d pages", planMaintenanceWindowMaxPages), errs.DefaultErrorMsg, "list", action, errs.AlibabaCloudSdkGoERROR)
}

// ListPlanMaintenanceWindows >>>

// WaitForPlanMaintenanceWindowDeletion polls DescribePlanMaintenanceWindows until
// the deleted window is gone, since Describe can still list it briefly after
// DeletePlanMaintenanceWindow succeeds.
func (s *Service) WaitForPlanMaintenanceWindowDeletion(ctx context.Context, id string, timeout time.Duration) error {
	operationCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := operationCtx.Deadline()
	var lastErr error
	for {
		_, err := s.DescribePlanMaintenanceWindowWithTimeout(operationCtx, id, planMaintenanceWindowRemainingTimeout(operationCtx, timeout))
		if err != nil && errs.NotFoundError(err) {
			return nil
		}
		if err != nil {
			lastErr = err
		}
		if time.Now().After(deadline) {
			if lastErr != nil {
				return lastErr
			}
			return fmt.Errorf("plan maintenance window %s still exists after delete", id)
		}
		select {
		case <-operationCtx.Done():
			return operationCtx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}

// WaitForPlanMaintenanceWindowUpdate polls DescribePlanMaintenanceWindows until
// the modified window reflects the requested values, since ModifyPlanMaintenanceWindow
// can return before the change is visible to Describe.
func (s *Service) WaitForPlanMaintenanceWindowUpdate(ctx context.Context, id string, matches func(map[string]interface{}) (bool, error), timeout time.Duration) (map[string]interface{}, error) {
	operationCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := operationCtx.Deadline()
	var lastErr error
	for {
		object, err := s.DescribePlanMaintenanceWindowWithTimeout(operationCtx, id, planMaintenanceWindowRemainingTimeout(operationCtx, timeout))
		if err == nil && len(object) > 0 {
			if matches == nil {
				return object, nil
			}
			matched, matchErr := matches(object)
			if matchErr != nil {
				return nil, matchErr
			}
			if matched {
				return object, nil
			}
		}
		if err != nil {
			if !errs.NotFoundError(err) {
				return nil, err
			}
			lastErr = err
		}
		if time.Now().After(deadline) {
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, fmt.Errorf("plan maintenance window %s did not reach the requested state after update", id)
		}
		select {
		case <-operationCtx.Done():
			return nil, operationCtx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}

// WaitForPlanMaintenanceWindow polls DescribePlanMaintenanceWindows until the
// just-created window is visible. CreatePlanMaintenanceWindow can return the ID
// before the window is queryable, so an immediate Describe may report it absent.
func (s *Service) WaitForPlanMaintenanceWindow(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	operationCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := operationCtx.Deadline()
	var lastErr error
	for {
		object, err := s.DescribePlanMaintenanceWindowWithTimeout(operationCtx, id, planMaintenanceWindowRemainingTimeout(operationCtx, timeout))
		if err == nil && len(object) > 0 {
			return object, nil
		}
		if err != nil {
			if !errs.NotFoundError(err) {
				return nil, err
			}
			lastErr = err
		}
		if time.Now().After(deadline) {
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, fmt.Errorf("plan maintenance window %s is not visible after creation", id)
		}
		select {
		case <-operationCtx.Done():
			return nil, operationCtx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}
