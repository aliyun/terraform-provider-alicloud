package polardb

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func licenseOrdersUnitModel(pageSize, pageNumber int64) licenseOrdersModel {
	return licenseOrdersModel{
		PageSize:   types.Int64Value(pageSize),
		PageNumber: types.Int64Value(pageNumber),
	}
}

func TestUnitLicenseOrdersLoadWalksPages(t *testing.T) {
	pages := map[int]map[string]interface{}{
		1: {
			"Items": []interface{}{
				map[string]interface{}{"AliyunOrderId": "202612300000003", "Engine": "PG"},
				map[string]interface{}{"AliyunOrderId": "202612300000001", "Engine": "PG"},
			},
			"TotalRecordCount": 3,
		},
		2: {
			"Items": []interface{}{
				map[string]interface{}{"AliyunOrderId": "202612300000002", "Engine": "PG"},
			},
			"TotalRecordCount": 3,
		},
	}
	requestedPages := make([]int, 0, 2)
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if action := r.Form.Get("Action"); action != licenseOrdersAction {
			t.Errorf("unexpected action %q", action)
		}
		page, err := strconv.Atoi(r.Form.Get("PageNumber"))
		if err != nil {
			t.Errorf("parse page number %q: %v", r.Form.Get("PageNumber"), err)
			licenseOrderUnitReply(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "BadPage"})
			return
		}
		requestedPages = append(requestedPages, page)
		body, ok := pages[page]
		if !ok {
			t.Errorf("unexpected page %d", page)
			licenseOrderUnitReply(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "BadPage"})
			return
		}
		licenseOrderUnitReply(t, w, http.StatusOK, body)
	}))

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(2, 1))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(requestedPages) != 2 || requestedPages[0] != 1 || requestedPages[1] != 2 {
		t.Fatalf("expected page requests 1 and 2, got %v", requestedPages)
	}
	elements := model.Ids.Elements()
	if len(elements) != 3 {
		t.Fatalf("expected 3 ids, got %d", len(elements))
	}
	for index, want := range []string{"202612300000001", "202612300000002", "202612300000003"} {
		if got := elements[index].(types.String).ValueString(); got != want {
			t.Fatalf("expected ids[%d] = %q, got %q", index, want, got)
		}
	}
	if model.TotalRecordCount.ValueInt64() != 3 {
		t.Fatalf("expected total 3, got %d", model.TotalRecordCount.ValueInt64())
	}
	if orders := model.Orders.Elements(); len(orders) != 3 {
		t.Fatalf("expected 3 orders, got %d", len(orders))
	}
}

func TestUnitLicenseOrdersLoadEmptyResult(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"Items":            []interface{}{},
			"TotalRecordCount": 0,
		})
	}))

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(30, 1))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(model.Ids.Elements()) != 0 || len(model.Orders.Elements()) != 0 {
		t.Fatal("expected empty ids and orders")
	}
	if model.TotalRecordCount.ValueInt64() != 0 {
		t.Fatalf("expected total 0, got %d", model.TotalRecordCount.ValueInt64())
	}
	if got := model.Id.ValueString(); got != helper.DataResourceIdHash([]string{}) {
		t.Fatalf("unexpected id hash %q", got)
	}
}

func licenseOrdersUnitItem(id string) map[string]interface{} {
	return map[string]interface{}{"AliyunOrderId": id, "Engine": "PG"}
}

func licenseOrdersUnitPagesClient(t *testing.T, pages map[int]map[string]interface{}, requested *[]int) *client.AliyunClient {
	t.Helper()
	return polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if action := r.Form.Get("Action"); action != licenseOrdersAction {
			t.Errorf("unexpected action %q", action)
		}
		page, err := strconv.Atoi(r.Form.Get("PageNumber"))
		if err != nil {
			t.Errorf("parse page number %q: %v", r.Form.Get("PageNumber"), err)
			licenseOrderUnitReply(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "BadPage"})
			return
		}
		*requested = append(*requested, page)
		body, ok := pages[page]
		if !ok {
			t.Errorf("unexpected page %d", page)
			licenseOrderUnitReply(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "BadPage"})
			return
		}
		licenseOrderUnitReply(t, w, http.StatusOK, body)
	}))
}

