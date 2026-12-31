package paiworkspace

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"sync"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	imageTypeName          = "alicloud_pai_workspace_image"
	imageAPIVersion        = "2021-02-04"
	imageApiProductCode    = "AIWorkSpace"
	imageDefaultTimeout    = 5 * time.Minute
	imageNotFoundErrorCode = "201200002"
	imageNamePattern       = `^[a-z][a-z0-9-]{0,49}$`
)

var (
	_ resource.Resource                = &imageResource{}
	_ resource.ResourceWithImportState = &imageResource{}

	imageNameRegexp = regexp.MustCompile(imageNamePattern)
)

// imageVisibilityWindow and imageVisibilityInterval bound the post-write
// read-back wait while a freshly written image is still absent from GetImage.
// The wait shares the operation deadline and stops after the window so a
// persistent NotFound is reported instead of consuming the whole budget.
var (
	imageVisibilityWindow   = 30 * time.Second
	imageVisibilityInterval = 2 * time.Second
)

func NewImageResource() resource.Resource {
	return &imageResource{}
}

type imageResource struct {
	fwadapt.ResourceBase
}

type imageResourceModel struct {
	Id            types.String   `tfsdk:"id"`
	WorkspaceId   types.String   `tfsdk:"workspace_id"`
	ImageName     types.String   `tfsdk:"image_name"`
	ImageUri      types.String   `tfsdk:"image_uri"`
	Accessibility types.String   `tfsdk:"accessibility"`
	Labels        types.Set      `tfsdk:"labels"`
	SourceType    types.String   `tfsdk:"source_type"`
	SourceId      types.String   `tfsdk:"source_id"`
	UserId        types.String   `tfsdk:"user_id"`
	RegionId      types.String   `tfsdk:"region_id"`
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
}

// imageAccessibilityRequiresReplace replaces an image when the desired
// accessibility is PRIVATE and the current one is PUBLIC, because the API has
// PublishImage (PRIVATE -> PUBLIC) but no downgrade operation.
type imageAccessibilityRequiresReplace struct{}

func (m imageAccessibilityRequiresReplace) Description(context.Context) string {
	return "changing accessibility from PUBLIC to PRIVATE replaces the image because the API cannot downgrade it in place"
}

func (m imageAccessibilityRequiresReplace) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m imageAccessibilityRequiresReplace) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// Create and destroy have no prior value to compare; an unchanged or
	// unknown prior value leaves nothing to decide.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.PlanValue.Equal(req.StateValue) {
		return
	}
	if req.PlanValue.IsNull() || req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	// A plan value that is not yet known still decides the action: a PUBLIC
	// image may resolve to PRIVATE, which the API cannot downgrade in place, so
	// plan the replacement now. An unknown pass-through would save an in-place
	// update that apply widens into a replacement, which Terraform rejects as
	// an inconsistent final plan. A PRIVATE image only needs the in-place
	// publish for an unknown value, so it keeps the update.
	if req.PlanValue.IsUnknown() {
		if req.StateValue.ValueString() == "PUBLIC" {
			resp.RequiresReplace = true
		}
		return
	}
	if req.PlanValue.ValueString() == "PRIVATE" && req.StateValue.ValueString() == "PUBLIC" {
		resp.RequiresReplace = true
	}
}

type imageLabelModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// imageAllowedLabelKeys are the label keys AddImage accepts, from the
// AIWorkSpace 2021-02-04 AddImage contract.
var imageAllowedLabelKeys = []string{
	"system.chipType",
	"system.dsw.cudaVersion",
	"system.dsw.fromImageId",
	"system.dsw.fromInstanceId",
	"system.dsw.id",
	"system.dsw.os",
	"system.dsw.osVersion",
	"system.dsw.resourceType",
	"system.dsw.rootImageId",
	"system.dsw.stage",
	"system.dsw.tag",
	"system.dsw.type",
	"system.framework",
	"system.origin",
	"system.pythonVersion",
	"system.source",
	"system.supported.dlc",
	"system.supported.dsw",
}

