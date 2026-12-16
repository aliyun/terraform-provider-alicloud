package bailian

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bailianString maps a response string field to a framework String. A missing
// or empty value stays null instead of collapsing to "", so planned computed
// values survive a refresh when the API omits the field.
func bailianString(object map[string]interface{}, key string) types.String {
	if v, ok := object[key].(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// bailianStringify maps a response scalar id to a framework String. Unlike
// bailianString it also accepts number encodings (json.Number, int, int64,
// float64): the tea-rpc client decodes JSON numbers as json.Number, int, int64
// or float64 depending on the transport, and ids such as apiKeyId arrive as
// numbers. float64 is formatted with 'f'/-1 so a whole id stays "2965964"
// instead of "2.965964e+06". A missing value stays null so the caller can keep
// the prior id (e.g. the create-time overlay) instead of clobbering it.
func bailianStringify(object map[string]interface{}, key string) types.String {
	switch v := object[key].(type) {
	case string:
		if v != "" {
			return types.StringValue(v)
		}
	case json.Number:
		return types.StringValue(v.String())
	case int:
		return types.StringValue(strconv.Itoa(v))
	case int64:
		return types.StringValue(strconv.FormatInt(v, 10))
	case float64:
		return types.StringValue(strconv.FormatFloat(v, 'f', -1, 64))
	}
	return types.StringNull()
}

// bailianKnownString/List/Bool normalize a plan value for persistence in a
// partial create state: a known value passes through, anything else (null or
// the unknown placeholder of an omitted Computed attribute — a types.String
// zero value can be unknown) maps to null, which is always a valid persisted
// value. They are the building blocks of the create-fallback state builders
// that persist the object identity right after the remote create succeeded.
func bailianKnownString(v types.String) types.String {
	if v.IsNull() || v.IsUnknown() {
		return types.StringNull()
	}
	return v
}

func bailianKnownList(v types.List) types.List {
	if v.IsNull() || v.IsUnknown() {
		return types.ListNull(v.ElementType(context.Background()))
	}
	return v
}

func bailianKnownBool(v types.Bool) types.Bool {
	if v.IsNull() || v.IsUnknown() {
		return types.BoolNull()
	}
	return v
}

// bailianInt64 maps a response number field to a framework Int64. The tea-rpc
// client decodes JSON numbers as json.Number, int, int64 or float64 depending
// on the transport, so every encoding the API can produce must map back to
// Int64 or planned values would collapse to null ("inconsistent result after
// apply").
func bailianInt64(object map[string]interface{}, key string) types.Int64 {
	switch v := object[key].(type) {
	case float64:
		return types.Int64Value(int64(v))
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return types.Int64Value(n)
		}
	case int:
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return types.Int64Value(n)
		}
	}
	return types.Int64Null()
}

// bailianBool maps a response boolean field to a framework Bool.
func bailianBool(object map[string]interface{}, key string) types.Bool {
	if v, ok := object[key].(bool); ok {
		return types.BoolValue(v)
	}
	return types.BoolNull()
}

// bailianBoolDefaultFalse maps a response boolean field to a framework Bool,
// defaulting to false when the field is missing or not a boolean. ModelStudio
// omits false booleans from permissions (inference/fineTune/deploy) and the
// apikey disabled flag is a 0/1 number, so a null would diverge from a planned
// false ("inconsistent result after apply") or an enabled key. It accepts the
// same number encodings the tea-rpc transport can produce (json.Number, int,
// int64, float64) plus "true"/"false" and "0"/"1" strings.
func bailianBoolDefaultFalse(object map[string]interface{}, key string) types.Bool {
	switch v := object[key].(type) {
	case bool:
		return types.BoolValue(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return types.BoolValue(n != 0)
		}
		if f, err := v.Float64(); err == nil {
			return types.BoolValue(f != 0)
		}
	case int:
		return types.BoolValue(v != 0)
	case int64:
		return types.BoolValue(v != 0)
	case float64:
		return types.BoolValue(v != 0)
	case string:
		if b, err := strconv.ParseBool(v); err == nil {
			return types.BoolValue(b)
		}
		if n, err := strconv.Atoi(v); err == nil {
			return types.BoolValue(n != 0)
		}
	}
	return types.BoolValue(false)
}

