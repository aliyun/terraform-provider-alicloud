package esa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	fwproviderschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestUnitRoutineEnvironmentVariablesToAPIRejectsUnresolvedValues(t *testing.T) {
	objectType := types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes}
	validObject := types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
		"type": types.StringValue("plain_text"), "value": types.StringValue("bar"),
	})
	for _, test := range []struct {
		name  string
		value types.Map
	}{
		{name: "null map", value: types.MapNull(objectType)},
		{name: "unknown map", value: types.MapUnknown(objectType)},
		{name: "unknown element", value: types.MapValueMust(objectType, map[string]attr.Value{"FOO": types.ObjectUnknown(routineEnvironmentVariablesItemAttrTypes)})},
		{name: "null element", value: types.MapValueMust(objectType, map[string]attr.Value{"FOO": types.ObjectNull(routineEnvironmentVariablesItemAttrTypes)})},
		{name: "unknown type", value: types.MapValueMust(objectType, map[string]attr.Value{"FOO": types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
			"type": types.StringUnknown(), "value": types.StringValue("bar"),
		})})},
		{name: "unknown value", value: types.MapValueMust(objectType, map[string]attr.Value{"FOO": types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
			"type": types.StringValue("plain_text"), "value": types.StringUnknown(),
		})})},
		{name: "null value", value: types.MapValueMust(objectType, map[string]attr.Value{"FOO": types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
			"type": types.StringValue("plain_text"), "value": types.StringNull(),
		})})},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := routineEnvironmentVariablesToAPI(test.value); err == nil || !strings.Contains(err.Error(), "environment_variables") {
				t.Fatalf("unexpected conversion error: %v", err)
			}
		})
	}
	got, err := routineEnvironmentVariablesToAPI(types.MapValueMust(objectType, map[string]attr.Value{"FOO": validObject}))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("converted map = %#v, want %#v", got, want)
	}
}

func TestUnitRoutineEnvironmentVariablesNestedUnknownRejectedBeforeRequests(t *testing.T) {
	objectType := types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes}
	for _, test := range []struct {
		name  string
		value attr.Value
	}{
		{name: "unknown element", value: types.ObjectUnknown(routineEnvironmentVariablesItemAttrTypes)},
		{name: "unknown type", value: types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
			"type": types.StringUnknown(), "value": types.StringValue("bar"),
		})},
		{name: "unknown value", value: types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
			"type": types.StringValue("plain_text"), "value": types.StringUnknown(),
		})},
	} {
		for _, operation := range []string{"create", "update"} {
			t.Run(operation+"/"+test.name, func(t *testing.T) {
				client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedRequest"})
				})
				r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
				plannedMap := types.MapValueMust(objectType, map[string]attr.Value{"FOO": test.value})
				planRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, plannedMap))
				switch operation {
				case "create":
					resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(rawType, nil)}}
					r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}, &resp)
					if !resp.Diagnostics.HasError() {
						t.Fatal("nested unknown value was accepted")
					}
				case "update":
					stateRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(map[string]string{"OLD": "old"})))
					resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
					r.Update(context.Background(), fwresource.UpdateRequest{
						Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}, State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
					}, &resp)
					if !resp.Diagnostics.HasError() {
						t.Fatal("nested unknown value was accepted")
					}
				}
				if got := atomic.LoadInt32(requests); got != 0 {
					t.Fatalf("nested unknown value reached %d cloud requests", got)
				}
			})
		}
	}
}

func TestUnitRoutineEnvironmentVariablesNullAndOmittedLifecycle(t *testing.T) {
	objectType := types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes}
	for _, operation := range []string{"create", "update"} {
		for _, kind := range []string{"null", "unknown"} {
			t.Run(operation+"/"+kind, func(t *testing.T) {
				client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Form.Get("Action") != "ListRoutineEnvironmentVariables" {
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedWrite"})
						return
					}
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
						"EnvironmentVariables": map[string]interface{}{
							"LIVE":   map[string]interface{}{"Type": "plain_text", "Value": "from-api"},
							"SECRET": map[string]interface{}{"Type": "secret_text", "Value": "masked"},
						},
						"TotalCount": 2,
					})
				})
				r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
				plannedMap := types.MapNull(objectType)
				if kind == "unknown" {
					plannedMap = types.MapUnknown(objectType)
				}
				planRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, plannedMap))
				var respState *tfsdk.State
				if operation == "create" {
					resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(rawType, nil)}}
					r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}, &resp)
					if resp.Diagnostics.HasError() {
						t.Fatalf("Create diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics))
					}
					respState = &resp.State
				} else {
					prior := types.MapValueMust(objectType, map[string]attr.Value{
						"SECRET": types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
							"type": types.StringValue("secret_text"), "value": types.StringValue("keep-secret"),
						}),
					})
					stateRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, prior))
					resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
					r.Update(context.Background(), fwresource.UpdateRequest{
						Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}, State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
					}, &resp)
					if resp.Diagnostics.HasError() {
						t.Fatalf("Update diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics))
					}
					respState = &resp.State
				}
				var model routineEnvironmentVariablesResourceModel
				if diags := respState.Get(context.Background(), &model); diags.HasError() {
					t.Fatalf("reading state: %s", routineEnvironmentVariablesUnitDiagnostics(diags))
				}
				if model.Count.ValueInt64() != 2 || model.EnvironmentVariables.IsUnknown() || model.EnvironmentVariables.IsNull() {
					t.Fatalf("unexpected adopted state: count=%s map=%v", model.Count.String(), model.EnvironmentVariables)
				}
				live := model.EnvironmentVariables.Elements()["LIVE"].(types.Object).Attributes()
				if live["value"].(types.String).ValueString() != "from-api" {
					t.Fatalf("live value = %v", live["value"])
				}
				secret := model.EnvironmentVariables.Elements()["SECRET"].(types.Object).Attributes()["value"].(types.String).ValueString()
				wantSecret := "masked"
				if operation == "update" {
					wantSecret = "keep-secret"
				}
				if secret != wantSecret {
					t.Fatalf("secret value = %q, want %q", secret, wantSecret)
				}
				if got := atomic.LoadInt32(requests); got != 1 {
					t.Fatalf("requests = %d, want one List and no writes", got)
				}
			})
		}
	}
}

