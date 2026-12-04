package starrocks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

// starRocksTestPage builds one DescribeInstances page; a nil data omits the
// Data array the way a transport without results may.
func starRocksTestPage(total int, data []interface{}) map[string]interface{} {
	page := map[string]interface{}{"Total": total}
	if data != nil {
		page["Data"] = data
	}
	return page
}

// starRocksTestInstances builds n placeholder instance items.
func starRocksTestInstances(n int) []interface{} {
	items := make([]interface{}, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, map[string]interface{}{"InstanceId": fmt.Sprintf("c-%08d", i)})
	}
	return items
}

// starRocksStaticPages serves the passed pages in order and rejects requests
// beyond them, so a walk that keeps fetching fails loudly.
func starRocksStaticPages(pages ...map[string]interface{}) starRocksPageFetcher {
	return func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		if pageNumber > len(pages) {
			return nil, fmt.Errorf("unexpected page request %d", pageNumber)
		}
		return pages[pageNumber-1], nil
	}
}

// TestStarRocksListPages locks the reconciliation semantics of the
// DescribeInstances walk: every incomplete outcome must surface as a
// locatable error instead of a silently truncated listing.
func TestStarRocksListPages(t *testing.T) {
	tests := []struct {
		name    string
		fetch   starRocksPageFetcher
		errText string
		wantLen int
	}{
		{
			name:    "single complete page",
			fetch:   starRocksStaticPages(starRocksTestPage(2, starRocksTestInstances(2))),
			wantLen: 2,
		},
		{
			name:    "empty listing without a data array",
			fetch:   starRocksStaticPages(starRocksTestPage(0, nil)),
			wantLen: 0,
		},
		{
			name: "last page completes the walk",
			fetch: starRocksStaticPages(
				starRocksTestPage(51, starRocksTestInstances(helper.PageSizeLarge)),
				starRocksTestPage(51, starRocksTestInstances(1)),
			),
			wantLen: 51,
		},
		{
			name: "total shrinking below the collected count stops the walk",
			fetch: starRocksStaticPages(
				starRocksTestPage(60, starRocksTestInstances(helper.PageSizeLarge)),
				starRocksTestPage(50, nil),
			),
			wantLen: helper.PageSizeLarge,
		},
		{
			name:    "short page with a remainder is an error",
			fetch:   starRocksStaticPages(starRocksTestPage(50, starRocksTestInstances(30))),
			errText: "short page",
		},
		{
			name: "total growing mid walk still demands the remainder",
			fetch: starRocksStaticPages(
				starRocksTestPage(60, starRocksTestInstances(helper.PageSizeLarge)),
				starRocksTestPage(60, starRocksTestInstances(5)),
			),
			errText: "short page",
		},
		{
			name:    "missing data array with instances outstanding is an error",
			fetch:   starRocksStaticPages(starRocksTestPage(5, nil)),
			errText: "carries no Data array",
		},
		{
			name:    "response without a total count is an error",
			fetch:   starRocksStaticPages(map[string]interface{}{"Data": starRocksTestInstances(2)}),
			errText: "no Total count",
		},
		{
			name:    "invalid total count is an error",
			fetch:   starRocksStaticPages(map[string]interface{}{"Total": "abc", "Data": starRocksTestInstances(2)}),
			errText: "not a valid count",
		},
		{
			name: "page cap with instances left is an error",
			fetch: func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
				return starRocksTestPage(100000, starRocksTestInstances(helper.PageSizeLarge)), nil
			},
			errText: "page cap",
		},
		{
			name: "page request errors abort the walk",
			fetch: func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
				if pageNumber == 1 {
					return starRocksTestPage(51, starRocksTestInstances(helper.PageSizeLarge)), nil
				}
				return nil, fmt.Errorf("page %d request failed", pageNumber)
			},
			errText: "page 2 request failed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, err := starRocksListPages(context.Background(), tt.fetch)
			if tt.errText != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errText) {
					t.Fatalf("starRocksListPages() error = %v, want one containing %q", err, tt.errText)
				}
				return
			}
			if err != nil {
				t.Fatalf("starRocksListPages() unexpected error: %v", err)
			}
			if len(items) != tt.wantLen {
				t.Fatalf("starRocksListPages() collected %d items, want %d", len(items), tt.wantLen)
			}
		})
	}
}

