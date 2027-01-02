package epg

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const egressProxyGatewaysDataSourceTypeName = "alicloud_epg_egress_proxy_gateways"

var (
	_ datasource.DataSource              = &egressProxyGatewaysDataSource{}
	_ datasource.DataSourceWithConfigure = &egressProxyGatewaysDataSource{}
)

func NewEgressProxyGatewaysDataSource() datasource.DataSource {
	return &egressProxyGatewaysDataSource{}
}

type egressProxyGatewaysDataSource struct {
	fwadapt.DataSourceBase
}

type egressProxyGatewaysModel struct {
	Id        types.String                     `tfsdk:"id"`
	Ids       types.List                       `tfsdk:"ids"`
	NameRegex types.String                     `tfsdk:"name_regex"`
	Name      types.String                     `tfsdk:"name"`
	VpcId     types.String                     `tfsdk:"vpc_id"`
	Status    types.String                     `tfsdk:"status"`
	Gateways  []egressProxyGatewaySummaryModel `tfsdk:"gateways"`
}

type egressProxyGatewaySummaryModel struct {
	Id                         types.String `tfsdk:"id"`
	EgressProxyGatewayId       types.String `tfsdk:"egress_proxy_gateway_id"`
	EgressProxyGatewayName     types.String `tfsdk:"egress_proxy_gateway_name"`
	Description                types.String `tfsdk:"description"`
	VpcId                      types.String `tfsdk:"vpc_id"`
	EgressProxyConfigurationId types.String `tfsdk:"egress_proxy_configuration_id"`
	DefaultEgressProxyIpPoolId types.String `tfsdk:"default_egress_proxy_ip_pool_id"`
	Status                     types.String `tfsdk:"status"`
	CreateTime                 types.String `tfsdk:"create_time"`
	ResourceGroupId            types.String `tfsdk:"resource_group_id"`
	Tags                       types.Map    `tfsdk:"tags"`
}

var egressProxyGatewaySummaryObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                              types.StringType,
	"egress_proxy_gateway_id":         types.StringType,
	"egress_proxy_gateway_name":       types.StringType,
	"description":                     types.StringType,
	"vpc_id":                          types.StringType,
	"egress_proxy_configuration_id":   types.StringType,
	"default_egress_proxy_ip_pool_id": types.StringType,
	"status":                          types.StringType,
	"create_time":                     types.StringType,
	"resource_group_id":               types.StringType,
	"tags":                            types.MapType{ElemType: types.StringType},
}}

func (d *egressProxyGatewaysDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = egressProxyGatewaysDataSourceTypeName
}

func (d *egressProxyGatewaysDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Egress Proxy Gateways for the EPG product.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the returned gateway IDs so that it stays stable while the result set is unchanged.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of gateway IDs used to filter the results. The filter is sent to the service API. An explicit empty list returns no gateways. When configured, the exported ids keep the configured order of the matched ids and configured ids that do not match produce a warning.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regular expression matched against the gateway names. The filter is applied on the provider side after all pages are read.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "The gateway name, matched exactly. The filter is sent to the service API. An explicit empty string matches no gateway.",
			},
			"vpc_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the VPC that the returned gateways belong to. The filter is sent to the service API. An explicit empty string matches no gateway.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The gateway status to filter. Valid values are `Provisioning`, `Active`, `Configuring` and `Inactive`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Provisioning", "Active", "Configuring", "Inactive"),
				},
			},
			"gateways": schema.ListAttribute{
				Computed:    true,
				ElementType: egressProxyGatewaySummaryObjectType,
				Description: "A list of gateways that match the configured filters.",
			},
		},
	}
}

