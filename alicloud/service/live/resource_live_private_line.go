package live

import (
	"context"
	"fmt"
	"strings"
	"time"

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

const livePrivateLineTypeName = "alicloud_live_private_line"

var (
	_ resource.Resource                     = &livePrivateLineResource{}
	_ resource.ResourceWithConfigValidators = &livePrivateLineResource{}
	_ resource.ResourceWithImportState      = &livePrivateLineResource{}
	_ resource.ResourceWithModifyPlan       = &livePrivateLineResource{}
)

func NewLivePrivateLineResource() resource.Resource {
	return &livePrivateLineResource{}
}

type livePrivateLineResource struct {
	fwadapt.ResourceBase
}

type livePrivateLineResourceModel struct {
	Id               types.String   `tfsdk:"id"`
	Timeouts         timeouts.Value `tfsdk:"timeouts"`
	DomainName       types.String   `tfsdk:"domain_name"`
	AppName          types.String   `tfsdk:"app_name"`
	StreamName       types.String   `tfsdk:"stream_name"`
	VideoCenter      types.String   `tfsdk:"video_center"`
	AccelerationType types.String   `tfsdk:"acceleration_type"`
	AccelerationArea types.String   `tfsdk:"acceleration_area"`
	Reuse            types.String   `tfsdk:"reuse"`
	MaxBandwidth     types.String   `tfsdk:"max_bandwidth"`
	InstanceId       types.String   `tfsdk:"instance_id"`
	BindingStatus    types.String   `tfsdk:"binding_status"`
	Status           types.String   `tfsdk:"status"`
	Ip               types.String   `tfsdk:"ip"`
	Uid              types.String   `tfsdk:"uid"`
}

func (r *livePrivateLineResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = livePrivateLineTypeName
}

func (r *livePrivateLineResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	// The service exposes no update API, so every argument replaces the
	// resource. The arguments the service echoes keep the prior value on a
	// no-change plan instead of turning into an unknown.
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	replaceEchoed := []planmodifier.String{
		stringplanmodifier.UseStateForUnknown(),
		stringplanmodifier.RequiresReplace(),
	}
	// reuse and max_bandwidth are configuration-only: the API never returns
	// them, so an imported resource has no prior value. The first configured
	// value must be adopted into state instead of replacing the imported line;
	// later changes keep the ForceNew behavior.
	adoptionReplace := []planmodifier.String{
		stringplanmodifier.RequiresReplaceIf(
			livePrivateLineAdoptionRequiresReplace,
			"Changing this configuration-only value replaces the binding, except for the first value supplied after import.",
			"Changing this configuration-only value replaces the binding, except for the first value supplied after import.",
		),
	}
	resp.Schema = schema.Schema{
		Description: "Provides a Live Private Line resource, which binds a Global Accelerator instance to a live stream.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It is the composite identity `domain_name:app_name:stream_name:acceleration_type`; a `\\` or `:` inside a name is escaped as `\\\\` or `\\:`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:      true,
				Description:   "The streaming domain name. It is part of the resource ID, so changing it forces a new resource.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"app_name": schema.StringAttribute{
				Required:      true,
				Description:   "The application name of the stream. It is part of the resource ID, so changing it forces a new resource.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"stream_name": schema.StringAttribute{
				Required:      true,
				Description:   "The stream name. It is part of the resource ID, so changing it forces a new resource.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"video_center": schema.StringAttribute{
				Required:      true,
				Description:   "The live center of the domain. Valid values: `cn-beijing`, `cn-shanghai`, `cn-shenzhen`, `cn-qingdao`, `ap-northeast-1`, `ap-southeast-5`, `eu-central-1`, `ap-southeast-1` and `ap-south-1`. Changing it forces a new resource.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.OneOf("cn-beijing", "cn-shanghai", "cn-shenzhen", "cn-qingdao", "ap-northeast-1", "ap-southeast-5", "eu-central-1", "ap-southeast-1", "ap-south-1"),
				},
			},
			"acceleration_type": schema.StringAttribute{
				Required:      true,
				Description:   "The acceleration type. Valid values: `play` (stream pulling) and `publish` (stream pushing). Changing it forces a new resource.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.OneOf("play", "publish"),
				},
			},
			"acceleration_area": schema.StringAttribute{
				Required:      true,
				Description:   "The acceleration area, such as `cn-shanghai` or `ap-southeast-1`. The valid values are the regions returned by `DescribeLivePrivateLineAreas` for the domain. Changing it forces a new resource.",
				PlanModifiers: replace,
			},
			"reuse": schema.StringAttribute{
				Optional:      true,
				Description:   "Whether to reuse an existing acceleration instance. Valid values: `yes` (reuse the instance named by `instance_id`) and `no` (create an instance with `max_bandwidth`). Required when creating a line. The API does not return this value; after import the first configured value is adopted into state, and later changes force a new resource. Once set, removing it from the configuration is rejected at plan time; set it to `yes` or `no` to change the line.",
				PlanModifiers: adoptionReplace,
				Validators: []validator.String{
					stringvalidator.OneOf("yes", "no"),
				},
			},
			"max_bandwidth": schema.StringAttribute{
				Optional:      true,
				Description:   "The acceleration bandwidth in Mbps. Required when `reuse` is `no`. The API does not return this value; after import the first configured value is adopted into state, and later changes force a new resource.",
				PlanModifiers: adoptionReplace,
			},
			"instance_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The ID of the Global Accelerator instance bound to the stream. Required when `reuse` is `yes`; the instance must have been created by this API with `reuse` set to `no` and must not currently be bound to another line. When `reuse` is `no` it is computed from the created instance. Changing it forces a new resource.",
				PlanModifiers: replaceEchoed,
			},
			"binding_status": schema.StringAttribute{
				Computed:    true,
				Description: "Whether the acceleration instance is bound to the stream. Valid values: `yes` and `no`.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the acceleration instance. Valid values: `active` and `inactive`.",
			},
			"ip": schema.StringAttribute{
				Computed:    true,
				Description: "The acceleration IP address of the instance.",
			},
			"uid": schema.StringAttribute{
				Computed:    true,
				Description: "The UID of the Alibaba Cloud account that owns the instance.",
			},
		},
	}
}

