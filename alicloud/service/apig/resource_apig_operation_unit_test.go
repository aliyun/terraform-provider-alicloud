package apig

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	testresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	plancheck "github.com/hashicorp/terraform-plugin-testing/plancheck"
	testterraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

func newOperationUnitClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return client
}

func TestUnitApigOperationNotFoundClassification(t *testing.T) {
	wrap := func(err error) error {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "api-1:op-1", "/v1/http-apis/api-1/operations/op-1", errs.AlibabaCloudSdkGoERROR)
	}
	coded := wrap(&tea.SDKError{Code: tea.String(operationRecordNotFound), Message: tea.String("not found")})
	prefixed := wrap(&tea.SDKError{Code: tea.String("Error." + operationRecordNotFound), Message: tea.String("not found")})
	notFound404 := wrap(&tea.SDKError{Code: tea.String("NotFound"), Message: tea.String("code: 404, not found"), StatusCode: tea.Int(404)})
	forbidden := wrap(&tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("code: 403, forbidden"), StatusCode: tea.Int(403)})
	forbiddenWithNotFoundText := wrap(&tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("code: 403, resource NotFound hidden"), StatusCode: tea.Int(403)})
	badRequestWithNotFoundText := wrap(&tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("NotFound"), StatusCode: tea.Int(400)})

	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"RecordNotFound code", coded, true},
		{"Error-prefixed RecordNotFound code", prefixed, true},
		{"generic 404 is an absence", notFound404, true},
		{"403 is not an absence", forbidden, false},
		{"403 mentioning NotFound is not an absence", forbiddenWithNotFoundText, false},
		{"400 mentioning NotFound is not an absence", badRequestWithNotFoundText, false},
		{"nil error", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isOperationNotFound(tc.err); got != tc.want {
				t.Errorf("isOperationNotFound() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitApigOperationResponseError(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
		wantCode string
	}{
		{"absent code is tolerated", map[string]interface{}{"data": map[string]interface{}{}}, ""},
		{"Ok code succeeds", map[string]interface{}{"code": "Ok", "message": "success"}, ""},
		{"business error code fails even with empty message", map[string]interface{}{"code": "Conflict.OperationNameDuplicated", "message": ""}, "Conflict.OperationNameDuplicated"},
		{"business error code fails without message", map[string]interface{}{"code": "APIG.ErrorCode.InternalError"}, "APIG.ErrorCode.InternalError"},
		{"upper-case Code key is read", map[string]interface{}{"Code": "InvalidParameter", "Message": "bad"}, "InvalidParameter"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := operationResponseError(tc.response)
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("operationResponseError() = %v, want nil", err)
				}
				return
			}
			var teaErr *tea.SDKError
			if !stderrors.As(err, &teaErr) {
				t.Fatalf("operationResponseError() = %v, want *tea.SDKError", err)
			}
			if got := tea.StringValue(teaErr.Code); got != tc.wantCode {
				t.Fatalf("operationResponseError() code = %q, want %q", got, tc.wantCode)
			}
		})
	}

	t.Run("transient contract code is classified as a server 5xx in a 2xx body", func(t *testing.T) {
		err := operationResponseError(map[string]interface{}{"code": operationTransientErrorCode, "message": ""})
		if got := helper.ClassifyRetryError(err, nil); got != helper.RetryClassServer5xx {
			t.Fatalf("ClassifyRetryError() = %v, want %v", got, helper.RetryClassServer5xx)
		}
		if !operationCreateOutcomeUnknown(err) {
			t.Fatal("operationCreateOutcomeUnknown() = false, want true for the transient contract code")
		}
	})
}

func operationUnitMockList(t *testing.T, enable, code, content attr.Value) types.List {
	t.Helper()
	object, diags := types.ObjectValue(operationMockAttrTypes, map[string]attr.Value{
		"enable":           enable,
		"response_code":    code,
		"response_content": content,
	})
	if diags.HasError() {
		t.Fatalf("types.ObjectValue() diagnostics: %v", diags)
	}
	list, diags := types.ListValue(operationMockObjectType, []attr.Value{object})
	if diags.HasError() {
		t.Fatalf("types.ListValue() diagnostics: %v", diags)
	}
	return list
}

func operationUnitPlan(mock types.List) *operationResourceModel {
	return &operationResourceModel{
		HttpApiId:     types.StringValue("api-1"),
		OperationName: types.StringValue("GetUser"),
		Method:        types.StringValue("GET"),
		Path:          types.StringValue("/users"),
		Description:   types.StringNull(),
		Mock:          mock,
	}
}

func TestUnitApigOperationUpdateBodyMockClear(t *testing.T) {
	configuredMock := operationUnitMockList(t, types.BoolValue(true), types.Int64Value(200), types.StringValue(`{"code":200}`))
	stateWithMock := operationUnitPlan(configuredMock)
	stateWithMock.Description = types.StringValue("old description")

	t.Run("removing the mock block sends an explicit null mock", func(t *testing.T) {
		plan := operationUnitPlan(types.ListNull(operationMockObjectType))
		body, err := operationUpdateBody(plan, stateWithMock)
		if err != nil {
			t.Fatalf("operationUpdateBody() error = %v", err)
		}
		raw, ok := body["mock"]
		if !ok {
			t.Fatalf("operationUpdateBody() omitted mock when removing the block: %v", body)
		}
		if raw != nil {
			t.Fatalf("operationUpdateBody() mock = %#v, want explicit null", raw)
		}
		if got, _ := body["description"].(string); got != "" {
			t.Fatalf("operationUpdateBody() description = %#v, want empty string", body["description"])
		}
	})

	t.Run("an update without any mock sends an explicit null mock and clears description", func(t *testing.T) {
		plan := operationUnitPlan(types.ListNull(operationMockObjectType))
		stateWithoutMock := operationUnitPlan(types.ListNull(operationMockObjectType))
		body, err := operationUpdateBody(plan, stateWithoutMock)
		if err != nil {
			t.Fatalf("operationUpdateBody() error = %v", err)
		}
		raw, ok := body["mock"]
		if !ok {
			t.Fatalf("operationUpdateBody() omitted mock without a mock in plan or state: %v", body)
		}
		if raw != nil {
			t.Fatalf("operationUpdateBody() mock = %#v, want explicit null", raw)
		}
		if got, ok := body["description"].(string); !ok || got != "" {
			t.Fatalf("operationUpdateBody() description = %#v, want explicit empty string", body["description"])
		}
	})

	t.Run("a configured mock is sent member by member", func(t *testing.T) {
		plan := operationUnitPlan(configuredMock)
		body, err := operationUpdateBody(plan, stateWithMock)
		if err != nil {
			t.Fatalf("operationUpdateBody() error = %v", err)
		}
		raw, ok := body["mock"].(map[string]interface{})
		if !ok {
			t.Fatalf("operationUpdateBody() mock = %#v, want object", body["mock"])
		}
		if raw["enable"] != true || raw["responseCode"] != int64(200) || raw["responseContent"] != `{"code":200}` {
			t.Fatalf("operationUpdateBody() mock = %#v", raw)
		}
	})
}

func TestUnitApigOperationCreateRequestBodyMock(t *testing.T) {
	t.Run("minimal create omits mock", func(t *testing.T) {
		body, err := operationRequestBody(operationUnitPlan(types.ListNull(operationMockObjectType)))
		if err != nil {
			t.Fatalf("operationRequestBody() error = %v", err)
		}
		if _, ok := body["mock"]; ok {
			t.Fatalf("operationRequestBody() sent mock = %#v for a minimal plan", body["mock"])
		}
	})

	t.Run("configured mock is sent", func(t *testing.T) {
		mock := operationUnitMockList(t, types.BoolValue(false), types.Int64Value(201), types.StringValue("ok"))
		body, err := operationRequestBody(operationUnitPlan(mock))
		if err != nil {
			t.Fatalf("operationRequestBody() error = %v", err)
		}
		raw, ok := body["mock"].(map[string]interface{})
		if !ok || raw["enable"] != false || raw["responseCode"] != int64(201) || raw["responseContent"] != "ok" {
			t.Fatalf("operationRequestBody() mock = %#v", body["mock"])
		}
	})

	t.Run("incomplete mock is rejected instead of silently omitting it", func(t *testing.T) {
		mock := operationUnitMockList(t, types.BoolUnknown(), types.Int64Unknown(), types.StringUnknown())
		if _, err := operationRequestBody(operationUnitPlan(mock)); err == nil {
			t.Fatal("operationRequestBody() error = nil, want an error for an unresolved mock element")
		}
	})
}

