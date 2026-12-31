package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tea "github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// liveAIStudioLayoutAttrTypes is the element type of the layout list
// attributes. The provider serves protocol 5, which cannot express nested
// attributes, so a layout object is modeled as a list attribute holding at most
// one object instead of a nested block.
var liveAIStudioLayoutAttrTypes = map[string]attr.Type{
	"position_x":        types.Float64Type,
	"position_y":        types.Float64Type,
	"height_normalized": types.Float64Type,
}

var liveAIStudioLayoutObjectType = types.ObjectType{AttrTypes: liveAIStudioLayoutAttrTypes}

// liveAIStudioLayoutJSON is the wire shape of a layout in the Live write APIs.
// DescribeLiveAIStudio returns the same members inside JSON text with
// lower-case keys and quoted numbers; liveAIStudioLayoutListFromRaw normalizes
// both forms into the schema object.
type liveAIStudioLayoutJSON struct {
	PositionX        float64 `json:"PositionX"`
	PositionY        float64 `json:"PositionY"`
	HeightNormalized float64 `json:"HeightNormalized"`
}

const (
	liveAIStudioTypeName = "alicloud_live_live_a_i_studio"

	// liveAIStudioTimeout is the default for each configurable Create, Read,
	// Update or Delete operation budget. Every API call and wait inside that
	// operation shares its single deadline.
	liveAIStudioTimeout = 5 * time.Minute
	// liveAIStudioVisibilityTimeout bounds the wait for a newly created or
	// modified studio to appear in DescribeLiveAIStudio.
	liveAIStudioVisibilityTimeout = 60 * time.Second
	liveAIStudioVisibilityPoll    = 3 * time.Second
	liveAIStudioPageSize          = 50
	liveAIStudioMaxPages          = 100
)

var (
	_ resource.Resource                = &liveAIStudioResource{}
	_ resource.ResourceWithImportState = &liveAIStudioResource{}
	_ resource.ResourceWithModifyPlan  = &liveAIStudioResource{}
)

func NewLiveAIStudioResource() resource.Resource {
	return &liveAIStudioResource{}
}

type liveAIStudioResource struct {
	fwadapt.ResourceBase
}

// liveAIStudioResourceModel is the tfsdk model for alicloud_live_live_a_i_studio.
// The Terraform id is the system-generated StudioId. StudioName is the write
// identifier used by ModifyLiveAIStudio, which has no rename capability, so a
// name change forces replacement.
type liveAIStudioResourceModel struct {
	Id                    types.String   `tfsdk:"id"`
	StudioName            types.String   `tfsdk:"studio_name"`
	Description           types.String   `tfsdk:"description"`
	Width                 types.Int64    `tfsdk:"width"`
	Height                types.Int64    `tfsdk:"height"`
	BackgroundType        types.String   `tfsdk:"background_type"`
	BackgroundResourceId  types.String   `tfsdk:"background_resource_id"`
	BackgroundResourceUrl types.String   `tfsdk:"background_resource_url"`
	MediaType             types.String   `tfsdk:"media_type"`
	MediaResourceId       types.String   `tfsdk:"media_resource_id"`
	MediaResourceUrl      types.String   `tfsdk:"media_resource_url"`
	MediaLayout           types.List     `tfsdk:"media_layout"`
	MattingType           types.String   `tfsdk:"matting_type"`
	MattingLayout         types.List     `tfsdk:"matting_layout"`
	RuleIds               types.List     `tfsdk:"rule_ids"`
	Timeouts              timeouts.Value `tfsdk:"timeouts"`
}

func (r *liveAIStudioResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = liveAIStudioTypeName
}

func (r *liveAIStudioResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the virtual studio template.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"studio_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the virtual studio template. The name must be unique within the account and cannot be changed after creation because the update API locates the template by name; changing this value forces a new template.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the virtual studio template. Removing this argument keeps the current value.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"width": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The width of the preview in pixels. Supported width and height pairs are `640`x`360`, `360`x`640`, `854`x`480`, `480`x`854`, `1280`x`720`, `720`x`1280`, `1920`x`1080` and `1080`x`1920`. Both `width` and `height` must be set together as a supported pair; the provider validates the effective pair at plan time. Removing this argument keeps the current value. If the API omits the field or returns an empty string, the stored value is cleared to null so an out-of-band removal appears as drift.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"height": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The height of the preview in pixels. See `width` for the supported width and height pairs; both `width` and `height` must be set together as a supported pair. Removing this argument keeps the current value. If the API omits the field or returns an empty string, the stored value is cleared to null so an out-of-band removal appears as drift.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"background_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The background material type. Valid values: `VOD`, `LIVE` and `PIC`. When set, a background material is required: `background_resource_id`, or an unchanged material URL retained on the resource. Updating a URL-based template requires configuring `background_resource_id`. Removing this argument keeps the current value.",
				Validators: []validator.String{
					stringvalidator.OneOf("VOD", "LIVE", "PIC"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"background_resource_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the VOD resource used as the background. Obtain it from the VOD console. Required when `background_type` is set unless an existing material URL is kept unchanged; updating a URL-based template requires configuring `background_resource_id`. Removing this argument keeps the current value.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"background_resource_url": schema.StringAttribute{
				Computed:    true,
				Description: "The public URL of the background material returned by the API. This resource manages the background through `background_resource_id`; the URL is read-only.",
				PlanModifiers: []planmodifier.String{
					liveAIStudioDerivedURLPlanModifier{dependentAttributes: []string{"background_type", "background_resource_id"}},
				},
			},
			"media_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The media material type. Valid values: `VOD`, `LIVE` and `PIC`. When set, `media_layout` must also be set and a media material is required: `media_resource_id`, or an unchanged material URL retained on the resource. Updating a URL-based template requires configuring `media_resource_id`. Removing this argument keeps the current value.",
				Validators: []validator.String{
					stringvalidator.OneOf("VOD", "LIVE", "PIC"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"media_resource_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the VOD resource used as the media material. Obtain it from the VOD console. Required when `media_type` is set unless an existing material URL is kept unchanged; updating a URL-based template requires configuring `media_resource_id`. Removing this argument keeps the current value.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"media_resource_url": schema.StringAttribute{
				Computed:    true,
				Description: "The public URL of the media material returned by the API. This resource manages the media through `media_resource_id`; the URL is read-only.",
				PlanModifiers: []planmodifier.String{
					liveAIStudioDerivedURLPlanModifier{dependentAttributes: []string{"media_type", "media_resource_id"}},
				},
			},
			"media_layout": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: liveAIStudioLayoutObjectType,
				Description: "The layout of the media material. Must contain exactly one element when set; each element sets `position_x`, `position_y` and `height_normalized`, each a number from `0` to `1`. Requires `media_type` to be configured as well. Removing this argument keeps the current value.",
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 1),
					liveAIStudioLayoutListValidator{},
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"matting_type": schema.StringAttribute{
				Required:    true,
				Description: "The matting type applied to the input stream. Valid values: `green` (green screen), `blue` (blue screen) and `complex` (real scene).",
				Validators: []validator.String{
					stringvalidator.OneOf("green", "blue", "complex"),
				},
			},
			"matting_layout": schema.ListAttribute{
				Required:    true,
				ElementType: liveAIStudioLayoutObjectType,
				Description: "The layout of the matted portrait. Must contain exactly one element; each element sets `position_x`, `position_y` and `height_normalized`, each a number from `0` to `1`.",
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 1),
					liveAIStudioLayoutListValidator{},
				},
			},
			"rule_ids": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "The IDs of the rules bound to the virtual studio template.",
				PlanModifiers: []planmodifier.List{
					liveAIStudioRuleIdsPlanModifier{},
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.BlockAll(ctx),
		},
	}
}