// bailianStringList maps a response []string field to a framework List of
// strings. The transport may decode arrays as []interface{}; non-string
// entries are stringified with fmt.Sprint to keep the value lossless.
func bailianStringList(object map[string]interface{}, key string) types.List {
	raw, ok := object[key]
	if !ok || raw == nil {
		l, _ := types.ListValue(types.StringType, []attr.Value{})
		return l
	}
	arr, _ := raw.([]interface{})
	values := make([]attr.Value, 0, len(arr))
	for _, item := range arr {
		values = append(values, types.StringValue(fmt.Sprint(item)))
	}
	l, _ := types.ListValue(types.StringType, values)
	return l
}

// bailianResponseListField extracts a list-of-objects field from a
// ModelStudio response envelope with explicit shape validation (F-02). The
// four list APIs used to read their container via jsonpath, which returns an
// empty list — not an error — when the field is missing, renamed or nested,
// so a query anomaly was indistinguishable from an empty result and Read
// could misjudge a healthy resource as gone. The field must be present and
// an array whose elements are objects; anything else is an error the caller
// surfaces instead of silently reading as empty. The APIs routed here
// (ListModelPermissions "list", ListOrganizationMembers "Data") always carry
// the key, empty results included (probed 2026-11-26,
// cn-beijing: "list": [] requestId f2bbb3d0-a442-442e-bd66-dda0ac7ce3bc,
// "Data": [] with Total 0), so an absent key means the payload shape
// changed. ListModels is deliberately NOT routed here — its 200 schema
// declares no required field, so its absent-key case goes through
// bailianOptionalListField below instead.
func bailianResponseListField(response map[string]interface{}, field string) ([]map[string]interface{}, error) {
	raw, ok := response[field]
	if !ok {
		return nil, fmt.Errorf("response shape: field %q is absent, expected an array of objects", field)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("response shape: field %q is %T, expected an array of objects", field, raw)
	}
	items := make([]map[string]interface{}, 0, len(list))
	for _, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("response shape: field %q holds a %T element, expected an object", field, v)
		}
		items = append(items, item)
	}
	return items, nil
}

// bailianOptionalListField is bailianResponseListField for the APIs whose
// empty encoding may omit the field entirely. ListWorkspaces returns no
// "workspaces" key on an empty result (probed 2026-11-26, cn-beijing,
// requestId 01A2150E-2725-553F-97B1-7DB5709041AF), and ListModels' 200
// schema declares no required field: its 2026-11-26 probe did carry
// "models": [] (requestId 27adbe10-91cd-45a5-a80d-df392816d0cd), but the
// contract does not pin the key, and an empty name-filter match must read
// as an empty result rather than misreport an error — so an absent key
// cannot simply be an error. To keep a rename or a nested container from
// silently reading as an empty list, the rest of the envelope is validated
// against allowedKeys — an unknown top-level key alongside the absent field
// means the payload shape changed and the call errors (F-02). Extra keys are
// ignored when the field is present: additive response fields are not a
// container change.
func bailianOptionalListField(response map[string]interface{}, field string, allowedKeys ...string) ([]map[string]interface{}, error) {
	if _, ok := response[field]; !ok {
		for key := range response {
			if !slices.Contains(allowedKeys, key) {
				return nil, fmt.Errorf("response shape: unexpected key %q while field %q is absent, expected an array of objects (renamed or nested container)", key, field)
			}
		}
		return nil, nil
	}
	return bailianResponseListField(response, field)
}

