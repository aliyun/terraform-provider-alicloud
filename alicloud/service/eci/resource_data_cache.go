package eci

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dataCacheTypeName = "alicloud_eci_data_cache"

var (
	dataCacheDataSourceAttrTypes = map[string]attr.Type{
		"type":    types.StringType,
		"options": types.MapType{ElemType: types.StringType},
	}
	dataCacheDataSourceObjectType = types.ObjectType{AttrTypes: dataCacheDataSourceAttrTypes}
)

var (
	_ resource.Resource                = &dataCacheResource{}
	_ resource.ResourceWithImportState = &dataCacheResource{}
)

func NewDataCacheResource() resource.Resource {
	return &dataCacheResource{}
}

type dataCacheResource struct {
	fwadapt.ResourceBase
}

type dataCacheResourceModel struct {
	Id               types.String   `tfsdk:"id"`
	Timeouts         timeouts.Value `tfsdk:"timeouts"`
	RegionId         types.String   `tfsdk:"region_id"`
	Name             types.String   `tfsdk:"name"`
	Bucket           types.String   `tfsdk:"bucket"`
	Path             types.String   `tfsdk:"path"`
	Size             types.Int64    `tfsdk:"size"`
	DataSource       types.List     `tfsdk:"data_source"`
	RetentionDays    types.Int64    `tfsdk:"retention_days"`
	SecurityGroupId  types.String   `tfsdk:"security_group_id"`
	VSwitchId        types.String   `tfsdk:"vswitch_id"`
	EipInstanceId    types.String   `tfsdk:"eip_instance_id"`
	ResourceGroupId  types.String   `tfsdk:"resource_group_id"`
	Tags             types.Map      `tfsdk:"tags"`
	Status           types.String   `tfsdk:"status"`
	Progress         types.String   `tfsdk:"progress"`
	CreateTime       types.String   `tfsdk:"create_time"`
	ExpireDateTime   types.String   `tfsdk:"expire_date_time"`
	LastMatchedTime  types.String   `tfsdk:"last_matched_time"`
	ContainerGroupId types.String   `tfsdk:"container_group_id"`
	SnapshotId       types.String   `tfsdk:"snapshot_id"`
	FlashSnapshotId  types.String   `tfsdk:"flash_snapshot_id"`
}

type dataCachePathConflictError struct {
	*tea.SDKError
}

func (e *dataCachePathConflictError) Unwrap() error { return e.SDKError }

type dataCacheRedactedError struct {
	cause   error
	message string
}

func (e *dataCacheRedactedError) Error() string { return e.message }
func (e *dataCacheRedactedError) Unwrap() error { return e.cause }

func (r *dataCacheResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = dataCacheTypeName
}