func imageLabelKeyAllowed(key string) bool {
	for _, allowed := range imageAllowedLabelKeys {
		if key == allowed {
			return true
		}
	}
	return false
}

type imageLabelValidator struct{}

func (v imageLabelValidator) Description(context.Context) string {
	return "Each label must configure a supported unique key and a value."
}

func (v imageLabelValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v imageLabelValidator) ValidateSet(ctx context.Context, req validator.SetRequest, resp *validator.SetResponse) {
	if summary, detail := imageLabelsStateError(req.ConfigValue); summary != "" {
		resp.Diagnostics.AddAttributeError(path.Root("labels"), summary, detail)
	}
}

func imageLabelsStateError(labels types.Set) (string, string) {
	if labels.IsNull() || labels.IsUnknown() {
		return "", ""
	}
	seen := make(map[string]bool)
	for _, element := range labels.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() {
			return "Invalid label", "Each label must configure both `key` and `value`."
		}
		if object.IsUnknown() {
			continue
		}
		key, keyOk := object.Attributes()["key"].(types.String)
		value, valueOk := object.Attributes()["value"].(types.String)
		if !keyOk || !valueOk || key.IsNull() || value.IsNull() {
			return "Invalid label", "Each label must configure both `key` and `value`."
		}
		if key.IsUnknown() || value.IsUnknown() {
			continue
		}
		if key.ValueString() == "" {
			return "Invalid label", "The label key must not be empty."
		}
		if !imageLabelKeyAllowed(key.ValueString()) {
			return "Invalid label", fmt.Sprintf("The label key %q is not supported; PAI accepts only the documented `system.*` label keys.", key.ValueString())
		}
		if seen[key.ValueString()] {
			return "Duplicate label key", fmt.Sprintf("The label key %q is configured more than once; keys must be unique so Terraform can match configured and returned labels.", key.ValueString())
		}
		seen[key.ValueString()] = true
	}
	return "", ""
}

func imageLabelObjectType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"key":   types.StringType,
		"value": types.StringType,
	}}
}

func (r *imageResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = imageTypeName
}

func (r *imageResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a PAI Workspace Image resource. It manages an image record registered in a PAI workspace; " +
			"the image content itself lives in a Container Registry repository referenced by `image_uri`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the image, which equals the `ImageId` returned by `AddImage`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"workspace_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the PAI workspace that owns the image. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"image_name": schema.StringAttribute{
				Required:    true,
				Description: "The image name. It must start with a lowercase letter, contain only lowercase letters, digits and hyphens, be 1 to 50 characters long, and be unique in the workspace. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(imageNameRegexp, "The image name must start with a lowercase letter, contain only lowercase letters, digits and hyphens, and be 1 to 50 characters long."),
				},
			},
			"image_uri": schema.StringAttribute{
				Required:    true,
				Description: "The image address including the tag, such as `registry.cn-hangzhou.aliyuncs.com/example/nlp:gpu`. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"accessibility": schema.StringAttribute{
				Required:    true,
				Description: "The visibility of the image. Valid values: `PUBLIC` (operable by all members of the workspace) and `PRIVATE` (operable only by the creator). A `PRIVATE` image is published as `PUBLIC` in place. The API cannot downgrade a `PUBLIC` image to `PRIVATE`, so changing `PUBLIC` to `PRIVATE` replaces the resource.",
				PlanModifiers: []planmodifier.String{
					imageAccessibilityRequiresReplace{},
				},
				Validators: []validator.String{
					stringvalidator.OneOf("PUBLIC", "PRIVATE"),
				},
			},
			"labels": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: imageLabelObjectType(),
				Description: "The image labels. Each element contains a unique `key` and a `value`. This argument is unordered. Omitting it keeps the labels currently reported by the API; set it to an empty set to remove every label.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Set{
					imageLabelValidator{},
				},
			},
			"source_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The image source type. Valid values: `Import` and `Build`. It is configured at creation and returned by the API; changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("Import", "Build"),
				},
			},
			"source_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the image source. When `source_type` is `Build`, it is the image build ID. When configured, it must not be empty. It is configured at creation and returned by the API; changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"user_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the image creator, returned by the API.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region ID of the image, which is the region configured on the provider.",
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
		},
	}
}

