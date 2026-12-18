package slb

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// The operation budget, confirm window and poll interval are variables so unit
// tests can shorten them without changing production behaviour.
var (
	listenerAclAttachmentOperationTimeout = 300 * time.Second
	listenerAclAttachmentConfirmTimeout   = 30 * time.Second
	listenerAclAttachmentPollInterval     = 3 * time.Second
)

// errListenerAclAttachmentListeningNotVisible marks a Describe response that does
// not carry the listener port yet; it is retried like a transient error.
var errListenerAclAttachmentListeningNotVisible = errors.New("listener is not visible yet")

// errListenerAclAttachmentWriteUnknown marks a write whose transport level
// error cannot prove that the request never reached the service. The caller
// reconciles the listener before deciding whether the binding is managed.
var errListenerAclAttachmentWriteUnknown = errors.New("listener ACL write outcome unknown")

// errListenerAclAttachmentNotSent marks a write that ended before any request
// was transmitted: the retry loop observed an ended context and never reached
// the transport. No state may be written for such a write, so the caller treats
// it as a refusal. It is distinct from a cancellation that happened after an
// attempt was already on the wire, which stays an unknown outcome.
var errListenerAclAttachmentNotSent = errors.New("listener ACL write was not sent")

// listenerTransientErrors are the listener level busy codes the
// Set*ListenerAttribute actions return while another change is still being
// applied. Quota, invalid ACL and IP version conflicts are not listed and fail
// fast.
var listenerTransientErrors = append(append([]string{}, errs.SlbIsBusy...), "TLSPolicyConfiguring")

// listenerAclAttachmentRpcPost is the single transport entry for the two SLB
// actions used by this resource. The actual HTTP request carries the lifecycle
// context and the SDK level retry is disabled, so a cancelled operation aborts
// the round trip instead of leaving it running in the background.
var listenerAclAttachmentRpcPost = func(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return client.RpcPostWithContext(ctx, "Slb", string(config.ApiVersion20140515), action, nil, request)
}

// listenerAclAttachmentApi is the SLB surface of the attachment lifecycle. The
// concrete implementation below wraps the provider client; keeping the surface
// explicit lets the lifecycle be exercised without a live endpoint.
type listenerAclAttachmentApi interface {
	Describe(ctx context.Context, listenerId string) (map[string]interface{}, error)
	SetAcl(ctx context.Context, listenerId, aclId, aclType string, enable bool) error
}

type listenerAclAttachmentClient struct {
	client *tfclient.AliyunClient
}

func newListenerAclAttachmentApi(client *tfclient.AliyunClient) listenerAclAttachmentApi {
	return listenerAclAttachmentClient{client: client}
}

func (a listenerAclAttachmentClient) Describe(ctx context.Context, listenerId string) (map[string]interface{}, error) {
	return describeListenerWithContext(ctx, a.client, listenerId)
}

func (a listenerAclAttachmentClient) SetAcl(ctx context.Context, listenerId, aclId, aclType string, enable bool) error {
	return updateListenerAcl(ctx, a.client, listenerId, aclId, aclType, enable)
}

