package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitGatewayFeatureIsNotFound(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "plain conflict is not not-found", err: &tea.SDKError{Code: tea.String("Conflict"), Message: tea.String("conflict"), StatusCode: tea.Int(409)}, want: false},
		{name: "message mentioning NotFound is not not-found", err: &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("NotFound"), StatusCode: tea.Int(400)}, want: false},
		{name: "deleted gateway code", err: &tea.SDKError{Code: tea.String("Conflict.GatewayIsDeleted"), StatusCode: tea.Int(409)}, want: true},
		{name: "gateway not found code", err: &tea.SDKError{Code: tea.String("NotFound.GatewayNotFound"), StatusCode: tea.Int(404)}, want: true},
		{name: "http 404", err: &tea.SDKError{Code: tea.String("SomeCode"), StatusCode: tea.Int(404)}, want: true},
		{name: "wrapped provider not-found", err: errs.GetNotFoundErrorFromString("Gateway gw-x is not found"), want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := gatewayFeatureIsNotFound(tc.err); got != tc.want {
				t.Fatalf("gatewayFeatureIsNotFound() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitGatewayFeatureValueEqual(t *testing.T) {
	cases := []struct {
		name  string
		left  string
		right string
		want  bool
	}{
		{name: "identical plain value", left: "true", right: "true", want: true},
		{name: "different plain value", left: "true", right: "false", want: false},
		{name: "key order only", left: `{"a":1,"b":2}`, right: `{"b":2,"a":1}`, want: true},
		{name: "whitespace only", left: `{"a":1}`, right: " { \"a\" : 1 } ", want: true},
		{name: "real value change", left: `{"a":1}`, right: `{"a":2}`, want: false},
		{name: "large integer precision", left: `9007199254740993`, right: `9007199254740992`, want: false},
		{name: "quoted versus bare string", left: `"true"`, right: `true`, want: false},
		{name: "bare numbers stay literal", left: `1.1`, right: `1.10`, want: false},
		{name: "bare strings stay literal", left: `"1"`, right: `"1.0"`, want: false},
		{name: "nested number text stays literal", left: `{"a":1}`, right: `{"a":1.0}`, want: false},
		{name: "invalid json falls back to literal", left: `gzip`, right: `gzip`, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := gatewayFeatureValueEqual(tc.left, tc.right); got != tc.want {
				t.Fatalf("gatewayFeatureValueEqual(%q, %q) = %v, want %v", tc.left, tc.right, got, tc.want)
			}
		})
	}
}

func TestUnitGatewayFeatureListErrorClassification(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "plain conflict stays an error", err: &tea.SDKError{Code: tea.String("Conflict"), Message: tea.String("gateway is busy"), StatusCode: tea.Int(409)}, want: false},
		{name: "validation error mentioning notfound stays an error", err: &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("NotFound"), StatusCode: tea.Int(400)}, want: false},
		{name: "deleted gateway code is not found", err: &tea.SDKError{Code: tea.String("Conflict.GatewayIsDeleted"), StatusCode: tea.Int(409)}, want: true},
		{name: "gateway not found code is not found", err: &tea.SDKError{Code: tea.String("NotFound.GatewayNotFound"), StatusCode: tea.Int(404)}, want: true},
		{name: "plain http 404 is not found", err: &tea.SDKError{Code: tea.String("SomeCode"), StatusCode: tea.Int(404)}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrapped := gatewayApigFeatureListError("gw-unit", "/v1/gateways/gw-unit/gateway-features", tc.err)
			if got := gatewayFeatureIsNotFound(wrapped); got != tc.want {
				t.Fatalf("gatewayFeatureIsNotFound(gatewayApigFeatureListError(%v)) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func gatewayFeatureUnitItem(valueState string, value interface{}) map[string]interface{} {
	item := map[string]interface{}{
		"definition": map[string]interface{}{
			"name":         "enable-gzip",
			"readOnly":     false,
			"defaultValue": "false",
			"valueType":    "bool",
		},
	}
	if valueState != "" {
		item["valueState"] = valueState
	}
	if value != nil {
		item["value"] = value
	}
	return item
}

func gatewayFeatureUnitListBody(items []map[string]interface{}) string {
	payload, _ := json.Marshal(map[string]interface{}{
		"code":    "Ok",
		"message": "success",
		"data":    map[string]interface{}{"items": items},
	})
	return string(payload)
}

func newGatewayFeatureUnitClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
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

func newGatewayFeatureUnitResource(t *testing.T, client *tfclient.AliyunClient) (*gatewayFeatureResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &gatewayFeatureResource{}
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

func gatewayFeatureUnitTimeoutsValue(t *testing.T, objType tftypes.Object, key, value string) tftypes.Value {
	t.Helper()
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name := range timeoutsType.AttributeTypes {
		timeoutValues[name] = tftypes.NewValue(tftypes.String, nil)
	}
	timeoutValues[key] = tftypes.NewValue(tftypes.String, value)
	return tftypes.NewValue(timeoutsType, timeoutValues)
}

func gatewayFeatureUnitCreateValues(t *testing.T, objType tftypes.Object, value string) (tftypes.Value, tftypes.Value) {
	t.Helper()
	configValues := map[string]tftypes.Value{
		"timeouts":     gatewayFeatureUnitTimeoutsValue(t, objType, "create", "2s"),
		"id":           tftypes.NewValue(tftypes.String, nil),
		"gateway_id":   tftypes.NewValue(tftypes.String, "gw-unit"),
		"feature_name": tftypes.NewValue(tftypes.String, "enable-gzip"),
		"value":        tftypes.NewValue(tftypes.String, value),
	}
	planValues := make(map[string]tftypes.Value, len(configValues))
	for name, attrValue := range configValues {
		planValues[name] = attrValue
	}
	planValues["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	return tftypes.NewValue(objType, configValues), tftypes.NewValue(objType, planValues)
}

func gatewayFeatureUnitStateValue(t *testing.T, objType tftypes.Object, value string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["timeouts"] = gatewayFeatureUnitTimeoutsValue(t, objType, "read", "10s")
	values["id"] = tftypes.NewValue(tftypes.String, "gw-unit:enable-gzip")
	values["gateway_id"] = tftypes.NewValue(tftypes.String, "gw-unit")
	values["feature_name"] = tftypes.NewValue(tftypes.String, "enable-gzip")
	values["value"] = tftypes.NewValue(tftypes.String, value)
	return tftypes.NewValue(objType, values)
}

func gatewayFeatureUnitStateValueWithoutValue(t *testing.T, objType tftypes.Object) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["timeouts"] = gatewayFeatureUnitTimeoutsValue(t, objType, "read", "10s")
	values["id"] = tftypes.NewValue(tftypes.String, "gw-unit:enable-gzip")
	values["gateway_id"] = tftypes.NewValue(tftypes.String, "gw-unit")
	values["feature_name"] = tftypes.NewValue(tftypes.String, "enable-gzip")
	values["value"] = tftypes.NewValue(tftypes.String, nil)
	return tftypes.NewValue(objType, values)
}

func gatewayFeatureUnitDiagnosticsText(diags diag.Diagnostics) string {
	var builder strings.Builder
	for _, d := range diags {
		builder.WriteString(d.Summary())
		builder.WriteString(" ")
		builder.WriteString(d.Detail())
		builder.WriteString("\n")
	}
	return builder.String()
}

func gatewayFeatureUnitUseFastPolling(t *testing.T) {
	t.Helper()
	previous := gatewayFeaturePollInterval
	gatewayFeaturePollInterval = 10 * time.Millisecond
	t.Cleanup(func() { gatewayFeaturePollInterval = previous })
}

func TestUnitGatewayFeatureValueFromItem(t *testing.T) {
	cases := []struct {
		name        string
		item        map[string]interface{}
		want        string
		wantErrPart string
	}{
		{name: "determined value", item: gatewayFeatureUnitItem("Determined", "true"), want: "true"},
		{name: "value without a state", item: gatewayFeatureUnitItem("", "true"), want: "true"},
		{name: "undetermined state with a value", item: gatewayFeatureUnitItem("Undetermined", "true"), wantErrPart: "Undetermined"},
		{name: "undetermined state without a value", item: gatewayFeatureUnitItem("undetermined", nil), wantErrPart: "undetermined"},
		{name: "missing value", item: gatewayFeatureUnitItem("Determined", nil), wantErrPart: "does not report the feature value"},
		{name: "null value", item: map[string]interface{}{"value": nil}, wantErrPart: "does not report the feature value"},
		{name: "non-string value", item: map[string]interface{}{"value": true}, wantErrPart: "instead of a string"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			value, err := gatewayFeatureValueFromItem(c.item)
			if c.wantErrPart != "" {
				if err == nil {
					t.Fatalf("want an error containing %q, got value %q", c.wantErrPart, value)
				}
				if !strings.Contains(err.Error(), c.wantErrPart) {
					t.Fatalf("error %q does not contain %q", err.Error(), c.wantErrPart)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if value != c.want {
				t.Fatalf("value = %q, want %q", value, c.want)
			}
		})
	}
}

func TestUnitGatewayFeatureUpdateErrorIsUncertain(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil error is not a failure", err: nil, want: false},
		{name: "server error is uncertain", err: &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(http.StatusInternalServerError)}, want: true},
		{name: "service unavailable is uncertain", err: &tea.SDKError{Code: tea.String("ServiceUnavailable"), StatusCode: tea.Int(http.StatusServiceUnavailable)}, want: true},
		{name: "error without a status is uncertain", err: &tea.SDKError{Code: tea.String("Unknown"), StatusCode: tea.Int(0)}, want: true},
		{name: "deadline is uncertain", err: context.DeadlineExceeded, want: true},
		{name: "transport failure is uncertain", err: fmt.Errorf("read tcp: connection reset by peer"), want: true},
		{name: "bad request is an explicit rejection", err: &tea.SDKError{Code: tea.String("InvalidParameter"), StatusCode: tea.Int(http.StatusBadRequest)}, want: false},
		{name: "forbidden is an explicit rejection", err: &tea.SDKError{Code: tea.String("Forbidden"), StatusCode: tea.Int(http.StatusForbidden)}, want: false},
		{name: "not found is an explicit rejection", err: &tea.SDKError{Code: tea.String("NotFound"), StatusCode: tea.Int(http.StatusNotFound)}, want: false},
		{name: "conflict is an explicit rejection", err: &tea.SDKError{Code: tea.String("Conflict"), StatusCode: tea.Int(http.StatusConflict)}, want: false},
		{name: "wrapped server error is uncertain", err: errs.WrapError(&tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(http.StatusInternalServerError)}), want: true},
		{name: "wrapped bad request is an explicit rejection", err: errs.WrapError(&tea.SDKError{Code: tea.String("InvalidParameter"), StatusCode: tea.Int(http.StatusBadRequest)}), want: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := gatewayFeatureUpdateErrorIsUncertain(c.err); got != c.want {
				t.Fatalf("gatewayFeatureUpdateErrorIsUncertain(%v) = %t, want %t", c.err, got, c.want)
			}
		})
	}
}

