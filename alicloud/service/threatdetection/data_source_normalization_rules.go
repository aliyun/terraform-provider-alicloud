package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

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

const normalizationRulesDataSourceTypeName = "alicloud_threat_detection_normalization_rules"

var (
	_ datasource.DataSource = &normalizationRulesDataSource{}
)

func NewNormalizationRulesDataSource() datasource.DataSource {
	return &normalizationRulesDataSource{}
}

type normalizationRulesDataSource struct {
	fwadapt.DataSourceBase
}

type normalizationRulesDataSourceModel struct {
	Id                            types.String `tfsdk:"id"`
	Ids                           types.List   `tfsdk:"ids"`
	NormalizationRuleName         types.String `tfsdk:"normalization_rule_name"`
	NormalizationRuleType         types.String `tfsdk:"normalization_rule_type"`
	NormalizationCategoryId       types.String `tfsdk:"normalization_category_id"`
	NormalizationSchemaId         types.String `tfsdk:"normalization_schema_id"`
	VendorId                      types.String `tfsdk:"vendor_id"`
	ProductId                     types.String `tfsdk:"product_id"`
	NormalizationSecurityDomainId types.String `tfsdk:"normalization_security_domain_id"`
	Rules                         types.List   `tfsdk:"rules"`
}

type normalizationRulesItemModel struct {
	Id                            types.String `tfsdk:"id"`
	NormalizationRuleName         types.String `tfsdk:"normalization_rule_name"`
	NormalizationRuleDescription  types.String `tfsdk:"normalization_rule_description"`
	NormalizationRuleType         types.String `tfsdk:"normalization_rule_type"`
	NormalizationRuleFormat       types.String `tfsdk:"normalization_rule_format"`
	NormalizationRuleExpression   types.String `tfsdk:"normalization_rule_expression"`
	NormalizationRuleVersion      types.String `tfsdk:"normalization_rule_version"`
	NormalizationRuleStatus       types.String `tfsdk:"normalization_rule_status"`
	NormalizationCategoryId       types.String `tfsdk:"normalization_category_id"`
	NormalizationSchemaId         types.String `tfsdk:"normalization_schema_id"`
	VendorId                      types.String `tfsdk:"vendor_id"`
	ProductId                     types.String `tfsdk:"product_id"`
	NormalizationRuleMode         types.String `tfsdk:"normalization_rule_mode"`
	NormalizationSecurityDomainId types.String `tfsdk:"normalization_security_domain_id"`
	NormalizationFieldSource      types.String `tfsdk:"normalization_field_source"`
	ExtendContentPacked           types.String `tfsdk:"extend_content_packed"`
	ExtendFieldStoreMode          types.String `tfsdk:"extend_field_store_mode"`
	CreateTime                    types.String `tfsdk:"create_time"`
	UpdateTime                    types.String `tfsdk:"update_time"`
}

func normalizationRulesItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":                               types.StringType,
		"normalization_rule_name":          types.StringType,
		"normalization_rule_description":   types.StringType,
		"normalization_rule_type":          types.StringType,
		"normalization_rule_format":        types.StringType,
		"normalization_rule_expression":    types.StringType,
		"normalization_rule_version":       types.StringType,
		"normalization_rule_status":        types.StringType,
		"normalization_category_id":        types.StringType,
		"normalization_schema_id":          types.StringType,
		"vendor_id":                        types.StringType,
		"product_id":                       types.StringType,
		"normalization_rule_mode":          types.StringType,
		"normalization_security_domain_id": types.StringType,
		"normalization_field_source":       types.StringType,
		"extend_content_packed":            types.StringType,
		"extend_field_store_mode":          types.StringType,
		"create_time":                      types.StringType,
		"update_time":                      types.StringType,
	}}
}

func (d *normalizationRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = normalizationRulesDataSourceTypeName
}

func (d *normalizationRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Threat Detection normalization rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of non-empty normalization rule IDs to filter. When omitted, the matched rule IDs are returned here; when configured, the configured list is preserved. An empty list matches no rules.",
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"normalization_rule_name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the normalization rule to filter.",
			},
			"normalization_rule_type": schema.StringAttribute{
				Optional:    true,
				Description: "The type of the normalization rules to filter. Valid values: `custom`, `preset`.",
				Validators: []validator.String{
					stringvalidator.OneOf("custom", "preset"),
				},
			},
			"normalization_category_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the normalization category to filter, for example `NETWORK_CATEGORY`.",
			},
			"normalization_schema_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the normalization schema to filter, for example `HTTP_ACTIVITY`.",
			},
			"vendor_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the vendor to filter, for example `general`.",
			},
			"product_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the product to filter, for example `general`.",
			},
			"normalization_security_domain_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the normalization security domain to filter, for example `NETWORK_AND_WEB_SECURITY`.",
			},
			"rules": schema.ListAttribute{
				Computed:    true,
				ElementType: normalizationRulesItemObjectType(),
				Description: "The matched normalization rules.",
			},
		},
	}
}

