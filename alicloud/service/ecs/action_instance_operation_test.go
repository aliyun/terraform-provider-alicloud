package ecs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccAliCloudECSInstanceOperation_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccAliCloudECSInstanceOperationConfig(),
				ExpectError: regexp.MustCompile(`InvalidInstanceId\.NotFound`),
			},
		},
	})
}

func testAccAliCloudECSInstanceOperationConfig() string {
	return `
resource "terraform_data" "trigger" {
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_ecs_instance_operation.start]
    }
  }
}

action "alicloud_ecs_instance_operation" "start" {
  config {
    instance_id = "i-tfacc-not-exists"
    operation   = "start"
  }
}
`
}

func newInstanceOperationUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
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
	unitClient, err := client.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("ecs", endpoint)
	return unitClient
}

func newInstanceOperationUnitAction(t *testing.T, unitClient *client.AliyunClient) (action.Action, actionschema.Schema, tftypes.Object) {
	t.Helper()
	unitAction := ecs.NewInstanceOperationAction()
	configurable, ok := unitAction.(action.ActionWithConfigure)
	if !ok {
		t.Fatalf("instance operation action does not accept provider meta")
	}
	var configureResp action.ConfigureResponse
	configurable.Configure(context.Background(), action.ConfigureRequest{ProviderData: unitClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring action: %v", configureResp.Diagnostics)
	}
	var schemaResp action.SchemaResponse
	unitAction.Schema(context.Background(), action.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return unitAction, schemaResp.Schema, objType
}

func instanceOperationUnitConfig(t *testing.T, objType tftypes.Object, values map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	all := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		all[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range values {
		if _, ok := all[name]; !ok {
			t.Fatalf("unknown config attribute %q", name)
		}
		all[name] = value
	}
	return tftypes.NewValue(objType, all)
}

func invokeInstanceOperation(t *testing.T, unitAction action.Action, schema actionschema.Schema, objType tftypes.Object, raw tftypes.Value) (*action.InvokeResponse, []string) {
	t.Helper()
	return invokeInstanceOperationContext(t, context.Background(), unitAction, schema, objType, raw)
}

func invokeInstanceOperationContext(t *testing.T, ctx context.Context, unitAction action.Action, schema actionschema.Schema, objType tftypes.Object, raw tftypes.Value) (*action.InvokeResponse, []string) {
	t.Helper()
	var progress []string
	resp := &action.InvokeResponse{
		SendProgress: func(event action.InvokeProgressEvent) {
			progress = append(progress, event.Message)
		},
	}
	unitAction.Invoke(ctx, action.InvokeRequest{
		Config: tfsdk.Config{Schema: schema, Raw: raw},
	}, resp)
	return resp, progress
}

func instanceOperationWriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

type instanceOperationCapturedRequest struct {
	action string
	form   url.Values
	body   url.Values
	query  url.Values
}

// newInstanceOperationRecorder dispatches each request to a responder keyed by
// the ECS API action name and records every request for later assertions. A
// missing responder defaults to a bare success payload.
func newInstanceOperationRecorder(responders map[string]func(body url.Values) (int, map[string]interface{})) (http.HandlerFunc, func() []instanceOperationCapturedRequest) {
	var mu sync.Mutex
	var requests []instanceOperationCapturedRequest
	handler := func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		name := r.Form.Get("Action")
		mu.Lock()
		requests = append(requests, instanceOperationCapturedRequest{action: name, form: r.Form, body: r.PostForm, query: r.URL.Query()})
		mu.Unlock()
		respond, ok := responders[name]
		if !ok {
			instanceOperationWriteJSON(w, http.StatusOK, map[string]interface{}{"RequestId": "req-" + name})
			return
		}
		status, payload := respond(r.PostForm)
		instanceOperationWriteJSON(w, status, payload)
	}
	snapshot := func() []instanceOperationCapturedRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]instanceOperationCapturedRequest(nil), requests...)
	}
	return handler, snapshot
}

