package apig

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwdschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type pluginAttachmentDataSourceUnitRequest struct {
	query url.Values
}

func pluginAttachmentDataSourceUnitItem(id, pluginId, gatewayId, environmentId, resourceType, target, config string, enable bool, parentApiId string) map[string]interface{} {
	item := map[string]interface{}{
		"pluginAttachmentId": id,
		"pluginId":           pluginId,
		"pluginConfig":       config,
		"enable":             enable,
		"environmentInfo": map[string]interface{}{
			"environmentId": environmentId,
			"gatewayInfo":   map[string]interface{}{"gatewayId": gatewayId},
		},
		"resourceInfos": []interface{}{
			map[string]interface{}{"resourceId": target, "resourceName": target + "-name", "resourceType": resourceType},
		},
		"pluginClassInfo": map[string]interface{}{
			"name": "DeGraphQL", "type": "Plugin", "executeStage": "AUTH", "executePriority": 1,
		},
	}
	if parentApiId != "" {
		item["parentResourceInfo"] = map[string]interface{}{
			"apiInfo": map[string]interface{}{"httpApiId": parentApiId},
		}
	}
	return item
}

func pluginAttachmentDataSourceUnitClient(t *testing.T, handler func(request pluginAttachmentDataSourceUnitRequest) (int, string)) (*pluginAttachmentsDataSource, func() []pluginAttachmentDataSourceUnitRequest, func() tftypes.Object, func() fwdschema.Schema) {
	t.Helper()
	var (
		mu       sync.Mutex
		requests []pluginAttachmentDataSourceUnitRequest
	)
	client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet || r.URL.Path != "/v1/plugin-attachments" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
			return
		}
		request := pluginAttachmentDataSourceUnitRequest{query: r.URL.Query()}
		mu.Lock()
		requests = append(requests, request)
		mu.Unlock()
		status, body := handler(request)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})

	d := &pluginAttachmentsDataSource{}
	var configureResp fwdatasource.ConfigureResponse
	d.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return d, func() []pluginAttachmentDataSourceUnitRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]pluginAttachmentDataSourceUnitRequest(nil), requests...)
	}, func() tftypes.Object { return objType }, func() fwdschema.Schema { return schemaResp.Schema }
}

func pluginAttachmentDataSourceListBody(items []map[string]interface{}) string {
	payload, _ := json.Marshal(map[string]interface{}{
		"code":      "Ok",
		"message":   "success",
		"requestId": "r",
		"data": map[string]interface{}{
			"items":     items,
			"totalSize": len(items),
			"pageSize":  100,
		},
	})
	return string(payload)
}

func pluginAttachmentDataSourceUnitConfig(t *testing.T, objType tftypes.Object, filters map[string]string, ids []string, idsConfigured bool) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range filters {
		values[name] = tftypes.NewValue(tftypes.String, value)
	}
	if idsConfigured {
		listType, ok := objType.AttributeTypes["ids"].(tftypes.List)
		if !ok {
			t.Fatalf("ids attribute type is %T, want tftypes.List", objType.AttributeTypes["ids"])
		}
		elements := make([]tftypes.Value, 0, len(ids))
		for _, id := range ids {
			elements = append(elements, tftypes.NewValue(tftypes.String, id))
		}
		values["ids"] = tftypes.NewValue(listType, elements)
	}
	return tftypes.NewValue(objType, values)
}

func pluginAttachmentDataSourceUnitRead(t *testing.T, d *pluginAttachmentsDataSource, schema fwdschema.Schema, objType tftypes.Object, filters map[string]string, ids []string, idsConfigured bool) (*pluginAttachmentsDataSourceModel, string) {
	t.Helper()
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	d.Read(context.Background(), fwdatasource.ReadRequest{
		Config: tfsdk.Config{Schema: schema, Raw: pluginAttachmentDataSourceUnitConfig(t, objType, filters, ids, idsConfigured)},
	}, resp)
	var detail strings.Builder
	for _, diag := range resp.Diagnostics.Errors() {
		detail.WriteString(diag.Summary())
		detail.WriteString(": ")
		detail.WriteString(diag.Detail())
		detail.WriteString("\n")
	}
	if resp.Diagnostics.HasError() {
		return nil, detail.String()
	}
	var state pluginAttachmentsDataSourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	return &state, ""
}

