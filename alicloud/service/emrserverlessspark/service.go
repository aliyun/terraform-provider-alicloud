package emrserverlessspark

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	EmrServerlessSparkProduct = "emr-serverless-spark"
	EmrServerlessSparkVersion = "2023-08-08"
	// WorkspaceResourceType is the resourceType value the tag APIs of this
	// product accept for a workspace.
	WorkspaceResourceType = "workspace"
)

// Service wraps the emr-serverless-spark ROA API calls used by the resources
// and data sources of this package.
type Service struct {
	client *connectivity.AliyunClient
}

// NewService is the exported constructor: the client field stays unexported,
// so callers outside the package (including the external acceptance tests)
// build values with it.
func NewService(client *connectivity.AliyunClient) *Service {
	return &Service{client: client}
}

// DescribeWorkspace <<< Encapsulated get interface for emr-serverless-spark Workspace.

// workspaceAbsenceCodes holds the business error codes that verifiably mean
// the workspace itself is the missing object. InvalidWorkspaceId is the only
// observed shape: GetWorkspace and DeleteWorkspace answer a call for an
// already-deleted workspace with HTTP 200, this code, and a message saying
// the workspace does not exist. The code is the discriminator a message
// cannot be, because a message that mentions the workspace still does not
// say which object is gone: "The RAM role for workspace does not exist."
// names the workspace too, while its code points at a dependency.
var workspaceAbsenceCodes = map[string]struct{}{
	"invalidworkspaceid": {},
}

// workspaceAbsenceError reports whether a raw API error means the workspace
// does not exist any more. The product publishes no error-code table for
// GetWorkspace, so besides the HTTP 404 and NotFound shapes that
// errs.NotFoundError already covers, a business error counts as absence only
// when its code is one of the verified codes above and its message agrees
// that the workspace is the missing object. Every other business error - a
// missing dependency whose message also mentions the workspace, a permission
// failure, an unknown code or an unknown wording - stays a plain error, so
// Read keeps the state and the diagnostics and Delete fails instead of
// silently forgetting a workspace that is still alive.
func workspaceAbsenceError(err error) bool {
	if errs.NotFoundError(err) {
		return true
	}
	if e, ok := err.(*tea.SDKError); ok {
		code := strings.ToLower(tea.StringValue(e.Code))
		if _, ok := workspaceAbsenceCodes[code]; !ok {
			return false
		}
		message := strings.ToLower(tea.StringValue(e.Message))
		return strings.Contains(message, "workspace") && (strings.Contains(message, "not found") || strings.Contains(message, "not exist"))
	}
	return false
}

func (s *Service) DescribeWorkspace(ctx context.Context, id string) (object map[string]interface{}, err error) {
	client := s.client
	action := fmt.Sprintf("/api/v1/workspaces/%s", id)
	request := map[string]*string{
		"regionId": helper.StringPointer(client.RegionId),
	}
	// RetryWithPolicy owns the retry decisions, so the SDK auto-retry stays
	// off (RoaGetNoRetry) and the read policy bounds throttling/transient/5xx.
	// SignatureNonceUsed is a gateway-side replay rejection observed during
	// status polling (requestId 01A23BF2-8079-33B6-AC73-F91EDFF6A8A1): it
	// arrives as a plain 400, and a retry signs a fresh request, so it counts
	// as custom-retryable instead of failing the wait with a stale nonce.
	var response map[string]interface{}
	response, err = helper.RetryWithPolicy(ctx, 1*time.Minute, helper.DefaultReadPolicy().WithExtraCodes("SignatureNonceUsed"), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry(EmrServerlessSparkProduct, EmrServerlessSparkVersion, action, request, nil, nil)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		// GetWorkspace reports an absent workspace either as HTTP 404 or as
		// the verified InvalidWorkspaceId business error; both must be
		// classified as NotFound so Read removes the resource from state.
		if workspaceAbsenceError(err) {
			return object, errs.WrapErrorf(err, errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.workspace", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.workspace", response)
	}

	workspace, ok := v.(map[string]interface{})
	if !ok || len(workspace) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Workspace", id), errs.NotFoundMsg, response)
	}

	// A TERMINATED workspace cannot be recovered, so treat it as deleted the
	// same way the delete flow's asynchronous detection does.
	if fmt.Sprint(workspace["workspaceStatus"]) == "TERMINATED" {
		return object, errs.WrapErrorf(errs.NotFoundErr("Workspace", id), errs.NotFoundMsg, response)
	}

	return workspace, nil
}

