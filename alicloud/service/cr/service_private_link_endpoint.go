package cr

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	privateLinkProduct    = "cr"
	privateLinkAPIVersion = "2018-12-01"

	privateLinkStatusRunning  = "RUNNING"
	privateLinkStatusFailed   = "FAILED"
	privateLinkStatusDeleting = "DELETING"

	// ListPrivateLinkEndpointServices caps MaxResults at 30.
	privateLinkListPageSize = 30
)

var (
	// errPrivateLinkEndpointServiceUnresolved reports an ambiguous create whose
	// endpoint service did not become visible in the instance list within the
	// operation budget, so the caller must tell the user how to import it.
	errPrivateLinkEndpointServiceUnresolved = stderrors.New("the endpoint service identity is unresolved")
	// errPrivateLinkEndpointServiceNotVisible marks a lookup that has not seen
	// the endpoint service yet, so the shared retry executor retries it until the
	// operation budget ends.
	errPrivateLinkEndpointServiceNotVisible = stderrors.New("the endpoint service is not visible in the instance list yet")
	// errPrivateLinkEndpointServiceAmbiguous reports several endpoint services
	// matching the module, so the created identity cannot be chosen.
	errPrivateLinkEndpointServiceAmbiguous = stderrors.New("several endpoint services match the module")
	// errPrivateLinkEndpointServiceUnattributed reports endpoint services whose
	// list entry carries no ModuleName echo, so they cannot be attributed to the
	// requested module and must not be adopted as its identity.
	errPrivateLinkEndpointServiceUnattributed = stderrors.New("endpoint services without a ModuleName echo cannot be attributed to the requested module")
	// errPrivateLinkEndpointServiceReconcileFailed marks a reconciliation that
	// failed for a reason other than an unresolved or ambiguous identity.
	errPrivateLinkEndpointServiceReconcileFailed = stderrors.New("reconciling the endpoint service after an unknown create failed")
)

// privateLinkCreateTransientCodes are the CreatePrivateLinkEndpointService
// rejections the API contract classifies as transient_retryable: each one
// refuses the request before the endpoint service is created, so retrying it
// within the create budget cannot leave a duplicate behind.
var privateLinkCreateTransientCodes = []string{
	"AuthenticationFailed",
	"Forbidden.CreateServiceLinkedRole",
	"OperationDenied.InstanceAccess",
}

// privateLinkCreateRejectedCodes are the explicit CreatePrivateLinkEndpointService
// rejections documented by the API contract; they prove the create did not apply.
var privateLinkCreateRejectedCodes = append([]string{
	"InvalidParameter.InstanceId",
	"InvalidParameter.ModuleName",
	"EndpointService.AlreadyExists",
	"Instance.NotFound",
}, privateLinkCreateTransientCodes...)

// privateLinkDeleteTransientCodes are the DeletePrivateLinkEndpointService
// rejections the API contract classifies as transient.
var privateLinkDeleteTransientCodes = []string{
	"AuthenticationFailed",
	"OperationDenied.InstanceAccess",
}

// privateLinkListTransientCodes are the ListPrivateLinkEndpointServices
// rejections the API contract classifies as transient.
var privateLinkListTransientCodes = []string{
	"AuthenticationFailed",
	"InvalidArgument",
	"InvalidPageQuery",
}

// PrivateLinkService groups the CR PrivateLink endpoint service API calls shared by
// the endpoint service resource and data source. The client is the configured
// provider client; every call is a single RPC whose retries are owned here.
type PrivateLinkService struct {
	client *tfclient.AliyunClient
}

func NewPrivateLinkService(client *tfclient.AliyunClient) *PrivateLinkService {
	return &PrivateLinkService{client: client}
}

