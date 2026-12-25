package epg

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"testing"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	tfsdk "github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func epgUnitStringMapValue(attrType tftypes.Type, values map[string]string) tftypes.Value {
	items := make(map[string]tftypes.Value, len(values))
	for key, value := range values {
		items[key] = tftypes.NewValue(tftypes.String, value)
	}
	return tftypes.NewValue(attrType, items)
}

func epgUnitResourceWithClient(t *testing.T, cli *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewEgressProxyRuleGroupResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: cli}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", resp.Diagnostics)
	}
	return r
}

func TestUnitEpgCreateTagsBatching(t *testing.T) {
	for _, tagCount := range []int{20, 21} {
		t.Run(fmt.Sprintf("tags_%d", tagCount), func(t *testing.T) {
			ctx := context.Background()
			tags := make(map[string]string, tagCount)
			keys := make([]string, 0, tagCount)
			for i := 0; i < tagCount; i++ {
				key := fmt.Sprintf("k%02d", i)
				tags[key] = fmt.Sprintf("v%02d", i)
				keys = append(keys, key)
			}
			sort.Strings(keys)
			var (
				mu             sync.Mutex
				createKeys     []string
				remainderBatch [][]string
				getCalls       int32
			)
			const createdID = "eprg-unit-create"
			cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				epgUnitForm(t, r)
				switch r.Form.Get("Action") {
				case "CreateEgressProxyRuleGroup":
					if got := r.Form.Get("EgressProxyRuleGroupName"); got != "tf-unit" {
						t.Errorf("EgressProxyRuleGroupName = %q, want tf-unit", got)
					}
					serialized := epgUnitTagKeys(r.Form)
					if len(serialized) > tagBatchSize {
						t.Errorf("Create Tag entries = %d, want at most %d", len(serialized), tagBatchSize)
					}
					expectedCreateKeys := keys
					if len(expectedCreateKeys) > tagBatchSize {
						expectedCreateKeys = expectedCreateKeys[:tagBatchSize]
					}
					for i, key := range serialized {
						if key != expectedCreateKeys[i] {
							t.Errorf("Tag.%d.Key = %q, want sorted key %q", i+1, key, expectedCreateKeys[i])
						}
						if got := r.Form.Get(fmt.Sprintf("Tag.%d.Key", i+1)); got != key {
							t.Errorf("Tag.%d.Key = %q, want %q", i+1, got, key)
						}
						wantValue := tags[key]
						if got := r.Form.Get(fmt.Sprintf("Tag.%d.Value", i+1)); got != wantValue {
							t.Errorf("Tag.%d.Value for %q = %q, want %q", i+1, key, got, wantValue)
						}
					}
					mu.Lock()
					createKeys = append([]string(nil), serialized...)
					mu.Unlock()
					epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRuleGroupId": createdID})
				case "GetEgressProxyRuleGroupAttribute":
					atomic.AddInt32(&getCalls, 1)
					epgUnitWriteJSON(t, w, map[string]interface{}{
						"EgressProxyRuleGroupId":   createdID,
						"EgressProxyRuleGroupName": "tf-unit",
						"Description":              "tf-unit-desc",
						"Status":                   "Available",
						"CreateTime":               int64(1700000000000),
						"ResourceGroupId":          "rg-unit",
					})
				case "TagResources":
					if got := r.Form.Get("ResourceType"); got != ruleGroupResourceType {
						t.Errorf("ResourceType = %q, want %q", got, ruleGroupResourceType)
					}
					if got := r.Form.Get("ResourceId.1"); got != createdID {
						t.Errorf("ResourceId.1 = %q, want %q", got, createdID)
					}
					serialized := epgUnitTagKeys(r.Form)
					if len(serialized) > tagBatchSize {
						t.Errorf("TagResources batch = %d, want at most %d", len(serialized), tagBatchSize)
					}
					expectedRemainder := keys[tagBatchSize:]
					for i, key := range serialized {
						if key != expectedRemainder[i] {
							t.Errorf("Tag.%d.Key = %q, want remainder key %q", i+1, key, expectedRemainder[i])
						}
						if got := r.Form.Get(fmt.Sprintf("Tag.%d.Key", i+1)); got != key {
							t.Errorf("Tag.%d.Key = %q, want %q", i+1, got, key)
						}
						wantValue := tags[key]
						if got := r.Form.Get(fmt.Sprintf("Tag.%d.Value", i+1)); got != wantValue {
							t.Errorf("Tag.%d.Value for %q = %q, want %q", i+1, key, got, wantValue)
						}
					}
					mu.Lock()
					remainderBatch = append(remainderBatch, serialized)
					mu.Unlock()
					epgUnitWriteJSON(t, w, map[string]interface{}{"RequestId": "unit-tag-remainder"})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := epgUnitResourceWithClient(t, cli)
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			planOverrides := map[string]tftypes.Value{
				"egress_proxy_rule_group_name": tftypes.NewValue(tftypes.String, "tf-unit"),
				"description":                  tftypes.NewValue(tftypes.String, "tf-unit-desc"),
				"tags":                         epgUnitStringMapValue(objType.AttributeTypes["tags"], tags),
			}
			for _, name := range []string{"id", "egress_proxy_rule_group_id", "resource_group_id", "status", "create_time", "region_id"} {
				planOverrides[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
			}
			plan := epgUnitObjectValue(objType, planOverrides)
			config := epgUnitObjectValue(objType, map[string]tftypes.Value{
				"egress_proxy_rule_group_name": tftypes.NewValue(tftypes.String, "tf-unit"),
				"description":                  tftypes.NewValue(tftypes.String, "tf-unit-desc"),
				"tags":                         epgUnitStringMapValue(objType.AttributeTypes["tags"], tags),
			})
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: plan}}
			r.Create(ctx, fwresource.CreateRequest{
				Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: plan},
				Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: config},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
			}
			var state egressProxyRuleGroupModel
			if diags := resp.State.Get(ctx, &state); diags.HasError() {
				t.Fatalf("decode state: %v", diags)
			}
			if state.Id.ValueString() != createdID || state.EgressProxyRuleGroupId.ValueString() != createdID {
				t.Fatalf("state identity = (%q,%q), want %q", state.Id.ValueString(), state.EgressProxyRuleGroupId.ValueString(), createdID)
			}
			mu.Lock()
			gotCreate := append([]string(nil), createKeys...)
			gotRemainder := make([][]string, len(remainderBatch))
			for i := range remainderBatch {
				gotRemainder[i] = append([]string(nil), remainderBatch[i]...)
			}
			mu.Unlock()
			wantCreate := keys
			if len(wantCreate) > tagBatchSize {
				wantCreate = wantCreate[:tagBatchSize]
			}
			if fmt.Sprint(gotCreate) != fmt.Sprint(wantCreate) {
				t.Fatalf("Create Tag keys = %v, want first %d sorted keys %v", gotCreate, len(wantCreate), wantCreate)
			}
			if tagCount > tagBatchSize {
				wantRemainder := keys[tagBatchSize:]
				if len(gotRemainder) != 1 || fmt.Sprint(gotRemainder[0]) != fmt.Sprint(wantRemainder) {
					t.Fatalf("remainder TagResources batches = %v, want exactly %v", gotRemainder, wantRemainder)
				}
			} else if len(gotRemainder) != 0 {
				t.Fatalf("remainder TagResources batches = %v, want none", gotRemainder)
			}
			if got := atomic.LoadInt32(&getCalls); got == 0 {
				t.Fatal("Create never read the created rule group")
			}
			t.Logf("EPG_WIRE_EVIDENCE create_tags tags=%d createTagKeys=%d remainderBatches=%v id=%s", tagCount, len(gotCreate), gotRemainder, createdID)
		})
	}
}

