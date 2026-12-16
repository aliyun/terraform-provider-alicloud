package bssopenapi

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// bssBillTestPageResult is one scripted page: either a response or the error
// the page read failed with.
type bssBillTestPageResult struct {
	response map[string]interface{}
	err      error
}

// bssBillTestScriptedReader returns a page reader that answers with the
// scripted pages in order and records a snapshot of every request the
// pagination loop shaped for it.
func bssBillTestScriptedReader(t *testing.T, script []bssBillTestPageResult, requests *[]map[string]interface{}) bssBillPageReader {
	return func(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
		if len(script) == 0 {
			t.Fatalf("the pagination loop asked for a page no script provides")
		}
		snapshot := make(map[string]interface{}, len(request))
		for key, value := range request {
			snapshot[key] = value
		}
		*requests = append(*requests, snapshot)
		step := script[0]
		script = script[1:]
		return step.response, step.err
	}
}

// bssBillTestAccountPage builds one QueryAccountBill response carrying count
// records; totalCount is included when it is not nil.
func bssBillTestAccountPage(count int, totalCount interface{}) map[string]interface{} {
	items := make([]interface{}, 0, count)
	for i := 0; i < count; i++ {
		items = append(items, map[string]interface{}{"Serial": float64(i)})
	}
	data := map[string]interface{}{
		"Items": map[string]interface{}{"Item": items},
	}
	if totalCount != nil {
		data["TotalCount"] = totalCount
	}
	return map[string]interface{}{"Data": data}
}

// bssBillTestInstancePage builds one DescribeInstanceBill response carrying
// count records and offering nextToken as the next page token.
func bssBillTestInstancePage(count int, nextToken string) map[string]interface{} {
	items := make([]interface{}, 0, count)
	for i := 0; i < count; i++ {
		items = append(items, map[string]interface{}{"Serial": float64(i)})
	}
	data := map[string]interface{}{
		"Items": items,
	}
	if nextToken != "" {
		data["NextToken"] = nextToken
	}
	return map[string]interface{}{"Data": data}
}

func bssBillTestProductNotFindError() error {
	return errs.WrapErrorf(
		&tea.SDKError{Code: tea.String("ProductNotFind"), Message: tea.String("product not exist")},
		errs.DefaultErrorMsg, bssInstanceBillTypeName, "DescribeInstanceBill", errs.AlibabaCloudSdkGoERROR,
	)
}

func TestUnitBssOpenApiAccountBillPagesMultiPage(t *testing.T) {
	// A 450-record query the service pages as 300 + 150: the walk must ask
	// every page in order, preset the page size it documents, and collect
	// every record the query matched.
	script := []bssBillTestPageResult{
		{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, float64(450))},
		{response: bssBillTestAccountPage(150, float64(450))},
	}
	var requests []map[string]interface{}
	data, items, err := bssQueryAccountBillPages(context.Background(), bssAccountBillTypeName, map[string]interface{}{}, bssBillTestScriptedReader(t, script, &requests))
	if err != nil {
		t.Fatalf("pages walk failed: %v", err)
	}
	if len(items) != 450 {
		t.Fatalf("collected %d items, want 450", len(items))
	}
	if len(requests) != 2 {
		t.Fatalf("read %d pages, want 2", len(requests))
	}
	for i, request := range requests {
		if request["PageSize"] != bssBillMaxRecordsPerPage {
			t.Fatalf("page %d was requested with PageSize %v, want %d", i+1, request["PageSize"], bssBillMaxRecordsPerPage)
		}
		if request["PageNum"] != int64(i+1) {
			t.Fatalf("page %d was requested with PageNum %v", i+1, request["PageNum"])
		}
	}
	// The last page's Data member carries the account identity members the
	// data source reads, so it is the one the walk must return.
	if _, ok := data["TotalCount"]; !ok {
		t.Fatalf("the returned Data member is not the last page's")
	}
}

