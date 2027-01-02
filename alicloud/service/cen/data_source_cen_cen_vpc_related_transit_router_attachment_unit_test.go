// The internal package test covers the private pagination, numeric parsing and
// string mapping helpers of the CEN VPC related transit router attachment data
// source. Their multi-page, malformed page and missing-value branches cannot be
// reached deterministically through the public DataSource.Read ACC path without
// more than 100 attachments or a service returning an inconsistent page. Per
// directory-standards this is the single complementary <owner>_unit_test.go.
package cen

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitCenVpcRelatedTransitRouterAttachmentList(t *testing.T) {
	pages := []map[string]interface{}{
		{
			"TotalCount": json.Number("3"),
			"NextToken":  "token-page-2",
			"RelatedTransitRouterAttachments": []interface{}{
				map[string]interface{}{"TransitRouterAttachmentId": "tr-attach-1"},
				map[string]interface{}{"TransitRouterAttachmentId": "tr-attach-2"},
			},
		},
		{
			"TotalCount": json.Number("3"),
			"NextToken":  "",
			"RelatedTransitRouterAttachments": []interface{}{
				map[string]interface{}{"TransitRouterAttachmentId": "tr-attach-3"},
			},
		},
	}

	var requests []map[string]interface{}
	request := map[string]interface{}{"RegionId": "cn-hangzhou", "ResourceId": "vpc-1", "MaxResults": 100}
	fetch := func(ctx context.Context, deadline time.Time, req map[string]interface{}) (map[string]interface{}, error) {
		requests = append(requests, map[string]interface{}{
			"RegionId":   req["RegionId"],
			"ResourceId": req["ResourceId"],
			"NextToken":  req["NextToken"],
		})
		return pages[len(requests)-1], nil
	}

	items, totalCount, err := cenVpcRelatedTransitRouterAttachmentList(context.Background(), fetch, request)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(requests))
	}
	if requests[0]["NextToken"] != nil {
		t.Fatalf("first request must not carry NextToken, got %v", requests[0]["NextToken"])
	}
	if requests[1]["NextToken"] != "token-page-2" {
		t.Fatalf("second request must carry next token, got %v", requests[1]["NextToken"])
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 attachments across pages, got %d", len(items))
	}
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.(map[string]interface{})["TransitRouterAttachmentId"].(string))
	}
	if strings.Join(ids, ",") != "tr-attach-1,tr-attach-2,tr-attach-3" {
		t.Fatalf("unexpected attachment order: %v", ids)
	}
	if totalCount.ValueInt64() != 3 {
		t.Fatalf("expected total count 3, got %v", totalCount)
	}
}

func TestUnitCenVpcRelatedTransitRouterAttachmentListReadDeadline(t *testing.T) {
	deadlines := make([]time.Time, 0, 2)
	page := 0
	fetch := func(ctx context.Context, deadline time.Time, req map[string]interface{}) (map[string]interface{}, error) {
		ctxDeadline, ok := ctx.Deadline()
		if !ok {
			t.Fatal("page context has no deadline; each page could receive a fresh retry budget")
		}
		if !ctxDeadline.Equal(deadline) {
			t.Fatalf("fetch deadline = %v, page context deadline = %v", deadline, ctxDeadline)
		}
		deadlines = append(deadlines, ctxDeadline)
		page++
		if page == 1 {
			return map[string]interface{}{"NextToken": "token-page-2", "RelatedTransitRouterAttachments": []interface{}{}}, nil
		}
		return map[string]interface{}{"NextToken": "", "RelatedTransitRouterAttachments": []interface{}{}}, nil
	}

	if _, _, err := cenVpcRelatedTransitRouterAttachmentList(context.Background(), fetch, map[string]interface{}{"RegionId": "cn-hangzhou", "ResourceId": "vpc-1"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deadlines) != 2 || !deadlines[0].Equal(deadlines[1]) {
		t.Fatalf("page deadlines = %v, want one absolute deadline", deadlines)
	}
}

func TestUnitCenVpcRelatedTransitRouterAttachmentListWithoutAttachments(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context, deadline time.Time, req map[string]interface{}) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{}, nil
	}

	items, totalCount, err := cenVpcRelatedTransitRouterAttachmentList(context.Background(), fetch, map[string]interface{}{"RegionId": "cn-hangzhou", "ResourceId": "vpc-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected a single request, got %d", calls)
	}
	if len(items) != 0 {
		t.Fatalf("expected empty result, got %d items", len(items))
	}
	if !totalCount.IsNull() {
		t.Fatalf("expected null total count without TotalCount in the response, got %v", totalCount)
	}
}

func TestUnitCenVpcRelatedTransitRouterAttachmentListContinuesWithoutTotalCount(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context, deadline time.Time, req map[string]interface{}) (map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return map[string]interface{}{
				"NextToken":                       "token-page-2",
				"RelatedTransitRouterAttachments": []interface{}{map[string]interface{}{"TransitRouterAttachmentId": "tr-attach-1"}},
			}, nil
		}
		return map[string]interface{}{
			"TotalCount":                      json.Number("2"),
			"NextToken":                       "",
			"RelatedTransitRouterAttachments": []interface{}{map[string]interface{}{"TransitRouterAttachmentId": "tr-attach-2"}},
		}, nil
	}

	items, totalCount, err := cenVpcRelatedTransitRouterAttachmentList(context.Background(), fetch, map[string]interface{}{"RegionId": "cn-hangzhou", "ResourceId": "vpc-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 || len(items) != 2 {
		t.Fatalf("calls = %d, items = %d, want 2 and 2", calls, len(items))
	}
	if totalCount.ValueInt64() != 2 {
		t.Fatalf("expected total count 2, got %v", totalCount)
	}
}

