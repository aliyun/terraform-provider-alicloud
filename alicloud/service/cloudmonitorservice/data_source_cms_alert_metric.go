package cloudmonitorservice

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	alertMetricsTypeName   = "alicloud_cms_alert_metric"
	alertMetricsProduct    = "Cms"
	alertMetricsAPIVersion = "2024-03-30"
	alertMetricsPath       = "/alertMetrics"
	alertMetricsTimeout    = 2 * time.Minute
)

var (
	_ datasource.DataSource              = (*alertMetricsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*alertMetricsDataSource)(nil)
)

func NewAlertMetricsDataSource() datasource.DataSource {
	return &alertMetricsDataSource{}
}

type alertMetricsDataSource struct {
	fwadapt.DataSourceBase
}

type alertMetricsModel struct {
	Id             types.String       `tfsdk:"id"`
	Ids            types.List         `tfsdk:"ids"`
	Group          types.String       `tfsdk:"group"`
	IncludeDetails types.Bool         `tfsdk:"include_details"`
	OutputFile     types.String       `tfsdk:"output_file"`
	TotalCount     types.Int64        `tfsdk:"total_count"`
	Metrics        []alertMetricModel `tfsdk:"metrics"`
}

type alertMetricModel struct {
	Id                 types.String                   `tfsdk:"id"`
	AlertMetricId      types.String                   `tfsdk:"alert_metric_id"`
	Group              types.String                   `tfsdk:"group"`
	AlertLevel         types.String                   `tfsdk:"alert_level"`
	AlertMessageCn     types.String                   `tfsdk:"alert_message_cn"`
	AlertMessageEn     types.String                   `tfsdk:"alert_message_en"`
	DisplayNameCn      types.String                   `tfsdk:"display_name_cn"`
	DisplayNameEn      types.String                   `tfsdk:"display_name_en"`
	DisplayStatementCn types.String                   `tfsdk:"display_statement_cn"`
	DisplayStatementEn types.String                   `tfsdk:"display_statement_en"`
	Duration           types.Int64                    `tfsdk:"duration"`
	UnitCn             types.String                   `tfsdk:"unit_cn"`
	UnitEn             types.String                   `tfsdk:"unit_en"`
	BaseUnit           types.String                   `tfsdk:"base_unit"`
	ExtInfo            types.Map                      `tfsdk:"ext_info"`
	ExprTemplate       []alertMetricExprTemplateModel `tfsdk:"expr_template"`
	Filters            []alertMetricFilterModel       `tfsdk:"filters"`
	Params             []alertMetricParamModel        `tfsdk:"params"`
}

type alertMetricExprTemplateModel struct {
	Tpl  types.String `tfsdk:"tpl"`
	Type types.String `tfsdk:"type"`
}

type alertMetricFilterModel struct {
	Dim           types.String                   `tfsdk:"dim"`
	DisplayNameCn types.String                   `tfsdk:"display_name_cn"`
	DisplayNameEn types.String                   `tfsdk:"display_name_en"`
	Hidden        types.Bool                     `tfsdk:"hidden"`
	LabelDisabled types.Bool                     `tfsdk:"label_disabled"`
	DimDisabled   types.Bool                     `tfsdk:"dim_disabled"`
	Opt           types.String                   `tfsdk:"opt"`
	SupportedOpts []alertMetricSupportedOptModel `tfsdk:"supported_opts"`
}

type alertMetricSupportedOptModel struct {
	DisplayNameCn types.String `tfsdk:"display_name_cn"`
	DisplayNameEn types.String `tfsdk:"display_name_en"`
	Value         types.String `tfsdk:"value"`
}

type alertMetricParamModel struct {
	MaxWidth      types.Int64                  `tfsdk:"max_width"`
	MinWidth      types.Int64                  `tfsdk:"min_width"`
	Name          types.String                 `tfsdk:"name"`
	PlaceholderCn types.String                 `tfsdk:"placeholder_cn"`
	PlaceholderEn types.String                 `tfsdk:"placeholder_en"`
	Type          types.String                 `tfsdk:"type"`
	Value         types.String                 `tfsdk:"value"`
	Values        []alertMetricParamValueModel `tfsdk:"values"`
}

