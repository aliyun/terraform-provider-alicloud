package epg

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	tfsdk "github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func epgUnitStringListValue(attrType tftypes.Type, values []string) tftypes.Value {
	items := make([]tftypes.Value, len(values))
	for i, value := range values {
		items[i] = tftypes.NewValue(tftypes.String, value)
	}
	return tftypes.NewValue(attrType, items)
}

func epgUnitDataSourceWithClient(t *testing.T, cli *tfclient.AliyunClient) fwdatasource.DataSource {
	t.Helper()
	ds := NewEgressProxyRuleGroupsDataSource()
	configurable, ok := ds.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", ds)
	}
	var resp fwdatasource.ConfigureResponse
	configurable.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: cli}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", resp.Diagnostics)
	}
	return ds
}

func TestUnitEpgDataSourceFilterBatchWire(t *testing.T) {
	ctx := context.Background()
	ids := make([]string, 0, 21)
	ids = append(ids, "eprg-target")
	for i := 1; i <= 20; i++ {
		ids = append(ids, fmt.Sprintf("eprg-extra-%02d", i))
	}
	var (
		requests int32
		mu       sync.Mutex
		batch1   []string
		batch2   []string
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		if got := r.Form.Get("Action"); got != "ListEgressProxyRuleGroups" {
			t.Errorf("Action = %q, want ListEgressProxyRuleGroups", got)
		}
		if got := r.Form.Get("Version"); got != apiVersion {
			t.Errorf("Version = %q, want %q", got, apiVersion)
		}
		if got := r.Form.Get("MaxResults"); got != fmt.Sprint(listPageSize) {
			t.Errorf("MaxResults = %q, want %d", got, listPageSize)
		}
		if got := r.Form.Get("EgressProxyRuleGroupNames.1"); got != "target-name" {
			t.Errorf("EgressProxyRuleGroupNames.1 = %q, want target-name", got)
		}
		if _, present := r.Form["EgressProxyRuleGroupNames.2"]; present {
			t.Errorf("EgressProxyRuleGroupNames.2 must not be sent")
		}
		if got := r.Form.Get("Status"); got != "Available" {
			t.Errorf("Status = %q, want Available", got)
		}
		chunkCount := epgUnitIndexedFieldCount(r.Form, "EgressProxyRuleGroupIds.", "")
		if chunkCount > 20 {
			t.Errorf("EgressProxyRuleGroupIds batch = %d, want at most 20", chunkCount)
		}
		chunk := make([]string, 0, chunkCount)
		for i := 1; i <= chunkCount; i++ {
			chunk = append(chunk, r.Form.Get(fmt.Sprintf("EgressProxyRuleGroupIds.%d", i)))
		}
		requestNumber := atomic.AddInt32(&requests, 1)
		mu.Lock()
		switch requestNumber {
		case 1:
			batch1 = append([]string(nil), chunk...)
		case 2:
			batch2 = append([]string(nil), chunk...)
		}
		mu.Unlock()
		switch requestNumber {
		case 1:
			epgUnitWriteJSON(t, w, map[string]interface{}{
				"EgressProxyRuleGroups": []interface{}{
					map[string]interface{}{
						"EgressProxyRuleGroupId":   "eprg-target",
						"EgressProxyRuleGroupName": "target-name",
						"Description":              "",
						"EgressProxyIpPoolId":      "",
						"Status":                   "Available",
						"CreateTime":               int64(1700000000000),
						"ResourceGroupId":          "rg-unit",
						"Tags":                     []interface{}{map[string]interface{}{"Key": "Env", "Value": "unit"}},
					},
					map[string]interface{}{
						"EgressProxyRuleGroupId":   "eprg-extra-01",
						"EgressProxyRuleGroupName": "other-name",
						"Status":                   "Available",
					},
				},
			})
		case 2:
			epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRuleGroups": []interface{}{}})
		default:
			t.Errorf("unexpected third List request with %d ids", chunkCount)
			epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRuleGroups": []interface{}{}})
		}
	})
	ds := epgUnitDataSourceWithClient(t, cli)
	var schemaResp fwdatasource.SchemaResponse
	ds.Schema(ctx, fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	config := epgUnitObjectValue(objType, map[string]tftypes.Value{
		"ids":    epgUnitStringListValue(objType.AttributeTypes["ids"], ids),
		"name":   tftypes.NewValue(tftypes.String, "target-name"),
		"status": tftypes.NewValue(tftypes.String, "Available"),
	})
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, nil)}}
	ds.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: config}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("List requests = %d, want 2 (20 + 1 batches)", got)
	}
	mu.Lock()
	gotBatch1 := append([]string(nil), batch1...)
	gotBatch2 := append([]string(nil), batch2...)
	mu.Unlock()
	if len(gotBatch1) != 20 || gotBatch1[0] != "eprg-target" || gotBatch1[19] != "eprg-extra-19" {
		t.Fatalf("first batch = %v, want 20 ids starting eprg-target and ending eprg-extra-19", gotBatch1)
	}
	if len(gotBatch2) != 1 || gotBatch2[0] != "eprg-extra-20" {
		t.Fatalf("second batch = %v, want the single 21st id eprg-extra-20", gotBatch2)
	}
	var state egressProxyRuleGroupsModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	var gotIds []string
	if diags := state.Ids.ElementsAs(ctx, &gotIds, false); diags.HasError() {
		t.Fatalf("decode state ids: %v", diags)
	}
	if fmt.Sprint(gotIds) != "[eprg-target]" {
		t.Fatalf("state ids = %v, want [eprg-target]", gotIds)
	}
	if len(state.RuleGroups) != 1 {
		t.Fatalf("state rule_groups = %d, want 1", len(state.RuleGroups))
	}
	group := state.RuleGroups[0]
	if group.Id.ValueString() != "eprg-target" || group.EgressProxyRuleGroupId.ValueString() != "eprg-target" {
		t.Fatalf("state group identity = (%q,%q), want eprg-target", group.Id.ValueString(), group.EgressProxyRuleGroupId.ValueString())
	}
	if group.EgressProxyRuleGroupName.ValueString() != "target-name" || group.Status.ValueString() != "Available" {
		t.Fatalf("state group name/status = (%q,%q)", group.EgressProxyRuleGroupName.ValueString(), group.Status.ValueString())
	}
	if group.Description.IsNull() || group.Description.ValueString() != "" || group.EgressProxyIpPoolId.IsNull() || group.EgressProxyIpPoolId.ValueString() != "" {
		t.Fatalf("state group cleared fields = (description=%v, ipPool=%v), want known empty strings", group.Description, group.EgressProxyIpPoolId)
	}
	if group.CreateTime.ValueString() != "2023-11-14T22:13:20Z" {
		t.Fatalf("state group create_time = %q, want 2023-11-14T22:13:20Z", group.CreateTime.ValueString())
	}
	if group.ResourceGroupId.ValueString() != "rg-unit" {
		t.Fatalf("state group resource_group_id = %q, want rg-unit", group.ResourceGroupId.ValueString())
	}
	var tagValues map[string]string
	if diags := group.Tags.ElementsAs(ctx, &tagValues, false); diags.HasError() {
		t.Fatalf("decode state tags: %v", diags)
	}
	if len(tagValues) != 1 || tagValues["Env"] != "unit" {
		t.Fatalf("state group tags = %v, want Env=unit", tagValues)
	}
	t.Logf("EPG_WIRE_EVIDENCE data_source_filter_batch firstBatchIds=%d first=%s last=%s secondBatch=%v EgressProxyRuleGroupNames.1=target-name Status=Available returnedIds=%v Description=\"\" EgressProxyIpPoolId=\"\" ResourceGroupId=rg-unit Tags.Env=unit", len(gotBatch1), gotBatch1[0], gotBatch1[len(gotBatch1)-1], gotBatch2, gotIds)
}

