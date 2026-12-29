package sls_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	slssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/hashicorp/go-cty/cty"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

func TestUnitAliCloudLogStoreRequests(t *testing.T) {
	r := slsSDKResource(t, "alicloud_log_store")
	for _, tc := range []struct {
		name          string
		value         cty.Value
		resourceGroup string
	}{
		{name: "omitted", value: cty.NullVal(cty.Bool)},
		{name: "false", value: cty.False},
		{name: "true_with_resource_group", value: cty.True, resourceGroup: "rg-test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var creates, updates []map[string]interface{}
			ttl := 30
			enabled := false
			var resourceGroup string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch req.Method + " " + req.URL.Path {
				case "POST /logstores":
					var body map[string]interface{}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						t.Error(err)
						http.Error(w, "invalid JSON", http.StatusBadRequest)
						return
					}
					creates = append(creates, body)
					enabled, _ = body["enableModify"].(bool)
					resourceGroup, _ = body["resourceGroupId"].(string)
					fmt.Fprint(w, `{}`)
				case "PUT /logstores/test-store":
					var body map[string]interface{}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						t.Error(err)
						http.Error(w, "invalid JSON", http.StatusBadRequest)
						return
					}
					if body["logstoreName"] != "test-store" {
						t.Errorf("UpdateLogStore body has incorrect logstoreName: %v", body["logstoreName"])
						http.Error(w, "incorrect logstoreName", http.StatusBadRequest)
						return
					}
					updates = append(updates, body)
					ttl = int(body["ttl"].(float64))
					fmt.Fprint(w, `{}`)
				case "GET /logstores/test-store":
					fmt.Fprintf(w, `{"logstoreName":"test-store","ttl":%d,"shardCount":1,"enableModify":%t,"resourceGroupId":%q}`, ttl, enabled, resourceGroup)
				case "GET /logstores/test-store/meteringmode":
					fmt.Fprint(w, `{"meteringMode":"ChargeByFunction"}`)
				case "GET /logstores/test-store/shards":
					fmt.Fprint(w, `[]`)
				default:
					t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
					http.NotFound(w, req)
				}
			}))
			defer server.Close()
			client := newSLSMockClient(t, server.URL)
			attrs := map[string]interface{}{"project_name": "test-project", "logstore_name": "test-store", "shard_count": 1, "retention_period": 30}
			if !tc.value.IsNull() {
				attrs["enable_modify"] = tc.value.True()
			}
			if tc.resourceGroup != "" {
				attrs["resource_group_id"] = tc.resourceGroup
			}
			ctx := context.Background()
			config := sdkterraform.NewResourceConfigRaw(attrs)
			diff, err := r.Diff(ctx, nil, config, client)
			require.NoError(t, err)
			require.NotNil(t, diff)
			diff.RawConfig = cty.ObjectVal(map[string]cty.Value{"enable_modify": tc.value})
			state, diags := r.Apply(ctx, nil, diff, client)
			require.False(t, diags.HasError(), "%v", diags)
			require.Equal(t, "test-project:test-store", state.ID)
			require.Equal(t, fmt.Sprint(!tc.value.IsNull() && tc.value.True()), state.Attributes["enable_modify"])
			refreshed, diags := r.RefreshWithoutUpgrade(ctx, state, client)
			require.False(t, diags.HasError(), "%v", diags)
			require.Equal(t, state.ID, refreshed.ID)
			require.Equal(t, tc.resourceGroup, refreshed.Attributes["resource_group_id"])

			attrs["retention_period"] = 31
			diff, err = r.Diff(ctx, refreshed, sdkterraform.NewResourceConfigRaw(attrs), client)
			require.NoError(t, err)
			require.NotNil(t, diff)
			require.False(t, diff.RequiresNew())
			updated, diags := r.Apply(ctx, refreshed, diff, client)
			require.False(t, diags.HasError(), "%v", diags)
			require.Equal(t, state.ID, updated.ID)
			require.Equal(t, "31", updated.Attributes["retention_period"])

			mu.Lock()
			defer mu.Unlock()
			require.Len(t, creates, 1)
			require.Len(t, updates, 1)
			require.NotContains(t, updates[0], "resourceGroupId")
			require.NotContains(t, updates[0], "enableModify")
			if tc.resourceGroup == "" {
				require.NotContains(t, creates[0], "resourceGroupId")
			} else {
				require.Equal(t, tc.resourceGroup, creates[0]["resourceGroupId"])
			}
			if tc.value.IsNull() {
				require.NotContains(t, creates[0], "enableModify")
			} else {
				require.Equal(t, tc.value.True(), creates[0]["enableModify"])
			}
		})
	}
}

func TestUnitAliCloudLogStoreProcessorDetach(t *testing.T) {
	r := slsSDKResource(t, "alicloud_log_store")
	var mu sync.Mutex
	processor := "externally-attached"
	var detachCount int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "POST /logstores":
			fmt.Fprint(w, `{}`)
		case "POST /logstores/test-store/processor":
			var body map[string]interface{}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body["processorName"] != "" {
				t.Errorf("expected an explicit empty processorName, got %v, error %v", body, err)
				http.Error(w, "invalid detach request", http.StatusBadRequest)
				return
			}
			processor = ""
			detachCount++
			fmt.Fprint(w, `{}`)
		case "GET /logstores/test-store":
			fmt.Fprintf(w, `{"logstoreName":"test-store","ttl":30,"shardCount":2,"processorId":%q}`, processor)
		case "GET /logstores/test-store/meteringmode":
			fmt.Fprint(w, `{"meteringMode":"ChargeByFunction"}`)
		case "GET /logstores/test-store/shards":
			fmt.Fprint(w, `[]`)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := newSLSMockClient(t, server.URL)
	attrs := map[string]interface{}{"project_name": "test-project", "logstore_name": "test-store", "retention_period": 30}
	ctx := context.Background()
	diff, err := r.Diff(ctx, nil, sdkterraform.NewResourceConfigRaw(attrs), client)
	require.NoError(t, err)
	state, diags := r.Apply(ctx, nil, diff, client)
	require.False(t, diags.HasError(), "%v", diags)
	attrs["ingest_processor"] = []interface{}{map[string]interface{}{"processor_id": ""}}
	diff, err = r.Diff(ctx, state, sdkterraform.NewResourceConfigRaw(attrs), client)
	require.NoError(t, err)
	require.NotNil(t, diff)
	require.False(t, diff.RequiresNew())
	processorBlock := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"processor_id": cty.StringVal("")})})
	diff.RawConfig = cty.ObjectVal(map[string]cty.Value{"ingest_processor": processorBlock})
	diff.RawPlan = diff.RawConfig
	diff.RawState = cty.ObjectVal(map[string]cty.Value{"ingest_processor": cty.ListValEmpty(processorBlock.Type().ElementType())})
	updated, diags := r.Apply(ctx, state, diff, client)
	require.False(t, diags.HasError(), "%v", diags)
	require.Equal(t, state.ID, updated.ID)
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 1, detachCount)
	require.Empty(t, processor)
}

