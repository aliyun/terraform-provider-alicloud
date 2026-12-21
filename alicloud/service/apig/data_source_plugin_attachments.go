package apig

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const pluginAttachmentsDataSourceTypeName = "alicloud_apig_plugin_attachments"

var (
	_ datasource.DataSource              = (*pluginAttachmentsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*pluginAttachmentsDataSource)(nil)
)

func NewPluginAttachmentsDataSource() datasource.DataSource {
	return &pluginAttachmentsDataSource{}
}

type pluginAttachmentsDataSource struct {
	fwadapt.DataSourceBase
}

type pluginAttachmentsDataSourceModel struct {
	Id                 types.String                          `tfsdk:"id"`
	Ids                types.List                            `tfsdk:"ids"`
	PluginId           types.String                          `tfsdk:"plugin_id"`
	GatewayId          types.String                          `tfsdk:"gateway_id"`
	EnvironmentId      types.String                          `tfsdk:"environment_id"`
	AttachResourceType types.String                          `tfsdk:"attach_resource_type"`
	AttachResourceId   types.String                          `tfsdk:"attach_resource_id"`
	OutputFile         types.String                          `tfsdk:"output_file"`
	Attachments        []pluginAttachmentDataSourceItemModel `tfsdk:"attachments"`
}

type pluginAttachmentDataSourceItemModel struct {
	PluginAttachmentId      types.String `tfsdk:"plugin_attachment_id"`
	PluginId                types.String `tfsdk:"plugin_id"`
	PluginConfig            types.String `tfsdk:"plugin_config"`
	AttachResourceType      types.String `tfsdk:"attach_resource_type"`
	EnvironmentId           types.String `tfsdk:"environment_id"`
	AttachResourceIds       types.List   `tfsdk:"attach_resource_ids"`
	Enable                  types.Bool   `tfsdk:"enable"`
	AttachResourceId        types.String `tfsdk:"attach_resource_id"`
	AttachResourceNames     types.List   `tfsdk:"attach_resource_names"`
	AttachResourceParentIds types.List   `tfsdk:"attach_resource_parent_ids"`
	PluginClassName         types.String `tfsdk:"plugin_class_name"`
	PluginClassType         types.String `tfsdk:"plugin_class_type"`
	ExecuteStage            types.String `tfsdk:"execute_stage"`
	ExecutePriority         types.String `tfsdk:"execute_priority"`
}

func (d *pluginAttachmentsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = pluginAttachmentsDataSourceTypeName
}

func (d *pluginAttachmentsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of APIG plugin attachments available in the account and region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of plugin attachment IDs used to filter the results. When omitted, all attachments that match the other filters are returned; when set, the returned list is the intersection of the configured IDs and the other filters, so an explicitly empty list yields no attachments.",
			},
			"plugin_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the plugin, sent to the server as the `pluginId` filter and also applied on the provider side.",
			},
			"gateway_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the gateway instance, sent to the server as the `gatewayId` filter. It narrows the result set only and is not exported per item.",
			},
			"environment_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the APIG environment, sent to the server as the `environmentId` filter and also applied on the provider side.",
			},
			"attach_resource_type": schema.StringAttribute{
				Optional:    true,
				Description: "The type of the attachment targets, sent to the server as the `attachResourceTypes` filter and also applied on the provider side. Multiple types can be passed as a comma-separated string, for example `HttpApi,Operation`. Valid values: `HttpApi`, `Operation`, `GatewayRoute`, `Gateway`, `GatewayDomain`. A single `Operation` or `GatewayRoute` value also requests `withParentResource=true` so parent resource IDs are populated.",
			},
			"attach_resource_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of an attachment target, sent to the server as the `attachResourceId` filter and also applied on the provider side.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "Save the result to the file after running the data source.",
			},
			"attachments": schema.ListAttribute{
				Computed:    true,
				Sensitive:   true,
				ElementType: pluginAttachmentDataSourceItemObjectType(),
				Description: "A list of plugin attachments that match the configured filters. Each item contains the attachment identity, its targets and the plugin information. `attach_resource_parent_ids` is populated when `attach_resource_type` is a single `Operation` or `GatewayRoute` value, because the provider requests `withParentResource=true` for those queries; for other or multiple types it may be empty.",
			},
		},
	}
}

func pluginAttachmentDataSourceItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"plugin_attachment_id":       types.StringType,
		"plugin_id":                  types.StringType,
		"plugin_config":              types.StringType,
		"attach_resource_type":       types.StringType,
		"environment_id":             types.StringType,
		"attach_resource_ids":        types.ListType{ElemType: types.StringType},
		"enable":                     types.BoolType,
		"attach_resource_id":         types.StringType,
		"attach_resource_names":      types.ListType{ElemType: types.StringType},
		"attach_resource_parent_ids": types.ListType{ElemType: types.StringType},
		"plugin_class_name":          types.StringType,
		"plugin_class_type":          types.StringType,
		"execute_stage":              types.StringType,
		"execute_priority":           types.StringType,
	}}
}

