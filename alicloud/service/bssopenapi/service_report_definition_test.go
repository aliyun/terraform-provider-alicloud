package bssopenapi

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func bssReportDefinitionPlanForTest() *bssOpenApiReportDefinitionModel {
	return &bssOpenApiReportDefinitionModel{
		ReportType:        types.StringValue("consumeDetailBillV2"),
		ReportSourceType:  types.StringValue("OSS"),
		BeginBillingCycle: types.StringValue("2026-10"),
		OssBucketName:     types.StringValue("tf-testacc-bss-report-1"),
		OssBucketPath:     types.StringValue("bills/"),
	}
}

func TestUnitBssOpenApiReportDefinitionMatchedCreate(t *testing.T) {
	plan := bssReportDefinitionPlanForTest()
	cases := []struct {
		name   string
		object map[string]interface{}
		want   bool
	}{
		{
			name:   "matches the planned subscription",
			object: map[string]interface{}{"ReportType": "consumeDetailBillV2", "ReportSourceType": "OSS", "OssBucketName": "tf-testacc-bss-report-1", "OssBucketPath": "bills/"},
			want:   true,
		},
		{
			name:   "legacy report type does not match",
			object: map[string]interface{}{"ReportType": "BillingItemDetailForBillingPeriod"},
			want:   false,
		},
		{
			name:   "different delivery channel does not match",
			object: map[string]interface{}{"ReportType": "consumeDetailBillV2", "ReportSourceType": "MSC_EMAIL"},
			want:   false,
		},
		{
			name:   "different bucket does not match",
			object: map[string]interface{}{"ReportType": "consumeDetailBillV2", "OssBucketName": "another-bucket"},
			want:   false,
		},
		{
			name:   "missing report type does not match",
			object: map[string]interface{}{"ReportSourceType": "OSS"},
			want:   false,
		},
		{
			name:   "nil object does not match",
			object: nil,
			want:   false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := bssReportDefinitionMatchedCreate(c.object, plan); got != c.want {
				t.Fatalf("matched create = %v, want %v", got, c.want)
			}
		})
	}
}

func TestUnitBssOpenApiReportDefinitionAttributeCreated(t *testing.T) {
	plan := bssReportDefinitionPlanForTest()
	existingSubscription := func(id int64) map[string]interface{} {
		return map[string]interface{}{"ReportTaskId": float64(id), "ReportType": "consumeDetailBillV2", "ReportSourceType": "OSS", "OssBucketName": "tf-testacc-bss-report-1", "OssBucketPath": "bills/"}
	}

	cases := []struct {
		name     string
		objects  []map[string]interface{}
		existing map[int64]struct{}
		wantId   int64
		wantErr  bool
	}{
		{
			name:     "a matching subscription that predates the call is not adopted",
			objects:  []map[string]interface{}{existingSubscription(42)},
			existing: map[int64]struct{}{42: {}},
			wantId:   0,
		},
		{
			name:     "the subscription added by the call is adopted",
			objects:  []map[string]interface{}{existingSubscription(42), existingSubscription(43)},
			existing: map[int64]struct{}{42: {}},
			wantId:   43,
		},
		{
			name:     "two new matching subscriptions cannot be attributed",
			objects:  []map[string]interface{}{existingSubscription(43), existingSubscription(44)},
			existing: map[int64]struct{}{42: {}},
			wantErr:  true,
		},
		{
			name:     "a new subscription of another report type is not attributed",
			objects:  []map[string]interface{}{{"ReportTaskId": float64(43), "ReportType": "monthBillOverview"}},
			existing: map[int64]struct{}{42: {}},
			wantId:   0,
		},
		{
			name:     "an unusable ReportTaskId blocks attribution",
			objects:  []map[string]interface{}{{"ReportTaskId": "not-a-number", "ReportType": "consumeDetailBillV2"}},
			existing: map[int64]struct{}{42: {}},
			wantErr:  true,
		},
		{
			name:     "an empty listing yields nothing to adopt",
			objects:  nil,
			existing: map[int64]struct{}{42: {}},
			wantId:   0,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			object, err := bssReportDefinitionAttributeCreated(c.objects, plan, c.existing, bssReportDefinitionTypeName)
			if c.wantErr {
				if err == nil {
					t.Fatalf("attribute created = (%v, nil), want an error", object)
				}
				return
			}
			if err != nil {
				t.Fatalf("attribute created returned %v, want no error", err)
			}
			if c.wantId == 0 {
				if object != nil {
					t.Fatalf("attribute created = %v, want no adoption", object)
				}
				return
			}
			id, ok := bssReportDefinitionInt64(object["ReportTaskId"])
			if !ok || id != c.wantId {
				t.Fatalf("attribute created picked ReportTaskId %v, want %d", object["ReportTaskId"], c.wantId)
			}
		})
	}
}

func TestUnitBssOpenApiReportDefinitionUnconfirmedWrite(t *testing.T) {
	sdkErr := func(status int, code string) error {
		return &tea.SDKError{StatusCode: tea.Int(status), Code: tea.String(code)}
	}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error is not a write", nil, false},
		{"400 business refusal is definitive", sdkErr(400, "TASK_EXIST"), false},
		{"400 without code is still a refusal", sdkErr(400, ""), false},
		{"decoded error without status is a refusal", sdkErr(0, "InvalidBucket"), false},
		{"500 stays unknown", sdkErr(500, "InternalError"), true},
		{"503 stays unknown", sdkErr(503, "ServiceUnavailable"), true},
		{"transport failure stays unknown", errors.New("connection reset by peer"), true},
		{"wrapped 4xx refusal", errs.ComplexError{Cause: sdkErr(400, "InvalidBucket")}, false},
		{"wrapped 5xx stays unknown", errs.ComplexError{Cause: sdkErr(500, "InternalError")}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := bssReportDefinitionUnconfirmedWrite(c.err); got != c.want {
				t.Fatalf("unconfirmed write = %v, want %v", got, c.want)
			}
		})
	}
}

func TestUnitBssOpenApiReportDefinitionInt64(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
		want  int64
		ok    bool
	}{
		{"float64 identifier", float64(123), 123, true},
		{"fractional float64", 1.5, 0, false},
		{"float64 at the exact limit", float64(int64(1) << 53), 0, false},
		{"float64 above the exact limit", float64(int64(1)<<53) + 2, 0, false},
		{"json number keeps the digits exact", json.Number("9007199254740993"), 9007199254740993, true},
		{"string identifier", "123", 123, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := bssReportDefinitionInt64(c.value)
			if ok != c.ok || got != c.want {
				t.Fatalf("bssReportDefinitionInt64(%v) = (%d, %v), want (%d, %v)", c.value, got, ok, c.want, c.ok)
			}
		})
	}
}