func instanceOperationRequests(requests []instanceOperationCapturedRequest, name string) []instanceOperationCapturedRequest {
	var out []instanceOperationCapturedRequest
	for _, request := range requests {
		if request.action == name {
			out = append(out, request)
		}
	}
	return out
}

func TestUnitAliCloudEcsInstanceOperationSchema(t *testing.T) {
	unitAction := ecs.NewInstanceOperationAction()
	var metaResp action.MetadataResponse
	unitAction.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "alicloud_ecs_instance_operation" {
		t.Fatalf("action type name = %q, want alicloud_ecs_instance_operation", metaResp.TypeName)
	}

	var schemaResp action.SchemaResponse
	unitAction.Schema(context.Background(), action.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}

	for name, required := range map[string]bool{
		"instance_id":  true,
		"operation":    true,
		"region_id":    false,
		"stopped_mode": false,
	} {
		attr, ok := schemaResp.Schema.Attributes[name].(actionschema.StringAttribute)
		if !ok {
			t.Fatalf("attribute %q is not a StringAttribute", name)
		}
		if attr.Required != required || attr.Optional == required {
			t.Fatalf("attribute %q required=%t optional=%t, want required=%t", name, attr.Required, attr.Optional, required)
		}
	}
	for _, name := range []string{"force_stop", "confirm_stop", "init_local_disk", "dry_run"} {
		attr, ok := schemaResp.Schema.Attributes[name].(actionschema.BoolAttribute)
		if !ok {
			t.Fatalf("attribute %q is not a BoolAttribute", name)
		}
		if !attr.Optional || attr.Required {
			t.Fatalf("attribute %q must be optional, got required=%t optional=%t", name, attr.Required, attr.Optional)
		}
	}
	operation, ok := schemaResp.Schema.Attributes["operation"].(actionschema.StringAttribute)
	if !ok || len(operation.Validators) == 0 {
		t.Fatal("the operation attribute must declare a value validator")
	}

	unconfigured := ecs.NewInstanceOperationAction()
	_, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("schema inspection must not issue a request")
	}))
	resp, _ := invokeInstanceOperation(t, unconfigured, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, "i-unit"),
			"operation":   tftypes.NewValue(tftypes.String, "start"),
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("an action without provider meta must report an error diagnostic")
	}
}

func TestUnitAliCloudEcsInstanceOperationStart(t *testing.T) {
	handler, snapshot := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){
		"StartInstance": func(body url.Values) (int, map[string]interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-start"}
		},
		"DescribeInstanceAttribute": func(body url.Values) (int, map[string]interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-desc", "InstanceId": "i-start", "Status": "Running"}
		},
	})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, progress := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id":     tftypes.NewValue(tftypes.String, "i-start"),
			"operation":       tftypes.NewValue(tftypes.String, "start"),
			"init_local_disk": tftypes.NewValue(tftypes.Bool, true),
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics)
	}

	requests := snapshot()
	starts := instanceOperationRequests(requests, "StartInstance")
	if len(starts) != 1 {
		t.Fatalf("StartInstance calls = %d, want 1", len(starts))
	}
	if starts[0].form.Get("Version") != "2014-05-26" {
		t.Fatalf("Version = %q, want 2014-05-26", starts[0].form.Get("Version"))
	}
	if got := starts[0].body.Get("InstanceId"); got != "i-start" {
		t.Fatalf("body InstanceId = %q, want i-start", got)
	}
	if got := starts[0].body.Get("RegionId"); got != "cn-hangzhou" {
		t.Fatalf("body RegionId = %q, want the provider region cn-hangzhou", got)
	}
	if got := starts[0].body.Get("InitLocalDisk"); got != "true" {
		t.Fatalf("body InitLocalDisk = %q, want true", got)
	}
	if describes := instanceOperationRequests(requests, "DescribeInstanceAttribute"); len(describes) != 1 {
		t.Fatalf("DescribeInstanceAttribute calls = %d, want 1 (Running on the first poll)", len(describes))
	}
	last := progress[len(progress)-1]
	if !strings.Contains(last, "Running") {
		t.Fatalf("final progress = %q, want it to report the Running status", last)
	}
}