func TestUnitBssOpenApiAccountBillPagesTerminations(t *testing.T) {
	cases := []struct {
		name      string
		script    []bssBillTestPageResult
		wantItems int
		wantPages int
	}{
		{
			// A page shorter than the size asked for is the last page.
			name:      "short page ends the walk",
			script:    []bssBillTestPageResult{{response: bssBillTestAccountPage(100, float64(100))}},
			wantItems: 100,
			wantPages: 1,
		},
		{
			// An announced total the walk already collected ends it even
			// though the page was full.
			name:      "announced total ends a full page",
			script:    []bssBillTestPageResult{{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, float64(bssBillMaxRecordsPerPage))}},
			wantItems: bssBillMaxRecordsPerPage,
			wantPages: 1,
		},
		{
			// Without a usable total, a full page followed by an empty one is
			// how the service reports the end of the results.
			name: "empty last page without a total ends the walk",
			script: []bssBillTestPageResult{
				{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, nil)},
				{response: bssBillTestAccountPage(0, nil)},
			},
			wantItems: bssBillMaxRecordsPerPage,
			wantPages: 2,
		},
		{
			// A total of a type the decoder does not recognize must not
			// disable the short-page termination the walk also has.
			name: "unrecognized total type falls back to the page shape",
			script: []bssBillTestPageResult{
				{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, "not a number")},
				{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, "not a number")},
				{response: bssBillTestAccountPage(0, "not a number")},
			},
			wantItems: 2 * bssBillMaxRecordsPerPage,
			wantPages: 3,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var requests []map[string]interface{}
			_, items, err := bssQueryAccountBillPages(context.Background(), bssAccountBillTypeName, map[string]interface{}{}, bssBillTestScriptedReader(t, c.script, &requests))
			if err != nil {
				t.Fatalf("pages walk failed: %v", err)
			}
			if len(items) != c.wantItems {
				t.Fatalf("collected %d items, want %d", len(items), c.wantItems)
			}
			if len(requests) != c.wantPages {
				t.Fatalf("read %d pages, want %d", len(requests), c.wantPages)
			}
		})
	}
}

func TestUnitBssOpenApiAccountBillPagesFailures(t *testing.T) {
	pageError := fmt.Errorf("the query was rejected")
	cases := []struct {
		name   string
		script []bssBillTestPageResult
	}{
		{
			name: "a first-page error is propagated",
			script: []bssBillTestPageResult{
				{err: pageError},
			},
		},
		{
			name: "a later-page error is propagated with the partial walk dropped",
			script: []bssBillTestPageResult{
				{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, nil)},
				{err: pageError},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var requests []map[string]interface{}
			data, items, err := bssQueryAccountBillPages(context.Background(), bssAccountBillTypeName, map[string]interface{}{}, bssBillTestScriptedReader(t, c.script, &requests))
			if err == nil {
				t.Fatalf("the walk succeeded, want the page error")
			}
			if items != nil || data != nil {
				t.Fatalf("a failed walk returned a partial result")
			}
		})
	}
}

func TestUnitBssOpenApiAccountBillPagesCancelledContext(t *testing.T) {
	// A read that was already cancelled must not keep asking for pages once
	// the page it holds turns out not to be the last one.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	script := []bssBillTestPageResult{
		{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, nil)},
		{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, nil)},
	}
	var requests []map[string]interface{}
	_, _, err := bssQueryAccountBillPages(ctx, bssAccountBillTypeName, map[string]interface{}{}, bssBillTestScriptedReader(t, script, &requests))
	if err != context.Canceled {
		t.Fatalf("walk error = %v, want %v", err, context.Canceled)
	}
	if len(requests) != 1 {
		t.Fatalf("a cancelled read asked for %d pages, want 1", len(requests))
	}
}

func TestUnitBssOpenApiInstanceBillPagesMultiPage(t *testing.T) {
	// A 700-record query the service pages as 300 + 300 + 100: the walk must
	// offer the token of each page, ask for the page size it documents, and
	// collect every record the query matched.
	script := []bssBillTestPageResult{
		{response: bssBillTestInstancePage(bssBillMaxRecordsPerPage, "page-2")},
		{response: bssBillTestInstancePage(bssBillMaxRecordsPerPage, "page-3")},
		{response: bssBillTestInstancePage(100, "")},
	}
	var requests []map[string]interface{}
	data, items, err := bssDescribeInstanceBillPages(context.Background(), bssInstanceBillTypeName, map[string]interface{}{}, bssBillTestScriptedReader(t, script, &requests))
	if err != nil {
		t.Fatalf("pages walk failed: %v", err)
	}
	if len(items) != 700 {
		t.Fatalf("collected %d items, want 700", len(items))
	}
	if len(requests) != 3 {
		t.Fatalf("read %d pages, want 3", len(requests))
	}
	wantTokens := []interface{}{nil, "page-2", "page-3"}
	for i, request := range requests {
		if request["MaxResults"] != bssBillMaxRecordsPerPage {
			t.Fatalf("page %d was requested with MaxResults %v, want %d", i+1, request["MaxResults"], bssBillMaxRecordsPerPage)
		}
		if request["NextToken"] != wantTokens[i] {
			t.Fatalf("page %d was requested with NextToken %v, want %v", i+1, request["NextToken"], wantTokens[i])
		}
	}
	if _, ok := data["Items"]; !ok {
		t.Fatalf("the returned Data member is not the last page's")
	}
}

