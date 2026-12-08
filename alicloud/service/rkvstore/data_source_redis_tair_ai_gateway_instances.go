package rkvstore

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const tairAIGatewayInstancesTypeName = "alicloud_redis_tair_ai_gateway_instances"

var (
	_ datasource.DataSource              = &tairAIGatewayInstancesDataSource{}
	_ datasource.DataSourceWithConfigure = &tairAIGatewayInstancesDataSource{}
)

// tairAIGatewayNameRegexValidator rejects a name_regex value that does not compile, so the error
// surfaces at plan time instead of aborting the data source read.
type tairAIGatewayNameRegexValidator struct{}

func (v tairAIGatewayNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v tairAIGatewayNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v tairAIGatewayNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func NewRedisTairAIGatewayInstancesDataSource() datasource.DataSource {
	return &tairAIGatewayInstancesDataSource{}
}

type tairAIGatewayInstancesDataSource struct {
	fwadapt.DataSourceBase
}

type tairAIGatewayInstancesModel struct {
	Id              types.String                     `tfsdk:"id"`
	Ids             types.List                       `tfsdk:"ids"`
	NameRegex       types.String                     `tfsdk:"name_regex"`
	Names           types.List                       `tfsdk:"names"`
	Status          types.String                     `tfsdk:"status"`
	ChargeType      types.String                     `tfsdk:"charge_type"`
	VpcId           types.String                     `tfsdk:"vpc_id"`
	VSwitchId       types.String                     `tfsdk:"v_switch_id"`
	ZoneId          types.String                     `tfsdk:"zone_id"`
	ResourceGroupId types.String                     `tfsdk:"resource_group_id"`
	SearchKey       types.String                     `tfsdk:"search_key"`
	Tags            types.Map                        `tfsdk:"tags"`
	Instances       []tairAIGatewayInstanceItemModel `tfsdk:"instances"`
}

type tairAIGatewayInstanceItemModel struct {
	InstanceId      types.String `tfsdk:"instance_id"`
	InstanceName    types.String `tfsdk:"instance_name"`
	Status          types.String `tfsdk:"status"`
	RegionId        types.String `tfsdk:"region_id"`
	ChargeType      types.String `tfsdk:"charge_type"`
	VpcId           types.String `tfsdk:"vpc_id"`
	VSwitchId       types.String `tfsdk:"v_switch_id"`
	ZoneId          types.String `tfsdk:"zone_id"`
	ResourceGroupId types.String `tfsdk:"resource_group_id"`
	CreateTime      types.String `tfsdk:"create_time"`
	Tags            types.Map    `tfsdk:"tags"`
}

var tairAIGatewayInstanceItemObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"instance_id":       types.StringType,
	"instance_name":     types.StringType,
	"status":            types.StringType,
	"region_id":         types.StringType,
	"charge_type":       types.StringType,
	"vpc_id":            types.StringType,
	"v_switch_id":       types.StringType,
	"zone_id":           types.StringType,
	"resource_group_id": types.StringType,
	"create_time":       types.StringType,
	"tags":              types.MapType{ElemType: types.StringType},
}}

func (d *tairAIGatewayInstancesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = tairAIGatewayInstancesTypeName
}

func (d *tairAIGatewayInstancesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Redis Tair AI gateway instances available in the current region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across " +
					"refreshes.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of instance IDs to filter results. The values are sent to the server as the " +
					"`InstanceIds` parameter and are also applied on the provider side, so a server that ignores the " +
					"parameter cannot widen the result.",
			},
			"name_regex": schema.StringAttribute{
				Optional: true,
				Description: "A regex string to filter results by instance name. The filter is applied on the " +
					"provider side after the server returns the full list.",
				Validators: []validator.String{
					tairAIGatewayNameRegexValidator{},
				},
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of instance names that match the configured filters.",
			},
			"status": schema.StringAttribute{
				Optional: true,
				Description: "The status to filter instances. The value is sent to the server as the " +
					"`InstanceStatus` parameter and is also applied on the provider side.",
			},
			"charge_type": schema.StringAttribute{
				Optional: true,
				Description: "The billing method to filter instances. The value is sent to the server as the " +
					"`ChargeType` parameter and is also applied on the provider side.",
				Validators: []validator.String{
					stringvalidator.OneOf("PrePaid", "PostPaid"),
				},
			},
			"vpc_id": schema.StringAttribute{
				Optional: true,
				Description: "The VPC ID to filter instances. The value is sent to the server as the `VpcId` " +
					"parameter and is also applied on the provider side.",
			},
			"v_switch_id": schema.StringAttribute{
				Optional: true,
				Description: "The vSwitch ID to filter instances. The value is sent to the server as the " +
					"`VSwitchId` parameter and is also applied on the provider side.",
			},
			"zone_id": schema.StringAttribute{
				Optional: true,
				Description: "The zone ID to filter instances. The value is sent to the server as the `ZoneId` " +
					"parameter and is also applied on the provider side.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional: true,
				Description: "The resource group ID to filter instances. The ListInstances operation declares no " +
					"server-side resource group filter, so this filter is applied on the provider side.",
			},
			"search_key": schema.StringAttribute{
				Optional: true,
				Description: "The keyword used by the server to filter instances, for example an instance ID. " +
					"The value is sent to the server as the `SearchKey` parameter.",
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "A map of tags assigned to the instances. An instance must carry every configured tag " +
					"to be returned. The ListInstances operation declares no server-side tag filter, so this filter " +
					"is applied on the provider side.",
			},
			"instances": schema.ListAttribute{
				Computed:    true,
				ElementType: tairAIGatewayInstanceItemObjectType,
				Description: "A list of Tair AI gateway instances that match the configured filters, sorted by " +
					"instance ID.",
			},
		},
	}
}