func TestUnitSLSShardingPolicyFailsReplacementPlan(t *testing.T) {
	for _, tc := range []struct{ resource, name, ttl string }{
		{"alicloud_log_store", "logstore_name", "retention_period"},
		{"alicloud_sls_metric_store", "metric_store_name", "ttl"},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			r := slsSDKResource(t, tc.resource)
			state := r.Data(nil)
			state.SetId("test-project:old-store")
			initial := map[string]interface{}{
				"project_name": "test-project",
				tc.name:        "old-store",
				"shard_count":  8,
			}
			for key, value := range initial {
				require.NoError(t, state.Set(key, value))
			}
			policy := map[string]interface{}{"enabled": true, "shard_group_keys": []interface{}{"tenant"}, "shard_hash_keys": []interface{}{"host"}, "max_hash_count": 2, "shard_group_count": 2}
			attrs := map[string]interface{}{"project_name": "test-project", tc.name: "new-store", tc.ttl: 30, "shard_count": 8, "sharding_policy": []interface{}{policy}}
			diff, err := r.Diff(context.Background(), state.State(), sdkterraform.NewResourceConfigRaw(attrs), nil)
			require.NoError(t, err)
			require.True(t, diff.RequiresNew())
			policy["shard_group_count"] = 3
			_, err = r.Diff(context.Background(), state.State(), sdkterraform.NewResourceConfigRaw(attrs), nil)
			require.ErrorContains(t, err, "positive power of two")
			policy["shard_group_count"] = 8
			_, err = r.Diff(context.Background(), state.State(), sdkterraform.NewResourceConfigRaw(attrs), nil)
			require.ErrorContains(t, err, "must be less than shard_count")
		})
	}
}

func TestUnitAliCloudLogStoreResourceGroupMetricsPlan(t *testing.T) {
	const name = "alicloud_log_store"
	r := slsSDKResource(t, name)
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /logstores/test-store":
			fmt.Fprint(w, `{"logstoreName":"test-store","ttl":30,"shardCount":2,"resourceGroupId":"rg-default"}`)
		case "GET /logstores/test-store/meteringmode":
			fmt.Fprint(w, `{"meteringMode":"ChargeByFunction"}`)
		case "GET /logstores/test-store/shards":
			fmt.Fprint(w, `[]`)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{name: r}}
	provider.SetMeta(newSLSMockClient(t, server.URL))
	protocol := schema.NewGRPCProviderServer(provider)
	typ := r.CoreConfigSchema().ImpliedType()
	pack := func(v cty.Value) *tfprotov5.DynamicValue {
		data, err := msgpack.Marshal(v, typ)
		require.NoError(t, err)
		return &tfprotov5.DynamicValue{MsgPack: data}
	}
	errorDiags := func(ds []*tfprotov5.Diagnostic) []string {
		var messages []string
		for _, d := range ds {
			if d.Severity == tfprotov5.DiagnosticSeverityError {
				message := d.Summary
				if d.Detail != "" {
					message += ": " + d.Detail
				}
				messages = append(messages, message)
			}
		}
		return messages
	}
	imported, err := protocol.ImportResourceState(ctx, &tfprotov5.ImportResourceStateRequest{TypeName: name, ID: "test-project:test-store"})
	require.NoError(t, err)
	require.Empty(t, errorDiags(imported.Diagnostics))
	require.Len(t, imported.ImportedResources, 1)
	read, err := protocol.ReadResource(ctx, &tfprotov5.ReadResourceRequest{TypeName: name, CurrentState: imported.ImportedResources[0].State})
	require.NoError(t, err)
	require.Empty(t, errorDiags(read.Diagnostics))
	prior, err := msgpack.Unmarshal(read.NewState.MsgPack, typ)
	require.NoError(t, err)
	require.Equal(t, "rg-default", prior.GetAttr("resource_group_id").AsString())
	base, err := ctyjson.Unmarshal([]byte(`{"project_name":"test-project","logstore_name":"test-store","shard_count":2,"retention_period":30}`), typ)
	require.NoError(t, err)
	config := func(overrides map[string]cty.Value) cty.Value {
		attrs := base.AsValueMap()
		for key, value := range overrides {
			attrs[key] = value
		}
		return cty.ObjectVal(attrs)
	}
	proposed := func(cfg cty.Value) cty.Value {
		attrs := cfg.AsValueMap()
		for key, attrSchema := range r.Schema {
			value, ok := attrs[key]
			if (!ok || value.IsNull()) && attrSchema.Computed {
				attrs[key] = prior.GetAttr(key)
			}
		}
		return cty.ObjectVal(attrs)
	}
	plan := func(cfg cty.Value) *tfprotov5.PlanResourceChangeResponse {
		resp, err := protocol.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{TypeName: name, Config: pack(cfg), ProposedNewState: pack(proposed(cfg)), PriorState: read.NewState})
		require.NoError(t, err)
		return resp
	}

	t.Run("backfilled_resource_group_without_config_allows_metrics_replace", func(t *testing.T) {
		resp := plan(config(map[string]cty.Value{"telemetry_type": cty.StringVal("Metrics")}))
		require.Empty(t, errorDiags(resp.Diagnostics))
		require.Contains(t, resp.RequiresReplace, tftypes.NewAttributePath().WithAttributeName("telemetry_type"))
		require.NotContains(t, resp.RequiresReplace, tftypes.NewAttributePath().WithAttributeName("resource_group_id"))
		planned, err := msgpack.Unmarshal(resp.PlannedState.MsgPack, typ)
		require.NoError(t, err)
		require.Equal(t, "rg-default", planned.GetAttr("resource_group_id").AsString())
	})
	t.Run("empty_resource_group_config_allows_metrics_replace", func(t *testing.T) {
		resp := plan(config(map[string]cty.Value{"telemetry_type": cty.StringVal("Metrics"), "resource_group_id": cty.StringVal("")}))
		require.Empty(t, errorDiags(resp.Diagnostics))
	})
	for _, group := range []string{"rg-default", "rg-explicit"} {
		t.Run("explicit_"+group+"_with_metrics_is_rejected", func(t *testing.T) {
			resp := plan(config(map[string]cty.Value{"telemetry_type": cty.StringVal("Metrics"), "resource_group_id": cty.StringVal(group)}))
			require.Contains(t, errorDiags(resp.Diagnostics), "resource_group_id is not supported with telemetry_type = Metrics")
		})
	}
	t.Run("explicit_resource_group_without_metrics_requires_replace", func(t *testing.T) {
		resp := plan(config(map[string]cty.Value{"resource_group_id": cty.StringVal("rg-explicit")}))
		require.Empty(t, errorDiags(resp.Diagnostics))
		require.Contains(t, resp.RequiresReplace, tftypes.NewAttributePath().WithAttributeName("resource_group_id"))
	})
	t.Run("create_rejects_explicit_resource_group_with_metrics", func(t *testing.T) {
		attrs := map[string]interface{}{"project_name": "test-project", "logstore_name": "test-store", "shard_count": 1, "retention_period": 30, "telemetry_type": "Metrics", "resource_group_id": "rg-explicit"}
		diff, err := r.Diff(ctx, nil, sdkterraform.NewResourceConfigRaw(attrs), nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		diff.RawConfig = cty.ObjectVal(map[string]cty.Value{"telemetry_type": cty.StringVal("Metrics"), "resource_group_id": cty.StringVal("rg-explicit")})
		_, diags := r.Apply(ctx, nil, diff, nil)
		require.True(t, diags.HasError())
		require.Contains(t, diags[0].Summary, "resource_group_id is not supported with telemetry_type = Metrics")
	})
}