// privateLinkHasErrorCode reports whether err carries any of the given API codes,
// unwrapping the provider's ComplexError and the tea SDKError.
func privateLinkHasErrorCode(err error, codes ...string) bool {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return errs.IsExpectedErrorCodes(tea.StringValue(sdkErr.Code), codes)
		}
		var codedErr interface{ ErrorCode() string }
		if stderrors.As(err, &codedErr) {
			return errs.IsExpectedErrorCodes(codedErr.ErrorCode(), codes)
		}
		return false
	}
	return false
}

func privateLinkErrorIs(err error, target error) bool {
	for err != nil {
		if stderrors.Is(err, target) {
			return true
		}
		var complexErr *errs.ComplexError
		if !stderrors.As(err, &complexErr) {
			return false
		}
		err = complexErr.Cause
	}
	return false
}

// privateLinkResponseError turns a non-success body Code into an SDK error. The
// RPC transport already does this for responses that carry a message; this
// covers a Code with an empty message, which the transport leaves as a success.
// A 2xx body may carry the success code as a number (0 or 200), which counts as
// success exactly like its string form.
func privateLinkResponseError(response map[string]interface{}) error {
	if response == nil {
		return nil
	}
	raw, ok := response["Code"]
	if !ok || raw == nil {
		return nil
	}
	code := privateLinkResponseCode(raw)
	switch strings.ToLower(code) {
	case "", "200", "0", "success", "ok":
		return nil
	}
	return tea.NewSDKError(map[string]interface{}{
		"statusCode": 200,
		"code":       code,
		"message":    fmt.Sprintf("%v; response: %v", response["Message"], response),
	})
}

// privateLinkResponseCode normalises a response Code to text so a numeric
// success code (0 or 200) carries the same meaning as its string form.
func privateLinkResponseCode(raw interface{}) string {
	switch value := raw.(type) {
	case string:
		return strings.TrimSpace(value)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(value), 'f', -1, 32)
	case int:
		return strconv.Itoa(value)
	case int64:
		return strconv.FormatInt(value, 10)
	case int32:
		return strconv.FormatInt(int64(value), 10)
	default:
		return strings.TrimSpace(fmt.Sprint(raw))
	}
}

func privateLinkRegion(request map[string]interface{}, client *tfclient.AliyunClient) {
	if _, ok := request["RegionId"]; !ok && client.RegionId != "" {
		request["RegionId"] = client.RegionId
	}
}

// privateLinkRetryPolicy selects the shared policy by action shape: reads/list
// are idempotent, Delete is an idempotent write, and Create (no ClientToken) is a
// non-idempotent write that must not be retried after an uncertain outcome. Every
// action also retries the contract's transient business codes; those retries are
// bounded by the operation deadline carried by the call context, and cancellation
// stops them at once.
func privateLinkRetryPolicy(action string) helper.RetryPolicy {
	switch {
	case strings.HasPrefix(action, "Create"):
		return helper.NonIdempotentWritePolicy().WithExtraCodes(privateLinkCreateTransientCodes...)
	case strings.HasPrefix(action, "Delete"):
		return helper.DefaultWritePolicy().WithActionTimeoutRetries().WithExtraCodes(privateLinkDeleteTransientCodes...)
	case strings.HasPrefix(action, "List"):
		return helper.DefaultReadPolicy().WithActionTimeoutRetries().WithExtraCodes(privateLinkListTransientCodes...)
	default:
		return helper.DefaultReadPolicy().WithActionTimeoutRetries()
	}
}

