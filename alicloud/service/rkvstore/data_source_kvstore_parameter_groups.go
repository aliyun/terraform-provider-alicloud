package rkvstore

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	parameterGroupsTypeName = "alicloud_kvstore_parameter_groups"
	// parameterGroupsReadTimeout bounds one complete data source read, including the
	// per-group DescribeParameterGroup calls when enable_details is set.
	parameterGroupsReadTimeout = 5 * time.Minute
)

var (
	_ datasource.DataSource              = &parameterGroupsDataSource{}
	_ datasource.DataSourceWithConfigure = &parameterGroupsDataSource{}
)

func NewParameterGroupsDataSource() datasource.DataSource {
	return &parameterGroupsDataSource{}
}

type parameterGroupsDataSource struct {
	fwadapt.DataSourceBase
}

type parameterGroupsModel struct {
	Ids             types.List   `tfsdk:"ids"`
	NameRegex       types.String `tfsdk:"name_regex"`
	DbType          types.String `tfsdk:"db_type"`
	EngineVersion   types.String `tfsdk:"engine_version"`
	OutputFile      types.String `tfsdk:"output_file"`
	EnableDetails   types.Bool   `tfsdk:"enable_details"`
	Id              types.String `tfsdk:"id"`
	Names           types.List   `tfsdk:"names"`
	ParameterGroups types.List   `tfsdk:"groups"`
}

// parameterGroupDetailAttrTypes describes one entry of the param_detail list of
// a group, mirroring the ParamGroupsDetails array of DescribeParameterGroup.
var parameterGroupDetailAttrTypes = map[string]attr.Type{
	"param_name":  types.StringType,
	"param_value": types.StringType,
}

// parameterGroupsAttrTypes describes one element of the groups list, mirroring
// the ParameterGroups array of DescribeParameterGroups.
var parameterGroupsAttrTypes = map[string]attr.Type{
	"id":                   types.StringType,
	"parameter_group_id":   types.StringType,
	"parameter_group_name": types.StringType,
	"parameter_group_desc": types.StringType,
	"category":             types.StringType,
	"engine":               types.StringType,
	"engine_version":       types.StringType,
	"created":              types.StringType,
	"modified":             types.StringType,
	"param_detail":         types.ListType{ElemType: types.ObjectType{AttrTypes: parameterGroupDetailAttrTypes}},
}

// parameterGroupAttrValues builds the attribute values of one groups element
// from the same string mapping that output_file writes, so the two outputs
// cannot drift apart when a field is added; param_detail carries the detail
// list built for this group.
func parameterGroupAttrValues(mapping map[string]interface{}, paramDetail types.List) map[string]attr.Value {
	values := make(map[string]attr.Value, len(parameterGroupsAttrTypes))
	for name := range parameterGroupsAttrTypes {
		if name == "param_detail" {
			values[name] = paramDetail
			continue
		}
		values[name] = types.StringValue(convert.Interface2String(mapping[name]))
	}
	return values
}

// parameterGroupEngineVersionFilter maps the configured engine_version filter onto the
// canonical request form the list API compares against, so a short configured spelling
// such as "5" is not dropped by the server's exact string filter.
func parameterGroupEngineVersionFilter(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return canonicalEngineVersion(value.ValueString())
}

func (d *parameterGroupsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = parameterGroupsTypeName
}

func (d *parameterGroupsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the KVStore (Redis) parameter groups available to the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of parameter group IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by parameter group name.",
			},
			"db_type": schema.StringAttribute{
				Optional:    true,
				Description: "The engine type used to filter results. Valid values: `redis`, `tair_pena` and `tair_pdb`.",
			},
			"engine_version": schema.StringAttribute{
				Optional:    true,
				Description: "The engine version used to filter results, for example `5.0`.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"enable_details": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to query the parameter list of every matched group via DescribeParameterGroup. Default is `false`.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, which is derived from the query condition.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of parameter group names.",
			},
			"groups": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: parameterGroupsAttrTypes},
				Description: "The list of parameter groups. Each element contains `id`, `parameter_group_id`, `parameter_group_name`, `parameter_group_desc`, `category`, `engine`, `engine_version`, `created`, `modified` and, when `enable_details` is set, `param_detail`.",
			},
		},
	}
}

