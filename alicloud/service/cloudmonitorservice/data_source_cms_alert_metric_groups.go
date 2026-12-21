package cloudmonitorservice

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// This file is hand-written from the Cms 2024-03-30 CloudSpec AlertMetricGroup
// definition. AlertMetricGroup is a readonly resource that only exposes the
// ListAlertMetricGroups operation, so it is delivered as a data source.

const (
	alertMetricGroupsDataSourceTypeName = "alicloud_cms_alert_metric_groups"
	alertMetricGroupsListAction         = "ListAlertMetricGroups"
	alertMetricGroupsListPath           = "/alertMetricGroups"
	alertMetricGroupsPageSize           = 100
	alertMetricGroupsMaxPages           = 1000
	alertMetricGroupsRetryBudget        = 2 * time.Minute
)

var (
	_ datasource.DataSource              = &alertMetricGroupsDataSource{}
	_ datasource.DataSourceWithConfigure = &alertMetricGroupsDataSource{}
)

func NewAlertMetricGroupsDataSource() datasource.DataSource {
	return &alertMetricGroupsDataSource{readTimeout: alertMetricGroupsRetryBudget}
}

func NewAlertMetricGroupsDataSourceWithReadTimeout(readTimeout time.Duration) datasource.DataSource {
	return &alertMetricGroupsDataSource{readTimeout: readTimeout}
}

type alertMetricGroupsDataSource struct {
	fwadapt.DataSourceBase
	readTimeout time.Duration
}

type alertMetricGroupsDataSourceModel struct {
	Id             types.String `tfsdk:"id"`
	Ids            types.List   `tfsdk:"ids"`
	DatasourceType types.String `tfsdk:"datasource_type"`
	IncludeDetails types.Bool   `tfsdk:"include_details"`
	OutputFile     types.String `tfsdk:"output_file"`
	Groups         types.List   `tfsdk:"groups"`
}

var alertMetricGroupParamAttrTypes = map[string]attr.Type{
	"name":           types.StringType,
	"type":           types.StringType,
	"value":          types.StringType,
	"placeholder_cn": types.StringType,
	"placeholder_en": types.StringType,
	"min_width":      types.Int64Type,
	"max_width":      types.Int64Type,
}

var alertMetricGroupParamType = types.ObjectType{AttrTypes: alertMetricGroupParamAttrTypes}

var alertMetricGroupFilterAttrTypes = map[string]attr.Type{
	"dim":             types.StringType,
	"opt":             types.StringType,
	"display_name_cn": types.StringType,
	"display_name_en": types.StringType,
	"hidden":          types.BoolType,
	"label_disabled":  types.BoolType,
	"dim_disabled":    types.BoolType,
}

var alertMetricGroupFilterType = types.ObjectType{AttrTypes: alertMetricGroupFilterAttrTypes}

var alertMetricGroupAttrTypes = map[string]attr.Type{
	"alert_metric_group_id": types.StringType,
	"display_name_cn":       types.StringType,
	"display_name_en":       types.StringType,
	"datasource_types":      types.StringType,
	"order_index":           types.Int64Type,
	"description_cn":        types.StringType,
	"description_en":        types.StringType,
	"params":                types.ListType{ElemType: alertMetricGroupParamType},
	"filters":               types.ListType{ElemType: alertMetricGroupFilterType},
}

var alertMetricGroupType = types.ObjectType{AttrTypes: alertMetricGroupAttrTypes}

func (d *alertMetricGroupsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = alertMetricGroupsDataSourceTypeName
}

func (d *alertMetricGroupsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Cloud Monitor (CMS) 2.0 alert metric groups available in the current region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the configured filters and the matched alert metric group IDs.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of alert metric group IDs used to filter the results. When set, only the groups whose ID is in the list are returned, so an explicitly empty list matches nothing. When omitted, every group that matches the other filters is returned and this attribute reports the matched IDs.",
			},
			"datasource_type": schema.StringAttribute{
				Optional:    true,
				Description: "The data source type used to filter the alert metric groups. The filter is sent to the server and also applied on the provider side against the data source types of each group.",
			},
			"include_details": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to return the shared `params` and `filters` of each alert metric group.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"groups": schema.ListAttribute{
				Computed:    true,
				ElementType: alertMetricGroupType,
				Description: "A list of alert metric groups that match the configured filters.",
			},
		},
	}
}