func TestUnitAliCloudLogStoreHeadersPlanLifecycle(t *testing.T) {
	const name = "alicloud_log_store"
	r := slsSDKResource(t, name)
	ctx := context.Background()
	var mu sync.Mutex
	headers := []string{"X-Original"}
	processor := "attached-processor"
	ttl := 30
	resourceGroupJSON := `,"resourceGroupId":"rg-test"`
	var headerWrites, processorWrites, headerReads int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /logstores/test-store":
			fmt.Fprintf(w, `{"logstoreName":"test-store","ttl":%d,"appendMeta":true,"shardCount":2,"processorId":%q%s}`, ttl, processor, resourceGroupJSON)
		case "PUT /logstores/test-store":
			var body struct {
				TTL int `json:"ttl"`
			}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			ttl = body.TTL
			fmt.Fprint(w, `{}`)
		case "GET /logstores/test-store/meteringmode":
			fmt.Fprint(w, `{"meteringMode":"ChargeByFunction"}`)
		case "GET /logstores/test-store/shards":
			fmt.Fprint(w, `[]`)
		case "GET /logstores/test-store/config":
			headerReads++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"clientIpHeaders": headers})
		case "PUT /logstores/test-store/config":
			var body struct {
				Headers []string `json:"clientIpHeaders"`
			}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body.Headers == nil {
				t.Error("expected an array, not null or an omitted clientIpHeaders")
			}
			headers = body.Headers
			headerWrites++
			fmt.Fprint(w, `{}`)
		case "POST /logstores/test-store/processor":
			processorWrites++
			processor = ""
			fmt.Fprint(w, `{}`)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := newSLSMockClient(t, server.URL)
	provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{name: r}}
	provider.SetMeta(client)
	protocol := schema.NewGRPCProviderServer(provider)
	typ := r.CoreConfigSchema().ImpliedType()
	pack := func(v cty.Value) *tfprotov5.DynamicValue {
		data, err := msgpack.Marshal(v, typ)
		require.NoError(t, err)
		return &tfprotov5.DynamicValue{MsgPack: data}
	}
	unpack := func(v *tfprotov5.DynamicValue) cty.Value {
		result, err := msgpack.Unmarshal(v.MsgPack, typ)
		require.NoError(t, err)
		return result
	}
	checkDiags := func(ds []*tfprotov5.Diagnostic) {
		for _, d := range ds {
			require.NotEqual(t, tfprotov5.DiagnosticSeverityError, d.Severity, "%s: %s", d.Summary, d.Detail)
		}
	}
	imported, err := protocol.ImportResourceState(ctx, &tfprotov5.ImportResourceStateRequest{TypeName: name, ID: "test-project:test-store"})
	require.NoError(t, err)
	checkDiags(imported.Diagnostics)
	require.Len(t, imported.ImportedResources, 1)
	refresh := func(state *tfprotov5.DynamicValue) *tfprotov5.DynamicValue {
		resp, err := protocol.ReadResource(ctx, &tfprotov5.ReadResourceRequest{TypeName: name, CurrentState: state})
		require.NoError(t, err)
		checkDiags(resp.Diagnostics)
		return resp.NewState
	}
	state := refresh(imported.ImportedResources[0].State)
	base, err := ctyjson.Unmarshal([]byte(`{"project_name":"test-project","logstore_name":"test-store","append_meta":true,"shard_count":2,"retention_period":30}`), typ)
	require.NoError(t, err)
	plan := func(config, proposed cty.Value) *tfprotov5.PlanResourceChangeResponse {
		resp, err := protocol.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{TypeName: name, Config: pack(config), ProposedNewState: pack(proposed), PriorState: state})
		require.NoError(t, err)
		checkDiags(resp.Diagnostics)
		require.Empty(t, resp.RequiresReplace)
		return resp
	}
	apply := func(config cty.Value, p *tfprotov5.PlanResourceChangeResponse) {
		resp, err := protocol.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{TypeName: name, Config: pack(config), PlannedState: p.PlannedState, PriorState: state, PlannedPrivate: p.PlannedPrivate})
		require.NoError(t, err)
		checkDiags(resp.Diagnostics)
		state = refresh(resp.NewState)
	}
	proposed := func(config cty.Value, override map[string]cty.Value) cty.Value {
		values := unpack(state).AsValueMap()
		for _, key := range []string{"retention_period", "client_ip_headers", "ingest_processor"} {
			values[key] = config.GetAttr(key)
		}
		for key, value := range override {
			values[key] = value
		}
		return cty.ObjectVal(values)
	}
	t.Run("resource_group_read_and_plan", func(t *testing.T) {
		setResponse := func(value string) {
			mu.Lock()
			defer mu.Unlock()
			resourceGroupJSON = value
		}
		defer setResponse(`,"resourceGroupId":"rg-test"`)
		attrs := base.AsValueMap()
		attrs["resource_group_id"] = cty.StringVal("rg-test")
		config := cty.ObjectVal(attrs)
		require.Equal(t, "rg-test", unpack(state).GetAttr("resource_group_id").AsString())
		for _, tc := range []struct{ name, field string }{
			{"omitted", ""},
			{"null", `,"resourceGroupId":null`},
			{"empty", `,"resourceGroupId":""`},
			{"actual_change", `,"resourceGroupId":"rg-other"`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				setResponse(tc.field)
				refreshed := refresh(state)
				prior := unpack(refreshed)
				values := prior.AsValueMap()
				values["resource_group_id"] = config.GetAttr("resource_group_id")
				resp, err := protocol.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
					TypeName: name, Config: pack(config), PriorState: refreshed, ProposedNewState: pack(cty.ObjectVal(values)),
				})
				require.NoError(t, err)
				checkDiags(resp.Diagnostics)
				if tc.name == "actual_change" {
					require.Equal(t, "rg-other", prior.GetAttr("resource_group_id").AsString())
					require.Contains(t, resp.RequiresReplace, tftypes.NewAttributePath().WithAttributeName("resource_group_id"))
					return
				}
				require.Empty(t, resp.RequiresReplace, "a missing resource group ID must not force replacement")
				require.Equal(t, "rg-test", prior.GetAttr("resource_group_id").AsString())
			})
		}
	})
	configWith := func(list cty.Value, ttl int64, processorID *string) cty.Value {
		attrs := base.AsValueMap()
		attrs["client_ip_headers"] = list
		attrs["retention_period"] = cty.NumberIntVal(ttl)
		if processorID != nil {
			attrs["ingest_processor"] = cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"processor_id": cty.StringVal(*processorID)})})
		}
		return cty.ObjectVal(attrs)
	}
	empty := cty.ListValEmpty(cty.String)
	null := cty.NullVal(empty.Type())
	importedHeaders := unpack(state).GetAttr("client_ip_headers")
	require.True(t, importedHeaders.IsNull(), "unset client_ip_headers must stay null in imported state")
	unsetAttrs := base.AsValueMap()
	unsetAttrs["client_ip_headers"] = importedHeaders
	unsetConfig := cty.ObjectVal(unsetAttrs)
	require.True(t, unpack(state).RawEquals(unpack(plan(unsetConfig, proposed(unsetConfig, nil)).PlannedState)), "unset client_ip_headers after import must not plan a change")
	normalizedEmpty := proposed(unsetConfig, map[string]cty.Value{"client_ip_headers": empty})
	require.True(t, unpack(state).RawEquals(unpack(plan(unsetConfig, normalizedEmpty).PlannedState)), "unset client_ip_headers must stay unmanaged even when the plan value is an empty list")
	config := configWith(empty, 30, nil)
	p := plan(config, proposed(config, nil))
	require.False(t, unpack(state).RawEquals(unpack(p.PlannedState)), "explicit [] after import must plan a change")
	apply(config, p)
	mu.Lock()
	require.Empty(t, headers)
	require.Equal(t, 1, headerWrites)
	mu.Unlock()
	require.True(t, unpack(state).RawEquals(unpack(plan(config, proposed(config, nil)).PlannedState)), "explicit [] must converge")

	attached := processor
	config = configWith(cty.ListVal([]cty.Value{cty.StringVal("X-Managed")}), 30, &attached)
	apply(config, plan(config, proposed(config, nil)))
	ignored := ""
	config = configWith(cty.ListVal([]cty.Value{cty.StringVal("X-Ignored")}), 31, &ignored)
	prior := unpack(state)
	kept := map[string]cty.Value{"client_ip_headers": prior.GetAttr("client_ip_headers"), "ingest_processor": prior.GetAttr("ingest_processor")}
	apply(config, plan(config, proposed(config, kept)))
	mu.Lock()
	require.Equal(t, 31, ttl)
	require.Equal(t, []string{"X-Managed"}, headers)
	require.Equal(t, attached, processor)
	require.Equal(t, 2, headerWrites)
	require.Zero(t, processorWrites)
	mu.Unlock()

	config = configWith(null, 31, nil)
	apply(config, plan(config, proposed(config, nil)))
	require.True(t, unpack(state).RawEquals(unpack(plan(config, proposed(config, nil)).PlannedState)), "removed headers config must converge")
	mu.Lock()
	reads := headerReads
	mu.Unlock()
	state = refresh(state)
	mu.Lock()
	require.Equal(t, 2, headerWrites)
	require.Equal(t, reads, headerReads, "refresh after removal must not resume management")
	require.Equal(t, []string{"X-Managed"}, headers)
	mu.Unlock()

	config = configWith(null, 31, &ignored)
	apply(config, plan(config, proposed(config, nil)))
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 1, processorWrites, "explicit empty ID must detach even after stop managing")
	require.Empty(t, processor)
	require.Equal(t, 2, headerWrites)
}