func pluginAttachmentDataSourceUnitResultIds(state *pluginAttachmentsDataSourceModel) []string {
	ids := make([]string, 0, len(state.Attachments))
	for _, item := range state.Attachments {
		ids = append(ids, item.PluginAttachmentId.ValueString())
	}
	return ids
}

// TestUnitAliCloudApigPluginAttachmentDataSourceFilterWireAndIdentity covers
// the collection data source filtering: every filter is sent on the wire with
// its expected query key and Go value, the returned item is selected by its
// identity and differing attributes (not just its position), a same-scope A/B
// pair returns B without A, and a missing target returns nothing.
func TestUnitAliCloudApigPluginAttachmentDataSourceFilterWireAndIdentity(t *testing.T) {
	itemA := pluginAttachmentDataSourceUnitItem("pa-a", "pl-a", "gw-a", "env-a", "HttpApi", "api-a", "YQ==", true, "")
	itemB := pluginAttachmentDataSourceUnitItem("pa-b", "pl-b", "gw-b", "env-b", "HttpApi", "api-b", "Yg==", false, "")
	both := []map[string]interface{}{itemA, itemB}

	newDataSource := func(t *testing.T) (*pluginAttachmentsDataSource, func() []pluginAttachmentDataSourceUnitRequest, tftypes.Object, fwdschema.Schema) {
		d, recorded, objType, schema := pluginAttachmentDataSourceUnitClient(t, func(request pluginAttachmentDataSourceUnitRequest) (int, string) {
			return http.StatusOK, pluginAttachmentDataSourceListBody(both)
		})
		return d, recorded, objType(), schema()
	}

	cases := []struct {
		name        string
		filters     map[string]string
		wantIDs     []string
		wantQuery   map[string]string
		absentQuery []string
	}{
		{
			name:        "plugin_id selects B among A and B",
			filters:     map[string]string{"plugin_id": "pl-b"},
			wantIDs:     []string{"pa-b"},
			wantQuery:   map[string]string{"pluginId": "pl-b"},
			absentQuery: []string{"gatewayId", "environmentId", "attachResourceTypes", "attachResourceId"},
		},
		{
			name:        "environment_id selects B among A and B",
			filters:     map[string]string{"environment_id": "env-b"},
			wantIDs:     []string{"pa-b"},
			wantQuery:   map[string]string{"environmentId": "env-b"},
			absentQuery: []string{"pluginId", "gatewayId"},
		},
		{
			name:        "attach_resource_id selects B among A and B",
			filters:     map[string]string{"attach_resource_id": "api-b"},
			wantIDs:     []string{"pa-b"},
			wantQuery:   map[string]string{"attachResourceId": "api-b"},
			absentQuery: []string{"pluginId", "gatewayId"},
		},
		{
			name:        "attach_resource_type selects the matching item",
			filters:     map[string]string{"attach_resource_type": "HttpApi"},
			wantIDs:     []string{"pa-a", "pa-b"},
			wantQuery:   map[string]string{"attachResourceTypes": "HttpApi"},
			absentQuery: []string{"withParentResource"},
		},
		{
			name:        "unknown plugin target returns nothing",
			filters:     map[string]string{"plugin_id": "pl-missing"},
			wantIDs:     []string{},
			wantQuery:   map[string]string{"pluginId": "pl-missing"},
			absentQuery: []string{"gatewayId"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, recorded, objType, schema := newDataSource(t)
			state, detail := pluginAttachmentDataSourceUnitRead(t, d, schema, objType, tc.filters, nil, false)
			if detail != "" {
				t.Fatalf("Read reported errors: %s", detail)
			}
			if got := strings.Join(pluginAttachmentDataSourceUnitResultIds(state), ","); got != strings.Join(tc.wantIDs, ",") {
				t.Fatalf("attachments = %s, want %s", got, strings.Join(tc.wantIDs, ","))
			}
			if len(tc.wantIDs) == 1 && tc.wantIDs[0] == "pa-b" {
				item := state.Attachments[0]
				if item.PluginId.ValueString() != "pl-b" || item.PluginConfig.ValueString() != "Yg==" || item.Enable.ValueBool() {
					t.Errorf("selected item joined attributes = plugin %q config %q enable %v, want B attributes", item.PluginId.ValueString(), item.PluginConfig.ValueString(), item.Enable.ValueBool())
				}
				var targets []string
				if diags := item.AttachResourceIds.ElementsAs(context.Background(), &targets, false); diags.HasError() || len(targets) != 1 || targets[0] != "api-b" {
					t.Errorf("selected item targets = %v (diags %v), want [api-b]", targets, diags)
				}
			}
			requests := recorded()
			if len(requests) == 0 {
				t.Fatal("expected a ListPluginAttachments request")
			}
			query := requests[0].query
			for key, want := range tc.wantQuery {
				if got := query.Get(key); got != want {
					t.Errorf("query %s = %q, want %q", key, got, want)
				}
			}
			for _, key := range tc.absentQuery {
				if _, exists := query[key]; exists {
					t.Errorf("query unexpectedly contains %s", key)
				}
			}
			if query.Get("pageNumber") != "1" || query.Get("pageSize") != "100" {
				t.Errorf("pagination query = pageNumber %q pageSize %q, want 1/100", query.Get("pageNumber"), query.Get("pageSize"))
			}
			if _, exists := query["ids"]; exists {
				t.Error("ids must not be sent to the server")
			}
		})
	}
}

