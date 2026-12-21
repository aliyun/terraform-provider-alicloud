package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	// The automated response rule lives in the cloud-siem product and is not
	// served by the Sas/2018-12-03 API the other ThreatDetection resources use.
	responseRuleProduct    = "cloud-siem"
	responseRuleAPIVersion = "2024-12-12"

	// ListResponseRules rejects a request without Lang (400 "The specified Lang
	// can not be empty."), so every call pins the model default.
	responseRuleLang = "zh"

	// ListResponseRules exposes no ResponseRuleId filter: callers page the list
	// and match rows themselves.
	responseRulePageSize = 50

	// Guards a pagination that never terminates on a short page.
	responseRuleMaxPages = 200

	responseRuleReadTimeout = 5 * time.Minute

	// UpdateResponseRule and DeleteResponseRule reject a missing rule with HTTP
	// 400, business code "400" and this exact message. Only that message is
	// matched, so an unrelated error whose text merely mentions something
	// missing is never treated as proof that the rule is gone.
	responseRuleAbsentCode    = "400"
	responseRuleAbsentMessage = "The response rule is not exist."

	// The contract also lists the missing rule as InvalidParameter(locate_rule).
	// Only that InvalidParameter form is accepted; any other InvalidParameter is
	// a real validation failure and must be surfaced.
	responseRuleAbsentParameterCode  = "InvalidParameter"
	responseRuleAbsentParameterToken = "locate_rule"
)

// responseRuleCall issues one cloud-siem RPC action with the parameters in the
// form body. RpcPostWithContext sends exactly one HTTP attempt per call, so the
// retry budget and classification live here instead of in the SDK transport.
// The deadline is the single lifecycle budget shared by the whole operation;
// only the remaining time is passed to the retry executor.
func responseRuleCall(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, invoker string, deadline time.Time, policy helper.RetryPolicy) (map[string]interface{}, error) {
	budget := time.Until(deadline)
	if budget <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("no time left to call %s", action)
	}
	region := NewService(client).DetectionRuleRegion()
	request["RegionId"] = region
	endpoint := detectionRuleEndpoint(region)
	response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(budget), policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContextAndEndpoint(ctx, responseRuleProduct, responseRuleAPIVersion, action, nil, request, endpoint)
	})
	logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(request))
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, invoker, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// responseRuleList reads every page of ListResponseRules and returns all rows.
// The API has no ResponseRuleId filter, so a caller that needs one rule pages the
// whole listing; the data source uses the same walk with the API-side filters.
// The walk shares the completeness decision with the resource-side describe, so a
// short or empty page whose TotalCount is still ahead is not treated as the end:
// the result must cover TotalCount, or the call fails instead of returning a
// silently truncated list.
func responseRuleList(ctx context.Context, client *tfclient.AliyunClient, invoker string, filters map[string]interface{}, deadline time.Time) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	seen := 0
	completed := false
	for page := 1; page <= responseRuleMaxPages; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !time.Now().Before(deadline) {
			return nil, fmt.Errorf("no time left to list response rules")
		}
		request := map[string]interface{}{
			"Lang":       responseRuleLang,
			"PageNumber": page,
			"PageSize":   responseRulePageSize,
		}
		for key, value := range filters {
			request[key] = value
		}
		response, err := responseRuleCall(ctx, client, "ListResponseRules", request, invoker, deadline, helper.DefaultReadPolicy())
		if err != nil {
			return nil, err
		}
		pageItems := responseRuleItems(response)
		items = append(items, pageItems...)
		seen += len(pageItems)
		done, incomplete := responseRuleListingComplete(pageItems, seen, response)
		if incomplete != "" {
			return nil, fmt.Errorf("%s: the returned response rules would be incomplete", incomplete)
		}
		if done {
			completed = true
			break
		}
	}
	if !completed {
		return nil, fmt.Errorf("the response rule listing did not complete within %d pages (%d entries scanned): the returned response rules would be incomplete", responseRuleMaxPages, seen)
	}
	return items, nil
}

