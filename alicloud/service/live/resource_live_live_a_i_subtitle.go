package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	liveAISubtitleTypeName             = "alicloud_live_live_a_i_subtitle"
	liveAISubtitleAPIVersion           = "2016-11-01"
	liveAISubtitleDefaultTimeout       = 5 * time.Minute
	liveAISubtitlePageSize             = 100
	liveAISubtitleMaxPages             = 100
	liveAISubtitleAPIProduct           = "live"
	liveAISubtitleNotFoundConfirmCount = 3
	liveAISubtitleNotFoundConfirmDelay = 2 * time.Second
	liveAISubtitleRecoveryWindow       = 60 * time.Second
	liveAISubtitleFloatTolerance       = 1e-6
)

var (
	_ resource.Resource                = &liveAISubtitleResource{}
	_ resource.ResourceWithImportState = &liveAISubtitleResource{}
)

// NewLiveAISubtitleResource returns the Live AI subtitle template resource.
func NewLiveAISubtitleResource() resource.Resource {
	return &liveAISubtitleResource{}
}

type liveAISubtitleResource struct {
	fwadapt.ResourceBase
}

type liveAISubtitleResourceModel struct {
	Id                    types.String   `tfsdk:"id"`
	Timeouts              timeouts.Value `tfsdk:"timeouts"`
	SubtitleId            types.String   `tfsdk:"subtitle_id"`
	SubtitleName          types.String   `tfsdk:"subtitle_name"`
	SrcLanguage           types.String   `tfsdk:"src_language"`
	DstLanguage           types.String   `tfsdk:"dst_language"`
	FontColor             types.String   `tfsdk:"font_color"`
	FontName              types.String   `tfsdk:"font_name"`
	BgColor               types.String   `tfsdk:"bg_color"`
	PositionNormalized    types.List     `tfsdk:"position_normalized"`
	ShowSourceLan         types.Bool     `tfsdk:"show_source_lan"`
	MaxLines              types.Int64    `tfsdk:"max_lines"`
	WordPerLine           types.Int64    `tfsdk:"word_per_line"`
	FontSizeNormalized    types.Float64  `tfsdk:"font_size_normalized"`
	BorderWidthNormalized types.Float64  `tfsdk:"border_width_normalized"`
	BgWidthNormalized     types.Float64  `tfsdk:"bg_width_normalized"`
	Description           types.String   `tfsdk:"description"`
	Width                 types.String   `tfsdk:"width"`
	Height                types.String   `tfsdk:"height"`
}

func (r *liveAISubtitleResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = liveAISubtitleTypeName
}

