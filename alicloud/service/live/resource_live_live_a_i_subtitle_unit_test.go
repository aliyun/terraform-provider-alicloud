package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
)

func TestUnitAliCloudLiveLiveAISubtitleCreateOutcomeUnknown(t *testing.T) {
	dialRefused := &url.Error{Op: "Post", URL: "https://live.cn-shanghai.aliyuncs.com/", Err: &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}}
	dnsFailure := &url.Error{Op: "Post", URL: "https://live.cn-shanghai.aliyuncs.com/", Err: &net.OpError{Op: "dial", Err: &net.DNSError{Err: "no such host", Name: "live.invalid"}}}
	dialTimeout := &url.Error{Op: "Post", URL: "https://live.cn-shanghai.aliyuncs.com/", Err: &net.OpError{Op: "dial", Err: context.DeadlineExceeded}}
	connectionReset := &url.Error{Op: "Post", URL: "https://live.cn-shanghai.aliyuncs.com/", Err: &net.OpError{Op: "read", Err: syscall.ECONNRESET}}

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "connection refused never sent the request", err: dialRefused, want: false},
		{name: "dns failure never sent the request", err: dnsFailure, want: false},
		{name: "connect timeout never sent the request", err: dialTimeout, want: false},
		{name: "wrapped dial failure never sent the request", err: errs.WrapComplexError(dialRefused, errors.New("wrapped"), "unit", 1), want: false},
		{name: "reset after the request was written is unknown", err: connectionReset, want: true},
		{name: "request that was never sent is definite", err: &errs.ComplexError{Cause: fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.DeadlineExceeded)}, want: false},
		{name: "explicit rejection is definite", err: &errs.ComplexError{Cause: fmt.Errorf("%w: status 400", tfclient.ErrRpcRejectedResponse)}, want: false},
		{name: "unreadable 5xx response is unknown", err: &errs.ComplexError{Cause: &tfclient.UnreadableResponseError{StatusCode: 502, Cause: tfclient.ErrUnreadableResponse}}, want: true},
		{name: "deadline exceeded in flight is unknown", err: &errs.ComplexError{Cause: context.DeadlineExceeded}, want: true},
		{name: "canceled in flight is unknown", err: &errs.ComplexError{Cause: context.Canceled}, want: true},
		{name: "5xx sdk error is unknown", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}}, want: true},
		{name: "503 sdk error is unknown", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("ServiceUnavailable"), StatusCode: tea.Int(503)}}, want: true},
		{name: "4xx sdk error is a rejection", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("InvalidParameter.Malformed"), StatusCode: tea.Int(400)}}, want: false},
		{name: "unactivated product is a rejection", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("LiveServiceNotFound"), StatusCode: tea.Int(400)}}, want: false},
		{name: "decodable 408 sdk error is unknown", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(408)}}, want: true},
		{name: "2xx business error is unknown", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(200)}}, want: true},
		{name: "action timeout business code is unknown", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("Action.Timeout"), StatusCode: tea.Int(400)}}, want: true},
		{name: "create timeout business code is unknown", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String("AddLiveAISubtitle.Timeout"), StatusCode: tea.Int(400)}}, want: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, liveAISubtitleCreateOutcomeUnknown(tt.err))
		})
	}
}

type liveAISubtitleUnitStub struct {
	mu      sync.Mutex
	calls   []map[string]string
	respond func(form map[string]string, w http.ResponseWriter)
}

func (s *liveAISubtitleUnitStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	form := make(map[string]string, len(r.Form))
	for key, values := range r.Form {
		if len(values) > 0 {
			form[key] = values[0]
		}
	}
	s.mu.Lock()
	s.calls = append(s.calls, form)
	respond := s.respond
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if respond != nil {
		respond(form, w)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
}

func (s *liveAISubtitleUnitStub) callsFor(action string) []map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]map[string]string, 0)
	for _, call := range s.calls {
		if call["Action"] == action {
			result = append(result, call)
		}
	}
	return result
}

func liveAISubtitleUnitClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building the credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("live", strings.TrimPrefix(server.URL, "http://"))
	clientConfig := config.Config{
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-shanghai",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	client, err := tfclient.NewClient(&clientConfig)
	if err != nil {
		t.Fatalf("building the client: %s", err)
	}
	return client
}

