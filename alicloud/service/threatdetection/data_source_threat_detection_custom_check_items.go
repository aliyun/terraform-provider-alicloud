package threatdetection

import (
	"context"
	"fmt"
	"sort"
	"strconv"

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

const customCheckItemsDataSourceTypeName = "alicloud_threat_detection_custom_check_items"

var (
	_ datasource.DataSource = &customCheckItemsDataSource{}
)

func NewCustomCheckItemsDataSource() datasource.DataSource {
	return &customCheckItemsDataSource{}
}

type customCheckItemsDataSource struct {
	fwadapt.DataSourceBase
}

type customCheckItemsDataSourceModel struct {
	Id            types.String `tfsdk:"id"`
	Ids           types.List   `tfsdk:"ids"`
	CheckShowName types.String `tfsdk:"check_show_name"`
	CheckTypes    types.List   `tfsdk:"check_types"`
	Statuses      types.List   `tfsdk:"statuses"`
	Lang          types.String `tfsdk:"lang"`
	TotalCount    types.Int64  `tfsdk:"total_count"`
	Items         types.List   `tfsdk:"items"`
}

func customCheckItemsItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":                types.StringType,
		"check_show_name":   types.StringType,
		"vendor":            types.StringType,
		"instance_type":     types.StringType,
		"instance_sub_type": types.StringType,
		"risk_level":        types.StringType,
		"status":            types.StringType,
		"check_type":        types.StringType,
		"check_rule":        types.StringType,
		"remark":            types.StringType,
		"description_type":  types.StringType,
		"description_value": types.StringType,
		"assist_info_type":  types.StringType,
		"assist_info_value": types.StringType,
		"solution_type":     types.StringType,
		"solution_value":    types.StringType,
	}}
}

func (d *customCheckItemsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = customCheckItemsDataSourceTypeName
}

func (d *customCheckItemsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Threat Detection custom check items of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the matched custom check item IDs.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of custom check item IDs to filter. When omitted or empty, no ID filter is applied. Each requested ID is queried through the ListCheckItems CheckId filter and the returned object identity is also verified on the provider side. The attribute also reports the IDs that matched.",
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"check_show_name": schema.StringAttribute{
				Optional:    true,
				Description: "The display name of the custom check item to filter. The provider also applies an exact match locally.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"check_types": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The source types of the custom check items to filter. Valid values: `CUSTOM`, `SYSTEM`.",
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf("CUSTOM", "SYSTEM")),
				},
			},
			"statuses": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The statuses of the custom check items to filter. Valid values: `EDIT`, `RELEASE`.",
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf("EDIT", "RELEASE")),
				},
			},
			"lang": schema.StringAttribute{
				Optional:    true,
				Description: "The language of the request and response. Valid values: `zh`, `en`. Defaults to `zh`.",
				Validators: []validator.String{
					stringvalidator.OneOf("zh", "en"),
				},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of custom check items returned by ListCheckItems for the request filters, before the provider-side local filters are applied.",
			},
			"items": schema.ListAttribute{
				Computed:    true,
				ElementType: customCheckItemsItemObjectType(),
				Description: "A list of custom check items that match the configured filters. Each element contains the fields returned by ListCheckItems.",
			},
		},
	}
}

