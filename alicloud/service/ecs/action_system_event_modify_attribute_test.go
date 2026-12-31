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

func TestAccAliCloudECSSystemEventModifyAttribute_basic(t *testing.T) {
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
				Config:      testAccAliCloudECSSystemEventModifyAttributeConfig(),
				ExpectError: regexp.MustCompile(`InvalidResource\.NotFound`),
			},
		},
	})
}

func testAccAliCloudECSSystemEventModifyAttributeConfig() string {
	return `
resource "terraform_data" "trigger" {
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_ecs_system_event_modify_attribute.reschedule]
    }
  }
}

action "alicloud_ecs_system_event_modify_attribute" "reschedule" {
  config {
    event_id    = "e-tfacc-not-exists"
    instance_id = "i-tfacc-not-exists"
    not_before  = "2030-01-01T00:00:00Z"
  }
}
`
}

func newSystemEventModifyAttributeUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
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

func newSystemEventModifyAttributeUnitAction(t *testing.T, unitClient *client.AliyunClient) (action.Action, actionschema.Schema, tftypes.Object) {
	t.Helper()
	unitAction := ecs.NewSystemEventModifyAttributeAction()
	configurable, ok := unitAction.(action.ActionWithConfigure)
	if !ok {
		t.Fatalf("system event modify attribute action does not accept provider meta")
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

func systemEventModifyAttributeUnitConfig(t *testing.T, objType tftypes.Object, regionId, eventId, instanceId, notBefore string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	if regionId != "" {
		values["region_id"] = tftypes.NewValue(tftypes.String, regionId)
	}
	values["event_id"] = tftypes.NewValue(tftypes.String, eventId)
	values["instance_id"] = tftypes.NewValue(tftypes.String, instanceId)
	values["not_before"] = tftypes.NewValue(tftypes.String, notBefore)
	return tftypes.NewValue(objType, values)
}

func invokeSystemEventModifyAttribute(t *testing.T, unitAction action.Action, schema actionschema.Schema, objType tftypes.Object, raw tftypes.Value) (*action.InvokeResponse, []string) {
	t.Helper()
	return invokeSystemEventModifyAttributeContext(t, context.Background(), unitAction, schema, objType, raw)
}

func invokeSystemEventModifyAttributeContext(t *testing.T, ctx context.Context, unitAction action.Action, schema actionschema.Schema, objType tftypes.Object, raw tftypes.Value) (*action.InvokeResponse, []string) {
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

func systemEventModifyAttributeUnitWriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func TestUnitAliCloudEcsSystemEventModifyAttributeSchema(t *testing.T) {
	unitAction := ecs.NewSystemEventModifyAttributeAction()
	var metaResp action.MetadataResponse
	unitAction.Metadata(context.Background(), action.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "alicloud_ecs_system_event_modify_attribute" {
		t.Fatalf("action type name = %q, want alicloud_ecs_system_event_modify_attribute", metaResp.TypeName)
	}

	var schemaResp action.SchemaResponse
	unitAction.Schema(context.Background(), action.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	for name, required := range map[string]bool{
		"event_id":    true,
		"instance_id": true,
		"not_before":  true,
		"region_id":   false,
	} {
		attr, ok := schemaResp.Schema.Attributes[name]
		if !ok {
			t.Fatalf("schema is missing attribute %q", name)
		}
		attrType, ok := attr.(actionschema.StringAttribute)
		if !ok {
			t.Fatalf("attribute %q is %T, want actionschema.StringAttribute", name, attr)
		}
		if attrType.Required != required || attrType.Optional == required {
			t.Fatalf("attribute %q required=%t optional=%t, want required=%t", name, attrType.Required, attrType.Optional, required)
		}
	}

	unconfigured := ecs.NewSystemEventModifyAttributeAction()
	_, _, objType := newSystemEventModifyAttributeUnitAction(t, newSystemEventModifyAttributeUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("schema inspection must not issue a request")
	}))
	resp, _ := invokeSystemEventModifyAttribute(t, unconfigured, schemaResp.Schema, objType,
		systemEventModifyAttributeUnitConfig(t, objType, "", "e-unit", "i-unit", "2030-01-01T00:00:00Z"))
	if !resp.Diagnostics.HasError() {
		t.Fatal("an action without provider meta must report an error diagnostic")
	}
}

type systemEventModifyAttributeCapturedRequest struct {
	form  url.Values
	body  url.Values
	query url.Values
}

func TestUnitAliCloudEcsSystemEventModifyAttributeInvokeWire(t *testing.T) {
	var requests []systemEventModifyAttributeCapturedRequest
	unitClient := newSystemEventModifyAttributeUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests = append(requests, systemEventModifyAttributeCapturedRequest{form: r.Form, body: r.PostForm, query: r.URL.Query()})
		systemEventModifyAttributeUnitWriteJSON(w, http.StatusOK, map[string]interface{}{
			"RequestId": "req-modify-1",
		})
	})
	unitAction, schema, objType := newSystemEventModifyAttributeUnitAction(t, unitClient)

	resp, progress := invokeSystemEventModifyAttribute(t, unitAction, schema, objType,
		systemEventModifyAttributeUnitConfig(t, objType, "", "e-unit-1", "i-unit-1", "2030-01-01T00:00:00Z"))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke failed: %v", resp.Diagnostics)
	}
	if len(requests) != 1 {
		t.Fatalf("ModifySystemEventAttribute calls = %d, want 1", len(requests))
	}
	captured := requests[0]
	if captured.form.Get("Action") != "ModifySystemEventAttribute" {
		t.Fatalf("Action = %q, want ModifySystemEventAttribute", captured.form.Get("Action"))
	}
	if captured.form.Get("Version") != "2014-05-26" {
		t.Fatalf("Version = %q, want 2014-05-26", captured.form.Get("Version"))
	}
	if captured.body.Get("RegionId") != "cn-hangzhou" {
		t.Fatalf("body RegionId = %q, want the provider region cn-hangzhou", captured.body.Get("RegionId"))
	}
	if captured.body.Get("EventId") != "e-unit-1" || captured.body.Get("InstanceId") != "i-unit-1" || captured.body.Get("NotBefore") != "2030-01-01T00:00:00Z" {
		t.Fatalf("body parameters = EventId %q InstanceId %q NotBefore %q", captured.body.Get("EventId"), captured.body.Get("InstanceId"), captured.body.Get("NotBefore"))
	}
	for _, name := range []string{"RegionId", "EventId", "InstanceId", "NotBefore"} {
		if captured.query.Get(name) != "" {
			t.Fatalf("parameter %s must be sent in the body slot, found query value %q", name, captured.query.Get(name))
		}
	}
	if len(progress) != 2 || !strings.Contains(progress[1], "req-modify-1") {
		t.Fatalf("progress events = %v, want a final event with RequestId req-modify-1", progress)
	}

	resp, _ = invokeSystemEventModifyAttribute(t, unitAction, schema, objType,
		systemEventModifyAttributeUnitConfig(t, objType, "cn-hangzhou", "e-unit-2", "i-unit-2", "2031-02-03T04:05:06Z"))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Invoke with region_id equal to the provider region failed: %v", resp.Diagnostics)
	}
	if len(requests) != 2 {
		t.Fatalf("ModifySystemEventAttribute calls after matching region_id = %d, want 2", len(requests))
	}
	matching := requests[1].body
	if matching.Get("RegionId") != "cn-hangzhou" || matching.Get("EventId") != "e-unit-2" || matching.Get("InstanceId") != "i-unit-2" || matching.Get("NotBefore") != "2031-02-03T04:05:06Z" {
		t.Fatalf("matching region body parameters = RegionId %q EventId %q InstanceId %q NotBefore %q", matching.Get("RegionId"), matching.Get("EventId"), matching.Get("InstanceId"), matching.Get("NotBefore"))
	}

	resp, progress = invokeSystemEventModifyAttribute(t, unitAction, schema, objType,
		systemEventModifyAttributeUnitConfig(t, objType, "cn-beijing", "e-unit-3", "i-unit-3", "2032-03-04T05:06:07Z"))
	if !resp.Diagnostics.HasError() {
		t.Fatal("an action region_id that differs from the provider region must be rejected")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "cn-beijing") || !strings.Contains(detail, "cn-hangzhou") {
		t.Fatalf("region mismatch detail = %q, want both the region_id and the provider region", detail)
	}
	if len(requests) != 2 {
		t.Fatalf("ModifySystemEventAttribute calls after a region mismatch = %d, want 2 without sending a request", len(requests))
	}
	if len(progress) != 0 {
		t.Fatalf("progress events after a region mismatch = %v, want none", progress)
	}
}

