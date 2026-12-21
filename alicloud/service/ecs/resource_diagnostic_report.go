package ecs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	diagnosticReportTypeName = "alicloud_ecs_diagnostic_report"

	// diagnosticReportCreateDefaultTimeout bounds CreateDiagnosticReport and
	// its post-create read-back unless timeouts.create overrides it.
	diagnosticReportCreateDefaultTimeout = 5 * time.Minute

	// diagnosticReportReadDefaultTimeout bounds one Read refresh unless
	// timeouts.read overrides it.
	diagnosticReportReadDefaultTimeout = 1 * time.Minute

	// diagnosticReportDeleteDefaultTimeout bounds DeleteDiagnosticReports and
	// the wait until the report is no longer visible unless timeouts.delete
	// overrides it.
	diagnosticReportDeleteDefaultTimeout = 10 * time.Minute
)

// errDiagnosticReportStillExists drives the delete poll: helper.Retry keeps
// polling while the report is still visible and stops once it is gone.
var errDiagnosticReportStillExists = errors.New("diagnostic report still exists")

var (
	_ resource.Resource                = &diagnosticReportResource{}
	_ resource.ResourceWithImportState = &diagnosticReportResource{}
)

func NewDiagnosticReportResource() resource.Resource {
	return &diagnosticReportResource{}
}

type diagnosticReportResource struct {
	fwadapt.ResourceBase
}

type diagnosticReportResourceModel struct {
	Id                types.String   `tfsdk:"id"`
	Timeouts          timeouts.Value `tfsdk:"timeouts"`
	ResourceId        types.String   `tfsdk:"resource_id"`
	MetricSetId       types.String   `tfsdk:"metric_set_id"`
	StartTime         types.String   `tfsdk:"start_time"`
	EndTime           types.String   `tfsdk:"end_time"`
	AdditionalOptions types.Map      `tfsdk:"additional_options"`
}

func (r *diagnosticReportResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = diagnosticReportTypeName
}

func (r *diagnosticReportResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the diagnostic report.",
			},
			"resource_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the ECS instance to diagnose.",
			},
			// The server applies the default metric set dms-instancedefault when
			// the argument is omitted and returns it from the describe API, so
			// the attribute is Optional+Computed and a Read may fill it in.
			"metric_set_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the diagnostic metric set. If omitted, the default metric set `dms-instancedefault` is used. The API applies the default during creation and returns the effective value.",
			},
			"start_time": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The start of the time range to diagnose, in ISO 8601 format with the UTC time zone, for example `2022-07-11T12:00Z`. It only takes effect for metrics that do not require running Cloud Assistant commands inside the guest OS. When omitted, the API applies its default time range and the computed value reflects the returned StartTime.",
			},
			"end_time": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The end of the time range to diagnose, in ISO 8601 format with the UTC time zone, for example `2022-07-11T14:00Z`. It only takes effect for metrics that do not require running Cloud Assistant commands inside the guest OS. When omitted, the API applies its default time range and the computed value reflects the returned EndTime.",
			},
			"additional_options": schema.MapAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
				ElementType: types.StringType,
				Description: "The additional options of the diagnostic report as a JSON object, sent to CreateDiagnosticReport as the `AdditionalOptions` query parameter. The API does not return this argument, so it cannot be refreshed after creation.",
			},
		},
	}
}

