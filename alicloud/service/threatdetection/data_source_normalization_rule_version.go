package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	normalizationRuleVersionTypeName = "alicloud_threat_detection_normalization_rule_version"
	normalizationRuleVersionAction   = "ListNormalizationRuleVersions"
	// normalizationRuleVersionMaxPages bounds the NextToken walk. The endpoint
	// currently ignores MaxResults and returns the whole collection, so a token
	// that keeps coming back means the endpoint changed behaviour; returning the
	// accumulated rows would silently be a partial result.
	normalizationRuleVersionMaxPages = 1000
)

var (
	_ datasource.DataSource              = &normalizationRuleVersionDataSource{}
	_ datasource.DataSourceWithConfigure = &normalizationRuleVersionDataSource{}
)

func NewNormalizationRuleVersionDataSource() datasource.DataSource {
	return &normalizationRuleVersionDataSource{}
}

type normalizationRuleVersionDataSource struct {
	fwadapt.DataSourceBase
}

type normalizationRuleVersionModel struct {
	Id                  types.String                     `tfsdk:"id"`
	Ids                 types.List                       `tfsdk:"ids"`
	NormalizationRuleId types.String                     `tfsdk:"normalization_rule_id"`
	Lang                types.String                     `tfsdk:"lang"`
	Versions            []normalizationRuleVersionObject `tfsdk:"versions"`
}

type normalizationRuleVersionObject struct {
	CreateTime                  types.Int64  `tfsdk:"create_time"`
	UpdateTime                  types.Int64  `tfsdk:"update_time"`
	NormalizationRuleId         types.String `tfsdk:"normalization_rule_id"`
	NormalizationRuleVersion    types.Int32  `tfsdk:"normalization_rule_version"`
	NormalizationRuleExpression types.String `tfsdk:"normalization_rule_expression"`
}

var normalizationRuleVersionObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"create_time":                   types.Int64Type,
	"update_time":                   types.Int64Type,
	"normalization_rule_id":         types.StringType,
	"normalization_rule_version":    types.Int32Type,
	"normalization_rule_expression": types.StringType,
}}

func (d *normalizationRuleVersionDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = normalizationRuleVersionTypeName
}

func (d *normalizationRuleVersionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the available versions of Threat Detection normalization rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the returned versions so that it stays stable while the result set is unchanged.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of version IDs to filter results. Each ID is formatted as `<normalization_rule_id>:<version>`. An explicitly empty list applies no ID restriction and keeps `ids` empty in state. A configured list is kept as-is in state, including unmatched entries; when omitted, this attribute lists the matched version IDs. When `ids` is configured without `normalization_rule_id`, the provider reads the versions of every rule and applies the `ids` filter locally.",
			},
			"normalization_rule_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the normalization rule whose versions are queried. The value is sent to the server as the `NormalizationRuleId` filter. When omitted, every normalization rule's versions are returned.",
			},
			"lang": schema.StringAttribute{
				Optional:    true,
				Description: "The language of the returned message. Valid values: `zh` and `en`. When omitted, `zh` is used for the request. The value is sent to the server as the `Lang` parameter, which the API requires.",
			},
			"versions": schema.ListAttribute{
				Computed:    true,
				ElementType: normalizationRuleVersionObjectType,
				Description: "A list of normalization rule versions that match the configured filters, sorted by normalization rule ID and then version.",
			},
		},
	}
}

