package epg

import (
	"context"
	"fmt"
	"regexp"
	"sort"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const egressProxyRuleGroupsDataSourceTypeName = "alicloud_epg_egress_proxy_rule_groups"

var (
	_ datasource.DataSource              = &egressProxyRuleGroupsDataSource{}
	_ datasource.DataSourceWithConfigure = &egressProxyRuleGroupsDataSource{}
)

func NewEgressProxyRuleGroupsDataSource() datasource.DataSource {
	return &egressProxyRuleGroupsDataSource{}
}

type egressProxyRuleGroupsDataSource struct {
	fwadapt.DataSourceBase
}

type egressProxyRuleGroupsModel struct {
	Id         types.String                       `tfsdk:"id"`
	Ids        types.List                         `tfsdk:"ids"`
	NameRegex  types.String                       `tfsdk:"name_regex"`
	Name       types.String                       `tfsdk:"name"`
	Status     types.String                       `tfsdk:"status"`
	RuleGroups []egressProxyRuleGroupSummaryModel `tfsdk:"rule_groups"`
}

type egressProxyRuleGroupSummaryModel struct {
	Id                       types.String `tfsdk:"id"`
	EgressProxyRuleGroupId   types.String `tfsdk:"egress_proxy_rule_group_id"`
	EgressProxyRuleGroupName types.String `tfsdk:"egress_proxy_rule_group_name"`
	Description              types.String `tfsdk:"description"`
	EgressProxyIpPoolId      types.String `tfsdk:"egress_proxy_ip_pool_id"`
	Status                   types.String `tfsdk:"status"`
	CreateTime               types.String `tfsdk:"create_time"`
	ResourceGroupId          types.String `tfsdk:"resource_group_id"`
	Tags                     types.Map    `tfsdk:"tags"`
}

var egressProxyRuleGroupSummaryObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                           types.StringType,
	"egress_proxy_rule_group_id":   types.StringType,
	"egress_proxy_rule_group_name": types.StringType,
	"description":                  types.StringType,
	"egress_proxy_ip_pool_id":      types.StringType,
	"status":                       types.StringType,
	"create_time":                  types.StringType,
	"resource_group_id":            types.StringType,
	"tags":                         types.MapType{ElemType: types.StringType},
}}

func (d *egressProxyRuleGroupsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = egressProxyRuleGroupsDataSourceTypeName
}

func (d *egressProxyRuleGroupsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Egress Proxy Rule Groups for the EPG product.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the returned rule group IDs so that it stays stable while the result set is unchanged.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of rule group IDs used to filter the results. The filter is sent to the service API.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regular expression matched against the rule group names. The filter is applied on the provider side after all pages are read.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "The rule group name, matched exactly. The filter is sent to the service API.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The rule group status to filter. Valid values are `Provisioning`, `Available`, `Configuring`, `Attaching` and `Detaching`.",
			},
			"rule_groups": schema.ListAttribute{
				Computed:    true,
				ElementType: egressProxyRuleGroupSummaryObjectType,
				Description: "A list of rule groups that match the configured filters.",
			},
		},
	}
}

func (d *egressProxyRuleGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model egressProxyRuleGroupsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withRequestTimeout(ctx)
	defer cancel()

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
		request["EgressProxyRuleGroupNames"] = []string{model.Name.ValueString()}
	}
	if !model.Status.IsNull() && !model.Status.IsUnknown() && model.Status.ValueString() != "" {
		request["Status"] = model.Status.ValueString()
	}

	items := make([]map[string]interface{}, 0)
	if len(idsFilter) > 0 {
		for start := 0; start < len(idsFilter); start += 20 {
			end := start + 20
			if end > len(idsFilter) {
				end = len(idsFilter)
			}
			chunkRequest := make(map[string]interface{}, len(request)+1)
			for key, value := range request {
				chunkRequest[key] = value
			}
			chunkRequest["EgressProxyRuleGroupIds"] = idsFilter[start:end]
			chunkItems, listWarning, err := listAll(ctx, d.Meta(), egressProxyRuleGroupsDataSourceTypeName, "ListEgressProxyRuleGroups", "EgressProxyRuleGroups", chunkRequest)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: calling ListEgressProxyRuleGroups", egressProxyRuleGroupsDataSourceTypeName),
					err.Error(),
				)
				return
			}
			if listWarning != "" {
				resp.Diagnostics.AddWarning(fmt.Sprintf("Reading %s: incomplete ListEgressProxyRuleGroups result", egressProxyRuleGroupsDataSourceTypeName), listWarning)
			}
			items = append(items, chunkItems...)
		}
	} else {
		allItems, listWarning, err := listAll(ctx, d.Meta(), egressProxyRuleGroupsDataSourceTypeName, "ListEgressProxyRuleGroups", "EgressProxyRuleGroups", request)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling ListEgressProxyRuleGroups", egressProxyRuleGroupsDataSourceTypeName),
				err.Error(),
			)
			return
		}
		if listWarning != "" {
			resp.Diagnostics.AddWarning(fmt.Sprintf("Reading %s: incomplete ListEgressProxyRuleGroups result", egressProxyRuleGroupsDataSourceTypeName), listWarning)
		}
		items = allItems
	}

	seenGroups := make(map[string]struct{}, len(items))
	ids := make([]string, 0, len(items))
	groups := make([]egressProxyRuleGroupSummaryModel, 0, len(items))
	for _, item := range items {
		id := objectString(item, "EgressProxyRuleGroupId")
		if id == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.EgressProxyRuleGroups", egressProxyRuleGroupsDataSourceTypeName),
				"every rule group must contain a non-empty EgressProxyRuleGroupId",
			)
			return
		}
		if _, duplicate := seenGroups[id]; duplicate {
			continue
		}
		seenGroups[id] = struct{}{}
		if len(idFilter) > 0 {
			if _, ok := idFilter[id]; !ok {
				continue
			}
		}
		name := objectString(item, "EgressProxyRuleGroupName")
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		if !model.Name.IsNull() && !model.Name.IsUnknown() && model.Name.ValueString() != "" && name != model.Name.ValueString() {
			continue
		}
		tags, tagDiags := types.MapValueFrom(ctx, types.StringType, tagsFromObject(item))
		resp.Diagnostics.Append(tagDiags...)
		ids = append(ids, id)
		groups = append(groups, egressProxyRuleGroupSummaryModel{
			Id:                       types.StringValue(id),
			EgressProxyRuleGroupId:   types.StringValue(id),
			EgressProxyRuleGroupName: types.StringValue(name),
			Description:              types.StringValue(objectString(item, "Description")),
			EgressProxyIpPoolId:      types.StringValue(objectString(item, "EgressProxyIpPoolId")),
			Status:                   types.StringValue(objectString(item, "Status")),
			CreateTime:               types.StringValue(timeString(item, "CreateTime")),
			ResourceGroupId:          types.StringValue(objectString(item, "ResourceGroupId")),
			Tags:                     tags,
		})
	}

	idsList, idDiags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(idDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	sortedIds := append([]string(nil), ids...)
	sort.Strings(sortedIds)
	model.Id = types.StringValue(helper.DataResourceIdHash(sortedIds))
	model.Ids = idsList
	model.RuleGroups = groups
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