// responseRuleDescribe finds the rule whose ResponseRuleId equals id. Because
// ListResponseRules offers no id filter, the matches are read page by page until
// the id is found or the listing is proven complete; only a complete listing
// without the id maps to the provider not-found error. A truncated listing is
// reported as an error instead, so Read never drops a rule that may still exist
// and the delete waiter never treats an incomplete scan as deletion.
func responseRuleDescribe(ctx context.Context, client *tfclient.AliyunClient, id string, deadline time.Time) (map[string]interface{}, error) {
	if id == "" {
		return nil, fmt.Errorf("the response rule id is empty")
	}
	seen := 0
	completed := false
	for page := 1; page <= responseRuleMaxPages; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !time.Now().Before(deadline) {
			return nil, fmt.Errorf("no time left to describe the response rule %s", id)
		}
		request := map[string]interface{}{
			"Lang":       responseRuleLang,
			"PageNumber": page,
			"PageSize":   responseRulePageSize,
		}
		response, err := responseRuleCall(ctx, client, "ListResponseRules", request, responseRuleTypeName, deadline, helper.DefaultReadPolicy())
		if err != nil {
			return nil, err
		}
		items := responseRuleItems(response)
		for _, item := range items {
			if itemID, ok := item["ResponseRuleId"].(string); ok && itemID == id {
				return item, nil
			}
		}
		seen += len(items)
		done, incomplete := responseRuleListingComplete(items, seen, response)
		if incomplete != "" {
			return nil, newResponseRuleListingIncompleteError("%s: cannot confirm whether response rule %s still exists", incomplete, id)
		}
		if done {
			completed = true
			break
		}
	}
	if !completed {
		return nil, newResponseRuleListingIncompleteError("the response rule listing did not complete within %d pages (%d entries scanned): cannot confirm whether response rule %s still exists", responseRuleMaxPages, seen, id)
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("ResponseRule", id), errs.NotFoundMsg, id)
}

// responseRuleListingComplete reports whether the pages read so far prove the
// listing complete. Semantics:
//
//   - TotalCount absent, empty or malformed (including a negative value) is
//     treated as not reported: the API documents TotalCount as optional, so a
//     page shorter than the page size (or an empty page) ends the listing.
//   - A non-empty short page ends the listing when the reported TotalCount is
//     already covered; a full page always asks for one more page so an
//     under-reported or stale TotalCount cannot hide rows.
//   - An empty page is the end of the listing only when TotalCount is absent or
//     already covered. An empty page while TotalCount still claims more rows is
//     a contradiction and reported as incomplete instead of a quiet end.
//
// The returned reason is non-empty only for the contradictory empty-page case.
func responseRuleListingComplete(pageItems []map[string]interface{}, seen int, response map[string]interface{}) (bool, string) {
	total, hasTotal := responseRuleTotalCount(response)
	if len(pageItems) == 0 {
		if hasTotal && total > seen {
			return false, fmt.Sprintf("the response rule listing reported %d entries but returned an empty page after %d entries", total, seen)
		}
		return true, ""
	}
	if hasTotal && total > 0 && seen >= total {
		// A page whose TotalCount already matches may still hide more rows when
		// the count under-reports, so a full page asks for one more page before
		// the listing is treated as complete.
		if len(pageItems) < responseRulePageSize {
			return true, ""
		}
		return false, ""
	}
	if !hasTotal && len(pageItems) < responseRulePageSize {
		return true, ""
	}
	return false, ""
}

// responseRuleItems extracts the ResponseRules array of a ListResponseRules
// response.
func responseRuleItems(response map[string]interface{}) []map[string]interface{} {
	raw, _ := response["ResponseRules"].([]interface{})
	items := make([]map[string]interface{}, 0, len(raw))
	for _, v := range raw {
		if item, ok := v.(map[string]interface{}); ok {
			items = append(items, item)
		}
	}
	return items
}

// responseRuleTotalCount reads the optional TotalCount; a missing, empty,
// negative or malformed value is reported as absent so the caller falls back to
// short-page termination instead of trusting a bogus count.
func responseRuleTotalCount(response map[string]interface{}) (int, bool) {
	raw, ok := response["TotalCount"]
	if !ok || raw == nil {
		return 0, false
	}
	if text, isString := raw.(string); isString && strings.TrimSpace(text) == "" {
		return 0, false
	}
	total, err := convert.FormatInt(raw)
	if err != nil || total < 0 {
		return 0, false
	}
	return total, true
}