func (r *imageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan imageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, imageDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the whole create: AddImage and the read-back spend
	// from it instead of each taking a fresh retry budget.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	body := map[string]interface{}{
		"Name":          plan.ImageName.ValueString(),
		"ImageUri":      plan.ImageUri.ValueString(),
		"Accessibility": plan.Accessibility.ValueString(),
		"WorkspaceId":   plan.WorkspaceId.ValueString(),
	}
	if !plan.SourceType.IsNull() && !plan.SourceType.IsUnknown() && plan.SourceType.ValueString() != "" {
		body["SourceType"] = plan.SourceType.ValueString()
	}
	if !plan.SourceId.IsNull() && !plan.SourceId.IsUnknown() && plan.SourceId.ValueString() != "" {
		body["SourceId"] = plan.SourceId.ValueString()
	}
	labels, labelDiags := imageLabelsFromSet(ctx, plan.Labels)
	resp.Diagnostics.Append(labelDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(labels) > 0 {
		body["Labels"] = imageLabelRequest(labels)
	}

	response, err := imageRoaCall(opCtx, r.Meta(), "AddImage", helper.NonIdempotentWritePolicy(), time.Until(deadline), body, func(requestCtx context.Context) (map[string]interface{}, error) {
		return r.Meta().RoaWithContext(requestCtx, "POST", imageApiProductCode, imageAPIVersion, "/api/v1/images", nil, nil, body)
	})
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: adding the image", imageTypeName), err.Error())
		return
	}

	imageId := imageString(response["ImageId"])
	if imageId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing image ID", imageTypeName),
			"AddImage returned no ImageId, so the image cannot be tracked in state.",
		)
		return
	}
	plan.Id = types.StringValue(imageId)

	// The image ID is recorded before the follow-up read so a read failure leaves
	// the image manageable instead of leaking it.
	model, found, err := imageReadAfterWrite(opCtx, r.Meta(), &plan)
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.Id)...)
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: reading the image after create", imageTypeName), err.Error())
		return
	}
	if !found {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.Id)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: image not visible after create", imageTypeName),
			fmt.Sprintf("AddImage returned image ID %s, but GetImage does not report it yet.", imageId),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *imageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state imageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, imageDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	model, found, err := imageReadState(opCtx, r.Meta(), &state, helper.DefaultReadPolicy(), operationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", imageTypeName), err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *imageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan imageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state imageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	imageId := plan.Id.ValueString()
	if imageId == "" {
		imageId = state.Id.ValueString()
	}
	plan.Id = types.StringValue(imageId)

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, imageDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the whole update: the publish, the label sync and
	// the read-back spend from it instead of each taking a fresh retry budget.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if plan.Accessibility.ValueString() == "PUBLIC" && state.Accessibility.ValueString() != "PUBLIC" {
		if _, err := imageRoaCall(opCtx, r.Meta(), "PublishImage", helper.NonIdempotentWritePolicy(), time.Until(deadline), nil, func(requestCtx context.Context) (map[string]interface{}, error) {
			return r.Meta().RoaWithContext(requestCtx, "PUT", imageApiProductCode, imageAPIVersion, fmt.Sprintf("/api/v1/images/%s/publish", url.PathEscape(imageId)), nil, nil, nil)
		}); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: publishing the image", imageTypeName), err.Error())
			return
		}
		// Persist the successful publish before the label step so a later label
		// failure does not leave state claiming the image is still PRIVATE. The
		// full prior state is kept so the resource identity and every other
		// attribute stay intact.
		published := state
		published.Accessibility = plan.Accessibility
		resp.Diagnostics.Append(resp.State.Set(ctx, &published)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !plan.Labels.Equal(state.Labels) {
		if err := imageSyncLabels(opCtx, r.Meta(), imageId, state.Labels, plan.Labels, time.Until(deadline)); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: updating labels", imageTypeName), err.Error())
			return
		}
	}

	// The write phase is complete. Record the planned values before the read-back
	// so a failed read does not discard the applied update from state.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	model, found, err := imageReadAfterWrite(opCtx, r.Meta(), &plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: reading the image after update", imageTypeName), err.Error())
		return
	}
	if !found {
		// Update must not remove the resource from state: GetImage no longer
		// reporting the image after a completed update is an error to report,
		// and the planned values stay in state so the user can inspect or retry.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: image not visible after update", imageTypeName),
			fmt.Sprintf("The update of image ID %s completed, but GetImage does not report the image. State keeps the planned values; verify the image before retrying.", imageId),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *imageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state imageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	imageId := state.Id.ValueString()
	if imageId == "" {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, imageDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	if _, err := imageRoaCall(opCtx, r.Meta(), "RemoveImage", helper.DefaultWritePolicy(), time.Until(deadline), nil, func(requestCtx context.Context) (map[string]interface{}, error) {
		return r.Meta().RoaWithContext(requestCtx, "DELETE", imageApiProductCode, imageAPIVersion, fmt.Sprintf("/api/v1/images/%s", url.PathEscape(imageId)), nil, nil, nil)
	}); err != nil {
		if imageIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", imageTypeName), err.Error())
		return
	}
}

func (r *imageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// imageRoaCall runs one ROA request under the given retry policy with the SDK
// auto-retry disabled, so RetryWithPolicy owns every retry decision. The HTTP
// exchange is bound to the operation deadline through requestCtx.
func imageRoaCall(ctx context.Context, client *tfclient.AliyunClient, action string, policy helper.RetryPolicy, timeout time.Duration, request interface{}, call func(context.Context) (map[string]interface{}, error)) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%s was not sent: %v", action, err)
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(requestCtx, timeout, policy, func() (map[string]interface{}, error) {
		return call(requestCtx)
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, imageTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

func imageReadState(ctx context.Context, client *tfclient.AliyunClient, prior *imageResourceModel, readPolicy helper.RetryPolicy, timeout time.Duration) (imageResourceModel, bool, error) {
	imageId := prior.Id.ValueString()
	query := map[string]*string{"Verbose": helper.StringPointer("true")}
	response, err := imageRoaCall(ctx, client, "GetImage", readPolicy, timeout, query, func(requestCtx context.Context) (map[string]interface{}, error) {
		return client.RoaWithContext(requestCtx, "GET", imageApiProductCode, imageAPIVersion, fmt.Sprintf("/api/v1/images/%s", url.PathEscape(imageId)), query, nil, nil)
	})
	if err != nil {
		if imageIsNotFound(err) {
			return imageResourceModel{}, false, nil
		}
		return imageResourceModel{}, false, err
	}

	model := imageResourceModel{
		Id:          types.StringValue(imageId),
		WorkspaceId: imageOptionalString(response["WorkspaceId"], prior.WorkspaceId),
		ImageName:   imageOptionalString(response["Name"], prior.ImageName),
		ImageUri:    imageOptionalString(response["ImageUri"], prior.ImageUri),
		UserId:      imageStringValue(response["UserId"]),
		RegionId:    types.StringValue(client.RegionId),
	}
	model.Accessibility = imageOptionalString(response["Accessibility"], prior.Accessibility)
	model.SourceType = imageOptionalString(response["SourceType"], prior.SourceType)
	model.SourceId = imageOptionalString(response["SourceId"], prior.SourceId)

	labels, hasLabels, err := imageLabelsFromResponse(response["Labels"])
	if err != nil {
		return imageResourceModel{}, false, err
	}
	if !hasLabels {
		labelQuery := map[string]*string{"ImageId": helper.StringPointer(imageId)}
		labelResponse, labelErr := imageRoaCall(ctx, client, "ListImageLabels", helper.DefaultReadPolicy(), timeout, labelQuery, func(requestCtx context.Context) (map[string]interface{}, error) {
			return client.RoaWithContext(requestCtx, "GET", imageApiProductCode, imageAPIVersion, "/api/v1/image/labels", labelQuery, nil, nil)
		})
		if labelErr != nil {
			if !imageIsNotFound(labelErr) {
				return imageResourceModel{}, false, labelErr
			}
			// GetImage already proved the image exists; a missing label view is
			// auxiliary information, not a deleted image.
		} else {
			labels, _, err = imageLabelsFromResponse(labelResponse["Labels"])
			if err != nil {
				return imageResourceModel{}, false, err
			}
		}
	}

	labelSet, diags := imageLabelsToSet(ctx, labels)
	if diags.HasError() {
		return imageResourceModel{}, false, fmt.Errorf("building the labels state: %v", diags.Errors())
	}
	if len(labels) == 0 && (prior.Labels.IsNull() || prior.Labels.IsUnknown()) {
		model.Labels = types.SetNull(imageLabelObjectType())
	} else {
		model.Labels = labelSet
	}
	model.Timeouts = prior.Timeouts
	return model, true, nil
}

// imageReadAfterWrite reads a freshly written image, waiting for GetImage to
// report it within a bounded visibility window that also respects the operation
// deadline. A NotFound during the window is treated as pending propagation; a
// persistent NotFound returns found=false so the caller reports the missing
// read-back instead of spending the whole operation budget on retries.
func imageReadAfterWrite(ctx context.Context, client *tfclient.AliyunClient, prior *imageResourceModel) (imageResourceModel, bool, error) {
	deadline, hasDeadline := ctx.Deadline()
	window := imageVisibilityWindow
	if hasDeadline {
		if remaining := time.Until(deadline); remaining < window {
			window = remaining
		}
	}
	if window <= 0 {
		return imageResourceModel{}, false, nil
	}

	var (
		mu    sync.Mutex
		model imageResourceModel
		found bool
	)
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{"visible"},
		window,
		imageVisibilityInterval,
		func() (interface{}, string, error) {
			readTimeout := imageDefaultTimeout
			if hasDeadline {
				readTimeout = time.Until(deadline)
			}
			readModel, readFound, err := imageReadState(ctx, client, prior, helper.DefaultReadPolicy(), readTimeout)
			if err != nil {
				return nil, "", err
			}
			mu.Lock()
			model, found = readModel, readFound
			mu.Unlock()
			if !readFound {
				return map[string]interface{}{}, "pending", nil
			}
			return readModel, "visible", nil
		},
	)
	stateConf.PollInterval = imageVisibilityInterval
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		var timeoutErr *retry.TimeoutError
		if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &timeoutErr) {
			return imageResourceModel{}, false, nil
		}
		return imageResourceModel{}, false, err
	}
	mu.Lock()
	defer mu.Unlock()
	return model, found, nil
}

func imageSyncLabels(ctx context.Context, client *tfclient.AliyunClient, imageId string, currentSet, desiredSet types.Set, timeout time.Duration) error {
	current, diags := imageLabelsFromSet(ctx, currentSet)
	if diags.HasError() {
		return fmt.Errorf("reading the current labels: %v", diags.Errors())
	}
	desired, diags := imageLabelsFromSet(ctx, desiredSet)
	if diags.HasError() {
		return fmt.Errorf("reading the desired labels: %v", diags.Errors())
	}

	currentByKey := make(map[string]string, len(current))
	for _, label := range current {
		currentByKey[label.Key.ValueString()] = label.Value.ValueString()
	}
	desiredByKey := make(map[string]string, len(desired))
	for _, label := range desired {
		desiredByKey[label.Key.ValueString()] = label.Value.ValueString()
	}

	removed := make([]string, 0)
	for key, currentValue := range currentByKey {
		desiredValue, ok := desiredByKey[key]
		if !ok || desiredValue != currentValue {
			removed = append(removed, key)
		}
	}
	sort.Strings(removed)
	for _, key := range removed {
		if _, err := imageRoaCall(ctx, client, "RemoveImageLabels", helper.DefaultWritePolicy(), timeout, map[string]string{"LabelKey": key}, func(requestCtx context.Context) (map[string]interface{}, error) {
			return client.RoaWithContext(requestCtx, "DELETE", imageApiProductCode, imageAPIVersion, fmt.Sprintf("/api/v1/images/%s/labels/%s", url.PathEscape(imageId), url.PathEscape(key)), nil, nil, nil)
		}); err != nil && !imageIsNotFound(err) {
			return err
		}
	}

	added := make([]imageLabelModel, 0)
	for key, value := range desiredByKey {
		if currentValue, ok := currentByKey[key]; !ok || currentValue != value {
			added = append(added, imageLabelModel{Key: types.StringValue(key), Value: types.StringValue(value)})
		}
	}
	if len(added) == 0 {
		return nil
	}
	sort.Slice(added, func(i, j int) bool {
		return added[i].Key.ValueString() < added[j].Key.ValueString()
	})
	body := map[string]interface{}{"Labels": imageLabelRequest(added)}
	_, err := imageRoaCall(ctx, client, "AddImageLabels", helper.DefaultWritePolicy(), timeout, body, func(requestCtx context.Context) (map[string]interface{}, error) {
		return client.RoaWithContext(requestCtx, "POST", imageApiProductCode, imageAPIVersion, fmt.Sprintf("/api/v1/images/%s/labels", url.PathEscape(imageId)), nil, nil, body)
	})
	return err
}

func imageLabelsFromSet(ctx context.Context, set types.Set) ([]imageLabelModel, diag.Diagnostics) {
	if set.IsNull() || set.IsUnknown() {
		return nil, nil
	}
	var labels []imageLabelModel
	diags := set.ElementsAs(ctx, &labels, false)
	return labels, diags
}

func imageLabelsToSet(ctx context.Context, labels []imageLabelModel) (types.Set, diag.Diagnostics) {
	return types.SetValueFrom(ctx, imageLabelObjectType(), labels)
}

func imageLabelsFromResponse(raw interface{}) ([]imageLabelModel, bool, error) {
	if raw == nil {
		return nil, false, nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, false, fmt.Errorf("the Labels member is %T, not a list", raw)
	}
	labels := make([]imageLabelModel, 0, len(items))
	for i, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, false, fmt.Errorf("Labels[%d] is %T, not an object", i, item)
		}
		key := imageString(object["Key"])
		if key == "" {
			continue
		}
		labels = append(labels, imageLabelModel{
			Key:   types.StringValue(key),
			Value: types.StringValue(imageString(object["Value"])),
		})
	}
	sort.Slice(labels, func(i, j int) bool {
		return labels[i].Key.ValueString() < labels[j].Key.ValueString()
	})
	return labels, true, nil
}

func imageLabelRequest(labels []imageLabelModel) []map[string]string {
	request := make([]map[string]string, 0, len(labels))
	for _, label := range labels {
		request = append(request, map[string]string{
			"Key":   label.Key.ValueString(),
			"Value": label.Value.ValueString(),
		})
	}
	return request
}

func imageIsNotFound(err error) bool {
	return errs.IsExpectedErrors(err, []string{imageNotFoundErrorCode})
}

func imageString(raw interface{}) string {
	if raw == nil {
		return ""
	}
	if value, ok := raw.(string); ok {
		return value
	}
	return fmt.Sprint(raw)
}

func imageStringValue(raw interface{}) types.String {
	value := imageString(raw)
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

// imageOptionalString keeps the configured value when the API omits an
// optional+computed member, so a create-only argument does not disappear from
// state just because the response does not echo it.
func imageOptionalString(raw interface{}, prior types.String) types.String {
	value := imageString(raw)
	if value != "" {
		return types.StringValue(value)
	}
	if prior.IsNull() || prior.IsUnknown() || prior.ValueString() == "" {
		return types.StringNull()
	}
	return prior
}
