package esa

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const errorPagesRedirectRulesTypeName = "alicloud_esa_error_pages_redirect_rules"

// errorPagesRedirectRulesReadTimeout bounds one ListErrorPagesRedirectRules page. The
// data source has no timeouts block to reuse, so it keeps the 5m budget the resource
// Read path (errorPagesRedirectRuleReadTimeout) and the v1 esa data sources apply.
const errorPagesRedirectRulesReadTimeout = 5 * time.Minute

var (
	_ datasource.DataSource              = &errorPagesRedirectRulesDataSource{}
	_ datasource.DataSourceWithConfigure = &errorPagesRedirectRulesDataSource{}
)

func NewErrorPagesRedirectRulesDataSource() datasource.DataSource {
	return &errorPagesRedirectRulesDataSource{}
}

type errorPagesRedirectRulesDataSource struct {
	fwadapt.DataSourceBase
}

type errorPagesRedirectRulesModel struct {
	Ids         types.List   `tfsdk:"ids"`
	NameRegex   types.String `tfsdk:"name_regex"`
	SiteId      types.String `tfsdk:"site_id"`
	ConfigId    types.String `tfsdk:"config_id"`
	ConfigType  types.String `tfsdk:"config_type"`
	RuleName    types.String `tfsdk:"rule_name"`
	SiteVersion types.Int64  `tfsdk:"site_version"`
	OutputFile  types.String `tfsdk:"output_file"`
	Id          types.String `tfsdk:"id"`
	Names       types.List   `tfsdk:"names"`
	Rules       types.List   `tfsdk:"rules"`
}

// errorPagesRedirectRulesErrorPagesRedirectAttrTypes declares the nested element fields of
// error_pages_redirect as a package-level var in this file (the data_source_site_environments
// idiom), so the docs consistency checker can resolve the element object type from this file
// alone. It mirrors errorPagesRedirectRuleErrorPagesRedirectAttrTypes of the resource: both
// describe the ErrorPagesRedirect array element of the ESA 2024-09-10 contract.
var errorPagesRedirectRulesErrorPagesRedirectAttrTypes = map[string]attr.Type{
	"target_url":  types.StringType,
	"status_code": types.StringType,
}

// errorPagesRedirectRulesAttrTypes declares one Configs element. error_pages_redirect is a
// plain list attribute of an object type, not a nested attribute: the provider serves every
// half behind one protocol 5 server (tf5muxserver), which cannot express nested attributes.
var errorPagesRedirectRulesAttrTypes = map[string]attr.Type{
	"id":                   types.StringType,
	"config_id":            types.StringType,
	"config_type":          types.StringType,
	"site_version":         types.Int64Type,
	"rule_enable":          types.StringType,
	"rule_name":            types.StringType,
	"rule":                 types.StringType,
	"sequence":             types.Int64Type,
	"error_pages_redirect": types.ListType{ElemType: types.ObjectType{AttrTypes: errorPagesRedirectRulesErrorPagesRedirectAttrTypes}},
}

func (d *errorPagesRedirectRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = errorPagesRedirectRulesTypeName
}

func (d *errorPagesRedirectRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the Esa Error Pages Redirect Rules of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Error Pages Redirect Rule IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by Error Pages Redirect Rule name.",
			},
			"site_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the Site.",
			},
			"config_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the configuration.",
			},
			"config_type": schema.StringAttribute{
				Optional:    true,
				Description: "The type of the configuration. Valid values: `global` and `rule`.",
			},
			"rule_name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the rule.",
			},
			"site_version": schema.Int64Attribute{
				Optional:    true,
				Description: "The version number of the site configuration. For sites with configuration version management enabled, you can use this parameter to specify the site version for which the configuration takes effect. The default value is version 0.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, which is derived from the query condition.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Error Pages Redirect Rule names.",
			},
			"rules": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: errorPagesRedirectRulesAttrTypes},
				Description: "The list of rules.",
			},
		},
	}
}

