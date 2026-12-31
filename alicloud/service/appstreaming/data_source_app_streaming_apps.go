package appstreaming

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	appsTypeName = "alicloud_app_streaming_apps"
	apiVersion   = "2021-09-01"
	action       = "ListPublishedApps"
	apiProduct   = "appstream-center"

	defaultProductType = "CloudApp"
	defaultPageSize    = int64(100)
	defaultReadTimeout = 5 * time.Minute
)

var (
	_ datasource.DataSource              = &appsDataSource{}
	_ datasource.DataSourceWithConfigure = &appsDataSource{}
)

// productTypes lists the ProductType values accepted by
// ListPublishedApps. The API matches them case-insensitively.
var productTypes = []string{
	"CloudApp",
	"CloudBrowser",
	"WuyingServer",
	"WuyingWorkstation",
	"WuyingWorkstationTeam",
	"WuyingWorkstationBusiness",
	"AndroidCloud",
	"AIAgent",
}

func NewAppsDataSource() datasource.DataSource {
	return &appsDataSource{}
}

// canonicalProductType maps a case-insensitive input onto the canonical
// spelling of productTypes, so the request filter, the state value and the
// data source ID stay identical for equivalent spellings.
func canonicalProductType(value string) string {
	for _, canonical := range productTypes {
		if strings.EqualFold(canonical, value) {
			return canonical
		}
	}
	return value
}

type appsDataSource struct {
	fwadapt.DataSourceBase
}

type appsModel struct {
	Id                   types.String   `tfsdk:"id"`
	ProductType          types.String   `tfsdk:"product_type"`
	AppId                types.String   `tfsdk:"app_id"`
	AppName              types.String   `tfsdk:"app_name"`
	AppInstanceGroupId   types.String   `tfsdk:"app_instance_group_id"`
	AppInstanceGroupName types.String   `tfsdk:"app_instance_group_name"`
	ExcludeUserId        types.String   `tfsdk:"exclude_user_id"`
	PageSize             types.Int64    `tfsdk:"page_size"`
	Ids                  types.List     `tfsdk:"ids"`
	Apps                 []appItem      `tfsdk:"apps"`
	TotalCount           types.Int64    `tfsdk:"total_count"`
	Timeouts             timeouts.Value `tfsdk:"timeouts"`
}

type appItem struct {
	AppId                types.String `tfsdk:"app_id"`
	AppName              types.String `tfsdk:"app_name"`
	AppIcon              types.String `tfsdk:"app_icon"`
	AppVersion           types.String `tfsdk:"app_version"`
	AppVersionName       types.String `tfsdk:"app_version_name"`
	AppInstanceGroupId   types.String `tfsdk:"app_instance_group_id"`
	AppInstanceGroupName types.String `tfsdk:"app_instance_group_name"`
	AuthorizedUserCount  types.Int64  `tfsdk:"authorized_user_count"`
}

var appObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"app_id":                  types.StringType,
	"app_name":                types.StringType,
	"app_icon":                types.StringType,
	"app_version":             types.StringType,
	"app_version_name":        types.StringType,
	"app_instance_group_id":   types.StringType,
	"app_instance_group_name": types.StringType,
	"authorized_user_count":   types.Int64Type,
}}

func (d *appsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = appsTypeName
}

func (d *appsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the published applications of App Streaming (WUYING Cloud App) under the current Alibaba Cloud account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"product_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The product type whose published delivery groups are queried. Defaults to `CloudApp`. Valid values: `CloudApp`, `CloudBrowser`, `WuyingServer`, `WuyingWorkstation`, `WuyingWorkstationTeam`, `WuyingWorkstationBusiness`, `AndroidCloud`, `AIAgent`. The value is case-insensitive and is normalized to its canonical spelling.",
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(productTypes...),
				},
			},
			"app_id": schema.StringAttribute{
				Optional:    true,
				Description: "The application ID used to filter results. Substring matching is supported. If not set or set to an empty string, results are not filtered by application ID.",
			},
			"app_name": schema.StringAttribute{
				Optional:    true,
				Description: "The application name used to filter results. Substring matching is supported. If not set or set to an empty string, results are not filtered by application name.",
			},
			"app_instance_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the delivery group used to filter results. Substring matching is supported. If not set or set to an empty string, results are not filtered by delivery group ID.",
			},
			"app_instance_group_name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the delivery group used to filter results. Substring matching is supported. If not set or set to an empty string, results are not filtered by delivery group name.",
			},
			"exclude_user_id": schema.StringAttribute{
				Optional:    true,
				Description: "The username for which applications already authorized through the per-application authorization are excluded from the result. Exact username match is used. Access granted through delivery-group-level authorization or user groups is not evaluated by this filter.",
			},
			"page_size": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The number of records requested per page from the server. Defaults to `100`. Valid values: `1` to `100`. The server may return fewer records than requested on a page; pages are requested until the API reports all matching records have been collected.",
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of application IDs derived from the returned applications. An application deployed in several delivery groups appears once. The order follows the stable order of `apps`.",
			},
			"apps": schema.ListAttribute{
				Computed:    true,
				ElementType: appObjectType,
				Description: "A list of published applications. Each element corresponds to one application deployed in one published delivery group. Sorted by `app_instance_group_id` and then `app_id`; repeated delivery group and application records are collapsed.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of published application records returned. Records are counted per delivery group and application combination and equal the number of elements in `apps`.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx),
		},
	}
}