// TestStarRocksListPagesForwardsContext locks the ctx propagation contract:
// the walk must hand the caller's context to every page request so a
// cancelled Read bounds the per-page retry budget instead of walking on.
func TestStarRocksListPagesForwardsContext(t *testing.T) {
	type contextKey struct{}
	callerCtx := context.WithValue(context.Background(), contextKey{}, "caller")
	seen := make([]context.Context, 0, 2)
	fetch := func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		seen = append(seen, ctx)
		if pageNumber == 1 {
			return starRocksTestPage(51, starRocksTestInstances(helper.PageSizeLarge)), nil
		}
		return starRocksTestPage(51, starRocksTestInstances(1)), nil
	}
	if _, err := starRocksListPages(callerCtx, fetch); err != nil {
		t.Fatalf("starRocksListPages() unexpected error: %v", err)
	}
	if len(seen) != 2 {
		t.Fatalf("the walk fetched %d pages, want 2", len(seen))
	}
	for i, ctx := range seen {
		if ctx != callerCtx {
			t.Fatalf("page %d received a different context than the caller's", i+1)
		}
	}
}

// TestUnitStarRocksListPagesStopsOnCancelledContext locks the cancellation
// contract of the walk: a ctx that is already done must stop the walk before
// the next page request instead of fetching the remaining pages, with an
// error that both locates the stop and wraps the ctx cause.
func TestUnitStarRocksListPagesStopsOnCancelledContext(t *testing.T) {
	t.Run("cancelled before the first page", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		fetched := 0
		fetch := func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
			fetched++
			return starRocksTestPage(51, starRocksTestInstances(helper.PageSizeLarge)), nil
		}
		items, err := starRocksListPages(ctx, fetch)
		if fetched != 0 {
			t.Fatalf("the walk fetched %d pages, want 0", fetched)
		}
		if len(items) != 0 {
			t.Fatalf("the walk collected %d items, want 0", len(items))
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("starRocksListPages() error = %v, want one wrapping context.Canceled", err)
		}
		if err == nil || !strings.Contains(err.Error(), "stopped before page 1") {
			t.Fatalf("starRocksListPages() error = %v, want one locating the stop before page 1", err)
		}
	})
	t.Run("cancelled between pages", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		fetched := 0
		fetch := func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
			fetched++
			if pageNumber == 1 {
				// A full first page leaves a remainder, so an unaware walk
				// would keep requesting page 2; cancel right after page 1
				// succeeds to prove the loop-head check stops it.
				defer cancel()
				return starRocksTestPage(51, starRocksTestInstances(helper.PageSizeLarge)), nil
			}
			return starRocksTestPage(51, starRocksTestInstances(1)), nil
		}
		items, err := starRocksListPages(ctx, fetch)
		if fetched != 1 {
			t.Fatalf("the walk fetched %d pages, want 1", fetched)
		}
		if len(items) != helper.PageSizeLarge {
			t.Fatalf("the walk collected %d items, want %d from the first page", len(items), helper.PageSizeLarge)
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("starRocksListPages() error = %v, want one wrapping context.Canceled", err)
		}
		if err == nil || !strings.Contains(err.Error(), "stopped before page 2") {
			t.Fatalf("starRocksListPages() error = %v, want one locating the stop before page 2", err)
		}
	})
}

