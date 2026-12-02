package ros

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// The data source wraps the read-only ROS GetTemplateEstimateCost API. It has
// no lifecycle of its own: the inquiry result is written to state only, so the
// type must stay a data source and never become a resource.
var (
	_ datasource.DataSource              = &rosTemplateEstimateCostDataSource{}
	_ datasource.DataSourceWithConfigure = &rosTemplateEstimateCostDataSource{}
)

const (
	rosTemplateEstimateCostTypeName = "alicloud_ros_template_estimate_cost"
	// The inquiry of a template scratch replicates resources server-side and
	// regularly takes more than 10 seconds, so the retry budget is generous on
	// purpose while each single request stays bounded by the client read
	// timeout.
	rosTemplateEstimateCostTimeout = 5 * time.Minute
	rosTemplateEstimateCostAction  = "GetTemplateEstimateCost"
)

func NewRosTemplateEstimateCostDataSource() datasource.DataSource {
	return &rosTemplateEstimateCostDataSource{}
}

type rosTemplateEstimateCostDataSource struct {
	fwadapt.DataSourceBase
}

type rosTemplateEstimateCostModel struct {
	TemplateBody            types.String `tfsdk:"template_body"`
	TemplateURL             types.String `tfsdk:"template_url"`
	TemplateId              types.String `tfsdk:"template_id"`
	TemplateVersion         types.String `tfsdk:"template_version"`
	TemplateScratchId       types.String `tfsdk:"template_scratch_id"`
	TemplateScratchRegionId types.String `tfsdk:"template_scratch_region_id"`
	StackId                 types.String `tfsdk:"stack_id"`
	ClientToken             types.String `tfsdk:"client_token"`
	OutputFile              types.String `tfsdk:"output_file"`
	Parameters              types.List   `tfsdk:"parameters"`
	Id                      types.String `tfsdk:"id"`
	Resources               types.List   `tfsdk:"resources"`
}

type rosTemplateEstimateCostParameterModel struct {
	ParameterKey   types.String `tfsdk:"parameter_key"`
	ParameterValue types.String `tfsdk:"parameter_value"`
}

type rosTemplateEstimateCostRuleModel struct {
	Name       types.String `tfsdk:"name"`
	RuleDescId types.Int64  `tfsdk:"rule_desc_id"`
}

type rosTemplateEstimateCostOrderModel struct {
	Currency       types.String  `tfsdk:"currency"`
	OriginalAmount types.Float64 `tfsdk:"original_amount"`
	DiscountAmount types.Float64 `tfsdk:"discount_amount"`
	TradeAmount    types.Float64 `tfsdk:"trade_amount"`
	TaxAmount      types.Float64 `tfsdk:"tax_amount"`
	RuleIds        types.List    `tfsdk:"rule_ids"`
}

type rosTemplateEstimateCostOrderSupplementModel struct {
	AutoRenew  types.Bool   `tfsdk:"auto_renew"`
	ChargeType types.String `tfsdk:"charge_type"`
	Period     types.Int64  `tfsdk:"period"`
	PeriodUnit types.String `tfsdk:"period_unit"`
	PriceType  types.String `tfsdk:"price_type"`
	Quantity   types.Int64  `tfsdk:"quantity"`
}

type rosTemplateEstimateCostResultModel struct {
	InquiryType     types.String `tfsdk:"inquiry_type"`
	Order           types.Object `tfsdk:"order"`
	OrderSupplement types.Object `tfsdk:"order_supplement"`
	Rules           types.List   `tfsdk:"rules"`
}

type rosTemplateEstimateCostResourceModel struct {
	LogicalId types.String `tfsdk:"logical_id"`
	Type      types.String `tfsdk:"type"`
	Success   types.Bool   `tfsdk:"success"`
	Result    types.Object `tfsdk:"result"`
}

func rosTemplateEstimateCostParameterObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"parameter_key":   types.StringType,
		"parameter_value": types.StringType,
	}}
}

func rosTemplateEstimateCostRuleObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"name":         types.StringType,
		"rule_desc_id": types.Int64Type,
	}}
}

func rosTemplateEstimateCostOrderObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"currency":        types.StringType,
		"original_amount": types.Float64Type,
		"discount_amount": types.Float64Type,
		"trade_amount":    types.Float64Type,
		"tax_amount":      types.Float64Type,
		"rule_ids":        types.ListType{ElemType: types.Int64Type},
	}}
}

func rosTemplateEstimateCostOrderSupplementObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"auto_renew":  types.BoolType,
		"charge_type": types.StringType,
		"period":      types.Int64Type,
		"period_unit": types.StringType,
		"price_type":  types.StringType,
		"quantity":    types.Int64Type,
	}}
}

func rosTemplateEstimateCostResultObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"inquiry_type":     types.StringType,
		"order":            rosTemplateEstimateCostOrderObjectType(),
		"order_supplement": rosTemplateEstimateCostOrderSupplementObjectType(),
		"rules":            types.ListType{ElemType: rosTemplateEstimateCostRuleObjectType()},
	}}
}

func rosTemplateEstimateCostResourceObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"logical_id": types.StringType,
		"type":       types.StringType,
		"success":    types.BoolType,
		"result":     rosTemplateEstimateCostResultObjectType(),
	}}
}

func (d *rosTemplateEstimateCostDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = rosTemplateEstimateCostTypeName
}

func (d *rosTemplateEstimateCostDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source estimates the cost of a ROS template by calling the GetTemplateEstimateCost API. The template can be specified by body, URL, ID or scratch ID; when a stack ID is provided, the inquiry estimates the cost of the stack reconfiguration.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, a hash of the inquiry request.",
			},
			"template_body": schema.StringAttribute{
				Optional: true,
				Description: "The ROS template body that contains the resources to estimate. " +
					"Exactly one of `template_body`, `template_url`, `template_id` and `template_scratch_id` must be specified.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(
						path.MatchRelative().AtParent().AtName("template_url"),
						path.MatchRelative().AtParent().AtName("template_id"),
						path.MatchRelative().AtParent().AtName("template_scratch_id"),
					),
				},
			},
			"template_url": schema.StringAttribute{
				Optional: true,
				Description: "The URL of the template that contains the resources to estimate, up to 536,870,912 Bytes in length. " +
					"Exactly one of `template_body`, `template_url`, `template_id` and `template_scratch_id` must be specified.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(
						path.MatchRelative().AtParent().AtName("template_body"),
						path.MatchRelative().AtParent().AtName("template_id"),
						path.MatchRelative().AtParent().AtName("template_scratch_id"),
					),
				},
			},
			"template_id": schema.StringAttribute{
				Optional: true,
				Description: "The ID of the template that contains the resources to estimate, with a maximum length of 200 characters. " +
					"Exactly one of `template_body`, `template_url`, `template_id` and `template_scratch_id` must be specified.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(
						path.MatchRelative().AtParent().AtName("template_body"),
						path.MatchRelative().AtParent().AtName("template_url"),
						path.MatchRelative().AtParent().AtName("template_scratch_id"),
					),
				},
			},
			"template_version": schema.StringAttribute{
				Optional:    true,
				Description: "The version of the template. If this parameter is not specified, the default template version is used.",
			},
			"template_scratch_id": schema.StringAttribute{
				Optional: true,
				Description: "The ID of the template scratch. Template scratches of the `ResourceImport` type are not supported. " +
					"Exactly one of `template_body`, `template_url`, `template_id` and `template_scratch_id` must be specified.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(
						path.MatchRelative().AtParent().AtName("template_body"),
						path.MatchRelative().AtParent().AtName("template_url"),
						path.MatchRelative().AtParent().AtName("template_id"),
					),
				},
			},
			"template_scratch_region_id": schema.StringAttribute{
				Optional:    true,
				Description: "The region of the template scratch. This parameter takes effect only when `template_scratch_id` is specified.",
			},
			"stack_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the stack for which the reconfiguration cost is estimated. If this parameter is not specified, the inquiry estimates the cost of a new resource stack.",
			},
			"client_token": schema.StringAttribute{
				Optional:    true,
				Description: "The idempotency token that is used to guarantee the idempotency of the inquiry request.",
			},
			"parameters": schema.ListAttribute{
				Optional:    true,
				ElementType: rosTemplateEstimateCostParameterObjectType(),
				Description: "The parameters of the template. Up to 200 parameters are supported.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(200),
				},
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "The local path where the inquiry result is saved in JSON format.",
			},
			"resources": schema.ListAttribute{
				Computed:    true,
				ElementType: rosTemplateEstimateCostResourceObjectType(),
				Description: "The inquiry results, keyed by logical resource ID. Free resources do not appear in the results, and a reconfiguration that does not change the price returns an empty list.",
			},
		},
	}
}

func (d *rosTemplateEstimateCostDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state rosTemplateEstimateCostModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := map[string]interface{}{}
	for key, value := range map[string]types.String{
		"TemplateBody":            state.TemplateBody,
		"TemplateURL":             state.TemplateURL,
		"TemplateId":              state.TemplateId,
		"TemplateVersion":         state.TemplateVersion,
		"TemplateScratchId":       state.TemplateScratchId,
		"TemplateScratchRegionId": state.TemplateScratchRegionId,
		"StackId":                 state.StackId,
		"ClientToken":             state.ClientToken,
	} {
		if !value.IsNull() && !value.IsUnknown() {
			request[key] = value.ValueString()
		}
	}
	request["RegionId"] = d.Meta().RegionId

	parameters, err := rosTemplateEstimateCostParameters(ctx, state.Parameters)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing parameters", rosTemplateEstimateCostTypeName),
			err.Error(),
		)
		return
	}
	if len(parameters) > 0 {
		request["Parameters"] = parameters
	}

	client := d.Meta()
	response, err := helper.RetryWithPolicy(ctx, rosTemplateEstimateCostTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ROS", "2019-09-10", rosTemplateEstimateCostAction, nil, request)
	})
	logs.AddDebug(rosTemplateEstimateCostAction, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", rosTemplateEstimateCostTypeName, rosTemplateEstimateCostAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, rosTemplateEstimateCostTypeName, rosTemplateEstimateCostAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	models, plain, err := rosTemplateEstimateCostResources(response)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the inquiry results", rosTemplateEstimateCostTypeName),
			err.Error(),
		)
		return
	}

	resourceValues, diags := types.ListValueFrom(ctx, rosTemplateEstimateCostResourceObjectType(), models)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.Resources = resourceValues
	state.Id = types.StringValue(helper.DataResourceIdHash(rosTemplateEstimateCostIdParts(request)))
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !state.OutputFile.IsNull() && !state.OutputFile.IsUnknown() && state.OutputFile.ValueString() != "" {
		if err := helper.DataResourceWriteOutputFile(state.OutputFile, plain); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: writing output_file", rosTemplateEstimateCostTypeName),
				err.Error(),
			)
			return
		}
	}
}

func rosTemplateEstimateCostParameters(ctx context.Context, list types.List) ([]map[string]interface{}, error) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	parameters := make([]map[string]interface{}, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			return nil, fmt.Errorf("parameters has unexpected element type %T", element)
		}
		var model rosTemplateEstimateCostParameterModel
		if diags := object.As(ctx, &model, basetypes.ObjectAsOptions{}); diags.HasError() {
			return nil, fmt.Errorf("parameters has an invalid element: %s", diags.Errors())
		}
		if model.ParameterKey.IsNull() || model.ParameterKey.IsUnknown() ||
			model.ParameterValue.IsNull() || model.ParameterValue.IsUnknown() {
			return nil, fmt.Errorf("parameters require both parameter_key and parameter_value to be set")
		}
		parameters = append(parameters, map[string]interface{}{
			"ParameterKey":   model.ParameterKey.ValueString(),
			"ParameterValue": model.ParameterValue.ValueString(),
		})
	}
	return parameters, nil
}

// rosTemplateEstimateCostResources converts the Resources map of the API
// response into framework models and, in the same pass, into plain maps for
// output_file so both representations stay consistent by construction.
func rosTemplateEstimateCostResources(response map[string]interface{}) ([]rosTemplateEstimateCostResourceModel, []map[string]interface{}, error) {
	raw, ok := response["Resources"]
	if !ok || raw == nil {
		return []rosTemplateEstimateCostResourceModel{}, []map[string]interface{}{}, nil
	}
	resources, ok := raw.(map[string]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("$.Resources has unexpected type %T", raw)
	}

	logicalIds := make([]string, 0, len(resources))
	for logicalId := range resources {
		logicalIds = append(logicalIds, logicalId)
	}
	sort.Strings(logicalIds)

	models := make([]rosTemplateEstimateCostResourceModel, 0, len(logicalIds))
	plain := make([]map[string]interface{}, 0, len(logicalIds))
	for _, logicalId := range logicalIds {
		rawResource, ok := resources[logicalId].(map[string]interface{})
		if !ok {
			return nil, nil, fmt.Errorf("resource %s has unexpected type %T", logicalId, resources[logicalId])
		}
		model, resourcePlain, err := rosTemplateEstimateCostResource(logicalId, rawResource)
		if err != nil {
			return nil, nil, err
		}
		models = append(models, model)
		plain = append(plain, resourcePlain)
	}
	return models, plain, nil
}

