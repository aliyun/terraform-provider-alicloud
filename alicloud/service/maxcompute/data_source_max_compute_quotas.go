package maxcompute

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	quotasTypeName = "alicloud_max_compute_quotas"
	quotasPath     = "/api/v1/quotas"
)

var (
	_ datasource.DataSource              = &quotasDataSource{}
	_ datasource.DataSourceWithConfigure = &quotasDataSource{}
)

func NewQuotasDataSource() datasource.DataSource {
	return &quotasDataSource{}
}

type quotasDataSource struct {
	fwadapt.DataSourceBase
}

type quotasModel struct {
	Id          types.String `tfsdk:"id"`
	Ids         types.List   `tfsdk:"ids"`
	NameRegex   types.String `tfsdk:"name_regex"`
	PaymentType types.String `tfsdk:"payment_type"`
	Names       types.List   `tfsdk:"names"`
	Quotas      []quotaModel `tfsdk:"quotas"`
}

type quotaModel struct {
	NickName         types.String        `tfsdk:"nick_name"`
	Name             types.String        `tfsdk:"name"`
	Id               types.String        `tfsdk:"id"`
	Type             types.String        `tfsdk:"type"`
	Status           types.String        `tfsdk:"status"`
	RegionId         types.String        `tfsdk:"region_id"`
	TenantId         types.String        `tfsdk:"tenant_id"`
	Cluster          types.String        `tfsdk:"cluster"`
	Version          types.String        `tfsdk:"version"`
	PaymentType      types.String        `tfsdk:"payment_type"`
	CreateTime       types.Int64         `tfsdk:"create_time"`
	SubQuotaInfoList []subQuotaInfoModel `tfsdk:"sub_quota_info_list"`
}

type subQuotaInfoModel struct {
	NickName  types.String           `tfsdk:"nick_name"`
	Type      types.String           `tfsdk:"type"`
	Status    types.String           `tfsdk:"status"`
	Parameter subQuotaParameterModel `tfsdk:"parameter"`
}

type subQuotaParameterModel struct {
	EnablePriority   types.Bool   `tfsdk:"enable_priority"`
	ForceReservedMin types.Bool   `tfsdk:"force_reserved_min"`
	MaxCu            types.Int64  `tfsdk:"max_cu"`
	MinCu            types.Int64  `tfsdk:"min_cu"`
	SchedulerType    types.String `tfsdk:"scheduler_type"`
	SingleJobCuLimit types.Int64  `tfsdk:"single_job_cu_limit"`
}

var subQuotaParameterObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"enable_priority":     types.BoolType,
	"force_reserved_min":  types.BoolType,
	"max_cu":              types.Int64Type,
	"min_cu":              types.Int64Type,
	"scheduler_type":      types.StringType,
	"single_job_cu_limit": types.Int64Type,
}}

var subQuotaInfoObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"nick_name": types.StringType,
	"type":      types.StringType,
	"status":    types.StringType,
	"parameter": subQuotaParameterObjectType,
}}

var quotaObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"nick_name":           types.StringType,
	"name":                types.StringType,
	"id":                  types.StringType,
	"type":                types.StringType,
	"status":              types.StringType,
	"region_id":           types.StringType,
	"tenant_id":           types.StringType,
	"cluster":             types.StringType,
	"version":             types.StringType,
	"payment_type":        types.StringType,
	"create_time":         types.Int64Type,
	"sub_quota_info_list": types.ListType{ElemType: subQuotaInfoObjectType},
}}

// quotasNameRegexValidator rejects a `name_regex` that cannot compile, so the mismatch surfaces at plan time.
type quotasNameRegexValidator struct{}

func (v quotasNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v quotasNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v quotasNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *quotasDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = quotasTypeName
}

func (d *quotasDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a collection of MaxCompute compute quotas in the current region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. It is a fingerprint of the configured filters and the sorted set of matched quota nick names, so it changes whenever quotas enter or leave the matched set.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of quota nick names to filter results. The nick name of a quota is the ID of the `alicloud_max_compute_quota` resource. An explicitly empty list applies no nick name restriction, keeps `ids` empty in state, and returns every quota that matches the other filters. When omitted, every matching quota is returned and this attribute lists the matched nick names.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by quota nick name. The filter is applied on the provider side after all pages are read.",
				Validators: []validator.String{
					quotasNameRegexValidator{},
				},
			},
			"payment_type": schema.StringAttribute{
				Optional:    true,
				Description: "The billing method of the quotas. Valid values: `Subscription` and `PayAsYouGo`. When omitted, quotas of both billing methods are returned.",
				Validators: []validator.String{
					stringvalidator.OneOf("Subscription", "PayAsYouGo"),
				},
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of quota nick names that match the configured filters.",
			},
			"quotas": schema.ListAttribute{
				Computed:    true,
				ElementType: quotaObjectType,
				Description: "A list of quotas that match the configured filters, sorted by nick name.",
			},
		},
	}
}

