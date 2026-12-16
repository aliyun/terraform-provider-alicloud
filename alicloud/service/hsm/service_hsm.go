// Framework service layer for the HSM (cloud cryptography service) product.
//
// The product exposes RPC-style APIs on the shared hsm.aliyuncs.com endpoint
// (resolved automatically through the Location service, so no endpoint_rules
// entry is needed). All calls go through client.RpcPostWithContext with the
// SDK auto-retry disabled; retrying is owned by helper.RetryWithPolicy with
// the policies picked per call class (R5.8).
package hsm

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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	// hsmProduct and hsmAPIVersion identify the OpenAPI product every call in
	// this package addresses.
	hsmProduct = "hsm"
	// hsmAPIVersion is the only published API version of the cluster and
	// instance management surface used here.
	hsmAPIVersion = "2023-11-13"
)

// hsmListPageSize bounds one page of the List* walks. ListInstances accepts
// 1-1000 and ListClusters has no documented bound, so a conservative page size
// keeps both walks well inside their contracts.
const hsmListPageSize = 100

// hsmListMaxPages bounds the List* walks so a collection that keeps reporting
// another page cannot turn one read into an unbounded loop.
const hsmListMaxPages = 100

// hsmClusterNotFoundCodes are the documented answers that prove a cluster id
// no longer exists. 404 Resource.NotFound and 400 ClusterIdIsNotExists.Error
// both come from GetCluster; InvalidClusterId guards malformed ids.
var hsmClusterNotFoundCodes = []string{"Resource.NotFound", "ClusterIdIsNotExists.Error", "InvalidClusterId"}

// hsmInstanceNotFoundCodes are the answers that prove an instance id no
// longer resolves. GetInstance documents 404 Resource.NotFound for a missing
// instance; the cluster-scoped codes do not apply to instance lookups, so
// they surface as errors instead of being read as "instance gone".
var hsmInstanceNotFoundCodes = []string{"Resource.NotFound"}

// hsmRetryableCodes are the documented transient product answers: 409
// Conflict/Cluster.Conflict while a previous change is still settling, and
// 500 InternalError/ActionFailed.Error for generic server-side failures.
// Everything else (validation, permission, state and region errors) stays
// fatal because repeating the request cannot succeed.
var hsmRetryableCodes = []string{"Conflict", "Cluster.Conflict", "InternalError", "ActionFailed.Error"}

// hsmCreateRetryableCodes restricts what a create-class call may retry. A 409
// conflict proves the server rejected the request before executing it, so
// repeating it is safe; a 5xx code, in contrast, cannot prove the deployment
// did not start, so it must surface immediately for the uncertain-outcome
// handling instead of being retried. (Extra codes take precedence over the
// 5xx budget in the shared classifier, so including InternalError here would
// re-enable unlimited retries for exactly the ambiguous answers.)
var hsmCreateRetryableCodes = []string{"Conflict", "Cluster.Conflict"}

type hsmService struct {
	client *connectivity.AliyunClient
}

func newHsmService(client *connectivity.AliyunClient) *hsmService {
	return &hsmService{client: client}
}

// hsmSensitiveResponseKeys are the GetCluster response fields that carry the
// cluster certificate material. The resource schema marks the matching
// attributes Sensitive, so the raw-service debug logging below must not write
// them out in clear text.
var hsmSensitiveResponseKeys = []string{"ClusterCsr", "ClusterCertificate", "ClusterOwnerCertificate"}

// hsmMaskSensitiveResponse returns a copy of an RPC response with the
// certificate material replaced by a placeholder. The certificates live in
// the nested Cluster object of GetCluster, so both the top level and that one
// nested object are copied and masked; the caller's own response map keeps
// the real values for the state mapping.
func hsmMaskSensitiveResponse(response map[string]interface{}) map[string]interface{} {
	if response == nil {
		return nil
	}
	maskKeys := func(object map[string]interface{}) {
		for _, key := range hsmSensitiveResponseKeys {
			if _, present := object[key]; present {
				object[key] = "***"
			}
		}
	}
	masked := make(map[string]interface{}, len(response))
	for key, value := range response {
		masked[key] = value
	}
	maskKeys(masked)
	if cluster, ok := masked["Cluster"].(map[string]interface{}); ok {
		clusterCopy := make(map[string]interface{}, len(cluster))
		for key, value := range cluster {
			clusterCopy[key] = value
		}
		maskKeys(clusterCopy)
		masked["Cluster"] = clusterCopy
	}
	return masked
}

