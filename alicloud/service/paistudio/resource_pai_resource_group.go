package paistudio

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                     = (*resourceGroupResource)(nil)
	_ resource.ResourceWithImportState      = (*resourceGroupResource)(nil)
	_ resource.ResourceWithConfigValidators = (*resourceGroupResource)(nil)
	_ resource.ResourceWithModifyPlan       = (*resourceGroupResource)(nil)
)

// resourceGroupUserVpcAttrTypes declares the fields of the user_vpc block so
// the state mapper can build the nested object without a schema round trip.
var resourceGroupUserVpcAttrTypes = map[string]attr.Type{
	"vpc_id":            types.StringType,
	"switch_id":         types.StringType,
	"security_group_id": types.StringType,
	"default_route":     types.StringType,
	"role_arn":          types.StringType,
	"extended_cidrs":    types.ListType{ElemType: types.StringType},
}

func NewResourceGroupResource() resource.Resource {
	return &resourceGroupResource{}
}

// resourceGroupResource manages a PAI Studio resource group. The API is
// ROA/RESTful; the resource delegates the lifecycle calls to the shared Service
// and keeps only the schema, state mapping and import semantics here.
type resourceGroupResource struct {
	fwadapt.ResourceBase
}

type resourceGroupResourceModel struct {
	Id                        types.String   `tfsdk:"id"`
	Timeouts                  timeouts.Value `tfsdk:"timeouts"`
	ResourceGroupName         types.String   `tfsdk:"resource_group_name"`
	Description               types.String   `tfsdk:"description"`
	ResourceType              types.String   `tfsdk:"resource_type"`
	ComputingResourceProvider types.String   `tfsdk:"computing_resource_provider"`
	RegionId                  types.String   `tfsdk:"region_id"`
	Status                    types.String   `tfsdk:"status"`
	UserVpc                   types.Object   `tfsdk:"user_vpc"`
	CreateTime                types.String   `tfsdk:"create_time"`
	GmtModifiedTime           types.String   `tfsdk:"gmt_modified_time"`
	CreatorId                 types.String   `tfsdk:"creator_id"`
	WorkspaceId               types.String   `tfsdk:"workspace_id"`
	ClusterId                 types.String   `tfsdk:"cluster_id"`
	SupportRdma               types.Bool     `tfsdk:"support_rdma"`
	Version                   types.String   `tfsdk:"version"`
	Unbind                    types.Bool     `tfsdk:"unbind"`
	Tags                      types.Map      `tfsdk:"tags"`
	ResourceTypeName          types.String   `tfsdk:"resource_type_name"`
}

func (r *resourceGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = resourceGroupTypeName
}

func (r *resourceGroupResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{resourceGroupUnbindUserVpcConflictValidator{}}
}

// resourceGroupUnbindUserVpcConflictValidator rejects a configuration that
// combines unbind=true with a configured user_vpc block. The conflict is a
// value-level constraint of the configuration, so checking it here covers
// create, update and replacement plans alike instead of only the update path.
type resourceGroupUnbindUserVpcConflictValidator struct{}

func (v resourceGroupUnbindUserVpcConflictValidator) Description(context.Context) string {
	return "unbind = true cannot be combined with a configured user_vpc block."
}

func (v resourceGroupUnbindUserVpcConflictValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v resourceGroupUnbindUserVpcConflictValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config resourceGroupResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !resourceGroupUnbindUserVpcConflict(config) {
		return
	}
	resp.Diagnostics.AddAttributeError(
		path.Root("unbind"),
		fmt.Sprintf("Invalid %s configuration: unbind conflicts with user_vpc", resourceGroupTypeName),
		"`unbind = true` is only valid together with removing the `user_vpc` block: the resource group cannot be unbound from and bound to a VPC in the same configuration. Remove `user_vpc` and keep `unbind = true`, or remove `unbind` to keep the VPC.",
	)
}

func resourceGroupUnbindUserVpcConflict(model resourceGroupResourceModel) bool {
	return !model.Unbind.IsNull() && !model.Unbind.IsUnknown() && model.Unbind.ValueBool() &&
		!model.UserVpc.IsNull() && !model.UserVpc.IsUnknown()
}

