package bastionhost

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tea "github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// The policy APIs are shared by the alicloud_bastionhost_policy resource and
// the alicloud_bastionhost_policies data source, so their actions, error codes
// and describe/list helpers live here rather than in either consumer's file.
const (
	policyCreateAction = "CreatePolicy"
	policyGetAction    = "GetPolicy"
	policyListAction   = "ListPolicies"
	policyModifyAction = "ModifyPolicy"
	policyDeleteAction = "DeletePolicy"
)

// policyNotFoundCode is the dedicated code the GetPolicy and DeletePolicy APIs
// answer with when the target policy itself does not exist.
const policyNotFoundCode = "PolicyNotFound"

// errPolicyNotFound marks an answer this package has already classified as
// "the policy itself does not exist": policyDescribeOnce wraps the dedicated
// API answer with it, so every later caller (Read, the two waits, the update
// read-back) recognizes it structurally instead of re-matching the raw
// answer. It is a plain sentinel wrapped with %w rather than a custom error
// type, for the same planner reason as errPolicyStillExists below: the CI
// AccTest impact planner treats a new Error method in a changed service file
// as an unbounded interface dispatch and blocks the test scope.
var errPolicyNotFound = errors.New("the policy does not exist")

// policyIsNotFound reports whether an error proves the target policy itself
// no longer exists. Only dedicated signals count: the sentinel
// policyDescribeOnce wraps around an already-classified answer, or an API
// error whose code is exactly policyNotFoundCode. Message substrings ("...
// not found" texts, the NotFound regex), generic 404 statuses, object-level
// codes an expired instance, a missing project or another object answers
// with (OBJECT_NOT_FOUND, Commodity.BizError.InvalidStatus,
// PROJECT_NOT_FOUND) and code names embedded in a wrapper's text are all
// deliberately not matched: an error that does not prove the policy is gone
// must surface — Read keeps the state, Delete fails instead of reporting
// done, and the read-back does not stop — rather than be mistaken for the
// policy having disappeared.
func policyIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errPolicyNotFound) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		return tea.StringValue(sdkErr.Code) == policyNotFoundCode
	}
	var serverErr *sdkerrors.ServerError
	if errors.As(err, &serverErr) {
		return serverErr.ErrorCode() == policyNotFoundCode
	}
	return false
}

// IsPolicyNotFound is the exported form of policyIsNotFound, for consumers
// outside the package (the acceptance tests' destroy check): the sentinel
// policyDescribeOnce wraps around a classified GetPolicy answer hides the raw
// answer from errs.NotFoundError's top-level type switch, so those consumers
// need this classifier instead of re-matching the answer's text or status.
func IsPolicyNotFound(err error) bool {
	return policyIsNotFound(err)
}

// policyDescribeOnce issues one GetPolicy call and maps its response. The
// composite resource ID "InstanceId:PolicyId" is the same format the sibling
// sub-resources of this package use. projectId is the project the policy is
// scoped to; GetPolicy accepts the same ProjectId the create/modify requests
// carry, so a policy created inside a project stays reachable on read by
// passing it along (0 means the policy is not project-scoped and the
// parameter is omitted). Keeping the call itself retry-free lets each caller
// own exactly one retry layer on top of it (see DescribePolicy and
// policyWaitForReadBack).
func (s *Service) policyDescribeOnce(ctx context.Context, id string, projectId int64) (object map[string]interface{}, err error) {
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return object, errs.WrapError(err)
	}
	instanceId, policyId := parts[0], parts[1]

	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"InstanceId": instanceId,
		"PolicyId":   policyId,
	}
	if projectId > 0 {
		request["ProjectId"] = projectId
	}
	response, err := s.client.RpcPost("Yundun-bastionhost", "2019-12-09", policyGetAction, nil, request, false)
	logs.AddDebug(policyGetAction, response, request)
	if err != nil {
		if policyIsNotFound(err) {
			// The dedicated answer is re-wrapped around the sentinel so the
			// callers recognize it structurally (errors.Is) instead of
			// re-matching the raw answer's text or status. A failed call can
			// carry no response at all, so the request id is appended only
			// when the answer actually provided one.
			if requestId, ok := response["RequestId"].(string); ok && requestId != "" {
				return object, fmt.Errorf("the policy %s does not exist: %w (request id: %s)", id, errPolicyNotFound, requestId)
			}
			return object, fmt.Errorf("the policy %s does not exist: %w", id, errPolicyNotFound)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, policyGetAction, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Policy", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Policy", response)
	}
	object, ok := v.(map[string]interface{})
	if !ok {
		return object, errs.WrapErrorf(fmt.Errorf("the Policy field of %s is not an object", policyGetAction), errs.FailedGetAttributeMsg, id, "$.Policy", response)
	}
	return object, nil
}

