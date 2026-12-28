package epg

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const egressProxyRuleGroupTypeName = "alicloud_epg_egress_proxy_rule_group"

var (
	_ resource.Resource                = &egressProxyRuleGroupResource{}
	_ resource.ResourceWithImportState = &egressProxyRuleGroupResource{}
)

func NewEgressProxyRuleGroupResource() resource.Resource {
	return &egressProxyRuleGroupResource{}
}

type egressProxyRuleGroupResource struct {
	fwadapt.ResourceBase
}

type egressProxyRuleGroupModel struct {
	Id                       types.String   `tfsdk:"id"`
	Timeouts                 timeouts.Value `tfsdk:"timeouts"`
	EgressProxyRuleGroupId   types.String   `tfsdk:"egress_proxy_rule_group_id"`
	EgressProxyRuleGroupName types.String   `tfsdk:"egress_proxy_rule_group_name"`
	Description              types.String   `tfsdk:"description"`
	EgressProxyIpPoolId      types.String   `tfsdk:"egress_proxy_ip_pool_id"`
	ResourceGroupId          types.String   `tfsdk:"resource_group_id"`
	Tags                     types.Map      `tfsdk:"tags"`
	Status                   types.String   `tfsdk:"status"`
	CreateTime               types.String   `tfsdk:"create_time"`
	RegionId                 types.String   `tfsdk:"region_id"`
}

func (r *egressProxyRuleGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = egressProxyRuleGroupTypeName
}