func TestUnitApigOperationObjectMatchesPlanMock(t *testing.T) {
	baseObject := func(mock interface{}) map[string]interface{} {
		object := map[string]interface{}{
			"name":   "GetUser",
			"method": "GET",
			"path":   "/users",
		}
		if mock != nil {
			object["mock"] = mock
		}
		return object
	}

	t.Run("absent, empty and populated remote mocks", func(t *testing.T) {
		plan := operationUnitPlan(types.ListNull(operationMockObjectType))
		if !operationObjectMatchesPlan(baseObject(nil), plan) {
			t.Fatal("remote without mock must match a plan without mock")
		}
		if !operationObjectMatchesPlan(baseObject(map[string]interface{}{}), plan) {
			t.Fatal("an empty remote mock object must be treated as no mock")
		}
		if operationObjectMatchesPlan(baseObject(map[string]interface{}{"enable": true, "responseCode": float64(200), "responseContent": "x"}), plan) {
			t.Fatal("a populated remote mock must not match a plan without mock")
		}
	})

	t.Run("known plan members are compared strictly", func(t *testing.T) {
		mock := operationUnitMockList(t, types.BoolValue(true), types.Int64Value(200), types.StringValue("x"))
		plan := operationUnitPlan(mock)
		if !operationObjectMatchesPlan(baseObject(map[string]interface{}{"enable": true, "responseCode": float64(200), "responseContent": "x"}), plan) {
			t.Fatal("matching remote mock must match")
		}
		if operationObjectMatchesPlan(baseObject(map[string]interface{}{"enable": false, "responseCode": float64(200), "responseContent": "x"}), plan) {
			t.Fatal("a different enable value must not match")
		}
		if operationObjectMatchesPlan(baseObject(map[string]interface{}{"enable": true, "responseCode": float64(200)}), plan) {
			t.Fatal("a remote mock missing responseContent must not match a known planned value")
		}
	})

	t.Run("null or unknown plan members are skipped without panicking", func(t *testing.T) {
		mock := operationUnitMockList(t, types.BoolNull(), types.Int64Value(200), types.StringUnknown())
		plan := operationUnitPlan(mock)
		remote := baseObject(map[string]interface{}{"enable": false, "responseCode": float64(200), "responseContent": "anything"})
		if !operationObjectMatchesPlan(remote, plan) {
			t.Fatal("the known responseCode member matches and unknown members must be skipped")
		}
		remoteWrongCode := baseObject(map[string]interface{}{"enable": false, "responseCode": float64(500), "responseContent": "anything"})
		if operationObjectMatchesPlan(remoteWrongCode, plan) {
			t.Fatal("a mismatching known responseCode must still fail the comparison")
		}
	})

	t.Run("configured mock requires a remote mock even when plan members are unknown", func(t *testing.T) {
		mock := operationUnitMockList(t, types.BoolNull(), types.Int64Null(), types.StringUnknown())
		plan := operationUnitPlan(mock)
		if operationObjectMatchesPlan(baseObject(nil), plan) {
			t.Fatal("a configured mock must require a remote mock object")
		}
		if !operationObjectMatchesPlan(baseObject(map[string]interface{}{"enable": true}), plan) {
			t.Fatal("all-unknown members are skipped and an existing remote mock matches")
		}
	})

	t.Run("wrongly typed remote mock member does not panic", func(t *testing.T) {
		mock := operationUnitMockList(t, types.BoolValue(true), types.Int64Value(200), types.StringValue("x"))
		plan := operationUnitPlan(mock)
		remote := baseObject(map[string]interface{}{"enable": "true", "responseCode": "200", "responseContent": "x"})
		if operationObjectMatchesPlan(remote, plan) {
			t.Fatal("a wrongly typed enable value must not match")
		}
	})
}

func TestUnitApigOperationMockToListEmptyObject(t *testing.T) {
	ctx := context.Background()
	for _, raw := range []interface{}{nil, map[string]interface{}{}} {
		list, diags := operationMockToList(ctx, raw, types.ListNull(operationMockObjectType))
		if diags.HasError() {
			t.Fatalf("operationMockToList(%#v) diagnostics: %v", raw, diags)
		}
		if !list.IsNull() || len(list.Elements()) != 0 {
			t.Fatalf("operationMockToList(%#v) = %v, want null list", raw, list)
		}
	}
}

func TestUnitApigOperationCreateOutcomeUnknown(t *testing.T) {
	var target struct{ N int }
	syntaxErr := json.Unmarshal([]byte("{"), &target)
	typeErr := json.Unmarshal([]byte(`{"N":"x"}`), &target)
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"credential lookup failure was never dispatched", fmt.Errorf("get credential failed. Error: %v", stderrors.New("no credential")), false},
		{"client construction failure was never dispatched", fmt.Errorf("unable to initialize the APIG api client: %v", stderrors.New("bad config")), false},
		{"endpoint resolution failure was never dispatched", stderrors.New("cannot resolve endpoint for apig"), false},
		{"proxy configuration failure was never dispatched", stderrors.New("invalid proxy url"), false},
		{"context deadline exceeded", context.DeadlineExceeded, true},
		{"context canceled", context.Canceled, true},
		{"wrapped context deadline exceeded", fmt.Errorf("call failed: %w", context.DeadlineExceeded), true},
		{"sdk client timeout", sdkerrors.NewClientError(sdkerrors.TimeoutErrorCode, "timeout", nil), true},
		{"sdk client non-timeout", sdkerrors.NewClientError("InvalidParameter", "bad param", nil), false},
		{"tea 500", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500"), StatusCode: tea.Int(500)}, true},
		{"tea 503", &tea.SDKError{Code: tea.String("ServiceUnavailable"), StatusCode: tea.Int(503)}, true},
		{"tea throttling rejection was not executed", &tea.SDKError{Code: tea.String("Throttling"), StatusCode: tea.Int(429)}, false},
		{"tea 408", &tea.SDKError{Code: tea.String("RequestTimeout"), StatusCode: tea.Int(408)}, true},
		{"tea 409 conflict is a definite verdict", &tea.SDKError{Code: tea.String("Conflict.OperationNameDuplicated"), Message: tea.String("code: 409"), StatusCode: tea.Int(409)}, false},
		{"tea 400 is a definite verdict", &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("code: 400"), StatusCode: tea.Int(400)}, false},
		{"wrapped tea 500", fmt.Errorf("request failed: %w", &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}), true},
		{"tea client timeout message", &tea.SDKError{Code: tea.String("Timeout"), Message: tea.String("Client.Timeout exceeded while awaiting headers")}, true},
		{"tea timeout code without status", &tea.SDKError{Code: tea.String("SocketTimeout.Exception"), Message: tea.String("socket timeout")}, true},
		{"server error 500", sdkerrors.NewServerError(500, `{"Code":"InternalError","Message":"internal"}`, ""), true},
		{"server error 409", sdkerrors.NewServerError(409, `{"Code":"Conflict","Message":"conflict"}`, ""), false},
		{"transport url error", &url.Error{Op: "Post", URL: "https://apig.example.com/v1", Err: stderrors.New("connection reset by peer")}, true},
		{"proxy parse url error was never dispatched", &url.Error{Op: "parse", URL: "http://%zz", Err: stderrors.New("invalid URL escape")}, false},
		{"proxy skip lookup url error was never dispatched", fmt.Errorf("resolve proxy: %w", &url.Error{Op: "parse", URL: "http://proxy", Err: stderrors.New("bad proxy")}), false},
		{"transport post failure message", stderrors.New(`Post "https://apig.example.com/v1": dial tcp: connection reset`), true},
		{"json syntax error after response", syntaxErr, true},
		{"json unmarshal type error after response", typeErr, true},
		{"truncated response body", io.ErrUnexpectedEOF, true},
		{"empty response body", io.EOF, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := operationCreateOutcomeUnknown(tc.err); got != tc.want {
				t.Errorf("operationCreateOutcomeUnknown(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitApigOperationFallbackParentAbsent(t *testing.T) {
	t.Run("authoritative parent absence is reported as absent", func(t *testing.T) {
		calls := 0
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{Code: tea.String(operationRecordNotFound), Message: tea.String("not found"), StatusCode: tea.Int(404)}
		}
		absent, err := operationFallbackParentAbsent(context.Background(), fetch, time.Second)
		if err != nil || !absent {
			t.Fatalf("operationFallbackParentAbsent() = (%v, %v), want (true, nil)", absent, err)
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
	})

	t.Run("a successful list does not prove absence", func(t *testing.T) {
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			return map[string]interface{}{"data": map[string]interface{}{"items": []interface{}{}, "totalSize": 0}}, nil
		}
		absent, err := operationFallbackParentAbsent(context.Background(), fetch, time.Second)
		if err != nil || absent {
			t.Fatalf("operationFallbackParentAbsent() = (%v, %v), want (false, nil)", absent, err)
		}
	})

	t.Run("terminal 403 fails fast and is not absence", func(t *testing.T) {
		calls := 0
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("code: 403, forbidden"), StatusCode: tea.Int(403)}
		}
		start := time.Now()
		absent, err := operationFallbackParentAbsent(context.Background(), fetch, 8*time.Second)
		if err == nil || absent {
			t.Fatalf("operationFallbackParentAbsent() = (%v, %v), want (false, error)", absent, err)
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Fatalf("terminal error took %s, want immediate failure", elapsed)
		}
	})

	t.Run("expired deadline issues no list call", func(t *testing.T) {
		calls := 0
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"data": map[string]interface{}{"items": []interface{}{}}}, nil
		}
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		absent, err := operationFallbackParentAbsent(ctx, fetch, time.Second)
		if err == nil || absent {
			t.Fatalf("operationFallbackParentAbsent() = (%v, %v), want (false, error)", absent, err)
		}
		if calls != 0 {
			t.Fatalf("calls = %d, want 0", calls)
		}
	})

	t.Run("zero timeout fails without issuing a list call", func(t *testing.T) {
		calls := 0
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"data": map[string]interface{}{"items": []interface{}{}}}, nil
		}
		absent, err := operationFallbackParentAbsent(context.Background(), fetch, 0)
		if err == nil || absent {
			t.Fatalf("operationFallbackParentAbsent() = (%v, %v), want (false, error)", absent, err)
		}
		if calls != 0 {
			t.Fatalf("calls = %d, want 0", calls)
		}
	})

	t.Run("cancelled context fails and is not absence", func(t *testing.T) {
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			return map[string]interface{}{"data": map[string]interface{}{"items": []interface{}{}}}, nil
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		absent, err := operationFallbackParentAbsent(ctx, fetch, time.Second)
		if err == nil || absent {
			t.Fatalf("operationFallbackParentAbsent() = (%v, %v), want (false, error)", absent, err)
		}
	})

	t.Run("operation timeout bounds the list read", func(t *testing.T) {
		block := make(chan struct{})
		t.Cleanup(func() { close(block) })
		fetch := func(map[string]*string) (map[string]interface{}, error) {
			<-block
			return map[string]interface{}{"data": map[string]interface{}{"items": []interface{}{}}}, nil
		}
		start := time.Now()
		absent, err := operationFallbackParentAbsent(context.Background(), fetch, 60*time.Millisecond)
		if err == nil || absent {
			t.Fatalf("operationFallbackParentAbsent() = (%v, %v), want (false, error)", absent, err)
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("operationFallbackParentAbsent ran %s with a 60ms budget", elapsed)
		}
	})
}

