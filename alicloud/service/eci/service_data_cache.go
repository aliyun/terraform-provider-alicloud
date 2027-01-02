package eci

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	dataCacheProductCode = "Eci"
	dataCacheAPIVersion  = "2018-08-08"

	dataCacheResourceType = "DataCache"

	dataCacheListPageSize = 20
	dataCacheListMaxPages = 1000
	dataCacheTagBatchSize = 20

	dataCacheRequestTimeout        = 5 * time.Minute
	dataCacheCreateNotFoundGrace   = time.Minute
	dataCacheUpdateTransitionGrace = time.Minute
	dataCacheDebugMask             = "***"
)

var dataCachePendingStatuses = []string{"Creating", "Loading", "Updating"}
var dataCacheFailedStatuses = []string{"Failed", "UpdateFailed"}
var dataCacheDeletePendingStatuses = []string{"Creating", "Loading", "Available", "Failed", "Updating", "UpdateFailed"}

var dataCacheWriteConflictCodes = []string{"IncorrectStatus", "OperationConflict"}

var dataCacheCreateCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
	return dataCacheRpcPostWithRetryable(ctx, c, typeName, "CreateDataCache", request, true, dataCachePathAlreadyUsed)
}

func dataCachePathAlreadyUsed(err error) bool {
	var conflict *dataCachePathConflictError
	if stderrors.As(err, &conflict) && conflict != nil {
		return true
	}
	for err != nil {
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) && sdkErr != nil {
			return tea.StringValue(sdkErr.Code) == "InvalidParameter" && strings.Contains(strings.ToLower(tea.StringValue(sdkErr.Message)), "path already used")
		}
		var complex *errs.ComplexError
		if stderrors.As(err, &complex) && complex != nil && complex.Cause != nil {
			err = complex.Cause
			continue
		}
		return false
	}
	return false
}

var dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
	return dataCacheRpcPost(ctx, c, typeName, "DescribeDataCaches", request, false)
}

var dataCacheDeleteCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
	return dataCacheRpcPost(ctx, c, typeName, "DeleteDataCache", request, true, dataCacheWriteConflictCodes...)
}

var dataCacheTagResourcesCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
	return dataCacheRpcPost(ctx, c, typeName, "TagResources", request, true, dataCacheWriteConflictCodes...)
}

var dataCacheUntagResourcesCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
	return dataCacheRpcPost(ctx, c, typeName, "UntagResources", request, true, dataCacheWriteConflictCodes...)
}

func withDataCacheRequestTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, dataCacheRequestTimeout)
}

func dataCacheRpcPost(ctx context.Context, c *client.AliyunClient, typeName, action string, request map[string]interface{}, write bool, extraRetryCodes ...string) (map[string]interface{}, error) {
	return dataCacheRpcPostWithRetryable(ctx, c, typeName, action, request, write, nil, extraRetryCodes...)
}

func dataCacheRpcAttemptError(ctx context.Context, attempted bool) error {
	err := ctx.Err()
	if err == nil {
		return nil
	}
	if attempted {
		return err
	}
	return fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, err)
}

func dataCacheErrorIsNotSent(err error) bool {
	for err != nil {
		if stderrors.Is(err, client.ErrRpcRequestNotSent) {
			return true
		}
		var complexErr *errs.ComplexError
		if stderrors.As(err, &complexErr) && complexErr != nil && complexErr.Cause != nil {
			err = complexErr.Cause
			continue
		}
		return false
	}
	return false
}

func dataCacheRpcRetryOutcome(err, ctxErr error, attempted bool) error {
	if err != nil && attempted && ctxErr != nil && dataCacheErrorIsNotSent(err) {
		return ctxErr
	}
	return err
}