type pluginAttachmentDataSourceFilters struct {
	query                 map[string]*string
	pluginId              string
	gatewayId             string
	environmentId         string
	attachResourceTypeRaw string
	attachResourceTypes   []string
	attachResourceId      string
}

// pluginAttachmentDataSourceBuildFilters maps the configured data source
// filters to the ListPluginAttachments query. A single Operation or
// GatewayRoute type also requests withParentResource, which the API requires
// together with a single attachResourceTypes value so parentResourceInfo is
// populated.
func pluginAttachmentDataSourceBuildFilters(state pluginAttachmentsDataSourceModel) pluginAttachmentDataSourceFilters {
	filters := pluginAttachmentDataSourceFilters{
		query:                 make(map[string]*string),
		pluginId:              pluginAttachmentFilterValue(state.PluginId),
		gatewayId:             pluginAttachmentFilterValue(state.GatewayId),
		environmentId:         pluginAttachmentFilterValue(state.EnvironmentId),
		attachResourceTypeRaw: pluginAttachmentFilterValue(state.AttachResourceType),
		attachResourceId:      pluginAttachmentFilterValue(state.AttachResourceId),
	}
	for _, value := range strings.Split(filters.attachResourceTypeRaw, ",") {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			filters.attachResourceTypes = append(filters.attachResourceTypes, trimmed)
		}
	}
	if filters.pluginId != "" {
		filters.query["pluginId"] = helper.StringPointer(filters.pluginId)
	}
	if filters.gatewayId != "" {
		filters.query["gatewayId"] = helper.StringPointer(filters.gatewayId)
	}
	if filters.environmentId != "" {
		filters.query["environmentId"] = helper.StringPointer(filters.environmentId)
	}
	if len(filters.attachResourceTypes) > 0 {
		filters.query["attachResourceTypes"] = helper.StringPointer(strings.Join(filters.attachResourceTypes, ","))
	}
	if filters.attachResourceId != "" {
		filters.query["attachResourceId"] = helper.StringPointer(filters.attachResourceId)
	}
	if len(filters.attachResourceTypes) == 1 &&
		(filters.attachResourceTypes[0] == "Operation" || filters.attachResourceTypes[0] == "GatewayRoute") {
		filters.query["withParentResource"] = helper.StringPointer("true")
	}
	return filters
}

// match reports whether a returned attachment satisfies the configured
// filters on the provider side. gateway_id is only sent as a server-side
// filter because ListPluginAttachments does not report the gateway per item.
func (f pluginAttachmentDataSourceFilters) match(object map[string]interface{}, idsConfigured bool, idSet map[string]bool) bool {
	id := pluginAttachmentIDFromObject(object)
	if idsConfigured && !idSet[id] {
		return false
	}
	environmentId, _ := pluginAttachmentEnvironmentInfo(object)
	itemPluginId, _ := object["pluginId"].(string)
	attachResourceIds, _, attachResourceType := pluginAttachmentResourceInfos(object)
	if f.pluginId != "" && itemPluginId != f.pluginId {
		return false
	}
	if f.environmentId != "" && environmentId != f.environmentId {
		return false
	}
	if len(f.attachResourceTypes) > 0 && !pluginAttachmentContains(f.attachResourceTypes, attachResourceType) {
		return false
	}
	if f.attachResourceId != "" && !pluginAttachmentContains(attachResourceIds, f.attachResourceId) {
		return false
	}
	return true
}

