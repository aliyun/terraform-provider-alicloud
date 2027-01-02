package cr

import (
	"context"
	stderrors "errors"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	privateLinkEndpointServiceTypeName       = "alicloud_cr_private_link_endpoint_service"
	privateLinkEndpointServiceDefaultModule  = "Registry"
	privateLinkEndpointServiceDefaultTimeout = 15 * time.Minute
)

var (
	_ resource.Resource                = &privateLinkEndpointServiceResource{}
	_ resource.ResourceWithImportState = &privateLinkEndpointServiceResource{}
)

func NewPrivateLinkEndpointServiceResource() resource.Resource {
	return &privateLinkEndpointServiceResource{}
}

type privateLinkEndpointServiceResource struct {
	fwadapt.ResourceBase
}

type privateLinkEndpointServiceResourceModel struct {
	Timeouts   timeouts.Value `tfsdk:"timeouts"`
	Id         types.String   `tfsdk:"id"`
	InstanceId types.String   `tfsdk:"instance_id"`
	ModuleName types.String   `tfsdk:"module_name"`
	ServiceId  types.String   `tfsdk:"service_id"`
	Status     types.String   `tfsdk:"status"`
	RegionId   types.String   `tfsdk:"region_id"`
	Zones      types.List     `tfsdk:"zones"`
	CreateTime types.Int64    `tfsdk:"create_time"`
	ModifyTime types.Int64    `tfsdk:"modify_time"`
}

func (r *privateLinkEndpointServiceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = privateLinkEndpointServiceTypeName
}

func (r *privateLinkEndpointServiceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Container Registry (CR) PrivateLink endpoint service. " +
			"There is no cloud update API: changing instance_id or module_name replaces the endpoint service. " +
			"The timeouts block only changes local operation budgets and does not replace the service.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "The resource ID, in the form `instance_id:service_id`. Components escape colons and backslashes with a leading backslash.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"instance_id": schema.StringAttribute{
				Required:      true,
				Description:   "The ID of the CR Enterprise Edition instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"module_name": schema.StringAttribute{
				Required:      true,
				Description:   "The module that the endpoint service exposes. Valid value: `Registry`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.OneOf("Registry")},
			},
			"service_id": schema.StringAttribute{
				Computed:      true,
				Description:   "The ID of the PrivateLink endpoint service.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the endpoint service. Valid values: `PENDING`, `CREATING`, `VERIFYING`, `RUNNING`, `DELETING`, `FAILED`.",
			},
			"region_id": schema.StringAttribute{
				Computed:      true,
				Description:   "The region ID of the provider where the endpoint service is created.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"zones": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The availability zones of the endpoint service, each as a JSON object string mapping a zone to its vSwitch, for example `{\"cn-hangzhou-h\":\"vsw-xxx\"}`.",
			},
			"create_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation time of the endpoint service, in milliseconds.",
			},
			"modify_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The last modification time of the endpoint service, in milliseconds.",
			},
		},
	}
}

