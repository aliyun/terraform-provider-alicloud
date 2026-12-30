package epg

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func epgUnitCreateRequest(t *testing.T, apiClient *tfclient.AliyunClient) (fwresource.Resource, tfsdk.Plan, tftypes.Object) {
	t.Helper()
	r := NewEgressProxyConfigurationResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["egress_proxy_configuration_name"] = tftypes.NewValue(tftypes.String, "tf-testacc-epg-unit")
	return r, tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, values)}, objType
}

func TestUnitEpgCreateCancellationBeforeRetryLaunch(t *testing.T) {
	var createCalls int32
	apiClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&createCalls, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"unexpected"}`))
	})
	ctx, cancel := context.WithCancel(context.Background())
	originalRetry := retryWithPolicy
	t.Cleanup(func() { retryWithPolicy = originalRetry })
	retryWithPolicy = func(ctx context.Context, _ time.Duration, _ helper.RetryPolicy, _ func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		cancel()
		return nil, ctx.Err()
	}
	r, plan, objType := epgUnitCreateRequest(t, apiClient)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{Plan: plan}, resp)
	diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "was not sent") || strings.Contains(diagnostics, "may have been created") || strings.Contains(diagnostics, "terraform import") {
		t.Fatalf("zero-request cancellation must be definitively not sent: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&createCalls); got != 0 {
		t.Fatalf("CreateEgressProxyConfiguration requests = %d, want zero", got)
	}
}

func TestUnitEpgCreateFirstCallNotSent(t *testing.T) {
	var createCalls int32
	apiClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&createCalls, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"unexpected"}`))
	})
	ctx, cancel := context.WithCancel(context.Background())
	originalRetry := retryWithPolicy
	t.Cleanup(func() { retryWithPolicy = originalRetry })
	retryWithPolicy = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		cancel()
		return call()
	}
	r, plan, objType := epgUnitCreateRequest(t, apiClient)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{Plan: plan}, resp)
	diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "was not sent") || strings.Contains(diagnostics, "may have been created") || strings.Contains(diagnostics, "terraform import") {
		t.Fatalf("first-call preflight cancellation must be not sent: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&createCalls); got != 0 {
		t.Fatalf("CreateEgressProxyConfiguration requests = %d, want zero", got)
	}
}

func TestUnitEpgCreateLaterAttemptNotSentRemainsAmbiguous(t *testing.T) {
	var createCalls int32
	apiClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&createCalls, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
	})
	ctx, cancel := context.WithCancel(context.Background())
	originalRetry := retryWithPolicy
	t.Cleanup(func() { retryWithPolicy = originalRetry })
	retryWithPolicy = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		if _, err := call(); err == nil {
			t.Fatal("the first attempt must return the retryable fixture error")
		}
		cancel()
		return call()
	}
	r, plan, objType := epgUnitCreateRequest(t, apiClient)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{Plan: plan}, resp)
	diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "may have been created") || strings.Contains(diagnostics, "was not sent") {
		t.Fatalf("a later not-sent result must not erase the first attempt: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Fatalf("CreateEgressProxyConfiguration requests = %d, want one", got)
	}
}

