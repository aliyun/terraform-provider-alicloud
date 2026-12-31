package polardb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// crossCloudUnitStubClient builds a hermetic PolarDB client whose endpoint is
// an in-process httptest server. The handler receives the decoded RPC form
// (Action and flattened request parameters) and returns the HTTP status and
// raw response body to serve.
func crossCloudUnitStubClient(t *testing.T, handler func(action string, form url.Values, r *http.Request) (int, string)) *client.AliyunClient {
	t.Helper()
	return polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		status, body := handler(r.Form.Get("Action"), r.Form, r)
		if status == 0 {
			status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

// crossCloudUnitRead drives one framework data source Read against the stub
// client: it configures the data source with the real transport pointed at the
// local server, builds the config object from the schema, runs the production
// Read path, and decodes the resulting state into target when Read succeeded.
func crossCloudUnitRead(t *testing.T, ds datasource.DataSource, stubClient *client.AliyunClient, config map[string]interface{}, target interface{}) *datasource.ReadResponse {
	t.Helper()
	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("data source %T does not support Configure", ds)
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: stubClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", configureResp.Diagnostics)
	}

	var schemaResp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	raw := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		attrType, ok := objType.AttributeTypes[name]
		if !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		raw[name] = tftypes.NewValue(attrType, value)
	}

	resp := &datasource.ReadResponse{
		State: tfsdk.State{
			Schema: schemaResp.Schema,
			Raw:    tftypes.NewValue(objType, nil),
		},
	}
	ds.Read(context.Background(), datasource.ReadRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, raw)},
	}, resp)
	if target != nil && !resp.Diagnostics.HasError() {
		if diags := resp.State.Get(context.Background(), target); diags.HasError() {
			t.Fatalf("decoding state diagnostics: %+v", diags)
		}
	}
	return resp
}

func TestUnitPolarDBCrossCloudParsingHelpers(t *testing.T) {
	t.Run("crossCloudObjectList", func(t *testing.T) {
		cases := []struct {
			name     string
			response map[string]interface{}
			wantLen  int
			wantErr  string
		}{
			{name: "missing key", response: map[string]interface{}{}, wantErr: "response is missing Items"},
			{name: "null value", response: map[string]interface{}{"Items": nil}, wantErr: "response is missing Items"},
			{name: "non-list value", response: map[string]interface{}{"Items": "value"}, wantErr: "must be a list"},
			{name: "non-object entry", response: map[string]interface{}{"Items": []interface{}{"value"}}, wantErr: "must be an object"},
			{name: "valid list", response: map[string]interface{}{"Items": []interface{}{map[string]interface{}{"Id": "a"}, map[string]interface{}{"Id": "b"}}}, wantLen: 2},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				items, err := crossCloudObjectList(tc.response, "Items")
				if tc.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
						t.Fatalf("crossCloudObjectList error = %v, want %q", err, tc.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("crossCloudObjectList error = %v", err)
				}
				if len(items) != tc.wantLen {
					t.Fatalf("crossCloudObjectList len = %d, want %d", len(items), tc.wantLen)
				}
			})
		}
	})

	t.Run("crossCloudOptionalObjectList", func(t *testing.T) {
		cases := []struct {
			name    string
			item    map[string]interface{}
			wantLen int
			wantErr string
		}{
			{name: "missing key", item: map[string]interface{}{}, wantLen: 0},
			{name: "null value", item: map[string]interface{}{"Items": nil}, wantLen: 0},
			{name: "non-list value", item: map[string]interface{}{"Items": "value"}, wantErr: "must be a list"},
			{name: "non-object entry", item: map[string]interface{}{"Items": []interface{}{float64(1)}}, wantErr: "must be an object"},
			{name: "valid list", item: map[string]interface{}{"Items": []interface{}{map[string]interface{}{"Id": "a"}}}, wantLen: 1},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				items, err := crossCloudOptionalObjectList(tc.item, "Items", "Region[0]")
				if tc.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
						t.Fatalf("crossCloudOptionalObjectList error = %v, want %q", err, tc.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("crossCloudOptionalObjectList error = %v", err)
				}
				if len(items) != tc.wantLen {
					t.Fatalf("crossCloudOptionalObjectList len = %d, want %d", len(items), tc.wantLen)
				}
			})
		}
	})

	t.Run("crossCloudString", func(t *testing.T) {
		cases := []struct {
			name    string
			item    map[string]interface{}
			want    string
			wantErr string
		}{
			{name: "missing key", item: map[string]interface{}{}, wantErr: "missing field Field"},
			{name: "null value", item: map[string]interface{}{"Field": nil}, wantErr: "missing field Field"},
			{name: "non-string value", item: map[string]interface{}{"Field": float64(7)}, wantErr: "must be a string"},
			{name: "string value", item: map[string]interface{}{"Field": "value"}, want: "value"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := crossCloudString(tc.item, "Field", "List[0]")
				if tc.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
						t.Fatalf("crossCloudString error = %v, want %q", err, tc.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("crossCloudString error = %v", err)
				}
				if got != tc.want {
					t.Fatalf("crossCloudString = %q, want %q", got, tc.want)
				}
			})
		}
	})
}

