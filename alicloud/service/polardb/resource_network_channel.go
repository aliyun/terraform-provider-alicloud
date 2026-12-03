package polardb

import (
	"context"
	"crypto/rand"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &networkChannelResource{}
var _ resource.ResourceWithConfigure = &networkChannelResource{}

func NewNetworkChannelResource() resource.Resource { return &networkChannelResource{} }

type networkChannelResource struct{ fwadapt.ResourceBase }
type networkChannelModel struct {
	ID                types.String `tfsdk:"id"`
	Timeouts          types.Object `tfsdk:"timeouts"`
	DBClusterID       types.String `tfsdk:"db_cluster_id"`
	ChannelName       types.String `tfsdk:"channel_name"`
	TargetDBClusterID types.String `tfsdk:"target_db_cluster_id"`
	TargetIP          types.String `tfsdk:"target_ip"`
	TargetPort        types.String `tfsdk:"target_port"`
	Notes             types.String `tfsdk:"notes"`
	VPCID             types.String `tfsdk:"vpc_id"`
	ResourceGroupID   types.String `tfsdk:"resource_group_id"`
	SecurityGroupID   types.String `tfsdk:"security_group_id"`
	RegionID          types.String `tfsdk:"region_id"`
	TargetType        types.String `tfsdk:"target_type"`
	ENIID             types.String `tfsdk:"eni_id"`
}

func (r *networkChannelResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "alicloud_polardb_network_channel"
}
func (r *networkChannelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":                   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"db_cluster_id":        schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Validators: []validator.String{networkChannelValidator{"nonempty"}}},
		"channel_name":         schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Validators: []validator.String{networkChannelValidator{"name"}}},
		"target_db_cluster_id": schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}, Validators: []validator.String{networkChannelValidator{"nonempty"}}},
		"target_ip":            schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}, Validators: []validator.String{networkChannelValidator{"ip"}}},
		"target_port":          schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}, Validators: []validator.String{networkChannelValidator{"port"}}},
		"notes":                schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}},
		"vpc_id":               schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()}, Validators: []validator.String{networkChannelValidator{"nonempty"}}},
		"resource_group_id":    schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Validators: []validator.String{networkChannelValidator{"nonempty"}}},
		"security_group_id":    schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Validators: []validator.String{networkChannelValidator{"nonempty"}}},
		"region_id":            schema.StringAttribute{Computed: true},
		"target_type":          schema.StringAttribute{Computed: true},
		"eni_id":               schema.StringAttribute{Computed: true},
	}, Blocks: map[string]schema.Block{"timeouts": schema.SingleNestedBlock{Attributes: map[string]schema.Attribute{
		"create": schema.StringAttribute{Optional: true, Validators: []validator.String{networkChannelValidator{"duration"}}},
		"read":   schema.StringAttribute{Optional: true, Validators: []validator.String{networkChannelValidator{"duration"}}},
		"delete": schema.StringAttribute{Optional: true, Validators: []validator.String{networkChannelValidator{"duration"}}},
	}}}}
}

type networkChannelValidator struct{ kind string }

