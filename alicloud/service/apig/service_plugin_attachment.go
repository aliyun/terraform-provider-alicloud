package apig

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	pluginAttachmentProduct    = "APIG"
	pluginAttachmentAPIVersion = "2024-03-27"
	pluginAttachmentPath       = "/v1/plugin-attachments"
)

// DescribeApigPluginAttachment reads one plugin attachment by its ID. The
// plugin attachment API answers GetPluginAttachment on the item path; a
// missing attachment is reported as a NotFound error so callers can drop it
// from the state.
func (s *Service) DescribeApigPluginAttachment(ctx context.Context, id string) (map[string]interface{}, error) {
	if !validPluginAttachmentID(id) {
		return nil, fmt.Errorf("invalid plugin attachment identity")
	}
	budget, err := pluginAttachmentCallBudget(ctx, time.Minute)
	if err != nil {
		return nil, err
	}
	action := fmt.Sprintf("%s/%s", pluginAttachmentPath, id)
	response, err := helper.RetryWithPolicy(ctx, s.client.GetRetryTimeout(budget), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// RoaWithContext binds the HTTP exchange to the operation context so
		// lifecycle cancellation/deadline aborts the in-flight request instead
		// of leaving it running past the operation budget.
		return s.client.RoaWithContext(ctx, "GET", pluginAttachmentProduct, pluginAttachmentAPIVersion, action, nil, nil, nil)
	})
	logs.AddDebug(action, pluginAttachmentRedactLogMap(response), nil)
	if err != nil {
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, pluginAttachmentNotFoundCodes) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("PluginAttachment", id), errs.NotFoundMsg, err)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if pluginAttachmentResponseNotFound(response) {
		return nil, errs.WrapErrorf(errs.NotFoundErr("PluginAttachment", id), errs.NotFoundMsg, response)
	}
	data, ok := response["data"].(map[string]interface{})
	if !ok || len(data) == 0 {
		// An empty data object carries no attachment fields; the contract is
		// violated, and treating it as absence would drop a live attachment
		// from the state, so it fails loudly instead.
		return nil, errs.WrapErrorf(errs.Error("plugin attachment response data is empty"), errs.FailedGetAttributeMsg, id, "$.data", pluginAttachmentRedactLogMap(response))
	}
	if pluginAttachmentIDFromObject(data) != id {
		return nil, fmt.Errorf("GetPluginAttachment returned an unexpected attachment ID")
	}
	return data, nil
}

// ListApigPluginAttachments reads every plugin attachment matching the query
// filters, following the pageNumber/pageSize pagination of
// ListPluginAttachments until the reported total or the first short page. A
// page-count guard turns a server that ignores paging into an error instead of
// an unbounded loop.
func (s *Service) ListApigPluginAttachments(ctx context.Context, filters map[string]*string) ([]map[string]interface{}, error) {
	const (
		pageSize = 100
		maxPages = 1000
	)
	items := make([]map[string]interface{}, 0)
	for pageNumber := 1; pageNumber <= maxPages; pageNumber++ {
		budget, budgetErr := pluginAttachmentCallBudget(ctx, time.Minute)
		if budgetErr != nil {
			return nil, budgetErr
		}
		query := make(map[string]*string, len(filters)+2)
		for key, value := range filters {
			query[key] = value
		}
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber))
		query["pageSize"] = helper.StringPointer(strconv.Itoa(pageSize))

		response, err := helper.RetryWithPolicy(ctx, s.client.GetRetryTimeout(budget), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return s.client.RoaWithContext(ctx, "GET", pluginAttachmentProduct, pluginAttachmentAPIVersion, pluginAttachmentPath, query, nil, nil)
		})
		logs.AddDebug(pluginAttachmentPath, pluginAttachmentRedactLogMap(response), nil)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, pluginAttachmentPath, pluginAttachmentPath, errs.AlibabaCloudSdkGoERROR)
		}
		data, ok := response["data"].(map[string]interface{})
		if !ok {
			return nil, errs.WrapErrorf(errs.Error("plugin attachment list response data is not an object"), errs.FailedGetAttributeMsg, pluginAttachmentPath, "$.data", response)
		}
		pageItems, ok := data["items"].([]interface{})
		if !ok || len(pageItems) == 0 {
			break
		}
		for _, item := range pageItems {
			if object, ok := item.(map[string]interface{}); ok {
				items = append(items, object)
			}
		}
		totalSize := int(convert.Interface2Int32(data["totalSize"]))
		if totalSize > 0 {
			if len(items) >= totalSize {
				break
			}
			// A server-side page cap can return a short page while reporting a
			// larger totalSize; keep paging until the total is reached and only
			// rely on a short page when no total is reported.
			if pageNumber == maxPages {
				return nil, fmt.Errorf("listing plugin attachments reached the %d page guard before the result set was exhausted", maxPages)
			}
			continue
		}
		effectivePageSize := int(convert.Interface2Int32(data["pageSize"]))
		if effectivePageSize <= 0 {
			effectivePageSize = pageSize
		}
		if len(pageItems) < effectivePageSize {
			break
		}
		if pageNumber == maxPages {
			return nil, fmt.Errorf("listing plugin attachments reached the %d page guard before the result set was exhausted", maxPages)
		}
	}
	return items, nil
}

