package apig

import (
	"context"
	"fmt"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const gatewayElasticPolicyDataSourceTypeName = "alicloud_apig_gateway_elastic_policy"

var (
	_ datasource.DataSource              = &gatewayElasticPolicyDataSource{}
	_ datasource.DataSourceWithConfigure = &gatewayElasticPolicyDataSource{}
)

func NewGatewayElasticPolicyDataSource() datasource.DataSource {
	return &gatewayElasticPolicyDataSource{}
}

type gatewayElasticPolicyDataSource struct {
	fwadapt.DataSourceBase
}

type gatewayElasticPolicyDataSourceModel struct {
	Id                        types.String `tfsdk:"id"`
	GatewayId                 types.String `tfsdk:"gateway_id"`
	ElasticEnabled            types.Bool   `tfsdk:"elastic_enabled"`
	ElasticType               types.String `tfsdk:"elastic_type"`
	ElasticStrategyId         types.String `tfsdk:"elastic_strategy_id"`
	TimePolicyList            types.List   `tfsdk:"time_policy_list"`
	MaxUnits                  types.Int64  `tfsdk:"max_units"`
	LoadWarningThreshold      types.Bool   `tfsdk:"load_warning_threshold"`
	EnableScaleTimePolicyList types.List   `tfsdk:"enable_scale_time_policy_list"`
	DisableScaleTimePolicy    types.List   `tfsdk:"disable_scale_time_policy_list"`
}

func (d *gatewayElasticPolicyDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = gatewayElasticPolicyDataSourceTypeName
}

func (d *gatewayElasticPolicyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the elastic policy of an API Gateway (APIG) instance.",
		Attributes: map[string]schema.Attribute{
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the gateway.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. The value is the gateway ID.",
			},
			"elastic_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the elastic policy is enabled.",
			},
			"elastic_type": schema.StringAttribute{
				Computed:    true,
				Description: "The elastic policy type.",
			},
			"elastic_strategy_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the elastic strategy.",
			},
			"time_policy_list": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes},
				Description: "The scheduled scaling policies.",
			},
			"max_units": schema.Int64Attribute{
				Computed:    true,
				Description: "The maximum number of replicas.",
			},
			"load_warning_threshold": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the AutoHPA load warning threshold is enabled.",
			},
			"enable_scale_time_policy_list": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes},
				Description: "The time windows in which AutoHPA is allowed to scale out.",
			},
			"disable_scale_time_policy_list": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes},
				Description: "The time windows in which AutoHPA is not allowed to scale out.",
			},
		},
	}
}

func (d *gatewayElasticPolicyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config gatewayElasticPolicyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.GatewayId.IsNull() || config.GatewayId.ValueString() == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing gateway_id", gatewayElasticPolicyDataSourceTypeName),
			"The `gateway_id` attribute is required.",
		)
		return
	}
	gatewayId := config.GatewayId.ValueString()

	action := fmt.Sprintf("/v1/gateways/%s/elastic-policy", gatewayId)
	response, err := helper.RetryWithPolicy(ctx, gatewayElasticPolicyDefaultTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return d.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetGatewayElasticPolicy", gatewayElasticPolicyDataSourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayElasticPolicyDataSourceTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if err := gatewayElasticPolicyResponseError(response); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetGatewayElasticPolicy", gatewayElasticPolicyDataSourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayElasticPolicyDataSourceTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	rawData, err := jsonpath.Get("$.data", response)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: reading $.data", gatewayElasticPolicyDataSourceTypeName),
			errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayElasticPolicyDataSourceTypeName, "$.data", response).Error(),
		)
		return
	}
	if rawData == nil {
		rawData = map[string]interface{}{}
	}
	data, ok := rawData.(map[string]interface{})
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: reading $.data", gatewayElasticPolicyDataSourceTypeName),
			fmt.Sprintf("The GetGatewayElasticPolicy response carried a malformed data object (%T).", rawData),
		)
		return
	}
	enabled, err := gatewayElasticPolicyEnabledValue(data)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the policy", gatewayElasticPolicyDataSourceTypeName),
			fmt.Sprintf("The GetGatewayElasticPolicy response is invalid: %v", err),
		)
		return
	}
	policy, err := gatewayElasticPolicyObject(data)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the policy", gatewayElasticPolicyDataSourceTypeName),
			fmt.Sprintf("The GetGatewayElasticPolicy response is invalid: %v", err),
		)
		return
	}
	if policy == nil {
		policy = map[string]interface{}{}
	}

	timePolicyList, diags := gatewayElasticPolicyTimePolicyList(policy["timePolicyList"])
	resp.Diagnostics.Append(diags...)
	enableScaleTimePolicyList, diags := gatewayElasticPolicyScaleTimePolicyList(policy["enableScaleTimePolicyList"])
	resp.Diagnostics.Append(diags...)
	disableScaleTimePolicyList, diags := gatewayElasticPolicyScaleTimePolicyList(policy["disableScaleTimePolicyList"])
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(gatewayId)
	state.ElasticEnabled = types.BoolValue(enabled)
	state.ElasticType = gatewayElasticPolicyString(policy["elasticType"])
	if state.ElasticType.IsNull() {
		state.ElasticType = gatewayElasticPolicyString(data["elasticType"])
	}
	state.ElasticStrategyId = gatewayElasticPolicyString(data["elasticStrategyId"])
	state.TimePolicyList = timePolicyList
	state.EnableScaleTimePolicyList = enableScaleTimePolicyList
	state.DisableScaleTimePolicy = disableScaleTimePolicyList

	maxUnits := gatewayElasticPolicyInt64(policy["maxUnits"])
	if maxUnits == 0 {
		state.MaxUnits = types.Int64Null()
	} else {
		state.MaxUnits = types.Int64Value(maxUnits)
	}
	if loadWarningThreshold, ok := gatewayElasticPolicyBoolValue(policy["loadWarningThreshold"]); ok {
		state.LoadWarningThreshold = types.BoolValue(loadWarningThreshold)
	} else {
		state.LoadWarningThreshold = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