func TestUnitBssOpenApiInstanceBillPagesBrokenPagination(t *testing.T) {
	cases := []struct {
		name        string
		script      []bssBillTestPageResult
		wantMessage string
	}{
		{
			// A page without records but with a token would loop over an
			// empty bill; the walk must report it instead.
			name: "an empty page offering a token is reported",
			script: []bssBillTestPageResult{
				{response: bssBillTestInstancePage(0, "page-2")},
			},
			wantMessage: "returned no records but offered a next page token",
		},
		{
			// A repeated token would re-fetch the same page until the read
			// budget expires; the walk must report it instead.
			name: "a repeated token is reported",
			script: []bssBillTestPageResult{
				{response: bssBillTestInstancePage(bssBillMaxRecordsPerPage, "page-2")},
				{response: bssBillTestInstancePage(bssBillMaxRecordsPerPage, "page-2")},
			},
			wantMessage: fmt.Sprintf("repeated the next page token %q", "page-2"),
		},
		{
			name: "a first-page error is propagated",
			script: []bssBillTestPageResult{
				{err: fmt.Errorf("the query was rejected")},
			},
			wantMessage: "the query was rejected",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var requests []map[string]interface{}
			_, _, err := bssDescribeInstanceBillPages(context.Background(), bssInstanceBillTypeName, map[string]interface{}{}, bssBillTestScriptedReader(t, c.script, &requests))
			if err == nil {
				t.Fatalf("the walk succeeded, want an error")
			}
			if err.Error() == "" || !strings.Contains(err.Error(), c.wantMessage) {
				t.Fatalf("walk error = %q, want it to contain %q", err.Error(), c.wantMessage)
			}
		})
	}
}

func TestUnitBssOpenApiInstanceBillPagesProductNotFind(t *testing.T) {
	cases := []struct {
		name        string
		script      []bssBillTestPageResult
		wantMessage string
	}{
		{
			// A product filter no product can match is answered with the
			// ProductNotFind SDK error instead of an empty bill; the first
			// page must turn that into the empty bill the filter asked for.
			name: "a first-page ProductNotFind is answered with an empty bill",
			script: []bssBillTestPageResult{
				{err: bssBillTestProductNotFindError()},
			},
		},
		{
			// The service evaluates the filter before any record is
			// returned, so the same error on a later page is not an empty
			// bill: the walk must propagate it.
			name: "a later-page ProductNotFind is propagated",
			script: []bssBillTestPageResult{
				{response: bssBillTestInstancePage(bssBillMaxRecordsPerPage, "page-2")},
				{err: bssBillTestProductNotFindError()},
			},
			wantMessage: "ProductNotFind",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var requests []map[string]interface{}
			data, items, err := bssDescribeInstanceBillPages(context.Background(), bssInstanceBillTypeName, map[string]interface{}{"ProductCode": "tf-testacc-nonexistent-product"}, bssBillTestScriptedReader(t, c.script, &requests))
			if c.wantMessage == "" {
				if err != nil {
					t.Fatalf("the walk failed: %v", err)
				}
				if len(items) != 0 {
					t.Fatalf("the empty bill carries %d items, want 0", len(items))
				}
				if data == nil {
					t.Fatalf("the empty bill carries no Data member")
				}
				return
			}
			if err == nil {
				t.Fatalf("the walk succeeded, want an error")
			}
			if err.Error() == "" || !strings.Contains(err.Error(), c.wantMessage) {
				t.Fatalf("walk error = %q, want it to contain %q", err.Error(), c.wantMessage)
			}
		})
	}
}

func TestUnitBssOpenApiInstanceBillPagesCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	script := []bssBillTestPageResult{
		{response: bssBillTestInstancePage(bssBillMaxRecordsPerPage, "page-2")},
		{response: bssBillTestInstancePage(bssBillMaxRecordsPerPage, "")},
	}
	var requests []map[string]interface{}
	_, _, err := bssDescribeInstanceBillPages(ctx, bssInstanceBillTypeName, map[string]interface{}{}, bssBillTestScriptedReader(t, script, &requests))
	if err != context.Canceled {
		t.Fatalf("walk error = %v, want %v", err, context.Canceled)
	}
	if len(requests) != 1 {
		t.Fatalf("a cancelled read asked for %d pages, want 1", len(requests))
	}
}