func (d *normalizationRuleVersionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model normalizationRuleVersionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	idFilter := make(map[string]struct{})
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		for i, e := range model.Ids.Elements() {
			s, ok := e.(types.String)
			if !ok || s.IsNull() || s.IsUnknown() {
				resp.Diagnostics.AddAttributeError(path.Root("ids"), fmt.Sprintf("Reading %s: validating ids", normalizationRuleVersionTypeName), fmt.Sprintf("ids[%d] must be a known, non-null string", i))
				return
			}
			idFilter[s.ValueString()] = struct{}{}
		}
	}

	items, err := d.listAllNormalizationRuleVersion(ctx, NewService(d.Meta()), &model)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", normalizationRuleVersionTypeName, normalizationRuleVersionAction),
			err.Error(),
		)
		return
	}

	matched := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		ruleId := normalizationRuleVersionItemString(item, "NormalizationRuleId")
		if ruleId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.NormalizationRuleVersions", normalizationRuleVersionTypeName),
				"every normalization rule version must contain a non-empty string NormalizationRuleId field",
			)
			return
		}
		version, versionErr := normalizationRuleVersionInt32(item, "NormalizationRuleVersion")
		if versionErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.NormalizationRuleVersions", normalizationRuleVersionTypeName),
				versionErr.Error(),
			)
			return
		}
		// NormalizationRuleId is a request-side filter, so a response that ignores
		// it would let versions of another rule through. Compare it locally too.
		if v := normalizationRuleVersionValue(model.NormalizationRuleId); v != "" && ruleId != v {
			continue
		}
		if len(idFilter) > 0 {
			if _, ok := idFilter[normalizationRuleVersionId(ruleId, version)]; !ok {
				continue
			}
		}
		matched = append(matched, item)
	}
	sort.SliceStable(matched, func(i, j int) bool {
		leftId := normalizationRuleVersionItemString(matched[i], "NormalizationRuleId")
		rightId := normalizationRuleVersionItemString(matched[j], "NormalizationRuleId")
		if leftId != rightId {
			return leftId < rightId
		}
		left, _ := normalizationRuleVersionInt32(matched[i], "NormalizationRuleVersion")
		right, _ := normalizationRuleVersionInt32(matched[j], "NormalizationRuleVersion")
		return left < right
	})

	ids := make([]string, 0, len(matched))
	versions := make([]normalizationRuleVersionObject, 0, len(matched))
	for _, item := range matched {
		ruleId := normalizationRuleVersionItemString(item, "NormalizationRuleId")
		version, _ := normalizationRuleVersionInt32(item, "NormalizationRuleVersion")
		createTime, err := normalizationRuleVersionInt64(item, "CreateTime")
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.NormalizationRuleVersions", normalizationRuleVersionTypeName),
				err.Error(),
			)
			return
		}
		updateTime, err := normalizationRuleVersionInt64(item, "UpdateTime")
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.NormalizationRuleVersions", normalizationRuleVersionTypeName),
				err.Error(),
			)
			return
		}
		ids = append(ids, normalizationRuleVersionId(ruleId, version))
		versions = append(versions, normalizationRuleVersionObject{
			CreateTime:                  normalizationRuleVersionOptionalInt64(createTime),
			UpdateTime:                  normalizationRuleVersionOptionalInt64(updateTime),
			NormalizationRuleId:         types.StringValue(ruleId),
			NormalizationRuleVersion:    types.Int32Value(version),
			NormalizationRuleExpression: types.StringValue(normalizationRuleVersionItemString(item, "NormalizationRuleExpression")),
		})
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	if model.Ids.IsNull() || model.Ids.IsUnknown() {
		model.Ids = idsList
	}
	model.Versions = versions
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// listAllNormalizationRuleVersion reads every page of
// ListNormalizationRuleVersions, sending the configured server-side filters on
// every request and following NextToken until the endpoint reports no further
// page. All pages share one absolute read deadline through the detection rule
// read context.
func (d *normalizationRuleVersionDataSource) listAllNormalizationRuleVersion(ctx context.Context, service *Service, model *normalizationRuleVersionModel) ([]map[string]interface{}, error) {
	opCtx, cancel := detectionRuleReadContext(ctx)
	defer cancel()
	dataRegionId := service.DetectionRuleRegion()
	request := normalizationRuleVersionRequest(model, dataRegionId)
	fetch := func(pageRequest map[string]interface{}) ([]map[string]interface{}, string, error) {
		return normalizationRuleVersionFetchPage(opCtx, service, dataRegionId, pageRequest)
	}
	return normalizationRuleVersionCollectPages(request, normalizationRuleVersionMaxPages, fetch)
}

func normalizationRuleVersionCollectPages(request map[string]interface{}, maxPages int, fetch func(map[string]interface{}) ([]map[string]interface{}, string, error)) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	nextToken := ""
	seenTokens := make(map[string]struct{})
	for page := 1; page <= maxPages; page++ {
		pageRequest := make(map[string]interface{}, len(request)+1)
		for k, v := range request {
			pageRequest[k] = v
		}
		if nextToken != "" {
			pageRequest["NextToken"] = nextToken
		}
		pageItems, next, err := fetch(pageRequest)
		if err != nil {
			return nil, err
		}
		items = append(items, pageItems...)
		if next == "" {
			return items, nil
		}
		if _, seen := seenTokens[next]; seen {
			return nil, fmt.Errorf("%s returned a repeated NextToken, so pagination did not advance; the result was not returned because it would be incomplete", normalizationRuleVersionAction)
		}
		seenTokens[next] = struct{}{}
		nextToken = next
	}
	return nil, fmt.Errorf("%s returned a NextToken for %d consecutive pages, so pagination did not terminate; the result was not returned because it would be incomplete", normalizationRuleVersionAction, maxPages)
}