func (d *quotasDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model quotasModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", quotasTypeName),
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

	items, err := d.quotasList(ctx, model.PaymentType)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", quotasTypeName, quotasPath),
			err.Error(),
		)
		return
	}

	matched := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		nickName := quotasString(item, "nickName")
		if len(idSet) > 0 {
			if _, ok := idSet[nickName]; !ok {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(nickName) {
			continue
		}
		matched = append(matched, item)
	}
	sort.Slice(matched, func(i, j int) bool {
		return quotasString(matched[i], "nickName") < quotasString(matched[j], "nickName")
	})

	matchedIds := make([]string, 0, len(matched))
	names := make([]string, 0, len(matched))
	quotas := make([]quotaModel, 0, len(matched))
	for _, item := range matched {
		nickName := quotasString(item, "nickName")
		matchedIds = append(matchedIds, nickName)
		names = append(names, nickName)
		quota, err := quotaFromAPI(item)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: parsing quota %s", quotasTypeName, nickName), err.Error())
			return
		}
		quotas = append(quotas, quota)
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(quotasDataSourceId(model.PaymentType.ValueString(), model.NameRegex.ValueString(), matchedIds))
	if model.Ids.IsNull() || model.Ids.IsUnknown() {
		model.Ids = idsList
	}
	model.Names = namesList
	model.Quotas = quotas
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// quotasList queries every applicable billing method and merges the results.
// The API defaults billingType to subscription when it is omitted, which hides
// pay-as-you-go quotas, so both values are queried when payment_type is unset.
func (d *quotasDataSource) quotasList(ctx context.Context, paymentType types.String) ([]map[string]interface{}, error) {
	billingTypes := []string{"subscription", "payasyougo"}
	if !paymentType.IsNull() && !paymentType.IsUnknown() {
		billingTypes = []string{quotasBillingTypeQuery(paymentType.ValueString())}
	}
	client := d.Meta()
	items := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	for _, billingType := range billingTypes {
		list, err := quotasCollectPages(ctx, client, billingType)
		if err != nil {
			return nil, err
		}
		for _, item := range list {
			nickName := quotasString(item, "nickName")
			if nickName != "" {
				if _, ok := seen[nickName]; ok {
					continue
				}
				seen[nickName] = struct{}{}
			}
			items = append(items, item)
		}
	}
	return items, nil
}

// quotasCollectPages walks the ListQuotas marker cursor for one billing type.
func quotasCollectPages(ctx context.Context, client *connectivity.AliyunClient, billingType string) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	marker := ""
	for {
		requestQuery := map[string]*string{
			"billingType": helper.StringPointer(billingType),
			"maxItem":     helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
		}
		if marker != "" {
			requestQuery["marker"] = helper.StringPointer(marker)
		}
		response, err := helper.RetryWithPolicy(ctx, 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RoaGetNoRetry("MaxCompute", "2022-01-04", quotasPath, requestQuery, nil, nil)
		})
		logs.AddDebug(quotasPath, response, requestQuery)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, quotasTypeName, quotasPath, errs.AlibabaCloudSdkGoERROR)
		}
		list, nextMarker := quotasPage(response)
		for _, raw := range list {
			if item, ok := raw.(map[string]interface{}); ok {
				items = append(items, item)
			}
		}
		if nextMarker == "" || nextMarker == marker {
			return items, nil
		}
		marker = nextMarker
	}
}

// quotasPage reads one page of the ListQuotas response from either the
// Pop-compatible data object or the top-level fields, and returns the next
// marker. An empty marker means the listing is exhausted.
func quotasPage(response map[string]interface{}) ([]interface{}, string) {
	var list []interface{}
	var marker string
	if data, ok := response["data"].(map[string]interface{}); ok {
		if raw, ok := data["quotaInfoList"].([]interface{}); ok {
			list = raw
		}
		if m, ok := data["marker"].(string); ok {
			marker = m
		}
	}
	if list == nil {
		list, _ = response["quotaInfoList"].([]interface{})
	}
	if marker == "" {
		if m, ok := response["marker"].(string); ok {
			marker = m
		}
	}
	return list, marker
}