func (v networkChannelValidator) Description(context.Context) string {
	return "A valid network channel " + v.kind + " value."
}
func (v networkChannelValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}
func (v networkChannelValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	valid := true
	switch v.kind {
	case "nonempty":
		valid = strings.TrimSpace(value) != ""
	case "name":
		valid = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9_]{0,62}[a-z0-9])?$`).MatchString(value)
	case "ip":
		valid = net.ParseIP(value) != nil
	case "port":
		port, err := strconv.Atoi(value)
		valid = err == nil && port >= 1 && port <= 65535
	case "duration":
		duration, err := time.ParseDuration(value)
		valid = err == nil && duration > 0
	}
	if !valid {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid network channel argument", v.Description(ctx))
	}
}

func networkChannelID(value string) (string, string, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", "", fmt.Errorf("invalid network channel ID %q: expected <db_cluster_id>:<channel_name>", value)
	}
	return parts[0], parts[1], nil
}
func networkChannelTimeout(data networkChannelModel, operation string, fallback time.Duration) (time.Duration, error) {
	if data.Timeouts.IsNull() {
		return fallback, nil
	}
	if data.Timeouts.IsUnknown() {
		return 0, fmt.Errorf("resolve timeouts before applying")
	}
	value, ok := data.Timeouts.Attributes()[operation]
	if !ok || value.IsNull() {
		return fallback, nil
	}
	text, ok := value.(types.String)
	if !ok || text.IsUnknown() {
		return 0, fmt.Errorf("resolve %s timeout before applying", operation)
	}
	duration, err := time.ParseDuration(text.ValueString())
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("%s timeout must be a positive duration", operation)
	}
	return duration, nil
}
func networkChannelRequest(data networkChannelModel, client *connectivity.AliyunClient) (map[string]interface{}, error) {
	cluster, name, err := networkChannelID(data.ID.ValueString())
	if err != nil {
		return nil, err
	}
	request := map[string]interface{}{"RegionId": client.RegionId, "DBClusterId": cluster, "ChannelName": name}
	for key, value := range map[string]types.String{"VpcId": data.VPCID, "ResourceGroupId": data.ResourceGroupID} {
		if !value.IsUnknown() && !value.IsNull() && value.ValueString() != "" {
			request[key] = value.ValueString()
		}
	}
	return request, nil
}
func networkChannelSleep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func networkChannelRPC(ctx context.Context, client *connectivity.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	for {
		response, err := client.RpcPostWithContext(ctx, "polardb", "2017-08-01", action, nil, request)
		if err == nil {
			return response, nil
		}
		if !helper.NeedRetry(err) {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_polardb_network_channel", action, errs.AlibabaCloudSdkGoERROR)
		}
		if err := networkChannelSleep(ctx, 3*time.Second); err != nil {
			return nil, err
		}
	}
}
func describeNetworkChannel(ctx context.Context, data networkChannelModel, client *connectivity.AliyunClient) (map[string]interface{}, error) {
	request, err := networkChannelRequest(data, client)
	if err != nil {
		return nil, err
	}
	response, err := networkChannelRPC(ctx, client, "DescribeNetworkChannel", request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBClusterId.NotFound"}) {
			return nil, nil
		}
		return nil, err
	}
	channels, _, err := flattenNetworkChannels(response["ChannelInfos"], request["DBClusterId"].(string), client.RegionId, request["ChannelName"].(string))
	if err != nil {
		return nil, fmt.Errorf("DescribeNetworkChannel RequestId %v: %w", response["RequestId"], err)
	}
	if len(channels) > 1 {
		return nil, fmt.Errorf("DescribeNetworkChannel returned multiple entries for channel %q (RequestId %v)", request["ChannelName"], response["RequestId"])
	}
	if len(channels) == 0 {
		return nil, nil
	}
	return channels[0], nil
}
func waitNetworkChannel(ctx context.Context, data networkChannelModel, client *connectivity.AliyunClient, present bool) (map[string]interface{}, error) {
	for {
		channel, err := describeNetworkChannel(ctx, data, client)
		if err != nil {
			return nil, err
		}
		if (channel != nil) == present {
			return channel, nil
		}
		if err := networkChannelSleep(ctx, time.Second); err != nil {
			return nil, err
		}
	}
}

// Configured values must remain byte-for-byte equal to the plan during Create.
// Read refreshes remote state; creation-only scope inputs are never overwritten.
func flattenNetworkChannelModel(data *networkChannelModel, channel map[string]interface{}, preserveConfigured bool) {
	fields := map[string]*types.String{"db_cluster_id": &data.DBClusterID, "channel_name": &data.ChannelName, "target_db_cluster_id": &data.TargetDBClusterID, "target_ip": &data.TargetIP, "target_port": &data.TargetPort, "notes": &data.Notes, "vpc_id": &data.VPCID, "region_id": &data.RegionID, "target_type": &data.TargetType, "eni_id": &data.ENIID}
	for field, destination := range fields {
		value, _ := channel[field].(string)
		if preserveConfigured && !destination.IsUnknown() && !destination.IsNull() && field != "region_id" && field != "target_type" && field != "eni_id" {
			continue
		}
		if field == "vpc_id" && value == "" && !destination.IsUnknown() && !destination.IsNull() && destination.ValueString() != "" {
			continue
		}
		*destination = types.StringValue(value)
	}
}
func networkChannelPersistable(data networkChannelModel) networkChannelModel {
	for _, value := range []*types.String{&data.TargetDBClusterID, &data.TargetIP, &data.TargetPort, &data.Notes, &data.VPCID, &data.RegionID, &data.TargetType, &data.ENIID} {
		if value.IsUnknown() {
			*value = types.StringNull()
		}
	}
	return data
}
func (r *networkChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data networkChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	timeout, err := networkChannelTimeout(data, "create", 10*time.Minute)
	if err != nil {
		resp.Diagnostics.AddError("Invalid create timeout", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	data.ID = types.StringValue(data.DBClusterID.ValueString() + ":" + data.ChannelName.ValueString())
	request, err := networkChannelRequest(data, r.Meta())
	if err != nil {
		resp.Diagnostics.AddError("Building create request", err.Error())
		return
	}
	request["ClientToken"] = rand.Text()
	for key, value := range map[string]types.String{"TargetDBClusterId": data.TargetDBClusterID, "TargetIp": data.TargetIP, "TargetPort": data.TargetPort, "Notes": data.Notes, "SecurityGroupId": data.SecurityGroupID} {
		if !value.IsUnknown() && !value.IsNull() {
			request[key] = value.ValueString()
		}
	}
	if _, err := networkChannelRPC(ctx, r.Meta(), "CreateNetworkChannel", request); err != nil {
		resp.Diagnostics.AddError("Creating network channel", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, networkChannelPersistable(data))...)
	channel, err := waitNetworkChannel(ctx, data, r.Meta(), true)
	if err != nil {
		resp.Diagnostics.AddError("Waiting for network channel", err.Error())
		return
	}
	flattenNetworkChannelModel(&data, channel, true)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
func (r *networkChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data networkChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	timeout, err := networkChannelTimeout(data, "read", 5*time.Minute)
	if err != nil {
		resp.Diagnostics.AddError("Invalid read timeout", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	channel, err := describeNetworkChannel(ctx, data, r.Meta())
	if err != nil {
		resp.Diagnostics.AddError("Reading network channel", err.Error())
		return
	}
	if channel == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	flattenNetworkChannelModel(&data, channel, false)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
func (r *networkChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var prior, plan networkChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	previous := map[string]types.String{"db_cluster_id": prior.DBClusterID, "channel_name": prior.ChannelName, "target_db_cluster_id": prior.TargetDBClusterID, "target_ip": prior.TargetIP, "target_port": prior.TargetPort, "notes": prior.Notes, "vpc_id": prior.VPCID, "resource_group_id": prior.ResourceGroupID, "security_group_id": prior.SecurityGroupID}
	for field, value := range map[string]types.String{"db_cluster_id": plan.DBClusterID, "channel_name": plan.ChannelName, "target_db_cluster_id": plan.TargetDBClusterID, "target_ip": plan.TargetIP, "target_port": plan.TargetPort, "notes": plan.Notes, "vpc_id": plan.VPCID, "resource_group_id": plan.ResourceGroupID, "security_group_id": plan.SecurityGroupID} {
		if !value.IsUnknown() && !value.Equal(previous[field]) {
			resp.Diagnostics.AddError("Network channel requires replacement", "Changing "+field+" requires replacing the network channel.")
			return
		}
	}
	// Timeouts are provider-local metadata, not a remote channel mutation.
	prior.Timeouts = plan.Timeouts
	for _, operation := range []string{"create", "read", "delete"} {
		if _, err := networkChannelTimeout(prior, operation, time.Minute); err != nil {
			resp.Diagnostics.AddError("Invalid operation timeout", err.Error())
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &prior)...)
}
func (r *networkChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data networkChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	timeout, err := networkChannelTimeout(data, "delete", 10*time.Minute)
	if err != nil {
		resp.Diagnostics.AddError("Invalid delete timeout", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	channel, err := describeNetworkChannel(ctx, data, r.Meta())
	if err != nil {
		resp.Diagnostics.AddError("Reading network channel before deletion", err.Error())
		return
	}
	if channel == nil {
		return
	}
	request, err := networkChannelRequest(data, r.Meta())
	if err != nil {
		resp.Diagnostics.AddError("Building delete request", err.Error())
		return
	}
	request["ClientToken"] = rand.Text()
	if _, err := networkChannelRPC(ctx, r.Meta(), "DeleteNetworkChannel", request); err != nil && !errs.IsExpectedErrors(err, []string{"InvalidDBClusterId.NotFound"}) {
		resp.Diagnostics.AddError("Deleting network channel", err.Error())
		return
	}
	if _, err := waitNetworkChannel(ctx, data, r.Meta(), false); err != nil {
		resp.Diagnostics.AddError("Waiting for network channel deletion", err.Error())
	}
}
func (r *networkChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	cluster, name, err := networkChannelID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid network channel import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("db_cluster_id"), cluster)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("channel_name"), name)...)
}