func TestUnitApigOperationFallbackStateNormalizesUnknownValues(t *testing.T) {
	plan := operationUnitPlan(operationUnitMockList(t, types.BoolUnknown(), types.Int64Unknown(), types.StringUnknown()))
	plan.Description = types.StringUnknown()
	fallback := operationFallbackState(plan, "api-1", "", "cn-hangzhou", plan.Timeouts)
	if fallback.Id.ValueString() != "api-1:" || !fallback.OperationId.IsNull() {
		t.Fatalf("fallback id/operation_id = %q/%v, want api-1:/null", fallback.Id.ValueString(), fallback.OperationId)
	}
	if !fallback.CreateTime.IsNull() || fallback.CreateTime.IsUnknown() {
		t.Fatalf("fallback create_time = %v, want null until a server response provides it", fallback.CreateTime)
	}
	if !fallback.Description.IsNull() || fallback.Description.IsUnknown() {
		t.Fatalf("fallback description = %v, want null for an omitted unknown value", fallback.Description)
	}
	if !fallback.Mock.IsNull() || fallback.Mock.IsUnknown() {
		t.Fatalf("fallback mock = %v, want null", fallback.Mock)
	}
	for name, value := range map[string]attr.Value{
		"http_api_id":    fallback.HttpApiId,
		"operation_name": fallback.OperationName,
		"method":         fallback.Method,
		"path":           fallback.Path,
		"region_id":      fallback.RegionId,
	} {
		if value.IsNull() || value.IsUnknown() {
			t.Fatalf("fallback %s = %v, want a known value", name, value)
		}
	}
	httpApiId, operationId, err := operationParseStateId(fallback.Id.ValueString())
	if err != nil || httpApiId != "api-1" || operationId != "" {
		t.Fatalf("operationParseStateId() = (%q, %q, %v), want (api-1, \"\", nil)", httpApiId, operationId, err)
	}
	if _, _, err := operationParseId(fallback.Id.ValueString()); err == nil {
		t.Fatal("operationParseId() accepted a fallback id without an operation id")
	}
}

func TestUnitApigOperationCreateRequestBodyRejectsUnknownValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*operationResourceModel)
	}{
		{"unknown http_api_id", func(p *operationResourceModel) { p.HttpApiId = types.StringUnknown() }},
		{"unknown operation_name", func(p *operationResourceModel) { p.OperationName = types.StringUnknown() }},
		{"unknown method", func(p *operationResourceModel) { p.Method = types.StringUnknown() }},
		{"unknown path", func(p *operationResourceModel) { p.Path = types.StringUnknown() }},
		{"null operation_name", func(p *operationResourceModel) { p.OperationName = types.StringNull() }},
		{"unknown mock list", func(p *operationResourceModel) { p.Mock = types.ListUnknown(operationMockObjectType) }},
		{"unknown mock element", func(p *operationResourceModel) {
			p.Mock = types.ListValueMust(operationMockObjectType, []attr.Value{types.ObjectUnknown(operationMockAttrTypes)})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := operationUnitPlan(types.ListNull(operationMockObjectType))
			tc.mutate(plan)
			if _, err := operationRequestBody(plan); err == nil {
				t.Fatal("operationRequestBody() error = nil, want an error")
			}
		})
	}
}

func TestUnitApigOperationUpdateBodyUnknownKeepsRemote(t *testing.T) {
	configuredMock := operationUnitMockList(t, types.BoolValue(true), types.Int64Value(200), types.StringValue(`{"code":200}`))
	state := operationUnitPlan(configuredMock)
	state.Description = types.StringValue("remote description")
	plan := operationUnitPlan(types.ListUnknown(operationMockObjectType))
	plan.Description = types.StringUnknown()

	body, err := operationUpdateBody(plan, state)
	if err != nil {
		t.Fatalf("operationUpdateBody() error = %v", err)
	}
	if _, ok := body["description"]; ok {
		t.Fatalf("operationUpdateBody() sent description = %#v for an unknown plan value", body["description"])
	}
	if _, ok := body["mock"]; ok {
		t.Fatalf("operationUpdateBody() sent mock = %#v for an unknown plan value", body["mock"])
	}
}

func TestUnitApigOperationObjectMatchesPlanUnknownSkips(t *testing.T) {
	if !operationObjectMatchesPlan(map[string]interface{}{
		"name": "GetUser", "method": "GET", "path": "/users",
		"description": "remote description",
		"mock":        map[string]interface{}{"enable": true},
	}, &operationResourceModel{
		OperationName: types.StringValue("GetUser"),
		Method:        types.StringValue("GET"),
		Path:          types.StringValue("/users"),
		Description:   types.StringUnknown(),
		Mock:          types.ListUnknown(operationMockObjectType),
	}) {
		t.Fatal("unknown plan description/mock must skip those comparisons and match")
	}
}

func TestUnitApigOperationUpdateClearedFieldsWaiterStrict(t *testing.T) {
	plan := operationUnitPlan(types.ListNull(operationMockObjectType))
	drifted := map[string]interface{}{
		"name":        "GetUser",
		"method":      "GET",
		"path":        "/users",
		"description": "manual drift",
		"mock":        map[string]interface{}{"enable": true, "responseCode": float64(200), "responseContent": "x"},
	}
	cleared := map[string]interface{}{
		"name":        "GetUser",
		"method":      "GET",
		"path":        "/users",
		"description": "",
	}

	if operationObjectMatchesPlan(drifted, plan) {
		t.Fatal("a read-back that still shows the old description and mock must be pending convergence")
	}
	if !operationObjectMatchesPlan(cleared, plan) {
		t.Fatal("a read-back with description and mock cleared must match")
	}

	descriptionOnly := map[string]interface{}{
		"name":        "GetUser",
		"method":      "GET",
		"path":        "/users",
		"description": "stale description",
	}
	if operationObjectMatchesPlan(descriptionOnly, plan) {
		t.Fatal("a stale description must be pending convergence even when the mock is already clear")
	}
	mockOnly := map[string]interface{}{
		"name":   "GetUser",
		"method": "GET",
		"path":   "/users",
		"mock":   map[string]interface{}{"enable": true, "responseCode": float64(200), "responseContent": "x"},
	}
	if operationObjectMatchesPlan(mockOnly, plan) {
		t.Fatal("a stale mock must be pending convergence even when the description is already clear")
	}
}

func TestUnitApigOperationWriteTrackerOutcome(t *testing.T) {
	if maybeApplied, err := (&operationWriteTracker{}).outcome(); maybeApplied || err != nil {
		t.Fatalf("fresh tracker outcome = (%v, %v), want (false, nil)", maybeApplied, err)
	}

	t.Run("cancelled context before sending is not maybe applied", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		var tracker operationWriteTracker
		if err := tracker.beginAttempt(ctx); err == nil {
			t.Fatal("beginAttempt() error = nil, want the context error")
		}
		maybeApplied, err := tracker.outcome()
		if maybeApplied {
			t.Fatal("outcome() maybeApplied = true, want false when the request was never sent")
		}
		if !stderrors.Is(err, context.Canceled) {
			t.Fatalf("outcome() error = %v, want context.Canceled", err)
		}
	})

	t.Run("sent attempt with a definite rejection is not maybe applied", func(t *testing.T) {
		var tracker operationWriteTracker
		if err := tracker.beginAttempt(context.Background()); err != nil {
			t.Fatalf("beginAttempt() error = %v", err)
		}
		throttled := &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("throttled"), StatusCode: tea.Int(429)}
		tracker.finish(throttled)
		maybeApplied, err := tracker.outcome()
		if maybeApplied || err == nil {
			t.Fatalf("outcome() = (%v, %v), want (false, definite error)", maybeApplied, err)
		}
	})

	t.Run("sent attempt with an unknown outcome is maybe applied", func(t *testing.T) {
		var tracker operationWriteTracker
		if err := tracker.beginAttempt(context.Background()); err != nil {
			t.Fatalf("beginAttempt() error = %v", err)
		}
		tracker.finish(&tea.SDKError{Code: tea.String(operationTransientErrorCode), StatusCode: tea.Int(500)})
		maybeApplied, err := tracker.outcome()
		if !maybeApplied || err != nil {
			t.Fatalf("outcome() = (%v, %v), want (true, nil)", maybeApplied, err)
		}
	})

	t.Run("abandoned in-flight sent attempt is maybe applied", func(t *testing.T) {
		var tracker operationWriteTracker
		if err := tracker.beginAttempt(context.Background()); err != nil {
			t.Fatalf("beginAttempt() error = %v", err)
		}
		maybeApplied, err := tracker.outcome()
		if !maybeApplied || err != nil {
			t.Fatalf("outcome() = (%v, %v), want (true, nil) while the attempt is in flight", maybeApplied, err)
		}
	})
}

