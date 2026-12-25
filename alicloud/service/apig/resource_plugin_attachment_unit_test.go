package apig

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkErrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	pluginAttachmentUnitObjectBody = `{"pluginAttachmentId":"pa-unit","pluginId":"pl-unit","pluginConfig":"YQ==","enable":true,"environmentInfo":{"environmentId":"env-unit","gatewayInfo":{"gatewayId":"gw-unit"}},"resourceInfos":[{"resourceId":"api-unit","resourceName":"api-unit-name","resourceType":"HttpApi"}],"pluginClassInfo":{"name":"DeGraphQL","type":"Plugin","executeStage":"AUTH","executePriority":1}}`
	pluginAttachmentUnitListBody   = `{"code":"Ok","message":"success","requestId":"r","data":{"items":[` + pluginAttachmentUnitObjectBody + `],"totalSize":1,"pageSize":100}}`
	pluginAttachmentUnitEmptyList  = `{"code":"Ok","message":"success","requestId":"r","data":{"items":[],"totalSize":0,"pageSize":100}}`
)

type pluginAttachmentCreateRequestLog struct {
	mu     sync.Mutex
	create int
	list   int
	read   int
}

func (l *pluginAttachmentCreateRequestLog) recordCreate() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.create++
}

func (l *pluginAttachmentCreateRequestLog) recordList() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.list++
}

func (l *pluginAttachmentCreateRequestLog) recordRead() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.read++
}

func (l *pluginAttachmentCreateRequestLog) counts() (create, list, read int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.create, l.list, l.read
}

func newPluginAttachmentUnitClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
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

func newPluginAttachmentCreateUnitClient(t *testing.T, create func() (int, string), list func() (int, string)) (*tfclient.AliyunClient, *pluginAttachmentCreateRequestLog) {
	t.Helper()
	requests := &pluginAttachmentCreateRequestLog{}
	client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/plugin-attachments":
			requests.recordCreate()
			status, body := create()
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/plugin-attachments":
			requests.recordList()
			status, body := list()
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/plugin-attachments/"):
			requests.recordRead()
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":` + pluginAttachmentUnitObjectBody + `}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
	return client, requests
}

func newPluginAttachmentCreateUnitResource(t *testing.T, client *tfclient.AliyunClient) (*pluginAttachmentResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &pluginAttachmentResource{}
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

func pluginAttachmentCreateUnitValue(t *testing.T, objType tftypes.Object, plan bool) tftypes.Value {
	t.Helper()
	return pluginAttachmentCreateUnitValueWithCreateTimeout(t, objType, plan, "")
}

func pluginAttachmentCreateUnitValueWithCreateTimeout(t *testing.T, objType tftypes.Object, plan bool, createTimeout string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["plugin_id"] = tftypes.NewValue(tftypes.String, "pl-unit")
	values["gateway_id"] = tftypes.NewValue(tftypes.String, "gw-unit")
	values["attach_resource_type"] = tftypes.NewValue(tftypes.String, "HttpApi")
	values["environment_id"] = tftypes.NewValue(tftypes.String, "env-unit")
	values["attach_resource_ids"] = tftypes.NewValue(objType.AttributeTypes["attach_resource_ids"], []tftypes.Value{
		tftypes.NewValue(tftypes.String, "api-unit"),
	})
	if createTimeout != "" {
		timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
		if !ok {
			t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
		}
		timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
		for name := range timeoutsType.AttributeTypes {
			timeoutValues[name] = tftypes.NewValue(tftypes.String, nil)
		}
		timeoutValues["create"] = tftypes.NewValue(tftypes.String, createTimeout)
		values["timeouts"] = tftypes.NewValue(timeoutsType, timeoutValues)
	}
	if plan {
		for _, name := range []string{"id", "plugin_config", "enable", "attach_resource_id", "attach_resource_names", "attach_resource_parent_ids", "plugin_class_info"} {
			values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
		}
	}
	return tftypes.NewValue(objType, values)
}

func pluginAttachmentCreateUnitRun(t *testing.T, r *pluginAttachmentResource, schema fwschema.Schema, objType tftypes.Object) *fwresource.CreateResponse {
	t.Helper()
	return pluginAttachmentCreateUnitRunWithContext(t, context.Background(), r, schema, objType)
}

func pluginAttachmentCreateUnitRunWithContext(t *testing.T, ctx context.Context, r *pluginAttachmentResource, schema fwschema.Schema, objType tftypes.Object) *fwresource.CreateResponse {
	t.Helper()
	return pluginAttachmentCreateUnitRunWithCreateTimeout(t, ctx, r, schema, objType, "")
}

func pluginAttachmentCreateUnitRunWithCreateTimeout(t *testing.T, ctx context.Context, r *pluginAttachmentResource, schema fwschema.Schema, objType tftypes.Object, createTimeout string) *fwresource.CreateResponse {
	t.Helper()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: pluginAttachmentCreateUnitValueWithCreateTimeout(t, objType, false, createTimeout)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: pluginAttachmentCreateUnitValueWithCreateTimeout(t, objType, true, createTimeout)},
	}, resp)
	return resp
}

func pluginAttachmentCreateUnitDetail(resp *fwresource.CreateResponse) string {
	var sb strings.Builder
	for _, d := range resp.Diagnostics.Errors() {
		sb.WriteString(d.Detail())
		sb.WriteString("\n")
	}
	return sb.String()
}