func (r *liveAISubtitleResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Live AI subtitle template resource. A template describes the language, layout and style of the real-time AI subtitles of a live stream; the template only takes effect in a stream after it is attached to a subtitle rule.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the subtitle template. It equals `subtitle_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"subtitle_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the subtitle template, returned by the create operation. It is the identity used to read, update and delete the template, and it is the import ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"subtitle_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the subtitle template. It supports only digits, upper- and lower-case letters and hyphens, and it must not start with a hyphen.",
			},
			"src_language": schema.StringAttribute{
				Required:    true,
				Description: "The source language of the subtitle. Valid values: `en-US`, `zh-CN` and `ru-RU`.",
				Validators: []validator.String{
					stringvalidator.OneOf("en-US", "zh-CN", "ru-RU"),
				},
			},
			"dst_language": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The target language that the source subtitle is translated into. Valid values: `en-US`, `zh-CN`, `es-ES` and `ru-RU`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("en-US", "zh-CN", "es-ES", "ru-RU"),
				},
			},
			"font_color": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The font color as an RGBA value, for example `0xFFFFFF`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"font_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The font of the subtitle. Valid values: `KaiTi`, `AlibabaPuHuiTi-Regular`, `AlibabaPuHuiTi-Bold`, `AlibabaPuHuiTi-Light`, `NotoSansHans-Regular`, `NotoSansHans-Bold` and `NotoSansHans-Light`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(
						"KaiTi",
						"AlibabaPuHuiTi-Regular",
						"AlibabaPuHuiTi-Bold",
						"AlibabaPuHuiTi-Light",
						"NotoSansHans-Regular",
						"NotoSansHans-Bold",
						"NotoSansHans-Light",
					),
				},
			},
			"bg_color": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The subtitle background color as an RGBA value, for example `0xFF0000`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"position_normalized": schema.ListAttribute{
				ElementType: types.Float64Type,
				Required:    true,
				Description: "The position of the subtitle as a normalized `[x, y]` pair whose origin is the bottom-left corner of the screen. Each value is multiplied by the frame height to obtain the pixel position; for example `[0.1, 0.5]` on a 720P frame places the subtitle at `(72, 360)`.",
			},
			"show_source_lan": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to display the source language together with the translated subtitle. The service defaults it to `false` when omitted; an existing value is kept when the argument is not configured.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"max_lines": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The maximum number of subtitle lines to display.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"word_per_line": schema.Int64Attribute{
				Required:    true,
				Description: "The number of characters displayed per line. Valid values: `1` to `500`.",
				Validators: []validator.Int64{
					int64validator.Between(1, 500),
				},
			},
			"font_size_normalized": schema.Float64Attribute{
				Required:    true,
				Description: "The normalized font size. Valid values: `0` to `1`.",
				Validators: []validator.Float64{
					float64validator.Between(0, 1),
				},
			},
			"border_width_normalized": schema.Float64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The normalized font weight (stroke width). Valid values: `0` to `1`.",
				PlanModifiers: []planmodifier.Float64{
					float64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Float64{
					float64validator.Between(0, 1),
				},
			},
			"bg_width_normalized": schema.Float64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The normalized subtitle background width. Valid values: `0` to `1`.",
				PlanModifiers: []planmodifier.Float64{
					float64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Float64{
					float64validator.Between(0, 1),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the subtitle template. It can contain Chinese and English characters, digits and symbols and is limited to 128 characters. It must not be an empty string; the service does not clear the description with an empty value.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 128),
				},
			},
			"width": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The width of the preview frame in pixels. `width` and `height` must be used together as one of the supported frame size pairs: `640`/`360`, `360`/`640`, `854`/`480`, `480`/`854`, `1280`/`720`, `720`/`1280`, `1920`/`1080` or `1080`/`1920`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"height": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The height of the preview frame in pixels. `width` and `height` must be used together as one of the supported frame size pairs: `640`/`360`, `360`/`640`, `854`/`480`, `480`/`854`, `1280`/`720`, `720`/`1280`, `1920`/`1080` or `1080`/`1920`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *liveAISubtitleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan liveAISubtitleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, liveAISubtitleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	request, diags := liveAISubtitleCreateRequest(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := liveAISubtitleRpcWriteOnce(opCtx, r.Meta(), "AddLiveAISubtitle", request)
	if err != nil && !liveAISubtitleCreateOutcomeUnknown(err) {
		// A definite rejection or a request that was never sent creates nothing,
		// so recovery must not adopt an unrelated template with the same name.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling AddLiveAISubtitle", liveAISubtitleTypeName),
			err.Error(),
		)
		return
	}
	id := ""
	if err == nil {
		id, _ = liveAISubtitleString(response["SubtitleId"])
	}
	if id == "" {
		// The create is not idempotent: a response without SubtitleId or an
		// unknown outcome may have created the template. Look it up by name and
		// adopt only a unique template that matches every configured attribute of
		// the create request, so a pre-existing template with the same name that
		// differs in any configured attribute is not adopted. While the create
		// budget is available the recovery shares its deadline; a create deadline
		// that already expired still runs the bounded finalization lookup on the
		// parent context so a template the service created is not orphaned.
		recoveryCtx, cancelRecovery := liveAISubtitleRecoveryContext(ctx, opCtx)
		defer cancelRecovery()
		candidates, lookupErr := liveAISubtitleMatchingTemplates(recoveryCtx, r.Meta(), request)
		if lookupErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: resolving the created subtitle template", liveAISubtitleTypeName),
				fmt.Sprintf("%s; looking up templates named %q failed: %v. Inspect DescribeLiveAISubtitle for a template matching this configuration and import or remove it before applying again.", liveAISubtitleCreateOutcomeDetail(err, response), plan.SubtitleName.ValueString(), lookupErr),
			)
			return
		}
		if len(candidates) != 1 {
			if len(candidates) > 1 {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: resolving the created subtitle template", liveAISubtitleTypeName),
					fmt.Sprintf("%s; found %d templates named %q with attributes matching this configuration, so none was adopted. Inspect DescribeLiveAISubtitle and import the created template or remove the duplicates before applying again.", liveAISubtitleCreateOutcomeDetail(err, response), len(candidates), plan.SubtitleName.ValueString()),
				)
			} else {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: resolving the created subtitle template", liveAISubtitleTypeName),
					fmt.Sprintf("%s; no template named %q matches this configuration. Inspect DescribeLiveAISubtitle for the created template and import or remove it before applying again.", liveAISubtitleCreateOutcomeDetail(err, response), plan.SubtitleName.ValueString()),
				)
			}
			return
		}
		id, _ = liveAISubtitleString(candidates[0]["SubtitleId"])
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: adopted subtitle template %s", liveAISubtitleTypeName, id),
			fmt.Sprintf("%s; a unique template named %q with attributes matching the create request was found and adopted into the state by its SubtitleId. Run terraform refresh or apply again to reconcile any remaining difference.", liveAISubtitleCreateOutcomeDetail(err, response), plan.SubtitleName.ValueString()),
		)
	}

	// The Add response only carries the identity, so the created template is read
	// back to fill the arguments the service defaulted. A failed read keeps the ID
	// in state so the template stays managed instead of becoming an orphan.
	state := plan
	state.Id = types.StringValue(id)
	state.SubtitleId = types.StringValue(id)
	liveAISubtitleSettleUnknowns(&state)

	object, readErr := liveAISubtitleDescribeConfirmed(opCtx, r.Meta(), id)
	if readErr != nil {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: the template was created but could not be read back", liveAISubtitleTypeName),
			fmt.Sprintf("AddLiveAISubtitle created subtitle template %s, but reading it back failed: %v. The identity is kept in state and the next refresh reconciles the remaining attributes.", id, readErr),
		)
	} else if object != nil {
		next, readDiags := liveAISubtitleModelFromObject(ctx, object, &state)
		resp.Diagnostics.Append(readDiags...)
		// If reconciling the response fails, keep the planned values and the
		// assigned id so the created template stays managed instead of becoming
		// an orphan; the next refresh reconciles the remaining attributes.
		if !resp.Diagnostics.HasError() {
			state = next
		}
	} else {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: the template was created but is not visible yet", liveAISubtitleTypeName),
			fmt.Sprintf("AddLiveAISubtitle returned subtitle template %s, but reading it back returned no match. The identity is kept in state and the next refresh reconciles the remaining attributes.", id),
		)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *liveAISubtitleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state liveAISubtitleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := liveAISubtitleIdentity(state)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the resource has no subtitle template ID", liveAISubtitleTypeName),
			"The state does not carry a subtitle template ID, so the template cannot be read. Import it with the SubtitleId returned by AddLiveAISubtitle.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, liveAISubtitleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	object, err := liveAISubtitleDescribeConfirmed(opCtx, r.Meta(), id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeLiveAISubtitle", liveAISubtitleTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	next, diags := liveAISubtitleModelFromObject(ctx, object, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *liveAISubtitleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state liveAISubtitleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := liveAISubtitleIdentity(state)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the resource has no subtitle template ID", liveAISubtitleTypeName),
			"The state does not carry a subtitle template ID, so the template cannot be updated.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, liveAISubtitleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	request, diags := liveAISubtitleUpdateRequest(ctx, &plan, id)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := liveAISubtitleRpcWriteIdempotent(opCtx, r.Meta(), "UpdateLiveAISubtitle", request); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateLiveAISubtitle", liveAISubtitleTypeName),
			err.Error(),
		)
		return
	}

	object, err := liveAISubtitleDescribeConfirmed(opCtx, r.Meta(), id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the template back", liveAISubtitleTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the subtitle template no longer exists", liveAISubtitleTypeName),
			"The template was not found after the update. Refresh the resource to remove it from state before applying again.",
		)
		return
	}

	// Keep the applied state equal to the plan: every configured argument was
	// sent, and the Optional+Computed arguments carried their planned value. The
	// read above confirms the template still exists, and the next refresh
	// reconciles any service-side normalisation.
	next := plan
	liveAISubtitleSettleUnknowns(&next)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *liveAISubtitleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state liveAISubtitleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := liveAISubtitleIdentity(state)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: the resource has no subtitle template ID", liveAISubtitleTypeName),
			"The state does not carry a subtitle template ID, so the template cannot be deleted.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, liveAISubtitleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	request := map[string]interface{}{"SubtitleId": id}
	if _, err := liveAISubtitleRpcWriteIdempotent(opCtx, r.Meta(), "DeleteLiveAISubtitle", request); err != nil {
		// A previous attempt or an outside actor may have removed the template
		// already, so confirm the absence before reporting an error that would pin
		// the resource in state forever.
		object, readErr := liveAISubtitleDescribeConfirmed(opCtx, r.Meta(), id)
		if readErr == nil && object == nil {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteLiveAISubtitle", liveAISubtitleTypeName),
			err.Error(),
		)
	}
}

func (r *liveAISubtitleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid import ID", liveAISubtitleTypeName),
			"The import ID must be the SubtitleId returned by AddLiveAISubtitle.",
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

// liveAISubtitleIdentity resolves the template identity from the resource ID.
func liveAISubtitleIdentity(model liveAISubtitleResourceModel) string {
	if id := model.Id.ValueString(); id != "" {
		return id
	}
	return model.SubtitleId.ValueString()
}

// liveAISubtitleRpcRead sends one read request under the standard read retry
// policy: throttling and transient failures are retried inside the caller's
// budget, everything else fails on the first response.
func liveAISubtitleRpcRead(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return liveAISubtitleRpcWithPolicy(ctx, client, action, request, helper.DefaultReadPolicy().WithActionTimeoutRetries())
}

// liveAISubtitleRpcWriteIdempotent sends an idempotent write (update or delete by
// SubtitleId) under the standard write retry policy.
func liveAISubtitleRpcWriteIdempotent(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return liveAISubtitleRpcWithPolicy(ctx, client, action, request, helper.DefaultWritePolicy().WithActionTimeoutRetries())
}

// liveAISubtitleRpcWriteOnce sends a create under the non-idempotent write
// policy: AddLiveAISubtitle accepts no idempotency token, so server 5xx and
// transport failures fail on the first response instead of being replayed, which
// could create the template twice. Only pre-execution throttling rejections,
// which the service never acted on, are retried.
func liveAISubtitleRpcWriteOnce(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return liveAISubtitleRpcWithPolicy(ctx, client, action, request, helper.NonIdempotentWritePolicy())
}

func liveAISubtitleRpcWithPolicy(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%s was not sent: %v", action, ctxErr), errs.DefaultErrorMsg, liveAISubtitleTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	if client.RegionId != "" {
		if _, ok := request["RegionId"]; !ok {
			request["RegionId"] = client.RegionId
		}
	}
	call := func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, liveAISubtitleAPIProduct, liveAISubtitleAPIVersion, action, nil, request)
	}
	response, err := helper.RetryWithPolicy(ctx, liveAISubtitleRetryBudget(ctx, client), policy, call)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, liveAISubtitleTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

// liveAISubtitleRetryBudget converts the remaining share of the single operation
// deadline into the retry budget of one call, with the optional max_retry_timeout
// client override applied.
func liveAISubtitleRetryBudget(ctx context.Context, client *tfclient.AliyunClient) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return 0
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return 0
	}
	return client.GetRetryTimeout(remaining)
}

// liveAISubtitleDescribe reads one template by ID. DescribeLiveAISubtitle is a
// list operation, so every page is scanned until the template is found or the
// listing is proven complete. A nil object with no error means the complete
// listing carries no such template; an incomplete scan is an error so callers
// never drop live state or report a missing template.
func liveAISubtitleDescribe(ctx context.Context, client *tfclient.AliyunClient, id string) (map[string]interface{}, error) {
	items, err := liveAISubtitleList(ctx, client, map[string]interface{}{"SubtitleId": id})
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if subtitleId, _ := liveAISubtitleString(item["SubtitleId"]); subtitleId == id {
			return item, nil
		}
	}
	return nil, nil
}

// liveAISubtitleList pages through DescribeLiveAISubtitle until the listing is
// complete. An empty or short page ends the listing unless a reported total
// count says more entries exist, and reaching the page guard or reading a
// malformed payload is an error so a truncated scan can never be mistaken for
// an absent template.
func liveAISubtitleList(ctx context.Context, client *tfclient.AliyunClient, filters map[string]interface{}) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	seen := 0
	totalCount := 0
	hasTotalCount := false
	for page := 1; page <= liveAISubtitleMaxPages; page++ {
		request := map[string]interface{}{
			"PageNumber": strconv.Itoa(page),
			"PageSize":   strconv.Itoa(liveAISubtitlePageSize),
		}
		for key, value := range filters {
			request[key] = value
		}
		response, err := liveAISubtitleRpcRead(ctx, client, "DescribeLiveAISubtitle", request)
		if err != nil {
			return nil, err
		}
		pageItems, err := liveAISubtitleConfigList(response)
		if err != nil {
			return nil, err
		}
		total, present, totalErr := liveAISubtitleTotalCount(response)
		if totalErr != nil {
			return nil, totalErr
		}
		if present {
			if hasTotalCount && total != totalCount {
				return nil, fmt.Errorf("DescribeLiveAISubtitle changed its total count from %d to %d at page %d; retry the read", totalCount, total, page)
			}
			totalCount = total
			hasTotalCount = true
			if totalCount == 0 && len(pageItems) > 0 {
				return nil, fmt.Errorf("DescribeLiveAISubtitle reported total count 0 but page %d returned %d entries; retry the read", page, len(pageItems))
			}
		}
		items = append(items, pageItems...)
		seen += len(pageItems)
		if hasTotalCount {
			if seen > totalCount {
				return nil, fmt.Errorf("DescribeLiveAISubtitle observed %d entries exceeding the total count %d on page %d; retry the read", seen, totalCount, page)
			}
			if seen == totalCount {
				return items, nil
			}
		}
		if len(pageItems) == 0 {
			if hasTotalCount && seen < totalCount {
				return nil, fmt.Errorf("DescribeLiveAISubtitle returned an empty page %d after %d of %d entries; the template list may be incomplete", page, seen, totalCount)
			}
			return items, nil
		}
		if len(pageItems) < liveAISubtitlePageSize {
			if hasTotalCount && seen < totalCount {
				return nil, fmt.Errorf("DescribeLiveAISubtitle returned a short page %d (%d entries) before the total count %d; the template list may be incomplete", page, len(pageItems), totalCount)
			}
			return items, nil
		}
	}
	return nil, fmt.Errorf("DescribeLiveAISubtitle did not complete within %d pages (%d entries scanned); the template list may be incomplete", liveAISubtitleMaxPages, seen)
}

func liveAISubtitleTotalCount(response map[string]interface{}) (int, bool, error) {
	for _, key := range []string{"TotalCount", "Total"} {
		raw, ok := response[key]
		if !ok || raw == nil {
			continue
		}
		value, ok := liveAISubtitleInt64(raw)
		if !ok || value < 0 {
			return 0, false, fmt.Errorf("DescribeLiveAISubtitle returned an invalid %s: %v", key, raw)
		}
		return int(value), true, nil
	}
	return 0, false, nil
}

// liveAISubtitleCreateOutcomeUnknown reports whether a failed AddLiveAISubtitle
// may still have created the template: a bare or wrapped timeout/cancellation
// after the request was handed to the transport, a server 5xx, an unreadable
// response or a transport failure after the connection was established. A
// definite rejection, a request that was never sent and a dial failure
// (connection refused, DNS resolution, connect timeout) prove that nothing was
// created and return false so the caller does not recover an unrelated
// same-name template.
func liveAISubtitleCreateOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	cause := liveAISubtitleUnwrapError(err)
	if errors.Is(cause, tfclient.ErrRpcRequestNotSent) || errors.Is(cause, tfclient.ErrRpcRejectedResponse) {
		return false
	}
	if liveAISubtitleRequestNotDelivered(cause) {
		return false
	}
	if errors.Is(cause, tfclient.ErrUnreadableResponse) {
		return true
	}
	if errors.Is(cause, context.DeadlineExceeded) || errors.Is(cause, context.Canceled) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(cause, &sdkErr) {
		if liveAISubtitleTimeoutErrorCode(tea.StringValue(sdkErr.Code)) {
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
		case status >= 200 && status < 300:
			return true
		case status >= 300 && status < 500:
			return false
		}
		return true
	}
	switch helper.ClassifyRetryError(cause, helper.NonIdempotentWritePolicy().ExtraRetryable) {
	case helper.RetryClassServer5xx, helper.RetryClassTransientInfra:
		return true
	default:
		return false
	}
}

func liveAISubtitleTimeoutErrorCode(code string) bool {
	return code == "Action.Timeout" || code == "AddLiveAISubtitle.Timeout" || strings.HasSuffix(code, ".Timeout")
}

func liveAISubtitleUnwrapError(err error) error {
	for {
		complexErr, ok := err.(*errs.ComplexError)
		if !ok || complexErr.Cause == nil {
			return err
		}
		err = complexErr.Cause
	}
}

// liveAISubtitleRequestNotDelivered reports whether a transport failure proves
// that the request never left the client: a dial-phase failure (connection
// refused, DNS resolution, connect timeout) aborts before any request bytes are
// written.
func liveAISubtitleRequestNotDelivered(err error) bool {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return true
	}
	return false
}

// liveAISubtitleDescribeConfirmed reads one template and confirms an absent
// answer a few consecutive times before treating the template as gone, so a
// visibility delay never drops a template that still exists from state. The
// shared state waiter polls within the remaining operation budget.
func liveAISubtitleDescribeConfirmed(ctx context.Context, client *tfclient.AliyunClient, id string) (map[string]interface{}, error) {
	timeout := liveAISubtitleRemaining(ctx)
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("no time left to read subtitle template %s", id)
	}
	absentChecks := 0
	var found map[string]interface{}
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{"present", "absent"},
		timeout,
		0,
		func() (interface{}, string, error) {
			object, err := liveAISubtitleDescribe(ctx, client, id)
			if err != nil {
				return nil, "", err
			}
			if object != nil {
				found = object
				return object, "present", nil
			}
			absentChecks++
			if absentChecks >= liveAISubtitleNotFoundConfirmCount {
				return map[string]interface{}{}, "absent", nil
			}
			return map[string]interface{}{}, "pending", nil
		},
	)
	stateConf.PollInterval = liveAISubtitleNotFoundConfirmDelay
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return nil, err
	}
	if found == nil {
		return nil, nil
	}
	return found, nil
}

func liveAISubtitleRemaining(ctx context.Context) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return liveAISubtitleDefaultTimeout
}

// liveAISubtitleRecoveryContext bounds the lookup after an ambiguous create.
// While the create operation budget is still available the lookup shares its
// deadline; once that deadline already expired and the parent context is still
// alive, a bounded finalization window keeps a template the service created
// from becoming an orphan.
func liveAISubtitleRecoveryContext(parent, opCtx context.Context) (context.Context, context.CancelFunc) {
	if opCtx.Err() == nil {
		if deadline, ok := opCtx.Deadline(); ok {
			if time.Until(deadline) > 0 {
				return opCtx, func() {}
			}
		} else {
			return context.WithTimeout(opCtx, liveAISubtitleRecoveryWindow)
		}
	}
	return context.WithTimeout(parent, liveAISubtitleRecoveryWindow)
}

// liveAISubtitleMatchingTemplates confirms the templates that carry the create
// request's name and echo every configured attribute of that request. An empty
// answer is confirmed a few times through the shared state waiter so a delayed
// visibility never drops the created template, and only a unique match may be
// adopted after a create whose identity was not echoed.
func liveAISubtitleMatchingTemplates(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}) ([]map[string]interface{}, error) {
	name, _ := request["SubtitleName"].(string)
	if name == "" {
		return nil, fmt.Errorf("the create request carries no SubtitleName")
	}
	timeout := liveAISubtitleRemaining(ctx)
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("no time left to look up subtitle templates named %q", name)
	}
	absentChecks := 0
	var matches []map[string]interface{}
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{"matched", "ambiguous", "notfound"},
		timeout,
		0,
		func() (interface{}, string, error) {
			candidates, err := liveAISubtitleMatchingTemplatesOnce(ctx, client, request)
			if err != nil {
				return nil, "", err
			}
			if len(candidates) > 0 {
				matches = candidates
				if len(candidates) == 1 {
					return candidates[0], "matched", nil
				}
				return map[string]interface{}{"count": len(candidates)}, "ambiguous", nil
			}
			absentChecks++
			if absentChecks >= liveAISubtitleNotFoundConfirmCount {
				return map[string]interface{}{}, "notfound", nil
			}
			return map[string]interface{}{}, "pending", nil
		},
	)
	stateConf.PollInterval = liveAISubtitleNotFoundConfirmDelay
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return nil, err
	}
	return matches, nil
}

func liveAISubtitleMatchingTemplatesOnce(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}) ([]map[string]interface{}, error) {
	name, _ := request["SubtitleName"].(string)
	items, err := liveAISubtitleList(ctx, client, map[string]interface{}{"SubtitleName": name})
	if err != nil {
		return nil, err
	}
	matches := make([]map[string]interface{}, 0, 1)
	seenIds := make(map[string]struct{})
	for _, item := range items {
		itemName, _ := liveAISubtitleString(item["SubtitleName"])
		if itemName != name {
			continue
		}
		itemId, _ := liveAISubtitleString(item["SubtitleId"])
		if itemId == "" {
			continue
		}
		if _, duplicate := seenIds[itemId]; duplicate {
			continue
		}
		if !liveAISubtitleCandidateMatchesRequest(item, request) {
			continue
		}
		seenIds[itemId] = struct{}{}
		matches = append(matches, item)
	}
	return matches, nil
}

func liveAISubtitleCandidateMatchesRequest(object map[string]interface{}, request map[string]interface{}) bool {
	if name, ok := request["SubtitleName"].(string); ok {
		candidate, ok := liveAISubtitleString(object["SubtitleName"])
		if !ok || candidate != name {
			return false
		}
	}
	for _, key := range []string{"SrcLanguage", "DstLanguage", "FontColor", "FontName", "BgColor", "Description", "Width", "Height"} {
		expected, ok := request[key].(string)
		if !ok {
			continue
		}
		actual, ok := liveAISubtitleString(object[key])
		if !ok || actual != expected {
			return false
		}
	}
	if expected, ok := request["ShowSourceLan"].(bool); ok {
		actual, ok := liveAISubtitleBool(object["ShowSourceLan"])
		if !ok || actual != expected {
			return false
		}
	}
	if expected, ok := request["MaxLines"].(int64); ok {
		actual, ok := liveAISubtitleInt64(object["MaxLines"])
		if !ok || actual != expected {
			return false
		}
	}
	if expected, ok := request["WordPerLine"].(int64); ok {
		actual, ok := liveAISubtitleInt64(object["WordPerline"])
		if !ok {
			actual, ok = liveAISubtitleInt64(object["WordPerLine"])
		}
		if !ok || actual != expected {
			return false
		}
	}
	for _, key := range []string{"FontSizeNormalized", "BorderWidthNormalized", "BgWidthNormalized"} {
		expected, ok := request[key].(float64)
		if !ok {
			continue
		}
		actual, ok := liveAISubtitleFloat64(object[key])
		if !ok || math.Abs(actual-expected) > liveAISubtitleFloatTolerance {
			return false
		}
	}
	if raw, ok := request["PositionNormalized"].(string); ok {
		var expected []float64
		if err := json.Unmarshal([]byte(raw), &expected); err != nil {
			return false
		}
		if !liveAISubtitleSamePositions(expected, liveAISubtitlePositions(object["PositionNormalized"])) {
			return false
		}
	}
	return true
}

func liveAISubtitleSamePositions(expected, actual []float64) bool {
	if len(expected) != len(actual) {
		return false
	}
	for index := range expected {
		if math.Abs(expected[index]-actual[index]) > liveAISubtitleFloatTolerance {
			return false
		}
	}
	return true
}

func liveAISubtitleCreateOutcomeDetail(err error, response map[string]interface{}) string {
	if err != nil {
		return fmt.Sprintf("AddLiveAISubtitle failed with an outcome that cannot prove the template was not created (%v)", err)
	}
	return fmt.Sprintf("AddLiveAISubtitle returned no usable SubtitleId (response: %v)", response)
}

func liveAISubtitleConfigList(response map[string]interface{}) ([]map[string]interface{}, error) {
	rawConfigs, ok := response["SubtitleConfigs"]
	if !ok || rawConfigs == nil {
		return nil, nil
	}
	configs, ok := rawConfigs.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeLiveAISubtitle returned SubtitleConfigs of type %T instead of an object", rawConfigs)
	}
	rawItems, ok := configs["SubtitleConfig"]
	if !ok || rawItems == nil {
		return nil, nil
	}
	values, ok := rawItems.([]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeLiveAISubtitle returned SubtitleConfigs.SubtitleConfig of type %T instead of a list", rawItems)
	}
	items := make([]map[string]interface{}, 0, len(values))
	for index, value := range values {
		item, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("DescribeLiveAISubtitle returned SubtitleConfigs.SubtitleConfig[%d] of type %T instead of an object", index, value)
		}
		items = append(items, item)
	}
	return items, nil
}

func liveAISubtitleCreateRequest(ctx context.Context, plan *liveAISubtitleResourceModel) (map[string]interface{}, diag.Diagnostics) {
	return liveAISubtitleMutableRequest(ctx, plan)
}

func liveAISubtitleUpdateRequest(ctx context.Context, plan *liveAISubtitleResourceModel, id string) (map[string]interface{}, diag.Diagnostics) {
	request, diags := liveAISubtitleMutableRequest(ctx, plan)
	request["SubtitleId"] = id
	return request, diags
}

// liveAISubtitleMutableRequest carries every configured or planned known value.
// On create an omitted Optional+Computed argument stays out of the request so
// the service keeps its own default instead of a zero value the user never
// chose; on update the planned value carried from state is sent to keep the
// current remote value.
func liveAISubtitleMutableRequest(ctx context.Context, plan *liveAISubtitleResourceModel) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	request := make(map[string]interface{})

	setString := func(key string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() {
			request[key] = value.ValueString()
		}
	}
	setInt64 := func(key string, value types.Int64) {
		if !value.IsNull() && !value.IsUnknown() {
			request[key] = value.ValueInt64()
		}
	}
	setBool := func(key string, value types.Bool) {
		if !value.IsNull() && !value.IsUnknown() {
			request[key] = value.ValueBool()
		}
	}
	setFloat64 := func(key string, value types.Float64) {
		if !value.IsNull() && !value.IsUnknown() {
			request[key] = value.ValueFloat64()
		}
	}

	setString("SubtitleName", plan.SubtitleName)
	setString("SrcLanguage", plan.SrcLanguage)
	setString("DstLanguage", plan.DstLanguage)
	setString("FontColor", plan.FontColor)
	setString("FontName", plan.FontName)
	setString("BgColor", plan.BgColor)
	setBool("ShowSourceLan", plan.ShowSourceLan)
	setInt64("MaxLines", plan.MaxLines)
	setInt64("WordPerLine", plan.WordPerLine)
	setFloat64("FontSizeNormalized", plan.FontSizeNormalized)
	setFloat64("BorderWidthNormalized", plan.BorderWidthNormalized)
	setFloat64("BgWidthNormalized", plan.BgWidthNormalized)
	setString("Description", plan.Description)
	setString("Width", plan.Width)
	setString("Height", plan.Height)

	if !plan.PositionNormalized.IsNull() && !plan.PositionNormalized.IsUnknown() {
		elements := plan.PositionNormalized.Elements()
		positions := make([]float64, 0, len(elements))
		for index, element := range elements {
			value, ok := element.(types.Float64)
			if !ok || value.IsNull() || value.IsUnknown() {
				diags.AddError(
					fmt.Sprintf("Encoding %s: position_normalized", liveAISubtitleTypeName),
					fmt.Sprintf("The position_normalized element at index %d is not a known number, so the subtitle position cannot be encoded.", index),
				)
				continue
			}
			positions = append(positions, value.ValueFloat64())
		}
		encoded, err := json.Marshal(positions)
		if err != nil {
			diags.AddError(
				fmt.Sprintf("Encoding %s: position_normalized", liveAISubtitleTypeName),
				fmt.Sprintf("The normalized subtitle position could not be encoded: %v", err),
			)
		} else {
			// PositionNormalized is a JSON-encoded array on the wire.
			request["PositionNormalized"] = string(encoded)
		}
	}

	return request, diags
}

// liveAISubtitleModelFromObject maps a Describe object onto the model, keeping
// the prior value of any argument the service does not return. The service
// answers an unset Optional+Computed argument as an empty string or zero, so a
// null prior keeps null instead of turning an unset argument into an empty
// value; once a value is tracked (configured by the user), a legitimate zero or
// empty value is kept.
func liveAISubtitleModelFromObject(ctx context.Context, object map[string]interface{}, prior *liveAISubtitleResourceModel) (liveAISubtitleResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	model := *prior

	setString := func(target *types.String, key string) {
		if value, ok := liveAISubtitleString(object[key]); ok {
			*target = types.StringValue(value)
		}
	}
	setOptionalString := func(target *types.String, key string) {
		value, ok := liveAISubtitleString(object[key])
		if !ok {
			return
		}
		if value == "" && target.IsNull() {
			return
		}
		*target = types.StringValue(value)
	}
	setInt64 := func(target *types.Int64, key string) {
		if value, ok := liveAISubtitleInt64(object[key]); ok {
			*target = types.Int64Value(value)
		}
	}
	setOptionalInt64 := func(target *types.Int64, key string) {
		value, ok := liveAISubtitleInt64(object[key])
		if !ok {
			return
		}
		if value == 0 && target.IsNull() {
			return
		}
		*target = types.Int64Value(value)
	}
	setFloat64 := func(target *types.Float64, key string) {
		if value, ok := liveAISubtitleFloat64(object[key]); ok {
			*target = types.Float64Value(value)
		}
	}
	setOptionalFloat64 := func(target *types.Float64, key string) {
		value, ok := liveAISubtitleFloat64(object[key])
		if !ok {
			return
		}
		if value == 0 && target.IsNull() {
			return
		}
		*target = types.Float64Value(value)
	}
	// setBool mirrors show_source_lan's static default: when the service omits
	// the member and nothing is tracked yet (import), the value is false.
	setBool := func(target *types.Bool, key string) {
		if value, ok := liveAISubtitleBool(object[key]); ok {
			*target = types.BoolValue(value)
		} else if target.IsNull() {
			*target = types.BoolValue(false)
		}
	}

	setString(&model.SubtitleId, "SubtitleId")
	if subtitleId := model.SubtitleId.ValueString(); subtitleId != "" {
		model.Id = types.StringValue(subtitleId)
	}
	setString(&model.SubtitleName, "SubtitleName")
	setString(&model.SrcLanguage, "SrcLanguage")
	setOptionalString(&model.DstLanguage, "DstLanguage")
	setOptionalString(&model.FontColor, "FontColor")
	setOptionalString(&model.FontName, "FontName")
	setOptionalString(&model.BgColor, "BgColor")
	setBool(&model.ShowSourceLan, "ShowSourceLan")
	setOptionalInt64(&model.MaxLines, "MaxLines")
	// The request names this member WordPerLine while the response documents
	// WordPerline; accept either spelling so a response using the request name
	// still refreshes the value.
	if value, ok := liveAISubtitleInt64(object["WordPerline"]); ok {
		model.WordPerLine = types.Int64Value(value)
	} else {
		setInt64(&model.WordPerLine, "WordPerLine")
	}
	setFloat64(&model.FontSizeNormalized, "FontSizeNormalized")
	setOptionalFloat64(&model.BorderWidthNormalized, "BorderWidthNormalized")
	setOptionalFloat64(&model.BgWidthNormalized, "BgWidthNormalized")
	setOptionalString(&model.Description, "Description")
	setOptionalString(&model.Width, "Width")
	setOptionalString(&model.Height, "Height")

	if positions := liveAISubtitlePositions(object["PositionNormalized"]); positions != nil {
		list, listDiags := types.ListValueFrom(ctx, types.Float64Type, positions)
		diags.Append(listDiags...)
		model.PositionNormalized = list
	}

	return model, diags
}

// liveAISubtitleSettleUnknowns replaces the values that a create did not resolve
// with null, so an unknown value is never persisted into state.
func liveAISubtitleSettleUnknowns(model *liveAISubtitleResourceModel) {
	settleString := func(target *types.String) {
		if target.IsUnknown() {
			*target = types.StringNull()
		}
	}
	settleInt64 := func(target *types.Int64) {
		if target.IsUnknown() {
			*target = types.Int64Null()
		}
	}
	settleFloat64 := func(target *types.Float64) {
		if target.IsUnknown() {
			*target = types.Float64Null()
		}
	}
	settleBool := func(target *types.Bool) {
		if target.IsUnknown() {
			*target = types.BoolNull()
		}
	}
	settleString(&model.DstLanguage)
	settleString(&model.FontColor)
	settleString(&model.FontName)
	settleString(&model.BgColor)
	settleString(&model.Description)
	settleString(&model.Width)
	settleString(&model.Height)
	settleInt64(&model.MaxLines)
	settleFloat64(&model.BorderWidthNormalized)
	settleFloat64(&model.BgWidthNormalized)
	settleBool(&model.ShowSourceLan)
}

func liveAISubtitlePositions(value interface{}) []float64 {
	object, ok := value.(map[string]interface{})
	if !ok || object == nil {
		return nil
	}
	raw, ok := object["Position"].([]interface{})
	if !ok {
		return nil
	}
	positions := make([]float64, 0, len(raw))
	for _, item := range raw {
		if position, ok := liveAISubtitleFloat64(item); ok {
			positions = append(positions, position)
		}
	}
	return positions
}

func liveAISubtitleBool(value interface{}) (bool, bool) {
	switch typed := value.(type) {
	case bool:
		return typed, true
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "true", "1":
			return true, true
		case "false", "0":
			return false, true
		default:
			return false, false
		}
	case json.Number:
		number, err := typed.Int64()
		if err != nil {
			return false, false
		}
		return number != 0, true
	case float64:
		return typed != 0, true
	case float32:
		return typed != 0, true
	case int64:
		return typed != 0, true
	case int:
		return typed != 0, true
	default:
		return false, false
	}
}

func liveAISubtitleString(value interface{}) (string, bool) {
	switch typed := value.(type) {
	case string:
		return typed, true
	case json.Number:
		return typed.String(), true
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64), true
	case int64:
		return strconv.FormatInt(typed, 10), true
	case int:
		return strconv.Itoa(typed), true
	default:
		return "", false
	}
}

func liveAISubtitleInt64(value interface{}) (int64, bool) {
	switch typed := value.(type) {
	case json.Number:
		number, err := typed.Int64()
		if err != nil {
			return 0, false
		}
		return number, true
	case float64:
		return int64(typed), true
	case int64:
		return typed, true
	case int:
		return int64(typed), true
	case string:
		number, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0, false
		}
		return number, true
	default:
		return 0, false
	}
}

func liveAISubtitleFloat64(value interface{}) (float64, bool) {
	switch typed := value.(type) {
	case json.Number:
		number, err := typed.Float64()
		if err != nil {
			return 0, false
		}
		return number, true
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case int:
		return float64(typed), true
	case string:
		number, err := strconv.ParseFloat(typed, 64)
		if err != nil {
			return 0, false
		}
		return number, true
	default:
		return 0, false
	}
}
