package sls

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	logSavedSearchAction     = "/savedsearches"
	logSavedSearchesPageSize = 500
	// logSavedSearchesMaxPages bounds the offset scan so a server that keeps
	// returning full pages without a usable total cannot loop forever; the
	// bound fails explicitly instead of silently truncating.
	logSavedSearchesMaxPages = 100
)

// logSavedSearchNameAction escapes the saved search name as one path segment.
func logSavedSearchNameAction(name string) string {
	return logSavedSearchAction + "/" + url.PathEscape(name)
}

// CreateLogSavedSearch creates a saved search. The API has no idempotency
// token, so retries are limited to throttling by NonIdempotentWritePolicy.
func (s *Service) CreateLogSavedSearch(ctx context.Context, project string, body map[string]interface{}, retryTimeout time.Duration) (response map[string]interface{}, err error) {
	if err = ctx.Err(); err != nil {
		return response, err
	}
	client := s.client
	hostMap := make(map[string]*string)
	hostMap["project"] = helper.StringPointer(project)
	action := logSavedSearchAction

	response, err = helper.RetryWithPolicy(ctx, retryTimeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.Do("Sls", helper.RoaParam("POST", "2020-12-30", "CreateSavedSearch", action), make(map[string]*string), body, nil, hostMap, false)
	})
	logs.AddDebug(action, response, body)
	return response, err
}