func TestUnitRoutineEnvironmentVariablesKnownWritesReadConverge(t *testing.T) {
	for _, operation := range []string{"create", "update"} {
		t.Run(operation, func(t *testing.T) {
			var actions []string
			client, _ := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				actions = append(actions, action)
				switch action {
				case "SetRoutineEnvironmentVariables":
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"SetKeys": []string{"FOO"}})
				case "ListRoutineEnvironmentVariables":
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
						"EnvironmentVariables": map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "live"}},
						"TotalCount":           1,
					})
				default:
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
				}
			})
			r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
			planRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(map[string]string{"FOO": "planned"})))
			var respState *tfsdk.State
			if operation == "create" {
				resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(rawType, nil)}}
				r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}, &resp)
				if resp.Diagnostics.HasError() {
					t.Fatalf("Create diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics))
				}
				respState = &resp.State
			} else {
				stateRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(map[string]string{"FOO": "old"})))
				resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
				r.Update(context.Background(), fwresource.UpdateRequest{
					Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}, State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
				}, &resp)
				if resp.Diagnostics.HasError() {
					t.Fatalf("Update diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics))
				}
				respState = &resp.State
			}
			var model routineEnvironmentVariablesResourceModel
			if diags := respState.Get(context.Background(), &model); diags.HasError() {
				t.Fatalf("reading state: %s", routineEnvironmentVariablesUnitDiagnostics(diags))
			}
			value := model.EnvironmentVariables.Elements()["FOO"].(types.Object).Attributes()["value"].(types.String).ValueString()
			if value != "live" || model.Count.ValueInt64() != 1 {
				t.Fatalf("state did not converge from Read: value=%q count=%d", value, model.Count.ValueInt64())
			}
			wantActions := "[ListRoutineEnvironmentVariables SetRoutineEnvironmentVariables ListRoutineEnvironmentVariables]"
			if fmt.Sprint(actions) != wantActions {
				t.Fatalf("actions = %v, want %s", actions, wantActions)
			}
		})
	}
}

func TestUnitRoutineEnvironmentVariablesKnownMapsReconcileLiveVariables(t *testing.T) {
	for _, operation := range []string{"create", "update"} {
		for _, test := range []struct {
			name        string
			initial     map[string]string
			planned     map[string]string
			wantDeleted []string
		}{
			{
				name:        "extra and overlapping keys",
				initial:     map[string]string{"EXTRA": "outside", "FOO": "old"},
				planned:     map[string]string{"FOO": "new", "BAR": "bar"},
				wantDeleted: []string{"EXTRA"},
			},
			{
				name:        "empty plan removes all existing keys",
				initial:     map[string]string{"EXTRA": "outside", "FOO": "old"},
				planned:     map[string]string{},
				wantDeleted: []string{"EXTRA", "FOO"},
			},
			{
				name:    "no extra keys",
				initial: map[string]string{"FOO": "old"},
				planned: map[string]string{"FOO": "new"},
			},
		} {
			t.Run(operation+"/"+test.name, func(t *testing.T) {
				current := map[string]interface{}{}
				for key, value := range test.initial {
					current[key] = map[string]interface{}{"Type": "plain_text", "Value": value}
				}
				var actions []string
				var deleted []string
				client, _ := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
					action := r.Form.Get("Action")
					actions = append(actions, action)
					switch action {
					case "ListRoutineEnvironmentVariables":
						items := map[string]interface{}{}
						for key, value := range current {
							items[key] = value
						}
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
							"EnvironmentVariables": items, "TotalCount": len(items),
						})
					case "DeleteRoutineEnvironmentVariables":
						keys := []string{}
						if err := json.Unmarshal([]byte(r.Form.Get("EnvironmentVariableKeys")), &keys); err != nil {
							t.Errorf("decoding Delete fixture: %v", err)
							w.WriteHeader(http.StatusBadRequest)
							return
						}
						deleted = append(deleted, keys...)
						for _, key := range keys {
							delete(current, key)
						}
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
							"DeletedKeys": keys, "FailedKeys": []string{},
						})
					case "SetRoutineEnvironmentVariables":
						requested := map[string]interface{}{}
						if err := json.Unmarshal([]byte(r.Form.Get("EnvironmentVariables")), &requested); err != nil {
							t.Errorf("decoding Set fixture: %v", err)
							w.WriteHeader(http.StatusBadRequest)
							return
						}
						ack := make([]string, 0, len(requested))
						for key, value := range requested {
							current[key] = value
							ack = append(ack, key)
						}
						sort.Strings(ack)
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"SetKeys": ack})
					default:
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
					}
				})
				r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
				planRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(test.planned)))
				var respState *tfsdk.State
				if operation == "create" {
					resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(rawType, nil)}}
					r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}, &resp)
					if resp.Diagnostics.HasError() {
						t.Fatalf("Create diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics))
					}
					respState = &resp.State
				} else {
					stateRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(map[string]string{"FOO": "old"})))
					resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
					r.Update(context.Background(), fwresource.UpdateRequest{
						Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}, State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
					}, &resp)
					if resp.Diagnostics.HasError() {
						t.Fatalf("Update diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics))
					}
					respState = &resp.State
				}
				var model routineEnvironmentVariablesResourceModel
				if diags := respState.Get(context.Background(), &model); diags.HasError() {
					t.Fatalf("reading state: %s", routineEnvironmentVariablesUnitDiagnostics(diags))
				}
				if model.Count.ValueInt64() != int64(len(test.planned)) || len(model.EnvironmentVariables.Elements()) != len(test.planned) {
					t.Fatalf("state count=%d elements=%d, want %d", model.Count.ValueInt64(), len(model.EnvironmentVariables.Elements()), len(test.planned))
				}
				if len(current) != len(test.planned) {
					t.Fatalf("remote keys = %v, want exactly %v", current, test.planned)
				}
				for key, value := range test.planned {
					if _, ok := current[key]; !ok {
						t.Fatalf("remote key %q is absent: %v", key, current)
					}
					actual := model.EnvironmentVariables.Elements()[key].(types.Object).Attributes()["value"].(types.String).ValueString()
					if actual != value {
						t.Fatalf("state value %s = %q, want %q", key, actual, value)
					}
				}
				if fmt.Sprint(deleted) != fmt.Sprint(test.wantDeleted) {
					t.Fatalf("deleted = %v, want %v", deleted, test.wantDeleted)
				}
				wantActions := []string{"ListRoutineEnvironmentVariables"}
				if len(test.wantDeleted) > 0 {
					wantActions = append(wantActions, "DeleteRoutineEnvironmentVariables")
				}
				wantActions = append(wantActions, "SetRoutineEnvironmentVariables", "ListRoutineEnvironmentVariables")
				if fmt.Sprint(actions) != fmt.Sprint(wantActions) {
					t.Fatalf("actions = %v, want %v", actions, wantActions)
				}
			})
		}
	}
}