func logStoreGovernanceProjectConfig(name, description string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "default" {
  project_name        = %q
  description         = %q
  recycle_bin_enabled = false
}
`, name, description)
}

func TestAccAliCloudLogStore_enableModify(t *testing.T) {
	const resourceID = "alicloud_log_store.default"
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	config := acctest.ResourceTestAccConfig(resourceID, name, func(name string) string {
		return logStoreGovernanceProjectConfig(name, "terraform test for log entry modification support")
	})
	ra := acctest.ResourceAttrInit(resourceID, map[string]string{})
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceID, new(map[string]interface{}), func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsLogStore")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []clientconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: config(map[string]interface{}{
					"project_name":      "${alicloud_log_project.default.project_name}",
					"logstore_name":     name,
					"retention_period":  30,
					"shard_count":       1,
					"enable_modify":     true,
					"resource_group_id": "${alicloud_log_project.default.resource_group_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceID, "enable_modify", "true"),
					resource.TestCheckResourceAttrSet(resourceID, "resource_group_id"),
					resource.TestCheckResourceAttrPair(resourceID, "resource_group_id", "alicloud_log_project.default", "resource_group_id"),
				),
			},
			{
				ResourceName:      resourceID,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

const (
	processorAccStore  = "processor-test"
	processorAccFirst  = "ingest-processor-tf-first"
	processorAccSecond = "ingest-processor-tf-second"
)

func storeProcessorAccConfig(t *testing.T, resourceID, collection, readAction string) (acctest.ResourceTestAccConfigFunc, string, resource.TestCheckFunc, func(string) resource.TestCheckFunc, resource.TestCheckFunc) {
	t.Helper()
	project := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", project)
	base := logStoreGovernanceProjectConfig(project, "Terraform SLS ingest processor acceptance test")
	config := acctest.ResourceTestAccConfig(resourceID, project, func(string) string { return base })
	call := func(method, action, path string, body map[string]interface{}) (map[string]interface{}, error) {
		client := acctest.Provider.Meta().(*client.AliyunClient)
		host := map[string]*string{"project": helper.StringPointer(project)}
		response, err := client.Do("Sls", helper.RoaParam(method, "2020-12-30", action, path), nil, body, nil, host, false)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", action, err)
		}
		return response, nil
	}
	create := func(state *terraform.State) error {
		entry := state.RootModule().Resources["alicloud_log_project.default"]
		if entry == nil || entry.Primary == nil || entry.Primary.ID != project {
			return fmt.Errorf("unexpected Project identity in Terraform state")
		}
		for _, id := range []string{processorAccFirst, processorAccSecond} {
			body := map[string]interface{}{"displayName": id, "configuration": map[string]interface{}{"spl": "* | project content", "parseFail": "keep"}}
			if _, err := call("PUT", "PutIngestProcessor", "/ingestprocessors/"+id, body); err != nil {
				return err
			}
		}
		return nil
	}
	check := func(expected string) resource.TestCheckFunc {
		return func(state *terraform.State) error {
			entry := state.RootModule().Resources[resourceID]
			if entry == nil || entry.Primary == nil || entry.Primary.ID != project+":"+processorAccStore {
				return fmt.Errorf("unexpected store identity in Terraform state")
			}
			response, err := call("GET", readAction, "/"+collection+"/"+processorAccStore, nil)
			if err != nil {
				return err
			}
			got := response["processorId"]
			if got != expected && !(got == nil && expected == "") {
				return fmt.Errorf("%s returned processorId %v, expected %q", readAction, got, expected)
			}
			return nil
		}
	}
	remove := func(_ *terraform.State) error {
		for _, id := range []string{processorAccFirst, processorAccSecond} {
			if _, err := call("DELETE", "DeleteIngestProcessor", "/ingestprocessors/"+id, nil); err != nil {
				return err
			}
		}
		return nil
	}
	return config, base, create, check, remove
}

func TestAccAliCloudLogStore_ingestProcessor(t *testing.T) {
	const resourceID = "alicloud_log_store.default"
	config, base, create, check, remove := storeProcessorAccConfig(t, resourceID, "logstores", "GetLogStore")
	update := storeShardingPolicyAccUpdate(resourceID)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { storeShardingPolicyAccPreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{Config: base, Check: create},
			{
				Config: config(map[string]interface{}{
					"project_name":     "${alicloud_log_project.default.project_name}",
					"logstore_name":    processorAccStore,
					"retention_period": 30,
					"ingest_processor": []map[string]interface{}{
						{
							"processor_id": processorAccFirst,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ingest_processor.0.processor_id", processorAccFirst), check(processorAccFirst)),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"retention_period": 31,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "retention_period", "31"), check(processorAccFirst)),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"ingest_processor": []map[string]interface{}{
						{
							"processor_id": processorAccSecond,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ingest_processor.0.processor_id", processorAccSecond), check(processorAccSecond)),
			},
			{
				Config: config(map[string]interface{}{
					"ingest_processor": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ingest_processor.#", "0"), check(processorAccSecond)),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"ingest_processor": []map[string]interface{}{
						{
							"processor_id": "",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ingest_processor.#", "1"), check(""), remove),
			},
		},
	})
}

func TestAccAliCloudLogStore_shardingPolicy(t *testing.T) {
	resourceID := "alicloud_log_store.default"
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	config := acctest.ResourceTestAccConfig(resourceID, name, func(name string) string {
		return logStoreGovernanceProjectConfig(name, "Terraform SLS sharding policy acceptance test")
	})
	checkCloud := checkStoreShardingPolicyEnabled(resourceID, name, "GetLogStore", "/logstores/")
	update := storeShardingPolicyAccUpdate(resourceID)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { storeShardingPolicyAccPreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(map[string]interface{}{
					"project_name":     "${alicloud_log_project.default.project_name}",
					"logstore_name":    shardingPolicyAccStoreName,
					"retention_period": 30,
					"shard_count":      8,
					"sharding_policy": []map[string]interface{}{
						{
							"enabled":           true,
							"shard_group_keys":  []string{"tenant", "zone"},
							"shard_group_count": 2,
							"shard_hash_keys":   []string{"instance", "host"},
							"max_hash_count":    1,
						},
					},
				}),
				Check: checkStoreShardingPolicy(resourceID, "tenant", "zone", "2", []string{"instance", "host"}, "1"),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"retention_period": 31,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "retention_period", "31"), checkStoreShardingPolicy(resourceID, "tenant", "zone", "2", []string{"instance", "host"}, "1")),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"sharding_policy": []map[string]interface{}{
						{
							"enabled":           true,
							"shard_group_keys":  []string{"zone", "tenant"},
							"shard_group_count": 2,
							"shard_hash_keys":   []string{"instance", "host"},
							"max_hash_count":    1,
						},
					},
				}),
				Check: checkStoreShardingPolicy(resourceID, "zone", "tenant", "2", []string{"instance", "host"}, "1"),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"sharding_policy": []map[string]interface{}{
						{
							"enabled":           true,
							"shard_group_keys":  []string{"zone", "tenant"},
							"shard_group_count": 2,
							"shard_hash_keys":   []string{"host", "instance"},
							"max_hash_count":    1,
						},
					},
				}),
				Check: checkStoreShardingPolicy(resourceID, "zone", "tenant", "2", []string{"host", "instance"}, "1"),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"sharding_policy": []map[string]interface{}{
						{
							"enabled":           true,
							"shard_group_keys":  []string{"zone", "tenant"},
							"shard_group_count": 4,
							"shard_hash_keys":   []string{"series"},
							"max_hash_count":    2,
						},
					},
				}),
				Check: checkStoreShardingPolicy(resourceID, "zone", "tenant", "4", []string{"series"}, "2"),
			},
			{
				Config: config(map[string]interface{}{
					"sharding_policy": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "sharding_policy.#", "0"), checkCloud(true)),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"sharding_policy": []map[string]interface{}{
						{
							"enabled": false,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.enabled", "false"), checkCloud(false)),
			},
		},
	})
}

func TestAccAliCloudLogStore_multimodal(t *testing.T) {
	const resourceID = "alicloud_log_store.default"
	const store = "multimodal-config"
	project := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", project)
	config := acctest.ResourceTestAccConfig(resourceID, project, func(name string) string {
		return logStoreGovernanceProjectConfig(name, "Terraform SLS multimodal configuration acceptance test")
	})
	update := storeShardingPolicyAccUpdate(resourceID)
	checkCloud := func(expected string) resource.TestCheckFunc {
		return func(state *terraform.State) error {
			entry := state.RootModule().Resources[resourceID]
			if entry == nil || entry.Primary == nil || entry.Primary.ID != project+":"+store {
				return fmt.Errorf("unexpected Logstore identity in Terraform state")
			}
			client := acctest.Provider.Meta().(*client.AliyunClient)
			host := map[string]*string{"project": helper.StringPointer(project)}
			path := "/logstores/" + store + "/multimodalconfiguration"
			params := helper.RoaParam("GET", "2020-12-30", "GetLogStoreMultimodalConfiguration", path)
			got, err := client.Do("Sls", params, nil, nil, nil, host, false)
			if err != nil {
				return err
			}
			if got["status"] != expected || got["anonymousWrite"] != "Disabled" {
				return fmt.Errorf("GetLogStoreMultimodalConfiguration returned status=%v and anonymousWrite=%v, want %s and Disabled", got["status"], got["anonymousWrite"], expected)
			}
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { storeShardingPolicyAccPreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(map[string]interface{}{
					"project_name":      "${alicloud_log_project.default.project_name}",
					"logstore_name":     store,
					"retention_period":  30,
					"multimodal_status": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "multimodal_status", "Enabled"), checkCloud("Enabled")),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"retention_period": 31,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "retention_period", "31"), checkCloud("Enabled")),
			},
			{
				Config: config(map[string]interface{}{
					"multimodal_status": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(checkCloud("Enabled"), func(state *terraform.State) error {
					if status := state.RootModule().Resources[resourceID].Primary.Attributes["multimodal_status"]; status != "" {
						return fmt.Errorf("multimodal_status is still managed with value %q", status)
					}
					return nil
				}),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"multimodal_status": "Disabled",
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "multimodal_status", "Disabled"), checkCloud("Disabled")),
			},
		},
	})
}

func TestAccAliCloudLogStore_clientIPHeaders(t *testing.T) {
	resourceID := "alicloud_log_store.default"
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	config := acctest.ResourceTestAccConfig(resourceID, name, func(name string) string {
		return logStoreGovernanceProjectConfig(name, "Terraform SLS client IP header acceptance test")
	})
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceID, plancheck.ResourceActionUpdate)},
	}
	readCloudHeaders := func(expected ...string) resource.TestCheckFunc {
		return func(state *terraform.State) error {
			entry := state.RootModule().Resources[resourceID]
			if entry == nil || entry.Primary == nil || entry.Primary.ID != name+":header-config" {
				return fmt.Errorf("unexpected Logstore identity in Terraform state")
			}
			client := acctest.Provider.Meta().(*client.AliyunClient)
			host := map[string]*string{"project": helper.StringPointer(name)}
			params := helper.RoaParam("GET", "2020-12-30", "GetLogStoreConfig", "/logstores/header-config/config")
			response, err := client.Do("Sls", params, nil, nil, nil, host, false)
			if err != nil {
				return err
			}
			got, _ := response["clientIpHeaders"].([]interface{})
			if len(got) != len(expected) {
				return fmt.Errorf("GetLogStoreConfig returned %v, expected %v", got, expected)
			}
			for i, header := range got {
				if header != expected[i] {
					return fmt.Errorf("GetLogStoreConfig returned %v, expected %v", got, expected)
				}
			}
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []clientconfig.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(map[string]interface{}{
					"project_name":      "${alicloud_log_project.default.project_name}",
					"logstore_name":     "header-config",
					"append_meta":       true,
					"client_ip_headers": []string{"X-Forwarded-For", "X-Real-IP"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceID, "client_ip_headers.0", "X-Forwarded-For"),
					readCloudHeaders("x-forwarded-for", "x-real-ip"),
				),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"client_ip_headers": []string{"X-Real-IP", "X-Forwarded-For"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceID, "client_ip_headers.0", "X-Real-IP"),
					resource.TestCheckResourceAttr(resourceID, "client_ip_headers.1", "X-Forwarded-For"),
					readCloudHeaders("x-real-ip", "x-forwarded-for"),
				),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"client_ip_headers": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceID, "client_ip_headers.#", "0"),
					readCloudHeaders(),
				),
			},
		},
	})
}

func TestAccAliCloudLogStore_basic(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                  name,
					"project":               "${alicloud_log_project.foo.name}",
					"shard_count":           "1",
					"auto_split":            "true",
					"max_split_shard_count": "1",
					"mode":                  "standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                  name,
						"project":               name,
						"shard_count":           "1",
						"auto_split":            "true",
						"max_split_shard_count": "1",
						"mode":                  "standard",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_split_shard_count": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_split_shard_count": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "3000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "3000",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "35",
					"hot_ttl":          "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "35",
						"hot_ttl":          "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "30",
					"hot_ttl":          "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "30",
						"hot_ttl":          "0",
					}),
				),
			},
			// TODO: because auto_split and max_split_shard_count affect each other, when auto_split = false, max_split_shard_count will be set to 0, and when updating auto_split = true, max_split_shard_count must be set to be greater than 0, so in the test, auto_split = true in step 0, omitting this step
			// {
			// 	Config: testAccConfig(map[string]interface{}{
			// 		"auto_split": "true",
			// 	}),
			// 	Check: resource.ComposeTestCheckFunc(
			// 		testAccCheck(map[string]string{
			// 			"auto_split": "true",
			// 		}),
			// 	),
			// },
			{
				Config: testAccConfig(map[string]interface{}{
					"append_meta": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"append_meta": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_web_tracking": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_web_tracking": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period":      acctest.REMOVEKEY,
					"auto_split":            acctest.REMOVEKEY,
					"max_split_shard_count": acctest.REMOVEKEY,
					"append_meta":           acctest.REMOVEKEY,
					"enable_web_tracking":   acctest.REMOVEKEY,
					"hot_ttl":               acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period":      "30",
						"auto_split":            "false",
						"max_split_shard_count": "0",
						"append_meta":           "true",
						"enable_web_tracking":   "false",
						"hot_ttl":               "0",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogStore_mode(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, clientconfig.SlsTestRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                  name,
					"project":               "${alicloud_log_project.foo.name}",
					"shard_count":           "1",
					"auto_split":            "true",
					"max_split_shard_count": "1",
					"mode":                  "query",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                  name,
						"project":               name,
						"shard_count":           "1",
						"auto_split":            "true",
						"max_split_shard_count": "1",
						"mode":                  "query",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mode": "standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mode": "standard",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogStore_lite(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, clientconfig.SlsTestRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                  name,
					"project":               "${alicloud_log_project.foo.name}",
					"shard_count":           "1",
					"auto_split":            "true",
					"max_split_shard_count": "1",
					"mode":                  "lite",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                  name,
						"project":               name,
						"shard_count":           "1",
						"auto_split":            "true",
						"max_split_shard_count": "1",
						"mode":                  "lite",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mode": "standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mode": "standard",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogStore_metric(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-metric-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":           name,
					"project":        "${alicloud_log_project.foo.name}",
					"shard_count":    "2",
					"telemetry_type": "Metrics",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":           name,
						"project":        name,
						"shard_count":    "2",
						"telemetry_type": "Metrics",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "60",
					"hot_ttl":          "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "60",
						"hot_ttl":          "10",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period":      "120",
					"hot_ttl":               "30",
					"infrequent_access_ttl": "90",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period":      "120",
						"hot_ttl":               "30",
						"infrequent_access_ttl": "90",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mode": "standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mode": "standard",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudLogStore_telemetry_type_switch tests three scenarios:
// 1. Create as logstore (no telemetry_type) → creates a regular logstore
// 2. Update to metric store (telemetry_type = "Metrics") → ForceNew triggers replacement, creates metric store via CreateMetricStore
// 3. Update metric store's retention_period → tests UpdateMetricStoreV2 path
func TestAccAliCloudLogStore_telemetry_type_switch(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 1: Create as logstore (no telemetry_type specified)
			{
				Config: testAccConfig(map[string]interface{}{
					"name":             name,
					"project":          "${alicloud_log_project.foo.name}",
					"shard_count":      "1",
					"retention_period": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":             name,
						"project":          name,
						"shard_count":      "1",
						"retention_period": "30",
					}),
				),
			},
			// Step 2: Update to metric store (telemetry_type = "Metrics")
			// Since telemetry_type has ForceNew: true, this triggers replacement (destroy + recreate)
			// The create function will call CreateMetricStore because telemetry_type == "Metrics"
			{
				Config: testAccConfig(map[string]interface{}{
					"name":             name,
					"project":          "${alicloud_log_project.foo.name}",
					"shard_count":      "1",
					"retention_period": "30",
					"telemetry_type":   "Metrics",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":           name,
						"project":        name,
						"shard_count":    "1",
						"telemetry_type": "Metrics",
					}),
				),
			},
			// Step 3: Update metric store's retention_period (tests UpdateMetricStoreV2 path)
			// Since telemetry_type == "Metrics", the update function calls UpdateMetricStoreV2 instead of UpdateLogStore
			{
				Config: testAccConfig(map[string]interface{}{
					"name":             name,
					"project":          "${alicloud_log_project.foo.name}",
					"shard_count":      "1",
					"retention_period": "60",
					"telemetry_type":   "Metrics",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":             name,
						"project":          name,
						"telemetry_type":   "Metrics",
						"retention_period": "60",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogStore_metric_fix_bug_using_logstoreName(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-metric-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependenceWithEncrypt)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"logstore_name":  name,
					"project":        "${alicloud_log_project.foo.name}",
					"shard_count":    "1",
					"telemetry_type": "Metrics",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"logstore_name":  name,
						"project":        name,
						"shard_count":    "1",
						"telemetry_type": "Metrics",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"shard_count": "2",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"shard_count":    "2",
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "m4",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl": "10",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLogStore_metric_fix_bug_using_projectName(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-metric-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependenceWithEncrypt)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":           name,
					"project_name":   "${alicloud_log_project.foo.name}",
					"shard_count":    "1",
					"telemetry_type": "Metrics",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":           name,
						"project_name":   name,
						"shard_count":    "1",
						"telemetry_type": "Metrics",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"shard_count": "2",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"shard_count":    "2",
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "m4",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl": "10",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLogStore_metric_fix_bug_using_projectName_and_logstoreName(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-metric-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependenceWithEncrypt)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"logstore_name":  name,
					"project_name":   "${alicloud_log_project.foo.name}",
					"shard_count":    "1",
					"telemetry_type": "Metrics",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"logstore_name":  name,
						"project_name":   name,
						"shard_count":    "1",
						"telemetry_type": "Metrics",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"shard_count": "2",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"shard_count":    "2",
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "m4",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl": "10",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLogStore_create_with_encrypt(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependenceWithEncrypt)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        name,
					"project":     "${alicloud_log_project.foo.name}",
					"shard_count": "1",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":           name,
						"project":        name,
						"shard_count":    "1",
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "m4",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "false",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogStore_create_with_encrypt_bugfix(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependenceWithEncrypt)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        name,
					"project":     "${alicloud_log_project.foo.name}",
					"shard_count": "1",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":           name,
						"project":        name,
						"shard_count":    "1",
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "m4",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "false",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogStore_create_with_encrypt_enable(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependenceWithEncrypt)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        name,
					"project":     "${alicloud_log_project.foo.name}",
					"shard_count": "1",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  acctest.DefaultRegionToTest,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":           name,
						"project":        name,
						"shard_count":    "1",
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encrypt_conf": []map[string]interface{}{
						{
							"enable": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"encrypt_conf.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLogStore_multi(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default.4"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":    name + "${count.index}",
					"project": "${alicloud_log_project.foo.name}",
					"count":   "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

func resourceLogStoreConfigDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
	    default = "%s"
	}
	resource "alicloud_log_project" "foo" {
	    name = "${var.name}"
	    description = "tf unit test"
	}
	`, name)
}