func TestUnitEpgDataSourceLaterPageHitAndExhaustiveNoMatch(t *testing.T) {
	const regex = "^target-name$"
	newConfig := func(objType tftypes.Object) tftypes.Value {
		return epgUnitObjectValue(objType, map[string]tftypes.Value{
			"name_regex": tftypes.NewValue(tftypes.String, regex),
		})
	}
	newSchema := func(t *testing.T, ds fwdatasource.DataSource) (fwdatasource.SchemaResponse, tftypes.Object) {
		t.Helper()
		var schemaResp fwdatasource.SchemaResponse
		ds.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
		if schemaResp.Diagnostics.HasError() {
			t.Fatalf("build schema: %v", schemaResp.Diagnostics)
		}
		objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
		if !ok {
			t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
		}
		return schemaResp, objType
	}
	cases := []struct {
		name         string
		pages        []map[string]interface{}
		wantRequests int
		wantIds      []string
		wantGroups   int
	}{
		{
			name: "hit_on_later_page",
			pages: []map[string]interface{}{
				{
					"NextToken": "page-2",
					"EgressProxyRuleGroups": []interface{}{map[string]interface{}{
						"EgressProxyRuleGroupId":   "eprg-other-1",
						"EgressProxyRuleGroupName": "other-name",
						"Status":                   "Available",
					}},
				},
				{
					"EgressProxyRuleGroups": []interface{}{map[string]interface{}{
						"EgressProxyRuleGroupId":   "eprg-target",
						"EgressProxyRuleGroupName": "target-name",
						"Description":              "",
						"EgressProxyIpPoolId":      "",
						"Status":                   "Available",
						"CreateTime":               int64(1700000000000),
						"ResourceGroupId":          "rg-unit",
						"Tags":                     []interface{}{map[string]interface{}{"Key": "Env", "Value": "unit"}},
					}},
				},
			},
			wantRequests: 2,
			wantIds:      []string{"eprg-target"},
			wantGroups:   1,
		},
		{
			name: "no_match_after_full_traversal",
			pages: []map[string]interface{}{
				{
					"NextToken": "page-2",
					"EgressProxyRuleGroups": []interface{}{map[string]interface{}{
						"EgressProxyRuleGroupId":   "eprg-other-1",
						"EgressProxyRuleGroupName": "other-name",
						"Status":                   "Available",
					}},
				},
				{
					"EgressProxyRuleGroups": []interface{}{map[string]interface{}{
						"EgressProxyRuleGroupId":   "eprg-other-2",
						"EgressProxyRuleGroupName": "another-name",
						"Status":                   "Available",
					}},
				},
			},
			wantRequests: 2,
			wantIds:      []string{},
			wantGroups:   0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			var requests int32
			cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				epgUnitForm(t, r)
				if got := r.Form.Get("Action"); got != "ListEgressProxyRuleGroups" {
					t.Errorf("Action = %q, want ListEgressProxyRuleGroups", got)
				}
				if got := r.Form.Get("Version"); got != apiVersion {
					t.Errorf("Version = %q, want %q", got, apiVersion)
				}
				if got := r.Form.Get("MaxResults"); got != fmt.Sprint(listPageSize) {
					t.Errorf("MaxResults = %q, want %d", got, listPageSize)
				}
				index := atomic.AddInt32(&requests, 1)
				if index > 1 {
					if got := r.Form.Get("NextToken"); got != "page-2" {
						t.Errorf("NextToken on later page = %q, want page-2", got)
					}
				}
				if int(index) > len(tc.pages) {
					t.Errorf("unexpected extra List request %d", index)
					epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRuleGroups": []interface{}{}})
					return
				}
				epgUnitWriteJSON(t, w, tc.pages[index-1])
			})
			ds := epgUnitDataSourceWithClient(t, cli)
			schemaResp, objType := newSchema(t, ds)
			config := newConfig(objType)
			resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, nil)}}
			ds.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: config}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
			}
			var state egressProxyRuleGroupsModel
			if diags := resp.State.Get(ctx, &state); diags.HasError() {
				t.Fatalf("decode state: %v", diags)
			}
			var gotIds []string
			if diags := state.Ids.ElementsAs(ctx, &gotIds, false); diags.HasError() {
				t.Fatalf("decode ids: %v", diags)
			}
			if fmt.Sprint(gotIds) != fmt.Sprint(tc.wantIds) {
				t.Fatalf("state ids = %v, want %v", gotIds, tc.wantIds)
			}
			if len(state.RuleGroups) != tc.wantGroups {
				t.Fatalf("state rule_groups = %d, want %d", len(state.RuleGroups), tc.wantGroups)
			}
			if got := atomic.LoadInt32(&requests); int(got) != tc.wantRequests {
				t.Fatalf("List requests = %d, want %d (all pages traversed)", got, tc.wantRequests)
			}
			if tc.wantGroups == 1 && state.RuleGroups[0].Id.ValueString() != "eprg-target" {
				t.Fatalf("later-page target id = %q, want eprg-target", state.RuleGroups[0].Id.ValueString())
			}
		})
	}
}