// ModifyPlan validates cross-attribute constraints that schema validators
// cannot express: the media_type/media_layout/media_resource_id dependency and
// the supported width/height dimension pairs. Optional+Computed arguments
// removed from configuration keep their prior state value, so validation uses
// the effective value from configuration or prior state.
func (r *liveAIStudioResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var config liveAIStudioResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var prior liveAIStudioResourceModel
	hasState := !req.State.Raw.IsNull()
	if hasState {
		resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	r.validateMediaPlan(config, prior, hasState, resp)
	r.validateBackgroundPlan(config, prior, hasState, resp)
	r.validateDimensionPlan(config, prior, hasState, resp)
}

const liveAIStudioSupportedDimensionsText = "`640`x`360`, `360`x`640`, `854`x`480`, `480`x`854`, `1280`x`720`, `720`x`1280`, `1920`x`1080` and `1080`x`1920`"

var liveAIStudioSupportedDimensions = map[[2]int64]bool{
	{640, 360}:   true,
	{360, 640}:   true,
	{854, 480}:   true,
	{480, 854}:   true,
	{1280, 720}:  true,
	{720, 1280}:  true,
	{1920, 1080}: true,
	{1080, 1920}: true,
}

func liveAIStudioEffectiveStringSet(configValue, priorValue types.String, hasState bool) bool {
	if !configValue.IsNull() {
		return configValue.ValueString() != ""
	}
	if hasState && !priorValue.IsNull() && !priorValue.IsUnknown() {
		return priorValue.ValueString() != ""
	}
	return false
}

func liveAIStudioEffectiveListSet(configValue, priorValue types.List, hasState bool) bool {
	if !configValue.IsNull() {
		return len(configValue.Elements()) > 0
	}
	if hasState && !priorValue.IsNull() && !priorValue.IsUnknown() {
		return len(priorValue.Elements()) > 0
	}
	return false
}

func liveAIStudioMediaStringChanged(configValue, priorValue types.String, hasState bool) bool {
	if !hasState {
		return true
	}
	if configValue.IsNull() {
		return false
	}
	if priorValue.IsNull() || priorValue.IsUnknown() {
		return true
	}
	return configValue.ValueString() != priorValue.ValueString()
}

func liveAIStudioEffectiveDimension(configValue, priorValue types.Int64, hasState bool) (int64, bool) {
	if !configValue.IsNull() {
		return configValue.ValueInt64(), true
	}
	if hasState && !priorValue.IsNull() && !priorValue.IsUnknown() {
		return priorValue.ValueInt64(), true
	}
	return 0, false
}

func (r *liveAIStudioResource) validateMediaPlan(config, prior liveAIStudioResourceModel, hasState bool, resp *resource.ModifyPlanResponse) {
	if config.MediaType.IsUnknown() || config.MediaLayout.IsUnknown() || config.MediaResourceId.IsUnknown() {
		return
	}
	mediaTypeSet := liveAIStudioEffectiveStringSet(config.MediaType, prior.MediaType, hasState)
	mediaLayoutSet := liveAIStudioEffectiveListSet(config.MediaLayout, prior.MediaLayout, hasState)
	mediaResourceIDSet := liveAIStudioEffectiveStringSet(config.MediaResourceId, prior.MediaResourceId, hasState)
	// A material URL retained from prior state satisfies the dependency only
	// while the media configuration is unchanged. Any media change would drop
	// or invalidate that URL, and this resource never sends URL inputs.
	mediaResourceURLRetained := hasState &&
		!prior.MediaResourceUrl.IsNull() && !prior.MediaResourceUrl.IsUnknown() && prior.MediaResourceUrl.ValueString() != "" &&
		!liveAIStudioMediaStringChanged(config.MediaType, prior.MediaType, hasState) &&
		!liveAIStudioMediaStringChanged(config.MediaResourceId, prior.MediaResourceId, hasState)
	if mediaLayoutSet && !mediaTypeSet {
		resp.Diagnostics.AddAttributeError(
			path.Root("media_type"),
			"Missing media_type for media_layout",
			"`media_type` must be configured when `media_layout` is set: CreateLiveAIStudio and ModifyLiveAIStudio reject MediaLayout without MediaType.",
		)
		return
	}
	if mediaTypeSet && !mediaLayoutSet {
		resp.Diagnostics.AddAttributeError(
			path.Root("media_layout"),
			"Missing media_layout for media_type",
			"`media_layout` must be configured when `media_type` is set: CreateLiveAIStudio and ModifyLiveAIStudio reject a non-empty MediaType without MediaLayout.",
		)
	}
	urlOnlyPlanIsNoOp := mediaResourceURLRetained && hasState && liveAIStudioConfigKeepsState(config, prior)
	if mediaTypeSet && !mediaResourceIDSet && !urlOnlyPlanIsNoOp {
		resp.Diagnostics.AddAttributeError(
			path.Root("media_resource_id"),
			"Missing media_resource_id for media_type",
			"`media_resource_id` must be configured when `media_type` is set, including before any update to a template whose material is a URL: CreateLiveAIStudio and ModifyLiveAIStudio reject a non-empty MediaType without a media resource, and this resource does not send URL inputs.",
		)
	}
}

func (r *liveAIStudioResource) validateBackgroundPlan(config, prior liveAIStudioResourceModel, hasState bool, resp *resource.ModifyPlanResponse) {
	if config.BackgroundType.IsUnknown() || config.BackgroundResourceId.IsUnknown() {
		return
	}
	backgroundTypeSet := liveAIStudioEffectiveStringSet(config.BackgroundType, prior.BackgroundType, hasState)
	backgroundResourceIDSet := liveAIStudioEffectiveStringSet(config.BackgroundResourceId, prior.BackgroundResourceId, hasState)
	// A background material URL retained from prior state satisfies the
	// dependency only while the background configuration is unchanged. Any
	// change would drop or invalidate that URL, and this resource never sends
	// URL inputs.
	backgroundResourceURLRetained := hasState &&
		!prior.BackgroundResourceUrl.IsNull() && !prior.BackgroundResourceUrl.IsUnknown() && prior.BackgroundResourceUrl.ValueString() != "" &&
		!liveAIStudioMediaStringChanged(config.BackgroundType, prior.BackgroundType, hasState) &&
		!liveAIStudioMediaStringChanged(config.BackgroundResourceId, prior.BackgroundResourceId, hasState)
	urlOnlyPlanIsNoOp := backgroundResourceURLRetained && liveAIStudioConfigKeepsState(config, prior)
	if backgroundTypeSet && !backgroundResourceIDSet && !urlOnlyPlanIsNoOp {
		resp.Diagnostics.AddAttributeError(
			path.Root("background_resource_id"),
			"Missing background_resource_id for background_type",
			"`background_resource_id` must be configured when `background_type` is set, including before any update to a template whose background material is a URL: CreateLiveAIStudio and ModifyLiveAIStudio reject a non-empty BackgroundType without a background resource, and this resource does not send URL inputs.",
		)
	}
}

func (r *liveAIStudioResource) validateDimensionPlan(config, prior liveAIStudioResourceModel, hasState bool, resp *resource.ModifyPlanResponse) {
	if config.Width.IsUnknown() || config.Height.IsUnknown() {
		return
	}
	width, widthSet := liveAIStudioEffectiveDimension(config.Width, prior.Width, hasState)
	height, heightSet := liveAIStudioEffectiveDimension(config.Height, prior.Height, hasState)
	if !widthSet && !heightSet {
		return
	}
	if widthSet && heightSet && liveAIStudioSupportedDimensions[[2]int64{width, height}] {
		return
	}
	if widthSet && !heightSet {
		resp.Diagnostics.AddAttributeError(
			path.Root("height"),
			"Missing height for width",
			fmt.Sprintf("`height` must be configured together with `width` as one of the supported pairs (%s).", liveAIStudioSupportedDimensionsText),
		)
		return
	}
	if !widthSet && heightSet {
		resp.Diagnostics.AddAttributeError(
			path.Root("width"),
			"Missing width for height",
			fmt.Sprintf("`width` must be configured together with `height` as one of the supported pairs (%s).", liveAIStudioSupportedDimensionsText),
		)
		return
	}
	resp.Diagnostics.AddAttributeError(
		path.Root("width"),
		"Unsupported width and height combination",
		fmt.Sprintf("The effective width %d and height %d are not a supported resolution pair. Supported pairs are %s.", width, height, liveAIStudioSupportedDimensionsText),
	)
}

// liveAIStudioRuleIdsPlanModifier keeps the prior rule_ids on no-op and import
// plans while leaving it unknown whenever the configuration changes or the
// resource is created. rule_ids is a Computed-only output that can change out
// of band, so unconditional UseStateForUnknown would pin a stale value across
// real updates.
type liveAIStudioRuleIdsPlanModifier struct{}

func (liveAIStudioRuleIdsPlanModifier) Description(context.Context) string {
	return "keeps the prior rule_ids only when no other configuration changes"
}

func (m liveAIStudioRuleIdsPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (liveAIStudioRuleIdsPlanModifier) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if req.State.Raw.Type() == nil || req.State.Raw.IsNull() {
		return
	}
	if !req.PlanValue.IsUnknown() {
		return
	}
	var config, state liveAIStudioResourceModel
	if diags := req.Config.Get(ctx, &config); diags.HasError() {
		return
	}
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		return
	}
	if !liveAIStudioConfigKeepsState(config, state) {
		return
	}
	resp.PlanValue = req.StateValue
}