func resourceLogStoreConfigDependenceWithEncrypt(name string) string {
	return fmt.Sprintf(`
	variable "name" {
	    default = "%s"
	}
	data "alicloud_account" "default"{
	}

	data "alicloud_vpcs" "default" {
	  name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
	  vpc_id  = data.alicloud_vpcs.default.ids.0
	}
	
	resource "alicloud_kms_instance" "default" {
	  product_version = "3"
	  vpc_id          = data.alicloud_vpcs.default.ids.0
	  zone_ids = [
		data.alicloud_vswitches.default.vswitches.0.zone_id,
        data.alicloud_vswitches.default.vswitches.1.zone_id
	  ]
	  vswitch_ids = [
		data.alicloud_vswitches.default.ids.0
	  ]
	  vpc_num    = "1"
	  key_num    = "1000"
	  secret_num = "0"
	  spec       = "1000"
      force_delete_without_backup = true
      payment_type = "PayAsYouGo"
	}

	resource "alicloud_kms_key" "key" {
  		description             = "${var.name}"
  		pending_window_in_days  = "7"
  		status                  = "Enabled"
        dkms_instance_id        = alicloud_kms_instance.default.id
	}
	resource "alicloud_log_project" "foo" {
	    name = "${var.name}"
	    description = "tf unit test"
	}
	`, name)
}