func (r *diagnosticReportResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan diagnosticReportResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, diagnosticReportCreateDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers CreateDiagnosticReport and the post-create
	// read-back; every request and retry inside this operation receives the
	// remaining budget of this same context.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "CreateDiagnosticReport"
	request := map[string]interface{}{
		"RegionId":   r.Meta().RegionId,
		"ResourceId": plan.ResourceId.ValueString(),
	}
	if !plan.MetricSetId.IsNull() && !plan.MetricSetId.IsUnknown() {
		request["MetricSetId"] = plan.MetricSetId.ValueString()
	}
	if !plan.StartTime.IsNull() && !plan.StartTime.IsUnknown() {
		request["StartTime"] = plan.StartTime.ValueString()
	}
	if !plan.EndTime.IsNull() && !plan.EndTime.IsUnknown() {
		request["EndTime"] = plan.EndTime.ValueString()
	}
	if !plan.AdditionalOptions.IsNull() && !plan.AdditionalOptions.IsUnknown() {
		options := make(map[string]string, len(plan.AdditionalOptions.Elements()))
		resp.Diagnostics.Append(plan.AdditionalOptions.ElementsAs(ctx, &options, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		rawOptions := make(map[string]interface{}, len(options))
		for key, value := range options {
			rawOptions[key] = value
		}
		// AdditionalOptions is a query parameter with style=json, so it is
		// sent as one JSON string instead of being flattened into the body.
		encodedOptions, err := convert.ConvertMaptoJsonString(rawOptions)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: encoding additional_options", diagnosticReportTypeName),
				errs.WrapErrorf(err, "Creating %s: encoding additional_options", diagnosticReportTypeName).Error(),
			)
			return
		}
		request["AdditionalOptions"] = encodedOptions
	}

	// CreateDiagnosticReport is a non-idempotent write without a ClientToken, so
	// transport failures and 5xx are never retried. The contract also declares
	// Forbidden.CreateSLR, InvalidAxt.ServiceNotReady and
	// InvalidOperation.CloudAssistantNotReady as transient pre-insertion
	// refusals, which are safe to retry inside the create budget.
	createPolicy := helper.NonIdempotentWritePolicy().WithExtraCodes(
		"Forbidden.CreateSLR",
		"InvalidAxt.ServiceNotReady",
		"InvalidOperation.CloudAssistantNotReady",
	)
	response, err := helper.RetryWithPolicy(opCtx, r.Meta().GetRetryTimeout(time.Until(deadline)), createPolicy, func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(opCtx, "Ecs", "2014-05-26", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", diagnosticReportTypeName, action),
			errs.WrapErrorf(err, "Creating %s: calling %s", diagnosticReportTypeName, action).Error(),
		)
		return
	}

	reportId, ok := response["ReportId"].(string)
	if !ok || reportId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing report identity", diagnosticReportTypeName),
			fmt.Sprintf("The %s response carries no ReportId, so the created report cannot be tracked", action),
		)
		return
	}
	plan.Id = types.StringValue(reportId)

	object, err := NewService(r.Meta()).describeDiagnosticReport(opCtx, reportId, time.Until(deadline))
	if err != nil {
		// The report exists and its identity is confirmed. Keep it in state so a
		// later refresh reconciles it instead of leaving an unmanaged orphan.
		state := diagnosticReportNullUnknowns(plan)
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: the created report %s could not be refreshed", diagnosticReportTypeName, reportId),
			fmt.Sprintf("The diagnostic report was created with ReportId %s, but reading it back failed, so only its identity is stored. A later refresh reconciles the remaining attributes. The original error was: %v", reportId, err),
		)
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		return
	}
	if incompleteErr := diagnosticReportIncompleteResponse(object); incompleteErr != nil {
		// The create-time Computed arguments are unknown in the plan. Store
		// only confirmed values with the remaining unknowns turned into null,
		// and report the incomplete response instead of passing an unknown
		// value into the apply result.
		state := diagnosticReportNullUnknowns(diagnosticReportState(object, plan))
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: incomplete describe response for the created report %s", diagnosticReportTypeName, reportId),
			fmt.Sprintf("The diagnostic report was created with ReportId %s, but %s. Only the confirmed attributes are stored; a later refresh reconciles the remaining ones.", reportId, incompleteErr),
		)
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, diagnosticReportState(object, plan))...)
}

func (r *diagnosticReportResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state diagnosticReportResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, diagnosticReportReadDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	object, err := NewService(r.Meta()).describeDiagnosticReport(opCtx, state.Id.ValueString(), time.Until(deadline))
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: %s", diagnosticReportTypeName, state.Id.ValueString()),
			errs.WrapErrorf(err, "Reading %s: %s", diagnosticReportTypeName, state.Id.ValueString()).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, diagnosticReportState(object, state))...)
}