type alertMetricParamValueModel struct {
	LabelCn types.String `tfsdk:"label_cn"`
	LabelEn types.String `tfsdk:"label_en"`
	Value   types.String `tfsdk:"value"`
}

var alertMetricExprTemplateAttrTypes = map[string]attr.Type{
	"tpl":  types.StringType,
	"type": types.StringType,
}

var alertMetricSupportedOptAttrTypes = map[string]attr.Type{
	"display_name_cn": types.StringType,
	"display_name_en": types.StringType,
	"value":           types.StringType,
}

var alertMetricFilterAttrTypes = map[string]attr.Type{
	"dim":             types.StringType,
	"display_name_cn": types.StringType,
	"display_name_en": types.StringType,
	"hidden":          types.BoolType,
	"label_disabled":  types.BoolType,
	"dim_disabled":    types.BoolType,
	"opt":             types.StringType,
	"supported_opts":  types.ListType{ElemType: types.ObjectType{AttrTypes: alertMetricSupportedOptAttrTypes}},
}

var alertMetricParamValueAttrTypes = map[string]attr.Type{
	"label_cn": types.StringType,
	"label_en": types.StringType,
	"value":    types.StringType,
}

var alertMetricParamAttrTypes = map[string]attr.Type{
	"max_width":      types.Int64Type,
	"min_width":      types.Int64Type,
	"name":           types.StringType,
	"placeholder_cn": types.StringType,
	"placeholder_en": types.StringType,
	"type":           types.StringType,
	"value":          types.StringType,
	"values":         types.ListType{ElemType: types.ObjectType{AttrTypes: alertMetricParamValueAttrTypes}},
}

var alertMetricAttrTypes = map[string]attr.Type{
	"id":                   types.StringType,
	"alert_metric_id":      types.StringType,
	"group":                types.StringType,
	"alert_level":          types.StringType,
	"alert_message_cn":     types.StringType,
	"alert_message_en":     types.StringType,
	"display_name_cn":      types.StringType,
	"display_name_en":      types.StringType,
	"display_statement_cn": types.StringType,
	"display_statement_en": types.StringType,
	"duration":             types.Int64Type,
	"unit_cn":              types.StringType,
	"unit_en":              types.StringType,
	"base_unit":            types.StringType,
	"ext_info":             types.MapType{ElemType: types.StringType},
	"expr_template":        types.ListType{ElemType: types.ObjectType{AttrTypes: alertMetricExprTemplateAttrTypes}},
	"filters":              types.ListType{ElemType: types.ObjectType{AttrTypes: alertMetricFilterAttrTypes}},
	"params":               types.ListType{ElemType: types.ObjectType{AttrTypes: alertMetricParamAttrTypes}},
}

var alertMetricObjectType = types.ObjectType{AttrTypes: alertMetricAttrTypes}

func (d *alertMetricsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = alertMetricsTypeName
}

func (d *alertMetricsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the list of Cloud Monitor (CMS) 2.0 alert metrics available in the account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of alert metric IDs used to filter the results. When omitted, all alert metrics that match the other filters are returned and `ids` contains their IDs. When set, the configured list is preserved in state and only `metrics` and `total_count` are limited to the intersection with the other filters, so an explicitly empty list yields no alert metrics.",
			},
			"group": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the alert metric group used to narrow the query, sent to the server as the `group` parameter. Only alert metrics that belong to the group are returned.",
			},
			"include_details": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to include the detailed attributes of each alert metric, sent to the server as the `includeDetails` parameter. When it is unset or `false`, the `filters`, `params` and `expr_template` details are not returned.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of alert metrics returned by the query.",
			},
			"metrics": schema.ListAttribute{
				Computed:    true,
				ElementType: alertMetricObjectType,
				Description: "A list of alert metrics that match the configured filters.",
			},
		},
	}
}

