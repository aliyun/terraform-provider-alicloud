package emrserverlessspark

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	workspacesTypeName = "alicloud_emr_serverless_spark_workspaces"
)

var (
	_ datasource.DataSource              = &workspacesDataSource{}
	_ datasource.DataSourceWithConfigure = &workspacesDataSource{}
)

func NewWorkspacesDataSource() datasource.DataSource {
	return &workspacesDataSource{}
}

type workspacesDataSource struct {
	fwadapt.DataSourceBase
}

type workspacesModel struct {
	Id              types.String     `tfsdk:"id"`
	Ids             types.List       `tfsdk:"ids"`
	NameRegex       types.String     `tfsdk:"name_regex"`
	Names           types.List       `tfsdk:"names"`
	Name            types.String     `tfsdk:"name"`
	Status          types.String     `tfsdk:"status"`
	ResourceGroupId types.String     `tfsdk:"resource_group_id"`
	Tags            types.Map        `tfsdk:"tags"`
	Workspaces      []workspaceModel `tfsdk:"workspaces"`
}

type workspaceModel struct {
	WorkspaceId     types.String    `tfsdk:"workspace_id"`
	WorkspaceName   types.String    `tfsdk:"workspace_name"`
	Status          types.String    `tfsdk:"status"`
	PaymentType     types.String    `tfsdk:"payment_type"`
	RegionId        types.String    `tfsdk:"region_id"`
	ResourceGroupId types.String    `tfsdk:"resource_group_id"`
	CreateTime      types.String    `tfsdk:"create_time"`
	DlfType         types.String    `tfsdk:"dlf_type"`
	DlfCatalogId    types.String    `tfsdk:"dlf_catalog_id"`
	OssBucket       types.String    `tfsdk:"oss_bucket"`
	Cu              types.Int64     `tfsdk:"cu"`
	Tags            []sparkTagModel `tfsdk:"tags"`
}

var workspaceObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"workspace_id":      types.StringType,
	"workspace_name":    types.StringType,
	"status":            types.StringType,
	"payment_type":      types.StringType,
	"region_id":         types.StringType,
	"resource_group_id": types.StringType,
	"create_time":       types.StringType,
	"dlf_type":          types.StringType,
	"dlf_catalog_id":    types.StringType,
	"oss_bucket":        types.StringType,
	"cu":                types.Int64Type,
	"tags":              types.ListType{ElemType: sparkTagObjectType},
}}

func (d *workspacesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = workspacesTypeName
}

func (d *workspacesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the EMR Serverless Spark Workspaces of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of workspace IDs to filter results. An explicitly empty list applies no ID restriction, keeps `ids` empty in state, and returns every workspace that matches the other filters. When omitted, every matching workspace is returned and this attribute lists the matched IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by workspace name. The filter is applied on the provider side after all pages are read; an invalid regex is reported when the data source is read.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of workspace names that match the configured filters.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the workspace. The value is sent to the server as the `name` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The workspace status that the server uses to filter workspaces, e.g. `STARTING`, `RUNNING`. The value is sent to the server as the `state` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the resource group that the workspaces belong to. The value is sent to the server as the `resourceGroupId` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "A map of tags assigned to the workspaces. A workspace must carry every configured tag to be returned. The values are sent to the server as the `tag` parameter and are also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"workspaces": schema.ListAttribute{
				Computed:    true,
				ElementType: workspaceObjectType,
				Description: "A list of workspaces that match the configured filters, sorted by workspace ID.",
			},
		},
	}
}

func (d *workspacesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model workspacesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", workspacesTypeName),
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

	query := workspacesQuery(&model, tags)
	items, err := NewService(d.Meta()).ListWorkspaces(ctx, query)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListWorkspaces", workspacesTypeName),
			err.Error(),
		)
		return
	}
	logs.AddDebug("/api/v1/workspaces", map[string]interface{}{"count": len(items)}, query)

	matched := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if len(idSet) > 0 {
			if _, ok := idSet[sparkString(item, "workspaceId")]; !ok {
				continue
			}
		}
		if status := model.Status.ValueString(); !model.Status.IsNull() && status != "" {
			if sparkString(item, "workspaceStatus") != status {
				continue
			}
		}
		if resourceGroupId := model.ResourceGroupId.ValueString(); !model.ResourceGroupId.IsNull() && resourceGroupId != "" {
			if sparkString(item, "resourceGroupId") != resourceGroupId {
				continue
			}
		}
		if name := model.Name.ValueString(); !model.Name.IsNull() && name != "" {
			if sparkString(item, "workspaceName") != name {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(sparkString(item, "workspaceName")) {
			continue
		}
		if !sparkTagsMatch(item, tags) {
			continue
		}
		matched = append(matched, item)
	}
	sort.Slice(matched, func(i, j int) bool {
		return sparkString(matched[i], "workspaceId") < sparkString(matched[j], "workspaceId")
	})

	matchedIds := make([]string, 0, len(matched))
	names := make([]string, 0, len(matched))
	workspaces := make([]workspaceModel, 0, len(matched))
	for _, item := range matched {
		matchedIds = append(matchedIds, sparkString(item, "workspaceId"))
		names = append(names, sparkString(item, "workspaceName"))
		workspace, err := workspaceFromAPI(item)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing workspace %s", workspacesTypeName, sparkString(item, "workspaceId")),
				err.Error(),
			)
			return
		}
		workspaces = append(workspaces, workspace)
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(workspacesId(&model, tags, ids))
	if model.Ids.IsNull() || model.Ids.IsUnknown() {
		model.Ids = idsList
	}
	model.Names = namesList
	model.Workspaces = workspaces
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// workspaceFromAPI maps one ListWorkspaces item onto the data source model.
// The cu field is optional here: a workspace list can omit resourceSpec.
func workspaceFromAPI(item map[string]interface{}) (workspaceModel, error) {
	cu, err := sparkCuFromListItem(item["resourceSpec"])
	if err != nil {
		return workspaceModel{}, err
	}
	return workspaceModel{
		WorkspaceId:     types.StringValue(sparkString(item, "workspaceId")),
		WorkspaceName:   types.StringValue(sparkString(item, "workspaceName")),
		Status:          types.StringValue(sparkString(item, "workspaceStatus")),
		PaymentType:     types.StringValue(sparkString(item, "paymentType")),
		RegionId:        types.StringValue(sparkString(item, "regionId")),
		ResourceGroupId: types.StringValue(sparkString(item, "resourceGroupId")),
		CreateTime:      sparkCreateTime(item),
		DlfType:         types.StringValue(sparkString(item, "dlfType")),
		DlfCatalogId:    types.StringValue(sparkString(item, "dlfCatalogId")),
		OssBucket:       sparkOssBucket(item),
		Cu:              cu,
		Tags:            sparkTagObjects(item["tags"]),
	}, nil
}

