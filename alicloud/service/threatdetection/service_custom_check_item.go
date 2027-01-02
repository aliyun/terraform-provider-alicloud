package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

var (
	errCustomCheckItemCreateIdentityMissing = errors.New("CreateCheckItem succeeded but the response did not contain Data.CheckId")
	errCustomCheckItemCreateOutcomeUnknown  = errors.New("CreateCheckItem outcome is unknown after a transient failure")
)

const (
	customCheckItemProduct         = "Sas"
	customCheckItemAPIVersion      = "2018-12-03"
	customCheckItemReadBudget      = 3 * time.Minute
	customCheckItemListPageSize    = 100
	customCheckItemListMaxPages    = 1000
	customCheckItemDeleteNotFound  = "CspmDeleteCheckCustomItemError"
	customCheckItemCreateErrorCode = "RdCheckInnerError"
	customCheckItemTextTypeDefault = "text"
)

var (
	// CreateCheckItem has no idempotency token in its public contract, so the
	// call never replays a request that may already have executed remotely.
	// Only pre-execution throttling is retried inside the call; 5xx and
	// transport errors fail fast and are classified as unknown outcomes.
	customCheckItemCreatePolicy = helper.NonIdempotentWritePolicy()
	// The public UpdateCheckItem error table documents
	// CspmUpdateCheckCustomItemError (400) as retryable ("Failed to update
	// custom check, please try again"), so it is retried within the update
	// operation budget; other 400 failures stay terminal and fail fast.
	customCheckItemUpdatePolicy = helper.DefaultWritePolicy().WithExtraCodes("CspmUpdateCheckCustomItemError")
)

func customCheckItemCreateTransient(err error) bool {
	sdkErr, ok := err.(*tea.SDKError)
	return ok && tea.StringValue(sdkErr.Code) == customCheckItemCreateErrorCode
}

func customCheckItemPageComplete(itemCount, reportedPageSize, requestedPageSize int) bool {
	effective := reportedPageSize
	if effective <= 0 {
		effective = requestedPageSize
	}
	return itemCount < effective
}

func customCheckItemReadContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, customCheckItemReadBudget)
}

