package bailian

import (
	"fmt"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// TestUnitBailianPermissionDenied* guard the 10110438 conservative behavior
// (P1, review 263086728; 2026-12 ruling): the 403 "10110438" ("Current
// account has no workspace permission") is a permission denial, not proof of
// absence. ModelStudio returns the identical shape for a deleted parent
// workspace and for a live workspace whose authorization was revoked, and the
// visibility of the org-level ListWorkspaces answer cannot be proven complete
// — a successful (even empty) workspace list is not deletion evidence — so
// nothing converges the denial: Read surfaces it as a real error (the
// resource layer removes state only on NotFoundError, so a NotFound here is
// exactly the state-forgetting regression the review flagged) and destroy
// keeps it an error, so it cannot silently report success without revoking.
// Both regression groups inject request-level roaGet/roaPost funcs (the
// maxcompute WithRoaGet pattern), so no real account permission is touched.
// The org-level ListWorkspaces answers stay injected on purpose: they are the
// exact scenarios a reintroduced convergence would misread, so these tests
// double as the canary against bringing it back.

// bailianPermissionDeniedError builds the 403 shape the tea client surfaces
// for the workspace-permission denial. Data is set (the repo's
// IsExpectedErrors dereferences it) and StatusCode mirrors the real
// transport status.
func bailianPermissionDeniedError() error {
	return &tea.SDKError{
		StatusCode: tea.Int(403),
		Code:       tea.String("10110438"),
		Message:    tea.String("Current account has no workspace permission"),
		Data:       tea.String(""),
	}
}

// bailianDenyRoaGet fakes RoaGet at request level for the Read regressions:
// the workspace-scoped permission list fails with the 403 10110438, while the
// org-level ListWorkspaces endpoint answers workspacesResponse. The provider
// must not consult that org-level answer to interpret the denial — the
// response is injected precisely because a successful (even empty) workspace
// list is not deletion evidence; if a future change reintroduces such a
// convergence, the regressions below fail. It asserts the calls are about
// the sought workspaceId, so the fake cannot silently answer a different
// question than the production call asks.
func bailianDenyRoaGet(t *testing.T, workspaceId string, workspacesResponse map[string]interface{}) bailianRoaGetFunc {
	t.Helper()
	return func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
		if pathName == "/modelstudio/models/permissions" {
			if got := tea.StringValue(query["workspaceId"]); got != workspaceId {
				t.Fatalf("permission list queried workspaceId %q, want %q", got, workspaceId)
			}
			return nil, bailianPermissionDeniedError()
		}
		if pathName == "/modelstudio/workspaces" {
			if got := tea.StringValue(query["workspaceId"]); got != workspaceId {
				t.Fatalf("org-level list queried workspaceId %q, want %q", got, workspaceId)
			}
			return workspacesResponse, nil
		}
		t.Fatalf("unexpected RoaGet path %q", pathName)
		return nil, fmt.Errorf("unexpected RoaGet path %q", pathName)
	}
}

// bailianDenyRoaPost fakes RoaPost for the Delete regression: the CLOSE
// revoke on the workspace-scoped permission API fails with the 403 10110438.
// It asserts the production revoke really is the CLOSE bulk action for the
// sought workspace, so the fake cannot pass on a different mutation.
func bailianDenyRoaPost(t *testing.T, workspaceId string) bailianRoaPostFunc {
	t.Helper()
	return func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
		if pathName != "/modelstudio/models/permissions" {
			t.Fatalf("unexpected RoaPost path %q", pathName)
		}
		if bodyMap, ok := body.(map[string]interface{}); !ok {
			t.Fatalf("expected a map body, got %T", body)
		} else {
			if got := fmt.Sprint(bodyMap["workspaceId"]); got != workspaceId {
				t.Fatalf("revoke posted workspaceId %q, want %q", got, workspaceId)
			}
			if got := fmt.Sprint(bodyMap["accessAllEntities"]); got != "CLOSE" {
				t.Fatalf("revoke posted accessAllEntities %q, want the CLOSE bulk action", got)
			}
		}
		return nil, bailianPermissionDeniedError()
	}
}

// Group 1: the parent workspace still exists (the org-level list carries
// it), so the 403 is a revoked-authorization denial. Read must surface it —
// a NotFound here is exactly the state-forgetting regression the review
// flagged — and Delete must surface it too, so destroy cannot succeed
// without revoking.

func TestUnitBailianPermissionDeniedListStaysErrorWhenWorkspaceAlive(t *testing.T) {
	const workspaceId = "ws-alive-1"
	roaGet := bailianDenyRoaGet(t, workspaceId, map[string]interface{}{
		"workspaces": []interface{}{
			map[string]interface{}{"workspaceId": workspaceId},
		},
	})
	_, err := (&Service{}).listModelPermissionsWithRoaGet(workspaceId, roaGet)
	if err == nil {
		t.Fatal("expected the 403 on a live workspace to surface as an error")
	}
	if errs.NotFoundError(err) {
		t.Fatal("the 403 on a live workspace must not read as NotFound: refresh would RemoveResource and silently forget the managed object")
	}
	if !bailianIsWorkspacePermissionDenied(err) {
		t.Fatalf("expected the surfaced failure to still carry the 10110438 identity, got %v", err)
	}
	if !strings.Contains(err.Error(), "10110438") {
		t.Fatalf("expected the surfaced failure text to name code 10110438, got %v", err)
	}
}

