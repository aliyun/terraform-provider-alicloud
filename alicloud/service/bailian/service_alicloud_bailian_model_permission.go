package bailian

import (
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// bailianModelPermissionTimeout replaces the SDKv2 resource-level default timeout.
const bailianModelPermissionTimeout = 5 * time.Minute

// bailianModelPermissionMaxPages bounds the ListModelPermissions pagination
// loop. nextToken already carries the page position, so the retry timeout
// bounds each request but not the page count: a server that keeps minting
// fresh cursors would page forever. 100 pages at maxResults=100 admits
// 10,000 permission entries — far beyond any workspace's granted-model
// catalog — while keeping the loop finite.
const bailianModelPermissionMaxPages = 100

// ListModelPermissions reads the per-model permission list for a workspace.
// Model permissions are scoped per workspace, so the resource id is the
// workspaceId. The API is only available in cn-beijing.
func (s *Service) ListModelPermissions(workspaceId string) ([]map[string]interface{}, error) {
	return s.listModelPermissionsWithRoaGet(workspaceId, s.client.RoaGet)
}

// listModelPermissionsWithRoaGet is the testable core of
// ListModelPermissions: it accepts the roaGet func so the permission-denial
// regressions can be exercised by unit tests with request-level injected
// responses (maxcompute's WithRoaGet injection pattern). The 403 "10110438"
// ("Current account has no workspace permission") the permission APIs return
// is a permission denial, not proof of absence (P1, review 263086728;
// 2026-12 conservative ruling): the same code comes back for a deleted parent
// workspace and for a live workspace whose authorization was revoked, and
// ListWorkspaces visibility cannot be proven complete, so a successful (even
// empty) workspace list is not deletion evidence either. The 403 therefore
// falls through to the ordinary error wrap: refresh surfaces it (the resource
// layer's NotFound gate keeps the state) and the failure reaches the user.
// Only the API's own explicit NotFound family resolves to NotFound.
func (s *Service) listModelPermissionsWithRoaGet(workspaceId string, roaGet bailianRoaGetFunc) ([]map[string]interface{}, error) {
	action := "/modelstudio/models/permissions"
	out := make([]map[string]interface{}, 0)
	guard := &bailianCursorGuard{}
	nextToken := ""
	pages := 0
	for {
		query := bailianQuery("workspaceId", workspaceId, "maxResults", "100", "nextToken", nextToken, "authorizationScope", "AUTHORIZED")
		var response map[string]interface{}
		var err error
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(bailianModelPermissionTimeout, func() *retry.RetryError {
			response, err = roaGet(bailianProduct, bailianVersion, action, query, nil, nil) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
			if err != nil {
				if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug("ListModelPermissions", response, query)
		if err != nil {
			if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) {
				return nil, errs.WrapErrorf(errs.NotFoundErr("ModelPermission", workspaceId), errs.NotFoundMsg, nil)
			}
			// Everything else — including the 403 10110438 permission denial —
			// is a real error: the denial identifies WHAT happened, not WHY (a
			// deleted parent workspace versus a revoked authorization), and no
			// workspace-list answer can prove absence, so refresh keeps the
			// state and the failure reaches the user (P1, review 263086728).
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId, "ListModelPermissions", errs.AlibabaCloudSdkGoERROR)
		}
		// F-02: shape-validated extraction — the API always carries "list",
		// empty results included, so a missing or reshaped container is an
		// error rather than an empty result.
		items, shapeErr := bailianResponseListField(response, "list")
		if shapeErr != nil {
			return nil, errs.WrapErrorf(shapeErr, errs.DefaultErrorMsg, workspaceId, "ListModelPermissions", errs.AlibabaCloudSdkGoERROR)
		}
		out = append(out, items...)
		pages++
		if pages > bailianModelPermissionMaxPages {
			return nil, errs.WrapErrorf(
				fmt.Errorf("pagination exceeded %d pages (%d entries) without terminating", bailianModelPermissionMaxPages, len(out)),
				errs.DefaultErrorMsg, workspaceId, "ListModelPermissions", errs.AlibabaCloudSdkGoERROR)
		}
		token := ""
		if v, ok := response["nextToken"].(string); ok {
			token = v
		}
		// A repeated or cycled cursor is an error, not a silent stop or an
		// endless re-request of the same page: this loop previously had
		// neither a repeated-token guard nor a page cap, so a server that
		// echoes a fixed nextToken span it until the retry timeout. An
		// exhausted cursor still ends normally.
		cursor, done, cursorErr := guard.advanceIfFresh(token)
		if cursorErr != nil {
			return nil, errs.WrapErrorf(cursorErr, errs.DefaultErrorMsg, workspaceId, "ListModelPermissions", errs.AlibabaCloudSdkGoERROR)
		}
		if done {
			break
		}
		nextToken = cursor
	}
	return out, nil
}

// bailianUpdateModelPermissions calls UpdateModelPermissions. workspaceId and
// models are both formData (the JSON body); accessAllEntities is the one-shot
// bulk-action trigger (OPEN/CLOSE/KEEP) and is omitted when empty.
func bailianUpdateModelPermissions(client *connectivity.AliyunClient, workspaceId, accessAllEntities string, models []map[string]interface{}) error {
	return bailianUpdateModelPermissionsWithRoaPost(client.RoaPost, workspaceId, accessAllEntities, models)
}

// bailianUpdateModelPermissionsWithRoaPost is the testable core of
// bailianUpdateModelPermissions: it accepts the roaPost func so the
// permission-denial Delete regressions can be exercised by unit tests with
// request-level injected responses (maxcompute's WithRoaPost injection
// pattern).
func bailianUpdateModelPermissionsWithRoaPost(roaPost bailianRoaPostFunc, workspaceId, accessAllEntities string, models []map[string]interface{}) error {
	action := "/modelstudio/models/permissions"
	body := map[string]interface{}{
		"workspaceId": workspaceId,
	}
	if accessAllEntities != "" {
		body["accessAllEntities"] = accessAllEntities
	}
	if models != nil {
		// The ModelStudio models parameter is a formData array of objects declared
		// with style "flat": POP rejects a nested JSON array ("Illegal parameter
		// serialization format. Flat format is required.") and instead expects the
		// list serialized as 1-indexed dot-notation keys (models.1.model,
		// models.1.inference, models.1.fineTune, models.1.deploy, ...). Flatten the
		// per-model objects in place so POP applies the configured permissions.
		bailianFlatten(body, "models", models)
	}
	query := make(map[string]*string)
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(bailianModelPermissionTimeout, func() *retry.RetryError {
		response, err = roaPost(bailianProduct, bailianVersion, action, query, nil, body, true) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
		if err != nil {
			if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug("UpdateModelPermissions", response, body)
	if err != nil {
		return err
	}
	return nil
}

// RevokeModelPermissions is the resource Delete action: it revokes every
// model permission for the workspace via the CLOSE bulk action. It returns
// nil when the revoke succeeded OR the failure proves the permissions are
// already absent through the API's own explicit NotFound family. The 403
// "10110438" ("Current account has no workspace permission") is a permission
// denial, not an absence proof (P1, review 263086728; 2026-12 conservative
// ruling): the same shape comes back for a deleted parent workspace and for
// a live workspace whose authorization was revoked, and no workspace-list
// answer can prove absence, so destroy keeps the 403 as a real error — it
// cannot silently report success without revoking the remote grants.
// Restore the workspace permission for the executing account before
// operating (or, for a truly deleted workspace, remove the resource from
// configuration/state).
func (s *Service) RevokeModelPermissions(workspaceId string) error {
	return s.revokeModelPermissionsWithRoa(s.client.RoaPost, workspaceId)
}

// revokeModelPermissionsWithRoa is the testable core of
// RevokeModelPermissions, accepting the injected roaPost func for
// request-level unit tests.
func (s *Service) revokeModelPermissionsWithRoa(roaPost bailianRoaPostFunc, workspaceId string) error {
	if err := bailianUpdateModelPermissionsWithRoaPost(roaPost, workspaceId, "CLOSE", nil); err != nil {
		if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) {
			return nil
		}
		// Everything else — including the 403 10110438 permission denial —
		// stays a real error: destroy must not report success without
		// revoking (P1, review 263086728).
		return err
	}
	return nil
}

// GrantModelPermission grants one model (inference) to a workspace out of
// band, leaving every other grant untouched (no bulk action is sent). It
// mirrors the resource Create call and is exposed so the model-permission
// acceptance tests can provision an authorization the configuration never
// lists — the setup the never-append merge must keep out of state.models
// (F-01).
func (s *Service) GrantModelPermission(workspaceId, model string) error {
	return bailianUpdateModelPermissions(s.client, workspaceId, "", []map[string]interface{}{
		{
			"model":     model,
			"inference": true,
		},
	})
}
