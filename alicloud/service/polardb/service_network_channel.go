package polardb

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// The network channel API family lives on the 2017-08-01 version of PolarDB.
// It exposes CreateNetworkChannel, DescribeNetworkChannel and
// DeleteNetworkChannel only, so a channel is created and removed but never
// modified in place.
const networkChannelAPIVersion = "2017-08-01"

// networkChannelCallBudget bounds one channel request and every retry it may
// spawn. It is a variable so tests can shorten the wait; production code never
// changes it.
var networkChannelCallBudget = 5 * time.Minute

// networkChannelWritePolicy returns the retry policy for the channel writes
// (CreateNetworkChannel and DeleteNetworkChannel). On top of
// DefaultWritePolicy it retries the cluster-wide refusals the service answers
// while the owning cluster is busy — the errs.OperationDeniedDBStatus family
// the rest of the package retries the same way (see resource_endpoint.go's
// Create loop). OperationDenied.DBClusterStatus is deliberately left out
// here: it needs the cluster-status-aware waiting that Create's and Delete's
// outer loops already own, and retrying it blindly would spin without waiting
// for the cluster. These codes are 4xx refusals — the service proved it did
// not apply the write — so retrying them does not change which errors reach
// the unconfirmed-write handling, and the call budget's exhaustion recovers
// the final refusal the same way (see networkChannelRpcPostWithPolicy).
func networkChannelWritePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraRetryable(func(err error) bool {
		if networkChannelClusterStatusDenied(err) {
			return false
		}
		return errs.IsExpectedErrors(err, errs.OperationDeniedDBStatus)
	})
}

