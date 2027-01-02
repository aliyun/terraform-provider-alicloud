package epg

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	productCode = "EPG"
	apiVersion  = "2026-07-15"
)

const ruleGroupResourceType = "EgressProxyRuleGroup"

const ruleGroupNotFoundCode = "ResourceNotFound.EgressProxyRuleGroup"

var (
	ruleGroupCreateTransientCodes = []string{"IncorrectStatus.EgressProxyIpPool"}
	ruleGroupUpdateTransientCodes = []string{"IncorrectStatus.EgressProxyRuleGroup", "IncorrectStatus.EgressProxyIpPool"}
	ruleGroupDeleteTransientCodes = []string{"IncorrectStatus.EgressProxyRuleGroup"}
)

const configurationResourceType = "EgressProxyConfiguration"

const configurationNotFoundCode = "ResourceNotFound.EgressProxyConfiguration"

var configurationTransientCodes = []string{"IncorrectStatus.EgressProxyConfiguration"}

var configurationAttachTransientCodes = []string{"IncorrectStatus.EgressProxyConfiguration", "IncorrectStatus.EgressProxyRuleGroup"}

const ruleNotFoundCode = "ResourceNotFound.EgressProxyRule"

const (
	ruleRemoveConditionsNotFoundCode = "ResourceNotFound.RemoveConditions"
	ruleAddConditionsExistCode       = "ResourceAlreadyExist.AddConditions"
)

const (
	rulePhasePreDns       = "PreDns"
	rulePhasePreRequest   = "PreRequest"
	rulePhasePostResponse = "PostResponse"
)

var (
	ruleCreateTransientCodes = []string{"IncorrectStatus.EgressProxyRuleGroup"}
	ruleUpdateTransientCodes = []string{"IncorrectStatus.EgressProxyRuleGroup", "IncorrectStatus.EgressProxyRule"}
	ruleDeleteTransientCodes = []string{"IncorrectStatus.EgressProxyRuleGroup", "IncorrectStatus.EgressProxyRule"}
)

const (
	listPageSize               = 100
	listMaxPages               = 1000
	listBatchSize              = 20
	tagBatchSize               = 20
	requestTimeout             = 5 * time.Minute
	configurationMaxRuleGroups = 10
)

func withRequestTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, requestTimeout)
}

var errRequestOutcomeUnknown = stderrors.New("an earlier request attempt leaves the logical outcome unknown")

func epgCreateErrorIs(err error, target error) bool {
	if err == nil {
		return false
	}
	if stderrors.Is(err, target) {
		return true
	}
	var complexErr *errs.ComplexError
	if stderrors.As(err, &complexErr) && complexErr.Cause != nil && complexErr.Cause != err {
		return epgCreateErrorIs(complexErr.Cause, target)
	}
	return false
}

func epgCreateErrorHasURLCause(err error) bool {
	if err == nil {
		return false
	}
	var urlErr *url.Error
	if stderrors.As(err, &urlErr) {
		return true
	}
	var complexErr *errs.ComplexError
	if stderrors.As(err, &complexErr) && complexErr.Cause != nil && complexErr.Cause != err {
		return epgCreateErrorHasURLCause(complexErr.Cause)
	}
	return false
}

func epgCreateOutcomeUnknown(err error) bool {
	if err == nil || epgCreateErrorIs(err, tfclient.ErrRpcRequestNotSent) || epgCreateErrorIs(err, tfclient.ErrRpcRejectedResponse) {
		return false
	}
	if epgCreateErrorIs(err, errRequestOutcomeUnknown) || epgCreateErrorIs(err, tfclient.ErrUnreadableResponse) || epgCreateErrorIs(err, context.Canceled) || epgCreateErrorIs(err, context.DeadlineExceeded) || epgCreateErrorHasURLCause(err) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	default:
		return false
	}
}

