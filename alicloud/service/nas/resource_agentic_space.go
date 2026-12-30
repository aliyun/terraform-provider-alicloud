package nas

import (
	"context"
	"fmt"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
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
	agenticSpaceTypeName = "alicloud_nas_agentic_space"

	agenticSpaceDefaultCreateTimeout = 20 * time.Minute
	agenticSpaceDefaultReadTimeout   = 5 * time.Minute
	agenticSpaceDefaultUpdateTimeout = 5 * time.Minute
	agenticSpaceDefaultDeleteTimeout = 20 * time.Minute

	agenticSpacePollInterval = 5 * time.Second
)

var (
	_ resource.Resource                = &agenticSpaceResource{}
	_ resource.ResourceWithImportState = &agenticSpaceResource{}
)

func NewAgenticSpaceResource() resource.Resource {
	return &agenticSpaceResource{}
}

type agenticSpaceResource struct {
	fwadapt.ResourceBase
}

type agenticSpaceQuotaModel struct {
	FileCountLimit types.Int64 `tfsdk:"file_count_limit"`
	SizeLimit      types.Int64 `tfsdk:"size_limit"`
}

type agenticSpaceResourceModel struct {
	Id             types.String             `tfsdk:"id"`
	Timeouts       timeouts.Value           `tfsdk:"timeouts"`
	FileSystemId   types.String             `tfsdk:"file_system_id"`
	AgenticSpaceId types.String             `tfsdk:"agentic_space_id"`
	Azone          types.String             `tfsdk:"azone"`
	FileSystemPath types.String             `tfsdk:"file_system_path"`
	Description    types.String             `tfsdk:"description"`
	Quota          []agenticSpaceQuotaModel `tfsdk:"quota"`
	Status         types.String             `tfsdk:"status"`
	CreateTime     types.String             `tfsdk:"create_time"`
	UpdateTime     types.String             `tfsdk:"update_time"`
	FileCountUsage types.Int64              `tfsdk:"file_count_usage"`
	SpaceUsage     types.Int64              `tfsdk:"space_usage"`
	RegionId       types.String             `tfsdk:"region_id"`
}

// agenticSpaceQuotaRequiredValidator keeps the quota block required: framework
// blocks have no Required field and the size validators skip a null value.
type agenticSpaceQuotaRequiredValidator struct{}

func (v agenticSpaceQuotaRequiredValidator) Description(ctx context.Context) string {
	return listvalidator.IsRequired().Description(ctx)
}

func (v agenticSpaceQuotaRequiredValidator) MarkdownDescription(ctx context.Context) string {
	return listvalidator.IsRequired().MarkdownDescription(ctx)
}

func (v agenticSpaceQuotaRequiredValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	listvalidator.IsRequired().ValidateList(ctx, req, resp)
}

func (r *agenticSpaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = agenticSpaceTypeName
}

