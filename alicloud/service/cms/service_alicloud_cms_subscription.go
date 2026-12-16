package cms

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// SubscriptionService carries the resource-scoped calls of the Cms 2024-03-30
// event subscription. It owns its client instead of extending the CloudMonitor
// service type, so the subscription can live in the Cms product package.
type SubscriptionService struct {
	client *connectivity.AliyunClient
}

func NewSubscriptionService(client *connectivity.AliyunClient) *SubscriptionService {
	return &SubscriptionService{client: client}
}

// errSubscriptionNotFound marks the contract-level Cms ResourceNotFound. The
// resource only clears state for this signal; a bare 404 without the documented
// code, or a null payload, stays an error.
var errSubscriptionNotFound = stderrors.New("the specified Cms subscription is not found")

func subscriptionPathID(id string) string {
	return strings.ReplaceAll(url.PathEscape(id), ":", "%3A")
}

// subscriptionJoinID builds the composite state and import ID
// <workspace>:<subscription_id>. Each component is URL-path encoded with colons
// percent-encoded, so the raw separator is never ambiguous: a workspace or id
// containing a colon cannot shift the split. The composite id keeps the import
// block self-contained, because GetSubscription answers a request without the
// workspace query with InvalidParameterValue instead of resolving the id alone.
func subscriptionJoinID(workspace, subscriptionId string) string {
	return subscriptionPathID(workspace) + ":" + subscriptionPathID(subscriptionId)
}