func dataCacheRpcPostWithRetryable(ctx context.Context, c *client.AliyunClient, typeName, action string, request map[string]interface{}, write bool, extraRetryable func(error) bool, extraRetryCodes ...string) (map[string]interface{}, error) {
	opCtx, cancel := withDataCacheRequestTimeout(ctx)
	defer cancel()
	if err := dataCacheRpcAttemptError(opCtx, false); err != nil {
		return nil, err
	}
	policy := helper.DefaultReadPolicy()
	if write {
		policy = helper.DefaultWritePolicy()
	}
	if len(extraRetryCodes) > 0 {
		policy = policy.WithExtraCodes(extraRetryCodes...)
	}
	if extraRetryable != nil {
		policy = policy.WithExtraRetryable(extraRetryable)
	}
	attempted := atomic.Bool{}
	call := func() (map[string]interface{}, error) {
		if err := dataCacheRpcAttemptError(opCtx, attempted.Load()); err != nil {
			return nil, err
		}
		attempted.Store(true)
		response, err := c.RpcPostWithContext(opCtx, dataCacheProductCode, dataCacheAPIVersion, action, nil, request)
		if err != nil {
			return nil, dataCacheRedactRPCError(err, request)
		}
		return response, nil
	}
	response, err := helper.RetryWithPolicy(opCtx, 0, policy, call)
	if err != nil {
		err = dataCacheRpcRetryOutcome(err, opCtx.Err(), attempted.Load())
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	dataCacheAddDebug(action, response, request)
	return response, nil
}

func dataCacheRedactRPCError(err error, request map[string]interface{}) error {
	if err == nil {
		return nil
	}
	if sdkErr, ok := err.(*tea.SDKError); ok {
		pathConflict := dataCachePathAlreadyUsed(sdkErr)
		sanitized := &tea.SDKError{
			Code:       sdkErr.Code,
			StatusCode: sdkErr.StatusCode,
			Stack:      sdkErr.Stack,
		}
		if sdkErr.Description != nil {
			description := dataCacheRedactErrorText(*sdkErr.Description, request)
			sanitized.Description = &description
		}
		if sdkErr.Message != nil {
			message := dataCacheRedactErrorText(*sdkErr.Message, request)
			sanitized.Message = &message
		}
		if sdkErr.Data != nil {
			data := dataCacheDebugMask
			sanitized.Data = &data
		}
		if sdkErr.AccessDeniedDetail != nil {
			sanitized.AccessDeniedDetail = map[string]interface{}{"Redacted": dataCacheDebugMask}
		}
		if pathConflict {
			return &dataCachePathConflictError{SDKError: sanitized}
		}
		return sanitized
	}
	message := dataCacheRedactErrorText(err.Error(), request)
	if message == err.Error() {
		return err
	}
	return &dataCacheRedactedError{cause: err, message: message}
}

func dataCacheRedactErrorText(message string, request map[string]interface{}) string {
	lower := strings.ToLower(message)
	for _, key := range []string{"datasource", "data_source", "accesstoken", "akid", "aksecret"} {
		if strings.Contains(lower, key) {
			return dataCacheDebugMask
		}
	}
	message = fmt.Sprint(client.RedactLogValue(message))
	secrets := dataCacheRequestOptionValues(request)
	for index := 0; index < len(secrets); index++ {
		value := secrets[index]
		if parsed, err := url.Parse(value); err == nil && parsed.User != nil {
			secrets = append(secrets, parsed.User.String(), parsed.User.Username())
			if password, set := parsed.User.Password(); set {
				secrets = append(secrets, parsed.User.Username()+":"+password, password)
			}
		}
	}
	variants := make(map[string]struct{})
	for _, value := range secrets {
		if value == "" {
			continue
		}
		variants[value] = struct{}{}
		variants[url.QueryEscape(value)] = struct{}{}
		variants[url.PathEscape(value)] = struct{}{}
		if quoted, err := json.Marshal(value); err == nil && len(quoted) >= 2 {
			variants[string(quoted[1:len(quoted)-1])] = struct{}{}
		}
	}
	ordered := make([]string, 0, len(variants))
	for value := range variants {
		if value != "" {
			ordered = append(ordered, value)
		}
	}
	sort.Slice(ordered, func(i, j int) bool { return len(ordered[i]) > len(ordered[j]) })
	for _, value := range ordered {
		message = strings.ReplaceAll(message, value, dataCacheDebugMask)
	}
	return message
}

func dataCacheRequestOptionValues(request map[string]interface{}) []string {
	dataSource, ok := request["DataSource"].(map[string]interface{})
	if !ok {
		return nil
	}
	values := make([]string, 0)
	switch options := dataSource["Options"].(type) {
	case map[string]interface{}:
		for _, value := range options {
			if text, ok := value.(string); ok {
				values = append(values, text)
			}
		}
	case map[string]string:
		for _, value := range options {
			values = append(values, value)
		}
	}
	return values
}

func dataCacheAddDebug(action string, response, request map[string]interface{}) {
	if !logs.DebugOn() {
		return
	}
	logs.AddDebug(action, dataCacheRedactLogValue(response), dataCacheRedactLogValue(request))
}

func dataCacheRedactLogValue(value interface{}) interface{} {
	return client.RedactLogValue(dataCacheRedactDataSourceOptions(value))
}

func dataCacheRedactDataSourceOptions(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		redacted := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			if key == "DataSource" {
				redacted[key] = dataCacheRedactDataSource(item)
				continue
			}
			redacted[key] = dataCacheRedactDataSourceOptions(item)
		}
		return redacted
	case []interface{}:
		redacted := make([]interface{}, len(typed))
		for index, item := range typed {
			redacted[index] = dataCacheRedactDataSourceOptions(item)
		}
		return redacted
	default:
		return value
	}
}

