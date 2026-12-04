// Framework helpers for the framework-native alicloud_realtime_compute_vvp_namespace resource.
// Shared behaviour comes from alicloud/helper (RetryWithPolicy), alicloud/errs (IsExpectedErrors)
// and alicloud/helper/wire (framework wire/state adapters); this file keeps only the vvp-namespace
// specific service helpers.
package realtimecompute

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper/wire"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// retryRpcPost runs the write call through the shared context-aware retry path, so cancelling the
// Terraform lifecycle aborts the backoff instead of continuing to send requests. Each attempt sends
// the lifecycle context into the HTTP request itself, so cancellation also ends the socket in
// flight; this wrapper is the only retry owner, so no later retry or duplicate write is sent either.
func retryRpcPost(ctx context.Context, client *connectivity.AliyunClient, product, version, action string, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraRetryable(vvpNamespaceRetryableDomain), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, product, version, action, nil, request)
	})
	if err != nil {
		return response, errs.WrapErrorf(err, "calling %s failed", action)
	}
	return response, nil
}

// vvpNamespaceCreate sends CreateNamespace exactly once and leaves the outcome to the caller's
// uncertain-result handling. The create API exposes no request correlation or idempotency token, so
// an automatic retry could create the namespace, lose the response, and then receive "already
// exists" from the retry: the create would be reported as a deterministic failure while the
// namespace stays untracked. A single attempt keeps classification in one place - transport
// failures and 5xx go through vvpNamespaceRecoverCreate, product answers are reported as they are.
func vvpNamespaceCreate(ctx context.Context, client *connectivity.AliyunClient, request map[string]interface{}) (map[string]interface{}, error) {
	return client.RpcPostWithContext(ctx, "foasconsole", "2021-10-28", "CreateNamespace", nil, request)
}

// retryRpcGet keeps RPC APIs whose metadata only permits GET on the same shared retry path, so a
// read shares the lifecycle cancellation, the in-flight deadline and the transient classification
// with the write calls.
func retryRpcGet(ctx context.Context, client *connectivity.AliyunClient, product, version, action string, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy().WithExtraRetryable(vvpNamespaceRetryableDomain), func() (map[string]interface{}, error) {
		return client.RpcGetWithContext(ctx, product, version, action, request, nil)
	})
	if err != nil {
		return response, errs.WrapErrorf(err, "calling %s failed", action)
	}
	return response, nil
}

// vvpNamespaceRetryableDomain adds only product-specific conflicts to the shared policy's
// transport, throttling and 5xx budgets. 903099 stays fatal: the target is below the capacity the
// namespace already holds, so repeating the call cannot succeed.
func vvpNamespaceRetryableDomain(err error) bool {
	e, ok := err.(*tea.SDKError)
	if !ok || e.Code == nil || e.Message == nil {
		return false
	}
	code := *e.Code
	// DependencyViolation carries a product suffix (.HaVip/.GatewayRouteTable/...), so match by
	// prefix; the rest are the delete/read conflict, status and busy codes the API returns while a
	// previous change is still settling.
	return strings.HasPrefix(code, "DependencyViolation") || code == "OperationConflict" ||
		code == "LastTokenProcessing" || code == "IncorrectStatus" || code == "SystemBusy" ||
		code == "903047"
}

// vvpNamespaceOperationBudget bounds one lifecycle operation. Every stage of the operation (RPC,
// visibility wait, SUCCESS/gone wait) spends the same deadline instead of restarting a full
// timeout, so the configured timeouts.<operation> is a ceiling for the whole operation and a
// cancelled Terraform lifecycle still aborts the stage in flight. Recovery visibility confirmation
// shares an active operation deadline and uses a separate bounded budget after cancellation or expiry.
func vvpNamespaceOperationBudget(ctx context.Context, timeout time.Duration) (context.Context, func() time.Duration, context.CancelFunc) {
	deadline := time.Now().Add(timeout)
	operationCtx, cancel := context.WithDeadline(ctx, deadline)
	return operationCtx, func() time.Duration { return time.Until(deadline) }, cancel
}