// TestUnitAliCloudApigPluginAttachmentDataSourceIdsFilter covers configured
// ids: a configured list is applied on the provider side without a server
// query parameter, and an explicitly empty list returns nothing without even
// calling ListPluginAttachments.
func TestUnitAliCloudApigPluginAttachmentDataSourceIdsFilter(t *testing.T) {
	itemA := pluginAttachmentDataSourceUnitItem("pa-a", "pl-a", "gw-a", "env-a", "HttpApi", "api-a", "YQ==", true, "")
	itemB := pluginAttachmentDataSourceUnitItem("pa-b", "pl-b", "gw-b", "env-b", "HttpApi", "api-b", "Yg==", false, "")

	t.Run("configured ids intersect returned items", func(t *testing.T) {
		d, recorded, objType, schema := pluginAttachmentDataSourceUnitClient(t, func(request pluginAttachmentDataSourceUnitRequest) (int, string) {
			return http.StatusOK, pluginAttachmentDataSourceListBody([]map[string]interface{}{itemA, itemB})
		})
		state, detail := pluginAttachmentDataSourceUnitRead(t, d, schema(), objType(), nil, []string{"pa-b"}, true)
		if detail != "" {
			t.Fatalf("Read reported errors: %s", detail)
		}
		if got := strings.Join(pluginAttachmentDataSourceUnitResultIds(state), ","); got != "pa-b" {
			t.Fatalf("attachments = %s, want pa-b", got)
		}
		requests := recorded()
		if len(requests) != 1 {
			t.Fatalf("requests = %d, want 1", len(requests))
		}
		if _, exists := requests[0].query["ids"]; exists {
			t.Error("configured ids must be filtered locally, not sent as ids query")
		}
	})

	t.Run("explicit empty ids returns nothing without listing", func(t *testing.T) {
		d, recorded, objType, schema := pluginAttachmentDataSourceUnitClient(t, func(request pluginAttachmentDataSourceUnitRequest) (int, string) {
			return http.StatusOK, pluginAttachmentDataSourceListBody([]map[string]interface{}{itemA, itemB})
		})
		state, detail := pluginAttachmentDataSourceUnitRead(t, d, schema(), objType(), nil, []string{}, true)
		if detail != "" {
			t.Fatalf("Read reported errors: %s", detail)
		}
		if len(state.Attachments) != 0 {
			t.Fatalf("attachments = %d, want 0 for explicit empty ids", len(state.Attachments))
		}
		if requests := recorded(); len(requests) != 0 {
			t.Fatalf("requests = %d, want 0 for explicit empty ids", len(requests))
		}
	})
}

