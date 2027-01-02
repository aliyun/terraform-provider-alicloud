package epg

import (
	"context"
	"fmt"
	"regexp"
	"sort"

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

const egressProxyConfigurationsDataSourceTypeName = "alicloud_epg_egress_proxy_configurations"

var (
	_ datasource.DataSource              = &egressProxyConfigurationsDataSource{}
	_ datasource.DataSourceWithConfigure = &egressProxyConfigurationsDataSource{}
)

func NewEgressProxyConfigurationsDataSource() datasource.DataSource {
	return &egressProxyConfigurationsDataSource{}
}

type egressProxyConfigurationsDataSource struct {
	fwadapt.DataSourceBase
}

type egressProxyConfigurationsModel struct {
	Id             types.String                           `tfsdk:"id"`
	Ids            types.List                             `tfsdk:"ids"`
	NameRegex      types.String                           `tfsdk:"name_regex"`
	Name           types.String                           `tfsdk:"name"`
	Status         types.String                           `tfsdk:"status"`
	Configurations []egressProxyConfigurationSummaryModel `tfsdk:"configurations"`
}

type egressProxyConfigurationSummaryModel struct {
	Id                           types.String `tfsdk:"id"`
	EgressProxyConfigurationId   types.String `tfsdk:"egress_proxy_configuration_id"`
	EgressProxyConfigurationName types.String `tfsdk:"egress_proxy_configuration_name"`
	Description                  types.String `tfsdk:"description"`
	Status                       types.String `tfsdk:"status"`
	CreateTime                   types.String `tfsdk:"create_time"`
	ResourceGroupId              types.String `tfsdk:"resource_group_id"`
	Tags                         types.Map    `tfsdk:"tags"`
}

var egressProxyConfigurationSummaryObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                              types.StringType,
	"egress_proxy_configuration_id":   types.StringType,
	"egress_proxy_configuration_name": types.StringType,
	"description":                     types.StringType,
	"status":                          types.StringType,
	"create_time":                     types.StringType,
	"resource_group_id":               types.StringType,
	"tags":                            types.MapType{ElemType: types.StringType},
}}

func (d *egressProxyConfigurationsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = egressProxyConfigurationsDataSourceTypeName
}

func (d *egressProxyConfigurationsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Egress Proxy Configurations for the EPG product.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the returned configuration IDs so that it stays stable while the result set is unchanged.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of configuration IDs used to filter the results. Null or an empty list disables the ID filter; other filters still apply. The value must be known when the data source is read. The returned IDs are sorted in ascending order.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regular expression matched against the configuration names. The filter is applied on the provider side after all pages are read.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "The configuration name, matched exactly. The filter is sent to the service API.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The configuration status to filter. Valid values are `Provisioning`, `Available` and `Configuring`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Provisioning", "Available", "Configuring"),
				},
			},
			"configurations": schema.ListAttribute{
				Computed:    true,
				ElementType: egressProxyConfigurationSummaryObjectType,
				Description: "A list of configurations that match the configured filters, sorted in ascending order of configuration ID.",
			},
		},
	}
}

