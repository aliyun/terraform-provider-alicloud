package apig

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const gatewayQuotaRulesTypeName = "alicloud_apig_gateway_quota_rules"

var (
	_ datasource.DataSource              = &gatewayQuotaRulesDataSource{}
	_ datasource.DataSourceWithConfigure = &gatewayQuotaRulesDataSource{}
)

func NewGatewayQuotaRulesDataSource() datasource.DataSource {
	return &gatewayQuotaRulesDataSource{}
}

type gatewayQuotaRulesDataSource struct {
	fwadapt.DataSourceBase
}

type gatewayQuotaRulesModel struct {
	Ids             types.List   `tfsdk:"ids"`
	GatewayId       types.String `tfsdk:"gateway_id"`
	Keyword         types.String `tfsdk:"keyword"`
	RuleStatus      types.String `tfsdk:"rule_status"`
	SubjectNameLike types.String `tfsdk:"subject_name_like"`
	OutputFile      types.String `tfsdk:"output_file"`
	Id              types.String `tfsdk:"id"`
	Names           types.List   `tfsdk:"names"`
	Rules           types.List   `tfsdk:"rules"`
}

var gatewayQuotaRulesAttrTypes = map[string]attr.Type{
	"rule_id":           types.StringType,
	"rule_name":         types.StringType,
	"quota_dimension":   types.StringType,
	"quota_limit":       types.Int64Type,
	"rule_status":       types.StringType,
	"period_type":       types.StringType,
	"period_multiplier": types.Int64Type,
	"timezone":          types.StringType,
	"window_alignment":  types.StringType,
}

func (d *gatewayQuotaRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = gatewayQuotaRulesTypeName
}

func (d *gatewayQuotaRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the quota rules of an API Gateway (APIG) instance.",
		Attributes: map[string]schema.Attribute{
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the gateway whose quota rules are queried.",
			},
			"keyword": schema.StringAttribute{
				Optional:    true,
				Description: "The keyword used to fuzzy match the rule name.",
			},
			"rule_status": schema.StringAttribute{
				Optional:    true,
				Description: "The status of the rules. Valid values: `enabled`, `disabled`. All rules are returned when it is not set.",
			},
			"subject_name_like": schema.StringAttribute{
				Optional:    true,
				Description: "The keyword used to fuzzy match the name of the bound subject.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of quota rule IDs.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, which is derived from the query result.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of quota rule names.",
			},
			"rules": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: gatewayQuotaRulesAttrTypes},
				Description: "A list of quota rules. Each element contains the following attributes:",
			},
		},
	}
}