// subscriptionSplitID decodes the composite <workspace>:<subscription_id> ID
// built by subscriptionJoinID. ok is false when the value has no separator, or
// when a component is empty or cannot be URL-path decoded.
func subscriptionSplitID(stateID string) (workspace, subscriptionId string, ok bool) {
	parts := strings.SplitN(stateID, ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	workspace, workspaceErr := url.PathUnescape(parts[0])
	subscriptionId, subscriptionErr := url.PathUnescape(parts[1])
	if workspaceErr != nil || subscriptionErr != nil || workspace == "" || subscriptionId == "" {
		return "", "", false
	}
	return workspace, subscriptionId, true
}

func subscriptionNotFound(err error) bool {
	return stderrors.Is(err, errSubscriptionNotFound)
}

// IsSubscriptionNotFound reports whether err is the contract-level absence
// signal returned by DescribeSubscription.
func IsSubscriptionNotFound(err error) bool {
	return subscriptionNotFound(err)
}

func subscriptionIsResourceNotFound(err error) bool {
	switch typed := err.(type) {
	case *tea.SDKError:
		return tea.IntValue(typed.StatusCode) == http.StatusNotFound && tea.StringValue(typed.Code) == "ResourceNotFound"
	case *errs.ComplexError:
		return subscriptionIsResourceNotFound(typed.Cause)
	}
	return false
}

// DescribeSubscription fetches one Cms 2024-03-30 event subscription. The
// workspace query parameter is optional on the API; it is forwarded when the
// caller has it so that workspace-scoped subscriptions resolve consistently.
// The caller's context carries the operation deadline shared by the request,
// its retries and the polling loops: the SDK automatic retry is disabled so the
// only request of one attempt leaves this loop, which checks the context before
// every attempt and every backoff. Each request runs inside the operation
// context, so the deadline and an early cancellation both abort the HTTP
// exchange that is already on the wire.
func (s *SubscriptionService) DescribeSubscription(ctx context.Context, id, workspace string) (object map[string]interface{}, err error) {
	client := s.client
	action := fmt.Sprintf("/subscriptions/%s", subscriptionPathID(id))
	query := make(map[string]*string)
	if workspace != "" {
		query["workspace"] = helper.StringPointer(workspace)
	}

	var response map[string]interface{}
	wait := subscriptionBackoff(ctx)
	for {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		response, err = client.RoaWithContext(ctx, "GET", "Cms", "2024-03-30", action, query, nil, nil)
		if err == nil {
			break
		}
		if subscriptionIsResourceNotFound(err) {
			logs.AddDebug(action, response, query)
			return nil, errSubscriptionNotFound
		}
		// Retry throttled reads within the same operation context, including bare
		// 429 responses without a Throttling code: subscriptionRetryable cannot
		// see that status. The poll continues with another read request.
		if !subscriptionRetryable(err) && !subscriptionThrottled(err) {
			logs.AddDebug(action, response, query)
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		if !wait() {
			return nil, ctx.Err()
		}
	}
	logs.AddDebug(action, response, query)

	rawSubscription, exists := response["subscription"]
	if !exists {
		return nil, errs.WrapErrorf(
			fmt.Errorf("the response does not contain $.subscription"),
			errs.FailedGetAttributeMsg, id, "$.subscription", response,
		)
	}
	subscription, ok := rawSubscription.(map[string]interface{})
	if !ok {
		// The documented success response always carries the subscription object.
		// A null or non-object payload is off-contract and must not clear state.
		return nil, errs.WrapErrorf(
			fmt.Errorf("unexpected $.subscription payload type %T", rawSubscription),
			errs.FailedGetAttributeMsg, id, "$.subscription", response,
		)
	}
	// subscriptionName is required and is the only member that proves the
	// payload is a usable resource. An empty object, or one without a name,
	// must not be flattened into state where the required argument would be
	// written as empty while the identity is backfilled from the request.
	if name, _ := subscription["subscriptionName"].(string); name == "" {
		return nil, errs.WrapErrorf(
			fmt.Errorf("the response does not contain a usable $.subscription.subscriptionName"),
			errs.FailedGetAttributeMsg, id, "$.subscription.subscriptionName", response,
		)
	}
	return subscription, nil
}

// subscriptionRetryable reports whether one attempt may be retried. Transport
// failures carry no service status and count as retryable, but the caller still
// gates them by verb: a replayable verb (PUT/DELETE) retries them, while a
// non-replayable Create is never resent. The service errors retried by the
// provider keep their existing classification.
func subscriptionRetryable(err error) bool {
	if err == nil {
		return false
	}
	var transportErr *connectivity.RoaTransportError
	if stderrors.As(err, &transportErr) {
		return true
	}
	return helper.NeedRetry(err) // retry-guard:ignore classification predicate inside the bounded, verb-gated subscriptionResource.roaCall loop; helper.RetryWithPolicy cannot express the non-replayable-Create and unknown-write semantics this loop implements
}

// subscriptionUnknownWriteSuffix marks a write whose outcome cannot be known:
// a request aborted by the operation context may already have been processed by
// the service, and a transport failure, a server-side error or a response that
// could not be decoded can also follow an accepted request whose response was
// lost. A definitive client-side rejection is not reported as unknown.
func subscriptionUnknownWriteSuffix(ctx context.Context, err error, detail string) string {
	if !subscriptionWriteOutcomeUnknown(ctx, err) {
		return ""
	}
	return " The server-side result of the write is unknown." + detail
}

// subscriptionWriteOutcomeUnknown reports whether a failed write may still have
// been applied. A response that arrived with a success status but could not be
// decoded (a truncated or malformed body) proves nothing about the server-side
// result, and neither does a transport failure; only a 4xx answer that the
// gateway generated before processing the request is a definitive rejection.
// A throttling answer is not such proof for a non-replayable Create: the first
// attempt may already have been accepted before a later one was throttled, so
// the outcome stays unknown rather than being treated as definitively unapplied.
func subscriptionWriteOutcomeUnknown(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return true
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		status := tea.IntValue(sdkErr.StatusCode)
		// A 5xx answer or an unfollowed redirect does not prove the request was rejected.
		if status >= http.StatusInternalServerError || (status >= http.StatusMultipleChoices && status < http.StatusBadRequest) {
			return true
		}
		// A throttling rejection does not prove the write was not applied: the
		// subscription may already exist from an earlier accepted attempt.
		if subscriptionThrottled(err) {
			return true
		}
		// Any other service answer is a definitive client-side rejection.
		return false
	}
	// Only failures after a request was sent and decode failures carry an
	// unknown outcome. Endpoint, credential and proxy configuration failures
	// happen before any request and are definitive client-side errors.
	var transportErr *connectivity.RoaTransportError
	var decodeErr *connectivity.RoaResponseDecodeError
	return stderrors.As(err, &transportErr) || stderrors.As(err, &decodeErr)
}

// subscriptionThrottled reports whether the service rejected the request for
// rate limiting. It is used to retry idempotent reads and replayable writes,
// where resending is safe. It is not a proof that a non-replayable Create was
// never processed: the first attempt may already have been accepted before a
// later one was throttled, so a Create is never resent on this classification.
// Only the 429 status the gateway returns, or one of the two throttling codes
// the Cms gateway uses, qualifies; a word such as "Throttling" inside an unknown
// 4xx code does not. A 5xx answer may follow a request the service already
// accepted, so it is never treated as throttling.
func subscriptionThrottled(err error) bool {
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		return false
	}
	status := tea.IntValue(sdkErr.StatusCode)
	if status >= http.StatusInternalServerError {
		return false
	}
	if status == http.StatusTooManyRequests {
		return true
	}
	switch tea.StringValue(sdkErr.Code) {
	case "Rejected.Throttling", "Throttling":
		return true
	}
	return false
}

func subscriptionSleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func subscriptionBackoff(ctx context.Context) func() bool {
	attempt := 0
	return func() bool {
		delay := time.Duration(attempt)*2*time.Second + 3*time.Second
		attempt++
		return subscriptionSleep(ctx, delay) == nil
	}
}