// bssBillTestAccountProductsPage builds one QueryAccountBill response whose
// records carry the product codes of productCodes, in order; an empty code
// leaves the member out of that record, which is how a record that cannot be
// verified for a product filter looks. totalCount is included when it is not
// nil.
func bssBillTestAccountProductsPage(productCodes []string, totalCount interface{}) map[string]interface{} {
	items := make([]interface{}, 0, len(productCodes))
	for i, code := range productCodes {
		record := map[string]interface{}{"Serial": float64(i)}
		if code != "" {
			record["ProductCode"] = code
		}
		items = append(items, record)
	}
	data := map[string]interface{}{"Items": map[string]interface{}{"Item": items}}
	if totalCount != nil {
		data["TotalCount"] = totalCount
	}
	return map[string]interface{}{"Data": data}
}

func bssBillTestAccountProductNotFindError() error {
	return errs.WrapErrorf(
		&tea.SDKError{Code: tea.String("ProductNotFind"), Message: tea.String("product not exist")},
		errs.DefaultErrorMsg, bssAccountBillTypeName, "QueryAccountBill", errs.AlibabaCloudSdkGoERROR,
	)
}

// TestUnitBssOpenApiAccountBillProductFilterIgnoredFilter verifies the product
// filter of the account bill data source against a service that ignores it:
// the request must carry the filter, and the read must then keep only the
// collected records that carry the product code the filter named, so the
// whole bill the service answered with does not pass for the product's.
func TestUnitBssOpenApiAccountBillProductFilterIgnoredFilter(t *testing.T) {
	script := []bssBillTestPageResult{
		{response: bssBillTestAccountProductsPage([]string{"rds", "ecs", "rds", "ecs"}, float64(4))},
	}
	var requests []map[string]interface{}
	data, items, err := bssQueryAccountBillPages(context.Background(), bssAccountBillTypeName, map[string]interface{}{"ProductCode": "ecs", "IsGroupByProduct": true}, bssBillTestScriptedReader(t, script, &requests))
	if err != nil {
		t.Fatalf("pages walk failed: %v", err)
	}
	if requests[0]["ProductCode"] != "ecs" {
		t.Fatalf("the query was sent with ProductCode %v, want ecs", requests[0]["ProductCode"])
	}
	totalCount, totalCountKnown := bssReportDefinitionInt64(data["TotalCount"])
	if !totalCountKnown || totalCount != 4 {
		t.Fatalf("the walk reported the total as (%v, %v), want (4, true)", totalCount, totalCountKnown)
	}
	records := bssBuildBillRecords(items, bssAccountBillIdentity)
	filtered, err := bssAccountBillRecordsForProduct(bssAccountBillTypeName, "ecs", records, totalCount, totalCountKnown)
	if err != nil {
		t.Fatalf("the product filter failed: %v", err)
	}
	if len(filtered) != 2 {
		t.Fatalf("the product filter kept %d records, want the 2 records of product ecs", len(filtered))
	}
	for _, record := range filtered {
		if record.object["ProductCode"] != "ecs" {
			t.Fatalf("the product filter kept a record of product %v", record.object["ProductCode"])
		}
	}
}

// TestUnitBssOpenApiAccountBillProductFilterLastPage verifies that the
// records of the filtered product are kept even when they sit on the last page
// of the pagination, behind a full page of other products' records: the walk
// reads every page before the filter is applied.
func TestUnitBssOpenApiAccountBillProductFilterLastPage(t *testing.T) {
	otherProducts := make([]string, bssBillMaxRecordsPerPage)
	for i := range otherProducts {
		otherProducts[i] = "rds"
	}
	script := []bssBillTestPageResult{
		{response: bssBillTestAccountProductsPage(otherProducts, nil)},
		{response: bssBillTestAccountProductsPage([]string{"ecs", "ecs"}, float64(302))},
	}
	var requests []map[string]interface{}
	data, items, err := bssQueryAccountBillPages(context.Background(), bssAccountBillTypeName, map[string]interface{}{"ProductCode": "ecs", "IsGroupByProduct": true}, bssBillTestScriptedReader(t, script, &requests))
	if err != nil {
		t.Fatalf("pages walk failed: %v", err)
	}
	if len(requests) != 2 || len(items) != 302 {
		t.Fatalf("the walk read %d pages and collected %d records, want 2 pages and 302 records", len(requests), len(items))
	}
	totalCount, totalCountKnown := bssReportDefinitionInt64(data["TotalCount"])
	records := bssBuildBillRecords(items, bssAccountBillIdentity)
	filtered, err := bssAccountBillRecordsForProduct(bssAccountBillTypeName, "ecs", records, totalCount, totalCountKnown)
	if err != nil {
		t.Fatalf("the product filter failed: %v", err)
	}
	if len(filtered) != 2 {
		t.Fatalf("the product filter kept %d records, want the 2 records of the last page", len(filtered))
	}
}

