package apig

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/tidwall/sjson"
)

type Service struct {
	client *tfclient.AliyunClient
}

func NewService(client *tfclient.AliyunClient) *Service {
	return &Service{client: client}
}

// DescribeApigHttpApi <<< Encapsulated get interface for Apig HttpApi.

func (s *Service) DescribeApigHttpApi(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	httpApiId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/http-apis/%s", httpApiId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"DatabaseError.RecordNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("HttpApi", id), errs.NotFoundMsg, err)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	code, _ := jsonpath.Get("$.code", response)
	if helper.InArray(fmt.Sprint(code), []string{"DatabaseError.RecordNotFound"}) {
		return object, errs.WrapErrorf(errs.NotFoundErr("HttpApi", id), errs.NotFoundMsg, response)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigHttpApiStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigHttpApiStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigHttpApi)
}

func (s *Service) ApigHttpApiStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigHttpApi >>> Encapsulated.

// DescribeApigDomain <<< Encapsulated get interface for Apig Domain.

func (s *Service) DescribeApigDomain(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	domainId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/domains/%s", domainId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if response == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Domain", id), errs.NotFoundMsg, response)
	}
	code, _ := jsonpath.Get("$.code", response)
	if helper.InArray(fmt.Sprint(code), []string{"DatabaseError.RecordNotFound"}) {
		return object, errs.WrapErrorf(errs.NotFoundErr("Domain", id), errs.NotFoundMsg, response)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigDomainStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigDomainStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigDomain)
}

func (s *Service) ApigDomainStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigDomain >>> Encapsulated.

// DescribeApigGateway <<< Encapsulated get interface for Apig Gateway.

func (s *Service) DescribeApigGateway(id string) (object map[string]interface{}, err error) {
	return s.describeApigGatewayWithTimeout(id, time.Minute)
}

func (s *Service) DescribeApigGatewayWithDeadline(id string, deadline time.Time) (object map[string]interface{}, err error) {
	return s.describeApigGatewayWithTimeout(id, time.Until(deadline))
}

func gatewayApigNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*errs.ComplexError); ok {
		if e.Err != nil && strings.HasPrefix(e.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return gatewayApigNotFoundError(e.Cause)
	}
	if e, ok := err.(*tea.SDKError); ok {
		code := tea.StringValue(e.Code)
		return tea.IntValue(e.StatusCode) == http.StatusNotFound ||
			code == "NotFound.GatewayNotFound" || code == "Conflict.GatewayIsDeleted"
	}
	if errs.IsExpectedErrors(err, []string{"NotFound.GatewayNotFound", "Conflict.GatewayIsDeleted"}) {
		return true
	}
	if e, ok := err.(interface{ HttpStatus() int }); ok {
		return e.HttpStatus() == http.StatusNotFound
	}
	return false
}

func (s *Service) describeApigGatewayWithTimeout(id string, timeout time.Duration) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	gatewayId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/gateways/%s", gatewayId)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// The retry callback records the latest RoaGet response under mu. A
	// deadline-expired RetryContext can return while an abandoned attempt is
	// still in flight (SDK grace period); that attempt must never race with the
	// caller reading the response after the loop, and the retry result stays
	// the authoritative error so a late success cannot mask a timeout.
	var responseMu sync.Mutex
	var lastResponse map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.RetryContext(ctx, timeout, func() *retry.RetryError { // retry-guard:ignore pre-gate describe loop; SDK-transport + provider retry composition pinned by unit tests
		resp, apiErr := client.RoaGet("APIG", "2024-03-27", action, query, nil, nil) // retry-guard:ignore pre-gate describe loop; SDK-transport + provider retry composition pinned by unit tests
		responseMu.Lock()
		lastResponse = resp
		responseMu.Unlock()

		if apiErr != nil {
			if gatewayApigNotFoundError(apiErr) {
				return retry.NonRetryableError(apiErr)
			}
			if helper.NeedRetry(apiErr) { // retry-guard:ignore legacy predicate kept in the re-threaded retry loop; retry composition pinned by unit tests
				wait()
				return retry.RetryableError(apiErr)
			}
			return retry.NonRetryableError(apiErr)
		}
		return nil
	})
	responseMu.Lock()
	response = lastResponse
	responseMu.Unlock()
	logs.AddDebug(action, response, request)
	code, _ := jsonpath.Get("$.code", response)
	if helper.InArray(fmt.Sprint(code), []string{"NotFound.GatewayNotFound", "Conflict.GatewayIsDeleted"}) {
		return object, errs.WrapErrorf(errs.NotFoundErr("Gateway", id), errs.NotFoundMsg, response)
	}
	if err != nil {
		if gatewayApigNotFoundError(err) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Gateway", id), errs.NotFoundMsg, response)
		}
		if ctx.Err() != nil {
			err = errors.Join(err, ctx.Err())
		}
		return object, errs.WrapError(err)
	}
	if response == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Gateway", id), errs.NotFoundMsg, response)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) DescribeGatewayQueryAvailableInstances(d *schema.ResourceData) (object map[string]interface{}, err error) {
	return s.DescribeGatewayQueryAvailableInstancesByID(d.Id(), 1*time.Minute)
}

const (
	// gatewayRenewalPageSize requests a whole page of BssOpenApi results; 300
	// is the documented maximum for QueryAvailableInstances.
	gatewayRenewalPageSize = 300
)

// DescribeGatewayQueryAvailableInstancesByID queries the billing attributes of one
// instance from BssOpenApi. Every reported page is walked because the InstanceIDs
// filter is not guaranteed to be honoured; the walk ends on an empty page or a
// matching short page, and retryTimeout bounds it as a whole so no page count is
// assumed. An empty or incomplete result is retried within retryTimeout because
// BssOpenApi may not expose a freshly created instance yet, while a request error
// is always returned as is instead of being reported as a missing instance.
func (s *Service) DescribeGatewayQueryAvailableInstancesByID(id string, retryTimeout time.Duration) (object map[string]interface{}, err error) {
	return s.describeGatewayQueryAvailableInstancesByIDWithPost(id, retryTimeout, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		return s.client.RpcPostWithContextAndEndpoint(ctx, "BssOpenApi", "2017-12-14", "QueryAvailableInstances", nil, request, endpoint)
	})
}

func (s *Service) DescribeGatewayQueryAvailableInstancesByIDWithDeadline(id string, deadline time.Time) (object map[string]interface{}, err error) {
	return s.describeGatewayQueryAvailableInstancesByIDWithPost(id, time.Until(deadline), func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		return s.client.RpcPostWithContextAndEndpoint(ctx, "BssOpenApi", "2017-12-14", "QueryAvailableInstances", nil, request, endpoint)
	})
}