func (r *livePrivateLineResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{livePrivateLineReuseValidator{}}
}

// livePrivateLineAdoptionRequiresReplace keeps the ForceNew behavior for a
// configuration-only value that already has a prior state, so the first value
// supplied after import is adopted into state instead of replacing the line.
func livePrivateLineAdoptionRequiresReplace(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = !req.StateValue.IsNull()
}

// ModifyPlan keeps reuse optional only for import adoption. A create must set
// it, and a configured value cannot be removed: a plan that drops it would
// replace (unbind) the line and then fail the new create.
func (r *livePrivateLineResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var plan livePrivateLineResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() || !plan.Reuse.IsNull() {
		return
	}
	if !req.State.Raw.IsNull() {
		var state livePrivateLineResourceModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if state.Reuse.IsNull() {
			// Imported resource that has not adopted a value yet.
			return
		}
		resp.Diagnostics.AddAttributeError(path.Root("reuse"), "Missing reuse", "`reuse` cannot be removed after it is set; set it to `yes` or `no`.")
		return
	}
	resp.Diagnostics.AddAttributeError(path.Root("reuse"), "Missing reuse", "`reuse` is required when creating the line; set it to `yes` or `no`.")
}

type livePrivateLineReuseValidator struct{}

func (livePrivateLineReuseValidator) Description(context.Context) string {
	return "Validates the reuse conditional contract: reuse=no requires max_bandwidth, reuse=yes requires instance_id, and the other argument must not be configured."
}

