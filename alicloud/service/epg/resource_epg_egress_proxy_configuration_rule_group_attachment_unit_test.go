package epg

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitAttachmentReconcileDelayedVisibility(t *testing.T) {
	originalTimeout, originalDelay, originalPoll := attachmentReconcileTimeout, attachmentReconcileDelay, attachmentReconcilePoll
	t.Cleanup(func() {
		attachmentReconcileTimeout, attachmentReconcileDelay, attachmentReconcilePoll = originalTimeout, originalDelay, originalPoll
	})
	attachmentReconcileTimeout = 5 * time.Second
	attachmentReconcileDelay = 5 * time.Millisecond
	attachmentReconcilePoll = 5 * time.Millisecond

	var mu sync.Mutex
	getCalls, attachCalls := 0, 0
	wireClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			return
		}
		switch r.Form.Get("Action") {
		case "GetEgressProxyConfigurationAttribute":
			mu.Lock()
			getCalls++
			call := getCalls
			mu.Unlock()
			switch call {
			case 1:
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId":  "get-1",
					"Status":     "Available",
					"RuleGroups": []interface{}{},
				})
			case 2:
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId":  "get-2",
					"Status":     "Configuring",
					"RuleGroups": []interface{}{},
				})
			case 3:
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId": "get-3",
					"Status":    "Configuring",
					"RuleGroups": []interface{}{
						map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
					},
				})
			default:
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId": "get-4",
					"Status":    "Available",
					"RuleGroups": []interface{}{
						map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
					},
				})
			}
		case "AttachEgressProxyRuleGroupsToConfiguration":
			mu.Lock()
			attachCalls++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not-json"))
		default:
			epgUnitWriteJSON(t, w, map[string]interface{}{"RequestId": "other"})
		}
	})

	resp := runAttachmentCreateForUnit(context.Background(), t, wireClient)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must reconcile the delayed asynchronous attach, got: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Create must keep the recovered attachment identity")
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading recovered state id: %v", diags)
	}
	if got := id.ValueString(); got != "epg-cfg-1:epg-rg-1" {
		t.Fatalf("state id = %q, want epg-cfg-1:epg-rg-1", got)
	}
	var priority types.Int64
	if diags := resp.State.GetAttribute(context.Background(), path.Root("priority"), &priority); diags.HasError() {
		t.Fatalf("reading recovered state priority: %v", diags)
	}
	if got := priority.ValueInt64(); got != 100 {
		t.Fatalf("state priority = %d, want 100", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if getCalls != 4 {
		t.Fatalf("Get calls = %d, want 4 (pre-check plus three reconciliation probes)", getCalls)
	}
	if attachCalls != 1 {
		t.Fatalf("Attach calls = %d, want 1", attachCalls)
	}
}

func TestUnitAttachmentReconcileUnconfirmedKeepsIdentity(t *testing.T) {
	originalTimeout, originalDelay, originalPoll := attachmentReconcileTimeout, attachmentReconcileDelay, attachmentReconcilePoll
	t.Cleanup(func() {
		attachmentReconcileTimeout, attachmentReconcileDelay, attachmentReconcilePoll = originalTimeout, originalDelay, originalPoll
	})
	attachmentReconcileTimeout = 80 * time.Millisecond
	attachmentReconcileDelay = 5 * time.Millisecond
	attachmentReconcilePoll = 5 * time.Millisecond

	var mu sync.Mutex
	getCalls := 0
	wireClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			return
		}
		switch r.Form.Get("Action") {
		case "GetEgressProxyConfigurationAttribute":
			mu.Lock()
			getCalls++
			mu.Unlock()
			epgUnitWriteJSON(t, w, map[string]interface{}{
				"RequestId":  "get",
				"Status":     "Available",
				"RuleGroups": []interface{}{},
			})
		case "AttachEgressProxyRuleGroupsToConfiguration":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not-json"))
		default:
			epgUnitWriteJSON(t, w, map[string]interface{}{"RequestId": "other"})
		}
	})

	resp := runAttachmentCreateForUnit(context.Background(), t, wireClient)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must report an unconfirmed attach outcome")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "stayed unknown") || !strings.Contains(detail, "tentative identity epg-cfg-1:epg-rg-1 is kept") {
		t.Fatalf("unconfirmed reconciliation detail = %q", detail)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Create must keep the tentative identity when the attach outcome stays unconfirmed")
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading tentative state id: %v", diags)
	}
	if got := id.ValueString(); got != "epg-cfg-1:epg-rg-1" {
		t.Fatalf("tentative state id = %q, want epg-cfg-1:epg-rg-1", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if getCalls < 2 {
		t.Fatalf("Get calls = %d, want at least 2 (pre-check plus reconciliation polls)", getCalls)
	}
}

func runAttachmentCreateForUnit(ctx context.Context, t *testing.T, wireClient *tfclient.AliyunClient) *fwresource.CreateResponse {
	t.Helper()
	r := NewEgressProxyConfigurationRuleGroupAttachmentResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: wireClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
	}
	planValues["egress_proxy_configuration_id"] = tftypes.NewValue(tftypes.String, "epg-cfg-1")
	planValues["egress_proxy_rule_group_id"] = tftypes.NewValue(tftypes.String, "epg-rg-1")
	planValues["priority"] = tftypes.NewValue(tftypes.Number, int64(100))
	planRaw := tftypes.NewValue(objectType, planValues)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw}}, resp)
	return resp
}

