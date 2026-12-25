package polardb

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"math"
	"net/http"
	"sync/atomic"
	"testing"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func licenseOrderUnitReply(t *testing.T, w http.ResponseWriter, status int, body interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("write response: %v", err)
	}
}

func TestUnitLicenseOrderDescribeDetailsNotFoundIsProviderNotFound(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeLicenseOrderDetails" {
			t.Errorf("unexpected action %q", action)
		}
		licenseOrderUnitReply(t, w, http.StatusNotFound, map[string]interface{}{
			"Code":      licenseOrderNotFoundCode,
			"Message":   "The specified license order id is not valid.",
			"RequestId": "test-request-id",
		})
	}))

	_, err := licenseOrderDescribeDetails(context.Background(), client, "202611000000000999")
	if err == nil {
		t.Fatal("expected a not-found error")
	}
	if !errs.IsProviderNotFound(err) {
		t.Fatalf("expected a provider not-found error, got %v", err)
	}
}

func TestUnitLicenseOrderDescribeDetailsPropagatesOtherErrors(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		licenseOrderUnitReply(t, w, http.StatusForbidden, map[string]interface{}{
			"Code":      "Forbidden.RAM",
			"Message":   "denied",
			"RequestId": "test-request-id",
		})
	}))

	_, err := licenseOrderDescribeDetails(context.Background(), client, "202612268644582")
	if err == nil {
		t.Fatal("expected an error")
	}
	if errs.IsProviderNotFound(err) {
		t.Fatalf("a permission error must not be classified as not-found: %v", err)
	}
}

func TestUnitLicenseOrderReadStatePrefersDetailsVirtualOrderId(t *testing.T) {
	calls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		calls++
		if action := r.Form.Get("Action"); action != "DescribeLicenseOrderDetails" {
			t.Errorf("unexpected action %q", action)
		}
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"AliyunOrderId":  "202612268644582",
			"Engine":         "MySQL",
			"VirtualOrderId": "virtual-1",
			"IsVirtualOrder": true,
		})
	}))

	model, err := licenseOrderReadState(context.Background(), client, "202612268644582")
	if err != nil {
		t.Fatalf("read state: %v", err)
	}
	if got := model.VirtualOrderId.ValueString(); got != "virtual-1" {
		t.Fatalf("expected virtual-1, got %q", got)
	}
	if calls != 1 {
		t.Fatalf("expected only the details call, got %d calls", calls)
	}
}

func TestUnitLicenseOrderReadStateFallsBackToOrderList(t *testing.T) {
	calls := make([]string, 0, 2)
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		action := r.Form.Get("Action")
		calls = append(calls, action)
		switch action {
		case "DescribeLicenseOrderDetails":
			// The live service currently omits VirtualOrderId from this
			// response, so the read falls back to the order list.
			licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
				"AliyunOrderId":  "202612268644582",
				"Engine":         "MySQL",
				"IsVirtualOrder": true,
			})
		case "DescribeLicenseOrders":
			licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
				"Items": []interface{}{
					map[string]interface{}{
						"AliyunOrderId":        "202612268644582",
						"VirtualAliyunOrderId": "202612268644582",
					},
				},
				"TotalRecordCount": 1,
			})
		default:
			t.Errorf("unexpected action %q", action)
			licenseOrderUnitReply(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "Unexpected"})
		}
	}))

	model, err := licenseOrderReadState(context.Background(), client, "202612268644582")
	if err != nil {
		t.Fatalf("read state: %v", err)
	}
	if got := model.VirtualOrderId.ValueString(); got != "202612268644582" {
		t.Fatalf("expected the list fallback id, got %q", got)
	}
	if len(calls) != 2 || calls[0] != "DescribeLicenseOrderDetails" || calls[1] != "DescribeLicenseOrders" {
		t.Fatalf("unexpected calls %v", calls)
	}
}