func (d *appsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
		} else {
			resp.Diagnostics.AddError("Invalid configuration", "The data source configuration contains unknown values. Apply the configuration after all input values are known.")
		}
		return
	}

	var model appsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, diags := model.Timeouts.Read(ctx, defaultReadTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	productType := model.ProductType.ValueString()
	if model.ProductType.IsNull() || productType == "" {
		productType = defaultProductType
	}
	productType = canonicalProductType(productType)
	model.ProductType = types.StringValue(productType)

	pageSize := defaultPageSize
	if !model.PageSize.IsNull() {
		pageSize = model.PageSize.ValueInt64()
	}
	model.PageSize = types.Int64Value(pageSize)

	filters := map[string]interface{}{
		"ProductType": productType,
	}
	for param, value := range map[string]types.String{
		"AppId":                model.AppId,
		"AppName":              model.AppName,
		"AppInstanceGroupId":   model.AppInstanceGroupId,
		"AppInstanceGroupName": model.AppInstanceGroupName,
		"ExcludeUserId":        model.ExcludeUserId,
	} {
		if !value.IsNull() && value.ValueString() != "" {
			filters[param] = value.ValueString()
		}
	}

	records, total, err := NewService(d.Meta()).listPublishedApps(opCtx, filters, pageSize, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", appsTypeName, action),
			err.Error(),
		)
		return
	}

	apps := make([]appItem, 0, len(records))
	ids := make([]string, 0, len(records))
	seen := make(map[string]struct{}, len(records))
	for _, record := range records {
		apps = append(apps, appFromAPI(record))
		if appId := stringOrEmpty(record, "AppId"); appId != "" {
			if _, ok := seen[appId]; !ok {
				seen[appId] = struct{}{}
				ids = append(ids, appId)
			}
		}
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		productType,
		model.AppId.ValueString(),
		model.AppName.ValueString(),
		model.AppInstanceGroupId.ValueString(),
		model.AppInstanceGroupName.ValueString(),
		model.ExcludeUserId.ValueString(),
	}))
	model.Ids = idsList
	model.Apps = apps
	model.TotalCount = types.Int64Value(total)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// listPublishedApps reads every page of ListPublishedApps with the passed
// filters. Each page request goes through helper.RetryWithPolicy with a
// context bound transport (single attempt per call), so throttling and
// transient errors are budgeted by the DefaultReadPolicy instead of a second
// SDK retry layer. The endpoint is page based (PageNumber/PageSize with an
// authoritative TotalCount); the server may return fewer records than the
// requested PageSize, so the walk continues while pages make progress and
// stops once the number of distinct delivery group and application records
// reaches TotalCount or a page comes back empty. Repeated records are merged
// as each page is read, so duplicates cannot make the walk stop before every
// distinct record has been collected. Responses whose shape cannot be
// reconciled (missing or invalid total, a non-array Apps field while records
// are outstanding, a record element that is not an object, or an empty page
// that leaves records outstanding) return a locatable error instead of an
// incomplete listing; the shared read timeout bounds the walk. The collected
// records are returned in a stable order.
func (s *Service) listPublishedApps(ctx context.Context, filters map[string]interface{}, pageSize int64, deadline time.Time) (records []map[string]interface{}, total int64, err error) {
	records = make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	for pageNumber := int64(1); ; pageNumber++ {
		if cerr := ctx.Err(); cerr != nil {
			return nil, 0, fmt.Errorf("reading %s: the %s walk stopped before page %d with %d records collected: %w", appsTypeName, action, pageNumber, len(records), cerr)
		}
		request := make(map[string]interface{}, len(filters)+2)
		for key, value := range filters {
			request[key] = value
		}
		request["PageNumber"] = pageNumber
		request["PageSize"] = pageSize

		response, err := helper.RetryWithPolicy(ctx, s.client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RpcPostWithContext(ctx, apiProduct, apiVersion, action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return nil, 0, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, appsTypeName, action, errs.AlibabaCloudSdkGoERROR)
		}

		total, err = parseTotalCount(response)
		if err != nil {
			return nil, 0, fmt.Errorf("reading %s: %s page %d: %w", appsTypeName, action, pageNumber, err)
		}
		pageRecords, err := parsePageRecords(response, total)
		if err != nil {
			return nil, 0, fmt.Errorf("reading %s: %s page %d: %w", appsTypeName, action, pageNumber, err)
		}
		if len(pageRecords) == 0 {
			if int64(len(records)) < total {
				return nil, 0, fmt.Errorf("reading %s: %s page %d returned no records while %d of %d are collected", appsTypeName, action, pageNumber, len(records), total)
			}
			break
		}
		for _, record := range pageRecords {
			if key, ok := publishedAppIdentity(record); ok {
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}
			}
			records = append(records, record)
		}
		if int64(len(records)) >= total {
			break
		}
	}
	sortPublishedApps(records)
	return records, int64(len(records)), nil
}

