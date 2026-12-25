package paistudio

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// resourceGroupActionPath escapes the resource group id as a single path
// segment. Import accepts any string, so an id containing "/" or "?" must not
// change the routed path.
func resourceGroupActionPath(id string) string {
	return resourceGroupPath + "/" + url.PathEscape(id)
}

// validateResourceGroupID rejects an empty or whitespace-only id before any
// request is built: ResourceGroupID is a required path segment, so an empty id
// would otherwise address the collection path and the result would depend on
// server-side routing.
func validateResourceGroupID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("resource group id must not be empty")
	}
	return nil
}

// CreateResourceGroup calls POST /api/v1/resources. Create carries no client
// token, so only pre-execution throttling rejections are retried; the caller
// must not replay an ambiguous POST because that could create a second group.
func (s *Service) CreateResourceGroup(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	action := resourceGroupPath
	if err := ctx.Err(); err != nil {
		return nil, &tfclient.RoaPreflightError{Err: err}
	}
	timeout := s.client.GetRetryTimeout(operationTimeout(ctx, resourceGroupCreateTimeout))
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaWithContext(ctx, http.MethodPost, paiStudioProduct, paiStudioVersion, action, nil, nil, body)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		if createOutcomeUncertain(err) {
			return nil, errs.WrapErrorf(
				fmt.Errorf("CreateResourceGroup result is uncertain after a single request; the resource group may still have been created. Check the PAI console and import the confirmed resource group before retrying: %w", err),
				errs.DefaultErrorMsg, "resource group", action, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "resource group", action, errs.AlibabaCloudSdkGoERROR)
	}
	if stringValue(response, "ResourceGroupID", "ResourceGroupId", "resourceGroupID", "resourceGroupId") == "" {
		return nil, errs.WrapErrorf(
			fmt.Errorf("CreateResourceGroup result is uncertain: the API returned a success response without a resource group id, so the resource group may still have been created. Check the PAI console and import the confirmed resource group before retrying: %v", response),
			errs.DefaultErrorMsg, "resource group", action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// DescribeResourceGroup calls GET /api/v1/resources/{ResourceGroupID}. A
// missing resource group is converted into errs.NotFoundError so Read removes
// the resource from state. GetResourceGroup declares BadRequest as its
// not-found error code; the parallel PAI not-found codes are accepted too.
func (s *Service) DescribeResourceGroup(ctx context.Context, id string) (map[string]interface{}, error) {
	action := resourceGroupActionPath(id)
	if err := validateResourceGroupID(id); err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	timeout := s.client.GetRetryTimeout(operationTimeout(ctx, resourceGroupReadTimeout))
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaWithContext(ctx, http.MethodGet, paiStudioProduct, paiStudioVersion, action, nil, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if isResourceGroupMissing(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("ResourceGroup", id), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if response == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("GetResourceGroup returned an empty response"), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// UpdateResourceGroup calls PUT /api/v1/resources/{ResourceGroupID}. The
// operation replaces the supplied fields and is idempotent, so transient
// rejections are retried under the shared write policy. UpdateResourceGroup has
// no declared not-found condition, so a generic 400 is surfaced as the real
// validation error instead of being classified as a missing resource group.
func (s *Service) UpdateResourceGroup(ctx context.Context, id string, body map[string]interface{}) (map[string]interface{}, error) {
	action := resourceGroupActionPath(id)
	if err := validateResourceGroupID(id); err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	timeout := s.client.GetRetryTimeout(operationTimeout(ctx, resourceGroupUpdateTimeout))
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaWithContext(ctx, http.MethodPut, paiStudioProduct, paiStudioVersion, action, nil, nil, body)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		// UpdateResourceGroup declares no not-found condition, so every API
		// error is surfaced as the real rejection instead of being mapped to a
		// missing resource group.
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// errResourceGroupDeletePending marks a poll observation that must keep waiting.
var errResourceGroupDeletePending = stderrors.New("resource group delete still in progress")

// DeleteResourceGroup calls DELETE /api/v1/resources/{ResourceGroupID} and then
// waits until GetResourceGroup reports the resource group is gone. The delete is
// asynchronous, so a successful DELETE alone does not prove cleanup. The whole
// operation runs on the caller's single budget.
func (s *Service) DeleteResourceGroup(ctx context.Context, id string) error {
	action := resourceGroupActionPath(id)
	if err := validateResourceGroupID(id); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	timeout := s.client.GetRetryTimeout(operationTimeout(ctx, resourceGroupDeleteTimeout))
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaWithContext(ctx, http.MethodDelete, paiStudioProduct, paiStudioVersion, action, nil, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if !isResourceGroupMissing(err) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		// DeleteResourceGroup declares HTTP 400 as its not-found condition. A
		// 400 can also come from a rejected request, so confirm the resource
		// group is actually gone and surface the original error otherwise.
		if _, probeErr := s.DescribeResourceGroup(ctx, id); probeErr == nil {
			return errs.WrapErrorf(
				fmt.Errorf("DeleteResourceGroup reported the resource group as missing but GetResourceGroup still returns it: %w", err),
				errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		} else if !errs.IsProviderNotFound(probeErr) {
			return errs.WrapErrorf(probeErr, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		return nil
	}

	pollPolicy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return stderrors.Is(err, errResourceGroupDeletePending)
	})
	return helper.Retry(ctx, s.client.GetRetryTimeout(operationTimeout(ctx, resourceGroupDeleteTimeout)), pollPolicy, func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, pollErr := s.DescribeResourceGroup(ctx, id)
		if pollErr != nil {
			if errs.IsProviderNotFound(pollErr) {
				return nil
			}
			return pollErr
		}
		return errResourceGroupDeletePending
	})
}

// TagResourceGroup calls POST /api/v1/tags to create or update tags on the
// resource group. Setting an existing key overwrites its value, so the call is
// idempotent.
func (s *Service) TagResourceGroup(ctx context.Context, id, regionID string, tags map[string]string) error {
	if len(tags) == 0 {
		return nil
	}
	action := resourceGroupTagPath
	if err := validateResourceGroupID(id); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	keys := make([]string, 0, len(tags))
	for key := range tags {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	tagList := make([]map[string]interface{}, 0, len(keys))
	for _, key := range keys {
		tagList = append(tagList, map[string]interface{}{
			"Key":   key,
			"Value": tags[key],
		})
	}
	body := map[string]interface{}{
		"ResourceType": resourceGroupTagResourceType,
		"RegionId":     regionID,
		"ResourceId":   []string{id},
		"Tag":          tagList,
	}
	timeout := s.client.GetRetryTimeout(operationTimeout(ctx, resourceGroupUpdateTimeout))
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaWithContext(ctx, http.MethodPost, paiStudioProduct, paiStudioVersion, action, nil, nil, body)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// UntagResourceGroup calls DELETE /api/v1/tags to remove tag keys from the
// resource group. The ResourceId and TagKey query parameters are JSON arrays
// (style=json), while RegionId and ResourceType are plain query values.
func (s *Service) UntagResourceGroup(ctx context.Context, id, regionID string, tagKeys []string) error {
	if len(tagKeys) == 0 {
		return nil
	}
	action := resourceGroupTagPath
	if err := validateResourceGroupID(id); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	sortedKeys := append([]string(nil), tagKeys...)
	sort.Strings(sortedKeys)
	resourceIDsJSON, err := json.Marshal([]string{id})
	if err != nil {
		return errs.WrapErrorf(fmt.Errorf("encoding ResourceId query: %w", err), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	tagKeysJSON, err := json.Marshal(sortedKeys)
	if err != nil {
		return errs.WrapErrorf(fmt.Errorf("encoding TagKey query: %w", err), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	query := map[string]*string{
		"RegionId":     helper.StringPointer(regionID),
		"ResourceType": helper.StringPointer(resourceGroupTagResourceType),
		"ResourceId":   helper.StringPointer(string(resourceIDsJSON)),
		"TagKey":       helper.StringPointer(string(tagKeysJSON)),
	}
	timeout := s.client.GetRetryTimeout(operationTimeout(ctx, resourceGroupUpdateTimeout))
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaWithContext(ctx, http.MethodDelete, paiStudioProduct, paiStudioVersion, action, query, nil, nil)
	})
	logs.AddDebug(action, response, query)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// createOutcomeUncertain reports whether a failed CreateResourceGroup call may
// still have committed server-side, so the caller must warn against a blind
// retry. Transport failures, unreadable success responses, timeouts, 5xx, 3xx
// responses that were not followed and unrecognised errors are uncertain;
// pre-execution configuration errors and definitive 4xx rejections are not.
func createOutcomeUncertain(err error) bool {
	if err == nil {
		return false
	}
	// A preflight failure happens before the target request is built, so the
	// create was never dispatched. Check it before the context branch: a
	// context cancellation during endpoint resolution or credential lookup is
	// also a preflight failure.
	var preflightErr *tfclient.RoaPreflightError
	if stderrors.As(err, &preflightErr) {
		return false
	}
	// The context-bound ROA transport reports an in-flight abort as the bare
	// context error wrapped in RoaRequestConfigError, so a context cause may
	// have aborted a request that already reached the service and stays
	// uncertain.
	if stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled) {
		return true
	}
	var configErr *tfclient.RoaRequestConfigError
	if stderrors.As(err, &configErr) {
		return false
	}
	var transportErr *tfclient.RoaTransportError
	if stderrors.As(err, &transportErr) {
		return true
	}
	var decodeErr *tfclient.RoaResponseDecodeError
	if stderrors.As(err, &decodeErr) {
		// An undecodable 4xx body is still a definitive rejection: the server
		// answered the request without accepting it. Only an undecodable 2xx,
		// 3xx or unknown status leaves the create result ambiguous.
		if decodeErr.StatusCode >= 400 && decodeErr.StatusCode < 500 {
			return false
		}
		return true
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		status := tea.IntValue(sdkErr.StatusCode)
		if status >= 300 && status < 400 {
			return true
		}
		return status == 0 || status >= 500
	}
	return true
}

// operationTimeout returns the remaining budget of the caller's operation
// context so every stage of a CRUD call shares one deadline instead of taking
// a fresh full timeout.
func operationTimeout(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 {
			return remaining
		}
		return time.Nanosecond
	}
	return fallback
}
