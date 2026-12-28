package threatdetection

import (
	"context"
	"fmt"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dataSetsTypeName = "alicloud_threat_detection_data_sets"

var (
	_ datasource.DataSource              = &dataSetsDataSource{}
	_ datasource.DataSourceWithConfigure = &dataSetsDataSource{}
)

func NewDataSetsDataSource() datasource.DataSource {
	return &dataSetsDataSource{}
}

type dataSetsDataSource struct {
	fwadapt.DataSourceBase
}

type dataSetsModel struct {
	Id            types.String        `tfsdk:"id"`
	DataSetId     types.String        `tfsdk:"data_set_id"`
	DataSetName   types.String        `tfsdk:"data_set_name"`
	DataSetType   types.String        `tfsdk:"data_set_type"`
	DataSetStatus types.Int64         `tfsdk:"data_set_status"`
	Ids           types.List          `tfsdk:"ids"`
	TotalCount    types.Int64         `tfsdk:"total_count"`
	Sets          []dataSetsItemModel `tfsdk:"sets"`
}

type dataSetsItemModel struct {
	Id                  types.String `tfsdk:"id"`
	DataSetId           types.String `tfsdk:"data_set_id"`
	DataSetName         types.String `tfsdk:"data_set_name"`
	DataSetType         types.String `tfsdk:"data_set_type"`
	DataSetFieldKeyName types.String `tfsdk:"data_set_field_key_name"`
	DataSetFieldNames   types.String `tfsdk:"data_set_field_names"`
	DataSetDescription  types.String `tfsdk:"data_set_description"`
	CreateTime          types.Int64  `tfsdk:"create_time"`
	UpdateTime          types.Int64  `tfsdk:"update_time"`
}

var dataSetsItemObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                      types.StringType,
	"data_set_id":             types.StringType,
	"data_set_name":           types.StringType,
	"data_set_type":           types.StringType,
	"data_set_field_key_name": types.StringType,
	"data_set_field_names":    types.StringType,
	"data_set_description":    types.StringType,
	"create_time":             types.Int64Type,
	"update_time":             types.Int64Type,
}}

func (d *dataSetsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = dataSetsTypeName
}

func (d *dataSetsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Threat Detection datasets of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters and the matched dataset IDs.",
			},
			"data_set_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the dataset passed to `ListDataSets`.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"data_set_name": schema.StringAttribute{
				Optional:    true,
				Description: "The exact dataset name passed to `ListDataSets`.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"data_set_type": schema.StringAttribute{
				Optional:    true,
				Description: "The dataset type passed to `ListDataSets`. Valid values: `custom` and `preset`.",
				Validators: []validator.String{
					stringvalidator.OneOf("custom", "preset"),
				},
			},
			"data_set_status": schema.Int64Attribute{
				Optional:    true,
				Description: "The dataset status passed to `ListDataSets`. Valid values: `0` (deleted) and `1` (enabled).",
				Validators: []validator.Int64{
					int64validator.OneOf(0, 1),
				},
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of dataset IDs used to filter the results on the provider side. When omitted or empty, no ID filter is applied. The attribute is also an output holding the IDs of the matched datasets.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of unique datasets after `DataSetId` deduplication and before the provider-side exact-match and `ids` filters are applied.",
			},
			"sets": schema.ListAttribute{
				Computed:    true,
				ElementType: dataSetsItemObjectType,
				Description: "A list of datasets that match the configured filters. Each element contains the fields returned by `ListDataSets`.",
			},
		},
	}
}