// sparkCuFromListItem reads the reserved CU count of a workspace object. Both
// the documented JSON string such as {"cu":100} and an already-decoded object
// are accepted; a missing value maps to null.
func sparkCuFromListItem(raw interface{}) (types.Int64, error) {
	if raw == nil {
		return types.Int64Null(), nil
	}
	switch v := raw.(type) {
	case string:
		if v == "" {
			return types.Int64Null(), nil
		}
		spec := map[string]interface{}{}
		if err := json.Unmarshal([]byte(v), &spec); err != nil {
			return types.Int64Null(), fmt.Errorf("the workspace resourceSpec %q is not valid JSON: %w", v, err)
		}
		if spec["cu"] == nil {
			return types.Int64Null(), nil
		}
		value, err := sparkInt64Value(spec["cu"])
		if err != nil {
			return types.Int64Null(), fmt.Errorf("the workspace resourceSpec carries an invalid cu: %w", err)
		}
		return types.Int64Value(value), nil
	case map[string]interface{}:
		if v["cu"] == nil {
			return types.Int64Null(), nil
		}
		value, err := sparkInt64Value(v["cu"])
		if err != nil {
			return types.Int64Null(), fmt.Errorf("the workspace resourceSpec carries an invalid cu: %w", err)
		}
		return types.Int64Value(value), nil
	default:
		return types.Int64Null(), fmt.Errorf("the workspace resourceSpec has type %T instead of a JSON string", raw)
	}
}

// sparkCreateTime maps the documented epoch-millisecond createTime onto a
// string for every numeric encoding the tea-roa transport produces.
func sparkCreateTime(item map[string]interface{}) types.String {
	switch v := item["createTime"].(type) {
	case json.Number:
		return types.StringValue(v.String())
	case float64:
		return types.StringValue(strconv.FormatInt(int64(v), 10))
	case int:
		return types.StringValue(strconv.Itoa(v))
	case int64:
		return types.StringValue(strconv.FormatInt(v, 10))
	}
	return types.StringNull()
}

// sparkOssBucket reads the OSS bucket of a workspace object. The storage
// field is documented as a plain string; an object form is tolerated so a
// payload change degrades to null instead of failing the whole read.
func sparkOssBucket(item map[string]interface{}) types.String {
	switch v := item["storage"].(type) {
	case string:
		if v == "" {
			return types.StringNull()
		}
		return types.StringValue(v)
	case map[string]interface{}:
		if bucket, ok := v["ossBucket"].(string); ok && bucket != "" {
			return types.StringValue(bucket)
		}
	}
	return types.StringNull()
}

// workspacesQuery builds the query shared by every page request. The tag
// filter uses the JSON-array form the ListWorkspaces tag parameter accepts;
// every value is applied again on the provider side in Read.
func workspacesQuery(model *workspacesModel, tags map[string]string) map[string]*string {
	query := map[string]*string{
		"maxResults": helper.StringPointer(strconv.Itoa(helper.PageSizeMedium)),
	}
	if v := model.Name.ValueString(); !model.Name.IsNull() && v != "" {
		query["name"] = helper.StringPointer(v)
	}
	if v := model.Status.ValueString(); !model.Status.IsNull() && v != "" {
		query["state"] = helper.StringPointer(v)
	}
	if v := model.ResourceGroupId.ValueString(); !model.ResourceGroupId.IsNull() && v != "" {
		query["resourceGroupId"] = helper.StringPointer(v)
	}
	if len(tags) > 0 {
		query["tag"] = helper.StringPointer(sparkTagsRequestValue(tags))
	}
	return query
}

func workspacesId(model *workspacesModel, tags map[string]string, ids []string) string {
	sortedIds := append([]string(nil), ids...)
	sort.Strings(sortedIds)
	return sparkDataSourceId(
		model.Name.ValueString(),
		model.NameRegex.ValueString(),
		model.Status.ValueString(),
		model.ResourceGroupId.ValueString(),
		sparkTagsRequestValue(tags),
		strings.Join(sortedIds, ","),
	)
}
