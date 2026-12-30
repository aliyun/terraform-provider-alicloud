package nas

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	agenticSpacesTypeName    = "alicloud_nas_agentic_spaces"
	agenticSpacesAction      = "DescribeAgenticSpaces"
	agenticSpacesMaxPages    = 1000
	agenticSpacesMaxFilters  = 5
	agenticSpacesReadTimeout = 5 * time.Minute
)

var (
	_ datasource.DataSource = &agenticSpacesDataSource{}
)

var agenticSpacesQuotaAttrTypes = map[string]attr.Type{
	"file_count_limit": types.Int64Type,
	"size_limit":       types.Int64Type,
}

var agenticSpacesQuotaObjectType = types.ObjectType{AttrTypes: agenticSpacesQuotaAttrTypes}

var agenticSpacesItemAttrTypes = map[string]attr.Type{
	"id":               types.StringType,
	"agentic_space_id": types.StringType,
	"file_system_id":   types.StringType,
	"azone":            types.StringType,
	"file_system_path": types.StringType,
	"description":      types.StringType,
	"quota":            agenticSpacesQuotaObjectType,
	"status":           types.StringType,
	"create_time":      types.StringType,
	"update_time":      types.StringType,
	"file_count_usage": types.Int64Type,
	"space_usage":      types.Int64Type,
	"region_id":        types.StringType,
}

var agenticSpacesItemObjectType = types.ObjectType{AttrTypes: agenticSpacesItemAttrTypes}

func NewAgenticSpacesDataSource() datasource.DataSource {
	return &agenticSpacesDataSource{}
}

type agenticSpacesDataSource struct {
	fwadapt.DataSourceBase
}

type agenticSpacesModel struct {
	Id            types.String              `tfsdk:"id"`
	FileSystemId  types.String              `tfsdk:"file_system_id"`
	Filters       []agenticSpaceFilterModel `tfsdk:"filters"`
	Ids           types.List                `tfsdk:"ids"`
	AgenticSpaces types.List                `tfsdk:"agentic_spaces"`
}

type agenticSpaceFilterModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

type agenticSpacesItemModel struct {
	Id             types.String `tfsdk:"id"`
	AgenticSpaceId types.String `tfsdk:"agentic_space_id"`
	FileSystemId   types.String `tfsdk:"file_system_id"`
	Azone          types.String `tfsdk:"azone"`
	FileSystemPath types.String `tfsdk:"file_system_path"`
	Description    types.String `tfsdk:"description"`
	Quota          types.Object `tfsdk:"quota"`
	Status         types.String `tfsdk:"status"`
	CreateTime     types.String `tfsdk:"create_time"`
	UpdateTime     types.String `tfsdk:"update_time"`
	FileCountUsage types.Int64  `tfsdk:"file_count_usage"`
	SpaceUsage     types.Int64  `tfsdk:"space_usage"`
	RegionId       types.String `tfsdk:"region_id"`
}

func (d *agenticSpacesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = agenticSpacesTypeName
}

func (d *agenticSpacesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of NAS AgenticSpaces.",
		Blocks: map[string]schema.Block{
			"filters": schema.ListNestedBlock{
				Description: "The filters of the query. The filters are sent to the server as the `Filters` parameter of `DescribeAgenticSpaces`.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(agenticSpacesMaxFilters),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"key": schema.StringAttribute{
							Required:    true,
							Description: "The name of the filter key. Valid values: `AgenticSpaceIds` and `FileSystemPath`.",
							Validators: []validator.String{
								stringvalidator.OneOf("AgenticSpaceIds", "FileSystemPath"),
							},
						},
						"value": schema.StringAttribute{
							Required:    true,
							Description: "The value of the filter key. Wildcards are not supported. When `key` is `AgenticSpaceIds`, only one AgenticSpace ID can be specified.",
							Validators: []validator.String{
								agenticSpacesFilterValueValidator{},
							},
						},
					},
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, a hash of the returned AgenticSpace IDs.",
			},
			"file_system_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the Agentic file system whose AgenticSpaces are queried.",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of AgenticSpace IDs in the format `<file_system_id>:<agentic_space_id>`.",
			},
			"agentic_spaces": schema.ListAttribute{
				Computed:    true,
				ElementType: agenticSpacesItemObjectType,
				Description: "A list of AgenticSpaces that match the configured filters, sorted by AgenticSpace ID.",
			},
		},
	}
}