func (d *alertMetricsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state alertMetricsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	group := ""
	if !state.Group.IsNull() && !state.Group.IsUnknown() {
		group = state.Group.ValueString()
	}

	idsConfigured := !state.Ids.IsNull() && !state.Ids.IsUnknown()
	configuredIds := contactStringListValues(state.Ids)
	idSet := make(map[string]bool, len(configuredIds))
	for _, value := range configuredIds {
		idSet[value] = true
	}

	// An explicitly empty ids list can only produce an empty result, so the
	// listing is skipped instead of reading the account for rows that are all
	// filtered out locally.
	if idsConfigured && len(configuredIds) == 0 {
		d.setEmptyResult(ctx, state, group, configuredIds, resp)
		return
	}

	query := map[string]*string{"RegionId": helper.StringPointer(d.Meta().RegionId)}
	if group != "" {
		query["group"] = helper.StringPointer(group)
	}
	if !state.IncludeDetails.IsNull() && !state.IncludeDetails.IsUnknown() {
		query["includeDetails"] = helper.StringPointer(strconv.FormatBool(state.IncludeDetails.ValueBool()))
	}

	// ListAlertMetrics returns the complete collection when no page parameter
	// is sent, while following its nextToken cursor fails with HTTP 500 on the
	// second page (the CMS backend rejects the cursor it returned itself). The
	// full collection is therefore requested in a single call and filtered
	// locally: the server filters are re-applied so the result cannot depend on
	// how the server narrows them, and a configured id that matches nothing
	// yields an empty result instead of an error. The server total is compared
	// with the returned rows, so a paginated or truncated response is reported
	// instead of being silently accepted.
	items, err := alertMetricsFetch(ctx, d, query)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", alertMetricsTypeName, alertMetricsPath),
			err.Error(),
		)
		return
	}
	// The backend may return the collection in a different order between
	// reads; sort by id so the list attributes and any metrics.N references
	// stay stable across plans.
	sort.SliceStable(items, func(i, j int) bool {
		return alertMetricsString(items[i]["alertMetricId"]) < alertMetricsString(items[j]["alertMetricId"])
	})

	matched := make([]map[string]interface{}, 0, len(items))
	matchedIds := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		id := alertMetricsString(item["alertMetricId"])
		if id == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: validating response", alertMetricsTypeName),
				"The ListAlertMetrics response contains an entry without alertMetricId; the response is malformed and no result was returned",
			)
			return
		}
		if seen[id] {
			continue
		}
		if idsConfigured && !idSet[id] {
			continue
		}
		if group != "" && alertMetricsString(item["group"]) != group {
			continue
		}
		seen[id] = true
		matched = append(matched, item)
		matchedIds = append(matchedIds, id)
	}

	metrics := make([]alertMetricModel, 0, len(matched))
	for _, item := range matched {
		metric, err := alertMetricFromAPI(item)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping response", alertMetricsTypeName),
				err.Error(),
			)
			return
		}
		metrics = append(metrics, metric)
	}

	state.Id = types.StringValue(helper.DataResourceIdHash([]string{
		group,
		contactBoolHashValue(state.IncludeDetails),
		contactJoinValues(configuredIds),
	}))
	if !idsConfigured {
		idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		state.Ids = idsList
	}
	state.TotalCount = types.Int64Value(int64(len(matched)))
	state.Metrics = metrics

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, matched); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", alertMetricsTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// setEmptyResult records a legal empty result and clears every computed value,
// so a re-read never keeps the previous query's metrics or export. The caller
// passes the same configured ids used for the main read, so both paths hash
// the same filter value.
func (d *alertMetricsDataSource) setEmptyResult(ctx context.Context, state alertMetricsModel, group string, configuredIds []string, resp *datasource.ReadResponse) {
	state.Id = types.StringValue(helper.DataResourceIdHash([]string{
		group,
		contactBoolHashValue(state.IncludeDetails),
		contactJoinValues(configuredIds),
	}))
	state.TotalCount = types.Int64Value(0)
	state.Metrics = []alertMetricModel{}
	if err := helper.DataResourceWriteOutputFile(state.OutputFile, []map[string]interface{}{}); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", alertMetricsTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func alertMetricFromAPI(item map[string]interface{}) (alertMetricModel, error) {
	duration, err := alertMetricsOptionalInt64(item["duration"])
	if err != nil {
		return alertMetricModel{}, fmt.Errorf("converting duration for alert metric %q: %w", alertMetricsString(item["alertMetricId"]), err)
	}
	params, err := alertMetricParamsFromAPI(item["params"])
	if err != nil {
		return alertMetricModel{}, fmt.Errorf("converting params for alert metric %q: %w", alertMetricsString(item["alertMetricId"]), err)
	}

	return alertMetricModel{
		Id:                 types.StringValue(alertMetricsString(item["alertMetricId"])),
		AlertMetricId:      types.StringValue(alertMetricsString(item["alertMetricId"])),
		Group:              types.StringValue(alertMetricsString(item["group"])),
		AlertLevel:         types.StringValue(alertMetricsString(item["alertLevel"])),
		AlertMessageCn:     types.StringValue(alertMetricsString(item["alertMessageCn"])),
		AlertMessageEn:     types.StringValue(alertMetricsString(item["alertMessageEn"])),
		DisplayNameCn:      types.StringValue(alertMetricsString(item["displayNameCn"])),
		DisplayNameEn:      types.StringValue(alertMetricsString(item["displayNameEn"])),
		DisplayStatementCn: types.StringValue(alertMetricsString(item["displayStatementCn"])),
		DisplayStatementEn: types.StringValue(alertMetricsString(item["displayStatementEn"])),
		Duration:           duration,
		UnitCn:             types.StringValue(alertMetricsString(item["unitCn"])),
		UnitEn:             types.StringValue(alertMetricsString(item["unitEn"])),
		BaseUnit:           types.StringValue(alertMetricsString(item["baseUnit"])),
		ExtInfo:            alertMetricsStringMap(item["extInfo"]),
		ExprTemplate:       alertMetricExprTemplateFromAPI(item["exprTemplate"]),
		Filters:            alertMetricFiltersFromAPI(item["filters"]),
		Params:             params,
	}, nil
}