func (r *resourceGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a PAI Studio (PAI) resource group resource. A resource group is the compute resource pool of PAI and can be connected to a user VPC.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the PAI resource group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_group_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the PAI resource group.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the PAI resource group. Removing the argument clears the stored description on update.",
			},
			"resource_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The type of the PAI resource group. Valid values: `Ecs`, `Lingjun`. Changing this creates a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("Ecs", "Lingjun"),
				},
			},
			"computing_resource_provider": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The compute resource provider of the PAI resource group. Valid values: `Ecs`, `Lingjun`. `GetResourceGroup` declares this field but can return it empty; refresh keeps the configured value when no non-empty value is returned, and import leaves it unset in that case. Changing this creates a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("Ecs", "Lingjun"),
				},
			},
			"version": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The version of the PAI resource group, effective only when `resource_type` is `Ecs`. Valid values: `1.0`, `2.0`. Changing this creates a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("1.0", "2.0"),
				},
			},
			"unbind": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to unbind the resource group from its connected VPC. This argument is write-only and is required to be `true` when removing a bound `user_vpc` block on update; a known null or false value is rejected during planning, while an unknown value is deferred to the apply-time guard so the existing binding cannot be detached implicitly. On a resource group without a bound VPC it is ignored and kept in state. `unbind = true` cannot be combined with a configured `user_vpc` block: the combination is rejected at plan time. It is never returned by the API and is not recovered by import.",
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "The tags of the PAI resource group. Removing `tags` from the configuration keeps the existing remote tags; set `tags = {}` to remove all tags.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region ID of the PAI resource group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the PAI resource group.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the PAI resource group was created, in ISO 8601 UTC format.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gmt_modified_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the PAI resource group was last modified, in ISO 8601 UTC format.",
			},
			"creator_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the user who created the PAI resource group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"workspace_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the workspace the PAI resource group belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"cluster_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the cluster the PAI resource group belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"support_rdma": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the PAI resource group supports RDMA.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_type_name": schema.StringAttribute{
				Computed:    true,
				Description: "The resource type name used by the tagging APIs. The value is always `ResourceGroup`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
			// user_vpc is a block rather than a nested attribute: the provider
			// serves native Framework resources at protocol v5, where top-level
			// nested attributes are rejected while blocks are accepted.
			"user_vpc": schema.SingleNestedBlock{
				Description: "The VPC connection of the PAI resource group. Removing a bound block requires `unbind = true` to explicitly confirm the detach; otherwise the plan is rejected and the existing binding is preserved. After import, either configure the refreshed block to preserve the binding or remove it together with `unbind = true` to detach. Setting `unbind = true` together with this block is rejected at plan time. The binding cannot be changed while it is connected: unbind first, then configure the new block.",
				Validators: []validator.Object{
					objectvalidator.AlsoRequires(
						path.MatchRoot("user_vpc").AtName("vpc_id"),
						path.MatchRoot("user_vpc").AtName("switch_id"),
						path.MatchRoot("user_vpc").AtName("security_group_id"),
					),
				},
				Attributes: map[string]schema.Attribute{
					"vpc_id": schema.StringAttribute{
						Optional:    true,
						Description: "The ID of the VPC.",
						Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
					},
					"switch_id": schema.StringAttribute{
						Optional:    true,
						Description: "The ID of the vSwitch.",
						Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
					},
					"security_group_id": schema.StringAttribute{
						Optional:    true,
						Description: "The ID of the security group.",
						Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
					},
					"default_route": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "The default route. Valid values: `eth0` (via the public gateway) and `eth1` (via the user elastic network interface and the private gateway). When the argument is omitted during another update, the API clears it and the attribute remains unset.",
						Validators: []validator.String{
							stringvalidator.OneOf("eth0", "eth1"),
						},
					},
					"role_arn": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "The RAM role ARN used for OSS access, for example `acs:ram::1234567890:role/AliyunPAIDLCDefaultRole`. When the argument is omitted during another update, the API applies its default role and the returned value is kept.",
						Validators: []validator.String{
							stringvalidator.LengthAtLeast(1),
						},
					},
					"extended_cidrs": schema.ListAttribute{
						Computed:    true,
						ElementType: types.StringType,
						Description: "The extended CIDR blocks of the VPC.",
					},
				},
			},
		},
	}
}