// describeGatewayQueryAvailableInstancesByIDWithPost carries the lookup. The
// request call is passed in so the renewal unit tests can drive the retry policy
// of this path without reaching the real endpoint. Only a completed walk that
// ends without the billing record of the gateway (or an explicit
// missing-instance answer from BssOpenApi) returns ErrGatewayRenewalInstanceAbsent
// so the caller can treat it as an attribute-level absence; a view-level failure
// (permission or endpoint class) returns ErrGatewayRenewalViewUnavailable, which
// the Read reports as a failed lookup; a budget exhausted
// while the traversal is still incomplete fails the lookup instead, so the
// renewal values in state are never reported as refreshed on a partial view.
func (s *Service) describeGatewayQueryAvailableInstancesByIDWithPost(id string, retryTimeout time.Duration, post func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error)) (object map[string]interface{}, err error) {
	client := s.client
	// InstanceIDs is kept as the cheap server-side filter, but the response is
	// matched by InstanceID and every page is walked because the filter is not
	// guaranteed to be honoured.
	action := "QueryAvailableInstances"
	if retryTimeout <= 0 {
		// A lookup that never started cannot claim the billing record is absent:
		// the traversal is incomplete, so the exhausted budget is reported as a
		// lookup failure and the renewal values in state keep their old provenance
		// instead of looking refreshed.
		return nil, errs.WrapErrorf(context.DeadlineExceeded, "BssOpenApi QueryAvailableInstances for apig gateway %s had no read budget left before the lookup started", id)
	}

	// The walk is bounded by the caller's overall budget instead of an arbitrary
	// page count, so a result set of any size is still searched completely.
	deadline := time.Now().Add(retryTimeout)
	ctx, cancel := context.WithTimeout(context.Background(), retryTimeout)
	defer cancel()
	// instanceAbsent records whether the last attempt ended because a completed
	// walk found no billing record for the gateway, so that answer is reported as
	// ErrGatewayRenewalInstanceAbsent instead of a failed lookup. A walk stopped
	// by the deadline is deliberately not counted: it never completed, so the
	// caller must see a failed lookup rather than an absence.
	//
	// helper.RetryWithPolicy runs the attempt closure in its own goroutine and
	// abandons it at the budget deadline, so the closure may still be running
	// after the retry call below returns. The flag is therefore guarded by a
	// mutex, and the closure owns every other value it touches: the request,
	// the response and the matched instance are per-attempt locals that this
	// goroutine never reads, so an abandoned attempt cannot race with the
	// classification below. The debug log moved inside the closure for the same
	// reason — it only prints the attempt's own locals.
	instanceAbsent := false
	var instanceAbsentMutex sync.Mutex
	setInstanceAbsent := func(v bool) {
		instanceAbsentMutex.Lock()
		defer instanceAbsentMutex.Unlock()
		instanceAbsent = v
	}
	readInstanceAbsent := func() bool {
		instanceAbsentMutex.Lock()
		defer instanceAbsentMutex.Unlock()
		return instanceAbsent
	}

	var instance map[string]interface{}
	instance, err = gatewayRenewalBssRetry(ctx, retryTimeout, client.IsInternationalAccount(), gatewayRenewalReadPolicy, func(ctx context.Context, endpoint string) (map[string]interface{}, error) {
		setInstanceAbsent(false)
		request := map[string]interface{}{
			"InstanceIDs": id,
			"PageSize":    gatewayRenewalPageSize,
			"ProductCode": "apigateway",
		}
		var totalCount int
		walked := 0
		for page := 1; ; page++ {
			request["PageNum"] = page
			response, postErr := post(ctx, endpoint, request)
			if postErr != nil {
				// The shared retry policy classifies the raw request error, so it is
				// returned as is: NotApplicable stays non-retryable under the policy
				// and gatewayRenewalBssRetry decides the endpoint failover on it.
				return nil, postErr
			}
			logs.AddDebug(action, response, request)

			var instance map[string]interface{}
			var entries []interface{}
			var found bool
			var pageErr error
			instance, entries, totalCount, found, pageErr = gatewayRenewalInstancePage(id, response)
			if pageErr != nil {
				return nil, fmt.Errorf("%w: %w", pageErr, errGatewayRenewalRetryable)
			}
			if found {
				return instance, nil
			}
			walked += len(entries)
			// An empty page is the contract-free end of the result set.
			if len(entries) == 0 {
				break
			}
			// TotalCount is only honoured once the walk has passed more than one
			// page worth of results and the accumulated count matches it exactly,
			// so a stale or bogus total can never cut the walk short.
			if totalCount > gatewayRenewalPageSize && walked == totalCount && len(entries) < gatewayRenewalPageSize {
				break
			}
			// A total that never ends must not keep the provider paging past the
			// caller's budget. The walk is incomplete here, so the exhausted budget
			// is reported as a lookup failure instead of an attribute-level
			// absence: a renewal value kept in state must not look refreshed when
			// the billing view was never fully traversed.
			if !time.Now().Before(deadline) {
				return nil, fmt.Errorf("BssOpenApi QueryAvailableInstances response does not contain apig gateway %s within %d result(s) after %d page(s), stopped at the %s deadline: %w", id, totalCount, page, retryTimeout, errGatewayRenewalRetryable)
			}
		}
		setInstanceAbsent(true)
		return nil, fmt.Errorf("BssOpenApi QueryAvailableInstances response does not contain apig gateway %s within %d result(s): %w", id, totalCount, errGatewayRenewalRetryable)
	})
	if err != nil {
		// A completed walk that ends without the billing record, or an explicit
		// missing-instance answer from BssOpenApi, is an attribute-level absence:
		// the caller keeps the renewal values already in state and the read
		// continues. An incomplete traversal — a budget that ran out mid-walk or
		// before the first page — is a failed lookup, because a partial view of
		// the billing records must not be reported as "no record exists".
		if readInstanceAbsent() || gatewayRenewalInstanceMissingError(err) {
			return nil, ErrGatewayRenewalInstanceAbsent
		}
		// A view-level failure — the caller may not see the billing view at all,
		// or the endpoint never answered a decodable page — says nothing about
		// whether the record exists, so it is reported with the view-unavailable
		// sentinel instead of a plain lookup failure: the Read fails on it, and
		// the convergence wait of a renewal write classifies it as final instead
		// of replaying it. The sentinel wraps the
		// provider-wrapped cause so the transport-level diagnosis stays reachable
		// through errors.As/Is.
		if gatewayRenewalViewUnavailableError(err) {
			return nil, fmt.Errorf("%w: %w", ErrGatewayRenewalViewUnavailable, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return instance, nil
}

// gatewayRenewalBssRetry runs one BssOpenApi renewal operation under the shared
// retry policy in two segments: the default endpoint first, and then — for a
// domestic account whose domestic answer is NotApplicable — one segment against
// the international endpoint with the remaining budget. NotApplicable carries no
// retryable class under the policy, so each segment makes exactly one request for
// it and the failover itself stays a single switch; a NotApplicable from the
// international endpoint is returned as final, otherwise the same request would
// be replayed against the same endpoint until the whole budget is gone.
func gatewayRenewalBssRetry(ctx context.Context, timeout time.Duration, isInternationalAccount bool, policy helper.RetryPolicy, call func(ctx context.Context, endpoint string) (map[string]interface{}, error)) (map[string]interface{}, error) {
	// The call receives the shared operation context, so it stops with the same
	// deadline and its requests keep the caller's cancellation boundary.
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return call(ctx, "")
	})
	if err == nil || isInternationalAccount || !errs.IsExpectedErrors(gatewayRenewalErrorCause(err), []string{"NotApplicable"}) {
		return response, err
	}
	remaining := timeout
	if deadline, ok := ctx.Deadline(); ok {
		remaining = time.Until(deadline)
	}
	return helper.RetryWithPolicy(ctx, remaining, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return call(ctx, config.BssOpenAPIEndpointInternational)
	})
}