// CallAction issues one CR RPC action with the shared retry policy and an operation
// timeout, then logs the exchange. The single operation context bounds both the
// retry wait and every attempt's HTTP round trip, so an expired budget cancels
// the in-flight request instead of letting it run on. Each attempt is a single
// context-bound transport call (no SDK auto-retry); the request map is
// form-encoded by the transport, and a JSON-style array parameter is a
// pre-marshalled string.
func (s *PrivateLinkService) CallAction(ctx context.Context, action string, request map[string]interface{}) (map[string]interface{}, error) {
	privateLinkRegion(request, s.client)
	response, err := helper.RetryWithPolicy(ctx, 0, privateLinkRetryPolicy(action), func() (map[string]interface{}, error) {
		resp, callErr := s.client.RpcPostWithContext(ctx, privateLinkProduct, privateLinkAPIVersion, action, map[string]interface{}{}, request)
		if callErr != nil {
			return resp, callErr
		}
		return resp, privateLinkResponseError(resp)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

// CreatePrivateLinkEndpointService creates the endpoint service of a module and
// returns its ServiceId. When the create response carries no usable ServiceId or
// the write outcome is unknown, the service identity is reconciled from the
// module's endpoint service list so the applied write is not left orphaned.
func (s *PrivateLinkService) CreatePrivateLinkEndpointService(ctx context.Context, instanceId, moduleName string) (string, error) {
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"ModuleName": moduleName,
	}
	response, err := s.CallAction(ctx, "CreatePrivateLinkEndpointService", request)
	if err == nil {
		serviceId, readErr := privateLinkResponseRequiredString(response, "ServiceId")
		if readErr == nil {
			return serviceId, nil
		}
		err = fmt.Errorf("CreatePrivateLinkEndpointService returned no usable ServiceId: %w", readErr)
	} else if !privateLinkCreateOutcomeUnknown(ctx, err) {
		return "", err
	}
	serviceId, reconcileErr := s.reconcilePrivateLinkEndpointServiceId(ctx, instanceId, moduleName)
	if reconcileErr != nil {
		return "", fmt.Errorf("the CreatePrivateLinkEndpointService outcome is unknown (%v); %w", err, reconcileErr)
	}
	return serviceId, nil
}

// privateLinkCreateOutcomeUnknown reports whether a Create failure leaves the
// write outcome unknown, so the created identity must be reconciled instead of
// treating the error as a definite rejection. A decodable HTTP 408 is as
// ambiguous as an undecodable one: the gateway may have executed the request
// before answering with a timeout, so the same status must reconcile either way.
func privateLinkCreateOutcomeUnknown(ctx context.Context, err error) bool {
	if err == nil {
		return false
	}
	if privateLinkHasErrorCode(err, privateLinkCreateRejectedCodes...) {
		return false
	}
	if privateLinkErrorHTTPStatus(err) == http.StatusRequestTimeout {
		return true
	}
	return tfclient.RpcWriteOutcomeUnknown(ctx, err, privateLinkCreateRejectedCodes...)
}

// privateLinkErrorHTTPStatus returns the HTTP status carried by an RPC error, or
// 0 when the error does not expose one.
func privateLinkErrorHTTPStatus(err error) int {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		break
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		return tea.IntValue(sdkErr.StatusCode)
	}
	var statusErr interface{ HTTPStatusCode() int }
	if stderrors.As(err, &statusErr) {
		return statusErr.HTTPStatusCode()
	}
	return 0
}

// privateLinkErrorCode returns the business code carried by an RPC error, or an
// empty string when the response could not be decoded to one.
func privateLinkErrorCode(err error) string {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		break
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		return strings.TrimSpace(tea.StringValue(sdkErr.Code))
	}
	var codedErr interface{ ErrorCode() string }
	if stderrors.As(err, &codedErr) {
		return strings.TrimSpace(codedErr.ErrorCode())
	}
	return ""
}

// privateLinkEndpointServiceAbsent reports whether an endpoint service call
// error is the contract's documented not-found answer for the addressed
// instance or endpoint service: the decodable 404 business codes
// Instance.NotFound and EndpointService.NotFound only. Any other code, and a
// response without a decodable business code at all, stays an error so neither
// a gateway 404 nor an unrelated NotFound-suffixed code can drop live state.
func privateLinkEndpointServiceAbsent(err error) bool {
	code := privateLinkErrorCode(err)
	return code == "Instance.NotFound" || code == "EndpointService.NotFound"
}