// liveAIStudioConfigKeepsState reports whether every configurable attribute in
// the configuration leaves the prior state value in effect.
func liveAIStudioConfigKeepsState(config, state liveAIStudioResourceModel) bool {
	if !liveAIStudioRequiredStringConfigKeepsState(config.StudioName, state.StudioName) {
		return false
	}
	if !liveAIStudioRequiredStringConfigKeepsState(config.MattingType, state.MattingType) {
		return false
	}
	if !liveAIStudioRequiredLayoutConfigKeepsState(config.MattingLayout, state.MattingLayout) {
		return false
	}
	if !liveAIStudioOptionalStringConfigKeepsState(config.Description, state.Description) {
		return false
	}
	if !liveAIStudioOptionalIntConfigKeepsState(config.Width, state.Width) {
		return false
	}
	if !liveAIStudioOptionalIntConfigKeepsState(config.Height, state.Height) {
		return false
	}
	if !liveAIStudioOptionalStringConfigKeepsState(config.BackgroundType, state.BackgroundType) {
		return false
	}
	if !liveAIStudioOptionalStringConfigKeepsState(config.BackgroundResourceId, state.BackgroundResourceId) {
		return false
	}
	if !liveAIStudioOptionalStringConfigKeepsState(config.MediaType, state.MediaType) {
		return false
	}
	if !liveAIStudioOptionalStringConfigKeepsState(config.MediaResourceId, state.MediaResourceId) {
		return false
	}
	if !liveAIStudioOptionalLayoutConfigKeepsState(config.MediaLayout, state.MediaLayout) {
		return false
	}
	return true
}

func liveAIStudioRequiredStringConfigKeepsState(config, state types.String) bool {
	if config.IsUnknown() {
		return false
	}
	return config.Equal(state)
}

func liveAIStudioOptionalStringConfigKeepsState(config, state types.String) bool {
	if config.IsNull() {
		return true
	}
	return liveAIStudioRequiredStringConfigKeepsState(config, state)
}

func liveAIStudioOptionalIntConfigKeepsState(config, state types.Int64) bool {
	if config.IsNull() {
		return true
	}
	if config.IsUnknown() {
		return false
	}
	return config.Equal(state)
}

func liveAIStudioRequiredLayoutConfigKeepsState(config, state types.List) bool {
	if config.IsNull() {
		return state.IsNull()
	}
	return liveAIStudioLayoutConfigKeepsState(config, state)
}

func liveAIStudioOptionalLayoutConfigKeepsState(config, state types.List) bool {
	if config.IsNull() {
		return true
	}
	return liveAIStudioLayoutConfigKeepsState(config, state)
}

// liveAIStudioLayoutConfigKeepsState compares layout values by their float64
// semantics. HCL numbers arrive with more precision than the float64 values the
// provider writes to state, so types.Float64Value.Equal would never match even
// for the same decimal literal.
func liveAIStudioLayoutConfigKeepsState(config, state types.List) bool {
	if config.IsUnknown() || state.IsNull() || state.IsUnknown() {
		return false
	}
	configElements := config.Elements()
	stateElements := state.Elements()
	if len(configElements) != len(stateElements) {
		return false
	}
	for index := range configElements {
		configObject, ok := configElements[index].(types.Object)
		if !ok || configObject.IsNull() || configObject.IsUnknown() {
			return false
		}
		stateObject, ok := stateElements[index].(types.Object)
		if !ok || stateObject.IsNull() || stateObject.IsUnknown() {
			return false
		}
		configAttributes := configObject.Attributes()
		stateAttributes := stateObject.Attributes()
		for _, name := range []string{"position_x", "position_y", "height_normalized"} {
			configValue, ok := configAttributes[name].(types.Float64)
			if !ok || configValue.IsNull() || configValue.IsUnknown() {
				return false
			}
			stateValue, ok := stateAttributes[name].(types.Float64)
			if !ok || stateValue.IsNull() || stateValue.IsUnknown() {
				return false
			}
			if configValue.ValueFloat64() != stateValue.ValueFloat64() {
				return false
			}
		}
	}
	return true
}