// DescribePolicy reads one policy of a bastion host instance back through
// GetPolicy, retrying transient errors. New code follows R5.8: the call runs
// through helper.RetryWithPolicy with DefaultReadPolicy and the SDK
// auto-retry off, so RetryWithPolicy stays the only owner of retries.
func (s *Service) DescribePolicy(ctx context.Context, id string, projectId int64) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.policyDescribeOnce(ctx, id, projectId)
	})
}

// ListPoliciesPage reads one page of ListPolicies. The filters map is copied
// into the request as-is; only non-empty filter values should be placed in it.
// policies is the page slice, totalCount is the API's TotalCount.
func (s *Service) ListPoliciesPage(ctx context.Context, instanceId string, pageNumber, pageSize int64, filters map[string]interface{}) (policies []interface{}, totalCount int64, err error) {
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"InstanceId": instanceId,
		"PageNumber": pageNumber,
		"PageSize":   pageSize,
	}
	for k, v := range filters {
		request[k] = v
	}
	response, err := helper.RetryWithPolicy(ctx, 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RpcPost("Yundun-bastionhost", "2019-12-09", policyListAction, nil, request, false)
	})
	logs.AddDebug(policyListAction, response, request)
	if err != nil {
		return nil, 0, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, policyListAction, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Policies", response)
	if err != nil {
		return nil, 0, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, instanceId, "$.Policies", response)
	}
	policies, _ = v.([]interface{})
	totalCount, err = responseInt64(response["TotalCount"])
	if err != nil {
		return nil, 0, errs.WrapErrorf(err, "converting the TotalCount of %s to an integer", policyListAction)
	}
	return policies, totalCount, nil
}

// policyListSameNameOnce issues one ListPolicies call for the policies a name
// already matches, without any retry layer. It backs the pre-create ownership
// snapshot of alicloud_bastionhost_policy's Create: the snapshot wants a fast,
// single answer taken before the write runs, and a listing that fails simply
// disables the abandoned-create reconciliation instead of delaying the create,
// so neither DefaultReadPolicy retries nor a poll is wanted here. The call
// carries the caller's context — the snapshot runs under the create's
// operation deadline, so a slow or stuck listing is abandoned with the rest of
// the create instead of blocking past the timeout the SDK's own retry budget
// would allow, and an already-expired deadline aborts it before a request is
// sent. projectId is the scope the create request will carry (0 means
// unscoped and the parameter is omitted), and PageNumber/PageSize follow
// ListPoliciesPage: one large page is enough, because the name filter leaves
// at most a handful of matches.
func (s *Service) policyListSameNameOnce(ctx context.Context, instanceId, policyName string, projectId int64) (policies []interface{}, err error) {
	request := map[string]interface{}{
		"RegionId":   s.client.RegionId,
		"InstanceId": instanceId,
		"PageNumber": 1,
		"PageSize":   helper.PageSizeLarge,
		"PolicyName": policyName,
	}
	if projectId > 0 {
		request["ProjectId"] = projectId
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("the pre-create same-name listing was not issued because the create's deadline was already gone: %w", err)
	}
	response, err := s.client.RpcPostWithContext(ctx, "Yundun-bastionhost", "2019-12-09", policyListAction, nil, request)
	logs.AddDebug(policyListAction, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, policyListAction, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Policies", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, instanceId, "$.Policies", response)
	}
	policies, _ = v.([]interface{})
	return policies, nil
}