// reconcilePrivateLinkEndpointServiceId reads back the endpoint service of a
// module after an ambiguous create. The API allows at most one endpoint service
// per module on an instance, so a single matching entry is that identity. The
// create may apply shortly after its response was lost and the list may lag
// behind, so a missed lookup is retried by the shared read executor within the
// operation budget; every other failure fails fast with its own error.
func (s *PrivateLinkService) reconcilePrivateLinkEndpointServiceId(ctx context.Context, instanceId, moduleName string) (string, error) {
	reconcileCtx := ctx
	var (
		mu        sync.Mutex
		attempts  int
		serviceId string
		lastErr   error
	)
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return stderrors.Is(err, errPrivateLinkEndpointServiceNotVisible)
	})
	err := helper.Retry(reconcileCtx, 0, policy, func() error {
		id, found, lookupErr := s.findPrivateLinkEndpointServiceId(reconcileCtx, instanceId, moduleName)
		mu.Lock()
		defer mu.Unlock()
		attempts++
		switch {
		case lookupErr != nil:
			lastErr = lookupErr
		case !found:
			lastErr = fmt.Errorf("%w: no endpoint service for module %s was found on instance %s", errPrivateLinkEndpointServiceNotVisible, moduleName, instanceId)
		default:
			serviceId = id
			lastErr = nil
		}
		return lastErr
	})
	mu.Lock()
	defer mu.Unlock()
	if err == nil {
		return serviceId, nil
	}
	if privateLinkErrorIs(err, context.Canceled) || privateLinkErrorIs(err, context.DeadlineExceeded) || privateLinkErrorIs(lastErr, context.Canceled) || privateLinkErrorIs(lastErr, context.DeadlineExceeded) {
		return "", fmt.Errorf("%w: no endpoint service for module %s became visible on instance %s after %d ListPrivateLinkEndpointServices attempts before the operation budget expired: %w", errPrivateLinkEndpointServiceUnresolved, moduleName, instanceId, attempts, err)
	}
	return "", fmt.Errorf("%w: reconciling the endpoint service of module %s on instance %s after %d ListPrivateLinkEndpointServices attempts failed: %w", errPrivateLinkEndpointServiceReconcileFailed, moduleName, instanceId, attempts, err)
}

// findPrivateLinkEndpointServiceId looks the module endpoint service up in the
// instance list. Only an entry whose ModuleName echo equals the requested module
// proves that it belongs to that module; an entry without an echo cannot be
// attributed and is never adopted. Several entries for one module are reported
// as ambiguous instead of picking one of them.
func (s *PrivateLinkService) findPrivateLinkEndpointServiceId(ctx context.Context, instanceId, moduleName string) (string, bool, error) {
	objects, err := s.ListPrivateLinkEndpointServices(ctx, instanceId)
	if err != nil {
		return "", false, errs.WrapErrorf(err, errs.DefaultErrorMsg, privateLinkEndpointServiceTypeName, "ListPrivateLinkEndpointServices", errs.AlibabaCloudSdkGoERROR)
	}
	matched := make([]string, 0, 1)
	unattributed := make([]string, 0, 1)
	for _, object := range objects {
		serviceId := privateLinkString(object["ServiceId"])
		if serviceId == "" {
			continue
		}
		switch privateLinkString(object["ModuleName"]) {
		case moduleName:
			matched = append(matched, serviceId)
		case "":
			unattributed = append(unattributed, serviceId)
		}
	}
	switch {
	case len(matched) == 1:
		return matched[0], true, nil
	case len(matched) > 1:
		return "", false, fmt.Errorf("%w: instance %s has %d endpoint services for module %s: %s", errPrivateLinkEndpointServiceAmbiguous, instanceId, len(matched), moduleName, strings.Join(matched, ", "))
	case len(unattributed) > 0:
		return "", false, fmt.Errorf("%w: instance %s lists endpoint services without a ModuleName echo: %s; none of them can be proven to belong to module %s", errPrivateLinkEndpointServiceUnattributed, instanceId, strings.Join(unattributed, ", "), moduleName)
	default:
		return "", false, nil
	}
}