func TestUnitRoutineEnvironmentVariablesPartialCreatePreservesIdentity(t *testing.T) {
	client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "ListRoutineEnvironmentVariables" {
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"EnvironmentVariables": map[string]interface{}{}, "TotalCount": 0})
			return
		}
		routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"SetKeys": []string{"FOO"}})
	})
	r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
	planRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(map[string]string{"FOO": "one", "BAR": "two"})))
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(rawType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}, &resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics), "BAR") {
		t.Fatalf("partial Set was not rejected: %s", routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics))
	}
	var model routineEnvironmentVariablesResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading state: %s", routineEnvironmentVariablesUnitDiagnostics(diags))
	}
	if model.Id.ValueString() != "routine-test:production" {
		t.Fatalf("recoverable ID = %q", model.Id.ValueString())
	}
	if got := atomic.LoadInt32(requests); got != 2 {
		t.Fatalf("requests = %d, want initial List followed by Set", got)
	}
}

// ci:terraform-cli
func TestUnitRoutineEnvironmentVariablesPartialCreateCoreRecovery(t *testing.T) {
	var mu sync.Mutex
	current := map[string]interface{}{}
	setCalls, deleteCalls := 0, 0
	client, _ := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Form.Get("Action") {
		case "SetRoutineEnvironmentVariables":
			setCalls++
			requested := map[string]interface{}{}
			if err := json.Unmarshal([]byte(r.Form.Get("EnvironmentVariables")), &requested); err != nil {
				t.Errorf("decoding Set fixture: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			ack := make([]string, 0, len(requested))
			if setCalls == 1 {
				current["FOO"] = requested["FOO"]
				ack = append(ack, "FOO")
			} else {
				for key, value := range requested {
					current[key] = value
					ack = append(ack, key)
				}
				sort.Strings(ack)
			}
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"SetKeys": ack})
		case "ListRoutineEnvironmentVariables":
			items := map[string]interface{}{}
			for key, value := range current {
				items[key] = value
			}
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"EnvironmentVariables": items, "TotalCount": len(items),
			})
		case "DeleteRoutineEnvironmentVariables":
			deleteCalls++
			keys := []string{}
			if err := json.Unmarshal([]byte(r.Form.Get("EnvironmentVariableKeys")), &keys); err != nil {
				t.Errorf("decoding Delete fixture: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			for _, key := range keys {
				delete(current, key)
			}
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"DeletedKeys": keys, "FailedKeys": []string{},
			})
		default:
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})
	resourceId := "alicloud_esa_routine_environment_variables.default"
	const config = `
resource "alicloud_esa_routine_environment_variables" "default" {
  routine_name = "routine-test"
  env          = "production"
  environment_variables = {
    FOO = { type = "plain_text", value = "one" }
    BAR = { type = "plain_text", value = "two" }
  }
  timeouts {
    create = "1m"
    update = "1m"
    delete = "1m"
  }
}
`
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: map[string]func() (tfprotov5.ProviderServer, error){
			"alicloud": providerserver.NewProtocol5WithError(&routineEnvironmentVariablesCoreTestProvider{client: client}),
		},
		Steps: []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile(`(?s)did not acknowledge keys.*BAR`),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources[resourceId]
					if rs == nil || rs.Primary == nil {
						return fmt.Errorf("partial Create identity was not persisted in Core state")
					}
					if rs.Primary.ID != "routine-test:production" || !rs.Primary.Tainted {
						return fmt.Errorf("partial Create state id=%q tainted=%t", rs.Primary.ID, rs.Primary.Tainted)
					}
					if rs.Primary.Attributes["environment_variables.%"] != "1" {
						return fmt.Errorf("refresh did not converge to the partial remote set: %#v", rs.Primary.Attributes)
					}
					return nil
				},
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources[resourceId]
					if rs == nil || rs.Primary == nil {
						return fmt.Errorf("replacement state is absent")
					}
					if rs.Primary.ID != "routine-test:production" || rs.Primary.Tainted {
						return fmt.Errorf("replacement state id=%q tainted=%t", rs.Primary.ID, rs.Primary.Tainted)
					}
					if rs.Primary.Attributes["environment_variables.%"] != "2" {
						return fmt.Errorf("replacement did not converge to the full remote set: %#v", rs.Primary.Attributes)
					}
					mu.Lock()
					defer mu.Unlock()
					if setCalls != 2 || deleteCalls != 1 || len(current) != 2 {
						return fmt.Errorf("replacement sets=%d deletes=%d remaining=%d", setCalls, deleteCalls, len(current))
					}
					return nil
				},
			},
		},
		CheckDestroy: func(s *terraform.State) error {
			mu.Lock()
			defer mu.Unlock()
			if setCalls != 2 || deleteCalls != 2 || len(current) != 0 {
				return fmt.Errorf("cleanup sets=%d deletes=%d remaining=%d", setCalls, deleteCalls, len(current))
			}
			t.Logf("partial Create Core recovery: state/taint persisted, refresh converged, replacement and cleanup completed")
			return nil
		},
	})
}

type routineEnvironmentVariablesCoreTestProvider struct {
	client *client.AliyunClient
}

func (p *routineEnvironmentVariablesCoreTestProvider) Metadata(ctx context.Context, req fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *routineEnvironmentVariablesCoreTestProvider) Schema(ctx context.Context, req fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = fwproviderschema.Schema{}
}

func (p *routineEnvironmentVariablesCoreTestProvider) Configure(ctx context.Context, req fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *routineEnvironmentVariablesCoreTestProvider) Resources(ctx context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{NewRoutineEnvironmentVariablesResource}
}

func (p *routineEnvironmentVariablesCoreTestProvider) DataSources(ctx context.Context) []func() fwdatasource.DataSource {
	return nil
}