func (d *pluginAttachmentsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state pluginAttachmentsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	filters := pluginAttachmentDataSourceBuildFilters(state)
	pluginIdFilter := filters.pluginId
	gatewayIdFilter := filters.gatewayId
	environmentIdFilter := filters.environmentId
	attachResourceTypeFilter := filters.attachResourceTypeRaw

	idsConfigured := !state.Ids.IsNull() && !state.Ids.IsUnknown()
	configuredIds, diags := pluginAttachmentStringList(ctx, state.Ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	idSet := make(map[string]bool, len(configuredIds))
	for _, id := range configuredIds {
		idSet[id] = true
	}

	items := make([]map[string]interface{}, 0)
	if !idsConfigured || len(configuredIds) > 0 {
		var err error
		items, err = NewService(d.Meta()).ListApigPluginAttachments(ctx, filters.query)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling ListPluginAttachments", pluginAttachmentsDataSourceTypeName),
				err.Error(),
			)
			return
		}
	}

	result := make([]map[string]interface{}, 0, len(items))
	for _, object := range items {
		if !filters.match(object, idsConfigured, idSet) {
			continue
		}
		result = append(result, object)
	}

	attachments := make([]pluginAttachmentDataSourceItemModel, 0, len(result))
	resultIds := make([]string, 0, len(result))
	for _, object := range result {
		id := pluginAttachmentIDFromObject(object)
		resultIds = append(resultIds, id)
		environmentId, _ := pluginAttachmentEnvironmentInfo(object)
		attachResourceIds, attachResourceNames, attachResourceType := pluginAttachmentResourceInfos(object)
		pluginId, _ := object["pluginId"].(string)
		pluginConfig, _ := object["pluginConfig"].(string)
		enable, _ := object["enable"].(bool)
		className, classType, executeStage, executePriority := pluginAttachmentClassInfoValues(object["pluginClassInfo"])
		item := pluginAttachmentDataSourceItemModel{
			PluginAttachmentId:      pluginAttachmentStringValue(id),
			PluginId:                pluginAttachmentStringValue(pluginId),
			PluginConfig:            pluginAttachmentStringValue(pluginConfig),
			AttachResourceType:      pluginAttachmentStringValue(attachResourceType),
			EnvironmentId:           pluginAttachmentStringValue(environmentId),
			AttachResourceIds:       pluginAttachmentListValue(ctx, attachResourceIds),
			Enable:                  types.BoolValue(enable),
			AttachResourceNames:     pluginAttachmentListValue(ctx, attachResourceNames),
			AttachResourceParentIds: pluginAttachmentParentIdsValue(ctx, object),
			PluginClassName:         pluginAttachmentStringValue(className),
			PluginClassType:         pluginAttachmentStringValue(classType),
			ExecuteStage:            pluginAttachmentStringValue(executeStage),
			ExecutePriority:         pluginAttachmentStringValue(executePriority),
		}
		if len(attachResourceIds) > 0 {
			item.AttachResourceId = types.StringValue(attachResourceIds[0])
		} else {
			item.AttachResourceId = types.StringNull()
		}
		attachments = append(attachments, item)
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, resultIds)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	idKey := "unset"
	if idsConfigured {
		normalizedIds := append([]string(nil), configuredIds...)
		sort.Strings(normalizedIds)
		dedupedIds := make([]string, 0, len(normalizedIds))
		for _, id := range normalizedIds {
			if len(dedupedIds) == 0 || dedupedIds[len(dedupedIds)-1] != id {
				dedupedIds = append(dedupedIds, id)
			}
		}
		idKey = "set:" + strings.Join(dedupedIds, ",")
	}
	state.Id = types.StringValue(helper.DataResourceIdHash([]string{
		idKey,
		pluginIdFilter,
		gatewayIdFilter,
		environmentIdFilter,
		attachResourceTypeFilter,
		filters.attachResourceId,
	}))
	state.Ids = idsList
	state.Attachments = attachments
	if err := pluginAttachmentWriteOutputFile(state.OutputFile, result); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", pluginAttachmentsDataSourceTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func pluginAttachmentFilterValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

// pluginAttachmentClassInfoValues reads the flat plugin class fields exported
// by the data source: the list nesting of the resource cannot be expressed in
// the data source item schema without a nested attribute.
func pluginAttachmentClassInfoValues(raw interface{}) (string, string, string, string) {
	info, _ := raw.(map[string]interface{})
	if len(info) == 0 {
		return "", "", "", ""
	}
	name, _ := info["name"].(string)
	classType, _ := info["type"].(string)
	executeStage, _ := info["executeStage"].(string)
	executePriority := pluginAttachmentNumberString(info["executePriority"])
	return name, classType, executeStage, executePriority
}

func pluginAttachmentParentIdsValue(ctx context.Context, object map[string]interface{}) types.List {
	parentIds := make([]string, 0)
	if parentResourceInfo, ok := object["parentResourceInfo"].(map[string]interface{}); ok {
		if apiInfo, ok := parentResourceInfo["apiInfo"].(map[string]interface{}); ok {
			if v, _ := apiInfo["httpApiId"].(string); v != "" {
				parentIds = append(parentIds, v)
			}
		}
	}
	if len(parentIds) == 0 {
		return types.ListNull(types.StringType)
	}
	return pluginAttachmentListValue(ctx, parentIds)
}

func pluginAttachmentContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func pluginAttachmentWriteOutputFile(output types.String, records []map[string]interface{}) error {
	if output.IsNull() || output.IsUnknown() || output.ValueString() == "" {
		return nil
	}
	return helper.WriteToFilePrivate(output.ValueString(), records)
}