func (r *resourceGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]interface{}{
		"Name": plan.ResourceGroupName.ValueString(),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		body["Description"] = plan.Description.ValueString()
	}
	if !plan.ResourceType.IsNull() && !plan.ResourceType.IsUnknown() {
		body["ResourceType"] = plan.ResourceType.ValueString()
	}
	if !plan.ComputingResourceProvider.IsNull() && !plan.ComputingResourceProvider.IsUnknown() {
		body["ComputingResourceProvider"] = plan.ComputingResourceProvider.ValueString()
	}
	if !plan.Version.IsNull() && !plan.Version.IsUnknown() {
		body["Version"] = plan.Version.ValueString()
	}
	if userVpc, ok := expandResourceGroupUserVpc(plan.UserVpc); ok {
		body["UserVpc"] = userVpc
	}
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		tags := make(map[string]string)
		resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(tags) > 0 {
			body["Tag"] = expandResourceGroupTags(tags)
		}
	}

	createTimeout, timeoutDiags := plan.Timeouts.Create(ctx, resourceGroupCreateTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	service := NewService(r.Meta())
	response, err := service.CreateResourceGroup(opCtx, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", resourceGroupTypeName),
			err.Error(),
		)
		return
	}
	id := stringValue(response, "ResourceGroupID", "ResourceGroupId", "resourceGroupID", "resourceGroupId")

	// Persist the identity and the configured fields before the read-back so a
	// failed GetResourceGroup keeps the created resource manageable. Unknown
	// computed values are resolved to null so no unknown value enters state.
	identity := plan
	identity.Id = types.StringValue(id)
	identity.RegionId = types.StringValue(r.Meta().RegionId)
	identity.ResourceTypeName = types.StringValue(resourceGroupConstResourceTypeName)
	identity.Status = types.StringNull()
	identity.CreateTime = types.StringNull()
	identity.GmtModifiedTime = types.StringNull()
	identity.CreatorId = types.StringNull()
	identity.WorkspaceId = types.StringNull()
	identity.ClusterId = types.StringNull()
	identity.SupportRdma = types.BoolNull()
	identity.UserVpc = knownUserVpcForState(plan.UserVpc)
	if identity.Description.IsUnknown() {
		identity.Description = types.StringNull()
	}
	if identity.ResourceType.IsUnknown() {
		identity.ResourceType = types.StringNull()
	}
	if identity.ComputingResourceProvider.IsUnknown() {
		identity.ComputingResourceProvider = types.StringNull()
	}
	if identity.Version.IsUnknown() {
		identity.Version = types.StringNull()
	}
	if identity.Unbind.IsUnknown() {
		identity.Unbind = types.BoolNull()
	}
	if identity.Tags.IsUnknown() {
		identity.Tags = types.MapNull(types.StringType)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &identity)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := service.DescribeResourceGroup(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading back via GetResourceGroup", resourceGroupTypeName),
			err.Error()+" The resource group was created and its identity has been retained in state so it can be refreshed or destroyed.",
		)
		return
	}
	state := resourceGroupState(object, &identity, id, r.Meta().RegionId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *resourceGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, timeoutDiags := state.Timeouts.Read(ctx, resourceGroupReadTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	object, err := NewService(r.Meta()).DescribeResourceGroup(opCtx, state.Id.ValueString())
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", resourceGroupTypeName),
			err.Error(),
		)
		return
	}
	next := resourceGroupState(object, &state, state.Id.ValueString(), r.Meta().RegionId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *resourceGroupResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Create and destroy do not represent removing a previously bound block.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state resourceGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Defer unknown values to the apply-time Update guard.
	if !plan.Unbind.IsUnknown() && resourceGroupMissingExplicitUnbind(plan, state) {
		resp.Diagnostics.AddAttributeError(
			path.Root("unbind"),
			"Missing explicit VPC unbind",
			"The prior state contains a `user_vpc` binding but the configuration omits that block. Set `unbind = true` to confirm the detach, or restore the `user_vpc` block to preserve the existing VPC binding.",
		)
	}
}