func TestUnitAttachmentReconcileDefersMismatchUntilConverged(t *testing.T) {
	originalTimeout, originalDelay, originalPoll := attachmentReconcileTimeout, attachmentReconcileDelay, attachmentReconcilePoll
	t.Cleanup(func() {
		attachmentReconcileTimeout, attachmentReconcileDelay, attachmentReconcilePoll = originalTimeout, originalDelay, originalPoll
	})
	attachmentReconcileTimeout = 5 * time.Second
	attachmentReconcileDelay = 5 * time.Millisecond
	attachmentReconcilePoll = 5 * time.Millisecond

	var mu sync.Mutex
	getCalls := 0
	wireClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			return
		}
		switch r.Form.Get("Action") {
		case "GetEgressProxyConfigurationAttribute":
			mu.Lock()
			getCalls++
			call := getCalls
			mu.Unlock()
			switch call {
			case 1:
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId":  "get-1",
					"Status":     "Available",
					"RuleGroups": []interface{}{},
				})
			case 2:
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId": "get-2",
					"Status":    "Configuring",
					"RuleGroups": []interface{}{
						map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 300},
					},
				})
			case 3:
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId": "get-3",
					"Status":    "Configuring",
					"RuleGroups": []interface{}{
						map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
					},
				})
			default:
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId": "get-4",
					"Status":    "Available",
					"RuleGroups": []interface{}{
						map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
					},
				})
			}
		case "AttachEgressProxyRuleGroupsToConfiguration":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not-json"))
		default:
			epgUnitWriteJSON(t, w, map[string]interface{}{"RequestId": "other"})
		}
	})

	resp := runAttachmentCreateForUnit(context.Background(), t, wireClient)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must ignore a differing priority observed while the configuration is Configuring, got: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Create must keep the converged attachment identity")
	}
	var priority types.Int64
	if diags := resp.State.GetAttribute(context.Background(), path.Root("priority"), &priority); diags.HasError() {
		t.Fatalf("reading converged state priority: %v", diags)
	}
	if got := priority.ValueInt64(); got != 100 {
		t.Fatalf("state priority = %d, want 100", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if getCalls != 4 {
		t.Fatalf("Get calls = %d, want 4 (pre-check plus three reconciliation probes)", getCalls)
	}
}

func TestUnitAttachmentReconcileMismatchNotDiscardedBeforeConvergence(t *testing.T) {
	originalTimeout, originalDelay, originalPoll := attachmentReconcileTimeout, attachmentReconcileDelay, attachmentReconcilePoll
	t.Cleanup(func() {
		attachmentReconcileTimeout, attachmentReconcileDelay, attachmentReconcilePoll = originalTimeout, originalDelay, originalPoll
	})
	attachmentReconcileTimeout = 80 * time.Millisecond
	attachmentReconcileDelay = 5 * time.Millisecond
	attachmentReconcilePoll = 5 * time.Millisecond

	var mu sync.Mutex
	getCalls := 0
	wireClient := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			return
		}
		switch r.Form.Get("Action") {
		case "GetEgressProxyConfigurationAttribute":
			mu.Lock()
			getCalls++
			call := getCalls
			mu.Unlock()
			if call == 1 {
				epgUnitWriteJSON(t, w, map[string]interface{}{
					"RequestId":  "get-1",
					"Status":     "Available",
					"RuleGroups": []interface{}{},
				})
				return
			}
			epgUnitWriteJSON(t, w, map[string]interface{}{
				"RequestId": "get-probe",
				"Status":    "Configuring",
				"RuleGroups": []interface{}{
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 300},
				},
			})
		case "AttachEgressProxyRuleGroupsToConfiguration":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not-json"))
		default:
			epgUnitWriteJSON(t, w, map[string]interface{}{"RequestId": "other"})
		}
	})

	resp := runAttachmentCreateForUnit(context.Background(), t, wireClient)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must report an unconfirmed attach outcome when Configuring never converges")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "stayed unknown") || !strings.Contains(detail, "tentative identity epg-cfg-1:epg-rg-1 is kept") {
		t.Fatalf("unconfirmed reconciliation detail = %q", detail)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Create must not discard the tentative identity before the configuration converges")
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading tentative state id: %v", diags)
	}
	if got := id.ValueString(); got != "epg-cfg-1:epg-rg-1" {
		t.Fatalf("tentative state id = %q, want epg-cfg-1:epg-rg-1", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if getCalls < 2 {
		t.Fatalf("Get calls = %d, want at least 2 (pre-check plus reconciliation polls)", getCalls)
	}
}