// policyReadBackPolicy builds the retry policy of a read-back poll. A create
// read-back passes notFoundPending=true: the write is accepted before the
// policy is readable, so a not-found GetPolicy is eventual-consistency
// pending and keeps polling. An update read-back passes false: after
// ModifyPolicy a not-found means the policy was deleted out of band, so
// polling it as pending would only burn the update timeout and bury the real
// cause — the not-found must fail the read-back immediately instead.
func policyReadBackPolicy(notFoundPending bool) helper.RetryPolicy {
	policy := helper.DefaultReadPolicy()
	if notFoundPending {
		policy = policy.WithExtraRetryable(func(err error) bool {
			return policyIsNotFound(err)
		})
	}
	return policy
}

// policyWaitForReadBack polls GetPolicy until the policy becomes visible. The
// create read-back (notFoundPending=true) treats a not-found GetPolicy as a
// pending condition rather than a terminal one, because the create is
// accepted before the policy is readable; the update read-back
// (notFoundPending=false) returns a not-found immediately — a modified policy
// that answers not-found is gone, and the caller reports it instead of
// polling to the timeout. A terminal GetPolicy failure is surfaced
// immediately either way. The poll goes through policyDescribeOnce rather
// than DescribePolicy so this retry layer is the only one: DescribePolicy
// would add its own 5-minute transient-error retry between the polling
// attempts and slow the loop down.
func policyWaitForReadBack(ctx context.Context, client *tfclient.AliyunClient, id string, projectId int64, timeout time.Duration, notFoundPending bool) (map[string]interface{}, error) {
	svc := NewService(client)
	return helper.RetryWithPolicy(ctx, timeout, policyReadBackPolicy(notFoundPending), func() (map[string]interface{}, error) {
		return svc.policyDescribeOnce(ctx, id, projectId)
	})
}

// errPolicyStillExists marks a GetPolicy read of the delete wait that still
// finds the policy. It is the retryable condition of policyWaitForDeleted:
// the retry layer keeps polling while the policy is readable and stops at the
// not-found that confirms the delete. It is a plain sentinel wrapped with %w
// rather than a custom error type: the CI AccTest impact planner treats a
// new Error method in a changed service file as an unbounded interface
// dispatch and blocks the test scope.
var errPolicyStillExists = errors.New("still exists")

// policyWaitForDeleted polls GetPolicy until the policy answers not-found,
// which confirms a DeletePolicy write has taken effect. The wait follows the
// same single-retry-layer shape as the read-back (R5.8): the poll itself goes
// through the retry-free policyDescribeOnce, and helper.RetryWithPolicy owns
// the pacing — DefaultReadPolicy retries transient read errors between the
// polls, and the extra retryable maps the still-exists condition to an
// unlimited budget, so the poll continues until the not-found (success), a
// terminal describe error, or the overall timeout.
func policyWaitForDeleted(ctx context.Context, client *tfclient.AliyunClient, id string, projectId int64, timeout time.Duration) error {
	svc := NewService(client)
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errPolicyStillExists)
	})
	_, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		_, err := svc.policyDescribeOnce(ctx, id, projectId)
		if err != nil {
			if policyIsNotFound(err) {
				// The policy is gone; the nil error ends the wait successfully.
				return nil, nil
			}
			return nil, err
		}
		return nil, fmt.Errorf("the policy %s %w", id, errPolicyStillExists)
	})
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("the policy %s still exists after %s: %w", id, timeout, err)
	}
	return err
}
