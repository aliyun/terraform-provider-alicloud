package ram

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitAliCloudRamAccountAccessKeyPolicyRejectBaseline(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{
			name:    "active policy with rules",
			value:   `{"Version":1,"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["0.0.0.0/0","::/0"]}]}`,
			wantErr: false,
		},
		{
			name:    "valid VPC policy",
			value:   `{"Version":1,"Status":"Inactive","Statements":[{"Type":"VPCWhiteList","Value":"vpc-example","IPList":["10.0.0.0/8"]}]}`,
			wantErr: false,
		},
		{
			name:    "missing VPC value",
			value:   `{"Version":1,"Status":"Active","Statements":[{"Type":"VPCWhiteList","IPList":["10.0.0.0/8"]}]}`,
			wantErr: true,
		},
		{
			name:    "null VPC value",
			value:   `{"Version":1,"Status":"Active","Statements":[{"Type":"VPCWhiteList","Value":null,"IPList":["10.0.0.0/8"]}]}`,
			wantErr: true,
		},
		{
			name:    "non-string VPC value",
			value:   `{"Version":1,"Status":"Active","Statements":[{"Type":"VPCWhiteList","Value":1,"IPList":["10.0.0.0/8"]}]}`,
			wantErr: true,
		},
		{
			name:    "forbidden classic value",
			value:   `{"Version":1,"Status":"Active","Statements":[{"Type":"ClassicWhiteList","Value":"vpc-example","IPList":["10.0.0.1/32"]}]}`,
			wantErr: true,
		},
		{
			name:    "forbidden null classic value",
			value:   `{"Version":1,"Status":"Active","Statements":[{"Type":"ClassicWhiteList","Value":null,"IPList":["10.0.0.1/32"]}]}`,
			wantErr: true,
		},
		{
			name:    "disabled policy with rules",
			value:   `{"Version":1,"Status":"Inactive","Statements":[{"Type":"ClassicWhiteList","IPList":["10.0.0.1/32"]}]}`,
			wantErr: false,
		},
		{
			name:    "empty object baseline",
			value:   `{}`,
			wantErr: true,
		},
		{
			name:    "disabled empty baseline",
			value:   `{"Version":1,"Status":"Inactive","Statements":[]}`,
			wantErr: true,
		},
		{
			name:    "invalid json",
			value:   `{not-json}`,
			wantErr: true,
		},
	}

	v := accountAccessKeyPolicyJSONValidator{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := validator.StringRequest{
				Path:        path.Root("access_key_policy"),
				ConfigValue: types.StringValue(tc.value),
			}
			resp := &validator.StringResponse{}
			v.ValidateString(context.Background(), req, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantErr {
				t.Fatalf("access_key_policy=%s: HasError=%v, want %v (diags: %v)", tc.value, got, tc.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyWriteResultUnknown(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "parseable 500", err: tea.NewSDKError(map[string]interface{}{"statusCode": 500, "code": "InternalError"}), want: true},
		{name: "wrapped parseable 503", err: errors.Join(errors.New("retry exhausted"), tea.NewSDKError(map[string]interface{}{"statusCode": 503, "code": "ServiceUnavailable"})), want: true},
		{name: "definite rejection before unknown result", err: errors.Join(tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidParameter"}), tea.NewSDKError(map[string]interface{}{"statusCode": 503, "code": "ServiceUnavailable"})), want: true},
		{name: "unknown result before definite rejection", err: errors.Join(tea.NewSDKError(map[string]interface{}{"statusCode": 503, "code": "ServiceUnavailable"}), tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidParameter"})), want: true},
		{name: "parseable 400", err: tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidParameter"}), want: false},
		{name: "parseable 403", err: tea.NewSDKError(map[string]interface{}{"statusCode": 403, "code": "NoPermission"}), want: false},
		{name: "SDK error without status", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidParameter"}), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := accountAccessKeyPolicyWriteResultUnknown(tc.err); got != tc.want {
				t.Fatalf("accountAccessKeyPolicyWriteResultUnknown(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyRetryRpc(t *testing.T) {
	actions := []struct {
		name string
		call func(context.Context, *connectivity.AliyunClient) error
	}{
		{
			name: "get",
			call: func(ctx context.Context, client *connectivity.AliyunClient) error {
				_, _, err := getAccountAccessKeyPolicy(ctx, client)
				return err
			},
		},
		{
			name: "set",
			call: func(ctx context.Context, client *connectivity.AliyunClient) error {
				return setAccountAccessKeyPolicy(ctx, client, `{"Status":"Active","Statements":[]}`)
			},
		},
	}

	for _, action := range actions {
		t.Run(action.name+" retries unreadable 5xx", func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if requests.Add(1) == 1 {
					w.Header().Set("Content-Type", "text/html")
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte("<html>gateway</html>"))
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"AccessKeyPolicy":"{\"Status\":\"Active\",\"Statements\":[]}"}`))
			}))
			t.Cleanup(server.Close)
			client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

			if err := action.call(context.Background(), client); err != nil {
				t.Fatalf("call returned an error after the retry: %v", err)
			}
			if got := requests.Load(); got != 2 {
				t.Fatalf("HTTP attempts = %d, want 2", got)
			}
		})

		t.Run(action.name+" does not retry unreadable 4xx", func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Type", "text/html")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte("<html>bad request</html>"))
			}))
			t.Cleanup(server.Close)
			client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

			if err := action.call(context.Background(), client); err == nil {
				t.Fatal("call succeeded, want an explicit 4xx rejection")
			}
			if got := requests.Load(); got != 1 {
				t.Fatalf("HTTP attempts = %d, want 1", got)
			}
		})

		t.Run(action.name+" cancellation prevents requests", func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			}))
			t.Cleanup(server.Close)
			client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			if err := action.call(ctx, client); err == nil {
				t.Fatal("call succeeded with a cancelled context")
			}
			if got := requests.Load(); got != 0 {
				t.Fatalf("HTTP attempts = %d, want 0", got)
			}
		})
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyCreateReconcilesUnreadable2xx(t *testing.T) {
	const policy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["0.0.0.0/0"]}]}`

	var setRequests atomic.Int32
	var getRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "SetAccessKeyPolicyForAccount":
			setRequests.Add(1)
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("<html>upstream response was replaced</html>"))
		case "GetAccessKeyPolicyForAccount":
			getRequests.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"AccessKeyPolicy":"{\"Version\":1,\"Status\":\"Active\",\"Statements\":[{\"Type\":\"ClassicWhiteList\",\"IPList\":[\"0.0.0.0/0\"]}]}"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

	ctx := context.Background()
	r := &accountAccessKeyPolicyResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"access_key_policy": tftypes.NewValue(tftypes.String, policy),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}

	var state accountAccessKeyPolicyResourceModel
	resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read created state: %v", resp.Diagnostics)
	}
	if got := state.Id.ValueString(); got != "1234567890" {
		t.Fatalf("created state ID = %q, want the current account ID", got)
	}
	if got := state.AccessKeyPolicy.ValueString(); got != policy {
		t.Fatalf("created state policy = %q, want %q", got, policy)
	}
	if got := setRequests.Load(); got != 1 {
		t.Fatalf("SetAccessKeyPolicyForAccount requests = %d, want 1", got)
	}
	if got := getRequests.Load(); got != 1 {
		t.Fatalf("GetAccessKeyPolicyForAccount requests = %d, want 1", got)
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyCreateReconcilesUnreadable5xxAfterRetries(t *testing.T) {
	const policy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["0.0.0.0/0"]}]}`

	var setRequests atomic.Int32
	var getRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "SetAccessKeyPolicyForAccount":
			setRequests.Add(1)
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("<html>upstream response was replaced</html>"))
		case "GetAccessKeyPolicyForAccount":
			getRequests.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"AccessKeyPolicy":"{\"Version\":1,\"Status\":\"Active\",\"Statements\":[{\"Type\":\"ClassicWhiteList\",\"IPList\":[\"0.0.0.0/0\"]}]}"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

	ctx := context.Background()
	r := &accountAccessKeyPolicyResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"access_key_policy": tftypes.NewValue(tftypes.String, policy),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}

	var state accountAccessKeyPolicyResourceModel
	resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read created state: %v", resp.Diagnostics)
	}
	if got := state.Id.ValueString(); got != "1234567890" {
		t.Fatalf("created state ID = %q, want the current account ID", got)
	}
	if got := state.AccessKeyPolicy.ValueString(); got != policy {
		t.Fatalf("created state policy = %q, want %q", got, policy)
	}
	if got := setRequests.Load(); got < 2 {
		t.Fatalf("SetAccessKeyPolicyForAccount requests = %d, want repeated attempts before reconciliation", got)
	}
	if got := getRequests.Load(); got != 1 {
		t.Fatalf("GetAccessKeyPolicyForAccount requests = %d, want 1", got)
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyCreatePreservesIdentityWhenCancelledAfterUnreadable5xx(t *testing.T) {
	const policy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["0.0.0.0/0"]}]}`

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	originalRetryRpcPost := accountAccessKeyPolicySetRetry
	requestStarted := make(chan struct{})
	retryReturned := make(chan struct{})
	allowResponse := make(chan struct{})
	callbackDone := make(chan struct{})
	t.Cleanup(func() {
		<-callbackDone
		accountAccessKeyPolicySetRetry = originalRetryRpcPost
	})
	go func() {
		<-retryReturned
		close(allowResponse)
	}()
	accountAccessKeyPolicySetRetry = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		go func() {
			_, callErr := call()
			if callErr == nil {
				t.Error("SetAccessKeyPolicyForAccount succeeded, want an unreadable response")
			}
			cancel()
			close(callbackDone)
		}()
		<-requestStarted
		close(retryReturned)
		return nil, context.Canceled
	}

	var setRequests atomic.Int32
	var getRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "SetAccessKeyPolicyForAccount":
			setRequests.Add(1)
			close(requestStarted)
			<-allowResponse
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("<html>upstream response was replaced</html>"))
		case "GetAccessKeyPolicyForAccount":
			getRequests.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"AccessKeyPolicy":"{\"Status\":\"Active\",\"Statements\":[]}"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

	r := &accountAccessKeyPolicyResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"access_key_policy": tftypes.NewValue(tftypes.String, policy),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded with a cancelled reconciliation context, want diagnostics")
	}

	var state accountAccessKeyPolicyResourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &state)...)
	if got := state.Id.ValueString(); got != "1234567890" {
		t.Fatalf("created state ID = %q, want the current account ID", got)
	}
	if got := state.AccessKeyPolicy.ValueString(); got != policy {
		t.Fatalf("created state policy = %q, want %q", got, policy)
	}
	if got := setRequests.Load(); got != 1 {
		t.Fatalf("SetAccessKeyPolicyForAccount requests = %d, want no retry after cancellation", got)
	}
	if got := getRequests.Load(); got != 0 {
		t.Fatalf("GetAccessKeyPolicyForAccount requests = %d, want no read with a cancelled context", got)
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyCreateRejectsLateCallbackAfterRetryTimeout(t *testing.T) {
	const policy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["0.0.0.0/0"]}]}`

	originalRetryRpcPost := accountAccessKeyPolicySetRetry
	allowCallback := make(chan struct{})
	callbackDone := make(chan struct{})
	var releaseOnce sync.Once
	releaseCallback := func() { releaseOnce.Do(func() { close(allowCallback) }) }
	t.Cleanup(func() {
		releaseCallback()
		<-callbackDone
		accountAccessKeyPolicySetRetry = originalRetryRpcPost
	})
	accountAccessKeyPolicySetRetry = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		go func() {
			<-allowCallback
			_, callErr := call()
			if !errors.Is(callErr, context.DeadlineExceeded) {
				t.Errorf("late Set callback error = %v, want DeadlineExceeded without an RPC", callErr)
			}
			close(callbackDone)
		}()
		return nil, context.DeadlineExceeded
	}

	var setRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setRequests.Add(1)
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("<html>untracked write</html>"))
	}))
	t.Cleanup(server.Close)
	client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

	ctx := context.Background()
	r := &accountAccessKeyPolicyResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"access_key_policy": tftypes.NewValue(tftypes.String, policy),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded after a readable retry timeout without a write, want diagnostics")
	}

	releaseCallback()
	<-callbackDone
	if got := setRequests.Load(); got != 0 {
		t.Fatalf("SetAccessKeyPolicyForAccount requests = %d after the retry returned, want no late untracked write", got)
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyRejectsUnrelated404(t *testing.T) {
	const policy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["0.0.0.0/0"]}]}`
	for _, operation := range []string{"read", "delete"} {
		t.Run(operation, func(t *testing.T) {
			var setRequests atomic.Int32
			var getRequests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				switch r.Form.Get("Action") {
				case "SetAccessKeyPolicyForAccount":
					setRequests.Add(1)
				case "GetAccessKeyPolicyForAccount":
					getRequests.Add(1)
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"Code":"InvalidAction","Message":"The specified action is invalid"}`))
			}))
			t.Cleanup(server.Close)
			client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

			ctx := context.Background()
			r := &accountAccessKeyPolicyResource{}
			var configureResp fwresource.ConfigureResponse
			r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":                tftypes.NewValue(tftypes.String, "1234567890"),
				"access_key_policy": tftypes.NewValue(tftypes.String, policy),
			})
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}

			switch operation {
			case "read":
				resp := &fwresource.ReadResponse{State: state}
				r.Read(ctx, fwresource.ReadRequest{State: state}, resp)
				if !resp.Diagnostics.HasError() {
					t.Fatal("Read removed state for an unrelated 404, want diagnostics")
				}
				var actual accountAccessKeyPolicyResourceModel
				resp.Diagnostics.Append(resp.State.Get(ctx, &actual)...)
				if got := actual.Id.ValueString(); got != "1234567890" {
					t.Fatalf("state ID = %q after unrelated 404, want the original account ID", got)
				}
				if got := setRequests.Load(); got != 0 {
					t.Fatalf("SetAccessKeyPolicyForAccount requests = %d, want 0", got)
				}
				if got := getRequests.Load(); got != 1 {
					t.Fatalf("GetAccessKeyPolicyForAccount requests = %d, want 1", got)
				}
			case "delete":
				resp := &fwresource.DeleteResponse{State: state}
				r.Delete(ctx, fwresource.DeleteRequest{State: state}, resp)
				if !resp.Diagnostics.HasError() {
					t.Fatal("Delete succeeded for an unrelated 404, want diagnostics")
				}
				if got := setRequests.Load(); got != 1 {
					t.Fatalf("SetAccessKeyPolicyForAccount requests = %d, want 1", got)
				}
				if got := getRequests.Load(); got != 0 {
					t.Fatalf("GetAccessKeyPolicyForAccount requests = %d, want no reset wait after a failed Set", got)
				}
			}
		})
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyCreateReconcilesTransportFailure(t *testing.T) {
	const policy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["0.0.0.0/0"]}]}`
	cases := []struct {
		name            string
		applied         bool
		rejected        bool
		parseable5xx    bool
		cleanup         bool
		visibleAfterGet int32
		cancelAfterGet  int32
		wantState       bool
		wantError       bool
		wantSetRequests int32
		wantGetRequests int32
	}{
		{name: "applied write remains managed and can be reset", applied: true, cleanup: true, wantState: true, wantSetRequests: 2, wantGetRequests: 3},
		{name: "parseable 5xx applied write remains managed", applied: true, parseable5xx: true, wantState: true, wantSetRequests: 1, wantGetRequests: 1},
		{name: "delayed visibility does not remove provisional state", applied: true, visibleAfterGet: 3, wantState: true, wantSetRequests: 1, wantGetRequests: 3},
		{name: "unapplied write retains provisional state for recovery", cancelAfterGet: 2, wantState: true, wantError: true, wantSetRequests: 1, wantGetRequests: 2},
		{name: "explicit rejection does not save identity or read back", rejected: true, wantError: true, wantSetRequests: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			originalRetryRpcPost := accountAccessKeyPolicySetRetry
			accountAccessKeyPolicySetRetry = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
				return call()
			}
			t.Cleanup(func() { accountAccessKeyPolicySetRetry = originalRetryRpcPost })

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var policyApplied atomic.Bool
			var setRequests atomic.Int32
			var getRequests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				switch r.Form.Get("Action") {
				case "SetAccessKeyPolicyForAccount":
					attempt := setRequests.Add(1)
					if tc.rejected {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusForbidden)
						_, _ = w.Write([]byte(`{"Code":"NoPermission","Message":"explicitly rejected"}`))
						return
					}
					if attempt == 1 {
						policyApplied.Store(tc.applied)
						if tc.parseable5xx {
							w.Header().Set("Content-Type", "application/json")
							w.WriteHeader(http.StatusInternalServerError)
							_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"write outcome is unknown"}`))
							return
						}
						hijacker, ok := w.(http.Hijacker)
						if !ok {
							t.Errorf("the test server does not support hijacking")
							return
						}
						conn, _, err := hijacker.Hijack()
						if err != nil {
							t.Errorf("hijacking the response: %v", err)
							return
						}
						_ = conn.Close()
						return
					}
					policyApplied.Store(false)
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{}`))
				case "GetAccessKeyPolicyForAccount":
					request := getRequests.Add(1)
					if tc.cancelAfterGet == request {
						cancel()
					}
					w.Header().Set("Content-Type", "application/json")
					if policyApplied.Load() && (tc.visibleAfterGet == 0 || request >= tc.visibleAfterGet) {
						_, _ = w.Write([]byte(`{"AccessKeyPolicy":"{\"Version\":1,\"Status\":\"Active\",\"Statements\":[{\"Type\":\"ClassicWhiteList\",\"IPList\":[\"0.0.0.0/0\"]}]}"}`))
						return
					}
					_, _ = w.Write([]byte(`{}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(server.Close)
			client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

			r := &accountAccessKeyPolicyResource{}
			var configureResp fwresource.ConfigureResponse
			r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":                tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"access_key_policy": tftypes.NewValue(tftypes.String, policy),
			})
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
			r.Create(ctx, req, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("Create diagnostics HasError = %v, want %v: %v", got, tc.wantError, resp.Diagnostics)
			}

			if !resp.State.Raw.IsNull() {
				var state accountAccessKeyPolicyResourceModel
				stateDiagnostics := resp.State.Get(ctx, &state)
				if stateDiagnostics.HasError() {
					t.Fatalf("read Create state: %v", stateDiagnostics)
				}
				if tc.wantState {
					if got := state.Id.ValueString(); got != "1234567890" {
						t.Fatalf("created state ID = %q, want the current account ID", got)
					}
					if got := state.AccessKeyPolicy.ValueString(); got != policy {
						t.Fatalf("created state policy = %q, want %q", got, policy)
					}
				} else if !state.Id.IsNull() && !state.Id.IsUnknown() {
					t.Fatalf("explicit rejection saved state ID %q", state.Id.ValueString())
				}
			}

			if tc.cleanup {
				deleteResp := &fwresource.DeleteResponse{State: resp.State}
				r.Delete(ctx, fwresource.DeleteRequest{State: resp.State}, deleteResp)
				if deleteResp.Diagnostics.HasError() {
					t.Fatalf("Delete after transport reconciliation returned diagnostics: %v", deleteResp.Diagnostics)
				}
			}
			if got := setRequests.Load(); got != tc.wantSetRequests {
				t.Fatalf("SetAccessKeyPolicyForAccount requests = %d, want %d", got, tc.wantSetRequests)
			}
			if got := getRequests.Load(); got != tc.wantGetRequests {
				t.Fatalf("GetAccessKeyPolicyForAccount requests = %d, want %d", got, tc.wantGetRequests)
			}
		})
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyUpdateReconcilesTransportFailure(t *testing.T) {
	const priorPolicy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["10.0.0.1/32"]}]}`
	const policy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["10.0.0.2/32"]}]}`
	cases := []struct {
		name                      string
		applied                   bool
		rejected                  bool
		cancelAfterGet            int32
		wantError                 bool
		wantUnknownReconciliation bool
		wantPolicy                string
		wantGetRequests           int32
	}{
		{name: "applied write saves the planned policy", applied: true, wantPolicy: policy, wantGetRequests: 1},
		{name: "unapplied write retains the original state", cancelAfterGet: 2, wantError: true, wantUnknownReconciliation: true, wantPolicy: priorPolicy, wantGetRequests: 2},
		{name: "explicit rejection does not read back", rejected: true, wantError: true, wantPolicy: priorPolicy},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			originalRetryRpcPost := accountAccessKeyPolicySetRetry
			accountAccessKeyPolicySetRetry = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
				return call()
			}
			t.Cleanup(func() { accountAccessKeyPolicySetRetry = originalRetryRpcPost })

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var policyApplied atomic.Bool
			var setRequests atomic.Int32
			var getRequests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				switch r.Form.Get("Action") {
				case "SetAccessKeyPolicyForAccount":
					setRequests.Add(1)
					if tc.rejected {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusForbidden)
						_, _ = w.Write([]byte(`{"Code":"NoPermission","Message":"explicitly rejected"}`))
						return
					}
					policyApplied.Store(tc.applied)
					hijacker, ok := w.(http.Hijacker)
					if !ok {
						t.Errorf("the test server does not support hijacking")
						return
					}
					conn, _, err := hijacker.Hijack()
					if err != nil {
						t.Errorf("hijacking the response: %v", err)
						return
					}
					_ = conn.Close()
				case "GetAccessKeyPolicyForAccount":
					request := getRequests.Add(1)
					if tc.cancelAfterGet == request {
						cancel()
					}
					w.Header().Set("Content-Type", "application/json")
					if policyApplied.Load() {
						_, _ = w.Write([]byte(`{"AccessKeyPolicy":"{\"Version\":1,\"Status\":\"Active\",\"Statements\":[{\"Type\":\"ClassicWhiteList\",\"IPList\":[\"10.0.0.2/32\"]}]}"}`))
						return
					}
					_, _ = w.Write([]byte(`{"AccessKeyPolicy":"{\"Version\":1,\"Status\":\"Active\",\"Statements\":[{\"Type\":\"ClassicWhiteList\",\"IPList\":[\"10.0.0.1/32\"]}]}"}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(server.Close)
			client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

			r := &accountAccessKeyPolicyResource{}
			var configureResp fwresource.ConfigureResponse
			r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":                tftypes.NewValue(tftypes.String, "1234567890"),
				"access_key_policy": tftypes.NewValue(tftypes.String, priorPolicy),
			})
			planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":                tftypes.NewValue(tftypes.String, "1234567890"),
				"access_key_policy": tftypes.NewValue(tftypes.String, policy),
			})
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}
			req := fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}, State: state}
			resp := &fwresource.UpdateResponse{State: state}
			r.Update(ctx, req, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("Update diagnostics HasError = %v, want %v: %v", got, tc.wantError, resp.Diagnostics)
			}
			if tc.wantUnknownReconciliation {
				errors := resp.Diagnostics.Errors()
				if len(errors) != 1 || !strings.Contains(errors[0].Summary(), "reconciling an unknown write result") || !strings.Contains(errors[0].Detail(), "SetAccessKeyPolicyForAccount returned an error with an unknown write result") {
					t.Fatalf("Update diagnostics do not retain the unknown Set error: %v", resp.Diagnostics)
				}
			}

			var actual accountAccessKeyPolicyResourceModel
			stateDiagnostics := resp.State.Get(context.Background(), &actual)
			if stateDiagnostics.HasError() {
				t.Fatalf("read Update state: %v", stateDiagnostics)
			}
			if got := actual.Id.ValueString(); got != "1234567890" {
				t.Fatalf("state ID = %q, want the original account ID", got)
			}
			if got := actual.AccessKeyPolicy.ValueString(); got != tc.wantPolicy {
				t.Fatalf("state policy = %q, want %q", got, tc.wantPolicy)
			}
			if got := setRequests.Load(); got != 1 {
				t.Fatalf("SetAccessKeyPolicyForAccount requests = %d, want 1", got)
			}
			if got := getRequests.Load(); got != tc.wantGetRequests {
				t.Fatalf("GetAccessKeyPolicyForAccount requests = %d, want %d", got, tc.wantGetRequests)
			}
		})
	}
}