// DescribePrivateLinkEndpointService reads one terminal node service by its
// "instance_id:service_id" id. A missing instance or service is reported as
// NotFound so the caller removes it from state.
func (s *PrivateLinkService) DescribePrivateLinkEndpointService(ctx context.Context, id string) (map[string]interface{}, error) {
	parts, err := parsePrivateLinkEndpointServiceID(id)
	if err != nil {
		return nil, err
	}
	request := map[string]interface{}{
		"InstanceId": parts[0],
		"ServiceId":  parts[1],
	}
	response, err := s.CallAction(ctx, "GetPrivateLinkEndpointService", request)
	if err != nil {
		if privateLinkEndpointServiceAbsent(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("CR PrivateLinkEndpointService", id), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetPrivateLinkEndpointService", errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// DeletePrivateLinkEndpointService deletes one terminal node service. A confirmed
// NotFound means the service is already gone, so the delete is idempotent. The
// delete precondition guard rejects a service that is already being deleted
// with a 400 InvalidParameter; the DELETING status proves that condition, so
// the call is treated as already in progress and the caller's wait-for-gone
// converges instead of failing inside the delete window.
func (s *PrivateLinkService) DeletePrivateLinkEndpointService(ctx context.Context, id string) error {
	parts, err := parsePrivateLinkEndpointServiceID(id)
	if err != nil {
		return err
	}
	request := map[string]interface{}{
		"InstanceId": parts[0],
		"ServiceId":  parts[1],
	}
	if _, err := s.CallAction(ctx, "DeletePrivateLinkEndpointService", request); err != nil {
		if privateLinkEndpointServiceAbsent(err) {
			return nil
		}
		if code := privateLinkErrorCode(err); code == "InvalidParameter" || strings.HasPrefix(code, "InvalidParameter.") {
			if object, getErr := s.DescribePrivateLinkEndpointService(ctx, id); getErr == nil && privateLinkString(object["Status"]) == privateLinkStatusDeleting {
				return nil
			}
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeletePrivateLinkEndpointService", errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// PrivateLinkEndpointServiceStatusRefreshFunc polls the terminal node service
// status. NotFound maps to the empty status so a wait-for-gone delete terminates;
// any fail status is reported as an error.
func (s *PrivateLinkService) PrivateLinkEndpointServiceStatusRefreshFunc(ctx context.Context, id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribePrivateLinkEndpointService(ctx, id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		status := fmt.Sprint(object["Status"])
		for _, failState := range failStates {
			if status == failState {
				return object, status, fmt.Errorf("CR PrivateLinkEndpointService %s reached status %s", id, status)
			}
		}
		return object, status, nil
	}
}

// ListPrivateLinkEndpointServices returns every terminal node service of an
// instance, following NextToken to the last page.
func (s *PrivateLinkService) ListPrivateLinkEndpointServices(ctx context.Context, instanceId string) ([]map[string]interface{}, error) {
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"MaxResults": privateLinkListPageSize,
	}
	items := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	tokens := make(map[string]struct{})
	for {
		response, err := s.CallAction(ctx, "ListPrivateLinkEndpointServices", copyPrivateLinkRequest(request))
		if err != nil {
			if privateLinkHasErrorCode(err, "Instance.NotFound") {
				return nil, errs.WrapErrorf(errs.NotFoundErr("CR Instance", instanceId), errs.NotFoundMsg, response)
			}
			return nil, err
		}
		page, err := privateLinkListItems(response, "Services")
		if err != nil {
			return nil, err
		}
		for _, item := range page {
			serviceId := privateLinkString(item["ServiceId"])
			if serviceId == "" {
				return nil, fmt.Errorf("ListPrivateLinkEndpointServices returned an item without a non-empty ServiceId: %v", item)
			}
			if _, dup := seen[serviceId]; dup {
				continue
			}
			seen[serviceId] = struct{}{}
			items = append(items, item)
		}
		next, err := privateLinkNextToken(response)
		if err != nil {
			return nil, err
		}
		if next == "" {
			return items, nil
		}
		if _, repeated := tokens[next]; repeated {
			return nil, fmt.Errorf("ListPrivateLinkEndpointServices returned a repeated NextToken %q", next)
		}
		tokens[next] = struct{}{}
		request["NextToken"] = next
	}
}

// privateLinkListItems extracts a list container, treating a missing or null value
// as an empty page and a non-array value as contract drift.
func privateLinkListItems(response map[string]interface{}, key string) ([]map[string]interface{}, error) {
	raw, ok := response[key]
	if !ok || raw == nil {
		return nil, nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected %s response type %T", key, raw)
	}
	items := make([]map[string]interface{}, 0, len(list))
	for _, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("unexpected %s element type %T", key, v)
		}
		items = append(items, item)
	}
	return items, nil
}

// privateLinkNextToken reads a pagination token, rejecting a non-string value
// instead of reading it as the last page and dropping the remaining results.
func privateLinkNextToken(response map[string]interface{}) (string, error) {
	if response == nil {
		return "", nil
	}
	raw, ok := response["NextToken"]
	if !ok || raw == nil {
		return "", nil
	}
	token, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("unexpected NextToken type %T in a paginated response", raw)
	}
	return token, nil
}

func copyPrivateLinkRequest(source map[string]interface{}) map[string]interface{} {
	clone := make(map[string]interface{}, len(source))
	for k, v := range source {
		clone[k] = v
	}
	return clone
}

func privateLinkString(raw interface{}) string {
	if raw == nil {
		return ""
	}
	if v, ok := raw.(string); ok {
		return v
	}
	return fmt.Sprint(raw)
}

// privateLinkResponseRequiredString reads a required string from a create
// response. A missing or non-string value is an error instead of a silently empty
// identity.
func privateLinkResponseRequiredString(response map[string]interface{}, key string) (string, error) {
	if response == nil {
		return "", fmt.Errorf("response is empty; expected %s", key)
	}
	value, ok := response[key].(string)
	if !ok || value == "" {
		return "", fmt.Errorf("expected a non-empty string %s, got %T %v", key, response[key], response[key])
	}
	return value, nil
}

// privateLinkStringList maps an array response field to a []string. A missing or
// null value yields nil; a non-array value is contract drift.
func privateLinkStringList(raw interface{}) ([]string, error) {
	if raw == nil {
		return nil, nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected list response type %T", raw)
	}
	values := make([]string, 0, len(list))
	for _, v := range list {
		values = append(values, privateLinkString(v))
	}
	return values, nil
}

// privateLinkInt64 converts a timestamp response value to int64. The RPC decoder
// yields json numbers as float64; a missing value yields 0.
func privateLinkInt64(raw interface{}) int64 {
	switch v := raw.(type) {
	case nil:
		return 0
	case float64:
		return int64(v)
	case float32:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case string:
		if v == "" {
			return 0
		}
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0
		}
		return parsed
	default:
		parsed, err := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		if err != nil {
			return 0
		}
		return parsed
	}
}

func privateLinkEndpointServiceID(instanceId, serviceId string) string {
	escape := func(value string) string {
		return helper.EscapeColons(strings.ReplaceAll(value, "\\", "\\\\"))
	}
	return escape(instanceId) + ":" + escape(serviceId)
}

func parsePrivateLinkEndpointServiceID(id string) ([]string, error) {
	for i := 0; i < len(id); i++ {
		if id[i] != '\\' {
			continue
		}
		i++
		if i >= len(id) || (id[i] != '\\' && id[i] != ':') {
			return nil, errs.WrapError(fmt.Errorf("Invalid Resource Id %s. A backslash must escape another backslash or a colon", id))
		}
	}
	return helper.ParseResourceIdWithEscaped(id, 2)
}
