package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitCustomCheckItemParseListPage(t *testing.T) {
	cases := []struct {
		name      string
		response  map[string]interface{}
		wantItems int
		wantTotal int
		wantSize  int
		wantErr   bool
	}{
		{
			name: "empty page with page info",
			response: map[string]interface{}{
				"CheckItems": []interface{}{},
				"PageInfo":   map[string]interface{}{"TotalCount": float64(0), "PageSize": float64(100), "Count": float64(0)},
			},
			wantItems: 0, wantTotal: 0, wantSize: 100,
		},
		{
			name: "json number page info and short page",
			response: map[string]interface{}{
				"CheckItems": []interface{}{map[string]interface{}{"CheckId": json.Number("1000000000001")}},
				"PageInfo":   map[string]interface{}{"TotalCount": json.Number("4"), "PageSize": json.Number("100")},
			},
			wantItems: 1, wantTotal: 4, wantSize: 100,
		},
		{
			name: "string page info and missing page size",
			response: map[string]interface{}{
				"CheckItems": []interface{}{map[string]interface{}{"CheckId": "1000000000002"}},
				"PageInfo":   map[string]interface{}{"TotalCount": "4"},
			},
			wantItems: 1, wantTotal: 4, wantSize: 0,
		},
		{
			name:     "missing CheckItems is rejected",
			response: map[string]interface{}{"PageInfo": map[string]interface{}{"TotalCount": float64(0)}},
			wantErr:  true,
		},
		{
			name:     "null CheckItems is rejected",
			response: map[string]interface{}{"CheckItems": nil, "PageInfo": map[string]interface{}{"TotalCount": float64(0)}},
			wantErr:  true,
		},
		{
			name: "non-array CheckItems is rejected",
			response: map[string]interface{}{
				"CheckItems": map[string]interface{}{"CheckId": "1"},
				"PageInfo":   map[string]interface{}{"TotalCount": float64(0)},
			},
			wantErr: true,
		},
		{
			name: "non-object CheckItems element is rejected",
			response: map[string]interface{}{
				"CheckItems": []interface{}{"not-an-object"},
				"PageInfo":   map[string]interface{}{"TotalCount": float64(1)},
			},
			wantErr: true,
		},
		{
			name:     "missing PageInfo is rejected",
			response: map[string]interface{}{"CheckItems": []interface{}{}},
			wantErr:  true,
		},
		{
			name: "negative TotalCount is rejected",
			response: map[string]interface{}{
				"CheckItems": []interface{}{},
				"PageInfo":   map[string]interface{}{"TotalCount": float64(-1)},
			},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, total, pageSize, err := customCheckItemParseListPage(tc.response)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got items=%d total=%d pageSize=%d", len(items), total, pageSize)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(items) != tc.wantItems || total != tc.wantTotal || pageSize != tc.wantSize {
				t.Fatalf("got items=%d total=%d pageSize=%d, want items=%d total=%d pageSize=%d",
					len(items), total, pageSize, tc.wantItems, tc.wantTotal, tc.wantSize)
			}
		})
	}
}

func TestUnitCustomCheckItemPageComplete(t *testing.T) {
	cases := []struct {
		name             string
		itemCount        int
		reportedPageSize int
		requestedSize    int
		wantComplete     bool
	}{
		{name: "full page continues", itemCount: 100, reportedPageSize: 100, requestedSize: 100, wantComplete: false},
		{name: "short page ends", itemCount: 99, reportedPageSize: 100, requestedSize: 100, wantComplete: true},
		{name: "empty page ends", itemCount: 0, reportedPageSize: 100, requestedSize: 100, wantComplete: true},
		{name: "missing reported size falls back to requested full page", itemCount: 100, reportedPageSize: 0, requestedSize: 100, wantComplete: false},
		{name: "missing reported size falls back to requested short page", itemCount: 99, reportedPageSize: 0, requestedSize: 100, wantComplete: true},
		{name: "smaller reported page size is honored", itemCount: 20, reportedPageSize: 20, requestedSize: 100, wantComplete: false},
		{name: "smaller reported page size short page ends", itemCount: 19, reportedPageSize: 20, requestedSize: 100, wantComplete: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := customCheckItemPageComplete(tc.itemCount, tc.reportedPageSize, tc.requestedSize); got != tc.wantComplete {
				t.Fatalf("customCheckItemPageComplete(%d, %d, %d) = %v, want %v", tc.itemCount, tc.reportedPageSize, tc.requestedSize, got, tc.wantComplete)
			}
		})
	}
}