// updateListenerAcl sends only the ACL related parameters of the protocol
// specific SetLoadBalancer*ListenerAttribute API, so other listener settings
// (bandwidth, health check, certificates and so on) are left untouched.
func updateListenerAcl(ctx context.Context, client *tfclient.AliyunClient, listenerId, aclId, aclType string, enable bool) error {
	parts, err := parseListenerAclListenerId(listenerId)
	if err != nil {
		return errs.WrapError(err)
	}
	action, err := listenerAttributeAction(parts[1])
	if err != nil {
		return errs.WrapErrorf(err, "invalid listener ID %s", listenerId)
	}
	port, err := parseListenerPort(parts[2])
	if err != nil {
		return errs.WrapErrorf(err, "invalid listener port in listener ID %s", listenerId)
	}
	request := map[string]interface{}{
		"RegionId":       client.RegionId,
		"LoadBalancerId": parts[0],
		"ListenerPort":   port,
	}
	if enable {
		request["AclStatus"] = "on"
		request["AclId"] = aclId
		request["AclType"] = aclType
	} else {
		request["AclStatus"] = "off"
	}

	// attempts counts the requests actually handed to the transport. It is what
	// separates a cancellation that ended the operation before anything was sent
	// from one that interrupted a request already on the wire: only the second
	// one leaves the outcome unknown. The retry helper runs the callback in its
	// own goroutine and can return while the callback is still running, so the
	// context check, the increment and the final reads share one lock.
	var attemptsMu sync.Mutex
	var attempts int
	// unknownAttempt records that at least one transmitted request ended with an
	// outcome that does not prove the service did not apply it. The retry helper
	// keeps only the last error, so an earlier unknown attempt would otherwise be
	// erased by a later rejection and the applied binding would lose its identity.
	var unknownAttempt bool
	attempted := func() bool {
		attemptsMu.Lock()
		defer attemptsMu.Unlock()
		return attempts > 0
	}
	unknownSent := func() bool {
		attemptsMu.Lock()
		defer attemptsMu.Unlock()
		return unknownAttempt
	}
	var response map[string]interface{}
	response, err = helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		attemptsMu.Lock()
		if ctxErr := ctx.Err(); ctxErr != nil {
			sent := attempts > 0
			attemptsMu.Unlock()
			if !sent {
				return nil, fmt.Errorf("%w: %v", errListenerAclAttachmentNotSent, ctxErr)
			}
			return nil, ctxErr
		}
		attempts++
		attemptsMu.Unlock()
		resp, callErr := listenerAclAttachmentRpcPost(ctx, client, action, request)
		// Only an outcome that the service did not decode as a refusal is unknown.
		// A retryable answer that is already an explicit refusal (for example a
		// throttling 4xx) must not poison the whole write.
		if callErr != nil && !isDefinitiveListenerAclWriteOutcome(callErr) && isUnknownListenerAclWriteOutcome(callErr) {
			attemptsMu.Lock()
			unknownAttempt = true
			attemptsMu.Unlock()
		}
		return resp, callErr
	}, listenerAclAttachmentOperationTimeout, isTransientListenerError)
	// The retry helper can stop before its callback ever runs (an already ended
	// context is observed by the waiting loop). That also proves that no request
	// was transmitted, so it gets the same classification as the pre-send path
	// above instead of being reconciled as an unknown write. The sentinel may
	// already be present from the callback, in which case it is not added twice.
	if err != nil && ctx.Err() != nil && !attempted() && !listenerAclErrorMatches(err, errListenerAclAttachmentNotSent) {
		err = fmt.Errorf("%w: %v", errListenerAclAttachmentNotSent, err)
	}
	// The debug log receives redacted copies: a gateway that echoes the request in
	// its response must not be able to write the signed URL (access key, signature
	// and security token) into the provider log.
	logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(request))
	if err != nil {
		wrapped := errs.WrapErrorf(err, errs.DefaultErrorMsg, listenerId, action, errs.AlibabaCloudSdkGoERROR)
		// A rejection of the last attempt does not prove that an earlier attempt,
		// whose result is unknown, was not applied. The whole write therefore stays
		// an unknown outcome and the caller reconciles it against the listener.
		if !listenerAclErrorMatches(err, errListenerAclAttachmentNotSent) && unknownSent() {
			return fmt.Errorf("%w: %v", errListenerAclAttachmentWriteUnknown, wrapped)
		}
		if isUnknownListenerAclWriteOutcome(err) {
			return fmt.Errorf("%w: %v", errListenerAclAttachmentWriteUnknown, wrapped)
		}
		return wrapped
	}
	return nil
}

// describeListenerWithContext reads the protocol specific listener attributes
// with the CRUD context: the SDK level retry stays off and the shared helper
// owns both the backoff budget and cancellation.
func describeListenerWithContext(ctx context.Context, client *tfclient.AliyunClient, listenerId string) (map[string]interface{}, error) {
	parts, err := parseListenerAclListenerId(listenerId)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	action, err := listenerAttributeDescribeAction(parts[1])
	if err != nil {
		return nil, errs.WrapErrorf(err, "invalid listener ID %s", listenerId)
	}
	port, err := parseListenerPort(parts[2])
	if err != nil {
		return nil, errs.WrapErrorf(err, "invalid listener port in listener ID %s", listenerId)
	}
	request := map[string]interface{}{
		"RegionId":       client.RegionId,
		"LoadBalancerId": parts[0],
		"ListenerPort":   port,
	}

	var object map[string]interface{}
	object, err = helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		response, err := listenerAclAttachmentRpcPost(ctx, client, action, request)
		if err != nil {
			if listenerAclListenerGone(err) {
				return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
			}
			return nil, err
		}
		logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(request))
		if value, ok := response["ListenerPort"]; !ok || strings.TrimSpace(fmt.Sprint(value)) == "" || fmt.Sprint(value) == "0" {
			return response, fmt.Errorf("%w: %s", errListenerAclAttachmentListeningNotVisible, listenerId)
		}
		return response, nil
	}, listenerAclAttachmentOperationTimeout, isTransientListenerReadError)
	if err != nil {
		return nil, err
	}
	return object, nil
}