func TestUnitGatewayFeatureCreateKeepsPlannedIdOnWriteFailures(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		wantIDSave bool
	}{
		{name: "server error keeps the planned id", status: http.StatusInternalServerError, body: `{"code":"InternalError","message":"boom"}`, wantIDSave: true},
		{name: "explicit rejection does not save the id", status: http.StatusBadRequest, body: `{"code":"InvalidParameter","message":"bad value"}`, wantIDSave: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := newGatewayFeatureUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/gw-unit/gateway-features":
					_, _ = w.Write([]byte(gatewayFeatureUnitListBody([]map[string]interface{}{gatewayFeatureUnitItem("Determined", "false")})))
				case r.Method == http.MethodPut && r.URL.Path == "/v1/gateways/gw-unit/gateway-features/enable-gzip":
					w.WriteHeader(c.status)
					_, _ = w.Write([]byte(c.body))
				default:
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
				}
			})
			r, stateSchema, objType := newGatewayFeatureUnitResource(t, client)
			configValue, planValue := gatewayFeatureUnitCreateValues(t, objType, "true")

			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: stateSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Config: tfsdk.Config{Schema: stateSchema, Raw: configValue},
				Plan:   tfsdk.Plan{Schema: stateSchema, Raw: planValue},
			}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("the failed write must produce a diagnostic")
			}
			saved := false
			if !resp.State.Raw.IsNull() {
				var id types.String
				if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
					t.Fatalf("reading the state id: %v", diags)
				}
				saved = !id.IsNull() && !id.IsUnknown() && id.ValueString() == "gw-unit:enable-gzip"
			}
			if saved != c.wantIDSave {
				t.Fatalf("state id saved = %t, want %t (state=%v)", saved, c.wantIDSave, resp.State.Raw)
			}
		})
	}
}