func (r *dataCacheResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an Elastic Container Instance (ECI) Data Cache resource. A data cache prefetches data into a cache that ECI instances can mount, and is backed by an automatically created ECI instance and ESSD disk while it is created.",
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
				Description: "The ID of the data cache. It equals the data cache ID returned by `CreateDataCache`.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the region that hosts the data cache.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the data cache. Removing the argument keeps the last known name; the provider does not reset the stored name.",
				PlanModifiers: []planmodifier.String{
					dataCacheRetainedStringPlanModifier{},
				},
			},
			"bucket": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The bucket that stores the data cache. It defaults to `default` on the server; `eci-system` is reserved by ECI and cannot be used. An empty string is rejected: omit the argument to use the server default. Removing the argument keeps the last known bucket; the provider does not reset the stored bucket.",
				PlanModifiers: []planmodifier.String{
					dataCacheRetainedStringPlanModifier{},
				},
				Validators: []validator.String{
					dataCacheNonEmptyStringValidator{},
				},
			},
			"path": schema.StringAttribute{
				Required:    true,
				Description: "The storage path of the data cache inside the bucket. Changing the argument creates a new data cache, because `UpdateDataCache` has no `Path` parameter.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"size": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The size of the data cache in GiB. It defaults to `20` on the server. A zero or negative value is rejected: omit the argument to use the server default. Removing the argument keeps the last known size; the provider does not reset the stored size.",
				PlanModifiers: []planmodifier.Int64{
					dataCacheRetainedInt64PlanModifier{},
				},
				Validators: []validator.Int64{
					dataCachePositiveInt64Validator{},
				},
			},
			"data_source": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				ElementType: dataCacheDataSourceObjectType,
				PlanModifiers: []planmodifier.List{
					dataCacheRetainedListPlanModifier{},
					listplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
				Description: "The data source pulled into the data cache. It must be configured when creating a data cache. For an existing object, omitting the argument keeps the last known data source; the provider does not reset it. The argument is marked sensitive because `options` may carry credentials such as `accessToken`, `akId` and `akSecret`; the values are masked in plans and CLI output and stored in plaintext in the Terraform state. Read preserves previously configured option keys that the API omits or masks, and update sends `DataSource` only when its configured value changes. Each element must set both `type` and `options`: `type` is one of `URL`, `NAS`, `OSS` and `SNAPSHOT`, and `options` maps the configuration keys of that type to their values, for example `{ url = \"https://www.example.com\" }` for `URL` or `{ snapshotId = \"s-xxxx\" }` for `SNAPSHOT`. See [`data_source`](#data_source) below.",
			},
			"retention_days": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The number of days the data cache is retained before it expires and is cleaned up. By default the data cache never expires. The API does not return this value, so it is kept from the configuration; removing the argument keeps the last configured value.",
				PlanModifiers: []planmodifier.Int64{
					dataCacheRetainedInt64PlanModifier{},
				},
			},
			"security_group_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the security group that the automatically created ECI instance joins while the data cache is created. It must be configured when creating a data cache. DescribeDataCaches does not return the value: it is kept from the configuration. On import it is backfilled best-effort from the loader container group through DescribeContainerGroups while that group is still visible (Creating/Loading); after the data cache is Available the group may be gone, so the value must then be configured again.",
				PlanModifiers: []planmodifier.String{
					dataCacheRequiredOnCreateStringPlanModifier{},
					dataCacheRetainedStringPlanModifier{},
				},
			},
			"vswitch_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the vSwitch that the automatically created ECI instance joins while the data cache is created. It must be configured when creating a data cache. DescribeDataCaches does not return the value: it is kept from the configuration. On import it is backfilled best-effort from the loader container group through DescribeContainerGroups while that group is still visible (Creating/Loading); after the data cache is Available the group may be gone, so the value must then be configured again.",
				PlanModifiers: []planmodifier.String{
					dataCacheRequiredOnCreateStringPlanModifier{},
					dataCacheRetainedStringPlanModifier{},
				},
			},
			"eip_instance_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of an existing elastic IP address (EIP) bound to the automatically created ECI instance so it can pull data from the public network when the vSwitch has no SNAT gateway. The API does not return this value, so it is kept from the configuration; removing the argument keeps the last configured value.",
				PlanModifiers: []planmodifier.String{
					dataCacheRetainedStringPlanModifier{},
				},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the resource group that the data cache belongs to. When omitted, the server assigns the default resource group and the assigned ID is reported back in the state. Changing the argument creates a new data cache. Removing the argument keeps the last known resource group.",
				PlanModifiers: []planmodifier.String{
					dataCacheRetainedStringPlanModifier{},
					stringplanmodifier.RequiresReplace(),
				},
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Validators: []validator.Map{
					mapvalidator.SizeAtMost(20),
				},
				Description: "A map of tags assigned to the data cache. This provider supports at most 20 tags when creating or updating a data cache through `TagResources`. Updating the map adds or changes tags through `TagResources` and removes tags through `UntagResources`.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the data cache. Valid values are `Loading`, `Creating`, `Available`, `Failed`, `Updating` and `UpdateFailed`. When the status is `Available`, the data cache can be used.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"progress": schema.StringAttribute{
				Computed:    true,
				Description: "The creation progress of the data cache, such as `100%`.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the data cache was created, in RFC 3339 format.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"expire_date_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the data cache expires, in RFC 3339 format.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"last_matched_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the data cache last matched its data source, in RFC 3339 format.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"container_group_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the ECI instance created while the data cache was created.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"snapshot_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the snapshot that backs the data cache.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
			"flash_snapshot_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the local flash snapshot that backs the data cache.",
				PlanModifiers: []planmodifier.String{
					dataCacheComputedStringPlanModifier{},
				},
			},
		},
	}
}

func (r *dataCacheResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		dataCacheDataSourceConfigValidator{},
	}
}

type dataCacheDataSourceConfigValidator struct{}

func (v dataCacheDataSourceConfigValidator) Description(context.Context) string {
	return "Validates that a configured data_source element sets a non-empty type and at least one options entry."
}

func (v dataCacheDataSourceConfigValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dataCacheDataSourceConfigValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config dataCacheResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.DataSource.IsNull() || config.DataSource.IsUnknown() {
		return
	}
	for index, element := range config.DataSource.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		attrs := object.Attributes()
		if typeValue, ok := attrs["type"].(types.String); ok && !typeValue.IsUnknown() {
			if typeValue.IsNull() || typeValue.ValueString() == "" {
				resp.Diagnostics.AddAttributeError(path.Root("data_source").AtListIndex(index).AtName("type"), "Invalid data_source type", "data_source.type must be a non-empty string.")
			}
		}
		if optionsValue, ok := attrs["options"].(types.Map); ok && !optionsValue.IsUnknown() {
			if optionsValue.IsNull() || len(optionsValue.Elements()) == 0 {
				resp.Diagnostics.AddAttributeError(path.Root("data_source").AtListIndex(index).AtName("options"), "Invalid data_source options", "data_source.options must contain at least one key.")
			}
		}
	}
}