// bailianNextPageToken validates the pagination cursor carried by one page
// of a nextToken-based list response and reports the token the next request
// should carry. An absent or empty nextToken is the documented end of
// pagination, so the normal multi-page and empty-terminal semantics are kept.
// A nextToken that was already served — the server echoing back the token the
// current request carried, or an A→B→A cycle — would make the loop request
// forever; that is an explicit error, never a silent break that would return
// the truncated list as a success: the loop must neither request endlessly
// nor present an incomplete list as complete.
// The ListModels data-source loop shares this guard; the workspace loop uses
// bailianCursorGuard below, whose "already followed" error the workspace
// unit regressions assert against.
func bailianNextPageToken(served map[string]struct{}, action string, response map[string]interface{}) (string, error) {
	token, _ := response["nextToken"].(string)
	if token == "" {
		return "", nil
	}
	if _, repeated := served[token]; repeated {
		return "", fmt.Errorf("pagination loop: %s returned nextToken %q although that token was already requested; the page sequence repeats, so the partial result cannot be returned as complete", action, token)
	}
	served[token] = struct{}{}
	return token, nil
}

// bailianElementIdentity extracts the identity field of one list element.
// List elements are maps decoded from JSON, and fmt.Sprint renders a missing
// key as "<nil>" — an unconditional Sprint would fabricate that fake id into
// ids, the data-source id hash and the element objects. Neither list API
// pins its element fields as required in the
// published 200 schema, but an element whose identity is absent, empty or
// non-string is unusable as a list entry, so it is reported as an error the
// Read surfaces instead of made-up data.
func bailianElementIdentity(object map[string]interface{}, key string) (string, error) {
	if id, ok := object[key].(string); ok && id != "" {
		return id, nil
	}
	return "", fmt.Errorf("response shape: field %q must be a non-empty string, got %T", key, object[key])
}

// bailianQuery builds the map[string]*string the ROA client expects from plain
// string values, skipping empties so optional filters are not sent.
func bailianQuery(pairs ...string) map[string]*string {
	query := make(map[string]*string, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i] == "" || pairs[i+1] == "" {
			continue
		}
		query[pairs[i]] = tea.String(pairs[i+1])
	}
	return query
}

// bailianFlatArrayEntry sets a single-element ModelStudio "flat"-style array
// parameter in its indexed wire form (Key.1=value). The tokenplan member APIs
// (RemoveOrganizationMember, UpdateOrganizationMember) declare AccountIds as
// an array parameter with style "flat"; both a bare scalar value and a JSON
// array string such as ["acc_xxx"] are rejected with "Illegal parameter
// serialization format. Flat format is required." (InvalidAccountIds, HTTP
// 400). The indexed form Key.1=value — the encoding the GA resource uses for
// AclIds — is the accepted "flat" wire encoding.
func bailianFlatArrayEntry(query map[string]*string, key string, id string) {
	query[key+".1"] = tea.String(id)
}

// bailianNotFoundCodes are the error codes/substrings that unconditionally
// indicate a ModelStudio entity no longer exists, so Read/Delete resolve to
// "gone" instead of failing. The 403 "10110438" ("Current account has no
// workspace permission") deliberately does NOT belong here (P1, review
// 263086728; 2026-12 conservative ruling): it is a permission denial, not
// proof of absence — ModelStudio returns the identical shape for a deleted
// parent workspace and for a live workspace whose authorization was revoked,
// and the visibility of the org-level ListWorkspaces answer cannot be proven
// complete, so a successful (even empty) workspace list is not deletion
// evidence either. Nothing converges that 403 to "gone": it stays a real
// error everywhere, so a revoked authorization surfaces to the user instead
// of silently forgetting managed objects.
var bailianNotFoundCodes = []string{
	"NotFound",
	"not exist",
	"does not exist",
	"ResourceNotFound",
}

