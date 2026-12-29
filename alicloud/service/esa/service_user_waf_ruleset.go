// Package esa. Shared service helpers for the account-level (user) WAF
// ruleset resource and data source. Keeping the identity/Get/pagination helpers
// in one file gives both types and the SDKv2 test harness (through
// DescribeEsaUserWafRuleset) a single Get implementation and a single NotFound
// mapping, instead of the two divergent copies the earlier revision carried.
package esa

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

const (
	userWafRulesetsAction   = "ListUserWafRulesets"
	userWafRulesetsMaxPages = 100 // bounds a pagination loop that never shrinks; at PageSize=50 this still allows 5,000 items, far above ESA quotas
)

// userWafRulesetNotExistCodes lists the ESA business error codes that signal
// an absent ruleset or parent instance. The User Waf ruleset Delete/Get calls
// answer them with HTTP 403/400 (Ruleset.NotExist / InstanceNotExist) —
// neither a 404 status nor a "not found" message — so errs.NotFoundError alone
// does not recognize them. This mirrors the SiteEnvironment.NotExist handling
// in resource_esa_site_environment.go.
var userWafRulesetNotExistCodes = []string{"Ruleset.NotExist", "InstanceNotExist"}

// splitUserWafRulesetId splits `instance_id:ruleset_id`. instance_id may not
// contain a colon; ruleset_id is the remainder after the first colon.
func splitUserWafRulesetId(id string) (instanceId, rulesetId string, ok bool) {
	if id == "" {
		return "", "", false
	}
	idx := strings.IndexByte(id, ':')
	if idx < 0 {
		return "", "", false
	}
	return id[:idx], id[idx+1:], true
}

// getUserWafRuleset reads the ruleset through the shared retrying read path. The
// ESA GetUserWafRuleset API signals not-found with HTTP 200 and an empty object
// whose Id is nil or 0 — not a business error — so an absent identity (see
// isEmptyRulesetId) is returned as a nil object (without error) to let the
// caller remove the resource from state instead of writing a "instance:0" ghost
// entry that the next refresh rejects. The response may wrap the ruleset under
// "Ruleset" or return it flat; both shapes are accepted. The timeout is the
// caller's operation budget, so Create/Update read-backs honor the user's
// configured timeouts.
func getUserWafRuleset(ctx context.Context, client *tfclient.AliyunClient, instanceId, rulesetId string, timeout time.Duration) (map[string]interface{}, error) {
	if client == nil {
		return nil, fmt.Errorf("reading ESA user WAF ruleset: missing provider meta")
	}
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"Id":         rulesetId,
	}
	action := "GetUserWafRuleset"
	policy := helper.DefaultReadPolicy().WithExtraCodes("Site.ServiceBusy", "TooManyRequests", "InternalException")
	// RpcPostWithContext binds the HTTP round trip to ctx, so a cancelled
	// Terraform operation aborts the in-flight Get instead of leaving it
	// running behind the retry loop (the loop itself already stops on ctx
	// errors; the transport-level propagation closes the remaining gap).
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, nil, request)
	})
	if err != nil {
		return nil, err
	}
	if ruleset, ok := response["Ruleset"].(map[string]interface{}); ok {
		if isEmptyRulesetId(ruleset["Id"]) {
			return nil, nil
		}
		return ruleset, nil
	}
	if isEmptyRulesetId(response["Id"]) {
		return nil, nil
	}
	return response, nil
}

// userWafRulesetsPageFetch fetches one page of ListUserWafRulesets; pageNumber
// starts at 1. Returning it as a function value keeps the pagination loop
// (paginateUserWafRulesets) unit-testable: the mock-driven unit tests exercise
// multi-page accumulation, the TotalCount cross-check, the runaway-loop guard
// and the context abort without a live ESA instance, because a real second page
// would require more than PageSizeLarge rulesets on one account.
type userWafRulesetsPageFetch func(ctx context.Context, pageNumber int) (map[string]interface{}, error)

// paginateUserWafRulesets drives the ListUserWafRulesets pagination: it reads
// pages until a page shorter than PageSize is returned, then cross-checks the
// accumulated count against the response TotalCount (the API response demo
// carries it) so that a server capping the page size below the requested
// PageSize surfaces as an error instead of a silently truncated list.
// userWafRulesetsMaxPages bounds a loop whose page size the endpoint could
// ignore. The ctx bounds the whole pagination and is checked before every page
// fetch, so a cancelled or expired operation aborts instead of fetching
// further pages.
func paginateUserWafRulesets(ctx context.Context, fetch userWafRulesetsPageFetch) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	for pageNumber := 1; pageNumber <= userWafRulesetsMaxPages; pageNumber++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		response, err := fetch(ctx, pageNumber)
		if err != nil {
			return nil, err
		}
		pageItems := userWafRulesetsItems(response)
		items = append(items, pageItems...)
		if len(pageItems) < helper.PageSizeLarge {
			// A short page normally means the last one, but a server that caps
			// the page size below the requested PageSize also answers short
			// pages; only TotalCount can distinguish the two. A short page
			// without a usable TotalCount therefore reports an error instead
			// of returning what may be a silently truncated list.
			total, totalOk := userWafTotalCount(response)
			if !totalOk {
				return nil, fmt.Errorf("%s answered a short page (%d items after %d page(s), PageSize=%d) without a usable TotalCount, so the result may be incomplete and was not returned",
					userWafRulesetsAction, len(items), pageNumber, helper.PageSizeLarge)
			}
			if int64(len(items)) < total {
				return nil, fmt.Errorf("%s returned %d rulesets but reports TotalCount %d after %d page(s) (PageSize=%d); the result was not returned because it would be incomplete",
					userWafRulesetsAction, len(items), total, pageNumber, helper.PageSizeLarge)
			}
			return items, nil
		}
	}
	return nil, fmt.Errorf("%s returned a full page for %d consecutive requests (PageSize=%d); pagination did not terminate, so the result was not returned because it would be incomplete",
		userWafRulesetsAction, userWafRulesetsMaxPages, helper.PageSizeLarge)
}