func alertMetricExprTemplateFromAPI(raw interface{}) []alertMetricExprTemplateModel {
	var objects []map[string]interface{}
	switch value := raw.(type) {
	case map[string]interface{}:
		objects = []map[string]interface{}{value}
	case []interface{}:
		objects = alertMetricsObjectList(value)
	}
	templates := make([]alertMetricExprTemplateModel, 0, len(objects))
	for _, object := range objects {
		if len(object) == 0 {
			continue
		}
		templates = append(templates, alertMetricExprTemplateModel{
			Tpl:  types.StringValue(alertMetricsString(object["tpl"])),
			Type: types.StringValue(alertMetricsString(object["type"])),
		})
	}
	return templates
}

func alertMetricFiltersFromAPI(raw interface{}) []alertMetricFilterModel {
	objects := alertMetricsObjectList(raw)
	filters := make([]alertMetricFilterModel, 0, len(objects))
	for _, object := range objects {
		supportedOpts := make([]alertMetricSupportedOptModel, 0)
		for _, opt := range alertMetricsObjectList(object["supportedOpts"]) {
			supportedOpts = append(supportedOpts, alertMetricSupportedOptModel{
				DisplayNameCn: types.StringValue(alertMetricsString(opt["displayNameCn"])),
				DisplayNameEn: types.StringValue(alertMetricsString(opt["displayNameEn"])),
				Value:         types.StringValue(alertMetricsString(opt["value"])),
			})
		}
		hidden := types.BoolNull()
		if value, ok := object["hidden"].(bool); ok {
			hidden = types.BoolValue(value)
		}
		labelDisabled := types.BoolNull()
		if value, ok := object["labelDisabled"].(bool); ok {
			labelDisabled = types.BoolValue(value)
		}
		dimDisabled := types.BoolNull()
		if value, ok := object["dimDisabled"].(bool); ok {
			dimDisabled = types.BoolValue(value)
		}
		filters = append(filters, alertMetricFilterModel{
			Dim:           types.StringValue(alertMetricsString(object["dim"])),
			DisplayNameCn: types.StringValue(alertMetricsString(object["displayNameCn"])),
			DisplayNameEn: types.StringValue(alertMetricsString(object["displayNameEn"])),
			Hidden:        hidden,
			LabelDisabled: labelDisabled,
			DimDisabled:   dimDisabled,
			Opt:           types.StringValue(alertMetricsString(object["opt"])),
			SupportedOpts: supportedOpts,
		})
	}
	return filters
}

