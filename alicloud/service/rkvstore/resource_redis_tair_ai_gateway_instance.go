package rkvstore

import (
	"context"
	"fmt"
	"sort"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	tairAIGatewayInstanceTypeName = "alicloud_redis_tair_ai_gateway_instance"
	// tairAIGatewayInstanceTimeout bounds create/delete when the configuration carries no
	// timeouts block; a configured timeouts block overrides it.
	tairAIGatewayInstanceTimeout = tairAIGatewayWriteTimeout
)

var (
	_ resource.Resource                = &tairAIGatewayInstanceResource{}
	_ resource.ResourceWithImportState = &tairAIGatewayInstanceResource{}
)

func NewRedisTairAIGatewayInstanceResource() resource.Resource {
	return &tairAIGatewayInstanceResource{}
}

type tairAIGatewayInstanceResource struct {
	fwadapt.ResourceBase
}

type tairAIGatewayInstanceResourceModel struct {
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
	Id              types.String   `tfsdk:"id"`
	GatewayName     types.String   `tfsdk:"gateway_name"`
	GatewayType     types.String   `tfsdk:"gateway_type"`
	PluginType      types.String   `tfsdk:"plugin_type"`
	PluginParams    types.String   `tfsdk:"plugin_params"`
	ZoneId          types.String   `tfsdk:"zone_id"`
	VpcId           types.String   `tfsdk:"vpc_id"`
	VSwitchId       types.String   `tfsdk:"v_switch_id"`
	ChargeType      types.String   `tfsdk:"charge_type"`
	Period          types.Int64    `tfsdk:"period"`
	AutoPay         types.Bool     `tfsdk:"auto_pay"`
	AutoRenew       types.Bool     `tfsdk:"auto_renew"`
	AutoRenewPeriod types.String   `tfsdk:"auto_renew_period"`
	ResourceGroupId types.String   `tfsdk:"resource_group_id"`
	BusinessInfo    types.String   `tfsdk:"business_info"`
	CouponNo        types.String   `tfsdk:"coupon_no"`
	AutoUseCoupon   types.Bool     `tfsdk:"auto_use_coupon"`
	DryRun          types.Bool     `tfsdk:"dry_run"`
	Tags            types.Map      `tfsdk:"tags"`
	// computed from DescribeTairAIGatewayInstanceAttribute
	RegionId         types.String `tfsdk:"region_id"`
	InstanceId       types.String `tfsdk:"instance_id"`
	InstanceName     types.String `tfsdk:"instance_name"`
	Status           types.String `tfsdk:"status"`
	CreateTime       types.String `tfsdk:"create_time"`
	ConnectionString types.String `tfsdk:"connection_string"`
	ApiKey           types.String `tfsdk:"api_key"`
}

// The model contract for the Tair AI gateway exposes no in-place update: the create-only
// parameters (ModifyTairAIGatewayParameter updates gateway parameters, not the deployment
// attributes modeled here) mean every writable attribute forces replacement.
func (r *tairAIGatewayInstanceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = tairAIGatewayInstanceTypeName
}