func licenseOrdersUnitIds(t *testing.T, model licenseOrdersModel) []string {
	t.Helper()
	ids := make([]string, 0, len(model.Ids.Elements()))
	for _, element := range model.Ids.Elements() {
		ids = append(ids, element.(types.String).ValueString())
	}
	return ids
}

func TestUnitLicenseOrdersLoadContinuesPastShortPage(t *testing.T) {
	pages := map[int]map[string]interface{}{
		1: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000001"),
				licenseOrdersUnitItem("202612300000002"),
			},
			"TotalRecordCount": 8,
		},
		2: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000003"),
				licenseOrdersUnitItem("202612300000004"),
				licenseOrdersUnitItem("202612300000005"),
			},
			"TotalRecordCount": 8,
		},
		3: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000006"),
				licenseOrdersUnitItem("202612300000007"),
				licenseOrdersUnitItem("202612300000008"),
			},
			"TotalRecordCount": 8,
		},
	}
	requestedPages := make([]int, 0, 3)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(3, 1))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(requestedPages) != 3 || requestedPages[0] != 1 || requestedPages[1] != 2 || requestedPages[2] != 3 {
		t.Fatalf("expected page requests 1, 2 and 3, got %v", requestedPages)
	}
	if ids := licenseOrdersUnitIds(t, model); len(ids) != 8 {
		t.Fatalf("expected 8 ids, got %v", ids)
	}
	if model.TotalRecordCount.ValueInt64() != 8 {
		t.Fatalf("expected total 8, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadDedupesRowsShiftedBetweenPages(t *testing.T) {
	pages := map[int]map[string]interface{}{
		1: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000001"),
				licenseOrdersUnitItem("202612300000002"),
			},
			"TotalRecordCount": 3,
		},
		2: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000002"),
				licenseOrdersUnitItem("202612300000003"),
			},
			"TotalRecordCount": 3,
		},
	}
	requestedPages := make([]int, 0, 4)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(2, 1))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	ids := licenseOrdersUnitIds(t, model)
	if len(ids) != 3 || ids[0] != "202612300000001" || ids[1] != "202612300000002" || ids[2] != "202612300000003" {
		t.Fatalf("expected distinct ids 1, 2 and 3, got %v", ids)
	}
	if model.TotalRecordCount.ValueInt64() != 3 {
		t.Fatalf("expected total 3, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadRejectsRowsMissingAfterRetries(t *testing.T) {
	pages := map[int]map[string]interface{}{
		1: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000001"),
				licenseOrdersUnitItem("202612300000002"),
			},
			"TotalRecordCount": 4,
		},
		2: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000004"),
			},
			"TotalRecordCount": 4,
		},
		3: {
			"Items":            []interface{}{},
			"TotalRecordCount": 4,
		},
	}
	requestedPages := make([]int, 0, 6)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	_, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(2, 1))
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected an incomplete result error for rows missing after retries, got %v", err)
	}
	if len(requestedPages) != 2*3 {
		t.Fatalf("expected two full sweeps of pages 1 to 3, got %v", requestedPages)
	}
}