type agenticSpacesFilterValueValidator struct{}

func (v agenticSpacesFilterValueValidator) Description(context.Context) string {
	return "The filter value must not be blank or contain wildcards, and when the key is `AgenticSpaceIds` it must specify a single AgenticSpace ID."
}

func (v agenticSpacesFilterValueValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v agenticSpacesFilterValueValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	if strings.TrimSpace(value) == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid filter value",
			"The filter value must not be blank.",
		)
		return
	}
	if strings.ContainsAny(value, "*?") {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid filter value",
			"Wildcards are not supported in the filter value.",
		)
		return
	}
	var key types.String
	if diags := req.Config.GetAttribute(ctx, req.Path.ParentPath().AtName("key"), &key); diags.HasError() {
		return
	}
	if key.IsNull() || key.IsUnknown() || key.ValueString() != "AgenticSpaceIds" {
		return
	}
	if strings.ContainsAny(value, ",;: \t\r\n\f\v") {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid filter value",
			"When the filter key is `AgenticSpaceIds`, only one AgenticSpace ID can be specified, not the composite id or a list of ids.",
		)
	}
}

func (d *agenticSpacesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
		} else {
			resp.Diagnostics.AddError(
				"Invalid configuration",
				fmt.Sprintf("The %s configuration contains unknown values. Apply the configuration after all input values are known.", agenticSpacesTypeName),
			)
		}
		return
	}
	var model agenticSpacesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, agenticSpacesReadTimeout)
	defer cancel()
	deadline, _ := readCtx.Deadline()

	items, err := agenticSpacesListAll(readCtx, d.Meta(), agenticSpacesRequest(&model), deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", agenticSpacesTypeName, agenticSpacesAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, agenticSpacesTypeName, agenticSpacesAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	sort.Slice(items, func(i, j int) bool {
		return agenticSpacesRawString(items[i], "AgenticSpaceId") < agenticSpacesRawString(items[j], "AgenticSpaceId")
	})

	ids := make([]string, 0, len(items))
	idValues := make([]attr.Value, 0, len(items))
	itemValues := make([]attr.Value, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if !agenticSpacesItemMatchesFilters(item, model.FileSystemId.ValueString(), model.Filters) {
			continue
		}
		space, err := agenticSpacesItemState(item, d.Meta().RegionId)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping %s response", agenticSpacesTypeName, agenticSpacesAction),
				err.Error(),
			)
			return
		}
		id := space.Id.ValueString()
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
		idValues = append(idValues, types.StringValue(id))
		itemValues = append(itemValues, agenticSpacesItemObject(space))
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = types.ListValueMust(types.StringType, idValues)
	model.AgenticSpaces = types.ListValueMust(agenticSpacesItemObjectType, itemValues)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func agenticSpacesRequest(model *agenticSpacesModel) map[string]interface{} {
	request := map[string]interface{}{
		"FileSystemId": model.FileSystemId.ValueString(),
		"MaxResults":   helper.PageSizeXLarge,
	}
	if len(model.Filters) > 0 {
		filters := make([]interface{}, 0, len(model.Filters))
		for _, filter := range model.Filters {
			filters = append(filters, map[string]interface{}{
				"Key":   filter.Key.ValueString(),
				"Value": filter.Value.ValueString(),
			})
		}
		request["Filters"] = filters
	}
	return request
}

func agenticSpacesListAll(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}, deadline time.Time) ([]map[string]interface{}, error) {
	return agenticSpacesCollectPages(agenticSpacesMaxPages, func(nextToken string) ([]map[string]interface{}, string, error) {
		pageRequest := make(map[string]interface{}, len(request)+1)
		for key, value := range request {
			pageRequest[key] = value
		}
		if nextToken != "" {
			pageRequest["NextToken"] = nextToken
		}
		items, next, err := agenticSpacesFetchPage(ctx, client, pageRequest, deadline)
		return agenticSpacesNormalizePageError(nextToken, items, next, err)
	})
}