func TestUnitGatewayFeatureReadHandlesUndeterminedValue(t *testing.T) {
	cases := []struct {
		name        string
		item        map[string]interface{}
		priorValue  string
		priorAbsent bool
		wantErrPart string
		wantValue   string
	}{
		{name: "undetermined keeps the known prior value", item: gatewayFeatureUnitItem("Undetermined", nil), priorValue: "true", wantValue: "true"},
		{name: "undetermined with a reported value keeps the prior value", item: gatewayFeatureUnitItem("Undetermined", "false"), priorValue: "true", wantValue: "true"},
		{name: "undetermined without a prior value fails", item: gatewayFeatureUnitItem("Undetermined", nil), priorAbsent: true, wantErrPart: "Undetermined"},
		{name: "determined state without a value fails", item: gatewayFeatureUnitItem("Determined", nil), priorValue: "true", wantErrPart: "does not report the feature value", wantValue: "true"},
		{name: "non-string value fails", item: gatewayFeatureUnitItem("Determined", true), priorValue: "true", wantErrPart: "instead of a string", wantValue: "true"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := newGatewayFeatureUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method != http.MethodGet || r.URL.Path != "/v1/gateways/gw-unit/gateway-features" {
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
					return
				}
				_, _ = w.Write([]byte(gatewayFeatureUnitListBody([]map[string]interface{}{c.item})))
			})
			r, stateSchema, objType := newGatewayFeatureUnitResource(t, client)
			var stateValue tftypes.Value
			if c.priorAbsent {
				stateValue = gatewayFeatureUnitStateValueWithoutValue(t, objType)
			} else {
				stateValue = gatewayFeatureUnitStateValue(t, objType, c.priorValue)
			}
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: stateSchema, Raw: stateValue}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: stateSchema, Raw: stateValue}}, resp)

			if c.wantErrPart == "" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("unexpected diagnostics: %s", gatewayFeatureUnitDiagnosticsText(resp.Diagnostics))
				}
			} else {
				if !resp.Diagnostics.HasError() {
					t.Fatal("the read must report a diagnostic error")
				}
				if text := gatewayFeatureUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, c.wantErrPart) {
					t.Fatalf("diagnostics %q do not contain %q", text, c.wantErrPart)
				}
			}
			if c.wantValue != "" {
				var value types.String
				if diags := resp.State.GetAttribute(context.Background(), path.Root("value"), &value); diags.HasError() {
					t.Fatalf("reading the state value: %v", diags)
				}
				if value.IsNull() || value.ValueString() != c.wantValue {
					t.Fatalf("the prior value must be preserved, got %v want %q", value, c.wantValue)
				}
			}
		})
	}
}