func (r *liveAIStudioResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan liveAIStudioResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, liveAIStudioTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	action := "CreateLiveAIStudio"
	request, requestErr := r.requestFromPlan(plan)
	if requestErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: building the %s request", liveAIStudioTypeName, action),
			requestErr.Error(),
		)
		return
	}
	// CreateLiveAIStudio exposes no ClientToken, so a retried write could create
	// a second template. Fail fast instead of retrying an ambiguous outcome.
	response, err := liveAIStudioRpcPost(opCtx, r.Meta(), action, request, helper.NonIdempotentWritePolicy())
	if err != nil {
		message := errs.WrapErrorf(err, errs.DefaultErrorMsg, liveAIStudioTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()
		if liveAIStudioCreateOutcomeUnknown(err) {
			message += "; the create result is unknown: check `DescribeLiveAIStudio` for a template with this `studio_name` and import it if it exists before retrying"
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", liveAIStudioTypeName, action),
			message,
		)
		return
	}
	studioId, err := r.liveAIStudioCreatedStudioId(opCtx, response, plan.StudioName.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: resolving the new StudioId", liveAIStudioTypeName),
			err.Error(),
		)
		return
	}

	// Save the id as soon as it is known so a failed read/wait cannot orphan the
	// created template.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(studioId))...)
	if resp.Diagnostics.HasError() {
		return
	}
	state, err := r.waitForLiveAIStudio(opCtx, studioId, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the created template %s", liveAIStudioTypeName, studioId),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *liveAIStudioResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state liveAIStudioResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, liveAIStudioTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	object, err := r.readLiveAIStudio(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: %s", liveAIStudioTypeName, id),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	refreshed, diags := liveAIStudioStateFromObject(ctx, id, object, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
}

func (r *liveAIStudioResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan liveAIStudioResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := plan.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing id", liveAIStudioTypeName),
			"The resource has no id in state.",
		)
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, liveAIStudioTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	action := "ModifyLiveAIStudio"
	request, requestErr := r.requestFromPlan(plan)
	if requestErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: building the %s request", liveAIStudioTypeName, action),
			requestErr.Error(),
		)
		return
	}
	if _, err := liveAIStudioRpcPost(opCtx, r.Meta(), action, request, helper.DefaultWritePolicy().WithActionTimeoutRetries()); err != nil {
		if liveAIStudioNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: template %s no longer exists", liveAIStudioTypeName, id),
				fmt.Sprintf("ModifyLiveAIStudio reported InvalidConfiguration.NotFound for %s, so the template was deleted outside Terraform. Refresh or re-plan this resource to remove it from state, then apply the remaining changes.", id),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling %s", liveAIStudioTypeName, action),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	state, err := r.waitForLiveAIStudio(opCtx, id, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the template %s", liveAIStudioTypeName, id),
			err.Error(),
		)
		return
	}
	// rule_ids is not managed by this resource and can change out of band, so
	// the state written here always comes from the post-update Describe value.
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *liveAIStudioResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state liveAIStudioResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, liveAIStudioTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	action := "DeleteLiveAIStudio"
	request := map[string]interface{}{
		"RegionId": r.Meta().RegionId,
		"StudioId": id,
	}
	if _, err := liveAIStudioRpcPost(opCtx, r.Meta(), action, request, helper.DefaultWritePolicy().WithActionTimeoutRetries()); err != nil {
		if liveAIStudioNotFound(err) {
			return
		}
		if liveAIStudioHasErrorCode(err, "IncorrectStudioStatus.Inuse") {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: the template is in use", liveAIStudioTypeName),
				"DeleteLiveAIStudio rejects a template that still has bound rules. Unbind the rules (see `rule_ids`) before destroying this template.",
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", liveAIStudioTypeName, action),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	if err := r.waitForLiveAIStudioDeleted(opCtx, id); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the template %s to disappear", liveAIStudioTypeName, id),
			err.Error(),
		)
	}
}

func (r *liveAIStudioResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid import ID", liveAIStudioTypeName),
			"The import ID must be the StudioId of the virtual studio template.",
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(req.ID))...)
}

// requestFromPlan builds the Create/Modify request. ModifyLiveAIStudio is sent
// the complete planned configuration: StudioName, MattingType and
// MattingLayout are always present, and every configured optional value is
// included so an omitted parameter never resets or retains an unintended
// server-side value. Attributes that plan keeps from prior state because the
// user removed them stay in the request, which makes removal a no-op instead of
// a permanent diff.
func (r *liveAIStudioResource) requestFromPlan(plan liveAIStudioResourceModel) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"RegionId":    r.Meta().RegionId,
		"StudioName":  plan.StudioName.ValueString(),
		"MattingType": plan.MattingType.ValueString(),
	}
	mattingLayout, err := liveAIStudioLayoutToJSON(plan.MattingLayout)
	if err != nil {
		return nil, fmt.Errorf("matting_layout is not a usable layout: %s", err)
	}
	if mattingLayout != "" {
		request["MattingLayout"] = mattingLayout
	}
	liveAIStudioAddString(request, "Description", plan.Description)
	liveAIStudioAddInt(request, "Width", plan.Width)
	liveAIStudioAddInt(request, "Height", plan.Height)
	liveAIStudioAddString(request, "BackgroundType", plan.BackgroundType)
	liveAIStudioAddString(request, "BackgroundResourceId", plan.BackgroundResourceId)
	backgroundTypeValue := ""
	if !plan.BackgroundType.IsNull() && !plan.BackgroundType.IsUnknown() {
		backgroundTypeValue = plan.BackgroundType.ValueString()
	}
	backgroundResourceIDValue := ""
	if !plan.BackgroundResourceId.IsNull() && !plan.BackgroundResourceId.IsUnknown() {
		backgroundResourceIDValue = plan.BackgroundResourceId.ValueString()
	}
	if backgroundTypeValue != "" && backgroundResourceIDValue == "" {
		return nil, fmt.Errorf("background_type is not usable without background_resource_id: the API requires BackgroundResourceId or BackgroundResourceUrl when BackgroundType is set, and this resource does not send URL inputs")
	}
	liveAIStudioAddString(request, "MediaType", plan.MediaType)
	liveAIStudioAddString(request, "MediaResourceId", plan.MediaResourceId)
	mediaTypeValue := ""
	if !plan.MediaType.IsNull() && !plan.MediaType.IsUnknown() {
		mediaTypeValue = plan.MediaType.ValueString()
	}
	mediaResourceIDValue := ""
	if !plan.MediaResourceId.IsNull() && !plan.MediaResourceId.IsUnknown() {
		mediaResourceIDValue = plan.MediaResourceId.ValueString()
	}
	mediaLayout, err := liveAIStudioLayoutToJSON(plan.MediaLayout)
	if err != nil {
		return nil, fmt.Errorf("media_layout is not a usable layout: %s", err)
	}
	if mediaLayout != "" {
		if mediaTypeValue == "" {
			return nil, fmt.Errorf("media_layout is not usable without media_type: the API requires MediaType when MediaLayout is present")
		}
		request["MediaLayout"] = mediaLayout
	}
	if mediaTypeValue != "" && mediaLayout == "" {
		return nil, fmt.Errorf("media_type is not usable without media_layout: the API requires MediaLayout when MediaType is set")
	}
	if mediaTypeValue != "" && mediaResourceIDValue == "" {
		return nil, fmt.Errorf("media_type is not usable without media_resource_id: the API requires MediaResourceId or MediaResourceUrl when MediaType is set, and this resource does not send URL inputs")
	}
	if err := liveAIStudioValidateRequestDimensions(request); err != nil {
		return nil, err
	}
	return request, nil
}