func TestUnitLicenseOrderVirtualOrderIdNotFoundLeavesNull(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		licenseOrderUnitReply(t, w, http.StatusNotFound, map[string]interface{}{
			"Code":      licenseOrderNotFoundCode,
			"Message":   "The specified license order id is not valid.",
			"RequestId": "test-request-id",
		})
	}))

	value, err := licenseOrderVirtualOrderId(context.Background(), client, "202612268644582")
	if err != nil {
		t.Fatalf("expected a not-found list entry to leave the value null, got %v", err)
	}
	if !value.IsNull() {
		t.Fatalf("expected null, got %q", value.ValueString())
	}
}

func TestUnitLicenseOrderVirtualOrderIdNoMatchLeavesNull(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"Items": []interface{}{
				map[string]interface{}{
					"AliyunOrderId":        "202612268644583",
					"VirtualAliyunOrderId": "202612268644583",
				},
			},
			"TotalRecordCount": 1,
		})
	}))

	value, err := licenseOrderVirtualOrderId(context.Background(), client, "202612268644582")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !value.IsNull() {
		t.Fatalf("expected null for an unmatched order, got %q", value.ValueString())
	}
}

func TestUnitLicenseOrderStateFromDetailsKeepsOptionalMembersNull(t *testing.T) {
	model, err := licenseOrderStateFromDetails(map[string]interface{}{
		"AliyunOrderId": "202612268644582",
		"Engine":        "PG",
	}, "202612268644582")
	if err != nil {
		t.Fatalf("state from details: %v", err)
	}
	if model.Engine.ValueString() != "PG" {
		t.Fatalf("expected engine PG, got %q", model.Engine.ValueString())
	}
	for name, value := range map[string]types.String{
		"virtual_order_id": model.VirtualOrderId,
		"package_type":     model.PackageType,
		"purchase_channel": model.PurchaseChannel,
	} {
		if !value.IsNull() {
			t.Fatalf("expected %s to stay null, got %q", name, value.ValueString())
		}
	}
	if !model.ActivatedCodeCount.IsNull() || !model.IsVirtualOrder.IsNull() {
		t.Fatal("expected missing numeric and boolean members to stay null")
	}
}

func TestUnitLicenseOrderStateFromDetailsRequiresEngine(t *testing.T) {
	if _, err := licenseOrderStateFromDetails(map[string]interface{}{"AliyunOrderId": "202612268644582"}, "202612268644582"); err == nil {
		t.Fatal("expected a missing Engine to fail")
	}
}

func TestUnitLicenseOrderMemberInt64Boundaries(t *testing.T) {
	maxInt64Float := float64(math.MaxInt64) // rounds up to 2^63
	minInt64Float := float64(math.MinInt64) // exactly -2^63
	belowMaxInt64 := math.Nextafter(maxInt64Float, 0)
	belowMinInt64 := math.Nextafter(minInt64Float, math.Inf(-1))

	valid := []struct {
		name string
		raw  interface{}
		want int64
	}{
		{name: "float below 2^63", raw: belowMaxInt64, want: int64(belowMaxInt64)},
		{name: "float min int64", raw: minInt64Float, want: math.MinInt64},
		{name: "int64", raw: int64(7), want: 7},
		{name: "uint64", raw: uint64(math.MaxInt64), want: math.MaxInt64},
	}
	for _, testCase := range valid {
		t.Run(testCase.name, func(t *testing.T) {
			value, err := licenseOrderMemberInt64(testCase.raw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if value.ValueInt64() != testCase.want {
				t.Fatalf("expected %d, got %d", testCase.want, value.ValueInt64())
			}
		})
	}

	invalid := []struct {
		name string
		raw  interface{}
	}{
		{name: "2^63 float", raw: maxInt64Float},
		{name: "above 2^63", raw: maxInt64Float * 2},
		{name: "below -2^63", raw: belowMinInt64},
		{name: "fractional", raw: 1.5},
		{name: "NaN", raw: math.NaN()},
		{name: "positive infinity", raw: math.Inf(1)},
		{name: "negative infinity", raw: math.Inf(-1)},
		{name: "uint64 overflow", raw: uint64(math.MaxUint64)},
	}
	for _, testCase := range invalid {
		t.Run(testCase.name, func(t *testing.T) {
			value, err := licenseOrderMemberInt64(testCase.raw)
			if err == nil {
				t.Fatalf("expected an error, got value %d", value.ValueInt64())
			}
			if !value.IsNull() {
				t.Fatalf("expected null on error, got %d", value.ValueInt64())
			}
		})
	}
}

func TestUnitLicenseOrderDescribeDetailsPrefixCodeIsNotNotFound(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		licenseOrderUnitReply(t, w, http.StatusBadRequest, map[string]interface{}{
			"Code":      "InvalidLicenseOrderId",
			"Message":   "prefix code is not the measured missing-order code",
			"RequestId": "test-request-id",
		})
	}))

	_, err := licenseOrderDescribeDetails(context.Background(), client, "202611000000000999")
	if err == nil {
		t.Fatal("expected an error")
	}
	if errs.IsProviderNotFound(err) {
		t.Fatalf("a prefix code must not be classified as not-found: %v", err)
	}
}