var pluginAttachmentNotFoundCodes = []string{
	"NotFound.PluginAttachmentNotFound",
	"DatabaseError.RecordNotFound",
}

// pluginAttachmentResponseNotFound recognizes a 200 response whose code marks
// a missing attachment, which the ROA client surfaces as a successful call.
// The code list is matched exactly: a substring match could classify an
// unrelated error as a missing attachment and drop it from the state.
func pluginAttachmentResponseNotFound(response map[string]interface{}) bool {
	code, _ := response["code"].(string)
	if code == "" || code == "Ok" {
		return false
	}
	return helper.InArray(code, pluginAttachmentNotFoundCodes)
}

// pluginAttachmentResourceInfos reads the target IDs, their names and the
// attachment resource type from a plugin attachment object. Names stay
// index-aligned with IDs so they can be zipped safely.
func pluginAttachmentResourceInfos(object map[string]interface{}) ([]string, []string, string) {
	ids := make([]string, 0)
	names := make([]string, 0)
	resourceType := ""
	if resourceInfos, ok := object["resourceInfos"].([]interface{}); ok {
		for _, raw := range resourceInfos {
			info, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			id, _ := info["resourceId"].(string)
			if id == "" {
				continue
			}
			name, _ := info["resourceName"].(string)
			ids = append(ids, id)
			names = append(names, name)
			if resourceType == "" {
				resourceType, _ = info["resourceType"].(string)
			}
		}
	}
	if resourceType == "" {
		resourceType, _ = object["attachResourceType"].(string)
	}
	return ids, names, resourceType
}

// pluginAttachmentRedactConfig masks plugin configuration in debug logs so
// secret plugin configuration is not written to log files.
func pluginAttachmentRedactConfig(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			if key == "pluginConfig" {
				if s, ok := item.(string); !ok || s != "" {
					result[key] = "[REDACTED]"
					continue
				}
			}
			result[key] = pluginAttachmentRedactConfig(item)
		}
		return result
	case []interface{}:
		result := make([]interface{}, len(typed))
		for i, item := range typed {
			result[i] = pluginAttachmentRedactConfig(item)
		}
		return result
	default:
		return value
	}
}

func pluginAttachmentRedactLogMap(value map[string]interface{}) map[string]interface{} {
	if value == nil {
		return nil
	}
	redacted, _ := pluginAttachmentRedactConfig(value).(map[string]interface{})
	return redacted
}

// pluginAttachmentCallBudget bounds one API call by the remaining operation
// deadline so read retries never outlive the lifecycle budget that owns them.
func pluginAttachmentCallBudget(ctx context.Context, defaultTimeout time.Duration) (time.Duration, error) {
	timeout := defaultTimeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < timeout {
			timeout = remaining
		}
	}
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		return 0, context.DeadlineExceeded
	}
	return timeout, nil
}

// An attachment ID must be a single, non-empty path segment.
func validPluginAttachmentID(id string) bool {
	return id != "" && id != "." && id != ".." && url.PathEscape(id) == id
}