// gatewayRenewalWait bounds the legacy backoff closure by the caller's context.
func gatewayRenewalWait(ctx context.Context, wait func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		wait()
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// gatewayRenewalBusyCodes carries the BssOpenApi transient busy codes. The CRM
// error catalogue marks SystemBusyError as transient even though the transport
// answers it with HTTP 400, so neither the shared transport-status classes nor
// a transport 4xx terminal check classify it on its own; the renewal policies
// add the codes as RetryClassCustom instead.
var gatewayRenewalBusyCodes = []string{"SystemBusy", "SystemBusyError"}

// gatewayRenewalStatusCodes carries the SetRenewal refusal that BssOpenApi
// answers with HTTP 400 ResourceStatusError while the billed instance is still
// in an initial state (Creating/Releasing). The CRM contract for SetRenewal
// requires the instance to have left those states, so a create tail that
// reaches the renewal write before the billing view converges must replay the
// call within the write budget instead of failing the apply after the gateway
// itself was already created. Only the write policy
// carries the code: QueryAvailableInstances never answers it, and the read
// path keeps classifying transport 4xx as final.
var gatewayRenewalStatusCodes = []string{"ResourceStatusError"}

// ErrGatewayRenewalInstanceAbsent reports that BssOpenApi has no billing record
// for the gateway after the caller's read budget was spent on a completed walk
// (or BssOpenApi explicitly answered that the instance is missing). It is an
// attribute-level absence: the renewal values already in state stay untouched and
// the read keeps going with the remaining attributes instead of failing
// wholesale. A budget that cut the walk short before the result set was fully
// traversed is a lookup failure instead, so this sentinel is reserved for
// traversals that actually completed without the record.
var ErrGatewayRenewalInstanceAbsent = errors.New("BssOpenApi QueryAvailableInstances reports no billing record for the apig gateway within the read budget")

// ErrGatewayRenewalViewUnavailable reports that the BssOpenApi billing view of
// the gateway could not be queried at all — a permission refusal or a
// transport-level failure — as opposed to a completed walk without the record
// (ErrGatewayRenewalInstanceAbsent). Such an answer says nothing about whether
// the billing record exists, so it is reported as a failed lookup: the Read
// fails with it instead of reporting a successful refresh behind unrefreshed
// renewal state, and a failed renewal write
// confirmation fails the apply as well, because the write happened but could
// not be verified. The sentinel wraps the original error so the transport-level
// cause stays diagnosable.
var ErrGatewayRenewalViewUnavailable = errors.New("BssOpenApi QueryAvailableInstances is unavailable for the apig gateway: the billing view could not be queried")

// gatewayRenewalViewUnavailableError reports the QueryAvailableInstances
// failures that are about the view, not the record: permission refusals and
// transport-level endpoint failures (which the read policy already retried
// until its own budget gave up). A deadline that cut the walk short and a
// malformed page stay failed lookups — an incomplete traversal must never be
// reported as refreshed state — and unknown business
// codes stay failed lookups as well.
func gatewayRenewalViewUnavailableError(err error) bool {
	if err == nil {
		return false
	}
	cause := gatewayRenewalErrorCause(err)
	if errors.Is(cause, context.DeadlineExceeded) {
		return false
	}
	// Endpoint-level failures: after the read budget gives up on a persistent
	// transport error the view is still unknown, so the failure is about the
	// view and the Read reports it instead of continuing behind unrefreshed
	// state.
	switch helper.ClassifyRetryError(cause, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	}
	// Rejections the transport layer answers identically on every replay: a
	// signed RPC redirect (ErrRpcRejectedResponse) and an undecodable body
	// answered with transport 4xx never converge into a record answer.
	if errors.Is(cause, tfclient.ErrRpcRejectedResponse) {
		return true
	}
	var unreadable *tfclient.UnreadableResponseError
	if errors.As(cause, &unreadable) && unreadable.StatusCode >= 400 && unreadable.StatusCode < 500 {
		return true
	}
	// Permission refusals, in both shapes BssOpenApi uses: a transport 401/403
	// and an HTTP 200 business response whose code says the caller may not see
	// the billing view. CRM-declared refusal codes (NotAuthorized, InvalidOwner)
	// arrive without a transport status but share the same admit-caller
	// semantics, so they take the same view-unavailable classification. NotApplicable answers that the billing view is not
	// applicable to this caller — an endpoint/account-level unavailability, for
	// example an international account answering the domestic endpoint — which
	// gatewayRenewalBssRetry has already failed over by the time this classifier
	// runs, so a final NotApplicable is the same view-unavailable shape and is
	// reported the same way. Other business codes
	// (parameter defects) stay failed lookups.
	if sdkErr, ok := cause.(*tea.SDKError); ok {
		code := tea.StringValue(sdkErr.Code)
		switch {
		case strings.HasPrefix(code, "Forbidden."),
			code == "NoPermission", code == "Unauthorized",
			code == "NotAuthorized", code == "InvalidOwner",
			code == "NotApplicable":
			return true
		}
		if sdkErr.StatusCode != nil {
			status := *sdkErr.StatusCode
			if status == 401 || status == 403 {
				return true
			}
		}
	}
	return false
}

// gatewayRenewalInstanceMissingCodes carries the BssOpenApi codes that report the
// billed instance as absent. A renewal write issued right after the gateway exists
// can still observe them because the billing record is not visible to BssOpenApi
// yet, so the create tail of the write replays them inside its short window. On the read path they are not retryable at all, so the
// lookup answers with the ErrGatewayRenewalInstanceAbsent sentinel and the caller
// keeps the renewal values already in state instead of retrying them into a bare
// budget deadline. A plain update fails the write on them
// with the business error preserved.
var gatewayRenewalInstanceMissingCodes = []string{"ResourceNotExists", "InstanceNotFound", "NotFound.GatewayNotFound"}

// gatewayRenewalInstanceMissingError reports whether err says the billed instance
// is absent. An InvalidParameter only counts when BssOpenApi spells the missing
// record out in the message ("... unreleased resources"; both observed wordings,
// "without unreleased resources." and "The InstanceIDs you provided do not have
// unreleased resources.", share that tail), because a plain InvalidParameter is a
// request defect that replaying the same request cannot fix.
func gatewayRenewalInstanceMissingError(err error) bool {
	if err == nil {
		return false
	}
	cause := gatewayRenewalErrorCause(err)
	if errs.IsExpectedErrors(cause, gatewayRenewalInstanceMissingCodes) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(cause, &sdkErr) {
		if tea.StringValue(sdkErr.Code) == "InvalidParameter" && strings.Contains(strings.ToLower(tea.StringValue(sdkErr.Message)), "unreleased resources") {
			return true
		}
	}
	return false
}

// errGatewayRenewalRetryable marks a BssOpenApi renewal answer that carries no
// retryable API code but must still be replayed within the caller's budget:
// a completed walk that ended without the billing record, a malformed
// QueryAvailableInstances page, or a walk stopped by the deadline.
// gatewayRenewalDomainRetryable classifies the marker as domain-transient under
// the shared retry policy, so the retry loop keeps the same semantics the
// legacy retry.RetryableError answers had. It is wrapped alongside its cause
// with %w, so errors.Is still matches the marker while errors.As keeps seeing
// the underlying answer (for example an undecodable 5xx response).
var errGatewayRenewalRetryable = errors.New("BssOpenApi renewal lookup must be retried within the caller's budget")

// gatewayRenewalDomainRetryable reports the BssOpenApi answers that carry no
// retryable API code or transport status but must still be retried within the
// caller's budget: the answers marked errGatewayRenewalRetryable and an
// undecodable response body answered with HTTP 5xx. The missing-billing-record
// answers are deliberately absent: an explicit missing-instance answer is not
// transient, so the lookup hands it to its caller — which answers the
// ErrGatewayRenewalInstanceAbsent sentinel on it — instead of replaying it
// until the budget is spent.
func gatewayRenewalDomainRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errGatewayRenewalRetryable) {
		return true
	}
	var unreadable *tfclient.UnreadableResponseError
	if errors.As(gatewayRenewalErrorCause(err), &unreadable) && unreadable.StatusCode >= 500 {
		return true
	}
	return false
}

// gatewayRenewalReadPolicy retries the BssOpenApi renewal lookup: the shared
// read policy plus the CRM busy codes and the domain-transient answers, all as
// RetryClassCustom so they keep being retried until the caller's read budget
// is spent. NotApplicable stays non-retryable so gatewayRenewalBssRetry can
// decide the endpoint failover on it, and the missing-billing-record answers
// stay non-retryable as well: the lookup returns them to its caller, which
// answers the ErrGatewayRenewalInstanceAbsent sentinel on them, so the read
// keeps the stored renewal values instead of retrying them into a bare
// budget deadline.
var gatewayRenewalReadPolicy = helper.DefaultReadPolicy().
	WithExtraCodes(gatewayRenewalBusyCodes...).
	WithExtraRetryable(gatewayRenewalDomainRetryable)

// gatewayRenewalCreateTailWindow bounds how long the SetRenewal write may keep
// replaying terminal refusals right after the gateway was created: the billing view of a just-created instance needs a short convergence
// window, which the update budget supplies on the create tail only. Plain
// updates pass a zero window instead, so their terminal refusals fail the write
// with the business error preserved.
const gatewayRenewalCreateTailWindow = 2 * time.Minute

// gatewayRenewalTerminalRefusal reports the SetRenewal answers that reject the
// write outright: the instance-state refusal (ResourceStatusError) and the
// missing-billing-record answers. Both were introduced as always-retryable
// custom classes, which kept a persistent refusal replaying until the whole
// update budget was spent; they are now replayed only
// inside the create-tail window of the write policy.
func gatewayRenewalTerminalRefusal(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsExpectedErrors(gatewayRenewalErrorCause(err), gatewayRenewalStatusCodes) {
		return true
	}
	return gatewayRenewalInstanceMissingError(err)
}

// gatewayRenewalWriteDomainRetryable carries the BssOpenApi-domain answers of
// the SetRenewal write that stay retryable for the whole write budget. Unlike
// the lookup domain classifier it excludes the missing-billing-record answers:
// for the write those are terminal refusals, replayed only
// inside the create-tail window, while the lookup keeps retrying them until its
// own budget decides.
func gatewayRenewalWriteDomainRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errGatewayRenewalRetryable) {
		return true
	}
	var unreadable *tfclient.UnreadableResponseError
	if errors.As(gatewayRenewalErrorCause(err), &unreadable) && unreadable.StatusCode >= 500 {
		return true
	}
	return false
}

// gatewayRenewalWritePolicy carries the retry policy of the SetRenewal write:
// the CRM transient busy codes stay retryable for the whole write budget, the
// terminal refusals are replayed only until terminalRetryUntil — a create tail
// passes the short billing-visibility window (gatewayRenewalCreateTailWindow) while a plain update passes a zero time so the refusal
// fails the write with the business error preserved instead of burning the
// whole update budget on it — and the remaining
// domain-transient answers stay retryable for the whole budget.
func gatewayRenewalWritePolicy(terminalRetryUntil time.Time) helper.RetryPolicy {
	return helper.DefaultWritePolicy().
		WithExtraCodes(gatewayRenewalBusyCodes...).
		WithExtraRetryable(func(err error) bool {
			return gatewayRenewalTerminalRefusal(err) && time.Now().Before(terminalRetryUntil)
		}).
		WithExtraRetryable(gatewayRenewalWriteDomainRetryable)
}

// gatewayRenewalTotalCount reads the TotalCount of a QueryAvailableInstances
// response. A missing or unparsable value is reported as 0 so the caller keeps
// the single-page behaviour instead of failing the whole read.
func gatewayRenewalTotalCount(response map[string]interface{}) int {
	raw, err := jsonpath.Get("$.Data.TotalCount", response)
	if err != nil || raw == nil {
		return 0
	}
	switch value := raw.(type) {
	case float64:
		return int(value)
	case int:
		return value
	case int64:
		return int(value)
	case json.Number:
		// TotalCount can be json.Number or float64 depending on the transport decoder.
		total, convErr := value.Int64()
		if convErr != nil {
			return 0
		}
		return int(total)
	case string:
		total, convErr := strconv.Atoi(strings.TrimSpace(value))
		if convErr != nil {
			return 0
		}
		return total
	}
	return 0
}