func pluginAttachmentCreateUnitWarnings(resp *fwresource.CreateResponse) string {
	var sb strings.Builder
	for _, d := range resp.Diagnostics.Warnings() {
		sb.WriteString(d.Summary())
		sb.WriteString(": ")
		sb.WriteString(d.Detail())
		sb.WriteString("\n")
	}
	return sb.String()
}

// TestUnitAliCloudApigPluginAttachmentCreate500AdoptsUniqueMatch covers the
// contract transient 500 InternalError on CreatePluginAttachment: the create
// is not retried (no idempotency token), the error path reads back by the
// configured filters and targets, and a unique match is adopted so a commit
// that landed before the 500 does not become an orphan.
func TestUnitAliCloudApigPluginAttachmentCreate500AdoptsUniqueMatch(t *testing.T) {
	client, requests := newPluginAttachmentCreateUnitClient(t,
		func() (int, string) {
			return http.StatusInternalServerError, `{"code":"InternalError","message":"internal error"}`
		},
		func() (int, string) { return http.StatusOK, pluginAttachmentUnitListBody },
	)
	r, schema, objType := newPluginAttachmentCreateUnitResource(t, client)

	resp := pluginAttachmentCreateUnitRun(t, r, schema, objType)

	if resp.Diagnostics.HasError() {
		t.Fatalf("expected the unique read-back match to be adopted, got errors: %s", pluginAttachmentCreateUnitDetail(resp))
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("adopting the recovered attachment must write the state")
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if id.ValueString() != "pa-unit" {
		t.Fatalf("state id = %q, want pa-unit", id.ValueString())
	}
	if warnings := pluginAttachmentCreateUnitWarnings(resp); !strings.Contains(warnings, "adopted attachment pa-unit") {
		t.Fatalf("expected an adoption warning naming pa-unit, got: %s", warnings)
	}
	create, list, read := requests.counts()
	if create != 1 {
		t.Fatalf("create requests = %d, want 1 (a transient 500 must not be retried)", create)
	}
	if list != 1 {
		t.Fatalf("lookup requests = %d, want 1", list)
	}
	if read < 1 {
		t.Fatalf("read-back requests = %d, want at least 1", read)
	}
}

// TestUnitAliCloudApigPluginAttachmentCreate500WithoutMatchFails verifies that
// a transient 500 whose read-back finds no unique attachment fails with the
// orphan inspection filters instead of silently creating state.
func TestUnitAliCloudApigPluginAttachmentCreate500WithoutMatchFails(t *testing.T) {
	client, requests := newPluginAttachmentCreateUnitClient(t,
		func() (int, string) {
			return http.StatusInternalServerError, `{"code":"InternalError","message":"internal error"}`
		},
		func() (int, string) { return http.StatusOK, pluginAttachmentUnitEmptyList },
	)
	r, schema, objType := newPluginAttachmentCreateUnitResource(t, client)

	resp := pluginAttachmentCreateUnitRun(t, r, schema, objType)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a 500 without a recoverable attachment must fail")
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("an unresolved unknown outcome must not record state, got %v", resp.State.Raw)
	}
	detail := pluginAttachmentCreateUnitDetail(resp)
	for _, want := range []string{"write result is unknown", "ListPluginAttachments reports no single attachment", "api-unit"} {
		if !strings.Contains(detail, want) {
			t.Errorf("error detail %q does not contain %q", detail, want)
		}
	}
	create, list, read := requests.counts()
	if create != 1 || list != 1 || read != 0 {
		t.Fatalf("requests create=%d list=%d read=%d, want 1/1/0", create, list, read)
	}
}

// TestUnitAliCloudApigPluginAttachmentCreate500LookupFailureFails verifies
// that a failed read-back is reported with the lookup error and the orphan
// filters instead of masking the original create error.
func TestUnitAliCloudApigPluginAttachmentCreate500LookupFailureFails(t *testing.T) {
	client, requests := newPluginAttachmentCreateUnitClient(t,
		func() (int, string) {
			return http.StatusInternalServerError, `{"code":"InternalError","message":"internal error"}`
		},
		func() (int, string) {
			return http.StatusBadRequest, `{"code":"InvalidParameter.FormatError","message":"bad request"}`
		},
	)
	r, schema, objType := newPluginAttachmentCreateUnitResource(t, client)

	resp := pluginAttachmentCreateUnitRun(t, r, schema, objType)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a 500 whose read-back failed must fail")
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("an unresolved unknown outcome must not record state, got %v", resp.State.Raw)
	}
	detail := pluginAttachmentCreateUnitDetail(resp)
	for _, want := range []string{"write result is unknown and the read-back search failed", "InvalidParameter.FormatError"} {
		if !strings.Contains(detail, want) {
			t.Errorf("error detail %q does not contain %q", detail, want)
		}
	}
	create, list, read := requests.counts()
	if create != 1 || list != 1 || read != 0 {
		t.Fatalf("requests create=%d list=%d read=%d, want 1/1/0", create, list, read)
	}
}