func TestUnitRoutineEnvironmentVariablesListValidation(t *testing.T) {
	pageOne := map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}}
	for _, test := range []struct {
		name         string
		responses    []map[string]interface{}
		wantCount    int
		wantRequests int
		wantError    string
	}{
		{name: "real zero", responses: []map[string]interface{}{{"EnvironmentVariables": map[string]interface{}{}, "TotalCount": 0}}, wantRequests: 1},
		{name: "missing collection", responses: []map[string]interface{}{{}}, wantRequests: 1, wantError: "omitted EnvironmentVariables"},
		{name: "null collection", responses: []map[string]interface{}{{"EnvironmentVariables": nil}}, wantRequests: 1, wantError: "null EnvironmentVariables"},
		{name: "later page missing collection", responses: []map[string]interface{}{{"EnvironmentVariables": pageOne}, {}}, wantRequests: 2, wantError: "omitted EnvironmentVariables"},
		{name: "later page null collection", responses: []map[string]interface{}{{"EnvironmentVariables": pageOne}, {"EnvironmentVariables": nil}}, wantRequests: 2, wantError: "null EnvironmentVariables"},
		{name: "missing total ends on empty page", responses: []map[string]interface{}{{"EnvironmentVariables": pageOne}, {"EnvironmentVariables": map[string]interface{}{}}}, wantCount: 1, wantRequests: 2},
		{name: "empty page contradicts total", responses: []map[string]interface{}{{"EnvironmentVariables": pageOne, "TotalCount": 2}, {"EnvironmentVariables": map[string]interface{}{}, "TotalCount": 2}}, wantRequests: 2, wantError: "empty page"},
		{name: "merged count exceeds total", responses: []map[string]interface{}{{"EnvironmentVariables": map[string]interface{}{"FOO": pageOne["FOO"], "BAR": pageOne["FOO"]}, "TotalCount": 1}}, wantRequests: 1, wantError: "exceeding TotalCount"},
		{name: "malformed collection", responses: []map[string]interface{}{{"EnvironmentVariables": []interface{}{}, "TotalCount": 0}}, wantRequests: 1, wantError: "want an object"},
		{name: "malformed element", responses: []map[string]interface{}{{"EnvironmentVariables": map[string]interface{}{"FOO": "bad"}, "TotalCount": 1}}, wantRequests: 1, wantError: "element"},
		{name: "later page malformed", responses: []map[string]interface{}{{"EnvironmentVariables": pageOne, "TotalCount": 2}, {"EnvironmentVariables": map[string]interface{}{"BAR": "bad"}, "TotalCount": 2}}, wantRequests: 2, wantError: "element"},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				page, _ := strconv.Atoi(r.Form.Get("PageNumber"))
				if page < 1 || page > len(test.responses) {
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedPage"})
					return
				}
				routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, test.responses[page-1])
			})
			got, err := routineEnvironmentVariablesList(context.Background(), client, "routine-test", "production", "")
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) || got != nil {
					t.Fatalf("result=%v error=%v, want fail-closed %q", got, err, test.wantError)
				}
			} else if err != nil || len(got) != test.wantCount {
				t.Fatalf("result=%v error=%v, want %d keys", got, err, test.wantCount)
			}
			if gotRequests := atomic.LoadInt32(requests); int(gotRequests) != test.wantRequests {
				t.Fatalf("requests = %d, want %d", gotRequests, test.wantRequests)
			}
		})
	}

	for _, total := range []interface{}{-1, int64(-2), "-3", 1.5, "1.5", math.Inf(1), nil} {
		t.Run(fmt.Sprintf("invalid total %v", total), func(t *testing.T) {
			client, _ := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if number, ok := total.(float64); ok && math.IsInf(number, 0) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"EnvironmentVariables":{},"TotalCount":1e999}`))
					return
				}
				routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"EnvironmentVariables": map[string]interface{}{}, "TotalCount": total})
			})
			if got, err := routineEnvironmentVariablesList(context.Background(), client, "routine-test", "production", ""); err == nil || got != nil {
				t.Fatalf("TotalCount %#v returned result=%v error=%v", total, got, err)
			}
		})
	}
}

func TestUnitRoutineEnvironmentVariablesListPageLimit(t *testing.T) {
	client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.Form.Get("PageNumber"))
		routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
			"EnvironmentVariables": map[string]interface{}{fmt.Sprintf("KEY_%04d", page): map[string]interface{}{"Type": "plain_text", "Value": "v"}},
			"TotalCount":           routineEnvironmentVariablesMaxPages + 1,
		})
	})
	got, err := routineEnvironmentVariablesList(context.Background(), client, "routine-test", "production", "")
	if err == nil || !strings.Contains(err.Error(), "exceeded") || got != nil {
		t.Fatalf("page limit returned result=%v error=%v", got, err)
	}
	if got := atomic.LoadInt32(requests); got != routineEnvironmentVariablesMaxPages {
		t.Fatalf("requests = %d, want %d", got, routineEnvironmentVariablesMaxPages)
	}
}

func TestUnitRoutineEnvironmentVariablesImportReadUsesServiceSecretValue(t *testing.T) {
	client, _ := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
			"EnvironmentVariables": map[string]interface{}{
				"SECRET": map[string]interface{}{"Type": "secret_text", "Value": "masked"},
			},
			"TotalCount": 1,
		})
	})
	r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
	stateRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, types.MapNull(types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes})))
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Import Read diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(resp.Diagnostics))
	}
	var model routineEnvironmentVariablesResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading state: %s", routineEnvironmentVariablesUnitDiagnostics(diags))
	}
	secret := model.EnvironmentVariables.Elements()["SECRET"].(types.Object).Attributes()["value"].(types.String).ValueString()
	if secret != "masked" {
		t.Fatalf("Import Read secret = %q, want the service-provided value", secret)
	}
}

func TestUnitRoutineEnvironmentVariablesAbsenceClassification(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil"},
		{name: "contract absence", err: &tea.SDKError{Code: tea.String("400003")}, want: true},
		{name: "wrapped contract absence", err: fmt.Errorf("read: %w", &tea.SDKError{Code: tea.String("400003")}), want: true},
		{name: "legacy routine code", err: &tea.SDKError{Code: tea.String("RoutineNotExist")}},
		{name: "legacy resource code", err: &tea.SDKError{Code: tea.String("ResourceNotFound")}},
		{name: "plain text", err: errors.New("routine not exist")},
		{name: "message text", err: &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Message: tea.String("upstream NotFound")}},
		{name: "bare status", err: &tea.SDKError{StatusCode: tea.Int(404)}},
		{name: "short code", err: &tea.SDKError{Code: tea.String("400")}},
		{name: "data text", err: &tea.SDKError{Code: tea.String("InvalidParameter"), Data: tea.String(`{"Code":"RoutineNotExist"}`)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := isRoutineEnvironmentVariablesNotFound(test.err); got != test.want {
				t.Fatalf("isRoutineEnvironmentVariablesNotFound() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestUnitRoutineEnvironmentVariablesReadAbsenceHandling(t *testing.T) {
	oldPolicy := routineEnvironmentVariablesReadPolicy
	routineEnvironmentVariablesReadPolicy.MaxThrottlingRetries = 0
	routineEnvironmentVariablesReadPolicy.MaxTransientInfraRetries = 0
	routineEnvironmentVariablesReadPolicy.MaxServer5xxRetries = 0
	t.Cleanup(func() { routineEnvironmentVariablesReadPolicy = oldPolicy })
	for _, test := range []struct {
		name       string
		status     int
		code       string
		message    string
		data       string
		wantAbsent bool
	}{
		{name: "contract absence", status: http.StatusBadRequest, code: "400003", message: "routine not exist", wantAbsent: true},
		{name: "internal error message", status: http.StatusInternalServerError, code: "InternalError", message: "upstream NotFound"},
		{name: "forbidden", status: http.StatusForbidden, code: "Forbidden.SubUser", message: "denied"},
		{name: "invalid parameter", status: http.StatusBadRequest, code: "InvalidParameter", message: "invalid"},
		{name: "non-contract status", status: http.StatusNotFound},
		{name: "short code", status: http.StatusBadRequest, code: "400", message: "routine not exist"},
		{name: "data text", status: http.StatusBadRequest, code: "InvalidParameter", message: "invalid", data: `{"Code":"RoutineNotExist"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				routineEnvironmentVariablesUnitJSON(t, w, test.status, map[string]interface{}{"Code": test.code, "Message": test.message, "Data": test.data})
			})
			r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
			stateRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(map[string]string{"FOO": "old"})))
			resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, &resp)
			if test.wantAbsent {
				if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
					t.Fatalf("contract absence diagnostics=%v raw=%v", resp.Diagnostics, resp.State.Raw)
				}
			} else if !resp.Diagnostics.HasError() || resp.State.Raw.IsNull() {
				t.Fatalf("non-absence diagnostics=%v raw=%v, want error and retained state", resp.Diagnostics, resp.State.Raw)
			}
			if got := atomic.LoadInt32(requests); got != 1 {
				t.Fatalf("requests = %d, want 1", got)
			}
		})
	}
}

