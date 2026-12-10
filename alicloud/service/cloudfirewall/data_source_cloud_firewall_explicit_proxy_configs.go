package cloudfirewall

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const explicitProxyConfigsTypeName = "alicloud_cloud_firewall_explicit_proxy_configs"

const (
	explicitProxyConfigsAction   = "ListExplicitProxyConfigs"
	explicitProxyConfigsPageSize = 10
	// explicitProxyConfigsMaxPages bounds a pagination loop that never
	// terminates on short pages; the account-level config quota is far below
	// this, so hitting it means the endpoint ignored the page parameters and
	// returning the accumulated rows would silently be partial.
	explicitProxyConfigsMaxPages = 100
)

var (
	_ datasource.DataSource              = &explicitProxyConfigsDataSource{}
	_ datasource.DataSourceWithConfigure = &explicitProxyConfigsDataSource{}
)

func NewExplicitProxyConfigsDataSource() datasource.DataSource {
	return &explicitProxyConfigsDataSource{}
}

type explicitProxyConfigsDataSource struct {
	fwadapt.DataSourceBase
}

type explicitProxyConfigsModel struct {
	Id         types.String                    `tfsdk:"id"`
	NameRegex  types.String                    `tfsdk:"name_regex"`
	Ids        types.List                      `tfsdk:"ids"`
	Names      types.List                      `tfsdk:"names"`
	TotalCount types.Int64                     `tfsdk:"total_count"`
	Configs    []explicitProxyConfigsItemModel `tfsdk:"configs"`
}

type explicitProxyConfigsItemModel struct {
	ConfigId      types.String `tfsdk:"config_id"`
	ConfigName    types.String `tfsdk:"config_name"`
	DefaultAction types.String `tfsdk:"default_action"`
	AppIdEnabled  types.Bool   `tfsdk:"app_id_enabled"`
	Description   types.String `tfsdk:"description"`
}

var explicitProxyConfigsItemObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"config_id":      types.StringType,
	"config_name":    types.StringType,
	"default_action": types.StringType,
	"app_id_enabled": types.BoolType,
	"description":    types.StringType,
}}

// explicitProxyConfigsNameRegexValidator rejects a `name_regex` that cannot
// compile, so the mismatch surfaces at plan time and no request is sent.
type explicitProxyConfigsNameRegexValidator struct{}

func (v explicitProxyConfigsNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v explicitProxyConfigsNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v explicitProxyConfigsNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *explicitProxyConfigsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = explicitProxyConfigsTypeName
}

func (d *explicitProxyConfigsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Cloud Firewall Explicit Proxy Configs of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from name_regex and the matched config IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by config name. The filter is applied on the provider side after all pages are read.",
				Validators: []validator.String{
					explicitProxyConfigsNameRegexValidator{},
				},
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of config IDs used to filter the results. When omitted or empty, no ID filter is applied. The filter is applied on the provider side after all pages are read. The attribute is also an output holding the IDs of the matched configs.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of config names that match the configured filters.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of explicit proxy configs reported by ListExplicitProxyConfigs, before the provider-side `name_regex` and `ids` filters are applied.",
			},
			"configs": schema.ListAttribute{
				Computed:    true,
				ElementType: explicitProxyConfigsItemObjectType,
				Description: "A list of explicit proxy configs that match the configured filters. Each element contains the fields returned by ListExplicitProxyConfigs: `config_id`, `config_name`, `default_action`, `app_id_enabled` and `description`. The header rewrite settings are only returned by GetExplicitProxyConfig and are not part of the list output.",
			},
		},
	}
}

func (d *explicitProxyConfigsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model explicitProxyConfigsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", explicitProxyConfigsTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}
	var idFilter map[string]struct{}
	if !model.Ids.IsNull() {
		var ids []string
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		// An explicitly empty ids list means "no filter", the convention the
		// address book data source family uses; only a non-empty list selects.
		if len(ids) > 0 {
			idFilter = make(map[string]struct{}, len(ids))
			for _, id := range ids {
				idFilter[id] = struct{}{}
			}
		}
	}

	items, totalCount, err := listExplicitProxyConfigs(ctx, d.Meta())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", explicitProxyConfigsTypeName, explicitProxyConfigsAction),
			err.Error(),
		)
		return
	}

	names := make([]string, 0, len(items))
	configIds := make([]string, 0, len(items))
	configs := make([]explicitProxyConfigsItemModel, 0, len(items))
	for _, item := range items {
		configId := explicitProxyConfigString(item, "ConfigId")
		configName := explicitProxyConfigString(item, "ConfigName")
		if configId.IsNull() {
			continue
		}
		if idFilter != nil {
			if _, ok := idFilter[configId.ValueString()]; !ok {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(configName.ValueString()) {
			continue
		}
		names = append(names, configName.ValueString())
		configIds = append(configIds, configId.ValueString())
		configs = append(configs, explicitProxyConfigsItemModel{
			ConfigId:      configId,
			ConfigName:    configName,
			DefaultAction: explicitProxyConfigString(item, "DefaultAction"),
			AppIdEnabled:  explicitProxyConfigBool(item, "AppIdEnabled"),
			Description:   explicitProxyConfigStringAllowEmpty(item, "Description"),
		})
	}

	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	idsList, diags := types.ListValueFrom(ctx, types.StringType, configIds)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		model.NameRegex.ValueString(),
		fmt.Sprint(configIds),
	}))
	model.Names = namesList
	model.Ids = idsList
	model.TotalCount = types.Int64Value(totalCount)
	model.Configs = configs
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// explicitProxyConfigsPageFetcher reads one page of ListExplicitProxyConfigs
// and its server-reported TotalCount. It is a function so the pagination loop
// can be exercised with an isolated page fixture.
type explicitProxyConfigsPageFetcher func(ctx context.Context, pageNumber int) ([]map[string]interface{}, int64, error)

