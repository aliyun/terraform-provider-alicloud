package polardb

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func networkChannelTimeoutTypes() map[string]attr.Type {
	return map[string]attr.Type{"create": types.StringType, "read": types.StringType, "delete": types.StringType}
}

type networkChannelUnitProvider struct{}

func (networkChannelUnitProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "alicloud"
}
func (networkChannelUnitProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}
func (networkChannelUnitProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}
func (networkChannelUnitProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewNetworkChannelResource}
}
func (networkChannelUnitProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

// This executes the real Framework protocol planner, without configuring a client
// or performing RPC, to lock in no-drift and replacement-on-input-removal behavior.
func TestUnitPolarDBNetworkChannelProtocolPlan(t *testing.T) {
	ctx := context.Background()
	server := providerserver.NewProtocol6(networkChannelUnitProvider{})()
	var schemaResponse resource.SchemaResponse
	NewNetworkChannelResource().Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
	s := schemaResponse.Schema
	prior := networkChannelUnitPlan()
	prior.ID = types.StringValue("pc-source:channel_test")
	prior.TargetIP = types.StringValue("")
	prior.TargetPort = types.StringValue("5432")
	prior.RegionID = types.StringValue("cn-beijing")
	prior.TargetType = types.StringValue("polardb_for_postgresql")
	prior.ENIID = types.StringValue("")
	prior.Notes = types.StringValue("")
	config := prior
	config.ID = types.StringNull()
	config.TargetIP = types.StringNull()
	config.TargetPort = types.StringNull()
	config.RegionID = types.StringNull()
	config.TargetType = types.StringNull()
	config.ENIID = types.StringNull()
	encode := func(data networkChannelModel) *tfprotov6.DynamicValue {
		state := networkChannelUnitState(t, s, data)
		value, err := tfprotov6.NewDynamicValue(state.Raw.Type(), state.Raw)
		if err != nil {
			t.Fatal(err)
		}
		return &value
	}
	for _, remove := range []string{"", "resource_group_id", "security_group_id", "timeouts"} {
		t.Run("remove_"+remove, func(t *testing.T) {
			cfg, proposed := config, prior
			switch remove {
			case "resource_group_id":
				cfg.ResourceGroupID = types.StringNull()
				proposed.ResourceGroupID = types.StringNull()
			case "security_group_id":
				cfg.SecurityGroupID = types.StringNull()
				proposed.SecurityGroupID = types.StringNull()
			case "timeouts":
				cfg.Timeouts = types.ObjectValueMust(networkChannelTimeoutTypes(), map[string]attr.Value{"create": types.StringValue("20m"), "read": types.StringNull(), "delete": types.StringNull()})
				proposed.Timeouts = cfg.Timeouts
			}
			response, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: "alicloud_polardb_network_channel", PriorState: encode(prior), ProposedNewState: encode(proposed), Config: encode(cfg)})
			if err != nil {
				t.Fatal(err)
			}
			for _, diagnostic := range response.Diagnostics {
				if diagnostic.Severity == tfprotov6.DiagnosticSeverityError {
					t.Fatalf("plan failed: %s %s", diagnostic.Summary, diagnostic.Detail)
				}
			}
			if remove == "" || remove == "timeouts" {
				if len(response.RequiresReplace) != 0 {
					t.Fatal("unchanged config requires replacement")
				}
				planned, err := response.PlannedState.Unmarshal(s.Type().TerraformType(ctx))
				if err != nil {
					t.Fatal(err)
				}
				want := networkChannelUnitState(t, s, proposed)
				if remove == "" && !planned.Equal(want.Raw) {
					t.Fatal("unchanged config produces state drift")
				}
				if remove == "timeouts" {
					update := resource.UpdateResponse{State: networkChannelUnitState(t, s, prior)}
					NewNetworkChannelResource().Update(ctx, resource.UpdateRequest{State: update.State, Plan: tfsdk.Plan{Schema: s, Raw: planned}}, &update)
					if update.Diagnostics.HasError() {
						t.Fatal(update.Diagnostics)
					}
					if !update.State.Raw.Equal(want.Raw) {
						t.Fatal("timeout-only update changed remote state")
					}
				}
			} else {
				if len(response.RequiresReplace) != 1 {
					t.Fatalf("removing %s should replace channel, paths=%v", remove, response.RequiresReplace)
				}
			}
		})
	}
}