// The API cannot look up a ClientToken and names are not contractual unique keys, so resources using this shared helper never adopt an ambiguous create by name; the gateway resource adds read-only candidate verification on top of this guidance.
func epgCreateAmbiguousError(err error, action, resourceType, noun, idPlaceholder, name string) error {
	return errs.WrapErrorf(err, "%s ended ambiguously: %s %q may have been created and no Terraform state was recorded. Retries reuse the same ClientToken. Do not create a replacement or delete a %s by name: verify through the EPG API how many resources match (for example Get*Attribute calls) and, only when the created %s is uniquely identified, import it with `terraform import %s.<name> <%s>`; the provider does not adopt a %s by name.", action, noun, name, noun, noun, resourceType, idPlaceholder, noun)
}

func epgCreateError(err error, action, resourceType, noun, idPlaceholder, name string) error {
	if epgCreateErrorIs(err, tfclient.ErrRpcRequestNotSent) {
		return errs.WrapErrorf(err, "%s was not sent, so no %s was created for %q.", action, noun, name)
	}
	if epgCreateErrorIs(err, tfclient.ErrRpcRejectedResponse) {
		return errs.WrapErrorf(err, "%s was explicitly rejected for %q; no existing %s was adopted.", action, name, noun)
	}
	if epgCreateOutcomeUnknown(err) {
		return epgCreateAmbiguousError(err, action, resourceType, noun, idPlaceholder, name)
	}
	return err
}

var retryWithPolicy = helper.RetryWithPolicy[map[string]interface{}]

var rpcPostWithContext = func(ctx context.Context, client *tfclient.AliyunClient, productCode, apiVersion, action string, query, body map[string]interface{}) (map[string]interface{}, error) {
	return client.RpcPostWithContext(ctx, productCode, apiVersion, action, query, body)
}

func rpcOutcomeMayBeUnknown(err error) bool {
	if err == nil || stderrors.Is(err, tfclient.ErrRpcRequestNotSent) || stderrors.Is(err, tfclient.ErrRpcRejectedResponse) {
		return false
	}
	if stderrors.Is(err, tfclient.ErrUnreadableResponse) || stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var urlErr *url.Error
	if stderrors.As(err, &urlErr) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	default:
		return false
	}
}

func rpcPost(ctx context.Context, client *tfclient.AliyunClient, typeName, action string, request map[string]interface{}, write bool, extraRetryCodes ...string) (map[string]interface{}, error) {
	policy := helper.DefaultReadPolicy()
	if write {
		policy = helper.DefaultWritePolicy()
	}
	return rpcPostWithPolicy(ctx, client, typeName, action, request, policy, extraRetryCodes...)
}

func rpcPostWithPolicy(ctx context.Context, client *tfclient.AliyunClient, typeName, action string, request map[string]interface{}, policy helper.RetryPolicy, extraRetryCodes ...string) (map[string]interface{}, error) {
	opCtx, cancel := withRequestTimeout(ctx)
	defer cancel()
	if err := opCtx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
	}
	// Rule Create/Delete own their uncertainty recovery; do not reclassify their errors.
	trackOutcome := typeName != egressProxyRuleTypeName
	if len(extraRetryCodes) > 0 {
		policy = policy.WithExtraCodes(extraRetryCodes...)
	}
	var attemptsStarted atomic.Int64
	var earlierAttemptOutcomeUnknown atomic.Bool
	call := func() (map[string]interface{}, error) {
		attempt := attemptsStarted.Add(1)
		if err := opCtx.Err(); err != nil {
			if trackOutcome && attempt > 1 {
				return nil, fmt.Errorf("%w: %w", errRequestOutcomeUnknown, err)
			}
			return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
		}
		response, err := rpcPostWithContext(opCtx, client, productCode, apiVersion, action, nil, request)
		if trackOutcome && rpcOutcomeMayBeUnknown(err) {
			earlierAttemptOutcomeUnknown.Store(true)
		}
		if trackOutcome && err != nil && attempt > 1 && stderrors.Is(err, tfclient.ErrRpcRequestNotSent) {
			return nil, fmt.Errorf("%w: %v", errRequestOutcomeUnknown, err)
		}
		return response, err
	}
	response, err := retryWithPolicy(opCtx, 0, policy, call)
	if err != nil {
		if trackOutcome {
			if attemptsStarted.Load() == 0 && !stderrors.Is(err, tfclient.ErrRpcRequestNotSent) && (stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded)) {
				err = fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
			}
			if attemptsStarted.Load() > 1 && stderrors.Is(err, tfclient.ErrRpcRequestNotSent) {
				err = fmt.Errorf("%w: %v", errRequestOutcomeUnknown, err)
			}
			if action == "CreateEgressProxyConfiguration" && earlierAttemptOutcomeUnknown.Load() && !stderrors.Is(err, errRequestOutcomeUnknown) {
				err = fmt.Errorf("%w: %v", errRequestOutcomeUnknown, err)
			}
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func exactErrorCode(err error) string {
	for err != nil {
		var complex *errs.ComplexError
		if stderrors.As(err, &complex) {
			if complex.Cause == nil {
				return ""
			}
			err = complex.Cause
			continue
		}
		var teaErr *tea.SDKError
		if stderrors.As(err, &teaErr) {
			return tea.StringValue(teaErr.Code)
		}
		var serverErr *sdkerrors.ServerError
		if stderrors.As(err, &serverErr) {
			return serverErr.ErrorCode()
		}
		return ""
	}
	return ""
}

func isExactErrorCode(err error, code string) bool {
	return code != "" && exactErrorCode(err) == code
}

func describeEgressProxyRuleGroup(ctx context.Context, client *tfclient.AliyunClient, typeName, id string) (map[string]interface{}, error) {
	request := map[string]interface{}{"EgressProxyRuleGroupId": id}
	response, err := rpcPost(ctx, client, typeName, "GetEgressProxyRuleGroupAttribute", request, false)
	if err != nil {
		if isExactErrorCode(err, ruleGroupNotFoundCode) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("EgressProxyRuleGroup", id), errs.NotFoundMsg, err)
		}
		return nil, err
	}
	return response, nil
}