func TestUnitRoutineEnvironmentVariablesDeleteAbsenceHandling(t *testing.T) {
	oldReadPolicy, oldWritePolicy := routineEnvironmentVariablesReadPolicy, routineEnvironmentVariablesWritePolicy
	routineEnvironmentVariablesReadPolicy.MaxThrottlingRetries = 0
	routineEnvironmentVariablesReadPolicy.MaxTransientInfraRetries = 0
	routineEnvironmentVariablesReadPolicy.MaxServer5xxRetries = 0
	routineEnvironmentVariablesWritePolicy.MaxThrottlingRetries = 0
	routineEnvironmentVariablesWritePolicy.MaxTransientInfraRetries = 0
	routineEnvironmentVariablesWritePolicy.MaxServer5xxRetries = 0
	t.Cleanup(func() {
		routineEnvironmentVariablesReadPolicy = oldReadPolicy
		routineEnvironmentVariablesWritePolicy = oldWritePolicy
	})
	for _, test := range []struct {
		name            string
		status          int
		code            string
		message         string
		receipt         string
		wantError       bool
		wantDeleteCalls int
	}{
		{name: "preliminary contract absence", status: http.StatusBadRequest, code: "400003", message: "routine not exist"},
		{name: "preliminary internal error message", status: http.StatusInternalServerError, code: "InternalError", message: "upstream NotFound", wantError: true},
		{name: "preliminary non-contract status", status: http.StatusNotFound, wantError: true},
		{name: "delete contract absence", receipt: "contract absence", wantDeleteCalls: 1},
		{name: "delete non-contract status", receipt: "non-contract status", wantError: true, wantDeleteCalls: 1},
		{name: "delete data text", receipt: "data text", wantError: true, wantDeleteCalls: 1},
		{name: "failed keys with absence token", receipt: "failed keys", wantError: true, wantDeleteCalls: 1},
		{name: "missing acknowledgement with absence token", receipt: "missing acknowledgement", wantError: true, wantDeleteCalls: 1},
		{name: "fallback remaining with absence token", receipt: "fallback remaining", wantError: true, wantDeleteCalls: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			deleteCalls := 0
			client, _ := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "ListRoutineEnvironmentVariables" {
					if test.receipt == "" {
						routineEnvironmentVariablesUnitJSON(t, w, test.status, map[string]interface{}{"Code": test.code, "Message": test.message})
						return
					}
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
						"EnvironmentVariables": map[string]interface{}{"RoutineNotExist": map[string]interface{}{"Type": "plain_text", "Value": "present"}}, "TotalCount": 1,
					})
					return
				}
				deleteCalls++
				switch test.receipt {
				case "contract absence":
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "400003", "Message": "routine not exist"})
				case "non-contract status":
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusNotFound, map[string]interface{}{})
				case "data text":
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Data": `{"Code":"RoutineNotExist"}`})
				case "failed keys":
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"FailedKeys": []string{"RoutineNotExist"}})
				case "missing acknowledgement":
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"DeletedKeys": []string{}})
				case "fallback remaining":
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{})
				}
			})
			r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
			stateRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(map[string]string{"RoutineNotExist": "present"})))
			resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, &resp)
			if resp.Diagnostics.HasError() != test.wantError {
				t.Fatalf("diagnostics = %v, want error %t", resp.Diagnostics, test.wantError)
			}
			if test.wantError && resp.State.Raw.IsNull() {
				t.Fatal("non-absence Delete removed state")
			}
			if deleteCalls != test.wantDeleteCalls {
				t.Fatalf("Delete calls = %d, want %d", deleteCalls, test.wantDeleteCalls)
			}
		})
	}
}

