package bailian

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestUnitBailianMemberPageDone* guard the F-08 and F-02 fixes: over the tea
// transport ListOrganizationMembers decodes Total as json.Number rather than
// float64 (real-service evidence in the F-08 MR comment), and the old single
// float64 assertion read it as 0, stopping after page 1 so members beyond it
// were misjudged NotFound (F-08). Total is now authoritative and compared
// against the cumulative fetched count: a page shorter than pageSize no
// longer ends the loop by itself — a server-capped first page used to end it
// early and Read misjudged every member beyond the cap NotFound (F-02).
// Without a usable Total, a short page remains the end-of-list signal, and a
// malformed Total is an error rather than a silent stop.
func TestUnitBailianMemberPageDoneTotalAsJSONNumber(t *testing.T) {
	// Page 1 of 250 members comes back full: cumulative 100 < 250, keep paging.
	done, err := bailianMemberPageDone(100, 100, 1, json.Number("250"))
	if err != nil || done {
		t.Fatalf("expected paging to continue on page 1, got done=%v err=%v", done, err)
	}
	// Page 2 (cumulative 200 < 250): keep paging.
	done, err = bailianMemberPageDone(200, 100, 2, json.Number("250"))
	if err != nil || done {
		t.Fatalf("expected paging to continue on page 2, got done=%v err=%v", done, err)
	}
	// Page 3 comes back short but cumulative 250 reaches Total: last page.
	done, err = bailianMemberPageDone(250, 100, 3, json.Number("250"))
	if err != nil || !done {
		t.Fatalf("expected done once cumulative fetched reaches Total, got done=%v err=%v", done, err)
	}
}

func TestUnitBailianMemberPageDoneCappedPageKeepsPaging(t *testing.T) {
	// The F-02 case: the server caps page 1 at 50 entries while Total counts
	// 250. A short page must not end the loop by itself — the old page-count
	// heuristic read it as the last page and every member beyond the cap was
	// misjudged NotFound.
	done, err := bailianMemberPageDone(50, 100, 1, json.Number("250"))
	if err != nil || done {
		t.Fatalf("expected paging to continue on a capped page, got done=%v err=%v", done, err)
	}
}

func TestUnitBailianMemberPageDoneTotalNumericEncodings(t *testing.T) {
	// json.Number, float64, int and numeric string are the encodings the
	// transport chain can actually produce for a JSON number.
	for _, raw := range []interface{}{json.Number("250"), float64(250), int(250), "250"} {
		done, err := bailianMemberPageDone(100, 100, 1, raw)
		if err != nil || done {
			t.Fatalf("expected paging to continue for Total %T(%v), got done=%v err=%v", raw, raw, done, err)
		}
	}
	// Exact boundary: 100 of 100 fetched, no extra request.
	for _, raw := range []interface{}{json.Number("100"), float64(100), int(100), "100"} {
		done, err := bailianMemberPageDone(100, 100, 1, raw)
		if err != nil || !done {
			t.Fatalf("expected done at exact Total boundary for %T(%v), got done=%v err=%v", raw, raw, done, err)
		}
	}
}

func TestUnitBailianMemberPageDoneTotalMissingKeepsPaging(t *testing.T) {
	// A full page with no Total at all must not stop after page 1 — the old
	// assertion read any non-float64 Total as 0 and truncated exactly here.
	done, err := bailianMemberPageDone(100, 100, 1, nil)
	if err != nil || done {
		t.Fatalf("expected paging to continue without Total, got done=%v err=%v", done, err)
	}
	// The follow-up page comes back empty: that is the end of the list.
	done, err = bailianMemberPageDone(0, 100, 2, nil)
	if err != nil || !done {
		t.Fatalf("expected done on empty follow-up page, got done=%v err=%v", done, err)
	}
}