func dataCacheRedactDataSource(value interface{}) interface{} {
	if value == nil {
		return nil
	}
	object, ok := value.(map[string]interface{})
	if !ok {
		return dataCacheDebugMask
	}
	redacted := make(map[string]interface{}, len(object))
	for key, item := range object {
		if key == "Options" {
			redacted[key] = dataCacheRedactOptions(item)
			continue
		}
		redacted[key] = dataCacheRedactDataSourceOptions(item)
	}
	return redacted
}

func dataCacheRedactOptions(value interface{}) interface{} {
	switch typed := value.(type) {
	case nil:
		return nil
	case map[string]interface{}:
		redacted := make(map[string]interface{}, len(typed))
		for key := range typed {
			redacted[key] = dataCacheDebugMask
		}
		return redacted
	case map[string]string:
		redacted := make(map[string]string, len(typed))
		for key := range typed {
			redacted[key] = dataCacheDebugMask
		}
		return redacted
	case string:
		var options map[string]interface{}
		if err := json.Unmarshal([]byte(typed), &options); err != nil {
			return dataCacheDebugMask
		}
		redacted := dataCacheRedactOptions(options)
		encoded, err := json.Marshal(redacted)
		if err != nil {
			return dataCacheDebugMask
		}
		return string(encoded)
	default:
		return dataCacheDebugMask
	}
}

func dataCacheListFromResponse(response map[string]interface{}) ([]map[string]interface{}, error) {
	raw, ok := response["DataCaches"]
	if !ok || raw == nil {
		return nil, nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("DataCaches is %T, not a list", raw)
	}
	items := make([]map[string]interface{}, 0, len(list))
	for _, item := range list {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("DataCaches contains %T, not an object", item)
		}
		items = append(items, object)
	}
	return items, nil
}

func dataCacheDescribe(ctx context.Context, c *client.AliyunClient, typeName, id string) (map[string]interface{}, error) {
	items, err := dataCacheList(ctx, c, typeName, map[string]interface{}{
		"DataCacheId": []string{id},
	})
	if err != nil {
		return nil, err
	}
	if object, found := dataCacheObjectByID(items, id); found {
		return object, nil
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("EciDataCache", id), errs.NotFoundMsg, errs.ProviderERROR)
}

