package privatezone

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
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
	customLineTypeName = "alicloud_pvtz_custom_line"
	customLineTimeout  = 5 * time.Minute
	// customLineMaxIpv4s is the documented maxItems of the Ipv4s parameter of
	// AddCustomLine and UpdateCustomLine.
	customLineMaxIpv4s = 100
)

var (
	_ resource.Resource                = &customLineResource{}
	_ resource.ResourceWithImportState = &customLineResource{}
)

func NewCustomLineResource() resource.Resource {
	return &customLineResource{}
}

type customLineResource struct {
	fwadapt.ResourceBase
}

type customLineResourceModel struct {
	Id             types.String   `tfsdk:"id"`
	Timeouts       timeouts.Value `tfsdk:"timeouts"`
	CustomLineName types.String   `tfsdk:"custom_line_name"`
	Ipv4s          types.List     `tfsdk:"ipv4s"`
	LineId         types.String   `tfsdk:"line_id"`
	CreateTime     types.String   `tfsdk:"create_time"`
	UpdateTime     types.String   `tfsdk:"update_time"`
}

func (r *customLineResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = customLineTypeName
}

func (r *customLineResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"custom_line_name": schema.StringAttribute{
				Required: true,
			},
			"ipv4s": schema.ListAttribute{
				ElementType: types.StringType,
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(customLineMaxIpv4s),
				},
			},
			"line_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"create_time": schema.StringAttribute{
				Computed: true,
			},
			"update_time": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

// customLineCreateRequest builds the AddCustomLine body. ShareScope and DnsCategory are
// documented as not yet open to users and default to GLOBAL and INTRANET, and the online resource
// model requires both constants on create, so they are sent without being exposed as arguments.
// Every Ipv4s entry is encoded as the repeatList parameter Ipv4s.N.
func customLineCreateRequest(plan customLineResourceModel, ipv4s []string) map[string]interface{} {
	request := map[string]interface{}{
		"Name":        plan.CustomLineName.ValueString(),
		"Lang":        "en",
		"ShareScope":  "GLOBAL",
		"DnsCategory": "INTRANET",
	}
	customLineAddIpv4s(request, ipv4s)
	return request
}

// customLineUpdateRequest builds the UpdateCustomLine body. UpdateCustomLine requires Ipv4s and
// accepts Name, so both configured arguments are always sent.
func customLineUpdateRequest(plan customLineResourceModel, ipv4s []string) map[string]interface{} {
	request := map[string]interface{}{
		"LineId": plan.Id.ValueString(),
		"Name":   plan.CustomLineName.ValueString(),
		"Lang":   "en",
	}
	customLineAddIpv4s(request, ipv4s)
	return request
}

func customLineAddIpv4s(request map[string]interface{}, ipv4s []string) {
	for index, ipv4 := range ipv4s {
		request[fmt.Sprintf("Ipv4s.%d", index+1)] = ipv4
	}
}