func TestUnitBailianPermissionDeniedRevokeStaysErrorWhenWorkspaceAlive(t *testing.T) {
	const workspaceId = "ws-alive-1"
	roaPost := bailianDenyRoaPost(t, workspaceId)
	if err := (&Service{}).revokeModelPermissionsWithRoa(roaPost, workspaceId); err == nil {
		t.Fatal("expected the revoke 403 on a live workspace to surface as an error: destroy must not report success without revoking the grants")
	}
}

// Group 2: the deleted-parent 403 reuse F-06 probed, rewritten to the
// conservative ruling — the previously converging shapes now stay errors. A
// successful org-level ListWorkspaces answer — an empty array, or a list
// holding only other workspaces while the sought one is invisible — is NOT
// deletion evidence (the workspace may still exist; ListWorkspaces visibility
// cannot be proven complete), so the 403 stays a real error in every one of
// these shapes. State retention is asserted as !errs.NotFoundError: the
// resource layer removes state only on NotFoundError, so the denial reaching
// the caller as a non-NotFound error is what keeps the managed object in
// state.

func TestUnitBailianPermissionDeniedListStaysErrorWhenOrgListEmpty(t *testing.T) {
	// The ruling's request-level regression: the workspace may still exist
	// while the org-level list answers a successful empty array — exactly the
	// shape the removed convergence misread as "confirmed gone".
	const workspaceId = "ws-gone-1"
	roaGet := bailianDenyRoaGet(t, workspaceId, map[string]interface{}{})
	_, err := (&Service{}).listModelPermissionsWithRoaGet(workspaceId, roaGet)
	if err == nil {
		t.Fatal("expected the 403 with a successful empty org-level list to surface as an error")
	}
	if errs.NotFoundError(err) {
		t.Fatal("the 403 with a successful empty org-level list must not read as NotFound: refresh would RemoveResource and silently forget the managed object")
	}
	if !bailianIsWorkspacePermissionDenied(err) {
		t.Fatalf("expected the surfaced failure to still carry the 10110438 identity, got %v", err)
	}
	if !strings.Contains(err.Error(), "10110438") {
		t.Fatalf("expected the surfaced failure text to name code 10110438, got %v", err)
	}
}

func TestUnitBailianPermissionDeniedListStaysErrorWhenWorkspaceMissingFromOrgList(t *testing.T) {
	// A successful list holding only other workspaces is equally not proof:
	// the sought workspace may be alive but invisible to the caller.
	const workspaceId = "ws-gone-2"
	roaGet := bailianDenyRoaGet(t, workspaceId, map[string]interface{}{
		"workspaces": []interface{}{
			map[string]interface{}{"workspaceId": "ws-someone-else"},
		},
	})
	_, err := (&Service{}).listModelPermissionsWithRoaGet(workspaceId, roaGet)
	if err == nil {
		t.Fatal("expected the 403 with the workspace invisible in the org-level list to surface as an error")
	}
	if errs.NotFoundError(err) {
		t.Fatal("the 403 with the workspace invisible in the org-level list must not read as NotFound: refresh would RemoveResource and silently forget the managed object")
	}
	if !bailianIsWorkspacePermissionDenied(err) {
		t.Fatalf("expected the surfaced failure to still carry the 10110438 identity, got %v", err)
	}
}

func TestUnitBailianPermissionDeniedRevokeStaysErrorWhenOrgListEmpty(t *testing.T) {
	// The deleted-parent 403 on destroy stays a real error too: an empty
	// org-level list does not prove the workspace (or its grants) gone, so
	// destroy cannot report success without revoking. Restore the workspace
	// permission for the executing account before operating, or remove a
	// truly deleted workspace's resource from configuration/state.
	const workspaceId = "ws-gone-3"
	roaPost := bailianDenyRoaPost(t, workspaceId)
	if err := (&Service{}).revokeModelPermissionsWithRoa(roaPost, workspaceId); err == nil {
		t.Fatal("expected the revoke 403 with a successful empty org-level list to stay an error")
	}
}

// Guards: failures other than the 10110438 shape stay ordinary errors on
// both paths.