func TestUnitAliCloudEcsInstanceOperationStop(t *testing.T) {
	handler, snapshot := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){
		"StopInstance": func(body url.Values) (int, map[string]interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-stop"}
		},
		"DescribeInstanceAttribute": func(body url.Values) (int, map[string]interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-desc", "InstanceId": "i-stop", "Status": "Stopped"}
		},
	})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, progress := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id":  tftypes.NewValue(tftypes.String, "i-stop"),
			"operation":    tftypes.NewValue(tftypes.String, "stop"),
			"force_stop":   tftypes.NewValue(tftypes.Bool, true),
			"stopped_mode": tftypes.NewValue(tftypes.String, "StopCharging"),
			"confirm_stop": tftypes.NewValue(tftypes.Bool, true),
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics)
	}

	requests := snapshot()
	stops := instanceOperationRequests(requests, "StopInstance")
	if len(stops) != 1 {
		t.Fatalf("StopInstance calls = %d, want 1", len(stops))
	}
	if got := stops[0].body.Get("ForceStop"); got != "true" {
		t.Fatalf("body ForceStop = %q, want true", got)
	}
	if got := stops[0].body.Get("StoppedMode"); got != "StopCharging" {
		t.Fatalf("body StoppedMode = %q, want StopCharging", got)
	}
	if got := stops[0].body.Get("ConfirmStop"); got != "true" {
		t.Fatalf("body ConfirmStop = %q, want true", got)
	}
	if describes := instanceOperationRequests(requests, "DescribeInstanceAttribute"); len(describes) != 1 {
		t.Fatalf("DescribeInstanceAttribute calls = %d, want 1", len(describes))
	}
	if last := progress[len(progress)-1]; !strings.Contains(last, "Stopped") {
		t.Fatalf("final progress = %q, want it to report the Stopped status", last)
	}
}

// A reboot cycles Running -> Stopping -> Starting -> Running. The action waits
// for the instance to leave Running first, then to come back Running, so the
// poll must not stop at the pre-reboot Running status.
func TestUnitAliCloudEcsInstanceOperationRebootWaitsForCycle(t *testing.T) {
	var describeCount atomic.Int32
	handler, snapshot := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){
		"RebootInstance": func(body url.Values) (int, map[string]interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-reboot"}
		},
		"DescribeInstanceAttribute": func(body url.Values) (int, map[string]interface{}) {
			if describeCount.Add(1) == 1 {
				return http.StatusOK, map[string]interface{}{"RequestId": "req-desc-1", "InstanceId": "i-reboot", "Status": "Stopping"}
			}
			return http.StatusOK, map[string]interface{}{"RequestId": "req-desc-2", "InstanceId": "i-reboot", "Status": "Running"}
		},
	})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, progress := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, "i-reboot"),
			"operation":   tftypes.NewValue(tftypes.String, "reboot"),
			"force_stop":  tftypes.NewValue(tftypes.Bool, true),
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics)
	}

	requests := snapshot()
	reboots := instanceOperationRequests(requests, "RebootInstance")
	if len(reboots) != 1 {
		t.Fatalf("RebootInstance calls = %d, want 1", len(reboots))
	}
	if got := reboots[0].body.Get("ForceStop"); got != "true" {
		t.Fatalf("body ForceStop = %q, want true", got)
	}
	if describes := instanceOperationRequests(requests, "DescribeInstanceAttribute"); len(describes) != 2 {
		t.Fatalf("DescribeInstanceAttribute calls = %d, want 2 (leave Running, then reach Running)", len(describes))
	}
	if last := progress[len(progress)-1]; !strings.Contains(last, "Running") {
		t.Fatalf("final progress = %q, want it to report the Running status", last)
	}
}