func TestUnitCustomCheckItemInt64Value(t *testing.T) {
	cases := []struct {
		name   string
		value  interface{}
		want   int64
		wantOK bool
	}{
		{name: "json number", value: json.Number("1000000002225"), want: 1000000002225, wantOK: true},
		{name: "int64 large", value: int64(9223372036854775807), want: 9223372036854775807, wantOK: true},
		{name: "string number", value: "42", want: 42, wantOK: true},
		{name: "integral float", value: float64(1000000002225), want: 1000000002225, wantOK: true},
		{name: "float above exact range", value: float64(1<<53) + 2, wantOK: false},
		{name: "non integral float", value: float64(1.5), wantOK: false},
		{name: "nan float", value: math.NaN(), wantOK: false},
		{name: "empty string", value: "", wantOK: false},
		{name: "nil", value: nil, wantOK: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := customCheckItemInt64Value(tc.value)
			if ok != tc.wantOK || (ok && got != tc.want) {
				t.Fatalf("customCheckItemInt64Value(%v) = (%d, %v), want (%d, %v)", tc.value, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestUnitCustomCheckItemUpdatePolicyRetriesContractCode(t *testing.T) {
	retryable := &tea.SDKError{
		StatusCode: tea.Int(400),
		Code:       tea.String("CspmUpdateCheckCustomItemError"),
		Message:    tea.String("Failed to update custom check."),
	}
	if got := helper.ClassifyRetryError(retryable, customCheckItemUpdatePolicy.ExtraRetryable); got != helper.RetryClassCustom {
		t.Fatalf("CspmUpdateCheckCustomItemError classified as %s, want custom", got)
	}
	policy := customCheckItemUpdatePolicy
	policy.InitialBackoff = 5 * time.Millisecond
	policy.BackoffStep = 5 * time.Millisecond
	policy.MaxBackoff = 5 * time.Millisecond
	attempts := 0
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	_, err := helper.RetryWithPolicy(ctx, 0, policy, func() (struct{}, error) {
		attempts++
		return struct{}{}, retryable
	})
	if attempts < 2 {
		t.Fatalf("CspmUpdateCheckCustomItemError was attempted %d times within the budget, want at least 2", attempts)
	}
	if err == nil {
		t.Fatalf("expected the retry loop to fail once the update budget is exhausted")
	}

	terminalCases := []struct {
		name string
		err  *tea.SDKError
	}{
		{
			name: "status error",
			err: &tea.SDKError{
				StatusCode: tea.Int(400),
				Code:       tea.String("CspmUpdateCheckCustomItemStatusError"),
				Message:    tea.String("Update custom check item status exception."),
			},
		},
		{
			name: "parameter error",
			err: &tea.SDKError{
				StatusCode: tea.Int(400),
				Code:       tea.String("ParamIllegal.CheckRule"),
				Message:    tea.String("The parameter CheckRule is invalid, please fill it in again."),
			},
		},
	}
	for _, tc := range terminalCases {
		t.Run(tc.name, func(t *testing.T) {
			terminalAttempts := 0
			ctx2, cancel2 := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel2()
			_, err := helper.RetryWithPolicy(ctx2, 0, policy, func() (struct{}, error) {
				terminalAttempts++
				return struct{}{}, tc.err
			})
			if terminalAttempts != 1 {
				t.Fatalf("terminal update 400 was attempted %d times, want 1", terminalAttempts)
			}
			if err != tc.err {
				t.Fatalf("error = %v, want the original terminal error", err)
			}
		})
	}
}

func TestUnitCustomCheckItemCreatePolicyHasNoBlindReplay(t *testing.T) {
	transient := &tea.SDKError{
		StatusCode: tea.Int(500),
		Code:       tea.String("RdCheckInnerError"),
		Message:    tea.String("Resource directory account service internal error."),
	}
	if got := helper.ClassifyRetryError(transient, customCheckItemCreatePolicy.ExtraRetryable); got == helper.RetryClassCustom {
		t.Fatalf("RdCheckInnerError must not be classified as a custom replayable class")
	}
	policy := customCheckItemCreatePolicy
	policy.InitialBackoff = 5 * time.Millisecond
	policy.BackoffStep = 5 * time.Millisecond
	policy.MaxBackoff = 5 * time.Millisecond
	attempts := 0
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	_, err := helper.RetryWithPolicy(ctx, 0, policy, func() (struct{}, error) {
		attempts++
		return struct{}{}, transient
	})
	if attempts != 1 {
		t.Fatalf("non-idempotent create was replayed %d times for RdCheckInnerError, want 1", attempts)
	}
	if err != transient {
		t.Fatalf("error = %v, want the original RdCheckInnerError", err)
	}
	if !customCheckItemWriteOutcomeUnknown(err) {
		t.Fatalf("RdCheckInnerError create failure must be reported as an unknown outcome")
	}

	generic500 := &tea.SDKError{
		StatusCode: tea.Int(500),
		Code:       tea.String("InternalError"),
		Message:    tea.String("internal error"),
	}
	genericAttempts := 0
	ctx2, cancel2 := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel2()
	_, genericErr := helper.RetryWithPolicy(ctx2, 0, policy, func() (struct{}, error) {
		genericAttempts++
		return struct{}{}, generic500
	})
	if genericAttempts != 1 {
		t.Fatalf("generic 500 create was attempted %d times, want 1", genericAttempts)
	}
	if !customCheckItemWriteOutcomeUnknown(genericErr) {
		t.Fatalf("generic 500 create failure must be reported as an unknown outcome")
	}

	rejected := &tea.SDKError{
		StatusCode: tea.Int(400),
		Code:       tea.String("ParamIllegal.CheckRule"),
		Message:    tea.String("The parameter CheckRule is invalid, please fill it in again."),
	}
	rejectedAttempts := 0
	ctx3, cancel3 := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel3()
	_, rejectedErr := helper.RetryWithPolicy(ctx3, 0, policy, func() (struct{}, error) {
		rejectedAttempts++
		return struct{}{}, rejected
	})
	if rejectedAttempts != 1 || rejectedErr != rejected {
		t.Fatalf("explicit rejection was attempted %d times with error %v, want one attempt with the original error", rejectedAttempts, rejectedErr)
	}
	if customCheckItemWriteOutcomeUnknown(rejectedErr) {
		t.Fatalf("explicit 400 rejection must not be reported as an unknown outcome")
	}
}

func newCustomCheckItemWireClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build dummy credential: %s", err)
	}
	config := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: new(sync.Map), SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	config.Endpoints.Store("sas", endpoint)
	aliyunClient, err := client.NewClient(config)
	if err != nil {
		t.Fatalf("build client: %s", err)
	}
	return aliyunClient
}

func newCustomCheckItemWireService(t *testing.T, handler http.HandlerFunc) (*Service, func()) {
	t.Helper()
	server := httptest.NewServer(handler)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	return &Service{client: newCustomCheckItemWireClient(t, endpoint)}, server.Close
}

func customCheckItemWireWritePage(w http.ResponseWriter, page, total, pageSize int, items []map[string]interface{}) {
	list := make([]interface{}, len(items))
	for index, item := range items {
		list[index] = item
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"RequestId":  "test-request-id",
		"CheckItems": list,
		"PageInfo": map[string]interface{}{
			"CurrentPage": page,
			"PageSize":    pageSize,
			"TotalCount":  total,
			"Count":       len(items),
		},
	})
}

func customCheckItemWireItems(start, count int64) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, count)
	for offset := int64(0); offset < count; offset++ {
		items = append(items, map[string]interface{}{"CheckId": start + offset, "CheckShowName": "other"})
	}
	return items
}

