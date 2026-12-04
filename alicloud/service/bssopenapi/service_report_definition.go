package bssopenapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// The bill subscription APIs (CreateReportDefinition, ListReportDefinitions and
// DeleteReportDefinition) live on the 2023-09-30 version of BssOpenApi; the
// product's older 2017-12-14 version does not carry them.
const (
	bssReportDefinitionAPIVersion = "2023-09-30"
	bssReportDefinitionCallBudget = 5 * time.Minute
)

// bssReportDefinitionRpcPost sends one read-only report-definition request
// under the standard read retry policy: throttling and transient failures are
// retried inside the caller's budget, everything else fails on the first
// response. RetryWithPolicy owns every retry decision and the transport issues
// one attempt per call.
func bssReportDefinitionRpcPost(ctx context.Context, client *connectivity.AliyunClient, typeName, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return bssReportDefinitionRpcPostWithPolicy(ctx, client, typeName, action, request, helper.DefaultReadPolicy())
}

// bssReportDefinitionRpcPostOnce sends one write under the non-idempotent write
// policy. CreateReportDefinition and DeleteReportDefinition accept no
// idempotency token, so server 5xx and transport failures fail on the first
// response instead of being replayed, which could subscribe the account twice or
// delete an already removed task. Only pre-execution throttling rejections,
// which the service never acted on, are retried.
func bssReportDefinitionRpcPostOnce(ctx context.Context, client *connectivity.AliyunClient, typeName, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return bssReportDefinitionRpcPostWithPolicy(ctx, client, typeName, action, request, helper.NonIdempotentWritePolicy())
}

func bssReportDefinitionRpcPostWithPolicy(ctx context.Context, client *connectivity.AliyunClient, typeName, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%s was not sent: %v", action, ctxErr), errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	opCtx, cancel := context.WithTimeout(ctx, bssReportDefinitionCallBudget)
	defer cancel()
	call := func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "BssOpenApi", bssReportDefinitionAPIVersion, action, nil, request)
	}
	response, err := helper.RetryWithPolicy(opCtx, 0, policy, call)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

// describeBssOpenApiReportDefinitions lists every bill subscription visible to
// the calling account. ListReportDefinitions only accepts Nbid as a filter and
// returns all subscriptions of the account, so callers that address one
// subscription match ReportTaskId themselves.
func describeBssOpenApiReportDefinitions(ctx context.Context, client *connectivity.AliyunClient, typeName, nbid string) ([]map[string]interface{}, error) {
	request := make(map[string]interface{})
	if nbid != "" {
		request["Nbid"] = nbid
	}
	response, err := bssReportDefinitionRpcPost(ctx, client, typeName, "ListReportDefinitions", request)
	if err != nil {
		return nil, err
	}

	raw, ok := response["ReportDefinitions"]
	if !ok || raw == nil {
		return make([]map[string]interface{}, 0), nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s: the ReportDefinitions member of ListReportDefinitions is %T, not a list", typeName, raw)
	}
	objects := make([]map[string]interface{}, 0, len(items))
	for i, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s: ListReportDefinitions returned %T at ReportDefinitions[%d], not an object", typeName, item, i)
		}
		objects = append(objects, object)
	}
	return objects, nil
}

// findBssOpenApiReportDefinition returns the subscription whose ReportTaskId is
// reportTaskId, or nil when the account has no such subscription. Every listed
// entry must carry a usable ReportTaskId: an entry that cannot be identified
// would make a targeted lookup silently skip the target, so it is reported
// instead of being treated as absent.
func findBssOpenApiReportDefinition(ctx context.Context, client *connectivity.AliyunClient, typeName string, reportTaskId int64, nbid string) (map[string]interface{}, error) {
	objects, err := describeBssOpenApiReportDefinitions(ctx, client, typeName, nbid)
	if err != nil {
		return nil, err
	}
	for i, object := range objects {
		id, ok := bssReportDefinitionInt64(object["ReportTaskId"])
		if !ok {
			return nil, fmt.Errorf("%s: ListReportDefinitions returned an unusable ReportTaskId at ReportDefinitions[%d]: %v", typeName, i, object["ReportTaskId"])
		}
		if id == reportTaskId {
			return object, nil
		}
	}
	return nil, nil
}

// The reconcile window and poll interval are variables so unit tests can shrink
// them. Create reconciles an unconfirmed write for a bounded window; the service
// answers a duplicate create with TASK_EXIST, so an adopted subscription must be
// visible before the window ends.
var (
	bssReportDefinitionReconcileTimeout = 30 * time.Second
	bssReportDefinitionReconcilePoll    = 3 * time.Second
)