// hsmReadCall runs an idempotent read RPC through the shared retry path, so
// the call shares the lifecycle cancellation and the transient classification
// with the write calls.
func hsmReadCall(ctx context.Context, client *connectivity.AliyunClient, action string, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy().WithExtraCodes(hsmRetryableCodes...), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, hsmProduct, hsmAPIVersion, action, nil, request)
	})
	logs.AddDebug(action, hsmMaskSensitiveResponse(response), request)
	if err != nil {
		return response, errs.WrapErrorf(err, "calling %s failed", action)
	}
	return response, nil
}

// hsmWriteCall runs an idempotent write RPC (config changes and deletes)
// through the shared retry path with the write policy's 5xx budget.
func hsmWriteCall(ctx context.Context, client *connectivity.AliyunClient, action string, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraCodes(hsmRetryableCodes...), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, hsmProduct, hsmAPIVersion, action, nil, request)
	})
	logs.AddDebug(action, hsmMaskSensitiveResponse(response), request)
	if err != nil {
		return response, errs.WrapErrorf(err, "calling %s failed", action)
	}
	return response, nil
}

// hsmCreateCall sends a create-class RPC under the non-idempotent policy:
// QuickDeployCluster exposes no idempotency token, so an automatic retry of a
// transport failure or 5xx could deploy a second cluster and lose the first
// response. Throttling rejections and 409 conflict codes are still retried
// because the server rejects those before executing the request.
func hsmCreateCall(ctx context.Context, client *connectivity.AliyunClient, action string, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.NonIdempotentWritePolicy().WithExtraCodes(hsmCreateRetryableCodes...), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, hsmProduct, hsmAPIVersion, action, nil, request)
	})
	logs.AddDebug(action, hsmMaskSensitiveResponse(response), request)
	if err != nil {
		return response, errs.WrapErrorf(err, "calling %s failed", action)
	}
	return response, nil
}

// hsmCreateResultUncertain reports whether a failed create-class call may
// still have executed. Transport timeouts, caller cancellation, connection
// failures and server-side 5xx responses do not prove the request was
// rejected, so the caller looks the cluster up by name instead of reporting a
// plain failure that could leave an untracked cluster behind. Deterministic
// product answers (validation, quota, ClusterName.Exist) are not ambiguous.
func hsmCreateResultUncertain(err error) bool {
	return hsmCreateResultUncertainDepth(err, 0)
}