func TestUnitCustomCheckItemDescribePagination(t *testing.T) {
	t.Run("later page hit keeps filter and matches numeric id", func(t *testing.T) {
		pages := make([]string, 0, 2)
		checkIds := make([]string, 0, 2)
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if action := r.Form.Get("Action"); action != "ListCheckItems" {
				t.Errorf("Action = %q, want ListCheckItems", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			pages = append(pages, r.Form.Get("CurrentPage"))
			checkIds = append(checkIds, r.Form.Get("CheckId"))
			if size := r.Form.Get("PageSize"); size != "100" {
				t.Errorf("PageSize = %q, want 100", size)
			}
			switch r.Form.Get("CurrentPage") {
			case "1":
				customCheckItemWireWritePage(w, 1, 201, 100, customCheckItemWireItems(1000000001000, 100))
			case "2":
				customCheckItemWireWritePage(w, 2, 201, 100, []map[string]interface{}{
					{"CheckId": json.Number("1000000000002"), "CheckShowName": "target"},
				})
			default:
				t.Errorf("unexpected CurrentPage %q", r.Form.Get("CurrentPage"))
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		defer closeServer()

		object, err := service.DescribeCustomCheckItem(context.Background(), "1000000000002")
		if err != nil {
			t.Fatalf("DescribeCustomCheckItem returned an error: %s", err)
		}
		if object == nil || object["CheckShowName"] != "target" {
			t.Fatalf("DescribeCustomCheckItem = %v, want the page-2 target", object)
		}
		if !reflect.DeepEqual(pages, []string{"1", "2"}) {
			t.Fatalf("requested pages = %v, want [1 2]", pages)
		}
		for _, checkId := range checkIds {
			if checkId != "1000000000002" {
				t.Fatalf("CheckId filter = %q on every page, want 1000000000002", checkId)
			}
		}
	})

	t.Run("traverse miss returns nil after a short page", func(t *testing.T) {
		pages := make([]string, 0, 3)
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			pages = append(pages, r.Form.Get("CurrentPage"))
			if checkId := r.Form.Get("CheckId"); checkId != "1000000000003" {
				t.Errorf("CheckId filter = %q, want 1000000000003", checkId)
			}
			switch r.Form.Get("CurrentPage") {
			case "1":
				customCheckItemWireWritePage(w, 1, 205, 100, customCheckItemWireItems(2000000000000, 100))
			case "2":
				customCheckItemWireWritePage(w, 2, 205, 100, customCheckItemWireItems(2000000000100, 100))
			case "3":
				customCheckItemWireWritePage(w, 3, 205, 100, customCheckItemWireItems(2000000000200, 5))
			default:
				t.Errorf("unexpected CurrentPage %q", r.Form.Get("CurrentPage"))
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		defer closeServer()

		object, err := service.DescribeCustomCheckItem(context.Background(), "1000000000003")
		if err != nil {
			t.Fatalf("DescribeCustomCheckItem returned an error: %s", err)
		}
		if object != nil {
			t.Fatalf("DescribeCustomCheckItem = %v, want nil after traversing all pages", object)
		}
		if !reflect.DeepEqual(pages, []string{"1", "2", "3"}) {
			t.Fatalf("requested pages = %v, want [1 2 3]", pages)
		}
	})

	t.Run("page limit returns error instead of not found", func(t *testing.T) {
		requests := 0
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			requests++
			page, err := strconv.Atoi(r.Form.Get("CurrentPage"))
			if err != nil {
				t.Errorf("CurrentPage %q is not an integer", r.Form.Get("CurrentPage"))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			customCheckItemWireWritePage(w, page, 100*1000+1, 100, customCheckItemWireItems(3000000000000+int64(page)*1000, 100))
		})
		defer closeServer()

		object, err := service.DescribeCustomCheckItem(context.Background(), "1000000000004")
		if err == nil {
			t.Fatalf("DescribeCustomCheckItem returned object=%v without error, want a page-limit error", object)
		}
		if object != nil {
			t.Fatalf("DescribeCustomCheckItem returned object=%v together with page-limit error", object)
		}
		if !strings.Contains(err.Error(), "exceeded 1000 pages") {
			t.Fatalf("error = %v, want the page-limit error", err)
		}
		if requests != customCheckItemListMaxPages {
			t.Fatalf("requests = %d, want %d", requests, customCheckItemListMaxPages)
		}
	})
}

func TestUnitCustomCheckItemListPagination(t *testing.T) {
	t.Run("multi page results accumulate with filters kept", func(t *testing.T) {
		pages := make([]string, 0, 2)
		requestCheckNames := make([]string, 0, 2)
		requestStatuses := make([]string, 0, 2)
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if action := r.Form.Get("Action"); action != "ListCheckItems" {
				t.Errorf("Action = %q, want ListCheckItems", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			pages = append(pages, r.Form.Get("CurrentPage"))
			requestCheckNames = append(requestCheckNames, r.Form.Get("CheckShowName"))
			statuses := make([]string, 0, 1)
			for key, values := range r.Form {
				if strings.HasPrefix(key, "Statuses") {
					statuses = append(statuses, values...)
				}
			}
			requestStatuses = append(requestStatuses, strings.Join(statuses, ","))
			if size := r.Form.Get("PageSize"); size != "100" {
				t.Errorf("PageSize = %q, want 100 even when the caller requested another size", size)
			}
			switch r.Form.Get("CurrentPage") {
			case "1":
				customCheckItemWireWritePage(w, 1, 500, 100, customCheckItemWireItems(1, 100))
			case "2":
				customCheckItemWireWritePage(w, 2, 500, 100, customCheckItemWireItems(101, 2))
			default:
				t.Errorf("unexpected CurrentPage %q", r.Form.Get("CurrentPage"))
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		defer closeServer()

		request := map[string]interface{}{
			"CheckShowName": "tfaccprefix",
			"Statuses":      []string{"RELEASE"},
			"PageSize":      7,
		}
		items, total, err := service.ListCustomCheckItems(context.Background(), request)
		if err != nil {
			t.Fatalf("ListCustomCheckItems returned an error: %s", err)
		}
		if len(items) != 102 || total != 102 {
			t.Fatalf("items = %d, total = %d, want 102 and 102", len(items), total)
		}
		if first, _ := customCheckItemInt64Value(items[0]["CheckId"]); first != 1 {
			t.Fatalf("first CheckId = %d, want 1", first)
		}
		if last, _ := customCheckItemInt64Value(items[101]["CheckId"]); last != 102 {
			t.Fatalf("last CheckId = %d, want 102", last)
		}
		if !reflect.DeepEqual(pages, []string{"1", "2"}) {
			t.Fatalf("requested pages = %v, want [1 2]", pages)
		}
		if !reflect.DeepEqual(requestCheckNames, []string{"tfaccprefix", "tfaccprefix"}) {
			t.Fatalf("CheckShowName filters = %v, want the original filter on every page", requestCheckNames)
		}
		if !reflect.DeepEqual(requestStatuses, []string{"RELEASE", "RELEASE"}) {
			t.Fatalf("Statuses filters = %v, want the original filter on every page", requestStatuses)
		}
	})

	t.Run("empty first page ends the walk", func(t *testing.T) {
		calls := 0
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			calls++
			customCheckItemWireWritePage(w, 1, 0, 100, nil)
		})
		defer closeServer()

		items, total, err := service.ListCustomCheckItems(context.Background(), map[string]interface{}{})
		if err != nil || calls != 1 || len(items) != 0 || total != 0 {
			t.Fatalf("items = %v, total = %d, calls = %d, err = %v; want an empty single-page result", items, total, calls, err)
		}
	})
}

func TestUnitCustomCheckItemIDsBatchSharesReadBudget(t *testing.T) {
	t.Run("every requested id shares one read deadline and keeps filters", func(t *testing.T) {
		deadlines := make([]time.Time, 0, 2)
		requested := make([]int64, 0, 2)
		all, total, err := customCheckItemListForIDs(
			context.Background(),
			map[string]interface{}{"CheckShowName": "tfaccprefix"},
			[]int64{1000000000001, 1000000000002},
			func(ctx context.Context, request map[string]interface{}) ([]map[string]interface{}, int, error) {
				deadline, ok := ctx.Deadline()
				if !ok {
					t.Fatal("batched id query has no read deadline")
				}
				deadlines = append(deadlines, deadline)
				checkId, _ := request["CheckId"].(int64)
				requested = append(requested, checkId)
				if request["CheckShowName"] != "tfaccprefix" {
					t.Fatalf("CheckShowName = %v, want the original filter", request["CheckShowName"])
				}
				return []map[string]interface{}{{"CheckId": json.Number(strconv.FormatInt(checkId, 10))}}, 1, nil
			},
		)
		if err != nil {
			t.Fatalf("customCheckItemListForIDs returned an error: %s", err)
		}
		if len(all) != 2 || total != 2 {
			t.Fatalf("items = %d, total = %d, want 2 and 2", len(all), total)
		}
		if !reflect.DeepEqual(requested, []int64{1000000000001, 1000000000002}) {
			t.Fatalf("requested CheckIds = %v, want both ids in order", requested)
		}
		if len(deadlines) != 2 || !deadlines[0].Equal(deadlines[1]) {
			t.Fatalf("batch deadlines = %v, want one shared absolute deadline", deadlines)
		}
		if remaining := time.Until(deadlines[0]); remaining <= 0 || remaining > customCheckItemReadBudget {
			t.Fatalf("remaining budget = %v, want a positive share of %v", remaining, customCheckItemReadBudget)
		}
	})

	t.Run("caller deadline is preserved across the batch", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		wantDeadline, _ := ctx.Deadline()
		calls := 0
		_, _, err := customCheckItemListForIDs(ctx, map[string]interface{}{}, []int64{1, 2},
			func(listCtx context.Context, request map[string]interface{}) ([]map[string]interface{}, int, error) {
				calls++
				got, ok := listCtx.Deadline()
				if !ok || !got.Equal(wantDeadline) {
					t.Fatalf("batch deadline = %v, %v; want caller deadline %v", got, ok, wantDeadline)
				}
				return []map[string]interface{}{{"CheckId": json.Number(strconv.FormatInt(request["CheckId"].(int64), 10))}}, 1, nil
			})
		if err != nil || calls != 2 {
			t.Fatalf("calls = %d, err = %v; want both ids under the caller deadline", calls, err)
		}
	})

	t.Run("cancellation propagates across the batch", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		calls := 0
		_, _, err := customCheckItemListForIDs(ctx, map[string]interface{}{}, []int64{1, 2},
			func(listCtx context.Context, request map[string]interface{}) ([]map[string]interface{}, int, error) {
				calls++
				cancel()
				return []map[string]interface{}{{"CheckId": json.Number("1")}}, 1, nil
			})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want the batch to stop after cancellation", calls)
		}
	})
}

const customCheckItemUnitRule = `{"MatchProperty":{"Operator":"AND","MatchProperties":[]}}`

func customCheckItemWireItemFromRequest(request map[string]interface{}, checkId int64) map[string]interface{} {
	item := map[string]interface{}{"CheckId": checkId}
	for _, key := range []string{"Vendor", "InstanceType", "InstanceSubType", "CheckShowName", "RiskLevel", "Status", "CheckRule", "Remark"} {
		if value, ok := request[key].(string); ok && value != "" {
			item[key] = value
		}
	}
	if ids, ok := request["SectionIds"].([]int64); ok {
		policies := make([]interface{}, len(ids))
		for index, id := range ids {
			policies[index] = map[string]interface{}{"SectionId": id}
		}
		item["CheckPolicies"] = policies
	}
	return item
}

func customCheckItemWireError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"Code": code, "Message": message, "RequestId": "test-request-id",
	})
}

