package polardb

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"math"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	licenseOrderTypeName = "alicloud_polardb_license_order"
	// licenseOrderOperationTimeout bounds one Create or Read operation. All
	// RPCs of the operation share this budget instead of taking a full timeout
	// each.
	licenseOrderOperationTimeout = 5 * time.Minute
	// licenseOrderNotFoundCode is the code the service really answers for a
	// missing order (measured 2026-11-27 and 2026-12-23 by calling
	// DescribeLicenseOrderDetails with a nonexistent order id). The CloudSpec
	// model declared InvalidAliyunOrderId.NotFound, which the service does not
	// return.
	licenseOrderNotFoundCode = "InvalidLicenseOrderId.NotFound"
)

var (
	_ resource.Resource                = &licenseOrderResource{}
	_ resource.ResourceWithImportState = &licenseOrderResource{}
)

func NewLicenseOrderResource() resource.Resource {
	return &licenseOrderResource{}
}

type licenseOrderResource struct {
	fwadapt.ResourceBase
}

type licenseOrderResourceModel struct {
	Id                         types.String `tfsdk:"id"`
	Engine                     types.String `tfsdk:"engine"`
	VirtualOrderId             types.String `tfsdk:"virtual_order_id"`
	PackageType                types.String `tfsdk:"package_type"`
	PackageValidity            types.String `tfsdk:"package_validity"`
	PurchaseChannel            types.String `tfsdk:"purchase_channel"`
	ActivatedCodeCount         types.Int64  `tfsdk:"activated_code_count"`
	ActivationCodeQuota        types.Int64  `tfsdk:"activation_code_quota"`
	AllowEmptySystemIdentifier types.Bool   `tfsdk:"allow_empty_system_identifier"`
	IsVirtualOrder             types.Bool   `tfsdk:"is_virtual_order"`
	IsVirtualOrderFrozen       types.Bool   `tfsdk:"is_virtual_order_frozen"`
	GmtCreated                 types.String `tfsdk:"gmt_created"`
	GmtModified                types.String `tfsdk:"gmt_modified"`
}

func (r *licenseOrderResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = licenseOrderTypeName
}