func (r *agenticSpaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a NAS AgenticSpace resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
			"quota": schema.ListNestedBlock{
				Description: "The quota of the space. Exactly one `quota` block is required; both limits can be updated in place.",
				Validators: []validator.List{
					agenticSpaceQuotaRequiredValidator{},
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"file_count_limit": schema.Int64Attribute{
							Required:    true,
							Description: "The maximum number of files allowed in the space. Valid values: `10000` to `100000000`. Updating this argument modifies the quota in place.",
						},
						"size_limit": schema.Int64Attribute{
							Required:    true,
							Description: "The maximum total size allowed in the space, in bytes. Valid values: `10737418240` (10 GiB) to `1099511627776000` (1024000 GiB), in steps of `1073741824` (1 GiB). Updating this argument modifies the quota in place.",
						},
					},
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the AgenticSpace resource. It is formatted as `<file_system_id>:<agentic_space_id>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"agentic_space_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the AgenticSpace generated by the system.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"file_system_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the Agentic file system that the space belongs to. Changing this argument forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"azone": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the availability zone where the space is created. It must be a zone where Agentic storage is available, for example `cn-hangzhou-k`. Changing this argument forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"file_system_path": schema.StringAttribute{
				Required:    true,
				Description: "The absolute path of the space in the file system. Only a first-level directory is supported, for example `/path/`. Changing this argument forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the space. The description must be 2 to 128 characters in length, start with a letter or a Chinese character, and cannot start with `http://` or `https://`. It can contain digits, colons (`:`), underscores (`_`) and hyphens (`-`). Removing the argument from the configuration keeps the value currently stored on the server; set a new value to change it.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(2, 128),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the space. Valid values: `Creating`, `Running`, `Deleting`, `Deleted` and `CreateFailed`.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the space was created. It is in the UTC `yyyy-MM-ddTHH:mm:ssZ` format.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"update_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the space was last updated. It is in the UTC `yyyy-MM-ddTHH:mm:ssZ` format.",
			},
			"file_count_usage": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of files used by the space.",
			},
			"space_usage": schema.Int64Attribute{
				Computed:    true,
				Description: "The storage capacity used by the space, in bytes.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the region where the space is located.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *agenticSpaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan agenticSpaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, agenticSpaceDefaultCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	quota, err := agenticSpaceQuotaRequest(plan.Quota)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("quota"), fmt.Sprintf("Creating %s: reading quota", agenticSpaceTypeName), err.Error())
		return
	}
	action := "CreateAgenticSpace"
	request := map[string]interface{}{
		"FileSystemId":   plan.FileSystemId.ValueString(),
		"Azone":          plan.Azone.ValueString(),
		"FileSystemPath": plan.FileSystemPath.ValueString(),
		"Quota":          quota,
		"ClientToken":    helper.BuildClientToken(action),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		request["Description"] = plan.Description.ValueString()
	}

	response, err := agenticSpaceCallRPC(opCtx, r.Meta(), helper.DefaultWritePolicy(), r.Meta().GetRetryTimeout(time.Until(deadline)), action, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateAgenticSpace", agenticSpaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, agenticSpaceTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	agenticSpaceId, ok := response["AgenticSpaceId"].(string)
	if !ok || agenticSpaceId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading $.AgenticSpaceId", agenticSpaceTypeName),
			fmt.Sprintf("CreateAgenticSpace returned an unexpected AgenticSpaceId: %T %v", response["AgenticSpaceId"], response["AgenticSpaceId"]),
		)
		return
	}
	id := agenticSpaceCompositeId(plan.FileSystemId.ValueString(), agenticSpaceId)

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("agentic_space_id"), types.StringValue(agenticSpaceId))...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := waitAgenticSpaceRunning(opCtx, r.Meta(), plan.FileSystemId.ValueString(), agenticSpaceId, id, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the AgenticSpace %s to reach status %s", agenticSpaceTypeName, agenticSpaceId, agenticSpaceStatusRunning),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}

	model, err := agenticSpaceResourceState(object, id, r.Meta().RegionId, &plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: mapping GetAgenticSpace response", agenticSpaceTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *agenticSpaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state agenticSpaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	fileSystemId, agenticSpaceId, err := agenticSpaceParseId(id)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: parsing id", agenticSpaceTypeName), err.Error())
		return
	}

	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, agenticSpaceDefaultReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	object, err := describeAgenticSpace(opCtx, r.Meta(), fileSystemId, agenticSpaceId, deadline)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetAgenticSpace", agenticSpaceTypeName),
			err.Error(),
		)
		return
	}

	model, err := agenticSpaceResourceState(object, id, r.Meta().RegionId, &state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping GetAgenticSpace response", agenticSpaceTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *agenticSpaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state agenticSpaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := plan.Id.ValueString()
	fileSystemId, agenticSpaceId, err := agenticSpaceParseId(id)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: parsing id", agenticSpaceTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, agenticSpaceDefaultUpdateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	descriptionChanged := !plan.Description.IsUnknown() && !plan.Description.IsNull() && !agenticSpaceDescriptionEqual(plan.Description, state.Description)
	if descriptionChanged {
		action := "ModifyAgenticSpace"
		request := map[string]interface{}{
			"FileSystemId":   fileSystemId,
			"AgenticSpaceId": agenticSpaceId,
			"Description":    plan.Description.ValueString(),
			"ClientToken":    helper.BuildClientToken(action),
		}
		if _, err := agenticSpaceCallRPC(opCtx, r.Meta(), helper.DefaultWritePolicy(), r.Meta().GetRetryTimeout(time.Until(deadline)), action, request); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling ModifyAgenticSpace", agenticSpaceTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	quotaChanged := !agenticSpaceQuotaEqual(plan.Quota, state.Quota)
	if quotaChanged {
		planQuota, err := agenticSpaceQuotaRequest(plan.Quota)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("quota"), fmt.Sprintf("Updating %s: reading quota", agenticSpaceTypeName), err.Error())
			return
		}
		action := "SetAgenticSpaceQuota"
		request := map[string]interface{}{
			"FileSystemId":   fileSystemId,
			"AgenticSpaceId": agenticSpaceId,
			"FileCountLimit": planQuota["FileCountLimit"],
			"SizeLimit":      planQuota["SizeLimit"],
			"ClientToken":    helper.BuildClientToken(action),
		}
		if _, err := agenticSpaceCallRPC(opCtx, r.Meta(), helper.DefaultWritePolicy(), r.Meta().GetRetryTimeout(time.Until(deadline)), action, request); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling SetAgenticSpaceQuota", agenticSpaceTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	object, err := waitAgenticSpaceUpdated(opCtx, r.Meta(), fileSystemId, agenticSpaceId, id, r.Meta().RegionId, &plan, descriptionChanged, quotaChanged, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for the AgenticSpace %s to reflect the update", agenticSpaceTypeName, agenticSpaceId),
			err.Error(),
		)
		return
	}
	model, err := agenticSpaceResourceState(object, id, r.Meta().RegionId, &plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: mapping GetAgenticSpace response", agenticSpaceTypeName), err.Error())
		return
	}
	if !descriptionChanged && !plan.Description.IsUnknown() {
		model.Description = plan.Description
	}
	if !quotaChanged && agenticSpaceQuotaKnown(plan.Quota) {
		model.Quota = plan.Quota
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *agenticSpaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state agenticSpaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	fileSystemId, agenticSpaceId, err := agenticSpaceParseId(id)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: parsing id", agenticSpaceTypeName), err.Error())
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, agenticSpaceDefaultDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "DeleteAgenticSpace"
	request := map[string]interface{}{
		"FileSystemId":   fileSystemId,
		"AgenticSpaceId": agenticSpaceId,
		"ClientToken":    helper.BuildClientToken(action),
	}
	if _, err := agenticSpaceCallRPC(opCtx, r.Meta(), helper.DefaultWritePolicy(), r.Meta().GetRetryTimeout(time.Until(deadline)), action, request); err != nil {
		if !agenticSpaceIsNotFoundError(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteAgenticSpace", agenticSpaceTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), agenticSpacePollInterval, func() (interface{}, string, error) {
		return agenticSpaceDeleteRefresh(opCtx, r.Meta(), fileSystemId, agenticSpaceId, deadline)
	})
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the AgenticSpace %s to be removed", agenticSpaceTypeName, agenticSpaceId),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *agenticSpaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// A successful response that omits the AgenticSpace object is not proof of
// absence, so it stays an error for Read and keeps the delete waiter polling
// until the contract NotFound code or Status Deleted confirms the removal.
func agenticSpaceDeleteRefresh(ctx context.Context, client *tfclient.AliyunClient, fileSystemId, agenticSpaceId string, deadline time.Time) (interface{}, string, error) {
	object, err := describeAgenticSpace(ctx, client, fileSystemId, agenticSpaceId, deadline)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			return nil, "", nil
		}
		if agenticSpaceObjectMissing(err) {
			return map[string]interface{}{}, agenticSpaceStatusDeleting, nil
		}
		return nil, "", err
	}
	return object, agenticSpaceStringValue(object["Status"]).ValueString(), nil
}