func describeEgressProxyConfiguration(ctx context.Context, client *tfclient.AliyunClient, typeName, id string) (map[string]interface{}, error) {
	request := map[string]interface{}{"EgressProxyConfigurationId": id}
	response, err := rpcPost(ctx, client, typeName, "GetEgressProxyConfigurationAttribute", request, false)
	if err != nil {
		if isExactErrorCode(err, configurationNotFoundCode) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("EgressProxyConfiguration", id), errs.NotFoundMsg, err)
		}
		return nil, err
	}
	return response, nil
}

func stateRefreshFunc(ctx context.Context, client *tfclient.AliyunClient, typeName, id string, describe func(context.Context, *tfclient.AliyunClient, string, string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := describe(ctx, client, typeName, id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			return nil, "", err
		}
		status, _ := object["Status"].(string)
		return object, status, nil
	}
}

func listAll(ctx context.Context, client *tfclient.AliyunClient, typeName, action, itemsKey string, request map[string]interface{}) ([]map[string]interface{}, string, error) {
	ctx, cancel := withRequestTimeout(ctx)
	defer cancel()
	items := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	pageToken := ""
	totalCount := int64(-1)
	for page := 0; page < listMaxPages; page++ {
		pageRequest := make(map[string]interface{}, len(request)+2)
		for k, v := range request {
			pageRequest[k] = v
		}
		pageRequest["MaxResults"] = listPageSize
		if pageToken != "" {
			pageRequest["NextToken"] = pageToken
		}
		response, err := rpcPost(ctx, client, typeName, action, pageRequest, false)
		if err != nil {
			return nil, "", err
		}
		if rawTotal, ok := response["TotalCount"]; ok && rawTotal != nil {
			totalCount = intValue(rawTotal)
		}
		token, tokenErr := nextToken(response)
		if tokenErr != nil {
			return nil, "", fmt.Errorf("%s: reading NextToken of %s: %w", typeName, action, tokenErr)
		}
		raw, ok := response[itemsKey]
		if !ok || raw == nil {
			// The service omits the list member for an empty result set, and can
			// also omit it on an empty intermediate page; treat both as empty.
			if token == "" {
				return items, listTotalWarning(typeName, action, len(items), totalCount), nil
			}
			if _, duplicate := seen[token]; duplicate {
				return nil, "", fmt.Errorf("%s: %s repeated NextToken %q before the list finished", typeName, action, token)
			}
			seen[token] = struct{}{}
			pageToken = token
			continue
		}
		list, ok := raw.([]interface{})
		if !ok {
			return nil, "", fmt.Errorf("%s: the %s member of %s is %T, not a list", typeName, itemsKey, action, raw)
		}
		for _, item := range list {
			object, ok := item.(map[string]interface{})
			if !ok {
				return nil, "", fmt.Errorf("%s: %s returned %T in %s, not an object", typeName, action, item, itemsKey)
			}
			items = append(items, object)
		}
		if token == "" {
			return items, listTotalWarning(typeName, action, len(items), totalCount), nil
		}
		if _, duplicate := seen[token]; duplicate {
			return nil, "", fmt.Errorf("%s: %s repeated NextToken %q before the list finished", typeName, action, token)
		}
		seen[token] = struct{}{}
		pageToken = token
	}
	return nil, "", fmt.Errorf("%s: %s page limit %d reached before the list finished", typeName, action, listMaxPages)
}