func liveAISubtitleUnitResource(t *testing.T, client *tfclient.AliyunClient) *liveAISubtitleResource {
	t.Helper()
	r := &liveAISubtitleResource{}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func liveAISubtitleUnitNullTimeouts() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	})}
}

func liveAISubtitleUnitTimeouts(create string) timeouts.Value {
	return timeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}, map[string]attr.Value{
		"create": types.StringValue(create),
		"read":   types.StringNull(),
		"update": types.StringNull(),
		"delete": types.StringNull(),
	})}
}

func liveAISubtitleUnitPage(items []map[string]interface{}, total *int) map[string]interface{} {
	raw := make([]interface{}, 0, len(items))
	for _, item := range items {
		raw = append(raw, item)
	}
	payload := map[string]interface{}{
		"RequestId":       "test-request-id",
		"SubtitleConfigs": map[string]interface{}{"SubtitleConfig": raw},
	}
	if total != nil {
		payload["Total"] = *total
	}
	return payload
}

func liveAISubtitleUnitItems(prefix, name string, count int) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, count)
	for index := 0; index < count; index++ {
		items = append(items, map[string]interface{}{
			"SubtitleId":   prefix + "-" + strconv.Itoa(index),
			"SubtitleName": name + "-" + strconv.Itoa(index),
		})
	}
	return items
}

