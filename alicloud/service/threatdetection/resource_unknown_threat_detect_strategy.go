package threatdetection

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	unknownThreatDetectStrategyDefaultTimeout     = 5 * time.Minute
	unknownThreatDetectStrategyReadDefaultTimeout = 3 * time.Minute
)

var (
	_ resource.Resource                = &unknownThreatDetectStrategyResource{}
	_ resource.ResourceWithImportState = &unknownThreatDetectStrategyResource{}
)

func NewUnknownThreatDetectStrategyResource() resource.Resource {
	return &unknownThreatDetectStrategyResource{}
}

type unknownThreatDetectStrategyResource struct {
	fwadapt.ResourceBase
}

type unknownThreatDetectStrategyResourceModel struct {
	Id                    types.String   `tfsdk:"id"`
	Name                  types.String   `tfsdk:"name"`
	AssetSelectionType    types.String   `tfsdk:"asset_selection_type"`
	StudyMode             types.String   `tfsdk:"study_mode"`
	DurationDaysAfterInit types.Int64    `tfsdk:"duration_days_after_init"`
	DurationDaysAfterStop types.Int64    `tfsdk:"duration_days_after_stop"`
	MachineCount          types.Int64    `tfsdk:"machine_count"`
	Timeouts              timeouts.Value `tfsdk:"timeouts"`
}

func (r *unknownThreatDetectStrategyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = unknownThreatDetectStrategyTypeName
}

func (r *unknownThreatDetectStrategyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"asset_selection_type": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"study_mode": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf("hash", "path"),
				},
			},
			"duration_days_after_init": schema.Int64Attribute{
				Required: true,
			},
			"duration_days_after_stop": schema.Int64Attribute{
				Required: true,
			},
			"machine_count": schema.Int64Attribute{
				Computed: true,
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.BlockAll(ctx),
		},
	}
}

func (r *unknownThreatDetectStrategyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan unknownThreatDetectStrategyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, unknownThreatDetectStrategyDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	request, err := unknownThreatDetectStrategyCreateRequest(plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: building CreateUnknownThreatDetectStrategy request", unknownThreatDetectStrategyTypeName),
			err.Error(),
		)
		return
	}

	action := "CreateUnknownThreatDetectStrategy"
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	service := NewService(r.Meta())
	// CreateUnknownThreatDetectStrategy has no idempotency token, so a replayed
	// 5xx or transport failure could create a second strategy.
	response, err := service.unknownThreatDetectStrategyCall(opCtx, action, request, helper.NonIdempotentWritePolicy())
	if err != nil {
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, unknownThreatDetectStrategyTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()
		// Only an unknown outcome can have committed remotely; a decoded 4xx
		// rejection proves the write did not happen and must not adopt an
		// existing strategy with the same planned attributes.
		if unknownThreatDetectStrategyCreateOutcomeUnknown(err) {
			detail = unknownThreatDetectStrategyRecoveryHint(detail)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateUnknownThreatDetectStrategy", unknownThreatDetectStrategyTypeName),
			detail,
		)
		return
	}

	rawId, err := jsonpath.Get("$.Id", response)
	if err != nil {
		detail := errs.WrapErrorf(err, errs.FailedGetAttributeMsg, unknownThreatDetectStrategyTypeName, "$.Id", response).Error()
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading $.Id", unknownThreatDetectStrategyTypeName),
			unknownThreatDetectStrategyRecoveryHint(detail),
		)
		return
	}
	id, err := unknownThreatDetectStrategyId(rawId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading $.Id", unknownThreatDetectStrategyTypeName),
			unknownThreatDetectStrategyRecoveryHint(err.Error()),
		)
		return
	}

	// A just-created strategy may not be listable on the first read. Wait for it
	// within the write budget instead of treating one empty page as a failure.
	object, err := service.waitUnknownThreatDetectStrategyVisible(opCtx, deadline, id)
	if err != nil {
		// Framework starts Create with an all-null state. Preserve the known ID,
		// planned configuration and operation timeouts together so a later destroy
		// does not lose the configured Delete budget.
		partial := unknownThreatDetectStrategyApplyState(plan, map[string]interface{}{}, id)
		resp.Diagnostics.Append(resp.State.Set(ctx, partial)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling ListUnknownThreatDetectStrategy", unknownThreatDetectStrategyTypeName),
			err.Error(),
		)
		return
	}

	// Apply must return exactly the planned config for the configured fields; the
	// response is trusted only for the computed attributes (id, machine_count).
	model := unknownThreatDetectStrategyApplyState(plan, object, id)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Update applies the updatable fields (name, study_mode, duration_days_after_init,
// duration_days_after_stop). asset_selection_type is replacement-only, so
// changing it triggers Create/Delete through RequiresReplace instead of this method.
func (r *unknownThreatDetectStrategyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan unknownThreatDetectStrategyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, unknownThreatDetectStrategyDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := plan.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing id", unknownThreatDetectStrategyTypeName),
			"id must be set before updating",
		)
		return
	}
	request := map[string]interface{}{
		"Id":   id,
		"Name": plan.Name.ValueString(),
	}
	if !plan.StudyMode.IsNull() && !plan.StudyMode.IsUnknown() && plan.StudyMode.ValueString() != "" {
		request["StudyMode"] = plan.StudyMode.ValueString()
	}
	if !plan.DurationDaysAfterInit.IsNull() && !plan.DurationDaysAfterInit.IsUnknown() {
		request["DurationDaysAfterInit"] = plan.DurationDaysAfterInit.ValueInt64()
	}
	if !plan.DurationDaysAfterStop.IsNull() && !plan.DurationDaysAfterStop.IsUnknown() {
		request["DurationDaysAfterStop"] = plan.DurationDaysAfterStop.ValueInt64()
	}

	action := "UpdateUnknownThreatDetectStrategy"
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	// UpdateUnknownThreatDetectStrategy sets absolute values, so replaying it is
	// safe and takes the idempotent write budget.
	_, err := NewService(r.Meta()).unknownThreatDetectStrategyCall(opCtx, action, request, helper.DefaultWritePolicy())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateUnknownThreatDetectStrategy", unknownThreatDetectStrategyTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err := NewService(r.Meta()).DescribeUnknownThreatDetectStrategyContext(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling ListUnknownThreatDetectStrategy", unknownThreatDetectStrategyTypeName),
			err.Error(),
		)
		return
	}
	model := unknownThreatDetectStrategyApplyState(plan, object, id)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *unknownThreatDetectStrategyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state unknownThreatDetectStrategyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, unknownThreatDetectStrategyReadDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := state.Id.ValueString()
	if id == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	object, err := NewService(r.Meta()).DescribeUnknownThreatDetectStrategyContext(opCtx, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListUnknownThreatDetectStrategy", unknownThreatDetectStrategyTypeName),
			err.Error(),
		)
		return
	}

	model, err := unknownThreatDetectStrategyState(object)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping ListUnknownThreatDetectStrategy response", unknownThreatDetectStrategyTypeName),
			err.Error(),
		)
		return
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *unknownThreatDetectStrategyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state unknownThreatDetectStrategyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, unknownThreatDetectStrategyDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: missing id", unknownThreatDetectStrategyTypeName),
			"id must be set before deleting",
		)
		return
	}
	if err := NewService(r.Meta()).DeleteUnknownThreatDetectStrategyContext(opCtx, id); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteUnknownThreatDetectStrategy", unknownThreatDetectStrategyTypeName),
			err.Error(),
		)
		return
	}
}

func (r *unknownThreatDetectStrategyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func unknownThreatDetectStrategyCreateRequest(plan unknownThreatDetectStrategyResourceModel) (map[string]interface{}, error) {
	if plan.Name.IsNull() || plan.Name.IsUnknown() || plan.Name.ValueString() == "" {
		return nil, fmt.Errorf("name is required")
	}
	if plan.AssetSelectionType.IsNull() || plan.AssetSelectionType.IsUnknown() || plan.AssetSelectionType.ValueString() == "" {
		return nil, fmt.Errorf("asset_selection_type is required")
	}
	request := map[string]interface{}{
		"Name":               plan.Name.ValueString(),
		"AssetSelectionType": plan.AssetSelectionType.ValueString(),
	}
	if !plan.StudyMode.IsNull() && !plan.StudyMode.IsUnknown() && plan.StudyMode.ValueString() != "" {
		request["StudyMode"] = plan.StudyMode.ValueString()
	}
	if !plan.DurationDaysAfterInit.IsNull() && !plan.DurationDaysAfterInit.IsUnknown() {
		request["DurationDaysAfterInit"] = plan.DurationDaysAfterInit.ValueInt64()
	}
	if !plan.DurationDaysAfterStop.IsNull() && !plan.DurationDaysAfterStop.IsUnknown() {
		request["DurationDaysAfterStop"] = plan.DurationDaysAfterStop.ValueInt64()
	}
	return request, nil
}

// unknownThreatDetectStrategyRecoveryHint tells the user how to reconcile a
// strategy that may have been created but whose Id the provider could not confirm.
func unknownThreatDetectStrategyRecoveryHint(detail string) string {
	return fmt.Sprintf("%s (the strategy may have been created but its Id could not be confirmed yet; locate it in the Security Center console or via ListUnknownThreatDetectStrategy and run `terraform import` for this resource, or delete it manually)", detail)
}

// unknownThreatDetectStrategyApplyState builds the applied state from the plan
// for the configured fields and from the response only for computed attributes
// (id, machine_count). This keeps the apply result equal to the plan so the
// provider never reports an inconsistent result when the service normalises a
// value or the read-back lags behind the write. machine_count may be missing in a
// just-created response and stays null until the next read.
func unknownThreatDetectStrategyApplyState(plan unknownThreatDetectStrategyResourceModel, object map[string]interface{}, id string) unknownThreatDetectStrategyResourceModel {
	return unknownThreatDetectStrategyResourceModel{
		Id:                    types.StringValue(id),
		Name:                  plan.Name,
		AssetSelectionType:    plan.AssetSelectionType,
		StudyMode:             plan.StudyMode,
		DurationDaysAfterInit: plan.DurationDaysAfterInit,
		DurationDaysAfterStop: plan.DurationDaysAfterStop,
		MachineCount:          unknownThreatDetectStrategyInt(object["MachineCount"]),
		Timeouts:              plan.Timeouts,
	}
}

// unknownThreatDetectStrategyState maps a ListUnknownThreatDetectStrategy element
// into the resource model for a refresh. Every required attribute (name,
// asset_selection_type, study_mode and the two duration windows) must be present
// in the response; a missing or empty value fails the refresh instead of
// silently replacing a configured value with null and causing a diff that never
// converges.
func unknownThreatDetectStrategyState(object map[string]interface{}) (unknownThreatDetectStrategyResourceModel, error) {
	id, err := unknownThreatDetectStrategyId(object["Id"])
	if err != nil {
		return unknownThreatDetectStrategyResourceModel{}, err
	}
	name, err := unknownThreatDetectStrategyRequiredString(object["Name"], "Name")
	if err != nil {
		return unknownThreatDetectStrategyResourceModel{}, err
	}
	assetSelectionType, err := unknownThreatDetectStrategyRequiredString(object["AssetSelectionType"], "AssetSelectionType")
	if err != nil {
		return unknownThreatDetectStrategyResourceModel{}, err
	}
	studyMode, err := unknownThreatDetectStrategyRequiredString(object["StudyMode"], "StudyMode")
	if err != nil {
		return unknownThreatDetectStrategyResourceModel{}, err
	}
	durationInit, err := unknownThreatDetectStrategyRequiredInt(object["DurationDaysAfterInit"], "DurationDaysAfterInit")
	if err != nil {
		return unknownThreatDetectStrategyResourceModel{}, err
	}
	durationStop, err := unknownThreatDetectStrategyRequiredInt(object["DurationDaysAfterStop"], "DurationDaysAfterStop")
	if err != nil {
		return unknownThreatDetectStrategyResourceModel{}, err
	}
	return unknownThreatDetectStrategyResourceModel{
		Id:                    types.StringValue(id),
		Name:                  name,
		AssetSelectionType:    assetSelectionType,
		StudyMode:             studyMode,
		DurationDaysAfterInit: durationInit,
		DurationDaysAfterStop: durationStop,
		MachineCount:          unknownThreatDetectStrategyInt(object["MachineCount"]),
	}, nil
}

func unknownThreatDetectStrategyRequiredInt(raw interface{}, field string) (types.Int64, error) {
	if n, ok := unknownThreatDetectStrategyIntValue(raw); ok {
		return types.Int64Value(n), nil
	}
	return types.Int64Null(), fmt.Errorf("%s is required in the ListUnknownThreatDetectStrategy response, got %T %v", field, raw, raw)
}

func unknownThreatDetectStrategyRequiredString(raw interface{}, field string) (types.String, error) {
	v, ok := raw.(string)
	if !ok || v == "" {
		return types.StringNull(), fmt.Errorf("%s is required in the ListUnknownThreatDetectStrategy response, got %T %v", field, raw, raw)
	}
	return types.StringValue(v), nil
}

// unknownThreatDetectStrategyInt converts a JSON-decoded integer (float64,
// json.Number, int, int64) into a Framework Int64 value. A missing,
// non-finite, fractional or non-numeric value yields null instead of corrupting
// state with a truncated or zero value.
func unknownThreatDetectStrategyInt(raw interface{}) types.Int64 {
	if n, ok := unknownThreatDetectStrategyIntValue(raw); ok {
		return types.Int64Value(n)
	}
	return types.Int64Null()
}