// listTotalWarning reports a non-fatal completeness notice when a finished
// NextToken chain delivered fewer items than TotalCount. The service's
// TotalCount may count unfiltered resources or drift while paging, so the
// caller keeps the delivered items and surfaces a warning instead of failing.
func listTotalWarning(typeName, action string, itemCount int, totalCount int64) string {
	if totalCount >= 0 && int64(itemCount) < totalCount {
		return fmt.Sprintf("%s: %s returned %d items while TotalCount is %d and no NextToken was returned; the result may be incomplete", typeName, action, itemCount, totalCount)
	}
	return ""
}

func nextToken(response map[string]interface{}) (string, error) {
	raw, ok := response["NextToken"]
	if !ok || raw == nil {
		return "", nil
	}
	token, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("NextToken is %T, not a string", raw)
	}
	return token, nil
}

func tagsFromObject(object map[string]interface{}) map[string]string {
	tags := make(map[string]string)
	raw, ok := object["Tags"]
	if !ok || raw == nil {
		return tags
	}
	list, ok := raw.([]interface{})
	if !ok {
		return tags
	}
	for _, item := range list {
		tag, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := tag["Key"].(string)
		value, _ := tag["Value"].(string)
		if key != "" {
			tags[key] = value
		}
	}
	return tags
}

func tagEntries(tags map[string]string) []map[string]interface{} {
	keys := make([]string, 0, len(tags))
	for key := range tags {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	entries := make([]map[string]interface{}, 0, len(keys))
	for _, key := range keys {
		entries = append(entries, map[string]interface{}{"Key": key, "Value": tags[key]})
	}
	return entries
}

func updateTags(ctx context.Context, client *tfclient.AliyunClient, typeName, resourceType, id string, oldTags, newTags map[string]string) error {
	added := make([]map[string]interface{}, 0)
	for key, value := range newTags {
		if oldValue, ok := oldTags[key]; !ok || oldValue != value {
			added = append(added, map[string]interface{}{"Key": key, "Value": value})
		}
	}
	removed := make([]string, 0)
	for key := range oldTags {
		if _, ok := newTags[key]; !ok {
			removed = append(removed, key)
		}
	}
	for start := 0; start < len(added); start += tagBatchSize {
		end := start + tagBatchSize
		if end > len(added) {
			end = len(added)
		}
		batch := added[start:end]
		request := map[string]interface{}{
			"ResourceType": resourceType,
			"ResourceId":   []string{id},
			"Tag":          batch,
			"ClientToken":  helper.BuildClientToken("TagResources"),
		}
		if _, err := rpcPost(ctx, client, typeName, "TagResources", request, true); err != nil {
			return err
		}
	}
	sort.Strings(removed)
	for start := 0; start < len(removed); start += tagBatchSize {
		end := start + tagBatchSize
		if end > len(removed) {
			end = len(removed)
		}
		batch := removed[start:end]
		request := map[string]interface{}{
			"ResourceType": resourceType,
			"ResourceId":   []string{id},
			"TagKey":       batch,
			"ClientToken":  helper.BuildClientToken("UntagResources"),
		}
		if _, err := rpcPost(ctx, client, typeName, "UntagResources", request, true); err != nil {
			return err
		}
	}
	return nil
}

func stringState(value string, prior types.String) types.String {
	if value == "" {
		if prior.IsNull() || prior.IsUnknown() {
			return types.StringNull()
		}
		return types.StringValue("")
	}
	return types.StringValue(value)
}

func mapState(ctx context.Context, tags map[string]string, prior types.Map) (types.Map, diag.Diagnostics) {
	if len(tags) == 0 && (prior.IsNull() || prior.IsUnknown()) {
		return types.MapNull(types.StringType), nil
	}
	return types.MapValueFrom(ctx, types.StringType, tags)
}

func objectString(object map[string]interface{}, key string) string {
	value, _ := object[key].(string)
	return value
}

func strictObjectString(object map[string]interface{}, key string) (string, error) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return "", nil
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("%s is %T, not a string", key, raw)
	}
	return value, nil
}