// hsmCreateResultUncertainDepth bounds the wrapper unwrapping so a cyclic
// cause can never spin here.
func hsmCreateResultUncertainDepth(err error, depth int) bool {
	if err == nil || depth > 8 {
		return false
	}
	// errs.ComplexError does not implement Unwrap, so the cause has to be
	// unwrapped explicitly; otherwise every classification below only ever
	// sees the wrapper.
	var complexErr errs.ComplexError
	if errors.As(err, &complexErr) && complexErr.Cause != nil && complexErr.Cause != err {
		return hsmCreateResultUncertainDepth(complexErr.Cause, depth+1)
	}
	var complexErrPtr *errs.ComplexError
	if errors.As(err, &complexErrPtr) && complexErrPtr.Cause != nil && complexErrPtr.Cause != err {
		return hsmCreateResultUncertainDepth(complexErrPtr.Cause, depth+1)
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

// hsmRecoveryContext bounds the uncertain-result visibility confirmation.
// Once the create RPC has returned an error, cancellation stops new lifecycle
// work but must not strand a cluster whose name is already known. Detaching
// this confirmation keeps it bounded while the caller's values survive; the
// caller never retries the create.
func hsmRecoveryContext(callerCtx, operationCtx context.Context) (context.Context, context.CancelFunc) {
	if callerCtx.Err() != nil || errors.Is(operationCtx.Err(), context.Canceled) {
		return context.WithTimeout(context.WithoutCancel(callerCtx), 30*time.Second)
	}
	if errors.Is(operationCtx.Err(), context.DeadlineExceeded) {
		return context.WithTimeout(callerCtx, 30*time.Second)
	}
	return context.WithTimeout(operationCtx, 30*time.Second)
}

// hsmMatchesAnyCode applies the v1 not-found classification (ComplexError
// unwrap, then structured code match) to one of the code sets above.
func hsmMatchesAnyCode(err error, codes []string) bool {
	if complexErr, ok := err.(*errs.ComplexError); ok {
		return hsmMatchesAnyCode(complexErr.Cause, codes)
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) && (sdkErr.Code == nil || strings.TrimSpace(*sdkErr.Code) == "") {
		return false
	}
	return errs.IsExpectedErrors(err, codes)
}

// hsmIsClusterNotFoundError reports whether the error proves the cluster id
// is gone.
func hsmIsClusterNotFoundError(err error) bool {
	return hsmMatchesAnyCode(err, hsmClusterNotFoundCodes)
}

// hsmIsInstanceNotFoundError reports whether the error proves the instance id
// is gone. Only the generic 404 code qualifies; cluster-scoped codes are not
// instance answers and surface as errors.
func hsmIsInstanceNotFoundError(err error) bool {
	return hsmMatchesAnyCode(err, hsmInstanceNotFoundCodes)
}

// hsmIsClusterNotEmptyError reports the documented 403 answer the product
// returns when DeleteCluster targets a cluster that still holds instances.
// The cluster still exists, so the caller must keep the state entry instead
// of treating the delete as done.
func hsmIsClusterNotEmptyError(err error) bool {
	if complexErr, ok := err.(*errs.ComplexError); ok {
		return hsmIsClusterNotEmptyError(complexErr.Cause)
	}
	var sdkErr *tea.SDKError
	return errors.As(err, &sdkErr) && sdkErr.Code != nil && strings.TrimSpace(*sdkErr.Code) == "DeleteCluster.IncorrectState"
}

// hsmBudgetForCall returns the time left in the operation budget for one call
// and fails fast once the budget is spent, so the caller reports an exhausted
// budget instead of handing a non-positive timeout to a retry loop.
func hsmBudgetForCall(remaining func() time.Duration) (time.Duration, error) {
	left := remaining()
	if left <= 0 {
		return 0, fmt.Errorf("the operation timeout elapsed before this stage could run")
	}
	return left, nil
}

// hsmIntField reads an optional non-negative integer field from a List*
// response. A missing or null field reports present=false; a mistyped,
// non-integral, negative or unrepresentable value is an error, because
// guessing could make an incomplete walk look complete.
func hsmIntField(response map[string]interface{}, name string) (int64, bool, error) {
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

// hsmStringValue stringifies an API value with a nil guard.
func hsmStringValue(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// hsmStringSlice marshals a list parameter the way the product's style=json
// array parameters are encoded: the JSON array is sent as one string value.
func hsmStringSlice(values []string) string {
	encoded, err := json.Marshal(values)
	if err != nil {
		// json.Marshal of a []string cannot fail; keep the guard so a future
		// signature change cannot silently drop the error.
		return ""
	}
	return string(encoded)
}

// hsmResponseCollection extracts a List* collection from a response. Only an
// explicitly decoded array is accepted; an omitted or null field is an
// unreadable response instead of an empty one, so a decoding or product-shape
// change cannot silently read as an empty collection. An empty array is a
// legal empty collection.
func hsmResponseCollection(response map[string]interface{}, name, action string) ([]interface{}, error) {
	if response == nil {
		return nil, fmt.Errorf("%s returned an empty response", action)
	}
	raw, ok := response[name]
	if !ok {
		return nil, fmt.Errorf("%s response does not contain %s", action, name)
	}
	if raw == nil {
		return nil, fmt.Errorf("%s response %s is null", action, name)
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s response %s has unexpected type %T", action, name, raw)
	}
	return rows, nil
}

// hsmWalkComplete reports whether a List* page proves the walk covered the
// whole collection. With a reported total, the rows read so far must reach it;
// without one, only a short page proves the walk is complete. The echoed page
// number, when present, must match the requested page.
func hsmWalkComplete(response map[string]interface{}, rows []interface{}, page, seen int, collection, action string) (bool, error) {
	echoedPage, hasEchoedPage, err := hsmIntField(response, "CurrentPage")
	if err != nil {
		return false, err
	}
	if hasEchoedPage && echoedPage != int64(page) {
		return false, fmt.Errorf("%s is for page %d but page %d was requested", action, echoedPage, page)
	}
	total, hasTotal, err := hsmIntField(response, "Total")
	if err != nil {
		return false, err
	}
	pageSize, hasPageSize, err := hsmIntField(response, "PageSize")
	if err != nil {
		return false, err
	}
	if hasTotal && total < int64(seen) {
		return false, fmt.Errorf("%s read %d %s but reports Total %d", action, seen, collection, total)
	}
	if hasTotal && total == int64(seen) {
		return true, nil
	}
	// A reported total above the rows read so far leaves the walk open.
	if hasTotal {
		return false, nil
	}
	effectivePageSize := int64(hsmListPageSize)
	if hasPageSize && pageSize > 0 {
		effectivePageSize = pageSize
	}
	return int64(len(rows)) < effectivePageSize, nil
}

// QuickDeployCluster submits the asynchronous cluster deployment job. The
// caller owns the job polling and the uncertain-result handling; this method
// only sends the request once through the non-idempotent policy.
func (s *hsmService) QuickDeployCluster(ctx context.Context, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	return hsmCreateCall(ctx, s.client, "QuickDeployCluster", request, timeout)
}

// GetJob reads one asynchronous job. JobId is required.
func (s *hsmService) GetJob(ctx context.Context, jobId string, timeout time.Duration) (map[string]interface{}, error) {
	request := map[string]interface{}{"JobId": jobId}
	response, err := hsmReadCall(ctx, s.client, "GetJob", request, timeout)
	if err != nil {
		return nil, err
	}
	job, ok := response["Job"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("GetJob response does not contain a readable Job object")
	}
	return job, nil
}

// hsmWaitForJob polls GetJob until the job reaches a terminal status. The
// documented statuses are success/running/cancel/fail, so anything else keeps
// polling; fail and cancel surface the job's own Error string. The walk shares
// the caller's deadline instead of restarting a full timeout per poll.
func (s *hsmService) hsmWaitForJob(ctx context.Context, jobId string, timeout time.Duration) (map[string]interface{}, error) {
	deadline := time.Now().Add(timeout)
	for {
		pollBudget := time.Until(deadline)
		if pollBudget <= 0 {
			return nil, fmt.Errorf("waiting for job %s: the timeout of %s elapsed before the job reached a terminal status", jobId, timeout)
		}
		job, err := s.GetJob(ctx, jobId, pollBudget)
		if err != nil {
			return nil, err
		}
		status := hsmStringValue(job["Status"])
		switch status {
		case "success":
			return job, nil
		case "fail", "cancel":
			detail := hsmStringValue(job["Error"])
			if detail == "" {
				return nil, fmt.Errorf("job %s reached terminal status %q", jobId, status)
			}
			return nil, fmt.Errorf("job %s reached terminal status %q: %s", jobId, status, detail)
		}
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("waiting for job %s: %w", jobId, err)
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for job %s: %w", jobId, ctx.Err())
		case <-time.After(3 * time.Second):
		}
	}
}

// hsmClusterIdFromJob extracts the created cluster id from the job's success
// payload. The documented GetJob Response field is a string, so the payload
// is parsed as JSON when it carries the create response; a payload without a
// readable ClusterId returns "" and the caller falls back to a name lookup.
func hsmClusterIdFromJob(job map[string]interface{}) string {
	response, ok := job["Response"].(string)
	if !ok || strings.TrimSpace(response) == "" {
		return ""
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(response), &payload); err != nil {
		return ""
	}
	if id, ok := payload["ClusterId"].(string); ok && id != "" {
		return id
	}
	return ""
}

// GetCluster describes one cluster. Returns (nil, nil) when the documented
// not-found codes prove the cluster is gone; an unreadable response is an
// error so a live cluster is never dropped from state by a decoding change.
func (s *hsmService) GetCluster(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error) {
	request := map[string]interface{}{"ClusterId": clusterId}
	response, err := hsmReadCall(ctx, s.client, "GetCluster", request, timeout)
	if err != nil {
		if hsmIsClusterNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	cluster, ok := response["Cluster"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("GetCluster response does not contain a readable Cluster object")
	}
	return cluster, nil
}

// ListClusterIds walks the whole cluster collection of the current region and
// returns the cluster ids. The walk validates pagination completeness, so an
// incomplete or contradictory page is an error instead of a silently short
// list.
func (s *hsmService) ListClusterIds(ctx context.Context, timeout time.Duration) ([]string, error) {
	// One deadline for the whole walk. Handing every page a fresh timeout
	// would let a misbehaving collection stretch one read across up to
	// hsmListMaxPages full timeouts.
	walkDeadline := time.Now().Add(timeout)
	seen := 0
	ids := make([]string, 0)
	for page := 1; page <= hsmListMaxPages; page++ {
		pageBudget := time.Until(walkDeadline)
		if pageBudget <= 0 {
			return nil, fmt.Errorf("listing HSM clusters: the timeout of %s elapsed after %d page(s)", timeout, page-1)
		}
		request := map[string]interface{}{
			"RegionId":    s.client.RegionId,
			"CurrentPage": page,
			"PageSize":    hsmListPageSize,
		}
		pageCtx, cancelPage := context.WithDeadline(ctx, walkDeadline)
		response, err := hsmReadCall(pageCtx, s.client, "ListClusters", request, pageBudget)
		cancelPage()
		if err != nil {
			return nil, err
		}
		rows, err := hsmResponseCollection(response, "Clusters", "ListClusters")
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			object, ok := row.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("ListClusters row has unexpected type %T", row)
			}
			id := hsmStringValue(object["ClusterId"])
			if id == "" {
				return nil, fmt.Errorf("ListClusters row ClusterId must be a non-empty string")
			}
			ids = append(ids, id)
		}
		seen += len(rows)
		complete, completeErr := hsmWalkComplete(response, rows, page, seen, "clusters", "ListClusters")
		if completeErr != nil {
			return nil, completeErr
		}
		if complete {
			return ids, nil
		}
	}
	return nil, fmt.Errorf("listing HSM clusters: the collection was not exhausted within %d pages", hsmListMaxPages)
}

// FindClusterIdByName looks a cluster up by its name. ListClusters only
// returns ids and statuses, so every id is read with GetCluster to match the
// name. Returns "" when no cluster carries the name.
func (s *hsmService) FindClusterIdByName(ctx context.Context, name string, timeout time.Duration) (string, error) {
	ids, err := s.ListClusterIds(ctx, timeout)
	if err != nil {
		return "", err
	}
	deadline := time.Now().Add(timeout)
	for _, id := range ids {
		readBudget := time.Until(deadline)
		if readBudget <= 0 {
			return "", fmt.Errorf("looking up HSM cluster %q: the timeout of %s elapsed before every cluster could be read", name, timeout)
		}
		cluster, err := s.GetCluster(ctx, id, readBudget)
		if err != nil {
			return "", err
		}
		if cluster == nil {
			continue
		}
		if hsmStringValue(cluster["ClusterName"]) == name {
			return id, nil
		}
	}
	return "", nil
}

// hsmWaitForClusterVisible polls GetCluster until the cluster can be read.
// The job completion only proves the deployment job finished, so visibility
// is confirmed separately before the state is written.
func (s *hsmService) hsmWaitForClusterVisible(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error) {
	deadline := time.Now().Add(timeout)
	for {
		pollBudget := time.Until(deadline)
		if pollBudget <= 0 {
			return nil, fmt.Errorf("waiting for HSM cluster %s: the timeout of %s elapsed before the cluster became readable", clusterId, timeout)
		}
		cluster, err := s.GetCluster(ctx, clusterId, pollBudget)
		if err != nil {
			return nil, err
		}
		if cluster != nil {
			return cluster, nil
		}
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("waiting for HSM cluster %s: %w", clusterId, err)
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for HSM cluster %s: %w", clusterId, ctx.Err())
		case <-time.After(3 * time.Second):
		}
	}
}

// hsmWaitForClusterGone polls GetCluster until the documented not-found codes
// prove the cluster is gone.
func (s *hsmService) hsmWaitForClusterGone(ctx context.Context, clusterId string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		pollBudget := time.Until(deadline)
		if pollBudget <= 0 {
			return fmt.Errorf("waiting for HSM cluster %s to disappear: the timeout of %s elapsed with the cluster still present", clusterId, timeout)
		}
		cluster, err := s.GetCluster(ctx, clusterId, pollBudget)
		if err != nil {
			return err
		}
		if cluster == nil {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("waiting for HSM cluster %s to disappear: %w", clusterId, err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for HSM cluster %s to disappear: %w", clusterId, ctx.Err())
		case <-time.After(3 * time.Second):
		}
	}
}

// DeleteHsmCluster removes a cluster. The method name carries the product so
// the AccTest scope analyzer can tell it apart from unrelated same-name
// service methods in other packages. The documented 403 answer for a cluster
// that still holds instances is surfaced to the caller so the state entry is
// kept instead of silently dropping a live cluster.
func (s *hsmService) DeleteHsmCluster(ctx context.Context, clusterId string, timeout time.Duration) error {
	request := map[string]interface{}{"ClusterId": clusterId}
	_, err := hsmWriteCall(ctx, s.client, "DeleteCluster", request, timeout)
	if err != nil && hsmIsClusterNotFoundError(err) {
		// Already gone; the caller's gone-wait drops the state entry.
		return nil
	}
	return err
}

// ConfigClusterName renames a cluster.
func (s *hsmService) ConfigClusterName(ctx context.Context, clusterId, name string, timeout time.Duration) error {
	request := map[string]interface{}{
		"ClusterId":   clusterId,
		"ClusterName": name,
	}
	_, err := hsmWriteCall(ctx, s.client, "ConfigClusterName", request, timeout)
	return err
}

// ConfigClusterWhitelist replaces a cluster's whitelist. The API contract
// documents a single comma-separated string parameter here and in the
// GetCluster response, while QuickDeployCluster takes an array, so the list
// is joined with commas; this encoding is recorded as an implementation
// assumption in the delivery report because the product publishes no format
// documentation for it.
func (s *hsmService) ConfigClusterWhitelist(ctx context.Context, clusterId string, whitelist []string, timeout time.Duration) error {
	request := map[string]interface{}{
		"ClusterId": clusterId,
		"Whitelist": strings.Join(whitelist, ","),
	}
	_, err := hsmWriteCall(ctx, s.client, "ConfigClusterWhitelist", request, timeout)
	return err
}

// ListInstancesObjects walks the whole instance collection of the current
// region and returns the raw instance objects of ListInstances. The walk
// validates pagination completeness the same way ListClusterIds does.
func (s *hsmService) ListInstancesObjects(ctx context.Context, kmsInstanceId, tenantIsolationType string, timeout time.Duration) ([]interface{}, error) {
	walkDeadline := time.Now().Add(timeout)
	seen := 0
	objects := make([]interface{}, 0)
	for page := 1; page <= hsmListMaxPages; page++ {
		pageBudget := time.Until(walkDeadline)
		if pageBudget <= 0 {
			return nil, fmt.Errorf("listing HSM instances: the timeout of %s elapsed after %d page(s)", timeout, page-1)
		}
		request := map[string]interface{}{
			"RegionId":    s.client.RegionId,
			"CurrentPage": page,
			"PageSize":    hsmListPageSize,
		}
		if kmsInstanceId != "" {
			request["KmsInstanceId"] = kmsInstanceId
		}
		if tenantIsolationType != "" {
			request["TenantIsolationType"] = tenantIsolationType
		}
		pageCtx, cancelPage := context.WithDeadline(ctx, walkDeadline)
		response, err := hsmReadCall(pageCtx, s.client, "ListInstances", request, pageBudget)
		cancelPage()
		if err != nil {
			return nil, err
		}
		rows, err := hsmResponseCollection(response, "Instances", "ListInstances")
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			object, ok := row.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("ListInstances row has unexpected type %T", row)
			}
			if hsmStringValue(object["InstanceId"]) == "" {
				return nil, fmt.Errorf("ListInstances row InstanceId must be a non-empty string")
			}
			objects = append(objects, object)
		}
		seen += len(rows)
		complete, completeErr := hsmWalkComplete(response, rows, page, seen, "instances", "ListInstances")
		if completeErr != nil {
			return nil, completeErr
		}
		if complete {
			return objects, nil
		}
	}
	return nil, fmt.Errorf("listing HSM instances: the collection was not exhausted within %d pages", hsmListMaxPages)
}

// GetInstance describes one instance. Returns (nil, nil) when the documented
// 404 answer proves the instance is gone; cluster-scoped not-found codes are
// not instance answers, so they surface as-is.
func (s *hsmService) GetInstance(ctx context.Context, instanceId string, timeout time.Duration) (map[string]interface{}, error) {
	request := map[string]interface{}{"InstanceId": instanceId}
	response, err := hsmReadCall(ctx, s.client, "GetInstance", request, timeout)
	if err != nil {
		if hsmIsInstanceNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	instance, ok := response["Instance"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("GetInstance response does not contain a readable Instance object")
	}
	return instance, nil
}