func TestUnitBailianMemberPageDoneMalformedTotalErrors(t *testing.T) {
	// A malformed Total surfaces as an error instead of a silent
	// stop-after-first-page. It errors on a full page...
	done, err := bailianMemberPageDone(100, 100, 1, true)
	if err == nil || done {
		t.Fatalf("expected error for malformed Total, got done=%v err=%v", done, err)
	}
	// ...and on a short page alike: a malformed Total must not silently fall
	// back to the short-page end-of-list heuristic.
	done, err = bailianMemberPageDone(50, 100, 1, true)
	if err == nil || done {
		t.Fatalf("expected error for malformed Total on a short page, got done=%v err=%v", done, err)
	}
}

// TestUnitBailianMemberSpecTypePersisted* guard the F-01 fix:
// alicloud_bailian_workspace_member.spec_type is Optional+Computed, so
// omitting it on create plans as unknown (there is no prior state for
// UseStateForUnknown to draw from), and Create used to copy that unknown
// straight into the applied state. The framework rejects an unknown after
// apply while AddOrganizationMember has already committed, which reported
// an error and orphaned the member; the persisted value must now resolve
// to a known one.
func TestUnitBailianMemberSpecTypePersistedOmittedPlansUnknown(t *testing.T) {
	// The F-01 case: ListOrganizationMembers does not echo spec_type (null)
	// and the create plan is unknown because spec_type was omitted.
	got := bailianMemberSpecTypePersisted(types.StringNull(), types.StringUnknown())
	if !got.IsNull() {
		t.Fatalf("expected null (server default applies) for omitted spec_type, got %v", got)
	}
}

func TestUnitBailianMemberSpecTypePersistedConfiguredValuePreserved(t *testing.T) {
	got := bailianMemberSpecTypePersisted(types.StringNull(), types.StringValue("pro"))
	if !got.Equal(types.StringValue("pro")) {
		t.Fatalf("expected configured value pro to be preserved, got %v", got)
	}
}

func TestUnitBailianMemberSpecTypePersistedListedEchoWins(t *testing.T) {
	// If ListOrganizationMembers ever echoes spec_type, the echoed value
	// wins over whatever the plan carried.
	got := bailianMemberSpecTypePersisted(types.StringValue("max"), types.StringValue("pro"))
	if !got.Equal(types.StringValue("max")) {
		t.Fatalf("expected echoed value max to win, got %v", got)
	}
}

func TestUnitBailianMemberSpecTypePersistedNullPlanStaysNull(t *testing.T) {
	// Update/refresh path: the plan resolves to null via UseStateForUnknown
	// from a null state, and null must stay null.
	got := bailianMemberSpecTypePersisted(types.StringNull(), types.StringNull())
	if !got.IsNull() {
		t.Fatalf("expected null to stay null, got %v", got)
	}
}

// TestUnitBailianMemberAccountNamePersisted* guard the R3-01 fix:
// alicloud_bailian_workspace_member.account_name is a Required+ForceNew field
// whose read-back value comes from the server's mutable account display name.
// Read and the create/update read-backs now keep the prior (configured) value,
// so a display name differing from the state does not overwrite it — without
// a state change there is no diff, hence no RequiresReplace-driven
// destroy/rebuild of the member when the account is renamed out of band.
func TestUnitBailianMemberAccountNamePriorWinsOverServerRename(t *testing.T) {
	// The out-of-band rename case: the server echoes a different display name
	// than the state (and configuration) carry. The prior value must win.
	got := bailianMemberAccountNamePersisted(types.StringValue("renamed-display"), types.StringValue("configured-name"))
	if !got.Equal(types.StringValue("configured-name")) {
		t.Fatalf("expected the prior configured name to win over the server echo, got %v", got)
	}
}

func TestUnitBailianMemberAccountNameEchoAgreesWithPrior(t *testing.T) {
	// No rename: the echo and the prior agree, so either value is correct and
	// the persisted value is that name.
	got := bailianMemberAccountNamePersisted(types.StringValue("same-name"), types.StringValue("same-name"))
	if !got.Equal(types.StringValue("same-name")) {
		t.Fatalf("expected the matching echo to pass through, got %v", got)
	}
}

