package polardb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	// knowledgeBaseTimeout is the default create/update/delete lifecycle timeout and
	// the fallback retry budget when the caller's context carries no deadline.
	knowledgeBaseTimeout = 10 * time.Minute
	// knowledgeBaseReadTimeout is the fallback retry budget for a single Describe or
	// list loop when the caller's context carries no deadline.
	knowledgeBaseReadTimeout = 2 * time.Minute
	// knowledgeBaseActiveStatus is the terminal ready status documented by
	// DescribeKnowledgeBaseAttribute's Status example. The published contract
	// enumerates no other values, so any other observed status is treated as still
	// converging and the wait relies on the operation timeout to fail.
	knowledgeBaseActiveStatus = "Activation"
	// knowledgeBasePageSize is the largest page size DescribeKnowledgeBases accepts
	// (valid values are 30, 50 and 100).
	knowledgeBasePageSize = 100
	// knowledgeBaseMaxPages bounds the DescribeKnowledgeBases page loop even when the
	// service omits or contradicts its pagination counters or keeps repeating pages.
	knowledgeBaseMaxPages = 1000
)

// knowledgeBaseRetryBudget returns the timeout passed to helper.RetryWithPolicy.
// When the lifecycle context already carries a deadline (resource create/update/delete
// timeouts or a waiter's operation context), the retry loop follows that remaining
// budget directly instead of a shorter hard-coded constant; only context-free callers
// fall back to the default.
func knowledgeBaseRetryBudget(ctx context.Context, fallback time.Duration) time.Duration {
	if _, ok := ctx.Deadline(); ok {
		return 0
	}
	return fallback
}

// knowledgeBaseNotExistsCodes are the not-exists spellings for the knowledge base.
// The CloudSpec model's notExistCheckType declares InvalidKnowledgeBaseId.NotFound
// while the published DeleteKnowledgeBase contract returns InvalidKnowledgeBase.NotFound,
// so both are matched; Delete treats either as already-deleted.
var knowledgeBaseNotExistsCodes = []string{"InvalidKnowledgeBaseId.NotFound", "InvalidKnowledgeBase.NotFound"}

// IsKnowledgeBaseNotFound reports whether err proves the knowledge base no longer exists.
// helper.RetryWithPolicy returns the raw API error, but callers may still pass a wrapped
// errs.ComplexError, which has no Unwrap method, so the cause chain is walked explicitly.
// The Read path, the delete wait and the test sweeper all use this decision; a permission
// or throttling error never reports NotFound.
func IsKnowledgeBaseNotFound(err error) bool {
	for err != nil {
		if errs.IsTypedNotFound(err) {
			return true
		}
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
			continue
		case *tea.SDKError:
			// errs.IsExpectedErrors also substring-matches the code against the
			// whole error payload and accepts a shorter observed code as a prefix
			// of an expected one, so the code is compared directly and only
			// exactly: a shorter code such as "InvalidKnowledgeBase" says nothing
			// about the object being gone.
			code := tea.StringValue(e.Code)
			for _, expected := range knowledgeBaseNotExistsCodes {
				if code != "" && code == expected {
					return true
				}
			}
			return false
		}
		if errs.IsExpectedErrors(err, knowledgeBaseNotExistsCodes) {
			return true
		}
		if wrapped, ok := err.(interface{ Unwrap() error }); ok {
			err = wrapped.Unwrap()
			continue
		}
		return false
	}
	return false
}

