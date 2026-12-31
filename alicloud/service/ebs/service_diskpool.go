package ebs

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	diskPoolProduct = "ebs"
	diskPoolVersion = "2021-07-30"

	// The DiskPool lifecycle statuses the CRM contract declares: Creating,
	// Running and Deleting. The live service transitions too fast for the
	// transitional statuses to be captured (create and delete probes both go
	// straight to the next stable outcome), so the contract set is used
	// directly (formal review F-12).
	diskPoolStatusCreating = "Creating"
	diskPoolStatusRunning  = "Running"
	diskPoolStatusDeleting = "Deleting"

	// diskPoolDeletedWaiterStatus is the delete waiter's terminal status. The
	// delete refresh function reports it once GetDiskPool no longer finds the
	// DiskPool, and a found row passes its real status through — including the
	// soft-deleted Deleted status the live service echoes before a full
	// NotFound, which AI review 269464793 captured. The sentinel reuses that
	// same string deliberately: the delete waiter settles on either terminal
	// outcome (QA V-01), and Read plus the create/update waiter fail states
	// treat the echoed Deleted status as gone through diskPoolReadGoneStatus
	// and diskPoolWaiterFailStatuses, so all state machines agree on the word
	// (AI review 269591771).
	diskPoolDeletedWaiterStatus = "Deleted"
)

// diskPoolRetryableErrorCodes are the exact 403 codes a DiskPool write retries
// before it executes: OperationDenied.InvalidStatus (the DiskPool lifecycle
// status denies the write; the product marks it transient) and
// LastTokenProcessing (documented by the public API: a request with the same
// ClientToken is still executing and should be retried later).
var diskPoolRetryableErrorCodes = map[string]struct{}{
	"OperationDenied.InvalidStatus": {},
	"LastTokenProcessing":           {},
}

// diskPoolRetryableError matches those codes exactly. WithExtraCodes cannot be
// used here: its shared matcher treats an expected code as a prefix of the
// observed one, so the public terminal OperationDenied would also retry.
func diskPoolRetryableError(err error) bool {
	if err == nil {
		return false
	}
	switch e := err.(type) {
	case *tea.SDKError:
		_, ok := diskPoolRetryableErrorCodes[tea.StringValue(e.Code)]
		return ok
	case *errors.ServerError:
		_, ok := diskPoolRetryableErrorCodes[e.ErrorCode()]
		return ok
	case *errs.ProviderError:
		_, ok := diskPoolRetryableErrorCodes[e.ErrorCode()]
		return ok
	case *common.Error:
		_, ok := diskPoolRetryableErrorCodes[e.Code]
		return ok
	case *errs.ComplexError:
		return diskPoolRetryableError(e.Cause)
	default:
		return false
	}
}

// diskPoolWriteRetryPolicy covers the idempotent DiskPool writes (Update,
// ModifyDiskPoolAttribute and Delete). Besides the transient infrastructure and
// 5xx budgets, it retries the two pre-execution 403 codes in
// diskPoolRetryableErrorCodes within the operation budget.
var diskPoolWriteRetryPolicy = helper.DefaultWritePolicy().WithExtraRetryable(diskPoolRetryableError)

// diskPoolCreateRetryPolicy keeps Create replay-safe. The public ClientToken
// contract only describes a client request identifier and gives no dedup
// scope, validity window or response-recovery guarantee, so Create follows
// NonIdempotentWritePolicy: only pre-execution rejections (throttling and the
// two retryable 403 codes) retry within the operation budget, while 5xx and
// transport errors are returned immediately to avoid creating a duplicate
// DiskPool.
var diskPoolCreateRetryPolicy = helper.NonIdempotentWritePolicy().WithExtraRetryable(diskPoolRetryableError)

// GetDiskPool reports a missing DiskPool through either code, so all are
// matched before a NotFound error is synthesized. NoSuchResource is what the
// live GetDiskPool returns (HTTP 404) once a deleted DiskPool is fully gone;
// verified against the real service in the ACC environment (real-cloud
// contract capture, request id 01A29805-19C4-5207-8E2A-7709ED393617).
var diskPoolNotFoundCodes = []string{"InvalidResource.NotFound", "InvalidResourceId.NotFound", "NoSuchResource"}

// DiskPool API timeout used by the shared service methods; user-configurable
// lifecycle budgets are applied by the resource before these calls.
const diskPoolServiceTimeout = 5 * time.Minute