// TestStarRocksListTotal covers every numeric encoding the transport may
// deliver for the authoritative Total count.
func TestStarRocksListTotal(t *testing.T) {
	tests := []struct {
		name    string
		value   interface{}
		want    int64
		wantErr bool
	}{
		{name: "json number", value: json.Number("12"), want: 12},
		{name: "float64", value: float64(12), want: 12},
		{name: "numeric string", value: "12", want: 12},
		{name: "int", value: 12, want: 12},
		{name: "int64", value: int64(12), want: 12},
		{name: "negative count", value: json.Number("-1"), wantErr: true},
		{name: "fractional count", value: float64(1.5), wantErr: true},
		{name: "non numeric string", value: "abc", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := starRocksListTotal(map[string]interface{}{"Total": tt.value})
			if tt.wantErr {
				if err == nil {
					t.Fatalf("starRocksListTotal() = %d, want an error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("starRocksListTotal() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("starRocksListTotal() = %d, want %d", got, tt.want)
			}
		})
	}
	if _, err := starRocksListTotal(map[string]interface{}{}); err == nil {
		t.Fatal("starRocksListTotal() accepted a response without a Total count")
	}
}

// TestStarRocksStatusMatch covers the comma-separated multi-value semantics
// the InstanceStatus parameter defines, which the provider-side filter must
// honour.
func TestStarRocksStatusMatch(t *testing.T) {
	tests := []struct {
		got   string
		want  string
		match bool
	}{
		{got: "running", want: "running", match: true},
		{got: "creating", want: "running,creating", match: true},
		{got: "creating", want: "running", match: false},
		{got: "running", want: "running, creating", match: true},
		{got: "deleted", want: "running,creating", match: false},
		{got: "running", want: "", match: false},
		{got: "running", want: ",,", match: false},
	}
	for _, tt := range tests {
		if got := starRocksStatusMatch(tt.got, tt.want); got != tt.match {
			t.Errorf("starRocksStatusMatch(%q, %q) = %v, want %v", tt.got, tt.want, got, tt.match)
		}
	}
}

// TestUnitStarRocksTagObjectsPreservesEmptyStringValue locks the tag mapping
// contract: a tag field that exists as an empty string must surface as "" in
// the output, while a missing or null field stays null. Collapsing "" onto
// null would drop the empty-value semantics consumers rely on when they
// rebuild the tag map from the output.
func TestUnitStarRocksTagObjectsPreservesEmptyStringValue(t *testing.T) {
	tests := []struct {
		name     string
		present  bool
		value    interface{}
		wantNull bool
		want     string
	}{
		{name: "field missing maps to null", wantNull: true},
		{name: "null field maps to null", present: true, value: nil, wantNull: true},
		{name: "empty string field is preserved", present: true, value: "", want: ""},
		{name: "non-empty string field is preserved", present: true, value: "TF", want: "TF"},
	}
	for _, field := range []string{"Key", "Value"} {
		for _, tt := range tests {
			t.Run(field+" "+tt.name, func(t *testing.T) {
				tag := map[string]interface{}{}
				if tt.present {
					tag[field] = tt.value
				}
				tags := starRocksTagObjects([]interface{}{tag})
				if len(tags) != 1 {
					t.Fatalf("starRocksTagObjects() built %d tags, want 1", len(tags))
				}
				got := tags[0].Value
				if field == "Key" {
					got = tags[0].Key
				}
				if tt.wantNull {
					if !got.IsNull() {
						t.Fatalf("starRocksTagObjects() %s = %v, want null", field, got)
					}
					return
				}
				if got.IsNull() {
					t.Fatalf("starRocksTagObjects() %s = null, want %q", field, tt.want)
				}
				if got.ValueString() != tt.want {
					t.Fatalf("starRocksTagObjects() %s = %q, want %q", field, got.ValueString(), tt.want)
				}
			})
		}
	}
}

// TestUnitStarRocksTagsMatchAgreesWithTagObjects locks the filter/output
// consistency for empty tag values: an instance carrying {Key:"k",Value:""}
// must be selectable through tags={k:""} and must expose the same value
// ("" rather than null) in instances[*].tags, so consumers can rebuild the
// tag map from the output without losing the empty-value semantics.
func TestUnitStarRocksTagsMatchAgreesWithTagObjects(t *testing.T) {
	instance := map[string]interface{}{
		"InstanceId": "c-00000001",
		"Tags": []interface{}{
			map[string]interface{}{"Key": "k", "Value": ""},
		},
	}
	if !starRocksTagsMatch(instance, map[string]string{"k": ""}) {
		t.Fatal("starRocksTagsMatch() rejected an empty-value tag the instance carries")
	}
	if starRocksTagsMatch(instance, map[string]string{"k": "v"}) {
		t.Fatal("starRocksTagsMatch() matched a tag value the instance does not carry")
	}
	tags := starRocksTagObjects(instance["Tags"])
	if len(tags) != 1 {
		t.Fatalf("starRocksTagObjects() built %d tags, want 1", len(tags))
	}
	if tags[0].Key.ValueString() != "k" {
		t.Fatalf("starRocksTagObjects() Key = %q, want %q", tags[0].Key.ValueString(), "k")
	}
	if tags[0].Value.IsNull() {
		t.Fatal("starRocksTagObjects() collapsed an existing empty tag value onto null")
	}
	if tags[0].Value.ValueString() != "" {
		t.Fatalf("starRocksTagObjects() Value = %q, want %q", tags[0].Value.ValueString(), "")
	}
}