func liveAIStudioValidateRequestDimensions(request map[string]interface{}) error {
	widthRaw, hasWidth := request["Width"]
	heightRaw, hasHeight := request["Height"]
	if !hasWidth && !hasHeight {
		return nil
	}
	if hasWidth != hasHeight {
		return fmt.Errorf("width and height must be specified together as one of the supported pairs (%s)", liveAIStudioSupportedDimensionsText)
	}
	width, widthOK := widthRaw.(int64)
	height, heightOK := heightRaw.(int64)
	if !widthOK || !heightOK {
		return fmt.Errorf("width and height must be integers from the supported pairs (%s)", liveAIStudioSupportedDimensionsText)
	}
	if !liveAIStudioSupportedDimensions[[2]int64{width, height}] {
		return fmt.Errorf("unsupported width and height combination %dx%d; supported pairs are %s", width, height, liveAIStudioSupportedDimensionsText)
	}
	return nil
}

// liveAIStudioLayoutToJSON converts a single-element layout list into the JSON
// object string the Live write APIs expect. A null, unknown or empty list has
// no layout to send.
func liveAIStudioLayoutToJSON(value types.List) (string, error) {
	if value.IsNull() || value.IsUnknown() {
		return "", nil
	}
	elements := value.Elements()
	if len(elements) == 0 {
		return "", nil
	}
	object, ok := elements[0].(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return "", fmt.Errorf("the layout element is not a known object")
	}
	attributes := object.Attributes()
	readMember := func(name string) (float64, error) {
		raw, ok := attributes[name]
		if !ok || raw.IsNull() || raw.IsUnknown() {
			return 0, fmt.Errorf("`%s` is not known", name)
		}
		number, ok := raw.(types.Float64)
		if !ok {
			return 0, fmt.Errorf("`%s` is not a number", name)
		}
		return number.ValueFloat64(), nil
	}
	positionX, err := readMember("position_x")
	if err != nil {
		return "", err
	}
	positionY, err := readMember("position_y")
	if err != nil {
		return "", err
	}
	heightNormalized, err := readMember("height_normalized")
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(liveAIStudioLayoutJSON{
		PositionX:        positionX,
		PositionY:        positionY,
		HeightNormalized: heightNormalized,
	})
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func liveAIStudioAddString(request map[string]interface{}, key string, value types.String) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	request[key] = value.ValueString()
}

func liveAIStudioAddInt(request map[string]interface{}, key string, value types.Int64) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	request[key] = value.ValueInt64()
}

// waitForLiveAIStudio waits for DescribeLiveAIStudio to return the template.
// The 60 second visibility window is clipped to the remaining operation budget
// on ctx so the create or update never outlives its single deadline.
func (r *liveAIStudioResource) waitForLiveAIStudio(ctx context.Context, id string, prior liveAIStudioResourceModel) (*liveAIStudioResourceModel, error) {
	waitTimeout := liveAIStudioVisibilityTimeout
	if remaining := liveAIStudioRemaining(ctx); remaining < waitTimeout {
		waitTimeout = remaining
	}
	if waitTimeout <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("template %s was not visible in DescribeLiveAIStudio within %s", id, liveAIStudioVisibilityTimeout)
	}
	var state *liveAIStudioResourceModel
	stateConf := helper.BuildStateConf(
		[]string{"absent"},
		[]string{"present"},
		waitTimeout,
		0,
		func() (interface{}, string, error) {
			object, err := r.readLiveAIStudio(ctx, id)
			if err != nil {
				return nil, "", err
			}
			if object == nil {
				return map[string]interface{}{}, "absent", nil
			}
			mapped, diags := liveAIStudioStateFromObject(ctx, id, object, &prior)
			if diags.HasError() {
				return nil, "", fmt.Errorf("reading the template %s: %s", id, diags.Errors()[0].Detail())
			}
			state = mapped
			return object, "present", nil
		},
	)
	stateConf.MinTimeout = liveAIStudioVisibilityPoll
	stateConf.PollInterval = liveAIStudioVisibilityPoll
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return nil, err
	}
	if state == nil {
		return nil, fmt.Errorf("template %s was not visible in DescribeLiveAIStudio within %s", id, liveAIStudioVisibilityTimeout)
	}
	return state, nil
}

// waitForLiveAIStudioDeleted waits for DescribeLiveAIStudio to stop returning
// the template. DeleteLiveAIStudio is documented as synchronous, but reading
// back avoids leaving a template that can still be observed immediately after
// the call. The wait shares the Delete operation budget on ctx.
func (r *liveAIStudioResource) waitForLiveAIStudioDeleted(ctx context.Context, id string) error {
	remaining := liveAIStudioRemaining(ctx)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		return fmt.Errorf("timeout waiting for template %s to disappear from DescribeLiveAIStudio", id)
	}
	stateConf := helper.BuildStateConf(
		[]string{"present"},
		[]string{"absent"},
		remaining,
		0,
		func() (interface{}, string, error) {
			object, err := r.readLiveAIStudio(ctx, id)
			if err != nil {
				return nil, "", err
			}
			if object == nil {
				return map[string]interface{}{}, "absent", nil
			}
			return object, "present", nil
		},
	)
	stateConf.MinTimeout = liveAIStudioVisibilityPoll
	stateConf.PollInterval = liveAIStudioVisibilityPoll
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("waiting for template %s to disappear: %w", id, err)
	}
	return nil
}