// DescribeKnowledgeBaseAttributeContext describes a single knowledge base by
// KnowledgeBaseId. It returns a provider not-found error when the API answers with a
// typed 404 or one of the not-exists error codes, so the Framework Read path can remove
// the resource from state. The response body is flat (no Items/data wrapper).
func (s *Service) DescribeKnowledgeBaseAttributeContext(ctx context.Context, id string) (object map[string]interface{}, err error) {
	client := s.client
	action := "DescribeKnowledgeBaseAttribute"
	request := map[string]interface{}{
		"RegionId":        client.RegionId,
		"KnowledgeBaseId": id,
	}

	response, err := helper.RetryWithPolicy(ctx, knowledgeBaseRetryBudget(ctx, knowledgeBaseReadTimeout), helper.DefaultReadPolicy(),
		func() (map[string]interface{}, error) {
			return client.RpcPostWithContextUseNumber(ctx, polarDBGatewayAIProduct, polarDBGatewayAIVersion, action, nil, request)
		})
	logs.AddDebug(action, response, request)
	if err != nil {
		if IsKnowledgeBaseNotFound(err) {
			return object, errs.WrapErrorf(errs.NotFoundErr("PolarDB:KnowledgeBase", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// CreateKnowledgeBase calls CreateKnowledgeBase. The request map is built by the caller
// so the resource decides which optional fields are actually sent.
func (s *Service) CreateKnowledgeBase(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
	return s.writeKnowledgeBase(ctx, "CreateKnowledgeBase", request)
}

// UpdateKnowledgeBase calls UpdateKnowledgeBase. Only the fields present in request are
// changed; the caller decides which values differ from state.
func (s *Service) UpdateKnowledgeBase(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
	return s.writeKnowledgeBase(ctx, "UpdateKnowledgeBase", request)
}

// DeleteKnowledgeBase calls DeleteKnowledgeBase. A successful call only means the
// service accepted the delete; call knowledgeBaseWaitForDeleted when the object must be
// observably gone before the prerequisite knowledge space resources are released.
func (s *Service) DeleteKnowledgeBase(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
	return s.writeKnowledgeBase(ctx, "DeleteKnowledgeBase", request)
}

func (s *Service) writeKnowledgeBase(ctx context.Context, action string, request map[string]interface{}) (map[string]interface{}, error) {
	// The RPC entry does not inject RegionId into the query (it only resolves the
	// endpoint), so the service fills it from the effective provider region.
	if _, ok := request["RegionId"]; !ok {
		request["RegionId"] = s.client.RegionId
	}
	// CreateKnowledgeBase carries no ClientToken, so it must not retry server 5xx or
	// transport errors; updates and deletes are idempotent and use the write policy.
	policy := helper.DefaultWritePolicy()
	if action == "CreateKnowledgeBase" {
		policy = helper.NonIdempotentWritePolicy()
	}
	response, err := helper.RetryWithPolicy(ctx, knowledgeBaseRetryBudget(ctx, knowledgeBaseTimeout), policy,
		func() (map[string]interface{}, error) {
			return s.client.RpcPostWithContext(ctx, polarDBGatewayAIProduct, polarDBGatewayAIVersion, action, nil, request)
		})
	logs.AddDebug(action, response, request)
	return response, err
}

// ListKnowledgeBases pages through DescribeKnowledgeBases and returns every item. The
// caller may pass the KnowledgeSpaceId, Keyword and Status filters, which the API
// applies server-side; pagination always walks all pages with the largest page size.
// Only a normal last page (an empty page, walked items covering a published total, or
// a short page without a usable count) succeeds. A repeated page, a page that adds no
// new object, or reaching the page cap cannot prove the result is complete and returns
// an error instead of a partial list.
func (s *Service) ListKnowledgeBases(ctx context.Context, request map[string]interface{}) ([]map[string]interface{}, error) {
	client := s.client
	action := "DescribeKnowledgeBases"
	objects := make([]map[string]interface{}, 0)
	seenIDs := make(map[string]struct{})
	seenPages := make(map[string]struct{})
	walked := 0
	effectivePageSize := 0
	for pageNumber := 1; pageNumber <= knowledgeBaseMaxPages; pageNumber++ {
		pageRequest := make(map[string]interface{}, len(request)+3)
		for key, value := range request {
			pageRequest[key] = value
		}
		pageRequest["RegionId"] = client.RegionId
		pageRequest["PageNumber"] = pageNumber
		pageRequest["PageSize"] = knowledgeBasePageSize

		response, err := helper.RetryWithPolicy(ctx, knowledgeBaseRetryBudget(ctx, knowledgeBaseReadTimeout), helper.DefaultReadPolicy(),
			func() (map[string]interface{}, error) {
				return client.RpcPostWithContextUseNumber(ctx, polarDBGatewayAIProduct, polarDBGatewayAIVersion, action, nil, pageRequest)
			})
		logs.AddDebug(action, response, pageRequest)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_polardb_knowledge_bases", action, errs.AlibabaCloudSdkGoERROR)
		}

		items, err := knowledgeBasePageItems(response)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_polardb_knowledge_bases", action, errs.AlibabaCloudSdkGoERROR)
		}
		if signature, ok := knowledgeBasePageSignature(items); ok {
			if _, repeated := seenPages[signature]; repeated {
				return nil, fmt.Errorf("%s: page %d repeated an earlier page (%d items, %d items walked); refusing to return a partial result", action, pageNumber, len(items), walked)
			}
			seenPages[signature] = struct{}{}
		}
		newObjects := 0
		for index, item := range items {
			id := knowledgeBaseTrimID(item["KnowledgeBaseId"])
			if id == "" {
				return nil, fmt.Errorf("%s: page %d item %d has a missing or blank KnowledgeBaseId; refusing to return a partial result", action, pageNumber, index)
			}
			if _, duplicate := seenIDs[id]; duplicate {
				continue
			}
			seenIDs[id] = struct{}{}
			objects = append(objects, item)
			newObjects++
		}
		walked += len(items)
		if len(items) > effectivePageSize {
			effectivePageSize = len(items)
		}
		// An empty page is the service's normal end of the result set.
		if len(items) == 0 {
			return objects, nil
		}
		// Compare the unique objects actually accepted with the published total:
		// overlapping pages repeat IDs, so the raw item count across pages can
		// cover the total while unique objects still fall short of it.
		totalCount := int(knowledgeBaseResponseInt(response["TotalRecordCount"]))
		if totalCount > 0 {
			if len(objects) >= totalCount {
				return objects, nil
			}
		} else if effectivePageSize > 0 && len(items) < effectivePageSize {
			// Without a usable count, a short page ends the scan so the loop
			// stays bounded while still walking every page of a shrunken result
			// set.
			return objects, nil
		}
		if newObjects == 0 {
			return nil, fmt.Errorf("%s: page %d added no new knowledge bases (%d items, %d items walked); refusing to return a partial result", action, pageNumber, len(items), walked)
		}
	}
	return nil, fmt.Errorf("%s: reached the %d-page limit after walking %d items without reaching the last page; refusing to return a partial result", action, knowledgeBaseMaxPages, len(objects))
}

// knowledgeBasePageItems converts the Items member of a DescribeKnowledgeBases response
// into objects. Only a missing or null Items ends an empty page; a present value of any
// other shape (a wrapper object, a scalar, or an array holding a non-object element) is a
// response contract drift and is reported as an error instead of being silently turned
// into an empty or partial result.
func knowledgeBasePageItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	raw, exists := response["Items"]
	if !exists || raw == nil {
		return nil, nil
	}
	switch typed := raw.(type) {
	case []interface{}:
		items := make([]map[string]interface{}, 0, len(typed))
		for index, rawItem := range typed {
			item, ok := rawItem.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("DescribeKnowledgeBases: response Items[%d] has unexpected type %T, want object", index, rawItem)
			}
			items = append(items, item)
		}
		return items, nil
	case []map[string]interface{}:
		return typed, nil
	default:
		return nil, fmt.Errorf("DescribeKnowledgeBases: response Items has unexpected type %T, want array", raw)
	}
}

// knowledgeBasePageSignature returns a stable fingerprint of one response page so the
// list loop can stop when the service repeats a page instead of advancing.
func knowledgeBasePageSignature(items []map[string]interface{}) (string, bool) {
	if len(items) == 0 {
		return "", false
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		return "", false
	}
	return string(encoded), true
}

// knowledgeBaseResponseInt reads a pagination counter from a response map. The
// UseNumber RPC paths provide json.Number, while float64 remains supported for
// compatibility with default SDK decoding; anything unreadable counts as zero.
func knowledgeBaseResponseInt(raw interface{}) int64 {
	if v, ok := raw.(float64); ok {
		return int64(v)
	}
	if v, ok := raw.(int64); ok {
		return v
	}
	if v, ok := raw.(int); ok {
		return int64(v)
	}
	var parsed int64
	if _, err := fmt.Sscanf(fmt.Sprint(raw), "%d", &parsed); raw != nil && err == nil {
		return parsed
	}
	return 0
}

// knowledgeBaseWaitRemaining returns the budget left in the lifecycle context so a
// state wait never extends past the operation deadline; without a deadline the
// caller-provided timeout is the budget (shared standard R5.9).
func knowledgeBaseWaitRemaining(ctx context.Context, timeout time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return timeout
}

// knowledgeBaseWaitForActive polls DescribeKnowledgeBaseAttribute until the knowledge
// base is readable and its Status is Activation. CreateKnowledgeBase returns a
// KnowledgeBaseId together with an async configuration TaskId, so the object can still
// be invisible or not-yet-active when the create call returns; a not-found object keeps
// polling. The contract publishes no failure statuses (the published Status schema
// carries only the Activation example), so any status other than
// Activation keeps polling too and the wait fails through the operation timeout; no
// failure terminal states are added to the target set until the product publishes an
// enumeration.
func (s *Service) knowledgeBaseWaitForActive(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	stateConf := helper.BuildStateConf(
		[]string{"Creating"},
		[]string{knowledgeBaseActiveStatus},
		knowledgeBaseWaitRemaining(ctx, timeout),
		3*time.Second,
		func() (interface{}, string, error) {
			object, err := s.DescribeKnowledgeBaseAttributeContext(ctx, id)
			if err != nil {
				if errs.IsProviderNotFound(err) {
					return nil, "Creating", nil
				}
				return nil, "", errs.WrapError(err)
			}
			if fmt.Sprint(object["Status"]) == knowledgeBaseActiveStatus {
				return object, knowledgeBaseActiveStatus, nil
			}
			return object, "Creating", nil
		},
	)
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	if object, ok := raw.(map[string]interface{}); ok {
		return object, nil
	}
	return nil, nil
}

// knowledgeBaseWaitForDeleted polls DescribeKnowledgeBaseAttribute until it reports
// NotFound. Delete is asynchronous, so returning right after DeleteKnowledgeBase could
// let Terraform release the prerequisite knowledge space while the base still exists.
// Any read error other than provider NotFound aborts the wait.
func (s *Service) knowledgeBaseWaitForDeleted(ctx context.Context, id string, timeout time.Duration) error {
	stateConf := helper.BuildStateConf(
		[]string{"Deleting"},
		[]string{"Deleted"},
		knowledgeBaseWaitRemaining(ctx, timeout),
		3*time.Second,
		func() (interface{}, string, error) {
			object, err := s.DescribeKnowledgeBaseAttributeContext(ctx, id)
			if err != nil {
				if errs.IsProviderNotFound(err) {
					return object, "Deleted", nil
				}
				return nil, "", errs.WrapError(err)
			}
			return object, "Deleting", nil
		},
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// knowledgeBaseWaitForUpdated polls DescribeKnowledgeBaseAttribute until every field
// carried by an UpdateKnowledgeBase request reports the requested value.
// UpdateKnowledgeBase acknowledges the request without a completion token, so a read
// immediately after the write can still observe the pre-update value; this wait keeps
// Update symmetric with the asynchronous Create and Delete paths, so the state written
// by Update cannot lag behind the plan.
func (s *Service) knowledgeBaseWaitForUpdated(ctx context.Context, id string, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	stateConf := helper.BuildStateConf(
		[]string{"Updating"},
		[]string{"Updated"},
		knowledgeBaseWaitRemaining(ctx, timeout),
		3*time.Second,
		func() (interface{}, string, error) {
			object, err := s.DescribeKnowledgeBaseAttributeContext(ctx, id)
			if err != nil {
				return nil, "", errs.WrapError(err)
			}
			for key, want := range request {
				// The request also carries addressing fields that the attribute
				// response does not report the same way.
				if key == "KnowledgeBaseId" || key == "RegionId" {
					continue
				}
				if !knowledgeBaseSettled(object[key], want) {
					return object, "Updating", nil
				}
			}
			return object, "Updated", nil
		},
	)
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	if object, ok := raw.(map[string]interface{}); ok {
		return object, nil
	}
	return nil, nil
}

// knowledgeBaseSettled compares a described attribute value with the requested one.
// The comparison is exact and case-sensitive so an update is only treated as settled
// when the described value really equals the requested value; a missing described
// value never matches a requested one. The only normalization is bool/string: the
// request sends booleans as Go bools while the describe response may round-trip them
// as "true"/"false" strings.
func knowledgeBaseSettled(got, want interface{}) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	switch wanted := want.(type) {
	case bool:
		switch observed := got.(type) {
		case bool:
			return observed == wanted
		case string:
			return observed == strconv.FormatBool(wanted)
		default:
			return false
		}
	case string:
		switch observed := got.(type) {
		case string:
			return observed == wanted
		case bool:
			return strconv.FormatBool(observed) == wanted
		default:
			return fmt.Sprint(observed) == wanted
		}
	}
	return fmt.Sprint(got) == fmt.Sprint(want)
}

// knowledgeBaseWriteOutcomeUnknown reports whether an error from a knowledge base write
// leaves the server-side outcome uncertain, so the caller must reconcile by looking the
// object up instead of assuming nothing was created. Explicit rejections (business error
// codes, 4xx and redirects) prove the write was not applied; an unreadable or truncated
// response, a 5xx, a transport failure or an expired context do not.
func knowledgeBaseWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	cause := err
	for {
		complexErr, ok := cause.(*errs.ComplexError)
		if !ok || complexErr.Cause == nil {
			break
		}
		cause = complexErr.Cause
	}
	if errors.Is(cause, connectivity.ErrRpcRejectedResponse) {
		return false
	}
	if errors.Is(cause, connectivity.ErrUnreadableResponse) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(cause, &sdkErr) {
		status := tea.IntValue(sdkErr.StatusCode)
		return status >= 500 || status == 0
	}
	var urlErr *url.Error
	if errors.As(cause, &urlErr) {
		return true
	}
	var netErr net.Error
	if errors.As(cause, &netErr) {
		return true
	}
	return errors.Is(cause, context.DeadlineExceeded) || errors.Is(cause, context.Canceled)
}

// knowledgeBaseCreateCandidates returns recovery hints for a Create request whose
// response had no usable ID or whose outcome was unknown. CreateKnowledgeBase has no
// client token, name-uniqueness guarantee or operation provenance token, so matching
// names and mutable attributes cannot prove that this request created a candidate.
// Callers must not adopt any returned ID into Terraform state.
func (s *Service) knowledgeBaseCreateCandidates(ctx context.Context, request map[string]interface{}) ([]string, error) {
	spaceID, _ := request["KnowledgeSpaceId"].(string)
	name, _ := request["Name"].(string)
	if spaceID == "" || name == "" {
		return nil, nil
	}
	objects, err := s.ListKnowledgeBases(ctx, map[string]interface{}{"KnowledgeSpaceId": spaceID})
	if err != nil {
		return nil, err
	}
	matches := make([]map[string]interface{}, 0)
	for _, object := range objects {
		observed, ok := object["Name"].(string)
		if ok && observed == name {
			matches = append(matches, object)
		}
	}
	narrowed := matches
	for _, key := range []string{"Description", "KnowledgeBaseType"} {
		want, ok := request[key]
		if !ok {
			continue
		}
		filtered := make([]map[string]interface{}, 0, len(narrowed))
		for _, match := range narrowed {
			if knowledgeBaseSettled(match[key], want) {
				filtered = append(filtered, match)
			}
		}
		narrowed = filtered
	}
	candidateIDs := make([]string, 0, len(narrowed))
	for _, match := range narrowed {
		if id := knowledgeBaseTrimID(match["KnowledgeBaseId"]); id != "" {
			candidateIDs = append(candidateIDs, id)
		}
	}
	return candidateIDs, nil
}

// knowledgeBaseTrimID normalizes an ID read from a list or attribute response. Missing,
// empty, whitespace-only and the repository's "<nil>" guard value all normalize to "";
// list callers reject such entries before accepting or counting them.
func knowledgeBaseTrimID(raw interface{}) string {
	if raw == nil {
		return ""
	}
	id := strings.TrimSpace(fmt.Sprint(raw))
	if id == "<nil>" {
		return ""
	}
	return id
}