func TestUnitBailianMemberAccountNameFallsBackToEchoWithoutPrior(t *testing.T) {
	// Import seeds only the id, so a refresh whose state has no account_name
	// falls back to the server echo instead of persisting null.
	got := bailianMemberAccountNamePersisted(types.StringValue("echoed-name"), types.StringNull())
	if !got.Equal(types.StringValue("echoed-name")) {
		t.Fatalf("expected the echoed name to win without a prior value, got %v", got)
	}
	// An unknown prior (zero value) must not win either.
	got = bailianMemberAccountNamePersisted(types.StringValue("echoed-name"), types.StringUnknown())
	if !got.Equal(types.StringValue("echoed-name")) {
		t.Fatalf("expected the echoed name to win over an unknown prior, got %v", got)
	}
}

// TestUnitBailianMemberCreateFallbackNormalizesUnknowns guards the F-01 fix
// for the member create: the identity (id + account name + effective role +
// persisted spec_type) is persisted right after AddOrganizationMember
// succeeds, so a ListOrganizationMembers read-back failure errors the apply
// but keeps the member managed instead of orphaning it. Every read-back-only
// computed field must be an explicit null — the framework rejects an unknown
// in a persisted state, and the zero value of types.String can be unknown.
func TestUnitBailianMemberCreateFallbackNormalizesUnknowns(t *testing.T) {
	plan := bailianWorkspaceMemberResourceModel{
		AccountName: types.StringValue("tf-member"),
		SpecType:    types.StringUnknown(), // omitted Optional+Computed plans unknown
	}
	state := bailianMemberCreateFallback(plan, "ORG_MEMBER", "123456")
	if state.Id.ValueString() != "123456" {
		t.Fatalf("expected id 123456, got %q", state.Id.ValueString())
	}
	if state.AccountName.ValueString() != "tf-member" {
		t.Fatalf("expected the plan account_name to pass through, got %q", state.AccountName.ValueString())
	}
	if state.OrgRoleCode.ValueString() != "ORG_MEMBER" {
		t.Fatalf("expected the effective role to pass through, got %q", state.OrgRoleCode.ValueString())
	}
	if state.SpecType.IsUnknown() {
		t.Fatal("the unknown spec_type placeholder must not persist")
	}
	if !state.SpecType.IsNull() {
		t.Fatalf("an omitted spec_type must resolve to null, got %q", state.SpecType.ValueString())
	}
	for name, field := range map[string]types.String{
		"status":         state.Status,
		"email":          state.Email,
		"org_id":         state.OrgId,
		"gmt_create":     state.GmtCreate,
		"seat_id":        state.SeatId,
		"account_biz_id": state.AccountBizId,
		"api_key_id":     state.ApiKeyId,
		"masked_api_key": state.MaskedApiKey,
	} {
		if field.IsUnknown() {
			t.Fatalf("%s must not persist as unknown", name)
		}
		if !field.IsNull() {
			t.Fatalf("%s must be an explicit null, got %q", name, field.ValueString())
		}
	}
}

func TestUnitBailianMemberCreateFallbackKeepsKnownSpecType(t *testing.T) {
	plan := bailianWorkspaceMemberResourceModel{
		AccountName: types.StringValue("tf-member"),
		SpecType:    types.StringValue("pro"),
	}
	state := bailianMemberCreateFallback(plan, "ORG_ADMIN", "123456")
	if state.SpecType.ValueString() != "pro" {
		t.Fatalf("expected the known spec_type to pass through, got %q", state.SpecType.ValueString())
	}
	if state.OrgRoleCode.ValueString() != "ORG_ADMIN" {
		t.Fatalf("expected the effective role ORG_ADMIN to pass through, got %q", state.OrgRoleCode.ValueString())
	}
}