func rosTemplateEstimateCostResource(logicalId string, resource map[string]interface{}) (rosTemplateEstimateCostResourceModel, map[string]interface{}, error) {
	success := convert.Interface2Bool(resource["Success"])
	resourceType := ""
	if resource["Type"] != nil {
		resourceType, _ = resource["Type"].(string)
	}

	resultModel, resultPlain, err := rosTemplateEstimateCostResult(resource["Result"])
	if err != nil {
		return rosTemplateEstimateCostResourceModel{}, nil, fmt.Errorf("resource %s: %s", logicalId, err)
	}

	var resultValue types.Object
	if resultModel != nil {
		value, diags := types.ObjectValueFrom(context.Background(), rosTemplateEstimateCostResultObjectType().AttrTypes, *resultModel)
		if diags.HasError() {
			return rosTemplateEstimateCostResourceModel{}, nil, fmt.Errorf("resource %s: %s", logicalId, diags.Errors())
		}
		resultValue = value
	} else {
		// A failed inquiry carries no Result; keep the object null.
		resultValue = types.ObjectNull(rosTemplateEstimateCostResultObjectType().AttrTypes)
	}

	model := rosTemplateEstimateCostResourceModel{
		LogicalId: types.StringValue(logicalId),
		Type:      types.StringValue(resourceType),
		Success:   types.BoolValue(success),
		Result:    resultValue,
	}
	plain := map[string]interface{}{
		"LogicalId": logicalId,
		"Type":      resourceType,
		"Success":   success,
		"Result":    resultPlain,
	}
	return model, plain, nil
}

func rosTemplateEstimateCostResult(raw interface{}) (*rosTemplateEstimateCostResultModel, map[string]interface{}, error) {
	if raw == nil {
		// A failed inquiry carries no Result; the caller keeps the object null.
		return nil, nil, nil
	}
	result, ok := raw.(map[string]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("Result has unexpected type %T", raw)
	}

	orderModel, orderPlain, err := rosTemplateEstimateCostOrder(result["Order"])
	if err != nil {
		return nil, nil, err
	}
	orderSupplementModel, orderSupplementPlain, err := rosTemplateEstimateCostOrderSupplement(result["OrderSupplement"])
	if err != nil {
		return nil, nil, err
	}
	ruleModels, rulePlain, err := rosTemplateEstimateCostRules(result["Rules"])
	if err != nil {
		return nil, nil, err
	}

	inquiryType := ""
	if result["InquiryType"] != nil {
		inquiryType, _ = result["InquiryType"].(string)
	}

	var order types.Object
	if orderModel != nil {
		value, diags := types.ObjectValueFrom(context.Background(), rosTemplateEstimateCostOrderObjectType().AttrTypes, orderModel)
		if diags.HasError() {
			return nil, nil, fmt.Errorf("Order: %s", diags.Errors())
		}
		order = value
	} else {
		order = types.ObjectNull(rosTemplateEstimateCostOrderObjectType().AttrTypes)
	}

	var orderSupplement types.Object
	if orderSupplementModel != nil {
		value, diags := types.ObjectValueFrom(context.Background(), rosTemplateEstimateCostOrderSupplementObjectType().AttrTypes, orderSupplementModel)
		if diags.HasError() {
			return nil, nil, fmt.Errorf("OrderSupplement: %s", diags.Errors())
		}
		orderSupplement = value
	} else {
		orderSupplement = types.ObjectNull(rosTemplateEstimateCostOrderSupplementObjectType().AttrTypes)
	}

	rules, diags := types.ListValueFrom(context.Background(), rosTemplateEstimateCostRuleObjectType(), ruleModels)
	if diags.HasError() {
		return nil, nil, fmt.Errorf("Rules: %s", diags.Errors())
	}

	model := rosTemplateEstimateCostResultModel{
		InquiryType:     types.StringValue(inquiryType),
		Order:           order,
		OrderSupplement: orderSupplement,
		Rules:           rules,
	}
	plain := map[string]interface{}{
		"InquiryType":     inquiryType,
		"Order":           orderPlain,
		"OrderSupplement": orderSupplementPlain,
		"Rules":           rulePlain,
	}
	return &model, plain, nil
}