var logStoreMap = map[string]string{
	"name":    acctest.CHECKSET,
	"project": acctest.CHECKSET,
}

func testAccCheckSLSLogStoreDestroyWithProviders(providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, provider := range *providers {
			if provider.Meta() == nil {
				continue
			}
			if err := testAccCheckSLSLogStoreDestroyWithProvider(s, provider); err != nil {
				return err
			}
		}
		return nil
	}
}

func testAccCheckSLSLogStoreDestroyWithProvider(s *terraform.State, provider *schema.Provider) error {
	client := provider.Meta().(*client.AliyunClient)
	slsServiceV2 := slssvc.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_log_store" {
			continue
		}

		_, err := slsServiceV2.DescribeSlsLogStore(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
	}

	return nil
}

func TestAccAliCloudSlsLogStore_basic5614_old(t *testing.T) {
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsLogStoreMap5614_old)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	var providers []*schema.Provider
	providerFactories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			p := sdkv2.Provider()
			providers = append(providers, p)
			return p, nil
		},
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslslogstore%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsLogStoreBasicDependence5614_old)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, clientconfig.SLSLiteSupportRegions)
		},
		ProviderFactories: providerFactories,
		CheckDestroy:      testAccCheckSLSLogStoreDestroyWithProviders(&providers),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"logstore_name":         name,
					"project_name":          "${alicloud_log_project.defaultbRFbyS.name}",
					"shard_count":           "2",
					"retention_period":      "30",
					"metering_mode":         "ChargeByFunction",
					"telemetry_type":        "None",
					"mode":                  "query",
					"auto_split":            "true",
					"max_split_shard_count": "6",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]interface{}{
								{
									"cmk_key_id": "${alicloud_kms_key.default.id}",
									"region_id":  "cn-hangzhou",
									"arn":        "acs:ram::1511928242963727:role/${alicloud_ram_role.defaultRole.name}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"logstore_name":         name,
						"project_name":          acctest.CHECKSET,
						"shard_count":           "2",
						"retention_period":      "30",
						"metering_mode":         "ChargeByFunction",
						"telemetry_type":        "None",
						"mode":                  "query",
						"auto_split":            "true",
						"max_split_shard_count": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl": "7",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl": "7",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_split": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_split": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mode": "query",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mode": "query",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"append_meta": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"append_meta": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_split_shard_count": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_split_shard_count": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mode": "standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mode": "standard",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"metering_mode": "ChargeByDataIngest",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"metering_mode": "ChargeByDataIngest",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl": "10",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_split_shard_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_split_shard_count": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "31",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "31",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl": "11",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl": "11",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_split": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_split": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"append_meta": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"append_meta": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_split_shard_count": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_split_shard_count": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention_period": "32",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period": "32",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_web_tracking": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_web_tracking": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl":        "7",
					"logstore_name":  name + "_update",
					"project_name":   "${alicloud_log_project.defaultbRFbyS.name}",
					"shard_count":    "2",
					"auto_split":     "true",
					"mode":           "query",
					"telemetry_type": "None",
					"append_meta":    "true",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]interface{}{
								{
									"cmk_key_id": "${alicloud_kms_key.default.id}",
									"region_id":  "cn-hangzhou",
									"arn":        "acs:ram::1511928242963727:role/${alicloud_ram_role.defaultRole.name}",
								},
							},
						},
					},
					"max_split_shard_count": "6",
					"retention_period":      "30",
					"metering_mode":         "ChargeByFunction",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl":               "7",
						"logstore_name":         name + "_update",
						"project_name":          acctest.CHECKSET,
						"shard_count":           "2",
						"auto_split":            "true",
						"mode":                  "query",
						"telemetry_type":        "None",
						"append_meta":           "true",
						"max_split_shard_count": "6",
						"retention_period":      "30",
						"metering_mode":         "ChargeByFunction",
					}),
				),
			},
		},
	})
}