func TestUnitLicenseOrdersLoadToleratesShrinkingTotal(t *testing.T) {
	pages := map[int]map[string]interface{}{
		1: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000001"),
				licenseOrdersUnitItem("202612300000002"),
			},
			"TotalRecordCount": 4,
		},
		2: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000003"),
			},
			"TotalRecordCount": 2,
		},
	}
	requestedPages := make([]int, 0, 4)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(2, 1))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	ids := licenseOrdersUnitIds(t, model)
	if len(ids) != 3 || ids[0] != "202612300000001" || ids[1] != "202612300000002" || ids[2] != "202612300000003" {
		t.Fatalf("expected ids 1, 2 and 3, got %v", ids)
	}
	if model.TotalRecordCount.ValueInt64() != 2 {
		t.Fatalf("expected the last reported total 2, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadRetriesDriftingSweep(t *testing.T) {
	var calls int32
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		call := atomic.AddInt32(&calls, 1)
		page, err := strconv.Atoi(r.Form.Get("PageNumber"))
		if err != nil {
			t.Errorf("parse page number %q: %v", r.Form.Get("PageNumber"), err)
		}
		switch call {
		case 1:
			// First sweep: the second page repeats a row of the first page.
			if page != 1 {
				t.Errorf("expected page 1, got %d", page)
			}
			licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
				"Items": []interface{}{
					licenseOrdersUnitItem("202612300000001"),
					licenseOrdersUnitItem("202612300000002"),
				},
				"TotalRecordCount": 3,
			})
		case 2:
			if page != 2 {
				t.Errorf("expected page 2, got %d", page)
			}
			licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
				"Items": []interface{}{
					licenseOrdersUnitItem("202612300000001"),
					licenseOrdersUnitItem("202612300000003"),
				},
				"TotalRecordCount": 3,
			})
		case 3:
			// Second sweep: a stable snapshot with total 2.
			if page != 1 {
				t.Errorf("expected page 1, got %d", page)
			}
			licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
				"Items": []interface{}{
					licenseOrdersUnitItem("202612300000001"),
					licenseOrdersUnitItem("202612300000002"),
				},
				"TotalRecordCount": 2,
			})
		default:
			t.Errorf("unexpected request %d for page %d", call, page)
			licenseOrderUnitReply(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "Unexpected"})
		}
	}))

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(2, 1))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("expected 3 requests (one drifting sweep plus one converged sweep), got %d", got)
	}
	ids := licenseOrdersUnitIds(t, model)
	if len(ids) != 2 || ids[0] != "202612300000001" || ids[1] != "202612300000002" {
		t.Fatalf("expected the converged ids 1 and 2, got %v", ids)
	}
	if model.TotalRecordCount.ValueInt64() != 2 {
		t.Fatalf("expected total 2, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadRejectsRepeatedPagesLeavingRowsMissing(t *testing.T) {
	var calls int32
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		atomic.AddInt32(&calls, 1)
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000001"),
				licenseOrdersUnitItem("202612300000002"),
			},
			"TotalRecordCount": 5,
		})
	}))

	_, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(2, 1))
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected an incomplete result error for repeated pages leaving rows missing, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got > int32(2*licenseOrdersMaxSweepAttempts) {
		t.Fatalf("expected the repeated pages to stop each sweep, got %d requests", got)
	}
}

func TestUnitLicenseOrdersLoadRejectsEmptyResultBeforeReportedTotal(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"Items":            []interface{}{},
			"TotalRecordCount": 2,
		})
	}))

	_, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(2, 1))
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected an incomplete result error, got %v", err)
	}
}

func TestUnitLicenseOrdersLoadContinuesAfterStartPageWhenServerPageIsShort(t *testing.T) {
	pages := map[int]map[string]interface{}{
		2: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000005"),
				licenseOrdersUnitItem("202612300000006"),
				licenseOrdersUnitItem("202612300000007"),
				licenseOrdersUnitItem("202612300000008"),
			},
			"TotalRecordCount": 14,
		},
		3: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000009"),
				licenseOrdersUnitItem("202612300000010"),
				licenseOrdersUnitItem("202612300000011"),
				licenseOrdersUnitItem("202612300000012"),
			},
			"TotalRecordCount": 14,
		},
		4: {
			"Items": []interface{}{
				licenseOrdersUnitItem("202612300000013"),
				licenseOrdersUnitItem("202612300000014"),
			},
			"TotalRecordCount": 14,
		},
	}
	requestedPages := make([]int, 0, 3)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(10, 2))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(requestedPages) != 3 || requestedPages[0] != 2 || requestedPages[1] != 3 || requestedPages[2] != 4 {
		t.Fatalf("expected page requests 2, 3 and 4, got %v", requestedPages)
	}
	ids := licenseOrdersUnitIds(t, model)
	if len(ids) != 10 || ids[0] != "202612300000005" || ids[9] != "202612300000014" {
		t.Fatalf("expected the 10 rows after page 1, got %v", ids)
	}
	if model.TotalRecordCount.ValueInt64() != 14 {
		t.Fatalf("expected total 14, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadContinuesAfterStartPageWhenServerCapsPageLength(t *testing.T) {
	row := func(position int) map[string]interface{} {
		return licenseOrdersUnitItem(fmt.Sprintf("2026123%08d", position))
	}
	pageTwo := make([]interface{}, 0, 50)
	for position := 51; position <= 100; position++ {
		pageTwo = append(pageTwo, row(position))
	}
	pageThree := make([]interface{}, 0, 20)
	for position := 101; position <= 120; position++ {
		pageThree = append(pageThree, row(position))
	}
	pages := map[int]map[string]interface{}{
		2: {"Items": pageTwo, "TotalRecordCount": 120},
		3: {"Items": pageThree, "TotalRecordCount": 120},
	}
	requestedPages := make([]int, 0, 2)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(100, 2))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(requestedPages) != 2 || requestedPages[0] != 2 || requestedPages[1] != 3 {
		t.Fatalf("expected page requests 2 and 3, got %v", requestedPages)
	}
	ids := licenseOrdersUnitIds(t, model)
	if len(ids) != 70 || ids[0] != "202612300000051" || ids[69] != "202612300000120" {
		t.Fatalf("expected the 70 rows after the first capped page, got %d rows", len(ids))
	}
	if model.TotalRecordCount.ValueInt64() != 120 {
		t.Fatalf("expected total 120, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadRejectsPageBoundTruncation(t *testing.T) {
	var calls int32
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		page, err := strconv.Atoi(r.Form.Get("PageNumber"))
		if err != nil {
			t.Errorf("parse page number %q: %v", r.Form.Get("PageNumber"), err)
		}
		atomic.AddInt32(&calls, 1)
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"Items":            []interface{}{licenseOrdersUnitItem(fmt.Sprintf("2026123%08d", page))},
			"TotalRecordCount": 1001,
		})
	}))

	_, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(1, 1))
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected an incomplete result error at the page bound, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != int32(licenseOrdersMaxPages) {
		t.Fatalf("expected %d page requests before stopping, got %d", licenseOrdersMaxPages, got)
	}
}