// TestUnitBailianMemberRead* regress the ListOrganizationMembers empty-page
// guard: an empty page while Total still counts unfetched entries is a
// pagination anomaly and an error — never the end of the list (the old
// `len(items) == 0` break silently overrode the authoritative Total and
// resolved a possibly live member to NotFound, removing it from the state).
// Total stays the end-of-list authority: a genuinely empty organization
// still resolves to a clean NotFound that removes the state. The tests drive
// the real framework Read over the in-process transport harness of
// service_alicloud_bailian_model_permission_test.go; only the far end is
// fictional, and no cloud account is touched.

// bailianMemberPages answers ListOrganizationMembers with the given page
// sequence, keyed by the request's PageNum (the filtered and unfiltered
// passes share the sequence; the Name filter only narrows the query).
func bailianMemberPages(t *testing.T, pages map[int]map[string]interface{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/tokenplan/organization/members" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			return
		}
		if got := r.URL.Query().Get("PageSize"); got != "100" {
			t.Errorf("the member list queried PageSize %q, want 100", got)
		}
		pageNum := 0
		if _, err := fmt.Sscanf(r.URL.Query().Get("PageNum"), "%d", &pageNum); err != nil {
			t.Errorf("the member list queried an unusable PageNum %q", r.URL.Query().Get("PageNum"))
			return
		}
		page, ok := pages[pageNum]
		if !ok {
			t.Errorf("unexpected PageNum %d", pageNum)
			return
		}
		if err := json.NewEncoder(w).Encode(page); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}
}

// TestUnitBailianMemberReadEmptyPageTotalOverstatedSurfacesError is the
// empty-page regression: page 1 returns two members with Total 250 while
// page 2 is empty. The old `len(items) == 0` break let the empty page
// override the authoritative Total, resolved the member to NotFound and
// removed it from the state. The guard errors instead — the state is kept
// and the anomaly is surfaced.
func TestUnitBailianMemberReadEmptyPageTotalOverstatedSurfacesError(t *testing.T) {
	const (
		memberAccountId = "acc-fix-5"
		accountName     = "member-fix-five"
	)
	memberPages := map[int]map[string]interface{}{
		1: {
			"Data": []interface{}{
				map[string]interface{}{"AccountId": "acc-fix-other-1", "AccountName": "other-1"},
				map[string]interface{}{"AccountId": "acc-fix-other-2", "AccountName": "other-2"},
			},
			"Total":    250,
			"PageNum":  1,
			"PageSize": 100,
			"Success":  true,
			"Code":     "",
			"Message":  "ok",
		},
		2: {
			// The stimulus: an empty page while Total (250) still exceeds
			// the fetched count (2) — a pagination anomaly, not the end.
			"Data":     []interface{}{},
			"Total":    250,
			"PageNum":  2,
			"PageSize": 100,
			"Success":  true,
			"Code":     "",
			"Message":  "ok",
		},
	}
	apiClient, recorder := bailianPermissionUnitTestClient(t, bailianMemberPages(t, memberPages))
	r := bailianUnitResource(t, NewBailianWorkspaceMemberResource, apiClient)
	resourceSchema, stateValue := bailianUnitReadStateValue(t, r, map[string]interface{}{
		"id":            memberAccountId,
		"account_name":  accountName,
		"spec_type":     "Default",
		"org_role_code": "member",
	})
	resp := bailianUnitRunRead(t, r, resourceSchema, stateValue)

	// The empty-page anomaly is an error, never a silent NotFound.
	if !resp.Diagnostics.HasError() {
		t.Fatal("an empty page while Total is unreconciled must error the Read")
	}
	if text := bailianUnitErrorsText(resp.Diagnostics); !strings.Contains(text, "is empty while Total") {
		t.Fatalf("the surfaced failure must name the empty-page/Total conflict, got: %s", text)
	}
	// The state is kept: a possibly live member is not forgotten.
	if resp.State.Raw.IsNull() {
		t.Fatal("the Read must keep the state on an empty-page anomaly")
	}
	if got := bailianPermissionUnitStateString(t, &resp.State, "id"); got.ValueString() != memberAccountId {
		t.Fatalf("the kept state must retain id %q, got %q", memberAccountId, got.ValueString())
	}
	// The filtered pass errors on page 2, so the unfiltered pass never runs.
	if got := recorder.count("GET /tokenplan/organization/members"); got != 2 {
		t.Fatalf("the anomaly must surface during the filtered pass after two pages, got %d GET calls", got)
	}
}