func customCheckItemCall(ctx context.Context, apiClient *client.AliyunClient, method, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	response, err := helper.RetryWithPolicy(ctx, 0, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, err)
		}
		if method == http.MethodGet {
			return apiClient.RpcGetWithContextUseNumber(ctx, customCheckItemProduct, customCheckItemAPIVersion, action, request, nil)
		}
		return apiClient.RpcPostWithContextUseNumber(ctx, customCheckItemProduct, customCheckItemAPIVersion, action, nil, request)
	})
	if err != nil {
		return nil, err
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func customCheckItemInt64Value(value interface{}) (int64, bool) {
	switch typed := value.(type) {
	case int:
		return int64(typed), true
	case int32:
		return int64(typed), true
	case int64:
		return typed, true
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) || typed != math.Trunc(typed) || math.Abs(typed) > 1<<53 {
			return 0, false
		}
		return int64(typed), true
	case float32:
		f := float64(typed)
		if math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) || math.Abs(f) > 1<<53 {
			return 0, false
		}
		return int64(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		if err != nil {
			return 0, false
		}
		return parsed, true
	case string:
		if typed == "" {
			return 0, false
		}
		parsed, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func customCheckItemIdString(value interface{}) string {
	if id, ok := customCheckItemInt64Value(value); ok {
		return strconv.FormatInt(id, 10)
	}
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func customCheckItemResponseCheckId(response map[string]interface{}) (int64, bool) {
	data, ok := response["Data"].(map[string]interface{})
	if !ok {
		return 0, false
	}
	return customCheckItemInt64Value(data["CheckId"])
}

// CreateCustomCheckItem creates a custom check item and returns its CheckId.
// CreateCheckItem has no idempotency token, so the call never replays a
// request that may already have executed remotely. A transient 500 leaves the
// outcome unknown: ListCheckItems cannot prove that a matching item was
// created by this request instead of by a concurrent client, so no readback
// object is adopted. The caller keeps the unknown-outcome diagnostic and asks
// the operator to inspect ListCheckItems, then import or delete the exact
// item before retrying.
func (s *Service) CreateCustomCheckItem(ctx context.Context, request map[string]interface{}) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	response, err := customCheckItemCall(ctx, s.client, http.MethodPost, "CreateCheckItem", request, customCheckItemCreatePolicy)
	if err == nil {
		id, ok := customCheckItemResponseCheckId(response)
		if !ok {
			return "", errCustomCheckItemCreateIdentityMissing
		}
		return strconv.FormatInt(id, 10), nil
	}
	if customCheckItemCreateTransient(err) {
		return "", fmt.Errorf("%w: %w", errCustomCheckItemCreateOutcomeUnknown, err)
	}
	return "", err
}

func (s *Service) UpdateCustomCheckItem(ctx context.Context, request map[string]interface{}) error {
	_, err := customCheckItemCall(ctx, s.client, http.MethodPost, "UpdateCheckItem", request, customCheckItemUpdatePolicy)
	return err
}

func (s *Service) DeleteCustomCheckItem(ctx context.Context, id string, resourceDirectoryAccountId ...int64) error {
	checkId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid custom check item ID %q: %w", id, err)
	}
	request := map[string]interface{}{
		"CheckIds": []int64{checkId},
	}
	if len(resourceDirectoryAccountId) > 0 {
		request["ResourceDirectoryAccountId"] = resourceDirectoryAccountId[0]
	}
	_, err = customCheckItemCall(ctx, s.client, http.MethodPost, "DeleteCheckItem", request, helper.DefaultWritePolicy())
	return err
}

// ListCustomCheckItemsPage reads one page of ListCheckItems and returns the
// page objects, the reported TotalCount (or -1 when absent) and the reported
// page size. ListCheckItems reports TotalCount for the whole account even when
// a filter is applied, so callers must page until a short or empty page rather
// than comparing the filtered page count with TotalCount.
func (s *Service) ListCustomCheckItemsPage(ctx context.Context, request map[string]interface{}) ([]map[string]interface{}, int, int, error) {
	response, err := customCheckItemCall(ctx, s.client, http.MethodGet, "ListCheckItems", request, helper.DefaultReadPolicy())
	if err != nil {
		return nil, 0, 0, err
	}
	return customCheckItemParseListPage(response)
}

func customCheckItemParseListPage(response map[string]interface{}) ([]map[string]interface{}, int, int, error) {
	rawItems, ok := response["CheckItems"]
	if !ok || rawItems == nil {
		return nil, 0, 0, fmt.Errorf("ListCheckItems response did not contain a CheckItems array")
	}
	list, ok := rawItems.([]interface{})
	if !ok {
		return nil, 0, 0, fmt.Errorf("ListCheckItems response carried a non-array CheckItems value")
	}
	items := make([]map[string]interface{}, 0, len(list))
	for _, entry := range list {
		item, ok := entry.(map[string]interface{})
		if !ok {
			return nil, 0, 0, fmt.Errorf("ListCheckItems response carried a non-object CheckItems element")
		}
		items = append(items, item)
	}
	rawPageInfo, ok := response["PageInfo"]
	if !ok || rawPageInfo == nil {
		return nil, 0, 0, fmt.Errorf("ListCheckItems response did not contain a PageInfo object")
	}
	pageInfo, ok := rawPageInfo.(map[string]interface{})
	if !ok {
		return nil, 0, 0, fmt.Errorf("ListCheckItems response carried a non-object PageInfo value")
	}
	total := -1
	if value, ok := customCheckItemInt64Value(pageInfo["TotalCount"]); ok {
		if value < 0 {
			return nil, 0, 0, fmt.Errorf("ListCheckItems returned a negative TotalCount %d", value)
		}
		total = int(value)
	}
	pageSize := 0
	if value, ok := customCheckItemInt64Value(pageInfo["PageSize"]); ok && value > 0 {
		pageSize = int(value)
	}
	return items, total, pageSize, nil
}

// customCheckItemMatchID compares the requested numeric CheckId with a
// returned CheckId value so numerically equal IDs (for example an import ID
// with leading zeros) still match the canonical decimal returned by the API.
func customCheckItemMatchID(requested int64, candidate interface{}) bool {
	candidateID, ok := customCheckItemInt64Value(candidate)
	return ok && candidateID == requested
}

// DescribeCustomCheckItem looks up one custom check item by CheckId and returns
// nil without an error when the item does not exist. The CheckId filter is
// verified against each returned object identity, and pages are read until a
// short or empty page so a listing that ignores the filter cannot hide the item.
func (s *Service) DescribeCustomCheckItem(ctx context.Context, id string, resourceDirectoryAccountId ...int64) (map[string]interface{}, error) {
	opCtx, cancel := customCheckItemReadContext(ctx)
	defer cancel()
	checkId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid custom check item ID %q: %w", id, err)
	}
	request := map[string]interface{}{
		"CheckId":  checkId,
		"PageSize": customCheckItemListPageSize,
	}
	if len(resourceDirectoryAccountId) > 0 {
		request["ResourceDirectoryAccountId"] = resourceDirectoryAccountId[0]
	}
	for page := 1; page <= customCheckItemListMaxPages; page++ {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		request["CurrentPage"] = page
		items, _, pageSize, err := s.ListCustomCheckItemsPage(opCtx, request)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if customCheckItemMatchID(checkId, item["CheckId"]) {
				return item, nil
			}
		}
		if customCheckItemPageComplete(len(items), pageSize, customCheckItemListPageSize) {
			return nil, nil
		}
	}
	return nil, fmt.Errorf("ListCheckItems exceeded %d pages while looking up custom check item %s", customCheckItemListMaxPages, id)
}