func TestUnitLicenseOrdersLoadAcceptsExactPageBoundCoverage(t *testing.T) {
	var calls int32
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		page, err := strconv.Atoi(r.Form.Get("PageNumber"))
		if err != nil {
			t.Errorf("parse page number %q: %v", r.Form.Get("PageNumber"), err)
		}
		atomic.AddInt32(&calls, 1)
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"Items":            []interface{}{licenseOrdersUnitItem(fmt.Sprintf("2026123%08d", page))},
			"TotalRecordCount": 1000,
		})
	}))

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(1, 1))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != int32(licenseOrdersMaxPages) {
		t.Fatalf("expected %d page requests, got %d", licenseOrdersMaxPages, got)
	}
	if ids := licenseOrdersUnitIds(t, model); len(ids) != 1000 {
		t.Fatalf("expected 1000 ids, got %d", len(ids))
	}
	if model.TotalRecordCount.ValueInt64() != 1000 {
		t.Fatalf("expected total 1000, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadRejectsMalformedResponse(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		want     string
	}{
		{
			name:     "missing items",
			response: map[string]interface{}{"TotalRecordCount": 0},
			want:     "did not return Items",
		},
		{
			name:     "items not an array",
			response: map[string]interface{}{"Items": "bad", "TotalRecordCount": 0},
			want:     "instead of an array",
		},
		{
			name:     "item not an object",
			response: map[string]interface{}{"Items": []interface{}{"bad"}, "TotalRecordCount": 1},
			want:     "instead of an object",
		},
		{
			name:     "missing total",
			response: map[string]interface{}{"Items": []interface{}{}},
			want:     "TotalRecordCount",
		},
		{
			name:     "fractional total",
			response: map[string]interface{}{"Items": []interface{}{}, "TotalRecordCount": 1.5},
			want:     "not a non-negative integer",
		},
		{
			name:     "negative total",
			response: map[string]interface{}{"Items": []interface{}{}, "TotalRecordCount": -1},
			want:     "not a non-negative integer",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			body := testCase.response
			client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				licenseOrderUnitReply(t, w, http.StatusOK, body)
			}))
			_, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(10, 1))
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("expected error containing %q, got %v", testCase.want, err)
			}
		})
	}
}

func TestUnitLicenseOrdersLoadStopsOnCanceledContext(t *testing.T) {
	var calls int32
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{"Items": []interface{}{}, "TotalRecordCount": 0})
	}))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := (&licenseOrdersDataSource{}).load(ctx, client, licenseOrdersUnitModel(10, 1))
	if err == nil || !strings.Contains(err.Error(), "stopped before page") {
		t.Fatalf("expected a canceled context error, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("expected no requests, got %d", got)
	}
}