// gatewayRenewalInstancePage extracts the target entry from one
// QueryAvailableInstances page. found=false with err=nil means the page is
// well-formed but does not contain the target, so the caller walks the next page.
// A response that is missing Data.InstanceList is NOT a well-formed empty page:
// a wildcard path cannot tell a missing key from a present empty list, so the key
// is read directly and its absence is reported as a malformed page, which the
// caller treats as a retryable failure instead of the end of the result set.
func gatewayRenewalInstancePage(id string, response map[string]interface{}) (instance map[string]interface{}, entries []interface{}, totalCount int, found bool, err error) {
	if response == nil {
		return nil, nil, 0, false, fmt.Errorf("empty response returned by the BssOpenApi QueryAvailableInstances API for apig gateway %s", id)
	}
	totalCount = gatewayRenewalTotalCount(response)

	data, _ := response["Data"].(map[string]interface{})
	if data == nil {
		return nil, nil, totalCount, false, fmt.Errorf("unexpected BssOpenApi QueryAvailableInstances response for apig gateway %s: Data is %v", id, response["Data"])
	}
	raw, present := data["InstanceList"]
	if !present || raw == nil {
		return nil, nil, totalCount, false, fmt.Errorf("failed to get attribute $.Data.InstanceList for apig gateway %s: the response does not carry the InstanceList key, so the billing view cannot be confirmed", id)
	}
	instances, ok := raw.([]interface{})
	if !ok {
		return nil, nil, totalCount, false, fmt.Errorf("unexpected BssOpenApi QueryAvailableInstances response for apig gateway %s: InstanceList is %v", id, raw)
	}
	for _, rawInstance := range instances {
		entry, ok := rawInstance.(map[string]interface{})
		if !ok {
			return nil, instances, totalCount, false, fmt.Errorf("unexpected BssOpenApi QueryAvailableInstances instance entry for apig gateway %s: %v", id, rawInstance)
		}
		// The InstanceIDs filter is not guaranteed to be honoured, so the entry
		// must match the gateway being refreshed instead of trusting list order.
		if fmt.Sprint(entry["InstanceID"]) == id {
			return entry, instances, totalCount, true, nil
		}
	}
	return nil, instances, totalCount, false, nil
}

// gatewayRenewalConverged reports whether the BssOpenApi view of the renewal
// settings already matches the values requested by SetRenewal. Renewal duration
// and its unit are only meaningful for AutoRenewal.
func gatewayRenewalConverged(renewalRaw map[string]interface{}, expected map[string]interface{}) bool {
	expectedStatus, ok := expected["RenewalStatus"]
	if !ok {
		return true
	}
	if fmt.Sprint(renewalRaw["RenewStatus"]) != fmt.Sprint(expectedStatus) {
		return false
	}
	if fmt.Sprint(expectedStatus) != "AutoRenewal" {
		return true
	}
	if expectedPeriod, ok := expected["RenewalPeriod"]; ok && fmt.Sprint(renewalRaw["RenewalDuration"]) != fmt.Sprint(expectedPeriod) {
		return false
	}
	if expectedUnit, ok := expected["RenewalPeriodUnit"]; ok && fmt.Sprint(renewalRaw["RenewalDurationUnit"]) != fmt.Sprint(expectedUnit) {
		return false
	}
	return true
}

// gatewayRenewalQueryErrorIsFinal reports whether a failed renewal lookup will
// still fail when it is replayed. BssOpenApi can return permission and parameter
// failures in an HTTP 200 business response, so their codes must be classified in
// addition to transport 4xx statuses. Answers the shared read retry policy would
// still retry — the CRM transient busy codes, the transport 5xx and timeout
// classes — must not end the wait, and neither may a billing record that is not
// visible yet (the ErrGatewayRenewalInstanceAbsent sentinel and the raw
// missing-instance answers, matched before the classifier below). Unknown
// business codes keep waiting; only explicit terminal codes and transport
// 4xx statuses stop the convergence wait.
func gatewayRenewalQueryErrorIsFinal(err error) bool {
	if err == nil {
		return false
	}
	// A view-level failure replayed by the convergence wait never converges:
	// the permission or endpoint condition that produced it answers identically
	// on every replay, so the wait returns the original error instead of
	// spending the whole Update budget on it. The Read
	// path fails on this sentinel as well: a billing view that cannot be
	// queried says nothing about the renewal settings, so the refresh reports
	// the failure instead of continuing behind unrefreshed state; after a renewal write the sentinel fails the apply, because
	// the write happened but could not be verified.
	if errors.Is(err, ErrGatewayRenewalViewUnavailable) {
		return true
	}
	// A billing record that is not visible yet must not end the wait. The
	// lookup answers the explicit missing-instance codes with the
	// ErrGatewayRenewalInstanceAbsent sentinel instead of retrying them itself, so both the sentinel and a raw missing-instance
	// answer are classified here: the convergence wait keeps replaying the
	// query until the record becomes visible or the Update budget is spent.
	if errors.Is(err, ErrGatewayRenewalInstanceAbsent) || gatewayRenewalInstanceMissingError(err) {
		return false
	}
	cause := gatewayRenewalErrorCause(err)
	if helper.ClassifyRetryError(cause, gatewayRenewalReadPolicy.ExtraRetryable) != helper.RetryClassNonRetryable {
		return false
	}
	if errs.IsExpectedErrors(cause, []string{"NotApplicable"}) {
		return true
	}
	// Rejections the transport layer answers identically on every replay are
	// final as well: a signed RPC redirect (ErrRpcRejectedResponse, 3xx) and an
	// undecodable response body answered with transport 4xx would be classified
	// NonRetryable here but are not tea.SDKError, so without these checks the
	// wait would replay them until the whole Update budget is spent and only
	// surface the 4xx/3xx semantics inside the timeout wrapper. 5xx undecodable bodies stay retryable per gatewayRenewalDomainRetryable.
	if errors.Is(cause, tfclient.ErrRpcRejectedResponse) {
		return true
	}
	var unreadable *tfclient.UnreadableResponseError
	if errors.As(cause, &unreadable) && unreadable.StatusCode >= 400 && unreadable.StatusCode < 500 {
		return true
	}
	if sdkErr, ok := cause.(*tea.SDKError); ok {
		code := tea.StringValue(sdkErr.Code)
		if strings.HasPrefix(code, "Forbidden.") || strings.HasPrefix(code, "InvalidParameter") ||
			strings.HasPrefix(code, "MissingParameter") || code == "NoPermission" || code == "Unauthorized" {
			return true
		}
		if sdkErr.StatusCode != nil {
			status := *sdkErr.StatusCode
			return status >= 400 && status < 500
		}
	}
	return false
}

// gatewayRenewalErrorCause unwraps the provider error wrapper so the retry and
// error-code classifiers can inspect the original BssOpenApi error.
func gatewayRenewalErrorCause(err error) error {
	if e, ok := err.(*errs.ComplexError); ok && e.Cause != nil {
		return e.Cause
	}
	return err
}

func waitForGatewayRenewalConvergence(id string, expected map[string]interface{}, timeout time.Duration, wait func(), describe func() (map[string]interface{}, error)) error {
	deadline := time.Now().Add(timeout)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	for {
		renewalRaw, err := describe()
		if err == nil {
			if gatewayRenewalConverged(renewalRaw, expected) {
				return nil
			}
		} else if gatewayRenewalQueryErrorIsFinal(err) {
			// A final lookup error never converges, so return the original error
			// instead of replaying it until the Update budget expires.
			return fmt.Errorf("failed to query the renewal settings of apig gateway %s after SetRenewal: %w", id, err)
		}
		if time.Now().After(deadline) {
			if err != nil {
				if ctx.Err() != nil {
					err = errors.Join(err, ctx.Err())
				}
				return fmt.Errorf("timeout waiting for the renewal settings of apig gateway %s to converge: expected %v, but the last query failed: %w", id, expected, err)
			}
			if ctx.Err() != nil {
				return fmt.Errorf("timeout waiting for the renewal settings of apig gateway %s to converge: expected %v: %w", id, expected, ctx.Err())
			}
			return fmt.Errorf("timeout waiting for the renewal settings of apig gateway %s to converge: expected %v, but observed status %q, renewal duration %v, renewal duration unit %q", id, expected, renewalRaw["RenewStatus"], renewalRaw["RenewalDuration"], renewalRaw["RenewalDurationUnit"])
		}
		gatewayRenewalWait(ctx, wait)
	}
}

func (s *Service) ApigGatewayStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigGatewayStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigGateway)
}

func (s *Service) ApigGatewayStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		object["chargeType"] = convertApigGatewaydatachargeTypeResponse(object["chargeType"])
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigGateway >>> Encapsulated.

