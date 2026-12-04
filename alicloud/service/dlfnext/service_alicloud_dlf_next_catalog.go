package dlfnext

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

type Service struct {
	client *connectivity.AliyunClient
}

const (
	catalogCollectionAction = "/dlf/v1/catalogs"
	catalogCleanupTimeout   = 2 * time.Minute
)

func NewService(client *connectivity.AliyunClient) *Service {
	return &Service{client: client}
}

// CreateCatalog sends the non-idempotent create request once. The caller owns
// the decision to persist a pending identity when the response is ambiguous.
func (s *Service) CreateCatalog(request map[string]interface{}) (response map[string]interface{}, err error) {
	response, err = s.client.RoaPost("DlfNext", "2025-03-10", catalogCollectionAction, map[string]*string{}, nil, request, false)
	logs.AddDebug(catalogCollectionAction, response, request)
	return response, err
}

// AlterCatalog applies the requested option changes with one shared deadline.
func (s *Service) AlterCatalog(ctx context.Context, id string, updates map[string]interface{}, removals []interface{}, deadline time.Time) error {
	if len(updates) == 0 && len(removals) == 0 {
		return nil
	}
	remaining := remainingUntil(deadline)
	if err := ctx.Err(); err != nil {
		return err
	}
	if budgetErr := catalogOperationBudgetError(ctx, remaining); budgetErr != nil {
		return budgetErr
	}
	action := catalogAction(id)
	body := map[string]interface{}{}
	if len(updates) > 0 {
		body["updates"] = updates
	}
	if len(removals) > 0 {
		body["removals"] = removals
	}
	response, err := helper.RetryWithPolicy(ctx, remaining, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RoaPost("DlfNext", "2025-03-10", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// DropCatalog deletes a catalog. DropCatalog can return 403 while creation is
// still in progress, so that response remains retryable alongside transients.
func (s *Service) DropCatalog(ctx context.Context, id string, deadline time.Time) error {
	remaining := remainingUntil(deadline)
	if err := ctx.Err(); err != nil {
		return err
	}
	if budgetErr := catalogOperationBudgetError(ctx, remaining); budgetErr != nil {
		return budgetErr
	}
	action := catalogAction(id)
	policy := helper.DefaultWritePolicy().WithExtraRetryable(isCatalogBeingCreatedError)
	response, err := helper.RetryWithPolicy(ctx, remaining, policy, func() (map[string]interface{}, error) {
		return s.client.RoaDelete("DlfNext", "2025-03-10", action, map[string]*string{}, nil, nil, false)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// DescribeCatalog reads one catalog. The default 1-minute retry budget is for
// callers that do not share a Create/Delete deadline.
func (s *Service) DescribeCatalog(ctx context.Context, id string) (object map[string]interface{}, err error) {
	return s.DescribeCatalogWithRetryTimeout(ctx, id, 1*time.Minute)
}

// DescribeCatalogWithRetryTimeout is the deadline-aware get. retryTimeout
// bounds the retry loop; an in-flight request is not preempted, so one
// trailing call may slightly exceed it.
func (s *Service) DescribeCatalogWithRetryTimeout(ctx context.Context, id string, retryTimeout time.Duration) (object map[string]interface{}, err error) {
	if budgetErr := catalogOperationBudgetError(ctx, retryTimeout); budgetErr != nil {
		return object, budgetErr
	}
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string

	action := catalogAction(id)
	request = make(map[string]interface{})
	query = make(map[string]*string)

	response, err = helper.RetryWithPolicy(ctx, retryTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry("DlfNext", "2025-03-10", action, query, nil, nil)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if IsCatalogNotFoundError(err) {
			return object, errs.WrapErrorf(errs.NotFoundErr("DlfNextCatalog", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// ListCatalogsWithTimeout lists one page of catalogs with a caller-supplied
// retry budget (the data source shares one deadline across all pages).
func (s *Service) ListCatalogsWithTimeout(ctx context.Context, catalogNamePattern string, pageToken string, maxResults int, timeout time.Duration) (objects []interface{}, nextToken string, err error) {
	if budgetErr := catalogOperationBudgetError(ctx, timeout); budgetErr != nil {
		return objects, nextToken, budgetErr
	}
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	action := "/dlf/v1/catalogs"
	request = make(map[string]interface{})
	query := make(map[string]*string)

	if catalogNamePattern != "" {
		v := catalogNamePattern
		query["catalogNamePattern"] = &v
	}
	if pageToken != "" {
		v := pageToken
		query["pageToken"] = &v
	}
	if maxResults > 0 {
		v := fmt.Sprint(maxResults)
		query["maxResults"] = &v
	}

	response, err = helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry("DlfNext", "2025-03-10", action, query, nil, nil)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return objects, nextToken, errs.WrapErrorf(err, errs.DefaultErrorMsg, "list", action, errs.AlibabaCloudSdkGoERROR)
	}

	nextToken = ""
	if v, ok := response["nextPageToken"]; ok && v != nil {
		nextToken = fmt.Sprint(v)
	}
	if v, ok := response["catalogs"].([]interface{}); ok {
		objects = v
	}
	return objects, nextToken, nil
}

// WaitForCatalogRunning waits for asynchronous creation. A brief NotFound is
// pending because a newly-created catalog may not be visible immediately.
func (s *Service) WaitForCatalogRunning(ctx context.Context, id string, deadline time.Time) error {
	remaining := remainingUntil(deadline)
	if budgetErr := catalogOperationBudgetError(ctx, remaining); budgetErr != nil {
		return budgetErr
	}
	stateConf := &retry.StateChangeConf{
		Pending: []string{"NOT_FOUND", "NEW", "INITIALIZING"},
		Target:  []string{"RUNNING"},
		Timeout: remaining,
		Refresh: func() (interface{}, string, error) {
			object, err := s.DescribeCatalogWithRetryTimeout(ctx, id, remainingUntil(deadline))
			if err != nil {
				if IsCatalogNotFoundError(err) {
					return object, "NOT_FOUND", nil
				}
				return nil, "", errs.WrapError(err)
			}
			value, err := jsonpath.Get("status", object)
			if err != nil {
				return nil, "", errs.WrapErrorf(err, "reading status from DlfNext Catalog %s", id)
			}
			if value == nil {
				return nil, "", errs.WrapErrorf(fmt.Errorf("field %q is missing", "status"), "reading status from DlfNext Catalog %s", id)
			}
			status := fmt.Sprint(value)
			if status != "NEW" && status != "INITIALIZING" && status != "RUNNING" {
				return object, status, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, status))
			}
			return object, status, nil
		},
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// WaitForCatalogGone polls GetCatalog until the catalog is absent or DELETED.
func (s *Service) WaitForCatalogGone(ctx context.Context, id string, deadline time.Time) error {
	remaining := remainingUntil(deadline)
	if budgetErr := catalogOperationBudgetError(ctx, remaining); budgetErr != nil {
		return budgetErr
	}
	backoff := newCatalogBackoff(3*time.Second, 30*time.Second)
	return retry.RetryContext(ctx, remaining, func() *retry.RetryError {
		object, err := s.DescribeCatalogWithRetryTimeout(ctx, id, remainingUntil(deadline))
		if err != nil {
			if IsCatalogNotFoundError(err) {
				return nil
			}
			if catalogRetryableError(err) {
				if waitErr := backoff.Wait(ctx, remainingUntil(deadline)); waitErr != nil {
					return retry.NonRetryableError(waitErr)
				}
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		status := fmt.Sprint(object["status"])
		switch status {
		case "DELETED":
			return nil
		case "DELETE_FAILED":
			return retry.NonRetryableError(errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, status)))
		}
		return retry.RetryableError(fmt.Errorf("DlfNext Catalog %s is still being deleted", id))
	})
}

// CleanupFailedCreate gives best-effort compensation its own short lifetime:
// the create context may already be cancelled when initialization fails.
func (s *Service) CleanupFailedCreate(ctx context.Context, name string) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), catalogCleanupTimeout)
	defer cancel()
	deadline, _ := cleanupCtx.Deadline()
	return runCatalogFailedCreateCleanup(deadline, func() error {
		return s.DropCatalog(cleanupCtx, name, deadline)
	}, func() error {
		return s.WaitForCatalogGone(cleanupCtx, name, deadline)
	})
}

func runCatalogFailedCreateCleanup(deadline time.Time, drop func() error, wait func() error) error {
	if remainingUntil(deadline) <= 0 {
		return context.DeadlineExceeded
	}
	err := drop()
	if IsCatalogNotFoundError(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return wait()
}

// catalogAction escapes the name as one path segment.
func catalogAction(id string) string {
	return catalogCollectionAction + "/" + url.PathEscape(id)
}

// remainingUntil clamps a deadline to zero.
func remainingUntil(deadline time.Time) time.Duration {
	remaining := time.Until(deadline)
	if remaining < 0 {
		return 0
	}
	return remaining
}

func catalogOperationBudgetError(ctx context.Context, timeout time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if timeout <= 0 {
		return context.DeadlineExceeded
	}
	return nil
}

func catalogRetryableError(err error) bool {
	return helper.ClassifyRetryError(err, nil) != helper.RetryClassNonRetryable
}

// IsCatalogNotFoundError rejects non-absence errors that merely contain NotFound text.
func IsCatalogNotFoundError(err error) bool {
	for err != nil {
		if errs.IsProviderNotFound(err) || errs.IsTypedNotFound(err) {
			return true
		}
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		if e, ok := err.(*tea.SDKError); ok {
			switch tea.StringValue(e.Code) {
			case "CatalogNotFound", "NotFound":
				return true
			}
		}
		return false
	}
	return false
}

// isCatalogBeingCreatedError matches DropCatalog's 403 while the catalog is
// still in NEW/INITIALIZING; NeedRetry does not cover this status.
func isCatalogBeingCreatedError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "is being created")
}

// isCatalogAlreadyExistsError reports an explicit already-exists response.
func isCatalogAlreadyExistsError(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsExpectedErrors(err, []string{"AlreadyExist", "CatalogAlreadyExists", "DuplicateCatalog", "Duplicate"}) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "already exist")
}

// isCatalogExplicitClientError reports a client-side validation/permission
// error (HTTP 400/401/403) that proves the create could not have succeeded.
// Throttling is matched by the current policy classifier regardless of status:
// the backend can deliver throttling with HTTP 400, and those must stay retryable.
func isCatalogExplicitClientError(err error) bool {
	if err == nil {
		return false
	}
	if isCatalogAlreadyExistsError(err) {
		return false
	}
	if isCatalogBeingCreatedError(err) {
		return false
	}
	e, ok := err.(*tea.SDKError)
	if !ok || e.StatusCode == nil {
		return false
	}
	switch tea.IntValue(e.StatusCode) {
	case 400, 401, 403:
		return !catalogRetryableError(err)
	}
	return false
}

// IsCatalogBackendCapacityError matches the specific DLF cleanup-quota /
// environment-capacity phrases. It is intentionally narrow: generic wording
// such as "exceed the maximum" also appears in throttling responses.
func IsCatalogBackendCapacityError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, sig := range []string{
		"too many catalogs",
		"catalogs being cleaned up",
		"approximately 48 hours",
		"catalog quota",
	} {
		if strings.Contains(msg, sig) {
			return true
		}
	}
	return false
}

// catalogBackoff is an exponential backoff with +/-25% jitter. Wait honors
// context cancellation and never sleeps past the caller's budget.
type catalogBackoff struct {
	current time.Duration
	max     time.Duration
}

func newCatalogBackoff(initial, max time.Duration) *catalogBackoff {
	return &catalogBackoff{current: initial, max: max}
}

func (b *catalogBackoff) Wait(ctx context.Context, budget time.Duration) error {
	if budget <= 0 {
		return context.DeadlineExceeded
	}
	sleep := b.current
	jitterRange := sleep / 4
	if jitterRange > 0 {
		sleep = sleep + time.Duration(rand.Int63n(int64(2*jitterRange+1))) - jitterRange
	}
	if sleep < 0 {
		sleep = 0
	}
	if budget > 0 && sleep > budget {
		sleep = budget
	}
	if sleep > 0 {
		timer := time.NewTimer(sleep)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	b.current *= 2
	if b.current > b.max {
		b.current = b.max
	}
	return nil
}