func (d *tairAIGatewayInstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model tairAIGatewayInstancesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", tairAIGatewayInstancesTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	ids := make([]string, 0)
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	tags := make(map[string]string)
	if !model.Tags.IsNull() && !model.Tags.IsUnknown() {
		resp.Diagnostics.Append(model.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Every declared server-side filter is also applied on the provider side, so a server that
	// ignores a parameter cannot widen the result.
	request := make(map[string]interface{})
	if len(ids) > 0 {
		sorted := append([]string(nil), ids...)
		sort.Strings(sorted)
		// InstanceIds is a plain string parameter: multiple IDs are passed comma-separated.
		request["InstanceIds"] = strings.Join(sorted, ",")
	}
	setRequestString(request, "SearchKey", model.SearchKey)
	setRequestString(request, "InstanceStatus", model.Status)
	setRequestString(request, "ChargeType", model.ChargeType)
	setRequestString(request, "VpcId", model.VpcId)
	setRequestString(request, "VSwitchId", model.VSwitchId)
	setRequestString(request, "ZoneId", model.ZoneId)

	redisService := NewRedisServiceV2(d.Meta())
	items, err := redisService.DescribeTairAIGatewayInstances(ctx, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeTairAIGatewayInstances", tairAIGatewayInstancesTypeName),
			err.Error(),
		)
		return
	}

	resourceGroupId := model.ResourceGroupId.ValueString()
	matched := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		instanceId := tairAIGatewayString(item["InstanceId"]).ValueString()
		if len(idSet) > 0 {
			if _, ok := idSet[instanceId]; !ok {
				continue
			}
		}
		if !model.Status.IsNull() && !model.Status.IsUnknown() && tairAIGatewayString(item["InstanceStatus"]).ValueString() != model.Status.ValueString() {
			continue
		}
		if !model.ChargeType.IsNull() && !model.ChargeType.IsUnknown() && tairAIGatewayString(item["ChargeType"]).ValueString() != model.ChargeType.ValueString() {
			continue
		}
		if !model.VpcId.IsNull() && !model.VpcId.IsUnknown() && tairAIGatewayString(item["VpcId"]).ValueString() != model.VpcId.ValueString() {
			continue
		}
		if !model.VSwitchId.IsNull() && !model.VSwitchId.IsUnknown() && tairAIGatewayString(item["VSwitchId"]).ValueString() != model.VSwitchId.ValueString() {
			continue
		}
		if !model.ZoneId.IsNull() && !model.ZoneId.IsUnknown() && tairAIGatewayString(item["ZoneId"]).ValueString() != model.ZoneId.ValueString() {
			continue
		}
		if !model.ResourceGroupId.IsNull() && !model.ResourceGroupId.IsUnknown() && tairAIGatewayString(item["ResourceGroupId"]).ValueString() != resourceGroupId {
			continue
		}
		if nameRegex != nil && !nameRegex.MatchString(tairAIGatewayString(item["InstanceName"]).ValueString()) {
			continue
		}
		if !tairAIGatewayTagsMatch(item, tags) {
			continue
		}
		matched = append(matched, item)
	}
	sort.Slice(matched, func(i, j int) bool {
		return tairAIGatewayString(matched[i]["InstanceId"]).ValueString() < tairAIGatewayString(matched[j]["InstanceId"]).ValueString()
	})

	matchedIds := make([]string, 0, len(matched))
	names := make([]string, 0, len(matched))
	instances := make([]tairAIGatewayInstanceItemModel, 0, len(matched))
	for _, item := range matched {
		matchedIds = append(matchedIds, tairAIGatewayString(item["InstanceId"]).ValueString())
		names = append(names, tairAIGatewayString(item["InstanceName"]).ValueString())
		instance, diags := tairAIGatewayInstanceItemFromAPI(ctx, item)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		instances = append(instances, instance)
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(tairAIGatewayInstancesDataSourceId(&model, tags, ids))
	// The output ids are the matched set, not the configured filter: a configured id that does
	// not match the other filters must not appear in the output, and the order follows the
	// sorted instances list.
	model.Ids = idsList
	model.Names = namesList
	model.Instances = instances
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// tairAIGatewayInstanceItemFromAPI maps one DescribeTairAIGatewayInstances item to the data source
// instance model.
func tairAIGatewayInstanceItemFromAPI(ctx context.Context, item map[string]interface{}) (tairAIGatewayInstanceItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	tags := tairAIGatewayTagsFromAPI(item)
	tagsMap, d := types.MapValueFrom(ctx, types.StringType, tags)
	diags.Append(d...)
	if diags.HasError() {
		return tairAIGatewayInstanceItemModel{}, diags
	}
	return tairAIGatewayInstanceItemModel{
		InstanceId:      tairAIGatewayString(item["InstanceId"]),
		InstanceName:    tairAIGatewayString(item["InstanceName"]),
		Status:          tairAIGatewayString(item["InstanceStatus"]),
		RegionId:        tairAIGatewayString(item["RegionId"]),
		ChargeType:      tairAIGatewayString(item["ChargeType"]),
		VpcId:           tairAIGatewayString(item["VpcId"]),
		VSwitchId:       tairAIGatewayString(item["VSwitchId"]),
		ZoneId:          tairAIGatewayString(item["ZoneId"]),
		ResourceGroupId: tairAIGatewayString(item["ResourceGroupId"]),
		CreateTime:      tairAIGatewayString(item["CreateTime"]),
		Tags:            tagsMap,
	}, diags
}

// tairAIGatewayTagsFromAPI extracts the Tags.Tag array of a list item into a map. The RPC response
// nests the tags under "Tags" -> "Tag".
func tairAIGatewayTagsFromAPI(item map[string]interface{}) map[string]string {
	tags := make(map[string]string)
	tagsRaw, ok := item["Tags"].(map[string]interface{})
	if !ok {
		return tags
	}
	list, ok := tagsRaw["Tag"].([]interface{})
	if !ok {
		return tags
	}
	for _, v := range list {
		tag, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		key := tairAIGatewayString(tag["Key"]).ValueString()
		if key != "" {
			tags[key] = tairAIGatewayString(tag["Value"]).ValueString()
		}
	}
	return tags
}

// tairAIGatewayTagsMatch reports whether the item carries every configured tag.
func tairAIGatewayTagsMatch(item map[string]interface{}, want map[string]string) bool {
	if len(want) == 0 {
		return true
	}
	have := tairAIGatewayTagsFromAPI(item)
	for k, v := range want {
		if got, ok := have[k]; !ok || got != v {
			return false
		}
	}
	return true
}

// tairAIGatewayInstancesDataSourceId derives the data source ID from the filters in a stable order
// so the ID only changes when the filters change. Every filter is rendered as key=value pairs: a
// bare value list would collide across filters (name_regex "Normal" and status "Normal" both
// render [Normal]) and across values containing spaces.
func tairAIGatewayInstancesDataSourceId(model *tairAIGatewayInstancesModel, tags map[string]string, ids []string) string {
	filters := make([]string, 0, 8)
	addFilter := func(name string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
			filters = append(filters, fmt.Sprintf("%s=%s", name, value.ValueString()))
		}
	}
	addFilter("name_regex", model.NameRegex)
	addFilter("status", model.Status)
	addFilter("charge_type", model.ChargeType)
	addFilter("vpc_id", model.VpcId)
	addFilter("v_switch_id", model.VSwitchId)
	addFilter("zone_id", model.ZoneId)
	addFilter("resource_group_id", model.ResourceGroupId)
	addFilter("search_key", model.SearchKey)
	if len(ids) > 0 {
		sortedIds := append([]string(nil), ids...)
		sort.Strings(sortedIds)
		filters = append(filters, fmt.Sprintf("ids=%s", strings.Join(sortedIds, ",")))
	}
	tagKeys := make([]string, 0, len(tags))
	for k := range tags {
		tagKeys = append(tagKeys, k)
	}
	sort.Strings(tagKeys)
	for _, k := range tagKeys {
		filters = append(filters, fmt.Sprintf("tag:%s=%s", k, tags[k]))
	}
	return fmt.Sprintf("%s:%s", tairAIGatewayInstancesTypeName, strings.Join(filters, ";"))
}