func (r *dataCacheResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dataCacheResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 20*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := map[string]interface{}{
		"RegionId":    r.Meta().RegionId,
		"ClientToken": helper.BuildClientToken("CreateDataCache"),
	}
	if !plan.SecurityGroupId.IsNull() && !plan.SecurityGroupId.IsUnknown() {
		request["SecurityGroupId"] = plan.SecurityGroupId.ValueString()
	}
	if !plan.VSwitchId.IsNull() && !plan.VSwitchId.IsUnknown() {
		request["VSwitchId"] = plan.VSwitchId.ValueString()
	}
	if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
		request["Name"] = plan.Name.ValueString()
	}
	if !plan.Bucket.IsNull() && !plan.Bucket.IsUnknown() {
		request["Bucket"] = plan.Bucket.ValueString()
	}
	if !plan.Path.IsNull() && !plan.Path.IsUnknown() {
		request["Path"] = plan.Path.ValueString()
	}
	if !plan.Size.IsNull() && !plan.Size.IsUnknown() {
		request["Size"] = plan.Size.ValueInt64()
	}
	if !plan.RetentionDays.IsNull() && !plan.RetentionDays.IsUnknown() {
		request["RetentionDays"] = plan.RetentionDays.ValueInt64()
	}
	if !plan.EipInstanceId.IsNull() && !plan.EipInstanceId.IsUnknown() {
		request["EipInstanceId"] = plan.EipInstanceId.ValueString()
	}
	if !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown() {
		request["ResourceGroupId"] = plan.ResourceGroupId.ValueString()
	}
	if !plan.DataSource.IsNull() && !plan.DataSource.IsUnknown() {
		dsType, dsOptions, dsDiags := dataCacheDataSourceFromList(opCtx, plan.DataSource)
		resp.Diagnostics.Append(dsDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
		request["DataSource"] = map[string]interface{}{
			"Type":    dsType,
			"Options": dataCacheOptionsRequest(dsOptions),
		}
	}
	desiredTags := map[string]string{}
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(opCtx, &desiredTags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	if len(desiredTags) > 0 {
		request["Tag"] = dataCacheTagEntries(desiredTags)
	}

	response, createErr := dataCacheCreateCall(opCtx, r.Meta(), dataCacheTypeName, request)
	id, err := dataCacheResolveCreatedID(ctx, r.Meta(), request, response, createErr)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: resolving the created DataCacheId", dataCacheTypeName),
			err.Error(),
		)
		return
	}
	resultCtx := opCtx
	resultDeadline := deadline
	if opCtx.Err() != nil {
		var resultCancel context.CancelFunc
		resultCtx, resultCancel = context.WithTimeout(ctx, time.Minute)
		defer resultCancel()
		resultDeadline, _ = resultCtx.Deadline()
	}
	resp.Diagnostics.Append(resp.State.Set(resultCtx, dataCacheFallbackState(plan, id, r.Meta().RegionId))...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := dataCacheWaitAvailable(resultCtx, r.Meta(), id, resultDeadline, dataCacheNotFoundPending); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for status Available", dataCacheTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}

	object, err := dataCacheDescribe(resultCtx, r.Meta(), dataCacheTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", dataCacheTypeName),
			err.Error(),
		)
		return
	}
	state, stateDiags := dataCacheStateFromObject(resultCtx, object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.DataSource = dataCacheKnownList(plan.DataSource, dataCacheDataSourceObjectType)
	resp.Diagnostics.Append(resp.State.Set(resultCtx, state)...)
}