// Update only ever follows a timeouts change: every configurable argument is
// RequiresReplace and the API has no update operation, so an in-place update
// carries the new timeouts into state without calling the service. Reaching
// the defensive branch means the schema and the lifecycle disagree.
func (r *diagnosticReportResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state diagnosticReportResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.Id.Equal(state.Id) ||
		!plan.ResourceId.Equal(state.ResourceId) ||
		!plan.MetricSetId.Equal(state.MetricSetId) ||
		!plan.StartTime.Equal(state.StartTime) ||
		!plan.EndTime.Equal(state.EndTime) ||
		!plan.AdditionalOptions.Equal(state.AdditionalOptions) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s is not supported", diagnosticReportTypeName),
			fmt.Sprintf("%s has no in-place update operation; changing any argument replaces the diagnostic report", diagnosticReportTypeName),
		)
		return
	}
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *diagnosticReportResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state diagnosticReportResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, diagnosticReportDeleteDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the delete request and the wait until the report
	// disappears; the poll consumes the remaining budget of this context.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	id := state.Id.ValueString()
	action := "DeleteDiagnosticReports"
	request := map[string]interface{}{
		"RegionId":  r.Meta().RegionId,
		"ReportIds": []string{id},
	}
	policy := helper.DefaultWritePolicy().WithExtraCodes("InvalidStatus.InProgress")
	response, err := helper.RetryWithPolicy(opCtx, r.Meta().GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(opCtx, "Ecs", "2014-05-26", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidResource.NotFound"}) || errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", diagnosticReportTypeName, action),
			errs.WrapErrorf(err, "Deleting %s: calling %s", diagnosticReportTypeName, action).Error(),
		)
		return
	}

	pollPolicy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errDiagnosticReportStillExists)
	})
	pollPolicy.InitialBackoff = 1 * time.Second
	pollPolicy.BackoffStep = 2 * time.Second
	pollPolicy.MaxBackoff = 10 * time.Second
	err = helper.Retry(opCtx, time.Until(deadline), pollPolicy, func() error {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return ctxErr
		}
		_, readErr := NewService(r.Meta()).describeDiagnosticReport(opCtx, id, time.Until(deadline))
		if readErr != nil {
			if errs.NotFoundError(readErr) {
				return nil
			}
			return readErr
		}
		return fmt.Errorf("%s %s: %w", diagnosticReportTypeName, id, errDiagnosticReportStillExists)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for report %s to disappear", diagnosticReportTypeName, id),
			errs.WrapErrorf(err, "Deleting %s: waiting for report %s to disappear", diagnosticReportTypeName, id).Error(),
		)
		return
	}
}

func (r *diagnosticReportResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// diagnosticReportNullUnknowns replaces the unknown values of the
// create-time computed arguments with null so the model can be persisted
// when the post-create refresh fails or answers with incomplete data. A
// later refresh fills the real values.
func diagnosticReportNullUnknowns(model diagnosticReportResourceModel) diagnosticReportResourceModel {
	if model.MetricSetId.IsUnknown() {
		model.MetricSetId = types.StringNull()
	}
	if model.StartTime.IsUnknown() {
		model.StartTime = types.StringNull()
	}
	if model.EndTime.IsUnknown() {
		model.EndTime = types.StringNull()
	}
	return model
}

// diagnosticReportIncompleteResponse reports which computed attributes are
// missing from a successful DescribeDiagnosticReportAttributes response. The
// create-time Optional+Computed arguments are unknown in the plan, so a
// successful response that omits them cannot be written to state as is.
func diagnosticReportIncompleteResponse(object map[string]interface{}) error {
	missing := make([]string, 0, 3)
	for _, key := range []string{"MetricSetId", "StartTime", "EndTime"} {
		if value, ok := object[key].(string); !ok || value == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("the describe response is missing a non-empty string for %s", strings.Join(missing, ", "))
	}
	return nil
}

// diagnosticReportState maps a DescribeDiagnosticReportAttributes response onto
// the resource model. additional_options is write-only and is always carried
// over from the prior state, timeouts keeps the configured value, and the
// create-time optional arguments keep their prior value when the describe
// response omits them.
func diagnosticReportState(object map[string]interface{}, prior diagnosticReportResourceModel) diagnosticReportResourceModel {
	model := prior
	if v, ok := object["ReportId"].(string); ok && v != "" {
		model.Id = types.StringValue(v)
	}
	if v, ok := object["ResourceId"].(string); ok && v != "" {
		model.ResourceId = types.StringValue(v)
	}
	if v, ok := object["MetricSetId"].(string); ok && v != "" {
		model.MetricSetId = types.StringValue(v)
	}
	if v, ok := object["StartTime"].(string); ok && v != "" {
		model.StartTime = types.StringValue(v)
	}
	if v, ok := object["EndTime"].(string); ok && v != "" {
		model.EndTime = types.StringValue(v)
	}
	return model
}
