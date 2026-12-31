package threatdetection

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"math"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dataSetRecordsTypeName = "alicloud_threat_detection_data_set_records"

var (
	errDataSetRecordNotVisible                                    = stderrors.New("the exact dataset record is not visible")
	_                          datasource.DataSource              = &dataSetRecordsDataSource{}
	_                          datasource.DataSourceWithConfigure = &dataSetRecordsDataSource{}
)

func NewDataSetRecordsDataSource() datasource.DataSource {
	return &dataSetRecordsDataSource{}
}

type dataSetRecordsDataSource struct {
	fwadapt.DataSourceBase
}

type dataSetRecordsModel struct {
	Id              types.String              `tfsdk:"id"`
	DataSetId       types.String              `tfsdk:"data_set_id"`
	DataSetRecordId types.String              `tfsdk:"data_set_record_id"`
	Ids             types.List                `tfsdk:"ids"`
	TotalCount      types.Int64               `tfsdk:"total_count"`
	Records         []dataSetRecordsItemModel `tfsdk:"records"`
}

type dataSetRecordsItemModel struct {
	Id                  types.String `tfsdk:"id"`
	DataSetId           types.String `tfsdk:"data_set_id"`
	DataSetRecordId     types.String `tfsdk:"data_set_record_id"`
	DataSetName         types.String `tfsdk:"data_set_name"`
	DataSetRecordValues types.String `tfsdk:"data_set_record_values"`
	CreateTime          types.Int64  `tfsdk:"create_time"`
	UpdateTime          types.Int64  `tfsdk:"update_time"`
}

var dataSetRecordsItemObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                     types.StringType,
	"data_set_id":            types.StringType,
	"data_set_record_id":     types.StringType,
	"data_set_name":          types.StringType,
	"data_set_record_values": types.StringType,
	"create_time":            types.Int64Type,
	"update_time":            types.Int64Type,
}}

func (d *dataSetRecordsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = dataSetRecordsTypeName
}

func (d *dataSetRecordsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Threat Detection dataset records of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters and the matched record IDs.",
			},
			"data_set_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the dataset whose records are queried.",
			},
			"data_set_record_id": schema.StringAttribute{
				Optional:    true,
				Description: "The primary-key value of a record. When set, only the record with this exact ID in `data_set_id` is returned.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of record IDs used to filter the results on the provider side. When omitted or empty, no ID filter is applied. The attribute is also an output holding the IDs of the matched records.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of records returned by `ListDataSetRecords` before the provider-side `ids` filter is applied.",
			},
			"records": schema.ListAttribute{
				Computed:    true,
				ElementType: dataSetRecordsItemObjectType,
				Description: "A list of records that match the configured filters. Each element contains the fields returned by `ListDataSetRecords`.",
			},
		},
	}
}

func (d *dataSetRecordsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	d.read(ctx, req, resp, dataSetRecordReadTimeout)
}