func TestUnitRoutineEnvironmentVariablesSetDeleteResponses(t *testing.T) {
	for _, test := range []struct {
		name         string
		operation    string
		response     map[string]interface{}
		listResponse map[string]interface{}
		wantError    string
		wantRequests int
	}{
		{name: "set complete", operation: "set", response: map[string]interface{}{"SetKeys": []string{"FOO"}}, wantRequests: 1},
		{name: "set incomplete", operation: "set", response: map[string]interface{}{"SetKeys": []string{}}, wantRequests: 1, wantError: "did not acknowledge"},
		{name: "set malformed keys", operation: "set", response: map[string]interface{}{"SetKeys": "bad"}, wantRequests: 1, wantError: "invalid SetKeys"},
		{name: "set fallback proves key", operation: "set", response: map[string]interface{}{}, listResponse: map[string]interface{}{"EnvironmentVariables": map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}}, "TotalCount": 1}, wantRequests: 2},
		{name: "set fallback finds missing key", operation: "set", response: map[string]interface{}{}, listResponse: map[string]interface{}{"EnvironmentVariables": map[string]interface{}{}, "TotalCount": 0}, wantRequests: 2, wantError: "did not persist"},
		{name: "delete complete", operation: "delete", response: map[string]interface{}{"DeletedKeys": []string{"FOO"}, "FailedKeys": []string{}}, wantRequests: 1},
		{name: "delete failed keys", operation: "delete", response: map[string]interface{}{"FailedKeys": []string{"FOO"}}, wantRequests: 1, wantError: "failed to delete"},
		{name: "delete malformed failed keys", operation: "delete", response: map[string]interface{}{"FailedKeys": []interface{}{1}}, wantRequests: 1, wantError: "invalid FailedKeys"},
		{name: "delete malformed deleted keys", operation: "delete", response: map[string]interface{}{"DeletedKeys": "bad"}, wantRequests: 1, wantError: "invalid DeletedKeys"},
		{name: "delete incomplete acknowledgement", operation: "delete", response: map[string]interface{}{"DeletedKeys": []string{}}, wantRequests: 1, wantError: "did not acknowledge"},
		{name: "delete fallback proves absence", operation: "delete", response: map[string]interface{}{}, listResponse: map[string]interface{}{"EnvironmentVariables": map[string]interface{}{}, "TotalCount": 0}, wantRequests: 2},
		{name: "delete fallback finds remaining", operation: "delete", response: map[string]interface{}{}, listResponse: map[string]interface{}{"EnvironmentVariables": map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}}, "TotalCount": 1}, wantRequests: 2, wantError: "left keys present"},
		{name: "delete fallback missing collection", operation: "delete", response: map[string]interface{}{}, listResponse: map[string]interface{}{}, wantRequests: 2, wantError: "omitted EnvironmentVariables"},
		{name: "delete fallback null collection", operation: "delete", response: map[string]interface{}{}, listResponse: map[string]interface{}{"EnvironmentVariables": nil}, wantRequests: 2, wantError: "null EnvironmentVariables"},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "ListRoutineEnvironmentVariables" {
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, test.listResponse)
					return
				}
				routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, test.response)
			})
			var err error
			if test.operation == "set" {
				err = routineEnvironmentVariablesSet(context.Background(), client, "routine-test", "production", map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}})
			} else {
				err = routineEnvironmentVariablesDelete(context.Background(), client, "routine-test", "production", []string{"FOO"})
			}
			if test.wantError == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if test.wantError != "" && (err == nil || !strings.Contains(err.Error(), test.wantError)) {
				t.Fatalf("error = %v, want %q", err, test.wantError)
			}
			if got := atomic.LoadInt32(requests); int(got) != test.wantRequests {
				t.Fatalf("requests = %d, want %d", got, test.wantRequests)
			}
		})
	}
}

func TestUnitRoutineEnvironmentVariablesRetryClassificationAndRecovery(t *testing.T) {
	for _, test := range []struct {
		name      string
		code      string
		write     bool
		wantClass helper.RetryErrorClass
	}{
		{name: "read internal exception", code: "InternalException", wantClass: helper.RetryClassCustom},
		{name: "write internal operation", code: "InternalOperationError", write: true, wantClass: helper.RetryClassCustom},
		{name: "write locked", code: "UserOperationStatusIsLocked", write: true, wantClass: helper.RetryClassCustom},
		{name: "read does not retry locked", code: "UserOperationStatusIsLocked", wantClass: helper.RetryClassNonRetryable},
		{name: "read service busy", code: "Site.ServiceBusy", wantClass: helper.RetryClassCustom},
		{name: "read too many requests", code: "TooManyRequests", wantClass: helper.RetryClassCustom},
		{name: "read lock failed", code: "LockFailed", wantClass: helper.RetryClassCustom},
		{name: "write service busy", code: "Site.ServiceBusy", write: true, wantClass: helper.RetryClassCustom},
		{name: "write too many requests", code: "TooManyRequests", write: true, wantClass: helper.RetryClassCustom},
		{name: "write lock failed", code: "LockFailed", write: true, wantClass: helper.RetryClassCustom},
		{name: "invalid parameter", code: "InvalidParameter", write: true, wantClass: helper.RetryClassNonRetryable},
	} {
		t.Run(test.name, func(t *testing.T) {
			policy := routineEnvironmentVariablesReadPolicy
			if test.write {
				policy = routineEnvironmentVariablesWritePolicy
			}
			err := &tea.SDKError{Code: tea.String(test.code), Message: tea.String("fixture")}
			if got := helper.ClassifyRetryError(err, policy.ExtraRetryable); got != test.wantClass {
				t.Fatalf("class = %v, want %v", got, test.wantClass)
			}
		})
	}

	oldRead, oldWrite := routineEnvironmentVariablesReadPolicy, routineEnvironmentVariablesWritePolicy
	routineEnvironmentVariablesReadPolicy.InitialBackoff = time.Millisecond
	routineEnvironmentVariablesReadPolicy.BackoffStep = time.Millisecond
	routineEnvironmentVariablesReadPolicy.MaxBackoff = 2 * time.Millisecond
	routineEnvironmentVariablesWritePolicy.InitialBackoff = time.Millisecond
	routineEnvironmentVariablesWritePolicy.BackoffStep = time.Millisecond
	routineEnvironmentVariablesWritePolicy.MaxBackoff = 2 * time.Millisecond
	t.Cleanup(func() {
		routineEnvironmentVariablesReadPolicy, routineEnvironmentVariablesWritePolicy = oldRead, oldWrite
	})
	for _, operation := range []string{"list", "set", "delete"} {
		codes := []string{"InternalException", "InternalOperationError", "Site.ServiceBusy", "TooManyRequests", "LockFailed"}
		if operation != "list" {
			codes = append(codes, "UserOperationStatusIsLocked")
		}
		for _, code := range codes {
			t.Run(operation+"/"+code, func(t *testing.T) {
				var client *client.AliyunClient
				var requests *int32
				client, requests = newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
					if atomic.LoadInt32(requests) == 1 {
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": code, "Message": "transient"})
						return
					}
					switch operation {
					case "list":
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"EnvironmentVariables": map[string]interface{}{}, "TotalCount": 0})
					case "set":
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"SetKeys": []string{"FOO"}})
					case "delete":
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"DeletedKeys": []string{"FOO"}})
					}
				})
				var err error
				switch operation {
				case "list":
					_, err = routineEnvironmentVariablesList(context.Background(), client, "routine-test", "production", "")
				case "set":
					err = routineEnvironmentVariablesSet(context.Background(), client, "routine-test", "production", map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}})
				case "delete":
					err = routineEnvironmentVariablesDelete(context.Background(), client, "routine-test", "production", []string{"FOO"})
				}
				if err != nil || atomic.LoadInt32(requests) != 2 {
					t.Fatalf("error=%v requests=%d, want recovery on second request", err, atomic.LoadInt32(requests))
				}
			})
		}
	}

	t.Run("invalid parameter fails fast", func(t *testing.T) {
		client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "bad"})
		})
		if _, err := routineEnvironmentVariablesList(context.Background(), client, "routine-test", "production", ""); err == nil {
			t.Fatal("InvalidParameter was accepted")
		}
		if got := atomic.LoadInt32(requests); got != 1 {
			t.Fatalf("requests = %d, want fail-fast", got)
		}
	})
}