// TestUnitAliCloudApigPluginAttachmentDataSourceTypeNormalization covers the
// attach_resource_type filter: comma-separated values are trimmed before the
// server query and provider-side match, and only a single Operation or
// GatewayRoute value requests withParentResource=true, which also drives the
// exported parent resource IDs.
func TestUnitAliCloudApigPluginAttachmentDataSourceTypeNormalization(t *testing.T) {
	itemHttpApi := pluginAttachmentDataSourceUnitItem("pa-http", "pl-1", "gw-a", "env-a", "HttpApi", "api-1", "YQ==", true, "")
	itemOperation := pluginAttachmentDataSourceUnitItem("pa-op", "pl-2", "gw-a", "env-a", "Operation", "op-1", "Yg==", true, "api-parent")
	itemRoute := pluginAttachmentDataSourceUnitItem("pa-route", "pl-3", "gw-a", "env-a", "GatewayRoute", "route-1", "Yw==", true, "api-parent-route")
	itemGateway := pluginAttachmentDataSourceUnitItem("pa-gw", "pl-4", "gw-a", "env-a", "Gateway", "gw-target", "ZA==", true, "")

	t.Run("multiple types are trimmed and sent together without withParentResource", func(t *testing.T) {
		d, recorded, objType, schema := pluginAttachmentDataSourceUnitClient(t, func(request pluginAttachmentDataSourceUnitRequest) (int, string) {
			return http.StatusOK, pluginAttachmentDataSourceListBody([]map[string]interface{}{itemHttpApi, itemOperation, itemRoute, itemGateway})
		})
		state, detail := pluginAttachmentDataSourceUnitRead(t, d, schema(), objType(), map[string]string{"attach_resource_type": " HttpApi , Operation "}, nil, false)
		if detail != "" {
			t.Fatalf("Read reported errors: %s", detail)
		}
		if got := strings.Join(pluginAttachmentDataSourceUnitResultIds(state), ","); got != "pa-http,pa-op" {
			t.Fatalf("attachments = %s, want pa-http,pa-op", got)
		}
		requests := recorded()
		if len(requests) != 1 {
			t.Fatalf("requests = %d, want 1", len(requests))
		}
		if got := requests[0].query.Get("attachResourceTypes"); got != "HttpApi,Operation" {
			t.Errorf("attachResourceTypes = %q, want HttpApi,Operation", got)
		}
		if _, exists := requests[0].query["withParentResource"]; exists {
			t.Error("withParentResource must not be sent for multiple attachment types")
		}
	})

	parentCases := []struct {
		name         string
		rawType      string
		wantType     string
		item         map[string]interface{}
		wantID       string
		wantParentID string
	}{
		{
			name: "single Operation requests withParentResource and exports parent id", rawType: " Operation ", wantType: "Operation",
			item: itemOperation, wantID: "pa-op", wantParentID: "api-parent",
		},
		{
			name: "single GatewayRoute requests withParentResource and exports parent id", rawType: "GatewayRoute", wantType: "GatewayRoute",
			item: itemRoute, wantID: "pa-route", wantParentID: "api-parent-route",
		},
		{
			name: "single HttpApi does not request withParentResource", rawType: "HttpApi", wantType: "HttpApi",
			item: itemHttpApi, wantID: "pa-http",
		},
	}
	for _, tc := range parentCases {
		t.Run(tc.name, func(t *testing.T) {
			d, recorded, objType, schema := pluginAttachmentDataSourceUnitClient(t, func(request pluginAttachmentDataSourceUnitRequest) (int, string) {
				return http.StatusOK, pluginAttachmentDataSourceListBody([]map[string]interface{}{tc.item})
			})
			state, detail := pluginAttachmentDataSourceUnitRead(t, d, schema(), objType(), map[string]string{"attach_resource_type": tc.rawType}, nil, false)
			if detail != "" {
				t.Fatalf("Read reported errors: %s", detail)
			}
			if got := strings.Join(pluginAttachmentDataSourceUnitResultIds(state), ","); got != tc.wantID {
				t.Fatalf("attachments = %s, want %s", got, tc.wantID)
			}
			requests := recorded()
			if len(requests) != 1 {
				t.Fatalf("requests = %d, want 1", len(requests))
			}
			query := requests[0].query
			if got := query.Get("attachResourceTypes"); got != tc.wantType {
				t.Errorf("attachResourceTypes = %q, want %q", got, tc.wantType)
			}
			wantParent := tc.wantType == "Operation" || tc.wantType == "GatewayRoute"
			if got := query.Get("withParentResource"); wantParent && got != "true" {
				t.Errorf("withParentResource = %q, want true", got)
			} else if !wantParent {
				if _, exists := query["withParentResource"]; exists {
					t.Errorf("withParentResource must not be sent for %q", tc.wantType)
				}
			}
			if tc.wantParentID != "" {
				var parents []string
				if diags := state.Attachments[0].AttachResourceParentIds.ElementsAs(context.Background(), &parents, false); diags.HasError() || len(parents) != 1 || parents[0] != tc.wantParentID {
					t.Errorf("attach_resource_parent_ids = %v (diags %v), want [%s]", parents, diags, tc.wantParentID)
				}
			}
		})
	}
}