func agenticSpacesFetchPage(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}, deadline time.Time) ([]map[string]interface{}, string, error) {
	response, err := agenticSpaceCallRPC(ctx, client, helper.DefaultReadPolicy(), client.GetRetryTimeout(time.Until(deadline)), agenticSpacesAction, request)
	if err != nil {
		return nil, "", err
	}
	items, err := agenticSpacesItems(response)
	if err != nil {
		return nil, "", err
	}
	nextToken, err := agenticSpacesNextToken(response)
	if err != nil {
		return nil, "", err
	}
	return items, nextToken, nil
}

// Only the first page may treat InvalidAgenticSpace.NotFound as an empty result; continuation page errors must propagate.
func agenticSpacesNormalizePageError(nextToken string, items []map[string]interface{}, next string, err error) ([]map[string]interface{}, string, error) {
	if err != nil && nextToken == "" && agenticSpacesListEmptyOnError(err) {
		return nil, "", nil
	}
	return items, next, err
}

func agenticSpacesListEmptyOnError(err error) bool {
	return agenticSpaceHasErrorCode(err, []string{"InvalidAgenticSpace.NotFound"})
}

func agenticSpacesCollectPages(maxPages int, fetch func(nextToken string) ([]map[string]interface{}, string, error)) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	nextToken := ""
	for page := 1; page <= maxPages; page++ {
		pageItems, next, err := fetch(nextToken)
		if err != nil {
			return nil, err
		}
		items = append(items, pageItems...)
		if next == "" {
			return items, nil
		}
		nextToken = next
	}
	return nil, fmt.Errorf("%s returned a NextToken for %d consecutive pages, so pagination did not terminate; the result was not returned because it would be incomplete", agenticSpacesAction, maxPages)
}

func agenticSpacesItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return items, nil
	}
	raw, ok := response["AgenticSpaces"]
	if !ok || raw == nil {
		return items, nil
	}
	container, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected %s response type %T for $.AgenticSpaces", agenticSpacesAction, raw)
	}
	rawList, ok := container["AgenticSpace"]
	if !ok || rawList == nil {
		return items, nil
	}
	list, ok := rawList.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected %s response type %T for $.AgenticSpaces.AgenticSpace", agenticSpacesAction, rawList)
	}
	for i, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok || item == nil {
			return nil, fmt.Errorf("unexpected %s element type %T at $.AgenticSpaces.AgenticSpace[%d]", agenticSpacesAction, v, i)
		}
		items = append(items, item)
	}
	return items, nil
}

func agenticSpacesNextToken(response map[string]interface{}) (string, error) {
	if response == nil {
		return "", nil
	}
	raw, ok := response["NextToken"]
	if !ok || raw == nil {
		return "", nil
	}
	token, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("unexpected %s NextToken type %T", agenticSpacesAction, raw)
	}
	return token, nil
}

// Blocks that share a key describe alternatives and different keys must all
// match; an item contradicting every configured value is not returned.
func agenticSpacesItemMatchesFilters(item map[string]interface{}, requestedFileSystemId string, filters []agenticSpaceFilterModel) bool {
	if fileSystemId := agenticSpacesRawString(item, "FileSystemId"); fileSystemId != "" && fileSystemId != requestedFileSystemId {
		return false
	}
	grouped := make(map[string][]string, len(filters))
	for _, filter := range filters {
		key := filter.Key.ValueString()
		grouped[key] = append(grouped[key], filter.Value.ValueString())
	}
	for key, values := range grouped {
		switch key {
		case "AgenticSpaceIds":
			if !agenticSpacesItemMatchesAgenticSpaceIds(item, values) {
				return false
			}
		case "FileSystemPath":
			if !agenticSpacesItemMatchesFileSystemPath(item, values) {
				return false
			}
		}
	}
	return true
}