func (d *alertMetricGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state alertMetricGroupsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An unset ids widens the query to the whole account; a configured list,
	// including an empty one, is the query. The IDs are also checked locally
	// after the listing so the result cannot depend on how the server narrows
	// the alertMetricGroupId query parameter.
	idsConfigured := !state.Ids.IsNull() && !state.Ids.IsUnknown()
	ids := alertMetricGroupStringListValues(state.Ids)
	var idSet map[string]bool
	if idsConfigured {
		idSet = make(map[string]bool, len(ids))
		for _, id := range ids {
			idSet[id] = true
		}
	}

	datasourceType := ""
	if !state.DatasourceType.IsNull() && !state.DatasourceType.IsUnknown() {
		datasourceType = state.DatasourceType.ValueString()
	}
	includeDetails := !state.IncludeDetails.IsNull() && !state.IncludeDetails.IsUnknown() && state.IncludeDetails.ValueBool()

	// An explicitly empty ids list can only produce an empty result, so the
	// pagination is skipped instead of reading every group for rows that are
	// all filtered out locally. A single configured ID is also sent as the
	// alertMetricGroupId filter, which the API supports; a longer list is
	// narrowed on the provider side because the parameter takes one ID.
	singleId := ""
	if idsConfigured && len(ids) == 1 {
		singleId = ids[0]
	}
	needList := !(idsConfigured && len(ids) == 0)
	var items []map[string]interface{}
	if needList {
		// One operation budget covers every page and its HTTP exchanges: a slow
		// or throttled listing must not restart the retry window on each page,
		// and cancelling the read aborts the request that is on the wire.
		opCtx, cancel := context.WithTimeout(ctx, d.readTimeout)
		defer cancel()
		var err error
		items, err = alertMetricGroupsList(opCtx, d.Meta(), datasourceType, singleId, includeDetails)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", alertMetricGroupsDataSourceTypeName, alertMetricGroupsListAction),
				err.Error(),
			)
			return
		}
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the read was cancelled or ran out of time", alertMetricGroupsDataSourceTypeName),
			ctxErr.Error(),
		)
		return
	}

	matchedIds := make([]string, 0, len(items))
	elements := make([]attr.Value, 0, len(items))
	records := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		id := alertMetricGroupString(item["alertMetricGroupId"])
		if id == "" {
			continue
		}
		if idSet != nil && !idSet[id] {
			continue
		}
		// The server filter is re-applied locally: an ignored datasourceType
		// parameter must not widen the result to groups of other types.
		if datasourceType != "" && !alertMetricGroupDatasourceTypeMatches(alertMetricGroupString(item["datasourceTypes"]), datasourceType) {
			continue
		}
		matchedIds = append(matchedIds, id)
		elements = append(elements, alertMetricGroupElement(id, item))
		records = append(records, item)
	}

	// ids and groups share the server order so ids[i] is the ID of groups[i].
	state.Id = types.StringValue(helper.DataResourceIdHash([]string{
		strings.Join(ids, ","),
		datasourceType,
		strconv.FormatBool(includeDetails),
		strings.Join(matchedIds, ","),
	}))
	state.Ids = alertMetricGroupStringList(matchedIds)
	state.Groups = types.ListValueMust(alertMetricGroupType, elements)

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, records); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", alertMetricGroupsDataSourceTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// alertMetricGroupsList reads every page of ListAlertMetricGroups. The server
// returns a nextToken for the next page and a totalCount of the matched
// groups, so the loop also stops once the reported total is reached. Every
// page uses the remaining operation deadline and applies max_retry_timeout to each retry wait.
func alertMetricGroupsList(ctx context.Context, client *client.AliyunClient, datasourceType, alertMetricGroupId string, includeDetails bool) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	nextToken := ""
	totalCount := int64(-1)
	deadline, hasDeadline := ctx.Deadline()
	for page := 1; page <= alertMetricGroupsMaxPages; page++ {
		timeout := alertMetricGroupsRetryBudget
		if hasDeadline {
			timeout = time.Until(deadline)
			if timeout <= 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				return nil, context.DeadlineExceeded
			}
		}
		timeout = client.GetRetryTimeout(timeout)
		query := map[string]*string{
			"maxResults":     helper.StringPointer(strconv.Itoa(alertMetricGroupsPageSize)),
			"includeDetails": helper.StringPointer(strconv.FormatBool(includeDetails)),
		}
		if datasourceType != "" {
			query["datasourceType"] = helper.StringPointer(datasourceType)
		}
		if alertMetricGroupId != "" {
			query["alertMetricGroupId"] = helper.StringPointer(alertMetricGroupId)
		}
		if nextToken != "" {
			query["nextToken"] = helper.StringPointer(nextToken)
		}

		response, err := helper.RetryWithPolicy(ctx, timeout,
			helper.DefaultReadPolicy(),
			func() (map[string]interface{}, error) {
				// RoaWithContext binds the HTTP exchange to the operation context
				// and disables SDK auto-retry, so RetryWithPolicy is the single
				// retry owner and a cancelled read aborts the in-flight request.
				return client.RoaWithContext(ctx, "GET", "Cms", "2024-03-30", alertMetricGroupsListPath, query, nil, nil)
			})
		logs.AddDebug(alertMetricGroupsListAction, response, query)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, alertMetricGroupsDataSourceTypeName, alertMetricGroupsListAction, errs.AlibabaCloudSdkGoERROR)
		}

		pageItems, parseErr := alertMetricGroupsItems(response)
		if parseErr != nil {
			return nil, parseErr
		}
		items = append(items, pageItems...)
		if value, ok := alertMetricGroupInt64(response["totalCount"]); ok {
			totalCount = value
		}
		if totalCount >= 0 && int64(len(items)) >= totalCount {
			return items, nil
		}
		next := alertMetricGroupString(response["nextToken"])
		if next == "" || next == nextToken {
			// A truncated listing must not be returned as a complete result:
			// when the service reported a total it must have been reached.
			if totalCount >= 0 && int64(len(items)) < totalCount {
				return nil, fmt.Errorf("%s reported totalCount=%d but returned only %d groups with no further page; the result was not returned because it would be incomplete", alertMetricGroupsListAction, totalCount, len(items))
			}
			return items, nil
		}
		nextToken = next
	}
	return nil, fmt.Errorf("%s returned a full page for %d consecutive requests (maxResults=%d), so pagination did not terminate; the result was not returned because it would be incomplete", alertMetricGroupsListAction, alertMetricGroupsMaxPages, alertMetricGroupsPageSize)
}

