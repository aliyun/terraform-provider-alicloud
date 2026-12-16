package dlfnext

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// permissionService wraps the DlfNext permission APIs. The type is named per
// batch so this file stays compilable alongside the parallel catalog delivery
// before both changes reach master.
type permissionService struct {
	client *connectivity.AliyunClient
}

func newPermissionService(client *connectivity.AliyunClient) *permissionService {
	return &permissionService{client: client}
}

// permissionAction builds the permission path with the catalog id escaped as
// one path segment so reserved characters cannot change the request path.
func permissionAction(catalogId string, suffix string) string {
	return "/dlf/v1/auth/permissions/" + url.PathEscape(catalogId) + "/" + suffix
}

// permissionPermissionLister lists one page of permissions for a catalog.
type permissionPermissionLister func(resourceType, pageToken string, maxResults int) ([]interface{}, string, error)

// ListPermissionsWithTimeout lists one page of permissions of one resource
// type. Server-side filters beyond the required resourceType are applied by
// the caller (ListPermissions filtering is not relied upon for identity).
func (s *permissionService) ListPermissionsWithTimeout(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) (objects []interface{}, nextToken string, err error) {
	// A non-positive budget must fail fast (R-ERR-03, formal review F-04 of
	// review_b632a4f35a6e3296981cd831a761dfa8): RetryWithPolicy installs no
	// deadline for timeout<=0, so the list would retry without bound and the
	// caller would read the outer cancel as its own failure.
	if err := permissionOperationBudgetError(ctx, timeout); err != nil {
		return objects, nextToken, err
	}
	client := s.client
	action := permissionAction(catalogId, "list")
	request := make(map[string]interface{})
	query := make(map[string]*string)
	if resourceType != "" {
		v := resourceType
		query["resourceType"] = &v
	}
	if pageToken != "" {
		v := pageToken
		query["pageToken"] = &v
	}
	if maxResults > 0 {
		v := fmt.Sprint(maxResults)
		query["maxResults"] = &v
	}

	var response map[string]interface{}
	response, err = helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy().WithExtraRetryable(isPermissionCatalogNotReadyError), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry("DlfNext", "2025-03-10", action, query, nil, nil)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return objects, nextToken, errs.WrapErrorf(err, errs.DefaultErrorMsg, catalogId, action, errs.AlibabaCloudSdkGoERROR)
	}
	nextToken = ""
	if v, ok := response["nextPageToken"]; ok && v != nil {
		nextToken = fmt.Sprint(v)
	}
	if v, ok := response["permissions"].([]interface{}); ok {
		objects = v
	}
	return objects, nextToken, nil
}

// listAllPermissions pages ListPermissions until the token is empty. The
// lister is injectable so pagination can be unit-tested without a backend.
func listAllPermissions(ctx context.Context, lister permissionPermissionLister, resourceType string) ([]interface{}, error) {
	var all []interface{}
	token := ""
	for page := 0; ; page++ {
		if page >= 1000 {
			return nil, fmt.Errorf("ListPermissions exceeded 1000 pages; refusing to keep paging")
		}
		objects, next, err := lister(resourceType, token, 100)
		if err != nil {
			return nil, err
		}
		all = append(all, objects...)
		if next == "" {
			return all, nil
		}
		if next == token {
			return nil, fmt.Errorf("ListPermissions returned the same page token twice; aborting to avoid a loop")
		}
		token = next
	}
}

// BatchGrantPermissionsWithTimeout grants (upserts) one batch of permission
// objects. The API reports per-entry failures in the response body with HTTP
// 200, so the parsed body is returned for the caller to classify.
func (s *permissionService) BatchGrantPermissionsWithTimeout(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
	return s.postPermissionBatch(ctx, catalogId, "batchgrant", permissions, timeout)
}

// BatchRevokePermissionsWithTimeout revokes one batch of permission objects.
func (s *permissionService) BatchRevokePermissionsWithTimeout(ctx context.Context, catalogId string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
	return s.postPermissionBatch(ctx, catalogId, "batchrevoke", permissions, timeout)
}

