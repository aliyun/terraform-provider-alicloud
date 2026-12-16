package sandbox

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// CreateTeam calls POST /pop/2026-08-20/teams. The request body is the
// CreateTeamInput (teamName, description, plan, resourceGroupID). The created
// E2BTeam object is returned so the resource can set state without a second
// round-trip. Create has no idempotency token, so only pre-execution
// throttling rejections are retried (NonIdempotentWritePolicy).
func (s *Service) CreateTeam(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	action := pathPrefix + "teams"
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var response map[string]interface{}
	response, err := helper.RetryWithPolicy(ctx, sandboxCreateTimeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RoaPost(sandboxProduct, sandboxVersion, action, nil, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		// Create has no idempotency token, so the request is never replayed.
		// When the budget ends while the POST is still in flight, the server
		// may commit the team after the provider has already given up; a
		// blind retry would then create a second team. The error must say
		// the result is uncertain and point at terraform import (see the
		// ESA site_delivery_task precedent for the same contract).
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, errs.WrapErrorf(fmt.Errorf("CreateTeam result is uncertain after a single request; no create was replayed; the team may still have been committed server-side. Check whether a team named %q was created and use terraform import with the confirmed team_id before retrying: %w", stringValue(body, "teamName"), err), errs.DefaultErrorMsg, "team", action, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "team", action, errs.AlibabaCloudSdkGoERROR)
	}
	// A success envelope without a team payload (or a team object without
	// teamID) carries no identity. Accepting it would finish apply with a
	// null id and no diagnostic, drop the resource from state on the next
	// refresh and silently create a duplicate team on the next apply, so
	// surface the drift as an error with the same import guidance.
	object := extractObject(response, "team")
	if stringValue(object, "teamID") == "" {
		return nil, errs.WrapErrorf(fmt.Errorf("CreateTeam result is uncertain: the response carries no team payload with teamID, so the create may have been committed server-side. Check whether a team named %q was created and use terraform import with the confirmed team_id before retrying", stringValue(body, "teamName")), errs.DefaultErrorMsg, "team", action, errs.AlibabaCloudSdkGoERROR)
	}
	return object, nil
}

// DescribeTeam calls GET /pop/2026-08-20/teams/{teamID}. A not-found response is
// converted into errs.NotFoundError so the Read path can drop the resource.
func (s *Service) DescribeTeam(ctx context.Context, teamID string) (map[string]interface{}, error) {
	action := fmt.Sprintf("%steams/%s", pathPrefix, teamID)
	var response map[string]interface{}
	response, err := helper.RetryWithPolicy(ctx, sandboxReadTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaGetNoRetry(sandboxProduct, sandboxVersion, action, nil, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if notFound(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("Team", teamID), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, teamID, action, errs.AlibabaCloudSdkGoERROR)
	}
	return extractObject(response, "team"), nil
}

// UpdateTeam calls PUT /pop/2026-08-20/teams/{teamID}. UpdateTeamInput only
// updates explicitly passed fields, so the resource sends the non-null planned
// values. The updated E2BTeam object is returned.
func (s *Service) UpdateTeam(ctx context.Context, teamID string, body map[string]interface{}) (map[string]interface{}, error) {
	action := fmt.Sprintf("%steams/%s", pathPrefix, teamID)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var response map[string]interface{}
	response, err := helper.RetryWithPolicy(ctx, sandboxUpdateTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RoaPut(sandboxProduct, sandboxVersion, action, nil, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		if notFound(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("Team", teamID), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, teamID, action, errs.AlibabaCloudSdkGoERROR)
	}
	return extractObject(response, "team"), nil
}

// errTeamDeletePending marks a DeleteTeam poll observation that must keep
// waiting: the team is still in a lifecycle state that precedes deletion. The
// shared budgeted retry executor retries it through the poll policy's
// ExtraRetryable hook (RetryClassCustom is retried until the timeout).
var errTeamDeletePending = errors.New("team delete still in progress")

// DeleteTeam calls DELETE /pop/2026-08-20/teams/{teamID} and then waits for the
// team to leave the active/deleting lifecycle. The DELETE itself returns
// synchronously, but the resource transitions active -> deleting -> (gone |
// delete_failed); we poll DescribeTeam until NotFound or a terminal failure.
// The poll runs on helper.Retry (the shared retry executor) instead of a raw
// retry.RetryContext loop: poll errors the shared classifier deems retryable
// keep waiting, the pending sentinel keeps polling, everything else is
// terminal — the same classification contract as the previous waiter.
func (s *Service) DeleteTeam(ctx context.Context, teamID string) error {
	action := fmt.Sprintf("%steams/%s", pathPrefix, teamID)
	if err := ctx.Err(); err != nil {
		return err
	}
	var response map[string]interface{}
	response, err := helper.RetryWithPolicy(ctx, sandboxDeleteTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaDelete(sandboxProduct, sandboxVersion, action, nil, nil, nil, false)
	})
	logs.AddDebug(action, response, nil)
	if err != nil && !notFound(err) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, teamID, action, errs.AlibabaCloudSdkGoERROR)
	}

	// The resource may already report deleting right after the DELETE call; a
	// not-found on the immediate poll is the success short-circuit.
	pollPolicy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errTeamDeletePending)
	})
	return helper.Retry(ctx, sandboxDeleteTimeout, pollPolicy, func() error {
		object, pollErr := s.DescribeTeam(ctx, teamID)
		if pollErr != nil {
			if notFound(pollErr) {
				return nil
			}
			// Classification falls to the shared retry classifier: retryable
			// poll errors keep waiting, everything else is terminal.
			return pollErr
		}
		// A 200 answer without a team payload is no deletion evidence: the
		// contract for a deleted team is a NotFound response. Treat the
		// missing payload as contract drift and fail instead of forgetting a
		// resource that may still exist server-side.
		if len(object) == 0 {
			return fmt.Errorf("team %s delete result is uncertain: the API answered 200 without a team payload, so the team may not have been deleted; the resource was kept in state, re-run terraform destroy after confirming the team in the Sandbox console", teamID)
		}
		status := stringValue(object, "status")
		switch status {
		case teamStatusDeleting, teamStatusActive:
			return fmt.Errorf("waiting for team %s to be deleted: status %q: %w", teamID, status, errTeamDeletePending)
		case teamStatusDeleteFailed:
			return fmt.Errorf("team %s delete failed: status %q", teamID, status)
		}
		// An unknown or missing status while the team object is still present
		// is contract drift, not a deletion confirmation: polling cannot
		// observe a transition the API does not report. Fail fast and keep
		// the resource in state instead of silently dropping it.
		return fmt.Errorf("team %s delete result is uncertain: the team is still present with unexpected status %q; the resource was kept in state, re-run terraform destroy after confirming the team in the Sandbox console", teamID, status)
	})
}

// ListTeams calls GET /pop/2026-08-20/teams with pageNumber/pageSize pagination.
// The optional filters (teamName, resourceGroupID, plan) are passed when set.
func (s *Service) ListTeams(ctx context.Context, filters map[string]string, pageNumber, pageSize int) ([]interface{}, int, error) {
	action := pathPrefix + "teams"
	query := map[string]*string{
		"pageNumber": strPtr(strconv.Itoa(pageNumber)),
		"pageSize":   strPtr(strconv.Itoa(pageSize)),
	}
	for k, v := range filters {
		if v != "" {
			query[k] = strPtr(v)
		}
	}
	var response map[string]interface{}
	response, err := helper.RetryWithPolicy(ctx, sandboxReadTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaGetNoRetry(sandboxProduct, sandboxVersion, action, query, nil, nil)
	})
	logs.AddDebug(action, response, query)
	if err != nil {
		return nil, 0, errs.WrapErrorf(err, errs.DefaultErrorMsg, "team", action, errs.AlibabaCloudSdkGoERROR)
	}
	total := int(intValue(response, "total"))
	return extractList(response, "teams"), total, nil
}
