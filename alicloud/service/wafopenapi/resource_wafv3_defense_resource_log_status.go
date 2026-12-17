package wafopenapi

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	wafv3DefenseResourceLogStatusTypeName      = "alicloud_wafv3_defense_resource_log_status"
	wafv3DefenseResourceLogStatusSettleTimeout = 30 * time.Second
)

var (
	_ resource.Resource                = &wafv3DefenseResourceLogStatusResource{}
	_ resource.ResourceWithImportState = &wafv3DefenseResourceLogStatusResource{}
)

// NewWafv3DefenseResourceLogStatusResource returns the protection object log switch resource.
func NewWafv3DefenseResourceLogStatusResource() resource.Resource {
	return &wafv3DefenseResourceLogStatusResource{}
}

type wafv3DefenseResourceLogStatusResource struct {
	fwadapt.ResourceBase
}

type wafv3DefenseResourceLogStatusResourceModel struct {
	Id         types.String   `tfsdk:"id"`
	InstanceId types.String   `tfsdk:"instance_id"`
	Resource   types.String   `tfsdk:"resource"`
	Status     types.Bool     `tfsdk:"status"`
	Timeouts   timeouts.Value `tfsdk:"timeouts"`
}

func (r *wafv3DefenseResourceLogStatusResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = wafv3DefenseResourceLogStatusTypeName
}

func (r *wafv3DefenseResourceLogStatusResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the log collection switch of a WAF 3.0 protection object. Creating the resource sets the switch to the configured `status`, updating it switches the value and destroying it turns log collection off. The protection object itself is not created, changed otherwise or deleted.",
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
				Description: "The ID of the resource, in the form `<instance_id>:<resource>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the WAF 3.0 instance that owns the protection object, such as `waf-cn-zz11zcl****`. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource": schema.StringAttribute{
				Required:    true,
				Description: "The name of the protection object whose log collection switch is managed, for example an ALB protection object such as `alb-wewbb23dfsetetcic1242-0****`. The name is returned by `DescribeDefenseResources` (`Resources[].Resource`) and can be filtered by `product=alb`. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.BoolAttribute{
				Required:    true,
				Description: "Whether log collection is enabled for the protection object. `true` enables it and `false` disables it.",
			},
		},
	}
}

func (r *wafv3DefenseResourceLogStatusResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan wafv3DefenseResourceLogStatusResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, wafv3DefenseResourceLogStatusSettleTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	instanceId := plan.InstanceId.ValueString()
	resourceName := plan.Resource.ValueString()
	status := plan.Status.ValueBool()

	service := NewWafOpenapiService(r.Meta())
	if err := wafv3DefenseResourceLogStatusRequireExisting(opCtx, service, instanceId, resourceName); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: verifying the protection object", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}

	state := plan
	state.Id = types.StringValue(wafv3DefenseResourceLogStatusId(instanceId, resourceName))
	if err := service.ModifyWafv3DefenseResourceLogStatus(opCtx, instanceId, resourceName, status); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling ModifyResourceLogStatus", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		if wafv3DefenseResourceLogStatusWriteOutcomeUnknown(err) {
			// The write may have been accepted even though the client saw an error
			// (in-flight cancellation or an undecodable response). Keep the identity
			// so a switch that was actually turned on stays tracked; a refresh drops
			// it again if the switch turns out to be absent.
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		}
		return
	}
	if err := wafv3DefenseResourceLogStatusConfirm(opCtx, service, &state); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: confirming the log status", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		// The write already reached the service; keep the identity so the switch
		// stays tracked and can be turned off instead of leaking untracked.
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *wafv3DefenseResourceLogStatusResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state wafv3DefenseResourceLogStatusResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, resourceName, err := wafv3DefenseResourceLogStatusParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid resource ID", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}
	state.Id = types.StringValue(wafv3DefenseResourceLogStatusId(instanceId, resourceName))
	state.InstanceId = types.StringValue(instanceId)
	state.Resource = types.StringValue(resourceName)

	service := NewWafOpenapiService(r.Meta())
	names, err := service.DescribeWafv3DefenseResourceNames(ctx, instanceId)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: listing the protection objects", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}
	if _, ok := names[resourceName]; !ok {
		resp.State.RemoveResource(ctx)
		return
	}
	status, found, err := service.DescribeWafv3DefenseResourceLogStatus(ctx, instanceId, resourceName)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeResourceLogStatus", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	state.Status = types.BoolValue(status)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *wafv3DefenseResourceLogStatusResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan wafv3DefenseResourceLogStatusResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, wafv3DefenseResourceLogStatusSettleTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	instanceId := plan.InstanceId.ValueString()
	resourceName := plan.Resource.ValueString()
	status := plan.Status.ValueBool()

	service := NewWafOpenapiService(r.Meta())
	if err := wafv3DefenseResourceLogStatusRequireExisting(opCtx, service, instanceId, resourceName); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: verifying the protection object", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}
	if err := service.ModifyWafv3DefenseResourceLogStatus(opCtx, instanceId, resourceName, status); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling ModifyResourceLogStatus", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}

	next := plan
	next.Id = types.StringValue(wafv3DefenseResourceLogStatusId(instanceId, resourceName))
	if err := wafv3DefenseResourceLogStatusConfirm(opCtx, service, &next); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: confirming the log status", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