// apigRetryCall runs one APIG API call inside the retry window the caller
// reserved for it. The retry result stays the authoritative error, and the
// response of the latest attempt is recorded under a mutex: a
// deadline-expired RetryContext can return while an abandoned attempt is still
// in flight (SDK grace period), and that attempt must never race with the
// caller reading the response after the loop, nor overwrite the loop's timeout
// with a late success.
func apigRetryCall(ctx context.Context, deadline time.Time, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	// The write is skipped before it is sent when the shared budget is already
	// exhausted, instead of being issued on an expired context: RetryContext
	// can race its expired timer with the first attempt, and the SDK transports
	// do not carry the context, so an issued request cannot be cancelled.
	if remaining := time.Until(deadline); remaining <= 0 {
		return nil, errs.WrapError(context.DeadlineExceeded)
	}
	if err := ctx.Err(); err != nil {
		return nil, errs.WrapError(err)
	}
	var responseMu sync.Mutex
	var lastResponse map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err := retry.RetryContext(ctx, time.Until(deadline), func() *retry.RetryError { // retry-guard:ignore master's write loops re-threaded onto the shared update deadline; retry composition pinned by unit tests
		response, apiErr := call()
		responseMu.Lock()
		lastResponse = response
		responseMu.Unlock()
		if apiErr != nil {
			if helper.NeedRetry(apiErr) { // retry-guard:ignore legacy predicate kept in the re-threaded retry loop; retry composition pinned by unit tests
				wait()
				return retry.RetryableError(apiErr)
			}
			return retry.NonRetryableError(apiErr)
		}
		return nil
	})
	responseMu.Lock()
	defer responseMu.Unlock()
	return lastResponse, err
}

// SetResourceTags <<< Encapsulated tag function for Apig.
func (s *Service) SetResourceTags(d *schema.ResourceData, resourceType string, deadlines ...time.Time) error {
	if d.HasChange("tags") {
		deadline := time.Now().Add(d.Timeout(schema.TimeoutUpdate))
		if len(deadlines) > 0 {
			deadline = deadlines[0]
		}
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		var action string
		var err error
		client := s.client
		var request map[string]interface{}
		var response map[string]interface{}
		query := make(map[string]*string)
		body := make(map[string]interface{})

		added, removed := tags.ParsingTags(d)
		removedTagKeys := make([]string, 0)
		for _, v := range removed {
			if !tags.IgnoredTags(v, "") {
				removedTagKeys = append(removedTagKeys, v)
			}
		}
		if len(removedTagKeys) > 0 {
			action = fmt.Sprintf("/v1/tags")
			request = make(map[string]interface{})
			query = make(map[string]*string)
			body = make(map[string]interface{})
			query["ResourceId"] = helper.StringPointer(convert.ConvertListToJsonString(convert.ExpandSingletonToList(d.Id())))
			query["RegionId"] = helper.StringPointer(client.RegionId)
			query["TagKey"] = helper.StringPointer(convert.ConvertListToJsonString(convert.ConvertListStringToListInterface(removedTagKeys)))
			query["ResourceType"] = helper.StringPointer(resourceType)
			body = request
			response, err = apigRetryCall(ctx, deadline, func() (map[string]interface{}, error) {
				return client.RoaDelete("APIG", "2024-03-27", action, query, nil, nil, true) // retry-guard:ignore master's tag loop re-threaded onto the shared update deadline; two-stage budget pinned by unit tests
			})
			logs.AddDebug(action, response, request)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

		}

		if len(added) > 0 {
			action = fmt.Sprintf("/v1/tags")
			request = make(map[string]interface{})
			query = make(map[string]*string)
			body = make(map[string]interface{})

			count := 1
			tagsMaps := make([]map[string]interface{}, 0)
			for key, value := range added {
				tagsMap := make(map[string]interface{})
				tagsMap["value"] = value
				tagsMap["key"] = key
				tagsMaps = append(tagsMaps, tagsMap)
				count++
			}
			request["tag"] = tagsMaps

			request["resourceType"] = "gateway"
			jsonString := convert.ConvertObjectToJsonString(request)
			jsonString, _ = sjson.Set(jsonString, "resourceId.0", d.Id())
			_ = json.Unmarshal([]byte(jsonString), &request)

			body = request
			response, err = apigRetryCall(ctx, deadline, func() (map[string]interface{}, error) {
				return client.RoaPost("APIG", "2024-03-27", action, query, nil, body, true) // retry-guard:ignore master's tag loop re-threaded onto the shared update deadline; two-stage budget pinned by unit tests
			})
			logs.AddDebug(action, response, request)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

		}
	}

	return nil
}

// SetResourceTags >>> tag function encapsulated.

// DescribeApigEnvironment <<< Encapsulated get interface for Apig Environment.

func (s *Service) DescribeApigEnvironment(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	environmentId := id
	action := fmt.Sprintf("/v1/environments/%s", environmentId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	request["environmentId"] = id

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"NotFound.EnvironmentNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Environment", id), errs.NotFoundMsg, err)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigEnvironmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeApigEnvironment(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigEnvironment >>> Encapsulated.

// DescribeApigService <<< Encapsulated get interface for Apig Service.

func (s *Service) DescribeApigService(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	serviceId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/services/%s", serviceId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if response == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Service", id), errs.NotFoundMsg, response)
	}
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"NotFound.ServiceNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Service", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	code, _ := jsonpath.Get("$.code", response)
	if helper.InArray(fmt.Sprint(code), []string{"NotFound.ServiceNotFound"}) {
		return object, errs.WrapErrorf(errs.NotFoundErr("Service", id), errs.NotFoundMsg, response)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigServiceStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigServiceStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigService)
}

func (s *Service) ApigServiceStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigService >>> Encapsulated.

// DescribeApigPlugin <<< Encapsulated get interface for Apig Plugin.

func (s *Service) DescribeApigPlugin(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/plugins")

	gatewayTypes := []string{"API", "AI"}

	for _, gatewayType := range gatewayTypes {
		query["pageSize"] = helper.StringPointer(strconv.Itoa(helper.PageSizeLarge))
		query["pageNumber"] = helper.StringPointer("1")
		query["gatewayType"] = helper.StringPointer(gatewayType)
		for {
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(1*time.Minute, func() *retry.RetryError {
				response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, request)

			if err != nil {
				if errs.IsExpectedErrors(err, []string{"DatabaseError.RecordNotFound"}) {
					return object, errs.WrapErrorf(errs.NotFoundErr("Plugin", id), errs.NotFoundMsg, err)
				}
				return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
			}

			resp, err := jsonpath.Get("$.data.items", response)
			if err != nil {
				return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data.items", response)
			}

			for _, v := range resp.([]interface{}) {
				if fmt.Sprint(v.(map[string]interface{})["pluginId"]) == id {
					return v.(map[string]interface{}), nil
				}
			}

			if len(resp.([]interface{})) < helper.PageSizeLarge {
				break
			}

			pageNumber, err := strconv.Atoi(*query["pageNumber"])
			if err != nil {
				return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
			}

			query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber + 1))
		}
	}

	return nil, errs.WrapErrorf(errs.NotFoundErr("Plugin", id), errs.NotFoundMsg, response)
}

func (s *Service) ApigPluginStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigPluginStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigPlugin)
}

func (s *Service) ApigPluginStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigPlugin >>> Encapsulated.
// DescribeApigPluginClass <<< Encapsulated get interface for Apig PluginClass.