func agenticSpacesItemMatchesAgenticSpaceIds(item map[string]interface{}, values []string) bool {
	spaceId := agenticSpacesRawString(item, "AgenticSpaceId")
	for _, value := range values {
		if strings.TrimSpace(value) == spaceId {
			return true
		}
	}
	return false
}

func agenticSpacesItemMatchesFileSystemPath(item map[string]interface{}, values []string) bool {
	path := agenticSpacesNormalizedPath(agenticSpacesRawString(item, "FileSystemPath"))
	for _, value := range values {
		if agenticSpacesNormalizedPath(value) == path {
			return true
		}
	}
	return false
}

func agenticSpacesNormalizedPath(path string) string {
	return strings.Trim(strings.TrimSpace(path), "/")
}

func agenticSpacesItemState(item map[string]interface{}, regionId string) (agenticSpacesItemModel, error) {
	agenticSpaceId, err := agenticSpaceRequiredString(item["AgenticSpaceId"], "AgenticSpaceId")
	if err != nil {
		return agenticSpacesItemModel{}, err
	}
	fileSystemId, err := agenticSpaceRequiredString(item["FileSystemId"], "FileSystemId")
	if err != nil {
		return agenticSpacesItemModel{}, err
	}
	azone, err := agenticSpaceRequiredString(item["Azone"], "Azone")
	if err != nil {
		return agenticSpacesItemModel{}, err
	}
	fileSystemPath, err := agenticSpaceRequiredString(item["FileSystemPath"], "FileSystemPath")
	if err != nil {
		return agenticSpacesItemModel{}, err
	}
	fileCountLimit, sizeLimit, err := agenticSpaceQuotaLimits(item)
	if err != nil {
		return agenticSpacesItemModel{}, err
	}
	fileCountUsage, err := agenticSpaceInt64Value(item["FileCountUsage"])
	if err != nil {
		return agenticSpacesItemModel{}, fmt.Errorf("FileCountUsage: %w", err)
	}
	spaceUsage, err := agenticSpaceInt64Value(item["SpaceUsage"])
	if err != nil {
		return agenticSpacesItemModel{}, fmt.Errorf("SpaceUsage: %w", err)
	}
	return agenticSpacesItemModel{
		Id:             types.StringValue(agenticSpaceCompositeId(fileSystemId.ValueString(), agenticSpaceId.ValueString())),
		AgenticSpaceId: agenticSpaceId,
		FileSystemId:   fileSystemId,
		Azone:          azone,
		FileSystemPath: fileSystemPath,
		Description:    agenticSpaceStringValue(item["Description"]),
		Quota: types.ObjectValueMust(agenticSpacesQuotaAttrTypes, map[string]attr.Value{
			"file_count_limit": types.Int64Value(fileCountLimit),
			"size_limit":       types.Int64Value(sizeLimit),
		}),
		Status:         agenticSpaceStringValue(item["Status"]),
		CreateTime:     agenticSpaceStringValue(item["CreateTimeUtc"]),
		UpdateTime:     agenticSpaceStringValue(item["UpdateTimeUtc"]),
		FileCountUsage: types.Int64Value(fileCountUsage),
		SpaceUsage:     types.Int64Value(spaceUsage),
		RegionId:       types.StringValue(regionId),
	}, nil
}

func agenticSpacesItemObject(item agenticSpacesItemModel) types.Object {
	return types.ObjectValueMust(agenticSpacesItemAttrTypes, map[string]attr.Value{
		"id":               item.Id,
		"agentic_space_id": item.AgenticSpaceId,
		"file_system_id":   item.FileSystemId,
		"azone":            item.Azone,
		"file_system_path": item.FileSystemPath,
		"description":      item.Description,
		"quota":            item.Quota,
		"status":           item.Status,
		"create_time":      item.CreateTime,
		"update_time":      item.UpdateTime,
		"file_count_usage": item.FileCountUsage,
		"space_usage":      item.SpaceUsage,
		"region_id":        item.RegionId,
	})
}

func agenticSpacesRawString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}