// listenerAclLocationServiceTimeoutCode is the transient error code documented
// by the TCP listener Describe action for "Location service connection timeout.
// Please try again later.".
const listenerAclLocationServiceTimeoutCode = "LocationServiceTimeout"

// isTransientListenerReadError classifies the errors that may be retried on the
// read path. It adds the documented location service timeout of the Describe
// contract to the shared classification. The code is deliberately not added to
// the write path: no write contract documents it as transient, so a rejected
// write keeps failing fast instead of being retried on an unproven assumption.
func isTransientListenerReadError(err error) bool {
	if isTransientListenerError(err) {
		return true
	}
	return listenerAclBusinessCode(err) == listenerAclLocationServiceTimeoutCode
}

// isTransientListenerError classifies the errors that may be retried inside the
// operation budget: transport level failures, the shared SLB busy codes and a
// Describe response that does not expose the listener yet. A missing listener,
// a quota violation, an invalid ACL and an IP version conflict are terminal.
func isTransientListenerError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errListenerAclAttachmentListeningNotVisible) {
		return true
	}
	// An undecodable 5xx is a server-side failure whose payload is unusable. It is
	// retried inside the operation budget like a decoded 5xx, while an undecodable
	// 3xx or 4xx stays an explicit rejection and is never retried.
	if status, ok := listenerAclUnreadableStatus(err); ok && status >= 500 && status < 600 {
		return true
	}
	if listenerAclListenerGone(err) {
		return false
	}
	if helper.NeedRetry(err) {
		return true
	}
	code := listenerAclBusinessCode(err)
	if code == "" {
		return false
	}
	for _, busy := range listenerTransientErrors {
		if code == busy {
			return true
		}
	}
	return false
}

// listenerAclUnreadableStatus returns the HTTP status carried by an undecodable
// response error. The chain has to be walked explicitly because the provider's
// ComplexError keeps its cause in a field instead of implementing errors.Unwrap.
func listenerAclUnreadableStatus(err error) (int, bool) {
	for err != nil {
		if typed, ok := err.(*tfclient.UnreadableResponseError); ok && typed.StatusCode > 0 {
			return typed.StatusCode, true
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return 0, false
		}
	}
	return 0, false
}

// listenerAclSdkError returns the tea SDK error behind the provider's wrappers
// (the retry helper wraps once, the lifecycle wraps again) so the business code
// and message survive every layer.
func listenerAclSdkError(err error) *tea.SDKError {
	for err != nil {
		if sdkErr, ok := err.(*tea.SDKError); ok {
			return sdkErr
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			// ComplexError predates errors.Unwrap and carries its cause directly.
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return nil
		}
	}
	return nil
}

// listenerAclBusinessCode returns the SLB business code, or an empty string when
// the response carried none. An empty code must never be matched against a code
// list: the shared errs.IsExpectedErrors helper treats an empty code as a
// wildcard, which would classify an unrelated gateway rejection (for example an
// empty-bodied 403) as a known SLB result.
func listenerAclBusinessCode(err error) string {
	sdkErr := listenerAclSdkError(err)
	if sdkErr == nil {
		return ""
	}
	return strings.TrimSpace(tea.StringValue(sdkErr.Code))
}

