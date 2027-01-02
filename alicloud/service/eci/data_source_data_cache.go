package eci

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dataCachesDataSourceTypeName = "alicloud_eci_data_cache"

const dataCacheIdsFilterChunkSize = 100

var dataCacheSummaryDataSourceObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"type":    types.StringType,
	"options": types.MapType{ElemType: types.StringType},
}}

var dataCacheSummaryAttrTypes = map[string]attr.Type{
	"id":                 types.StringType,
	"name":               types.StringType,
	"bucket":             types.StringType,
	"path":               types.StringType,
	"size":               types.Int64Type,
	"status":             types.StringType,
	"progress":           types.StringType,
	"creation_time":      types.StringType,
	"expire_date_time":   types.StringType,
	"last_matched_time":  types.StringType,
	"container_group_id": types.StringType,
	"snapshot_id":        types.StringType,
	"flash_snapshot_id":  types.StringType,
	"resource_group_id":  types.StringType,
	"region_id":          types.StringType,
	"data_source":        types.ListType{ElemType: dataCacheSummaryDataSourceObjectType},
	"tags":               types.MapType{ElemType: types.StringType},
}

var dataCacheSummaryObjectType = types.ObjectType{AttrTypes: dataCacheSummaryAttrTypes}

var (
	_ datasource.DataSource              = &dataCachesDataSource{}
	_ datasource.DataSourceWithConfigure = &dataCachesDataSource{}
)

func NewDataCachesDataSource() datasource.DataSource {
	return &dataCachesDataSource{}
}

type dataCachesDataSource struct {
	fwadapt.DataSourceBase
}

type dataCachesDataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	Ids       types.List   `tfsdk:"ids"`
	Bucket    types.String `tfsdk:"bucket"`
	Path      types.String `tfsdk:"path"`
	NameRegex types.String `tfsdk:"name_regex"`
	Caches    types.List   `tfsdk:"caches"`
}

func (d *dataCachesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = dataCachesDataSourceTypeName
}

func (d *dataCachesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Elastic Container Instance (ECI) Data Caches in the current region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the returned data cache IDs so that it stays stable while the result set is unchanged.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of data cache IDs used to filter the results. The filter is sent to the service API through `DataCacheId`. When set to an empty list, no data cache is returned. When omitted, all data caches in the region are returned.",
			},
			"bucket": schema.StringAttribute{
				Optional:    true,
				Description: "The bucket that stores the data caches to query. Matching ignores letter case but otherwise uses the configured value literally.",
			},
			"path": schema.StringAttribute{
				Optional:    true,
				Description: "The storage path of the data caches to query. Matching ignores letter case but otherwise uses the configured value literally; leading and trailing slashes are significant.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regular expression matched against the data cache names. The filter is applied on the provider side after all pages are read.",
			},
			"caches": schema.ListAttribute{
				Computed:    true,
				Sensitive:   true,
				ElementType: dataCacheSummaryObjectType,
				Description: "A list of data caches that match the configured filters. The attribute is marked sensitive because `data_source.options` may carry credentials such as `accessToken`, `akId` and `akSecret`; the values are masked in plans and CLI output and stored in plaintext in the Terraform state. See [`caches`](#caches) below.",
			},
		},
	}
}