// bssReportDefinitionSdkError returns the SDK error behind the provider wrappers.
// CreateReportDefinition errors are wrapped by the retry helper
// (errs.ComplexError) that predates errors.Unwrap and carries its cause directly.
func bssReportDefinitionSdkError(err error) *tea.SDKError {
	for err != nil {
		if sdkErr, ok := err.(*tea.SDKError); ok {
			return sdkErr
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
		case errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return nil
		}
	}
	return nil
}

// bssReportDefinitionBusinessCode returns the business code of a decoded error,
// or an empty string when the response carried none.
func bssReportDefinitionBusinessCode(err error) string {
	sdkErr := bssReportDefinitionSdkError(err)
	if sdkErr == nil {
		return ""
	}
	return strings.TrimSpace(tea.StringValue(sdkErr.Code))
}

// bssReportDefinitionErrorMatches reports whether target appears in the wrapped
// error chain, including the provider's ComplexError layers.
func bssReportDefinitionErrorMatches(err, target error) bool {
	for err != nil {
		if errors.Is(err, target) {
			return true
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
		case errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return false
		}
	}
	return false
}

// bssReportDefinitionRefused reports whether the service proved that it did not
// apply the create: a decoded 4xx answer or an explicit rejection of the request.
// A 5xx answer, an unreadable response or a transport failure stays unknown and
// is reconciled against ListReportDefinitions instead.
func bssReportDefinitionRefused(err error) bool {
	if err == nil {
		return false
	}
	if bssReportDefinitionErrorMatches(err, connectivity.ErrRpcRejectedResponse) {
		return true
	}
	sdkErr := bssReportDefinitionSdkError(err)
	if sdkErr == nil {
		return false
	}
	status := tea.IntValue(sdkErr.StatusCode)
	if status >= 400 && status < 500 {
		return true
	}
	// A decoded error without an HTTP status still carries the service verdict.
	return status == 0 && strings.TrimSpace(tea.StringValue(sdkErr.Code)) != ""
}

// bssReportDefinitionUnconfirmedWrite reports whether a failed
// CreateReportDefinition call may still have been applied. The write carries no
// idempotency token, so a reconciled subscription is the only way to avoid an
// orphan that a later retry can no longer address.
func bssReportDefinitionUnconfirmedWrite(err error) bool {
	if err == nil {
		return false
	}
	// Anything that is not a decoded refusal, including an expired or cancelled
	// operation context, leaves the outcome unknown.
	return !bssReportDefinitionRefused(err)
}

// bssReportDefinitionMatchedCreate reports whether a listed subscription is the
// one a create with the given plan produced. The service allows one subscription
// per report type and marketplace, so the report type identifies it; the delivery
// channel and the bucket arguments narrow the match when the listing carries
// them.
func bssReportDefinitionMatchedCreate(object map[string]interface{}, plan *bssOpenApiReportDefinitionModel) bool {
	if object == nil || plan == nil {
		return false
	}
	reportType, ok := object["ReportType"].(string)
	if !ok || strings.TrimSpace(reportType) != strings.TrimSpace(plan.ReportType.ValueString()) {
		return false
	}
	if sourceType, ok := object["ReportSourceType"].(string); ok {
		planned := plan.ReportSourceType.ValueString()
		if planned != "" && strings.TrimSpace(sourceType) != "" && sourceType != planned {
			return false
		}
	}
	if object["OssBucketName"] != nil {
		bucket, _ := object["OssBucketName"].(string)
		planned := plan.OssBucketName.ValueString()
		if planned != "" && bucket != "" && bucket != planned {
			return false
		}
	}
	if object["OssBucketPath"] != nil {
		path, _ := object["OssBucketPath"].(string)
		planned := plan.OssBucketPath.ValueString()
		if planned != "" && path != "" && path != planned {
			return false
		}
	}
	return true
}

// findBssOpenApiReportDefinitionForCreate returns the listed subscription the
// plan describes, or nil when the listing has none.
func findBssOpenApiReportDefinitionForCreate(ctx context.Context, client *connectivity.AliyunClient, typeName string, plan *bssOpenApiReportDefinitionModel) (map[string]interface{}, error) {
	objects, err := describeBssOpenApiReportDefinitions(ctx, client, typeName, plan.Nbid.ValueString())
	if err != nil {
		return nil, err
	}
	for _, object := range objects {
		if bssReportDefinitionMatchedCreate(object, plan) {
			return object, nil
		}
	}
	return nil, nil
}