func (r *resourceGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resourceGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An Optional+Computed tags value omitted from the configuration plans as
	// the prior state (or unknown when the prior state has none); normalize an
	// unresolved value to the prior state before diffing.
	if plan.Tags.IsUnknown() {
		plan.Tags = state.Tags
	}

	id := state.Id.ValueString()
	unbindConfigured := !plan.Unbind.IsNull() && !plan.Unbind.IsUnknown() && plan.Unbind.ValueBool()
	unbindChanged := !plan.Unbind.Equal(state.Unbind)
	// UpdateResourceGroup rejects changes to the bound VPC connection
	// ("you cannot update vpc information directly, please unbind it first"), so
	// reject a bound-to-bound binding change locally with the supported
	// sequence. Only the binding identity fields are checked here; other
	// user_vpc attributes are left to the API.
	if userVpcChangedWhileBound(plan.UserVpc, state.UserVpc) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: user_vpc cannot be changed while bound", resourceGroupTypeName),
			"UpdateResourceGroup does not allow changing the VPC binding (`vpc_id`, `switch_id`, `security_group_id`) of a bound resource group. Remove the `user_vpc` block to unbind it, apply, then configure the new `user_vpc` block and apply again.",
		)
		return
	}
	if resourceGroupUnbindUserVpcConflict(plan) {
		resp.Diagnostics.AddAttributeError(
			path.Root("unbind"),
			fmt.Sprintf("Invalid %s configuration: unbind conflicts with user_vpc", resourceGroupTypeName),
			"`unbind = true` is only valid together with removing the `user_vpc` block: the resource group cannot be unbound from and bound to a VPC in the same configuration. Remove `user_vpc` and keep `unbind = true`, or remove `unbind` to keep the VPC.",
		)
		return
	}

	// UpdateResourceGroup carries Name, Description, UserVpc and Unbind. Send
	// the full desired Name/Description/UserVpc so the request is
	// self-consistent. Removing a bound block is destructive and requires the
	// same explicit unbind=true confirmation enforced by ModifyPlan.
	if resourceGroupMissingExplicitUnbind(plan, state) {
		resp.Diagnostics.AddAttributeError(
			path.Root("unbind"),
			"Missing explicit VPC unbind",
			"The prior state contains a `user_vpc` binding but the configuration omits that block. Set `unbind = true` to confirm the detach, or restore the `user_vpc` block to preserve the existing VPC binding.",
		)
		return
	}
	boundVpc := !state.UserVpc.IsNull() && !state.UserVpc.IsUnknown()
	removingVpc := boundVpc && plan.UserVpc.IsNull()
	unbindAction := removingVpc || (unbindConfigured && unbindChanged && boundVpc)

	updateBody := map[string]interface{}{
		"Name": plan.ResourceGroupName.ValueString(),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		updateBody["Description"] = plan.Description.ValueString()
	} else if !state.Description.IsNull() && !state.Description.IsUnknown() && state.Description.ValueString() != "" {
		updateBody["Description"] = ""
	}
	if unbindAction {
		updateBody["Unbind"] = true
	} else {
		if userVpc, ok := expandResourceGroupUserVpc(plan.UserVpc); ok {
			updateBody["UserVpc"] = userVpc
		}
		if boundVpc && unbindChanged && !plan.Unbind.IsNull() && !plan.Unbind.IsUnknown() && !plan.Unbind.ValueBool() {
			updateBody["Unbind"] = false
		}
	}

	updateTimeout, timeoutDiags := plan.Timeouts.Update(ctx, resourceGroupUpdateTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	service := NewService(r.Meta())

	if _, err := service.UpdateResourceGroup(opCtx, id, updateBody); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", resourceGroupTypeName),
			err.Error(),
		)
		return
	}

	if err := applyResourceGroupTagChanges(opCtx, service, id, r.Meta().RegionId, state.Tags, plan.Tags); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: updating tags", resourceGroupTypeName),
			err.Error(),
		)
		return
	}

	object, err := service.DescribeResourceGroup(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading back via GetResourceGroup", resourceGroupTypeName),
			err.Error(),
		)
		return
	}
	next := resourceGroupState(object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *resourceGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resourceGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiags := state.Timeouts.Delete(ctx, resourceGroupDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	if err := NewService(r.Meta()).DeleteResourceGroup(opCtx, state.Id.ValueString()); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", resourceGroupTypeName),
			err.Error(),
		)
	}
}