func (d *normalizationRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model normalizationRulesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewService(d.Meta())
	request := map[string]interface{}{
		"Lang": normalizationRuleLang,
	}
	requestedFields := make(map[string]string, 7)
	fieldFilters := []struct {
		attribute string
		apiName   string
		value     types.String
	}{
		{"normalization_rule_name", "NormalizationRuleName", model.NormalizationRuleName},
		{"normalization_rule_type", "NormalizationRuleType", model.NormalizationRuleType},
		{"normalization_category_id", "NormalizationCategoryId", model.NormalizationCategoryId},
		{"normalization_schema_id", "NormalizationSchemaId", model.NormalizationSchemaId},
		{"vendor_id", "VendorId", model.VendorId},
		{"product_id", "ProductId", model.ProductId},
		{"normalization_security_domain_id", "NormalizationSecurityDomainId", model.NormalizationSecurityDomainId},
	}
	for _, filter := range fieldFilters {
		if filter.value.IsNull() || filter.value.IsUnknown() {
			continue
		}
		request[filter.apiName] = filter.value.ValueString()
		requestedFields[filter.apiName] = filter.value.ValueString()
	}

	configuredIds := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	originalIds := model.Ids
	requestedIds, uniqueIds, err := normalizationRulesRequestedIDs(ctx, model.Ids)
	if err != nil {
		resp.Diagnostics.AddError("Reading "+normalizationRulesDataSourceTypeName, err.Error())
		return
	}
	rules := make([]map[string]interface{}, 0)
	if requestedIds == nil || len(uniqueIds) > 0 {
		if len(uniqueIds) > 0 {
			// NormalizationRuleIds is a simple-style array parameter: the
			// gateway reads it as one comma-separated value.
			request["NormalizationRuleIds"] = strings.Join(uniqueIds, ",")
		}

		pageSize := normalizationRulePageSize
		rules, err = normalizationRulesListAll(ctx, func(fetchCtx context.Context, page, size int, nextToken string) ([]map[string]interface{}, int, string, error) {
			pageRequest := make(map[string]interface{}, len(request)+4)
			for key, value := range request {
				pageRequest[key] = value
			}
			if nextToken != "" {
				pageRequest["NextToken"] = nextToken
				pageRequest["MaxResults"] = size
			} else {
				pageRequest["PageNumber"] = page
				pageRequest["PageSize"] = size
			}
			return service.ListNormalizationRules(fetchCtx, pageRequest)
		}, pageSize)
		if err != nil {
			resp.Diagnostics.AddError(
				"Listing "+normalizationRulesDataSourceTypeName,
				err.Error(),
			)
			return
		}
		rules = normalizationRulesFilterAndSort(rules, requestedIds, requestedFields)
	}

	ruleModels := make([]normalizationRulesItemModel, len(rules))
	ids := make([]string, len(rules))
	for index, rule := range rules {
		ruleModels[index] = normalizationRulesItemModel{
			Id:                            detectionRuleString(rule, "NormalizationRuleId"),
			NormalizationRuleName:         detectionRuleString(rule, "NormalizationRuleName"),
			NormalizationRuleDescription:  detectionRuleString(rule, "NormalizationRuleDescription"),
			NormalizationRuleType:         detectionRuleString(rule, "NormalizationRuleType"),
			NormalizationRuleFormat:       detectionRuleString(rule, "NormalizationRuleFormat"),
			NormalizationRuleExpression:   detectionRuleString(rule, "NormalizationRuleExpression"),
			NormalizationRuleVersion:      normalizationRuleVersionString(rule),
			NormalizationRuleStatus:       detectionRuleString(rule, "NormalizationRuleStatus"),
			NormalizationCategoryId:       detectionRuleString(rule, "NormalizationCategoryId"),
			NormalizationSchemaId:         detectionRuleString(rule, "NormalizationSchemaId"),
			VendorId:                      detectionRuleString(rule, "VendorId"),
			ProductId:                     detectionRuleString(rule, "ProductId"),
			NormalizationRuleMode:         detectionRuleString(rule, "NormalizationRuleMode"),
			NormalizationSecurityDomainId: detectionRuleString(rule, "NormalizationSecurityDomainId"),
			NormalizationFieldSource:      detectionRuleString(rule, "NormalizationFieldSource"),
			ExtendContentPacked:           detectionRuleString(rule, "ExtendContentPacked"),
			ExtendFieldStoreMode:          detectionRuleString(rule, "ExtendFieldStoreMode"),
			CreateTime:                    normalizationRuleTimestamp(rule, "CreateTime"),
			UpdateTime:                    normalizationRuleTimestamp(rule, "UpdateTime"),
		}
		ids[index] = ruleModels[index].Id.ValueString()
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	rulesList, diags := types.ListValueFrom(ctx, normalizationRulesItemObjectType(), ruleModels)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	if configuredIds {
		model.Ids = originalIds
	} else {
		model.Ids = idsList
	}
	model.Rules = rulesList
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func normalizationRulesRequestedIDs(ctx context.Context, value types.List) (map[string]struct{}, []string, error) {
	if value.IsNull() || value.IsUnknown() {
		return nil, nil, nil
	}
	var ids []string
	if err := value.ElementsAs(ctx, &ids, false); err != nil {
		return nil, nil, fmt.Errorf("reading normalization rule IDs: %v", err)
	}
	requested := make(map[string]struct{}, len(ids))
	unique := make([]string, 0, len(ids))
	for index, id := range ids {
		if id == "" {
			return nil, nil, fmt.Errorf("ids[%d] must not be empty", index)
		}
		if _, ok := requested[id]; ok {
			continue
		}
		requested[id] = struct{}{}
		unique = append(unique, id)
	}
	return requested, unique, nil
}

// normalizationRulesFilterAndSort applies exact local filters, drops duplicate
// objects and orders the result by rule ID so the positional list is stable
// across refreshes. A nil requested ID set means no ID filter; a configured
// empty set matches no rules.
func normalizationRulesFilterAndSort(rules []map[string]interface{}, requestedIds map[string]struct{}, requestedFields map[string]string) []map[string]interface{} {
	filtered := make([]map[string]interface{}, 0, len(rules))
	seen := make(map[string]struct{}, len(rules))
rulesLoop:
	for _, rule := range rules {
		id, _ := rule["NormalizationRuleId"].(string)
		if id == "" {
			continue
		}
		if requestedIds != nil {
			if _, ok := requestedIds[id]; !ok {
				continue
			}
		}
		for key, expected := range requestedFields {
			actual, ok := rule[key].(string)
			if !ok || actual != expected {
				continue rulesLoop
			}
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		filtered = append(filtered, rule)
	}
	sort.Slice(filtered, func(i, j int) bool {
		left, _ := filtered[i]["NormalizationRuleId"].(string)
		right, _ := filtered[j]["NormalizationRuleId"].(string)
		return left < right
	})
	return filtered
}

// normalizationRulesListAll walks every page of ListNormalizationRules. When a
// page reports a NextToken the next request follows that token; otherwise
// PageNumber/PageSize paging continues until TotalCount is covered, a short page
// ends a listing without TotalCount, or a page contradicts the reported count.
func normalizationRulesListAll(ctx context.Context, fetch func(context.Context, int, int, string) ([]map[string]interface{}, int, string, error), pageSize int) ([]map[string]interface{}, error) {
	opCtx, cancel := normalizationRuleReadContext(ctx)
	defer cancel()
	rules := make([]map[string]interface{}, 0)
	nextToken := ""
	tokenMode := false
	reportedTotal := -1
	seenTokens := make(map[string]struct{})
	for page := 1; page <= normalizationRuleMaxPages; page++ {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		items, total, pageNextToken, err := fetch(opCtx, page, pageSize, nextToken)
		if err != nil {
			return nil, err
		}
		if total >= 0 {
			reportedTotal = total
		}
		rules = append(rules, items...)
		if pageNextToken != "" {
			if _, seen := seenTokens[pageNextToken]; seen {
				return nil, fmt.Errorf("ListNormalizationRules returned a previously seen NextToken; refusing to keep paging")
			}
			seenTokens[pageNextToken] = struct{}{}
			tokenMode = true
			nextToken = pageNextToken
			continue
		}
		if tokenMode {
			if reportedTotal >= 0 && reportedTotal < len(rules) {
				return nil, fmt.Errorf("ListNormalizationRules reported TotalCount %d after %d rules were read", reportedTotal, len(rules))
			}
			if reportedTotal >= 0 && len(rules) < reportedTotal {
				return nil, fmt.Errorf("ListNormalizationRules reported TotalCount %d but ended the token pages after %d rules", reportedTotal, len(rules))
			}
			return rules, nil
		}
		nextToken = ""
		if reportedTotal >= 0 {
			if reportedTotal < len(rules) {
				return nil, fmt.Errorf("ListNormalizationRules reported TotalCount %d after %d rules were read", reportedTotal, len(rules))
			}
			if len(rules) >= reportedTotal {
				return rules, nil
			}
			if len(items) == 0 {
				return nil, fmt.Errorf("ListNormalizationRules reported TotalCount %d but returned an empty page after %d rules", reportedTotal, len(rules))
			}
			continue
		}
		if len(items) < pageSize {
			return rules, nil
		}
	}
	return nil, fmt.Errorf("ListNormalizationRules exceeded %d pages; refusing to keep paging", normalizationRuleMaxPages)
}

func normalizationRuleVersionString(object map[string]interface{}) types.String {
	raw, ok := object["NormalizationRuleVersion"]
	if !ok || raw == nil {
		return types.StringNull()
	}
	switch value := raw.(type) {
	case string:
		if value == "" {
			return types.StringNull()
		}
		return types.StringValue(value)
	case float64:
		return types.StringValue(strconv.FormatInt(int64(value), 10))
	case int:
		return types.StringValue(strconv.Itoa(value))
	case int64:
		return types.StringValue(strconv.FormatInt(value, 10))
	case json.Number:
		return types.StringValue(value.String())
	default:
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" {
			return types.StringNull()
		}
		return types.StringValue(text)
	}
}