func TestUnitApigOperationDescribeOperationNotFound(t *testing.T) {
	ctx := context.Background()
	t.Run("RecordNotFound error becomes absent", func(t *testing.T) {
		fetch := func(string, map[string]*string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{Code: tea.String(operationRecordNotFound), Message: tea.String("not found"), StatusCode: tea.Int(404)}
		}
		object, err := describeOperation(ctx, fetch, "api-1", "op-1", time.Second)
		if err != nil {
			t.Fatalf("describeOperation() error = %v, want nil", err)
		}
		if object != nil {
			t.Fatalf("describeOperation() = %v, want nil object", object)
		}
	})
	t.Run("plain 404 becomes absent", func(t *testing.T) {
		fetch := func(string, map[string]*string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{Code: tea.String("NotFound"), Message: tea.String("not found"), StatusCode: tea.Int(404)}
		}
		object, err := describeOperation(ctx, fetch, "api-1", "op-1", time.Second)
		if err != nil || object != nil {
			t.Fatalf("describeOperation() = (%v, %v), want (nil, nil)", object, err)
		}
	})
	t.Run("response body RecordNotFound becomes absent", func(t *testing.T) {
		fetch := func(string, map[string]*string) (map[string]interface{}, error) {
			return map[string]interface{}{"code": operationRecordNotFound}, nil
		}
		object, err := describeOperation(ctx, fetch, "api-1", "op-1", time.Second)
		if err != nil || object != nil {
			t.Fatalf("describeOperation() = (%v, %v), want (nil, nil)", object, err)
		}
	})
	t.Run("other errors propagate", func(t *testing.T) {
		fetch := func(string, map[string]*string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("forbidden"), StatusCode: tea.Int(403)}
		}
		if _, err := describeOperation(ctx, fetch, "api-1", "op-1", time.Second); err == nil {
			t.Fatal("describeOperation() error = nil, want forbidden error")
		}
	})
}

func TestUnitApigOperationUpdateBodyPartialUnknownMock(t *testing.T) {
	prior := operationUnitMockList(t, types.BoolValue(true), types.Int64Value(200), types.StringValue("remote-body"))
	state := operationUnitPlan(prior)
	partial := operationUnitMockList(t, types.BoolValue(false), types.Int64Unknown(), types.StringValue("plan-body"))
	plan := operationUnitPlan(partial)
	body, err := operationUpdateBody(plan, state)
	if err != nil {
		t.Fatalf("operationUpdateBody() error = %v", err)
	}
	raw, ok := body["mock"].(map[string]interface{})
	if !ok {
		t.Fatalf("operationUpdateBody() mock = %#v, want a complete mock object", body["mock"])
	}
	if raw["enable"] != false || raw["responseCode"] != int64(200) || raw["responseContent"] != "plan-body" {
		t.Fatalf("operationUpdateBody() mock = %#v, want responseCode from prior state", raw)
	}

	t.Run("unresolvable mock element fails instead of sending an inconsistent state", func(t *testing.T) {
		unknownMock := operationUnitMockList(t, types.BoolUnknown(), types.Int64Unknown(), types.StringUnknown())
		plan := operationUnitPlan(unknownMock)
		state := operationUnitPlan(types.ListNull(operationMockObjectType))
		if _, err := operationUpdateBody(plan, state); err == nil {
			t.Fatal("operationUpdateBody() error = nil, want an error when no prior mock can resolve unknown members")
		}
	})
}

func TestUnitApigOperationObjectMatchesPlanIncompleteMock(t *testing.T) {
	partial := operationUnitMockList(t, types.BoolValue(true), types.Int64Unknown(), types.StringValue("x"))
	plan := operationUnitPlan(partial)
	if operationObjectMatchesPlan(map[string]interface{}{"name": "GetUser", "method": "GET", "path": "/users"}, plan) {
		t.Fatal("a configured mock must require a remote mock object even when members are unknown")
	}
}

func operationUnitFrameworkSchemaAndType(t *testing.T, client *tfclient.AliyunClient) (*operationResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &operationResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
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

func operationUnitFallbackValue(t *testing.T, objType tftypes.Object, createTime int64) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, "api-1:")
	values["http_api_id"] = tftypes.NewValue(tftypes.String, "api-1")
	values["operation_name"] = tftypes.NewValue(tftypes.String, "GetUser")
	values["method"] = tftypes.NewValue(tftypes.String, "GET")
	values["path"] = tftypes.NewValue(tftypes.String, "/users")
	values["region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	if createTime > 0 {
		values["create_time"] = tftypes.NewValue(tftypes.Number, createTime)
	}
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, attrType := range timeoutsType.AttributeTypes {
		timeoutValues[name] = tftypes.NewValue(attrType, nil)
	}
	timeoutValues["read"] = tftypes.NewValue(tftypes.String, "100ms")
	timeoutValues["update"] = tftypes.NewValue(tftypes.String, "100ms")
	timeoutValues["delete"] = tftypes.NewValue(tftypes.String, "100ms")
	values["timeouts"] = tftypes.NewValue(timeoutsType, timeoutValues)
	return tftypes.NewValue(objType, values)
}

func TestUnitApigOperationUpdateFallbackAbsentKeepsState(t *testing.T) {
	updateAttempts := 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"DatabaseError.RecordNotFound","message":"http api not found","requestId":"r"}`))
		case r.Method == http.MethodPost:
			updateAttempts++
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"InternalError","message":"unexpected update"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
	stateValue := operationUnitFallbackValue(t, objType, time.Now().UnixMilli())
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: stateValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("updating a fallback state whose operation is absent must return an actionable error")
	}
	detail := ""
	for _, d := range resp.Diagnostics.Errors() {
		detail += d.Summary() + ": " + d.Detail() + "\n"
	}
	if !strings.Contains(detail, "terraform refresh") {
		t.Fatalf("diagnostic must tell the user to refresh state, got: %s", detail)
	}
	if resp.State.Raw.IsNull() || !resp.State.Raw.Equal(stateValue) {
		t.Fatal("update must keep the prior state instead of returning an empty state")
	}
	if updateAttempts != 0 {
		t.Fatalf("no update request may be sent when the fallback operation is absent, got %d attempts", updateAttempts)
	}
}

func TestUnitApigOperationFallbackNeverAutoAdopts(t *testing.T) {
	started := time.Now()
	counterexamples := []struct {
		name            string
		createTimestamp int64
	}{
		{"later external operation", started.Add(10 * time.Minute).UnixMilli()},
		{"server clock ahead pre-existing operation", started.Add(4 * time.Second).UnixMilli()},
		{"same millisecond boundary", started.UnixMilli()},
	}
	newClient := func(t *testing.T, createTimestamp int64, listCalls, detailCalls, otherCalls *int) *tfclient.AliyunClient {
		t.Helper()
		return newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
				*listCalls = *listCalls + 1
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[{"operationId":"op-foreign","name":"GetUser","method":"GET","path":"/users","createTimestamp":` + strconv.FormatInt(createTimestamp, 10) + `}],"totalSize":1,"pageSize":50}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations/op-foreign":
				*detailCalls = *detailCalls + 1
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operationId":"op-foreign","name":"GetUser","method":"GET","path":"/users","createTimestamp":` + strconv.FormatInt(createTimestamp, 10) + `}}`))
			default:
				*otherCalls = *otherCalls + 1
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
			}
		})
	}

	for _, tc := range counterexamples {
		t.Run(tc.name+"/Read keeps the unresolved state and never fetches the listed operation", func(t *testing.T) {
			listCalls, detailCalls, otherCalls := 0, 0, 0
			client := newClient(t, tc.createTimestamp, &listCalls, &detailCalls, &otherCalls)
			r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
			stateValue := operationUnitFallbackValue(t, objType, started.UnixMilli())
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("Read must report the unresolved create instead of adopting a listed operation")
			}
			detail := ""
			for _, d := range resp.Diagnostics.Errors() {
				detail += d.Summary() + ": " + d.Detail() + "\n"
			}
			if !strings.Contains(detail, "terraform import") {
				t.Fatalf("diagnostic must point to explicit import, got: %s", detail)
			}
			if resp.State.Raw.IsNull() || !resp.State.Raw.Equal(stateValue) {
				t.Fatalf("Read must keep the unresolved state entry unchanged, got %v", resp.State.Raw)
			}
			var state operationResourceModel
			if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
				t.Fatalf("reading state: %v", diags)
			}
			if state.Id.ValueString() != "api-1:" || !state.OperationId.IsNull() {
				t.Fatalf("state id/operation_id = %q/%v, want api-1:/null", state.Id.ValueString(), state.OperationId)
			}
			if listCalls == 0 {
				t.Fatal("Read never checked the parent HTTP API")
			}
			if detailCalls != 0 {
				t.Fatalf("Read fetched the listed operation %d times, want 0", detailCalls)
			}
			if otherCalls != 0 {
				t.Fatalf("Read sent %d unexpected requests", otherCalls)
			}
		})

		t.Run(tc.name+"/Update refuses without sending an update", func(t *testing.T) {
			listCalls, detailCalls, otherCalls := 0, 0, 0
			client := newClient(t, tc.createTimestamp, &listCalls, &detailCalls, &otherCalls)
			r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
			stateValue := operationUnitFallbackValue(t, objType, started.UnixMilli())
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: stateValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("Update must refuse the unresolved state")
			}
			detail := ""
			for _, d := range resp.Diagnostics.Errors() {
				detail += d.Summary() + ": " + d.Detail() + "\n"
			}
			if !strings.Contains(detail, "terraform import") {
				t.Fatalf("diagnostic must point to explicit import, got: %s", detail)
			}
			if otherCalls != 0 {
				t.Fatalf("Update sent %d requests against the listed operation, want 0", otherCalls)
			}
			if detailCalls != 0 {
				t.Fatalf("Update fetched the listed operation %d times, want 0", detailCalls)
			}
			if resp.State.Raw.IsNull() || !resp.State.Raw.Equal(stateValue) {
				t.Fatal("Update must keep the prior state unchanged")
			}
		})

		t.Run(tc.name+"/Delete refuses without sending a delete", func(t *testing.T) {
			listCalls, detailCalls, otherCalls := 0, 0, 0
			client := newClient(t, tc.createTimestamp, &listCalls, &detailCalls, &otherCalls)
			r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
			stateValue := operationUnitFallbackValue(t, objType, started.UnixMilli())
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("Delete must refuse the unresolved state instead of reporting success")
			}
			detail := ""
			for _, d := range resp.Diagnostics.Errors() {
				detail += d.Summary() + ": " + d.Detail() + "\n"
			}
			if !strings.Contains(detail, "Refusing to delete") {
				t.Fatalf("diagnostic must explain the refused delete, got: %s", detail)
			}
			if otherCalls != 0 {
				t.Fatalf("Delete sent %d requests against the listed operation, want 0", otherCalls)
			}
			if detailCalls != 0 {
				t.Fatalf("Delete fetched the listed operation %d times, want 0", detailCalls)
			}
			if resp.State.Raw.IsNull() || !resp.State.Raw.Equal(stateValue) {
				t.Fatal("Delete must keep the unresolved state entry unchanged")
			}
		})
	}
}