func (r *resourceGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if strings.TrimSpace(req.ID) == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s", resourceGroupTypeName),
			"The import ID must not be empty or whitespace: provide the PAI resource group ID, for example `rgf0zhfqn1d4ity2`.",
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// expandResourceGroupUserVpc maps the configured user_vpc block onto the API
// object. extended_cidrs is read-only and is never sent; role_arn is accepted
// by the Create and Update UserVpc contract and is sent when configured.
func expandResourceGroupUserVpc(object types.Object) (map[string]interface{}, bool) {
	if object.IsNull() || object.IsUnknown() {
		return nil, false
	}
	attributes := object.Attributes()
	userVpc := map[string]interface{}{}
	for _, field := range []struct {
		attr string
		api  string
	}{
		{"vpc_id", "VpcId"},
		{"switch_id", "SwitchId"},
		{"security_group_id", "SecurityGroupId"},
		{"default_route", "DefaultRoute"},
		{"role_arn", "RoleArn"},
	} {
		value, ok := attributes[field.attr].(types.String)
		if !ok || value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
			continue
		}
		userVpc[field.api] = value.ValueString()
	}
	if len(userVpc) == 0 {
		return nil, false
	}
	return userVpc, true
}

func resourceGroupMissingExplicitUnbind(plan, state resourceGroupResourceModel) bool {
	boundVpc := !state.UserVpc.IsNull() && !state.UserVpc.IsUnknown()
	if !boundVpc || !plan.UserVpc.IsNull() {
		return false
	}
	return plan.Unbind.IsNull() || plan.Unbind.IsUnknown() || !plan.Unbind.ValueBool()
}

// userVpcChangedWhileBound reports whether a configured VPC binding identity
// field differs between the plan and the bound state. Values omitted from the
// configuration are ignored.
func userVpcChangedWhileBound(plan, state types.Object) bool {
	if plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() {
		return false
	}
	planAttributes, stateAttributes := plan.Attributes(), state.Attributes()
	for _, name := range []string{"vpc_id", "switch_id", "security_group_id"} {
		planned, ok := planAttributes[name].(types.String)
		if !ok || planned.IsNull() || planned.IsUnknown() {
			continue
		}
		current, ok := stateAttributes[name].(types.String)
		if !ok || current.IsNull() || current.IsUnknown() {
			continue
		}
		if planned.ValueString() != current.ValueString() {
			return true
		}
	}
	return false
}

// knownUserVpcForState resolves unknown computed child values of a planned
// user_vpc block to null so the identity state written before the read-back
// never carries unknown values.
func knownUserVpcForState(object types.Object) types.Object {
	if object.IsNull() || object.IsUnknown() {
		return types.ObjectNull(resourceGroupUserVpcAttrTypes)
	}
	attributes := object.Attributes()
	resolved := make(map[string]attr.Value, len(resourceGroupUserVpcAttrTypes))
	for name := range resourceGroupUserVpcAttrTypes {
		value, ok := attributes[name]
		if !ok || value == nil || value.IsUnknown() {
			if name == "extended_cidrs" {
				resolved[name] = types.ListNull(types.StringType)
			} else {
				resolved[name] = types.StringNull()
			}
			continue
		}
		resolved[name] = value
	}
	return types.ObjectValueMust(resourceGroupUserVpcAttrTypes, resolved)
}

// expandResourceGroupTags maps the configured tags to the API tag list.
func expandResourceGroupTags(tags map[string]string) []map[string]interface{} {
	keys := make([]string, 0, len(tags))
	for key := range tags {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]map[string]interface{}, 0, len(keys))
	for _, key := range keys {
		out = append(out, map[string]interface{}{
			"Key":   key,
			"Value": tags[key],
		})
	}
	return out
}

func applyResourceGroupTagChanges(ctx context.Context, service *Service, id, regionID string, prior, desired types.Map) error {
	priorTags := map[string]string{}
	if !prior.IsNull() && !prior.IsUnknown() {
		if diags := prior.ElementsAs(ctx, &priorTags, false); diags.HasError() {
			return fmt.Errorf("reading prior tags from state: %v", diags)
		}
	}
	desiredTags := map[string]string{}
	if !desired.IsNull() && !desired.IsUnknown() {
		if diags := desired.ElementsAs(ctx, &desiredTags, false); diags.HasError() {
			return fmt.Errorf("reading planned tags: %v", diags)
		}
	}
	changed := map[string]string{}
	for key, value := range desiredTags {
		if old, ok := priorTags[key]; !ok || old != value {
			changed[key] = value
		}
	}
	removed := make([]string, 0)
	for key := range priorTags {
		if _, ok := desiredTags[key]; !ok {
			removed = append(removed, key)
		}
	}
	if len(changed) > 0 {
		if err := service.TagResourceGroup(ctx, id, regionID, changed); err != nil {
			return err
		}
	}
	if len(removed) > 0 {
		if err := service.UntagResourceGroup(ctx, id, regionID, removed); err != nil {
			return err
		}
	}
	return nil
}