func (r *tairAIGatewayInstanceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Redis Tair AI gateway instance.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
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
			"gateway_name": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The name of the Tair AI gateway. If it is not set, the instance ID is used as the name.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"gateway_type": schema.StringAttribute{
				// Optional instead of Required: the describe response never returns the
				// specification, so a Required attribute cannot be restored by an import or
				// generated configuration. The server still rejects an unset create with
				// MissingParameter, which is the same contract the API metadata declares
				// (GatewayType carries no required flag).
				Optional:      true,
				Description:   "The specification of the Tair AI gateway, for example aigw.std.2. The server rejects the create request with a MissingParameter error when it is not set.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"plugin_type": schema.StringAttribute{
				Optional:      true,
				Description:   "The type of the plugin carried by the Tair AI gateway.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"plugin_params": schema.StringAttribute{
				Optional:      true,
				Description:   "The parameters of the plugin carried by the Tair AI gateway, serialized as a JSON string.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"zone_id": schema.StringAttribute{
				Required:      true,
				Description:   "The ID of the zone in which to create the Tair AI gateway instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"vpc_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The ID of the VPC in which to create the Tair AI gateway instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"v_switch_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The ID of the vSwitch in which to create the Tair AI gateway instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"charge_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The billing method of the Tair AI gateway instance. Valid values: `PrePaid`, `PostPaid`.",
				Validators: []validator.String{
					stringvalidator.OneOf("PrePaid", "PostPaid"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"period": schema.Int64Attribute{
				Optional:      true,
				Description:   "The subscription period, in months, of the prepaid Tair AI gateway instance.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"auto_pay": schema.BoolAttribute{
				Optional:      true,
				Description:   "Whether to pay automatically for a prepaid instance. Set it to `true` to enable automatic payment.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"auto_renew": schema.BoolAttribute{
				Optional:      true,
				Description:   "Whether to enable auto renewal for a prepaid instance.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"auto_renew_period": schema.StringAttribute{
				Optional:      true,
				Description:   "The auto renewal period, in months, of a prepaid instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The ID of the resource group to which the Tair AI gateway instance belongs.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"business_info": schema.StringAttribute{
				Optional:      true,
				Description:   "The business information of the order, reserved for internal activities.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"coupon_no": schema.StringAttribute{
				Optional:      true,
				Description:   "The coupon number used to pay for a prepaid instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"auto_use_coupon": schema.BoolAttribute{
				Optional:      true,
				Description:   "Whether to use the available coupon automatically for a prepaid instance.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"dry_run": schema.BoolAttribute{
				Optional: true,
				Description: "Whether to validate the request without creating the instance. Only " +
					"false is usable in a managed resource: a dry-run request never creates the " +
					"instance, so the apply would always fail.",
				Validators:    []validator.Bool{boolvalidator.Equals(false)},
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "The tags of the Tair AI gateway instance.",
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
			},
			"region_id": schema.StringAttribute{
				Computed:      true,
				Description:   "The region ID of the Tair AI gateway instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"instance_id": schema.StringAttribute{
				Computed:      true,
				Description:   "The ID of the Tair AI gateway instance, same as the resource ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"instance_name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the Tair AI gateway instance.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the Tair AI gateway instance.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the Tair AI gateway instance.",
			},
			"connection_string": schema.StringAttribute{
				Computed:    true,
				Description: "The connection string of the Tair AI gateway instance.",
			},
			"api_key": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The API key of the Tair AI gateway instance.",
			},
		},
	}
}

// tairAIGatewayInstanceCreateRequest builds the CreateTairAIGatewayInstance body from the
// configuration. The ClientToken is created once here so every retry of the same logical create
// reuses the same token. Only configured values are sent; Optional+Computed attributes are read
// from the configuration so a replacement does not replay values carried from the prior state.
func tairAIGatewayInstanceCreateRequest(config tairAIGatewayInstanceResourceModel, tags map[string]string, regionId string) map[string]interface{} {
	action := "CreateTairAIGatewayInstance"
	request := map[string]interface{}{
		"ZoneId":   config.ZoneId.ValueString(),
		"RegionId": regionId,
		// helper.BuildClientToken keeps one token per logical create.
		"ClientToken": helper.BuildClientToken(action),
	}
	setRequestString(request, "GatewayName", config.GatewayName)
	setRequestString(request, "GatewayType", config.GatewayType)
	setRequestString(request, "PluginType", config.PluginType)
	setRequestString(request, "PluginParams", config.PluginParams)
	setRequestString(request, "VpcId", config.VpcId)
	setRequestString(request, "VSwitchId", config.VSwitchId)
	setRequestString(request, "ChargeType", config.ChargeType)
	setRequestString(request, "AutoRenewPeriod", config.AutoRenewPeriod)
	setRequestString(request, "ResourceGroupId", config.ResourceGroupId)
	setRequestString(request, "BusinessInfo", config.BusinessInfo)
	setRequestString(request, "CouponNo", config.CouponNo)
	if !config.Period.IsNull() && !config.Period.IsUnknown() {
		request["Period"] = config.Period.ValueInt64()
	}
	setRequestBool(request, "AutoPay", config.AutoPay)
	setRequestBool(request, "AutoRenew", config.AutoRenew)
	setRequestBool(request, "AutoUseCoupon", config.AutoUseCoupon)
	setRequestBool(request, "DryRun", config.DryRun)
	keys := make([]string, 0, len(tags))
	for k := range tags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i, k := range keys {
		request[fmt.Sprintf("Tag.%d.Key", i+1)] = k
		request[fmt.Sprintf("Tag.%d.Value", i+1)] = tags[k]
	}
	return request
}

// setRequestString copies a configured string attribute into the request map; null and unknown
// values are omitted so the service applies its own defaults.
func setRequestString(request map[string]interface{}, key string, value types.String) {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		request[key] = value.ValueString()
	}
}

// setRequestBool copies a configured bool attribute into the request map as the RPC string form.
func setRequestBool(request map[string]interface{}, key string, value types.Bool) {
	if !value.IsNull() && !value.IsUnknown() {
		if value.ValueBool() {
			request[key] = "true"
		} else {
			request[key] = "false"
		}
	}
}

