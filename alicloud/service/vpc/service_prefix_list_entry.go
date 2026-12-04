package vpc

import (
	"context"
	stderrors "errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// prefixListEntryReadTimeout bounds a single Describe/List retry loop when the caller's
// context carries no shorter deadline. It matches the read budget the SDKv2
// DescribeVpcPrefixList uses.
const prefixListEntryReadTimeout = 1 * time.Minute

// prefixListEntryMaxResults is the page size used when listing prefix list entries.
// GetVpcPrefixListEntries has no Cidr filter, so every read walks the full entry set;
// the contract accepts 1 to 100. 100 minimises the read amplification of a refresh:
// each entry resource triggers its own full walk, so a list of E entries costs one
// walk × ⌈E/page⌉ requests per resource (a 50-entry list over 50 resources is 150
// requests at 20 per page, 50 at 100). Pagination correctness does not lean on the
// small page: the unit test walks a stubbed entry set that spans more than one page
// at whatever this constant is, and the ACC pagination scenario — capped at 41
// entries by the test account's 50-entry per-list quota — asserts the API's NextToken
// contract through the test helper's own independent 20-entry page walk.
const prefixListEntryMaxResults = 100

// isPrefixListEntrySetUnreadable reports whether an entry-set read failed because its
// own read budget expired on a hung call, without observing the entry set. Callers
// that can decide the outcome through an idempotent write instead of the read use
// this to skip their pre-read.
func isPrefixListEntrySetUnreadable(err error) bool {
	return stderrors.Is(err, context.DeadlineExceeded) ||
		(err != nil && strings.Contains(err.Error(), "context deadline exceeded"))
}

// prefixListEntryWaitMarker is a non-nil placeholder returned by wait refreshes for
// wait states that are not backed by a live entry (the entry's absence, the parent
// list's deletion). retry.StateChangeConf only matches Target and Pending states
// against non-nil refresh results; a nil result is treated as "resource not found"
// and, after 21 such polls, fails the wait with "couldn't find resource (N retries)"
// even when the nil result is exactly the wait's target state. Every state a wait
// can conclude from therefore returns this marker instead of nil.
type prefixListEntryWaitMarker struct{}

// prefixListEntryModifyRetryCodes are the ModifyVpcPrefixList error codes that prove
// the write was not applied and can be retried within the operation timeout: status
// transitions, concurrent modifications of the same prefix list, and in-flight previous
// tokens. GetVpcPrefixListEntries and ListPrefixLists are reads and use the read policy.
// The spellings below are the client-visible POP codes of operations/ModifyVpcPrefixList,
// whose 13 declared codes are known to be incomplete, so an undeclared code stays when
// independent evidence says it is emitted. Two confirmed answers shaped this list:
// ServiceUnavailable is the declared spelling of the backend's transient
// OperationFailed.ServiceUnavailable (the cspec maps backendErrorCode to errorCode),
// so the OperationFailed.-prefixed twin never matched and is gone; VPC_TASK_CONFLICT
// is not declared on this API and never matched either — cross-process conflicts
// surface as IncorrectStatus.PrefixList here, and the VPC-side declaration gap for
// VPC_TASK_CONFLICT on ModifyVpcPrefixList belongs to the VPC team, not this resource.
// UnknownError stays: it is the generic transient the VPC write paths retry (route
// entries, flow logs, VPCs) and it was observed on this API's entry removal; an
// Add/Remove of the same CIDR is idempotent, so retrying it is safe even though the
// code alone cannot prove the first write was not applied.
var prefixListEntryModifyRetryCodes = []string{
	"IncorrectStatus.PrefixList",
	"IncorrectStatus.PrefixListRelation",
	"IncorrectStatus",
	"OperationConflict",
	"SystemBusy",
	"LastTokenProcessing",
	"OperationFailed.LastTokenProcessing",
	"ServiceUnavailable",
	"UnknownError",
}

// prefixListEntryModifyRejectedCodes are the ModifyVpcPrefixList error codes that
// prove the service evaluated the request and refused to create the entry: the
// list is missing, the entry count is at or beyond the family's cap (the
// CidrCountExceedMaxCount of the review), other quota fences, a duplicate CIDR,
// malformed parameters, and protected or shared parents. They answer the
// "accepted, unknown or rejected" question Create asks of a failed Modify: a
// code in this list means no entry was created, so the resource must be left
// with an empty state (a phantom ID would have the next refresh resolve the
// composite ID against a list that never received the entry, and a later
// destroy of that phantom could instead delete an unrelated entry another
// config added for the same CIDR).
//
// The classification is deliberately conservative in the other direction: only
// these codes count as rejections. Everything else — a context deadline that
// fired mid-flight, an undecodable or lost response, a retry budget exhausted
// into a deadline error, or any code not listed here — keeps the recovery path
// of persisting the ID, because the entry's existence is unknown and a
// persisted-but-absent entry self-corrects on the next refresh.
//
// No full code here is a prefix of, or prefixed by, any full code in
// prefixListEntryModifyRetryCodes, so the two lists partition the documented
// codes. The one cross match the matcher allows is a truncated code: the
// prefix-match direction exists for codes the SDK or gateway delivers shorter
// than documented, and a bare "OperationFailed" is a prefix of both
// OperationFailed.LastTokenProcessing (retry) and
// OperationFailed.CidrCountExceedMaxCount (rejected). That spelling names no
// deterministic verdict, so the classifier consults the retry whitelist first
// and keeps a retry-family code on the recovery path. The Remove-only codes
// (OperationDenied.RemoveCountExceedExistCount) and the share-operation code
// are inert for the Add classifier: they cannot be returned by an Add, and
// listing them keeps the list complete against the API's documented code set.
var prefixListEntryModifyRejectedCodes = []string{
	"ResourceNotFound.PrefixList",
	"OperationFailed.CidrCountExceedMaxCount",
	"QuotaExceeded.PrefixListCidrCount",
	"VPC_RULE_QUOTA_CHECK_ERROR",
	"OperationDenied.QuotaExceededWithNetworkAcl",
	"DuplicatedParam.CidrBlock",
	"IllegalParam.CidrBlock",
	"IllegalParam.CidrName",
	"OperationDenied.SystemPrefixList",
	"OperationDenied.PrefixList",
	"OperationFailed.OperateShareResource",
	"OperationDenied.RemoveCountExceedExistCount",
}

// isPrefixListEntryModifyRejected reports whether a ModifyVpcPrefixList failure
// is a deterministic business rejection (see prefixListEntryModifyRejectedCodes)
// rather than an unknown-outcome failure. errs.IsExpectedErrors unwraps the
// ComplexError the service layer wraps the client error in and matches the SDK
// error code, so this works on the error Create actually receives.
func isPrefixListEntryModifyRejected(err error) bool {
	// A code the retry family owns — including one surfaced after the retry
	// budget ran out — names a transient or in-flight condition, never a
	// verdict that the entry was not created.
	if errs.IsExpectedErrors(err, prefixListEntryModifyRetryCodes) {
		return false
	}
	return errs.IsExpectedErrors(err, prefixListEntryModifyRejectedCodes)
}

// prefixListEntryLocks serialises write operations per prefix list. ModifyVpcPrefixList
// pushes the full CIDR list state machine (LastTokenProcessing/OperationConflict), so two
// concurrent Terraform operations on entries of the same prefix list — the cross-module
// scenario this resource exists for — otherwise spend the whole timeout in conflicting
// retries. The map is keyed by PrefixListId, mirroring the per-resource keying of the AWS
// GlobalMutexKV pattern. The slot is a buffered channel rather than a sync.Mutex so an
// operation still queued on the slot can be abandoned when its context is cancelled
// (a Terraform interrupt or a parent deadline), instead of blocking until it acquires
// a slot it can no longer use.
var prefixListEntryLocks sync.Map // map[string]chan struct{}

// lockPrefixListEntry acquires the in-process write slot for one prefix list, aborting
// when ctx is cancelled before the slot becomes free. It returns the unlock function and
// whether the slot was acquired; the unlock function must be called exactly once after a
// successful acquisition.
func lockPrefixListEntry(ctx context.Context, prefixListId string) (func(), bool) {
	v, _ := prefixListEntryLocks.LoadOrStore(prefixListId, make(chan struct{}, 1))
	sem := v.(chan struct{})
	select {
	case sem <- struct{}{}:
		return func() { <-sem }, true
	case <-ctx.Done():
		return nil, false
	}
}

// prefixListEntryService wraps the VPC 2016-04-28 calls used by
// alicloud_vpc_prefix_list_entry. It is deliberately separate from VpcServiceV2: that
// struct's methods predate context plumbing and do not paginate
// GetVpcPrefixListEntries, while this resource must abort retries on context
// cancellation and read entries past the first page.
type prefixListEntryService struct {
	client *connectivity.AliyunClient
}

// DescribePrefixList returns the ListPrefixLists object of one prefix list. A missing
// prefix list answers with an empty result rather than an error code, so the not-found
// case is detected here and reported as a provider NotFound error.
func (s *prefixListEntryService) DescribePrefixList(ctx context.Context, prefixListId string) (map[string]interface{}, error) {
	action := "ListPrefixLists"
	request := map[string]interface{}{
		"PrefixListIds.1": prefixListId,
		"RegionId":        s.client.RegionId,
	}

	response, err := helper.RetryWithPolicy(ctx, prefixListEntryReadTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, prefixListId, action, errs.AlibabaCloudSdkGoERROR)
	}

	raw, ok := response["PrefixLists"].([]interface{})
	if !ok {
		// A deleted prefix list answers without the field at all; a missing or null
		// PrefixLists is an empty result, not a malformed one.
		if response["PrefixLists"] == nil {
			raw = nil
		} else {
			return nil, fmt.Errorf("listing prefix list %s: ListPrefixLists returned PrefixLists as %T, want an array", prefixListId, response["PrefixLists"])
		}
	}
	if len(raw) == 0 {
		return nil, errs.WrapErrorf(errs.NotFoundErr("PrefixList", prefixListId), errs.NotFoundMsg, fmt.Sprint(response["RequestId"]))
	}
	object, ok := raw[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("listing prefix list %s: ListPrefixLists returned a PrefixLists element as %T, want an object", prefixListId, raw[0])
	}
	return object, nil
}