func TestUnitAliCloudEcsSystemEventModifyAttributeAPIError(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		code    string
		message string
	}{
		{name: "not found", status: http.StatusNotFound, code: "InvalidResource.NotFound", message: "The specified resource not exists."},
		{name: "invalid parameter", status: http.StatusBadRequest, code: "InvalidParameter", message: "The specified parameter is invalid."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			unitClient := newSystemEventModifyAttributeUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				systemEventModifyAttributeUnitWriteJSON(w, tc.status, map[string]interface{}{
					"RequestId": "req-modify-err",
					"Code":      tc.code,
					"Message":   tc.message,
				})
			})
			unitAction, schema, objType := newSystemEventModifyAttributeUnitAction(t, unitClient)

			resp, _ := invokeSystemEventModifyAttribute(t, unitAction, schema, objType,
				systemEventModifyAttributeUnitConfig(t, objType, "", "e-unit-missing", "i-unit-missing", "2030-01-01T00:00:00Z"))
			if !resp.Diagnostics.HasError() {
				t.Fatal("a failed ModifySystemEventAttribute call must surface an error diagnostic")
			}
			if !strings.Contains(resp.Diagnostics[0].Summary(), "ModifySystemEventAttribute") {
				t.Fatalf("error summary = %q, want the API action name", resp.Diagnostics[0].Summary())
			}
			if !strings.Contains(resp.Diagnostics[0].Detail(), tc.code) {
				t.Fatalf("error detail = %q, want the API error code %s", resp.Diagnostics[0].Detail(), tc.code)
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("ModifySystemEventAttribute calls = %d, want 1 without retry for the terminal error %s", got, tc.code)
			}
		})
	}
}