func (s *Service) DescribeApigPluginClass(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	pluginClassId := id
	action := fmt.Sprintf("/v1/plugin-classes/%s", pluginClassId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	request["pluginClassId"] = id

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"DatabaseError.RecordNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("PluginClass", id), errs.NotFoundMsg, err)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigPluginClassStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeApigPluginClass(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigPluginClass >>> Encapsulated.
// DescribeApigOperation <<< Encapsulated get interface for Apig Operation.

func (s *Service) DescribeApigOperation(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	httpApiId := parts[0]
	operationId := parts[1]
	action := fmt.Sprintf("/v1/http-apis/%s/operations/%s", httpApiId, operationId)
	request = make(map[string]interface{})
	query = make(map[string]*string)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"DatabaseError.RecordNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Operation", id), errs.NotFoundMsg, err)
		}
		return object, errs.WrapErrorf(errs.NotFoundErr("Operation", id), errs.NotFoundMsg, response)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigOperationStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeApigOperation(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigOperation >>> Encapsulated.
// DescribeApigApiAttachment <<< Encapsulated get interface for Apig ApiAttachment.

func (s *Service) DescribeApigApiAttachment(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 3, len(parts)))
	}
	httpApiId := parts[0]
	action := fmt.Sprintf("/v1/http-apis/%s/attachment", httpApiId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	query["environmentId"] = helper.StringPointer(parts[2])
	query["routeId"] = helper.StringPointer(parts[1])

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if response == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Gateway", id), errs.NotFoundMsg, err)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	currentStatus := v.(map[string]interface{})["deployStatus"]
	if currentStatus == "NotDeployed" {
		return object, errs.WrapErrorf(errs.NotFoundErr("ApiAttachment", id), errs.NotFoundMsg, response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigApiAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeApigApiAttachment(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigApiAttachment >>> Encapsulated.

// DescribeApigRoute <<< Encapsulated get interface for Apig Route.

func (s *Service) DescribeApigRoute(id string) (object map[string]interface{}, err error) {
	return s.describeApigRoute(context.Background(), id, 1*time.Minute)
}

func (s *Service) describeApigRoute(ctx context.Context, id string, timeout time.Duration) (object map[string]interface{}, err error) {
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
		return nil, err
	}
	httpApiId := parts[0]
	routeId := parts[1]
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/http-apis/%s/routes/%s", httpApiId, routeId)

	response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaWithContext(opCtx, "GET", "APIG", "2024-03-27", action, query, nil, nil)
	})
	logs.AddDebug(action, response, request)
	object, err = routeDescribeResult(id, action, response, err)
	if err != nil && IsParentApiMissing(err) && s.routeParentApiMissing(opCtx, httpApiId, time.Until(deadline)) {
		return nil, errs.WrapErrorf(errs.NotFoundErr("Route", id), errs.NotFoundMsg, response)
	}
	return object, err
}

func (s *Service) routeParentApiMissing(ctx context.Context, httpApiId string, timeout time.Duration) bool {
	if httpApiId == "" {
		return false
	}
	action := fmt.Sprintf("/v1/http-apis/%s", httpApiId)
	response, err := helper.RetryWithPolicy(ctx, s.client.GetRetryTimeout(timeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaWithContext(ctx, "GET", "APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	})
	logs.AddDebug(action, response, map[string]interface{}{})
	return IsParentApiMissing(err)
}

// routeDescribeResult classifies one DescribeApigRoute ROA result. The
// original error is kept before the empty-response check so a (nil, err) ROA
// result is never collapsed into NotFound; only an exact NotFound.RouteNotFound
// code maps to NotFound. A 404 DatabaseError.RecordNotFound stays an ordinary
// error here; DescribeApigRoute corroborates it with the parent HTTP API lookup
// before treating the route as gone. Missing, null, empty or non-object $.data
// payloads return a diagnosable error instead of panicking on a type assertion.
func routeDescribeResult(id, action string, response map[string]interface{}, err error) (map[string]interface{}, error) {
	if err != nil {
		if routeIsRouteNotFound(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("Route", id), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if response == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("empty response body"), errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}
	if v == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("missing or null $.data"), errs.FailedGetAttributeMsg, id, "$.data", response)
	}
	object, ok := v.(map[string]interface{})
	if !ok {
		return nil, errs.WrapErrorf(fmt.Errorf("unexpected $.data type %T", v), errs.FailedGetAttributeMsg, id, "$.data", response)
	}
	if len(object) == 0 {
		return nil, errs.WrapErrorf(fmt.Errorf("empty $.data object"), errs.FailedGetAttributeMsg, id, "$.data", response)
	}
	return object, nil
}

// routeSDKErrorCode returns the exact tea.SDKError Code carried by err.
// The generic errs.IsExpectedErrors also accepts code prefixes and Data
// substrings, so route classification matches the code itself.
func routeSDKErrorCode(err error) string {
	for err != nil {
		switch e := err.(type) {
		case *tea.SDKError:
			return tea.StringValue(e.Code)
		case *errs.ComplexError:
			err = e.Cause
		default:
			return ""
		}
	}
	return ""
}

func routeIsRouteNotFound(err error) bool {
	return routeSDKErrorCode(err) == "NotFound.RouteNotFound"
}

const parentApiMissingCode = "DatabaseError.RecordNotFound"

// IsRouteGone reports whether a DescribeApigRoute error is a classified route
// absence: the provider NotFound returned for an exact NotFound.RouteNotFound
// response or for a DatabaseError.RecordNotFound corroborated by the missing
// parent HTTP API, or that exact NotFound.RouteNotFound SDK code.
func IsRouteGone(err error) bool {
	return errs.IsProviderNotFound(err) || routeIsRouteNotFound(err)
}

// IsParentApiMissing reports whether err is the exact
// DatabaseError.RecordNotFound response code that GetHttpApiRoute answers when
// the parent HTTP API is missing, or that GetHttpApi answers for the missing
// parent API itself. That code alone does not prove the route is gone; callers
// must corroborate it with the parent HTTP API lookup.
func IsParentApiMissing(err error) bool {
	return routeSDKErrorCode(err) == parentApiMissingCode
}

func (s *Service) ApigRouteStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigRouteStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigRoute)
}

func (s *Service) ApigRouteStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigRoute >>> Encapsulated.

// DescribeApigAiModelProvider <<< Encapsulated get interface for Apig AiModelProvider.

func (s *Service) DescribeApigAiModelProvider(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	modelProviderId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/ai-model-providers/%s", modelProviderId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if response == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("AiModelProvider", id), errs.NotFoundMsg, response)
	}
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigAiModelProviderStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigAiModelProviderStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigAiModelProvider)
}

func (s *Service) ApigAiModelProviderStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigAiModelProvider >>> Encapsulated.

// DescribeApigPolicy <<< Encapsulated get interface for Apig Policy.

func (s *Service) DescribeApigPolicy(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	policyId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v2/policies/%s", policyId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	// Classify the error before the nil-response fallback: a transport or
	// timeout failure also leaves the response nil, and treating that as
	// absence makes Read drop a live policy from state — plan then proposes
	// rebuilding it. Only a real absence — the documented RecordNotFound code
	// or the generic SDK 404 detection, the same classification
	// resource_apig_policy_attachment.go applies — returns NotFound; every
	// other error returns as an error so the caller keeps its state.
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"DatabaseError.RecordNotFound"}) || errs.NotFoundError(err) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Policy", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if response == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Policy", id), errs.NotFoundMsg, response)
	}
	code, _ := jsonpath.Get("$.code", response)
	if helper.InArray(fmt.Sprint(code), []string{"DatabaseError.RecordNotFound"}) {
		return object, errs.WrapErrorf(errs.NotFoundErr("Policy", id), errs.NotFoundMsg, response)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

// maxPolicyListPages bounds the ListPolicies pagination: a server that keeps
// returning full pages while ignoring pageNumber, without a usable totalSize,
// must not turn the lookup into an unbounded scan.
const maxPolicyListPages = 200

// apigPolicyAttachmentState classifies how the ListPolicies lookups resolved
// a policy's attachment state, so the resource Read only clears its ForceNew
// attachment fields on positive evidence.
type apigPolicyAttachmentState int

const (
	// apigPolicyAttachmentsRead: the withAttachments variant listed the
	// policy and its attachment entries were readable.
	apigPolicyAttachmentsRead apigPolicyAttachmentState = iota
	// apigPolicyAttachmentsNone: the policy was positively established to
	// exist without attachments.
	apigPolicyAttachmentsNone
	// apigPolicyAttachmentsUnknown: the lookups support neither conclusion;
	// the caller keeps the current state instead of acting on absence.
	apigPolicyAttachmentsUnknown
)

// DescribeApigPolicyAttachments returns the attachment entries of a policy
// read from ListPolicies, because GetPolicy does not return the attachment
// fields. The policy is located by matching policyId across pages. The scan is
// always unfiltered: a gateway filter would hide the attachment entries of the
// policy that live on another gateway.
//
// withAttachments only lists policies that still have attachments, so the
// policy missing from a completed withAttachments enumeration while the
// plain list still returns it is the positive evidence that the policy
// exists without attachments (for example after an out-of-band detach).
// The filter semantics were verified read-only on 2026-11-30: for a policy
// that exists without attachments, ListPolicies with withAttachments=true
// returns an empty page (requestId 01A22C56-1325-56CA-A2BF-33BB32D9E6CC,
// also with withSystemPolicy=true, 01A22C56-AEA4-5EBD-9E60-BBEEB1F04BC3)
// while the plain list still returns the policy (requestId
// 01A22C56-3F14-5B20-ACAC-F5B8BFB93E47); the TestAccAliCloudApigPolicy_
// detachDrift case pins the same behavior end-to-end.
// Anything weaker — a matched item whose attachments field cannot be read,
// an enumeration truncated by the page cap or by a page that stopped
// covering the reported totalSize (whatever it already matched), a policy
// missing from both variants — resolves to apigPolicyAttachmentsUnknown, and
// the caller keeps the current state instead of acting on a partial or
// unverified result. The listing may report one item per attachment record of
// the policy, so the entries of every matching item are collected and
// deduplicated by their policyAttachmentId.
func (s *Service) DescribeApigPolicyAttachments(id string) (attachments []interface{}, state apigPolicyAttachmentState, err error) {
	items, complete, err := s.listApigPolicyItems(id, true)
	if err != nil {
		return nil, apigPolicyAttachmentsUnknown, err
	}
	if !complete {
		// A truncated enumeration supports no conclusion about the policy's
		// attachments, even when it already matched the policy: a partial
		// entry list would produce a partial import or a wrong replacement.
		return nil, apigPolicyAttachmentsUnknown, nil
	}
	if len(items) > 0 {
		// The withAttachments listing reports the policy — once per matching
		// item, which can be one item per attachment record — and every item
		// must carry readable attachment entries. An unreadable or empty
		// attachments field is an API anomaly that must not read as "no
		// attachments" (that would clear the state of an attached policy and
		// force its replacement).
		attachments, ok := apigPolicyAttachmentsFromItems(items)
		if !ok {
			return nil, apigPolicyAttachmentsUnknown, nil
		}
		return attachments, apigPolicyAttachmentsRead, nil
	}
	plainItems, _, err := s.listApigPolicyItems(id, false)
	if err != nil || len(plainItems) == 0 {
		return nil, apigPolicyAttachmentsUnknown, err
	}
	return nil, apigPolicyAttachmentsNone, nil
}

// apigPolicyAttachmentsFromItems collects the attachment entries of every
// matching ListPolicies item, deduplicated by policyAttachmentId. It reports
// false when an item carries no readable attachments array, an entry is not an
// object, or an entry carries no resource id.
func apigPolicyAttachmentsFromItems(items []map[string]interface{}) ([]interface{}, bool) {
	attachments := make([]interface{}, 0)
	seen := make(map[string]struct{})
	for _, item := range items {
		raw, gerr := jsonpath.Get("$.attachments", item)
		if gerr != nil || raw == nil {
			return nil, false
		}
		entries := convert.ConvertToInterfaceArray(raw)
		if len(entries) == 0 {
			return nil, false
		}
		for _, v := range entries {
			entry, ok := v.(map[string]interface{})
			if !ok {
				return nil, false
			}
			if !apigPolicyAttachmentEntryHasResourceId(entry) {
				return nil, false
			}
			key := fmt.Sprint(entry["policyAttachmentId"])
			if key != "" && key != "<nil>" {
				if _, duplicate := seen[key]; duplicate {
					continue
				}
				seen[key] = struct{}{}
			}
			attachments = append(attachments, entry)
		}
	}
	if len(attachments) == 0 {
		return nil, false
	}
	return attachments, true
}

// apigPolicyAttachmentEntryHasResourceId reports whether an attachment entry
// covers at least one non-empty resource id through either the singular or the
// list form. An entry without one is contract drift and must not read as an
// empty attachment set.
func apigPolicyAttachmentEntryHasResourceId(entry map[string]interface{}) bool {
	ids := policyAttachmentEntryResourceIds(entry)
	if len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		if id == "" || id == "<nil>" {
			return false
		}
	}
	return true
}