// resourceGroupState maps a GetResourceGroup response onto the resource model.
// Input attributes the API omits keep the prior value so a response that does
// not echo a field does not turn into a permanent diff.
func resourceGroupState(object map[string]interface{}, prior *resourceGroupResourceModel, id, regionID string) resourceGroupResourceModel {
	var p resourceGroupResourceModel
	if prior != nil {
		p = *prior
	}
	resourceId := stringValue(object, "ResourceGroupID", "ResourceGroupId", "resourceGroupID", "resourceGroupId")
	if resourceId == "" {
		resourceId = id
	}
	return resourceGroupResourceModel{
		Id:                        types.StringValue(resourceId),
		Timeouts:                  p.Timeouts,
		ResourceGroupName:         respStrValue(object, p.ResourceGroupName, "Name"),
		Description:               descriptionState(object, p.Description),
		ResourceType:              respCanonicalEnumValue(object, p.ResourceType, "ResourceType"),
		ComputingResourceProvider: respCanonicalEnumValue(object, p.ComputingResourceProvider, "ComputingResourceProvider"),
		RegionId:                  types.StringValue(regionID),
		Status:                    strValue(object, "Status"),
		UserVpc:                   userVpcState(object, p.UserVpc),
		CreateTime:                strValue(object, "GmtCreatedTime", "CreateTime"),
		GmtModifiedTime:           strValue(object, "GmtModifiedTime"),
		CreatorId:                 strValue(object, "CreatorID", "CreatorId"),
		WorkspaceId:               strValue(object, "WorkspaceID", "WorkspaceId"),
		ClusterId:                 strValue(object, "ClusterID", "ClusterId"),
		SupportRdma:               respBoolValue(object, "SupportRDMA", "SupportRdma"),
		Version:                   respStrValue(object, p.Version, "Version"),
		Unbind:                    knownOrNullBool(p.Unbind),
		Tags:                      tagsState(object, p.Tags),
		ResourceTypeName:          types.StringValue(resourceGroupConstResourceTypeName),
	}
}

func userVpcState(object map[string]interface{}, prior types.Object) types.Object {
	raw, ok := object["UserVpc"]
	if !ok {
		// The response omitted UserVpc: keep the prior value rather than
		// inventing a detach, resolving any unknown computed child of the
		// prior plan so no unknown value reaches state.
		return knownUserVpcForState(prior)
	}
	if raw == nil {
		// An explicit null reports that no VPC is bound.
		return types.ObjectNull(resourceGroupUserVpcAttrTypes)
	}
	userVpc, isMap := raw.(map[string]interface{})
	if !isMap || !userVpcHasBinding(userVpc) {
		// The response carried a UserVpc object with no binding: the VPC is
		// detached (for example after an unbind update).
		return types.ObjectNull(resourceGroupUserVpcAttrTypes)
	}
	var priorAttr map[string]attr.Value
	if !prior.IsNull() && !prior.IsUnknown() {
		priorAttr = prior.Attributes()
	}
	attributes := map[string]attr.Value{
		"vpc_id":            respStrValue(userVpc, priorStringAttr(priorAttr, "vpc_id"), "VpcId"),
		"switch_id":         respStrValue(userVpc, priorStringAttr(priorAttr, "switch_id"), "SwitchId"),
		"security_group_id": respStrValue(userVpc, priorStringAttr(priorAttr, "security_group_id"), "SecurityGroupId"),
		"default_route":     respStrValue(userVpc, priorStringAttr(priorAttr, "default_route"), "DefaultRoute"),
		"role_arn":          respStrValue(userVpc, priorStringAttr(priorAttr, "role_arn"), "RoleArn"),
		"extended_cidrs":    computedStringListState(userVpc, "ExtendedCIDRs"),
	}
	return types.ObjectValueMust(resourceGroupUserVpcAttrTypes, attributes)
}

func userVpcHasBinding(object map[string]interface{}) bool {
	if object == nil {
		return false
	}
	for _, key := range []string{"VpcId", "SwitchId", "SecurityGroupId"} {
		if stringValue(object, key) != "" {
			return true
		}
	}
	return len(stringListValue(object, "ExtendedCIDRs")) > 0
}