// ListPrefixListEntries returns every entry of one prefix list, following the
// NextToken pagination to the end. GetVpcPrefixListEntries has no Cidr filter parameter,
// so matching a single entry against the full list is the caller's job.
func (s *prefixListEntryService) ListPrefixListEntries(ctx context.Context, prefixListId string) ([]map[string]interface{}, error) {
	action := "GetVpcPrefixListEntries"
	body := map[string]interface{}{
		"PrefixListId": prefixListId,
		"RegionId":     s.client.RegionId,
		"MaxResults":   prefixListEntryMaxResults,
	}

	entries := make([]map[string]interface{}, 0)
	for {
		response, err := helper.RetryWithPolicy(ctx, prefixListEntryReadTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, nil, body)
		})
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, prefixListId, action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, body)

		raw, ok := response["PrefixListEntry"].([]interface{})
		if !ok {
			// A response without the field or with a JSON null is an empty entry set,
			// matching the deleted-parent case; any other type means the response
			// shape changed and must not silently read as "no entries".
			if response["PrefixListEntry"] == nil {
				raw = nil
			} else {
				return nil, fmt.Errorf("reading entries of prefix list %s: GetVpcPrefixListEntries returned PrefixListEntry as %T, want an array", prefixListId, response["PrefixListEntry"])
			}
		}
		for i, item := range raw {
			entry, ok := item.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("reading entries of prefix list %s: PrefixListEntry[%d] is %T, want an object", prefixListId, i, item)
			}
			entries = append(entries, entry)
		}

		nextToken, _ := response["NextToken"].(string)
		if nextToken == "" {
			return entries, nil
		}
		body["NextToken"] = nextToken
	}
}