func (r *privateLinkEndpointServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan privateLinkEndpointServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	instanceId := plan.InstanceId.ValueString()
	service := NewPrivateLinkService(r.Meta())

	opTimeout, timeoutDiags := plan.Timeouts.Create(ctx, privateLinkEndpointServiceDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	serviceId, err := service.CreatePrivateLinkEndpointService(opCtx, instanceId, plan.ModuleName.ValueString())
	if err != nil {
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, privateLinkEndpointServiceTypeName, "CreatePrivateLinkEndpointService", errs.AlibabaCloudSdkGoERROR).Error()
		moduleName := plan.ModuleName.ValueString()
		importHint := fmt.Sprintf("take it over with `terraform import %s.<name> %s`", privateLinkEndpointServiceTypeName, privateLinkEndpointServiceID(instanceId, "<service_id>"))
		switch {
		case privateLinkHasErrorCode(err, "EndpointService.AlreadyExists"):
			detail = fmt.Sprintf("%s\n\nAn endpoint service for this module already exists on instance %s. Import it with `terraform import %s.<name> %s` instead of creating a new one.", detail, instanceId, privateLinkEndpointServiceTypeName, privateLinkEndpointServiceID(instanceId, "<service_id>"))
		case stderrors.Is(err, errPrivateLinkEndpointServiceUnresolved):
			detail = fmt.Sprintf("%s\n\nThe create may have been applied even though its response was lost, and the endpoint service of module %s did not show up on instance %s before the operation budget expired. List the endpoint services of the instance and, if the service exists, %s instead of creating a duplicate.", detail, moduleName, instanceId, importHint)
		case stderrors.Is(err, errPrivateLinkEndpointServiceUnattributed):
			detail = fmt.Sprintf("%s\n\nThe create may have been applied even though its response was lost, but the endpoint service list of instance %s named no module for some endpoint services, so they cannot be attributed to module %s. List the endpoint services of the instance, identify the service created for module %s and %s instead of creating a duplicate.", detail, instanceId, moduleName, moduleName, importHint)
		case stderrors.Is(err, errPrivateLinkEndpointServiceAmbiguous):
			detail = fmt.Sprintf("%s\n\nThe create may have been applied even though its response was lost, and several endpoint services match module %s on instance %s. Choose the one created for this configuration from the ids above and %s instead of creating a duplicate.", detail, moduleName, instanceId, importHint)
		case stderrors.Is(err, errPrivateLinkEndpointServiceReconcileFailed):
			detail = fmt.Sprintf("%s\n\nThe create may have been applied even though its outcome is unknown. Confirm that the endpoint services of instance %s can be listed (permission and network reachability), list them to verify whether the service of module %s exists and, if it does, %s instead of creating a duplicate.", detail, instanceId, moduleName, importHint)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreatePrivateLinkEndpointService", privateLinkEndpointServiceTypeName),
			detail,
		)
		return
	}
	id := privateLinkEndpointServiceID(instanceId, serviceId)
	fallback := privateLinkEndpointServiceResourceModel{
		Timeouts:   plan.Timeouts,
		Id:         types.StringValue(id),
		InstanceId: plan.InstanceId,
		ModuleName: plan.ModuleName,
		ServiceId:  types.StringValue(serviceId),
		Status:     types.StringNull(),
		RegionId:   types.StringValue(r.Meta().RegionId),
		Zones:      types.ListNull(types.StringType),
		CreateTime: types.Int64Null(),
		ModifyTime: types.Int64Null(),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &fallback)...)
	if resp.Diagnostics.HasError() {
		return
	}

	stateConf := helper.BuildStateConf([]string{}, []string{privateLinkStatusRunning}, time.Until(deadline), 5*time.Second,
		service.PrivateLinkEndpointServiceStatusRefreshFunc(opCtx, id, []string{privateLinkStatusFailed}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for status %s", privateLinkEndpointServiceTypeName, privateLinkStatusRunning),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}

	object, err := service.DescribePrivateLinkEndpointService(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the endpoint service after create", privateLinkEndpointServiceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetPrivateLinkEndpointService", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, err := privateLinkEndpointServiceState(object, id, service, plan.ModuleName, plan.Timeouts)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: mapping GetPrivateLinkEndpointService response", privateLinkEndpointServiceTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *privateLinkEndpointServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state privateLinkEndpointServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.Id.ValueString() == "" {
		return
	}
	if mismatch := r.privateLinkRegionMismatch(state.RegionId); mismatch != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: region does not match the provider region", privateLinkEndpointServiceTypeName),
			mismatch,
		)
		return
	}
	service := NewPrivateLinkService(r.Meta())
	opTimeout, timeoutDiags := state.Timeouts.Read(ctx, privateLinkEndpointServiceDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	object, err := service.DescribePrivateLinkEndpointService(opCtx, state.Id.ValueString())
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetPrivateLinkEndpointService", privateLinkEndpointServiceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "GetPrivateLinkEndpointService", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, err := privateLinkEndpointServiceState(object, state.Id.ValueString(), service, state.ModuleName, state.Timeouts)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping GetPrivateLinkEndpointService response", privateLinkEndpointServiceTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *privateLinkEndpointServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan privateLinkEndpointServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	var state privateLinkEndpointServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *privateLinkEndpointServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state privateLinkEndpointServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if mismatch := r.privateLinkRegionMismatch(state.RegionId); mismatch != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: region does not match the provider region", privateLinkEndpointServiceTypeName),
			mismatch,
		)
		return
	}
	service := NewPrivateLinkService(r.Meta())
	opTimeout, timeoutDiags := state.Timeouts.Delete(ctx, privateLinkEndpointServiceDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	if err := service.DeletePrivateLinkEndpointService(opCtx, id); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeletePrivateLinkEndpointService", privateLinkEndpointServiceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeletePrivateLinkEndpointService", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), 5*time.Second,
		service.PrivateLinkEndpointServiceStatusRefreshFunc(opCtx, id, []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the endpoint service to be gone", privateLinkEndpointServiceTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *privateLinkEndpointServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, err := parsePrivateLinkEndpointServiceID(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid CR PrivateLink endpoint service import ID", err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// privateLinkRegionMismatch returns an explanation when the recorded region_id
// names a region other than the provider region. Requests are routed through the
// provider region, whose endpoint answers NotFound for an object of another
// region; treating that NotFound as gone would drop a live endpoint service from
// the state or report a successful destroy. It returns an empty string when the
// state carries no region yet (a fresh import) or the regions match.
func (r *privateLinkEndpointServiceResource) privateLinkRegionMismatch(regionId types.String) string {
	if regionId.IsNull() || regionId.IsUnknown() || regionId.ValueString() == "" {
		return ""
	}
	if regionId.ValueString() == r.Meta().RegionId {
		return ""
	}
	return fmt.Sprintf(
		"The endpoint service is recorded in region %s, but the provider is configured for region %s. "+
			"The endpoint service is addressed through the provider region, so a lookup or delete from another region "+
			"can report it as missing while it still exists in %s. Use a provider configured for region %s to manage it; "+
			"the state was left unchanged.",
		regionId.ValueString(), r.Meta().RegionId, regionId.ValueString(), regionId.ValueString(),
	)
}

// privateLinkEndpointServiceState maps a GetPrivateLinkEndpointService response
// into the model. instance_id and service_id come from the composite id so an
// empty API echo cannot overwrite them; module_name keeps the configured value
// and only falls back to the API echo or the single supported module on import.
func privateLinkEndpointServiceState(object map[string]interface{}, id string, service *PrivateLinkService, moduleName types.String, operationTimeouts timeouts.Value) (privateLinkEndpointServiceResourceModel, error) {
	parts, err := parsePrivateLinkEndpointServiceID(id)
	if err != nil {
		return privateLinkEndpointServiceResourceModel{}, err
	}
	zones, err := privateLinkStringList(object["Zones"])
	if err != nil {
		return privateLinkEndpointServiceResourceModel{}, err
	}
	return privateLinkEndpointServiceResourceModel{
		Timeouts:   operationTimeouts,
		Id:         types.StringValue(id),
		InstanceId: types.StringValue(parts[0]),
		ModuleName: privateLinkEndpointServiceModuleName(object, moduleName),
		ServiceId:  types.StringValue(parts[1]),
		Status:     privateLinkNullableString(object["Status"]),
		RegionId:   types.StringValue(service.client.RegionId),
		Zones:      privateLinkEndpointServiceZonesValue(zones),
		CreateTime: types.Int64Value(privateLinkInt64(object["CreateTime"])),
		ModifyTime: types.Int64Value(privateLinkInt64(object["ModifyTime"])),
	}, nil
}

func privateLinkEndpointServiceModuleName(object map[string]interface{}, prior types.String) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != "" {
		return types.StringValue(prior.ValueString())
	}
	if echo := privateLinkString(object["ModuleName"]); echo != "" {
		return types.StringValue(echo)
	}
	return types.StringValue(privateLinkEndpointServiceDefaultModule)
}

func privateLinkNullableString(raw interface{}) types.String {
	value := privateLinkString(raw)
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

func privateLinkEndpointServiceZonesValue(values []string) types.List {
	if values == nil {
		return types.ListNull(types.StringType)
	}
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.ListValueMust(types.StringType, elements)
}