// listenerAclListenerGone reports whether err proves that the addressed SLB load
// balancer or listener no longer exists. Only a decoded SLB business answer may
// prove it: a bare HTTP status (a gateway 404, an undecodable body) or a response
// without a business code does not show that this resource's target is gone, and
// treating such an answer as gone would drop live state on Read or report a
// successful destroy.
//
// The two Describe actions of this resource address exactly one load balancer and
// one listener port, so an entity not-found answer is scoped to those two
// entities. SLB answers it in one of two documented shapes: a business code whose
// entity part names the load balancer or the listener (for example
// InvalidLoadBalancerId.NotFound), or the generic "The specified resource does
// not exist." message returned for a listener port that no longer exists. The
// second shape is accepted only with a non-empty business code, because the same
// message without one would be indistinguishable from a route level page.
func listenerAclListenerGone(err error) bool {
	sdkErr := listenerAclSdkError(err)
	if sdkErr == nil {
		return false
	}
	code := strings.TrimSpace(tea.StringValue(sdkErr.Code))
	if code == "" {
		return false
	}
	if listenerAclMissingEntityCode(code) {
		return true
	}
	message := strings.ToLower(strings.TrimSpace(tea.StringValue(sdkErr.Message)))
	// The recorded not-found answer for the listener attribute actions is
	// InvalidParameter with "The specified resource does not exist.". The message is
	// accepted only for that code, so an unrelated business code that happens to
	// carry the same text is not treated as the disappearance of the listener.
	if strings.EqualFold(code, listenerAclMissingListenerCode) && strings.Contains(message, "the specified resource does not exist") {
		return true
	}
	if !strings.Contains(message, "loadbalancer") && !strings.Contains(message, "load balancer") && !strings.Contains(message, "listener") {
		return false
	}
	return strings.Contains(message, "does not exist") || strings.Contains(message, "not found")
}

// listenerAclMissingListenerCode is the business code the listener attribute
// actions return together with the generic "The specified resource does not
// exist." message when the addressed listener is gone.
const listenerAclMissingListenerCode = "InvalidParameter"

// listenerAclMissingEntityCode reports whether a business code is a not-found
// answer that names the load balancer or the listener. The entity part is
// compared, not just the suffix, so a route-level or unrelated not-found code
// cannot be mistaken for the disappearance of the addressed listener.
func listenerAclMissingEntityCode(code string) bool {
	lowered := strings.ToLower(strings.TrimSpace(code))
	if !strings.HasSuffix(lowered, "notfound") {
		return false
	}
	entity := strings.TrimSuffix(lowered, ".notfound")
	entity = strings.TrimSuffix(entity, "notfound")
	entity = strings.TrimPrefix(entity, "invalid")
	return strings.Contains(entity, "loadbalancer") || strings.Contains(entity, "listener")
}

// isUnknownListenerAclWriteOutcome reports whether a failed write may still have
// been applied: only transport level failures leave the result unknown. A
// business error such as AclNotExist, IpVersionConflict or a quota code proves
// that the request did not change the listener.
func isUnknownListenerAclWriteOutcome(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errListenerAclAttachmentWriteUnknown) {
		return true
	}
	cause := listenerAclErrorCause(err)
	// A response that reached the service but could not be decoded cannot prove
	// whether the write applied, so it is reconciled like a transport failure.
	// A 4xx status is the opposite: the service refused the request even though
	// its body was unreadable, so the outcome is known.
	if errors.Is(cause, tfclient.ErrUnreadableResponse) {
		return true
	}
	if errors.Is(cause, tfclient.ErrRpcRejectedResponse) {
		return false
	}
	// The shared retry helper reports an exhausted state-change budget with its
	// own timeout text. That error neither matches a transport type nor wraps the
	// deadline, but it proves only that the attempt stopped being observed: the
	// request may have reached the service.
	if cause != nil && strings.Contains(strings.ToLower(cause.Error()), "timeout while waiting for state to become") {
		return true
	}
	// A transport level failure (dial, TLS, reset or timeout) never proves that
	// the request was not applied. It is classified by type rather than by the
	// scheme dependent error message, so an http test endpoint behaves like the
	// https endpoint used in production.
	var urlErr *url.Error
	if errors.As(cause, &urlErr) {
		return true
	}
	return helper.NeedRetry(cause)
}