func TestUnitGatewayFeatureImportRejectsUndeterminedValue(t *testing.T) {
	client := newGatewayFeatureUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gateways/gw-unit/gateway-features" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
			return
		}
		_, _ = w.Write([]byte(gatewayFeatureUnitListBody([]map[string]interface{}{gatewayFeatureUnitItem("Undetermined", nil)})))
	})
	r, stateSchema, objType := newGatewayFeatureUnitResource(t, client)
	resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: stateSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "gw-unit:enable-gzip"}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("importing an undetermined feature value must fail")
	}
	if text := gatewayFeatureUnitDiagnosticsText(resp.Diagnostics); !strings.Contains(text, "Undetermined") {
		t.Fatalf("the import diagnostics must name the Undetermined state, got %q", text)
	}
}

func TestUnitGatewayFeatureWaitConvergesThroughUndetermined(t *testing.T) {
	gatewayFeatureUnitUseFastPolling(t)
	var calls int32
	client := newGatewayFeatureUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gateways/gw-unit/gateway-features" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
			return
		}
		poll := atomic.AddInt32(&calls, 1)
		if poll == 1 {
			_, _ = w.Write([]byte(gatewayFeatureUnitListBody([]map[string]interface{}{gatewayFeatureUnitItem("Undetermined", nil)})))
			return
		}
		_, _ = w.Write([]byte(gatewayFeatureUnitListBody([]map[string]interface{}{gatewayFeatureUnitItem("Determined", "true")})))
	})
	item, err := waitGatewayFeatureValue(context.Background(), NewService(client), "gw-unit", "enable-gzip", "true", time.Now().Add(20*time.Second))
	if err != nil {
		t.Fatalf("waiting through Undetermined must converge, got %v", err)
	}
	if value, valueErr := gatewayFeatureValueFromItem(item); valueErr != nil || value != "true" {
		t.Fatalf("converged item value = %q (err=%v), want %q", value, valueErr, "true")
	}
	if got := int(atomic.LoadInt32(&calls)); got != 2 {
		t.Fatalf("poll count = %d, want 2", got)
	}
}