func alertMetricParamsFromAPI(raw interface{}) ([]alertMetricParamModel, error) {
	objects := alertMetricsObjectList(raw)
	params := make([]alertMetricParamModel, 0, len(objects))
	for _, object := range objects {
		values := make([]alertMetricParamValueModel, 0)
		for _, value := range alertMetricsObjectList(object["values"]) {
			values = append(values, alertMetricParamValueModel{
				LabelCn: types.StringValue(alertMetricsString(value["labelCn"])),
				LabelEn: types.StringValue(alertMetricsString(value["labelEn"])),
				Value:   types.StringValue(alertMetricsString(value["value"])),
			})
		}
		maxWidth, err := alertMetricsOptionalInt64(object["maxWidth"])
		if err != nil {
			return nil, fmt.Errorf("maxWidth: %w", err)
		}
		minWidth, err := alertMetricsOptionalInt64(object["minWidth"])
		if err != nil {
			return nil, fmt.Errorf("minWidth: %w", err)
		}
		params = append(params, alertMetricParamModel{
			MaxWidth:      maxWidth,
			MinWidth:      minWidth,
			Name:          types.StringValue(alertMetricsString(object["name"])),
			PlaceholderCn: types.StringValue(alertMetricsString(object["placeholderCn"])),
			PlaceholderEn: types.StringValue(alertMetricsString(object["placeholderEn"])),
			Type:          types.StringValue(alertMetricsString(object["type"])),
			Value:         types.StringValue(alertMetricsString(object["value"])),
			Values:        values,
		})
	}
	return params, nil
}