// TestUnitBailianMemberReadEmptyOrgRemovesState is the control: a genuinely
// empty organization (Total 0) resolves to a clean NotFound that removes the
// state — the legitimate empty-list path must keep working.
func TestUnitBailianMemberReadEmptyOrgRemovesState(t *testing.T) {
	const memberAccountId = "acc-fix-5b"
	emptyPage := map[string]interface{}{
		"Data":     []interface{}{},
		"Total":    0,
		"PageNum":  1,
		"PageSize": 100,
		"Success":  true,
		"Code":     "",
		"Message":  "ok",
	}
	apiClient, recorder := bailianPermissionUnitTestClient(t, bailianMemberPages(t, map[int]map[string]interface{}{1: emptyPage}))
	r := bailianUnitResource(t, NewBailianWorkspaceMemberResource, apiClient)
	resourceSchema, stateValue := bailianUnitReadStateValue(t, r, map[string]interface{}{
		"id":            memberAccountId,
		"account_name":  "member-fix-empty",
		"spec_type":     "Default",
		"org_role_code": "member",
	})
	resp := bailianUnitRunRead(t, r, resourceSchema, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("an empty organization must be a clean NotFound, got %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the absent member must be removed from the state, got %v", resp.State.Raw)
	}
	// The filtered pass finds nothing (Total 0 ends it), then the unfiltered
	// pass confirms the absence: two list requests.
	if got := recorder.count("GET /tokenplan/organization/members"); got != 2 {
		t.Fatalf("the empty-org lookup must issue the filtered and unfiltered passes, got %d GET calls", got)
	}
}

// TestUnitBailianMemberReadTargetInFirstPageKeepsState is the control: the
// sought member appears on page 1 — the Read keeps the state after a single
// list request.
func TestUnitBailianMemberReadTargetInFirstPageKeepsState(t *testing.T) {
	const (
		memberAccountId = "acc-fix-5c"
		accountName     = "member-fix-control"
	)
	apiClient, recorder := bailianPermissionUnitTestClient(t, bailianMemberPages(t, map[int]map[string]interface{}{
		1: {
			"Data": []interface{}{
				map[string]interface{}{"AccountId": "acc-fix-other-1", "AccountName": "other-1"},
				map[string]interface{}{
					"AccountId":   memberAccountId,
					"AccountName": accountName,
					"Status":      "active",
					"Email":       "member-fix-control@example.test",
					"OrgId":       "org-fix-1",
				},
			},
			"Total":    2,
			"PageNum":  1,
			"PageSize": 100,
			"Success":  true,
			"Code":     "",
			"Message":  "ok",
		},
	}))
	r := bailianUnitResource(t, NewBailianWorkspaceMemberResource, apiClient)
	resourceSchema, stateValue := bailianUnitReadStateValue(t, r, map[string]interface{}{
		"id":            memberAccountId,
		"account_name":  accountName,
		"spec_type":     "Default",
		"org_role_code": "member",
	})
	resp := bailianUnitRunRead(t, r, resourceSchema, stateValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("the healthy control read must succeed, got %v", resp.Diagnostics)
	}
	if got := bailianPermissionUnitStateString(t, &resp.State, "id"); got.ValueString() != memberAccountId {
		t.Fatalf("the refreshed id must stay %q, got %q", memberAccountId, got.ValueString())
	}
	if got := bailianPermissionUnitStateString(t, &resp.State, "account_name"); got.ValueString() != accountName {
		t.Fatalf("the configured account_name must be persisted, got %q", got.ValueString())
	}
	if got := recorder.count("GET /tokenplan/organization/members"); got != 1 {
		t.Fatalf("the target on page 1 must need a single list request, got %d GET calls", got)
	}
}