func TestUnitGatewayFeatureWaitReportsPersistentUndeterminedOnTimeout(t *testing.T) {
	gatewayFeatureUnitUseFastPolling(t)
	cases := []struct {
		name  string
		build func(t *testing.T) (context.Context, time.Time)
	}{
		{
			name: "wait timeout",
			build: func(t *testing.T) (context.Context, time.Time) {
				return context.Background(), time.Now().Add(400 * time.Millisecond)
			},
		},
		{
			name: "operation context deadline",
			build: func(t *testing.T) (context.Context, time.Time) {
				ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
				t.Cleanup(cancel)
				return ctx, time.Now().Add(400 * time.Millisecond)
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := newGatewayFeatureUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method != http.MethodGet || r.URL.Path != "/v1/gateways/gw-unit/gateway-features" {
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
					return
				}
				_, _ = w.Write([]byte(gatewayFeatureUnitListBody([]map[string]interface{}{gatewayFeatureUnitItem("Undetermined", nil)})))
			})
			ctx, deadline := c.build(t)
			start := time.Now()
			_, err := waitGatewayFeatureValue(ctx, NewService(client), "gw-unit", "enable-gzip", "true", deadline)
			if err == nil {
				t.Fatal("a wait that stays Undetermined until the deadline must fail")
			}
			if !strings.Contains(err.Error(), "Undetermined") {
				t.Fatalf("the timeout error must name the persistent Undetermined state, got %v", err)
			}
			if !strings.Contains(err.Error(), "timed out") {
				t.Fatalf("the timeout error must report the timeout, got %v", err)
			}
			if elapsed := time.Since(start); elapsed > 5*time.Second {
				t.Fatalf("the wait must stop at the deadline, took %s", elapsed)
			}
		})
	}
}