func TestUnitLicenseOrderDescribeDetailsExactCodeOn400IsNotFound(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		licenseOrderUnitReply(t, w, http.StatusBadRequest, map[string]interface{}{
			"Code":      licenseOrderNotFoundCode,
			"Message":   "The specified license order id is not valid.",
			"RequestId": "test-request-id",
		})
	}))

	_, err := licenseOrderDescribeDetails(context.Background(), client, "202611000000000999")
	if err == nil || !errs.IsProviderNotFound(err) {
		t.Fatalf("expected the exact missing-order code to be a provider not-found error, got %v", err)
	}
}

func TestUnitLicenseOrderVirtualOrderIdPrefixCodePropagates(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		licenseOrderUnitReply(t, w, http.StatusForbidden, map[string]interface{}{
			"Code":      "InvalidLicenseOrderId",
			"Message":   "denied",
			"RequestId": "test-request-id",
		})
	}))

	value, err := licenseOrderVirtualOrderId(context.Background(), client, "202611000000000999")
	if err == nil {
		t.Fatal("expected a prefix code to propagate as an error")
	}
	if !value.IsNull() {
		t.Fatalf("expected null on error, got %q", value.ValueString())
	}
}

func TestUnitLicenseOrderCreateRetriesUnreadableResponse(t *testing.T) {
	var calls int32
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if action := r.Form.Get("Action"); action != "CreateOrGetVirtualLicenseOrder" {
			t.Errorf("unexpected action %q", action)
		}
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"AliyunOrderId":"202612268644582","Engine":"PG"`))
			return
		}
		licenseOrderUnitReply(t, w, http.StatusOK, map[string]interface{}{
			"AliyunOrderId": "202612268644582",
			"Engine":        "PG",
		})
	}))

	response, err := licenseOrderCreate(context.Background(), client, "PG")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("expected the unreadable response to be retried once, got %d requests", got)
	}
	if response["AliyunOrderId"] != "202612268644582" {
		t.Fatalf("unexpected response %v", response)
	}
}

func TestUnitLicenseOrderCreateRetryableOnlyMarks2xxUnreadable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "2xx unreadable", err: &tfclient.UnreadableResponseError{StatusCode: 200, Cause: tfclient.ErrUnreadableResponse}, want: true},
		{name: "created unreadable", err: &tfclient.UnreadableResponseError{StatusCode: 201, Cause: tfclient.ErrUnreadableResponse}, want: true},
		{name: "wrapped 2xx unreadable", err: fmt.Errorf("wrap: %w", &tfclient.UnreadableResponseError{StatusCode: 200, Cause: tfclient.ErrUnreadableResponse}), want: true},
		{name: "500 unreadable", err: &tfclient.UnreadableResponseError{StatusCode: 500, Cause: tfclient.ErrUnreadableResponse}, want: false},
		{name: "plain error", err: stderrors.New("other"), want: false},
		{name: "nil", err: nil, want: false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := licenseOrderCreateRetryable(testCase.err); got != testCase.want {
				t.Fatalf("licenseOrderCreateRetryable(%v) = %v, want %v", testCase.err, got, testCase.want)
			}
		})
	}
}