// networkChannelRpcPostWithPolicy sends one network channel request under the
// given retry policy. RetryWithPolicy owns every retry decision and the
// transport issues one attempt per call. A request whose lifecycle context
// ended before any attempt launched provably never reached the service, so the
// error carries connectivity.ErrRpcRequestNotSent — the sentinel that lets the
// unconfirmed-write handling tell a definite failure from an in-flight outcome
// it must reconcile (the cloudfirewall explicit proxy resource follows the same
// rule for its writes).
//
// When the call budget (or the lifecycle context) ends between attempts, the
// retry loop reports the bare context error and discards the last attempt's
// answer. That answer still carries the service's verdict: a refusal it gave
// after every attempt completed proves the write was not applied, and the
// context error must not erase that proof — the refusal decides the write's
// classification instead. An attempt still in flight when the budget ends keeps
// the outcome unknown: its completion races with the return, and a write that
// applied after the last refusal would be misjudged.
func networkChannelRpcPostWithPolicy(ctx context.Context, client *connectivity.AliyunClient, typeName, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%w: %s was not sent: %w", connectivity.ErrRpcRequestNotSent, action, ctxErr), errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	opCtx, cancel := context.WithTimeout(ctx, networkChannelCallBudget)
	defer cancel()
	var attempted atomic.Bool
	var attemptsMu sync.Mutex
	var attemptsLaunched, attemptsCompleted int
	var lastAttemptErr error
	call := func() (map[string]interface{}, error) {
		attempted.Store(true)
		attemptsMu.Lock()
		attemptsLaunched++
		attemptsMu.Unlock()
		response, attemptErr := client.RpcPostWithContext(opCtx, "polardb", networkChannelAPIVersion, action, nil, request)
		attemptsMu.Lock()
		// lastAttemptErr records the latest completed attempt's answer, success
		// included: a success nils it, so a late completion cannot let an
		// earlier refusal decide a write that was applied.
		lastAttemptErr = attemptErr
		attemptsCompleted++
		attemptsMu.Unlock()
		return response, attemptErr
	}
	response, err := helper.RetryWithPolicy(opCtx, 0, policy, call)
	if err != nil {
		attemptsMu.Lock()
		inFlight := attemptsLaunched - attemptsCompleted
		lastErr := lastAttemptErr
		attemptsMu.Unlock()
		if !attempted.Load() {
			// The context ended before RetryWithPolicy launched the attempt, so
			// it reports the bare context error: the request provably never
			// left the client, and the sentinel records that for the callers.
			err = fmt.Errorf("%w: %s was not sent: %w", connectivity.ErrRpcRequestNotSent, action, err)
		} else if inFlight == 0 && lastErr != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) && networkChannelRefused(lastErr) {
			// The budget ended after every attempt completed, and the retry
			// loop replaced the service's final refusal with the context
			// error. The refusal — the service's own answer — still proves the
			// write was not applied, so it survives in the chain the callers
			// classify.
			err = fmt.Errorf("%s: the retry budget ended while the service kept refusing the write; the final refusal still proves it was not applied: %w", action, lastErr)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

// networkChannelDescribe calls DescribeNetworkChannel and flattens the answer.
// vpcId narrows the query when the same channel name exists in several VPCs of
// one cluster; resourceGroupId scopes the query to a resource group.
//
// The service does not echo VpcId for every channel (observed live: a channel
// created with a VPC is listed without it), so the vpcId filter keeps a channel
// whose echo is empty and drops one only when a non-empty echo proves it lives
// in another VPC.
func networkChannelDescribe(ctx context.Context, client *connectivity.AliyunClient, typeName, dbClusterId, channelName, vpcId, resourceGroupId string) ([]map[string]interface{}, error) {
	request := map[string]interface{}{
		"RegionId":    client.RegionId,
		"DBClusterId": dbClusterId,
	}
	if channelName != "" {
		request["ChannelName"] = channelName
	}
	if vpcId != "" {
		request["VpcId"] = vpcId
	}
	if resourceGroupId != "" {
		request["ResourceGroupId"] = resourceGroupId
	}
	response, err := networkChannelRpcPostWithPolicy(ctx, client, typeName, "DescribeNetworkChannel", request, helper.DefaultReadPolicy())
	if err != nil {
		return nil, err
	}
	channels, _, err := flattenNetworkChannels(response["ChannelInfos"], dbClusterId, client.RegionId, channelName)
	if err != nil {
		if requestID, ok := response["RequestId"].(string); ok && requestID != "" {
			err = fmt.Errorf("DescribeNetworkChannel RequestId %s: %w", requestID, err)
		}
		return nil, errs.WrapError(err)
	}
	if vpcId != "" {
		filtered := make([]map[string]interface{}, 0, len(channels))
		for _, channel := range channels {
			echoed, _ := channel["vpc_id"].(string)
			if echoed == "" || echoed == vpcId {
				filtered = append(filtered, channel)
			}
		}
		channels = filtered
	}
	return channels, nil
}

// networkChannelFind returns the single channel that dbClusterId, channelName
// and the optional vpcId address, or nil when the service reports no such
// channel. More than one match is an error: the name no longer identifies one
// channel and guessing would manage the wrong one. With vpcId given, a match
// count above one means the service did not report the VPC of those channels,
// so they cannot be told apart.
func networkChannelFind(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, channelName, vpcId string) (map[string]interface{}, error) {
	channels, err := networkChannelDescribe(ctx, client, networkChannelTypeName, dbClusterId, channelName, vpcId, "")
	if err != nil {
		return nil, err
	}
	switch len(channels) {
	case 0:
		return nil, nil
	case 1:
		return channels[0], nil
	default:
		if vpcId == "" {
			return nil, fmt.Errorf("DescribeNetworkChannel returned %d channels named %s on cluster %s; provide the vpc_id to identify one", len(channels), channelName, dbClusterId)
		}
		return nil, fmt.Errorf("DescribeNetworkChannel returned %d channels named %s on cluster %s with vpc_id %s; the service does not report the VPC of every channel, so they cannot be told apart", len(channels), channelName, dbClusterId, vpcId)
	}
}

// networkChannelClusterNotFoundCode is the verified business code the service
// answers with when the cluster owning the channel no longer exists. A channel
// cannot exist without its cluster, so this verdict removes the channel.
const networkChannelClusterNotFoundCode = "InvalidDBClusterId.NotFound"

// networkChannelStableClusterStatus is the only cluster status in which the
// service's channel answer settles the channel's fate. A cluster that has just
// come up runs a maintenance window first (observed as "Maintaining" for tens
// of minutes): DescribeNetworkChannel answers an empty list for the cluster's
// channels during the window, and the channel writes are refused with
// OperationDenied.DBClusterStatus. An empty channel list is therefore only
// authoritative once the cluster is gone or Running.
const networkChannelStableClusterStatus = "Running"

// networkChannelClusterStatusDeniedCode is the verified business code the
// service answers a channel write with while the owning cluster is not
// operable. The channel itself still exists in that case, so the write is
// retried once the cluster returns to a stable status.
const networkChannelClusterStatusDeniedCode = "OperationDenied.DBClusterStatus"

// networkChannelClusterStatus reads the status of the cluster that owns the
// channel. found reports whether the cluster is still listed; a cluster that
// no longer appears is gone and takes the channel with it. The plain cluster
// ID encoding follows the package's existing DescribeDBClusters calls: the
// list filter does not accept the JSON array form.
func networkChannelClusterStatus(ctx context.Context, client *connectivity.AliyunClient, dbClusterId string) (status string, found bool, err error) {
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBClusterIds": dbClusterId,
	}
	response, err := networkChannelRpcPostWithPolicy(ctx, client, networkChannelTypeName, "DescribeDBClusters", request, helper.DefaultReadPolicy())
	if err != nil {
		return "", false, err
	}
	items, ok := response["Items"].(map[string]interface{})
	if !ok || items == nil {
		return "", false, fmt.Errorf("DescribeDBClusters returned no Items: %#v", response)
	}
	rawClusters, present := items["DBCluster"]
	if !present {
		return "", false, fmt.Errorf("DescribeDBClusters returned Items without DBCluster: %#v", response)
	}
	// The shape is asserted instead of discarded: a response the code cannot
	// read is not evidence that the cluster (and its channel) disappeared.
	clusters, ok := rawClusters.([]interface{})
	if !ok {
		return "", false, fmt.Errorf("DescribeDBClusters returned an unrecognized DBCluster shape %T: %#v", rawClusters, response)
	}
	for _, raw := range clusters {
		cluster, _ := raw.(map[string]interface{})
		if cluster == nil {
			continue
		}
		if id, _ := cluster["DBClusterId"].(string); strings.TrimSpace(id) == dbClusterId {
			state, _ := cluster["DBClusterStatus"].(string)
			return strings.TrimSpace(state), true, nil
		}
	}
	return "", false, nil
}

// networkChannelAbsenceCorroborated reports whether the service settles the
// channel's absence — the proof a state-removing read requires. A cluster that
// no longer exists proves it on its own: a channel cannot exist without its
// cluster. Otherwise the empty filtered lookup must be corroborated:
// DescribeNetworkChannel over the same scope without the name filter settles
// the question once the cluster is Running: a list that reports the cluster's
// channels with none of this name proves the absence, and an empty list is the
// service's own report that the cluster holds none — the only channel's delete
// was followed by exactly that answer (observed live, 2026-12-16, RequestId
// 01A27B32-F8A1-5BAF-B866-93E286DFD7C1), and an import scope answered the
// same way on 2026-12-15 while the channel was truly absent. Counting the
// honest empty answer as unproven would leave the last channel's delete,
// refresh and import structurally unable to converge (review_d3f50489 F-02).
// A cluster that is not Running — the maintenance window a write triggers —
// still hides its channels, and a failed read or a channel that appears keeps
// the state the same way.
//
// The delete confirmation requires this same proof: once the cluster settles,
// the wait ends with the absence settled instead of polling the budget away.
func networkChannelAbsenceCorroborated(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, channelName, vpcId string) (bool, error) {
	channel, err := networkChannelFind(ctx, client, dbClusterId, channelName, vpcId)
	if err != nil {
		// A missing cluster takes the channel with it; any other failure keeps
		// the state and its diagnostics.
		if networkChannelClusterGone(err) {
			return true, nil
		}
		return false, err
	}
	if channel != nil {
		return false, nil
	}
	status, found, err := networkChannelClusterStatus(ctx, client, dbClusterId)
	if err != nil {
		return false, err
	}
	if !found {
		return true, nil
	}
	if status != networkChannelStableClusterStatus {
		return false, nil
	}
	channels, err := networkChannelDescribe(ctx, client, networkChannelTypeName, dbClusterId, "", vpcId, "")
	if err != nil {
		return false, err
	}
	if len(channels) == 0 {
		// A Running cluster settles the scope's channels: the empty answer is
		// the service's own report that the cluster holds none, which is the
		// absence this lookup was corroborating.
		return true, nil
	}
	for _, channel := range channels {
		if name, _ := channel["channel_name"].(string); name == channelName {
			return false, nil
		}
	}
	return true, nil
}

// networkChannelClusterStatusDenied reports whether err carries the verified
// business code for a write the service refused because of the cluster's
// status. Only that exact code counts: a generic 403 keeps the normal failure
// handling, because it does not prove the channel still exists. The refusal
// must also be proven not applied — Create's and Delete's outer loops re-send
// the write once this reports true, and each does it its own safe way: Create
// rebuilds the request inside its loop, so every re-send carries a fresh
// ClientToken (helper.BuildClientToken mints a unique one per call), while
// Delete builds its request once outside the loop and re-sends that same map,
// whose fixed ClientToken keeps the replay idempotent per the service's
// contract — so a 5xx answer carrying the code does not count: its outcome is
// unknown, and the write stays with the transport's same-token replay and the
// unconfirmed-write reconciliation instead of a re-send that could apply the
// write twice.
func networkChannelClusterStatusDenied(err error) bool {
	if err == nil {
		return false
	}
	sdkErr := networkChannelSdkError(err)
	if sdkErr == nil {
		return false
	}
	if strings.TrimSpace(tea.StringValue(sdkErr.Code)) != networkChannelClusterStatusDeniedCode {
		return false
	}
	// The status rule networkChannelRefused follows: a 4xx answer proves the
	// refusal, and a verdict decoded without an HTTP status still carries the
	// service's decision. Anything else — a 5xx answer above all — leaves the
	// write's outcome unproven.
	status := tea.IntValue(sdkErr.StatusCode)
	return status == 0 || (status >= 400 && status < 500)
}

// networkChannelClusterGone reports whether err carries the verified business
// code for a cluster that no longer exists. Only that exact code counts: a
// generic 404, an authentication failure or an unreadable answer keeps the
// channel's state and its diagnostics. The verdict must also be proven to be
// the service's own decision: a 5xx answer carrying the code leaves the
// outcome unknown — the gateway can speak the code while the request never
// reached the cluster — so it must not clear the state or complete a delete
// (review_d3f50489 F-03); a 4xx answer, or a verdict decoded without an HTTP
// status, does.
func networkChannelClusterGone(err error) bool {
	if err == nil {
		return false
	}
	sdkErr := networkChannelSdkError(err)
	if sdkErr == nil {
		return false
	}
	if strings.TrimSpace(tea.StringValue(sdkErr.Code)) != networkChannelClusterNotFoundCode {
		return false
	}
	// The status rule networkChannelRefused follows: a 4xx answer proves the
	// verdict was the service's own decision, and a verdict decoded without an
	// HTTP status still carries it. Anything else — a 5xx answer above all —
	// leaves the outcome unproven.
	status := tea.IntValue(sdkErr.StatusCode)
	return status == 0 || (status >= 400 && status < 500)
}

// networkChannelSdkError returns the SDK error behind the provider wrappers.
// Create and Delete errors are wrapped by the retry helper (errs.ComplexError)
// that predates errors.Unwrap and carries its cause directly.
func networkChannelSdkError(err error) *tea.SDKError {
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

// networkChannelErrorMatches reports whether target appears in the wrapped
// error chain, including the provider's ComplexError layers.
func networkChannelErrorMatches(err, target error) bool {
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

// networkChannelRefused reports whether the write provably was not applied: the
// service rejected the request outright (a decoded 4xx answer or an explicit
// rejection), or the request never left the client because the lifecycle
// context ended before the transport began. A 5xx answer, an unreadable
// response or a transport failure stays unknown and is reconciled against
// DescribeNetworkChannel instead.
func networkChannelRefused(err error) bool {
	if err == nil {
		return false
	}
	if networkChannelErrorMatches(err, connectivity.ErrRpcRequestNotSent) {
		return true
	}
	if networkChannelErrorMatches(err, connectivity.ErrRpcRejectedResponse) {
		return true
	}
	sdkErr := networkChannelSdkError(err)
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

// networkChannelUnconfirmedWrite reports whether a failed Create or Delete call
// may still have been applied. Anything that is neither a decoded refusal nor a
// provably unsent request — including an expired or cancelled operation context
// whose write was already in flight — leaves the outcome unknown.
func networkChannelUnconfirmedWrite(err error) bool {
	if err == nil {
		return false
	}
	return !networkChannelRefused(err)
}