func TestUnitEpgCreateFirstClientNotSent(t *testing.T) {
	var httpCalls int32
	apiClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&httpCalls, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"unexpected"}`))
	})
	originalRetry := retryWithPolicy
	originalRPC := rpcPostWithContext
	t.Cleanup(func() { retryWithPolicy = originalRetry; rpcPostWithContext = originalRPC })
	retryWithPolicy = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		return call()
	}
	var tokens []string
	rpcPostWithContext = func(_ context.Context, _ *tfclient.AliyunClient, _, _, _ string, _, body map[string]interface{}) (map[string]interface{}, error) {
		token, _ := body["ClientToken"].(string)
		tokens = append(tokens, token)
		return nil, tfclient.ErrRpcRequestNotSent
	}
	r, plan, objType := epgUnitCreateRequest(t, apiClient)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, resp)
	diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "was not sent") || strings.Contains(diagnostics, "may have been created") || strings.Contains(diagnostics, "terraform import") {
		t.Fatalf("first client-local not-sent result must remain definitive: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&httpCalls); got != 0 {
		t.Fatalf("HTTP requests = %d, want zero", got)
	}
	if len(tokens) != 1 || tokens[0] == "" {
		t.Fatalf("first client call must carry one non-empty ClientToken: %q", tokens)
	}
}

func TestUnitEpgCreateLaterClientNotSentRemainsAmbiguous(t *testing.T) {
	var httpCalls int32
	apiClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&httpCalls, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
	})
	originalRetry := retryWithPolicy
	originalRPC := rpcPostWithContext
	t.Cleanup(func() { retryWithPolicy = originalRetry; rpcPostWithContext = originalRPC })
	retryWithPolicy = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		if _, err := call(); err == nil {
			t.Fatal("the first client call must return the retryable fixture error")
		}
		return call()
	}
	var tokens []string
	clientCalls := 0
	rpcPostWithContext = func(ctx context.Context, client *tfclient.AliyunClient, productCode, apiVersion, action string, query, body map[string]interface{}) (map[string]interface{}, error) {
		clientCalls++
		token, _ := body["ClientToken"].(string)
		tokens = append(tokens, token)
		if clientCalls > 1 {
			return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled)
		}
		return originalRPC(ctx, client, productCode, apiVersion, action, query, body)
	}
	r, plan, objType := epgUnitCreateRequest(t, apiClient)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("later client-local not-sent must return an ambiguous create diagnostic")
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "may have been created") || strings.Contains(detail, "CreateEgressProxyConfiguration was not sent, so no configuration was created") {
		t.Fatalf("later client-local not-sent must preserve the first attempt as ambiguous: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&httpCalls); got != 1 {
		t.Fatalf("HTTP requests = %d, want one", got)
	}
	if len(tokens) != 2 || tokens[0] == "" || tokens[0] != tokens[1] {
		t.Fatalf("both logical attempts must share one non-empty ClientToken: %q", tokens)
	}
}

func TestUnitEpgCreateUnknownThenRejectedRemainsAmbiguous(t *testing.T) {
	tests := []struct {
		name       string
		secondErr  error
		wantDetail string
	}{
		{
			name:       "UndecodableBadRequest",
			secondErr:  fmt.Errorf("%w: status 400", tfclient.ErrRpcRejectedResponse),
			wantDetail: "rpc request was rejected",
		},
		{
			name: "StructuredBadRequest",
			secondErr: &tea.SDKError{
				Code:       tea.String("InvalidParameter"),
				Message:    tea.String("bad request"),
				StatusCode: tea.Int(400),
			},
			wantDetail: "InvalidParameter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var httpCalls int32
			apiClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&httpCalls, 1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
			})
			originalRetry := retryWithPolicy
			originalRPC := rpcPostWithContext
			t.Cleanup(func() { retryWithPolicy = originalRetry; rpcPostWithContext = originalRPC })
			retryWithPolicy = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
				if _, err := call(); err == nil {
					t.Fatal("the first Create attempt must return the retryable 5xx")
				}
				return call()
			}
			var tokens []string
			clientCalls := 0
			rpcPostWithContext = func(ctx context.Context, client *tfclient.AliyunClient, productCode, apiVersion, action string, query, body map[string]interface{}) (map[string]interface{}, error) {
				clientCalls++
				token, _ := body["ClientToken"].(string)
				tokens = append(tokens, token)
				if clientCalls > 1 {
					return nil, tt.secondErr
				}
				return originalRPC(ctx, client, productCode, apiVersion, action, query, body)
			}
			r, plan, objType := epgUnitCreateRequest(t, apiClient)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("5xx followed by explicit rejection must retain an ambiguous outcome")
			}
			detail := resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "may have been created") || !strings.Contains(detail, "terraform import") || !strings.Contains(detail, tt.wantDetail) {
				t.Fatalf("logical Create uncertainty or original rejection was lost: %v", resp.Diagnostics)
			}
			if strings.Contains(detail, "CreateEgressProxyConfiguration was explicitly rejected") || strings.Contains(detail, "CreateEgressProxyConfiguration was not sent, so no configuration was created") {
				t.Fatalf("a later rejection must not erase the earlier potentially accepted attempt: %v", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&httpCalls); got != 1 {
				t.Fatalf("HTTP requests = %d, want one", got)
			}
			if len(tokens) != 2 || tokens[0] == "" || tokens[0] != tokens[1] {
				t.Fatalf("both logical attempts must share one non-empty ClientToken: %q", tokens)
			}
		})
	}
}
