package threatdetection

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/stretchr/testify/assert"
)

func TestUnitThreatDetectionResponseRuleListingComplete(t *testing.T) {
	cases := []struct {
		name           string
		pageSize       int
		totalCount     interface{}
		hasTotal       bool
		seen           int
		wantDone       bool
		wantIncomplete bool
	}{
		{
			name:     "short page without TotalCount ends the listing",
			pageSize: 40,
			seen:     40,
			wantDone: true,
		},
		{
			name:       "short page with TotalCount ahead keeps paging",
			pageSize:   40,
			totalCount: 51,
			hasTotal:   true,
			seen:       40,
			wantDone:   false,
		},
		{
			name:       "short page that satisfies TotalCount ends the listing",
			pageSize:   40,
			totalCount: 40,
			hasTotal:   true,
			seen:       40,
			wantDone:   true,
		},
		{
			name:     "empty page without TotalCount ends the listing",
			pageSize: 0,
			seen:     40,
			wantDone: true,
		},
		{
			name:           "empty page that contradicts TotalCount is incomplete",
			pageSize:       0,
			totalCount:     51,
			hasTotal:       true,
			seen:           40,
			wantDone:       false,
			wantIncomplete: true,
		},
		{
			name:       "empty page after a full listing ends the listing",
			pageSize:   0,
			totalCount: 50,
			hasTotal:   true,
			seen:       50,
			wantDone:   true,
		},
		{
			name:       "full page that matches TotalCount asks for one more page",
			pageSize:   responseRulePageSize,
			totalCount: responseRulePageSize,
			hasTotal:   true,
			seen:       responseRulePageSize,
			wantDone:   false,
		},
		{
			name:     "full page without TotalCount keeps paging",
			pageSize: responseRulePageSize,
			seen:     responseRulePageSize,
			wantDone: false,
		},
		{
			name:       "numeric string TotalCount ahead of a short page keeps paging",
			pageSize:   40,
			totalCount: "51",
			hasTotal:   true,
			seen:       40,
			wantDone:   false,
		},
		{
			name:       "empty string TotalCount is treated as absent on a short page",
			pageSize:   40,
			totalCount: "",
			hasTotal:   true,
			seen:       40,
			wantDone:   true,
		},
		{
			name:       "empty string TotalCount is treated as absent on a full page",
			pageSize:   responseRulePageSize,
			totalCount: "",
			hasTotal:   true,
			seen:       responseRulePageSize,
			wantDone:   false,
		},
		{
			name:       "malformed TotalCount is treated as absent on a short page",
			pageSize:   40,
			totalCount: "not-a-number",
			hasTotal:   true,
			seen:       40,
			wantDone:   true,
		},
		{
			name:       "malformed TotalCount still keeps a full page paging",
			pageSize:   responseRulePageSize,
			totalCount: "not-a-number",
			hasTotal:   true,
			seen:       responseRulePageSize,
			wantDone:   false,
		},
		{
			name:       "negative TotalCount is treated as absent on a short page",
			pageSize:   40,
			totalCount: -1,
			hasTotal:   true,
			seen:       40,
			wantDone:   true,
		},
		{
			name:       "negative TotalCount is treated as absent on an empty page",
			pageSize:   0,
			totalCount: -1,
			hasTotal:   true,
			seen:       40,
			wantDone:   true,
		},
		{
			name:       "true zero TotalCount on an empty page ends the listing",
			pageSize:   0,
			totalCount: 0,
			hasTotal:   true,
			seen:       0,
			wantDone:   true,
		},
		{
			name:       "stale zero TotalCount with rows keeps paging instead of trusting it",
			pageSize:   10,
			totalCount: 0,
			hasTotal:   true,
			seen:       10,
			wantDone:   false,
		},
		{
			name:       "stale low TotalCount below the rows seen ends a short page",
			pageSize:   10,
			totalCount: 5,
			hasTotal:   true,
			seen:       50,
			wantDone:   true,
		},
		{
			name:       "stale low TotalCount on a short page keeps paging when rows are behind",
			pageSize:   10,
			totalCount: 20,
			hasTotal:   true,
			seen:       10,
			wantDone:   false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := map[string]interface{}{}
			if c.hasTotal {
				response["TotalCount"] = c.totalCount
			}
			done, incomplete := responseRuleListingComplete(responseRuleTestPage(c.pageSize), c.seen, response)
			assert.Equal(t, c.wantDone, done)
			assert.Equal(t, c.wantIncomplete, incomplete != "")
		})
	}
}