func TestUnitApigOperationFallbackAuthoritativeAbsenceConverges(t *testing.T) {
	deleteCalls := 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodDelete {
			deleteCalls++
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"DatabaseError.RecordNotFound","message":"http api not found","requestId":"r"}`))
	})
	r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)

	t.Run("Read removes the unresolved state entry", func(t *testing.T) {
		stateValue := operationUnitFallbackValue(t, objType, time.Now().UnixMilli())
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatalf("Read must drop the unresolved state when the parent http api is absent, got %v", resp.State.Raw)
		}
	})

	t.Run("Delete succeeds without a delete request", func(t *testing.T) {
		stateValue := operationUnitFallbackValue(t, objType, time.Now().UnixMilli())
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete diagnostics: %v", resp.Diagnostics)
		}
	})

	if deleteCalls != 0 {
		t.Fatalf("fallback convergence issued %d delete requests, want 0", deleteCalls)
	}
}

func TestUnitApigOperationFallbackKeepsStateWhileOperationBecomesVisible(t *testing.T) {
	started := time.Now()
	visible := false
	listCalls := 0
	deleteCalls := 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
			listCalls++
			if !visible {
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[],"totalSize":0,"pageSize":50}}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[{"operationId":"op-late","name":"GetUser","method":"GET","path":"/users","createTimestamp":` + strconv.FormatInt(started.UnixMilli(), 10) + `}],"totalSize":1,"pageSize":50}}`))
		case r.Method == http.MethodDelete:
			deleteCalls++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)

	for _, phase := range []string{"invisible", "visible"} {
		if phase == "visible" {
			visible = true
		}
		stateValue := operationUnitFallbackValue(t, objType, started.UnixMilli())
		readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, readResp)
		if !readResp.Diagnostics.HasError() {
			t.Fatalf("%s: Read must not drop or silently bind the unresolved state", phase)
		}
		if readResp.State.Raw.IsNull() || !readResp.State.Raw.Equal(stateValue) {
			t.Fatalf("%s: Read must keep the unresolved state entry unchanged", phase)
		}
		deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, deleteResp)
		if !deleteResp.Diagnostics.HasError() {
			t.Fatalf("%s: Delete must not report success for an unresolved state", phase)
		}
	}
	if listCalls < 4 {
		t.Fatalf("list calls = %d, want at least 4 (Read and Delete in both phases)", listCalls)
	}
	if deleteCalls != 0 {
		t.Fatalf("Delete issued %d requests against the unresolved operation, want 0", deleteCalls)
	}
}

func TestUnitApigOperationCreateWriteAttemptContextCancelBeforeSend(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var tracker operationWriteTracker
	called := 0
	_, err := operationCreateWriteAttempt(ctx, &tracker, func() (map[string]interface{}, error) {
		called++
		return nil, nil
	})
	if err == nil {
		t.Fatal("a canceled attempt must return the context error")
	}
	if called != 0 {
		t.Fatalf("a canceled attempt must not call the write, got %d calls", called)
	}
	maybeApplied, outcomeErr := tracker.outcome()
	if maybeApplied {
		t.Fatal("a never-sent attempt must not be reported as possibly applied")
	}
	if !stderrors.Is(outcomeErr, context.Canceled) {
		t.Fatalf("outcome error = %v, want context.Canceled", outcomeErr)
	}

	t.Run("a sent attempt that fails with an unknown outcome is maybe applied", func(t *testing.T) {
		var tracker operationWriteTracker
		called := 0
		_, err := operationCreateWriteAttempt(context.Background(), &tracker, func() (map[string]interface{}, error) {
			called++
			return nil, &tea.SDKError{Code: tea.String(operationTransientErrorCode), StatusCode: tea.Int(500)}
		})
		if err == nil || called != 1 {
			t.Fatalf("attempt = (err=%v, called=%d), want an error after one call", err, called)
		}
		maybeApplied, outcomeErr := tracker.outcome()
		if !maybeApplied || outcomeErr != nil {
			t.Fatalf("outcome = (%v, %v), want (true, nil)", maybeApplied, outcomeErr)
		}
	})
}

func operationUnitCreatePlanValue(t *testing.T, objType tftypes.Object, createTimeout string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["http_api_id"] = tftypes.NewValue(tftypes.String, "api-1")
	values["operation_name"] = tftypes.NewValue(tftypes.String, "GetUser")
	values["method"] = tftypes.NewValue(tftypes.String, "GET")
	values["path"] = tftypes.NewValue(tftypes.String, "/users")
	values["description"] = tftypes.NewValue(tftypes.String, "desc")
	for _, name := range []string{"id", "operation_id", "create_time", "region_id"} {
		values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
	}
	if createTimeout != "" {
		timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
		if !ok {
			t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
		}
		timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
		for name, attrType := range timeoutsType.AttributeTypes {
			timeoutValues[name] = tftypes.NewValue(attrType, nil)
		}
		timeoutValues["create"] = tftypes.NewValue(tftypes.String, createTimeout)
		values["timeouts"] = tftypes.NewValue(timeoutsType, timeoutValues)
	}
	return tftypes.NewValue(objType, values)
}

func TestUnitApigOperationCreateUnknownDescriptionFallbackIsAllKnown(t *testing.T) {
	posts := 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations" {
			posts++
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"APIG.ErrorCode.InternalError","message":"transient server error","requestId":"r"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
	})
	r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
	planValue := operationUnitCreatePlanValue(t, objType, "2s")
	planMap := map[string]tftypes.Value{}
	if err := planValue.As(&planMap); err != nil {
		t.Fatalf("reading plan: %v", err)
	}
	planMap["description"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	planWithUnknown := tftypes.NewValue(objType, planMap)

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planWithUnknown},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planWithUnknown},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create with an unknown outcome must return an error")
	}
	if posts != 1 {
		t.Fatalf("Create POST attempts = %d, want 1", posts)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Create must persist the fallback state for an unknown outcome")
	}
	if !resp.State.Raw.IsFullyKnown() {
		t.Fatalf("fallback state must be fully known, got %v", resp.State.Raw)
	}
	var state operationResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if state.Id.ValueString() != "api-1:" || !state.OperationId.IsNull() {
		t.Fatalf("fallback state = id %q operation_id %v, want api-1: / null", state.Id.ValueString(), state.OperationId)
	}
	if !state.CreateTime.IsNull() || state.CreateTime.IsUnknown() {
		t.Fatalf("fallback state create_time = %v, want null", state.CreateTime)
	}
	if !state.Description.IsNull() || state.Description.IsUnknown() {
		t.Fatalf("fallback state description = %v, want null", state.Description)
	}
}

func TestUnitApigOperationCreateUnknownOutcomePersistsFallbackWithoutReplay(t *testing.T) {
	posts := 0
	lists := 0
	detailCalls := 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"APIG.ErrorCode.InternalError","message":"transient server error","requestId":"r"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
			lists++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[],"totalSize":0,"pageSize":50}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations/op-1":
			detailCalls++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operationId":"op-1","name":"GetUser","method":"GET","path":"/users","description":"desc","createTimestamp":1766400000000}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: operationUnitCreatePlanValue(t, objType, "")},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: operationUnitCreatePlanValue(t, objType, "2s")},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must report the unknown outcome")
	}
	if posts != 1 {
		t.Fatalf("Create POST attempts = %d, want 1 (no unproven replay)", posts)
	}
	if lists != 0 || detailCalls != 0 {
		t.Fatalf("Create issued %d list and %d get calls, want 0 (no name-based adoption)", lists, detailCalls)
	}
	detail := ""
	for _, d := range resp.Diagnostics.Errors() {
		detail += d.Summary() + ": " + d.Detail() + "\n"
	}
	if !strings.Contains(detail, "outcome is unknown") || !strings.Contains(detail, "terraform import") {
		t.Fatalf("diagnostic must explain the unknown outcome and explicit reconciliation, got: %s", detail)
	}
	if resp.State.Raw.IsNull() || !resp.State.Raw.IsFullyKnown() {
		t.Fatalf("fallback state must be non-null and fully known, got %v", resp.State.Raw)
	}
	var state operationResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if state.Id.ValueString() != "api-1:" || !state.OperationId.IsNull() {
		t.Fatalf("fallback state = id %q operation_id %v, want api-1: / null", state.Id.ValueString(), state.OperationId)
	}
	if !state.CreateTime.IsNull() || state.CreateTime.IsUnknown() {
		t.Fatalf("fallback state create_time = %v, want null", state.CreateTime)
	}
}