// TestUnitBssOpenApiAccountBillProductFilterFailures verifies that the product
// filter refuses a bill it cannot verify instead of passing it off as the
// product's: a record without a product code cannot be proven to be another
// product's, and a read the service reports as longer than the records it
// returned cannot be verified at all.
func TestUnitBssOpenApiAccountBillProductFilterFailures(t *testing.T) {
	cases := []struct {
		name        string
		script      []bssBillTestPageResult
		wantMessage string
	}{
		{
			name: "a record without a product code is reported",
			script: []bssBillTestPageResult{
				{response: bssBillTestAccountProductsPage([]string{"ecs", ""}, float64(2))},
			},
			wantMessage: "carries no product code",
		},
		{
			name: "a total larger than the collected records is reported",
			script: []bssBillTestPageResult{
				{response: bssBillTestAccountProductsPage([]string{"ecs"}, float64(5))},
			},
			wantMessage: "cannot be verified",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var requests []map[string]interface{}
			data, items, err := bssQueryAccountBillPages(context.Background(), bssAccountBillTypeName, map[string]interface{}{"ProductCode": "ecs", "IsGroupByProduct": true}, bssBillTestScriptedReader(t, c.script, &requests))
			if err != nil {
				t.Fatalf("pages walk failed: %v", err)
			}
			totalCount, totalCountKnown := bssReportDefinitionInt64(data["TotalCount"])
			records := bssBuildBillRecords(items, bssAccountBillIdentity)
			filtered, err := bssAccountBillRecordsForProduct(bssAccountBillTypeName, "ecs", records, totalCount, totalCountKnown)
			if err == nil {
				t.Fatalf("the product filter succeeded with %d records, want an error", len(filtered))
			}
			if err.Error() == "" || !strings.Contains(err.Error(), c.wantMessage) {
				t.Fatalf("filter error = %q, want it to contain %q", err.Error(), c.wantMessage)
			}
		})
	}
}

func TestUnitBssOpenApiAccountBillPagesProductNotFind(t *testing.T) {
	cases := []struct {
		name        string
		script      []bssBillTestPageResult
		wantMessage string
	}{
		{
			// A product filter no product can match is answered with the
			// ProductNotFind SDK error instead of an empty bill; the first
			// page must turn that into the empty bill the filter asked for.
			name: "a first-page ProductNotFind is answered with an empty bill",
			script: []bssBillTestPageResult{
				{err: bssBillTestAccountProductNotFindError()},
			},
		},
		{
			// The service evaluates the filter before any record is
			// returned, so the same error on a later page is not an empty
			// bill: the walk must propagate it.
			name: "a later-page ProductNotFind is propagated",
			script: []bssBillTestPageResult{
				{response: bssBillTestAccountPage(bssBillMaxRecordsPerPage, nil)},
				{err: bssBillTestAccountProductNotFindError()},
			},
			wantMessage: "ProductNotFind",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var requests []map[string]interface{}
			data, items, err := bssQueryAccountBillPages(context.Background(), bssAccountBillTypeName, map[string]interface{}{"ProductCode": "tf-testacc-nonexistent-product"}, bssBillTestScriptedReader(t, c.script, &requests))
			if c.wantMessage == "" {
				if err != nil {
					t.Fatalf("the walk failed: %v", err)
				}
				if len(items) != 0 {
					t.Fatalf("the empty bill carries %d items, want 0", len(items))
				}
				if data == nil {
					t.Fatalf("the empty bill carries no Data member")
				}
				return
			}
			if err == nil {
				t.Fatalf("the walk succeeded, want an error")
			}
			if err.Error() == "" || !strings.Contains(err.Error(), c.wantMessage) {
				t.Fatalf("walk error = %q, want it to contain %q", err.Error(), c.wantMessage)
			}
		})
	}
}