// alertMetricsFetch performs one retried read and rejects a response that
// carries fewer rows than its own totalCount or another page token. Either
// would mean the backend paged the answer, and returning it as the complete
// result would silently drop alert metrics. The single read budget honors an
// operation deadline and the provider-level max_retry_timeout override, and
// the in-flight request is bound to ctx so cancellation aborts it.
func alertMetricsFetch(ctx context.Context, d *alertMetricsDataSource, query map[string]*string) ([]map[string]interface{}, error) {
	client := d.Meta()
	timeout := alertMetricsTimeout
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
		if timeout <= 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return nil, context.DeadlineExceeded
		}
	}
	timeout = client.GetRetryTimeout(timeout)
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// The CMS read contract marks Forbidden as transient, and the account-level
	// FrequencyLimit rejection is neither 429 nor a "Throttling" substring, so
	// the shared read policy would treat both as non-retryable; retry them within
	// the same read budget and backoff, which keeps the retries bounded by the
	// operation context and cancellation.
	policy := helper.DefaultReadPolicy().WithExtraCodes("Forbidden").WithExtraCodes(contactRetryCodes...)
	response, err := helper.RetryWithPolicy(opCtx, timeout, policy, func() (map[string]interface{}, error) {
		// RoaWithContext binds the HTTP exchange to the operation context and
		// disables SDK auto-retry, so RetryWithPolicy is the single retry owner
		// and cancelling the read or reaching the read budget aborts the request
		// already on the wire.
		response, err := client.RoaWithContext(opCtx, "GET", alertMetricsProduct, alertMetricsAPIVersion, alertMetricsPath, query, nil, nil)
		if err != nil {
			return response, alertMetricsAsServerError(err)
		}
		if err := alertMetricsResponseError(response); err != nil {
			return response, err
		}
		return response, nil
	})
	logs.AddDebug(alertMetricsPath, response, query)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, alertMetricsTypeName, alertMetricsPath, errs.AlibabaCloudSdkGoERROR)
	}
	items, err := alertMetricsData(response)
	if err != nil {
		return nil, err
	}
	if err := alertMetricsValidateItems(items); err != nil {
		return nil, err
	}
	rawTotal, ok := response["totalCount"]
	if !ok || rawTotal == nil {
		return nil, fmt.Errorf("%s returned no totalCount, so the completeness of the response cannot be verified. The provider does not follow the nextToken cursor because the CMS backend fails with HTTP 500 on its second page", alertMetricsPath)
	}
	if value, isString := rawTotal.(string); isString && value == "" {
		return nil, fmt.Errorf("%s returned no totalCount, so the completeness of the response cannot be verified. The provider does not follow the nextToken cursor because the CMS backend fails with HTTP 500 on its second page", alertMetricsPath)
	}
	total, err := convert.FormatInt64(rawTotal)
	if err != nil {
		return nil, fmt.Errorf("%s returned an invalid totalCount: %w", alertMetricsPath, err)
	}
	if total > int64(len(items)) {
		return nil, fmt.Errorf("%s returned %d of %d alert metrics in one response. The provider does not follow the nextToken cursor because the CMS backend fails with HTTP 500 on its second page; the result was not returned because it would be incomplete", alertMetricsPath, len(items), total)
	}
	if raw, ok := response["nextToken"]; ok && raw != nil {
		token, isString := raw.(string)
		if !isString {
			return nil, fmt.Errorf("%s returned a %T nextToken value instead of a string, so the completeness of the response cannot be verified", alertMetricsPath, raw)
		}
		if token != "" {
			return nil, fmt.Errorf("%s returned a non-empty nextToken, so the response may be one page of a larger collection. The provider does not follow the nextToken cursor because the CMS backend fails with HTTP 500 on its second page; the result was not returned because it could be incomplete", alertMetricsPath)
		}
	}
	return items, nil
}

// alertMetricsEnvelopeServerError preserves the API error while applying the shared bounded 5xx retry class.
type alertMetricsEnvelopeServerError struct {
	err error
}

func (e *alertMetricsEnvelopeServerError) Error() string {
	return e.err.Error()
}

func (e *alertMetricsEnvelopeServerError) HTTPStatusCode() int {
	return 500
}

func (e *alertMetricsEnvelopeServerError) Unwrap() error {
	return e.err
}

func alertMetricsAsServerError(err error) error {
	if err == nil || !errs.IsExpectedErrors(err, []string{"InternalError", "InternalUnknownError"}) {
		return err
	}
	return &alertMetricsEnvelopeServerError{err: err}
}

func alertMetricsResponseError(response map[string]interface{}) error {
	if response == nil {
		return nil
	}
	// The backend has been observed to answer 2xx with a non-success envelope
	// whose keys are capitalized (Success/Code) or whose success flag is not a
	// Go bool, and whose Message is empty. Read both spellings and reject every
	// value that is not clearly a success, so such an envelope never turns into
	// an empty successful result or rewrites output_file.
	if raw, key, ok := alertMetricsEnvelopeValue(response, "success", "Success"); ok {
		passed, recognized := alertMetricsSuccessFlag(raw)
		if !recognized {
			return fmt.Errorf("%s returned an unrecognized %s value %v, so the read result cannot be verified; no result was returned", alertMetricsPath, key, raw)
		}
		if passed {
			return nil
		}
		code := alertMetricsEnvelopeCode(response)
		return alertMetricsFailedResponseError(response, code)
	}
	// A response without the success flag may still carry an error code. Treat
	// any non-success value as a failed read instead of an empty result.
	if code, _, ok := alertMetricsEnvelopeValue(response, "code", "Code"); ok && code != nil {
		if alertMetricsCodeIsSuccess(code) {
			return nil
		}
		return alertMetricsFailedResponseError(response, code)
	}
	return nil
}