func TestUnitLicenseOrdersTotalRecordCountBoundaries(t *testing.T) {
	maxInt64Float := float64(math.MaxInt64) // rounds up to 2^63
	belowMaxInt64 := math.Nextafter(maxInt64Float, 0)

	valid := []struct {
		name string
		raw  interface{}
		want int64
	}{
		{name: "float below 2^63", raw: belowMaxInt64, want: int64(belowMaxInt64)},
		{name: "zero float", raw: float64(0), want: 0},
		{name: "int", raw: 3, want: 3},
		{name: "int64", raw: int64(4), want: 4},
	}
	for _, testCase := range valid {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := licenseOrdersTotalRecordCount(map[string]interface{}{"TotalRecordCount": testCase.raw}, licenseOrdersAction)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != testCase.want {
				t.Fatalf("expected %d, got %d", testCase.want, got)
			}
		})
	}

	invalid := []struct {
		name string
		raw  interface{}
	}{
		{name: "2^63 float", raw: maxInt64Float},
		{name: "above 2^63", raw: maxInt64Float * 2},
		{name: "negative", raw: float64(-1)},
		{name: "fractional", raw: 1.5},
		{name: "NaN", raw: math.NaN()},
		{name: "positive infinity", raw: math.Inf(1)},
	}
	for _, testCase := range invalid {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := licenseOrdersTotalRecordCount(map[string]interface{}{"TotalRecordCount": testCase.raw}, licenseOrdersAction); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestUnitLicenseOrdersLoadRejectsMissingRowsAfterStartPageWithCappedPageLength(t *testing.T) {
	row := func(position int) map[string]interface{} {
		return licenseOrdersUnitItem(fmt.Sprintf("2026123%08d", position))
	}
	pageTwo := make([]interface{}, 0, 50)
	for position := 51; position <= 100; position++ {
		pageTwo = append(pageTwo, row(position))
	}
	pageThree := make([]interface{}, 0, 19)
	for position := 101; position <= 119; position++ {
		pageThree = append(pageThree, row(position))
	}
	pages := map[int]map[string]interface{}{
		2: {"Items": pageTwo, "TotalRecordCount": 120},
		3: {"Items": pageThree, "TotalRecordCount": 120},
		4: {"Items": []interface{}{}, "TotalRecordCount": 120},
	}
	requestedPages := make([]int, 0, 6)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	_, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(100, 2))
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected an incomplete result error for capped pages missing rows after the start page, got %v", err)
	}
}

func TestUnitLicenseOrdersLoadAcceptsShortFinalStartPage(t *testing.T) {
	items := make([]interface{}, 0, 15)
	for position := 31; position <= 45; position++ {
		items = append(items, licenseOrdersUnitItem(fmt.Sprintf("2026123%08d", position)))
	}
	pages := map[int]map[string]interface{}{
		2: {"Items": items, "TotalRecordCount": 45},
		3: {"Items": []interface{}{}, "TotalRecordCount": 45},
	}
	requestedPages := make([]int, 0, 2)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(30, 2))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(requestedPages) != 2 || requestedPages[0] != 2 || requestedPages[1] != 3 {
		t.Fatalf("expected page requests 2 and 3, got %v", requestedPages)
	}
	ids := licenseOrdersUnitIds(t, model)
	if len(ids) != 15 || ids[0] != "202612300000031" || ids[14] != "202612300000045" {
		t.Fatalf("expected the 15 rows of the final page, got %v", ids)
	}
	if model.TotalRecordCount.ValueInt64() != 45 {
		t.Fatalf("expected total 45, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadRejectsShortStartPageFollowedByAnomalousEmptyPage(t *testing.T) {
	// page_number=2, page_size=100 with a 50-row start page and an anomalous
	// empty next page. The requested-page-size expectation is 20 rows, so the
	// 50 collected rows do not prove completeness and must not be written to
	// state after the sweep retries.
	row := func(position int) map[string]interface{} {
		return licenseOrdersUnitItem(fmt.Sprintf("2026123%08d", position))
	}
	pageTwo := make([]interface{}, 0, 50)
	for position := 51; position <= 100; position++ {
		pageTwo = append(pageTwo, row(position))
	}
	pages := map[int]map[string]interface{}{
		2: {"Items": pageTwo, "TotalRecordCount": 120},
		3: {"Items": []interface{}{}, "TotalRecordCount": 120},
	}
	requestedPages := make([]int, 0, 4)
	client := licenseOrdersUnitPagesClient(t, pages, &requestedPages)

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(100, 2))
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected an incomplete result error for the unproven short start page, got %v", err)
	}
	if len(requestedPages) != 4 || requestedPages[0] != 2 || requestedPages[1] != 3 || requestedPages[2] != 2 || requestedPages[3] != 3 {
		t.Fatalf("expected page requests [2 3 2 3], got %v", requestedPages)
	}
	if !model.Ids.IsNull() || !model.Orders.IsNull() {
		t.Fatal("expected no partial ids or orders to be returned for an incomplete read")
	}
}