// isUnconfirmedListenerAclWrite reports whether a failed write may still have
// been applied: a transport level failure, an unreadable response, a write budget
// that expired, or any other error that does not prove the service refused the
// request. The parent operation context is deliberately not consulted: a parent
// deadline ends writeCtx and may abort a request that was already on the wire, so
// the planned identity still has to be kept in that case.
//
// A bare cancellation that ended the operation before any request was handed to
// the transport is a refusal: nothing was transmitted. The write path reports
// that case explicitly as errListenerAclAttachmentNotSent, so this function does
// not have to infer it from the context. A decoded service answer is checked
// first as well, because it proves the request was answered, so the terminal
// classification wins over a write budget that expired at the same moment.
// Reconciling such a rejection could otherwise adopt a pre-existing matching
// binding as the result of a refused write.
func isUnconfirmedListenerAclWrite(writeCtx context.Context, err error) bool {
	if err == nil {
		return false
	}
	if isDefinitiveListenerAclWriteOutcome(err) {
		return false
	}
	// The write helper reports an exhausted write budget as a generic timeout
	// error, so the expired budget itself is the signal that the outcome is
	// unknown. A cancelled or expired parent also ends the write context; a
	// request was already attempted in that case, so it stays unconfirmed.
	if writeCtx != nil && writeCtx.Err() != nil {
		return true
	}
	if isUnknownListenerAclWriteOutcome(err) {
		return true
	}
	// A transport level deadline that is not the write budget (a client timeout
	// derived from the same budget, for example) still leaves the outcome unknown.
	return listenerAclErrorMatches(err, context.DeadlineExceeded)
}