func customCheckItemCreateTransientRequest() map[string]interface{} {
	return map[string]interface{}{
		"SectionIds": []int64{740}, "Vendor": "ALIYUN", "InstanceType": "ECS", "InstanceSubType": "DISK",
		"CheckShowName": "tfacc-create-transient", "RiskLevel": "HIGH", "Status": "RELEASE", "CheckRule": customCheckItemUnitRule,
	}
}

func TestUnitCustomCheckItemCreateTransient500DoesNotAdoptConcurrentObject(t *testing.T) {
	request := customCheckItemCreateTransientRequest()
	concurrent := customCheckItemWireItemFromRequest(request, 1000000009999)
	createCalls, listCalls := 0, 0
	service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "ListCheckItems":
			listCalls++
			customCheckItemWireWritePage(w, 1, 1, 100, []map[string]interface{}{concurrent})
		case "CreateCheckItem":
			createCalls++
			customCheckItemWireError(w, http.StatusInternalServerError, "RdCheckInnerError", "Resource directory account service internal error.")
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	defer closeServer()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	id, err := service.CreateCustomCheckItem(ctx, request)
	if id != "" {
		t.Fatalf("id = %q, want no adopted CheckId: a concurrent matching object cannot be proven to belong to this request", id)
	}
	if !errors.Is(err, errCustomCheckItemCreateOutcomeUnknown) {
		t.Fatalf("error = %v, want the unknown-outcome sentinel", err)
	}
	if createCalls != 1 {
		t.Fatalf("CreateCheckItem called %d times, want 1 without replaying a possibly executed create", createCalls)
	}
	if listCalls != 0 {
		t.Fatalf("ListCheckItems called %d times, want no readback attribution after a transient 500", listCalls)
	}
	if !customCheckItemWriteOutcomeUnknown(err) {
		t.Fatalf("transient 500 with a concurrent matching object must stay an unknown outcome")
	}
}