// Delete turns log collection off and confirms it. The protection object stays
// in place: the resource only owns the switch, so a switch that is already off
// or an object that is already gone both make the delete complete.
func (r *wafv3DefenseResourceLogStatusResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state wafv3DefenseResourceLogStatusResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId, resourceName, err := wafv3DefenseResourceLogStatusParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource ID", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, wafv3DefenseResourceLogStatusSettleTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	service := NewWafOpenapiService(r.Meta())
	names, err := service.DescribeWafv3DefenseResourceNames(opCtx, instanceId)
	if err != nil {
		if errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: listing the protection objects", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}
	if _, ok := names[resourceName]; !ok {
		return
	}
	status, found, err := service.DescribeWafv3DefenseResourceLogStatus(opCtx, instanceId, resourceName)
	if err != nil {
		if errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading the current log status", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}
	if !found || !status {
		return
	}

	if err := service.ModifyWafv3DefenseResourceLogStatus(opCtx, instanceId, resourceName, false); err != nil {
		if errs.NotFoundError(err) || wafv3DefenseResourceLogStatusLogServiceDisabled(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling ModifyResourceLogStatus", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
		return
	}

	if err := wafv3DefenseResourceLogStatusWaitDisabled(opCtx, service, instanceId, resourceName); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: confirming the log status", wafv3DefenseResourceLogStatusTypeName),
			err.Error(),
		)
	}
}

// wafv3DefenseResourceLogStatusWaitDisabled waits for the switch-off to settle.
// Create and Update tolerate propagation the same way; a delete must not fail
// on a write the service already accepted.
func wafv3DefenseResourceLogStatusWaitDisabled(ctx context.Context, service *WafOpenapiService, instanceId, resourceName string) error {
	deadline, _ := ctx.Deadline()
	stateConf := helper.BuildStateConf([]string{"Enabled"}, []string{"Disabled"}, time.Until(deadline), 2*time.Second, func() (interface{}, string, error) {
		status, found, err := service.DescribeWafv3DefenseResourceLogStatus(ctx, instanceId, resourceName)
		if err != nil {
			if errs.NotFoundError(err) {
				return false, "Disabled", nil
			}
			return nil, "", err
		}
		if !found || !status {
			return status, "Disabled", nil
		}
		return status, "Enabled", nil
	})
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func (r *wafv3DefenseResourceLogStatusResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	instanceId, resourceName, err := wafv3DefenseResourceLogStatusParseId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid import ID", wafv3DefenseResourceLogStatusTypeName),
			fmt.Sprintf("%s. The import ID must be <instance_id>:<resource>, for example `waf-cn-zz11zcl****:alb-wewbb23dfsetetcic1242-0****`.", err.Error()),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), wafv3DefenseResourceLogStatusId(instanceId, resourceName))...)
}

// wafv3DefenseResourceLogStatusConfirm reads the switch back after a write. A
// switch that did not take effect is an error: keeping the planned value would
// make Terraform record a state the service does not have.
func wafv3DefenseResourceLogStatusConfirm(ctx context.Context, service *WafOpenapiService, model *wafv3DefenseResourceLogStatusResourceModel) error {
	instanceId := model.InstanceId.ValueString()
	resourceName := model.Resource.ValueString()
	want := model.Status.ValueBool()
	deadline, _ := ctx.Deadline()
	stateConf := helper.BuildStateConf([]string{"Pending"}, []string{"Matched"}, time.Until(deadline), 2*time.Second, func() (interface{}, string, error) {
		status, found, err := service.DescribeWafv3DefenseResourceLogStatus(ctx, instanceId, resourceName)
		if err != nil {
			return nil, "", err
		}
		if !found {
			return nil, "", fmt.Errorf("DescribeResourceLogStatus returned no result for protection object %q of instance %q right after ModifyResourceLogStatus succeeded", resourceName, instanceId)
		}
		if status == want {
			model.Status = types.BoolValue(status)
			return status, "Matched", nil
		}
		return status, "Pending", nil
	})
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func wafv3DefenseResourceLogStatusId(instanceId, resourceName string) string {
	return fmt.Sprintf("%s:%s", instanceId, resourceName)
}

// wafv3DefenseResourceLogStatusParseId splits <instance_id>:<resource> at the
// first colon so a protection object name that contains a colon stays intact.
func wafv3DefenseResourceLogStatusParseId(id string) (string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", "", fmt.Errorf("the resource ID %q is not <instance_id>:<resource>", id)
	}
	return parts[0], parts[1], nil
}

// wafv3DefenseResourceLogStatusRequireExisting fails before a write when the
// configured name is not an existing protection object of the instance. The
// status API echoes unknown names, so Create and Update must verify existence
// instead of writing a switch that the next refresh would drop.
func wafv3DefenseResourceLogStatusRequireExisting(ctx context.Context, service *WafOpenapiService, instanceId, resourceName string) error {
	names, err := service.DescribeWafv3DefenseResourceNames(ctx, instanceId)
	if err != nil {
		return err
	}
	if _, ok := names[resourceName]; !ok {
		return fmt.Errorf("protection object %q of WAF 3.0 instance %q does not exist; use an existing protection object returned by DescribeDefenseResources", resourceName, instanceId)
	}
	return nil
}