// readLiveAIStudio returns the template with the requested StudioId, or nil when
// the API reports that it does not exist.
func (r *liveAIStudioResource) readLiveAIStudio(ctx context.Context, studioId string) (map[string]interface{}, error) {
	items, err := r.describeLiveAIStudio(ctx, studioId, map[string]interface{}{"StudioId": studioId})
	if err != nil {
		if liveAIStudioNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	for _, item := range items {
		if v, ok := item["TemplateId"].(string); ok && v == studioId {
			return item, nil
		}
	}
	return nil, nil
}

// liveAIStudioCreatedStudioId resolves the id of a successful synchronous create.
// When the response carries no usable StudioId, the template is located by its
// unique StudioName so the create is not left as an untracked orphan.
func (r *liveAIStudioResource) liveAIStudioCreatedStudioId(ctx context.Context, response map[string]interface{}, studioName string) (string, error) {
	rawStudioId, err := jsonpath.Get("$.StudioId", response)
	if err == nil {
		if studioId, ok := rawStudioId.(string); ok && studioId != "" {
			return studioId, nil
		}
	}
	items, describeErr := r.describeLiveAIStudio(ctx, "studio_name="+studioName, map[string]interface{}{"StudioName": studioName})
	if describeErr != nil {
		return "", fmt.Errorf("CreateLiveAIStudio succeeded but returned no usable StudioId (%T %v), and DescribeLiveAIStudio could not locate the template by studio_name %q: %s", rawStudioId, rawStudioId, studioName, describeErr)
	}
	studioId, matchErr := liveAIStudioTemplateIdByName(items, studioName)
	if matchErr != nil {
		return "", fmt.Errorf("CreateLiveAIStudio succeeded but returned no usable StudioId (%T %v): %s", rawStudioId, rawStudioId, matchErr)
	}
	if studioId == "" {
		return "", fmt.Errorf("CreateLiveAIStudio succeeded but returned no usable StudioId (%T %v) and no template named %q is visible in DescribeLiveAIStudio; the create result is unknown: check `DescribeLiveAIStudio` for this `studio_name` and import it if it exists before retrying", rawStudioId, rawStudioId, studioName)
	}
	return studioId, nil
}

// liveAIStudioTemplateIdByName returns the id of the single template named
// studioName. StudioName is unique per account, so more than one id is an error.
func liveAIStudioTemplateIdByName(items []map[string]interface{}, studioName string) (string, error) {
	studioId := ""
	for _, item := range items {
		if name, ok := item["TemplateName"].(string); !ok || name != studioName {
			continue
		}
		templateId, ok := item["TemplateId"].(string)
		if !ok || templateId == "" {
			continue
		}
		if studioId != "" && studioId != templateId {
			return "", fmt.Errorf("DescribeLiveAIStudio returned multiple templates named %q", studioName)
		}
		studioId = templateId
	}
	return studioId, nil
}

func (r *liveAIStudioResource) describeLiveAIStudio(ctx context.Context, scope string, filters map[string]interface{}) ([]map[string]interface{}, error) {
	request := map[string]interface{}{
		"RegionId":   r.Meta().RegionId,
		"PageNumber": 1,
		"PageSize":   liveAIStudioPageSize,
	}
	for key, value := range filters {
		request[key] = value
	}
	result := make([]map[string]interface{}, 0)
	for page := 1; page <= liveAIStudioMaxPages; page++ {
		request["PageNumber"] = page
		response, err := liveAIStudioRpcPost(ctx, r.Meta(), "DescribeLiveAIStudio", request, helper.DefaultReadPolicy().WithActionTimeoutRetries())
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, scope, "DescribeLiveAIStudio", errs.AlibabaCloudSdkGoERROR)
		}
		items, err := liveAIStudioSubtitleConfigs(response)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, scope, "$.StudioConfigs.SubtitleConfig", response)
		}
		result = append(result, items...)
		if len(items) < liveAIStudioPageSize {
			return result, nil
		}
		if total, ok := liveAIStudioResponseTotal(response); ok && page*liveAIStudioPageSize >= total {
			return result, nil
		}
	}
	// A full final page without a Total proving completion means the listing may
	// continue past the page guard. Report an error instead of returning a
	// truncated result that callers would mistake for an absent template.
	return nil, fmt.Errorf("DescribeLiveAIStudio returned %d full pages and reached the pagination limit of %d pages (page size %d); the template list may be incomplete", liveAIStudioMaxPages, liveAIStudioMaxPages, liveAIStudioPageSize)
}

func liveAIStudioResponseTotal(response map[string]interface{}) (int, bool) {
	raw, ok := response["Total"]
	if !ok || raw == nil {
		return 0, false
	}
	switch value := raw.(type) {
	case float64:
		return int(value), true
	case float32:
		return int(value), true
	case int:
		return value, true
	case int64:
		return int(value), true
	case json.Number:
		parsed, err := value.Int64()
		if err != nil {
			return 0, false
		}
		return int(parsed), true
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func liveAIStudioSubtitleConfigs(response map[string]interface{}) ([]map[string]interface{}, error) {
	rawConfigs, ok := response["StudioConfigs"]
	if !ok || rawConfigs == nil {
		return nil, nil
	}
	configs, ok := rawConfigs.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("StudioConfigs is not an object: %T", rawConfigs)
	}
	rawItems, ok := configs["SubtitleConfig"]
	if !ok || rawItems == nil {
		return nil, nil
	}
	items, ok := rawItems.([]interface{})
	if !ok {
		return nil, fmt.Errorf("StudioConfigs.SubtitleConfig is not a list: %T", rawItems)
	}
	result := make([]map[string]interface{}, 0, len(items))
	for _, raw := range items {
		if item, ok := raw.(map[string]interface{}); ok {
			result = append(result, item)
		}
	}
	return result, nil
}

// liveAIStudioStateFromObject maps a DescribeLiveAIStudio item to state. The
// API returns the layouts as JSON text with lower-case keys and quoted numbers,
// so each layout is parsed into the schema object; an omitted layout field
// keeps the prior value and an empty layout object maps to null.
func liveAIStudioStateFromObject(ctx context.Context, id string, object map[string]interface{}, prior *liveAIStudioResourceModel) (*liveAIStudioResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	studioName, ok := object["TemplateName"].(string)
	if !ok || studioName == "" {
		diags.AddError(
			fmt.Sprintf("Reading %s: missing TemplateName", liveAIStudioTypeName),
			fmt.Sprintf("DescribeLiveAIStudio returned no TemplateName for the template %s.", id),
		)
		return nil, diags
	}
	mattingType, ok := object["MattingType"].(string)
	if !ok || mattingType == "" {
		diags.AddError(
			fmt.Sprintf("Reading %s: missing MattingType", liveAIStudioTypeName),
			fmt.Sprintf("DescribeLiveAIStudio returned no MattingType for the template %s.", id),
		)
		return nil, diags
	}

	ruleIds, ruleDiags := liveAIStudioRuleIds(ctx, object)
	diags.Append(ruleDiags...)
	if diags.HasError() {
		return nil, diags
	}

	width, err := liveAIStudioOptionalInt(object["Width"])
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: invalid Width", liveAIStudioTypeName),
			fmt.Sprintf("DescribeLiveAIStudio returned an invalid Width for the template %s: %s.", id, err),
		)
		return nil, diags
	}
	height, err := liveAIStudioOptionalInt(object["Height"])
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: invalid Height", liveAIStudioTypeName),
			fmt.Sprintf("DescribeLiveAIStudio returned an invalid Height for the template %s: %s.", id, err),
		)
		return nil, diags
	}

	mediaLayout, _, err := liveAIStudioLayoutListFromRaw(object["MediaLayout"], prior.MediaLayout)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: invalid MediaLayout", liveAIStudioTypeName),
			fmt.Sprintf("DescribeLiveAIStudio returned an invalid MediaLayout for the template %s: %s.", id, err),
		)
		return nil, diags
	}
	mattingLayout, mattingLayoutFound, err := liveAIStudioLayoutListFromRaw(object["MattingLayout"], prior.MattingLayout)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: invalid MattingLayout", liveAIStudioTypeName),
			fmt.Sprintf("DescribeLiveAIStudio returned an invalid MattingLayout for the template %s: %s.", id, err),
		)
		return nil, diags
	}
	// MattingLayout is required on create and modify, so a template without it
	// is an invalid response rather than an empty layout to carry forward.
	if !mattingLayoutFound {
		diags.AddError(
			fmt.Sprintf("Reading %s: missing MattingLayout", liveAIStudioTypeName),
			fmt.Sprintf("DescribeLiveAIStudio returned no MattingLayout for the template %s.", id),
		)
		return nil, diags
	}

	state := &liveAIStudioResourceModel{
		Id:                    types.StringValue(id),
		StudioName:            types.StringValue(studioName),
		Description:           liveAIStudioOptionalString(object["Description"], prior.Description),
		Width:                 width,
		Height:                height,
		BackgroundType:        liveAIStudioOptionalString(object["BackgroundType"], prior.BackgroundType),
		BackgroundResourceId:  liveAIStudioOptionalString(object["BackgroundResourceId"], prior.BackgroundResourceId),
		BackgroundResourceUrl: liveAIStudioComputedString(object["BackgroundResourceUrl"]),
		MediaType:             liveAIStudioOptionalString(object["MediaType"], prior.MediaType),
		MediaResourceId:       liveAIStudioOptionalString(object["MediaResourceId"], prior.MediaResourceId),
		MediaResourceUrl:      liveAIStudioComputedString(object["MediaResourceUrl"]),
		MediaLayout:           mediaLayout,
		MattingType:           types.StringValue(mattingType),
		MattingLayout:         mattingLayout,
		RuleIds:               ruleIds,
		Timeouts:              prior.Timeouts,
	}
	return state, diags
}