func TestUnitAliCloudLiveLiveAISubtitleDescribePagination(t *testing.T) {
	ctx := context.Background()

	newServer := func(t *testing.T, handler func(form map[string]string, w http.ResponseWriter)) (*liveAISubtitleUnitStub, *httptest.Server) {
		t.Helper()
		stub := &liveAISubtitleUnitStub{respond: handler}
		server := httptest.NewServer(stub)
		t.Cleanup(server.Close)
		return stub, server
	}

	t.Run("a template on the first page is returned without scanning further pages", func(t *testing.T) {
		stub, server := newServer(t, func(form map[string]string, w http.ResponseWriter) {
			if form["PageNumber"] == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{{"SubtitleId": "sub-target", "SubtitleName": "target"}}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(liveAISubtitleUnitItems("other", "other", liveAISubtitlePageSize), nil))
		})
		object, err := liveAISubtitleDescribe(ctx, liveAISubtitleUnitClient(t, server), "sub-target")
		assert.NoError(t, err)
		if assert.NotNil(t, object) {
			assert.Equal(t, "sub-target", object["SubtitleId"])
		}
		assert.Len(t, stub.callsFor("DescribeLiveAISubtitle"), 1)
	})

	t.Run("a short page ends the listing and proves absence", func(t *testing.T) {
		stub, server := newServer(t, func(form map[string]string, w http.ResponseWriter) {
			if form["PageNumber"] == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(liveAISubtitleUnitItems("other", "other", 2), nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(liveAISubtitleUnitItems("other", "other", liveAISubtitlePageSize), nil))
		})
		object, err := liveAISubtitleDescribe(ctx, liveAISubtitleUnitClient(t, server), "sub-target")
		assert.NoError(t, err)
		assert.Nil(t, object)
		assert.Len(t, stub.callsFor("DescribeLiveAISubtitle"), 1)
	})

	t.Run("full pages continue until the template appears", func(t *testing.T) {
		full := liveAISubtitleUnitItems("other", "other", liveAISubtitlePageSize)
		stub, server := newServer(t, func(form map[string]string, w http.ResponseWriter) {
			if form["PageNumber"] == "2" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{{"SubtitleId": "sub-target", "SubtitleName": "target"}}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(full, nil))
		})
		object, err := liveAISubtitleDescribe(ctx, liveAISubtitleUnitClient(t, server), "sub-target")
		assert.NoError(t, err)
		if assert.NotNil(t, object) {
			assert.Equal(t, "sub-target", object["SubtitleId"])
		}
		assert.Len(t, stub.callsFor("DescribeLiveAISubtitle"), 2)
	})

	t.Run("full pages without a short final page are an incomplete scan error", func(t *testing.T) {
		full := liveAISubtitleUnitItems("sub", "name", liveAISubtitlePageSize)
		stub, server := newServer(t, func(_ map[string]string, w http.ResponseWriter) {
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(full, nil))
		})
		object, err := liveAISubtitleDescribe(ctx, liveAISubtitleUnitClient(t, server), "sub-target")
		assert.Nil(t, object)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "did not complete within")
		}
		assert.Len(t, stub.callsFor("DescribeLiveAISubtitle"), liveAISubtitleMaxPages)
	})

	t.Run("a malformed payload is an error instead of an absence", func(t *testing.T) {
		_, server := newServer(t, func(_ map[string]string, w http.ResponseWriter) {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "rid", "SubtitleConfigs": "oops"})
		})
		object, err := liveAISubtitleDescribe(ctx, liveAISubtitleUnitClient(t, server), "sub-target")
		assert.Nil(t, object)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "instead of an object")
		}
	})

	t.Run("a malformed item list is an error instead of an absence", func(t *testing.T) {
		_, server := newServer(t, func(_ map[string]string, w http.ResponseWriter) {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "rid", "SubtitleConfigs": map[string]interface{}{"SubtitleConfig": "oops"}})
		})
		object, err := liveAISubtitleDescribe(ctx, liveAISubtitleUnitClient(t, server), "sub-target")
		assert.Nil(t, object)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "instead of a list")
		}
	})

	t.Run("a malformed item is an error instead of an absence", func(t *testing.T) {
		_, server := newServer(t, func(_ map[string]string, w http.ResponseWriter) {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "rid", "SubtitleConfigs": map[string]interface{}{"SubtitleConfig": []interface{}{"oops"}}})
		})
		object, err := liveAISubtitleDescribe(ctx, liveAISubtitleUnitClient(t, server), "sub-target")
		assert.Nil(t, object)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "instead of an object")
		}
	})

	t.Run("a reported total ends the scan", func(t *testing.T) {
		total := 2
		_, server := newServer(t, func(_ map[string]string, w http.ResponseWriter) {
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(liveAISubtitleUnitItems("sub", "name", 2), &total))
		})
		items, err := liveAISubtitleList(ctx, liveAISubtitleUnitClient(t, server), map[string]interface{}{"SubtitleName": "sub"})
		assert.NoError(t, err)
		assert.Len(t, items, 2)
	})

	t.Run("a short page before the reported total is an error", func(t *testing.T) {
		total := 3
		_, server := newServer(t, func(_ map[string]string, w http.ResponseWriter) {
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(liveAISubtitleUnitItems("sub", "name", 1), &total))
		})
		items, err := liveAISubtitleList(ctx, liveAISubtitleUnitClient(t, server), map[string]interface{}{"SubtitleName": "sub"})
		assert.Nil(t, items)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "short page")
		}
	})

	t.Run("an empty page before the reported total is an error", func(t *testing.T) {
		total := 3
		_, server := newServer(t, func(_ map[string]string, w http.ResponseWriter) {
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, &total))
		})
		items, err := liveAISubtitleList(ctx, liveAISubtitleUnitClient(t, server), map[string]interface{}{"SubtitleName": "sub"})
		assert.Nil(t, items)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "empty page")
		}
	})
}