func TestUnitApigOperationCreateMissingResponseIdPersistsFallbackWithoutClaim(t *testing.T) {
	posts := 0
	lists := 0
	detailCalls := 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operations":[{}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
			lists++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[{"operationId":"op-existing","name":"GetUser","method":"GET","path":"/users","createTimestamp":1766400000000}],"totalSize":1,"pageSize":50}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations/op-existing":
			detailCalls++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operationId":"op-existing","name":"GetUser","method":"GET","path":"/users","createTimestamp":1766400000000}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: operationUnitCreatePlanValue(t, objType, "")},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: operationUnitCreatePlanValue(t, objType, "2s")},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create without an operation id in the 2xx response must report an error")
	}
	if posts != 1 {
		t.Fatalf("Create POST attempts = %d, want 1", posts)
	}
	if lists != 0 || detailCalls != 0 {
		t.Fatalf("Create issued %d list and %d get calls, want 0 (no unique-match claim)", lists, detailCalls)
	}
	detail := ""
	for _, d := range resp.Diagnostics.Errors() {
		detail += d.Summary() + ": " + d.Detail() + "\n"
	}
	if !strings.Contains(detail, "carried no operation id") || !strings.Contains(detail, "terraform import") {
		t.Fatalf("diagnostic must explain the missing id and explicit reconciliation, got: %s", detail)
	}
	if resp.State.Raw.IsNull() || !resp.State.Raw.IsFullyKnown() {
		t.Fatalf("fallback state must be non-null and fully known, got %v", resp.State.Raw)
	}
	var state operationResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if state.Id.ValueString() != "api-1:" || !state.OperationId.IsNull() {
		t.Fatalf("fallback state = id %q operation_id %v, want api-1: / null", state.Id.ValueString(), state.OperationId)
	}
	if !state.CreateTime.IsNull() || state.CreateTime.IsUnknown() {
		t.Fatalf("fallback state create_time = %v, want null", state.CreateTime)
	}
}

func TestUnitApigOperationCreateRejectsUnknownRequiredBeforeWrite(t *testing.T) {
	for _, field := range []string{"operation_name", "method", "path"} {
		t.Run("unknown "+field, func(t *testing.T) {
			posts := 0
			client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				posts++
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operations":[{"operationId":"op-1"}]}}`))
			})
			r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
			planValue := operationUnitCreatePlanValue(t, objType, "2s")
			planMap := map[string]tftypes.Value{}
			if err := planValue.As(&planMap); err != nil {
				t.Fatalf("reading plan: %v", err)
			}
			planMap[field] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
			planWithUnknown := tftypes.NewValue(objType, planMap)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Config: tfsdk.Config{Schema: resourceSchema, Raw: planWithUnknown},
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planWithUnknown},
			}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("Create with unknown %s must fail before writing", field)
			}
			if posts != 0 {
				t.Fatalf("Create dispatched %d posts for an unknown required field, want 0", posts)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("Create must not persist state for an unknown required field, got %v", resp.State.Raw)
			}
		})
	}
}

func TestUnitApigOperationCreateCancelledContextDoesNotPersistFallback(t *testing.T) {
	posts := 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		posts++
		_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operations":[{"operationId":"op-1"}]}}`))
	})
	r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: operationUnitCreatePlanValue(t, objType, "")},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: operationUnitCreatePlanValue(t, objType, "2s")},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create with a cancelled context must fail")
	}
	if posts != 0 {
		t.Fatalf("Create dispatched %d posts for a cancelled context, want 0", posts)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("Create must not persist an unresolved fallback when the write was never sent, got %v", resp.State.Raw)
	}
}

func TestUnitApigOperationCreateSuccess(t *testing.T) {
	posts := 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operations":[{"operationId":"op-1"}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations/op-1":
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operationId":"op-1","name":"GetUser","method":"GET","path":"/users","description":"desc","createTimestamp":1766400000000}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	r, resourceSchema, objType := operationUnitFrameworkSchemaAndType(t, client)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: operationUnitCreatePlanValue(t, objType, "")},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: operationUnitCreatePlanValue(t, objType, "2s")},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
	}
	if posts != 1 {
		t.Fatalf("Create POST attempts = %d, want 1", posts)
	}
	var state operationResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if state.Id.ValueString() != "api-1:op-1" || state.OperationId.ValueString() != "op-1" {
		t.Fatalf("state id/operation_id = %q/%q, want api-1:op-1/op-1", state.Id.ValueString(), state.OperationId.ValueString())
	}
	if state.Description.ValueString() != "desc" {
		t.Fatalf("state description = %q, want desc", state.Description.ValueString())
	}
	if state.CreateTime.IsNull() || state.CreateTime.ValueInt64() != 1766400000000 {
		t.Fatalf("state create_time = %v, want 1766400000000", state.CreateTime)
	}
}

const operationCoreAddress = "alicloud_apig_operation.default"

// operationCoreProtocolProvider serves only the Framework operation resource
// with an injected mock client, so protocol and real Terraform Core runs share
// the same deterministic APIG fixture without configuring the full cloud
// provider or touching real credentials.
type operationCoreProtocolProvider struct {
	client *tfclient.AliyunClient
}

func (p *operationCoreProtocolProvider) Metadata(_ context.Context, _ fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *operationCoreProtocolProvider) Schema(_ context.Context, _ fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{Attributes: map[string]providerschema.Attribute{
		"region": providerschema.StringAttribute{Optional: true},
	}}
}

func (p *operationCoreProtocolProvider) Configure(_ context.Context, _ fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *operationCoreProtocolProvider) Resources(context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{NewOperationResource}
}

func (p *operationCoreProtocolProvider) DataSources(context.Context) []func() fwdatasource.DataSource {
	return nil
}

func operationCoreRequireNoError(t *testing.T, operation string, diagnostics []*tfprotov5.Diagnostic) {
	t.Helper()
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", operation, diagnostic.Summary, diagnostic.Detail)
		}
	}
}

func newOperationCoreProtocolServer(t *testing.T, client *tfclient.AliyunClient) tfprotov5.ProviderServer {
	t.Helper()
	server := providerserver.NewProtocol5(&operationCoreProtocolProvider{client: client})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"region": tftypes.String}}
	providerConfig, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{
		"region": tftypes.NewValue(tftypes.String, "cn-hangzhou"),
	}))
	if err != nil {
		t.Fatalf("encoding provider configuration: %v", err)
	}
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &providerConfig})
	if err != nil {
		t.Fatalf("ConfigureProvider: %v", err)
	}
	operationCoreRequireNoError(t, "ConfigureProvider", resp.Diagnostics)
	return server
}

func operationCoreResourceSchema(t *testing.T) tftypes.Object {
	t.Helper()
	var schemaResp fwresource.SchemaResponse
	NewOperationResource().Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building operation protocol schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return objType
}

func operationCoreConfigValue(t *testing.T, objType tftypes.Object, createTimeout string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attributeType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["http_api_id"] = tftypes.NewValue(tftypes.String, "api-1")
	values["operation_name"] = tftypes.NewValue(tftypes.String, "GetUser")
	values["method"] = tftypes.NewValue(tftypes.String, "GET")
	values["path"] = tftypes.NewValue(tftypes.String, "/users")
	if createTimeout != "" {
		timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
		if !ok {
			t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
		}
		timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
		for name, attributeType := range timeoutsType.AttributeTypes {
			timeoutValues[name] = tftypes.NewValue(attributeType, nil)
		}
		timeoutValues["create"] = tftypes.NewValue(tftypes.String, createTimeout)
		values["timeouts"] = tftypes.NewValue(timeoutsType, timeoutValues)
	}
	return tftypes.NewValue(objType, values)
}

func operationCoreApplyCreate(t *testing.T, server tfprotov5.ProviderServer, objType tftypes.Object, createTimeout string) *tfprotov5.ApplyResourceChangeResponse {
	t.Helper()
	ctx := context.Background()
	configValue, err := tfprotov5.NewDynamicValue(objType, operationCoreConfigValue(t, objType, createTimeout))
	if err != nil {
		t.Fatalf("encoding resource configuration: %v", err)
	}
	nullState, err := tfprotov5.NewDynamicValue(objType, tftypes.NewValue(objType, nil))
	if err != nil {
		t.Fatalf("encoding null state: %v", err)
	}
	plan, err := server.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
		TypeName: operationTypeName, PriorState: &nullState, ProposedNewState: &configValue, Config: &configValue,
	})
	if err != nil {
		t.Fatalf("PlanResourceChange (create): %v", err)
	}
	operationCoreRequireNoError(t, "PlanResourceChange (create)", plan.Diagnostics)
	applied, err := server.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
		TypeName: operationTypeName, PriorState: &nullState, PlannedState: plan.PlannedState,
		Config: &configValue, PlannedPrivate: plan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange (create): %v", err)
	}
	return applied
}