func priorStringAttr(attributes map[string]attr.Value, key string) types.String {
	if attributes == nil {
		return types.StringNull()
	}
	value, ok := attributes[key].(types.String)
	if !ok || value.IsUnknown() {
		return types.StringNull()
	}
	return value
}

// respCanonicalEnumValue reads an enum field whose API spelling may differ in
// case from the documented value (GetResourceGroup documents
// ComputingResourceProvider as `Ecs`/`Lingjun` while its response example uses
// `ECS`). The documented spelling is restored so a case-only difference never
// triggers a permanent diff or a RequiresReplace replacement. When the response
// omits the field, the prior (configured) value is kept.
func respCanonicalEnumValue(object map[string]interface{}, prior types.String, keys ...string) types.String {
	if value := canonicalResourceTypeValue(stringValue(object, keys...)); value != "" {
		return types.StringValue(value)
	}
	return knownOrNullString(prior)
}

func canonicalResourceTypeValue(value string) string {
	switch {
	case value == "":
		return ""
	case strings.EqualFold(value, "Ecs"):
		return "Ecs"
	case strings.EqualFold(value, "Lingjun"):
		return "Lingjun"
	}
	return value
}

func respStrValue(object map[string]interface{}, prior types.String, keys ...string) types.String {
	if value := stringValue(object, keys...); value != "" {
		return types.StringValue(value)
	}
	return knownOrNullString(prior)
}

func strValue(object map[string]interface{}, keys ...string) types.String {
	if value := stringValue(object, keys...); value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func respBoolValue(object map[string]interface{}, keys ...string) types.Bool {
	if value, ok := boolValue(object, keys...); ok {
		return types.BoolValue(value)
	}
	return types.BoolNull()
}

func descriptionState(object map[string]interface{}, prior types.String) types.String {
	if object == nil {
		return knownOrNullString(prior)
	}
	raw, ok := object["Description"]
	if !ok || raw == nil {
		return knownOrNullString(prior)
	}
	value, ok := raw.(string)
	if !ok {
		return knownOrNullString(prior)
	}
	if value == "" {
		if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == "" {
			return types.StringValue("")
		}
		return types.StringNull()
	}
	return types.StringValue(value)
}

func tagsState(object map[string]interface{}, prior types.Map) types.Map {
	if object == nil {
		return knownOrNullMap(prior)
	}
	raw, ok := object["Tags"]
	if !ok || raw == nil {
		return knownOrNullMap(prior)
	}
	list, _ := raw.([]interface{})
	values := map[string]attr.Value{}
	for _, item := range list {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key := stringValue(entry, "TagKey", "Key", "key")
		if key == "" {
			continue
		}
		values[key] = types.StringValue(stringValue(entry, "TagValue", "Value", "value"))
	}
	if len(values) == 0 {
		// The response reported an empty tag list: record an empty map so a
		// configured `tags = {}` and an import round-trip agree.
		return types.MapValueMust(types.StringType, map[string]attr.Value{})
	}
	return types.MapValueMust(types.StringType, values)
}

// computedStringListState maps a computed-only list attribute. An absent field
// reads back as null; a present field (including an empty array) maps to the
// reported list.
func computedStringListState(object map[string]interface{}, keys ...string) types.List {
	if object == nil {
		return types.ListNull(types.StringType)
	}
	for _, key := range keys {
		raw, ok := object[key]
		if !ok || raw == nil {
			continue
		}
		array, ok := raw.([]interface{})
		if !ok {
			continue
		}
		elements := make([]attr.Value, 0, len(array))
		for _, item := range array {
			if value, ok := item.(string); ok {
				elements = append(elements, types.StringValue(value))
			}
		}
		return types.ListValueMust(types.StringType, elements)
	}
	return types.ListNull(types.StringType)
}

func knownOrNullString(prior types.String) types.String {
	if prior.IsUnknown() {
		return types.StringNull()
	}
	return prior
}

func knownOrNullBool(prior types.Bool) types.Bool {
	if prior.IsUnknown() {
		return types.BoolNull()
	}
	return prior
}

func knownOrNullMap(prior types.Map) types.Map {
	if prior.IsUnknown() {
		return types.MapNull(types.StringType)
	}
	return prior
}