func (r *tairAIGatewayInstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan tairAIGatewayInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, tairAIGatewayInstanceTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// Build the create request from the configuration, not the plan: Optional+Computed values
	// carry prior state during a replacement, so an attribute the user omitted would otherwise
	// be replayed onto the new instance.
	var config tairAIGatewayInstanceResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tags := make(map[string]string)
	if !config.Tags.IsNull() && !config.Tags.IsUnknown() {
		resp.Diagnostics.Append(config.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	client := r.Meta()
	redisService := NewRedisServiceV2(client)
	response, err := redisService.CreateTairAIGatewayInstance(opCtx, tairAIGatewayInstanceCreateRequest(config, tags, client.RegionId))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateTairAIGatewayInstance", tairAIGatewayInstanceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, tairAIGatewayInstanceTypeName, "CreateTairAIGatewayInstance", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	instanceId, ok := response["InstanceId"].(string)
	if !ok || instanceId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: CreateTairAIGatewayInstance returned no InstanceId", tairAIGatewayInstanceTypeName),
			"The response did not contain a non-empty string InstanceId, so the created instance cannot be tracked.",
		)
		return
	}
	id := instanceId
	// Persist the ID as soon as it is validated, before the status wait and the response mapping.
	// Every later failure path must leave the created instance trackable so it can be imported or
	// deleted; Terraform marks the resource as tainted when Create returns an error with an ID.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The operation mapping declares no statusDefinition for the Tair AI gateway; the R-kvstore
	// family reports the serving state of a healthy instance as "Normal", so the create wait
	// targets it and any other reachable status surfaces through the wait timeout message.
	if _, waitErr := redisService.TairAIGatewayInstanceWaitForState(opCtx, id, []string{"Normal"}, []string{}, operationTimeout); waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the instance to become Normal", tairAIGatewayInstanceTypeName),
			errs.WrapErrorf(waitErr, errs.IdMsg, id).Error(),
		)
		return
	}

	object, err := redisService.DescribeTairAIGatewayInstance(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling DescribeTairAIGatewayInstanceAttribute", tairAIGatewayInstanceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeTairAIGatewayInstanceAttribute", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, diags := tairAIGatewayInstanceState(ctx, object, tags)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The describe response never returns the write-only attributes, so they are copied from
	// the plan; otherwise the final state would drop a configured value and Terraform would
	// report "Provider produced inconsistent result after apply".
	tairAIGatewayMergeConfigured(&model, plan)
	// tags is Optional+Computed: a configured value (including an explicit empty map) must land
	// in the final state exactly as planned, so the server echo is not trusted; with the
	// attribute unset the plan value is unknown and the response tags written above stand.
	switch {
	case plan.Tags.IsNull():
		model.Tags = types.MapNull(types.StringType)
	case !plan.Tags.IsUnknown():
		model.Tags = plan.Tags
	}
	model.Id = types.StringValue(id)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *tairAIGatewayInstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state tairAIGatewayInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	redisService := NewRedisServiceV2(r.Meta())
	object, err := redisService.DescribeTairAIGatewayInstance(ctx, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeTairAIGatewayInstanceAttribute", tairAIGatewayInstanceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeTairAIGatewayInstanceAttribute", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	tags := make(map[string]string)
	if !state.Tags.IsNull() && !state.Tags.IsUnknown() {
		resp.Diagnostics.Append(state.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	model, diags := tairAIGatewayInstanceState(ctx, object, tags)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Same merge as in Create, with the prior state as the source: the write-only attributes
	// keep their configured values and an Optional+Computed attribute whose value the response
	// omits keeps the prior state value, so a refresh does not plan a spurious replacement.
	tairAIGatewayMergeConfigured(&model, state)
	model.Id = state.Id
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Update is required by the framework resource.Resource interface but never receives a real
// request: every writable attribute declares RequiresReplace, so Terraform plans a replacement
// instead of an update. The plan is written to state unchanged to keep the operation a semantic
// no-op.
func (r *tairAIGatewayInstanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan tairAIGatewayInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *tairAIGatewayInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state tairAIGatewayInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, tairAIGatewayInstanceTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := state.Id.ValueString()
	client := r.Meta()
	redisService := NewRedisServiceV2(client)
	request := map[string]interface{}{
		"InstanceId": id,
		"RegionId":   client.RegionId,
	}
	_, err := redisService.DeleteTairAIGatewayInstance(opCtx, request)
	if err != nil {
		// A not-found code means the instance is already gone.
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteTairAIGatewayInstance", tairAIGatewayInstanceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteTairAIGatewayInstance", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// DeleteTairAIGatewayInstance only accepts the request; the instance keeps being released
	// afterwards. Wait for it to be observably gone so Terraform does not release dependent
	// resources while the gateway still exists.
	if waitErr := redisService.TairAIGatewayInstanceWaitForDeleted(opCtx, id, operationTimeout); waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the instance to disappear", tairAIGatewayInstanceTypeName),
			errs.WrapErrorf(waitErr, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *tairAIGatewayInstanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// tairAIGatewayInstanceState maps a DescribeTairAIGatewayInstanceAttribute object to the resource
// model. The tags come from the describe response whenever it carries the Tags structure at all —
// including an empty array, so a tag removed outside Terraform surfaces as drift instead of being
// masked by the caller's fallback; the caller-supplied tags only cover a response without the
// Tags structure.
func tairAIGatewayInstanceState(ctx context.Context, object map[string]interface{}, tags map[string]string) (tairAIGatewayInstanceResourceModel, diag.Diagnostics) {
	if _, carriesTags := object["Tags"].(map[string]interface{}); carriesTags {
		tags = tairAIGatewayTagsFromAPI(object)
	}
	var diags diag.Diagnostics
	model := tairAIGatewayInstanceResourceModel{
		Id:               tairAIGatewayString(object["InstanceId"]),
		InstanceId:       tairAIGatewayString(object["InstanceId"]),
		GatewayName:      tairAIGatewayString(object["InstanceName"]),
		InstanceName:     tairAIGatewayString(object["InstanceName"]),
		Status:           tairAIGatewayString(object["InstanceStatus"]),
		RegionId:         tairAIGatewayString(object["RegionId"]),
		ZoneId:           tairAIGatewayString(object["ZoneId"]),
		VpcId:            tairAIGatewayString(object["VpcId"]),
		VSwitchId:        tairAIGatewayString(object["VSwitchId"]),
		ChargeType:       tairAIGatewayString(object["ChargeType"]),
		ResourceGroupId:  tairAIGatewayString(object["ResourceGroupId"]),
		CreateTime:       tairAIGatewayString(object["CreateTime"]),
		ConnectionString: tairAIGatewayString(object["ConnectionString"]),
		ApiKey:           tairAIGatewayString(object["ApiKey"]),
	}
	if len(tags) > 0 {
		tagsMap, d := types.MapValueFrom(ctx, types.StringType, tags)
		diags.Append(d...)
		model.Tags = tagsMap
	} else {
		model.Tags = types.MapNull(types.StringType)
	}
	return model, diags
}

// tairAIGatewayMergeConfigured copies the write-only attributes from src into the response-mapped
// model: the describe response never returns gateway_type, plugin_type, plugin_params, period,
// auto_pay, auto_renew, auto_renew_period, business_info, coupon_no, auto_use_coupon or dry_run,
// so without this copy the final state would drop a configured value (Terraform then reports
// "Provider produced inconsistent result after apply" and every refresh plans a replacement). src
// is the plan in Create and the prior state in Read. The Optional+Computed attributes keep the
// response value and only fall back to the src value when the response carries none.
func tairAIGatewayMergeConfigured(dst *tairAIGatewayInstanceResourceModel, src tairAIGatewayInstanceResourceModel) {
	dst.GatewayType = src.GatewayType
	dst.PluginType = src.PluginType
	dst.PluginParams = src.PluginParams
	dst.Period = src.Period
	dst.AutoPay = src.AutoPay
	dst.AutoRenew = src.AutoRenew
	dst.AutoRenewPeriod = src.AutoRenewPeriod
	dst.BusinessInfo = src.BusinessInfo
	dst.CouponNo = src.CouponNo
	dst.AutoUseCoupon = src.AutoUseCoupon
	dst.DryRun = src.DryRun
	tairAIGatewayFallbackString(&dst.GatewayName, src.GatewayName)
	tairAIGatewayFallbackString(&dst.VpcId, src.VpcId)
	tairAIGatewayFallbackString(&dst.VSwitchId, src.VSwitchId)
	tairAIGatewayFallbackString(&dst.ChargeType, src.ChargeType)
	tairAIGatewayFallbackString(&dst.ResourceGroupId, src.ResourceGroupId)
}

// tairAIGatewayFallbackString keeps the response-mapped value and only replaces a null or unknown
// one with the configured value carried by src.
func tairAIGatewayFallbackString(dst *types.String, src types.String) {
	if (dst.IsNull() || dst.IsUnknown()) && !src.IsNull() && !src.IsUnknown() {
		*dst = src
	}
}

// tairAIGatewayString maps a response value to a types.String, treating nil and empty values as
// null so a missing optional field does not overwrite configured state.
func tairAIGatewayString(raw interface{}) types.String {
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