// listUserWafRulesetsPages reads every page of ListUserWafRulesets for an
// instance through paginateUserWafRulesets. The timeout bounds the per-page
// retry budget; the ctx bounds (and propagates cancellation into the HTTP round
// trip of every page through RpcPostWithContext) the whole pagination. Shared
// by the data source read and by the resource's create-reconciliation path.
func listUserWafRulesetsPages(ctx context.Context, client *tfclient.AliyunClient, instanceId, phase, queryArgs string, timeout time.Duration) ([]map[string]interface{}, error) {
	if client == nil {
		return nil, fmt.Errorf("listing ESA user WAF rulesets: missing provider meta")
	}
	fetch := func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		request := map[string]interface{}{
			"InstanceId": instanceId,
			"PageNumber": pageNumber,
			"PageSize":   helper.PageSizeLarge,
		}
		if phase != "" {
			request["Phase"] = phase
		}
		if queryArgs != "" {
			request["QueryArgs"] = queryArgs
		}
		policy := helper.DefaultReadPolicy().WithExtraCodes("Site.ServiceBusy", "TooManyRequests", "InternalException")
		return helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", userWafRulesetsAction, nil, request)
		})
	}
	return paginateUserWafRulesets(ctx, fetch)
}

// userWafTotalCount reads the TotalCount field of a ListUserWafRulesets
// response. The API response demo carries it as a JSON number, but ESA list
// endpoints have been observed returning the same field as a decimal string,
// so a numeric string is accepted too; without the string form the
// truncation guard below would misfire on exactly the responses whose
// TotalCount it needs. A missing, null or non-numeric value reports !ok.
func userWafTotalCount(response map[string]interface{}) (int64, bool) {
	v, ok := response["TotalCount"]
	if !ok || v == nil {
		return 0, false
	}
	if n, ok := toInt64(v); ok {
		return n, true
	}
	if s, ok := v.(string); ok {
		if n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
			return n, true
		}
	}
	return 0, false
}

// userWafRulesetListed reports whether ListUserWafRulesets still carries a
// ruleset id. GetUserWafRuleset answers both a genuinely absent ruleset and
// one that is not yet visible with the same HTTP 200 + empty-object form, so
// the resource Read path cross-checks with this before removing state: the
// list still carrying the id means the Get answer is the not-yet-visible
// form. No phase filter is applied — the state's phase may be stale, and the
// point is presence, not filtering.
func userWafRulesetListed(ctx context.Context, client *tfclient.AliyunClient, instanceId, rulesetId string) (bool, error) {
	items, err := listUserWafRulesetsPages(ctx, client, instanceId, "", "", 5*time.Minute)
	if err != nil {
		return false, err
	}
	for _, item := range items {
		if numberToString(item["Id"]) == rulesetId {
			return true, nil
		}
	}
	return false, nil
}

// userWafRulesetsItems parses the top-level Rulesets array. A response without
// the key or with an empty array yields an empty slice; it is not an error.
func userWafRulesetsItems(response map[string]interface{}) []map[string]interface{} {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return items
	}
	raw, ok := response["Rulesets"].([]interface{})
	if !ok {
		return items
	}
	for _, v := range raw {
		if item, ok := v.(map[string]interface{}); ok {
			items = append(items, item)
		}
	}
	return items
}

// isEmptyRulesetId reports whether a Get response carries no usable ruleset
// identity. The API answers an absent ruleset with HTTP 200 and an empty
// object whose Id is nil or 0 (a zero-valued JSON number, not a business
// error); accepting it would write a "instance:0" ghost resource into the
// state whose next refresh fails with InvalidParameter.
func isEmptyRulesetId(v interface{}) bool {
	switch n := v.(type) {
	case nil:
		return true
	case float64:
		return n == 0
	case int:
		return n == 0
	case int64:
		return n == 0
	case json.Number:
		s := n.String()
		return s == "" || s == "0"
	case string:
		return n == "" || n == "0"
	}
	return false
}

// numberToString renders a numeric response field as a decimal string without
// float scientific notation, handling float64, int variants, json.Number and
// string. ESA ruleset IDs are small enough that float64 round-trips exactly.
func numberToString(v interface{}) string {
	switch n := v.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatInt(int64(n), 10)
	case int:
		return strconv.Itoa(n)
	case int64:
		return strconv.FormatInt(n, 10)
	case json.Number:
		return n.String()
	case string:
		return n
	}
	return fmt.Sprint(v)
}

// toInt64 coerces a numeric response field to int64.
func toInt64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int:
		return int64(n), true
	case int64:
		return n, true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	}
	return 0, false
}