func (d *dataSetRecordsDataSource) read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse, visibilityTimeout time.Duration) {
	var model dataSetRecordsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataSetId := model.DataSetId.ValueString()
	if dataSetId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: empty data_set_id", dataSetRecordsTypeName),
			"data_set_id must be set to the ID of the dataset whose records are queried",
		)
		return
	}
	recordFilter := ""
	if !model.DataSetRecordId.IsNull() && !model.DataSetRecordId.IsUnknown() {
		recordFilter = model.DataSetRecordId.ValueString()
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

	items, exactVisible, err := dataSetRecordReadItems(ctx, dataSetId, recordFilter, visibilityTimeout, helper.DefaultReadPolicy(), func(fetchCtx context.Context) ([]map[string]interface{}, error) {
		return dataSetRecordList(fetchCtx, d.Meta(), dataSetId, recordFilter)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListDataSetRecords", dataSetRecordsTypeName),
			err.Error(),
		)
		return
	}
	if !exactVisible {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s: exact record is not visible", dataSetRecordsTypeName),
			fmt.Sprintf("ListDataSetRecords did not return record %q in dataset %q within %s; returning an empty result. If the record was just created, run plan again after it becomes visible.", recordFilter, dataSetId, visibilityTimeout),
		)
	}

	totalCount := len(items)
	items = dedupeDataSetItemsByStringField(items, "DataSetRecordId")
	sortDataSetItemsByStringField(items, "DataSetRecordId")
	ids := make([]string, 0, len(items))
	records := make([]dataSetRecordsItemModel, 0, len(items))
	for _, item := range items {
		itemDataSetId, err := dataSetRecordRequiredString(item, "DataSetId")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid DataSetId", dataSetRecordsTypeName), err.Error())
			return
		}
		recordId, err := dataSetRecordRequiredString(item, "DataSetRecordId")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid DataSetRecordId", dataSetRecordsTypeName), err.Error())
			return
		}
		if itemDataSetId != dataSetId {
			continue
		}
		if recordFilter != "" && recordId != recordFilter {
			continue
		}
		if idFilter != nil {
			if _, ok := idFilter[recordId]; !ok {
				continue
			}
		}
		dataSetName, err := dataSetRecordRequiredString(item, "DataSetName")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid DataSetName for record %s", dataSetRecordsTypeName, recordId), err.Error())
			return
		}
		recordValues, err := dataSetRecordRequiredString(item, "DataSetRecordValues")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid DataSetRecordValues for record %s", dataSetRecordsTypeName, recordId), err.Error())
			return
		}
		if err := validateDataSetRecordValuesObject(recordValues); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid DataSetRecordValues for record %s", dataSetRecordsTypeName, recordId),
				err.Error(),
			)
			return
		}
		createTime, err := dataSetRecordRequiredInt64(item, "CreateTime")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid CreateTime", dataSetRecordsTypeName), err.Error())
			return
		}
		updateTime, err := dataSetRecordRequiredInt64(item, "UpdateTime")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid UpdateTime", dataSetRecordsTypeName), err.Error())
			return
		}
		ids = append(ids, recordId)
		records = append(records, dataSetRecordsItemModel{
			Id:                  types.StringValue(recordId),
			DataSetId:           types.StringValue(itemDataSetId),
			DataSetRecordId:     types.StringValue(recordId),
			DataSetName:         types.StringValue(dataSetName),
			DataSetRecordValues: types.StringValue(recordValues),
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
		dataSetId,
		recordFilter,
		fmt.Sprint(ids),
	}))
	model.Ids = idsList
	model.TotalCount = types.Int64Value(int64(totalCount))
	model.Records = records
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// afterMissPublish is a test synchronization point for RetryWithPolicy's late callback.
func dataSetRecordReadItems(ctx context.Context, dataSetId, recordFilter string, timeout time.Duration, policy helper.RetryPolicy, fetch func(context.Context) ([]map[string]interface{}, error), afterMissPublish ...func()) ([]map[string]interface{}, bool, error) {
	type readResult struct {
		items   []map[string]interface{}
		visible bool
	}
	visibilityCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	policy = policy.WithExtraRetryable(func(err error) bool {
		return stderrors.Is(err, errDataSetRecordNotVisible)
	})
	var lastMiss atomic.Pointer[readResult]
	result, err := helper.RetryWithPolicy(visibilityCtx, 0, policy, func() (readResult, error) {
		current := readResult{visible: recordFilter == ""}
		if visibilityCtx.Err() != nil {
			if ctx.Err() != nil {
				return current, ctx.Err()
			}
			if recordFilter != "" && lastMiss.Load() != nil {
				return current, errDataSetRecordNotVisible
			}
			return current, visibilityCtx.Err()
		}
		items, err := fetch(visibilityCtx)
		current.items = items
		if err != nil {
			return current, err
		}
		if recordFilter == "" {
			return current, nil
		}
		for _, item := range items {
			itemDataSetId, _ := item["DataSetId"].(string)
			recordId, _ := item["DataSetRecordId"].(string)
			if itemDataSetId == dataSetId && recordId == recordFilter {
				current.visible = true
				return current, nil
			}
		}
		miss := current
		lastMiss.Store(&miss)
		if len(afterMissPublish) > 0 && afterMissPublish[0] != nil {
			afterMissPublish[0]()
		}
		return current, errDataSetRecordNotVisible
	})
	if ctx.Err() != nil {
		return nil, false, ctx.Err()
	}
	cause := detectionRuleErrorCause(err)
	if recordFilter != "" {
		if miss := lastMiss.Load(); miss != nil &&
			(stderrors.Is(cause, errDataSetRecordNotVisible) || (stderrors.Is(cause, context.DeadlineExceeded) && visibilityCtx.Err() != nil)) {
			return miss.items, false, nil
		}
	}
	if err != nil {
		return nil, false, err
	}
	return result.items, result.visible, nil
}

func dataSetRecordRequiredString(object map[string]interface{}, key string) (string, error) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return "", fmt.Errorf("%s is required in every returned record row", key)
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string, got %T", key, raw)
	}
	if value == "" {
		return "", fmt.Errorf("%s must not be empty", key)
	}
	return value, nil
}

func dataSetRecordString(object map[string]interface{}, key string) types.String {
	if v, ok := object[key].(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func dataSetRecordRequiredInt64(object map[string]interface{}, key string) (types.Int64, error) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return types.Int64Null(), fmt.Errorf("%s is required in every returned record row", key)
	}
	return dataSetRecordInt64(object, key)
}

func dataSetRecordInt64(object map[string]interface{}, key string) (types.Int64, error) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return types.Int64Null(), nil
	}
	var value int64
	switch v := raw.(type) {
	case int:
		value = int64(v)
	case int32:
		value = int64(v)
	case int64:
		value = v
	case float32:
		fv := float64(v)
		if math.Trunc(fv) != fv || fv < math.MinInt64 || fv >= math.MaxInt64 {
			return types.Int64Null(), fmt.Errorf("%s must be an integer in the int64 range, got %T", key, raw)
		}
		value = int64(v)
	case float64:
		if math.Trunc(v) != v || v < math.MinInt64 || v >= math.MaxInt64 {
			return types.Int64Null(), fmt.Errorf("%s must be an integer in the int64 range, got %T", key, raw)
		}
		value = int64(v)
	case json.Number:
		parsed, err := v.Int64()
		if err != nil {
			return types.Int64Null(), fmt.Errorf("%s must be an integer in the int64 range: %w", key, err)
		}
		value = parsed
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return types.Int64Null(), fmt.Errorf("%s must be an integer in the int64 range: %w", key, err)
		}
		value = parsed
	default:
		return types.Int64Null(), fmt.Errorf("%s has unsupported numeric type %T", key, raw)
	}
	return types.Int64Value(value), nil
}
