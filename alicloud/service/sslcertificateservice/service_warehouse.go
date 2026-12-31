package sslcertificateservice

import (
	"context"
	stderrors "errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	warehouseProduct    = "cas"
	warehouseAPIVersion = "2020-04-07"

	// warehouseListPageSize is the MaxResults sent to ListWarehouse, matching the
	// page size the contract documents as its default.
	warehouseListPageSize = helper.PageSizeMedium
	// warehouseListMaxPages bounds a full ListWarehouse walk. Read targets one
	// exact WarehouseInstanceId, so the walk stops at the first matching page;
	// the cap only prevents an endless pagination loop from reporting a false
	// not-found.
	warehouseListMaxPages = 100
)

// warehouseTransientCodes are the product-level transient error codes in the
// cas 2020-04-07 public error table whose wording asks the caller to retry
// later: QPS flow control, too many requests, busy service, maintenance,
// repeated operation, quota deduction failure and update conflict. They join
// the shared transient classifier on the read and idempotent delete paths.
var warehouseTransientCodes = []string{
	"FlowControlError",
	"RequestsTooMany",
	"ServiceBusy",
	"OperationDenied.SystemUpgrading",
	"OperationDenied.RepeatedOperation",
	"DeductQuotaFailed",
	"UpdateConflict",
}

// warehouseCreateRetryableCodes are the transient product codes safe to retry
// for CreateWarehouse, which has no ClientToken: QPS rejection and the
// maintenance refusal are answered before the warehouse is created.
var warehouseCreateRetryableCodes = []string{
	"FlowControlError",
	"RequestsTooMany",
	"OperationDenied.SystemUpgrading",
}

func warehouseReadPolicy() helper.RetryPolicy {
	return helper.DefaultReadPolicy().WithExtraCodes(warehouseTransientCodes...)
}

func warehouseDeletePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraCodes(warehouseTransientCodes...)
}

func warehouseCreatePolicy() helper.RetryPolicy {
	return helper.NonIdempotentWritePolicy().WithExtraCodes(warehouseCreateRetryableCodes...)
}

// isWarehouseNotFoundError reports whether err explicitly proves the warehouse
// does not exist: a typed HTTP 404 / literal code "404", or one of the cas
// 2020-04-07 product not-found codes ("NotFound" on 400 and "NotFound.*" on
// 404). It never inspects the message text, so a permission or contract-drift
// error that merely mentions not-found cannot erase state or turn a failed
// delete into success.
func isWarehouseNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsTypedNotFound(err) {
		return true
	}
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		return false
	}
	code := tea.StringValue(sdkErr.Code)
	return code == errs.NotFound || strings.HasPrefix(code, errs.NotFound+".")
}

// validateWarehouseId rejects an empty or malformed warehouse instance ID
// before it is encoded into the ListWarehouse filter or sent to the API. The
// contract examples are cas-wh-* identifiers and never contain quotes,
// backslashes, whitespace or control characters; rejecting those here keeps
// the JSON array parameter well formed and gives import an actionable error.
func validateWarehouseId(id string) error {
	if id == "" {
		return fmt.Errorf("warehouse instance ID is empty")
	}
	if strings.TrimSpace(id) != id {
		return fmt.Errorf("warehouse instance ID %q has leading or trailing whitespace", id)
	}
	for _, r := range id {
		if r < 0x21 || r == 0x7f || r == '"' || r == '\\' {
			return fmt.Errorf("warehouse instance ID %q contains unsupported character %q", id, r)
		}
	}
	return nil
}