func dataCacheWaitAvailable(ctx context.Context, c *client.AliyunClient, id string, deadline time.Time, notFoundBehavior dataCacheNotFoundBehavior) error {
	notFoundDeadline := time.Time{}
	if notFoundBehavior == dataCacheNotFoundPending {
		notFoundDeadline = time.Now().Add(dataCacheCreateNotFoundGrace)
		if deadline.Before(notFoundDeadline) {
			notFoundDeadline = deadline
		}
	}
	stateConf := helper.BuildStateConf(
		dataCachePendingStatuses,
		[]string{"Available"},
		time.Until(deadline),
		3*time.Second,
		dataCacheStateRefreshFunc(ctx, c, dataCacheTypeName, id, dataCacheFailedStatuses, notFoundBehavior, notFoundDeadline),
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func dataCacheWaitUpdated(ctx context.Context, c *client.AliyunClient, id string, deadline time.Time, plan, prior dataCacheResourceModel) error {
	transitionDeadline := time.Now().Add(dataCacheUpdateTransitionGrace)
	if deadline.Before(transitionDeadline) {
		transitionDeadline = deadline
	}
	stateConf := helper.BuildStateConf(
		dataCachePendingStatuses,
		[]string{"Available"},
		time.Until(deadline),
		3*time.Second,
		dataCacheUpdateStateRefreshFunc(ctx, c, dataCacheTypeName, id, plan, prior, transitionDeadline),
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func (r *dataCacheResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dataCacheResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	ctx, cancel := withDataCacheRequestTimeout(ctx)
	defer cancel()

	object, err := dataCacheDescribe(ctx, r.Meta(), dataCacheTypeName, id)
	if err != nil {
		if dataCacheIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeDataCaches", dataCacheTypeName),
			err.Error(),
		)
		return
	}
	next, stateDiags := dataCacheStateFromObject(ctx, object, &state, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	next.SecurityGroupId, next.VSwitchId, err = dataCacheBackfillLoaderNetworkIdentity(ctx, r.Meta(), dataCacheObjectString(object, "ContainerGroupId"), next.SecurityGroupId, next.VSwitchId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeContainerGroups", dataCacheTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *dataCacheResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config dataCacheResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid resource ID", dataCacheTypeName),
			"The ID of the data cache is empty.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 20*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	dataSourceChanged := dataCacheDataSourceUpdateRequired(config.DataSource, plan.DataSource, state.DataSource)
	attributesChanged := !plan.Name.Equal(state.Name) ||
		!plan.Bucket.Equal(state.Bucket) ||
		!plan.Size.Equal(state.Size) ||
		dataSourceChanged ||
		!plan.RetentionDays.Equal(state.RetentionDays) ||
		!plan.SecurityGroupId.Equal(state.SecurityGroupId) ||
		!plan.VSwitchId.Equal(state.VSwitchId) ||
		!plan.EipInstanceId.Equal(state.EipInstanceId)

	if attributesChanged {
		request := map[string]interface{}{
			"RegionId":    r.Meta().RegionId,
			"DataCacheId": id,
			"ClientToken": helper.BuildClientToken("UpdateDataCache"),
		}
		if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
			request["Name"] = plan.Name.ValueString()
		}
		if !plan.Bucket.IsNull() && !plan.Bucket.IsUnknown() {
			request["Bucket"] = plan.Bucket.ValueString()
		}
		if !plan.Size.IsNull() && !plan.Size.IsUnknown() {
			request["Size"] = plan.Size.ValueInt64()
		}
		if !plan.RetentionDays.IsNull() && !plan.RetentionDays.IsUnknown() {
			request["RetentionDays"] = plan.RetentionDays.ValueInt64()
		}
		if !plan.SecurityGroupId.IsNull() && !plan.SecurityGroupId.IsUnknown() {
			request["SecurityGroupId"] = plan.SecurityGroupId.ValueString()
		}
		if !plan.VSwitchId.IsNull() && !plan.VSwitchId.IsUnknown() {
			request["VSwitchId"] = plan.VSwitchId.ValueString()
		}
		if !plan.EipInstanceId.IsNull() && !plan.EipInstanceId.IsUnknown() {
			request["EipInstanceId"] = plan.EipInstanceId.ValueString()
		}
		if dataSourceChanged && !plan.DataSource.IsNull() && !plan.DataSource.IsUnknown() {
			dsType, dsOptions, dsDiags := dataCacheDataSourceFromList(opCtx, plan.DataSource)
			resp.Diagnostics.Append(dsDiags...)
			if resp.Diagnostics.HasError() {
				return
			}
			request["DataSource"] = map[string]interface{}{
				"Type":    dsType,
				"Options": dataCacheOptionsRequest(dsOptions),
			}
		}
		if _, err := dataCacheRpcPost(opCtx, r.Meta(), dataCacheTypeName, "UpdateDataCache", request, true, dataCacheWriteConflictCodes...); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateDataCache", dataCacheTypeName),
				err.Error(),
			)
			return
		}
		if err := dataCacheWaitUpdated(opCtx, r.Meta(), id, deadline, plan, state); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for status Available", dataCacheTypeName),
				errs.WrapErrorf(err, errs.IdMsg, id).Error(),
			)
			return
		}
	}

	oldTags := map[string]string{}
	if !state.Tags.IsNull() && !state.Tags.IsUnknown() {
		resp.Diagnostics.Append(state.Tags.ElementsAs(opCtx, &oldTags, false)...)
	}
	newTags := map[string]string{}
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(opCtx, &newTags, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	if err := dataCacheUpdateTags(opCtx, r.Meta(), dataCacheTypeName, id, oldTags, newTags); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: writing tags", dataCacheTypeName),
			err.Error(),
		)
		return
	}

	object, err := dataCacheDescribe(opCtx, r.Meta(), dataCacheTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", dataCacheTypeName),
			err.Error(),
		)
		return
	}
	next, stateDiags := dataCacheStateFromObject(opCtx, object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	next.DataSource = dataCacheKnownList(plan.DataSource, dataCacheDataSourceObjectType)
	resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
}