func (d *parameterGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	const action = "DescribeParameterGroups"

	var config parameterGroupsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One operation budget covers the list call and every DescribeParameterGroup detail
	// call, so the per-group lookups cannot add up to N times a single-call timeout.
	opCtx, cancel := context.WithTimeout(ctx, parameterGroupsReadTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := map[string]interface{}{
		"RegionId": d.Meta().RegionId,
	}

	setString := func(key string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
			request[key] = value.ValueString()
		}
	}

	setString("DbType", config.DbType)
	if version := parameterGroupEngineVersionFilter(config.EngineVersion); version != "" {
		request["EngineVersion"] = version
	}

	idsMap := make(map[string]string)
	if !config.Ids.IsNull() && !config.Ids.IsUnknown() {
		ids := make([]string, 0, len(config.Ids.Elements()))
		resp.Diagnostics.Append(config.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, v := range ids {
			idsMap[v] = v
		}
	}

	var nameRegex *regexp.Regexp
	if v := config.NameRegex.ValueString(); !config.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", parameterGroupsTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	enableDetails := !config.EnableDetails.IsNull() && !config.EnableDetails.IsUnknown() && config.EnableDetails.ValueBool()

	response, err := callParameterGroupAPI(opCtx, d.Meta(), parameterGroupReadPolicy, time.Until(deadline), action, request)
	logs.AddDebug(action, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", parameterGroupsTypeName, action),
			err.Error(),
		)
		return
	}

	rawGroups, err := parameterGroupObjects(response)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: unexpected %s response", parameterGroupsTypeName, action),
			err.Error(),
		)
		return
	}

	dbType := ""
	if !config.DbType.IsNull() && !config.DbType.IsUnknown() {
		dbType = config.DbType.ValueString()
	}
	engineVersion := ""
	if !config.EngineVersion.IsNull() && !config.EngineVersion.IsUnknown() {
		engineVersion = config.EngineVersion.ValueString()
	}

	var objects []map[string]interface{}
	for _, item := range rawGroups {
		if len(idsMap) > 0 {
			if _, ok := idsMap[parameterGroupString(item, "ParamGroupId")]; !ok {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(parameterGroupString(item, "ParameterGroupName")) {
			continue
		}
		// DescribeParameterGroups declares DbType and EngineVersion filters, but a response
		// can still carry groups that match neither; applying both filters locally keeps the
		// documented narrowing guaranteed.
		if dbType != "" && parameterGroupString(item, "Engine") != dbType {
			continue
		}
		if engineVersion != "" && !engineVersionsEqual(parameterGroupString(item, "EngineVersion"), engineVersion) {
			continue
		}
		objects = append(objects, item)
	}

	ids := make([]string, 0, len(objects))
	names := make([]string, 0, len(objects))
	s := make([]map[string]interface{}, 0, len(objects))
	items := make([]attr.Value, 0, len(objects))
	for _, object := range objects {
		paramGroupId := parameterGroupString(object, "ParamGroupId")
		parameterGroupName := parameterGroupString(object, "ParameterGroupName")
		mapping := map[string]interface{}{
			"id":                   paramGroupId,
			"parameter_group_id":   paramGroupId,
			"parameter_group_name": parameterGroupName,
			"parameter_group_desc": parameterGroupString(object, "ParameterGroupDesc"),
			"category":             parameterGroupCategoryString(object["Category"]),
			"engine":               parameterGroupString(object, "Engine"),
			"engine_version":       canonicalEngineVersion(parameterGroupString(object, "EngineVersion")),
			"created":              parameterGroupString(object, "Created"),
			"modified":             parameterGroupString(object, "Modified"),
		}

		// The list response carries no parameter entries; DescribeParameterGroup
		// supplies them, so param_detail is only filled in when enable_details is set.
		var paramDetail types.List = types.ListNull(types.ObjectType{AttrTypes: parameterGroupDetailAttrTypes})
		if enableDetails {
			detailObject, err := describeParameterGroup(opCtx, d.Meta(), paramGroupId, time.Until(deadline))
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: calling DescribeParameterGroup", parameterGroupsTypeName),
					err.Error(),
				)
				return
			}
			detailElements := make([]attr.Value, 0)
			detailMappings := make([]map[string]interface{}, 0)
			if detailObject != nil {
				if rawDetails, ok := detailObject["ParamGroupsDetails"].([]interface{}); ok {
					for _, v := range rawDetails {
						detail, ok := v.(map[string]interface{})
						if !ok {
							continue
						}
						detailElements = append(detailElements, types.ObjectValueMust(parameterGroupDetailAttrTypes, map[string]attr.Value{
							"param_name":  types.StringValue(parameterGroupString(detail, "ParamName")),
							"param_value": types.StringValue(parameterGroupString(detail, "ParamValue")),
						}))
						detailMappings = append(detailMappings, map[string]interface{}{
							"param_name":  parameterGroupString(detail, "ParamName"),
							"param_value": parameterGroupString(detail, "ParamValue"),
						})
					}
				}
			}
			paramDetailList, diags := types.ListValue(types.ObjectType{AttrTypes: parameterGroupDetailAttrTypes}, detailElements)
			if diags.HasError() {
				resp.Diagnostics.Append(diags...)
				return
			}
			paramDetail = paramDetailList
			// Written unconditionally so output_file mirrors the state: a group
			// without parameter details carries an empty list in both.
			mapping["param_detail"] = detailMappings
		}

		ids = append(ids, paramGroupId)
		names = append(names, parameterGroupName)
		s = append(s, mapping)

		items = append(items, types.ObjectValueMust(parameterGroupsAttrTypes, parameterGroupAttrValues(mapping, paramDetail)))
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	groups, diags := types.ListValue(types.ObjectType{AttrTypes: parameterGroupsAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.ParameterGroups = groups

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, s); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", parameterGroupsTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