// DescribeSslCertificatesServiceWarehouseContext returns the ListWarehouse item
// whose WarehouseInstanceId is id. ListWarehouse is the only read API, so the
// target is selected by its exact instance id instead of the first returned
// item, and every page is walked before a not-found is reported. The caller's
// context deadline bounds the whole walk; each page's retry loop receives the
// remaining budget instead of a fresh timeout.
func (s *SslCertificatesServiceServiceV2) DescribeSslCertificatesServiceWarehouseContext(ctx context.Context, id string) (map[string]interface{}, error) {
	if err := validateWarehouseId(id); err != nil {
		return nil, err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return nil, fmt.Errorf("listing warehouse %s requires a context deadline", id)
	}
	action := "ListWarehouse"
	baseRequest := map[string]interface{}{
		"WarehouseInstanceIds": convert.ConvertListToJsonString([]interface{}{id}),
		"MaxResults":           warehouseListPageSize,
	}
	nextToken := ""
	for page := 0; page < warehouseListMaxPages; page++ {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("listing warehouse %s: no time left in the operation budget", id)
		}
		request := make(map[string]interface{}, len(baseRequest)+1)
		for k, v := range baseRequest {
			request[k] = v
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := helper.RetryWithPolicy(ctx, remaining, warehouseReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RpcPostWithContext(ctx, warehouseProduct, warehouseAPIVersion, action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			if isWarehouseNotFoundError(err) {
				return nil, errs.WrapErrorf(errs.NotFoundErr("SslCertificatesServiceWarehouse", id), errs.NotFoundMsg, "")
			}
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}

		items, err := warehouseListItems(response)
		if err != nil {
			return nil, fmt.Errorf("listing warehouse %s: %w", id, err)
		}
		for _, item := range items {
			itemId, ok := item["WarehouseInstanceId"].(string)
			if !ok || itemId == "" {
				// A malformed item must not be read as "target absent": Read would
				// remove a still-existing warehouse from state.
				return nil, fmt.Errorf("listing warehouse %s: ListWarehouse returned an item with an unreadable WarehouseInstanceId: %T %v", id, item["WarehouseInstanceId"], item["WarehouseInstanceId"])
			}
			if itemId == id {
				return item, nil
			}
		}

		next, err := warehouseListNextToken(response)
		if err != nil {
			return nil, fmt.Errorf("listing warehouse %s: %w", id, err)
		}
		if next == "" {
			return nil, errs.WrapErrorf(errs.NotFoundErr("SslCertificatesServiceWarehouse", id), errs.NotFoundMsg, fmt.Sprint(response["RequestId"]))
		}
		nextToken = next
	}
	return nil, fmt.Errorf("listing warehouse %s: ListWarehouse returned more than %d pages without the target; the account may hold too many warehouses for this read", id, warehouseListMaxPages)
}

// warehouseListMatchesByNameContext walks ListWarehouse pages and returns every
// item whose WarehouseName equals name. It is used only to point at existing
// candidates for an intentional import when a CreateWarehouse response cannot
// prove which warehouse it created; it never adopts a warehouse into state.
func (s *SslCertificatesServiceServiceV2) ListWarehouseMatchesByNameContext(ctx context.Context, name string) ([]map[string]interface{}, error) {
	if name == "" {
		return nil, fmt.Errorf("warehouse name is empty")
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return nil, fmt.Errorf("listing warehouses by name %s requires a context deadline", name)
	}
	action := "ListWarehouse"
	baseRequest := map[string]interface{}{
		"MaxResults": warehouseListPageSize,
	}
	var matches []map[string]interface{}
	nextToken := ""
	for page := 0; page < warehouseListMaxPages; page++ {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("listing warehouses by name %s: no time left in the operation budget", name)
		}
		request := make(map[string]interface{}, len(baseRequest)+1)
		for k, v := range baseRequest {
			request[k] = v
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := helper.RetryWithPolicy(ctx, remaining, warehouseReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RpcPostWithContext(ctx, warehouseProduct, warehouseAPIVersion, action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			if isWarehouseNotFoundError(err) {
				return matches, nil
			}
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, name, action, errs.AlibabaCloudSdkGoERROR)
		}
		items, err := warehouseListItems(response)
		if err != nil {
			return nil, fmt.Errorf("listing warehouses by name %s: %w", name, err)
		}
		for _, item := range items {
			if itemName, _ := item["WarehouseName"].(string); itemName == name {
				matches = append(matches, item)
			}
		}
		next, err := warehouseListNextToken(response)
		if err != nil {
			return nil, fmt.Errorf("listing warehouses by name %s: %w", name, err)
		}
		if next == "" {
			return matches, nil
		}
		nextToken = next
	}
	return nil, fmt.Errorf("listing warehouses by name %s returned more than %d pages", name, warehouseListMaxPages)
}

// warehouseListItems reads the Data array of a ListWarehouse response. A valid
// empty array is an empty page. A missing or JSON-null Data field is only
// accepted as an empty page when the response explicitly proves an empty result
// with TotalCount=0; otherwise it is contract drift, because a terminal page
// without Data does not prove the target warehouse is absent.
func warehouseListItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	rawValue := response["Data"]
	if rawValue == nil {
		empty, err := warehouseListEmptyPageProven(response)
		if err != nil {
			return nil, err
		}
		if !empty {
			return nil, fmt.Errorf("ListWarehouse returned no Data array with TotalCount=%v; refusing to read it as an empty result", response["TotalCount"])
		}
		return nil, nil
	}
	raw, ok := rawValue.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ListWarehouse returned Data as %T, want an array", rawValue)
	}
	items := make([]map[string]interface{}, 0, len(raw))
	for i, item := range raw {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("ListWarehouse returned Data[%d] as %T, want an object", i, item)
		}
		items = append(items, object)
	}
	return items, nil
}

// warehouseListEmptyPageProven reports whether a response without a Data array
// proves an empty result through TotalCount=0. Only an explicit non-negative
// integer TotalCount is accepted; a missing or non-numeric TotalCount is
// contract drift.
func warehouseListEmptyPageProven(response map[string]interface{}) (bool, error) {
	total, ok := response["TotalCount"]
	if !ok || total == nil {
		return false, fmt.Errorf("ListWarehouse omitted both Data and TotalCount")
	}
	switch v := total.(type) {
	case float64:
		if v != math.Trunc(v) || v < 0 {
			return false, fmt.Errorf("ListWarehouse returned TotalCount as %v, want a non-negative integer", v)
		}
		return v == 0, nil
	case int:
		if v < 0 {
			return false, fmt.Errorf("ListWarehouse returned TotalCount as %d, want a non-negative integer", v)
		}
		return v == 0, nil
	case int64:
		if v < 0 {
			return false, fmt.Errorf("ListWarehouse returned TotalCount as %d, want a non-negative integer", v)
		}
		return v == 0, nil
	default:
		return false, fmt.Errorf("ListWarehouse returned TotalCount as %T, want an integer", total)
	}
}

// warehouseListNextToken reads the NextToken of a ListWarehouse response. An
// empty token ends the walk; a non-string value is contract drift.
func warehouseListNextToken(response map[string]interface{}) (string, error) {
	switch v := response["NextToken"].(type) {
	case nil:
		return "", nil
	case string:
		return v, nil
	default:
		return "", fmt.Errorf("ListWarehouse returned NextToken as %T, want a string", response["NextToken"])
	}
}