func TestUnitThreatDetectionResponseRuleTotalCountParsing(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		want     int
		wantOK   bool
	}{
		{name: "missing TotalCount is absent", response: map[string]interface{}{}, wantOK: false},
		{name: "nil TotalCount is absent", response: map[string]interface{}{"TotalCount": nil}, wantOK: false},
		{name: "empty string TotalCount is absent", response: map[string]interface{}{"TotalCount": ""}, wantOK: false},
		{name: "blank string TotalCount is absent", response: map[string]interface{}{"TotalCount": "  "}, wantOK: false},
		{name: "non-numeric TotalCount is absent", response: map[string]interface{}{"TotalCount": "not-a-number"}, wantOK: false},
		{name: "negative TotalCount is absent", response: map[string]interface{}{"TotalCount": -1}, wantOK: false},
		{name: "true zero TotalCount is valid", response: map[string]interface{}{"TotalCount": 0}, want: 0, wantOK: true},
		{name: "integer TotalCount is valid", response: map[string]interface{}{"TotalCount": 12}, want: 12, wantOK: true},
		{name: "numeric string TotalCount is valid", response: map[string]interface{}{"TotalCount": "12"}, want: 12, wantOK: true},
		{name: "float TotalCount is valid", response: map[string]interface{}{"TotalCount": float64(12)}, want: 12, wantOK: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			total, ok := responseRuleTotalCount(c.response)
			assert.Equal(t, c.wantOK, ok)
			if ok {
				assert.Equal(t, c.want, total)
			}
		})
	}
}

func TestUnitThreatDetectionResponseRuleAbsencePredicates(t *testing.T) {
	providerNotFound := errs.WrapErrorf(errs.NotFoundErr("ResponseRule", "rule-1"), errs.NotFoundMsg, "rule-1")
	assert.True(t, responseRuleConfirmedAbsent(providerNotFound))
	assert.False(t, responseRuleWriteNotFound(providerNotFound))

	// A 404 from the gateway is not proof that the rule is gone: neither the
	// destroy nor a write call may treat it as absence.
	sdkNotFound := responseRuleSDKError(404, "NotFound", "404 page not found", "")
	assert.False(t, responseRuleConfirmedAbsent(sdkNotFound))
	assert.False(t, responseRuleWriteNotFound(sdkNotFound))

	// The service rejects UpdateResponseRule/DeleteResponseRule for a missing
	// rule with HTTP 400, code "400" and this exact message. The client wraps the
	// message with the status and request id and keeps the payload in Data.
	absentMessage := "The response rule is not exist."
	absentPayload, _ := json.Marshal(map[string]interface{}{
		"Code":      "400",
		"Message":   absentMessage,
		"RequestId": "test-request-id-01",
	})
	realAbsent := errs.WrapErrorf(
		responseRuleSDKError(400, "400", "code: 400, "+absentMessage+" request id: test-request-id-01", string(absentPayload)),
		errs.DefaultErrorMsg, responseRuleTypeName, "DeleteResponseRule", errs.AlibabaCloudSdkGoERROR,
	)
	assert.True(t, responseRuleWriteNotFound(realAbsent))
	assert.False(t, responseRuleConfirmedAbsent(realAbsent))

	// The rendered SDK message alone (without the structured payload) resolves
	// to the same service message.
	assert.True(t, responseRuleWriteNotFound(
		responseRuleSDKError(400, "400", "code: 400, "+absentMessage+" request id: test-request-id-02", ""),
	))
	// The contract also documents InvalidParameter(locate_rule) as the absent
	// rule, while any other InvalidParameter stays a real validation failure.
	assert.True(t, responseRuleWriteNotFound(
		responseRuleSDKError(400, "InvalidParameter", "InvalidParameter: locate_rule failed to find the response rule", ""),
	))
	assert.False(t, responseRuleWriteNotFound(
		responseRuleSDKError(400, "InvalidParameter", "InvalidParameter: ResponseRuleName is invalid", ""),
	))
	// Same codes or messages in other shapes must not turn into absence.
	assert.False(t, responseRuleWriteNotFound(
		responseRuleSDKError(400, "400", "code: 400, The response rule name is invalid. request id: x", ""),
	))
	assert.False(t, responseRuleWriteNotFound(
		responseRuleSDKError(400, "InvalidParameter", "NotFound", ""),
	))
	assert.False(t, responseRuleWriteNotFound(
		responseRuleSDKError(404, "400", absentMessage, ""),
	))
	assert.False(t, responseRuleWriteNotFound(
		responseRuleSDKError(403, "InvalidParameter", "locate_rule denied", ""),
	))
	assert.False(t, responseRuleWriteNotFound(
		responseRuleSDKError(500, "400", "code: 500, "+absentMessage+" request id: x", ""),
	))
	assert.False(t, responseRuleWriteNotFound(nil))

	incomplete := newResponseRuleListingIncompleteError("truncated listing")
	assert.False(t, responseRuleConfirmedAbsent(incomplete))
	assert.False(t, responseRuleWriteNotFound(incomplete))
	assert.True(t, responseRuleListingIncomplete(incomplete))
}