func TestUnitBailianPermissionDeniedOtherErrorsStayFailures(t *testing.T) {
	const workspaceId = "ws-other-1"
	for _, cause := range []error{
		&tea.SDKError{
			StatusCode: tea.Int(403),
			Code:       tea.String("Forbidden.Access"),
			Message:    tea.String("no permission to call this API"),
			Data:       tea.String(""),
		},
		&tea.SDKError{
			StatusCode: tea.Int(500),
			Code:       tea.String("InternalError"),
			Message:    tea.String("boom"),
			Data:       tea.String(""),
		},
	} {
		roaGet := func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error) {
			if pathName != "/modelstudio/models/permissions" {
				t.Fatalf("unexpected RoaGet path %q", pathName)
			}
			return nil, cause
		}
		if _, err := (&Service{}).listModelPermissionsWithRoaGet(workspaceId, roaGet); err == nil || errs.NotFoundError(err) {
			t.Fatalf("expected a non-10110438 failure to stay a real error, got err=%v NotFoundError=%v", err, errs.NotFoundError(err))
		}
		roaPost := func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
			if pathName != "/modelstudio/models/permissions" {
				t.Fatalf("unexpected RoaPost path %q", pathName)
			}
			return nil, cause
		}
		if err := (&Service{}).revokeModelPermissionsWithRoa(roaPost, workspaceId); err == nil {
			t.Fatalf("expected a non-10110438 revoke failure to stay a real error (cause %v)", cause)
		}
	}
}

// Guards: the revoke keeps its legacy idempotence — the API's own explicit
// NotFound family (here a 404 "NotFound" SDKError, which both NotFoundError
// and the bailianNotFoundCodes table classify) still converges to done,
// exactly as before the fix. This is the real-deletion path the review asked
// to preserve.

func TestUnitBailianPermissionDeniedRevokeKeepsLegacyNotFoundIdempotence(t *testing.T) {
	const workspaceId = "ws-legacy-1"
	notFound := &tea.SDKError{
		StatusCode: tea.Int(404),
		Code:       tea.String("NotFound"),
		Message:    tea.String("The workspace does not exist"),
		Data:       tea.String(""),
	}
	roaPost := func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error) {
		return nil, notFound
	}
	if err := (&Service{}).revokeModelPermissionsWithRoa(roaPost, workspaceId); err != nil {
		t.Fatalf("expected the legacy NotFound revoke failure to stay idempotent success, got %v", err)
	}
}

// Classifier guards: the code alone identifies the WHAT (permission denied)
// and never decides absence by itself; the table must not match the shape or
// the permission-denial regressions above would be vacuous.

func TestUnitBailianPermissionDeniedClassifierShape(t *testing.T) {
	if !bailianIsWorkspacePermissionDenied(bailianPermissionDeniedError()) {
		t.Fatal("expected the 403 10110438 shape to classify as a workspace permission denial")
	}
	// The pre-fix behavior classified this 403 through bailianNotFoundCodes;
	// if the table ever matches it again, the permission-denial regressions
	// are vacuous and the code would silently forget state once more.
	if errs.IsExpectedErrors(bailianPermissionDeniedError(), bailianNotFoundCodes) {
		t.Fatal("bailianNotFoundCodes unexpectedly matched the 403 10110438; the permission-denial regressions would be vacuous")
	}
	if errs.NotFoundError(bailianPermissionDeniedError()) {
		t.Fatal("NotFoundError unexpectedly matched the 403 10110438; the permission-denial regressions would be vacuous")
	}
}

func TestUnitBailianPermissionDeniedClassifierNilAndOtherCodes(t *testing.T) {
	if bailianIsWorkspacePermissionDenied(nil) {
		t.Fatal("nil must not classify as a permission denial")
	}
	if bailianIsWorkspacePermissionDenied(&tea.SDKError{
		StatusCode: tea.Int(403),
		Code:       tea.String("160012"),
		Message:    tea.String("KEY_NOT_FOUND:API-key not exist."),
		Data:       tea.String(""),
	}) {
		t.Fatal("a 403 with a different code must not classify as the workspace permission denial")
	}
	if !bailianIsWorkspacePermissionDenied(&tea.SDKError{
		StatusCode: tea.Int(200),
		Code:       tea.String("10110438"),
		Message:    tea.String("Current account has no workspace permission"),
		Data:       tea.String(""),
	}) {
		// The code is the discriminator, not the transport status: the same
		// business denial can reach the caller with a different envelope.
		t.Fatal("expected the 10110438 code to classify regardless of the transport status")
	}
}

func TestUnitBailianPermissionDeniedClassifierWrappedAndTextFallback(t *testing.T) {
	// The service cores classify the error retry.Retry returns, and the raw
	// error may sit inside a wrapper, so errors.As must find it.
	if !bailianIsWorkspacePermissionDenied(fmt.Errorf("ListModelPermissions: %w", bailianPermissionDeniedError())) {
		t.Fatal("expected the wrapped 10110438 error to classify as a workspace permission denial")
	}
	// No SDKError inside: the full-text fallback decides.
	if !bailianIsWorkspacePermissionDenied(fmt.Errorf("ListModelPermissions failed: code 10110438, message Current account has no workspace permission")) {
		t.Fatal("expected the text-only 10110438 shape to classify as a workspace permission denial")
	}
	if bailianIsWorkspacePermissionDenied(fmt.Errorf("ListModelPermissions failed: code 10110439, message other")) {
		t.Fatal("a text-only different code must not classify as the workspace permission denial")
	}
}