func (d *customCheckItemsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model customCheckItemsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := map[string]interface{}{}
	if !model.CheckShowName.IsNull() && !model.CheckShowName.IsUnknown() && model.CheckShowName.ValueString() != "" {
		request["CheckShowName"] = model.CheckShowName.ValueString()
	}
	if !model.Lang.IsNull() && !model.Lang.IsUnknown() && model.Lang.ValueString() != "" {
		request["Lang"] = model.Lang.ValueString()
	}
	var checkTypes []string
	if !model.CheckTypes.IsNull() && !model.CheckTypes.IsUnknown() {
		resp.Diagnostics.Append(model.CheckTypes.ElementsAs(ctx, &checkTypes, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(checkTypes) > 0 {
			request["CheckTypes"] = checkTypes
		}
	}
	checkTypeFilter := customCheckItemStringSet(checkTypes)
	var statuses []string
	if !model.Statuses.IsNull() && !model.Statuses.IsUnknown() {
		resp.Diagnostics.Append(model.Statuses.ElementsAs(ctx, &statuses, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(statuses) > 0 {
			request["Statuses"] = statuses
		}
	}
	statusFilter := customCheckItemStringSet(statuses)
	var idFilter map[string]struct{}
	var requestedIds []string
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for index, id := range ids {
			if id == "" {
				resp.Diagnostics.AddError(
					"Reading "+customCheckItemsDataSourceTypeName,
					fmt.Sprintf("ids[%d] must not be empty.", index),
				)
				return
			}
		}
		if len(ids) > 0 {
			idFilter = make(map[string]struct{}, len(ids))
			for _, id := range ids {
				parsed, err := strconv.ParseInt(id, 10, 64)
				if err != nil {
					resp.Diagnostics.AddError(
						"Reading "+customCheckItemsDataSourceTypeName,
						fmt.Sprintf("ids element %q is not a numeric custom check item ID.", id),
					)
					return
				}
				canonical := strconv.FormatInt(parsed, 10)
				if _, ok := idFilter[canonical]; ok {
					continue
				}
				idFilter[canonical] = struct{}{}
				requestedIds = append(requestedIds, canonical)
			}
		}
	}

	service := NewService(d.Meta())
	var all []map[string]interface{}
	total := 0
	if idFilter != nil {
		// Query each requested ID through the service-side CheckId filter and
		// still verify the returned object identity against the requested set.
		// The whole batch shares one read budget.
		checkIds := make([]int64, 0, len(requestedIds))
		for _, requestedId := range requestedIds {
			checkId, _ := strconv.ParseInt(requestedId, 10, 64)
			checkIds = append(checkIds, checkId)
		}
		var err error
		all, total, err = service.ListCustomCheckItemsForIDs(ctx, request, checkIds)
		if err != nil {
			resp.Diagnostics.AddError(
				"Listing "+customCheckItemsDataSourceTypeName+": calling ListCheckItems",
				err.Error(),
			)
			return
		}
	} else {
		var err error
		all, total, err = service.ListCustomCheckItems(ctx, request)
		if err != nil {
			resp.Diagnostics.AddError(
				"Listing "+customCheckItemsDataSourceTypeName+": calling ListCheckItems",
				err.Error(),
			)
			return
		}
	}

	checkShowName := ""
	if !model.CheckShowName.IsNull() && !model.CheckShowName.IsUnknown() {
		checkShowName = model.CheckShowName.ValueString()
	}
	filtered := make([]map[string]interface{}, 0, len(all))
	seen := make(map[string]struct{}, len(all))
	for _, item := range all {
		id := customCheckItemIdString(item["CheckId"])
		if id == "" {
			continue
		}
		if idFilter != nil {
			if _, ok := idFilter[id]; !ok {
				continue
			}
		}
		if checkShowName != "" {
			if name, _ := item["CheckShowName"].(string); name != checkShowName {
				continue
			}
		}
		if checkTypeFilter != nil {
			checkType, _ := item["CheckType"].(string)
			if _, ok := checkTypeFilter[checkType]; !ok {
				continue
			}
		}
		if statusFilter != nil {
			status, _ := item["Status"].(string)
			if _, ok := statusFilter[status]; !ok {
				continue
			}
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		filtered = append(filtered, item)
	}
	sort.Slice(filtered, func(i, j int) bool {
		left, leftOK := customCheckItemInt64Value(filtered[i]["CheckId"])
		right, rightOK := customCheckItemInt64Value(filtered[j]["CheckId"])
		if leftOK && rightOK {
			return left < right
		}
		return customCheckItemIdString(filtered[i]["CheckId"]) < customCheckItemIdString(filtered[j]["CheckId"])
	})

	itemValues := make([]attr.Value, 0, len(filtered))
	matchedIds := make([]string, 0, len(filtered))
	for _, item := range filtered {
		id := customCheckItemIdString(item["CheckId"])
		matchedIds = append(matchedIds, id)
		descriptionType, descriptionValue := customCheckItemTextPair(item["Description"])
		assistInfoType, assistInfoValue := customCheckItemTextPair(item["AssistInfo"])
		solutionType, solutionValue := customCheckItemTextPair(item["Solution"])
		itemValues = append(itemValues, types.ObjectValueMust(customCheckItemsItemObjectType().AttrTypes, map[string]attr.Value{
			"id":                types.StringValue(id),
			"check_show_name":   customCheckItemDataSourceString(item, "CheckShowName"),
			"vendor":            customCheckItemDataSourceString(item, "Vendor"),
			"instance_type":     customCheckItemDataSourceString(item, "InstanceType"),
			"instance_sub_type": customCheckItemDataSourceString(item, "InstanceSubType"),
			"risk_level":        customCheckItemDataSourceString(item, "RiskLevel"),
			"status":            customCheckItemDataSourceString(item, "Status"),
			"check_type":        customCheckItemDataSourceString(item, "CheckType"),
			"check_rule":        customCheckItemDataSourceString(item, "CheckRule"),
			"remark":            customCheckItemDataSourceString(item, "Remark"),
			"description_type":  descriptionType,
			"description_value": descriptionValue,
			"assist_info_type":  assistInfoType,
			"assist_info_value": assistInfoValue,
			"solution_type":     solutionType,
			"solution_value":    solutionValue,
		}))
	}

	idsList, idsDiags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(idsDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = types.StringValue(helper.DataResourceIdHash(matchedIds))
	model.Ids = idsList
	model.TotalCount = types.Int64Value(int64(total))
	model.Items = types.ListValueMust(customCheckItemsItemObjectType(), itemValues)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func customCheckItemStringSet(values []string) map[string]struct{} {
	if len(values) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}
	return set
}

func customCheckItemDataSourceString(object map[string]interface{}, key string) types.String {
	if value, ok := object[key].(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func customCheckItemTextPair(value interface{}) (types.String, types.String) {
	raw, ok := value.(map[string]interface{})
	if !ok || raw == nil {
		return types.StringNull(), types.StringNull()
	}
	textValue, _ := raw["Value"].(string)
	if textValue == "" {
		return types.StringNull(), types.StringNull()
	}
	textType, _ := raw["Type"].(string)
	if textType == "" {
		textType = customCheckItemTextTypeDefault
	}
	return types.StringValue(textType), types.StringValue(textValue)
}
