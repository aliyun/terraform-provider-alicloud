package apig

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const gatewayFeaturesTypeName = "alicloud_apig_gateway_features"

var (
	_ datasource.DataSource              = &gatewayFeaturesDataSource{}
	_ datasource.DataSourceWithConfigure = &gatewayFeaturesDataSource{}
)

func NewGatewayFeaturesDataSource() datasource.DataSource {
	return &gatewayFeaturesDataSource{}
}

type gatewayFeaturesDataSource struct {
	fwadapt.DataSourceBase
}

type gatewayFeaturesModel struct {
	Ids         types.List   `tfsdk:"ids"`
	GatewayId   types.String `tfsdk:"gateway_id"`
	NameRegex   types.String `tfsdk:"name_regex"`
	OutputFile  types.String `tfsdk:"output_file"`
	Id          types.String `tfsdk:"id"`
	Names       types.List   `tfsdk:"names"`
	FeatureList types.List   `tfsdk:"features"`
}

var gatewayFeaturesAttrTypes = map[string]attr.Type{
	"name":          types.StringType,
	"display_name":  types.StringType,
	"value_type":    types.StringType,
	"value":         types.StringType,
	"default_value": types.StringType,
	"read_only":     types.BoolType,
	"description":   types.StringType,
	"group":         types.StringType,
	"value_state":   types.StringType,
}

func (d *gatewayFeaturesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = gatewayFeaturesTypeName
}

func (d *gatewayFeaturesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the features of an API Gateway (APIG) instance.",
		Attributes: map[string]schema.Attribute{
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the gateway whose features are queried.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by feature name.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of gateway feature names.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, which is derived from the query result.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of gateway feature names.",
			},
			"features": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: gatewayFeaturesAttrTypes},
				Description: "A list of gateway features. Each element contains the following attributes:",
			},
		},
	}
}

func (d *gatewayFeaturesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config gatewayFeaturesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.GatewayId.IsNull() || config.GatewayId.ValueString() == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing gateway_id", gatewayFeaturesTypeName),
			"The `gateway_id` attribute is required.",
		)
		return
	}
	gatewayId := config.GatewayId.ValueString()

	var nameRegex *regexp.Regexp
	if v := config.NameRegex.ValueString(); !config.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", gatewayFeaturesTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	idsMap := make(map[string]struct{})
	if !config.Ids.IsNull() {
		ids := make([]string, 0, len(config.Ids.Elements()))
		resp.Diagnostics.Append(config.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, v := range ids {
			idsMap[v] = struct{}{}
		}
	}

	items, err := NewService(d.Meta()).ListApigGatewayFeaturesWithDeadline(gatewayId, time.Now().Add(gatewayFeatureDefaultTimeout))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListGatewayFeatures", gatewayFeaturesTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayFeaturesTypeName, fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	ids := make([]string, 0)
	names := make([]string, 0)
	objects := make([]map[string]interface{}, 0)
	features := make([]attr.Value, 0)

	for _, rawItem := range items {
		item, ok := rawItem.(map[string]interface{})
		if !ok {
			continue
		}
		definition, ok := item["definition"].(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := definition["name"].(string)
		if name == "" {
			continue
		}
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		if len(idsMap) > 0 {
			if _, ok := idsMap[name]; !ok {
				continue
			}
		}

		value, _ := item["value"].(string)
		valueState, _ := item["valueState"].(string)
		readOnly, _ := definition["readOnly"].(bool)
		// An undetermined value is not reported by the API; keep it null instead
		// of an empty string so the data source does not invent a value.
		valueAttr := types.StringValue(value)
		var valueObjectValue interface{} = value
		if strings.EqualFold(valueState, "Undetermined") {
			valueAttr = types.StringNull()
			valueObjectValue = nil
		}

		ids = append(ids, name)
		names = append(names, name)
		objects = append(objects, map[string]interface{}{
			"name":          name,
			"value":         valueObjectValue,
			"value_state":   valueState,
			"display_name":  definition["displayName"],
			"value_type":    definition["valueType"],
			"default_value": definition["defaultValue"],
			"read_only":     readOnly,
			"description":   definition["description"],
			"group":         definition["group"],
		})
		features = append(features, types.ObjectValueMust(gatewayFeaturesAttrTypes, map[string]attr.Value{
			"name":          types.StringValue(name),
			"display_name":  gatewayFeatureString(definition["displayName"]),
			"value_type":    gatewayFeatureString(definition["valueType"]),
			"value":         valueAttr,
			"default_value": gatewayFeatureString(definition["defaultValue"]),
			"read_only":     types.BoolValue(readOnly),
			"description":   gatewayFeatureString(definition["description"]),
			"group":         gatewayFeatureString(definition["group"]),
			"value_state":   types.StringValue(valueState),
		}))
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	featureList, diags := types.ListValue(types.ObjectType{AttrTypes: gatewayFeaturesAttrTypes}, features)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.FeatureList = featureList

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, objects); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", gatewayFeaturesTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func gatewayFeatureString(value interface{}) types.String {
	if value == nil {
		return types.StringNull()
	}
	if v, ok := value.(string); ok {
		return types.StringValue(v)
	}
	return types.StringValue(fmt.Sprint(value))
}