// vvpNamespaceCreateResultUncertain reports whether a failed CreateNamespace call may still have
// created the namespace. Transport timeouts, caller cancellation, connection failures and
// server-side 5xx responses do not prove the request was rejected, so the caller looks it up by its
// <instance_id>:<namespace> identity instead of reporting a failure and leaving an untracked
// namespace. Deterministic product answers (validation, quota, conflict codes) are not ambiguous.
func vvpNamespaceCreateResultUncertain(err error) bool {
	return vvpNamespaceCreateResultUncertainDepth(err, 0)
}

// vvpNamespaceCreateResultUncertainDepth bounds the wrapper unwrapping so a cyclic cause can never
// spin here.
func vvpNamespaceCreateResultUncertainDepth(err error, depth int) bool {
	if err == nil || depth > 8 {
		return false
	}
	// errs.ComplexError does not implement Unwrap, so the cause has to be unwrapped explicitly;
	// otherwise every classification below only ever sees the wrapper.
	var complexErr errs.ComplexError
	if errors.As(err, &complexErr) && complexErr.Cause != nil && complexErr.Cause != err {
		return vvpNamespaceCreateResultUncertainDepth(complexErr.Cause, depth+1)
	}
	var complexErrPtr *errs.ComplexError
	if errors.As(err, &complexErrPtr) && complexErrPtr.Cause != nil && complexErrPtr.Cause != err {
		return vvpNamespaceCreateResultUncertainDepth(complexErrPtr.Cause, depth+1)
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	if errors.Is(err, connectivity.ErrRpcRejectedResponse) {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, connectivity.ErrUnreadableResponse) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) && sdkErr.StatusCode != nil && *sdkErr.StatusCode >= 500 {
		return true
	}
	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"timeout", "timed out", "connection reset", "connection refused", "broken pipe",
		"unexpected eof", "no such host", "tls handshake", "server closed",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

// vvpNamespaceRecoverCreate waits for the identity after an uncertain CreateNamespace failure.
// An immediate empty read cannot prove the write was rejected, so the same bounded visibility
// confirmation used after a successful write is applied here. Existence still does not prove this
// request created the object: the caller preserves the identity and reports the ownership uncertainty.
func vvpNamespaceRecoverCreate(callerCtx, operationCtx context.Context, client *connectivity.AliyunClient, id string, cause error) (map[string]interface{}, error) {
	if !vvpNamespaceCreateResultUncertain(cause) {
		return nil, nil
	}
	lookupCtx, cancel := vvpNamespaceRecoveryContext(callerCtx, operationCtx)
	defer cancel()
	object, err := vvpNamespaceWaitForStateWithIntervals(lookupCtx, client, id, "#$.Namespace", []string{"#CHECKSET"}, nil, nil, 30*time.Second, time.Second, time.Second)
	if err != nil {
		return nil, fmt.Errorf("checking whether %s was created despite %v failed: %w", id, cause, err)
	}
	return object, nil
}

// vvpNamespaceRecoveryContext bounds the uncertain-result visibility confirmation. Once the Create
// RPC has returned an error, cancellation stops new lifecycle work but must not strand an object whose
// identity is already known. Detaching this confirmation preserves caller values while the timeout keeps
// post-cancellation recovery bounded; the caller never retries CreateNamespace.
func vvpNamespaceRecoveryContext(callerCtx, operationCtx context.Context) (context.Context, context.CancelFunc) {
	if callerCtx.Err() != nil || errors.Is(operationCtx.Err(), context.Canceled) {
		return context.WithTimeout(context.WithoutCancel(callerCtx), 30*time.Second)
	}
	if errors.Is(operationCtx.Err(), context.DeadlineExceeded) {
		return context.WithTimeout(callerCtx, 30*time.Second)
	}
	return context.WithTimeout(operationCtx, 30*time.Second)
}

// vvpNamespaceBudgetForCall returns the time left in the operation budget for one call and fails
// fast once the budget is spent, so the caller reports an exhausted budget instead of handing a
// non-positive timeout to a retry loop or a wait.
func vvpNamespaceBudgetForCall(remaining func() time.Duration) (time.Duration, error) {
	left := remaining()
	if left <= 0 {
		return 0, fmt.Errorf("the operation timeout elapsed before this stage could run")
	}
	return left, nil
}

// vvpNamespaceGet describes the resource by id. Returns (nil, nil) when it is gone, mirroring
// v1 GwlbServiceV2.DescribeGwlbListener (Get RPC + retry + ResourceNotFound -> not found).
func vvpNamespaceGet(ctx context.Context, client *connectivity.AliyunClient, id string) (map[string]interface{}, error) {
	return vvpNamespaceGetWithTimeout(ctx, client, id, 1*time.Minute)
}

// vvpNamespaceDescribePageSize bounds one DescribeNamespaces page. The published product contract
// (foasconsole 2021-10-28) documents Namespace, PageIndex/PageSize and TotalCount/TotalPage for
// this collection, so the read walks the pages instead of assuming the first page carries the
// identity.
const vvpNamespaceDescribePageSize = 100

// vvpNamespaceDescribeMaxPages bounds the walk so a product that keeps reporting another page
// cannot turn one read into an unbounded loop.
const vvpNamespaceDescribeMaxPages = 100

func vvpNamespaceIsNotFoundError(err error) bool {
	if complexErr, ok := err.(*errs.ComplexError); ok {
		return vvpNamespaceIsNotFoundError(complexErr.Cause)
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) && (sdkErr.Code == nil || strings.TrimSpace(*sdkErr.Code) == "") {
		return false
	}
	return errs.IsExpectedErrors(err, []string{"ResourceNotFound.VvpNamespace", "ResourceNotFound"})
}

func vvpNamespaceIsLastNamespaceError(err error) bool {
	if complexErr, ok := err.(*errs.ComplexError); ok {
		return vvpNamespaceIsLastNamespaceError(complexErr.Cause)
	}
	var sdkErr *tea.SDKError
	return errors.As(err, &sdkErr) && sdkErr.Code != nil && strings.TrimSpace(*sdkErr.Code) == "903054"
}

func vvpNamespaceIsParentWorkspaceNotFoundError(err error, instanceId string) bool {
	if complexErr, ok := err.(*errs.ComplexError); ok {
		return vvpNamespaceIsParentWorkspaceNotFoundError(complexErr.Cause, instanceId)
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) || sdkErr.Code == nil || strings.TrimSpace(*sdkErr.Code) != "903021" || sdkErr.Message == nil {
		return false
	}
	if strings.Contains(*sdkErr.Message, "订单实例不存在") {
		return true
	}
	return instanceId != "" && strings.Contains(*sdkErr.Message, fmt.Sprintf("订单实例[%s]不存在", instanceId))
}

// vvpNamespaceGetWithTimeout describes the resource with the read bounded by the caller's remaining
// operation budget, so a stage late in a lifecycle cannot spend more time than the operation is
// allowed to take. The context still carries the caller's cancellation. The walk covers the
// documented pagination of the collection and only accepts a row whose parent is the requested
// instance, so a same-name namespace under another workspace is never mistaken for this one.
func vvpNamespaceGetWithTimeout(ctx context.Context, client *connectivity.AliyunClient, id string, readTimeout time.Duration) (map[string]interface{}, error) {
	parts, identityPartsErr := wire.GetIdentityParts(id, ":", 2, map[int]string{}, []int{0, 1})
	if identityPartsErr != nil {
		return nil, fmt.Errorf("reading alicloud_realtime_compute_vvp_namespace: %w", identityPartsErr)
	}
	if err := validateVvpNamespaceInstanceID(parts[0]); err != nil {
		return nil, fmt.Errorf("reading alicloud_realtime_compute_vvp_namespace: invalid instance identity: %w", err)
	}
	if err := validateVvpNamespaceName(parts[1]); err != nil {
		return nil, fmt.Errorf("reading alicloud_realtime_compute_vvp_namespace: invalid namespace name: %w", err)
	}
	instanceId := id
	if len(parts) > 0 {
		instanceId = parts[0]
	}
	identities := []wire.ReadIdentity{}
	if len(parts) > 1 {
		identities = append(identities, wire.ReadIdentity{Path: "$.Namespace", Value: parts[1], AllowMissing: false})
	}
	seenRows := 0
	// One deadline for the whole walk. Handing every page a fresh readTimeout would let a
	// misbehaving collection stretch one read across up to 100 full timeouts.
	walkDeadline := time.Now().Add(readTimeout)
	for page := 1; page <= vvpNamespaceDescribeMaxPages; page++ {
		pageBudget := time.Until(walkDeadline)
		if pageBudget <= 0 {
			return nil, fmt.Errorf("reading alicloud_realtime_compute_vvp_namespace %s: the read timeout of %s elapsed after %d page(s)", id, readTimeout, page-1)
		}
		request := map[string]interface{}{
			"Region":     client.RegionId,
			"InstanceId": instanceId,
			"PageIndex":  page,
			"PageSize":   vvpNamespaceDescribePageSize,
		}
		if len(parts) > 1 {
			request["Namespace"] = parts[1]
		}
		pageCtx, cancelPage := context.WithDeadline(ctx, walkDeadline)
		response, err := retryRpcGet(pageCtx, client, "foasconsole", "2021-10-28", "DescribeNamespaces", request, pageBudget)
		cancelPage()
		if err != nil {
			if vvpNamespaceIsNotFoundError(err) {
				return nil, nil
			}
			return nil, err
		}
		// The walk advances its own page counter, so a response that echoes a different page (a
		// repeated page 1 or a foreign page) would silently cover a page that was never received.
		// Validate the optional echoed PageIndex before the rows are used for selection or absence.
		if pageErr := vvpNamespaceResponsePage(response, page); pageErr != nil {
			return nil, fmt.Errorf("reading alicloud_realtime_compute_vvp_namespace %s: %w", id, pageErr)
		}
		// Gets RootMapping "Namespaces". Only a decoded collection is evidence of what the workspace
		// holds: the list is handed to wire.SelectReadObject, which selects the row whose
		// $.Namespace equals the requested identity; multiple matching rows and list items without a
		// readable identity are errors, and the first element is never used as a fallback. A decoded
		// list without this identity is a positive not-found, while an omitted, null or mistyped
		// field is an unreadable response and fails the read instead of clearing state.
		rows, rowsErr := vvpNamespaceResponseRows(response)
		if rowsErr != nil {
			return nil, fmt.Errorf("reading alicloud_realtime_compute_vvp_namespace %s: %w", id, rowsErr)
		}
		seenRows += len(rows)
		// Scope the rows to the requested parent before selection and duplicate detection: a
		// same-name namespace under another workspace is a different resource, and leaving it in the
		// candidate set would make the requested one look ambiguous. Rows with absent or null
		// InstanceId stay candidates, because the documented missing-InstanceId limitation only says
		// their parent cannot be disproved (and they are not adopted as another parent either).
		scopedRows := make([]interface{}, 0, len(rows))
		for _, row := range rows {
			if object, ok := row.(map[string]interface{}); ok {
				if namespace, present := object["Namespace"]; present && namespace != nil {
					namespaceName, ok := namespace.(string)
					if !ok {
						return nil, fmt.Errorf("DescribeNamespaces row Namespace has unexpected type %T", namespace)
					}
					if namespaceName == "" {
						return nil, fmt.Errorf("DescribeNamespaces row Namespace must be a non-empty string")
					}
				}
				if parent, present := object["InstanceId"]; present && parent != nil {
					parentID, ok := parent.(string)
					if !ok {
						return nil, fmt.Errorf("DescribeNamespaces row InstanceId has unexpected type %T", parent)
					}
					if parentID == "" {
						return nil, fmt.Errorf("DescribeNamespaces row InstanceId must be a non-empty string")
					}
					if parentID != instanceId {
						continue
					}
				}
			}
			scopedRows = append(scopedRows, row)
		}
		inner, identityErr := wire.SelectReadObject(scopedRows, identities)
		if identityErr != nil {
			return nil, fmt.Errorf("selecting DescribeNamespaces resource: %w", identityErr)
		}
		if inner != nil {
			// The collection is the one parent's list, but the identity of a row still has to match
			// the requested workspace: a same-name namespace under another parent is a different
			// resource and must not be adopted or reported as this one.
			if namespace, present := inner["Namespace"]; present && namespace != nil {
				namespaceName, ok := namespace.(string)
				if !ok {
					return nil, fmt.Errorf("DescribeNamespaces row Namespace has unexpected type %T", namespace)
				}
				if namespaceName == "" {
					return nil, fmt.Errorf("DescribeNamespaces row Namespace must be a non-empty string")
				}
			}
			if parent, present := inner["InstanceId"]; present && parent != nil {
				parentID, ok := parent.(string)
				if !ok {
					return nil, fmt.Errorf("DescribeNamespaces row InstanceId has unexpected type %T", parent)
				}
				if parentID == "" {
					return nil, fmt.Errorf("DescribeNamespaces row InstanceId must be a non-empty string")
				}
				if parentID != instanceId {
					inner = nil
				}
			}
		}
		if inner != nil {
			return vvpNamespaceCompleteRead(client, inner, id)
		}
		complete, completeErr := vvpNamespaceSearchComplete(response, page, len(rows), seenRows)
		if completeErr != nil {
			// An unreadable or contradictory page shape means the search cannot be proven complete.
			// Reporting not-found here would remove a live namespace from state.
			return nil, fmt.Errorf("reading alicloud_realtime_compute_vvp_namespace %s: %w", id, completeErr)
		}
		if complete {
			return nil, nil
		}
	}
	return nil, fmt.Errorf("reading alicloud_realtime_compute_vvp_namespace %s: the namespace was not found within %d DescribeNamespaces pages", id, vvpNamespaceDescribeMaxPages)
}

// vvpNamespaceResponsePage validates the optional echoed PageIndex of a DescribeNamespaces response
// against the page that was requested. A present value must match: a repeated or foreign page cannot
// be used to prove absence, because the walk would otherwise move past a page it never received. A
// response without PageIndex keeps the legacy single-page shape and is handled by the completeness
// checks below.
func vvpNamespaceResponsePage(response map[string]interface{}, requested int) error {
	page, present, err := vvpNamespaceIntField(response, "PageIndex")
	if err != nil {
		return err
	}
	if !present {
		return nil
	}
	if page != int64(requested) {
		return fmt.Errorf("the response is for page %d but page %d was requested", page, requested)
	}
	return nil
}

var errVvpNamespacePaginationIncomplete = errors.New("namespace pagination is incomplete")

// vvpNamespaceSearchComplete reports whether a DescribeNamespaces page proves that the requested
// identity is not in the collection. Absence only counts once the search is complete:
//   - with a page count, this must be the last page, and the page count has to be able to cover the
//     reported total (a positive TotalPage that contradicts TotalCount/PageSize is incomplete);
//   - without a page count (the legacy single-page shape), the page must not be full and the reported
//     total must not exceed the rows read so far.
//
// Anything else keeps the walk going. An unreadable or contradictory field is an error so an
// incomplete search never turns into a not-found that removes a live namespace from state. That
// includes a reported total below the rows already read: the page metadata cannot then be trusted
// to prove how much of the collection was covered.
func vvpNamespaceSearchComplete(response map[string]interface{}, page int, pageRows int, seenRows int) (bool, error) {
	totalPage, hasTotalPage, err := vvpNamespaceIntField(response, "TotalPage")
	if err != nil {
		return false, err
	}
	totalCount, hasTotalCount, err := vvpNamespaceIntField(response, "TotalCount")
	if err != nil {
		return false, err
	}
	pageSize, hasPageSize, err := vvpNamespaceIntField(response, "PageSize")
	if err != nil {
		return false, err
	}
	pageNumber := int64(page)
	rowsRead := int64(seenRows)
	// The rows read so far cannot outnumber the total the response reports. Such a contradiction
	// means the counts describe different collections (or a broken page), so neither the current
	// page nor the walk may be used to prove absence.
	if hasTotalCount && totalCount < rowsRead {
		return false, fmt.Errorf("the response read %d namespace(s) but reports TotalCount %d", seenRows, totalCount)
	}
	if hasTotalPage {
		if totalPage == 0 {
			if seenRows > 0 {
				return false, fmt.Errorf("the response returned %d namespace(s) but TotalPage is 0", seenRows)
			}
			if hasTotalCount && totalCount > 0 {
				return false, fmt.Errorf("the response reports %d namespaces but TotalPage is 0", totalCount)
			}
			return true, nil
		}
		if hasTotalCount && hasPageSize && pageSize > 0 {
			if totalPage > math.MaxInt64/pageSize {
				return false, fmt.Errorf("the response TotalPage %d and PageSize %d overflow the supported page capacity", totalPage, pageSize)
			}
			if totalCount > totalPage*pageSize {
				return false, fmt.Errorf("the response reports %d namespaces but TotalPage %d with PageSize %d cannot cover them", totalCount, totalPage, pageSize)
			}
		}
		// A positive page count below the page just read is contradictory: the collection cannot have
		// fewer pages than the one the service returned. Treating it as the last page would let the
		// read conclude absence and clear state, so it is an error regardless of TotalCount/PageSize.
		if pageNumber > totalPage {
			return false, fmt.Errorf("the response is for page %d but reports TotalPage %d", page, totalPage)
		}
		if hasTotalCount && totalCount > rowsRead && pageNumber >= totalPage {
			return false, fmt.Errorf("the response reports %d namespaces but only %d namespace(s) were read across %d page(s) with TotalPage %d: %w", totalCount, rowsRead, pageNumber, totalPage, errVvpNamespacePaginationIncomplete)
		}
		return pageNumber >= totalPage, nil
	}
	// No page count. A full page, or a reported total above what has been read, leaves the search
	// open; only a short page without a matching total proves absence.
	effectivePageSize := int64(vvpNamespaceDescribePageSize)
	if hasPageSize && pageSize > 0 {
		effectivePageSize = pageSize
	}
	if hasTotalCount && totalCount > rowsRead {
		return false, nil
	}
	if int64(pageRows) >= effectivePageSize {
		return false, nil
	}
	return true, nil
}

// vvpNamespaceIntField reads an optional non-negative integer field from a DescribeNamespaces
// response. A missing or null field reports present=false; a mistyped, non-integral, negative or
// unrepresentable value is an error, because guessing could make an incomplete search look complete.
func vvpNamespaceIntField(response map[string]interface{}, name string) (int64, bool, error) {
	raw, present := response[name]
	if !present || raw == nil {
		return 0, false, nil
	}
	var parsed int64
	switch value := raw.(type) {
	case float64:
		if math.IsNaN(value) || math.IsInf(value, 0) || math.Trunc(value) != value || value < float64(math.MinInt64) || value >= float64(math.MaxInt64) {
			return 0, false, fmt.Errorf("the %s field %v is not an integer in the supported range", name, value)
		}
		parsed = int64(value)
	case int:
		parsed = int64(value)
	case int64:
		parsed = value
	case json.Number:
		n, err := value.Int64()
		if err != nil {
			return 0, false, fmt.Errorf("the %s field %q is not an integer", name, value.String())
		}
		parsed = n
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil {
			return 0, false, fmt.Errorf("the %s field %q is not an integer", name, value)
		}
		parsed = n
	default:
		return 0, false, fmt.Errorf("the %s field has an unreadable type %T", name, raw)
	}
	if parsed < 0 {
		return 0, false, fmt.Errorf("the %s field is negative (%d)", name, parsed)
	}
	return parsed, true, nil
}

// vvpNamespaceResponseRows extracts the "Namespaces" collection from a DescribeNamespaces response.
// The documented response carries the collection for one instance, so an omitted, null or mistyped
// Namespaces field is treated as an unreadable response instead of an empty one: guessing "empty"
// would let Read drop a live namespace from state on a decoding or product-shape change. Only an
// explicitly decoded array is accepted, and an empty array is a legal empty collection.
func vvpNamespaceResponseRows(response map[string]interface{}) ([]interface{}, error) {
	if response == nil {
		return nil, fmt.Errorf("DescribeNamespaces returned an empty response")
	}
	raw, ok := response["Namespaces"]
	if !ok {
		return nil, fmt.Errorf("DescribeNamespaces response does not contain Namespaces")
	}
	if raw == nil {
		return nil, fmt.Errorf("DescribeNamespaces response Namespaces is null")
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeNamespaces response Namespaces has unexpected type %T", raw)
	}
	return rows, nil
}

// vvpNamespaceReadMappings is the response normalization shared by the resource read and the
// alicloud_realtime_compute_vvp_namespaces data source, so both read paths report the same field
// spellings (MemoryGB -> MemoryGb, Tags[*] flattening).
func vvpNamespaceReadMappings() []wire.Mapping {
	return []wire.Mapping{
		{Source: "$.GmtCreate", Target: "$.GmtCreate", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.GmtModified", Target: "$.GmtModified", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.Ha", Target: "$.Ha", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.Namespace", Target: "$.Namespace", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ResourceSpec.Cpu", Target: "$.ResourceSpec.Cpu", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ResourceSpec.MemoryGB", Target: "$.ResourceSpec.MemoryGb", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.GuaranteedResourceSpec.Cpu", Target: "$.GuaranteedResourceSpec.Cpu", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.GuaranteedResourceSpec.MemoryGB", Target: "$.GuaranteedResourceSpec.MemoryGb", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ElasticResourceSpec.Cpu", Target: "$.ElasticResourceSpec.Cpu", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ElasticResourceSpec.MemoryGB", Target: "$.ElasticResourceSpec.MemoryGb", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ResourceUsed.Cpu", Target: "$.ResourceUsed.Cpu", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ResourceUsed.Cu", Target: "$.ResourceUsed.Cu", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ResourceUsed.MemoryGB", Target: "$.ResourceUsed.MemoryGb", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.Status", Target: "$.Status", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.Tags[*]", Target: "$.Tags[*]", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.Tags[*].Key", Target: "$.Tags[*].Key", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.Tags[*].Value", Target: "$.Tags[*].Value", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.InstanceId", Target: "$.InstanceId", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
	}
}

func vvpNamespaceCompleteRead(client *connectivity.AliyunClient, object map[string]interface{}, id string) (map[string]interface{}, error) {
	object = wire.NormalizeResponse(object, vvpNamespaceReadMappings())
	identityParts := strings.Split(id, ":")
	if len(identityParts) > 0 {
		object["InstanceId"] = identityParts[0]
	}
	if len(identityParts) > 1 {
		object["Namespace"] = identityParts[1]
	}
	return object, nil
}

// vvpNamespaceStateRefreshFunc polls the status field; mirrors v1 GwlbListenerStateRefreshFunc.
// A not-found resource reports state "" so an empty-target delete wait (no target statuses)
// converges; a non-empty target such as [""] would instead fail with a NotFoundError.
func vvpNamespaceStateRefreshFunc(ctx context.Context, client *connectivity.AliyunClient, id, field string, failStates []string, expectedSpec *types.List) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := vvpNamespaceGet(ctx, client, id)
		if err != nil {
			return nil, "", err
		}
		if object == nil {
			return nil, "", nil
		}
		current := ""
		if strings.HasPrefix(field, "#") {
			if values := wire.WalkMappedPath(object, wire.MappingPath(strings.TrimPrefix(field, "#")), nil); len(values) > 0 && values[0].Value != nil {
				current = "#CHECKSET"
			}
		} else {
			if values := wire.WalkMappedPath(object, wire.MappingPath(field), nil); len(values) > 0 {
				current = fmt.Sprint(values[0].Value)
			}
		}
		for _, fs := range failStates {
			if current == fs {
				return object, current, fmt.Errorf("status reached fail state %q", current)
			}
		}
		if expectedSpec != nil && !expectedSpec.IsNull() && !expectedSpec.IsUnknown() {
			actualSpec, specErr := vvpNamespaceResourceSpecToTypeList(object["ResourceSpec"])
			if specErr != nil {
				return object, current, specErr
			}
			if !expectedSpec.Equal(actualSpec) {
				// SUCCESS describes the previous generation until ResourceSpec catches up.
				return object, "UPDATING", nil
			}
		}
		return object, current, nil
	}
}