func dataCacheIsNotFound(err error) bool {
	var complex *errs.ComplexError
	if !stderrors.As(err, &complex) || complex == nil {
		return false
	}
	if complex.Err != nil && strings.HasPrefix(complex.Err.Error(), errs.ResourceNotfound) {
		return true
	}
	return dataCacheIsNotFound(complex.Cause)
}

func dataCacheDeleteAbsent(err error) bool {
	for err != nil {
		if dataCacheIsNotFound(err) {
			return true
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) && sdkErr != nil {
			return tea.IntValue(sdkErr.StatusCode) == 404 && tea.StringValue(sdkErr.Code) == "InvalidParameter.NotFound"
		}
		var complex *errs.ComplexError
		if stderrors.As(err, &complex) && complex != nil && complex.Cause != nil {
			err = complex.Cause
			continue
		}
		return false
	}
	return false
}

func dataCacheObjectByID(items []map[string]interface{}, id string) (map[string]interface{}, bool) {
	for _, item := range items {
		if id != "" && dataCacheObjectString(item, "DataCacheId") == id {
			return item, true
		}
	}
	return nil, false
}

type dataCacheNotFoundBehavior int

const (
	dataCacheNotFoundPending dataCacheNotFoundBehavior = iota
	dataCacheNotFoundGone
)

func dataCacheStateRefreshFunc(ctx context.Context, c *client.AliyunClient, typeName, id string, failStates []string, notFoundBehavior dataCacheNotFoundBehavior, notFoundDeadline time.Time) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := dataCacheDescribe(ctx, c, typeName, id)
		if err != nil {
			if dataCacheIsNotFound(err) {
				switch notFoundBehavior {
				case dataCacheNotFoundPending:
					if !notFoundDeadline.IsZero() && !time.Now().Before(notFoundDeadline) {
						return nil, "", fmt.Errorf("data cache %s was not visible when the create visibility grace ended: %w", id, err)
					}
					return map[string]interface{}{"DataCacheId": id, "Status": "Creating"}, "Creating", nil
				case dataCacheNotFoundGone:
					return nil, "", nil
				default:
					return nil, "", err
				}
			}
			return nil, "", err
		}
		status := dataCacheObjectString(object, "Status")
		for _, failState := range failStates {
			if status == failState {
				return object, status, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, status))
			}
		}
		return object, status, nil
	}
}

func dataCacheUpdateStateRefreshFunc(ctx context.Context, c *client.AliyunClient, typeName, id string, plan, prior dataCacheResourceModel, transitionDeadline time.Time) retry.StateRefreshFunc {
	initialStatus := ""
	statusInitialized := false
	transitionObserved := false
	return func() (interface{}, string, error) {
		object, err := dataCacheDescribe(ctx, c, typeName, id)
		if err != nil {
			return nil, "", err
		}
		status := dataCacheObjectString(object, "Status")
		if !statusInitialized {
			initialStatus = status
			statusInitialized = true
		} else if status != initialStatus {
			transitionObserved = true
		}
		if status == "UpdateFailed" && !transitionObserved && time.Now().Before(transitionDeadline) {
			return object, "Updating", nil
		}
		for _, failState := range dataCacheFailedStatuses {
			if status == failState {
				return object, status, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, status))
			}
		}
		if status == "Available" {
			observed, err := dataCacheUpdateObserved(ctx, object, plan, prior)
			if err != nil {
				return nil, "", err
			}
			if !observed {
				return object, "Updating", nil
			}
		}
		return object, status, nil
	}
}