func (r *dataCacheResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dataCacheResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	bucket := ""
	if !state.Bucket.IsNull() && !state.Bucket.IsUnknown() {
		bucket = state.Bucket.ValueString()
	}
	path := ""
	if !state.Path.IsNull() && !state.Path.IsUnknown() {
		path = state.Path.ValueString()
	}
	if err := dataCacheDelete(opCtx, r.Meta(), dataCacheTypeName, id, r.Meta().RegionId, bucket, path); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteDataCache", dataCacheTypeName),
			err.Error(),
		)
		return
	}

	stateConf := helper.BuildStateConf(
		dataCacheDeletePendingStatuses,
		[]string{},
		time.Until(deadline),
		3*time.Second,
		dataCacheStateRefreshFunc(opCtx, r.Meta(), dataCacheTypeName, id, nil, dataCacheNotFoundGone, time.Time{}),
	)
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the data cache to be deleted", dataCacheTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func dataCacheParseImportID(value string) (string, string, error) {
	parts := strings.SplitN(value, ":", 2)
	id := strings.TrimSpace(parts[0])
	if id == "" {
		return "", "", fmt.Errorf("data cache import ID must not be empty")
	}
	if len(parts) == 1 {
		return id, "", nil
	}
	importPath := parts[1]
	if importPath == "" {
		return "", "", fmt.Errorf("data cache import path must not be empty when using <id>:<path>")
	}
	return id, importPath, nil
}

func (r *dataCacheResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, importPath, err := dataCacheParseImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid data cache import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	if importPath != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("path"), importPath)...)
	}
}

type dataCacheRetainedStringPlanModifier struct{}

func (m dataCacheRetainedStringPlanModifier) Description(context.Context) string {
	return "Retains state only when the optional argument is omitted."
}

func (m dataCacheRetainedStringPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m dataCacheRetainedStringPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || !req.ConfigValue.IsNull() {
		return
	}
	resp.PlanValue = req.StateValue
}

type dataCacheNonEmptyStringValidator struct{}

func (v dataCacheNonEmptyStringValidator) Description(context.Context) string {
	return "Rejects an empty string; omit the argument to use the server default."
}

func (v dataCacheNonEmptyStringValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dataCacheNonEmptyStringValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid bucket", "bucket must not be empty; omit the argument to use the server default \"default\".")
	}
}

type dataCachePositiveInt64Validator struct{}

func (v dataCachePositiveInt64Validator) Description(context.Context) string {
	return "Rejects zero and negative values; omit the argument to use the server default."
}

func (v dataCachePositiveInt64Validator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dataCachePositiveInt64Validator) ValidateInt64(ctx context.Context, req validator.Int64Request, resp *validator.Int64Response) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueInt64() <= 0 {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid size", "size must be greater than 0; omit the argument to use the server default 20.")
	}
}

type dataCacheRetainedInt64PlanModifier struct{}

func (m dataCacheRetainedInt64PlanModifier) Description(context.Context) string {
	return "Retains state only when the optional argument is omitted."
}

func (m dataCacheRetainedInt64PlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m dataCacheRetainedInt64PlanModifier) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if req.State.Raw.IsNull() || !req.ConfigValue.IsNull() {
		return
	}
	resp.PlanValue = req.StateValue
}

type dataCacheComputedStringPlanModifier struct{}

func (m dataCacheComputedStringPlanModifier) Description(context.Context) string {
	return "Retains computed state only when no configurable lifecycle input changes."
}

func (m dataCacheComputedStringPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m dataCacheComputedStringPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || !req.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}
	var config, state dataCacheResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if changed := dataCacheChangedField(config, state); changed != "" {
		if changed == "data_source" {
			log.Printf("[DEBUG] ECI DataCache DataSource difference: %s", dataCacheDataSourceDifference(config.DataSource, state.DataSource))
		}
		log.Printf("[DEBUG] ECI DataCache computed input changed: %s", changed)
		return
	}
	resp.PlanValue = req.StateValue
}

func dataCacheDataSourceDifference(config, state types.List) string {
	configType, configOptions, configDiags := dataCacheDataSourceFromList(context.Background(), config)
	stateType, stateOptions, stateDiags := dataCacheDataSourceFromList(context.Background(), state)
	if configDiags.HasError() || stateDiags.HasError() {
		return "decode_error"
	}
	if configType != stateType {
		return "type"
	}
	var differences []string
	for key, value := range configOptions {
		stateValue, ok := stateOptions[key]
		if !ok {
			differences = append(differences, "missing_in_state:"+key)
			continue
		}
		if stateValue != value {
			differences = append(differences, "value:"+key)
		}
	}
	for key := range stateOptions {
		if _, ok := configOptions[key]; !ok {
			differences = append(differences, "unexpected_in_state:"+key)
		}
	}
	sort.Strings(differences)
	return strings.Join(differences, ",")
}

func dataCacheConfiguredChanges(config, state dataCacheResourceModel) bool {
	return dataCacheChangedField(config, state) != ""
}