func (r *customLineResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan customLineResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, customLineTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	ipv4s, diags := customLineIpv4sFromList(ctx, plan.Ipv4s)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	pvtzService := Service{r.Meta()}
	response, err := pvtzService.CreateCustomLine(opCtx, customLineCreateRequest(plan, ipv4s))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling AddCustomLine", customLineTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, customLineTypeName, "AddCustomLine", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	lineId, ok := response["LineId"].(string)
	if !ok || lineId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: AddCustomLine returned no LineId", customLineTypeName),
			"The response did not contain a non-empty string LineId, so the created custom line cannot be tracked.",
		)
		return
	}
	id := lineId
	// Persist the ID as soon as it is validated so every later failure path leaves the created
	// line trackable for import or delete.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("line_id"), types.StringValue(id))...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := pvtzService.DescribeCustomLineContext(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling DescribeCustomLineInfo", customLineTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeCustomLineInfo", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, d := customLineState(ctx, object)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = types.StringValue(id)
	model.LineId = types.StringValue(id)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *customLineResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state customLineResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	pvtzService := Service{r.Meta()}
	object, err := pvtzService.DescribeCustomLineContext(ctx, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeCustomLineInfo", customLineTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeCustomLineInfo", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := customLineState(ctx, object)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = state.Id
	if model.LineId.IsNull() || model.LineId.ValueString() == "" {
		model.LineId = state.Id
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *customLineResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan customLineResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, customLineTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := plan.Id.ValueString()
	ipv4s, diags := customLineIpv4sFromList(ctx, plan.Ipv4s)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	pvtzService := Service{r.Meta()}
	if _, err := pvtzService.UpdateCustomLine(opCtx, customLineUpdateRequest(plan, ipv4s)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateCustomLine", customLineTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "UpdateCustomLine", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err := pvtzService.DescribeCustomLineContext(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling DescribeCustomLineInfo", customLineTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeCustomLineInfo", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, d := customLineState(ctx, object)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = types.StringValue(id)
	model.LineId = types.StringValue(id)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *customLineResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state customLineResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, customLineTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := state.Id.ValueString()
	pvtzService := Service{r.Meta()}
	request := map[string]interface{}{
		"LineId": id,
		"Lang":   "en",
	}
	if _, err := pvtzService.DeleteCustomLine(opCtx, request); err != nil {
		if IsCustomLineNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteCustomLine", customLineTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteCustomLine", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if waitErr := pvtzService.customLineWaitForDeleted(opCtx, id); waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the custom line to disappear", customLineTypeName),
			errs.WrapErrorf(waitErr, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *customLineResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// customLineIpv4sFromList unwraps the ipv4s types.List into a slice of strings.
func customLineIpv4sFromList(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	ipv4s := make([]string, 0, len(list.Elements()))
	d := list.ElementsAs(ctx, &ipv4s, false)
	diags.Append(d...)
	return ipv4s, diags
}

// customLineString maps a response value to a types.String, treating nil and empty values as
// null so a missing optional field does not overwrite configured state.
func customLineString(raw interface{}) types.String {
	if raw == nil {
		return types.StringNull()
	}
	if s, ok := raw.(string); ok {
		if s == "" {
			return types.StringNull()
		}
		return types.StringValue(s)
	}
	return types.StringValue(fmt.Sprint(raw))
}

// customLineState maps a DescribeCustomLineInfo response to the resource model. A malformed Ipv4s
// payload is reported as a diagnostic instead of being turned into an empty list, so state never
// diverges from the service response.
func customLineState(ctx context.Context, object map[string]interface{}) (customLineResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	model := customLineResourceModel{
		Id:             customLineString(object["LineId"]),
		LineId:         customLineString(object["LineId"]),
		CustomLineName: customLineString(object["Name"]),
		CreateTime:     customLineString(object["CreateTime"]),
		UpdateTime:     customLineString(object["UpdateTime"]),
	}

	raw, ok := object["Ipv4s"]
	if !ok || raw == nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: DescribeCustomLineInfo returned no Ipv4s", customLineTypeName),
			"The response did not contain the Ipv4s array, so the custom line ranges cannot be represented in state.",
		)
		return model, diags
	}
	list, ok := raw.([]interface{})
	if !ok {
		diags.AddError(
			fmt.Sprintf("Reading %s: unexpected Ipv4s type", customLineTypeName),
			fmt.Sprintf("DescribeCustomLineInfo returned Ipv4s as %T, want an array.", raw),
		)
		return model, diags
	}
	ipv4s := make([]string, 0, len(list))
	for i, item := range list {
		s, ok := item.(string)
		if !ok {
			diags.AddError(
				fmt.Sprintf("Reading %s: invalid Ipv4s element", customLineTypeName),
				fmt.Sprintf("Ipv4s[%d] is %T, want a string.", i, item),
			)
			return model, diags
		}
		ipv4s = append(ipv4s, s)
	}
	ipv4sList, d := types.ListValueFrom(ctx, types.StringType, ipv4s)
	diags.Append(d...)
	if diags.HasError() {
		return model, diags
	}
	model.Ipv4s = ipv4sList
	return model, diags
}