func dataCacheUpdateObserved(ctx context.Context, object map[string]interface{}, plan, prior dataCacheResourceModel) (bool, error) {
	if !plan.Name.Equal(prior.Name) && !plan.Name.IsNull() && !plan.Name.IsUnknown() && dataCacheObjectString(object, "Name") != plan.Name.ValueString() {
		return false, nil
	}
	if !plan.Bucket.Equal(prior.Bucket) && !plan.Bucket.IsNull() && !plan.Bucket.IsUnknown() && dataCacheObjectString(object, "Bucket") != plan.Bucket.ValueString() {
		return false, nil
	}
	if !plan.Size.Equal(prior.Size) && !plan.Size.IsNull() && !plan.Size.IsUnknown() {
		if value, exists := object["Size"]; !exists || value == nil || dataCacheObjectInt64(object, "Size") != plan.Size.ValueInt64() {
			return false, nil
		}
	}
	if dataCacheDataSourceUpdateRequired(plan.DataSource, plan.DataSource, prior.DataSource) {
		plannedType, plannedOptions, diags := dataCacheDataSourceFromList(ctx, plan.DataSource)
		if diags.HasError() {
			return false, fmt.Errorf("reading the planned DataSource: %v", diags)
		}
		observedType, observedOptions, err := dataCacheTypeAndOptions(object)
		if err != nil {
			return false, err
		}
		if observedType != "" && !dataCacheDataSourceTypeEqual(observedType, plannedType) {
			return false, nil
		}
		for key, observedValue := range observedOptions {
			plannedValue, exists := plannedOptions[key]
			if exists && !dataCacheOptionMasked(key, observedValue) && !dataCacheOptionValuesEqual(plannedType, key, plannedValue, observedValue) {
				return false, nil
			}
		}
	}
	return true, nil
}

func dataCacheList(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) ([]map[string]interface{}, error) {
	ctx, cancel := withDataCacheRequestTimeout(ctx)
	defer cancel()
	items := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	pageToken := ""
	for page := 0; page < dataCacheListMaxPages; page++ {
		pageRequest := make(map[string]interface{}, len(request)+3)
		for key, value := range request {
			pageRequest[key] = value
		}
		pageRequest["RegionId"] = c.RegionId
		pageRequest["Limit"] = dataCacheListPageSize
		if pageToken != "" {
			pageRequest["NextToken"] = pageToken
		}
		response, err := dataCacheDescribeCall(ctx, c, typeName, pageRequest)
		if err != nil {
			return nil, err
		}
		list, err := dataCacheListFromResponse(response)
		if err != nil {
			return nil, fmt.Errorf("%s: reading DescribeDataCaches: %w", typeName, err)
		}
		items = append(items, list...)
		token, err := dataCacheNextToken(response)
		if err != nil {
			return nil, fmt.Errorf("%s: reading NextToken of DescribeDataCaches: %w", typeName, err)
		}
		if token == "" {
			return items, nil
		}
		if _, duplicate := seen[token]; duplicate {
			return nil, fmt.Errorf("%s: DescribeDataCaches repeated NextToken %q before the list finished", typeName, token)
		}
		seen[token] = struct{}{}
		pageToken = token
	}
	return nil, fmt.Errorf("%s: DescribeDataCaches page limit %d reached before the list finished", typeName, dataCacheListMaxPages)
}