// FindPrefixListEntry returns the entry whose Cidr matches cidr, or nil when the prefix
// list holds no such entry. The comparison accepts both the exact string and, when both
// sides parse as CIDR, network equality: the service may normalise IPv6 CIDR spellings,
// and the normalised form must still correlate with the user's configuration.
func (s *prefixListEntryService) FindPrefixListEntry(ctx context.Context, prefixListId, cidr string) (map[string]interface{}, error) {
	entries, err := s.ListPrefixListEntries(ctx, prefixListId)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if prefixListEntryCidrEqual(fmt.Sprint(entry["Cidr"]), cidr) {
			return entry, nil
		}
	}
	return nil, nil
}

// prefixListEntryDescriptionValue returns the cloud description with the nil and
// non-string cases normalised to the empty string, so an entry created without a
// description (wantDescription "") compares equal to the cloud's empty value.
func prefixListEntryDescriptionValue(raw interface{}) string {
	if s, ok := raw.(string); ok {
		return s
	}
	return ""
}

// prefixListEntryCidrEqual reports whether two CIDR strings denote the same network.
// Exact matches short-circuit; otherwise both values must parse as CIDRs and their
// networks must be identical (10.0.0.0/8 vs 10.0.0.0/8 is exact, while IPv6 spellings
// such as 2001:db8::/32 and 2001:0db8::/32 only match through parsing).
func prefixListEntryCidrEqual(a, b string) bool {
	if a == b {
		return true
	}
	_, aNet, aErr := net.ParseCIDR(a)
	_, bNet, bErr := net.ParseCIDR(b)
	if aErr != nil || bErr != nil {
		return false
	}
	return aNet.String() == bNet.String()
}

// prefixListEntryCidrForApi returns the canonical spelling of a CIDR for the
// ModifyVpcPrefixList payload. The backend rejects non-canonical IPv6 spellings
// (for example 2408:4004:0000::/48) with IllegalParam.CidrBlock instead of
// normalising them, so the network form net.ParseCIDR produces is what goes on
// the wire. The configured spelling is kept in the state and the ID, and reads
// correlate the two through prefixListEntryCidrEqual, so no spurious diff
// appears.
func prefixListEntryCidrForApi(cidr string) string {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil || network == nil {
		return cidr
	}
	return network.String()
}