func TestUnitAliCloudEcsInstanceOperationDryRunSkipsWait(t *testing.T) {
	handler, snapshot := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){
		"StopInstance": func(body url.Values) (int, map[string]interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-dry"}
		},
		"DescribeInstanceAttribute": func(body url.Values) (int, map[string]interface{}) {
			t.Errorf("a dry run must not query the instance status")
			return http.StatusOK, map[string]interface{}{"Status": "Running"}
		},
	})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, progress := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, "i-dry"),
			"operation":   tftypes.NewValue(tftypes.String, "stop"),
			"dry_run":     tftypes.NewValue(tftypes.Bool, true),
		}))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics)
	}
	requests := snapshot()
	stops := instanceOperationRequests(requests, "StopInstance")
	if len(stops) != 1 || stops[0].body.Get("DryRun") != "true" {
		t.Fatalf("StopInstance dry run wire = %+v, want one call with DryRun=true", stops)
	}
	if describes := instanceOperationRequests(requests, "DescribeInstanceAttribute"); len(describes) != 0 {
		t.Fatalf("DescribeInstanceAttribute calls = %d, want 0 for a dry run", len(describes))
	}
	if last := progress[len(progress)-1]; !strings.Contains(strings.ToLower(last), "dry run") {
		t.Fatalf("final progress = %q, want it to report a dry run", last)
	}
}

func TestUnitAliCloudEcsInstanceOperationRejectsInapplicableArgs(t *testing.T) {
	handler, snapshot := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	// stopped_mode/confirm_stop apply to stop only, not to start.
	resp, _ := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id":  tftypes.NewValue(tftypes.String, "i-args"),
			"operation":    tftypes.NewValue(tftypes.String, "start"),
			"stopped_mode": tftypes.NewValue(tftypes.String, "StopCharging"),
			"confirm_stop": tftypes.NewValue(tftypes.Bool, true),
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("an argument that does not apply to the operation must be rejected")
	}
	if resp.Diagnostics[0].Summary() != "Invalid Operation Arguments" {
		t.Fatalf("summary = %q, want Invalid Operation Arguments", resp.Diagnostics[0].Summary())
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "stopped_mode") || !strings.Contains(detail, "start") {
		t.Fatalf("detail = %q, want it to name the offending argument and the operation", detail)
	}
	if requests := snapshot(); len(requests) != 0 {
		t.Fatalf("requests sent = %d, want 0 when arguments are invalid", len(requests))
	}
}

func TestUnitAliCloudEcsInstanceOperationRejectsUnknownOperation(t *testing.T) {
	handler, snapshot := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, _ := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, "i-op"),
			"operation":   tftypes.NewValue(tftypes.String, "pause"),
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("an unknown operation must be rejected")
	}
	if resp.Diagnostics[0].Summary() != "Invalid Operation" {
		t.Fatalf("summary = %q, want Invalid Operation", resp.Diagnostics[0].Summary())
	}
	if requests := snapshot(); len(requests) != 0 {
		t.Fatalf("requests sent = %d, want 0 for an unknown operation", len(requests))
	}
}

func TestUnitAliCloudEcsInstanceOperationRegionMismatch(t *testing.T) {
	handler, snapshot := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, progress := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"region_id":   tftypes.NewValue(tftypes.String, "cn-beijing"),
			"instance_id": tftypes.NewValue(tftypes.String, "i-region"),
			"operation":   tftypes.NewValue(tftypes.String, "start"),
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("an action region_id that differs from the provider region must be rejected")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "cn-beijing") || !strings.Contains(detail, "cn-hangzhou") {
		t.Fatalf("region mismatch detail = %q, want both the region_id and the provider region", detail)
	}
	if requests := snapshot(); len(requests) != 0 {
		t.Fatalf("requests sent = %d, want 0 without sending a request", len(requests))
	}
	if len(progress) != 0 {
		t.Fatalf("progress events after a region mismatch = %v, want none", progress)
	}
}