// alertMetricGroupsItems parses the data array of a ListAlertMetricGroups
// response. A missing key or an empty array yields an empty slice. A present
// value that is not an array of objects is an error instead of an empty list,
// so an unexpected response shape cannot be reported as an empty catalog.
func alertMetricGroupsItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return items, nil
	}
	raw, ok := response["data"]
	if !ok || raw == nil {
		return items, nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s response data is %T, want an array", alertMetricGroupsListAction, raw)
	}
	for _, value := range list {
		object, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s response data contains %T, want an object", alertMetricGroupsListAction, value)
		}
		items = append(items, object)
	}
	return items, nil
}

// alertMetricGroupElement converts one ListAlertMetricGroups entry into the
// data source object. The params and filters detail lists are empty when
// include_details is not enabled, or when the group defines none.
func alertMetricGroupElement(id string, object map[string]interface{}) attr.Value {
	return types.ObjectValueMust(alertMetricGroupAttrTypes, map[string]attr.Value{
		"alert_metric_group_id": types.StringValue(id),
		"display_name_cn":       types.StringValue(alertMetricGroupString(object["displayNameCn"])),
		"display_name_en":       types.StringValue(alertMetricGroupString(object["displayNameEn"])),
		"datasource_types":      types.StringValue(alertMetricGroupString(object["datasourceTypes"])),
		"order_index":           types.Int64Value(alertMetricGroupInt64Value(object["orderIndex"])),
		"description_cn":        types.StringValue(alertMetricGroupString(object["descriptionCn"])),
		"description_en":        types.StringValue(alertMetricGroupString(object["descriptionEn"])),
		"params":                alertMetricGroupParams(object["params"]),
		"filters":               alertMetricGroupFilters(object["filters"]),
	})
}