// publishedAppIdentity returns the delivery group and application identity
// used to collapse repeated records returned by an unstable page walk. Records
// that carry neither field are kept as distinct entries.
func publishedAppIdentity(record map[string]interface{}) (string, bool) {
	groupId := stringOrEmpty(record, "AppInstanceGroupId")
	appId := stringOrEmpty(record, "AppId")
	if groupId == "" && appId == "" {
		return "", false
	}
	return groupId + "\x00" + appId, true
}

// sortPublishedApps orders the collapsed records by delivery group and then
// application, so the data source output stays deterministic across refreshes.
func sortPublishedApps(records []map[string]interface{}) {
	sort.SliceStable(records, func(i, j int) bool {
		gi, gj := stringOrEmpty(records[i], "AppInstanceGroupId"), stringOrEmpty(records[j], "AppInstanceGroupId")
		if gi != gj {
			return gi < gj
		}
		return stringOrEmpty(records[i], "AppId") < stringOrEmpty(records[j], "AppId")
	})
}

// parseTotalCount reads the authoritative TotalCount of the current
// filters. A missing or malformed count is an error: treating it as zero would
// both stop the walk early and end the data source with a valid-looking but
// incomplete result.
func parseTotalCount(response map[string]interface{}) (int64, error) {
	raw, ok := response["TotalCount"]
	if !ok || raw == nil {
		return 0, fmt.Errorf("the response carries no TotalCount")
	}
	value, err := toInt64(raw)
	if err != nil {
		return 0, fmt.Errorf("the TotalCount %v is not a valid count", raw)
	}
	if value < 0 {
		return 0, fmt.Errorf("the TotalCount %d is negative", value)
	}
	return value, nil
}

// parsePageRecords reads the Apps array of one response page. A missing
// or null Apps field is tolerated only when the response reports no matching
// records; every element must be an object.
func parsePageRecords(response map[string]interface{}, total int64) ([]map[string]interface{}, error) {
	raw, ok := response["Apps"]
	if !ok || raw == nil {
		if total == 0 {
			return nil, nil
		}
		return nil, fmt.Errorf("the response carries no Apps array while TotalCount is %d", total)
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("the Apps field is %T, not an array", raw)
	}
	records := make([]map[string]interface{}, 0, len(items))
	for index, item := range items {
		record, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("the Apps item %d is %T, not an object", index, item)
		}
		records = append(records, record)
	}
	return records, nil
}

func appFromAPI(item map[string]interface{}) appItem {
	return appItem{
		AppId:                stringValue(item, "AppId"),
		AppName:              stringValue(item, "AppName"),
		AppIcon:              stringValue(item, "AppIcon"),
		AppVersion:           stringValue(item, "AppVersion"),
		AppVersionName:       stringValue(item, "AppVersionName"),
		AppInstanceGroupId:   stringValue(item, "AppInstanceGroupId"),
		AppInstanceGroupName: stringValue(item, "AppInstanceGroupName"),
		AuthorizedUserCount:  optionalInt64(item, "AuthorizedUserCount"),
	}
}

// stringOrEmpty reads a scalar as a string, returning "" for absent
// values.
func stringOrEmpty(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

// stringValue maps a scalar onto a string value, or null when the
// field is absent. An empty string returned by the API is preserved.
func stringValue(item map[string]interface{}, key string) types.String {
	if v, ok := item[key].(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func optionalInt64(item map[string]interface{}, key string) types.Int64 {
	raw, ok := item[key]
	if !ok || raw == nil {
		return types.Int64Null()
	}
	value, err := toInt64(raw)
	if err != nil {
		return types.Int64Null()
	}
	return types.Int64Value(value)
}

// toInt64 maps every numeric encoding the RPC transport can produce
// (float64, json.Number, int, int64, numeric string) onto int64.
func toInt64(value interface{}) (int64, error) {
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
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n, nil
		}
	}
	return 0, fmt.Errorf("value %v (type %T) is not an integer", value, value)
}