// apigPolicyAttachmentLookupPermissionDenied reports the ListPolicies
// failures that mean the caller may not read the attachment list at all. A
// plain refresh keeps its current attachment state on those instead of
// failing the resource over a permission its own fields do not need; every
// other error stays a failed refresh.
func apigPolicyAttachmentLookupPermissionDenied(err error) bool {
	for err != nil {
		wrapped, ok := err.(*errs.ComplexError)
		if !ok {
			break
		}
		err = wrapped.Cause
	}
	sdkErr, ok := err.(*tea.SDKError)
	if !ok {
		return false
	}
	switch code := tea.StringValue(sdkErr.Code); {
	case strings.HasPrefix(code, "Forbidden."):
		return true
	case code == "NoPermission", code == "Unauthorized", code == "NotAuthorized", code == "InvalidOwner":
		return true
	}
	return sdkErr.StatusCode != nil && (*sdkErr.StatusCode == 401 || *sdkErr.StatusCode == 403)
}

// apigPolicyListTotalSize reads the reported totalSize of a ListPolicies
// response. The field is optional in the contract: absent, null, unparsable
// or non-positive values report usable=false so the scan keeps following the
// returned page sizes instead of treating the page as the last one.
func apigPolicyListTotalSize(response map[string]interface{}) (int, bool) {
	var data map[string]interface{}
	if responseData, ok := response["data"].(map[string]interface{}); ok {
		data = responseData
	}
	total, ok := operationInt64(data["totalSize"])
	if !ok || total <= 0 {
		return 0, false
	}
	return int(total), true
}

// apigPolicyListPageVerdict decides whether a ListPolicies page closes the
// scan: stop ends the scan, and complete reports whether the page proves the
// enumeration ended. A reported totalSize is the primary completeness signal:
// while scanned items remain below it the scan keeps paging even across a page
// shorter than the requested size (the server may clamp pageSize below it),
// and a page without any item stops the scan as incomplete. Without a usable
// totalSize a short page ends the list per the paging contract and a full page
// keeps paging.
func apigPolicyListPageVerdict(itemsLen, scanned int, response map[string]interface{}) (stop, complete bool) {
	if total, hasTotal := apigPolicyListTotalSize(response); hasTotal {
		if scanned >= total {
			return true, true
		}
		return itemsLen == 0, false
	}
	if itemsLen < helper.PageSizeLarge {
		return true, true
	}
	return false, false
}

// listApigPolicyItems pages through ListPolicies and returns every item whose
// policyId matches id: the attachment-bearing listing can report a policy once
// per attachment record, so all matching items belong to the lookup.
// withAttachments selects the attachment-bearing variant of the list. complete
// reports whether the enumeration finished (the reported totalSize covered, or
// a short page at the end of the list without a usable totalSize) rather than
// being cut off by the page cap or by a page that stopped making progress, so
// a miss from a complete scan can be trusted as absence.
func (s *Service) listApigPolicyItems(id string, withAttachments bool) (matches []map[string]interface{}, complete bool, err error) {
	client := s.client
	var response map[string]interface{}
	var query map[string]*string
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/policies")
	if withAttachments {
		query["withAttachments"] = helper.StringPointer("true")
	}
	query["pageSize"] = helper.StringPointer(strconv.Itoa(helper.PageSizeLarge))
	query["pageNumber"] = helper.StringPointer("1")
	scanned := 0
	pageNumber := 1
	for pageNumber <= maxPolicyListPages {
		response, err = helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			return nil, false, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, gerr := jsonpath.Get("$.data.items", response)
		if gerr != nil {
			return nil, false, errs.WrapErrorf(gerr, errs.FailedGetAttributeMsg, id, "$.data.items", response)
		}
		if resp == nil {
			// A null items field is not the empty page that ends the list; the
			// page supports no conclusion.
			return matches, false, nil
		}
		items, ok := resp.([]interface{})
		if !ok {
			return nil, false, errs.WrapErrorf(fmt.Errorf("unexpected items type %T", resp), errs.FailedGetAttributeMsg, id, "$.data.items", response)
		}
		scanned += len(items)
		for _, v := range items {
			candidate, ok := v.(map[string]interface{})
			if !ok {
				continue
			}
			if fmt.Sprint(candidate["policyId"]) == id {
				matches = append(matches, candidate)
			}
		}
		// The reported totalSize is checked on every page (a short page alone
		// is an unreliable stop signal when the server clamps pageSize below
		// the requested size), and the page cap bounds a server that ignores
		// pageNumber without a usable totalSize. The scan stops when the
		// reported totalSize is covered; a totalSize that is absent, null,
		// unparsable or contradicts the returned page is not a completeness
		// signal, so the scan keeps following the returned page sizes.
		if stop, complete := apigPolicyListPageVerdict(len(items), scanned, response); stop {
			return matches, complete, nil
		}
		pageNumber++
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber))
	}
	// The page cap cut the scan short; a miss is not evidence of absence.
	return matches, false, nil
}

func (s *Service) ApigPolicyStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigPolicyStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigPolicy)
}

func (s *Service) ApigPolicyStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigPolicy >>> Encapsulated.

// DescribeApigSource <<< Encapsulated get interface for Apig Source.

func (s *Service) DescribeApigSource(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	sourceId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/sources/%s", sourceId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if response == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Source", id), errs.NotFoundMsg, response)
	}
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"NotFound.ServiceSourceNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Source", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	code, _ := jsonpath.Get("$.code", response)
	if helper.InArray(fmt.Sprint(code), []string{"NotFound.ServiceSourceNotFound"}) {
		return object, errs.WrapErrorf(errs.NotFoundErr("Source", id), errs.NotFoundMsg, response)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigSourceStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigSourceStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigSource)
}

func (s *Service) ApigSourceStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		getField := field
		checkOnly := strings.HasPrefix(field, "#")
		if checkOnly {
			getField = strings.TrimPrefix(field, "#")
		}
		v, err := jsonpath.Get(getField, object)
		if err != nil {
			return nil, "", errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, getField, object)
		}
		currentStatus := fmt.Sprint(v)

		if checkOnly {
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		} else if v == nil {
			return nil, "", errs.WrapErrorf(errs.Error("attribute %s is missing or null in response", field), errs.FailedGetAttributeMsg, id, field, object)
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigSource >>> Encapsulated.

// DescribeApigSecret <<< Encapsulated get interface for Apig Secret.

func (s *Service) DescribeApigSecret(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	secretId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/v1/secrets/%s", secretId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if response == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Secret", id), errs.NotFoundMsg, response)
	}
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"NotFound.Secret"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Secret", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.data", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *Service) ApigSecretStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.ApigSecretStateRefreshFuncWithApi(id, field, failStates, s.DescribeApigSecret)
}