func TestUnitPolarDBCrossCloudRetryClassification(t *testing.T) {
	t.Run("read retries an unreadable 5xx and exhausts the 5xx budget", func(t *testing.T) {
		t.Setenv(helper.EnvRetryMax5xx, "")
		attempts := 0
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			attempts++
			return http.StatusInternalServerError, "upstream gateway error"
		})
		policy := helper.DefaultReadPolicy()
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = time.Millisecond
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := crossCloudRetryRPC(ctx, stub, "DescribeCrossCloudRegion", map[string]interface{}{}, policy)
		if err == nil {
			t.Fatal("unreadable 500 returned no error")
		}
		var unreadable *client.UnreadableResponseError
		if !errors.As(err, &unreadable) || unreadable.StatusCode != http.StatusInternalServerError {
			t.Fatalf("error = %v, want UnreadableResponseError with status 500", err)
		}
		if attempts != 3 {
			t.Fatalf("attempts = %d, want 3 (initial call + 2 server 5xx retries)", attempts)
		}
	})

	t.Run("non-idempotent write does not retry an unreadable 5xx", func(t *testing.T) {
		t.Setenv(helper.EnvRetryMax5xx, "")
		attempts := 0
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			attempts++
			return http.StatusInternalServerError, "upstream gateway error"
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := crossCloudRetryRPC(ctx, stub, "ExecuteCrossCloudOpenAPI", map[string]interface{}{"ProxyInfo": `{"Action":"DescribeDBClusters"}`}, helper.NonIdempotentWritePolicy())
		if err == nil {
			t.Fatal("unreadable 500 returned no error")
		}
		if attempts != 1 {
			t.Fatalf("attempts = %d, want 1 (no retry for a non-idempotent write)", attempts)
		}
	})

	t.Run("successful response is returned", func(t *testing.T) {
		attempts := 0
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			attempts++
			if action != "DescribeCrossCloudRegion" {
				t.Errorf("unexpected action %q", action)
			}
			return http.StatusOK, `{"RequestId":"rid-ok","CrossCloudRegionList":[]}`
		})
		response, err := crossCloudRetryRPC(context.Background(), stub, "DescribeCrossCloudRegion", map[string]interface{}{}, helper.DefaultReadPolicy())
		if err != nil {
			t.Fatalf("crossCloudRetryRPC error = %v", err)
		}
		if response["RequestId"] != "rid-ok" {
			t.Fatalf("response RequestId = %v, want rid-ok", response["RequestId"])
		}
		if attempts != 1 {
			t.Fatalf("attempts = %d, want 1", attempts)
		}
	})
}