func (s *Service) WorkspaceStateRefreshFunc(ctx context.Context, id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeWorkspace(ctx, id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		currentStatus := fmt.Sprint(v)
		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeWorkspace >>> Encapsulated.

// ListWorkspacePage <<< Encapsulated list interface for emr-serverless-spark Workspace.

// ListWorkspacePage reads one page of ListWorkspaces and returns the page
// items, the nextToken for the following request and the authoritative
// totalCount the response reports for the current filters. An empty
// nextToken means the last page, and dataOk is false when the response
// carries no workspaces array.
func (s *Service) ListWorkspacePage(ctx context.Context, query map[string]*string) (items []map[string]interface{}, nextToken string, totalCount int64, dataOk bool, err error) {
	client := s.client
	action := "/api/v1/workspaces"
	request := make(map[string]*string, len(query)+1)
	for k, v := range query {
		request[k] = v
	}
	request["regionId"] = helper.StringPointer(client.RegionId)
	if _, ok := request["maxResults"]; !ok {
		request["maxResults"] = helper.StringPointer(fmt.Sprint(helper.PageSizeMedium))
	}

	// RetryWithPolicy owns the retry decisions, so the SDK auto-retry stays
	// off (RoaGetNoRetry) and the read policy bounds throttling/transient/5xx.
	// SignatureNonceUsed joins the custom-retryable codes for the same
	// gateway-side replay reason as DescribeWorkspace.
	var response map[string]interface{}
	response, err = helper.RetryWithPolicy(ctx, 1*time.Minute, helper.DefaultReadPolicy().WithExtraCodes("SignatureNonceUsed"), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry(EmrServerlessSparkProduct, EmrServerlessSparkVersion, action, request, nil, nil)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return items, "", 0, false, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, workspacesTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}

	items = make([]map[string]interface{}, 0)
	if v, ok := response["workspaces"].([]interface{}); ok {
		dataOk = true
		for _, raw := range v {
			if item, ok := raw.(map[string]interface{}); ok {
				items = append(items, item)
			}
		}
	}
	if v, ok := response["nextToken"].(string); ok {
		nextToken = v
	}
	totalCount, terr := listWorkspacesTotal(response)
	if terr != nil {
		return items, "", 0, dataOk, terr
	}
	return items, nextToken, totalCount, dataOk, nil
}

// listWorkspacesTotal reads the authoritative totalCount the documented
// ListWorkspaces response of /api/v1/workspaces always carries for the
// current filters, so the collected items can be reconciled against it and a
// successful return can never be silently incomplete.
func listWorkspacesTotal(response map[string]interface{}) (int64, error) {
	v, ok := response["totalCount"]
	if !ok {
		return 0, fmt.Errorf("the ListWorkspaces response carries no totalCount")
	}
	switch t := v.(type) {
	case json.Number:
		if n, e := t.Int64(); e == nil && n >= 0 {
			return n, nil
		}
	case float64:
		if t >= 0 && t == math.Trunc(t) {
			return int64(t), nil
		}
	case string:
		if n, e := strconv.ParseInt(t, 10, 64); e == nil && n >= 0 {
			return n, nil
		}
	case int:
		if t >= 0 {
			return int64(t), nil
		}
	case int64:
		if t >= 0 {
			return t, nil
		}
	}
	return 0, fmt.Errorf("the ListWorkspaces totalCount %v is not a valid count", v)
}

// ListWorkspaces walks every page with the nextToken protocol and returns all
// matching workspaces. Every page is reconciled against the totalCount the
// response reports: a page without a workspaces array while a remainder is
// still expected, an empty nextToken that leaves a remainder, and the page
// cap reached with a remainder left all return a locatable error instead of
// an incomplete listing.
func (s *Service) ListWorkspaces(ctx context.Context, query map[string]*string) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	nextToken := ""
	for i := 0; i < listWorkspacesMaxPages; i++ {
		request := query
		if nextToken != "" {
			request = make(map[string]*string, len(query)+1)
			for k, v := range query {
				request[k] = v
			}
			request["nextToken"] = helper.StringPointer(nextToken)
		}
		page, token, total, dataOk, err := s.ListWorkspacePage(ctx, request)
		if err != nil {
			return nil, err
		}
		if !dataOk && int64(len(items)) < total {
			return nil, fmt.Errorf("%s page %d carries no workspaces array while %d of %d workspaces are collected", "/api/v1/workspaces", i+1, len(items), total)
		}
		items = append(items, page...)
		if int64(len(items)) >= total {
			return items, nil
		}
		if token == "" {
			return nil, fmt.Errorf("%s ended at page %d with only %d of %d workspaces collected, so the listing would be incomplete", "/api/v1/workspaces", i+1, len(items), total)
		}
		nextToken = token
	}
	return nil, fmt.Errorf("%s kept returning nextToken for %d consecutive requests, so pagination did not terminate; the result was not returned because it would be incomplete", "/api/v1/workspaces", listWorkspacesMaxPages)
}

// ListWorkspacePage >>> Encapsulated.

// TagWorkspace <<< Encapsulated tag function for emr-serverless-spark Workspace.
// The tag APIs are not listed in the public catalog; the paths and payload
// follow the product's /api/v1 tag family contract that the CloudSpec model
// binds for TagResources/UntagResources.
func (s *Service) TagWorkspace(ctx context.Context, id string, tagsMap map[string]interface{}) error {
	client := s.client
	action := "/api/v1/tags"
	tagList := make([]interface{}, 0, len(tagsMap))
	for key, value := range tagsMap {
		tagList = append(tagList, map[string]interface{}{
			"key":   key,
			"value": fmt.Sprint(value),
		})
	}
	request := map[string]interface{}{
		"resourceType": WorkspaceResourceType,
		"regionId":     client.RegionId,
		"resourceId":   []interface{}{id},
		"tag":          tagList,
	}

	// Tagging overwrites the stored value, so retrying the same payload is
	// idempotent: the write policy applies with SDK auto-retry disabled. The
	// closure checks ctx.Err() first: a pre-cancelled context must not send
	// the tag write at all, and context.Canceled is non-retryable, so the
	// backoff stops instead of issuing another request.
	response, err := helper.RetryWithPolicy(ctx, 2*time.Minute, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaPost(EmrServerlessSparkProduct, EmrServerlessSparkVersion, action, nil, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func (s *Service) UntagWorkspace(ctx context.Context, id string, tagKeys []string) error {
	client := s.client
	action := "/api/v1/tags"
	request := map[string]*string{
		"resourceType": helper.StringPointer(WorkspaceResourceType),
		"regionId":     helper.StringPointer(client.RegionId),
		"resourceId":   helper.StringPointer(convert.ConvertListToJsonString(convert.ExpandSingletonToList(id))),
	}
	if len(tagKeys) > 0 {
		request["tagKey"] = helper.StringPointer(convert.ConvertListToJsonString(convert.ConvertListStringToListInterface(tagKeys)))
	}

	// A pre-cancelled context must not send the untag write at all, or the
	// retry backoff would keep running after the apply is already gone.
	if err := ctx.Err(); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	// Untagging keys that are already gone succeeds, so the delete call is
	// safe to retry under the write policy with SDK auto-retry disabled.
	response, err := helper.RetryWithPolicy(ctx, 2*time.Minute, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RoaDelete(EmrServerlessSparkProduct, EmrServerlessSparkVersion, action, request, nil, nil, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// TagWorkspace >>> Encapsulated.

// DeleteWorkspace submits the delete call; the asynchronous TERMINATED wait
// is driven by the resource layer via WorkspaceStateRefreshFunc.
func (s *Service) DeleteWorkspace(ctx context.Context, id string) error {
	client := s.client
	action := fmt.Sprintf("/api/v1/workspaces/%s", id)
	request := map[string]*string{
		"regionId": helper.StringPointer(client.RegionId),
	}

	// A pre-cancelled context must not send the delete at all, or the retry
	// backoff would keep running after the apply is already gone.
	if err := ctx.Err(); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	// A retried delete of an already-deleted workspace surfaces as NotFound,
	// which the resource layer treats as success, so the write policy applies.
	response, err := helper.RetryWithPolicy(ctx, 2*time.Minute, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RoaDelete(EmrServerlessSparkProduct, EmrServerlessSparkVersion, action, request, nil, nil, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		// Deleting an already-deleted workspace surfaces as 404 or the
		// verified InvalidWorkspaceId business error; classify it as NotFound
		// so the resource layer can treat the delete as idempotent success.
		if workspaceAbsenceError(err) {
			return errs.WrapErrorf(err, errs.NotFoundMsg, response)
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