// TestUnitAliCloudApigPluginAttachmentDataSourceGatewayFilterWire covers the
// pure server-side gateway_id filter: the exact gatewayId key/value reaches
// the wire request and the returned identity is the requested gateway's
// attachment rather than the same-scope A item.
func TestUnitAliCloudApigPluginAttachmentDataSourceGatewayFilterWire(t *testing.T) {
	itemA := pluginAttachmentDataSourceUnitItem("pa-a", "pl-a", "gw-a", "env-a", "HttpApi", "api-a", "YQ==", true, "")
	itemB := pluginAttachmentDataSourceUnitItem("pa-b", "pl-b", "gw-b", "env-b", "HttpApi", "api-b", "Yg==", false, "")
	d, recorded, objType, schema := pluginAttachmentDataSourceUnitClient(t, func(request pluginAttachmentDataSourceUnitRequest) (int, string) {
		gateway := request.query.Get("gatewayId")
		result := make([]map[string]interface{}, 0)
		for _, item := range []map[string]interface{}{itemA, itemB} {
			info, _ := item["environmentInfo"].(map[string]interface{})
			gwInfo, _ := info["gatewayInfo"].(map[string]interface{})
			if gateway == "" || gwInfo["gatewayId"] == gateway {
				result = append(result, item)
			}
		}
		return http.StatusOK, pluginAttachmentDataSourceListBody(result)
	})
	state, detail := pluginAttachmentDataSourceUnitRead(t, d, schema(), objType(), map[string]string{"gateway_id": "gw-b"}, nil, false)
	if detail != "" {
		t.Fatalf("Read reported errors: %s", detail)
	}
	if got := strings.Join(pluginAttachmentDataSourceUnitResultIds(state), ","); got != "pa-b" {
		t.Fatalf("attachments = %s, want pa-b", got)
	}
	requests := recorded()
	if len(requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(requests))
	}
	if got := requests[0].query.Get("gatewayId"); got != "gw-b" {
		t.Errorf("gatewayId query = %q, want gw-b", got)
	}
	if state.Attachments[0].PluginId.ValueString() != "pl-b" || state.Attachments[0].Enable.ValueBool() {
		t.Errorf("selected item does not carry B attributes: plugin %q enable %v", state.Attachments[0].PluginId.ValueString(), state.Attachments[0].Enable.ValueBool())
	}
}