func TestUnitPolarDBCrossCloudErrorSanitization(t *testing.T) {
	t.Run("sdk error payload is stripped and request id is preserved", func(t *testing.T) {
		sanitized := sanitizeCrossCloudError(&tea.SDKError{
			Code:       tea.String("InvalidParameter"),
			StatusCode: tea.Int(http.StatusBadRequest),
			Message:    tea.String("bad request"),
			Data:       tea.String(`{"RequestId":"rid-direct","ProxyData":"secret-direct"}`),
		})
		var sdkErr *tea.SDKError
		if !errors.As(sanitized, &sdkErr) {
			t.Fatalf("sanitized error = %T, want *tea.SDKError", sanitized)
		}
		if sdkErr.Data != nil {
			t.Fatalf("sanitized SDKError still carries Data: %v", tea.StringValue(sdkErr.Data))
		}
		if tea.StringValue(sdkErr.Code) != "InvalidParameter" {
			t.Fatalf("sanitized code = %q, want InvalidParameter", tea.StringValue(sdkErr.Code))
		}
		if got := tea.StringValue(sdkErr.Message); got != "bad request (RequestId: rid-direct)" {
			t.Fatalf("sanitized message = %q, want bad request (RequestId: rid-direct)", got)
		}
		if strings.Contains(sanitized.Error(), "secret-direct") {
			t.Fatalf("sanitized error leaks the payload: %s", sanitized.Error())
		}
	})

	t.Run("nil error stays nil and unrelated errors pass through", func(t *testing.T) {
		if sanitizeCrossCloudError(nil) != nil {
			t.Fatal("sanitizeCrossCloudError(nil) returned a non-nil error")
		}
		original := errors.New("plain error")
		if got := sanitizeCrossCloudError(original); got != original {
			t.Fatalf("sanitizeCrossCloudError(plain) = %v, want the original error", got)
		}
	})

	t.Run("rpc error response payload is stripped end to end", func(t *testing.T) {
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			return http.StatusBadRequest, `{"Code":"InvalidParameter","Message":"bad request","RequestId":"rid-rpc","ProxyData":"secret-rpc"}`
		})
		_, err := crossCloudRetryRPC(context.Background(), stub, "ExecuteCrossCloudOpenAPI", map[string]interface{}{"ProxyInfo": `{"Action":"DescribeDBClusters"}`}, helper.NonIdempotentWritePolicy())
		if err == nil {
			t.Fatal("400 response returned no error")
		}
		var sdkErr *tea.SDKError
		if !errors.As(err, &sdkErr) {
			t.Fatalf("error = %T, want *tea.SDKError", err)
		}
		if sdkErr.Data != nil {
			t.Fatalf("returned SDKError still carries Data: %v", tea.StringValue(sdkErr.Data))
		}
		if strings.Contains(err.Error(), "secret-rpc") {
			t.Fatalf("returned error leaks ProxyData: %s", err.Error())
		}
		if !strings.Contains(err.Error(), "rid-rpc") {
			t.Fatalf("returned error = %s, want the RequestId preserved", err.Error())
		}
	})

	t.Run("signed url in rpc error message is redacted", func(t *testing.T) {
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			signed := "http://" + r.Host + r.URL.RequestURI()
			return http.StatusBadRequest, fmt.Sprintf(`{"Code":"InvalidParameter","Message":"bad request %s","RequestId":"rid-url"}`, signed)
		})
		_, err := crossCloudRetryRPC(context.Background(), stub, "ExecuteCrossCloudOpenAPI", map[string]interface{}{"ProxyInfo": `{"Action":"DescribeDBClusters"}`}, helper.NonIdempotentWritePolicy())
		if err == nil {
			t.Fatal("400 response returned no error")
		}
		for _, forbidden := range []string{"AccessKeyId=", "Signature=", "SecurityToken="} {
			if strings.Contains(err.Error(), forbidden) {
				t.Fatalf("returned error still contains signed parameter %q: %s", forbidden, err.Error())
			}
		}
	})

	t.Run("signed url in transport error is redacted", func(t *testing.T) {
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			panic(http.ErrAbortHandler)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := crossCloudRetryRPC(ctx, stub, "ExecuteCrossCloudOpenAPI", map[string]interface{}{"ProxyInfo": `{"Action":"DescribeDBClusters"}`}, helper.NonIdempotentWritePolicy())
		if err == nil {
			t.Fatal("aborted connection returned no error")
		}
		for _, forbidden := range []string{"AccessKeyId=", "Signature=", "SecurityToken="} {
			if strings.Contains(err.Error(), forbidden) {
				t.Fatalf("returned error still contains signed parameter %q: %s", forbidden, err.Error())
			}
		}
	})
}