func (s *Service) ApigSecretStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeApigSecret >>> Encapsulated.

// DescribeApigGatewayFeature <<< Encapsulated get interface for Apig Gateway Feature.
func (s *Service) DescribeApigGatewayFeature(gatewayId string, name string) (map[string]interface{}, error) {
	return s.describeApigGatewayFeatureWithTimeout(gatewayId, name, time.Minute)
}

// DescribeApigGatewayFeatureWithDeadline reads one gateway feature within the
// caller's remaining budget instead of a private 1-minute window, so a shared
// update deadline is honoured and an exhausted budget fails fast.
func (s *Service) DescribeApigGatewayFeatureWithDeadline(gatewayId string, name string, deadline time.Time) (map[string]interface{}, error) {
	return s.describeApigGatewayFeatureWithTimeout(gatewayId, name, time.Until(deadline))
}

func (s *Service) describeApigGatewayFeatureWithTimeout(gatewayId string, name string, retryTimeout time.Duration) (map[string]interface{}, error) {
	items, err := s.listApigGatewayFeaturesWithTimeout(gatewayId, retryTimeout)
	if err != nil {
		return nil, err
	}

	for _, itemRaw := range items {
		item, ok := itemRaw.(map[string]interface{})
		if !ok {
			continue
		}
		definition, ok := item["definition"].(map[string]interface{})
		if !ok {
			continue
		}
		featureName, ok := definition["name"].(string)
		if !ok || featureName != name {
			continue
		}
		valueRaw := item["value"]
		if valueRaw == nil {
			return nil, nil
		}
		value, ok := valueRaw.(string)
		if !ok {
			return nil, errs.WrapErrorf(errs.Error("gateway feature %s value is not a string", name), errs.FailedGetAttributeMsg, gatewayId, "$.data.items", items)
		}
		if value == "" {
			return nil, nil
		}
		feature := make(map[string]interface{})
		decoder := json.NewDecoder(strings.NewReader(value))
		decoder.UseNumber()
		if err := decoder.Decode(&feature); err != nil {
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayId, "$.data.items", items)
		}
		var trailing interface{}
		if err := decoder.Decode(&trailing); err != io.EOF {
			if err == nil {
				err = fmt.Errorf("gateway feature %s value contains multiple JSON values", name)
			}
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayId, "$.data.items", items)
		}
		return feature, nil
	}

	return nil, nil
}

// ListApigGatewayFeatures <<< Encapsulated list interface for Apig Gateway Feature.
func (s *Service) ListApigGatewayFeatures(gatewayId string) ([]interface{}, error) {
	return s.listApigGatewayFeaturesWithTimeout(gatewayId, time.Minute)
}

// listApigGatewayFeaturesWithTimeout bounds the feature list with the caller's
// remaining budget instead of a private 1-minute window on a background
// context, so the read cannot outlive a shared update deadline.
func (s *Service) listApigGatewayFeaturesWithTimeout(gatewayId string, retryTimeout time.Duration) ([]interface{}, error) {
	return s.listApigGatewayFeatures(gatewayId, retryTimeout, false)
}

// listApigGatewayFeaturesStrictWithTimeout rejects a response that omits the
// items array instead of projecting it as an empty list, so a resource never
// mistakes an incomplete answer for absence.
func (s *Service) listApigGatewayFeaturesStrictWithTimeout(gatewayId string, retryTimeout time.Duration) ([]interface{}, error) {
	return s.listApigGatewayFeatures(gatewayId, retryTimeout, true)
}

func (s *Service) listApigGatewayFeatures(gatewayId string, retryTimeout time.Duration, requireItems bool) ([]interface{}, error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string

	action := fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId)
	request = make(map[string]interface{})
	query = make(map[string]*string)

	if retryTimeout <= 0 {
		return nil, errs.WrapError(context.DeadlineExceeded)
	}
	ctx, cancel := context.WithTimeout(context.Background(), retryTimeout)
	defer cancel()
	var err error
	response, err = helper.RetryWithPolicy(ctx, retryTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return nil, gatewayApigFeatureListError(gatewayId, action, err)
	}
	if response == nil {
		return nil, errs.WrapErrorf(errs.Error("the gateway feature list response was empty"), errs.DefaultErrorMsg, gatewayId, action, errs.AlibabaCloudSdkGoERROR)
	}
	code, _ := jsonpath.Get("$.code", response)
	if helper.InArray(fmt.Sprint(code), []string{"NotFound.GatewayNotFound", "Conflict.GatewayIsDeleted"}) {
		return nil, errs.WrapErrorf(errs.NotFoundErr("Gateway", gatewayId), errs.NotFoundMsg, response)
	}

	dataRaw, err := jsonpath.Get("$.data", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayId, "$.data", response)
	}
	data, ok := dataRaw.(map[string]interface{})
	if !ok {
		return nil, errs.WrapErrorf(errs.Error("gateway feature response data is not an object"), errs.FailedGetAttributeMsg, gatewayId, "$.data", response)
	}
	itemsRaw, ok := data["items"]
	if !ok || itemsRaw == nil {
		if requireItems {
			return nil, errs.WrapErrorf(errs.Error("the gateway feature list response did not carry the items array"), errs.FailedGetAttributeMsg, gatewayId, "$.data.items", response)
		}
		return nil, nil
	}
	items, ok := itemsRaw.([]interface{})
	if !ok {
		return nil, errs.WrapErrorf(errs.Error("gateway feature response items is not an array"), errs.FailedGetAttributeMsg, gatewayId, "$.data.items", response)
	}

	return items, nil
}

// gatewayApigFeatureListError classifies a gateway feature list failure with
// the same strict absence predicate as the gateway read, so a plain Conflict,
// a validation error mentioning NotFound or a transport failure stays a real
// error instead of removing a live feature from state.
func gatewayApigFeatureListError(gatewayId, action string, err error) error {
	if gatewayApigNotFoundError(err) {
		return errs.WrapErrorf(errs.NotFoundErr("Gateway", gatewayId), errs.NotFoundMsg, err)
	}
	return errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, action, errs.AlibabaCloudSdkGoERROR)
}

// UpdateApigGatewayFeature <<< Encapsulated update interface for Apig Gateway Feature.
func (s *Service) UpdateApigGatewayFeature(gatewayId string, name string, value string) error {
	return s.updateApigGatewayFeatureWithTimeout(gatewayId, name, value, time.Minute)
}

// UpdateApigGatewayFeatureWithDeadline writes one gateway feature within the
// caller's remaining budget instead of a private 1-minute window, so a shared
// update deadline is honoured and the write is skipped when the budget is
// already exhausted.
func (s *Service) UpdateApigGatewayFeatureWithDeadline(gatewayId string, name string, value string, deadline time.Time) error {
	return s.updateApigGatewayFeatureWithTimeout(gatewayId, name, value, time.Until(deadline))
}

func (s *Service) updateApigGatewayFeatureWithTimeout(gatewayId string, name string, value string, retryTimeout time.Duration) error {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string

	action := fmt.Sprintf("/v1/gateways/%s/gateway-features/%s", gatewayId, name)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	request["value"] = value

	if retryTimeout <= 0 {
		return errs.WrapError(context.DeadlineExceeded)
	}
	ctx, cancel := context.WithTimeout(context.Background(), retryTimeout)
	defer cancel()
	// The write is skipped before it is sent when the shared budget is already
	// exhausted, instead of being issued on an expired context.
	if err := ctx.Err(); err != nil {
		return errs.WrapError(err)
	}
	var err error
	response, err = helper.RetryWithPolicy(ctx, retryTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RoaPut("APIG", "2024-03-27", action, query, nil, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// ListApigGatewayFeaturesWithDeadline lists the gateway features within the
// caller's remaining budget; it reuses the shared list path so the response
// and NotFound guards stay in one place.
func (s *Service) ListApigGatewayFeaturesWithDeadline(gatewayId string, deadline time.Time) ([]interface{}, error) {
	return s.listApigGatewayFeaturesStrictWithTimeout(gatewayId, time.Until(deadline))
}

// GetApigGatewayFeatureItemWithDeadline returns the raw gateway-feature item of
// one feature, including its definition and current value, or nil when the
// feature is not part of the gateway. It keeps the value as the API returns it
// instead of decoding it, so non-JSON feature values are supported.
func (s *Service) GetApigGatewayFeatureItemWithDeadline(gatewayId string, name string, deadline time.Time) (map[string]interface{}, error) {
	items, err := s.listApigGatewayFeaturesStrictWithTimeout(gatewayId, time.Until(deadline))
	if err != nil {
		return nil, err
	}
	for _, itemRaw := range items {
		item, ok := itemRaw.(map[string]interface{})
		if !ok {
			continue
		}
		definition, ok := item["definition"].(map[string]interface{})
		if !ok {
			continue
		}
		featureName, _ := definition["name"].(string)
		if featureName == name {
			return item, nil
		}
	}
	return nil, nil
}

// DescribeApigGatewayFeature >>> Encapsulated.