func TestUnitGatewayFeatureIncompleteListIsNotAbsence(t *testing.T) {
	bodies := []struct {
		name string
		body string
	}{
		{name: "items omitted", body: `{"code":"Ok","message":"success","data":{}}`},
		{name: "items null", body: `{"code":"Ok","message":"success","data":{"items":null}}`},
	}
	for _, b := range bodies {
		t.Run(b.name, func(t *testing.T) {
			var putCalls atomic.Int32
			client := newGatewayFeatureUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/gw-unit/gateway-features":
					_, _ = w.Write([]byte(b.body))
				case r.Method == http.MethodPut && r.URL.Path == "/v1/gateways/gw-unit/gateway-features/enable-gzip":
					putCalls.Add(1)
					_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
				default:
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
				}
			})
			reader, stateSchema, objType := newGatewayFeatureUnitResource(t, client)
			stateValue := gatewayFeatureUnitStateValue(t, objType, "true")
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: stateSchema, Raw: stateValue}}
			reader.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: stateSchema, Raw: stateValue}}, readResp)
			if !readResp.Diagnostics.HasError() {
				t.Fatal("an incomplete feature list must fail the read instead of removing the resource")
			}
			if text := gatewayFeatureUnitDiagnosticsText(readResp.Diagnostics); !strings.Contains(text, "items array") {
				t.Fatalf("read diagnostics %q must name the missing items array", text)
			}
			if readResp.State.Raw.IsNull() {
				t.Fatal("the read must keep the prior state on an incomplete list")
			}
			var value types.String
			if diags := readResp.State.GetAttribute(context.Background(), path.Root("value"), &value); diags.HasError() || value.ValueString() != "true" {
				t.Fatalf("the prior state value must be preserved, got %v (%v)", value, diags)
			}

			deleteValues := map[string]tftypes.Value{}
			for name, attrType := range objType.AttributeTypes {
				deleteValues[name] = tftypes.NewValue(attrType, nil)
			}
			deleteValues["timeouts"] = gatewayFeatureUnitTimeoutsValue(t, objType, "delete", "5s")
			deleteValues["id"] = tftypes.NewValue(tftypes.String, "gw-unit:enable-gzip")
			deleteValues["gateway_id"] = tftypes.NewValue(tftypes.String, "gw-unit")
			deleteValues["feature_name"] = tftypes.NewValue(tftypes.String, "enable-gzip")
			deleteValues["value"] = tftypes.NewValue(tftypes.String, "true")
			deleteState := tftypes.NewValue(objType, deleteValues)
			deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: stateSchema, Raw: deleteState}}
			reader.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: stateSchema, Raw: deleteState}}, deleteResp)
			if !deleteResp.Diagnostics.HasError() {
				t.Fatal("an incomplete feature list must fail the delete instead of succeeding without restoring the default")
			}
			if text := gatewayFeatureUnitDiagnosticsText(deleteResp.Diagnostics); !strings.Contains(text, "items array") {
				t.Fatalf("delete diagnostics %q must name the missing items array", text)
			}
			if putCalls.Load() != 0 {
				t.Fatalf("the delete must not write the default value on an incomplete feature list, got %d PUTs", putCalls.Load())
			}

			svc := NewService(client)
			if _, err := svc.ListApigGatewayFeaturesWithDeadline("gw-unit", time.Now().Add(5*time.Second)); err == nil || !strings.Contains(err.Error(), "items array") {
				t.Fatalf("ListApigGatewayFeaturesWithDeadline error = %v, want missing items array failure", err)
			}
			if items, err := svc.ListApigGatewayFeatures("gw-unit"); err != nil || len(items) != 0 {
				t.Fatalf("ListApigGatewayFeatures() = %v, %v; want the legacy empty list projection", items, err)
			}
		})
	}
}

func TestUnitGatewayFeatureWaitFailsOnIncompleteList(t *testing.T) {
	gatewayFeatureUnitUseFastPolling(t)
	client := newGatewayFeatureUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"Ok","message":"success","data":{}}`))
	})
	deadline := time.Now().Add(2 * time.Second)
	_, err := waitGatewayFeatureValue(context.Background(), NewService(client), "gw-unit", "enable-gzip", "true", deadline)
	if err == nil || !strings.Contains(err.Error(), "items array") {
		t.Fatalf("wait error = %v, want the missing items array failure", err)
	}
}