func agenticSpaceQuotaRequest(quota []agenticSpaceQuotaModel) (map[string]interface{}, error) {
	if len(quota) != 1 {
		return nil, fmt.Errorf("exactly one quota block is required, got %d", len(quota))
	}
	return map[string]interface{}{
		"FileCountLimit": quota[0].FileCountLimit.ValueInt64(),
		"SizeLimit":      quota[0].SizeLimit.ValueInt64(),
	}, nil
}

func agenticSpaceQuotaEqual(left, right []agenticSpaceQuotaModel) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if !left[i].FileCountLimit.Equal(right[i].FileCountLimit) || !left[i].SizeLimit.Equal(right[i].SizeLimit) {
			return false
		}
	}
	return true
}

func agenticSpaceResourceState(object map[string]interface{}, id, regionId string, prior *agenticSpaceResourceModel) (agenticSpaceResourceModel, error) {
	fileSystemId, agenticSpaceId, err := agenticSpaceParseId(id)
	if err != nil {
		return agenticSpaceResourceModel{}, err
	}
	azone, err := agenticSpaceRequiredString(object["Azone"], "Azone")
	if err != nil {
		return agenticSpaceResourceModel{}, err
	}
	fileSystemPath, err := agenticSpaceRequiredString(object["FileSystemPath"], "FileSystemPath")
	if err != nil {
		return agenticSpaceResourceModel{}, err
	}
	fileCountLimit, sizeLimit, err := agenticSpaceQuotaLimits(object)
	if err != nil {
		return agenticSpaceResourceModel{}, err
	}
	fileCountUsage, err := agenticSpaceInt64Value(object["FileCountUsage"])
	if err != nil {
		return agenticSpaceResourceModel{}, fmt.Errorf("FileCountUsage: %w", err)
	}
	spaceUsage, err := agenticSpaceInt64Value(object["SpaceUsage"])
	if err != nil {
		return agenticSpaceResourceModel{}, fmt.Errorf("SpaceUsage: %w", err)
	}
	model := agenticSpaceResourceModel{
		Id:             types.StringValue(id),
		FileSystemId:   types.StringValue(fileSystemId),
		AgenticSpaceId: types.StringValue(agenticSpaceId),
		Azone:          azone,
		FileSystemPath: fileSystemPath,
		Description:    agenticSpaceDescriptionState(object["Description"]),
		Quota: []agenticSpaceQuotaModel{
			{
				FileCountLimit: types.Int64Value(fileCountLimit),
				SizeLimit:      types.Int64Value(sizeLimit),
			},
		},
		Status:         agenticSpaceStringValue(object["Status"]),
		CreateTime:     agenticSpaceStringValue(object["CreateTimeUtc"]),
		UpdateTime:     agenticSpaceStringValue(object["UpdateTimeUtc"]),
		FileCountUsage: types.Int64Value(fileCountUsage),
		SpaceUsage:     types.Int64Value(spaceUsage),
		RegionId:       types.StringValue(regionId),
	}
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}
	return model, nil
}