func TestUnitLicenseOrdersLoadRejectsPageNumberOutsideContractRange(t *testing.T) {
	for _, pageNumber := range []int64{0, -1, int64(math.MaxInt32) + 1, math.MaxInt64} {
		t.Run(fmt.Sprintf("page_number_%d", pageNumber), func(t *testing.T) {
			var calls int32
			client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{"Items": []interface{}{}, "TotalRecordCount": 0})
			}))

			model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(30, pageNumber))
			if err == nil || !strings.Contains(err.Error(), "page_number") {
				t.Fatalf("expected a local page_number contract error, got %v", err)
			}
			if got := atomic.LoadInt32(&calls); got != 0 {
				t.Fatalf("expected no request for an out-of-contract page number, got %d", got)
			}
			if !model.Ids.IsNull() || !model.Orders.IsNull() {
				t.Fatal("expected no state for a rejected page number")
			}
		})
	}
}

func TestUnitLicenseOrdersLoadRejectsPageSizeOutsideContractRange(t *testing.T) {
	var calls int32
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{"Items": []interface{}{}, "TotalRecordCount": 0})
	}))

	_, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(101, 1))
	if err == nil || !strings.Contains(err.Error(), "page_size") {
		t.Fatalf("expected a local page_size contract error, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("expected no request for an out-of-contract page size, got %d", got)
	}
}

func TestUnitLicenseOrdersLoadStartPageOffsetUsesWideArithmetic(t *testing.T) {
	// A contract-valid start page whose offset overflows a 32-bit int must still
	// produce a normal empty result instead of a wrapped offset that reports a
	// false incomplete error.
	var requestedPages []string
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		requestedPages = append(requestedPages, r.Form.Get("PageNumber"))
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{"Items": []interface{}{}, "TotalRecordCount": 0})
	}))

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(30, 100000000))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(requestedPages) != 1 || requestedPages[0] != "100000000" {
		t.Fatalf("expected exactly one request for page 100000000, got %v", requestedPages)
	}
	if len(model.Ids.Elements()) != 0 || len(model.Orders.Elements()) != 0 {
		t.Fatal("expected empty ids and orders for the out-of-range empty result")
	}
	if model.TotalRecordCount.ValueInt64() != 0 {
		t.Fatalf("expected total 0, got %d", model.TotalRecordCount.ValueInt64())
	}
}

func TestUnitLicenseOrdersLoadRejectsPageNumberOverflowDuringSweep(t *testing.T) {
	// A start page at the int32 boundary must not wrap the next page number: the
	// sweep stops with an incomplete error before sending an out-of-contract
	// request instead of writing a partial result.
	items := make([]interface{}, 0, 30)
	for position := 1; position <= 30; position++ {
		items = append(items, licenseOrdersUnitItem(fmt.Sprintf("2026123%08d", position)))
	}
	var requestedPages []string
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		requestedPages = append(requestedPages, r.Form.Get("PageNumber"))
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"Items":            items,
			"TotalRecordCount": int64(math.MaxInt32)*30 + 30,
		})
	}))

	model, err := (&licenseOrdersDataSource{}).load(context.Background(), client, licenseOrdersUnitModel(30, math.MaxInt32))
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected an incomplete result error at the int32 page boundary, got %v", err)
	}
	if len(requestedPages) != 1 || requestedPages[0] != "2147483647" {
		t.Fatalf("expected only the int32-max page request, got %v", requestedPages)
	}
	if !model.Ids.IsNull() || !model.Orders.IsNull() {
		t.Fatal("expected no partial state when the next page would leave the int32 contract")
	}
}