// vvpNamespaceWaitForState waits for the status field to reach target, mirroring v1 BuildStateConf.
// Returns the last polled object (nil once the resource disappears).
// DescribeVvpNamespace returns the namespace object for the <instance_id>:<namespace> identity,
// or nil when DescribeNamespaces no longer returns it.
func DescribeVvpNamespace(client *connectivity.AliyunClient, id string) (map[string]interface{}, error) {
	return vvpNamespaceGet(context.Background(), client, id)
}

func vvpNamespaceWaitForState(ctx context.Context, client *connectivity.AliyunClient, id, field string, target, failStates []string, expectedSpec *types.List, timeout time.Duration) (map[string]interface{}, error) {
	return vvpNamespaceWaitForStateWithIntervals(ctx, client, id, field, target, failStates, expectedSpec, timeout, 5*time.Second, 3*time.Second)
}

// vvpNamespaceWaitForDeleteGone retries only the observed post-delete count/row mismatch; every
// other error, including an unreadable or contradictory page, still preserves state.
func vvpNamespaceWaitForDeleteGone(ctx context.Context, client *connectivity.AliyunClient, id string, timeout time.Duration) (map[string]interface{}, error) {
	var lastIncomplete error
	for {
		object, err := vvpNamespaceWaitForState(ctx, client, id, "Namespace", []string{}, nil, nil, timeout)
		if err == nil {
			return object, nil
		}
		if !errors.Is(err, errVvpNamespacePaginationIncomplete) {
			if lastIncomplete != nil && ctx.Err() != nil {
				return nil, lastIncomplete
			}
			return nil, err
		}
		lastIncomplete = err
		if ctx.Err() != nil {
			return nil, lastIncomplete
		}
	}
}

func vvpNamespaceWaitForStateWithIntervals(ctx context.Context, client *connectivity.AliyunClient, id, field string, target, failStates []string, expectedSpec *types.List, timeout, delay, minTimeout time.Duration) (map[string]interface{}, error) {
	refresh := vvpNamespaceStateRefreshFunc(ctx, client, id, field, failStates, expectedSpec)
	var pending []string
	if len(target) == 0 {
		pending = []string{"DELETING"}
		baseRefresh := refresh
		refresh = func() (interface{}, string, error) {
			object, current, err := baseRefresh()
			if err != nil || object == nil {
				return object, current, err
			}
			return object, "DELETING", nil
		}
	} else if field == "Status" {
		pending = []string{"CREATING", "MODIFYING", "UPDATING"}
	}
	stateConf := &retry.StateChangeConf{
		Pending:    pending,
		Target:     target,
		Refresh:    refresh,
		Timeout:    timeout,
		Delay:      delay,
		MinTimeout: minTimeout,
	}
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	if m, ok := raw.(map[string]interface{}); ok {
		return m, nil
	}
	return nil, nil
}

// wire.WireField preserves API/source names independently of Terraform schema names.
