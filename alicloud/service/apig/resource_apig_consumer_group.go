package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	consumerGroupTypeName = "alicloud_apig_consumer_group"
	// consumerGroupTimeout replaces the SDKv2 resource-level create/update/delete
	// default timeouts (5 minutes each); terraform-plugin-framework does not
	// support user-configurable resource timeouts yet.
	consumerGroupTimeout = 5 * time.Minute
)

var (
	_ resource.Resource                = &consumerGroupResource{}
	_ resource.ResourceWithImportState = &consumerGroupResource{}
)

// NewConsumerGroupResource is referenced from the ServicePackage registration.
func NewConsumerGroupResource() resource.Resource {
	return &consumerGroupResource{}
}

type consumerGroupResource struct {
	fwadapt.ResourceBase
}

type consumerGroupResourceModel struct {
	Id              types.String `tfsdk:"id"`
	ConsumerGroupId types.String `tfsdk:"consumer_group_id"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	GatewayType     types.String `tfsdk:"gateway_type"`
	ConsumerCount   types.Int64  `tfsdk:"consumer_count"`
	CreateTimestamp types.Int64  `tfsdk:"create_timestamp"`
	UpdateTimestamp types.Int64  `tfsdk:"update_timestamp"`
}

func (r *consumerGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = consumerGroupTypeName
}

func (r *consumerGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an API Gateway (APIG) Consumer Group resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the Consumer Group. The value is the consumer group ID.",
			},
			"consumer_group_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The consumer group ID.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The consumer group name.",
			},
			"description": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The consumer group description. Once set it cannot be cleared: " +
					"removing the attribute from the configuration keeps the current " +
					"remote value.",
			},
			"gateway_type": schema.StringAttribute{
				Required: true,
				Description: "The type of the gateway. Valid values: `API`, `AI`. " +
					"Changes to this field trigger replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"consumer_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of consumers in the consumer group.",
			},
			"create_timestamp": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation timestamp of the consumer group, in milliseconds.",
			},
			"update_timestamp": schema.Int64Attribute{
				Computed:    true,
				Description: "The update timestamp of the consumer group, in milliseconds.",
			},
		},
	}
}

func (r *consumerGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan consumerGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]interface{}{
		"name": plan.Name.ValueString(),
	}
	if !plan.Description.IsNull() && plan.Description.ValueString() != "" {
		body["description"] = plan.Description.ValueString()
	}
	if !plan.GatewayType.IsNull() && plan.GatewayType.ValueString() != "" {
		body["gatewayType"] = plan.GatewayType.ValueString()
	}

	action := "/v1/consumer-groups"
	// RetryWithPolicy runs the closure synchronously and returns the response
	// of the last attempt, so no shared mutable variable is involved.
	// CreateConsumerGroup is a POST without a client token, so the
	// non-idempotent write policy is used: only pre-execution throttling
	// rejections are retried, and transport/5xx failures fail immediately
	// rather than risking a duplicate consumer group.
	response, err := helper.RetryWithPolicy(ctx, consumerGroupTimeout, consumerGroupCreatePolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, consumerGroupTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	rawId, err := jsonpath.Get("$.data.consumerGroupId", response)
	id := ""
	if err == nil {
		id = fmt.Sprint(rawId)
	}
	// fmt.Sprint renders a missing id as "<nil>" or ""; both mean the create
	// response drifted from the contract and the id must not enter state
	// unchecked. The group still exists remotely, so its ID is recovered from
	// ListConsumerGroups by name: the created consumer group then stays
	// managed by this resource (deletable, not re-created on the next apply)
	// instead of being orphaned.
	if err != nil || id == "" || id == "<nil>" {
		recovered, recoverErr := r.recoverConsumerGroupIdByName(ctx, plan.Name.ValueString(), plan.GatewayType.ValueString())
		if recoverErr == nil && recovered != "" {
			resp.Diagnostics.Append(diag.NewWarningDiagnostic(
				fmt.Sprintf("Creating %s: recovering the consumer group ID", consumerGroupTypeName),
				fmt.Sprintf("The CreateConsumerGroup response carried no usable consumerGroupId (got %v); the ID %q was recovered from ListConsumerGroups by name, so the created consumer group stays managed by this resource.", rawId, recovered),
			))
			id = recovered
		} else {
			if recoverErr != nil {
				logs.AddDebug("recovering the consumer group id", nil, map[string]interface{}{"error": recoverErr.Error()})
			}
			// The created group could not be identified: the raw response is
			// part of the diagnostic so the operator can locate and remove
			// the orphaned consumer group manually.
			if err == nil {
				err = fmt.Errorf("consumerGroupId is missing in the CreateConsumerGroup response, got %v", rawId)
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reading $.data.consumerGroupId", consumerGroupTypeName),
				errs.WrapErrorf(err, errs.FailedGetAttributeMsg, consumerGroupTypeName, "$.data.consumerGroupId", response).Error(),
			)
			return
		}
	}

	object, err := r.describeConsumerGroup(ctx, id)
	if err != nil {
		// Keep the created ID in state so the group stays trackable even when
		// the read-back fails; Terraform marks the resource as tainted.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling GetConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := consumerGroupState(object, id, &plan)
	if diags.HasError() {
		// Keep the created ID in state so the group stays trackable when the
		// read-back does not satisfy the model contract; Terraform marks the
		// resource as tainted.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	}
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state consumerGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	object, err := r.describeConsumerGroup(ctx, id)
	if err != nil {
		if consumerGroupIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Build and validate the complete model before writing state: a
	// contract-drifted response must fail the refresh instead of replacing the
	// configured ForceNew values with empty ones.
	model, diags := consumerGroupState(object, id, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan consumerGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state consumerGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()

	body := map[string]interface{}{
		"name": plan.Name.ValueString(),
	}
	if !plan.Description.IsNull() && plan.Description.ValueString() != "" {
		body["description"] = plan.Description.ValueString()
	}

	action := fmt.Sprintf("/v1/consumer-groups/%s", id)
	// UpdateConsumerGroup is idempotent, so the default write policy applies
	// and the SDK autoRetry stays off: the policy — not the SDK — owns the
	// retry decision.
	response, err := helper.RetryWithPolicy(ctx, consumerGroupTimeout, consumerGroupWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPut("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err := r.describeConsumerGroup(ctx, id)
	if err != nil {
		if consumerGroupIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling GetConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := consumerGroupState(object, id, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state consumerGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()

	action := fmt.Sprintf("/v1/consumer-groups/%s", id)
	// DeleteConsumerGroup is idempotent; a NotFound verdict means the group
	// is already gone, so the closure maps it to success and the delete
	// finishes without dispatching further requests.
	response, err := helper.RetryWithPolicy(ctx, consumerGroupTimeout, consumerGroupWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		resp, callErr := r.Meta().RoaDelete("APIG", "2024-03-27", action, map[string]*string{}, nil, nil, false)
		if consumerGroupIsNotFound(callErr) {
			// The consumer group is already gone: treat the delete as done.
			return resp, nil
		}
		return resp, callErr
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if consumerGroupIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *consumerGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// describeConsumerGroup calls GetConsumerGroup and returns the object under
// $.data. It is shared by Create/Read/Update read-backs.
func (r *consumerGroupResource) describeConsumerGroup(ctx context.Context, id string) (map[string]interface{}, error) {
	action := fmt.Sprintf("/v1/consumer-groups/%s", id)
	// The read dispatches through RoaGetNoRetry so the shared read policy —
	// not the SDK — owns the retry decision; a NotFound verdict is terminal
	// and is returned to the caller for the not-found mapping.
	response, err := helper.RetryWithPolicy(ctx, consumerGroupTimeout, consumerGroupReadPolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		return nil, err
	}

	object, err := jsonpath.Get("$.data", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}
	item, ok := object.(map[string]interface{})
	if !ok || len(item) == 0 {
		// The service answers 200 with a missing or empty $.data envelope for
		// deleted groups; map that to NotFound so Read removes the resource
		// from state instead of failing the refresh permanently.
		return nil, errs.GetNotFoundErrorFromString(fmt.Sprintf("Consumer group %s is not found", id))
	}
	return item, nil
}

// recoverConsumerGroupIdByName recovers the ID of a consumer group whose
// CreateConsumerGroup response drifted from the contract and carried no
// usable consumerGroupId. The group already exists remotely, so the single
// ListConsumerGroups page is scoped by nameLike and the exact plan
// gatewayType, and an exact-name match identifies the group; that ID keeps
// the created consumer group managed by this resource (deletable, not
// re-created) instead of orphaning it.
func (r *consumerGroupResource) recoverConsumerGroupIdByName(ctx context.Context, name, gatewayType string) (string, error) {
	if name == "" || gatewayType == "" {
		return "", fmt.Errorf("cannot recover the consumer group ID without a name and gateway type, got name %q gatewayType %q", name, gatewayType)
	}
	action := "/v1/consumer-groups"
	query := map[string]*string{
		"pageSize":    helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
		"pageNumber":  helper.StringPointer("1"),
		"nameLike":    helper.StringPointer(name),
		"gatewayType": helper.StringPointer(gatewayType),
	}
	response, err := helper.RetryWithPolicy(ctx, consumerGroupTimeout, consumerGroupReadPolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
	})
	logs.AddDebug(action, response, query)
	if err != nil {
		return "", errs.WrapErrorf(err, errs.DefaultErrorMsg, name, action, errs.AlibabaCloudSdkGoERROR)
	}

	rawItems, err := jsonpath.Get("$.data.items[*]", response)
	if err != nil {
		return "", errs.WrapErrorf(err, errs.FailedGetAttributeMsg, name, "$.data.items[*]", response)
	}
	// ConvertToInterfaceArray guards the response shape instead of a bare
	// type assertion, so an unexpected payload cannot panic the provider.
	items := convert.ConvertToInterfaceArray(rawItems)
	for _, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		itemName, _ := object["name"].(string)
		if itemName != name {
			// nameLike is a fuzzy filter; only an exact match identifies the
			// group that CreateConsumerGroup just created.
			continue
		}
		if id := fmt.Sprint(object["consumerGroupId"]); id != "" && id != "<nil>" {
			return id, nil
		}
	}
	return "", fmt.Errorf("no consumer group named %q of gateway type %q is visible to ListConsumerGroups", name, gatewayType)
}

// consumerGroupIsNotFound matches the documented deletion error code and the
// generic SDK 404 detection.
func consumerGroupIsNotFound(err error) bool {
	return errs.IsExpectedErrors(err, []string{"NotFound.ConsumerGroupNotFound"}) || errs.NotFoundError(err)
}

// consumerGroupCreatePolicy guards CreateConsumerGroup, a POST without a
// client token: only pre-execution throttling rejections are retried;
// transport and 5xx failures fail immediately so a retried create cannot
// duplicate the consumer group.
var consumerGroupCreatePolicy = helper.NonIdempotentWritePolicy()

// consumerGroupWritePolicy is the retry policy of the idempotent consumer
// group write calls (UpdateConsumerGroup and DeleteConsumerGroup).
var consumerGroupWritePolicy = helper.DefaultWritePolicy()

// consumerGroupReadPolicy is the retry policy of the consumer group read
// calls (GetConsumerGroup read-backs and the ListConsumerGroups walk).
var consumerGroupReadPolicy = helper.DefaultReadPolicy()

// consumerGroupState maps the GetConsumerGroup response to the resource model.
// Optional attributes configured with an empty value are preserved because
// CreateConsumerGroup and UpdateConsumerGroup omit them when empty and the
// service keeps the existing description; normalizing them to the retained
// remote value would fail the apply with an inconsistent state.
func consumerGroupState(object map[string]interface{}, id string, source *consumerGroupResourceModel) (consumerGroupResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	name, ok := object["name"].(string)
	if !ok || name == "" {
		return consumerGroupResourceModel{}, append(diags, consumerGroupErrorDiagf(
			"name is required in the GetConsumerGroup response, got %T %v", object["name"], object["name"]))
	}

	model := consumerGroupResourceModel{
		Id:              types.StringValue(id),
		ConsumerGroupId: types.StringValue(id),
		Name:            types.StringValue(name),
		Description:     consumerGroupString(object["description"]),
		GatewayType:     consumerGroupString(object["gatewayType"]),
	}
	// gateway_type is Required and forces replacement: a response that omits
	// gatewayType must fail the refresh instead of backfilling null, which
	// would force a replacement on every plan. The error paths of the callers
	// (Read/Update) return before State.Set, so the state — which always
	// carries the configured ForceNew value — is left untouched; Create keeps
	// the ID in state and taints the resource instead.
	if model.GatewayType.IsNull() {
		return consumerGroupResourceModel{}, append(diags, consumerGroupErrorDiagf(
			"gatewayType is missing in the GetConsumerGroup response; the ForceNew value is retained (state not refreshed) to avoid a persistent forced replacement"))
	}
	// An explicitly configured empty description cannot clear the remote
	// value: the update request omits the field and the service keeps the
	// previous description. Preserve the configured empty value so the state
	// matches the plan and no permanent diff is reported. Unknown values
	// (attribute omitted on create, Optional+Computed planning) must fall
	// through to the server value instead of being written back into state.
	if source != nil && !source.Description.IsNull() && !source.Description.IsUnknown() && source.Description.ValueString() == "" {
		model.Description = source.Description
	}

	consumerCount, d := consumerGroupInt64(object["consumerCount"], "consumerCount")
	diags = append(diags, d...)
	model.ConsumerCount = consumerCount
	createTimestamp, d := consumerGroupInt64(object["createTimestamp"], "createTimestamp")
	diags = append(diags, d...)
	model.CreateTimestamp = createTimestamp
	updateTimestamp, d := consumerGroupInt64(object["updateTimestamp"], "updateTimestamp")
	diags = append(diags, d...)
	model.UpdateTimestamp = updateTimestamp

	return model, diags
}

// consumerGroupErrorDiagf builds a validation diagnostic for contract-drifted
// GetConsumerGroup responses.
func consumerGroupErrorDiagf(format string, args ...interface{}) diag.Diagnostic {
	return diag.NewErrorDiagnostic(
		fmt.Sprintf("Reading %s response", consumerGroupTypeName),
		fmt.Sprintf(format, args...),
	)
}

func consumerGroupString(raw interface{}) types.String {
	if v, ok := raw.(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// consumerGroupInt64 accepts the json.Number encoding used by the ROA client.
func consumerGroupInt64(raw interface{}, field string) (types.Int64, diag.Diagnostics) {
	switch v := raw.(type) {
	case nil:
		return types.Int64Null(), nil
	case json.Number:
		parsed, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return types.Int64Null(), append(diag.Diagnostics{}, consumerGroupErrorDiagf("%s is not a valid int64: %v", field, raw))
		}
		return types.Int64Value(parsed), nil
	case float64:
		return types.Int64Value(int64(v)), nil
	default:
		return types.Int64Null(), append(diag.Diagnostics{}, consumerGroupErrorDiagf("%s has unexpected type %T", field, raw))
	}
}