func (s *EbsService) diskPoolRpcPost(ctx context.Context, action string, request map[string]interface{}, timeout time.Duration, policy helper.RetryPolicy) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		return s.client.RpcPostWithContext(ctx, diskPoolProduct, diskPoolVersion, action, map[string]interface{}{}, request)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

// CreateDiskPool creates a DiskPool. ClientToken identifies the request
// across retries of the same attempt but the public contract does not promise
// idempotent replay, so the conservative create policy retries only
// pre-execution rejections and never replays an ambiguous 5xx or timeout.
func (s *EbsService) CreateDiskPool(ctx context.Context, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	return s.diskPoolRpcPost(ctx, "CreateDiskPool", request, timeout, diskPoolCreateRetryPolicy)
}

// DescribeDiskPool returns the DiskPool object. A missing DiskPool is reported
// as a NotFound error so callers can converge state.
func (s *EbsService) DescribeDiskPool(ctx context.Context, id, regionId string) (object map[string]interface{}, err error) {
	request := map[string]interface{}{
		"DiskPoolId": id,
		"RegionId":   regionId,
	}
	response, err := s.diskPoolRpcPost(ctx, "GetDiskPool", request, diskPoolServiceTimeout, helper.DefaultReadPolicy())
	if err != nil {
		if errs.IsExpectedErrors(err, diskPoolNotFoundCodes) {
			return object, errs.WrapErrorf(errs.NotFoundErr("DiskPool", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDiskPool", errs.AlibabaCloudSdkGoERROR)
	}

	raw, err := jsonpath.Get("$.DiskPool", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.DiskPool", response)
	}
	diskPool, ok := raw.(map[string]interface{})
	if !ok || len(diskPool) == 0 {
		// A successful GetDiskPool whose $.DiskPool is missing or malformed is
		// an abnormal response, not an authoritative "entity does not exist"
		// signal — only the API's not-found codes carry that meaning. Reporting
		// an error keeps callers from dropping a DiskPool that still exists
		// (review F-27).
		return object, errs.WrapErrorf(fmt.Errorf("GetDiskPool returned no parsable DiskPool object"), errs.FailedGetAttributeMsg, id, "$.DiskPool", response)
	}
	return diskPool, nil
}

// ListDiskPools reads a single page of DiskPools. The aliyun CLI issues this
// action over HTTP GET with every parameter in the query string (confirmed
// with --cli-dry-run), and live calls verify that GET binds the full
// parameter set: in-range paging (PageNumber=2 of 2, request id
// 01A29891-0C71-5D6A-B4E4-862DE49F6559) and the repeated <name>.N array
// encoding for the array filters (request id
// 01A29892-7170-5D2B-B9B4-AFA143A8905B). The CLI's POST mode carries the same
// parameters in the query string too (--cli-dry-run), so the offline
// contract's POST body wire_location has no positive live evidence, and the
// action keeps the CLI's verified GET wire shape (formal review F-15). The
// server clamps an out-of-range PageNumber to the last page instead of
// returning an empty page, which the data source paging loop accounts for
// (data_source_diskpools.go).
func (s *EbsService) ListDiskPools(ctx context.Context, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcGetWithContext(ctx, diskPoolProduct, diskPoolVersion, "ListDiskPools", request, nil)
	})
	logs.AddDebug("ListDiskPools", response, request)
	return response, err
}

// UpdateDiskPool updates the DiskPool capacity. A retried update re-requests
// the same absolute target capacity, so re-applying it converges on the same
// desired state and the idempotent write policy applies. The policy also
// retries the pre-execution 403 codes OperationDenied.InvalidStatus and
// LastTokenProcessing.
func (s *EbsService) UpdateDiskPool(ctx context.Context, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	return s.diskPoolRpcPost(ctx, "UpdateDiskPool", request, timeout, diskPoolWriteRetryPolicy)
}

// ModifyDiskPoolAttribute updates the DiskPool auto-resize policy. A retried
// call re-sends the same complete target policy, so the idempotent write policy
// applies and retries the pre-execution 403 codes OperationDenied.InvalidStatus
// and LastTokenProcessing.
func (s *EbsService) ModifyDiskPoolAttribute(ctx context.Context, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	return s.diskPoolRpcPost(ctx, "ModifyDiskPoolAttribute", request, timeout, diskPoolWriteRetryPolicy)
}

// DeleteDiskPool deletes the DiskPool. A missing DiskPool counts as a successful
// delete so repeated destroys converge. The write policy retries the
// pre-execution 403 codes OperationDenied.InvalidStatus and
// LastTokenProcessing. ClientToken is built once per delete call, before the
// retry closure, so every retry of the same delete reuses it.
func (s *EbsService) DeleteDiskPool(ctx context.Context, id, regionId string, timeout time.Duration) error {
	request := map[string]interface{}{
		"DiskPoolId":  id,
		"RegionId":    regionId,
		"ClientToken": helper.BuildClientToken("DeleteDiskPool"),
	}
	_, err := s.diskPoolRpcPost(ctx, "DeleteDiskPool", request, timeout, diskPoolWriteRetryPolicy)
	if err != nil && !errs.IsExpectedErrors(err, diskPoolNotFoundCodes) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteDiskPool", errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// DiskPoolStateRefreshFunc reports the DiskPool status for lifecycle waits.
// The provider's own not-found error — synthesized by DescribeDiskPool from
// the API's not-found codes — returns an empty status so the delete wait can
// terminate on absence; any other error, including a non-resource-level HTTP
// 404, is an error instead of being mistaken for absence (Codex P1-1).
func (s *EbsService) DiskPoolStateRefreshFunc(ctx context.Context, id, regionId string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeDiskPool(ctx, id, regionId)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		currentStatus := fmt.Sprint(object["Status"])
		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DiskPoolDeleteStateRefreshFunc reports the waiter status for the delete
// wait. Deletion converges through two terminal outcomes — GetDiskPool
// reports the soft-deleted status, or the DiskPool is no longer found — so
// the "no longer found" outcome is reported as the diskPoolDeletedWaiterStatus
// sentinel: the delete waiter targets that status and settles on either
// outcome instead of polling until the timeout while the service keeps
// returning a soft-deleted status (QA V-01). A found row passes its real
// status through, so a transitional row keeps the wait polling.
func (s *EbsService) DiskPoolDeleteStateRefreshFunc(ctx context.Context, id, regionId string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeDiskPool(ctx, id, regionId)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				// The DiskPool is gone. The status is reported on a non-nil
				// object so the waiter settles through its target even though
				// the describe no longer returns a real one. Only the
				// provider's own not-found error carries that meaning; a
				// non-resource-level HTTP 404 is an error, so the waiter does
				// not report a delete that never happened (Codex P1-1).
				return map[string]interface{}{"Status": diskPoolDeletedWaiterStatus}, diskPoolDeletedWaiterStatus, nil
			}
			return nil, "", errs.WrapError(err)
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

// diskPoolUpdatePendingCapacity is the waiter status reported after
// UpdateDiskPool while the remote CapacityGb has not reached the requested
// target. It never appears in the waiter target list, so the wait keeps
// polling instead of completing on the pre-update Running status.
const diskPoolUpdatePendingCapacity = "Running_CapacityPending"

// DiskPoolUpdateStateRefreshFunc waits for the capacity change even when
// the DiskPool reports Running throughout the resize.
func (s *EbsService) DiskPoolUpdateStateRefreshFunc(ctx context.Context, id, regionId string, targetCapacityGb int64, isShrink bool, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeDiskPool(ctx, id, regionId)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		currentStatus := fmt.Sprint(object["Status"])
		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		waiterStatus, err := diskPoolUpdateWaiterStatus(object, targetCapacityGb, isShrink)
		if err != nil {
			return nil, "", err
		}
		return object, waiterStatus, nil
	}
}

// diskPoolUpdateWaiterStatus checks whether a Running DiskPool has converged
// on the requested capacity. Expansion accepts capacity >= target because
// automatic expansion can overshoot the requested size; shrink requires exact
// equality (capacity == target) so an unexpected lower capacity never settles
// into an inconsistent state.
func diskPoolUpdateWaiterStatus(object map[string]interface{}, targetCapacityGb int64, isShrink bool) (string, error) {
	status := fmt.Sprint(object["Status"])
	if status == diskPoolStatusRunning {
		raw, ok := object["CapacityGb"]
		if !ok || raw == nil {
			return diskPoolUpdatePendingCapacity, nil
		}
		capacity, err := diskPoolInt64(raw)
		if err != nil {
			return "", fmt.Errorf("$.DiskPool.CapacityGb: %s", err)
		}
		if (!isShrink && capacity < targetCapacityGb) || (isShrink && capacity != targetCapacityGb) {
			return diskPoolUpdatePendingCapacity, nil
		}
	}
	return status, nil
}