func (v livePrivateLineReuseValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (livePrivateLineReuseValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config livePrivateLineResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Reuse.IsNull() || config.Reuse.IsUnknown() {
		return
	}
	switch config.Reuse.ValueString() {
	case "no":
		if config.MaxBandwidth.IsNull() || (!config.MaxBandwidth.IsUnknown() && config.MaxBandwidth.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(path.Root("max_bandwidth"), "Missing max_bandwidth", "`max_bandwidth` is required when `reuse` is `no`, because the service creates a new acceleration instance with that bandwidth.")
		}
		if !config.InstanceId.IsNull() && !config.InstanceId.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root("instance_id"), "Unexpected instance_id", "`instance_id` is only allowed when `reuse` is `yes`; with `reuse` set to `no` the acceleration instance is created by the service and its ID cannot be chosen.")
		}
	case "yes":
		if config.InstanceId.IsNull() || (!config.InstanceId.IsUnknown() && config.InstanceId.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(path.Root("instance_id"), "Missing instance_id", "`instance_id` is required when `reuse` is `yes`, and it must name an acceleration instance created by this API with `reuse` set to `no`.")
		}
		if !config.MaxBandwidth.IsNull() && !config.MaxBandwidth.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root("max_bandwidth"), "Unexpected max_bandwidth", "`max_bandwidth` is only allowed when `reuse` is `no`; a reused instance keeps the bandwidth it was created with.")
		}
	}
}