// TestUnitAliCloudApigPluginAttachmentCreateExplicitRejectionSkipsLookup
// verifies that an explicit server rejection is reported as the plain create
// error without a read-back, because the request was not applied.
func TestUnitAliCloudApigPluginAttachmentCreateExplicitRejectionSkipsLookup(t *testing.T) {
	client, requests := newPluginAttachmentCreateUnitClient(t,
		func() (int, string) {
			return http.StatusBadRequest, `{"code":"InvalidParameter.IsEmpty","message":"Parameter pluginId should not be empty."}`
		},
		func() (int, string) { return http.StatusOK, pluginAttachmentUnitListBody },
	)
	r, schema, objType := newPluginAttachmentCreateUnitResource(t, client)

	resp := pluginAttachmentCreateUnitRun(t, r, schema, objType)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a 400 rejection must fail")
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("an explicit rejection must not record state, got %v", resp.State.Raw)
	}
	detail := pluginAttachmentCreateUnitDetail(resp)
	if !strings.Contains(detail, "InvalidParameter.IsEmpty") {
		t.Errorf("error detail %q does not contain the rejection code", detail)
	}
	if strings.Contains(detail, "write result is unknown") {
		t.Errorf("error detail %q must not report an unknown write result for an explicit rejection", detail)
	}
	create, list, read := requests.counts()
	if create != 1 || list != 0 || read != 0 {
		t.Fatalf("requests create=%d list=%d read=%d, want 1/0/0", create, list, read)
	}
}