func TestUnitEpgUpdateClearUnbindWire(t *testing.T) {
	ctx := context.Background()
	const (
		id     = "eprg-unit-clear"
		name   = "tf-unit-clear"
		oldDsc = "old-description"
		oldIP  = "epp-unit-1"
	)
	var (
		mu              sync.Mutex
		updateCalls     int
		descriptionSeen bool
		ipPoolSeen      bool
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "UpdateEgressProxyRuleGroupAttribute":
			mu.Lock()
			updateCalls++
			mu.Unlock()
			if got := r.Form.Get("EgressProxyRuleGroupId"); got != id {
				t.Errorf("EgressProxyRuleGroupId = %q, want %q", got, id)
			}
			if got := r.Form.Get("EgressProxyRuleGroupName"); got != name {
				t.Errorf("EgressProxyRuleGroupName = %q, want %q", got, name)
			}
			values, ok := r.Form["Description"]
			if !ok || len(values) != 1 || values[0] != "" {
				t.Errorf("Description serialized values = %v (present=%v), want a single empty string", values, ok)
			} else {
				descriptionSeen = true
			}
			values, ok = r.Form["EgressProxyIpPoolId"]
			if !ok || len(values) != 1 || values[0] != "" {
				t.Errorf("EgressProxyIpPoolId serialized values = %v (present=%v), want a single empty string", values, ok)
			} else {
				ipPoolSeen = true
			}
			if got := r.Form.Get("ClientToken"); got == "" {
				t.Errorf("ClientToken must be sent")
			}
			epgUnitWriteJSON(t, w, map[string]interface{}{"RequestId": "unit-update"})
		case "GetEgressProxyRuleGroupAttribute":
			epgUnitWriteJSON(t, w, map[string]interface{}{
				"EgressProxyRuleGroupId":   id,
				"EgressProxyRuleGroupName": name,
				"Description":              "",
				"EgressProxyIpPoolId":      "",
				"Status":                   "Available",
				"CreateTime":               int64(1700000000000),
				"ResourceGroupId":          "rg-unit",
				"Tags":                     []interface{}{},
			})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitResourceWithClient(t, cli)
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	stateRaw := epgUnitObjectValue(objType, map[string]tftypes.Value{
		"id":                           tftypes.NewValue(tftypes.String, id),
		"egress_proxy_rule_group_id":   tftypes.NewValue(tftypes.String, id),
		"egress_proxy_rule_group_name": tftypes.NewValue(tftypes.String, name),
		"description":                  tftypes.NewValue(tftypes.String, oldDsc),
		"egress_proxy_ip_pool_id":      tftypes.NewValue(tftypes.String, oldIP),
		"resource_group_id":            tftypes.NewValue(tftypes.String, "rg-unit"),
		"status":                       tftypes.NewValue(tftypes.String, "Available"),
		"create_time":                  tftypes.NewValue(tftypes.String, "2023-11-14T22:13:20Z"),
		"region_id":                    tftypes.NewValue(tftypes.String, "cn-hangzhou"),
	})
	planRaw := epgUnitObjectValue(objType, map[string]tftypes.Value{
		"id":                           tftypes.NewValue(tftypes.String, id),
		"egress_proxy_rule_group_id":   tftypes.NewValue(objType.AttributeTypes["egress_proxy_rule_group_id"], tftypes.UnknownValue),
		"egress_proxy_rule_group_name": tftypes.NewValue(tftypes.String, name),
		"resource_group_id":            tftypes.NewValue(objType.AttributeTypes["resource_group_id"], tftypes.UnknownValue),
		"status":                       tftypes.NewValue(objType.AttributeTypes["status"], tftypes.UnknownValue),
		"create_time":                  tftypes.NewValue(objType.AttributeTypes["create_time"], tftypes.UnknownValue),
		"region_id":                    tftypes.NewValue(objType.AttributeTypes["region_id"], tftypes.UnknownValue),
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Update(ctx, fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
	}
	mu.Lock()
	calls := updateCalls
	mu.Unlock()
	if calls != 1 {
		t.Fatalf("UpdateEgressProxyRuleGroupAttribute calls = %d, want 1", calls)
	}
	if !descriptionSeen || !ipPoolSeen {
		t.Fatalf("clear/unbind wire fields missing: Description=%v EgressProxyIpPoolId=%v", descriptionSeen, ipPoolSeen)
	}
	var state egressProxyRuleGroupModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if !state.Description.IsNull() || !state.EgressProxyIpPoolId.IsNull() {
		t.Fatalf("state clear/unbind = (description=%v, ipPool=%v), want null", state.Description, state.EgressProxyIpPoolId)
	}
	if state.Id.ValueString() != id {
		t.Fatalf("state id = %q, want %q", state.Id.ValueString(), id)
	}
	t.Logf("EPG_WIRE_EVIDENCE update_clear_unbind Description=\"\" EgressProxyIpPoolId=\"\" EgressProxyRuleGroupId=%s response[Description=\"\" EgressProxyIpPoolId=\"\" Status=Available] state[description=null ipPool=null]", id)
}