// ModifyPrefixListEntries calls ModifyVpcPrefixList with the caller's
// AddPrefixListEntry/RemovePrefixListEntry payload. The ClientToken is regenerated on
// every attempt, matching the SDKv2 prefix list resource: a retry follows a rejected
// request, not a lost response, so reusing the token would only collide with
// LastTokenProcessing. The per-prefix-list write slot is acquired by the resource
// methods before their operation timeout starts, and held across read-modify-write and
// the post-write waits.
func (s *prefixListEntryService) ModifyPrefixListEntries(ctx context.Context, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	action := "ModifyVpcPrefixList"
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraCodes(prefixListEntryModifyRetryCodes...), func() (map[string]interface{}, error) {
		request["ClientToken"] = helper.BuildClientToken(action)
		return s.client.RpcPostWithContext(ctx, "Vpc", "2016-04-28", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, fmt.Sprint(request["PrefixListId"]), action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// prefixListEntryStateRefreshFunc polls the prefix list status for
// retry.StateChangeConf. A prefix list that no longer exists reports the "Deleted"
// state, so a wait for "Created" fails while a wait for "Deleted" succeeds.
func (s *prefixListEntryService) prefixListEntryStateRefreshFunc(ctx context.Context, prefixListId string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribePrefixList(ctx, prefixListId)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return prefixListEntryWaitMarker{}, "Deleted", nil
			}
			return nil, "", errs.WrapError(err)
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

// WaitForPrefixListStatus polls ListPrefixLists until the prefix list Status reaches
// target. ModifyVpcPrefixList is asynchronous (@returnMode callback), so a success
// response does not prove the entries were applied yet.
func (s *prefixListEntryService) WaitForPrefixListStatus(ctx context.Context, prefixListId string, target []string, timeout time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending:    []string{"Modifying"},
		Target:     target,
		Refresh:    s.prefixListEntryStateRefreshFunc(ctx, prefixListId),
		Timeout:    timeout,
		Delay:      3 * time.Second,
		MinTimeout: 3 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// WaitForPrefixListEntry polls the entry set until the entry with cidr appears with the
// exact wantDescription. An update renames an existing entry in place and its write
// always carries a non-empty description (a clear is rejected before any write), so the
// comparison is unconditional: the entry must appear with exactly the description the
// operation wrote, and an empty wantDescription only occurs for an entry created
// without one.
func (s *prefixListEntryService) WaitForPrefixListEntry(ctx context.Context, prefixListId, cidr, wantDescription string, timeout time.Duration) (map[string]interface{}, error) {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"Absent"},
		Target:  []string{"Present"},
		Refresh: func() (interface{}, string, error) {
			entry, err := s.FindPrefixListEntry(ctx, prefixListId, cidr)
			if err != nil {
				return nil, "", errs.WrapError(err)
			}
			if entry == nil {
				return prefixListEntryWaitMarker{}, "Absent", nil
			}
			if prefixListEntryDescriptionValue(entry["Description"]) != wantDescription {
				return entry, "Absent", nil
			}
			return entry, "Present", nil
		},
		Timeout:    timeout,
		Delay:      3 * time.Second,
		MinTimeout: 3 * time.Second,
	}
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	if entry, ok := raw.(map[string]interface{}); ok {
		return entry, nil
	}
	return nil, nil
}

// WaitForPrefixListEntryRemoved polls the entry set until the entry with cidr is gone.
// A prefix list that no longer exists holds no entries either, so a missing prefix list
// counts as removed: GetVpcPrefixListEntries reports a deleted parent with an API error
// code rather than the provider NotFound DescribePrefixList produces, so both shapes
// are recognised here.
func (s *prefixListEntryService) WaitForPrefixListEntryRemoved(ctx context.Context, prefixListId, cidr string, timeout time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"Present"},
		Target:  []string{"Absent"},
		Refresh: func() (interface{}, string, error) {
			entry, err := s.FindPrefixListEntry(ctx, prefixListId, cidr)
			if err != nil {
				if errs.IsProviderNotFound(err) ||
					errs.IsExpectedErrors(err, []string{"ResourceNotFound.PrefixList", "InvalidPrefixListId.NotFound"}) {
					return prefixListEntryWaitMarker{}, "Absent", nil
				}
				return nil, "", errs.WrapError(err)
			}
			if entry == nil {
				return prefixListEntryWaitMarker{}, "Absent", nil
			}
			return entry, "Present", nil
		},
		Timeout:    timeout,
		Delay:      3 * time.Second,
		MinTimeout: 3 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}