// quotaFromAPI maps one ListQuotas item; present but invalid numeric fields
// are rejected so a malformed response cannot silently produce zero values.
func quotaFromAPI(item map[string]interface{}) (quotaModel, error) {
	createTime, err := quotasOptionalInt64(item, "createTime")
	if err != nil {
		return quotaModel{}, err
	}
	subQuotas := make([]subQuotaInfoModel, 0)
	if raw, ok := item["subQuotaInfoList"].([]interface{}); ok {
		for i, v := range raw {
			sub, ok := v.(map[string]interface{})
			if !ok {
				continue
			}
			parsed, err := subQuotaFromAPI(sub)
			if err != nil {
				return quotaModel{}, fmt.Errorf("parsing sub quota at index %d (nick name %q): %w", i, quotasString(sub, "nickName"), err)
			}
			subQuotas = append(subQuotas, parsed)
		}
	}
	paymentType := types.StringValue("")
	if policy, ok := item["billingPolicy"].(map[string]interface{}); ok {
		if method, ok := policy["billingMethod"].(string); ok && method != "" {
			if converted, ok := convertMaxComputeQuotabillingPolicybillingMethodResponse(method).(string); ok {
				paymentType = types.StringValue(converted)
			}
		}
	}
	return quotaModel{
		NickName:         types.StringValue(quotasString(item, "nickName")),
		Name:             types.StringValue(quotasString(item, "name")),
		Id:               types.StringValue(quotasString(item, "id")),
		Type:             types.StringValue(quotasString(item, "type")),
		Status:           types.StringValue(quotasString(item, "status")),
		RegionId:         types.StringValue(quotasString(item, "regionId")),
		TenantId:         types.StringValue(quotasString(item, "tenantId")),
		Cluster:          types.StringValue(quotasString(item, "cluster")),
		Version:          types.StringValue(quotasString(item, "version")),
		PaymentType:      paymentType,
		CreateTime:       createTime,
		SubQuotaInfoList: subQuotas,
	}, nil
}

// subQuotaFromAPI maps one sub quota. Keys the API omits are reported as
// null values instead of zero values, and parameter numbers that are present
// but malformed fail the read with the field name, matching the quota-level
// createTime policy.
func subQuotaFromAPI(item map[string]interface{}) (subQuotaInfoModel, error) {
	parameter := subQuotaParameterModel{}
	if parameterRaw, ok := item["parameter"].(map[string]interface{}); ok {
		parameter.EnablePriority = quotasOptionalBool(parameterRaw, "enablePriority")
		parameter.ForceReservedMin = quotasOptionalBool(parameterRaw, "forceReservedMin")
		parameter.SchedulerType = quotasOptionalString(parameterRaw, "schedulerType")
		maxCu, err := quotasOptionalInt64(parameterRaw, "maxCU")
		if err != nil {
			return subQuotaInfoModel{}, err
		}
		parameter.MaxCu = maxCu
		minCu, err := quotasOptionalInt64(parameterRaw, "minCU")
		if err != nil {
			return subQuotaInfoModel{}, err
		}
		parameter.MinCu = minCu
		singleJobCuLimit, err := quotasOptionalInt64(parameterRaw, "singleJobCULimit")
		if err != nil {
			return subQuotaInfoModel{}, err
		}
		parameter.SingleJobCuLimit = singleJobCuLimit
	}
	return subQuotaInfoModel{
		NickName:  quotasOptionalString(item, "nickName"),
		Type:      quotasOptionalString(item, "type"),
		Status:    quotasOptionalString(item, "status"),
		Parameter: parameter,
	}, nil
}

// quotasBillingTypeQuery maps the schema payment type to the ListQuotas
// billingType query value.
func quotasBillingTypeQuery(paymentType string) string {
	switch paymentType {
	case "PayAsYouGo":
		return "payasyougo"
	case "Subscription":
		return "subscription"
	default:
		return strings.ToLower(paymentType)
	}
}

// quotasDataSourceId hashes the filters together with the sorted set of
// matched quota nick names, so the ID tracks the whole result set, not the
// filters alone.
func quotasDataSourceId(paymentType, nameRegex string, ids []string) string {
	sortedIds := append([]string(nil), ids...)
	sort.Strings(sortedIds)
	return helper.DataResourceIdHash([]string{paymentType, nameRegex, strings.Join(sortedIds, ",")})
}

func quotasString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

func quotasOptionalString(item map[string]interface{}, key string) types.String {
	if v, ok := item[key].(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func quotasOptionalBool(item map[string]interface{}, key string) types.Bool {
	if v, ok := item[key].(bool); ok {
		return types.BoolValue(v)
	}
	return types.BoolNull()
}

func quotasInt64Value(value interface{}) (int64, error) {
	switch v := value.(type) {
	case float64:
		if math.Trunc(v) == v && v >= math.MinInt64 && v < math.MaxInt64 {
			return int64(v), nil
		}
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n, nil
		}
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	}
	return 0, fmt.Errorf("value %v (type %T) is not an integer", value, value)
}

func quotasInt64(item map[string]interface{}, key string) (types.Int64, error) {
	raw, ok := item[key]
	if !ok || raw == nil {
		return types.Int64Null(), fmt.Errorf("MaxCompute response is missing expected integer field %q", key)
	}
	value, err := quotasInt64Value(raw)
	if err != nil {
		return types.Int64Null(), fmt.Errorf("MaxCompute response field %q is invalid: %w", key, err)
	}
	return types.Int64Value(value), nil
}

func quotasOptionalInt64(item map[string]interface{}, key string) (types.Int64, error) {
	raw, ok := item[key]
	if !ok || raw == nil {
		return types.Int64Null(), nil
	}
	return quotasInt64(item, key)
}