func alertMetricsFailedResponseError(response map[string]interface{}, code interface{}) error {
	err := errs.NewProviderError(fmt.Sprint(code), fmt.Sprintf("%s failed, code: %v, message: %v", alertMetricsPath, code, alertMetricsEnvelopeMessage(response)))
	switch fmt.Sprint(code) {
	case "InternalError", "InternalUnknownError":
		return &alertMetricsEnvelopeServerError{err: err}
	}
	return err
}

func alertMetricsEnvelopeValue(response map[string]interface{}, names ...string) (interface{}, string, bool) {
	for _, name := range names {
		if value, ok := response[name]; ok {
			return value, name, true
		}
	}
	return nil, "", false
}

func alertMetricsEnvelopeCode(response map[string]interface{}) interface{} {
	if code, _, ok := alertMetricsEnvelopeValue(response, "code", "Code"); ok && code != nil {
		return code
	}
	return nil
}

func alertMetricsEnvelopeMessage(response map[string]interface{}) interface{} {
	if message, _, ok := alertMetricsEnvelopeValue(response, "message", "Message"); ok {
		return message
	}
	return nil
}

// alertMetricsSuccessFlag reads the success flag in the shapes the backend may
// use. A value that is not clearly true or false is reported as unrecognized so
// the caller fails closed instead of publishing an unverified result.
func alertMetricsSuccessFlag(raw interface{}) (bool, bool) {
	switch value := raw.(type) {
	case bool:
		return value, true
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "true", "1", "ok", "success":
			return true, true
		case "false", "0", "fail", "failed", "error":
			return false, true
		default:
			return false, false
		}
	case float64:
		return value != 0, true
	case float32:
		return value != 0, true
	case int:
		return value != 0, true
	case int32:
		return value != 0, true
	case int64:
		return value != 0, true
	case json.Number:
		parsed, err := value.Float64()
		if err != nil {
			return false, false
		}
		return parsed != 0, true
	default:
		return false, false
	}
}

func alertMetricsCodeIsSuccess(raw interface{}) bool {
	switch strings.ToLower(strings.TrimSpace(fmt.Sprint(raw))) {
	case "", "0", "200", "success", "ok":
		return true
	}
	return false
}

func alertMetricsData(response map[string]interface{}) ([]map[string]interface{}, error) {
	if response == nil {
		return nil, fmt.Errorf("%s returned no response body", alertMetricsPath)
	}
	raw, ok := response["data"]
	if !ok {
		return nil, fmt.Errorf("%s returned no data field, so the alert metrics cannot be decoded", alertMetricsPath)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s returned a %T data value instead of an array, so the response is malformed and no result was returned", alertMetricsPath, raw)
	}
	items := make([]map[string]interface{}, 0, len(list))
	for index, value := range list {
		object, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s returned a %T element at data[%d] instead of an object, so the response is malformed and no result was returned", alertMetricsPath, value, index)
		}
		items = append(items, object)
	}
	return items, nil
}