func waitAgenticSpaceRunning(ctx context.Context, client *tfclient.AliyunClient, fileSystemId, agenticSpaceId, id string, deadline time.Time) (map[string]interface{}, error) {
	stateConf := helper.BuildStateConf([]string{agenticSpaceStatusCreating}, []string{agenticSpaceStatusRunning}, time.Until(deadline), agenticSpacePollInterval, func() (interface{}, string, error) {
		object, err := describeAgenticSpace(ctx, client, fileSystemId, agenticSpaceId, deadline)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			return nil, "", err
		}
		status := agenticSpaceStringValue(object["Status"]).ValueString()
		switch status {
		case agenticSpaceStatusRunning, agenticSpaceStatusCreating:
			return object, status, nil
		case agenticSpaceStatusCreateFailed:
			return object, status, fmt.Errorf("the AgenticSpace %s entered status %s", id, status)
		default:
			return object, status, fmt.Errorf("the AgenticSpace %s entered unexpected status %q while waiting for %s", id, status, agenticSpaceStatusRunning)
		}
	})
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	return object, nil
}

func waitAgenticSpaceUpdated(ctx context.Context, client *tfclient.AliyunClient, fileSystemId, agenticSpaceId, id, regionId string, plan *agenticSpaceResourceModel, descriptionChanged, quotaChanged bool, deadline time.Time) (map[string]interface{}, error) {
	stateConf := helper.BuildStateConf([]string{"Pending"}, []string{"Converged"}, time.Until(deadline), agenticSpacePollInterval, func() (interface{}, string, error) {
		object, err := describeAgenticSpace(ctx, client, fileSystemId, agenticSpaceId, deadline)
		if err != nil {
			return nil, "", err
		}
		current, err := agenticSpaceResourceState(object, id, regionId, plan)
		if err != nil {
			return nil, "", err
		}
		if !agenticSpaceMatchesPlan(current, plan, descriptionChanged, quotaChanged) {
			return object, "Pending", nil
		}
		return object, "Converged", nil
	})
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	return object, nil
}

// Only the fields written by this update are required to converge; out-of-band
// drift on an unrelated field must not turn a successful write into a timeout.
func agenticSpaceMatchesPlan(current agenticSpaceResourceModel, plan *agenticSpaceResourceModel, descriptionChanged, quotaChanged bool) bool {
	if descriptionChanged && !agenticSpaceDescriptionEqual(current.Description, plan.Description) {
		return false
	}
	if quotaChanged && !agenticSpaceQuotaEqual(current.Quota, plan.Quota) {
		return false
	}
	return true
}

func agenticSpaceQuotaKnown(quota []agenticSpaceQuotaModel) bool {
	for _, item := range quota {
		if item.FileCountLimit.IsUnknown() || item.SizeLimit.IsUnknown() {
			return false
		}
	}
	return true
}

func agenticSpaceDescriptionState(raw interface{}) types.String {
	if v, ok := raw.(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func agenticSpaceDescriptionEqual(left, right types.String) bool {
	return agenticSpaceDescriptionValue(left) == agenticSpaceDescriptionValue(right)
}

func agenticSpaceDescriptionValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}