func dataCacheChangedField(config, state dataCacheResourceModel) string {
	if !config.Path.Equal(state.Path) {
		return "path"
	}
	for _, pair := range []struct {
		name   string
		config types.String
		state  types.String
	}{
		{"name", config.Name, state.Name},
		{"bucket", config.Bucket, state.Bucket},
		{"security_group_id", config.SecurityGroupId, state.SecurityGroupId},
		{"vswitch_id", config.VSwitchId, state.VSwitchId},
		{"eip_instance_id", config.EipInstanceId, state.EipInstanceId},
		{"resource_group_id", config.ResourceGroupId, state.ResourceGroupId},
	} {
		if pair.config.IsUnknown() {
			return pair.name
		}
		if !pair.config.IsNull() && !pair.config.Equal(pair.state) {
			return pair.name
		}
	}
	for _, pair := range []struct {
		name   string
		config types.Int64
		state  types.Int64
	}{
		{"size", config.Size, state.Size},
		{"retention_days", config.RetentionDays, state.RetentionDays},
	} {
		if pair.config.IsUnknown() {
			return pair.name
		}
		if !pair.config.IsNull() && !pair.config.Equal(pair.state) {
			return pair.name
		}
	}
	if config.DataSource.IsUnknown() {
		return "data_source"
	}
	if dataCacheDataSourceUpdateRequired(config.DataSource, config.DataSource, state.DataSource) {
		return "data_source"
	}
	if !config.Tags.Equal(state.Tags) {
		return "tags"
	}
	return ""
}

type dataCacheRequiredOnCreateStringPlanModifier struct{}

func (m dataCacheRequiredOnCreateStringPlanModifier) Description(context.Context) string {
	return "Requires the argument when creating a data cache and preserves update-time omission semantics."
}

func (m dataCacheRequiredOnCreateStringPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m dataCacheRequiredOnCreateStringPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.State.Raw.IsNull() {
		return
	}
	if req.ConfigValue.IsNull() {
		resp.Diagnostics.AddAttributeError(req.Path, "Missing create argument", req.Path.String()+" must be configured when creating a data cache.")
		return
	}
	if !req.ConfigValue.IsUnknown() && req.ConfigValue.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid create argument", req.Path.String()+" must be a non-empty string when creating a data cache.")
	}
}

type dataCacheRetainedListPlanModifier struct{}

func (m dataCacheRetainedListPlanModifier) Description(context.Context) string {
	return "Retains the value of the state when the attribute is not configured, and settles an unreported value to null."
}

func (m dataCacheRetainedListPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m dataCacheRetainedListPlanModifier) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if req.State.Raw.IsNull() && req.ConfigValue.IsNull() {
		resp.Diagnostics.AddAttributeError(req.Path, "Missing create argument", "data_source must be configured when creating a data cache.")
		return
	}
	if !resp.PlanValue.IsUnknown() || !req.ConfigValue.IsNull() {
		return
	}
	if req.State.Raw.IsNull() {
		return
	}
	if req.StateValue.IsNull() {
		resp.PlanValue = types.ListNull(req.StateValue.ElementType(ctx))
		return
	}
	resp.PlanValue = req.StateValue
}

func dataCacheDataSourceFromList(ctx context.Context, list types.List) (string, map[string]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	options := map[string]string{}
	if list.IsNull() || list.IsUnknown() {
		return "", options, diags
	}
	elements := list.Elements()
	if len(elements) == 0 {
		return "", options, diags
	}
	object, ok := elements[0].(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		diags.AddError("Invalid data_source", "The data_source element is not a known object.")
		return "", options, diags
	}
	attrs := object.Attributes()
	dsType, _ := attrs["type"].(types.String)
	if dsType.IsNull() || dsType.IsUnknown() {
		diags.AddError("Invalid data_source", "data_source.type must be a known string.")
		return "", options, diags
	}
	optionsValue, ok := attrs["options"].(types.Map)
	if !ok || optionsValue.IsNull() || optionsValue.IsUnknown() {
		diags.AddError("Invalid data_source", "data_source.options must be a known map of strings.")
		return "", options, diags
	}
	diags.Append(optionsValue.ElementsAs(ctx, &options, false)...)
	return dsType.ValueString(), options, diags
}

func dataCacheDataSourceUpdateRequired(config, plan, state types.List) bool {
	if config.IsNull() || plan.Equal(state) {
		return false
	}
	if plan.IsUnknown() || state.IsUnknown() {
		return true
	}
	planType, planOptions, planDiags := dataCacheDataSourceFromList(context.Background(), plan)
	stateType, stateOptions, stateDiags := dataCacheDataSourceFromList(context.Background(), state)
	if planDiags.HasError() || stateDiags.HasError() || !dataCacheDataSourceTypeEqual(planType, stateType) || len(planOptions) != len(stateOptions) {
		return true
	}
	for key, planValue := range planOptions {
		stateValue, exists := stateOptions[key]
		if !exists || !dataCacheOptionValuesEqual(planType, key, stateValue, planValue) {
			return true
		}
	}
	return false
}