// listExplicitProxyConfigs reads every page of ListExplicitProxyConfigs and
// returns the items together with the server-reported TotalCount. The loop
// stops on a short page or once TotalCount items were read; the max-pages
// guard turns a pagination that never terminates into an error instead of a
// silently partial result.
func listExplicitProxyConfigs(ctx context.Context, client *connectivity.AliyunClient) ([]map[string]interface{}, int64, error) {
	// One read deadline covers every page, so a stalled endpoint cannot extend
	// the read beyond the declared budget.
	readCtx, cancel := context.WithTimeout(ctx, explicitProxyConfigReadTimeout)
	defer cancel()
	return listExplicitProxyConfigsWith(readCtx, func(ctx context.Context, pageNumber int) ([]map[string]interface{}, int64, error) {
		request := map[string]interface{}{
			"CurrentPage": pageNumber,
			"PageSize":    explicitProxyConfigsPageSize,
		}
		response, err := explicitProxyConfigRpcCall(ctx, client, explicitProxyConfigsAction, request, explicitProxyConfigsTypeName, explicitProxyConfigReadTimeout, helper.DefaultReadPolicy())
		if err != nil {
			return nil, 0, err
		}
		items, total, err := explicitProxyConfigsItems(response)
		return items, total, err
	})
}

// listExplicitProxyConfigsWith is the pagination loop behind
// listExplicitProxyConfigs.
func listExplicitProxyConfigsWith(ctx context.Context, fetch explicitProxyConfigsPageFetcher) ([]map[string]interface{}, int64, error) {
	items := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	totalCount := int64(0)
	for pageNumber := 1; pageNumber <= explicitProxyConfigsMaxPages; pageNumber++ {
		pageItems, pageTotal, err := fetch(ctx, pageNumber)
		if err != nil {
			return nil, 0, err
		}
		if pageTotal > totalCount {
			totalCount = pageTotal
		}
		added := 0
		candidates := 0
		for _, item := range pageItems {
			configId := explicitProxyConfigString(item, "ConfigId")
			if configId.IsNull() {
				return nil, 0, fmt.Errorf("%s returned an item without ConfigId, so the result cannot be identified or completed safely", explicitProxyConfigsAction)
			}
			candidates++
			key := configId.ValueString()
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			items = append(items, item)
			added++
		}
		if totalCount > 0 {
			// Repeated pages with valid IDs are an error before unique-item
			// termination can mask them. Missing IDs are rejected explicitly above.
			if added == 0 && candidates > 0 {
				return nil, 0, fmt.Errorf("%s returned a page without new configs although TotalCount is %d and only %d unique configs were read; the server did not advance the pagination", explicitProxyConfigsAction, totalCount, len(items))
			}
			// Keep paging while the server reports items that were not read yet,
			// even when this page was short: a server that caps PageSize below
			// the requested value would otherwise truncate the result silently.
			if int64(len(items)) >= totalCount {
				return items, totalCount, nil
			}
			continue
		}
		if len(pageItems) < explicitProxyConfigsPageSize {
			return items, totalCount, nil
		}
	}
	return nil, 0, fmt.Errorf("%s returned a full page for %d consecutive requests (PageSize=%d), so pagination did not terminate; the result was not returned because it would be incomplete", explicitProxyConfigsAction, explicitProxyConfigsMaxPages, explicitProxyConfigsPageSize)
}

// explicitProxyConfigsItems parses the Configs array and requires a valid,
// non-negative TotalCount. A missing or malformed count is not a valid zero.
func explicitProxyConfigsItems(response map[string]interface{}) ([]map[string]interface{}, int64, error) {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return items, 0, fmt.Errorf("%s returned an empty response", explicitProxyConfigsAction)
	}
	if raw, ok := response["Configs"].([]interface{}); ok {
		for _, v := range raw {
			if item, ok := v.(map[string]interface{}); ok {
				items = append(items, item)
			}
		}
	}
	value, ok := response["TotalCount"]
	if !ok {
		return nil, 0, fmt.Errorf("%s response does not contain TotalCount", explicitProxyConfigsAction)
	}
	totalCount, err := explicitProxyConfigsTotalCount(value)
	if err != nil {
		return nil, 0, err
	}
	return items, totalCount, nil
}

func explicitProxyConfigsTotalCount(value interface{}) (int64, error) {
	var total int64
	switch v := value.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || v < 0 || v >= float64(1<<63) {
			return 0, fmt.Errorf("%s returned invalid TotalCount %v", explicitProxyConfigsAction, v)
		}
		total = int64(v)
	case json.Number:
		n, err := v.Int64()
		if err != nil || n < 0 {
			return 0, fmt.Errorf("%s returned invalid TotalCount %q", explicitProxyConfigsAction, v)
		}
		total = n
	case int:
		if v < 0 {
			return 0, fmt.Errorf("%s returned invalid TotalCount %d", explicitProxyConfigsAction, v)
		}
		total = int64(v)
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("%s returned invalid TotalCount %d", explicitProxyConfigsAction, v)
		}
		total = v
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("%s returned invalid TotalCount %q", explicitProxyConfigsAction, v)
		}
		total = n
	default:
		return 0, fmt.Errorf("%s returned TotalCount with unsupported type %T", explicitProxyConfigsAction, value)
	}
	return total, nil
}