// liveAIStudioOptionalString keeps an explicit API value, including an empty
// string, so that a configured empty string plans and applies consistently.
// When the API omits the field, the prior value is kept so that an optional
// argument removed from configuration does not create a permanent diff.
func liveAIStudioOptionalString(raw interface{}, prior types.String) types.String {
	if value, ok := raw.(string); ok {
		return types.StringValue(value)
	}
	if !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return types.StringNull()
}

// liveAIStudioComputedString maps a read-only material URL; an absent or empty
// URL is null.
func liveAIStudioComputedString(raw interface{}) types.String {
	if value, ok := raw.(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

// liveAIStudioOptionalInt maps an API integer that the service returns as a
// string. An omitted field or an empty string means the service reports no
// value for the attribute, so it maps to null: an out-of-band clear surfaces
// as drift instead of silently keeping (and later re-sending) the prior value.
func liveAIStudioOptionalInt(raw interface{}) (types.Int64, error) {
	if raw == nil {
		return types.Int64Null(), nil
	}
	switch v := raw.(type) {
	case string:
		if v == "" {
			return types.Int64Null(), nil
		}
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return types.Int64Null(), fmt.Errorf("value %q is not an integer", v)
		}
		return types.Int64Value(parsed), nil
	case float64:
		return types.Int64Value(int64(v)), nil
	case int:
		return types.Int64Value(int64(v)), nil
	case int64:
		return types.Int64Value(v), nil
	default:
		return types.Int64Null(), fmt.Errorf("unexpected type %T", raw)
	}
}

func liveAIStudioPriorLayout(prior types.List) types.List {
	if !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return types.ListNull(liveAIStudioLayoutObjectType)
}

// liveAIStudioLayoutListFromRaw maps an API layout value to the schema list.
// The second result reports whether the API supplied a non-empty layout; an
// absent field keeps the prior value, while an explicit empty layout (empty
// string or empty object) maps to null. The API value may be a JSON string
// (possibly nested once more inside a JSON string) or an already decoded
// object.
func liveAIStudioLayoutListFromRaw(raw interface{}, prior types.List) (types.List, bool, error) {
	if raw == nil {
		return liveAIStudioPriorLayout(prior), false, nil
	}
	var document interface{}
	switch value := raw.(type) {
	case string:
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			return types.ListNull(liveAIStudioLayoutObjectType), false, nil
		}
		decoded, err := liveAIStudioDecodeLayoutJSON(trimmed)
		if err != nil {
			return types.ListNull(liveAIStudioLayoutObjectType), false, err
		}
		document = decoded
	case map[string]interface{}:
		document = value
	default:
		return types.ListNull(liveAIStudioLayoutObjectType), false, fmt.Errorf("unexpected layout type %T", raw)
	}
	// DescribeLiveAIStudio returns an empty layout object ("{}") for a layout
	// that is not configured or was cleared by a Modify request, for example
	// MediaLayout on a template without media material. Map it to null so a
	// cleared layout is reported as drift instead of keeping a stale prior.
	if object, ok := document.(map[string]interface{}); ok && len(object) == 0 {
		return types.ListNull(liveAIStudioLayoutObjectType), false, nil
	}
	list, err := liveAIStudioLayoutListFromDocument(document)
	if err != nil {
		return types.ListNull(liveAIStudioLayoutObjectType), false, err
	}
	return list, true, nil
}

func liveAIStudioDecodeLayoutJSON(text string) (interface{}, error) {
	decode := func(raw string) (interface{}, error) {
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.UseNumber()
		var value interface{}
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		return value, nil
	}
	value, err := decode(text)
	if err != nil {
		return nil, err
	}
	nested, ok := value.(string)
	if !ok {
		return value, nil
	}
	nested = strings.TrimSpace(nested)
	if nested == "" {
		return nil, fmt.Errorf("empty layout document")
	}
	value, err = decode(nested)
	if err != nil {
		return nil, err
	}
	if _, stillString := value.(string); stillString {
		return nil, fmt.Errorf("layout JSON is still a string after two decodes")
	}
	return value, nil
}

func liveAIStudioLayoutListFromDocument(document interface{}) (types.List, error) {
	object, ok := document.(map[string]interface{})
	if !ok || object == nil {
		return types.ListNull(liveAIStudioLayoutObjectType), fmt.Errorf("layout is not a JSON object")
	}
	members := make(map[string]interface{}, len(object))
	for key, value := range object {
		normalized := strings.ToLower(strings.ReplaceAll(key, "_", ""))
		members[normalized] = value
	}
	readMember := func(name string) (float64, error) {
		value, ok := members[name]
		if !ok {
			return 0, fmt.Errorf("missing `%s`", name)
		}
		return liveAIStudioLayoutFloat(value)
	}
	positionX, err := readMember("positionx")
	if err != nil {
		return types.ListNull(liveAIStudioLayoutObjectType), err
	}
	positionY, err := readMember("positiony")
	if err != nil {
		return types.ListNull(liveAIStudioLayoutObjectType), err
	}
	heightNormalized, err := readMember("heightnormalized")
	if err != nil {
		return types.ListNull(liveAIStudioLayoutObjectType), err
	}
	return types.ListValueMust(liveAIStudioLayoutObjectType, []attr.Value{
		types.ObjectValueMust(liveAIStudioLayoutAttrTypes, map[string]attr.Value{
			"position_x":        types.Float64Value(positionX),
			"position_y":        types.Float64Value(positionY),
			"height_normalized": types.Float64Value(heightNormalized),
		}),
	}), nil
}

func liveAIStudioLayoutFloat(value interface{}) (float64, error) {
	switch typed := value.(type) {
	case json.Number:
		return strconv.ParseFloat(typed.String(), 64)
	case float64:
		return typed, nil
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed == "" {
			return 0, fmt.Errorf("empty layout member")
		}
		return strconv.ParseFloat(trimmed, 64)
	default:
		return 0, fmt.Errorf("unexpected layout member type %T", value)
	}
}