func (r *livePrivateLineResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan livePrivateLineResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, livePrivateLineCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := map[string]interface{}{
		"DomainName":       plan.DomainName.ValueString(),
		"AppName":          plan.AppName.ValueString(),
		"StreamName":       plan.StreamName.ValueString(),
		"VideoCenter":      plan.VideoCenter.ValueString(),
		"AccelerationType": plan.AccelerationType.ValueString(),
		"AccelerationArea": plan.AccelerationArea.ValueString(),
		"Reuse":            plan.Reuse.ValueString(),
	}
	switch plan.Reuse.ValueString() {
	case "no":
		if plan.MaxBandwidth.ValueString() == "" {
			resp.Diagnostics.AddAttributeError(path.Root("max_bandwidth"), "Missing max_bandwidth", "`max_bandwidth` is required when `reuse` is `no`.")
			return
		}
		request["MaxBandwidth"] = plan.MaxBandwidth.ValueString()
	case "yes":
		if plan.InstanceId.ValueString() == "" {
			resp.Diagnostics.AddAttributeError(path.Root("instance_id"), "Missing instance_id", "`instance_id` is required when `reuse` is `yes`.")
			return
		}
		request["InstanceId"] = plan.InstanceId.ValueString()
	default:
		resp.Diagnostics.AddAttributeError(path.Root("reuse"), "Invalid reuse", fmt.Sprintf("`reuse` must be `yes` or `no`, got %q.", plan.Reuse.ValueString()))
		return
	}

	// The API does not define the legal character sets of the names, so every
	// name part is escaped before it is joined; import and Read unescape it, so
	// a name that contains '\' or ':' still round-trips through the ID.
	id := strings.Join([]string{
		livePrivateLineEscapeIdPart(plan.DomainName.ValueString()),
		livePrivateLineEscapeIdPart(plan.AppName.ValueString()),
		livePrivateLineEscapeIdPart(plan.StreamName.ValueString()),
		plan.AccelerationType.ValueString(),
	}, ":")

	// The composite ID is deterministic, so it is persisted before the write.
	// Terraform then keeps an addressable, tainted resource when the create
	// outcome is unknown (a timeout or a transport error) and Destroy can
	// reconcile it through Read. A create the service rejects before executing
	// creates nothing, so that path removes the state instead; see below.
	// State cannot carry unknown values, so every value that is unknown in
	// the plan (the computed attributes and the computed instance_id of a
	// reuse=no line) is stored as null until Read fills it.
	trackedPlan := plan
	trackedPlan.Id = types.StringValue(id)
	trackedPlan.InstanceId = livePrivateLinePriorString(plan.InstanceId)
	trackedPlan.BindingStatus = types.StringNull()
	trackedPlan.Status = types.StringNull()
	trackedPlan.Ip = types.StringNull()
	trackedPlan.Uid = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, trackedPlan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewService(r.Meta())
	if _, err := service.CreateLivePrivateLine(opCtx, request, r.Meta().GetRetryTimeout(time.Until(deadline))); err != nil {
		if code, ok := livePrivateLineErrorCode(err); ok && livePrivateLineIsCreateRejection(code) {
			// These rejections happen before the service creates anything, so
			// keeping the deterministic identity would let the next apply's taint
			// destroy unbind a pre-existing line that this resource does not own.
			resp.State.RemoveResource(ctx)
			message := err.Error()
			if code == "ConfigAlreadyExists" {
				message += fmt.Sprintf("\n\nA private line with this identity already exists. If it should be managed by this configuration, import it with `terraform import %s.default %s`.", livePrivateLineTypeName, id)
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", livePrivateLineTypeName, livePrivateLineActionCreate),
				message,
			)
			return
		}
		// For an unknown outcome keep the tainted identity so Destroy can
		// reconcile the partial binding through Read.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", livePrivateLineTypeName, livePrivateLineActionCreate),
			err.Error(),
		)
		return
	}

	object, err := service.WaitForLivePrivateLineActive(opCtx, id, plan.AccelerationArea.ValueString(), plan.VideoCenter.ValueString(), time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the acceleration instance to become %s", livePrivateLineTypeName, LivePrivateLineActive),
			err.Error(),
		)
		return
	}
	model, err := livePrivateLineState(object, id, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: mapping %s response", livePrivateLineTypeName, livePrivateLineActionDescribe),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *livePrivateLineResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state livePrivateLineResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}

	object, err := NewService(r.Meta()).DescribeLivePrivateLineWithFilters(ctx, id, state.AccelerationArea.ValueString(), state.VideoCenter.ValueString())
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", livePrivateLineTypeName, livePrivateLineActionDescribe),
			err.Error(),
		)
		return
	}

	model, err := livePrivateLineState(object, id, state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping %s response", livePrivateLineTypeName, livePrivateLineActionDescribe),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Update is required by the resource interface. Every cloud argument is
// ForceNew and the service has no update API; a timeouts-only change reaches
// this method, which refreshes state without changing the remote binding.
func (r *livePrivateLineResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan livePrivateLineResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := plan.Id.ValueString()
	object, err := NewService(r.Meta()).DescribeLivePrivateLineWithFilters(ctx, id, plan.AccelerationArea.ValueString(), plan.VideoCenter.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling %s", livePrivateLineTypeName, livePrivateLineActionDescribe),
			err.Error(),
		)
		return
	}
	model, err := livePrivateLineState(object, id, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: mapping %s response", livePrivateLineTypeName, livePrivateLineActionDescribe),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// livePrivateLineDeleteWriteBudget preserves a bounded confirmation share within
// the same operation deadline when write retries exhaust their stage budget.
func livePrivateLineDeleteWriteBudget(remaining time.Duration) time.Duration {
	reserve := livePrivateLineReadTimeout
	if remaining <= 2*reserve {
		reserve = remaining / 2
	}
	budget := remaining - reserve
	if budget <= 0 {
		return time.Nanosecond
	}
	return budget
}

func (r *livePrivateLineResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state livePrivateLineResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, livePrivateLineDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	service := NewService(r.Meta())
	writeBudget := livePrivateLineDeleteWriteBudget(time.Until(deadline))
	retryBudget := r.Meta().GetRetryTimeout(writeBudget)
	if retryBudget <= 0 || retryBudget > writeBudget {
		retryBudget = writeBudget
	}
	if err := service.DeleteLivePrivateLine(opCtx, id, retryBudget); err != nil {
		// A binding that is already gone satisfies the delete. This also
		// releases tainted resources whose create never reached the service.
		if _, describeErr := service.describeLivePrivateLine(opCtx, id, state.AccelerationArea.ValueString(), state.VideoCenter.ValueString(), time.Until(deadline)); describeErr == nil || !errs.IsProviderNotFound(describeErr) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling %s", livePrivateLineTypeName, livePrivateLineActionDelete),
				err.Error(),
			)
			return
		}
		return
	}

	if _, err := service.WaitForLivePrivateLineDeleted(opCtx, id, state.AccelerationArea.ValueString(), state.VideoCenter.ValueString(), time.Until(deadline)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the binding to disappear", livePrivateLineTypeName),
			err.Error(),
		)
	}
}