func TestUnitThreatDetectionResponseRuleDescribePaginates(t *testing.T) {
	ctx := context.Background()
	var pages []int
	api := &responseRuleFakeAPI{list: func(page int64) (int, map[string]interface{}) {
		pages = append(pages, int(page))
		if page == 1 {
			return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(responseRulePageSize), responseRulePageSize+1)
		}
		return http.StatusOK, responseRuleTestListBody([]map[string]interface{}{
			{"ResponseRuleId": responseRuleTestId, "ResponseRuleName": "rule-name"},
		}, responseRulePageSize+1)
	}}
	h := newResponseRuleHarness(t, api)

	item, err := responseRuleDescribe(ctx, h.client, responseRuleTestId, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatalf("describe across two pages failed: %v", err)
	}
	assert.Equal(t, responseRuleTestId, item["ResponseRuleId"])
	assert.Equal(t, []int{1, 2}, pages)
}

func TestUnitThreatDetectionResponseRuleDescribeAbsenceAndIncomplete(t *testing.T) {
	ctx := context.Background()

	t.Run("a complete listing without the id is provider not-found", func(t *testing.T) {
		api := &responseRuleFakeAPI{list: func(page int64) (int, map[string]interface{}) {
			return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(2), 2)
		}}
		h := newResponseRuleHarness(t, api)
		_, err := responseRuleDescribe(ctx, h.client, responseRuleTestId, time.Now().Add(time.Minute))
		if err == nil {
			t.Fatal("a complete listing without the id must report absence")
		}
		assert.True(t, responseRuleConfirmedAbsent(err))
		assert.False(t, responseRuleWriteNotFound(err))
	})

	t.Run("an empty page before TotalCount is met is incomplete", func(t *testing.T) {
		api := &responseRuleFakeAPI{list: func(page int64) (int, map[string]interface{}) {
			if page == 1 {
				return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(10), 100)
			}
			return http.StatusOK, responseRuleTestListBody(nil, 100)
		}}
		h := newResponseRuleHarness(t, api)
		_, err := responseRuleDescribe(ctx, h.client, responseRuleTestId, time.Now().Add(time.Minute))
		if err == nil {
			t.Fatal("a truncated listing must be reported instead of absence")
		}
		assert.True(t, responseRuleListingIncomplete(err))
		assert.False(t, responseRuleConfirmedAbsent(err))
	})

	t.Run("a listing that never completes stops at the page guard", func(t *testing.T) {
		api := &responseRuleFakeAPI{list: func(page int64) (int, map[string]interface{}) {
			return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(responseRulePageSize), 100000)
		}}
		h := newResponseRuleHarness(t, api)
		_, err := responseRuleDescribe(ctx, h.client, responseRuleTestId, time.Now().Add(2*time.Minute))
		if err == nil {
			t.Fatal("a listing past the page guard must not report absence")
		}
		assert.True(t, responseRuleListingIncomplete(err))
		assert.False(t, responseRuleConfirmedAbsent(err))
		assert.Equal(t, responseRuleMaxPages, api.count("ListResponseRules"))
	})
}

func TestUnitThreatDetectionResponseRuleListPaginates(t *testing.T) {
	ctx := context.Background()

	t.Run("collects every page until TotalCount is reached", func(t *testing.T) {
		var pages []int
		api := &responseRuleFakeAPI{list: func(page int64) (int, map[string]interface{}) {
			pages = append(pages, int(page))
			if page == 1 {
				return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(responseRulePageSize), responseRulePageSize+2)
			}
			return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(2), responseRulePageSize+2)
		}}
		h := newResponseRuleHarness(t, api)
		items, err := responseRuleList(ctx, h.client, responseRulesTypeName, nil, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatalf("listing two pages failed: %v", err)
		}
		assert.Len(t, items, responseRulePageSize+2)
		assert.Equal(t, []int{1, 2}, pages)
	})

	t.Run("a truncated listing fails instead of returning partial rows", func(t *testing.T) {
		api := &responseRuleFakeAPI{list: func(page int64) (int, map[string]interface{}) {
			if page == 1 {
				return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(10), 100)
			}
			return http.StatusOK, responseRuleTestListBody(nil, 100)
		}}
		h := newResponseRuleHarness(t, api)
		items, err := responseRuleList(ctx, h.client, responseRulesTypeName, nil, time.Now().Add(time.Minute))
		if err == nil {
			t.Fatalf("a truncated listing must fail, got %d items", len(items))
		}
		assert.Contains(t, err.Error(), "incomplete")
	})

	t.Run("a true zero TotalCount ends an empty listing", func(t *testing.T) {
		api := &responseRuleFakeAPI{list: func(page int64) (int, map[string]interface{}) {
			return http.StatusOK, responseRuleTestListBody(nil, 0)
		}}
		h := newResponseRuleHarness(t, api)
		items, err := responseRuleList(ctx, h.client, responseRulesTypeName, map[string]interface{}{"ResponseRuleType": "custom"}, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatalf("an empty listing with TotalCount 0 must succeed: %v", err)
		}
		assert.Empty(t, items)
		assert.Equal(t, 1, api.count("ListResponseRules"))
	})
}