func operationCoreRequireCreateErrorState(t *testing.T, applied *tfprotov5.ApplyResourceChangeResponse, objType tftypes.Object, wantID, wantOperationID string) {
	t.Helper()
	hasError := false
	for _, diagnostic := range applied.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			hasError = true
		}
	}
	if !hasError {
		t.Fatal("failed Create did not return an error diagnostic")
	}
	if applied.NewState == nil {
		t.Fatal("failed Create returned no NewState")
	}
	value, err := applied.NewState.Unmarshal(objType)
	if err != nil {
		t.Fatalf("decoding failed-Create NewState: %v", err)
	}
	if !value.IsFullyKnown() {
		t.Fatalf("failed-Create NewState must be recursively known, got %v", value)
	}
	var attributes map[string]tftypes.Value
	if err := value.As(&attributes); err != nil {
		t.Fatalf("decoding failed-Create attributes: %v", err)
	}
	var id string
	if err := attributes["id"].As(&id); err != nil {
		t.Fatalf("reading failed-Create id: %v", err)
	}
	if id != wantID {
		t.Fatalf("failed-Create id = %q, want %q", id, wantID)
	}
	if wantOperationID == "" {
		if !attributes["operation_id"].IsNull() {
			t.Fatalf("operation_id = %v, want null", attributes["operation_id"])
		}
	} else {
		var operationID string
		if err := attributes["operation_id"].As(&operationID); err != nil {
			t.Fatalf("reading operation_id: %v", err)
		}
		if operationID != wantOperationID {
			t.Fatalf("operation_id = %q, want %q", operationID, wantOperationID)
		}
	}
	if !attributes["create_time"].IsNull() {
		t.Fatalf("create_time = %v, want null until a server response provides it", attributes["create_time"])
	}
}

const operationCoreConfig = `
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_apig_operation" "default" {
  http_api_id    = "api-1"
  operation_name = "GetUser"
  method         = "GET"
  path           = "/users"
}
`

const operationCoreConfigWithTimeout = `
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_apig_operation" "default" {
  http_api_id    = "api-1"
  operation_name = "GetUser"
  method         = "GET"
  path           = "/users"
  timeouts {
    create = "2s"
  }
}
`

func operationCoreTerraformPath(t *testing.T) string {
	t.Helper()
	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		terraformPath = "/code/terraform-cli/1.17.2/terraform"
	}
	if _, err := os.Stat(terraformPath); err != nil {
		t.Skipf("Terraform CLI is unavailable in this unit-test runner; the Provider Run quick job executes the Core recovery scenario: %v", err)
	}
	return terraformPath
}

func operationCoreProviderFactories(client *tfclient.AliyunClient) map[string]func() (tfprotov5.ProviderServer, error) {
	return map[string]func() (tfprotov5.ProviderServer, error){
		"alicloud": func() (tfprotov5.ProviderServer, error) {
			return providerserver.NewProtocol5(&operationCoreProtocolProvider{client: client})(), nil
		},
	}
}

func operationCoreWorkDir(t *testing.T, baseDir string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(baseDir, "work*"))
	if err != nil {
		t.Fatalf("locating Core working directory: %v", err)
	}
	for _, match := range matches {
		if info, err := os.Stat(match); err == nil && info.IsDir() {
			return match
		}
	}
	t.Fatalf("no Core working directory found under %s", baseDir)
	return ""
}

type operationCoreStateInstance struct {
	Attributes map[string]interface{} `json:"attributes"`
	Status     string                 `json:"status"`
	Tainted    bool                   `json:"tainted"`
}

type operationCoreStateResource struct {
	Mode      string                       `json:"mode"`
	Type      string                       `json:"type"`
	Name      string                       `json:"name"`
	Instances []operationCoreStateInstance `json:"instances"`
}

type operationCoreStateFile struct {
	Resources []operationCoreStateResource `json:"resources"`
}

func operationCoreReadState(t *testing.T, baseDir string) operationCoreStateFile {
	t.Helper()
	path := filepath.Join(operationCoreWorkDir(t, baseDir), "terraform.tfstate")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading Core state file: %v", err)
	}
	var state operationCoreStateFile
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatalf("decoding Core state: %v", err)
	}
	return state
}

func operationCoreRequireState(t *testing.T, baseDir, wantID string, wantTainted bool) operationCoreStateInstance {
	t.Helper()
	state := operationCoreReadState(t, baseDir)
	for _, resource := range state.Resources {
		if resource.Mode != "managed" || resource.Type != operationTypeName || resource.Name != "default" {
			continue
		}
		if len(resource.Instances) != 1 {
			t.Fatalf("Core state has %d instances, want 1", len(resource.Instances))
		}
		instance := resource.Instances[0]
		if got := instance.Attributes["id"]; got != wantID {
			t.Fatalf("Core state id = %v, want %q", got, wantID)
		}
		tainted := instance.Tainted || instance.Status == "tainted"
		if tainted != wantTainted {
			t.Fatalf("Core state tainted = %v, want %v (raw status %q, tainted field %v)", tainted, wantTainted, instance.Status, instance.Tainted)
		}
		return instance
	}
	t.Fatalf("Core state does not contain %s", operationCoreAddress)
	return operationCoreStateInstance{}
}

func operationCoreRequireNoResource(t *testing.T, baseDir string) {
	t.Helper()
	state := operationCoreReadState(t, baseDir)
	for _, resource := range state.Resources {
		if resource.Mode == "managed" && resource.Type == operationTypeName && resource.Name == "default" && len(resource.Instances) > 0 {
			t.Fatalf("Core state still contains %s after state rm", operationCoreAddress)
		}
	}
}

func operationCoreStateRm(t *testing.T, terraformPath, baseDir string) {
	t.Helper()
	cmd := exec.Command(terraformPath, "state", "rm", operationCoreAddress)
	cmd.Dir = operationCoreWorkDir(t, baseDir)
	cmd.Env = append(os.Environ(), "TF_IN_AUTOMATION=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("terraform state rm failed: %v\n%s", err, output)
	}
	t.Logf("terraform state rm %s: %s", operationCoreAddress, strings.TrimSpace(string(output)))
}

func TestUnitApigOperationProtocolCreateUnknownOutcomeState(t *testing.T) {
	posts, lists := 0, 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"APIG.ErrorCode.InternalError","message":"transient server error","requestId":"r"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
			lists++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[],"totalSize":0,"pageSize":50}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	server := newOperationCoreProtocolServer(t, client)
	objType := operationCoreResourceSchema(t)
	applied := operationCoreApplyCreate(t, server, objType, "")
	operationCoreRequireCreateErrorState(t, applied, objType, "api-1:", "")
	if posts != 1 || lists != 0 {
		t.Fatalf("unknown-outcome protocol requests posts=%d lists=%d, want 1/0 (no scan or replay)", posts, lists)
	}
}

func TestUnitApigOperationProtocolCreateMissingResponseIdState(t *testing.T) {
	posts, lists := 0, 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operations":[{}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
			lists++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[{"operationId":"op-existing","name":"GetUser","method":"GET","path":"/users","createTimestamp":1766400000000}],"totalSize":1,"pageSize":50}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	server := newOperationCoreProtocolServer(t, client)
	objType := operationCoreResourceSchema(t)
	applied := operationCoreApplyCreate(t, server, objType, "")
	operationCoreRequireCreateErrorState(t, applied, objType, "api-1:", "")
	if posts != 1 || lists != 0 {
		t.Fatalf("missing-id protocol requests posts=%d lists=%d, want 1/0 (no unique-match claim)", posts, lists)
	}
}

func TestUnitApigOperationProtocolCreateKnownIdReadbackFailureState(t *testing.T) {
	posts, detailGets := 0, 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operations":[{"operationId":"op-known"}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations/op-known":
			detailGets++
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"APIG.ErrorCode.InternalError","message":"read-back unavailable","requestId":"r"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	server := newOperationCoreProtocolServer(t, client)
	objType := operationCoreResourceSchema(t)
	applied := operationCoreApplyCreate(t, server, objType, "2s")
	operationCoreRequireCreateErrorState(t, applied, objType, "api-1:op-known", "op-known")
	if posts != 1 || detailGets == 0 {
		t.Fatalf("known-id read-back protocol requests posts=%d detailGets=%d, want 1/>0", posts, detailGets)
	}
}