// isDefinitiveListenerAclWriteOutcome reports whether the outcome is known to be
// a refusal: the service answered the write with a decoded error, or an explicit
// rejection whose body could not be decoded, or the operation ended before any
// request was transmitted. All of them prove that the request was not applied. A
// 5xx answer, an unreadable 2xx body and a transport level failure stay unknown
// and are reconciled instead.
func isDefinitiveListenerAclWriteOutcome(err error) bool {
	if err == nil {
		return false
	}
	// The write error reaches this package wrapped twice (the retry helper and the
	// action wrapper), and ComplexError does not implement errors.Unwrap, so the
	// whole chain has to be walked explicitly.
	if listenerAclErrorMatches(err, tfclient.ErrRpcRejectedResponse) {
		return true
	}
	// No request reached the transport, so the service cannot have applied it.
	if listenerAclErrorMatches(err, errListenerAclAttachmentNotSent) {
		return true
	}
	sdkErr := listenerAclSdkError(err)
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

// listenerAclErrorMatches reports whether target appears in the wrapped error
// chain, including the provider's ComplexError layers that carry their cause in a
// field instead of implementing errors.Unwrap.
func listenerAclErrorMatches(err, target error) bool {
	for err != nil {
		if errors.Is(err, target) {
			return true
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return false
		}
	}
	return false
}

// listenerAclErrorCause exposes the original error behind the provider's
// ComplexError wrapper so the transport checks keep working on wrapped errors.
func listenerAclErrorCause(err error) error {
	if complexErr, ok := err.(*errs.ComplexError); ok && complexErr.Cause != nil {
		return complexErr.Cause
	}
	return err
}

// listenerAclStatus reads the AclStatus field of a Describe response. The
// Describe contract always reports it as `on` or `off`; an absent or non string
// value means the response is incomplete and can neither confirm a binding nor
// prove that access control is off.
func listenerAclStatus(object map[string]interface{}) (status string, ok bool) {
	if object == nil {
		return "", false
	}
	value, ok := object["AclStatus"].(string)
	if !ok || strings.TrimSpace(value) == "" {
		return "", false
	}
	return value, true
}

// listenerAclAttachmentConfirms reports whether the listener proves the planned
// binding: access control must be enabled, the reported member list must be
// complete, the policy group must be a member, and the reported type must match
// the plan. An omitted, unreadable or empty member list cannot prove the planned
// binding even when the single AclId field names the requested group, so a
// write or a pending marker is never settled by an incomplete response.
func listenerAclAttachmentConfirms(object map[string]interface{}, aclId, aclType string) bool {
	if object == nil {
		return false
	}
	status, ok := listenerAclStatus(object)
	if !ok || !strings.EqualFold(status, "on") {
		return false
	}
	ids, membersReported, membersComplete := listenerAclIds(object)
	if !membersReported || !membersComplete {
		return false
	}
	member := false
	for _, id := range ids {
		if id == aclId {
			member = true
			break
		}
	}
	if !member {
		return false
	}
	// While access control is on the Describe contract reports AclType. A
	// missing, empty or non-string value cannot prove that the requested type
	// took effect, so the write stays unconfirmed.
	value, ok := object["AclType"].(string)
	if !ok || strings.TrimSpace(value) == "" {
		return false
	}
	return strings.EqualFold(value, aclType)
}

// listenerAclAttachmentObserved reports whether a Describe response carries
// enough usable fields to either confirm or contradict a planned binding. A
// response without a usable status, or one that reports an enabled listener
// without a usable type, without reporting the membership at all, or with
// malformed members, is incomplete: it can neither prove nor disprove the
// planned change.
func listenerAclAttachmentObserved(object map[string]interface{}) bool {
	if object == nil {
		return false
	}
	status, ok := listenerAclStatus(object)
	if !ok {
		return false
	}
	if !strings.EqualFold(status, "on") {
		return true
	}
	if value, ok := object["AclType"].(string); !ok || strings.TrimSpace(value) == "" {
		return false
	}
	_, membersReported, membersComplete := listenerAclIds(object)
	return membersReported && membersComplete
}

// waitListenerAclAttachmentConverged reads the listener until it reports the
// planned binding, so a stale response cannot store the previous type against a
// new plan. It polls on the caller goroutine and returns converged=false when
// the operation budget ends first. The complete flag then reports whether the
// last response was usable enough to prove that the binding differs from the
// plan: an incomplete response is a pending confirmation, a complete one is a
// contradiction that must not be reported as success.
func waitListenerAclAttachmentConverged(ctx context.Context, api listenerAclAttachmentApi, listenerId, aclId, aclType string) (map[string]interface{}, bool, bool, error) {
	var last map[string]interface{}
	for {
		if err := ctx.Err(); err != nil {
			return last, false, listenerAclAttachmentObserved(last), nil
		}
		object, err := api.Describe(ctx, listenerId)
		if err != nil {
			return last, false, listenerAclAttachmentObserved(last), err
		}
		last = object
		if listenerAclAttachmentConfirms(object, aclId, aclType) {
			return last, true, true, nil
		}
		if err := waitListenerAclWithContext(ctx, listenerAclAttachmentPollInterval); err != nil {
			return last, false, listenerAclAttachmentObserved(last), nil
		}
	}
}

func waitListenerAclWithContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// listenerAclIds returns every access control policy group reported by
// DescribeLoadBalancer*ListenerAttribute. The reported flag says whether the
// response carried the member field at all, and complete says whether every
// reported member could be read.
//
// An enabled listener must report at least one member, so a response that omits
// the member fields (or serialises them as JSON null) has not reported the
// membership at all: it can neither prove that the planned group is bound nor
// that it is missing. Only a reported and readable list is usable as evidence.
func listenerAclIds(object map[string]interface{}) (ids []string, reported, complete bool) {
	seen := map[string]struct{}{}
	complete = true
	appendID := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			complete = false
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if value, ok := object["AclId"]; ok && value != nil {
		if raw, ok := value.(string); ok {
			reported = true
			for _, id := range strings.Split(raw, ",") {
				appendID(id)
			}
		} else {
			complete = false
		}
	}
	if value, ok := object["AclIds"]; ok && value != nil {
		container, ok := value.(map[string]interface{})
		if !ok {
			// A present but unusable container was reported and is incomplete.
			reported = true
			complete = false
		} else if members, ok := container["AclId"]; ok {
			reported = true
			switch typed := members.(type) {
			case []interface{}:
				for _, item := range typed {
					id, ok := item.(string)
					if !ok {
						complete = false
						continue
					}
					appendID(id)
				}
			case string:
				// A single member may be reported without its one element array.
				appendID(typed)
			default:
				complete = false
			}
		}
	}
	if reported && len(ids) == 0 {
		// This resource only enables access control together with a policy group,
		// and an enabled listener reports at least one member. A reported but empty
		// member set therefore cannot prove that the managed group was removed, so
		// it is treated like an unreported list instead of an empty ACL.
		complete = false
	}
	return ids, reported, complete
}

// listenerAclContains reports whether the configured policy group is part of
// the listener ACLs described by DescribeLoadBalancer*ListenerAttribute.
func listenerAclContains(object map[string]interface{}, aclId string) bool {
	ids, _, _ := listenerAclIds(object)
	for _, id := range ids {
		if id == aclId {
			return true
		}
	}
	return false
}

// listenerAclIdsForMessage lists the readable policy groups for a diagnostic;
// the completeness of the member list is irrelevant there.
func listenerAclIdsForMessage(object map[string]interface{}) []string {
	ids, _, _ := listenerAclIds(object)
	return ids
}

// parseListenerAclAttachmentId parses the resource and import ID. Both the three
// segment listener form and the four segment form that selects the managed
// policy group are accepted; the listener part always goes through the same
// protocol and port validation as the configured listener_id.
func parseListenerAclAttachmentId(id string) (listenerId, aclId string, err error) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 && len(parts) != 4 {
		return "", "", fmt.Errorf("invalid %s ID %s, expected <load_balancer_id>:<protocol>:<listener_port>[:<acl_id>]", listenerAclAttachmentTypeName, id)
	}
	listenerId = strings.Join(parts[:3], ":")
	if _, err := parseListenerAclListenerId(listenerId); err != nil {
		return "", "", fmt.Errorf("invalid %s ID %s: %v", listenerAclAttachmentTypeName, id, err)
	}
	if len(parts) == 4 {
		if err := validateSingleListenerAclId(parts[3]); err != nil {
			return "", "", fmt.Errorf("invalid %s ID %s: %v", listenerAclAttachmentTypeName, id, err)
		}
		aclId = parts[3]
	}
	return listenerId, aclId, nil
}