func TestUnitAliCloudLiveLiveAISubtitleMatchingTemplates(t *testing.T) {
	ctx := context.Background()
	request := map[string]interface{}{
		"SubtitleName":       "sub1",
		"SrcLanguage":        "zh-CN",
		"ShowSourceLan":      true,
		"MaxLines":           int64(2),
		"WordPerLine":        int64(20),
		"FontSizeNormalized": 0.037,
		"PositionNormalized": "[0.32,0.27]",
		"Width":              "1280",
	}
	matching := func(id string) map[string]interface{} {
		return map[string]interface{}{
			"SubtitleId":         id,
			"SubtitleName":       "sub1",
			"SrcLanguage":        "zh-CN",
			"ShowSourceLan":      1,
			"MaxLines":           2,
			"WordPerline":        20,
			"FontSizeNormalized": "0.037",
			"PositionNormalized": map[string]interface{}{"Position": []interface{}{0.32, 0.27}},
			"Width":              "1280",
		}
	}

	cases := []struct {
		name  string
		items []map[string]interface{}
		want  []string
	}{
		{
			name: "a pre-existing template with other attributes is not adopted",
			items: []map[string]interface{}{
				func() map[string]interface{} {
					item := matching("pre-existing")
					item["WordPerline"] = 30
					return item
				}(),
			},
			want: []string{},
		},
		{
			name:  "a unique matching template is adopted",
			items: []map[string]interface{}{matching("created-1")},
			want:  []string{"created-1"},
		},
		{
			name: "a matching template with another name is ignored",
			items: []map[string]interface{}{
				func() map[string]interface{} {
					item := matching("other-name")
					item["SubtitleName"] = "sub2"
					return item
				}(),
			},
			want: []string{},
		},
		{
			name:  "duplicate matching templates are reported for the caller to reject",
			items: []map[string]interface{}{matching("created-1"), matching("created-2")},
			want:  []string{"created-1", "created-2"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := &liveAISubtitleUnitStub{}
			stub.respond = func(form map[string]string, w http.ResponseWriter) {
				page, _ := strconv.Atoi(form["PageNumber"])
				if page == 1 {
					_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(tc.items, nil))
					return
				}
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
			}
			server := httptest.NewServer(stub)
			defer server.Close()
			candidates, err := liveAISubtitleMatchingTemplates(ctx, liveAISubtitleUnitClient(t, server), request)
			assert.NoError(t, err)
			ids := make([]string, 0, len(candidates))
			for _, candidate := range candidates {
				ids = append(ids, candidate["SubtitleId"].(string))
			}
			assert.Equal(t, tc.want, ids)
		})
	}
}