func strictTimeString(object map[string]interface{}, key string) (string, error) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return "", nil
	}
	switch raw.(type) {
	case string, float64, float32, int64, int, int32, json.Number:
		return timeString(object, key), nil
	default:
		return "", fmt.Errorf("%s is %T, not an epoch-millisecond number or RFC3339 string", key, raw)
	}
}

func strictTagsFromObject(object map[string]interface{}) (map[string]string, error) {
	tags := make(map[string]string)
	raw, ok := object["Tags"]
	if !ok || raw == nil {
		return tags, nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("Tags is %T, not a list", raw)
	}
	for index, item := range list {
		tag, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("Tags[%d] is %T, not an object", index, item)
		}
		key, err := strictObjectString(tag, "Key")
		if err != nil {
			return nil, fmt.Errorf("Tags[%d]: %w", index, err)
		}
		value, err := strictObjectString(tag, "Value")
		if err != nil {
			return nil, fmt.Errorf("Tags[%d]: %w", index, err)
		}
		if key != "" {
			tags[key] = value
		}
	}
	return tags, nil
}

// timeString renders a CreateTime member that the EPG wire contract encodes
// as epoch milliseconds (or already as an RFC3339 UTC string) into the
// documented yyyy-MM-ddTHH:mm:ssZ form.
func timeString(object map[string]interface{}, key string) string {
	var millis int64
	switch value := object[key].(type) {
	case string:
		if value == "" {
			return ""
		}
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return value
		}
		millis = parsed
	case float64:
		millis = int64(value)
	case float32:
		millis = int64(value)
	case int64:
		millis = value
	case int:
		millis = int64(value)
	case int32:
		millis = int64(value)
	case json.Number:
		parsed, err := value.Int64()
		if err != nil {
			return ""
		}
		millis = parsed
	default:
		return ""
	}
	if millis <= 0 {
		return ""
	}
	return time.UnixMilli(millis).UTC().Format("2006-01-02T15:04:05Z")
}

func intValue(value interface{}) int64 {
	switch typed := value.(type) {
	case float64:
		return int64(typed)
	case int64:
		return typed
	case int:
		return int64(typed)
	case int32:
		return int64(typed)
	}
	return 0
}

const egressProxyGatewayResourceType = "EgressProxyGateway"

const egressProxyGatewayNotFoundCode = "ResourceNotFound.EgressProxyGateway"

var egressProxyGatewayTransientCodes = []string{
	"IncorrectStatus.EgressProxyGateway",
	"IncorrectStatus.EgressProxyIpPool",
	"IncorrectStatus.EgressProxyConfiguration",
}

func describeEgressProxyGateway(ctx context.Context, client *tfclient.AliyunClient, typeName, id string) (map[string]interface{}, error) {
	request := map[string]interface{}{"EgressProxyGatewayId": id}
	response, err := rpcPost(ctx, client, typeName, "GetEgressProxyGatewayAttribute", request, false)
	if err != nil {
		if isExactErrorCode(err, egressProxyGatewayNotFoundCode) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("EgressProxyGateway", id), errs.NotFoundMsg, err)
		}
		return nil, err
	}
	return response, nil
}