func TestUnitCustomCheckItemCreateTransientOutcomeClassification(t *testing.T) {
	t.Run("transient 500 returns unknown-outcome without replay or readback", func(t *testing.T) {
		request := customCheckItemCreateTransientRequest()
		createCalls, listCalls := 0, 0
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			switch r.Form.Get("Action") {
			case "ListCheckItems":
				listCalls++
				customCheckItemWireWritePage(w, 1, 0, 100, nil)
			case "CreateCheckItem":
				createCalls++
				customCheckItemWireError(w, http.StatusInternalServerError, "RdCheckInnerError", "Resource directory account service internal error.")
			default:
				t.Errorf("unexpected Action %q", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		defer closeServer()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		id, err := service.CreateCustomCheckItem(ctx, request)
		if id != "" {
			t.Fatalf("id = %q, want an empty id on an unknown create outcome", id)
		}
		if !errors.Is(err, errCustomCheckItemCreateOutcomeUnknown) {
			t.Fatalf("error = %v, want the unknown-outcome sentinel", err)
		}
		if createCalls != 1 {
			t.Fatalf("CreateCheckItem called %d times, want 1 without replaying a possibly executed create", createCalls)
		}
		if listCalls != 0 {
			t.Fatalf("ListCheckItems called %d times, want no readback attribution after a transient 500", listCalls)
		}
	})

	t.Run("generic 500 stays unknown-outcome and does not replay", func(t *testing.T) {
		request := customCheckItemCreateTransientRequest()
		createCalls := 0
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if action := r.Form.Get("Action"); action != "CreateCheckItem" {
				t.Errorf("unexpected Action %q", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			createCalls++
			customCheckItemWireError(w, http.StatusInternalServerError, "InternalError", "internal error")
		})
		defer closeServer()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := service.CreateCustomCheckItem(ctx, request)
		if err == nil {
			t.Fatalf("expected the generic 500 create error")
		}
		if createCalls != 1 {
			t.Fatalf("CreateCheckItem called %d times, want 1 for a generic 500", createCalls)
		}
		if !customCheckItemWriteOutcomeUnknown(err) {
			t.Fatalf("generic 500 create failure must be classified as an unknown outcome")
		}
	})

	t.Run("explicit 400 rejection fails fast", func(t *testing.T) {
		request := customCheckItemCreateTransientRequest()
		createCalls, listCalls := 0, 0
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			switch r.Form.Get("Action") {
			case "ListCheckItems":
				listCalls++
				customCheckItemWireWritePage(w, 1, 0, 100, nil)
			case "CreateCheckItem":
				createCalls++
				customCheckItemWireError(w, http.StatusBadRequest, "ParamIllegal.CheckRule", "The parameter CheckRule is invalid, please fill it in again.")
			default:
				t.Errorf("unexpected Action %q", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		defer closeServer()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := service.CreateCustomCheckItem(ctx, request)
		if err == nil {
			t.Fatalf("expected the explicit 400 rejection")
		}
		if createCalls != 1 {
			t.Fatalf("CreateCheckItem called %d times, want 1 for an explicit rejection", createCalls)
		}
		if listCalls != 0 {
			t.Fatalf("ListCheckItems called %d times, want no readback for an explicit rejection", listCalls)
		}
		if customCheckItemWriteOutcomeUnknown(err) {
			t.Fatalf("explicit 400 rejection must not be classified as an unknown outcome")
		}
	})

	t.Run("success returns Data.CheckId", func(t *testing.T) {
		request := customCheckItemCreateTransientRequest()
		createCalls := 0
		service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %s", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if action := r.Form.Get("Action"); action != "CreateCheckItem" {
				t.Errorf("unexpected Action %q", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			createCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "test-request-id",
				"Data":      map[string]interface{}{"CheckId": 1000000003010},
			})
		})
		defer closeServer()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		id, err := service.CreateCustomCheckItem(ctx, request)
		if err != nil {
			t.Fatalf("CreateCustomCheckItem returned an error: %s", err)
		}
		if id != "1000000003010" {
			t.Fatalf("id = %q, want 1000000003010", id)
		}
		if createCalls != 1 {
			t.Fatalf("CreateCheckItem called %d times, want 1 for a successful create", createCalls)
		}
	})
}

func TestUnitCustomCheckItemWriteOutcomeUnknownSentinelWins(t *testing.T) {
	wrapped := fmt.Errorf("%w: %w", errCustomCheckItemCreateOutcomeUnknown, client.ErrRpcRequestNotSent)
	if !customCheckItemWriteOutcomeUnknown(wrapped) {
		t.Fatalf("unknown-outcome sentinel must win over an inner not-sent marker")
	}
	rejected := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("ParamIllegal.CheckRule"), Message: tea.String("invalid")}
	if customCheckItemWriteOutcomeUnknown(rejected) {
		t.Fatalf("explicit 400 rejection must stay a known non-create")
	}
	if customCheckItemWriteOutcomeUnknown(fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.Canceled)) {
		t.Fatalf("pre-send cancellation remains a known not-sent result")
	}
}