// bssReportDefinitionExistingReportTaskIds records the subscriptions present
// before a create is sent. Report definitions carry no client-chosen identity and
// CreateReportDefinition returns no idempotency token, so a subscription found
// after an unconfirmed call is only attributed to that call when its
// ReportTaskId was absent beforehand.
func bssReportDefinitionExistingReportTaskIds(ctx context.Context, client *connectivity.AliyunClient, typeName, nbid string) (map[int64]struct{}, error) {
	objects, err := describeBssOpenApiReportDefinitions(ctx, client, typeName, nbid)
	if err != nil {
		return nil, err
	}
	ids := make(map[int64]struct{}, len(objects))
	for i, object := range objects {
		id, ok := bssReportDefinitionInt64(object["ReportTaskId"])
		if !ok {
			return nil, fmt.Errorf("%s: ListReportDefinitions returned an unusable ReportTaskId at ReportDefinitions[%d]: %v", typeName, i, object["ReportTaskId"])
		}
		ids[id] = struct{}{}
	}
	return ids, nil
}

// bssReportDefinitionAttributeCreated picks the subscription a create call added:
// a plan-matching entry whose ReportTaskId was not in the pre-create listing.
// An entry that already existed is never adopted, because a call that failed
// before the service wrote anything would otherwise put an older subscription
// under this resource and a later destroy would delete it. Two new candidates
// cannot be attributed either, so that case is reported instead of guessed.
func bssReportDefinitionAttributeCreated(objects []map[string]interface{}, plan *bssOpenApiReportDefinitionModel, existing map[int64]struct{}, typeName string) (map[string]interface{}, error) {
	var matched map[string]interface{}
	var matchedId int64
	for i, object := range objects {
		if !bssReportDefinitionMatchedCreate(object, plan) {
			continue
		}
		id, ok := bssReportDefinitionInt64(object["ReportTaskId"])
		if !ok {
			return nil, fmt.Errorf("%s: ListReportDefinitions returned an unusable ReportTaskId at ReportDefinitions[%d]: %v", typeName, i, object["ReportTaskId"])
		}
		if _, seen := existing[id]; seen {
			continue
		}
		if matched != nil {
			return nil, fmt.Errorf("%s: ListReportDefinitions returned more than one subscription (%d and %d) that were absent before the create, so none can be attributed to this call", typeName, matchedId, id)
		}
		matched = object
		matchedId = id
	}
	return matched, nil
}

// findBssOpenApiReportDefinitionCreatedByCall lists the account and returns the
// single subscription the create call added, or nil when the listing has none.
func findBssOpenApiReportDefinitionCreatedByCall(ctx context.Context, client *connectivity.AliyunClient, typeName string, plan *bssOpenApiReportDefinitionModel, existing map[int64]struct{}) (map[string]interface{}, error) {
	objects, err := describeBssOpenApiReportDefinitions(ctx, client, typeName, plan.Nbid.ValueString())
	if err != nil {
		return nil, err
	}
	return bssReportDefinitionAttributeCreated(objects, plan, existing, typeName)
}

// waitBssOpenApiReportDefinitionCreated reconciles a create whose outcome is
// unknown: the subscription may appear after a short delay, so the listing is
// polled for a bounded window. existing holds the ReportTaskIds present before
// the create; only a subscription missing from it can be attributed to this
// call. The last listing error is returned when the subscription never appears
// and the listing also failed.
func waitBssOpenApiReportDefinitionCreated(ctx context.Context, client *connectivity.AliyunClient, typeName string, plan *bssOpenApiReportDefinitionModel, existing map[int64]struct{}) (map[string]interface{}, error) {
	deadline := time.Now().Add(bssReportDefinitionReconcileTimeout)
	var lastErr error
	for {
		object, err := findBssOpenApiReportDefinitionCreatedByCall(ctx, client, typeName, plan, existing)
		if err == nil && object != nil {
			return object, nil
		}
		lastErr = err
		if time.Now().After(deadline) || ctx.Err() != nil {
			return nil, lastErr
		}
		select {
		case <-ctx.Done():
			return nil, lastErr
		case <-time.After(bssReportDefinitionReconcilePoll):
		}
	}
}

// bssReportDefinitionInt64 reads an identifier from a decoded RPC response. The
// RPC client decodes JSON into interface{} values, so the int64 report task ID
// arrives as float64; json.Number is accepted as well because a future decoder
// setting would keep the digits exact.
func bssReportDefinitionInt64(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return n, true
	case float64:
		// Above 2^53 a float64 no longer represents every integer, so a decoded identifier
		// could already be rounded and would address the wrong subscription. Rejecting it
		// makes the caller fail or reconcile instead of mis-addressing a task.
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || math.Abs(v) >= float64(int64(1)<<53) {
			return 0, false
		}
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}