func TestUnitAliCloudRamAccountAccessKeyPolicyDeleteReconcilesTransportFailure(t *testing.T) {
	const policy = `{"Status":"Active","Statements":[{"Type":"ClassicWhiteList","IPList":["10.0.0.1/32"]}]}`
	cases := []struct {
		name                      string
		applied                   bool
		rejected                  bool
		cancelAfterGet            int32
		wantError                 bool
		wantUnknownReconciliation bool
		wantGetRequests           int32
	}{
		{name: "applied reset waits for the empty baseline", applied: true, wantGetRequests: 2},
		{name: "unapplied reset retains the original state", cancelAfterGet: 2, wantError: true, wantUnknownReconciliation: true, wantGetRequests: 2},
		{name: "explicit rejection does not read back", rejected: true, wantError: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			originalRetryRpcPost := accountAccessKeyPolicySetRetry
			accountAccessKeyPolicySetRetry = func(_ context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
				return call()
			}
			t.Cleanup(func() { accountAccessKeyPolicySetRetry = originalRetryRpcPost })

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var policyReset atomic.Bool
			var setRequests atomic.Int32
			var getRequests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				switch r.Form.Get("Action") {
				case "SetAccessKeyPolicyForAccount":
					setRequests.Add(1)
					if tc.rejected {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusForbidden)
						_, _ = w.Write([]byte(`{"Code":"NoPermission","Message":"explicitly rejected"}`))
						return
					}
					policyReset.Store(tc.applied)
					hijacker, ok := w.(http.Hijacker)
					if !ok {
						t.Errorf("the test server does not support hijacking")
						return
					}
					conn, _, err := hijacker.Hijack()
					if err != nil {
						t.Errorf("hijacking the response: %v", err)
						return
					}
					_ = conn.Close()
				case "GetAccessKeyPolicyForAccount":
					request := getRequests.Add(1)
					if tc.cancelAfterGet == request {
						cancel()
					}
					w.Header().Set("Content-Type", "application/json")
					if policyReset.Load() {
						_, _ = w.Write([]byte(`{}`))
						return
					}
					_, _ = w.Write([]byte(`{"AccessKeyPolicy":"{\"Version\":1,\"Status\":\"Active\",\"Statements\":[{\"Type\":\"ClassicWhiteList\",\"IPList\":[\"10.0.0.1/32\"]}]}"}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(server.Close)
			client := newAccountAccessKeyPolicyRPCTestClient(t, server.URL)

			r := &accountAccessKeyPolicyResource{}
			var configureResp fwresource.ConfigureResponse
			r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":                tftypes.NewValue(tftypes.String, "1234567890"),
				"access_key_policy": tftypes.NewValue(tftypes.String, policy),
			})
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}
			resp := &fwresource.DeleteResponse{State: state}
			r.Delete(ctx, fwresource.DeleteRequest{State: state}, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("Delete diagnostics HasError = %v, want %v: %v", got, tc.wantError, resp.Diagnostics)
			}
			if tc.wantUnknownReconciliation {
				errors := resp.Diagnostics.Errors()
				if len(errors) != 1 || !strings.Contains(errors[0].Summary(), "reconciling an unknown write result") || !strings.Contains(errors[0].Detail(), "SetAccessKeyPolicyForAccount returned an error with an unknown write result") {
					t.Fatalf("Delete diagnostics do not retain the unknown Set error: %v", resp.Diagnostics)
				}
			}
			if tc.wantError {
				var actual accountAccessKeyPolicyResourceModel
				stateDiagnostics := resp.State.Get(context.Background(), &actual)
				if stateDiagnostics.HasError() {
					t.Fatalf("read Delete state: %v", stateDiagnostics)
				}
				if got := actual.Id.ValueString(); got != "1234567890" {
					t.Fatalf("state ID = %q, want the original account ID", got)
				}
				if got := actual.AccessKeyPolicy.ValueString(); got != policy {
					t.Fatalf("state policy = %q, want the original policy", got)
				}
			}
			if got := setRequests.Load(); got != 1 {
				t.Fatalf("SetAccessKeyPolicyForAccount requests = %d, want 1", got)
			}
			if got := getRequests.Load(); got != tc.wantGetRequests {
				t.Fatalf("GetAccessKeyPolicyForAccount requests = %d, want %d", got, tc.wantGetRequests)
			}
		})
	}
}

func newAccountAccessKeyPolicyRPCTestClient(t *testing.T, endpoint string) *connectivity.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	client, err := connectivity.NewClient(&config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	})
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ims", strings.TrimPrefix(endpoint, "http://"))
	return client
}