func dataCacheResolveCreatedID(ctx context.Context, c *client.AliyunClient, request map[string]interface{}, response map[string]interface{}, createErr error) (string, error) {
	if id := dataCacheObjectString(response, "DataCacheId"); id != "" {
		return id, nil
	}
	identity := dataCacheCreateIdentity(request)
	if createErr != nil && !dataCacheCreateOutcomeUncertain(createErr) {
		return "", fmt.Errorf("%w; no recovery Create was sent for %s; check the service before retrying", createErr, identity)
	}
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("%s; the lifecycle context ended before the create outcome could be reconciled for %s: %w", dataCacheCreateFailure(createErr), identity, err)
	}
	recoveryCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	recoveryResponse, recoveryErr := dataCacheCreateCall(recoveryCtx, c, dataCacheTypeName, request)
	if recoveryErr != nil {
		return "", fmt.Errorf("%s; same-token recovery for %s failed: %v", dataCacheCreateFailure(createErr), identity, recoveryErr)
	}
	if id := dataCacheObjectString(recoveryResponse, "DataCacheId"); id != "" {
		return id, nil
	}
	return "", fmt.Errorf("%s; same-token recovery for %s still returned no DataCacheId; check DescribeDataCaches before retrying", dataCacheCreateFailure(createErr), identity)
}

func dataCacheCreateOutcomeUncertain(err error) bool {
	if err == nil {
		return true
	}
	var complexErr *errs.ComplexError
	if errors.As(err, &complexErr) && complexErr != nil && complexErr.Cause != nil {
		return dataCacheCreateOutcomeUncertain(complexErr.Cause)
	}
	if errors.Is(err, client.ErrUnreadableResponse) {
		return true
	}
	if errors.Is(err, client.ErrRpcRejectedResponse) || errors.Is(err, client.ErrRpcRequestNotSent) {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx, helper.RetryClassCustom:
		return true
	}
	return false
}

func dataCacheCreateFailure(err error) string {
	if err != nil {
		return err.Error()
	}
	return "CreateDataCache returned no usable DataCacheId"
}

func dataCacheCreateIdentity(request map[string]interface{}) string {
	return fmt.Sprintf("name=%q bucket=%q path=%q", dataCacheObjectString(request, "Name"), dataCacheObjectString(request, "Bucket"), dataCacheObjectString(request, "Path"))
}

func dataCacheFallbackState(plan dataCacheResourceModel, id, regionId string) *dataCacheResourceModel {
	state := plan
	state.Id = types.StringValue(id)
	if state.RegionId.IsNull() || state.RegionId.IsUnknown() {
		state.RegionId = types.StringValue(regionId)
	}
	state.Name = dataCacheKnownString(plan.Name)
	state.Bucket = dataCacheKnownString(plan.Bucket)
	state.Path = dataCacheKnownString(plan.Path)
	state.Size = dataCacheKnownInt64(plan.Size)
	state.DataSource = dataCacheKnownList(plan.DataSource, dataCacheDataSourceObjectType)
	state.RetentionDays = dataCacheKnownInt64(plan.RetentionDays)
	state.SecurityGroupId = dataCacheKnownString(plan.SecurityGroupId)
	state.VSwitchId = dataCacheKnownString(plan.VSwitchId)
	state.EipInstanceId = dataCacheKnownString(plan.EipInstanceId)
	state.ResourceGroupId = dataCacheKnownString(plan.ResourceGroupId)
	state.Tags = dataCacheKnownMap(plan.Tags)
	state.Status = types.StringNull()
	state.Progress = types.StringNull()
	state.CreateTime = types.StringNull()
	state.ExpireDateTime = types.StringNull()
	state.LastMatchedTime = types.StringNull()
	state.ContainerGroupId = types.StringNull()
	state.SnapshotId = types.StringNull()
	state.FlashSnapshotId = types.StringNull()
	return &state
}

func dataCacheStateFromObject(ctx context.Context, object map[string]interface{}, prior *dataCacheResourceModel, id, regionId string) (*dataCacheResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	state := *prior
	state.Id = types.StringValue(id)
	region := dataCacheObjectString(object, "RegionId")
	if region == "" {
		region = regionId
	}
	state.RegionId = types.StringValue(region)
	state.Name = dataCacheStringState(dataCacheObjectString(object, "Name"), prior.Name)
	state.Bucket = dataCacheStringState(dataCacheObjectString(object, "Bucket"), prior.Bucket)
	state.Path = dataCacheStringState(dataCacheObjectString(object, "Path"), prior.Path)
	state.Size = dataCacheInt64State(object, "Size", prior.Size)
	state.RetentionDays = dataCacheKnownInt64(prior.RetentionDays)
	state.SecurityGroupId = dataCacheKnownString(prior.SecurityGroupId)
	state.VSwitchId = dataCacheKnownString(prior.VSwitchId)
	state.EipInstanceId = dataCacheKnownString(prior.EipInstanceId)
	state.ResourceGroupId = dataCacheStringState(dataCacheObjectString(object, "ResourceGroupId"), prior.ResourceGroupId)
	state.Status = types.StringValue(dataCacheObjectString(object, "Status"))
	state.Progress = types.StringValue(dataCacheObjectString(object, "Progress"))
	state.CreateTime = types.StringValue(dataCacheObjectString(object, "CreationTime"))
	state.ExpireDateTime = types.StringValue(dataCacheObjectString(object, "ExpireDateTime"))
	state.LastMatchedTime = types.StringValue(dataCacheObjectString(object, "LastMatchedTime"))
	state.ContainerGroupId = types.StringValue(dataCacheObjectString(object, "ContainerGroupId"))
	state.SnapshotId = types.StringValue(dataCacheObjectString(object, "SnapshotId"))
	state.FlashSnapshotId = types.StringValue(dataCacheObjectString(object, "FlashSnapshotId"))

	dataSourceState, dsDiags := dataCacheDataSourceState(ctx, object, prior.DataSource)
	diags.Append(dsDiags...)
	state.DataSource = dataSourceState
	tags, tagDiags := dataCacheMapState(ctx, dataCacheTagsFromObject(object), prior.Tags)
	diags.Append(tagDiags...)
	state.Tags = tags
	return &state, diags
}