func rosTemplateEstimateCostOrder(raw interface{}) (*rosTemplateEstimateCostOrderModel, map[string]interface{}, error) {
	if raw == nil {
		return nil, nil, nil
	}
	order, ok := raw.(map[string]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("Order has unexpected type %T", raw)
	}

	currency := ""
	if order["Currency"] != nil {
		currency, _ = order["Currency"].(string)
	}
	var err error
	originalAmount, err := rosTemplateEstimateCostFloat(order["OriginalAmount"])
	if err != nil {
		return nil, nil, fmt.Errorf("Order.OriginalAmount: %s", err)
	}
	discountAmount, err := rosTemplateEstimateCostFloat(order["DiscountAmount"])
	if err != nil {
		return nil, nil, fmt.Errorf("Order.DiscountAmount: %s", err)
	}
	tradeAmount, err := rosTemplateEstimateCostFloat(order["TradeAmount"])
	if err != nil {
		return nil, nil, fmt.Errorf("Order.TradeAmount: %s", err)
	}
	taxAmount, err := rosTemplateEstimateCostFloat(order["TaxAmount"])
	if err != nil {
		return nil, nil, fmt.Errorf("Order.TaxAmount: %s", err)
	}
	ruleIds, err := rosTemplateEstimateCostInt64List(order["RuleIds"])
	if err != nil {
		return nil, nil, fmt.Errorf("Order.RuleIds: %s", err)
	}

	return &rosTemplateEstimateCostOrderModel{
			Currency:       types.StringValue(currency),
			OriginalAmount: types.Float64Value(originalAmount),
			DiscountAmount: types.Float64Value(discountAmount),
			TradeAmount:    types.Float64Value(tradeAmount),
			TaxAmount:      types.Float64Value(taxAmount),
			RuleIds:        ruleIds,
		}, map[string]interface{}{
			"Currency":       currency,
			"OriginalAmount": originalAmount,
			"DiscountAmount": discountAmount,
			"TradeAmount":    tradeAmount,
			"TaxAmount":      taxAmount,
			"RuleIds":        rosTemplateEstimateCostPlainInt64List(ruleIds),
		}, nil
}

func rosTemplateEstimateCostOrderSupplement(raw interface{}) (*rosTemplateEstimateCostOrderSupplementModel, map[string]interface{}, error) {
	if raw == nil {
		return nil, nil, nil
	}
	supplement, ok := raw.(map[string]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("OrderSupplement has unexpected type %T", raw)
	}

	autoRenew := convert.Interface2Bool(supplement["AutoRenew"])
	chargeType := ""
	if supplement["ChargeType"] != nil {
		chargeType, _ = supplement["ChargeType"].(string)
	}
	priceType := ""
	if supplement["PriceType"] != nil {
		priceType, _ = supplement["PriceType"].(string)
	}
	periodUnit := ""
	if supplement["PeriodUnit"] != nil {
		periodUnit, _ = supplement["PeriodUnit"].(string)
	}
	period, err := rosTemplateEstimateCostInt(supplement["Period"])
	if err != nil {
		return nil, nil, fmt.Errorf("OrderSupplement.Period: %s", err)
	}
	quantity, err := rosTemplateEstimateCostInt(supplement["Quantity"])
	if err != nil {
		return nil, nil, fmt.Errorf("OrderSupplement.Quantity: %s", err)
	}

	return &rosTemplateEstimateCostOrderSupplementModel{
			AutoRenew:  types.BoolValue(autoRenew),
			ChargeType: types.StringValue(chargeType),
			Period:     types.Int64Value(int64(period)),
			PeriodUnit: types.StringValue(periodUnit),
			PriceType:  types.StringValue(priceType),
			Quantity:   types.Int64Value(int64(quantity)),
		}, map[string]interface{}{
			"AutoRenew":  autoRenew,
			"ChargeType": chargeType,
			"Period":     period,
			"PeriodUnit": periodUnit,
			"PriceType":  priceType,
			"Quantity":   quantity,
		}, nil
}

