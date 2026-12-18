package ga

import (
	"context"
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	resourceAttachmentTypeName                = "alicloud_ga_resource_attachment"
	resourceAttachmentOwnershipUnconfirmedKey = "create_ownership_unconfirmed"
)

var (
	_ resource.Resource                = &resourceAttachmentResource{}
	_ resource.ResourceWithImportState = &resourceAttachmentResource{}
)

func NewResourceAttachmentResource() resource.Resource {
	return &resourceAttachmentResource{}
}

type resourceAttachmentResource struct {
	fwadapt.ResourceBase
}

type resourceAttachmentResourceModel struct {
	Id                         types.String   `tfsdk:"id"`
	AcceleratorId              types.String   `tfsdk:"accelerator_id"`
	AssociatedResourceType     types.String   `tfsdk:"associated_resource_type"`
	AssociatedResourceRegionId types.String   `tfsdk:"associated_resource_region_id"`
	AssociatedResourceId       types.String   `tfsdk:"associated_resource_id"`
	AssociatedMode             types.String   `tfsdk:"associated_mode"`
	State                      types.String   `tfsdk:"state"`
	Timeouts                   timeouts.Value `tfsdk:"timeouts"`
}

func (r *resourceAttachmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = resourceAttachmentTypeName
}

func (r *resourceAttachmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Global Accelerator (GA) Resource Attachment resource. It associates a resource with a GA instance.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource attachment, in the format `<accelerator_id>:<associated_resource_type>:<associated_resource_region_id>:<associated_resource_id>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"accelerator_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the Global Accelerator instance.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"associated_resource_type": schema.StringAttribute{
				Required:    true,
				Description: "The type of the associated resource. Valid value: `WAF`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("WAF"),
				},
			},
			"associated_resource_region_id": schema.StringAttribute{
				Required:    true,
				Description: "The region ID of the associated resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"associated_resource_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the associated resource. For `WAF`, it is the ID of the Web Application Firewall instance.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"associated_mode": schema.StringAttribute{
				Computed:    true,
				Description: "The association mode. Valid values: `Associated` and `Managed`.",
			},
			"state": schema.StringAttribute{
				Computed:    true,
				Description: "The association state. Valid values: `active`, `binding`, `unBinding` and `wafRelease`.",
			},
		},
	}
}

func (r *resourceAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	acceleratorId := plan.AcceleratorId.ValueString()
	resourceType := plan.AssociatedResourceType.ValueString()
	resourceRegionId := plan.AssociatedResourceRegionId.ValueString()
	resourceId := plan.AssociatedResourceId.ValueString()

	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, resourceAttachmentCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	err := associateResourceAttachment(opCtx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
	if err != nil {
		if isUnknownResourceAttachmentOutcome(err) {
			plan.Id = types.StringValue(resourceAttachmentId(acceleratorId, resourceType, resourceRegionId, resourceId))
			plan.AssociatedMode = types.StringNull()
			plan.State = types.StringNull()
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, resourceAttachmentOwnershipUnconfirmedKey, []byte("true"))...)
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling AssociateResources", resourceAttachmentTypeName),
			errs.WrapErrorf(err, "Creating %s: calling AssociateResources", resourceAttachmentTypeName).Error(),
		)
		return
	}
	plan.Id = types.StringValue(resourceAttachmentId(acceleratorId, resourceType, resourceRegionId, resourceId))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	record, err := waitResourceAttachmentActive(opCtx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
	if err != nil {
		// Keep the created identity in state; the computed values were never
		// observed, and persisting them as unknown fails the apply check.
		plan.AssociatedMode = types.StringNull()
		plan.State = types.StringNull()
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the association to become active", resourceAttachmentTypeName),
			errs.WrapErrorf(err, "Creating %s: waiting for the association to become active", resourceAttachmentTypeName).Error(),
		)
		return
	}
	plan.AssociatedMode = stringValue(record["AssociatedMode"])
	plan.State = stringValue(record["State"])
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resourceAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, diags := r.refresh(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		unconfirmed, privateDiagnostics := req.Private.GetKey(ctx, resourceAttachmentOwnershipUnconfirmedKey)
		resp.Diagnostics.Append(privateDiagnostics...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(unconfirmed) > 0 {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: ownership is unconfirmed", resourceAttachmentTypeName),
				"The Create request was cancelled or its outcome is unknown, and the association is not visible in the latest read. Terraform cannot confirm that the request was not applied. The recovery ID and private state are retained. Inspect the association, forget and re-import it before normal lifecycle operations.",
			)
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update only ever carries a timeouts change: every configurable attribute
// requires replacement. The computed attributes can be unknown in such a plan,
// so the live association is read back instead of persisting an unknown value.
func (r *resourceAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resourceAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, diags := r.refresh(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		unconfirmed, privateDiagnostics := req.Private.GetKey(ctx, resourceAttachmentOwnershipUnconfirmedKey)
		resp.Diagnostics.Append(privateDiagnostics...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(unconfirmed) > 0 {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: ownership is unconfirmed", resourceAttachmentTypeName),
				"The Create request was cancelled or its outcome is unknown, and the association is not visible in the latest read. Terraform cannot confirm that the request was not applied. The recovery ID and private state are retained. Inspect the association, forget and re-import it before normal lifecycle operations.",
			)
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: association not found", resourceAttachmentTypeName),
			"The association disappeared before the timeouts update completed. The prior state is retained and this update fails explicitly. Refresh the configuration and recreate the association if it is still required.",
		)
		return
	}
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *resourceAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resourceAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	acceleratorId, resourceType, resourceRegionId, resourceId, err := parseResourceAttachmentId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing the resource ID", resourceAttachmentTypeName),
			err.Error(),
		)
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, resourceAttachmentDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	unconfirmed, privateDiagnostics := req.Private.GetKey(ctx, resourceAttachmentOwnershipUnconfirmedKey)
	resp.Diagnostics.Append(privateDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(unconfirmed) > 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: ownership is unconfirmed", resourceAttachmentTypeName),
			"The Create request was cancelled or its outcome is unknown, so Terraform cannot prove ownership or that the request was not applied. No read-driven success or DisassociateResources request is allowed. Inspect the association, forget the old state with terraform state rm or a removed block without destroying the remote association, import the canonical ID again, and refresh before retrying Delete.",
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	existing, err := getResourceAttachmentWithRetry(opCtx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling GetGlobalAcceleratorResources", resourceAttachmentTypeName),
			errs.WrapErrorf(err, "Deleting %s: calling GetGlobalAcceleratorResources", resourceAttachmentTypeName).Error(),
		)
		return
	}
	deleteComplete, err := resourceAttachmentDeleteComplete(existing)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading the association state", resourceAttachmentTypeName),
			errs.WrapErrorf(err, "Deleting %s: reading the association state", resourceAttachmentTypeName).Error(),
		)
		return
	}
	if deleteComplete {
		return
	}

	if err := disassociateResourceAttachment(opCtx, client, acceleratorId, resourceType, resourceRegionId, resourceId); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DisassociateResources", resourceAttachmentTypeName),
			errs.WrapErrorf(err, "Deleting %s: calling DisassociateResources", resourceAttachmentTypeName).Error(),
		)
		return
	}

	if err := waitResourceAttachmentDeleted(opCtx, client, acceleratorId, resourceType, resourceRegionId, resourceId); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the association to be removed", resourceAttachmentTypeName),
			errs.WrapErrorf(err, "Deleting %s: waiting for the association to be removed", resourceAttachmentTypeName).Error(),
		)
	}
}

func resourceAttachmentId(acceleratorId, resourceType, resourceRegionId, resourceId string) string {
	parts := []string{acceleratorId, resourceType, resourceRegionId, resourceId}
	for i, part := range parts {
		parts[i] = strings.NewReplacer("\\", "\\\\", ":", "\\:").Replace(part)
	}
	return strings.Join(parts, ":")
}

// parseResourceAttachmentId reverses the escaping applied by resourceAttachmentId.
// Existing IDs without colons or backslashes in their segments retain their form.
func parseResourceAttachmentId(id string) (acceleratorId, resourceType, resourceRegionId, resourceId string, err error) {
	parts, err := helper.ParseResourceIdWithEscaped(id, 4)
	if err != nil {
		return "", "", "", "", err
	}
	for _, part := range parts {
		if part == "" {
			return "", "", "", "", fmt.Errorf("every segment must be non-empty: %q", id)
		}
	}
	canonicalId := resourceAttachmentId(parts[0], parts[1], parts[2], parts[3])
	if canonicalId != id {
		return "", "", "", "", fmt.Errorf("non-canonical resource attachment ID %q: use %q", id, canonicalId)
	}
	return parts[0], parts[1], parts[2], parts[3], nil
}

func (r *resourceAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, _, _, _, err := parseResourceAttachmentId(req.ID); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: parsing the resource ID", resourceAttachmentTypeName),
			err.Error(),
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// refresh reads the association described by state.Id into state. The boolean
// result is false when the association no longer exists.
func (r *resourceAttachmentResource) refresh(ctx context.Context, state *resourceAttachmentResourceModel) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	acceleratorId, resourceType, resourceRegionId, resourceId, err := parseResourceAttachmentId(state.Id.ValueString())
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: parsing the resource ID", resourceAttachmentTypeName),
			err.Error(),
		)
		return false, diags
	}

	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, resourceAttachmentReadTimeout)
	diags.Append(timeoutDiagnostics...)
	if diags.HasError() {
		return false, diags
	}

	readCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	record, err := getResourceAttachmentWithRetry(readCtx, r.Meta(), acceleratorId, resourceType, resourceRegionId, resourceId)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: calling GetGlobalAcceleratorResources", resourceAttachmentTypeName),
			errs.WrapErrorf(err, "Reading %s: calling GetGlobalAcceleratorResources", resourceAttachmentTypeName).Error(),
		)
		return false, diags
	}
	if record == nil {
		return false, diags
	}

	state.AcceleratorId = types.StringValue(acceleratorId)
	state.AssociatedResourceType = types.StringValue(resourceType)
	state.AssociatedResourceRegionId = types.StringValue(resourceRegionId)
	state.AssociatedResourceId = types.StringValue(resourceId)
	state.AssociatedMode = stringValue(record["AssociatedMode"])
	state.State = stringValue(record["State"])
	return true, diags
}

func stringValue(v interface{}) types.String {
	if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
		return types.StringValue(strings.TrimSpace(s))
	}
	return types.StringNull()
}