// parseListenerAclListenerId validates the listener identity used by both the
// configuration and the import ID.
func parseListenerAclListenerId(id string) ([]string, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 || parts[0] == "" {
		return nil, fmt.Errorf("invalid listener ID %s, expected <load_balancer_id>:<protocol>:<listener_port>", id)
	}
	if !isSupportedListenerProtocol(parts[1]) {
		return nil, fmt.Errorf("invalid listener ID %s, protocol must be one of http, https, tcp and udp", id)
	}
	if _, err := parseListenerPort(parts[2]); err != nil {
		return nil, fmt.Errorf("invalid listener ID %s, %v", id, err)
	}
	return parts, nil
}

// validateSingleListenerAclId rejects the combined ACL form: this resource
// manages exactly one policy group, and a comma separated value would bind
// several groups that the membership check can never match.
func validateSingleListenerAclId(aclId string) error {
	if strings.TrimSpace(aclId) == "" {
		return fmt.Errorf("acl_id must not be empty")
	}
	if strings.ContainsAny(aclId, ", \t\r\n") {
		return fmt.Errorf("acl_id %q must be a single access control policy group ID; comma separated IDs are not supported", aclId)
	}
	return nil
}

func parseListenerPort(port string) (int, error) {
	value, err := strconv.Atoi(port)
	if err != nil {
		return 0, fmt.Errorf("listener port %q must be an integer", port)
	}
	if value < 1 || value > 65535 {
		return 0, fmt.Errorf("listener port %d must be between 1 and 65535", value)
	}
	return value, nil
}

func isSupportedListenerProtocol(protocol string) bool {
	switch helper.Protocol(protocol) {
	case helper.Http, helper.Https, helper.Tcp, helper.Udp:
		return true
	}
	return false
}

// listenerAttributeAction maps the protocol part of a listener ID to the
// protocol specific SetLoadBalancer*ListenerAttribute action.
func listenerAttributeAction(protocol string) (string, error) {
	if !isSupportedListenerProtocol(protocol) {
		return "", fmt.Errorf("unsupported listener protocol %q", protocol)
	}
	return fmt.Sprintf("SetLoadBalancer%sListenerAttribute", strings.ToUpper(protocol)), nil
}

// listenerAttributeDescribeAction maps the protocol part of a listener ID to
// the protocol specific DescribeLoadBalancer*ListenerAttribute action. It is
// kept separate from the write action so both directions are covered.
func listenerAttributeDescribeAction(protocol string) (string, error) {
	if !isSupportedListenerProtocol(protocol) {
		return "", fmt.Errorf("unsupported listener protocol %q", protocol)
	}
	return fmt.Sprintf("DescribeLoadBalancer%sListenerAttribute", strings.ToUpper(protocol)), nil
}