// bailianIsWorkspacePermissionDenied reports whether err is the workspace
// permission-denial shape ModelStudio surfaces as HTTP 403 code "10110438"
// ("Current account has no workspace permission"). The code only identifies
// WHAT happened (permission denied), not WHY (a deleted parent workspace
// versus a revoked authorization for a live one) — the API returns the same
// shape in both cases — so it can never decide absence. No production branch
// acts on it: the conservative behavior keeps the denial a real error, and
// this classifier remains the identity guard the permission-denied
// regressions assert against, so the surfaced failure provably still carries
// the 10110438 identity. Wrapped errors are unwrapped via errors.As; errors
// with no SDKError inside fall back to the full-text match.
func bailianIsWorkspacePermissionDenied(err error) bool {
	if err == nil {
		return false
	}
	var e *tea.SDKError
	if stderrors.As(err, &e) {
		return tea.StringValue(e.Code) == "10110438"
	}
	return strings.Contains(err.Error(), "10110438")
}

// bailianIsWorkspaceGone reports whether err is the business-absence shape
// DeleteWorkspace returns for an already-deleted workspace: HTTP 400 with code
// Workspace.Illegal.Parameter and message "Workspace is null" (probed 2026-11:
// deleting a nonexistent workspaceId replies exactly this, and it is also the
// error a genuine parameter misuse produces, so the code alone cannot decide).
// The code and the message are matched together; any other
// Workspace.Illegal.Parameter error stays an ordinary failure and is still
// surfaced to the user (F-06: destroy idempotency). Wrapped errors
// are unwrapped via errors.As (the classifier sees the SDKError RetryWithPolicy
// returns through any errs wrapper); errors with no SDKError inside fall back
// to the full-text match.
func bailianIsWorkspaceGone(err error) bool {
	if err == nil {
		return false
	}
	var e *tea.SDKError
	if stderrors.As(err, &e) {
		return tea.StringValue(e.Code) == "Workspace.Illegal.Parameter" &&
			strings.Contains(tea.StringValue(e.Message), "Workspace is null")
	}
	return strings.Contains(err.Error(), "Workspace.Illegal.Parameter") &&
		strings.Contains(err.Error(), "Workspace is null")
}

// bailianCursorGuard tracks the nextToken cursors a pagination loop has
// already followed and turns a stuck or cycled cursor into an explicit error.
// A repeated cursor is a server-side pagination anomaly, not an exhausted
// list: silently stopping misreads a possibly live object as gone, while
// following it spins the loop without bound. Only natural exhaustion — an
// empty token — ends the pagination normally.
type bailianCursorGuard struct {
	seen map[string]struct{}
}

// advanceIfFresh advances the cursor to token, returning the token for the next request
// and whether the pagination is exhausted. A token the loop has already
// followed — an immediate repeat or a longer cycle — is an error.
func (g *bailianCursorGuard) advanceIfFresh(token string) (string, bool, error) {
	if token == "" {
		return "", true, nil
	}
	if _, ok := g.seen[token]; ok {
		return "", false, fmt.Errorf("pagination cursor %q was already followed (stuck or cycled nextToken)", token)
	}
	if g.seen == nil {
		g.seen = make(map[string]struct{})
	}
	g.seen[token] = struct{}{}
	return token, false, nil
}

// DescribeWorkspace reads a single workspace. ModelStudio has no GetWorkspace
// API, so Read uses ListWorkspaces with the workspaceId filter and selects the
// matching item, mirroring the DescribeLockedSnapshots pattern. No caller
// context exists for the out-of-band test/verify paths that use it, so the
// list runs on context.Background(); the data-source Read path passes its own
// ctx through ListWorkspaces.
func (s *Service) DescribeWorkspace(id string) (map[string]interface{}, error) {
	items, err := s.listWorkspaces(context.Background(), "", id, 10)
	if err != nil {
		if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("Workspace", id), errs.NotFoundMsg, nil)
		}
		return nil, err
	}
	for _, item := range items {
		if fmt.Sprint(item["workspaceId"]) == id {
			return item, nil
		}
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("Workspace", id), errs.NotFoundMsg, nil)
}