// ListCustomCheckItems walks ListCheckItems until a short or empty page and
// returns every listed item with the number of matched items. ListCheckItems
// reports TotalCount for the whole account even when a filter is applied, so
// the matched count is the collected item count. One read budget covers every
// page.
func (s *Service) ListCustomCheckItems(ctx context.Context, request map[string]interface{}) ([]map[string]interface{}, int, error) {
	opCtx, cancel := customCheckItemReadContext(ctx)
	defer cancel()
	return s.listCustomCheckItemsPages(opCtx, request)
}

func (s *Service) listCustomCheckItemsPages(ctx context.Context, request map[string]interface{}) ([]map[string]interface{}, int, error) {
	all := make([]map[string]interface{}, 0)
	for page := 1; page <= customCheckItemListMaxPages; page++ {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		request["CurrentPage"] = page
		request["PageSize"] = customCheckItemListPageSize
		items, _, pageSize, err := s.ListCustomCheckItemsPage(ctx, request)
		if err != nil {
			return nil, 0, err
		}
		all = append(all, items...)
		if customCheckItemPageComplete(len(items), pageSize, customCheckItemListPageSize) {
			return all, len(all), nil
		}
	}
	return nil, 0, fmt.Errorf("ListCheckItems exceeded %d pages; refusing to keep paging", customCheckItemListMaxPages)
}

// ListCustomCheckItemsForIDs queries every requested CheckId through the
// service-side CheckId filter and returns the deduplicated matched objects with
// the matched count. The whole batch shares one read budget instead of creating
// a fresh three-minute budget per requested ID.
func (s *Service) ListCustomCheckItemsForIDs(ctx context.Context, baseRequest map[string]interface{}, ids []int64) ([]map[string]interface{}, int, error) {
	return customCheckItemListForIDs(ctx, baseRequest, ids, s.ListCustomCheckItems)
}

func customCheckItemListForIDs(ctx context.Context, baseRequest map[string]interface{}, ids []int64,
	list func(context.Context, map[string]interface{}) ([]map[string]interface{}, int, error)) ([]map[string]interface{}, int, error) {
	opCtx, cancel := customCheckItemReadContext(ctx)
	defer cancel()
	seen := make(map[string]struct{}, len(ids))
	all := make([]map[string]interface{}, 0, len(ids))
	for _, checkId := range ids {
		if err := opCtx.Err(); err != nil {
			return nil, 0, err
		}
		request := make(map[string]interface{}, len(baseRequest)+1)
		for key, value := range baseRequest {
			request[key] = value
		}
		request["CheckId"] = checkId
		items, _, err := list(opCtx, request)
		if err != nil {
			return nil, 0, err
		}
		for _, item := range items {
			id := customCheckItemIdString(item["CheckId"])
			if id == "" {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			all = append(all, item)
		}
	}
	return all, len(all), nil
}