func TestUnitCenVpcRelatedTransitRouterAttachmentListErrors(t *testing.T) {
	cases := []struct {
		name     string
		pages    []map[string]interface{}
		wantText string
	}{
		{
			name: "repeated next token",
			pages: []map[string]interface{}{
				{"NextToken": "same-token", "RelatedTransitRouterAttachments": []interface{}{}},
				{"NextToken": "same-token", "RelatedTransitRouterAttachments": []interface{}{}},
			},
			wantText: "same-token",
		},
		{
			name: "non-array attachments",
			pages: []map[string]interface{}{
				{"RelatedTransitRouterAttachments": "unexpected"},
			},
			wantText: "RelatedTransitRouterAttachments",
		},
		{
			name: "non-string next token",
			pages: []map[string]interface{}{
				{"NextToken": 42, "RelatedTransitRouterAttachments": []interface{}{}},
			},
			wantText: "NextToken",
		},
		{
			name: "invalid total count",
			pages: []map[string]interface{}{
				{"TotalCount": true, "RelatedTransitRouterAttachments": []interface{}{}},
			},
			wantText: "TotalCount",
		},
		{
			name: "inexact float total count",
			pages: []map[string]interface{}{
				{"TotalCount": 2.5, "RelatedTransitRouterAttachments": []interface{}{}},
			},
			wantText: "TotalCount",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			index := 0
			fetch := func(ctx context.Context, deadline time.Time, req map[string]interface{}) (map[string]interface{}, error) {
				page := tc.pages[index]
				index++
				return page, nil
			}
			_, _, err := cenVpcRelatedTransitRouterAttachmentList(context.Background(), fetch, map[string]interface{}{"RegionId": "cn-hangzhou", "ResourceId": "vpc-1"})
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantText)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Fatalf("expected error containing %q, got %q", tc.wantText, err.Error())
			}
		})
	}
}

func TestUnitCenVpcRelatedTransitRouterAttachmentListCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	calls := 0
	fetch := func(ctx context.Context, deadline time.Time, req map[string]interface{}) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{}, nil
	}

	_, _, err := cenVpcRelatedTransitRouterAttachmentList(ctx, fetch, map[string]interface{}{"RegionId": "cn-hangzhou", "ResourceId": "vpc-1"})
	if err == nil {
		t.Fatal("expected canceled context error, got nil")
	}
	if calls != 0 {
		t.Fatalf("expected no fetch on canceled context, got %d", calls)
	}
}

func TestUnitCenVpcRelatedTransitRouterAttachmentInt64(t *testing.T) {
	cases := []struct {
		name      string
		object    map[string]interface{}
		wantNull  bool
		wantValue int64
		wantError bool
	}{
		{
			name:      "json number above 2^53 stays exact",
			object:    map[string]interface{}{"CenOwnerId": json.Number("9007199254740993")},
			wantValue: 9007199254740993,
		},
		{
			name:      "string number",
			object:    map[string]interface{}{"CenOwnerId": "1115270000005589"},
			wantValue: 1115270000005589,
		},
		{
			name:     "missing field is null",
			object:   map[string]interface{}{},
			wantNull: true,
		},
		{
			name:     "nil field is null",
			object:   map[string]interface{}{"CenOwnerId": nil},
			wantNull: true,
		},
		{
			name:      "small float",
			object:    map[string]interface{}{"CenOwnerId": float64(42)},
			wantValue: 42,
		},
		{
			name:      "inexact float is rejected",
			object:    map[string]interface{}{"CenOwnerId": 2.5},
			wantError: true,
		},
		{
			name:      "float above exact integer range is rejected",
			object:    map[string]interface{}{"CenOwnerId": float64(1<<53 + 2)},
			wantError: true,
		},
		{
			name:      "invalid type is rejected",
			object:    map[string]interface{}{"CenOwnerId": true},
			wantError: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := cenVpcRelatedTransitRouterAttachmentInt64(tc.object, "CenOwnerId")
			if tc.wantError {
				if err == nil {
					t.Fatalf("expected error, got value %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantNull {
				if !got.IsNull() {
					t.Fatalf("expected null, got %v", got)
				}
				return
			}
			if got.IsNull() || got.ValueInt64() != tc.wantValue {
				t.Fatalf("got %v, want %d", got, tc.wantValue)
			}
		})
	}
}

func TestUnitCenVpcRelatedTransitRouterAttachmentString(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
		want  types.String
	}{
		{name: "string", value: "VPC", want: types.StringValue("VPC")},
		{name: "missing", value: nil, want: types.StringNull()},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			object := map[string]interface{}{}
			if tc.value != nil {
				object["ResourceType"] = tc.value
			}
			if got := cenVpcRelatedTransitRouterAttachmentString(object, "ResourceType"); !got.Equal(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