// listWorkspaces pages ListWorkspaces. The fuzzy workspaceName filter and the
// exact workspaceId filter are both optional; maxResults bounds one page and
// the loop follows nextToken until exhausted or the sought id is found. The
// list is an idempotent read, so each page uses helper.RetryWithPolicy with
// DefaultReadPolicy and RoaGetNoRetry (SDK auto-retry off): RetryWithPolicy
// is the single owner of retry decisions and ctx bounds the whole call.
func (s *Service) listWorkspaces(ctx context.Context, name, id string, maxResults int) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	guard := &bailianCursorGuard{}
	nextToken := ""
	for {
		// ctx is checked before every page so a canceled or expired context
		// stops the paging immediately, instead of relying on the per-page
		// transport to notice.
		if err := ctx.Err(); err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListWorkspaces", errs.AlibabaCloudSdkGoERROR)
		}
		query := bailianQuery(
			"workspaceName", name,
			"workspaceId", id,
			"nextToken", nextToken,
		)
		if maxResults > 0 {
			query["maxResults"] = tea.String(strconv.Itoa(maxResults))
		}
		action := "/modelstudio/workspaces"
		response, err := helper.RetryWithPolicy(ctx, 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RoaGetNoRetry(bailianProduct, bailianVersion, action, query, nil, nil)
		})
		logs.AddDebug("ListWorkspaces", response, query)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListWorkspaces", errs.AlibabaCloudSdkGoERROR)
		}
		// F-02: shape-validated extraction. An omitted "workspaces" key is the
		// API's documented empty encoding, but a renamed or nested container
		// must surface as an error instead of reading as an empty result.
		items, shapeErr := bailianOptionalListField(response, "workspaces",
			"code", "maxResults", "requestId", "success", "message",
			"httpStatusCode", "totalCount", "nextToken", "workspaces")
		if shapeErr != nil {
			return nil, errs.WrapErrorf(shapeErr, errs.DefaultErrorMsg, id, "ListWorkspaces", errs.AlibabaCloudSdkGoERROR)
		}
		result = append(result, items...)
		if id != "" {
			for _, item := range items {
				if fmt.Sprint(item["workspaceId"]) == id {
					return result, nil
				}
			}
		}
		token := ""
		if v, ok := response["nextToken"].(string); ok {
			token = v
		}
		// A repeated cursor is an error, not a silent stop: the old
		// `token == nextToken` break made DescribeWorkspace resolve a stuck
		// cursor to NotFound, so the resource Read removed a possibly live
		// workspace from the state. An exhausted cursor still ends normally.
		cursor, done, cursorErr := guard.advanceIfFresh(token)
		if cursorErr != nil {
			return nil, errs.WrapErrorf(cursorErr, errs.DefaultErrorMsg, id, "ListWorkspaces", errs.AlibabaCloudSdkGoERROR)
		}
		if done {
			break
		}
		nextToken = cursor
	}
	return result, nil
}

// ListWorkspaces is the data-source entry point: it returns every workspace
// matching the optional fuzzy name filter, paging until exhausted.
func (s *Service) ListWorkspaces(ctx context.Context, name string) ([]map[string]interface{}, error) {
	return s.listWorkspaces(ctx, name, "", 100)
}

// SweepWorkspace deletes a workspace by id (best-effort) for the acceptance
// test sweeper. NotFound is treated as success. Delete is idempotent (an
// already-deleted workspace answers with the business-absence error handled
// below), so the call uses helper.RetryWithPolicy with DefaultWritePolicy and
// SDK auto-retry off: the gone/NotFound shapes are non-retryable business
// errors and return immediately, while throttling and transient failures are
// retried within the bounded timeout.
func (s *Service) SweepWorkspace(id string) error {
	client := s.client
	action := "/modelstudio/workspaces/" + id
	query := make(map[string]*string)
	_, err := helper.RetryWithPolicy(context.Background(), 5*time.Minute, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RoaDelete(bailianProduct, bailianVersion, action, query, nil, nil, false)
	})
	if err != nil {
		if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) || bailianIsWorkspaceGone(err) {
			return nil
		}
		return err
	}
	return nil
}