func alertMetricGroupParams(value interface{}) types.List {
	list, _ := value.([]interface{})
	elements := make([]attr.Value, 0, len(list))
	for _, raw := range list {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		elements = append(elements, types.ObjectValueMust(alertMetricGroupParamAttrTypes, map[string]attr.Value{
			"name":           types.StringValue(alertMetricGroupString(object["name"])),
			"type":           types.StringValue(alertMetricGroupString(object["type"])),
			"value":          types.StringValue(alertMetricGroupString(object["value"])),
			"placeholder_cn": types.StringValue(alertMetricGroupString(object["placeholderCn"])),
			"placeholder_en": types.StringValue(alertMetricGroupString(object["placeholderEn"])),
			"min_width":      types.Int64Value(alertMetricGroupInt64Value(object["minWidth"])),
			"max_width":      types.Int64Value(alertMetricGroupInt64Value(object["maxWidth"])),
		}))
	}
	return types.ListValueMust(alertMetricGroupParamType, elements)
}

func alertMetricGroupFilters(value interface{}) types.List {
	list, _ := value.([]interface{})
	elements := make([]attr.Value, 0, len(list))
	for _, raw := range list {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		elements = append(elements, types.ObjectValueMust(alertMetricGroupFilterAttrTypes, map[string]attr.Value{
			"dim":             types.StringValue(alertMetricGroupString(object["dim"])),
			"opt":             types.StringValue(alertMetricGroupString(object["opt"])),
			"display_name_cn": types.StringValue(alertMetricGroupString(object["displayNameCn"])),
			"display_name_en": types.StringValue(alertMetricGroupString(object["displayNameEn"])),
			"hidden":          types.BoolValue(alertMetricGroupBool(object["hidden"])),
			"label_disabled":  types.BoolValue(alertMetricGroupBool(object["labelDisabled"])),
			"dim_disabled":    types.BoolValue(alertMetricGroupBool(object["dimDisabled"])),
		}))
	}
	return types.ListValueMust(alertMetricGroupFilterType, elements)
}

// alertMetricGroupDatasourceTypeMatches reports whether a group supports the
// configured data source type. datasourceTypes is a string that may arrive as
// a JSON array or a separated list, so all three forms are accepted.
func alertMetricGroupDatasourceTypeMatches(value, filter string) bool {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return true
	}
	value = strings.TrimSpace(value)
	if value == "" {
		// The field is documented as part of the listing, but if the service
		// omits it the local check cannot prove a mismatch, so the server
		// result is kept instead of dropping a possibly valid group.
		return true
	}
	if strings.EqualFold(value, filter) {
		return true
	}
	if strings.HasPrefix(value, "[") {
		// The API returns a string that may be a JSON array; decode it as a
		// generic array so non-string members are still compared by their text
		// form instead of falling through to the separator split below.
		var values []interface{}
		if err := json.Unmarshal([]byte(value), &values); err == nil {
			for _, item := range values {
				if strings.EqualFold(strings.TrimSpace(alertMetricGroupString(item)), filter) {
					return true
				}
			}
			return false
		}
	}
	for _, item := range strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == ';' || r == '|'
	}) {
		if strings.EqualFold(strings.TrimSpace(item), filter) {
			return true
		}
	}
	return false
}

func alertMetricGroupStringListValues(value types.List) []string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	values := make([]string, 0, len(value.Elements()))
	for _, v := range value.Elements() {
		text, ok := v.(types.String)
		if !ok || text.IsNull() || text.IsUnknown() {
			continue
		}
		values = append(values, text.ValueString())
	}
	return values
}

func alertMetricGroupStringList(values []string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.ListValueMust(types.StringType, elements)
}

func alertMetricGroupString(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case []interface{}:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if text := alertMetricGroupString(item); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprint(v)
	}
}

func alertMetricGroupBool(value interface{}) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(v))
		return err == nil && parsed
	case float64:
		return v != 0
	}
	return false
}

func alertMetricGroupInt64Value(value interface{}) int64 {
	result, _ := alertMetricGroupInt64(value)
	return result
}

func alertMetricGroupInt64(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case json.Number:
		parsed, err := v.Int64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return parsed, err == nil
	}
	return 0, false
}