func TestUnitCustomCheckItemMatchID(t *testing.T) {
	cases := []struct {
		name      string
		requested int64
		candidate interface{}
		want      bool
	}{
		{name: "canonical string", requested: 1000000001778, candidate: "1000000001778", want: true},
		{name: "json number", requested: 1000000001778, candidate: json.Number("1000000001778"), want: true},
		{name: "integral float", requested: 1000000001778, candidate: float64(1000000001778), want: true},
		{name: "different id", requested: 1000000001778, candidate: "1000000001779", want: false},
		{name: "invalid candidate", requested: 1000000001778, candidate: "not-a-number", want: false},
		{name: "nil candidate", requested: 1000000001778, candidate: nil, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := customCheckItemMatchID(tc.requested, tc.candidate); got != tc.want {
				t.Fatalf("customCheckItemMatchID(%d, %v) = %v, want %v", tc.requested, tc.candidate, got, tc.want)
			}
		})
	}
}

func TestUnitCustomCheckItemResourceDirectoryAccountIDWire(t *testing.T) {
	const accountID = "1276085894171234"
	for _, tc := range []struct {
		name    string
		account types.String
	}{
		{name: "configured", account: types.StringValue(accountID)},
		{name: "omitted", account: types.StringNull()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sent := map[string][]string{}
			service, closeServer := newCustomCheckItemWireService(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse form: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				action := r.Form.Get("Action")
				if values, ok := r.Form["ResourceDirectoryAccountId"]; ok {
					sent[action] = values
				}
				w.Header().Set("Content-Type", "application/json")
				switch action {
				case "CreateCheckItem", "UpdateCheckItem":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"RequestId": "test-request-id",
						"Data":      map[string]interface{}{"CheckId": json.Number("1000000002284")},
					})
				case "ListCheckItems":
					customCheckItemWireWritePage(w, 1, 1, 100, []map[string]interface{}{
						{"CheckId": json.Number("1000000002284"), "CheckShowName": "tfacc"},
					})
				case "DeleteCheckItem":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
				default:
					t.Errorf("unexpected Action %q", action)
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			defer closeServer()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			plan := customCheckItemUnitModel()
			plan.ResourceDirectoryAccountId = tc.account
			createRequest, createDiags := customCheckItemCreateRequest(ctx, plan)
			if createDiags.HasError() {
				t.Fatalf("create request diagnostics: %v", createDiags)
			}
			id, err := service.CreateCustomCheckItem(ctx, createRequest)
			if err != nil || id != "1000000002284" {
				t.Fatalf("CreateCustomCheckItem = (%q, %v), want (1000000002284, nil)", id, err)
			}
			updateRequest, updateDiags := customCheckItemUpdateRequest(ctx, plan, plan, 1000000002284)
			if updateDiags.HasError() {
				t.Fatalf("update request diagnostics: %v", updateDiags)
			}
			if err := service.UpdateCustomCheckItem(ctx, updateRequest); err != nil {
				t.Fatalf("UpdateCustomCheckItem: %v", err)
			}
			scope, scopeDiags := customCheckItemAccountScope(plan)
			if scopeDiags.HasError() {
				t.Fatalf("account scope diagnostics: %v", scopeDiags)
			}
			object, err := service.DescribeCustomCheckItem(ctx, "1000000002284", scope...)
			if err != nil || object == nil {
				t.Fatalf("DescribeCustomCheckItem = (%v, %v), want the listed object", object, err)
			}
			if err := service.DeleteCustomCheckItem(ctx, "1000000002284", scope...); err != nil {
				t.Fatalf("DeleteCustomCheckItem: %v", err)
			}

			for _, action := range []string{"CreateCheckItem", "UpdateCheckItem", "ListCheckItems", "DeleteCheckItem"} {
				values, present := sent[action]
				if tc.account.IsNull() {
					if present {
						t.Fatalf("%s sent ResourceDirectoryAccountId=%v when omitted", action, values)
					}
					continue
				}
				if !present || len(values) != 1 || values[0] != accountID {
					t.Fatalf("%s ResourceDirectoryAccountId = %v (present=%v), want [%s]", action, values, present, accountID)
				}
			}
		})
	}
}