func TestUnitAliCloudLiveLiveAISubtitleCreateRecovery(t *testing.T) {
	ctx := context.Background()
	buildPlan := func(t *testing.T, r *liveAISubtitleResource, timeoutsValue timeouts.Value) (tfsdk.Plan, resource.SchemaResponse, tftypes.Object) {
		t.Helper()
		schemaResp := &resource.SchemaResponse{}
		r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
		if schemaResp.Diagnostics.HasError() {
			t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
		}
		objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
		if !ok {
			t.Fatal("the schema is not an object type")
		}
		planned := liveAISubtitleResourceModel{
			Id:                    types.StringNull(),
			Timeouts:              timeoutsValue,
			SubtitleId:            types.StringNull(),
			SubtitleName:          types.StringValue("sub1"),
			SrcLanguage:           types.StringValue("zh-CN"),
			DstLanguage:           types.StringNull(),
			FontColor:             types.StringNull(),
			FontName:              types.StringNull(),
			BgColor:               types.StringNull(),
			PositionNormalized:    types.ListValueMust(types.Float64Type, []attr.Value{types.Float64Value(0.32), types.Float64Value(0.27)}),
			ShowSourceLan:         types.BoolNull(),
			MaxLines:              types.Int64Null(),
			WordPerLine:           types.Int64Value(20),
			FontSizeNormalized:    types.Float64Value(0.037),
			BorderWidthNormalized: types.Float64Null(),
			BgWidthNormalized:     types.Float64Null(),
			Description:           types.StringNull(),
			Width:                 types.StringNull(),
			Height:                types.StringNull(),
		}
		plan := tfsdk.Plan{Schema: schemaResp.Schema}
		if diags := plan.Set(ctx, planned); diags.HasError() {
			t.Fatalf("building the create plan: %v", diags)
		}
		return plan, *schemaResp, objectType
	}
	runCreate := func(t *testing.T, r *liveAISubtitleResource, plan tfsdk.Plan, schemaResp resource.SchemaResponse, objectType tftypes.Object) *resource.CreateResponse {
		t.Helper()
		resp := &resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(ctx, resource.CreateRequest{Plan: plan, Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}}, resp)
		return resp
	}
	matchingItem := func(id string) map[string]interface{} {
		return map[string]interface{}{
			"SubtitleId":         id,
			"SubtitleName":       "sub1",
			"SrcLanguage":        "zh-CN",
			"WordPerline":        20,
			"FontSizeNormalized": "0.037",
			"PositionNormalized": map[string]interface{}{"Position": []interface{}{0.32, 0.27}},
		}
	}

	t.Run("a 500 outcome never adopts a pre-existing same-name template", func(t *testing.T) {
		preExisting := matchingItem("pre-existing")
		preExisting["WordPerline"] = 30
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["Action"] == "AddLiveAISubtitle" {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "server error", "RequestId": "rid"})
				return
			}
			if form["PageNumber"] == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{preExisting}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitNullTimeouts())
		resp := runCreate(t, r, plan, schemaResp, objectType)
		if assert.True(t, resp.Diagnostics.HasError(), "a pre-existing template must not be adopted as the create result") {
			assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "no template named \"sub1\" matches this configuration")
		}
		assert.True(t, resp.State.Raw.IsNull())
		assert.Len(t, stub.callsFor("AddLiveAISubtitle"), 1)
	})

	t.Run("a success without SubtitleId adopts a matching template with a warning", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["Action"] == "AddLiveAISubtitle" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "rid"})
				return
			}
			if form["PageNumber"] == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{matchingItem("created-1")}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitNullTimeouts())
		resp := runCreate(t, r, plan, schemaResp, objectType)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		if assert.Len(t, resp.Diagnostics.Warnings(), 1) {
			assert.Contains(t, resp.Diagnostics.Warnings()[0].Detail(), "adopted")
		}
		var state liveAISubtitleResourceModel
		if diags := resp.State.Get(ctx, &state); diags.HasError() {
			t.Fatalf("reading the created state: %v", diags)
		}
		assert.Equal(t, "created-1", state.Id.ValueString())
		assert.Equal(t, "created-1", state.SubtitleId.ValueString())
	})

	t.Run("a success without SubtitleId and no matching template is an error", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["Action"] == "AddLiveAISubtitle" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "rid"})
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitNullTimeouts())
		resp := runCreate(t, r, plan, schemaResp, objectType)
		if assert.True(t, resp.Diagnostics.HasError()) {
			detail := resp.Diagnostics.Errors()[0].Detail()
			assert.Contains(t, detail, "returned no usable SubtitleId")
			assert.Contains(t, detail, "no template named \"sub1\" matches this configuration")
		}
		assert.True(t, resp.State.Raw.IsNull())
	})

	t.Run("a dial failure is a definite rejection and never looks up templates", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		server := httptest.NewServer(stub)
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		server.Close()
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitNullTimeouts())
		resp := runCreate(t, r, plan, schemaResp, objectType)
		if assert.True(t, resp.Diagnostics.HasError()) {
			detail := resp.Diagnostics.Errors()[0].Detail()
			assert.Contains(t, detail, "AddLiveAISubtitle")
			assert.NotContains(t, detail, "looking up templates")
		}
		assert.Empty(t, stub.callsFor("DescribeLiveAISubtitle"))
	})

	t.Run("a decodable 408 outcome adopts a matching template", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["Action"] == "AddLiveAISubtitle" {
				w.WriteHeader(http.StatusRequestTimeout)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "gateway timeout", "RequestId": "test-request-id"})
				return
			}
			if form["PageNumber"] == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{matchingItem("created-408")}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitNullTimeouts())
		resp := runCreate(t, r, plan, schemaResp, objectType)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		if assert.Len(t, resp.Diagnostics.Warnings(), 1) {
			assert.Contains(t, resp.Diagnostics.Warnings()[0].Detail(), "adopted")
		}
		var state liveAISubtitleResourceModel
		if diags := resp.State.Get(ctx, &state); diags.HasError() {
			t.Fatalf("reading the created state: %v", diags)
		}
		assert.Equal(t, "created-408", state.Id.ValueString())
		assert.Len(t, stub.callsFor("AddLiveAISubtitle"), 1, "the non-idempotent create must not be retried")
	})

	t.Run("a 2xx business error outcome adopts a matching template", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["Action"] == "AddLiveAISubtitle" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "service busy", "RequestId": "test-request-id"})
				return
			}
			if form["PageNumber"] == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{matchingItem("created-200")}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitNullTimeouts())
		resp := runCreate(t, r, plan, schemaResp, objectType)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		if assert.Len(t, resp.Diagnostics.Warnings(), 1) {
			assert.Contains(t, resp.Diagnostics.Warnings()[0].Detail(), "adopted")
		}
		var state liveAISubtitleResourceModel
		if diags := resp.State.Get(ctx, &state); diags.HasError() {
			t.Fatalf("reading the created state: %v", diags)
		}
		assert.Equal(t, "created-200", state.Id.ValueString())
	})

	t.Run("recovery still adopts after the create deadline expired", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			w.Header().Set("Content-Type", "application/json")
			if r.Form.Get("Action") == "AddLiveAISubtitle" {
				<-r.Context().Done()
				return
			}
			if r.Form.Get("PageNumber") == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{matchingItem("created-timeout")}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}))
		defer server.Close()
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitTimeouts("100ms"))
		resp := runCreate(t, r, plan, schemaResp, objectType)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		if assert.NotEmpty(t, resp.Diagnostics.Warnings()) {
			assert.Contains(t, resp.Diagnostics.Warnings()[0].Detail(), "adopted")
		}
		var state liveAISubtitleResourceModel
		if diags := resp.State.Get(ctx, &state); diags.HasError() {
			t.Fatalf("reading the created state: %v", diags)
		}
		assert.Equal(t, "created-timeout", state.Id.ValueString())
	})

	t.Run("recovery confirms a template that appears after a delayed read", func(t *testing.T) {
		describes := 0
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["Action"] == "AddLiveAISubtitle" {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "server error", "RequestId": "test-request-id"})
				return
			}
			describes++
			if describes == 1 {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
				return
			}
			if form["PageNumber"] == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{matchingItem("created-delayed")}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitNullTimeouts())
		resp := runCreate(t, r, plan, schemaResp, objectType)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		var state liveAISubtitleResourceModel
		if diags := resp.State.Get(ctx, &state); diags.HasError() {
			t.Fatalf("reading the created state: %v", diags)
		}
		assert.Equal(t, "created-delayed", state.Id.ValueString())
	})

	t.Run("recovery stays within a small create timeout", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			w.Header().Set("Content-Type", "application/json")
			if r.Form.Get("Action") == "AddLiveAISubtitle" {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "server error", "RequestId": "rid"})
				return
			}
			select {
			case <-r.Context().Done():
			case <-time.After(1500 * time.Millisecond):
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
			}
		}))
		defer server.Close()
		r := liveAISubtitleUnitResource(t, liveAISubtitleUnitClient(t, server))
		plan, schemaResp, objectType := buildPlan(t, r, liveAISubtitleUnitTimeouts("300ms"))
		start := time.Now()
		resp := runCreate(t, r, plan, schemaResp, objectType)
		elapsed := time.Since(start)
		if assert.True(t, resp.Diagnostics.HasError()) {
			assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "looking up templates named")
		}
		assert.Less(t, elapsed, 1200*time.Millisecond, "the recovery lookup must share the create operation deadline")
	})
}