func (s *permissionService) postPermissionBatch(ctx context.Context, catalogId string, suffix string, permissions []interface{}, timeout time.Duration) (map[string]interface{}, error) {
	// Same fast-fail as the list (F-04): a non-positive budget must surface as
	// DeadlineExceeded instead of an unbounded write retry.
	if err := permissionOperationBudgetError(ctx, timeout); err != nil {
		return nil, err
	}
	client := s.client
	action := permissionAction(catalogId, suffix)
	request := map[string]interface{}{
		"permissions": permissions,
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraRetryable(isPermissionCatalogNotReadyError), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaPost("DlfNext", "2025-03-10", action, make(map[string]*string), nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, catalogId, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// permissionBatchFailureError inspects the batch response body: the API can
// return HTTP 200 with success=false and a failurePermissions list. A body
// without the success flag (e.g. an empty 200 body) carries no failure
// signal: transport failures surface as call errors, and a false "failed
// without details" here would repudiate a grant that took effect.
func permissionBatchFailureError(response map[string]interface{}, permissionDesc string) error {
	if response == nil {
		return nil
	}
	if raw, ok := response["success"]; !ok || raw == nil {
		return nil
	}
	success, _ := response["success"].(bool)
	if success {
		return nil
	}
	problems := make([]string, 0)
	if failures, ok := response["failurePermissions"].([]interface{}); ok {
		for _, raw := range failures {
			failure, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			problems = append(problems, fmt.Sprintf("errorCode=%q errorMessage=%q", permissionStringValue(failure["errorCode"]), permissionStringValue(failure["errorMessage"])))
		}
	}
	if len(problems) == 0 {
		if message := permissionStringValue(response["errorMessage"]); message != "" {
			return fmt.Errorf("batch permission call for %s failed: %s", permissionDesc, message)
		}
		return fmt.Errorf("batch permission call for %s failed without details", permissionDesc)
	}
	return fmt.Errorf("batch permission call for %s failed: %s", permissionDesc, strings.Join(problems, "; "))
}

// permissionCatalogAbsentSignatures are the message phrases the DlfNext
// permission APIs use on the 403s that prove the catalog no longer resolves
// for this account: an id that does not exist or belongs to another account,
// and a catalog that has already been deleted (formal review F-01 of
// review_1e1fc3783c9e3fa1938fd5f1704f8554, reproduced against the real
// service: ListPermissions of a deleted catalog answers 403 "has already
// been deleted", which the old single-phrase matcher missed so refresh and
// destroy were blocked instead of removing the resource from management).
var permissionCatalogAbsentSignatures = []string{
	"does not exist or does not belong to",
	"has already been deleted",
}

// permissionOperationBudgetError guards an API call behind a timeout budget
// (the same contract as catalogOperationBudgetError and
// vpcConfigOperationBudgetError, formal review F-04 of
// review_b632a4f35a6e3296981cd831a761dfa8): a budget that is already spent
// returns DeadlineExceeded before any request, so an exhausted or zero
// operation timeout cannot silently degrade into an unbounded retry (the
// retry policy has unlimited throttling retries, which the installed deadline
// is what bounds) or a zero-iteration verification that reads as a business
// failure.
func permissionOperationBudgetError(ctx context.Context, timeout time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if timeout <= 0 {
		return context.DeadlineExceeded
	}
	return nil
}

// permissionCatalogAbsentMessage reports whether the error text carries one of
// the catalog-absent signatures.
func permissionCatalogAbsentMessage(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, signature := range permissionCatalogAbsentSignatures {
		if strings.Contains(msg, signature) {
			return true
		}
	}
	return false
}

// isPermissionCatalogAbsentError matches the responses that prove the
// permission's catalog no longer resolves for this account. DlfNext reports
// these conditions as a plain 403 without a dedicated error code, so the
// message match stays necessary, but it is anchored to the structured SDK
// error (an HTTP 403/404 answer) so an unrelated client error carrying
// similar text -- e.g. an account-level 403 without DlfNext privilege --
// cannot remove a live permission from the state.
// The typed not-found check runs per layer while the ComplexError chain is
// unwrapped manually (ComplexError does not implement Unwrap), and it is
// signature-gated like the status branch: the DlfNext APIs never answer a
// typed 404 for a catalog that no longer resolves (they answer the 403s the
// signatures describe), so an unrelated typed 404 -- a wrong path, a gateway
// answer, a 2xx body carrying the literal code "404" which IsTypedNotFound
// also honors -- must not remove a live permission from the state (F-05,
// formal review of review_6d4b7104bfbc3cb7b182e840ec17ac70). Only the
// provider's own not-found path (IsProviderNotFound, a ComplexError built
// with NotFoundMsg) is accepted without a message: it is itself the proof of
// absence.
func isPermissionCatalogAbsentError(err error) bool {
	if err == nil {
		return false
	}
	for err != nil {
		if errs.IsProviderNotFound(err) {
			return true
		}
		if errs.IsTypedNotFound(err) && permissionCatalogAbsentMessage(err) {
			return true
		}
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		if e, ok := err.(*tea.SDKError); ok {
			switch tea.IntValue(e.StatusCode) {
			case 403, 404:
				if permissionCatalogAbsentMessage(err) {
					return true
				}
			}
		}
		return false
	}
	return false
}

// isPermissionCatalogNotReadyError matches the 403 returned while the catalog
// is not in a valid (RUNNING) status yet. It is wired into the retry policies
// of the list and batch calls as an extra retryable: grants and revokes issued
// right after catalog creation would otherwise fail immediately instead of
// using the operation timeout budget to wait the initialization out.
func isPermissionCatalogNotReadyError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "is not in a valid status")
}

// permissionStringValue stringifies an API value with a nil guard.
func permissionStringValue(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// FindPermissionByIdentity returns the remote permission object matching the
// given identity fields, or nil when absent. It is the exported read path the
// acceptance checks use to verify the real ListPermissions state.
func FindPermissionByIdentity(ctx context.Context, client *connectivity.AliyunClient, catalogId, principal, resourceType, database, table, function, view, access string) (map[string]interface{}, error) {
	service := newPermissionService(client)
	identity := permissionIdentity{
		catalogId:    catalogId,
		principal:    principal,
		resourceType: resourceType,
		database:     database,
		table:        table,
		function:     function,
		view:         view,
		access:       access,
	}
	objects, err := listAllPermissions(ctx, func(filterResourceType, token string, maxResults int) ([]interface{}, string, error) {
		return service.ListPermissionsWithTimeout(ctx, catalogId, filterResourceType, token, maxResults, permissionReadTimeout)
	}, resourceType)
	if err != nil {
		return nil, err
	}
	for _, raw := range objects {
		if object, ok := raw.(map[string]interface{}); ok && identity.matches(object) {
			return object, nil
		}
	}
	return nil, nil
}

// FindPermissionByIdentityPage returns every permission of one resource type
// in a catalog. The acceptance cleanup uses it to revoke what a failed test
// left behind before dropping its fixture catalog.
func FindPermissionByIdentityPage(ctx context.Context, client *connectivity.AliyunClient, catalogId, resourceType string) ([]interface{}, error) {
	service := newPermissionService(client)
	return listAllPermissions(ctx, func(filterResourceType, token string, maxResults int) ([]interface{}, string, error) {
		return service.ListPermissionsWithTimeout(ctx, catalogId, filterResourceType, token, maxResults, permissionReadTimeout)
	}, resourceType)
}

// permRemainingUntil clamps a passed deadline to zero.
func permRemainingUntil(deadline time.Time) time.Duration {
	r := time.Until(deadline)
	if r < 0 {
		return 0
	}
	return r
}