// DescribeLogSavedSearch reads one saved search. id is `project:name`.
func (s *Service) DescribeLogSavedSearch(ctx context.Context, id string, retryTimeout time.Duration) (object map[string]interface{}, err error) {
	client := s.client
	parts, err := logSavedSearchParseID(id)
	if err != nil {
		return object, err
	}
	project, name := parts[0], parts[1]
	hostMap := make(map[string]*string)
	hostMap["project"] = helper.StringPointer(project)
	action := logSavedSearchNameAction(name)

	response, err := helper.RetryWithPolicy(ctx, retryTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.Do("Sls", helper.RoaParam("GET", "2020-12-30", "GetSavedSearch", action), make(map[string]*string), nil, nil, hostMap, false)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if IsLogSavedSearchNotFoundError(err) {
			return object, errs.WrapErrorf(errs.NotFoundErr("LogSavedSearch", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// UpdateLogSavedSearch replaces the saved search configuration. id is
// `project:name`; the API keeps the name immutable through the path.
func (s *Service) UpdateLogSavedSearch(ctx context.Context, id string, body map[string]interface{}, retryTimeout time.Duration) (response map[string]interface{}, err error) {
	if err = ctx.Err(); err != nil {
		return response, err
	}
	client := s.client
	parts, err := logSavedSearchParseID(id)
	if err != nil {
		return response, err
	}
	project, name := parts[0], parts[1]
	hostMap := make(map[string]*string)
	hostMap["project"] = helper.StringPointer(project)
	action := logSavedSearchNameAction(name)

	response, err = helper.RetryWithPolicy(ctx, retryTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.Do("Sls", helper.RoaParam("PUT", "2020-12-30", "UpdateSavedSearch", action), make(map[string]*string), body, nil, hostMap, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// DeleteLogSavedSearch deletes a saved search. id is `project:name`.
func (s *Service) DeleteLogSavedSearch(ctx context.Context, id string, retryTimeout time.Duration) (response map[string]interface{}, err error) {
	if err = ctx.Err(); err != nil {
		return response, err
	}
	client := s.client
	parts, err := logSavedSearchParseID(id)
	if err != nil {
		return response, err
	}
	project, name := parts[0], parts[1]
	hostMap := make(map[string]*string)
	hostMap["project"] = helper.StringPointer(project)
	action := logSavedSearchNameAction(name)

	response, err = helper.RetryWithPolicy(ctx, retryTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.Do("Sls", helper.RoaParam("DELETE", "2020-12-30", "DeleteSavedSearch", action), make(map[string]*string), nil, nil, hostMap, false)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if IsLogSavedSearchNotFoundError(err) {
			return response, errs.WrapErrorf(errs.NotFoundErr("LogSavedSearch", id), errs.NotFoundMsg, response)
		}
		return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// ListLogSavedSearches returns all saved searches of the project, following
// the offset/size pagination (page size capped at 500 by the API).
func (s *Service) ListLogSavedSearches(ctx context.Context, project string, retryTimeout time.Duration) ([]interface{}, error) {
	client := s.client
	hostMap := make(map[string]*string)
	hostMap["project"] = helper.StringPointer(project)
	action := logSavedSearchAction

	return listLogSavedSearchesPages(project, func(offset int) ([]interface{}, int, error) {
		query := make(map[string]*string)
		query["offset"] = helper.StringPointer(strconv.Itoa(offset))
		query["size"] = helper.StringPointer(strconv.Itoa(logSavedSearchesPageSize))

		response, err := helper.RetryWithPolicy(ctx, retryTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.Do("Sls", helper.RoaParam("GET", "2020-12-30", "ListSavedSearch", action), query, nil, nil, hostMap, false)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			return nil, 0, errs.WrapErrorf(err, errs.DefaultErrorMsg, project, action, errs.AlibabaCloudSdkGoERROR)
		}

		items := make([]interface{}, 0)
		if v, ok := response["savedsearchItems"].([]interface{}); ok {
			items = v
		}
		return items, savedSearchTotalValue(response["total"]), nil
	})
}

// listLogSavedSearchesPages drives the offset pagination. fetch returns the
// items and the API-reported total matched count of one page; a total of 0
// means the response did not carry a usable total.
func listLogSavedSearchesPages(project string, fetch func(offset int) ([]interface{}, int, error)) ([]interface{}, error) {
	objects := make([]interface{}, 0)
	offset := 0
	seen := 0
	for page := 0; ; page++ {
		if page >= logSavedSearchesMaxPages {
			return objects, errs.WrapErrorf(fmt.Errorf("listing saved searches of project %s did not complete within %d pages (offset %d, collected %d)", project, logSavedSearchesMaxPages, offset, seen), "listing LogSavedSearch of project %s", project)
		}
		items, total, err := fetch(offset)
		if err != nil {
			return objects, err
		}
		objects = append(objects, items...)
		seen += len(items)
		if savedSearchPageDone(len(items), logSavedSearchesPageSize, seen, total) {
			return objects, nil
		}
		offset += len(items)
	}
}

// savedSearchPageDone reports whether the current page ends the list. The
// API-reported total, when available, is authoritative; otherwise an empty
// page or a short page ends the list. count is only the current page size and
// must not be treated as the total.
func savedSearchPageDone(itemCount, pageSize, seen, total int) bool {
	if itemCount == 0 {
		return true
	}
	if total > 0 {
		return seen >= total
	}
	return itemCount < pageSize
}

// savedSearchTotalValue reads the total field of a list response. The ROA
// client decodes JSON numbers as json.Number, so both json.Number and float64
// are accepted; 0 means the field is absent or not numeric.
func savedSearchTotalValue(v interface{}) int {
	switch n := v.(type) {
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return int(i)
		}
	case float64:
		return int(n)
	}
	return 0
}

// logSavedSearchParseID splits `project:name` into its two parts.
func logSavedSearchParseID(id string) ([]string, error) {
	parts := strings.SplitN(id, COLON_SEPARATED, 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, errs.WrapErrorf(fmt.Errorf("expected ID in the form `project:name`, got %q", id), "parsing the ID of LogSavedSearch %s", id)
	}
	return parts, nil
}

// IsLogSavedSearchNotFoundError reports whether err proves the saved search
// no longer exists. Besides the SavedSearchNotExist absence code,
// GetSavedSearch reports ProjectNotExist once the parent project is deleted,
// which also proves the saved search is gone. Other 404 codes (for example
// Forbidden or gateway errors), NotFound text and untyped errors are rejected.
func IsLogSavedSearchNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	switch e := err.(type) {
	case *errs.ComplexError:
		if e.Err != nil && strings.HasPrefix(e.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return IsLogSavedSearchNotFoundError(e.Cause)
	case *tea.SDKError:
		switch tea.StringValue(e.Code) {
		case "SavedSearchNotExist", "ProjectNotExist":
			return true
		}
		return false
	default:
		return false
	}
}