func TestUnitRoutineEnvironmentVariablesPreCancelledRequests(t *testing.T) {
	for _, operation := range []string{"list", "set", "delete"} {
		t.Run(operation, func(t *testing.T) {
			client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedRequest"})
			})
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			var err error
			switch operation {
			case "list":
				_, err = routineEnvironmentVariablesList(ctx, client, "routine-test", "production", "")
			case "set":
				err = routineEnvironmentVariablesSet(ctx, client, "routine-test", "production", map[string]interface{}{})
			case "delete":
				err = routineEnvironmentVariablesDelete(ctx, client, "routine-test", "production", []string{"FOO"})
			}
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want context.Canceled", err)
			}
			if got := atomic.LoadInt32(requests); got != 0 {
				t.Fatalf("pre-cancelled operation sent %d requests", got)
			}
		})
	}
}

func TestUnitRoutineEnvironmentVariablesPaginationSharesCancellationBudget(t *testing.T) {
	started := make(chan struct{})
	client, requests := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("PageNumber") == "1" {
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"EnvironmentVariables": map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}}, "TotalCount": 2,
			})
			return
		}
		close(started)
		<-r.Context().Done()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := routineEnvironmentVariablesList(ctx, client, "routine-test", "production", "")
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("second page did not start")
	}
	if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want deadline", err)
	}
	if got := atomic.LoadInt32(requests); got != 2 {
		t.Fatalf("requests = %d, want shared budget to stop after page two", got)
	}
}

func TestUnitRoutineEnvironmentVariablesUpdateDeleteHonorWholeOperationBudget(t *testing.T) {
	for _, operation := range []string{"update", "delete"} {
		t.Run(operation, func(t *testing.T) {
			var mu sync.Mutex
			var actions []string
			var listCalls int
			client, _ := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				mu.Lock()
				actions = append(actions, action)
				mu.Unlock()
				if operation == "update" {
					switch action {
					case "DeleteRoutineEnvironmentVariables":
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"DeletedKeys": []string{"OLD"}})
					case "SetRoutineEnvironmentVariables":
						routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"SetKeys": []string{}})
					case "ListRoutineEnvironmentVariables":
						listCalls++
						if listCalls == 1 {
							routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
								"EnvironmentVariables": map[string]interface{}{"OLD": map[string]interface{}{"Type": "plain_text", "Value": "old"}}, "TotalCount": 1,
							})
							return
						}
						if r.Form.Get("PageNumber") == "1" {
							routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
								"EnvironmentVariables": map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}}, "TotalCount": 2,
							})
							return
						}
						<-r.Context().Done()
					}
					return
				}
				if action == "ListRoutineEnvironmentVariables" {
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
						"EnvironmentVariables": map[string]interface{}{"OLD": map[string]interface{}{"Type": "plain_text", "Value": "old"}}, "TotalCount": 1,
					})
					return
				}
				<-r.Context().Done()
			})
			r, resourceSchema, rawType := newRoutineEnvironmentVariablesUnitResource(t, client)
			stateRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, routineEnvironmentVariablesUnitMap(map[string]string{"OLD": "old"})))
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			if operation == "update" {
				planRaw := routineEnvironmentVariablesUnitRaw(rawType, routineEnvironmentVariablesUnitOverrides(t, rawType, types.MapValueMust(types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes}, map[string]attr.Value{})))
				resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
				r.Update(ctx, fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}, State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, &resp)
				if !resp.Diagnostics.HasError() {
					t.Fatal("Update ignored the operation deadline")
				}
			} else {
				resp := fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
				r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, &resp)
				if !resp.Diagnostics.HasError() {
					t.Fatal("Delete ignored the operation deadline")
				}
			}
			mu.Lock()
			gotActions := fmt.Sprint(actions)
			mu.Unlock()
			want := "[ListRoutineEnvironmentVariables DeleteRoutineEnvironmentVariables SetRoutineEnvironmentVariables ListRoutineEnvironmentVariables ListRoutineEnvironmentVariables]"
			if operation == "delete" {
				want = "[ListRoutineEnvironmentVariables DeleteRoutineEnvironmentVariables]"
			}
			if gotActions != want {
				t.Fatalf("actions = %s, want %s", gotActions, want)
			}
		})
	}
}