func dataCacheOptionMasked(key, value string) bool {
	switch key {
	case "accessToken", "akId", "akSecret":
		return value != "" && strings.Trim(value, "*") == ""
	default:
		return false
	}
}

func dataCacheOptionValuesEqual(dsType, key, prior, remote string) bool {
	if strings.EqualFold(dsType, "OSS") && key == "path" {
		return strings.Trim(prior, "/") == strings.Trim(remote, "/")
	}
	if key == "repoSource" {
		return strings.EqualFold(prior, remote)
	}
	return prior == remote
}

func dataCacheDataSourceTypeEqual(left, right string) bool {
	return strings.EqualFold(left, right)
}

func dataCacheDataSourceState(ctx context.Context, object map[string]interface{}, prior types.List) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	priorType, priorOptions, priorDiags := dataCacheDataSourceFromList(ctx, prior)
	diags.Append(priorDiags...)
	if diags.HasError() {
		return types.ListNull(dataCacheDataSourceObjectType), diags
	}
	dsType, options, err := dataCacheTypeAndOptions(object)
	if err != nil {
		diags.AddError("Reading DataSource from DescribeDataCaches response", err.Error())
		return types.ListNull(dataCacheDataSourceObjectType), diags
	}
	if dsType == "" && len(options) == 0 {
		if prior.IsNull() || prior.IsUnknown() {
			return types.ListNull(dataCacheDataSourceObjectType), diags
		}
		return prior, diags
	}
	if dsType == "" {
		dsType = priorType
	} else if priorType != "" && dataCacheDataSourceTypeEqual(priorType, dsType) {
		dsType = priorType
	}
	mergedOptions := make(map[string]string, len(priorOptions)+len(options))
	for key, value := range priorOptions {
		mergedOptions[key] = value
	}
	for key, value := range options {
		if dataCacheOptionMasked(key, value) {
			if priorValue, ok := priorOptions[key]; ok {
				mergedOptions[key] = priorValue
				continue
			}
		}
		if priorValue, ok := priorOptions[key]; ok && dataCacheOptionValuesEqual(dsType, key, priorValue, value) {
			continue
		}
		mergedOptions[key] = value
	}
	optionsValue, optionDiags := types.MapValueFrom(ctx, types.StringType, mergedOptions)
	diags.Append(optionDiags...)
	if diags.HasError() {
		return types.ListNull(dataCacheDataSourceObjectType), diags
	}
	objectValue := types.ObjectValueMust(dataCacheDataSourceAttrTypes, map[string]attr.Value{
		"type":    types.StringValue(dsType),
		"options": optionsValue,
	})
	listValue, listDiags := types.ListValue(dataCacheDataSourceObjectType, []attr.Value{objectValue})
	diags.Append(listDiags...)
	if diags.HasError() {
		return types.ListNull(dataCacheDataSourceObjectType), diags
	}
	return listValue, diags
}

func dataCacheStringState(value string, prior types.String) types.String {
	if value == "" {
		if prior.IsNull() || prior.IsUnknown() {
			return types.StringNull()
		}
		return prior
	}
	return types.StringValue(value)
}

func dataCacheInt64State(object map[string]interface{}, key string, prior types.Int64) types.Int64 {
	raw, ok := object[key]
	if !ok || raw == nil {
		if prior.IsNull() || prior.IsUnknown() {
			return types.Int64Null()
		}
		return prior
	}
	return types.Int64Value(dataCacheObjectInt64(object, key))
}

func dataCacheMapState(ctx context.Context, tags map[string]string, prior types.Map) (types.Map, diag.Diagnostics) {
	if len(tags) == 0 && (prior.IsNull() || prior.IsUnknown() || len(prior.Elements()) > 0) {
		return types.MapNull(types.StringType), nil
	}
	return types.MapValueFrom(ctx, types.StringType, tags)
}

func dataCacheKnownString(value types.String) types.String {
	if value.IsUnknown() {
		return types.StringNull()
	}
	return value
}

func dataCacheKnownInt64(value types.Int64) types.Int64 {
	if value.IsUnknown() {
		return types.Int64Null()
	}
	return value
}

func dataCacheKnownList(value types.List, elementType attr.Type) types.List {
	if value.IsUnknown() {
		return types.ListNull(elementType)
	}
	return value
}

func dataCacheKnownMap(value types.Map) types.Map {
	if value.IsUnknown() {
		return types.MapNull(types.StringType)
	}
	return value
}