func TestUnitAliCloudEcsSystemEventModifyAttributeRetryPolicy(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	t.Run("bounds generic 5xx retries", func(t *testing.T) {
		var attempts atomic.Int32
		unitClient := newSystemEventModifyAttributeUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			systemEventModifyAttributeUnitWriteJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"RequestId": "req-5xx",
				"Code":      "InternalError",
				"Message":   "internal error",
			})
		})
		unitAction, schema, objType := newSystemEventModifyAttributeUnitAction(t, unitClient)

		resp, _ := invokeSystemEventModifyAttribute(t, unitAction, schema, objType,
			systemEventModifyAttributeUnitConfig(t, objType, "", "e-unit-5xx", "i-unit-5xx", "2030-01-01T00:00:00Z"))
		if !resp.Diagnostics.HasError() {
			t.Fatal("a generic 5xx response must fail the action once the retry budget is exhausted")
		}
		if got := attempts.Load(); got != 2 {
			t.Fatalf("attempts = %d, want 2 (one bounded generic 5xx retry)", got)
		}
	})

	t.Run("retries transient transport failure", func(t *testing.T) {
		var attempts atomic.Int32
		unitClient := newSystemEventModifyAttributeUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			if attempts.Add(1) == 1 {
				hijacker, ok := w.(http.Hijacker)
				if !ok {
					t.Errorf("test server does not support hijacking")
					return
				}
				conn, _, err := hijacker.Hijack()
				if err != nil {
					t.Errorf("hijacking response: %s", err)
					return
				}
				_ = conn.Close()
				return
			}
			systemEventModifyAttributeUnitWriteJSON(w, http.StatusOK, map[string]interface{}{"RequestId": "req-transient-2"})
		})
		unitAction, schema, objType := newSystemEventModifyAttributeUnitAction(t, unitClient)

		resp, progress := invokeSystemEventModifyAttribute(t, unitAction, schema, objType,
			systemEventModifyAttributeUnitConfig(t, objType, "", "e-unit-transient", "i-unit-transient", "2030-01-01T00:00:00Z"))
		if resp.Diagnostics.HasError() {
			t.Fatalf("transient retry must allow the action to succeed: %v", resp.Diagnostics)
		}
		if got := attempts.Load(); got != 2 {
			t.Fatalf("attempts = %d, want 2 after one transient transport failure", got)
		}
		if len(progress) != 2 || !strings.Contains(progress[1], "req-transient-2") {
			t.Fatalf("progress events = %v, want a final event with RequestId req-transient-2", progress)
		}
	})

	t.Run("stops retrying after context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var attempts atomic.Int32
		unitClient := newSystemEventModifyAttributeUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			cancel()
			systemEventModifyAttributeUnitWriteJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"RequestId": "req-cancel",
				"Code":      "InternalError",
				"Message":   "internal error",
			})
		})
		unitAction, schema, objType := newSystemEventModifyAttributeUnitAction(t, unitClient)

		resp, _ := invokeSystemEventModifyAttributeContext(t, ctx, unitAction, schema, objType,
			systemEventModifyAttributeUnitConfig(t, objType, "", "e-unit-cancel", "i-unit-cancel", "2030-01-01T00:00:00Z"))
		if !resp.Diagnostics.HasError() {
			t.Fatal("a cancelled invocation must surface an error diagnostic")
		}
		if got := attempts.Load(); got != 1 {
			t.Fatalf("attempts = %d, want 1 because cancellation stops the retry loop", got)
		}
	})
}