func (r *egressProxyRuleGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an Egress Proxy Rule Group resource for the EPG product.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It equals the `egress_proxy_rule_group_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_rule_group_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the egress proxy rule group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_rule_group_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the egress proxy rule group. It is 2 to 128 characters long, must start with a letter or a Chinese character, and may contain digits, periods (.), underscores (_) and hyphens (-).",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the egress proxy rule group. It is 2 to 256 characters long and may contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_). Removing the argument clears the description.",
			},
			"egress_proxy_ip_pool_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the egress proxy IP pool associated with the rule group. Removing the argument disassociates the IP pool.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the resource group. Changing it replaces the rule group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "A map of tags assigned to the rule group. Updating the map adds, changes or removes tags through the EPG tag APIs.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the rule group. Valid values are `Provisioning`, `Available`, `Configuring`, `Attaching` and `Detaching`.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the rule group was created, in UTC.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the region.",
			},
		},
	}
}

func (r *egressProxyRuleGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan egressProxyRuleGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	desiredTags := make(map[string]string)
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(opCtx, &desiredTags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	createTagEntries := tagEntries(desiredTags)
	tagsInCreate := make(map[string]string)
	if len(createTagEntries) > tagBatchSize {
		createTagEntries = createTagEntries[:tagBatchSize]
	}
	for _, entry := range createTagEntries {
		key, _ := entry["Key"].(string)
		value, _ := entry["Value"].(string)
		tagsInCreate[key] = value
	}

	request := map[string]interface{}{
		"EgressProxyRuleGroupName": plan.EgressProxyRuleGroupName.ValueString(),
		"ClientToken":              helper.BuildClientToken("CreateEgressProxyRuleGroup"),
	}
	if len(createTagEntries) > 0 {
		request["Tag"] = createTagEntries
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		request["Description"] = plan.Description.ValueString()
	}
	if !plan.EgressProxyIpPoolId.IsNull() && !plan.EgressProxyIpPoolId.IsUnknown() && plan.EgressProxyIpPoolId.ValueString() != "" {
		request["EgressProxyIpPoolId"] = plan.EgressProxyIpPoolId.ValueString()
	}
	if !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown() {
		request["ResourceGroupId"] = plan.ResourceGroupId.ValueString()
	}

	response, err := rpcPost(opCtx, r.Meta(), egressProxyRuleGroupTypeName, "CreateEgressProxyRuleGroup", request, true, ruleGroupCreateTransientCodes...)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateEgressProxyRuleGroup", egressProxyRuleGroupTypeName),
			err.Error(),
		)
		return
	}

	id, _ := response["EgressProxyRuleGroupId"].(string)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: CreateEgressProxyRuleGroup returned no usable EgressProxyRuleGroupId", egressProxyRuleGroupTypeName),
			fmt.Sprintf("The rule group was requested but the response did not carry EgressProxyRuleGroupId, so it cannot be addressed: %v", response),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("egress_proxy_rule_group_id"), types.StringValue(id))...)

	if err := egressProxyRuleGroupWaitAvailable(opCtx, r.Meta(), id, deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for status Available", egressProxyRuleGroupTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}

	if len(desiredTags) > len(tagsInCreate) {
		if err := updateTags(opCtx, r.Meta(), egressProxyRuleGroupTypeName, ruleGroupResourceType, id, tagsInCreate, desiredTags); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: writing tags", egressProxyRuleGroupTypeName),
				err.Error(),
			)
			return
		}
	}

	object, err := describeEgressProxyRuleGroup(opCtx, r.Meta(), egressProxyRuleGroupTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", egressProxyRuleGroupTypeName),
			err.Error(),
		)
		return
	}
	state, stateDiags := egressProxyRuleGroupStateFromObject(opCtx, object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, state)...)
}

func egressProxyRuleGroupWaitAvailable(ctx context.Context, client *client.AliyunClient, id string, deadline time.Time) error {
	stateConf := helper.BuildStateConf(
		[]string{"Provisioning", "Configuring", "Attaching", "Detaching"},
		[]string{"Available"},
		time.Until(deadline),
		3*time.Second,
		stateRefreshFunc(ctx, client, egressProxyRuleGroupTypeName, id, describeEgressProxyRuleGroup),
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func (r *egressProxyRuleGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state egressProxyRuleGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		id = state.EgressProxyRuleGroupId.ValueString()
	}
	if id == "" {
		return
	}
	ctx, cancel := withRequestTimeout(ctx)
	defer cancel()

	object, err := describeEgressProxyRuleGroup(ctx, r.Meta(), egressProxyRuleGroupTypeName, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetEgressProxyRuleGroupAttribute", egressProxyRuleGroupTypeName),
			err.Error(),
		)
		return
	}

	next, stateDiags := egressProxyRuleGroupStateFromObject(ctx, object, &state, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *egressProxyRuleGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state egressProxyRuleGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid resource ID", egressProxyRuleGroupTypeName),
			"The ID of the rule group is empty.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	descriptionChanged := !plan.Description.Equal(state.Description)
	ipPoolChanged := !plan.EgressProxyIpPoolId.Equal(state.EgressProxyIpPoolId)
	attributesChanged := !plan.EgressProxyRuleGroupName.Equal(state.EgressProxyRuleGroupName) ||
		descriptionChanged ||
		ipPoolChanged
	if attributesChanged {
		request := map[string]interface{}{
			"EgressProxyRuleGroupId":   id,
			"EgressProxyRuleGroupName": plan.EgressProxyRuleGroupName.ValueString(),
			"ClientToken":              helper.BuildClientToken("UpdateEgressProxyRuleGroupAttribute"),
		}
		if descriptionChanged {
			if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
				request["Description"] = plan.Description.ValueString()
			} else if !state.Description.IsNull() && state.Description.ValueString() != "" {
				request["Description"] = ""
			}
		}
		if ipPoolChanged {
			if !plan.EgressProxyIpPoolId.IsNull() && !plan.EgressProxyIpPoolId.IsUnknown() {
				request["EgressProxyIpPoolId"] = plan.EgressProxyIpPoolId.ValueString()
			} else if !state.EgressProxyIpPoolId.IsNull() && state.EgressProxyIpPoolId.ValueString() != "" {
				request["EgressProxyIpPoolId"] = ""
			}
		}

		if _, err := rpcPost(opCtx, r.Meta(), egressProxyRuleGroupTypeName, "UpdateEgressProxyRuleGroupAttribute", request, true, ruleGroupUpdateTransientCodes...); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateEgressProxyRuleGroupAttribute", egressProxyRuleGroupTypeName),
				err.Error(),
			)
			return
		}
		if err := egressProxyRuleGroupWaitAvailable(opCtx, r.Meta(), id, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for status Available", egressProxyRuleGroupTypeName),
				errs.WrapErrorf(err, errs.IdMsg, id).Error(),
			)
			return
		}
	}

	oldTags := make(map[string]string)
	if !state.Tags.IsNull() && !state.Tags.IsUnknown() {
		resp.Diagnostics.Append(state.Tags.ElementsAs(opCtx, &oldTags, false)...)
	}
	newTags := make(map[string]string)
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(opCtx, &newTags, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	if err := updateTags(opCtx, r.Meta(), egressProxyRuleGroupTypeName, ruleGroupResourceType, id, oldTags, newTags); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: writing tags", egressProxyRuleGroupTypeName),
			err.Error(),
		)
		return
	}

	object, err := describeEgressProxyRuleGroup(opCtx, r.Meta(), egressProxyRuleGroupTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", egressProxyRuleGroupTypeName),
			err.Error(),
		)
		return
	}
	next, stateDiags := egressProxyRuleGroupStateFromObject(opCtx, object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
}

func (r *egressProxyRuleGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state egressProxyRuleGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := map[string]interface{}{
		"EgressProxyRuleGroupId": id,
		"ClientToken":            helper.BuildClientToken("DeleteEgressProxyRuleGroup"),
	}
	if _, err := rpcPost(opCtx, r.Meta(), egressProxyRuleGroupTypeName, "DeleteEgressProxyRuleGroup", request, true, ruleGroupDeleteTransientCodes...); err != nil {
		if !errs.IsProviderNotFound(err) && !isExactErrorCode(err, ruleGroupNotFoundCode) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteEgressProxyRuleGroup", egressProxyRuleGroupTypeName),
				err.Error(),
			)
			return
		}
	}

	stateConf := helper.BuildStateConf(
		[]string{"Provisioning", "Available", "Configuring", "Attaching", "Detaching"},
		[]string{},
		time.Until(deadline),
		3*time.Second,
		stateRefreshFunc(opCtx, r.Meta(), egressProxyRuleGroupTypeName, id, describeEgressProxyRuleGroup),
	)
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the rule group to be deleted", egressProxyRuleGroupTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *egressProxyRuleGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("egress_proxy_rule_group_id"), types.StringValue(req.ID))...)
}

func egressProxyRuleGroupStateFromObject(ctx context.Context, object map[string]interface{}, prior *egressProxyRuleGroupModel, id, regionId string) (*egressProxyRuleGroupModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	state := *prior
	state.Id = types.StringValue(id)
	state.EgressProxyRuleGroupId = types.StringValue(id)
	state.EgressProxyRuleGroupName = types.StringValue(objectString(object, "EgressProxyRuleGroupName"))
	state.Description = stringState(objectString(object, "Description"), prior.Description)
	state.EgressProxyIpPoolId = stringState(objectString(object, "EgressProxyIpPoolId"), prior.EgressProxyIpPoolId)
	state.ResourceGroupId = stringState(objectString(object, "ResourceGroupId"), prior.ResourceGroupId)
	state.Status = types.StringValue(objectString(object, "Status"))
	state.CreateTime = types.StringValue(timeString(object, "CreateTime"))
	state.RegionId = types.StringValue(regionId)

	tags, tagDiags := mapState(ctx, tagsFromObject(object), prior.Tags)
	diags.Append(tagDiags...)
	state.Tags = tags
	return &state, diags
}