func (d *gatewayQuotaRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config gatewayQuotaRulesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.GatewayId.IsNull() || config.GatewayId.ValueString() == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing gateway_id", gatewayQuotaRulesTypeName),
			"The `gateway_id` attribute is required.",
		)
		return
	}
	gatewayId := config.GatewayId.ValueString()

	query := map[string]*string{
		"pageSize":   helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
		"pageNumber": helper.StringPointer("1"),
	}
	setString := func(key string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
			query[key] = helper.StringPointer(value.ValueString())
		}
	}
	setString("keyword", config.Keyword)
	setString("ruleStatus", config.RuleStatus)
	setString("subjectNameLike", config.SubjectNameLike)

	readCtx, cancel := context.WithTimeout(ctx, gatewayQuotaRuleDefaultTimeout)
	defer cancel()
	deadline, _ := readCtx.Deadline()
	seen := make(map[string]struct{})
	totalSize, serverPageSize := 0, 0

	idsMap := make(map[string]struct{})
	if !config.Ids.IsNull() {
		ids := make([]string, 0, len(config.Ids.Elements()))
		resp.Diagnostics.Append(config.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, v := range ids {
			idsMap[v] = struct{}{}
		}
	}

	action := fmt.Sprintf("/v1/gateways/%s/quota-rules", gatewayId)
	ids := make([]string, 0)
	names := make([]string, 0)
	objects := make([]map[string]interface{}, 0)
	rules := make([]attr.Value, 0)

	for {
		response, err := helper.RetryWithPolicy(readCtx, time.Until(deadline), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if ctxErr := readCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return d.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling ListGatewayQuotaRules", gatewayQuotaRulesTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayQuotaRulesTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}

		rawData, err := jsonpath.Get("$.data", response)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: reading $.data", gatewayQuotaRulesTypeName),
				errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayQuotaRulesTypeName, "$.data", response).Error(),
			)
			return
		}
		dataObject, ok := rawData.(map[string]interface{})
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: reading $.data", gatewayQuotaRulesTypeName),
				fmt.Sprintf("The ListGatewayQuotaRules response data is %T, not an object.", rawData),
			)
			return
		}
		page := make([]interface{}, 0)
		if rawItems, exists := dataObject["items"]; exists && rawItems != nil {
			items, ok := rawItems.([]interface{})
			if !ok {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: reading $.data.items", gatewayQuotaRulesTypeName),
					fmt.Sprintf("The ListGatewayQuotaRules response items is %T, not an array.", rawItems),
				)
				return
			}
			page = items
		}
		totalSize = int(gatewayQuotaRuleInt64(dataObject["totalSize"]))
		serverPageSize = int(gatewayQuotaRuleInt64(dataObject["pageSize"]))
		newCount := 0
		for _, rawItem := range page {
			item, ok := rawItem.(map[string]interface{})
			if !ok {
				continue
			}
			ruleId, _ := item["ruleId"].(string)
			if ruleId == "" {
				continue
			}
			if _, duplicate := seen[ruleId]; !duplicate {
				seen[ruleId] = struct{}{}
				newCount++
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[ruleId]; !ok {
					continue
				}
			}
			ruleName, _ := item["ruleName"].(string)
			quotaLimit := gatewayQuotaRuleInt64(item["quotaLimit"])
			periodMultiplier := gatewayQuotaRulesPeriodMultiplier(item)
			var periodMultiplierOutput interface{}
			if !periodMultiplier.IsNull() && !periodMultiplier.IsUnknown() {
				periodMultiplierOutput = periodMultiplier.ValueInt64()
			}

			ids = append(ids, ruleId)
			names = append(names, ruleName)
			objects = append(objects, map[string]interface{}{
				"rule_id":           ruleId,
				"rule_name":         ruleName,
				"quota_dimension":   item["quotaDimension"],
				"quota_limit":       quotaLimit,
				"rule_status":       item["ruleStatus"],
				"period_type":       item["periodType"],
				"period_multiplier": periodMultiplierOutput,
				"timezone":          item["timezone"],
				"window_alignment":  item["windowAlignment"],
			})
			rules = append(rules, types.ObjectValueMust(gatewayQuotaRulesAttrTypes, map[string]attr.Value{
				"rule_id":           types.StringValue(ruleId),
				"rule_name":         gatewayQuotaRuleString(ruleName),
				"quota_dimension":   gatewayQuotaRuleString(item["quotaDimension"]),
				"quota_limit":       types.Int64Value(quotaLimit),
				"rule_status":       gatewayQuotaRuleString(item["ruleStatus"]),
				"period_type":       gatewayQuotaRuleString(item["periodType"]),
				"period_multiplier": periodMultiplier,
				"timezone":          gatewayQuotaRuleString(item["timezone"]),
				"window_alignment":  gatewayQuotaRuleString(item["windowAlignment"]),
			}))
		}

		if len(page) == 0 {
			if err := gatewayQuotaRulesEmptyPageErr(totalSize, len(seen), *query["pageNumber"]); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: quota rules pagination is not advancing", gatewayQuotaRulesTypeName),
					err.Error(),
				)
				return
			}
			break
		}
		if newCount == 0 {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: paginating ListGatewayQuotaRules", gatewayQuotaRulesTypeName),
				"The ListGatewayQuotaRules pages did not return new rules before the reported total was collected.",
			)
			return
		}
		if !gatewayQuotaRulesHasNextPage(len(seen), totalSize, len(page), serverPageSize, helper.PageSizeLarge) {
			break
		}
		pageNumber, err := strconv.Atoi(*query["pageNumber"])
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing pageNumber", gatewayQuotaRulesTypeName),
				err.Error(),
			)
			return
		}
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber + 1))
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	ruleList, diags := types.ListValue(types.ObjectType{AttrTypes: gatewayQuotaRulesAttrTypes}, rules)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.Rules = ruleList

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, objects); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", gatewayQuotaRulesTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// gatewayQuotaRulesPeriodMultiplier keeps the API contract: periodMultiplier is
// returned for epoch rules only, so an absent field is null instead of zero.
func gatewayQuotaRulesPeriodMultiplier(item map[string]interface{}) types.Int64 {
	raw, exists := item["periodMultiplier"]
	if !exists || raw == nil {
		return types.Int64Null()
	}
	return types.Int64Value(gatewayQuotaRuleInt64(raw))
}

// gatewayQuotaRulesHasNextPage follows the server totalSize/pageSize instead of
// assuming the requested page length, so a server shrinking the page does not
// end the walk early.
func gatewayQuotaRulesEmptyPageErr(totalSize, collected int, pageNumber string) error {
	if totalSize > 0 && collected < totalSize {
		return fmt.Errorf("the server reports %d quota rules for the query but page %s returned no items after collecting %d rules; the read refuses to publish a partial result", totalSize, pageNumber, collected)
	}
	return nil
}

func gatewayQuotaRulesHasNextPage(collected, totalSize, pageLength, serverPageSize, requestedPageSize int) bool {
	if totalSize > 0 {
		return collected < totalSize
	}
	if serverPageSize > 0 {
		return pageLength >= serverPageSize
	}
	return requestedPageSize > 0 && pageLength >= requestedPageSize
}