func TestUnitAliCloudEcsInstanceOperationAPIError(t *testing.T) {
	var describeCalled atomic.Int32
	handler, snapshot := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){
		"StartInstance": func(body url.Values) (int, map[string]interface{}) {
			return http.StatusNotFound, map[string]interface{}{
				"RequestId": "req-start-err",
				"Code":      "InvalidInstanceId.NotFound",
				"Message":   "The specified InstanceId does not exist.",
			}
		},
		"DescribeInstanceAttribute": func(body url.Values) (int, map[string]interface{}) {
			describeCalled.Add(1)
			return http.StatusOK, map[string]interface{}{"Status": "Running"}
		},
	})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, _ := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, "i-missing"),
			"operation":   tftypes.NewValue(tftypes.String, "start"),
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("a failed StartInstance call must surface an error diagnostic")
	}
	if !strings.Contains(resp.Diagnostics[0].Summary(), "StartInstance") {
		t.Fatalf("error summary = %q, want the API action name", resp.Diagnostics[0].Summary())
	}
	if !strings.Contains(resp.Diagnostics[0].Detail(), "InvalidInstanceId.NotFound") {
		t.Fatalf("error detail = %q, want the API error code", resp.Diagnostics[0].Detail())
	}
	if got := describeCalled.Load(); got != 0 {
		t.Fatalf("DescribeInstanceAttribute calls = %d, want 0 after a failed operation", got)
	}
	if starts := instanceOperationRequests(snapshot(), "StartInstance"); len(starts) != 1 {
		t.Fatalf("StartInstance calls = %d, want 1 without retry for the terminal NotFound error", len(starts))
	}
}

// When the instance never reaches the target status, the wait loop must give up
// once the context is done instead of polling forever.
func TestUnitAliCloudEcsInstanceOperationStatusWaitCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	handler, _ := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){
		"StartInstance": func(body url.Values) (int, map[string]interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-start"}
		},
		"DescribeInstanceAttribute": func(body url.Values) (int, map[string]interface{}) {
			cancel()
			return http.StatusOK, map[string]interface{}{"RequestId": "req-desc", "InstanceId": "i-wait", "Status": "Starting"}
		},
	})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, _ := invokeInstanceOperationContext(t, ctx, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, "i-wait"),
			"operation":   tftypes.NewValue(tftypes.String, "start"),
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("a wait that cannot reach the target status must surface an error diagnostic")
	}
	if !strings.Contains(resp.Diagnostics[0].Summary(), "waiting for instance status") {
		t.Fatalf("error summary = %q, want it to describe the status wait", resp.Diagnostics[0].Summary())
	}
}

func TestUnitAliCloudEcsInstanceOperationRetryPolicy(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	var attempts atomic.Int32
	handler, _ := newInstanceOperationRecorder(map[string]func(body url.Values) (int, map[string]interface{}){
		"StartInstance": func(body url.Values) (int, map[string]interface{}) {
			attempts.Add(1)
			return http.StatusInternalServerError, map[string]interface{}{
				"RequestId": "req-5xx",
				"Code":      "InternalError",
				"Message":   "internal error",
			}
		},
	})
	unitAction, schema, objType := newInstanceOperationUnitAction(t, newInstanceOperationUnitClient(t, handler))

	resp, _ := invokeInstanceOperation(t, unitAction, schema, objType,
		instanceOperationUnitConfig(t, objType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, "i-5xx"),
			"operation":   tftypes.NewValue(tftypes.String, "start"),
		}))
	if !resp.Diagnostics.HasError() {
		t.Fatal("a generic 5xx response must fail the action once the retry budget is exhausted")
	}
	if got := attempts.Load(); got != 2 {
		t.Fatalf("attempts = %d, want 2 (one bounded generic 5xx retry)", got)
	}
}