func dataCacheNextToken(response map[string]interface{}) (string, error) {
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

func dataCacheObjectString(object map[string]interface{}, key string) string {
	value, _ := object[key].(string)
	return value
}

func dataCacheObjectInt64(object map[string]interface{}, key string) int64 {
	return int64(convert.Interface2Int32(object[key]))
}

func dataCacheOptionsFromRaw(raw interface{}) (map[string]string, error) {
	switch value := raw.(type) {
	case nil:
		return map[string]string{}, nil
	case string:
		if strings.TrimSpace(value) == "" {
			return map[string]string{}, nil
		}
		var decoded map[string]interface{}
		if err := json.Unmarshal([]byte(value), &decoded); err != nil {
			return nil, fmt.Errorf("Options is not a JSON object: %w", err)
		}
		return dataCacheNormalizeOptions(decoded), nil
	case map[string]interface{}:
		return dataCacheNormalizeOptions(value), nil
	default:
		return nil, fmt.Errorf("Options is %T, not a JSON object", raw)
	}
}

func dataCacheNormalizeOptions(in map[string]interface{}) map[string]string {
	if inner, ok := in["options"].(map[string]interface{}); ok && len(in) == 2 {
		if _, hasType := in["type"].(string); hasType {
			in = inner
		}
	}
	options := make(map[string]string, len(in))
	for key, value := range in {
		options[dataCacheStripOptionKeyPrefix(key)] = dataCacheOptionString(value)
	}
	return options
}

// OpenAPI callers prefix map keys with "#<length>#" while SDK callers do not,
// so responses may echo either spelling.
func dataCacheStripOptionKeyPrefix(key string) string {
	if !strings.HasPrefix(key, "#") {
		return key
	}
	rest := key[1:]
	index := strings.Index(rest, "#")
	if index <= 0 {
		return key
	}
	length, err := strconv.Atoi(rest[:index])
	if err != nil {
		return key
	}
	if index == len(rest)-1 {
		if length == 0 {
			return ""
		}
		return key
	}
	return rest[index+1:]
}

func dataCacheOptionString(value interface{}) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case json.Number:
		return typed.String()
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	default:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return fmt.Sprint(typed)
		}
		return string(encoded)
	}
}

var dataCacheDescribeLoaderGroupCall = func(ctx context.Context, c *client.AliyunClient, containerGroupID string) (map[string]interface{}, error) {
	ids, err := json.Marshal([]string{containerGroupID})
	if err != nil {
		return nil, err
	}
	response, err := dataCacheRpcPost(ctx, c, dataCacheResourceType, "DescribeContainerGroups", map[string]interface{}{
		"RegionId":          c.RegionId,
		"ContainerGroupIds": string(ids),
	}, false)
	if err != nil {
		return nil, err
	}
	rawGroups, exists := response["ContainerGroups"]
	if !exists || rawGroups == nil {
		return nil, nil
	}
	groups, ok := rawGroups.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected ContainerGroups response type %T", rawGroups)
	}
	for _, raw := range groups {
		group, ok := raw.(map[string]interface{})
		if ok && dataCacheObjectString(group, "ContainerGroupId") == containerGroupID {
			return group, nil
		}
	}
	return nil, nil
}

func dataCacheBackfillLoaderNetworkIdentity(ctx context.Context, c *client.AliyunClient, containerGroupID string, securityGroupID, vswitchID types.String) (types.String, types.String, error) {
	needSecurityGroup := securityGroupID.IsNull() || securityGroupID.IsUnknown()
	needVSwitch := vswitchID.IsNull() || vswitchID.IsUnknown()
	if (containerGroupID == "" || c == nil) || (!needSecurityGroup && !needVSwitch) {
		return securityGroupID, vswitchID, nil
	}
	group, err := dataCacheDescribeLoaderGroupCall(ctx, c, containerGroupID)
	if err != nil {
		return securityGroupID, vswitchID, err
	}
	if group == nil {
		return securityGroupID, vswitchID, nil
	}
	if needSecurityGroup {
		if value := dataCacheObjectString(group, "SecurityGroupId"); value != "" {
			securityGroupID = types.StringValue(value)
		}
	}
	if needVSwitch {
		if value := dataCacheObjectString(group, "VSwitchId"); value != "" {
			vswitchID = types.StringValue(value)
		}
	}
	return securityGroupID, vswitchID, nil
}

func dataCacheTypeAndOptions(object map[string]interface{}) (string, map[string]string, error) {
	rawValue, exists := object["DataSource"]
	if !exists || rawValue == nil {
		return "", map[string]string{}, nil
	}
	raw, ok := rawValue.(map[string]interface{})
	if !ok {
		return "", nil, fmt.Errorf("DataSource is %T, not an object", rawValue)
	}
	options, err := dataCacheOptionsFromRaw(raw["Options"])
	if err != nil {
		return "", nil, err
	}
	return dataCacheObjectString(raw, "Type"), options, nil
}