// ci:terraform-cli
func TestUnitApigOperationCoreCreateUnknownOutcomeRecovery(t *testing.T) {
	posts, lists, detailGets, deletes := 0, 0, 0, 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"APIG.ErrorCode.InternalError","message":"transient server error","requestId":"r"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
			lists++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[{"operationId":"op-1","name":"GetUser","method":"GET","path":"/users","createTimestamp":1766400000000}],"totalSize":1,"pageSize":50}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations/op-1":
			detailGets++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operationId":"op-1","name":"GetUser","method":"GET","path":"/users","createTimestamp":1766400000000}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/http-apis/api-1/operations/op-1":
			deletes++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	baseDir := t.TempDir()
	terraformPath := operationCoreTerraformPath(t)
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	testresource.Test(t, testresource.TestCase{
		IsUnitTest:               true,
		WorkingDir:               baseDir,
		ProtoV5ProviderFactories: operationCoreProviderFactories(client),
		// The unresolved fallback intentionally fails refresh-based reads. Keep
		// Config-step plans non-refreshing so the tainted plan actions can be
		// asserted without masking that unresolved-Read error; the dedicated
		// RefreshState step above still exercises the refresh failure itself.
		AdditionalCLIOptions: &testresource.AdditionalCLIOptions{
			Plan: testresource.PlanOptions{NoRefresh: true},
		},
		CheckDestroy: func(state *testterraform.State) error {
			if posts != 1 {
				return fmt.Errorf("Create POST attempts = %d, want 1 (no replay or duplicate create)", posts)
			}
			if deletes != 1 {
				return fmt.Errorf("Delete calls = %d, want only the imported operation cleanup", deletes)
			}
			return nil
		},
		Steps: []testresource.TestStep{
			{
				Config:      operationCoreConfig,
				ExpectError: regexp.MustCompile("outcome is\\s+unknown"),
			},
			{
				PreConfig: func() {
					instance := operationCoreRequireState(t, baseDir, "api-1:", true)
					if operationID := instance.Attributes["operation_id"]; operationID != nil {
						t.Errorf("persisted fallback operation_id = %v, want null", operationID)
					}
					if createTime := instance.Attributes["create_time"]; createTime != nil {
						t.Errorf("persisted fallback create_time = %v, want null", createTime)
					}
					t.Logf("Core persisted failed-Create state: id=%v tainted=true", instance.Attributes["id"])
				},
				RefreshState: true,
				ExpectError:  regexp.MustCompile("unresolved\\s+operation\\s+id"),
			},
			{
				PreConfig: func() {
					operationCoreRequireState(t, baseDir, "api-1:", true)
					if posts != 1 || deletes != 0 || detailGets != 0 {
						t.Fatalf("failed refresh adopted or mutated objects: posts=%d deletes=%d detailGets=%d", posts, deletes, detailGets)
					}
				},
				Config:             operationCoreConfig,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: testresource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(operationCoreAddress, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
			{
				PreConfig: func() {
					operationCoreStateRm(t, terraformPath, baseDir)
					operationCoreRequireNoResource(t, baseDir)
				},
				ResourceName:       operationCoreAddress,
				ImportState:        true,
				ImportStateId:      "api-1:op-1",
				ImportStatePersist: true,
				ImportStateCheck: func(states []*testterraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("imported instances = %d, want 1", len(states))
					}
					if states[0].ID != "api-1:op-1" {
						return fmt.Errorf("imported id = %q, want api-1:op-1", states[0].ID)
					}
					if states[0].Attributes["operation_id"] != "op-1" {
						return fmt.Errorf("imported operation_id = %q, want op-1", states[0].Attributes["operation_id"])
					}
					return nil
				},
			},
			{
				PreConfig: func() {
					if posts != 1 || deletes != 0 {
						t.Fatalf("state rm + import issued unexpected writes: posts=%d deletes=%d", posts, deletes)
					}
				},
				Config: operationCoreConfig,
				Check: testresource.ComposeTestCheckFunc(
					testresource.TestCheckResourceAttr(operationCoreAddress, "id", "api-1:op-1"),
					testresource.TestCheckResourceAttr(operationCoreAddress, "operation_id", "op-1"),
					func(state *testterraform.State) error {
						rs := state.RootModule().Resources[operationCoreAddress]
						if rs == nil || rs.Primary == nil || rs.Primary.Tainted {
							return fmt.Errorf("recovered import state is missing or still tainted")
						}
						if posts != 1 || deletes != 0 {
							return fmt.Errorf("recovery apply created or deleted objects: posts=%d deletes=%d", posts, deletes)
						}
						return nil
					},
				),
			},
		},
	})
}

// ci:terraform-cli
func TestUnitApigOperationCoreCreateKnownIdReadbackRecovery(t *testing.T) {
	posts, detailGets, deletes := 0, 0, 0
	readRecovered := false
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operations":[{"operationId":"op-known"}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations/op-known":
			detailGets++
			if !readRecovered {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"APIG.ErrorCode.InternalError","message":"read-back unavailable","requestId":"r"}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operationId":"op-known","name":"GetUser","method":"GET","path":"/users","createTimestamp":1766400000000}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/http-apis/api-1/operations/op-known":
			deletes++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	baseDir := t.TempDir()
	terraformPath := operationCoreTerraformPath(t)
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	testresource.Test(t, testresource.TestCase{
		IsUnitTest:               true,
		WorkingDir:               baseDir,
		ProtoV5ProviderFactories: operationCoreProviderFactories(client),
		CheckDestroy: func(state *testterraform.State) error {
			if posts != 1 {
				return fmt.Errorf("Create POST attempts = %d, want 1", posts)
			}
			if deletes != 1 {
				return fmt.Errorf("Delete calls = %d, want only the known-id cleanup", deletes)
			}
			return nil
		},
		Steps: []testresource.TestStep{
			{
				Config:      operationCoreConfigWithTimeout,
				ExpectError: regexp.MustCompile("reading\\s+after\\s+create"),
			},
			{
				PreConfig: func() {
					operationCoreRequireState(t, baseDir, "api-1:op-known", true)
					readRecovered = true
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: testresource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(operationCoreAddress, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: func(state *testterraform.State) error {
					rs := state.RootModule().Resources[operationCoreAddress]
					if rs == nil || rs.Primary == nil || rs.Primary.ID != "api-1:op-known" {
						return fmt.Errorf("refresh did not keep the known operation id")
					}
					if posts != 1 || deletes != 0 {
						return fmt.Errorf("refresh created or deleted objects: posts=%d deletes=%d", posts, deletes)
					}
					return nil
				},
			},
			{
				PreConfig: func() {
					operationCoreStateRm(t, terraformPath, baseDir)
					operationCoreRequireNoResource(t, baseDir)
				},
				ResourceName:       operationCoreAddress,
				ImportState:        true,
				ImportStateId:      "api-1:op-known",
				ImportStatePersist: true,
				ImportStateCheck: func(states []*testterraform.InstanceState) error {
					if len(states) != 1 || states[0].ID != "api-1:op-known" {
						return fmt.Errorf("known-id import returned unexpected state: %v", states)
					}
					if posts != 1 || deletes != 0 {
						return fmt.Errorf("known-id import created or deleted objects: posts=%d deletes=%d", posts, deletes)
					}
					return nil
				},
			},
			{
				Config: operationCoreConfig,
				Check: testresource.ComposeTestCheckFunc(
					testresource.TestCheckResourceAttr(operationCoreAddress, "id", "api-1:op-known"),
					testresource.TestCheckResourceAttr(operationCoreAddress, "operation_id", "op-known"),
					func(state *testterraform.State) error {
						rs := state.RootModule().Resources[operationCoreAddress]
						if rs == nil || rs.Primary == nil || rs.Primary.Tainted {
							return fmt.Errorf("known-id recovery state is missing or still tainted")
						}
						if posts != 1 || deletes != 0 {
							return fmt.Errorf("known-id recovery apply created or deleted objects: posts=%d deletes=%d", posts, deletes)
						}
						return nil
					},
				),
			},
		},
	})
}

// ci:terraform-cli
func TestUnitApigOperationCoreCreateUnknownOutcomeAbsentRetry(t *testing.T) {
	posts, deletes := 0, 0
	client := newOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/http-apis/api-1/operations":
			posts++
			if posts == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"APIG.ErrorCode.InternalError","message":"not committed","requestId":"r"}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operations":[{"operationId":"op-2"}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations":
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"items":[],"totalSize":0,"pageSize":50}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/http-apis/api-1/operations/op-2":
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":{"operationId":"op-2","name":"GetUser","method":"GET","path":"/users","createTimestamp":1766400000000}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/http-apis/api-1/operations/op-2":
			deletes++
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	baseDir := t.TempDir()
	terraformPath := operationCoreTerraformPath(t)
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	testresource.Test(t, testresource.TestCase{
		IsUnitTest:               true,
		WorkingDir:               baseDir,
		ProtoV5ProviderFactories: operationCoreProviderFactories(client),
		CheckDestroy: func(state *testterraform.State) error {
			if posts != 2 {
				return fmt.Errorf("Create POST attempts = %d, want 2 (initial failure plus explicit retry)", posts)
			}
			if deletes != 1 {
				return fmt.Errorf("Delete calls = %d, want only the retried operation cleanup", deletes)
			}
			return nil
		},
		Steps: []testresource.TestStep{
			{
				Config:      operationCoreConfig,
				ExpectError: regexp.MustCompile("outcome is\\s+unknown"),
			},
			{
				PreConfig: func() {
					operationCoreRequireState(t, baseDir, "api-1:", true)
					operationCoreStateRm(t, terraformPath, baseDir)
					operationCoreRequireNoResource(t, baseDir)
				},
				Config: operationCoreConfig,
				Check: testresource.ComposeTestCheckFunc(
					testresource.TestCheckResourceAttr(operationCoreAddress, "id", "api-1:op-2"),
					testresource.TestCheckResourceAttr(operationCoreAddress, "operation_id", "op-2"),
					func(state *testterraform.State) error {
						rs := state.RootModule().Resources[operationCoreAddress]
						if rs == nil || rs.Primary == nil || rs.Primary.Tainted {
							return fmt.Errorf("explicit retry did not produce a clean state")
						}
						if posts != 2 || deletes != 0 {
							return fmt.Errorf("explicit retry lifecycle posts=%d deletes=%d, want 2/0", posts, deletes)
						}
						return nil
					},
				),
			},
		},
	})
}