func (r *livePrivateLineResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := livePrivateLineParseId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			fmt.Sprintf("Expected `domain_name:app_name:stream_name:acceleration_type` with any `\\` or `:` inside a name escaped as `\\\\` or `\\:`, got %q.", req.ID),
		)
		return
	}
	for _, part := range parts {
		if part == "" {
			resp.Diagnostics.AddError(
				"Invalid import ID",
				fmt.Sprintf("Expected `domain_name:app_name:stream_name:acceleration_type` with no empty part, got %q.", req.ID),
			)
			return
		}
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// livePrivateLineState maps a Describe item into the tfsdk model. The identity
// fields come from the composite ID, the echoed arguments from the API, and
// the configuration-only arguments (reuse, max_bandwidth) from the prior state
// because the API does not return them.
func livePrivateLineState(object map[string]interface{}, id string, prior livePrivateLineResourceModel) (livePrivateLineResourceModel, error) {
	parts, err := livePrivateLineParseId(id)
	if err != nil {
		return livePrivateLineResourceModel{}, err
	}
	return livePrivateLineResourceModel{
		Id:               types.StringValue(id),
		Timeouts:         prior.Timeouts,
		DomainName:       types.StringValue(parts[0]),
		AppName:          types.StringValue(parts[1]),
		StreamName:       types.StringValue(parts[2]),
		AccelerationType: types.StringValue(parts[3]),
		VideoCenter:      livePrivateLineEchoedString(object["VideoCenter"], prior.VideoCenter),
		AccelerationArea: livePrivateLineEchoedString(object["AccelerationArea"], prior.AccelerationArea),
		Reuse:            livePrivateLinePriorString(prior.Reuse),
		MaxBandwidth:     livePrivateLinePriorString(prior.MaxBandwidth),
		InstanceId:       livePrivateLineEchoedString(object["InstanceId"], prior.InstanceId),
		BindingStatus:    livePrivateLineComputedString(object["BindingStatus"]),
		Status:           livePrivateLineComputedString(object["Status"]),
		Ip:               livePrivateLineComputedString(object["IP"]),
		Uid:              livePrivateLineComputedString(object["Uid"]),
	}, nil
}

// livePrivateLineEchoedString prefers the API value for an echoed argument and
// falls back to the prior value when the response omits it, so a contract drift
// does not silently overwrite a configured ForceNew value with null.
func livePrivateLineEchoedString(raw interface{}, fallback types.String) types.String {
	if v, ok := livePrivateLineResponseString(raw); ok {
		return types.StringValue(v)
	}
	return livePrivateLinePriorString(fallback)
}

func livePrivateLinePriorString(value types.String) types.String {
	if value.IsNull() || value.IsUnknown() {
		return types.StringNull()
	}
	return value
}

func livePrivateLineComputedString(raw interface{}) types.String {
	if v, ok := livePrivateLineResponseString(raw); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// livePrivateLineParseId rejects the unmatched terminal escape that the shared
// lenient parser would otherwise discard. An even trailing run encodes literal
// backslashes and remains valid.
func livePrivateLineParseId(id string) ([]string, error) {
	trailingBackslashes := 0
	for i := len(id) - 1; i >= 0 && id[i] == '\\'; i-- {
		trailingBackslashes++
	}
	if trailingBackslashes%2 != 0 {
		return nil, fmt.Errorf("invalid LivePrivateLine ID %q: unmatched trailing escape", id)
	}
	return helper.ParseResourceIdWithEscaped(id, 4)
}

// livePrivateLineEscapeIdPart escapes the characters that the composite ID
// uses as syntax. The parser consumes '\' as an escape prefix, so the
// backslash itself is doubled before ':' is escaped.
func livePrivateLineEscapeIdPart(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), ":", `\:`)
}

// livePrivateLineIsCreateRejection reports whether the service rejected the
// create before executing it. Nothing was created in that case, so the
// deterministic identity must not remain in state as a tainted resource that
// the next apply would destroy. The set covers every documented 400 code of
// CreateLivePrivateLine; InternalError (500) and transport failures keep the
// tainted identity because their outcome is unknown.
func livePrivateLineIsCreateRejection(code string) bool {
	switch code {
	case "ConfigAlreadyExists",
		"HasNoPermission",
		"PostPayNotOpen",
		"InvalidParam",
		"NoSpecialConfiguration",
		"HasNoPermisionToCreateSLR",
		"TryAgain":
		return true
	}
	return false
}
