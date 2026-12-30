package esa

import (
	"context"
	"encoding/json"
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

var errorPagesRedirectRulesErrorPagesRedirectAttrTypes = map[string]attr.Type{
	"status_code": types.StringType,
	"target_url":  types.StringType,
}

var errorPagesRedirectRulesAttrTypes = map[string]attr.Type{
	"id":                   types.StringType,
	"config_id":            types.StringType,
	"config_type":          types.StringType,
	"rule_enable":          types.StringType,
	"rule_name":            types.StringType,
	"rule":                 types.StringType,
	"site_version":         types.Int64Type,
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
	client := d.Meta()

	const action = "ListErrorPagesRedirectRules"

	var config errorPagesRedirectRulesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1

	setString := func(key string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
			request[key] = value.ValueString()
		}
	}

	setString("SiteId", config.SiteId)
	setString("ConfigId", config.ConfigId)
	setString("ConfigType", config.ConfigType)
	setString("RuleName", config.RuleName)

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

	for {
		response, err := helper.RetryWithPolicy(ctx, 5*time.Minute, errorPagesRedirectRuleReadPolicy, func() (map[string]interface{}, error) {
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

			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprintf("%v:%v", request["SiteId"], item["ConfigId"])]; !ok {
					continue
				}
			}

			if errorPagesRedirectRuleNameRegex != nil && !errorPagesRedirectRuleNameRegex.MatchString(fmt.Sprint(item["RuleName"])) {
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

		id := fmt.Sprintf("%v:%v", request["SiteId"], object["ConfigId"])
		configId := fmt.Sprint(object["ConfigId"])
		configType := convert.Interface2String(object["ConfigType"])
		ruleEnable := convert.Interface2String(object["RuleEnable"])
		ruleName := convert.Interface2String(object["RuleName"])
		rule := convert.Interface2String(object["Rule"])
		siteVersion := errorPagesRedirectInt64Value(object["SiteVersion"])
		sequence := errorPagesRedirectInt64Value(object["Sequence"])
		redirects := errorPagesRedirectRulesRedirects(object["ErrorPagesRedirect"])

		mapping := map[string]interface{}{
			"id":                   id,
			"config_id":            configId,
			"config_type":          configType,
			"rule_enable":          ruleEnable,
			"rule_name":            ruleName,
			"rule":                 rule,
			"site_version":         siteVersion,
			"sequence":             sequence,
			"error_pages_redirect": redirects,
		}

		ids = append(ids, fmt.Sprint(mapping["id"]))
		names = append(names, object["RuleName"])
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
			"rule_enable":          types.StringValue(ruleEnable),
			"rule_name":            types.StringValue(ruleName),
			"rule":                 types.StringValue(rule),
			"site_version":         siteVersion,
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

func errorPagesRedirectInt64Value(raw interface{}) types.Int64 {
	switch v := raw.(type) {
	case float64:
		return types.Int64Value(int64(v))
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return types.Int64Value(n)
		}
	case int:
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return types.Int64Value(n)
		}
	}

	return types.Int64Null()
}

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