// normalizationRuleVersionFetchPage performs one paginated
// ListNormalizationRuleVersions call through the shared cloud-siem transport
// and validates the collection container.
func normalizationRuleVersionFetchPage(ctx context.Context, service *Service, region string, pageRequest map[string]interface{}) ([]map[string]interface{}, string, error) {
	response, err := service.detectionRuleCall(ctx, region, normalizationRuleVersionAction, pageRequest, helper.DefaultReadPolicy(), detectionRuleReadBudget)
	logs.AddDebug(normalizationRuleVersionAction, response, pageRequest)
	if err != nil {
		return nil, "", errs.WrapErrorf(err, errs.DataDefaultErrorMsg, normalizationRuleVersionTypeName, normalizationRuleVersionAction, errs.AlibabaCloudSdkGoERROR)
	}
	items, err := normalizationRuleVersionItems(response)
	if err != nil {
		return nil, "", err
	}
	next, err := normalizationRuleVersionNextToken(response)
	if err != nil {
		return nil, "", err
	}
	return items, next, nil
}

// normalizationRuleVersionRequest builds the request shared by every page.
// Only documented server-side filters are sent; ids are applied by the caller,
// so a server that ignores a parameter cannot widen the result.
func normalizationRuleVersionRequest(model *normalizationRuleVersionModel, regionId string) map[string]interface{} {
	request := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
	}
	if regionId != "" {
		request["RegionId"] = regionId
	}
	// The API rejects an empty Lang even though the OpenAPI definition does not
	// mark it required, so always send a value.
	lang := normalizationRuleVersionValue(model.Lang)
	if lang == "" {
		lang = "zh"
	}
	request["Lang"] = lang
	if v := normalizationRuleVersionValue(model.NormalizationRuleId); v != "" {
		request["NormalizationRuleId"] = v
	}
	return request
}

// normalizationRuleVersionNextToken reads the pagination token and rejects a
// non-string value instead of treating it as the final page.
func normalizationRuleVersionNextToken(response map[string]interface{}) (string, error) {
	if response == nil {
		return "", nil
	}
	raw, ok := response["NextToken"]
	if !ok || raw == nil {
		return "", nil
	}
	token, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("unexpected %s NextToken type %T", normalizationRuleVersionAction, raw)
	}
	return token, nil
}

// normalizationRuleVersionItems validates the collection container. An empty
// NormalizationRuleVersions array is a valid empty page; a missing, null or
// malformed container is a contract drift and an error, so a wrong shape cannot
// be read as "no versions".
func normalizationRuleVersionItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%s response is empty and has no $.NormalizationRuleVersions container", normalizationRuleVersionAction), errs.FailedGetAttributeMsg, normalizationRuleVersionAction, "$.NormalizationRuleVersions", response)
	}
	raw, ok := response["NormalizationRuleVersions"]
	if !ok || raw == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%s response is missing the $.NormalizationRuleVersions container", normalizationRuleVersionAction), errs.FailedGetAttributeMsg, normalizationRuleVersionAction, "$.NormalizationRuleVersions", response)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, errs.WrapErrorf(fmt.Errorf("unexpected %s response type %T for $.NormalizationRuleVersions", normalizationRuleVersionAction, raw), errs.FailedGetAttributeMsg, normalizationRuleVersionAction, "$.NormalizationRuleVersions", response)
	}
	for _, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok {
			return nil, errs.WrapErrorf(fmt.Errorf("unexpected %s element type %T in $.NormalizationRuleVersions", normalizationRuleVersionAction, v), errs.FailedGetAttributeMsg, normalizationRuleVersionAction, "$.NormalizationRuleVersions", response)
		}
		items = append(items, item)
	}
	return items, nil
}

func normalizationRuleVersionId(ruleId string, version int32) string {
	return fmt.Sprintf("%s:%d", ruleId, version)
}