func (d *egressProxyConfigurationsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model egressProxyConfigurationsModel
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
	if model.Ids.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("ids"), "Invalid ids", "ids must be known when the data source is read")
		return
	}
	idsFilter := make([]string, 0)
	idFilter := make(map[string]struct{})
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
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

	request := make(map[string]interface{})
	if !model.Name.IsNull() && !model.Name.IsUnknown() && model.Name.ValueString() != "" {
		request["EgressProxyConfigurationNames"] = []string{model.Name.ValueString()}
	}
	if !model.Status.IsNull() && !model.Status.IsUnknown() && model.Status.ValueString() != "" {
		request["Status"] = model.Status.ValueString()
	}

	rawItems := make([]map[string]interface{}, 0)
	if len(idsFilter) > 0 {
		for start := 0; start < len(idsFilter); start += listBatchSize {
			end := start + listBatchSize
			if end > len(idsFilter) {
				end = len(idsFilter)
			}
			chunkRequest := make(map[string]interface{}, len(request)+1)
			for key, value := range request {
				chunkRequest[key] = value
			}
			chunkRequest["EgressProxyConfigurationIds"] = idsFilter[start:end]
			chunkItems, listWarning, err := listAll(ctx, d.Meta(), egressProxyConfigurationsDataSourceTypeName, "ListEgressProxyConfigurations", "EgressProxyConfigurations", chunkRequest)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: calling ListEgressProxyConfigurations", egressProxyConfigurationsDataSourceTypeName),
					err.Error(),
				)
				return
			}
			if listWarning != "" {
				resp.Diagnostics.AddWarning(fmt.Sprintf("Reading %s: incomplete ListEgressProxyConfigurations result", egressProxyConfigurationsDataSourceTypeName), listWarning)
			}
			rawItems = append(rawItems, chunkItems...)
		}
	} else {
		items, listWarning, err := listAll(ctx, d.Meta(), egressProxyConfigurationsDataSourceTypeName, "ListEgressProxyConfigurations", "EgressProxyConfigurations", request)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling ListEgressProxyConfigurations", egressProxyConfigurationsDataSourceTypeName),
				err.Error(),
			)
			return
		}
		if listWarning != "" {
			resp.Diagnostics.AddWarning(fmt.Sprintf("Reading %s: incomplete ListEgressProxyConfigurations result", egressProxyConfigurationsDataSourceTypeName), listWarning)
		}
		rawItems = items
	}

	type matchedConfiguration struct {
		id   string
		item map[string]interface{}
	}
	seenConfigurations := make(map[string]struct{}, len(rawItems))
	matched := make([]matchedConfiguration, 0, len(rawItems))
	for _, item := range rawItems {
		id := objectString(item, "EgressProxyConfigurationId")
		if id == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.EgressProxyConfigurations", egressProxyConfigurationsDataSourceTypeName),
				"every configuration must contain a non-empty EgressProxyConfigurationId",
			)
			return
		}
		if _, duplicate := seenConfigurations[id]; duplicate {
			continue
		}
		seenConfigurations[id] = struct{}{}
		if len(idFilter) > 0 {
			if _, ok := idFilter[id]; !ok {
				continue
			}
		}
		name := objectString(item, "EgressProxyConfigurationName")
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		if !model.Name.IsNull() && !model.Name.IsUnknown() && model.Name.ValueString() != "" && name != model.Name.ValueString() {
			continue
		}
		matched = append(matched, matchedConfiguration{id: id, item: item})
	}
	// The list order returned by the service is not contractual: normalize the
	// matched result set by configuration ID so the same members always produce
	// the same ids, configurations and derived data source id.
	sort.Slice(matched, func(i, j int) bool { return matched[i].id < matched[j].id })

	ids := make([]string, 0, len(matched))
	configurations := make([]egressProxyConfigurationSummaryModel, 0, len(matched))
	for _, entry := range matched {
		id := entry.id
		item := entry.item
		name := objectString(item, "EgressProxyConfigurationName")
		tags, tagDiags := types.MapValueFrom(ctx, types.StringType, tagsFromObject(item))
		resp.Diagnostics.Append(tagDiags...)
		ids = append(ids, id)
		configurations = append(configurations, egressProxyConfigurationSummaryModel{
			Id:                           types.StringValue(id),
			EgressProxyConfigurationId:   types.StringValue(id),
			EgressProxyConfigurationName: types.StringValue(name),
			Description:                  types.StringValue(objectString(item, "Description")),
			Status:                       types.StringValue(objectString(item, "Status")),
			CreateTime:                   types.StringValue(timeString(item, "CreateTime")),
			ResourceGroupId:              types.StringValue(objectString(item, "ResourceGroupId")),
			Tags:                         tags,
		})
	}

	idsList, idDiags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(idDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	hashedIds := append([]string(nil), ids...)
	sort.Strings(hashedIds)
	model.Id = types.StringValue(helper.DataResourceIdHash(hashedIds))
	model.Ids = idsList
	model.Configurations = configurations
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