var AlicloudSlsLogStoreMap5614_old = map[string]string{
	"create_time":    acctest.CHECKSET,
	"encrypt_conf.#": acctest.CHECKSET,
}

func AlicloudSlsLogStoreBasicDependence5614_old(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "logstore_name" {
  default = "logstore"
}

variable "project_name" {
  default = "terraform-logstore-test"
}

provider "alicloud" {
	alias  = "hz"
	region = "cn-hangzhou"
}

resource "alicloud_log_project" "defaultbRFbyS" {
  description = "terraform-logstore-test"
  name        = var.name

}

data "alicloud_vpcs" "default" {
  provider   = alicloud.hz
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  provider   = alicloud.hz
  vpc_id  = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_kms_instance" "default" {
  provider   = alicloud.hz
  product_version = "3"
  vpc_id          = data.alicloud_vpcs.default.ids.0
  zone_ids = [
	data.alicloud_vswitches.default.vswitches.0.zone_id,
	data.alicloud_vswitches.default.vswitches.1.zone_id
  ]
  vswitch_ids = [
	data.alicloud_vswitches.default.ids.0
  ]
  vpc_num    = "1"
  key_num    = "1000"
  secret_num = "0"
  spec       = "1000"
  force_delete_without_backup = true
  payment_type = "PayAsYouGo"
}

resource "alicloud_kms_key" "default" {
  provider          = alicloud.hz
  description = "Default"
  status = "Enabled"
  pending_window_in_days = 7
  dkms_instance_id = alicloud_kms_instance.default.id
}

resource "alicloud_ram_role" "defaultRole" {
  name = var.name

  description                 = "tf-test-role-two"
  document = <<EOF
{
    "Statement": [
        {
            "Action": "sts:AssumeRole",
            "Effect": "Allow",
            "Principal": {
                "Service": [
                    "log.aliyuncs.com"
                ]
            }
        }
    ],
    "Version": "1"
}
  EOF
}

resource "alicloud_ram_role_policy_attachment" "RolePolicyAttachment" {
  policy_type = "System"
  role_name   = alicloud_ram_role.defaultRole.name
  policy_name = "AliyunKMSReadOnlyAccess"
}

resource "alicloud_ram_role_policy_attachment" "default83dHsl" {
  policy_type = "System"
  role_name   = alicloud_ram_role.defaultRole.name
  policy_name = "AliyunKMSCryptoUserAccess"
}

resource "alicloud_ram_role_policy_attachment" "default83dHes" {
  policy_type = "System"
  role_name   = alicloud_ram_role.defaultRole.name
  policy_name = "AliyunLogRolePolicy"
}

resource "alicloud_ram_policy" "defaultLPolicy" {
  description = "tf-test-policy-two"
  policy_name = var.name

  document = <<EOF
{
  "Version": "1",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "ram:PassRole"
      ],
      "Resource": [
        "acs::ram::*"
      ],
      "Condition": {}
    }
  ]
}
  EOF
}