// responseRuleString reads a string field, yielding null for an empty or missing
// value.
func responseRuleString(object map[string]interface{}, key string) types.String {
	if v, ok := object[key].(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// responseRuleStringAllowEmpty keeps an empty string as a known value so a value
// configured as "" stays "" in the state instead of turning into null.
func responseRuleStringAllowEmpty(object map[string]interface{}, key string) types.String {
	if v, ok := object[key].(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// responseRuleInt64 reads an integer field, mapping a missing or non-numeric
// value to null.
func responseRuleInt64(object map[string]interface{}, key string) types.Int64 {
	raw, ok := object[key]
	if !ok || raw == nil {
		return types.Int64Null()
	}
	n, err := convert.FormatInt(raw)
	if err != nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(n))
}

// responseRuleConfirmedAbsent reports whether err proves the rule is absent: it
// is the provider not-found error produced after a complete listing did not
// contain the id. A 404 from the list API or any other SDK error is not proof,
// so callers must not treat it as a missing rule.
func responseRuleConfirmedAbsent(err error) bool {
	return errs.IsProviderNotFound(err)
}

// responseRuleWriteNotFound reports whether a write API (DeleteResponseRule or a
// status-only UpdateResponseRule) rejected the request because the rule is
// absent. Only the shapes the service is known to return for a missing rule are
// accepted: HTTP 400 with business code "400" and the exact "The response rule
// is not exist." message, and the contract-declared InvalidParameter(locate_rule)
// form. A gateway 404 or any other error whose text merely mentions a missing
// item is not absence proof for a write call and is surfaced as a failure.
func responseRuleWriteNotFound(err error) bool {
	sdkErr := responseRuleWriteSDKError(err)
	if sdkErr == nil || tea.IntValue(sdkErr.StatusCode) != http.StatusBadRequest {
		return false
	}
	code, message := responseRuleWriteErrorDetails(sdkErr)
	if code == responseRuleAbsentCode && strings.EqualFold(responseRuleStripRpcEnvelope(message), responseRuleAbsentMessage) {
		return true
	}
	return code == responseRuleAbsentParameterCode &&
		strings.Contains(strings.ToLower(responseRuleStripRpcEnvelope(message)), responseRuleAbsentParameterToken)
}

// responseRuleWriteSDKError unwraps the provider error wrappers to the SDK error
// that carries the HTTP status and business code of the rejected write.
func responseRuleWriteSDKError(err error) *tea.SDKError {
	for err != nil {
		if sdkErr, ok := err.(*tea.SDKError); ok {
			return sdkErr
		}
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if errors.As(err, &sdkErr) {
			return sdkErr
		}
		return nil
	}
	return nil
}

// responseRuleWriteErrorDetails returns the business code and service message of
// a rejected write. The redacted response payload keeps the service Message
// verbatim, while the SDK rendered message wraps it with the HTTP status and
// request id, so the structured field is preferred when available.
func responseRuleWriteErrorDetails(sdkErr *tea.SDKError) (string, string) {
	code := strings.TrimSpace(tea.StringValue(sdkErr.Code))
	message := tea.StringValue(sdkErr.Message)
	if data := tea.StringValue(sdkErr.Data); data != "" {
		var payload map[string]interface{}
		if json.Unmarshal([]byte(data), &payload) == nil {
			for _, key := range []string{"Message", "message"} {
				if text, ok := payload[key].(string); ok {
					message = text
					break
				}
			}
			if code == "" {
				for _, key := range []string{"Code", "code"} {
					if value, ok := payload[key]; ok && value != nil {
						code = strings.TrimSpace(fmt.Sprint(value))
						break
					}
				}
			}
		}
	}
	return code, message
}

// responseRuleStripRpcEnvelope removes the "code: <status>, <message> request
// id: <id>" wrapper the client adds to the SDK error message so the service text
// can be compared exactly.
func responseRuleStripRpcEnvelope(message string) string {
	trimmed := strings.TrimSpace(message)
	if strings.HasPrefix(strings.ToLower(trimmed), "code: ") {
		if comma := strings.Index(trimmed, ", "); comma >= 0 {
			trimmed = strings.TrimSpace(trimmed[comma+2:])
		}
		if index := strings.Index(strings.ToLower(trimmed), " request id:"); index >= 0 {
			trimmed = strings.TrimSpace(trimmed[:index])
		}
	}
	return trimmed
}