func TestUnitAliCloudLiveLiveAISubtitleDescriptionValidation(t *testing.T) {
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	(&liveAISubtitleResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	attribute, ok := schemaResp.Schema.Attributes["description"].(schema.StringAttribute)
	if !ok {
		t.Fatal("description is not a string attribute")
	}
	cases := []struct {
		name      string
		value     string
		wantError bool
	}{
		{name: "empty is rejected", value: "", wantError: true},
		{name: "one character is accepted", value: "a", wantError: false},
		{name: "128 ascii characters are accepted", value: strings.Repeat("a", 128), wantError: false},
		{name: "129 ascii characters are rejected", value: strings.Repeat("a", 129), wantError: true},
		{name: "128 chinese characters are accepted", value: strings.Repeat("字", 128), wantError: false},
		{name: "129 chinese characters are rejected", value: strings.Repeat("字", 129), wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := &validator.StringResponse{}
			for _, v := range attribute.Validators {
				v.ValidateString(ctx, validator.StringRequest{Path: path.Root("description"), ConfigValue: types.StringValue(tc.value)}, response)
			}
			assert.Equal(t, tc.wantError, response.Diagnostics.HasError())
		})
	}
}

func TestUnitAliCloudLiveLiveAISubtitleDescribeConfirmed(t *testing.T) {
	ctx := context.Background()

	t.Run("a present template is returned on the first read", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["PageNumber"] == "1" {
				_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{{"SubtitleId": "sub-1", "SubtitleName": "name"}}, nil))
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		object, err := liveAISubtitleDescribeConfirmed(ctx, liveAISubtitleUnitClient(t, server), "sub-1")
		assert.NoError(t, err)
		if assert.NotNil(t, object) {
			assert.Equal(t, "sub-1", object["SubtitleId"])
		}
	})

	t.Run("a refresh error is propagated", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(_ map[string]string, w http.ResponseWriter) {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidParameter", "Message": "bad request", "RequestId": "test-request-id"})
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		object, err := liveAISubtitleDescribeConfirmed(ctx, liveAISubtitleUnitClient(t, server), "sub-1")
		assert.Nil(t, object)
		assert.Error(t, err)
	})

	t.Run("consecutive absent reads confirm the template is gone", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(_ map[string]string, w http.ResponseWriter) {
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage(nil, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		object, err := liveAISubtitleDescribeConfirmed(ctx, liveAISubtitleUnitClient(t, server), "sub-1")
		assert.NoError(t, err)
		assert.Nil(t, object)
		assert.Len(t, stub.callsFor("DescribeLiveAISubtitle"), liveAISubtitleNotFoundConfirmCount)
	})

	t.Run("an exhausted operation budget is an error", func(t *testing.T) {
		expired, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
		defer cancel()
		object, err := liveAISubtitleDescribeConfirmed(expired, nil, "sub-1")
		assert.Nil(t, object)
		assert.Error(t, err)
	})
}