`, name)
}

// Case 5614_old  twin
func TestAccAliCloudSlsLogStore_basic5614_old_twin(t *testing.T) {
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsLogStoreMap5614_old)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	var providers []*schema.Provider
	providerFactories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			p := sdkv2.Provider()
			providers = append(providers, p)
			return p, nil
		},
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslslogstore%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsLogStoreBasicDependence5614_old)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, clientconfig.SLSLiteSupportRegions)
		},
		ProviderFactories: providerFactories,
		CheckDestroy:      testAccCheckSLSLogStoreDestroyWithProviders(&providers),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl":        "7",
					"logstore_name":  name,
					"project_name":   "${alicloud_log_project.defaultbRFbyS.name}",
					"shard_count":    "2",
					"auto_split":     "true",
					"mode":           "query",
					"telemetry_type": "None",
					"append_meta":    "true",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "false",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]interface{}{
								{
									"cmk_key_id": "${alicloud_kms_key.default.id}",
									"region_id":  "cn-hangzhou",
									"arn":        "acs:ram::1511928242963727:role/${alicloud_ram_role.defaultRole.name}",
								},
							},
						},
					},
					"max_split_shard_count": "6",
					"retention_period":      "200",
					"enable_web_tracking":   "false",
					"metering_mode":         "ChargeByFunction",
					"infrequent_access_ttl": "40",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl":               "7",
						"logstore_name":         name,
						"project_name":          acctest.CHECKSET,
						"shard_count":           "2",
						"auto_split":            "true",
						"mode":                  "query",
						"telemetry_type":        "None",
						"append_meta":           "true",
						"max_split_shard_count": "6",
						"retention_period":      "200",
						"enable_web_tracking":   "false",
						"metering_mode":         "ChargeByFunction",
						"infrequent_access_ttl": "40",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"hot_ttl":               "11",
					"auto_split":            "true",
					"mode":                  "standard",
					"append_meta":           "true",
					"max_split_shard_count": "20",
					"retention_period":      "202",
					"enable_web_tracking":   "true",
					"metering_mode":         "ChargeByDataIngest",
					"infrequent_access_ttl": "43",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"hot_ttl":               "11",
						"auto_split":            "true",
						"mode":                  "standard",
						"append_meta":           "true",
						"max_split_shard_count": "20",
						"retention_period":      "202",
						"enable_web_tracking":   "true",
						"metering_mode":         "ChargeByDataIngest",
						"infrequent_access_ttl": "43",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogStore_infrequest_access_ttl(t *testing.T) {
	var v *sls.LogStore
	resourceId := "alicloud_log_store.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-log-store-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                  name,
					"project":               "${alicloud_log_project.foo.name}",
					"shard_count":           "2",
					"retention_period":      "180",
					"hot_ttl":               "180",
					"auto_split":            "true",
					"max_split_shard_count": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project":          name,
						"name":             name,
						"retention_period": "180",
						"hot_ttl":          "180",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                  name,
					"project":               "${alicloud_log_project.foo.name}",
					"shard_count":           "2",
					"retention_period":      "180",
					"hot_ttl":               "30",
					"auto_split":            "true",
					"max_split_shard_count": "6",
					"infrequent_access_ttl": "65",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project":               name,
						"name":                  name,
						"retention_period":      "180",
						"hot_ttl":               "30",
						"infrequent_access_ttl": "65",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                  name,
					"project":               "${alicloud_log_project.foo.name}",
					"shard_count":           "2",
					"retention_period":      "180",
					"hot_ttl":               "180",
					"auto_split":            "true",
					"max_split_shard_count": "6",
					"infrequent_access_ttl": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention_period":      "180",
						"hot_ttl":               "180",
						"infrequent_access_ttl": "0",
					}),
				),
			},
		},
	})
}