func networkChannelUnitResource(t *testing.T, client *connectivity.AliyunClient) (*networkChannelResource, schema.Schema) {
	t.Helper()
	r := NewNetworkChannelResource().(*networkChannelResource)
	var configured resource.ConfigureResponse
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, &configured)
	if configured.Diagnostics.HasError() {
		t.Fatal(configured.Diagnostics)
	}
	var response resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &response)
	return r, response.Schema
}
func networkChannelUnitState(t *testing.T, s schema.Schema, data networkChannelModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: s}
	if diagnostics := state.Set(context.Background(), &data); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	return state
}
func networkChannelUnitPlan() networkChannelModel {
	return networkChannelModel{ID: types.StringUnknown(), Timeouts: types.ObjectNull(networkChannelTimeoutTypes()), DBClusterID: types.StringValue("pc-source"), ChannelName: types.StringValue("channel_test"), TargetDBClusterID: types.StringValue("pc-target"), TargetIP: types.StringUnknown(), TargetPort: types.StringUnknown(), Notes: types.StringValue("unit"), VPCID: types.StringValue("vpc-unit"), ResourceGroupID: types.StringValue("rg-unit"), SecurityGroupID: types.StringValue("sg-unit"), RegionID: types.StringUnknown(), TargetType: types.StringUnknown(), ENIID: types.StringUnknown()}
}
func TestUnitPolarDBNetworkChannelSchema(t *testing.T) {
	r := NewNetworkChannelResource()
	var response resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &response)
	for name, attribute := range response.Schema.Attributes {
		if name == "id" || name == "eni_id" || name == "target_type" || name == "region_id" {
			continue
		}
		if len(attribute.(schema.StringAttribute).PlanModifiers) != 1 {
			t.Fatalf("%s missing replacement modifier", name)
		}
	}
	for _, tc := range []struct {
		kind, value string
		valid       bool
	}{{"name", "a", true}, {"name", "channel_test", true}, {"name", "_bad", false}, {"name", "UPPER", false}, {"name", "bad_", false}, {"port", "65535", true}, {"port", "0", false}, {"port", "65536", false}, {"ip", "192.0.2.1", true}, {"ip", "invalid", false}, {"duration", "2m", true}, {"duration", "-1s", false}} {
		var validation validator.StringResponse
		networkChannelValidator{tc.kind}.ValidateString(context.Background(), validator.StringRequest{ConfigValue: types.StringValue(tc.value), Path: path.Root(tc.kind)}, &validation)
		if validation.Diagnostics.HasError() == tc.valid {
			t.Fatalf("%s %q: %v", tc.kind, tc.value, validation.Diagnostics)
		}
	}
	for _, value := range []string{"", ":channel", "pc:", "pc:a:b"} {
		if _, _, err := networkChannelID(value); err == nil {
			t.Fatalf("invalid ID accepted %q", value)
		}
	}
}
func TestUnitPolarDBNetworkChannelLifecycle(t *testing.T) {
	var exists bool
	var deletes int
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		_ = req.ParseForm()
		action := req.Form.Get("Action")
		w.Header().Set("Content-Type", "application/json")
		for key, want := range map[string]string{"DBClusterId": "pc-source", "ChannelName": "channel_test", "RegionId": "cn-beijing", "VpcId": "vpc-unit", "ResourceGroupId": "rg-unit"} {
			if got := req.Form.Get(key); got != want {
				t.Errorf("%s %s=%q want%q", action, key, got, want)
			}
		}
		switch action {
		case "CreateNetworkChannel":
			if req.Form.Get("ClientToken") == "" || req.Form.Get("TargetDBClusterId") != "pc-target" || req.Form.Get("SecurityGroupId") != "sg-unit" {
				t.Error("create missing token or configured inputs")
			}
			exists = true
			_, _ = w.Write([]byte(`{"RequestId":"unit-create"}`))
		case "DescribeNetworkChannel":
			items := []interface{}{}
			if exists {
				items = append(items, map[string]interface{}{"ChannelName": "channel_test", "TargetDBClusterId": "pc-target", "Notes": "unit", "TargetPort": "5432", "EniId": "eni-unit"})
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": items})
		case "DeleteNetworkChannel":
			deletes++
			exists = false
			_, _ = w.Write([]byte(`{"RequestId":"unit-delete"}`))
		default:
			t.Errorf("unexpected action %s", action)
		}
	})
	r, s := networkChannelUnitResource(t, client)
	data := networkChannelUnitPlan()
	planState := networkChannelUnitState(t, s, data)
	create := resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(context.Background(), resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: planState.Raw}}, &create)
	if create.Diagnostics.HasError() {
		t.Fatal(create.Diagnostics)
	}
	var got networkChannelModel
	if diagnostics := create.State.Get(context.Background(), &got); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if got.ID.ValueString() != "pc-source:channel_test" || got.ENIID.ValueString() != "eni-unit" || got.TargetPort.ValueString() != "5432" || got.VPCID.ValueString() != "vpc-unit" || got.SecurityGroupID.ValueString() != "sg-unit" {
		t.Fatalf("incorrect state %#v", got)
	}
	read := resource.ReadResponse{State: create.State}
	r.Read(context.Background(), resource.ReadRequest{State: create.State}, &read)
	if read.Diagnostics.HasError() {
		t.Fatal(read.Diagnostics)
	}
	deletion := resource.DeleteResponse{State: read.State}
	r.Delete(context.Background(), resource.DeleteRequest{State: read.State}, &deletion)
	if deletion.Diagnostics.HasError() {
		t.Fatal(deletion.Diagnostics)
	}
	if exists || deletes != 1 {
		t.Fatal("delete failed")
	}
	missing := resource.ReadResponse{State: read.State}
	r.Read(context.Background(), resource.ReadRequest{State: read.State}, &missing)
	if missing.Diagnostics.HasError() || !missing.State.Raw.IsNull() {
		t.Fatalf("missing channel retained state %v", missing.Diagnostics)
	}
	r.Delete(context.Background(), resource.DeleteRequest{State: read.State}, &deletion)
	if deletion.Diagnostics.HasError() || deletes != 1 {
		t.Fatal("idempotent delete failed")
	}
}
func TestUnitPolarDBNetworkChannelImport(t *testing.T) {
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ChannelInfos":[{"ChannelName":"channel_test","TargetDBClusterId":"pc-target","VpcId":"vpc-unit","EniId":"eni-unit"}]}`))
	})
	r, s := networkChannelUnitResource(t, client)
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
	imp := resource.ImportStateResponse{State: state}
	r.ImportState(context.Background(), resource.ImportStateRequest{ID: "pc-source:channel_test"}, &imp)
	if imp.Diagnostics.HasError() {
		t.Fatal(imp.Diagnostics)
	}
	read := resource.ReadResponse{State: imp.State}
	r.Read(context.Background(), resource.ReadRequest{State: imp.State}, &read)
	if read.Diagnostics.HasError() {
		t.Fatal(read.Diagnostics)
	}
	var got networkChannelModel
	read.State.Get(context.Background(), &got)
	if got.DBClusterID.ValueString() != "pc-source" || got.ENIID.ValueString() != "eni-unit" || !got.SecurityGroupID.IsNull() {
		t.Fatalf("incorrect import state %#v", got)
	}
}
func TestUnitPolarDBNetworkChannelErrors(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		wantError  bool
	}{{"absent", `{"ChannelInfos":[]}`, 200, false}, {"missing_cluster", `{"Code":"InvalidDBClusterId.NotFound","Message":"missing","RequestId":"unit"}`, 404, false}, {"denied", `{"Code":"Forbidden","Message":"denied","RequestId":"unit"}`, 403, true}, {"malformed", `{"ChannelInfos":{}}`, 200, true}, {"missing_channels", `{"RequestId":"unit"}`, 200, true}, {"duplicate", `{"ChannelInfos":[{"ChannelName":"channel_test"},{"ChannelName":"channel_test"}]}`, 200, true}} {
		t.Run(tc.name, func(t *testing.T) {
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				_ = req.ParseForm()
				if req.Form.Get("Action") != "DescribeNetworkChannel" {
					t.Error("unsafe delete on unreadable or missing channel")
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			r, s := networkChannelUnitResource(t, client)
			data := networkChannelPersistable(networkChannelUnitPlan())
			data.ID = types.StringValue("pc-source:channel_test")
			state := networkChannelUnitState(t, s, data)
			read := resource.ReadResponse{State: state}
			r.Read(context.Background(), resource.ReadRequest{State: state}, &read)
			if read.Diagnostics.HasError() != tc.wantError {
				t.Fatal(read.Diagnostics)
			}
			if tc.wantError && read.State.Raw.IsNull() {
				t.Fatal("error removed existing resource")
			}
			if !tc.wantError && !read.State.Raw.IsNull() {
				t.Fatal("missing channel retained state")
			}
			deletion := resource.DeleteResponse{State: state}
			r.Delete(context.Background(), resource.DeleteRequest{State: state}, &deletion)
			if deletion.Diagnostics.HasError() != tc.wantError {
				t.Fatal(deletion.Diagnostics)
			}
		})
	}
}
func TestUnitPolarDBNetworkChannelCreateFailures(t *testing.T) {
	for _, createFails := range []bool{true, false} {
		t.Run(map[bool]string{true: "create_failed", false: "read_failed_after_create"}[createFails], func(t *testing.T) {
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				_ = req.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				if req.Form.Get("Action") == "CreateNetworkChannel" && !createFails {
					_, _ = w.Write([]byte(`{"RequestId":"created"}`))
					return
				}
				w.WriteHeader(403)
				_, _ = w.Write([]byte(`{"Code":"Forbidden","Message":"denied","RequestId":"unit"}`))
			})
			r, s := networkChannelUnitResource(t, client)
			plan := networkChannelUnitState(t, s, networkChannelUnitPlan())
			resp := resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}}
			r.Create(context.Background(), resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: plan.Raw}}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("failure swallowed")
			}
			if createFails {
				if !resp.State.Raw.IsNull() {
					t.Fatal("failed create adopted resource")
				}
			} else {
				var id types.String
				resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
				if id.ValueString() != "pc-source:channel_test" {
					t.Fatal("successful create lost ID after read failure")
				}
			}
		})
	}
}
func TestUnitPolarDBNetworkChannelCreatePlanConsistency(t *testing.T) {
	data := networkChannelUnitPlan()
	data.Notes = types.StringValue("")
	flattenNetworkChannelModel(&data, map[string]interface{}{"notes": "server-default", "target_db_cluster_id": "server-other", "vpc_id": "", "target_port": "5432"}, true)
	if data.Notes.ValueString() != "" || data.TargetDBClusterID.ValueString() != "pc-target" || data.TargetPort.ValueString() != "5432" || data.VPCID.ValueString() != "vpc-unit" {
		t.Fatal("create changed configured values or failed to materialize unknown computed attributes")
	}
}