// TestUnitAliCloudApigPluginAttachmentPluginConfigEmptyRoundTrip verifies that
// an explicit empty plugin_config is accepted by the schema and that the state
// keeps the empty remote value instead of normalizing it to null, so clearing
// the configuration is expressible and the write/read round trip stays stable.
func TestUnitAliCloudApigPluginAttachmentPluginConfigEmptyRoundTrip(t *testing.T) {
	r := &pluginAttachmentResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	attr, ok := schemaResp.Schema.Attributes["plugin_config"].(fwschema.StringAttribute)
	if !ok {
		t.Fatalf("plugin_config attribute is %T, want schema.StringAttribute", schemaResp.Schema.Attributes["plugin_config"])
	}
	for _, v := range attr.Validators {
		var vResp validator.StringResponse
		v.ValidateString(context.Background(), validator.StringRequest{
			Path:        path.Root("plugin_config"),
			ConfigValue: types.StringValue(""),
		}, &vResp)
		if vResp.Diagnostics.HasError() {
			t.Fatalf("explicit empty plugin_config must be accepted, got %v", vResp.Diagnostics)
		}
	}
	cases := []struct {
		name   string
		prior  types.String
		object map[string]interface{}
		want   string
	}{
		{"explicit empty stays empty", types.StringValue(""), map[string]interface{}{"pluginConfig": ""}, ""},
		{"absent remote keeps empty", types.StringValue(""), map[string]interface{}{}, ""},
		{"null prior settles empty", types.StringNull(), map[string]interface{}{"pluginConfig": ""}, ""},
		{"non-empty preserved", types.StringValue("YQ=="), map[string]interface{}{"pluginConfig": "YQ=="}, "YQ=="},
		{"remote cleared detected", types.StringValue("YQ=="), map[string]interface{}{"pluginConfig": ""}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := pluginAttachmentStateFromObject(context.Background(), tc.object, pluginAttachmentResourceModel{PluginConfig: tc.prior})
			if got.PluginConfig.IsNull() || got.PluginConfig.IsUnknown() {
				t.Fatalf("plugin_config = %v, want known %q", got.PluginConfig, tc.want)
			}
			if got.PluginConfig.ValueString() != tc.want {
				t.Fatalf("plugin_config = %q, want %q", got.PluginConfig.ValueString(), tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPluginAttachmentObjectSettled covers the read-back
// convergence check used by the create/update waiter: only a snapshot whose
// enable, plugin_config and target set match the planned values is accepted.
func TestUnitAliCloudApigPluginAttachmentObjectSettled(t *testing.T) {
	targets := pluginAttachmentListValue(context.Background(), []string{"api-a", "api-b"})
	plan := pluginAttachmentResourceModel{
		Enable:            types.BoolValue(false),
		PluginConfig:      types.StringValue(""),
		AttachResourceIds: targets,
	}
	object := func(enable bool, config string, ids ...string) map[string]interface{} {
		resourceInfos := make([]interface{}, 0, len(ids))
		for _, id := range ids {
			resourceInfos = append(resourceInfos, map[string]interface{}{"resourceId": id, "resourceType": "HttpApi"})
		}
		return map[string]interface{}{"enable": enable, "pluginConfig": config, "resourceInfos": resourceInfos}
	}
	cases := []struct {
		name   string
		plan   pluginAttachmentResourceModel
		object map[string]interface{}
		want   bool
	}{
		{"matching values", plan, object(false, "", "api-a", "api-b"), true},
		{"matching target set in another order", plan, object(false, "", "api-b", "api-a"), true},
		{"stale enable", plan, object(true, "", "api-a", "api-b"), false},
		{"stale plugin config", plan, object(false, "YQ==", "api-a", "api-b"), false},
		{"stale targets", plan, object(false, "", "api-a"), false},
		{"missing targets", plan, map[string]interface{}{"enable": false, "pluginConfig": ""}, false},
		{"missing enable matches false plan", plan, map[string]interface{}{"pluginConfig": "", "resourceInfos": []interface{}{
			map[string]interface{}{"resourceId": "api-a"},
			map[string]interface{}{"resourceId": "api-b"},
		}}, true},
		{"missing enable misses true plan", pluginAttachmentResourceModel{
			Enable:            types.BoolValue(true),
			PluginConfig:      types.StringValue(""),
			AttachResourceIds: targets,
		}, object(false, "", "api-a", "api-b"), false},
		{"unknown plan fields are skipped", pluginAttachmentResourceModel{
			Enable:            types.BoolUnknown(),
			PluginConfig:      types.StringUnknown(),
			AttachResourceIds: types.ListUnknown(types.StringType),
		}, object(true, "YQ==", "api-other"), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pluginAttachmentObjectSettled(context.Background(), tc.object, tc.plan); got != tc.want {
				t.Fatalf("pluginAttachmentObjectSettled = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPluginAttachmentCreateTimeoutReadBackBoundToLifecycle
// verifies that the configured create timeout drives the operation deadline: an
// in-flight create is aborted by it, the
// abandoned request settles before the unknown-outcome read-back, and the
// read-back itself stays inside the create lifecycle budget instead of using
// the parent context.
func TestUnitAliCloudApigPluginAttachmentCreateTimeoutReadBackBoundToLifecycle(t *testing.T) {
	var requests pluginAttachmentCreateRequestLog
	canceled := make(chan struct{})
	var cancelOnce sync.Once
	client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/plugin-attachments":
			requests.recordCreate()
			_, _ = io.ReadAll(r.Body)
			select {
			case <-r.Context().Done():
				cancelOnce.Do(func() { close(canceled) })
			case <-time.After(2 * time.Second):
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"InternalError","message":"internal error"}`))
			}
		case r.Method == http.MethodGet && r.URL.Path == "/v1/plugin-attachments":
			requests.recordList()
			_, _ = w.Write([]byte(pluginAttachmentUnitEmptyList))
		default:
			requests.recordRead()
			_, _ = w.Write([]byte(`{"code":"Ok","message":"success","requestId":"r","data":` + pluginAttachmentUnitObjectBody + `}`))
		}
	})
	r, schema, objType := newPluginAttachmentCreateUnitResource(t, client)

	start := time.Now()
	resp := pluginAttachmentCreateUnitRunWithCreateTimeout(t, context.Background(), r, schema, objType, "200ms")
	elapsed := time.Since(start)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a create whose lifecycle deadline expires must fail")
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("an unresolved unknown outcome must not record state, got %v", resp.State.Raw)
	}
	detail := pluginAttachmentCreateUnitDetail(resp)
	for _, want := range []string{"write result is unknown", "context deadline exceeded"} {
		if !strings.Contains(detail, want) {
			t.Errorf("error detail %q does not contain %q", detail, want)
		}
	}
	create, list, read := requests.counts()
	if create != 1 || list != 0 || read != 0 {
		t.Fatalf("requests create=%d list=%d read=%d, want 1/0/0 (the read-back must stay inside the expired lifecycle budget)", create, list, read)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("create took %s, want the abandoned attempt and read-back bounded by the lifecycle deadline", elapsed)
	}
	select {
	case <-canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("the in-flight create request was not aborted when the lifecycle deadline expired")
	}
}

// TestUnitAliCloudApigPluginAttachmentInFlightWriteJoin covers the create
// settlement handshake: a recorded result is returned even after the attempt
// cleared its in-flight marker, a still-running attempt is joined within the
// grace and reports its recorded result, and an attempt outliving the grace is
// reported as unsettled.
func TestUnitAliCloudApigPluginAttachmentInFlightWriteJoin(t *testing.T) {
	t.Run("recorded before join", func(t *testing.T) {
		var inFlight pluginAttachmentInFlightWrite
		finish := inFlight.begin()
		finish(map[string]interface{}{"ok": true}, nil)
		response, err, settled := inFlight.join(20 * time.Millisecond)
		if !settled || err != nil || response["ok"] != true {
			t.Fatalf("join = (%v, %v, %v), want recorded success", response, err, settled)
		}
	})
	t.Run("still running then settles", func(t *testing.T) {
		var inFlight pluginAttachmentInFlightWrite
		finish := inFlight.begin()
		go func() {
			time.Sleep(20 * time.Millisecond)
			finish(nil, errors.New("late error"))
		}()
		response, err, settled := inFlight.join(time.Second)
		if !settled || response != nil || err == nil || err.Error() != "late error" {
			t.Fatalf("join = (%v, %v, %v), want recorded late error", response, err, settled)
		}
	})
	t.Run("outlives grace", func(t *testing.T) {
		var inFlight pluginAttachmentInFlightWrite
		finish := inFlight.begin()
		_, _, settled := inFlight.join(20 * time.Millisecond)
		if settled {
			t.Fatal("join must report unsettled when the attempt outlives the grace")
		}
		finish(map[string]interface{}{"ok": true}, nil)
	})
	t.Run("no attempt", func(t *testing.T) {
		var inFlight pluginAttachmentInFlightWrite
		if _, _, settled := inFlight.join(20 * time.Millisecond); settled {
			t.Fatal("join without an launched attempt must report unsettled")
		}
	})
}

// TestUnitAliCloudApigPluginAttachmentCreateResponseLost covers the shapes
// whose response may have been lost after the server applied the request.
func TestUnitAliCloudApigPluginAttachmentCreateResponseLost(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"transport http", errors.New(`Post "http://apig.example.com/v1/plugin-attachments": EOF`), true},
		{"transport https", errors.New(`Post "https://apig.example.com/v1/plugin-attachments": dial tcp: connection refused`), true},
		{"roa transport wrapper", &tfclient.RoaTransportError{Err: errors.New("connection reset")}, true},
		{"sdk client timeout", sdkErrors.NewClientError(sdkErrors.TimeoutErrorCode, "timeout", nil), true},
		{"tea client timeout", &tea.SDKError{Code: tea.String("Timeout"), Message: tea.String("Client.Timeout exceeded while awaiting headers")}, true},
		{"tea server 500", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}, false},
		{"explicit throttling", &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("Requests throttled")}, false},
		{"plain error", errors.New("InvalidParameter.IsEmpty"), false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pluginAttachmentCreateResponseLost(tc.err); got != tc.want {
				t.Errorf("pluginAttachmentCreateResponseLost(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// TestUnitAliCloudApigPluginAttachmentCreateOutcomeUnknown covers which
// failures take the read-back path: transient 5xx, transport failures and
// context errors may have committed; throttling and the declared conflict are
// explicit verdicts.
func TestUnitAliCloudApigPluginAttachmentCreateOutcomeUnknown(t *testing.T) {
	policy := helper.NonIdempotentWritePolicy().WithExtraCodes("Conflict.AppClusterIsAlreadyInChanging")
	testCases := []struct {
		name         string
		err          error
		responseLost bool
		want         bool
	}{
		{"response lost", errors.New("boom"), true, true},
		{"deadline exceeded", context.DeadlineExceeded, false, true},
		{"canceled", context.Canceled, false, true},
		{"internal error 500", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}, false, true},
		{"status 500", &tea.SDKError{Code: tea.String(""), Message: tea.String("code: 500, internal error"), StatusCode: tea.Int(500)}, false, true},
		{"service unavailable", &tea.SDKError{Code: tea.String("ServiceUnavailable"), Message: tea.String("unavailable")}, false, true},
		{"transport eof", fmt.Errorf("request failed: %w", errors.New("EOF")), false, false},
		{"throttling", &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("throttled")}, false, false},
		{"cluster changing conflict", &tea.SDKError{Code: tea.String("Conflict.AppClusterIsAlreadyInChanging"), Message: tea.String("changing")}, false, false},
		{"invalid parameter", &tea.SDKError{Code: tea.String("InvalidParameter.IsEmpty"), Message: tea.String("empty")}, false, false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pluginAttachmentCreateOutcomeUnknown(tc.err, tc.responseLost, policy); got != tc.want {
				t.Errorf("pluginAttachmentCreateOutcomeUnknown(%v, %v) = %v, want %v", tc.err, tc.responseLost, got, tc.want)
			}
		})
	}
}

func pluginAttachmentUnitTimeoutsValue(create, read, update, deleteTimeout string) timeouts.Value {
	value := func(raw string) attr.Value {
		if raw == "" {
			return types.StringNull()
		}
		return types.StringValue(raw)
	}
	return timeouts.Value{Object: types.ObjectValueMust(pluginAttachmentTimeoutAttrTypes, map[string]attr.Value{
		"create": value(create),
		"read":   value(read),
		"update": value(update),
		"delete": value(deleteTimeout),
	})}
}

// TestUnitAliCloudApigPluginAttachmentTimeouts covers the official timeouts
// block: it exists on the schema, unset values fall back to the five minute
// default, configured values are parsed per lifecycle, invalid values report a
// diagnostic with the default, and a known timeouts value is preserved across
// the API state mapping.
func TestUnitAliCloudApigPluginAttachmentTimeouts(t *testing.T) {
	r := &pluginAttachmentResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	if _, ok := schemaResp.Schema.Blocks["timeouts"]; !ok {
		t.Fatal("schema must declare the official timeouts block")
	}

	ctx := context.Background()
	nullTimeouts := pluginAttachmentNullTimeouts()
	if got, diags := nullTimeouts.Create(ctx, pluginAttachmentTimeout); diags.HasError() || got != pluginAttachmentTimeout {
		t.Errorf("null create timeout = %s (diags %v), want default %s", got, diags, pluginAttachmentTimeout)
	}
	if got, diags := nullTimeouts.Read(ctx, pluginAttachmentTimeout); diags.HasError() || got != pluginAttachmentTimeout {
		t.Errorf("null read timeout = %s (diags %v), want default %s", got, diags, pluginAttachmentTimeout)
	}
	if got, diags := nullTimeouts.Update(ctx, pluginAttachmentTimeout); diags.HasError() || got != pluginAttachmentTimeout {
		t.Errorf("null update timeout = %s (diags %v), want default %s", got, diags, pluginAttachmentTimeout)
	}
	if got, diags := nullTimeouts.Delete(ctx, pluginAttachmentTimeout); diags.HasError() || got != pluginAttachmentTimeout {
		t.Errorf("null delete timeout = %s (diags %v), want default %s", got, diags, pluginAttachmentTimeout)
	}

	custom := pluginAttachmentUnitTimeoutsValue("2m", "3m", "4m", "5m")
	if got, diags := custom.Create(ctx, pluginAttachmentTimeout); diags.HasError() || got != 2*time.Minute {
		t.Errorf("custom create timeout = %s (diags %v), want 2m", got, diags)
	}
	if got, diags := custom.Read(ctx, pluginAttachmentTimeout); diags.HasError() || got != 3*time.Minute {
		t.Errorf("custom read timeout = %s (diags %v), want 3m", got, diags)
	}
	if got, diags := custom.Update(ctx, pluginAttachmentTimeout); diags.HasError() || got != 4*time.Minute {
		t.Errorf("custom update timeout = %s (diags %v), want 4m", got, diags)
	}
	if got, diags := custom.Delete(ctx, pluginAttachmentTimeout); diags.HasError() || got != 5*time.Minute {
		t.Errorf("custom delete timeout = %s (diags %v), want 5m", got, diags)
	}

	invalid := pluginAttachmentUnitTimeoutsValue("not-a-duration", "", "", "")
	if got, diags := invalid.Create(ctx, pluginAttachmentTimeout); !diags.HasError() || got != pluginAttachmentTimeout {
		t.Errorf("invalid create timeout = %s (diags %v), want default with diagnostic", got, diags)
	}

	preserved := pluginAttachmentStateFromObject(ctx, map[string]interface{}{}, pluginAttachmentResourceModel{Timeouts: custom})
	if !preserved.Timeouts.Object.Equal(custom.Object) {
		t.Errorf("state mapping must preserve the planned timeouts block, got %v", preserved.Timeouts)
	}

	unset := pluginAttachmentStateFromObject(ctx, map[string]interface{}{}, pluginAttachmentResourceModel{})
	if !unset.Timeouts.IsNull() {
		t.Errorf("state mapping without prior timeouts must keep a null timeouts object, got %v", unset.Timeouts)
	}
	if got, diags := unset.Timeouts.Delete(ctx, pluginAttachmentTimeout); diags.HasError() || got != pluginAttachmentTimeout {
		t.Errorf("mapped null timeouts delete = %s (diags %v), want default %s", got, diags, pluginAttachmentTimeout)
	}
}

// TestUnitAliCloudApigPluginAttachmentEnvironmentState covers the gateway_id
// and environment_id mapping: nested environmentInfo wins, top-level fields
// are the fallback, absent values keep the configured state, and a changed
// API value overrides the prior state so drift is visible.
func TestUnitAliCloudApigPluginAttachmentEnvironmentState(t *testing.T) {
	prior := pluginAttachmentResourceModel{
		GatewayId:     types.StringValue("gw-configured"),
		EnvironmentId: types.StringValue("env-configured"),
	}
	cases := []struct {
		name    string
		object  map[string]interface{}
		prior   pluginAttachmentResourceModel
		wantGW  string
		wantEnv string
	}{
		{
			name: "nested environmentInfo overrides configured state",
			object: map[string]interface{}{"environmentInfo": map[string]interface{}{
				"environmentId": "env-api",
				"gatewayInfo":   map[string]interface{}{"gatewayId": "gw-api"},
			}},
			prior:  prior,
			wantGW: "gw-api", wantEnv: "env-api",
		},
		{
			name:   "top-level identifiers are the fallback",
			object: map[string]interface{}{"environmentId": "env-top", "gatewayId": "gw-top"},
			prior:  prior,
			wantGW: "gw-top", wantEnv: "env-top",
		},
		{
			name:   "top-level gatewayInfo is the fallback",
			object: map[string]interface{}{"environmentInfo": map[string]interface{}{"environmentId": "env-api"}, "gatewayInfo": map[string]interface{}{"gatewayId": "gw-top-info"}},
			prior:  prior,
			wantGW: "gw-top-info", wantEnv: "env-api",
		},
		{
			name:   "missing identifiers keep configured state",
			object: map[string]interface{}{"pluginId": "pl-unit"},
			prior:  prior,
			wantGW: "gw-configured", wantEnv: "env-configured",
		},
		{
			name:   "changed API identifiers override prior state",
			object: map[string]interface{}{"environmentId": "env-new", "gatewayId": "gw-new"},
			prior:  prior,
			wantGW: "gw-new", wantEnv: "env-new",
		},
		{
			name: "import state takes identifiers from the response",
			object: map[string]interface{}{"environmentInfo": map[string]interface{}{
				"environmentId": "env-import",
				"gatewayInfo":   map[string]interface{}{"gatewayId": "gw-import"},
			}},
			prior:  pluginAttachmentResourceModel{},
			wantGW: "gw-import", wantEnv: "env-import",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := pluginAttachmentStateFromObject(context.Background(), tc.object, tc.prior)
			if got.GatewayId.ValueString() != tc.wantGW {
				t.Errorf("gateway_id = %q, want %q", got.GatewayId.ValueString(), tc.wantGW)
			}
			if got.EnvironmentId.ValueString() != tc.wantEnv {
				t.Errorf("environment_id = %q, want %q", got.EnvironmentId.ValueString(), tc.wantEnv)
			}
		})
	}
}

// TestUnitAliCloudApigPluginAttachmentAlignOrder covers the resource-private
// order alignment: the configured order is kept when the API returns the same
// unique ID set, and any mismatch leaves the response order untouched.
func TestUnitAliCloudApigPluginAttachmentAlignOrder(t *testing.T) {
	cases := []struct {
		name      string
		ids       []string
		names     []string
		order     []string
		wantIds   []string
		wantNames []string
	}{
		{
			name: "same set is reordered with names aligned",
			ids:  []string{"api-b", "api-a"}, names: []string{"B", "A"}, order: []string{"api-a", "api-b"},
			wantIds: []string{"api-a", "api-b"}, wantNames: []string{"A", "B"},
		},
		{
			name: "different set stays unchanged",
			ids:  []string{"api-b", "api-a"}, names: []string{"B", "A"}, order: []string{"api-a", "api-c"},
			wantIds: []string{"api-b", "api-a"}, wantNames: []string{"B", "A"},
		},
		{
			name: "length mismatch stays unchanged",
			ids:  []string{"api-b", "api-a"}, names: []string{"B", "A"}, order: []string{"api-a"},
			wantIds: []string{"api-b", "api-a"}, wantNames: []string{"B", "A"},
		},
		{
			name: "duplicate response ids stay unchanged",
			ids:  []string{"api-a", "api-a"}, names: []string{"A1", "A2"}, order: []string{"api-a", "api-a"},
			wantIds: []string{"api-a", "api-a"}, wantNames: []string{"A1", "A2"},
		},
		{
			name: "empty response stays unchanged",
			ids:  []string{}, names: []string{}, order: []string{"api-a"},
			wantIds: []string{}, wantNames: []string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotIds, gotNames := pluginAttachmentAlignOrder(tc.ids, tc.names, tc.order)
			if strings.Join(gotIds, ",") != strings.Join(tc.wantIds, ",") {
				t.Errorf("ids = %v, want %v", gotIds, tc.wantIds)
			}
			if strings.Join(gotNames, ",") != strings.Join(tc.wantNames, ",") {
				t.Errorf("names = %v, want %v", gotNames, tc.wantNames)
			}
		})
	}
}

func pluginAttachmentUnitStateValue(t *testing.T, objType tftypes.Object, timeoutName, timeout string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, "pa-unit")
	values["plugin_id"] = tftypes.NewValue(tftypes.String, "pl-unit")
	values["gateway_id"] = tftypes.NewValue(tftypes.String, "gw-unit")
	values["attach_resource_type"] = tftypes.NewValue(tftypes.String, "HttpApi")
	values["environment_id"] = tftypes.NewValue(tftypes.String, "env-unit")
	values["attach_resource_ids"] = tftypes.NewValue(objType.AttributeTypes["attach_resource_ids"], []tftypes.Value{
		tftypes.NewValue(tftypes.String, "api-unit"),
	})
	if timeoutName != "" && timeout != "" {
		timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
		if !ok {
			t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
		}
		timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
		for name := range timeoutsType.AttributeTypes {
			timeoutValues[name] = tftypes.NewValue(tftypes.String, nil)
		}
		timeoutValues[timeoutName] = tftypes.NewValue(tftypes.String, timeout)
		values["timeouts"] = tftypes.NewValue(timeoutsType, timeoutValues)
	}
	return tftypes.NewValue(objType, values)
}

// TestUnitAliCloudApigPluginAttachmentNonCreateCallsBindLifecycleContext
// verifies that every ROA call, not only Create, is bound to the operation
// context: Get (service Describe/List and resource Read), Update and Delete
// abort the in-flight request when the configured lifecycle timeout expires.
func TestUnitAliCloudApigPluginAttachmentNonCreateCallsBindLifecycleContext(t *testing.T) {
	canceled := make(chan string, 16)
	client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.ReadAll(r.Body)
		select {
		case <-r.Context().Done():
			canceled <- r.Method + " " + r.URL.Path
		case <-time.After(2 * time.Second):
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"InternalError","message":"internal error"}`))
		}
	})
	r, schema, objType := newPluginAttachmentCreateUnitResource(t, client)

	expectCancel := func(label, method, path string, fn func()) {
		t.Helper()
		start := time.Now()
		fn()
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Errorf("%s took %s; want the lifecycle-bounded call to return promptly", label, elapsed)
		}
		select {
		case got := <-canceled:
			want := method + " " + path
			if got != want {
				t.Errorf("%s aborted request = %q, want %q", label, got, want)
			}
		case <-time.After(2 * time.Second):
			t.Errorf("%s did not abort its in-flight ROA request when the lifecycle deadline expired", label)
		}
	}

	expectCancel("DescribeApigPluginAttachment", "GET", "/v1/plugin-attachments/pa-unit", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		defer cancel()
		if _, err := NewService(client).DescribeApigPluginAttachment(ctx, "pa-unit"); err == nil {
			t.Error("Describe must fail when the operation deadline expires")
		}
	})
	expectCancel("ListApigPluginAttachments", "GET", "/v1/plugin-attachments", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		defer cancel()
		if _, err := NewService(client).ListApigPluginAttachments(ctx, map[string]*string{}); err == nil {
			t.Error("List must fail when the operation deadline expires")
		}
	})
	expectCancel("Read", "GET", "/v1/plugin-attachments/pa-unit", func() {
		resp := &fwresource.ReadResponse{}
		r.Read(context.Background(), fwresource.ReadRequest{
			State: tfsdk.State{Schema: schema, Raw: pluginAttachmentUnitStateValue(t, objType, "read", "150ms")},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Error("Read must report the lifecycle deadline failure")
		}
	})
	expectCancel("Update", "PUT", "/v1/plugin-attachments/pa-unit", func() {
		planState := pluginAttachmentUnitStateValue(t, objType, "update", "150ms")
		resp := &fwresource.UpdateResponse{}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Config: tfsdk.Config{Schema: schema, Raw: planState},
			Plan:   tfsdk.Plan{Schema: schema, Raw: planState},
			State:  tfsdk.State{Schema: schema, Raw: planState},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Error("Update must report the lifecycle deadline failure")
		}
	})
	expectCancel("Delete", "DELETE", "/v1/plugin-attachments/pa-unit", func() {
		resp := &fwresource.DeleteResponse{}
		r.Delete(context.Background(), fwresource.DeleteRequest{
			State: tfsdk.State{Schema: schema, Raw: pluginAttachmentUnitStateValue(t, objType, "delete", "150ms")},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Error("Delete must report the lifecycle deadline failure")
		}
	})
}

func TestUnitAliCloudApigPluginAttachmentIdentity(t *testing.T) {
	for _, id := range []string{"", " ", ".", "..", "pa-unit/other", "pa-unit"} {
		var requests pluginAttachmentCreateRequestLog
		client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests.recordRead()
			_, _ = io.WriteString(w, `{"data":{"pluginAttachmentId":"pa-other"}}`)
		})
		_, err := NewService(client).DescribeApigPluginAttachment(context.Background(), id)
		_, _, calls := requests.counts()
		if err == nil || (id != "pa-unit" && calls != 0) || (id == "pa-unit" && calls != 1) {
			t.Errorf("accepted unverified identity %q, requests %d", id, calls)
		}
	}
}

func TestUnitAliCloudApigPluginAttachmentWrongScope(t *testing.T) {
	for _, field := range []string{"gw-unit", "env-unit", "pl-unit", "HttpApi"} {
		t.Run(field, func(t *testing.T) {
			client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				obj := pluginAttachmentUnitObjectBody
				if req.Method == http.MethodGet {
					obj = strings.Replace(obj, field, "other", 1)
				}
				_, _ = fmt.Fprintf(w, `{"code":"Ok","data":%s}`, obj)
			})
			r, schema, typ := newPluginAttachmentCreateUnitResource(t, client)
			resp := pluginAttachmentCreateUnitRun(t, r, schema, typ)
			if !resp.Diagnostics.HasError() || !strings.Contains(pluginAttachmentCreateUnitDetail(resp), "scope") {
				t.Fatalf("wrong scope accepted or misclassified: %v", resp.Diagnostics)
			}
			var got pluginAttachmentResourceModel
			if resp.State.Get(context.Background(), &got).HasError() || got.Id.ValueString() != "pa-unit" {
				t.Fatal("lost confirmed create ID after inconsistent read-back")
			}
		})
	}
}