func (r *licenseOrderResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a PolarDB virtual license order. The order is free of charge and CreateOrGetVirtualLicenseOrder is idempotent per account and engine, so repeated applies reuse the existing order.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the license order. Its value is the AliyunOrderId.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"engine": schema.StringAttribute{
				Required:    true,
				Description: "The database engine of the license order. Valid values: `PG`, `Oracle` and `MySQL`. Changing this creates a new license order.",
				Validators: []validator.String{
					stringvalidator.OneOf("PG", "Oracle", "MySQL"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"virtual_order_id": schema.StringAttribute{
				Computed:    true,
				Description: "The virtual order ID. The DescribeLicenseOrderDetails response currently omits this member, so it is read from the matching DescribeLicenseOrders element and stays null when the order is absent from the list.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"package_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the license package. Valid values: `single_node_subscribe`, `single_node_long_term`, `primary_backup_subscribe`, `primary_backup_long_term` and `pre_generation_long_term`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"package_validity": schema.StringAttribute{
				Computed:    true,
				Description: "The validity period of the license package, usually `1 year` or `30 years`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"purchase_channel": schema.StringAttribute{
				Computed:    true,
				Description: "The channel through which the order was purchased. Valid values: `aliyun_market` and `aliyun_public`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"activated_code_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of activation codes generated under the order.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"activation_code_quota": schema.Int64Attribute{
				Computed:    true,
				Description: "The quota of activation codes that can be applied for under the order.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"allow_empty_system_identifier": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the order allows generating activation codes without a System Identifier.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"is_virtual_order": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the order is a virtual order. Virtual orders allow activation codes to be pre-generated.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"is_virtual_order_frozen": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the virtual order is frozen. A frozen virtual order cannot generate more activation codes.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"gmt_created": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the order was created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gmt_modified": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the order was last modified.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *licenseOrderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan licenseOrderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// CreateOrGetVirtualLicenseOrder takes Engine only and is synchronous. The
	// create uses the returned AliyunOrderId as the resource identity and then
	// reads the full state back through DescribeLicenseOrderDetails. The whole
	// operation shares one timeout budget.
	opCtx, cancel := context.WithTimeout(ctx, licenseOrderOperationTimeout)
	defer cancel()

	action := "CreateOrGetVirtualLicenseOrder"
	response, err := licenseOrderCreate(opCtx, r.Meta(), plan.Engine.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", licenseOrderTypeName, action),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, licenseOrderTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	id, err := licenseOrderIdentity(response["AliyunOrderId"])
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading $.AliyunOrderId", licenseOrderTypeName),
			errs.WrapErrorf(err, errs.FailedGetAttributeMsg, licenseOrderTypeName, "$.AliyunOrderId", response).Error(),
		)
		return
	}

	model, err := licenseOrderReadState(opCtx, r.Meta(), id)
	if err != nil {
		// Keep the created order identity in state so the order stays trackable
		// even when the read-back fails; Terraform marks the resource tainted.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling DescribeLicenseOrderDetails", licenseOrderTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Update exists because the Framework resource interface requires it. The API
// has no update operation, so every configurable argument is replacement-only
// and Terraform replaces the order instead of calling this method.
func (r *licenseOrderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan licenseOrderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *licenseOrderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state licenseOrderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, licenseOrderOperationTimeout)
	defer cancel()

	model, err := licenseOrderReadState(opCtx, r.Meta(), id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeLicenseOrderDetails", licenseOrderTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Delete is a no-op: the API has no delete operation and the order is free of
// charge, so removing the resource from Terraform leaves the order in place.
func (r *licenseOrderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

func (r *licenseOrderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// licenseOrderReadState fills the whole model from the order details and, when
// the details response omits virtual_order_id, adds it from the matching
// DescribeLicenseOrders element.
func licenseOrderReadState(ctx context.Context, client licenseOrderClient, id string) (licenseOrderResourceModel, error) {
	object, err := licenseOrderDescribeDetails(ctx, client, id)
	if err != nil {
		return licenseOrderResourceModel{}, err
	}

	model, err := licenseOrderStateFromDetails(object, id)
	if err != nil {
		return licenseOrderResourceModel{}, err
	}

	if model.VirtualOrderId.IsNull() {
		model.VirtualOrderId, err = licenseOrderVirtualOrderId(ctx, client, id)
		if err != nil {
			return licenseOrderResourceModel{}, err
		}
	}
	return model, nil
}

// licenseOrderClient is the RPC capability the license order helpers need. The
// boundary keeps the helpers callable without a full resource.
type licenseOrderClient interface {
	RpcPostWithContext(ctx context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error)
}

// licenseOrderErrorCode returns the business code of a service error. Unlike
// errs.IsExpectedErrors it performs no prefix or substring matching, so a
// shorter code such as "InvalidLicenseOrderId" is never mistaken for the
// measured missing-order code.
func licenseOrderErrorCode(err error) string {
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) && sdkErr != nil {
		return tea.StringValue(sdkErr.Code)
	}
	return ""
}

// licenseOrderIsNotFoundError reports whether the service answered with the
// exact missing-order code measured on DescribeLicenseOrderDetails.
func licenseOrderIsNotFoundError(err error) bool {
	return licenseOrderErrorCode(err) == licenseOrderNotFoundCode
}

// licenseOrderCreate calls CreateOrGetVirtualLicenseOrder. The API is an
// idempotent get-or-create: a 2xx answer whose body cannot be decoded leaves
// the outcome unknown, so the call is retried inside the same operation budget
// instead of failing while the order may already exist.
func licenseOrderCreate(ctx context.Context, client licenseOrderClient, engine string) (map[string]interface{}, error) {
	action := "CreateOrGetVirtualLicenseOrder"
	request := map[string]interface{}{
		"Engine": engine,
	}
	response, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultWritePolicy().WithExtraRetryable(licenseOrderCreateRetryable), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "polardb", "2017-08-01", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

// licenseOrderCreateRetryable marks only a 2xx response whose body could not
// be decoded: the idempotent get-or-create outcome is unknown and the call can
// be retried. An undecodable 5xx keeps the bounded server-error budget of the
// default write policy instead of becoming an unlimited custom retry.
func licenseOrderCreateRetryable(err error) bool {
	var unreadable *tfclient.UnreadableResponseError
	if !stderrors.As(err, &unreadable) {
		return false
	}
	return unreadable.StatusCode >= 200 && unreadable.StatusCode < 300
}

func licenseOrderDescribeDetails(ctx context.Context, client licenseOrderClient, id string) (map[string]interface{}, error) {
	action := "DescribeLicenseOrderDetails"
	request := map[string]interface{}{
		"AliyunOrderId": id,
	}
	response, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "polardb", "2017-08-01", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if licenseOrderIsNotFoundError(err) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	// DescribeLicenseOrderDetails returns the order at the root of the
	// response; the identity must repeat the requested order.
	returnedId, err := licenseOrderIdentity(response["AliyunOrderId"])
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, action, "$.AliyunOrderId", response)
	}
	if returnedId != id {
		return nil, errs.WrapErrorf(fmt.Errorf("DescribeLicenseOrderDetails returned %s for order %s", returnedId, id), errs.FailedGetAttributeMsg, id, action, "$.AliyunOrderId", response)
	}
	return response, nil
}

// licenseOrderVirtualOrderId reads the VirtualAliyunOrderId of the order from
// DescribeLicenseOrders. A missing order or a member the list omits leaves the
// value null; every other failure propagates.
func licenseOrderVirtualOrderId(ctx context.Context, client licenseOrderClient, id string) (types.String, error) {
	action := "DescribeLicenseOrders"
	request := map[string]interface{}{
		"AliyunOrderId": id,
		"PageNumber":    1,
		"PageSize":      1,
	}
	response, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "polardb", "2017-08-01", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if licenseOrderIsNotFoundError(err) {
			return types.StringNull(), nil
		}
		return types.StringNull(), errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	items, err := licenseOrderItems(response, action)
	if err != nil {
		return types.StringNull(), err
	}
	for _, item := range items {
		itemId, err := licenseOrderIdentity(item["AliyunOrderId"])
		if err != nil {
			return types.StringNull(), errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, action, "$.Items.AliyunOrderId", response)
		}
		if itemId != id {
			continue
		}
		return licenseOrderMemberString(item["VirtualAliyunOrderId"])
	}
	return types.StringNull(), nil
}

// licenseOrderStateFromDetails maps the DescribeLicenseOrderDetails object to
// the model. Engine is strict because a missing member would overwrite the
// configured replacement-only value with null; the remaining members are
// optional with type checks, so an absent member stays null instead of failing
// the refresh.
func licenseOrderStateFromDetails(object map[string]interface{}, id string) (licenseOrderResourceModel, error) {
	model := licenseOrderResourceModel{
		Id: types.StringValue(id),
	}

	engine, err := licenseOrderRequiredString(object["Engine"], "Engine")
	if err != nil {
		return model, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "DescribeLicenseOrderDetails", "$.Engine", object)
	}
	model.Engine = engine

	for field, target := range map[string]*types.String{
		"VirtualOrderId":  &model.VirtualOrderId,
		"PackageType":     &model.PackageType,
		"PackageValidity": &model.PackageValidity,
		"PurchaseChannel": &model.PurchaseChannel,
		"GmtCreated":      &model.GmtCreated,
		"GmtModified":     &model.GmtModified,
	} {
		value, err := licenseOrderMemberString(object[field])
		if err != nil {
			return model, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "DescribeLicenseOrderDetails", "$."+field, object)
		}
		*target = value
	}

	for field, target := range map[string]*types.Int64{
		"ActivatedCodeCount":  &model.ActivatedCodeCount,
		"ActivationCodeQuota": &model.ActivationCodeQuota,
	} {
		value, err := licenseOrderMemberInt64(object[field])
		if err != nil {
			return model, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "DescribeLicenseOrderDetails", "$."+field, object)
		}
		*target = value
	}

	for field, target := range map[string]*types.Bool{
		"AllowEmptySystemIdentifier": &model.AllowEmptySystemIdentifier,
		"IsVirtualOrder":             &model.IsVirtualOrder,
		"IsVirtualOrderFrozen":       &model.IsVirtualOrderFrozen,
	} {
		value, err := licenseOrderMemberBool(object[field])
		if err != nil {
			return model, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "DescribeLicenseOrderDetails", "$."+field, object)
		}
		*target = value
	}

	return model, nil
}

// licenseOrderIdentity decodes an AliyunOrderId. The member is a string in the
// published contract; anything else, including an empty string, is contract
// drift instead of a usable identity.
func licenseOrderIdentity(raw interface{}) (string, error) {
	id, ok := raw.(string)
	if !ok || id == "" {
		return "", fmt.Errorf("AliyunOrderId is required as a non-empty string, got %T %v", raw, raw)
	}
	return id, nil
}

// licenseOrderRequiredString rejects a missing or empty member for an argument
// the configuration owns, so the refresh cannot replace it with null.
func licenseOrderRequiredString(raw interface{}, field string) (types.String, error) {
	value, err := licenseOrderIdentity(raw)
	if err != nil {
		return types.StringNull(), fmt.Errorf("%s is required as a non-empty string, got %T %v", field, raw, raw)
	}
	return types.StringValue(value), nil
}

// licenseOrderMemberString decodes an optional string member: absent stays
// null, an empty string stays null, a non-string value is contract drift.
func licenseOrderMemberString(raw interface{}) (types.String, error) {
	if raw == nil {
		return types.StringNull(), nil
	}
	value, ok := raw.(string)
	if !ok {
		return types.StringNull(), fmt.Errorf("unexpected value type %T, want string", raw)
	}
	if value == "" {
		return types.StringNull(), nil
	}
	return types.StringValue(value), nil
}

// licenseOrderMemberInt64 decodes an optional integer member. The RPC client
// decodes JSON numbers as float64; a fractional or out-of-range value is
// contract drift rather than a silently truncated count.
func licenseOrderMemberInt64(raw interface{}) (types.Int64, error) {
	switch v := raw.(type) {
	case nil:
		return types.Int64Null(), nil
	case float64:
		return licenseOrderFloatToInt64(v)
	case int:
		return types.Int64Value(int64(v)), nil
	case int64:
		return types.Int64Value(v), nil
	case uint64:
		if v > math.MaxInt64 {
			return types.Int64Null(), fmt.Errorf("value %d overflows int64", v)
		}
		return types.Int64Value(int64(v)), nil
	case json.Number:
		parsed, err := v.Int64()
		if err != nil {
			return types.Int64Null(), fmt.Errorf("value %q is not an integer", v.String())
		}
		return types.Int64Value(parsed), nil
	default:
		return types.Int64Null(), fmt.Errorf("unexpected value type %T, want integer", raw)
	}
}

// licenseOrderMemberBool decodes an optional boolean member: absent stays null
// and a non-boolean value is contract drift.
func licenseOrderMemberBool(raw interface{}) (types.Bool, error) {
	switch v := raw.(type) {
	case nil:
		return types.BoolNull(), nil
	case bool:
		return types.BoolValue(v), nil
	default:
		return types.BoolNull(), fmt.Errorf("unexpected value type %T, want bool", raw)
	}
}

func licenseOrderFloatToInt64(v float64) (types.Int64, error) {
	if v != math.Trunc(v) || v < float64(math.MinInt64) || v >= float64(math.MaxInt64) {
		return types.Int64Null(), fmt.Errorf("value %v is not an int64 integer", v)
	}
	return types.Int64Value(int64(v)), nil
}