func (d *egressProxyGatewaysDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model egressProxyGatewaysModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if !model.NameRegex.IsNull() && !model.NameRegex.IsUnknown() && model.NameRegex.ValueString() != "" {
		compiled, err := regexp.Compile(model.NameRegex.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("name_regex"), "Invalid Name Regex", err.Error())
			return
		}
		nameRegex = compiled
	}
	idsFilter := make([]string, 0)
	idFilter := make(map[string]struct{})
	idsConfigured := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	if idsConfigured {
		for i, element := range model.Ids.Elements() {
			value, ok := element.(types.String)
			if !ok || value.IsNull() || value.IsUnknown() {
				resp.Diagnostics.AddAttributeError(path.Root("ids"), "Invalid ids", fmt.Sprintf("ids[%d] must be a known, non-null string", i))
				return
			}
			idsFilter = append(idsFilter, value.ValueString())
			idFilter[value.ValueString()] = struct{}{}
		}
	}

	nameConfigured := !model.Name.IsNull() && !model.Name.IsUnknown()
	vpcConfigured := !model.VpcId.IsNull() && !model.VpcId.IsUnknown()
	statusConfigured := !model.Status.IsNull() && !model.Status.IsUnknown()
	request := make(map[string]interface{})
	if nameConfigured && model.Name.ValueString() != "" {
		request["EgressProxyGatewayNames"] = []string{model.Name.ValueString()}
	}
	if vpcConfigured && model.VpcId.ValueString() != "" {
		request["VpcIds"] = []string{model.VpcId.ValueString()}
	}
	if statusConfigured && model.Status.ValueString() != "" {
		request["Status"] = model.Status.ValueString()
	}

	// Explicit empty ids, name, vpc_id or status values are configured literal
	// filters that match nothing; skip the API call instead of listing every gateway.
	emptyStringFilter := nameConfigured && model.Name.ValueString() == "" ||
		vpcConfigured && model.VpcId.ValueString() == "" ||
		statusConfigured && model.Status.ValueString() == ""
	items := make([]map[string]interface{}, 0)
	if !emptyStringFilter && len(idsFilter) > 0 {
		for start := 0; start < len(idsFilter); start += 20 {
			end := start + 20
			if end > len(idsFilter) {
				end = len(idsFilter)
			}
			chunkRequest := make(map[string]interface{}, len(request)+1)
			for key, value := range request {
				chunkRequest[key] = value
			}
			chunkRequest["EgressProxyGatewayIds"] = idsFilter[start:end]
			chunkItems, listWarning, err := listAll(ctx, d.Meta(), egressProxyGatewaysDataSourceTypeName, "ListEgressProxyGateways", "EgressProxyGateways", chunkRequest)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: calling ListEgressProxyGateways", egressProxyGatewaysDataSourceTypeName),
					err.Error(),
				)
				return
			}
			if listWarning != "" {
				resp.Diagnostics.AddWarning(fmt.Sprintf("Reading %s: incomplete ListEgressProxyGateways result", egressProxyGatewaysDataSourceTypeName), listWarning)
			}
			items = append(items, chunkItems...)
		}
	} else if !emptyStringFilter && !idsConfigured {
		allItems, listWarning, err := listAll(ctx, d.Meta(), egressProxyGatewaysDataSourceTypeName, "ListEgressProxyGateways", "EgressProxyGateways", request)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling ListEgressProxyGateways", egressProxyGatewaysDataSourceTypeName),
				err.Error(),
			)
			return
		}
		if listWarning != "" {
			resp.Diagnostics.AddWarning(fmt.Sprintf("Reading %s: incomplete ListEgressProxyGateways result", egressProxyGatewaysDataSourceTypeName), listWarning)
		}
		items = allItems
	}

	orderedIDs := make([]string, 0, len(items))
	latestGateways := make(map[string]egressProxyGatewaySummaryValues, len(items))
	for _, item := range items {
		summary, mapErr := egressProxyGatewaySummaryFromObject(item)
		if mapErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.EgressProxyGateways", egressProxyGatewaysDataSourceTypeName),
				mapErr.Error(),
			)
			return
		}
		if _, seen := latestGateways[summary.id]; !seen {
			orderedIDs = append(orderedIDs, summary.id)
		}
		latestGateways[summary.id] = summary
	}

	matched := make(map[string]egressProxyGatewaySummaryModel, len(latestGateways))
	for _, gatewayID := range orderedIDs {
		summary := latestGateways[gatewayID]
		if len(idFilter) > 0 {
			if _, ok := idFilter[summary.id]; !ok {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(summary.name) {
			continue
		}
		if nameConfigured && summary.name != model.Name.ValueString() {
			continue
		}
		if vpcConfigured && summary.vpcId != model.VpcId.ValueString() {
			continue
		}
		if statusConfigured && summary.status != model.Status.ValueString() {
			continue
		}
		tags, tagDiags := types.MapValueFrom(ctx, types.StringType, summary.tags)
		resp.Diagnostics.Append(tagDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
		matched[summary.id] = egressProxyGatewaySummaryModel{
			Id:                         types.StringValue(summary.id),
			EgressProxyGatewayId:       types.StringValue(summary.id),
			EgressProxyGatewayName:     types.StringValue(summary.name),
			Description:                types.StringValue(summary.description),
			VpcId:                      types.StringValue(summary.vpcId),
			EgressProxyConfigurationId: types.StringValue(summary.configurationId),
			DefaultEgressProxyIpPoolId: types.StringValue(summary.defaultIpPoolId),
			Status:                     types.StringValue(summary.status),
			CreateTime:                 types.StringValue(summary.createTime),
			ResourceGroupId:            types.StringValue(summary.resourceGroupId),
			Tags:                       tags,
		}
	}

	ids := make([]string, 0, len(matched))
	gateways := make([]egressProxyGatewaySummaryModel, 0, len(matched))
	if idsConfigured {
		// When ids are configured they are a filter whose order is part of the
		// configuration: keep the configured order for the matched ids and
		// report configured ids that did not match instead of dropping them
		// silently.
		configuredOrder := make([]string, 0, len(idsFilter))
		seenConfigured := make(map[string]struct{}, len(idsFilter))
		for _, configuredID := range idsFilter {
			if _, duplicate := seenConfigured[configuredID]; duplicate {
				continue
			}
			seenConfigured[configuredID] = struct{}{}
			configuredOrder = append(configuredOrder, configuredID)
		}
		unmatched := make([]string, 0)
		for _, configuredID := range configuredOrder {
			gateway, ok := matched[configuredID]
			if !ok {
				unmatched = append(unmatched, configuredID)
				continue
			}
			ids = append(ids, configuredID)
			gateways = append(gateways, gateway)
		}
		if len(unmatched) > 0 {
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Reading %s: configured ids not matched", egressProxyGatewaysDataSourceTypeName),
				fmt.Sprintf("Configured ids did not match any gateway in the filtered result: %s. The ids output keeps the configured order of the matched ids.", strings.Join(unmatched, ", ")),
			)
		}
	} else {
		for _, gatewayID := range orderedIDs {
			gateway, ok := matched[gatewayID]
			if !ok {
				continue
			}
			ids = append(ids, gatewayID)
			gateways = append(gateways, gateway)
		}
		// The list order returned by the service is not contractual: normalize
		// the matched result set by gateway ID so the same members always
		// produce the same ids, gateways and derived data source id.
		sort.Slice(gateways, func(i, j int) bool {
			return gateways[i].Id.ValueString() < gateways[j].Id.ValueString()
		})
		sort.Strings(ids)
	}

	idsList, idDiags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(idDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = idsList
	model.Gateways = gateways
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

type egressProxyGatewaySummaryValues struct {
	id              string
	name            string
	description     string
	vpcId           string
	configurationId string
	defaultIpPoolId string
	status          string
	createTime      string
	resourceGroupId string
	tags            map[string]string
}

func egressProxyGatewaySummaryFromObject(item map[string]interface{}) (egressProxyGatewaySummaryValues, error) {
	var values egressProxyGatewaySummaryValues
	id, err := strictObjectString(item, "EgressProxyGatewayId")
	if err != nil {
		return values, err
	}
	if id == "" {
		return values, fmt.Errorf("every gateway must contain a non-empty string EgressProxyGatewayId")
	}
	values.id = id
	for _, field := range []struct {
		key    string
		target *string
	}{
		{key: "EgressProxyGatewayName", target: &values.name},
		{key: "Description", target: &values.description},
		{key: "VpcId", target: &values.vpcId},
		{key: "EgressProxyConfigurationId", target: &values.configurationId},
		{key: "DefaultEgressProxyIpPoolId", target: &values.defaultIpPoolId},
		{key: "Status", target: &values.status},
		{key: "ResourceGroupId", target: &values.resourceGroupId},
	} {
		value, fieldErr := strictObjectString(item, field.key)
		if fieldErr != nil {
			return values, fmt.Errorf("gateway %q: %w", id, fieldErr)
		}
		*field.target = value
	}
	createTime, err := strictTimeString(item, "CreateTime")
	if err != nil {
		return values, fmt.Errorf("gateway %q: %w", id, err)
	}
	values.createTime = createTime
	tags, err := strictTagsFromObject(item)
	if err != nil {
		return values, fmt.Errorf("gateway %q: %w", id, err)
	}
	values.tags = tags
	return values, nil
}