// A list candidate is not a create receipt. A mismatched detail response must
// not bind a different attachment even when its mutable fields match.
func TestUnitAliCloudApigPluginAttachmentRecoveryIdentity(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		detail string
		adopt  bool
	}{
		{"confirmed detail", http.StatusOK, pluginAttachmentUnitObjectBody, true},
		{"unknown write", http.StatusInternalServerError, strings.Replace(pluginAttachmentUnitObjectBody, "gw-unit", "gw-other", 1), false},
		{"missing create id", http.StatusOK, strings.Replace(pluginAttachmentUnitObjectBody, "pa-unit", "pa-other", 1), false},
		{"incomplete scope", http.StatusOK, strings.Replace(pluginAttachmentUnitObjectBody, "gatewayInfo", "omittedGateway", 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case req.Method == http.MethodPost:
					w.WriteHeader(tc.status)
					if tc.status == http.StatusOK {
						_, _ = io.WriteString(w, `{"code":"Ok","data":{}}`)
					} else {
						_, _ = io.WriteString(w, `{"code":"InternalError","message":"internal error"}`)
					}
				case req.URL.Path == pluginAttachmentPath:
					_, _ = io.WriteString(w, strings.Replace(pluginAttachmentUnitListBody, "gatewayInfo", "omittedGateway", 1))
				default:
					_, _ = fmt.Fprintf(w, `{"code":"Ok","data":%s}`, tc.detail)
				}
			})
			r, schema, typ := newPluginAttachmentCreateUnitResource(t, client)
			resp := pluginAttachmentCreateUnitRun(t, r, schema, typ)
			if tc.adopt {
				var id types.String
				if resp.Diagnostics.HasError() || resp.State.GetAttribute(context.Background(), path.Root("id"), &id).HasError() || id.ValueString() != "pa-unit" {
					t.Fatalf("expected a verified list candidate, got %v", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() || !strings.Contains(pluginAttachmentCreateUnitDetail(resp), "Could not confirm candidate") || !resp.State.Raw.IsNull() || strings.Contains(pluginAttachmentCreateUnitWarnings(resp), "adopted attachment") {
				t.Fatalf("unconfirmed attachment adopted: %v", resp.Diagnostics)
			}
		})
	}
}

func TestUnitAliCloudApigPluginAttachmentMultipleTargets(t *testing.T) {
	if pluginAttachmentSameIds([]string{"api-a", "api-b"}, []string{"api-a", "api-a"}) {
		t.Fatal("a duplicate target masked a different attachment")
	}
	plan := pluginAttachmentResourceModel{
		PluginId:           types.StringValue("pl-unit"),
		GatewayId:          types.StringValue("gw-unit"),
		EnvironmentId:      types.StringValue("env-unit"),
		AttachResourceType: types.StringValue("HttpApi"),
	}
	object := pluginAttachmentPaginationItem("pa-unit", "api-a")
	object["resourceInfos"] = append(object["resourceInfos"].([]interface{}), map[string]interface{}{"resourceId": "api-b", "resourceType": "GatewayRoute"})
	if pluginAttachmentScopeMatches(object, plan, true) {
		t.Fatal("accepted conflicting target types")
	}
}