func (d *dataCachesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model dataCachesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := withDataCacheRequestTimeout(ctx)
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
			if value.ValueString() == "" {
				resp.Diagnostics.AddAttributeError(path.Root("ids"), "Invalid ids", fmt.Sprintf("ids[%d] must be a non-empty string", i))
				return
			}
			idsFilter = append(idsFilter, value.ValueString())
			idFilter[value.ValueString()] = struct{}{}
		}
	}

	if !model.Bucket.IsNull() && !model.Bucket.IsUnknown() && model.Bucket.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(path.Root("bucket"), "Invalid bucket", "bucket must be a non-empty string when configured; omit it to disable the filter")
		return
	}
	if !model.Path.IsNull() && !model.Path.IsUnknown() && model.Path.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(path.Root("path"), "Invalid path", "path must be a non-empty string when configured; omit it to disable the filter")
		return
	}

	request := make(map[string]interface{})
	if !model.Bucket.IsNull() && !model.Bucket.IsUnknown() && model.Bucket.ValueString() != "" {
		request["Bucket"] = model.Bucket.ValueString()
	}
	if !model.Path.IsNull() && !model.Path.IsUnknown() && model.Path.ValueString() != "" {
		request["Path"] = model.Path.ValueString()
	}

	idsProvided := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	items := make([]map[string]interface{}, 0)
	if idsProvided {
		for start := 0; start < len(idsFilter); start += dataCacheIdsFilterChunkSize {
			end := start + dataCacheIdsFilterChunkSize
			if end > len(idsFilter) {
				end = len(idsFilter)
			}
			chunkRequest := make(map[string]interface{}, len(request)+1)
			for key, value := range request {
				chunkRequest[key] = value
			}
			chunkRequest["DataCacheId"] = idsFilter[start:end]
			chunkItems, err := dataCacheList(ctx, d.Meta(), dataCachesDataSourceTypeName, chunkRequest)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: calling DescribeDataCaches", dataCachesDataSourceTypeName),
					err.Error(),
				)
				return
			}
			items = append(items, chunkItems...)
		}
	} else {
		allItems, err := dataCacheList(ctx, d.Meta(), dataCachesDataSourceTypeName, request)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling DescribeDataCaches", dataCachesDataSourceTypeName),
				err.Error(),
			)
			return
		}
		items = allItems
	}

	seenCaches := make(map[string]struct{}, len(items))
	ids := make([]string, 0, len(items))
	caches := make([]dataCacheSummaryValues, 0, len(items))
	for _, item := range items {
		id := dataCacheObjectString(item, "DataCacheId")
		if id == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.DataCaches", dataCachesDataSourceTypeName),
				"every data cache must contain a non-empty DataCacheId",
			)
			return
		}
		if _, duplicate := seenCaches[id]; duplicate {
			continue
		}
		seenCaches[id] = struct{}{}
		if len(idFilter) > 0 {
			if _, ok := idFilter[id]; !ok {
				continue
			}
		}
		if !model.Bucket.IsNull() && !model.Bucket.IsUnknown() && model.Bucket.ValueString() != "" && !dataCacheFilterValueEqual(model.Bucket.ValueString(), dataCacheObjectString(item, "Bucket")) {
			continue
		}
		if !model.Path.IsNull() && !model.Path.IsUnknown() && model.Path.ValueString() != "" && !dataCacheFilterPathEqual(model.Path.ValueString(), dataCacheObjectString(item, "Path")) {
			continue
		}
		name := dataCacheObjectString(item, "Name")
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		summary, summaryDiags := dataCacheSummaryFromObject(ctx, item, id, d.Meta().RegionId)
		resp.Diagnostics.Append(summaryDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
		ids = append(ids, id)
		caches = append(caches, summary)
	}

	idsList, idDiags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(idDiags...)
	cachesList, cacheDiags := dataCacheSummaryListValue(ctx, caches)
	resp.Diagnostics.Append(cacheDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	sortedIds := append([]string(nil), ids...)
	sort.Strings(sortedIds)
	model.Id = types.StringValue(helper.DataResourceIdHash(sortedIds))
	model.Ids = idsList
	model.Caches = cachesList
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

type dataCacheSummaryValues struct {
	values map[string]attr.Value
}

func dataCacheFilterValueEqual(filter, value string) bool {
	return strings.EqualFold(filter, value)
}

func dataCacheFilterPathEqual(filter, value string) bool {
	return strings.EqualFold(filter, value)
}

func dataCacheSummaryFromObject(ctx context.Context, item map[string]interface{}, id, providerRegion string) (dataCacheSummaryValues, diag.Diagnostics) {
	var diags diag.Diagnostics
	dsType, dsOptions, err := dataCacheTypeAndOptions(item)
	if err != nil {
		diags.AddError(fmt.Sprintf("Reading data cache %s: DataSource", id), err.Error())
		return dataCacheSummaryValues{}, diags
	}
	dataSourceList, dsDiags := dataCacheDataSourceListValue(ctx, dsType, dsOptions)
	diags.Append(dsDiags...)
	tagsValue, tagDiags := types.MapValueFrom(ctx, types.StringType, dataCacheTagsFromObject(item))
	diags.Append(tagDiags...)
	if diags.HasError() {
		return dataCacheSummaryValues{}, diags
	}
	regionId := dataCacheObjectString(item, "RegionId")
	if regionId == "" {
		regionId = providerRegion
	}
	return dataCacheSummaryValues{values: map[string]attr.Value{
		"id":                 types.StringValue(id),
		"name":               types.StringValue(dataCacheObjectString(item, "Name")),
		"bucket":             types.StringValue(dataCacheObjectString(item, "Bucket")),
		"path":               types.StringValue(dataCacheObjectString(item, "Path")),
		"size":               types.Int64Value(dataCacheObjectInt64(item, "Size")),
		"status":             types.StringValue(dataCacheObjectString(item, "Status")),
		"progress":           types.StringValue(dataCacheObjectString(item, "Progress")),
		"creation_time":      types.StringValue(dataCacheObjectString(item, "CreationTime")),
		"expire_date_time":   types.StringValue(dataCacheObjectString(item, "ExpireDateTime")),
		"last_matched_time":  types.StringValue(dataCacheObjectString(item, "LastMatchedTime")),
		"container_group_id": types.StringValue(dataCacheObjectString(item, "ContainerGroupId")),
		"snapshot_id":        types.StringValue(dataCacheObjectString(item, "SnapshotId")),
		"flash_snapshot_id":  types.StringValue(dataCacheObjectString(item, "FlashSnapshotId")),
		"resource_group_id":  types.StringValue(dataCacheObjectString(item, "ResourceGroupId")),
		"region_id":          types.StringValue(regionId),
		"data_source":        dataSourceList,
		"tags":               tagsValue,
	}}, diags
}

func dataCacheSummaryListValue(ctx context.Context, caches []dataCacheSummaryValues) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	values := make([]attr.Value, 0, len(caches))
	for _, cache := range caches {
		if cache.values == nil {
			continue
		}
		objectValue, objectDiags := types.ObjectValue(dataCacheSummaryAttrTypes, cache.values)
		diags.Append(objectDiags...)
		if diags.HasError() {
			return types.ListNull(dataCacheSummaryObjectType), diags
		}
		values = append(values, objectValue)
	}
	listValue, listDiags := types.ListValue(dataCacheSummaryObjectType, values)
	diags.Append(listDiags...)
	return listValue, diags
}

func dataCacheDataSourceListValue(ctx context.Context, dsType string, options map[string]string) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	if dsType == "" && len(options) == 0 {
		return types.ListValueMust(dataCacheSummaryDataSourceObjectType, []attr.Value{}), diags
	}
	optionsValue, optionDiags := types.MapValueFrom(ctx, types.StringType, options)
	diags.Append(optionDiags...)
	if diags.HasError() {
		return types.ListNull(dataCacheSummaryDataSourceObjectType), diags
	}
	objectValue := types.ObjectValueMust(dataCacheDataSourceAttrTypes, map[string]attr.Value{
		"type":    types.StringValue(dsType),
		"options": optionsValue,
	})
	return types.ListValueMust(dataCacheSummaryDataSourceObjectType, []attr.Value{objectValue}), diags
}