func liveAIStudioRuleIds(ctx context.Context, object map[string]interface{}) (types.List, diag.Diagnostics) {
	ruleIds := make([]string, 0)
	if rawRules, ok := object["RuleIds"]; ok && rawRules != nil {
		rules, ok := rawRules.(map[string]interface{})
		if !ok {
			return types.ListNull(types.StringType), diag.Diagnostics{diag.NewErrorDiagnostic(
				fmt.Sprintf("Reading %s: invalid RuleIds", liveAIStudioTypeName),
				fmt.Sprintf("DescribeLiveAIStudio returned RuleIds with an unexpected type %T.", rawRules),
			)}
		}
		if rawIds, ok := rules["ruleId"]; ok && rawIds != nil {
			ids, ok := rawIds.([]interface{})
			if !ok {
				return types.ListNull(types.StringType), diag.Diagnostics{diag.NewErrorDiagnostic(
					fmt.Sprintf("Reading %s: invalid RuleIds.ruleId", liveAIStudioTypeName),
					fmt.Sprintf("DescribeLiveAIStudio returned RuleIds.ruleId with an unexpected type %T.", rawIds),
				)}
			}
			for _, raw := range ids {
				if id, ok := raw.(string); ok && id != "" {
					ruleIds = append(ruleIds, id)
				}
			}
		}
	}
	value, diags := types.ListValueFrom(ctx, types.StringType, ruleIds)
	if diags.HasError() {
		return types.ListNull(types.StringType), diags
	}
	return value, diags
}

// liveAIStudioHasErrorCode compares only the structured business code. Prefix
// matches and free-form Data/message substrings cannot prove a resource state
// transition such as deletion or in-use rejection.
func liveAIStudioHasErrorCode(err error, expected string) bool {
	for {
		var complexError *errs.ComplexError
		if !errors.As(err, &complexError) || complexError.Cause == nil {
			break
		}
		err = complexError.Cause
	}
	var sdkError *tea.SDKError
	if !errors.As(err, &sdkError) {
		return false
	}
	return tea.StringValue(sdkError.Code) == expected
}

// liveAIStudioNotFound reports whether the API says the template no longer
// exists. The Live APIs use InvalidConfiguration.NotFound for an unknown
// template; LiveServiceNotFound means the product is not activated and must not
// be treated as an absent resource.
func liveAIStudioNotFound(err error) bool {
	return liveAIStudioHasErrorCode(err, "InvalidConfiguration.NotFound")
}

// liveAIStudioCreateOutcomeUnknown reports whether a failed create may still
// have taken effect. A transport failure carries no API error code, an
// undecodable or gateway response has no code or a 5xx status, and the API's
// own 408 timeout is coded but equally ambiguous because the create is not
// retried and has no ClientToken. All of these need the recovery hint. Coded
// validation or conflict errors did not create the template.
func liveAIStudioCreateOutcomeUnknown(err error) bool {
	if errors.Is(err, tfclient.ErrRpcRequestNotSent) || errors.Is(err, tfclient.ErrRpcRejectedResponse) {
		return false
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return true
	}
	if liveAIStudioHasErrorCode(err, "CreateLiveAIStudio.Timeout") {
		return true
	}
	status := 0
	if sdkErr.StatusCode != nil {
		status = *sdkErr.StatusCode
	}
	switch {
	case status >= 500:
		return true
	case status == 408:
		return true
	case status >= 300 && status < 500:
		return false
	}
	// A missing status, an error without a code, or an unexpected 2xx error
	// cannot prove the request was rejected.
	return true
}

// liveAIStudioLayoutListValidator validates the members of each configured
// layout element. Protocol 5 cannot express required members on an object type,
// so the list validator enforces that every configured element carries
// `position_x`, `position_y` and `height_normalized` within 0 to 1.
type liveAIStudioLayoutListValidator struct{}

func (liveAIStudioLayoutListValidator) Description(context.Context) string {
	return "must be an object with position_x, position_y and height_normalized between 0 and 1"
}

func (v liveAIStudioLayoutListValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (liveAIStudioLayoutListValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	for index, element := range req.ConfigValue.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(index),
				"Invalid layout",
				"The layout element must be a non-null object with position_x, position_y and height_normalized.",
			)
			continue
		}
		if object.IsUnknown() {
			continue
		}
		if object.IsNull() {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(index),
				"Invalid layout",
				"The layout element must be a non-null object with position_x, position_y and height_normalized.",
			)
			continue
		}
		attributes := object.Attributes()
		for _, name := range []string{"position_x", "position_y", "height_normalized"} {
			raw, ok := attributes[name]
			if !ok || raw.IsNull() {
				resp.Diagnostics.AddAttributeError(
					req.Path.AtListIndex(index).AtMapKey(name),
					"Invalid layout",
					fmt.Sprintf("`%s` is required when a layout element is set.", name),
				)
				continue
			}
			if raw.IsUnknown() {
				continue
			}
			number, ok := raw.(types.Float64)
			if !ok {
				resp.Diagnostics.AddAttributeError(
					req.Path.AtListIndex(index).AtMapKey(name),
					"Invalid layout",
					fmt.Sprintf("`%s` must be a number.", name),
				)
				continue
			}
			if number.ValueFloat64() < 0 || number.ValueFloat64() > 1 {
				resp.Diagnostics.AddAttributeError(
					req.Path.AtListIndex(index).AtMapKey(name),
					"Invalid layout",
					fmt.Sprintf("`%s` must be between 0 and 1.", name),
				)
			}
		}
	}
}

// liveAIStudioDerivedURLPlanModifier keeps the prior read-only URL when the
// attributes that determine it are unchanged. It lets an imported template
// converge without planning a diff, while leaving the URL unknown when the
// material type or resource id changes so the new URL returned during apply
// does not conflict with the plan.
type liveAIStudioDerivedURLPlanModifier struct {
	dependentAttributes []string
}

func (liveAIStudioDerivedURLPlanModifier) Description(context.Context) string {
	return "keeps the prior URL while the material configuration is unchanged"
}

func (m liveAIStudioDerivedURLPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m liveAIStudioDerivedURLPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.Type() == nil || req.State.Raw.IsNull() {
		return
	}
	if !req.PlanValue.IsUnknown() {
		return
	}
	for _, name := range m.dependentAttributes {
		var configValue, stateValue types.String
		if diags := req.Config.GetAttribute(ctx, path.Root(name), &configValue); diags.HasError() {
			return
		}
		if diags := req.State.GetAttribute(ctx, path.Root(name), &stateValue); diags.HasError() {
			return
		}
		if !liveAIStudioAttributeUnchanged(configValue, stateValue) {
			return
		}
	}
	resp.PlanValue = req.StateValue
}

// liveAIStudioAttributeUnchanged reports whether a configured value leaves the
// prior value in effect. A null configuration means the optional argument was
// removed, which keeps the current value.
func liveAIStudioAttributeUnchanged(configValue, stateValue types.String) bool {
	if configValue.IsUnknown() {
		return false
	}
	if configValue.IsNull() {
		return true
	}
	return configValue.Equal(stateValue)
}

// liveAIStudioRpcPost sends one call under the retry policy. The operation
// deadline already lives on ctx, so each call spends the remaining operation
// budget instead of creating a fresh one; the policy owns every retry decision
// inside that budget.
func liveAIStudioRpcPost(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	remaining := liveAIStudioRemaining(ctx)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
		}
		return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.DeadlineExceeded)
	}
	return helper.RetryWithPolicy(ctx, client.GetRetryTimeout(remaining), policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "live", "2016-11-01", action, nil, request)
	})
}

func liveAIStudioRemaining(ctx context.Context) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return liveAIStudioTimeout
}
