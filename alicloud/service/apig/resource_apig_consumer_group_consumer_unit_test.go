package apig

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitApigConsumerGroupConsumerBatchOutcome(t *testing.T) {
	cases := []struct {
		name          string
		response      map[string]interface{}
		wantSucceeded bool
		wantSkipped   bool
		wantConfirmed bool
		wantErrPart   string
	}{
		{
			name: "failed consumer fails the call",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"successConsumerIds": []interface{}{},
					"skippedConsumerIds": []interface{}{},
					"failedConsumerIds":  []interface{}{"cs-target"},
				},
			},
			wantErrPart: "failedConsumerIds [cs-target]",
		},
		{
			name: "failed consumer fails the call even beside a success",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"successConsumerIds": []interface{}{"cs-target"},
					"failedConsumerIds":  []interface{}{"cs-target"},
				},
			},
			wantErrPart: "failedConsumerIds [cs-target]",
		},
		{
			name: "target in skipped list is confirmed as skipped",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"successConsumerIds": []interface{}{},
					"skippedConsumerIds": []interface{}{"cs-target"},
					"failedConsumerIds":  []interface{}{},
				},
			},
			wantSkipped:   true,
			wantConfirmed: true,
		},
		{
			name: "target in success list is confirmed as added",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"successConsumerIds": []interface{}{"cs-target"},
					"skippedConsumerIds": []interface{}{},
				},
			},
			wantSucceeded: true,
			wantConfirmed: true,
		},
		{
			name: "only another consumer named leaves the target unconfirmed",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"successConsumerIds": []interface{}{"cs-other"},
					"skippedConsumerIds": []interface{}{"cs-another"},
				},
			},
		},
		{
			name: "empty lists are not a success",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"successConsumerIds": []interface{}{},
					"skippedConsumerIds": []interface{}{},
					"failedConsumerIds":  []interface{}{},
				},
			},
		},
		{
			name:     "response without data envelope confirms nothing",
			response: map[string]interface{}{"code": "Ok", "message": "success"},
		},
		{
			name:     "empty data object confirms nothing",
			response: map[string]interface{}{"code": "Ok", "data": map[string]interface{}{}},
		},
		{
			name: "null failed list beside a success still confirms the target",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"successConsumerIds": []interface{}{"cs-target"},
					"failedConsumerIds":  nil,
				},
			},
			wantSucceeded: true,
			wantConfirmed: true,
		},
		{
			name: "missing lists confirm nothing",
			response: map[string]interface{}{
				"data": map[string]interface{}{},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := consumerGroupConsumerBatchOutcome(tc.response, "csg-group", "cs-target", "BatchAddConsumerGroupConsumers")
			if tc.wantErrPart != "" {
				if err == nil {
					t.Fatalf("expected an error containing %q, got nil", tc.wantErrPart)
				}
				if !strings.Contains(err.Error(), tc.wantErrPart) {
					t.Fatalf("expected an error containing %q, got %q", tc.wantErrPart, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if result.succeeded != tc.wantSucceeded || result.skipped != tc.wantSkipped || result.confirmed() != tc.wantConfirmed {
				t.Fatalf("outcome = {succeeded:%v skipped:%v confirmed:%v}, want {succeeded:%v skipped:%v confirmed:%v}",
					result.succeeded, result.skipped, result.confirmed(), tc.wantSucceeded, tc.wantSkipped, tc.wantConfirmed)
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerIsNotFound(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil is not a verdict", err: nil, want: false},
		{
			name: "documented consumer group absence code",
			err:  &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound.ConsumerGroupNotFound")},
			want: true,
		},
		{
			name: "documented absence code on a 2xx body",
			err:  &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("NotFound.ConsumerGroupNotFound")},
			want: true,
		},
		{
			name: "observed record-not-found code",
			err:  &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("DatabaseError.RecordNotFound")},
			want: true,
		},
		{
			name: "wrapped consumer group absence code",
			err:  errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound.ConsumerGroupNotFound")}, "listing consumers"),
			want: true,
		},
		{
			name: "code-less typed 404 falls back to the status",
			err:  &tea.SDKError{StatusCode: tea.Int(404)},
			want: true,
		},
		{
			name: "literal code 404",
			err:  &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("404")},
			want: true,
		},
		{
			name: "partial code prefix is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound.ConsumerGroupNotFoundExtra")},
			want: false,
		},
		{
			name: "another entity absence code is rejected even on 404",
			err:  &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound.ConsumerNotFound")},
			want: false,
		},
		{
			name: "403 mentioning not found is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("the consumer group is not found in this gateway")},
			want: false,
		},
		{
			name: "absence code only inside the error data is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("AnotherError"), Data: tea.String(`{"code":"NotFound.ConsumerGroupNotFound"}`)},
			want: false,
		},
		{
			name: "plain error mentioning not found is rejected",
			err:  errs.GetNotFoundErrorFromString("ConsumerGroup csg-x is not found"),
			want: false,
		},
		{
			name: "wrapped plain error is rejected",
			err:  errs.WrapErrorf(errs.GetNotFoundErrorFromString("ConsumerGroup csg-x is not found"), "listing consumers"),
			want: false,
		},
		{
			name: "code-less 2xx is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(200)},
			want: false,
		},
		{
			name: "HTTP 503 with literal code 404 is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(503), Code: tea.String("404")},
			want: false,
		},
		{
			name: "HTTP 403 with literal code 404 is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("404")},
			want: false,
		},
		{
			name: "HTTP 503 with record-not-found code is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(503), Code: tea.String("DatabaseError.RecordNotFound")},
			want: false,
		},
		{
			name: "HTTP 503 with consumer group absence code is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(503), Code: tea.String("NotFound.ConsumerGroupNotFound")},
			want: false,
		},
		{
			name: "record-not-found body-level 2xx is accepted",
			err:  &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("DatabaseError.RecordNotFound")},
			want: true,
		},
		{
			name: "code-less HTTP 503 is rejected",
			err:  &tea.SDKError{StatusCode: tea.Int(503)},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := consumerGroupConsumerIsNotFound(tc.err); got != tc.want {
				t.Fatalf("consumerGroupConsumerIsNotFound(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerResponseError(t *testing.T) {
	cases := []struct {
		name         string
		response     map[string]interface{}
		wantErr      bool
		wantErrPart  string
		wantNotFound bool
		wantSDKCode  string
	}{
		{name: "code Ok is a success", response: map[string]interface{}{"code": "Ok", "message": "success"}},
		{name: "code success is a success", response: map[string]interface{}{"code": "Success"}},
		{name: "numeric code 200 is a success", response: map[string]interface{}{"code": json.Number("200")}},
		{name: "string code 200 is a success", response: map[string]interface{}{"code": "200"}},
		{name: "zero code is a success", response: map[string]interface{}{"code": float64(0)}},
		{
			name:         "consumer group absence code with empty message surfaces an SDK error",
			response:     map[string]interface{}{"code": "NotFound.ConsumerGroupNotFound", "message": ""},
			wantErr:      true,
			wantNotFound: true,
			wantSDKCode:  "NotFound.ConsumerGroupNotFound",
		},
		{
			name:         "consumer group absence code with message surfaces an SDK error",
			response:     map[string]interface{}{"Code": "NotFound.ConsumerGroupNotFound", "Message": "group missing"},
			wantErr:      true,
			wantNotFound: true,
			wantSDKCode:  "NotFound.ConsumerGroupNotFound",
		},
		{
			name:        "other business code is an ordinary failure",
			response:    map[string]interface{}{"code": "InvalidParameter.WithValue", "message": "bad id"},
			wantErr:     true,
			wantErrPart: "InvalidParameter.WithValue",
			wantSDKCode: "InvalidParameter.WithValue",
		},
		{
			name:        "missing business code is a contract drift",
			response:    map[string]interface{}{"message": "success"},
			wantErr:     true,
			wantErrPart: "no business code",
		},
		{
			name:        "nil response is a contract drift",
			response:    nil,
			wantErr:     true,
			wantErrPart: "no business code",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := consumerGroupConsumerResponseError(tc.response, "/v1/consumer-groups/csg-group/consumers")
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected an error, got nil")
			}
			if tc.wantErrPart != "" && !strings.Contains(err.Error(), tc.wantErrPart) {
				t.Fatalf("expected an error containing %q, got %q", tc.wantErrPart, err.Error())
			}
			if got := consumerGroupConsumerIsNotFound(err); got != tc.wantNotFound {
				t.Fatalf("consumerGroupConsumerIsNotFound(%v) = %v, want %v", err, got, tc.wantNotFound)
			}
			if tc.wantSDKCode != "" {
				sdkErr, ok := err.(*tea.SDKError)
				if !ok {
					t.Fatalf("expected a *tea.SDKError, got %T", err)
				}
				if tea.StringValue(sdkErr.Code) != tc.wantSDKCode {
					t.Fatalf("sdk code = %q, want %q", tea.StringValue(sdkErr.Code), tc.wantSDKCode)
				}
				if tea.IntValue(sdkErr.StatusCode) != 200 {
					t.Fatalf("sdk status = %d, want 200", tea.IntValue(sdkErr.StatusCode))
				}
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerPageItems(t *testing.T) {
	cases := []struct {
		name        string
		response    map[string]interface{}
		wantLen     int
		wantErrPart string
	}{
		{
			name: "explicit items are returned",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"items": []interface{}{map[string]interface{}{"consumerId": "cs-target"}},
				},
			},
			wantLen: 1,
		},
		{
			name: "explicit empty list is an honest empty page",
			response: map[string]interface{}{
				"data": map[string]interface{}{
					"items": []interface{}{},
				},
			},
			wantLen: 0,
		},
		{
			name:        "missing data envelope fails the page",
			response:    map[string]interface{}{"code": "Ok"},
			wantErrPart: "no data envelope",
		},
		{
			name:        "null data envelope fails the page",
			response:    map[string]interface{}{"code": "Ok", "data": nil},
			wantErrPart: "no data envelope",
		},
		{
			name:        "data of unexpected type fails the page",
			response:    map[string]interface{}{"data": "oops"},
			wantErrPart: "unexpected type",
		},
		{
			name:        "missing items fails the page",
			response:    map[string]interface{}{"data": map[string]interface{}{"totalSize": float64(0)}},
			wantErrPart: "no data.items",
		},
		{
			name:        "null items fails the page",
			response:    map[string]interface{}{"data": map[string]interface{}{"items": nil}},
			wantErrPart: "no data.items",
		},
		{
			name:        "items of unexpected type fails the page",
			response:    map[string]interface{}{"data": map[string]interface{}{"items": "oops"}},
			wantErrPart: "unexpected type",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := consumerGroupConsumerPageItems(tc.response, "csg-group")
			if tc.wantErrPart != "" {
				if err == nil {
					t.Fatalf("expected an error containing %q, got nil", tc.wantErrPart)
				}
				if !strings.Contains(err.Error(), tc.wantErrPart) {
					t.Fatalf("expected an error containing %q, got %q", tc.wantErrPart, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if len(items) != tc.wantLen {
				t.Fatalf("items length = %d, want %d", len(items), tc.wantLen)
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerTrackTotalSize(t *testing.T) {
	cases := []struct {
		name         string
		maxTotalSize int
		totalSize    int
		wantMax      int
		wantDropped  bool
	}{
		{name: "first positive total sets the high water mark", maxTotalSize: 0, totalSize: 15, wantMax: 15},
		{name: "equal total keeps the high water mark", maxTotalSize: 15, totalSize: 15, wantMax: 15},
		{name: "larger total raises the high water mark", maxTotalSize: 15, totalSize: 20, wantMax: 20},
		{name: "shrinking total is reported as dropped", maxTotalSize: 20, totalSize: 18, wantMax: 20, wantDropped: true},
		{name: "zero total is not a signal", maxTotalSize: 20, totalSize: 0, wantMax: 20},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			maxTotalSize, dropped := consumerGroupConsumerTrackTotalSize(tc.maxTotalSize, tc.totalSize)
			if maxTotalSize != tc.wantMax || dropped != tc.wantDropped {
				t.Fatalf("track(%d, %d) = (%d, %v), want (%d, %v)", tc.maxTotalSize, tc.totalSize, maxTotalSize, dropped, tc.wantMax, tc.wantDropped)
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerWalkContinue(t *testing.T) {
	cases := []struct {
		name           string
		pageItems      int
		totalSize      int
		echoedPageSize int
		seen           int
		pageNumber     int
		wantAdvance    bool
		wantErr        bool
	}{
		{
			name:           "totalSize reached ends the walk",
			pageItems:      5,
			totalSize:      15,
			echoedPageSize: 10,
			seen:           15,
			pageNumber:     2,
			wantAdvance:    false,
		},
		{
			name:           "capped page size below the request keeps walking",
			pageItems:      10,
			totalSize:      15,
			echoedPageSize: 10,
			seen:           10,
			pageNumber:     1,
			wantAdvance:    true,
		},
		{
			name:           "empty page with remaining total fails the walk",
			pageItems:      0,
			totalSize:      15,
			echoedPageSize: 10,
			seen:           10,
			pageNumber:     2,
			wantAdvance:    false,
			wantErr:        true,
		},
		{
			name:           "short page by the echoed page size ends the walk",
			pageItems:      9,
			totalSize:      0,
			echoedPageSize: 10,
			seen:           9,
			pageNumber:     1,
			wantAdvance:    false,
		},
		{
			name:           "full page by the echoed page size keeps walking",
			pageItems:      10,
			totalSize:      0,
			echoedPageSize: 10,
			seen:           10,
			pageNumber:     1,
			wantAdvance:    true,
		},
		{
			name:           "no signals falls back to the requested page size",
			pageItems:      50,
			totalSize:      0,
			echoedPageSize: 0,
			seen:           50,
			pageNumber:     1,
			wantAdvance:    true,
		},
		{
			name:           "no signals and a short page ends the walk",
			pageItems:      49,
			totalSize:      0,
			echoedPageSize: 0,
			seen:           49,
			pageNumber:     1,
			wantAdvance:    false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			advance, err := consumerGroupConsumerWalkContinue(tc.pageItems, tc.totalSize, tc.echoedPageSize, tc.seen, tc.pageNumber)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got nil")
				}
				if advance {
					t.Fatalf("expected the failed walk not to advance")
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if advance != tc.wantAdvance {
				t.Fatalf("advance = %v, want %v", advance, tc.wantAdvance)
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerParseId(t *testing.T) {
	cases := []struct {
		name         string
		id           string
		wantGroup    string
		wantConsumer string
		wantErr      bool
	}{
		{name: "composite id", id: "csg-8c13d2b4f8a1:cs-8c13d2b4f8a1", wantGroup: "csg-8c13d2b4f8a1", wantConsumer: "cs-8c13d2b4f8a1"},
		{name: "extra colon rejected", id: "csg-group:cs:a", wantErr: true},
		{name: "colon in group rejected", id: "csg:group:cs-target", wantErr: true},
		{name: "missing separator", id: "csg-group", wantErr: true},
		{name: "empty group", id: ":cs-target", wantErr: true},
		{name: "empty consumer", id: "csg-group:", wantErr: true},
		{name: "empty id", id: "", wantErr: true},
		{name: "blank group", id: "   :cs-target", wantErr: true},
		{name: "blank consumer", id: "csg-group: \t ", wantErr: true},
		{name: "blank id", id: "  :  ", wantErr: true},
		{name: "slash in group rejected", id: "csg/group:cs-target", wantErr: true},
		{name: "slash in consumer rejected", id: "csg-group:cs/target", wantErr: true},
		{name: "question mark rejected", id: "csg-group?x:cs-target", wantErr: true},
		{name: "hash rejected", id: "csg-group#x:cs-target", wantErr: true},
		{name: "space inside group rejected", id: "csg group:cs-target", wantErr: true},
		{name: "space inside consumer rejected", id: "csg-group:cs target", wantErr: true},
		{name: "unicode space rejected", id: "csg\u00a0group:cs-target", wantErr: true},
		{name: "dot segment group rejected", id: ".:cs-target", wantErr: true},
		{name: "dot-dot segment group rejected", id: "..:cs-target", wantErr: true},
		{name: "dot-dot segment consumer rejected", id: "csg-group:..", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			group, consumer, err := consumerGroupConsumerParseId(tc.id)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error for id %q", tc.id)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for id %q: %v", tc.id, err)
			}
			if group != tc.wantGroup || consumer != tc.wantConsumer {
				t.Fatalf("parseId(%q) = (%q, %q), want (%q, %q)", tc.id, group, consumer, tc.wantGroup, tc.wantConsumer)
			}
			if consumerGroupConsumerId(group, consumer) != tc.id {
				t.Fatalf("parseId(%q) does not round-trip: %q", tc.id, consumerGroupConsumerId(group, consumer))
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerIdentifierValidation(t *testing.T) {
	mock := &consumerGroupConsumerUnitMock{}
	_, schema, _ := newConsumerGroupConsumerUnitResource(t, mock)
	cases := []struct {
		value   string
		wantErr bool
	}{
		{value: "csg-8c13d2b4f8a1"},
		{value: "cs-target"},
		{value: "", wantErr: true},
		{value: "   ", wantErr: true},
		{value: "\u00a0", wantErr: true},
		{value: "csg group", wantErr: true},
		{value: "csg\ngroup", wantErr: true},
		{value: "csg/group", wantErr: true},
		{value: "csg?x", wantErr: true},
		{value: "csg#x", wantErr: true},
		{value: "csg:x", wantErr: true},
		{value: ".", wantErr: true},
		{value: "..", wantErr: true},
		{value: "csg.group", wantErr: false},
	}
	for _, attribute := range []string{"consumer_group_id", "consumer_id"} {
		attr, ok := schema.Attributes[attribute].(fwschema.StringAttribute)
		if !ok {
			t.Fatalf("%s is %T, want schema.StringAttribute", attribute, schema.Attributes[attribute])
		}
		for _, tc := range cases {
			diagnosed := false
			for _, v := range attr.Validators {
				var vResp validator.StringResponse
				v.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root(attribute),
					ConfigValue: types.StringValue(tc.value),
				}, &vResp)
				if vResp.Diagnostics.HasError() {
					diagnosed = true
				}
			}
			if diagnosed != tc.wantErr {
				t.Fatalf("%s validator for %q: got error %v, want error %v", attribute, tc.value, diagnosed, tc.wantErr)
			}
		}
	}
}

func TestUnitApigConsumerGroupConsumerActionPath(t *testing.T) {
	groupId := "csg/a?b#c:d e"
	escaped := url.PathEscape(groupId)
	for _, suffix := range []string{"/batch-add", "/batch-remove", ""} {
		got := consumerGroupConsumerActionPath(groupId, suffix)
		want := "/v1/consumer-groups/" + escaped + "/consumers" + suffix
		if got != want {
			t.Fatalf("action path for suffix %q = %q, want %q", suffix, got, want)
		}
	}
	got := consumerGroupConsumerActionPath(groupId, "/batch-add")
	for _, raw := range []string{"/v1/consumer-groups/csg/", "?", "#", " "} {
		if strings.Contains(got, raw) {
			t.Fatalf("action path %q still contains the unescaped sequence %q", got, raw)
		}
	}
	for _, escapedPart := range []string{"%2F", "%3F", "%23", "%20"} {
		if !strings.Contains(got, escapedPart) {
			t.Fatalf("action path %q is missing the escaped sequence %q", got, escapedPart)
		}
	}
}

func TestUnitApigConsumerGroupConsumerPathEscaping(t *testing.T) {
	groupId := "csg/a?b#c:d e"
	mock := &consumerGroupConsumerUnitMock{
		listHandler: func(call, pageNumber int) consumerGroupConsumerUnitReply {
			return consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"items":[],"totalSize":0,"pageSize":50}}`}
		},
	}
	r, _, _ := newConsumerGroupConsumerUnitResource(t, mock)
	item, err := r.describeConsumerGroupConsumer(context.Background(), groupId, "cs-target", time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item != nil {
		t.Fatalf("expected no item, got %v", item)
	}
	mock.mu.Lock()
	paths := append([]string(nil), mock.paths...)
	mock.mu.Unlock()
	want := "/v1/consumer-groups/" + url.PathEscape(groupId) + "/consumers"
	if len(paths) != 1 || paths[0] != want {
		t.Fatalf("request paths = %v, want [%s]", paths, want)
	}
}

func TestUnitApigConsumerGroupConsumerState(t *testing.T) {
	object := map[string]interface{}{
		"consumerId":    "cs-target",
		"name":          "consumer-name",
		"description":   "consumer description",
		"enable":        true,
		"deployStatus":  "Success",
		"joinTimestamp": json.Number("1715769600000"),
	}
	model, diags := consumerGroupConsumerState("csg-group", "cs-target", object)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if model.Id.ValueString() != "csg-group:cs-target" || model.ConsumerGroupId.ValueString() != "csg-group" || model.ConsumerId.ValueString() != "cs-target" {
		t.Fatalf("unexpected identity in state: %v", model)
	}
	if model.Name.ValueString() != "consumer-name" || model.Description.ValueString() != "consumer description" {
		t.Fatalf("unexpected metadata in state: %v", model)
	}
	if !model.Enable.ValueBool() || model.DeployStatus.ValueString() != "Success" || model.JoinTimestamp.ValueInt64() != 1715769600000 {
		t.Fatalf("unexpected read-only values in state: %v", model)
	}

	empty, diags := consumerGroupConsumerState("csg-group", "cs-target", map[string]interface{}{
		"consumerId": "cs-target",
	})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics for an empty item: %v", diags)
	}
	if !empty.Name.IsNull() || !empty.Description.IsNull() || !empty.Enable.IsNull() || !empty.DeployStatus.IsNull() || !empty.JoinTimestamp.IsNull() {
		t.Fatalf("expected null optional members for an item without metadata: %v", empty)
	}
}

type consumerGroupConsumerUnitReply struct {
	status int
	body   string
	close  bool
}

type consumerGroupConsumerUnitMock struct {
	mu          sync.Mutex
	postCount   int
	listCount   int
	paths       []string
	posts       []consumerGroupConsumerUnitReply
	listHandler func(call, pageNumber int) consumerGroupConsumerUnitReply
}

func (m *consumerGroupConsumerUnitMock) handler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.paths = append(m.paths, r.URL.EscapedPath())
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/consumers/batch-add"):
			m.mu.Lock()
			index := m.postCount
			m.postCount++
			m.mu.Unlock()
			reply := consumerGroupConsumerUnitReply{status: http.StatusInternalServerError, body: `{"code":"InternalError","message":"unexpected batch-add"}`}
			if index < len(m.posts) {
				reply = m.posts[index]
			} else if len(m.posts) > 0 {
				reply = m.posts[len(m.posts)-1]
			}
			m.writeReply(w, reply)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/consumers"):
			pageNumber, _ := strconv.Atoi(r.URL.Query().Get("pageNumber"))
			m.mu.Lock()
			m.listCount++
			call := m.listCount
			m.mu.Unlock()
			reply := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"items":[],"totalSize":0,"pageSize":50}}`}
			if m.listHandler != nil {
				reply = m.listHandler(call, pageNumber)
			}
			m.writeReply(w, reply)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	}
}

func (m *consumerGroupConsumerUnitMock) writeReply(w http.ResponseWriter, reply consumerGroupConsumerUnitReply) {
	if reply.close {
		if hijacker, ok := w.(http.Hijacker); ok {
			if conn, _, err := hijacker.Hijack(); err == nil {
				_ = conn.Close()
				return
			}
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	status := reply.status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	_, _ = w.Write([]byte(reply.body))
}

func newConsumerGroupConsumerUnitResource(t *testing.T, mock *consumerGroupConsumerUnitMock) (*consumerGroupConsumerResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	server := httptest.NewServer(mock.handler(t))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	providerClient, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)

	originalWritePolicy := consumerGroupConsumerWritePolicy
	fastWritePolicy := originalWritePolicy
	fastWritePolicy.InitialBackoff = time.Millisecond
	fastWritePolicy.BackoffStep = time.Millisecond
	fastWritePolicy.MaxBackoff = 5 * time.Millisecond
	consumerGroupConsumerWritePolicy = fastWritePolicy
	t.Cleanup(func() {
		consumerGroupConsumerWritePolicy = originalWritePolicy
	})
	originalReadPolicy := consumerGroupConsumerReadPolicy
	fastReadPolicy := originalReadPolicy
	fastReadPolicy.InitialBackoff = time.Millisecond
	fastReadPolicy.BackoffStep = time.Millisecond
	fastReadPolicy.MaxBackoff = 5 * time.Millisecond
	consumerGroupConsumerReadPolicy = fastReadPolicy
	t.Cleanup(func() {
		consumerGroupConsumerReadPolicy = originalReadPolicy
	})

	r := &consumerGroupConsumerResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: providerClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return r, schemaResp.Schema, objType
}

func consumerGroupConsumerUnitCreate(t *testing.T, r *consumerGroupConsumerResource, schema fwschema.Schema, objType tftypes.Object, groupId, consumerId string) (*fwresource.CreateResponse, string) {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, tftypes.UnknownValue)
	}
	values["consumer_group_id"] = tftypes.NewValue(objType.AttributeTypes["consumer_group_id"], groupId)
	values["consumer_id"] = tftypes.NewValue(objType.AttributeTypes["consumer_id"], consumerId)
	plan := tftypes.NewValue(objType, values)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: plan},
		Plan:   tfsdk.Plan{Schema: schema, Raw: plan},
	}, resp)
	joined := ""
	for _, d := range resp.Diagnostics {
		joined += d.Summary() + ": " + d.Detail() + " | "
	}
	return resp, joined
}

func consumerGroupConsumerUnitRead(t *testing.T, r *consumerGroupConsumerResource, schema fwschema.Schema, objType tftypes.Object, groupId, consumerId string) (*fwresource.ReadResponse, string) {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = tftypes.NewValue(objType.AttributeTypes["id"], groupId+":"+consumerId)
	values["consumer_group_id"] = tftypes.NewValue(objType.AttributeTypes["consumer_group_id"], groupId)
	values["consumer_id"] = tftypes.NewValue(objType.AttributeTypes["consumer_id"], consumerId)
	state := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, values)}
	resp := &fwresource.ReadResponse{State: state}
	r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
	joined := ""
	for _, d := range resp.Diagnostics {
		joined += d.Summary() + ": " + d.Detail() + " | "
	}
	return resp, joined
}

func TestUnitApigConsumerGroupConsumerCreateOutcome(t *testing.T) {
	listAbsent := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"items":[],"totalSize":0,"pageSize":50}}`}
	listPresent := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"items":[{"consumerId":"cs-target","name":"consumer","description":"desc","enable":true,"deployStatus":"Success","joinTimestamp":1715769600000}],"totalSize":1,"pageSize":50}}`}
	listOldTimestamp := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"items":[{"consumerId":"cs-target","name":"consumer","joinTimestamp":1700000000000}],"totalSize":1,"pageSize":50}}`}
	skippedReply := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"successConsumerIds":[],"skippedConsumerIds":["cs-target"],"failedConsumerIds":[]}}`}
	succeededReply := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"successConsumerIds":["cs-target"],"skippedConsumerIds":[],"failedConsumerIds":[]}}`}
	unnamedReply := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{}}`}
	missingCodeReply := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"data":{}}`}
	busyReply := consumerGroupConsumerUnitReply{status: http.StatusServiceUnavailable, body: `{"code":"ServiceUnavailable","message":"busy"}`}
	forbiddenReply := consumerGroupConsumerUnitReply{status: http.StatusForbidden, body: `{"code":"Forbidden","message":"denied"}`}
	failedReply := consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"successConsumerIds":[],"skippedConsumerIds":[],"failedConsumerIds":["cs-target"]}}`}
	eofReply := consumerGroupConsumerUnitReply{close: true}

	cases := []struct {
		name         string
		posts        []consumerGroupConsumerUnitReply
		listReply    consumerGroupConsumerUnitReply
		wantState    bool
		wantSubstr   []string
		forbidSubstr []string
	}{
		{
			name:      "succeeded response writes the confirmed state",
			posts:     []consumerGroupConsumerUnitReply{succeededReply},
			listReply: listPresent,
			wantState: true,
		},
		{
			name:       "unnamed success response fails without tracking state",
			posts:      []consumerGroupConsumerUnitReply{unnamedReply},
			listReply:  listAbsent,
			wantSubstr: []string{"successConsumerIds or skippedConsumerIds", "terraform import", "nothing is tracked"},
		},
		{
			name:         "skipped response without unknown attempt refuses the takeover",
			posts:        []consumerGroupConsumerUnitReply{skippedReply},
			listReply:    listAbsent,
			wantSubstr:   []string{"skippedConsumerIds", "nothing was changed", "terraform import"},
			forbidSubstr: []string{"unknown write outcome"},
		},
		{
			name:         "definite rejection is reported as-is",
			posts:        []consumerGroupConsumerUnitReply{forbiddenReply},
			listReply:    listAbsent,
			wantSubstr:   []string{"calling BatchAddConsumerGroupConsumers", "Forbidden"},
			forbidSubstr: []string{"unknown write outcome", "terraform import"},
		},
		{
			name:       "missing business code after dispatch reports the unknown outcome",
			posts:      []consumerGroupConsumerUnitReply{missingCodeReply},
			listReply:  listAbsent,
			wantSubstr: []string{"no business code", "write outcome is unknown", "terraform import"},
		},
		{
			name:         "EOF then forbidden keeps the unknown outcome of the earlier attempt",
			posts:        []consumerGroupConsumerUnitReply{eofReply, forbiddenReply},
			listReply:    listAbsent,
			wantSubstr:   []string{"write outcome is unknown", "terraform import"},
			forbidSubstr: []string{"nothing was changed"},
		},
		{
			name:         "EOF then skipped does not claim nothing changed",
			posts:        []consumerGroupConsumerUnitReply{eofReply, skippedReply},
			listReply:    listOldTimestamp,
			wantSubstr:   []string{"unknown write outcome", "skippedConsumerIds", "joinTimestamp", "terraform import"},
			forbidSubstr: []string{"nothing was changed"},
		},
		{
			name:         "503 then skipped reports the unknown outcome instead of a takeover",
			posts:        []consumerGroupConsumerUnitReply{busyReply, skippedReply},
			listReply:    listOldTimestamp,
			wantSubstr:   []string{"unknown write outcome", "skippedConsumerIds", "terraform import"},
			forbidSubstr: []string{"nothing was changed"},
		},
		{
			name:         "503 then unnamed response reports the unknown outcome",
			posts:        []consumerGroupConsumerUnitReply{busyReply, unnamedReply},
			listReply:    listAbsent,
			wantSubstr:   []string{"unknown write outcome", "terraform import"},
			forbidSubstr: []string{"nothing was changed"},
		},
		{
			name:         "503 then failed consumer reports the unknown outcome",
			posts:        []consumerGroupConsumerUnitReply{busyReply, failedReply},
			listReply:    listAbsent,
			wantSubstr:   []string{"unknown write outcome", "failedConsumerIds", "terraform import"},
			forbidSubstr: []string{"nothing was changed"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &consumerGroupConsumerUnitMock{
				posts: tc.posts,
				listHandler: func(call, pageNumber int) consumerGroupConsumerUnitReply {
					return tc.listReply
				},
			}
			r, schema, objType := newConsumerGroupConsumerUnitResource(t, mock)
			resp, diags := consumerGroupConsumerUnitCreate(t, r, schema, objType, "csg-group", "cs-target")
			if tc.wantState {
				if len(resp.Diagnostics) != 0 {
					t.Fatalf("unexpected diagnostics: %s", diags)
				}
				if resp.State.Raw.IsNull() {
					t.Fatalf("expected the confirmed state to be written")
				}
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected an error diagnostic, got diagnostics %q", diags)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("expected no state to be written, got %s", resp.State.Raw.String())
			}
			for _, part := range tc.wantSubstr {
				if !strings.Contains(diags, part) {
					t.Fatalf("expected diagnostics to contain %q, got %q", part, diags)
				}
			}
			for _, part := range tc.forbidSubstr {
				if strings.Contains(diags, part) {
					t.Fatalf("expected diagnostics not to contain %q, got %q", part, diags)
				}
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerReadNotFoundClassification(t *testing.T) {
	cases := []struct {
		name        string
		reply       consumerGroupConsumerUnitReply
		wantRemoved bool
	}{
		{
			name:  "HTTP 503 with literal code 404 keeps the state",
			reply: consumerGroupConsumerUnitReply{status: http.StatusServiceUnavailable, body: `{"code":"404","message":"backend unavailable"}`},
		},
		{
			name:  "HTTP 503 with record-not-found code keeps the state",
			reply: consumerGroupConsumerUnitReply{status: http.StatusServiceUnavailable, body: `{"code":"DatabaseError.RecordNotFound","message":"unavailable"}`},
		},
		{
			name:        "HTTP 404 with literal code 404 removes the state",
			reply:       consumerGroupConsumerUnitReply{status: http.StatusNotFound, body: `{"code":"404","message":"not found"}`},
			wantRemoved: true,
		},
		{
			name:        "HTTP 404 with consumer group absence code removes the state",
			reply:       consumerGroupConsumerUnitReply{status: http.StatusNotFound, body: `{"code":"NotFound.ConsumerGroupNotFound","message":"missing"}`},
			wantRemoved: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &consumerGroupConsumerUnitMock{
				listHandler: func(call, pageNumber int) consumerGroupConsumerUnitReply {
					return tc.reply
				},
			}
			r, schema, objType := newConsumerGroupConsumerUnitResource(t, mock)
			resp, diags := consumerGroupConsumerUnitRead(t, r, schema, objType, "csg-group", "cs-target")
			if tc.wantRemoved {
				if resp.Diagnostics.HasError() {
					t.Fatalf("unexpected error removing the state: %s", diags)
				}
				if !resp.State.Raw.IsNull() {
					t.Fatalf("expected the state to be removed, got %s", resp.State.Raw.String())
				}
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected an error keeping the state, got diagnostics %q", diags)
			}
			if resp.State.Raw.IsNull() {
				t.Fatalf("expected the state to be kept, got removed (diagnostics %s)", diags)
			}
		})
	}
}

func TestUnitApigConsumerGroupConsumerDescribeRescan(t *testing.T) {
	t.Run("second scan shrinking again fails the lookup", func(t *testing.T) {
		mock := &consumerGroupConsumerUnitMock{
			listHandler: func(call, pageNumber int) consumerGroupConsumerUnitReply {
				body := `{"code":"Ok","data":{"items":[{"consumerId":"cs-e"}],"totalSize":2,"pageSize":10}}`
				switch call {
				case 1:
					body = `{"code":"Ok","data":{"items":[{"consumerId":"cs-a"},{"consumerId":"cs-b"}],"totalSize":5,"pageSize":10}}`
				case 2:
					body = `{"code":"Ok","data":{"items":[{"consumerId":"cs-c"}],"totalSize":3,"pageSize":10}}`
				case 3:
					body = `{"code":"Ok","data":{"items":[{"consumerId":"cs-d"}],"totalSize":4,"pageSize":10}}`
				}
				return consumerGroupConsumerUnitReply{status: http.StatusOK, body: body}
			},
		}
		r, _, _ := newConsumerGroupConsumerUnitResource(t, mock)
		item, err := r.describeConsumerGroupConsumer(context.Background(), "csg-group", "cs-target", time.Second)
		if err == nil {
			t.Fatalf("expected an error when the listing shrinks during both scans, got item %v", item)
		}
		if !strings.Contains(err.Error(), "shrank") {
			t.Fatalf("expected the error to explain the shrinking listing, got %v", err)
		}
		if item != nil {
			t.Fatalf("expected no item, got %v", item)
		}
	})
	t.Run("stable absent listing reports absence", func(t *testing.T) {
		mock := &consumerGroupConsumerUnitMock{
			listHandler: func(call, pageNumber int) consumerGroupConsumerUnitReply {
				return consumerGroupConsumerUnitReply{status: http.StatusOK, body: `{"code":"Ok","data":{"items":[],"totalSize":0,"pageSize":50}}`}
			},
		}
		r, _, _ := newConsumerGroupConsumerUnitResource(t, mock)
		item, err := r.describeConsumerGroupConsumer(context.Background(), "csg-group", "cs-target", time.Second)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if item != nil {
			t.Fatalf("expected no item, got %v", item)
		}
	})
}