func (d *dataSetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model dataSetsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	filters := map[string]interface{}{}
	if !model.DataSetId.IsNull() && !model.DataSetId.IsUnknown() && model.DataSetId.ValueString() != "" {
		filters["DataSetId"] = model.DataSetId.ValueString()
	}
	if !model.DataSetName.IsNull() && !model.DataSetName.IsUnknown() && model.DataSetName.ValueString() != "" {
		filters["DataSetName"] = model.DataSetName.ValueString()
	}
	if !model.DataSetType.IsNull() && !model.DataSetType.IsUnknown() && model.DataSetType.ValueString() != "" {
		filters["DataSetType"] = model.DataSetType.ValueString()
	}
	if !model.DataSetStatus.IsNull() && !model.DataSetStatus.IsUnknown() {
		filters["DataSetStatus"] = model.DataSetStatus.ValueInt64()
	}

	var idFilter map[string]struct{}
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(ids) > 0 {
			idFilter = make(map[string]struct{}, len(ids))
			for _, id := range ids {
				idFilter[id] = struct{}{}
			}
		}
	}

	readCtx, cancel := context.WithTimeout(ctx, dataSetRecordReadTimeout)
	defer cancel()
	items, err := dataSetList(readCtx, d.Meta(), filters)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListDataSets", dataSetsTypeName),
			err.Error(),
		)
		return
	}

	nameFilter := ""
	if !model.DataSetName.IsNull() && !model.DataSetName.IsUnknown() {
		nameFilter = model.DataSetName.ValueString()
	}
	idValue := ""
	if !model.DataSetId.IsNull() && !model.DataSetId.IsUnknown() {
		idValue = model.DataSetId.ValueString()
	}

	items = dedupeDataSetItemsByStringField(items, "DataSetId")
	totalCount := len(items)
	sortDataSetItemsByStringField(items, "DataSetId")
	ids := make([]string, 0, len(items))
	sets := make([]dataSetsItemModel, 0, len(items))
	for _, item := range items {
		dataSetIdValue, err := dataSetRecordRequiredString(item, "DataSetId")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid DataSetId", dataSetsTypeName), err.Error())
			return
		}
		dataSetId := types.StringValue(dataSetIdValue)
		// The list API's name and id filters are refined here so the documented
		// exact-match semantics do not depend on the server's matching rule.
		if idValue != "" && dataSetId.ValueString() != idValue {
			continue
		}
		if nameFilter != "" && dataSetRecordString(item, "DataSetName").ValueString() != nameFilter {
			continue
		}
		if idFilter != nil {
			if _, ok := idFilter[dataSetId.ValueString()]; !ok {
				continue
			}
		}
		createTime, err := dataSetRecordInt64(item, "CreateTime")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid CreateTime", dataSetsTypeName), err.Error())
			return
		}
		updateTime, err := dataSetRecordInt64(item, "UpdateTime")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid UpdateTime", dataSetsTypeName), err.Error())
			return
		}
		ids = append(ids, dataSetId.ValueString())
		sets = append(sets, dataSetsItemModel{
			Id:                  dataSetId,
			DataSetId:           dataSetId,
			DataSetName:         dataSetRecordString(item, "DataSetName"),
			DataSetType:         dataSetRecordString(item, "DataSetType"),
			DataSetFieldKeyName: dataSetRecordString(item, "DataSetFieldKeyName"),
			DataSetFieldNames:   dataSetRecordString(item, "DataSetFieldNames"),
			DataSetDescription:  dataSetRecordString(item, "DataSetDescription"),
			CreateTime:          createTime,
			UpdateTime:          updateTime,
		})
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		model.DataSetId.ValueString(),
		model.DataSetName.ValueString(),
		model.DataSetType.ValueString(),
		fmt.Sprint(model.DataSetStatus.ValueInt64()),
		fmt.Sprint(ids),
	}))
	model.Ids = idsList
	model.TotalCount = types.Int64Value(int64(totalCount))
	model.Sets = sets
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func dataSetList(ctx context.Context, client *tfclient.AliyunClient, filters map[string]interface{}) ([]map[string]interface{}, error) {
	fetch := func(pageCtx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		request := map[string]interface{}{
			"Lang":           dataSetRecordLang,
			"RegionId":       dataSetRecordRegion(client.RegionId),
			"PageNumber":     page,
			"PageSize":       dataSetRecordPageSize,
			"OrderFieldName": "GmtCreate",
			"OrderDirection": "asc",
		}
		for key, value := range filters {
			request[key] = value
		}
		return dataSetRecordCall(pageCtx, client, "ListDataSets", request, dataSetsTypeName, timeout, helper.DefaultReadPolicy())
	}
	return listPages(ctx, "datasets", dataSetItems, fetch)
}

func dataSetItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	raw, ok := response["DataSets"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("ListDataSets response is missing the DataSets array")
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ListDataSets response field DataSets must be an array, got %T", raw)
	}
	items := make([]map[string]interface{}, 0, len(rows))
	for i, row := range rows {
		item, ok := row.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("ListDataSets response row %d must be an object, got %T", i, row)
		}
		items = append(items, item)
	}
	return items, nil
}