// rosTemplateEstimateCostRules accepts both response shapes of the rules
// field: the live API returns a plain JSON array, while the OpenAPI catalogue
// documents an object wrapping the list under a Rule key.
func rosTemplateEstimateCostRules(raw interface{}) ([]rosTemplateEstimateCostRuleModel, []map[string]interface{}, error) {
	if raw == nil {
		return nil, nil, nil
	}
	var rawRules []interface{}
	switch rules := raw.(type) {
	case []interface{}:
		rawRules = rules
	case map[string]interface{}:
		rawRuleList, ok := rules["Rule"]
		if !ok || rawRuleList == nil {
			return nil, nil, nil
		}
		rawRules, ok = rawRuleList.([]interface{})
		if !ok {
			return nil, nil, fmt.Errorf("Rules.Rule has unexpected type %T", rawRuleList)
		}
	default:
		return nil, nil, fmt.Errorf("Rules has unexpected type %T", raw)
	}

	models := make([]rosTemplateEstimateCostRuleModel, 0, len(rawRules))
	plain := make([]map[string]interface{}, 0, len(rawRules))
	for _, rawRule := range rawRules {
		rule, ok := rawRule.(map[string]interface{})
		if !ok {
			return nil, nil, fmt.Errorf("Rules.Rule item has unexpected type %T", rawRule)
		}
		name := ""
		if rule["Name"] != nil {
			name, _ = rule["Name"].(string)
		}
		ruleDescId, err := rosTemplateEstimateCostInt(rule["RuleDescId"])
		if err != nil {
			return nil, nil, fmt.Errorf("Rules.Rule.RuleDescId: %s", err)
		}
		models = append(models, rosTemplateEstimateCostRuleModel{
			Name:       types.StringValue(name),
			RuleDescId: types.Int64Value(int64(ruleDescId)),
		})
		plain = append(plain, map[string]interface{}{
			"Name":       name,
			"RuleDescId": ruleDescId,
		})
	}
	return models, plain, nil
}

// rosTemplateEstimateCostFloat converts an amount from the API response. The
// RPC response is decoded as plain JSON, so numbers arrive as float64 and the
// nil case must not leak into a string conversion.
func rosTemplateEstimateCostFloat(raw interface{}) (float64, error) {
	if raw == nil {
		return 0, nil
	}
	value, err := convert.FormatFloat64(raw)
	if err != nil {
		return 0, err
	}
	return value, nil
}

// rosTemplateEstimateCostInt converts a numeric field from the API response.
// convert.Interface2Int32 would silently overflow on large rule description
// IDs, so the conversion goes through the int64-capable FormatInt instead.
func rosTemplateEstimateCostInt(raw interface{}) (int, error) {
	if raw == nil {
		return 0, nil
	}
	value, err := convert.FormatInt(raw)
	if err != nil {
		return 0, err
	}
	return value, nil
}

func rosTemplateEstimateCostInt64List(raw interface{}) (types.List, error) {
	if raw == nil {
		return types.ListNull(types.Int64Type), nil
	}
	values, ok := raw.([]interface{})
	if !ok {
		// A single rule ID is a legitimate JSON scalar; accept it as a
		// one-element list instead of failing the whole inquiry.
		id, err := rosTemplateEstimateCostInt(raw)
		if err != nil {
			return types.List{}, fmt.Errorf("unexpected type %T", raw)
		}
		list, diags := types.ListValueFrom(context.Background(), types.Int64Type, []int64{int64(id)})
		if diags.HasError() {
			return types.List{}, fmt.Errorf("%s", diags.Errors())
		}
		return list, nil
	}

	ids := make([]int64, 0, len(values))
	for _, value := range values {
		if value == nil {
			return types.List{}, fmt.Errorf("null item in the rule ID list")
		}
		id, err := rosTemplateEstimateCostInt(value)
		if err != nil {
			return types.List{}, err
		}
		ids = append(ids, int64(id))
	}
	list, diags := types.ListValueFrom(context.Background(), types.Int64Type, ids)
	if diags.HasError() {
		return types.List{}, fmt.Errorf("%s", diags.Errors())
	}
	return list, nil
}

func rosTemplateEstimateCostPlainInt64List(list types.List) []int64 {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	ids := make([]int64, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		if value, ok := element.(types.Int64); ok && !value.IsNull() && !value.IsUnknown() {
			ids = append(ids, value.ValueInt64())
		}
	}
	return ids
}

// rosTemplateEstimateCostIdParts builds the stable request fingerprint that
// the data source ID hashes. Keys are sorted so the same inquiry request
// always produces the same ID regardless of map iteration order.
func rosTemplateEstimateCostIdParts(request map[string]interface{}) []string {
	keys := make([]string, 0, len(request))
	for key := range request {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", key, request[key]))
	}
	return parts
}