func TestUnitAliCloudLiveLiveAISubtitleActionTimeoutRetries(t *testing.T) {
	ctx := context.Background()

	t.Run("read paths retry a decodable 408", func(t *testing.T) {
		calls := 0
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["Action"] != "DescribeLiveAISubtitle" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
				return
			}
			calls++
			if calls == 1 {
				w.WriteHeader(http.StatusRequestTimeout)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "gateway timeout", "RequestId": "test-request-id"})
				return
			}
			_ = json.NewEncoder(w).Encode(liveAISubtitleUnitPage([]map[string]interface{}{{"SubtitleId": "sub-1", "SubtitleName": "name"}}, nil))
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		object, err := liveAISubtitleDescribe(ctx, liveAISubtitleUnitClient(t, server), "sub-1")
		assert.NoError(t, err)
		if assert.NotNil(t, object) {
			assert.Equal(t, "sub-1", object["SubtitleId"])
		}
		assert.Len(t, stub.callsFor("DescribeLiveAISubtitle"), 2)
	})

	t.Run("idempotent writes retry a decodable 408", func(t *testing.T) {
		calls := 0
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			if form["Action"] != "UpdateLiveAISubtitle" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
				return
			}
			calls++
			if calls == 1 {
				w.WriteHeader(http.StatusRequestTimeout)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "gateway timeout", "RequestId": "test-request-id"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		_, err := liveAISubtitleRpcWriteIdempotent(ctx, liveAISubtitleUnitClient(t, server), "UpdateLiveAISubtitle", map[string]interface{}{"SubtitleId": "sub-1"})
		assert.NoError(t, err)
		assert.Len(t, stub.callsFor("UpdateLiveAISubtitle"), 2)
	})

	t.Run("the non-idempotent create does not retry a decodable 408", func(t *testing.T) {
		stub := &liveAISubtitleUnitStub{}
		stub.respond = func(form map[string]string, w http.ResponseWriter) {
			w.WriteHeader(http.StatusRequestTimeout)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "gateway timeout", "RequestId": "test-request-id"})
		}
		server := httptest.NewServer(stub)
		defer server.Close()
		_, err := liveAISubtitleRpcWriteOnce(ctx, liveAISubtitleUnitClient(t, server), "AddLiveAISubtitle", map[string]interface{}{"SubtitleName": "sub1"})
		assert.Error(t, err)
		assert.Len(t, stub.callsFor("AddLiveAISubtitle"), 1)
	})
}