func normalizationRuleVersionItemString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

func normalizationRuleVersionValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func normalizationRuleVersionInt32(item map[string]interface{}, key string) (int32, error) {
	raw, ok := item[key]
	if !ok || raw == nil {
		return 0, fmt.Errorf("%s response item is missing the %s field", normalizationRuleVersionAction, key)
	}
	switch v := raw.(type) {
	case float64:
		return normalizationRuleVersionInt32FromFloat(v, key)
	case float32:
		return normalizationRuleVersionInt32FromFloat(float64(v), key)
	case int64:
		if v < math.MinInt32 || v > math.MaxInt32 {
			return 0, fmt.Errorf("converting %s %s to int32 got an out-of-range value %d", normalizationRuleVersionAction, key, v)
		}
		return int32(v), nil
	case int32:
		return v, nil
	case int:
		if int64(v) < math.MinInt32 || int64(v) > math.MaxInt32 {
			return 0, fmt.Errorf("converting %s %s to int32 got an out-of-range value %d", normalizationRuleVersionAction, key, v)
		}
		return int32(v), nil
	case json.Number:
		value, err := v.Int64()
		if err != nil {
			return 0, fmt.Errorf("converting %s %s to int32 got an error: %w", normalizationRuleVersionAction, key, err)
		}
		if value < math.MinInt32 || value > math.MaxInt32 {
			return 0, fmt.Errorf("converting %s %s to int32 got an out-of-range value %d", normalizationRuleVersionAction, key, value)
		}
		return int32(value), nil
	case string:
		if v == "" {
			return 0, fmt.Errorf("%s response item has an empty %s field", normalizationRuleVersionAction, key)
		}
		value, err := strconv.ParseInt(v, 10, 32)
		if err != nil {
			return 0, fmt.Errorf("converting %s %s to int32 got an error: %w", normalizationRuleVersionAction, key, err)
		}
		return int32(value), nil
	default:
		value, err := convert.FormatInt(raw)
		if err != nil {
			return 0, fmt.Errorf("converting %s %s to int32 got an error: %w", normalizationRuleVersionAction, key, err)
		}
		if value < math.MinInt32 || value > math.MaxInt32 {
			return 0, fmt.Errorf("converting %s %s to int32 got an out-of-range value %d", normalizationRuleVersionAction, key, value)
		}
		return int32(value), nil
	}
}

func normalizationRuleVersionInt32FromFloat(v float64, key string) (int32, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || math.Trunc(v) != v || v < math.MinInt32 || v > math.MaxInt32 {
		return 0, fmt.Errorf("converting %s %s to int32 got an invalid value %v", normalizationRuleVersionAction, key, v)
	}
	return int32(v), nil
}

func normalizationRuleVersionInt64(item map[string]interface{}, key string) (int64, error) {
	raw, ok := item[key]
	if !ok || raw == nil {
		return 0, nil
	}
	switch v := raw.(type) {
	case float64:
		return normalizationRuleVersionInt64FromFloat(v, key)
	case float32:
		return normalizationRuleVersionInt64FromFloat(float64(v), key)
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case int:
		return int64(v), nil
	case json.Number:
		value, err := v.Int64()
		if err != nil {
			return 0, fmt.Errorf("converting %s %s to int64 got an error: %w", normalizationRuleVersionAction, key, err)
		}
		return value, nil
	case string:
		if v == "" {
			return 0, nil
		}
		value, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("converting %s %s to int64 got an error: %w", normalizationRuleVersionAction, key, err)
		}
		return value, nil
	default:
		value, err := convert.FormatInt(raw)
		if err != nil {
			return 0, fmt.Errorf("converting %s %s to int64 got an error: %w", normalizationRuleVersionAction, key, err)
		}
		return int64(value), nil
	}
}

func normalizationRuleVersionInt64FromFloat(v float64, key string) (int64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || math.Trunc(v) != v || v < -9223372036854775808.0 || v >= 9223372036854775808.0 {
		return 0, fmt.Errorf("converting %s %s to int64 got an invalid value %v", normalizationRuleVersionAction, key, v)
	}
	return int64(v), nil
}

func normalizationRuleVersionOptionalInt64(value int64) types.Int64 {
	if value == 0 {
		return types.Int64Null()
	}
	return types.Int64Value(value)
}