func (d *errorPagesRedirectRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	const action = "ListErrorPagesRedirectRules"

	var config errorPagesRedirectRulesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := d.Meta()
	request := map[string]interface{}{
		"RegionId": client.RegionId,
	}

	setString := func(key string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
			request[key] = value.ValueString()
		}
	}

	setString("SiteId", config.SiteId)
	setString("ConfigId", config.ConfigId)
	setString("ConfigType", config.ConfigType)
	setString("RuleName", config.RuleName)

	// Version 0 is the documented default site version, so a configured 0 is a real
	// filter that must reach the API instead of being dropped as an empty value.
	if !config.SiteVersion.IsNull() && !config.SiteVersion.IsUnknown() {
		request["SiteVersion"] = config.SiteVersion.ValueInt64()
	}

	var objects []map[string]interface{}

	idsMap := make(map[string]string)
	if !config.Ids.IsNull() && !config.Ids.IsUnknown() {
		ids := make([]string, 0, len(config.Ids.Elements()))
		resp.Diagnostics.Append(config.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		for _, v := range ids {
			idsMap[v] = v
		}
	}

	var errorPagesRedirectRuleNameRegex *regexp.Regexp
	if v := config.NameRegex.ValueString(); !config.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", errorPagesRedirectRulesTypeName),
				err.Error(),
			)
			return
		}

		errorPagesRedirectRuleNameRegex = compiled
	}

	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1

	for {
		// The SDK layer keeps auto-retry off (RpcGetNoRetry) so RetryWithPolicy is the
		// single owner of retry decisions; the read policy is shared with the resource.
		response, err := helper.RetryWithPolicy(ctx, errorPagesRedirectRulesReadTimeout, errorPagesRedirectRuleReadPolicy, func() (map[string]interface{}, error) {
			return client.RpcGetNoRetry("ESA", "2024-09-10", action, request, nil)
		})
		logs.AddDebug(action, response, request)

		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", errorPagesRedirectRulesTypeName, action),
				err.Error(),
			)
			return
		}

		rawRuleList, _ := response["Configs"].([]interface{})
		for _, v := range rawRuleList {
			item, ok := v.(map[string]interface{})
			if !ok {
				continue
			}

			id := errorPagesRedirectRulesItemId(config.SiteId.ValueString(), item["ConfigId"])
			if len(idsMap) > 0 {
				if _, ok := idsMap[id]; !ok {
					continue
				}
			}

			if errorPagesRedirectRuleNameRegex != nil && !errorPagesRedirectRuleNameRegex.MatchString(errorPagesRedirectRulesString(item["RuleName"])) {
				continue
			}

			objects = append(objects, item)
		}

		if len(rawRuleList) < helper.PageSizeLarge {
			break
		}

		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	ids := make([]string, 0)
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	items := make([]attr.Value, 0, len(objects))
	for _, object := range objects {
		id := errorPagesRedirectRulesItemId(config.SiteId.ValueString(), object["ConfigId"])
		configId := errorPagesRedirectRulesString(object["ConfigId"])
		configType := convert.Interface2String(object["ConfigType"])
		ruleEnable := convert.Interface2String(object["RuleEnable"])
		rule := convert.Interface2String(object["Rule"])
		ruleName := errorPagesRedirectRulesString(object["RuleName"])
		redirects := errorPagesRedirectRulesRedirects(object["ErrorPagesRedirect"])
		siteVersion := errorPagesRedirectRulesInt64Value(object["SiteVersion"])
		sequence := errorPagesRedirectRulesInt64Value(object["Sequence"])

		mapping := map[string]interface{}{
			"id":                   id,
			"config_id":            configId,
			"config_type":          configType,
			"site_version":         siteVersion.ValueInt64(),
			"rule_enable":          ruleEnable,
			"rule_name":            ruleName,
			"rule":                 rule,
			"sequence":             sequence.ValueInt64(),
			"error_pages_redirect": redirects,
		}

		ids = append(ids, id)
		names = append(names, ruleName)
		s = append(s, mapping)

		redirectValues := make([]attr.Value, 0, len(redirects))
		for _, redirect := range redirects {
			redirectValues = append(redirectValues, types.ObjectValueMust(errorPagesRedirectRulesErrorPagesRedirectAttrTypes, map[string]attr.Value{
				"target_url":  types.StringValue(convert.Interface2String(redirect["target_url"])),
				"status_code": types.StringValue(convert.Interface2String(redirect["status_code"])),
			}))
		}

		redirectList, diags := types.ListValue(types.ObjectType{AttrTypes: errorPagesRedirectRulesErrorPagesRedirectAttrTypes}, redirectValues)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, types.ObjectValueMust(errorPagesRedirectRulesAttrTypes, map[string]attr.Value{
			"id":                   types.StringValue(id),
			"config_id":            types.StringValue(configId),
			"config_type":          types.StringValue(configType),
			"site_version":         siteVersion,
			"rule_enable":          types.StringValue(ruleEnable),
			"rule_name":            types.StringValue(ruleName),
			"rule":                 types.StringValue(rule),
			"sequence":             sequence,
			"error_pages_redirect": redirectList,
		}))
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	rules, diags := types.ListValue(types.ObjectType{AttrTypes: errorPagesRedirectRulesAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.Rules = rules

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, s); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", errorPagesRedirectRulesTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// errorPagesRedirectRulesItemId composes the data source item id in the resource's
// <site_id>:<config_id> shape, so an id read here can be fed straight into
// alicloud_esa_error_pages_redirect_rule and back.
func errorPagesRedirectRulesItemId(siteId string, configId interface{}) string {
	return fmt.Sprintf("%s:%s", siteId, errorPagesRedirectRulesString(configId))
}

// errorPagesRedirectRulesString renders one API scalar exactly. The RPC decode path
// unmarshals JSON numbers into float64, and fmt.Sprint renders a large integral
// float64 in scientific notation ("3.9538644977664e+14"), which would mangle the
// ConfigId both in the item id and in config_id; fwExactString is the same exact
// decimal rendering the resource uses for its composite identity. A nil (absent
// field, e.g. RuleName of a global configuration) renders as "" rather than the
// "<nil>" literal fmt.Sprint would produce.
func errorPagesRedirectRulesString(v interface{}) string {
	if v == nil {
		return ""
	}
	return fwExactString(v)
}

// errorPagesRedirectRulesInt64Value renders one integral API number as types.Int64,
// keeping a missing or non-integral field null instead of silently reporting 0.
func errorPagesRedirectRulesInt64Value(v interface{}) types.Int64 {
	n, ok := errorPagesRedirectRulesInt64(v)
	if !ok {
		return types.Int64Null()
	}
	return types.Int64Value(n)
}

// errorPagesRedirectRulesInt64 parses one integral API number through its exact decimal
// rendering, so a value the decode path already widened to float64 keeps every digit.
func errorPagesRedirectRulesInt64(v interface{}) (int64, bool) {
	if v == nil {
		return 0, false
	}
	n, err := strconv.ParseInt(errorPagesRedirectRulesString(v), 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

// errorPagesRedirectRulesRedirects flattens the ErrorPagesRedirect array into the
// Terraform-facing field names. A single object is accepted as a one-element list for
// the same reason the resource read path accepts it, and an absent array yields an
// empty list so `error_pages_redirect.#` stays reported as 0.
func errorPagesRedirectRulesRedirects(raw interface{}) []map[string]interface{} {
	redirects := make([]map[string]interface{}, 0)

	var arr []interface{}
	switch v := raw.(type) {
	case []interface{}:
		arr = v
	case map[string]interface{}:
		arr = []interface{}{v}
	}

	for _, item := range arr {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		redirects = append(redirects, map[string]interface{}{
			"target_url":  convert.Interface2String(m["TargetURL"]),
			"status_code": convert.Interface2String(m["StatusCode"]),
		})
	}

	return redirects
}