func TestUnitRoutineEnvironmentVariablesWireEvidence(t *testing.T) {
	var wireLog strings.Builder
	logf := func(format string, args ...interface{}) {
		fmt.Fprintf(&wireLog, format+"\n", args...)
	}
	client, _ := newRoutineEnvironmentVariablesUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		switch action {
		case "SetRoutineEnvironmentVariables":
			payload := map[string]map[string]interface{}{}
			if err := json.Unmarshal([]byte(r.Form.Get("EnvironmentVariables")), &payload); err != nil {
				t.Errorf("decoding Set wire fixture: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			for _, item := range payload {
				if item["Type"] == "secret_text" {
					item["Value"] = "[REDACTED]"
				}
			}
			sanitized, err := json.Marshal(payload)
			if err != nil {
				t.Errorf("encoding sanitized Set wire fixture: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			logf("wire Set request Name=%q Env=%q EnvironmentVariables=%s", r.Form.Get("Name"), r.Form.Get("Env"), sanitized)
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"SetKeys": []string{"FOO", "SECRET"}})
			logf("wire Set response SetKeys=[FOO SECRET]")
		case "DeleteRoutineEnvironmentVariables":
			logf("wire Delete request Name=%q Env=%q EnvironmentVariableKeys=%s", r.Form.Get("Name"), r.Form.Get("Env"), r.Form.Get("EnvironmentVariableKeys"))
			routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"DeletedKeys": []string{"FOO", "OLD"}, "FailedKeys": []string{}})
			logf("wire Delete response DeletedKeys=[FOO OLD] FailedKeys=[]")
		case "ListRoutineEnvironmentVariables":
			keyword := r.Form.Get("KeyWord")
			page, _ := strconv.Atoi(r.Form.Get("PageNumber"))
			logf("wire List request Name=%q Env=%q KeyWord=%q PageNumber=%d PageSize=%s", r.Form.Get("Name"), r.Form.Get("Env"), keyword, page, r.Form.Get("PageSize"))
			switch keyword {
			case "KEY_":
				if page == 1 {
					items := map[string]interface{}{}
					for i := 0; i < 50; i++ {
						items[fmt.Sprintf("KEY_%02d", i)] = map[string]interface{}{"Type": "plain_text", "Value": fmt.Sprintf("v%02d", i)}
					}
					routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"EnvironmentVariables": items, "Count": 50, "TotalCount": 51})
					logf("wire List response page=1 Count=50 TotalCount=51")
					return
				}
				routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{
					"EnvironmentVariables": map[string]interface{}{"KEY_50": map[string]interface{}{"Type": "plain_text", "Value": "v50"}}, "Count": 1, "TotalCount": 51,
				})
				logf("wire List response page=2 Count=1 TotalCount=51 EnvironmentVariables.KEY_50={Type:plain_text Value:v50}")
			case "NO_MATCH":
				routineEnvironmentVariablesUnitJSON(t, w, http.StatusOK, map[string]interface{}{"EnvironmentVariables": map[string]interface{}{}, "Count": 0, "TotalCount": 0})
				logf("wire List response Count=0 TotalCount=0 EnvironmentVariables={}")
			default:
				routineEnvironmentVariablesUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedKeyword"})
			}
		}
	})
	vars := map[string]interface{}{
		"FOO":    map[string]interface{}{"Type": "plain_text", "Value": "bar"},
		"SECRET": map[string]interface{}{"Type": "secret_text", "Value": "fixture-secret"},
	}
	if err := routineEnvironmentVariablesSet(context.Background(), client, "routine-test", "production", vars); err != nil {
		t.Fatal(err)
	}
	if err := routineEnvironmentVariablesDelete(context.Background(), client, "routine-test", "production", []string{"FOO", "OLD"}); err != nil {
		t.Fatal(err)
	}
	got, err := routineEnvironmentVariablesList(context.Background(), client, "routine-test", "production", "KEY_")
	if err != nil || len(got) != 51 || got["KEY_50"] == nil {
		t.Fatalf("second-page keyword result count=%d error=%v", len(got), err)
	}
	empty, err := routineEnvironmentVariablesList(context.Background(), client, "routine-test", "production", "NO_MATCH")
	if err != nil || len(empty) != 0 {
		t.Fatalf("no-match result=%v error=%v", empty, err)
	}
	output := wireLog.String()
	if strings.Contains(output, "fixture-secret") {
		t.Fatal("wire evidence contains the secret fixture value")
	}
	for _, required := range []string{"wire Set request", `"Value":"bar"`, `"Value":"[REDACTED]"`, "wire Delete request", "wire List response page=2"} {
		if !strings.Contains(output, required) {
			t.Fatalf("sanitized wire evidence is missing %q", required)
		}
	}
	t.Log(output)
}

func newRoutineEnvironmentVariablesUnitClient(t *testing.T, handler http.HandlerFunc) (*client.AliyunClient, *int32) {
	t.Helper()
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	client, err := client.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("esa", endpoint)
	return client, &requests
}

func newRoutineEnvironmentVariablesUnitResource(t *testing.T, client *client.AliyunClient) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := NewRoutineEnvironmentVariablesResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(configureResp.Diagnostics))
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %s", routineEnvironmentVariablesUnitDiagnostics(schemaResp.Diagnostics))
	}
	rawType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, rawType
}

func routineEnvironmentVariablesUnitOverrides(t *testing.T, rawType tftypes.Object, variables types.Map) map[string]tftypes.Value {
	t.Helper()
	variableValue, err := variables.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatalf("encoding variables: %v", err)
	}
	return map[string]tftypes.Value{
		"id":                         tftypes.NewValue(tftypes.String, "routine-test:production"),
		"routine_name":               tftypes.NewValue(tftypes.String, "routine-test"),
		"env":                        tftypes.NewValue(tftypes.String, "production"),
		"environment_variables":      variableValue,
		"environment_variable_count": tftypes.NewValue(tftypes.Number, nil),
	}
}

func routineEnvironmentVariablesUnitRaw(rawType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(rawType.AttributeTypes))
	for name, attributeType := range rawType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(rawType, values)
}

func routineEnvironmentVariablesUnitMap(values map[string]string) types.Map {
	elements := make(map[string]attr.Value, len(values))
	for key, value := range values {
		elements[key] = types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
			"type": types.StringValue("plain_text"), "value": types.StringValue(value),
		})
	}
	return types.MapValueMust(types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes}, elements)
}

func routineEnvironmentVariablesUnitDiagnostics(diags diag.Diagnostics) string {
	var text strings.Builder
	for _, diagnostic := range diags {
		text.WriteString(diagnostic.Summary())
		text.WriteString(diagnostic.Detail())
	}
	return text.String()
}

func routineEnvironmentVariablesUnitJSON(t *testing.T, w http.ResponseWriter, status int, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		body = map[string]interface{}{}
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("encode response: %v", err)
	}
}