// alertMetricsValidateItems rejects malformed nested detail shapes before any
// state or output_file write: filters/params and their nested supportedOpts/values
// must be arrays of objects, exprTemplate must be an object or an array of
// objects, and extInfo must be an object. Missing or null fields stay valid, and
// a legitimate empty collection is never turned into an error.
func alertMetricsValidateItems(items []map[string]interface{}) error {
	for index, item := range items {
		base := fmt.Sprintf("data[%d]", index)
		for _, field := range []string{"filters", "params"} {
			raw, ok := item[field]
			if !ok || raw == nil {
				continue
			}
			list, ok := raw.([]interface{})
			if !ok {
				return fmt.Errorf("%s returned a %T value at %s.%s, expected an array of objects; the response is malformed and no result was returned", alertMetricsPath, raw, base, field)
			}
			nestedField := "supportedOpts"
			if field == "params" {
				nestedField = "values"
			}
			for elementIndex, element := range list {
				object, ok := element.(map[string]interface{})
				if !ok {
					return fmt.Errorf("%s returned a %T element at %s.%s[%d], expected an object; the response is malformed and no result was returned", alertMetricsPath, element, base, field, elementIndex)
				}
				nestedRaw, ok := object[nestedField]
				if !ok || nestedRaw == nil {
					continue
				}
				nestedList, ok := nestedRaw.([]interface{})
				if !ok {
					return fmt.Errorf("%s returned a %T value at %s.%s[%d].%s, expected an array of objects; the response is malformed and no result was returned", alertMetricsPath, nestedRaw, base, field, elementIndex, nestedField)
				}
				for nestedIndex, nestedElement := range nestedList {
					if _, ok := nestedElement.(map[string]interface{}); !ok {
						return fmt.Errorf("%s returned a %T element at %s.%s[%d].%s[%d], expected an object; the response is malformed and no result was returned", alertMetricsPath, nestedElement, base, field, elementIndex, nestedField, nestedIndex)
					}
				}
			}
		}
		if raw, ok := item["exprTemplate"]; ok && raw != nil {
			if _, isObject := raw.(map[string]interface{}); !isObject {
				list, isArray := raw.([]interface{})
				if !isArray {
					return fmt.Errorf("%s returned a %T value at %s.exprTemplate, expected an object or an array of objects; the response is malformed and no result was returned", alertMetricsPath, raw, base)
				}
				for elementIndex, element := range list {
					if _, ok := element.(map[string]interface{}); !ok {
						return fmt.Errorf("%s returned a %T element at %s.exprTemplate[%d], expected an object; the response is malformed and no result was returned", alertMetricsPath, element, base, elementIndex)
					}
				}
			}
		}
		if raw, ok := item["extInfo"]; ok && raw != nil {
			if _, isMap := raw.(map[string]interface{}); !isMap {
				return fmt.Errorf("%s returned a %T value at %s.extInfo, expected an object; the response is malformed and no result was returned", alertMetricsPath, raw, base)
			}
		}
	}
	return nil
}

func alertMetricsObjectList(raw interface{}) []map[string]interface{} {
	list, ok := raw.([]interface{})
	if !ok {
		return []map[string]interface{}{}
	}
	objects := make([]map[string]interface{}, 0, len(list))
	for _, v := range list {
		if object, ok := v.(map[string]interface{}); ok {
			objects = append(objects, object)
		}
	}
	return objects
}

func alertMetricsStringMap(raw interface{}) types.Map {
	object, _ := raw.(map[string]interface{})
	elements := make(map[string]attr.Value, len(object))
	for key, value := range object {
		elements[key] = types.StringValue(alertMetricsString(value))
	}
	return types.MapValueMust(types.StringType, elements)
}

func alertMetricsOptionalInt64(raw interface{}) (types.Int64, error) {
	if raw == nil {
		return types.Int64Null(), nil
	}
	if value, ok := raw.(string); ok && value == "" {
		return types.Int64Null(), fmt.Errorf("empty string is not a valid int64")
	}
	value, err := convert.FormatInt64(raw)
	if err != nil {
		return types.Int64Null(), err
	}
	return types.Int64Value(value), nil
}

func alertMetricsString(raw interface{}) string {
	if raw == nil {
		return ""
	}
	if value, ok := raw.(string); ok {
		return value
	}
	return fmt.Sprint(raw)
}