// The wire format of DataSource.Options is the legacy SDK flat-map encoding
// ("#<length>#<key>"), which the service reconstructs into the JSON object.
func dataCacheOptionsRequest(options map[string]string) map[string]interface{} {
	keys := make([]string, 0, len(options))
	for key := range options {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	encoded := make(map[string]interface{}, len(keys))
	for _, key := range keys {
		encoded[fmt.Sprintf("#%d#%s", len(key), key)] = options[key]
	}
	return encoded
}

func dataCacheTagsFromObject(object map[string]interface{}) map[string]string {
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
		key := dataCacheObjectString(tag, "Key")
		if key != "" {
			tags[key] = dataCacheObjectString(tag, "Value")
		}
	}
	return tags
}

func dataCacheTagEntries(tags map[string]string) []map[string]interface{} {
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

func dataCacheUpdateTags(ctx context.Context, c *client.AliyunClient, typeName, id string, oldTags, newTags map[string]string) error {
	added := make([]map[string]interface{}, 0)
	addedKeys := make([]string, 0)
	for key, value := range newTags {
		if oldValue, ok := oldTags[key]; !ok || oldValue != value {
			addedKeys = append(addedKeys, key)
		}
	}
	sort.Strings(addedKeys)
	for _, key := range addedKeys {
		added = append(added, map[string]interface{}{"Key": key, "Value": newTags[key]})
	}
	removed := make([]string, 0)
	for key := range oldTags {
		if _, ok := newTags[key]; !ok {
			removed = append(removed, key)
		}
	}
	sort.Strings(removed)
	for start := 0; start < len(removed); start += dataCacheTagBatchSize {
		end := start + dataCacheTagBatchSize
		if end > len(removed) {
			end = len(removed)
		}
		request := map[string]interface{}{
			"RegionId":     c.RegionId,
			"ResourceType": dataCacheResourceType,
			"ResourceId":   []string{id},
			"TagKey":       removed[start:end],
			"ClientToken":  helper.BuildClientToken("UntagResources"),
		}
		if _, err := dataCacheUntagResourcesCall(ctx, c, typeName, request); err != nil {
			return err
		}
	}
	for start := 0; start < len(added); start += dataCacheTagBatchSize {
		end := start + dataCacheTagBatchSize
		if end > len(added) {
			end = len(added)
		}
		request := map[string]interface{}{
			"RegionId":     c.RegionId,
			"ResourceType": dataCacheResourceType,
			"ResourceId":   []string{id},
			"Tag":          added[start:end],
		}
		if _, err := dataCacheTagResourcesCall(ctx, c, typeName, request); err != nil {
			return err
		}
	}
	return nil
}

func dataCacheDelete(ctx context.Context, c *client.AliyunClient, typeName, id, regionId, bucket, path string) error {
	if bucket == "" || path == "" {
		object, err := dataCacheDescribe(ctx, c, typeName, id)
		if err != nil {
			if dataCacheIsNotFound(err) {
				return nil
			}
			return err
		}
		if bucket == "" {
			bucket = dataCacheObjectString(object, "Bucket")
		}
		if path == "" {
			path = dataCacheObjectString(object, "Path")
		}
	}
	request := map[string]interface{}{
		"RegionId":    regionId,
		"DataCacheId": id,
		"ClientToken": helper.BuildClientToken("DeleteDataCache"),
	}
	if bucket != "" {
		request["Bucket"] = bucket
	}
	if path != "" {
		request["Path"] = path
	}
	if _, err := dataCacheDeleteCall(ctx, c, typeName, request); err != nil && !dataCacheDeleteAbsent(err) {
		return err
	}
	return nil
}
