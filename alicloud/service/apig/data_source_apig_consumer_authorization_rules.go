package apig

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const consumerAuthorizationRulesTypeName = "alicloud_apig_consumer_authorization_rules"

// consumerAuthorizationRulesPageSize is the page size used when walking the
// QueryConsumerAuthorizationRules pagination. The service caps a page at 50
// items even when a larger pageSize is requested, so the walk asks for 50:
// asking for 100 would make the first 50-item page look short and end the
// walk after one page, silently dropping the rules beyond it.
const consumerAuthorizationRulesPageSize = 50

var (
	_ datasource.DataSource              = &consumerAuthorizationRulesDataSource{}
	_ datasource.DataSourceWithConfigure = &consumerAuthorizationRulesDataSource{}
)

func NewConsumerAuthorizationRulesDataSource() datasource.DataSource {
	return &consumerAuthorizationRulesDataSource{}
}

type consumerAuthorizationRulesDataSource struct {
	fwadapt.DataSourceBase
}

type consumerAuthorizationRulesModel struct {
	ConsumerId  types.String `tfsdk:"consumer_id"`
	ApiNameLike types.String `tfsdk:"api_name_like"`
	Ids         types.List   `tfsdk:"ids"`
	NameRegex   types.String `tfsdk:"name_regex"`
	OutputFile  types.String `tfsdk:"output_file"`
	Id          types.String `tfsdk:"id"`
	Names       types.List   `tfsdk:"names"`
	Rules       types.List   `tfsdk:"rules"`
}

var consumerAuthorizationRulesAttrTypes = map[string]attr.Type{
	"id":                             types.StringType,
	"consumer_authorization_rule_id": types.StringType,
	"consumer_id":                    types.StringType,
	"resource_id":                    types.StringType,
	"resource_type":                  types.StringType,
	"api_name":                       types.StringType,
	"expire_mode":                    types.StringType,
	"expire_timestamp":               types.Int64Type,
	"expire_status":                  types.StringType,
	"deploy_status":                  types.StringType,
	"create_timestamp":               types.Int64Type,
	"update_timestamp":               types.Int64Type,
}

func (d *consumerAuthorizationRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = consumerAuthorizationRulesTypeName
}

func (d *consumerAuthorizationRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the APIG Consumer Authorization Rules of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"consumer_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the consumer whose authorization rules are listed.",
			},
			"api_name_like": schema.StringAttribute{
				Optional:    true,
				Description: "The fuzzy name of the authorized API to query. The QueryConsumerAuthorizationRules API only returns rules whose API name contains this string.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Consumer Authorization Rule IDs, each formatted as `<consumer_id>:<consumer_authorization_rule_id>`.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by the name of the authorized API.",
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
				Description: "A list of names of the authorized APIs; entries without API info contribute " +
					"an empty string so the list stays index-aligned with ids and rules.",
			},
			"rules": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: consumerAuthorizationRulesAttrTypes},
				Description: "A list of Consumer Authorization Rules. Each element contains the following attributes:",
			},
		},
	}
}

func (d *consumerAuthorizationRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config consumerAuthorizationRulesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	consumerId := config.ConsumerId.ValueString()
	if consumerId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: empty consumer_id", consumerAuthorizationRulesTypeName),
			"consumer_id is required",
		)
		return
	}

	query := map[string]*string{}
	if v := config.ApiNameLike; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		query["apiNameLike"] = helper.StringPointer(v.ValueString())
	}

	idsMap := make(map[string]string)
	if !config.Ids.IsNull() {
		ids := make([]string, 0, len(config.Ids.Elements()))
		resp.Diagnostics.Append(config.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, v := range ids {
			idsMap[v] = v
		}
	}

	var nameRegex *regexp.Regexp
	if v := config.NameRegex.ValueString(); !config.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", consumerAuthorizationRulesTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	// QueryConsumerAuthorizationRules is paginated (pageNumber/pageSize/
	// totalSize); walk the pages until the contract's completeness signals
	// mark the listing complete. The consumer is
	// selected through the consumerId query parameter, not through the path.
	action := "/v1/authorization-rules"
	query["consumerId"] = helper.StringPointer(consumerId)
	// Every page dispatches through RetryWithPolicy with its own
	// consumerAuthorizationRuleTimeout budget, so a server that keeps
	// answering full pages — up to the scan limit of 1000 — could otherwise
	// hold the read for 5 minutes per page with no total bound (270227101).
	// The scan context caps the whole walk at the same single-operation
	// budget: each page's retry deadline derives from it, and an exhausted
	// budget fails the read with an explicit diagnostic below instead of
	// silently returning the pages collected so far.
	scanCtx, cancelScan := context.WithTimeout(ctx, consumerAuthorizationRuleTimeout)
	defer cancelScan()
	rawItems := make([]map[string]interface{}, 0)
	seen := make(map[string]bool)
	// rawSeen counts the raw items of every page, including the repeats the
	// id dedup below drops: data.totalSize is the server's own count of the
	// raw items the query matches, so only the raw count is comparable with
	// it — the deduplicated tally would undercount and re-ask pages the
	// contract has already accounted for.
	rawSeen := 0
	// The walk shares the resource side's scan limit instead of a smaller
	// private one: hitting it means the listing cannot be completed, and the
	// read fails with an explicit diagnostic below instead of silently
	// truncating the result and reporting an undercount as the full list.
	scanLimitReached := false
	for pageNumber := 1; ; pageNumber++ {
		// Page 1001 is requested as the terminator (R-ERR-03/F-05): a full
		// page 1000 alone cannot prove the listing exceeds the scan limit —
		// an exact multiple of the page size also fills it — so the walk asks
		// for one more page and only reports the scan limit when that
		// terminator page is still full. A terminator page that the completeness
		// signals below mark incomplete ends the walk normally.
		if pageNumber > consumerAuthorizationRulesScanLimitPages+1 {
			scanLimitReached = true
			break
		}
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber))
		query["pageSize"] = helper.StringPointer(strconv.Itoa(consumerAuthorizationRulesPageSize))

		// The list dispatches through RoaGetNoRetry so the shared read policy —
		// not the SDK — owns the retry decision, and each page's response is
		// returned by the closure instead of leaking through a shared variable.
		// The call runs on scanCtx so the operation-level budget above bounds
		// the whole walk, not just this page.
		response, err := helper.RetryWithPolicy(scanCtx, consumerAuthorizationRuleTimeout, consumerAuthorizationRuleReadPolicy, func() (map[string]interface{}, error) {
			if ctxErr := scanCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return d.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			// Distinguish the scan budget firing from any other failure: an
			// exhausted budget means the walk itself cannot finish, and the
			// operator can narrow the listing, so the diagnostic names the
			// bound instead of surfacing as a bare context error. The parent
			// context is checked so a cancellation the caller initiated keeps
			// its plain transport error.
			if scanCtx.Err() != nil && ctx.Err() == nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: authorization rules scan budget exhausted", consumerAuthorizationRulesTypeName),
					fmt.Sprintf("the authorization rules of consumer %s could not be walked to a terminal page within the %s read budget; narrow the query with api_name_like or ids so the listing completes within the budget", consumerId, consumerAuthorizationRuleTimeout),
				)
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling QueryConsumerAuthorizationRules", consumerAuthorizationRulesTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, consumerAuthorizationRulesTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}

		pageItems, err := consumerAuthorizationRulesPageItems(response)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: reading data.items", consumerAuthorizationRulesTypeName),
				errs.WrapErrorf(err, errs.FailedGetAttributeMsg, consumerAuthorizationRulesTypeName, "data.items", response).Error(),
			)
			return
		}
		// The completeness signals the data envelope echoes are read before
		// the per-entry validation below so the terminator works off the raw
		// page: totalSize is the server's own count of the raw items the
		// query matches, and data.pageSize is the page size the server
		// actually used (271378040).
		totalSize, echoedPageSize := consumerPageSignal(response)
		rawSeen += len(pageItems)
		// Rules are deduplicated by id so a server that repeats pages cannot
		// inflate the result. Deduplication alone cannot end the walk, though:
		// only the contract's completeness signals are legitimate terminal
		// signals, and a full page that contributes nothing new means the
		// pagination is stuck — ending the walk there would publish a partial
		// result as the whole listing. An item that is not an object, or that
		// carries no consumerAuthorizationRuleId, resourceId or resourceType,
		// is a broken entry of the data.items contract: dropping it silently
		// would undercount the listing and report the partial result as
		// complete, so it fails the read with an explicit diagnostic instead
		// of being skipped.
		fresh := 0
		for index, raw := range pageItems {
			object, ok := raw.(map[string]interface{})
			if !ok {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: invalid data.items entry", consumerAuthorizationRulesTypeName),
					fmt.Sprintf("data.items entry %d of page %d is not an object (%T), so the listing contract is broken and the read refuses to drop the entry silently", index, pageNumber, raw),
				)
				return
			}
			ruleId := fmt.Sprint(object["consumerAuthorizationRuleId"])
			if ruleId == "" || ruleId == "<nil>" {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: missing consumerAuthorizationRuleId", consumerAuthorizationRulesTypeName),
					fmt.Sprintf("data.items entry %d of page %d carries no usable consumerAuthorizationRuleId (got %v), so the rule cannot be identified and the read refuses to drop the entry silently", index, pageNumber, object["consumerAuthorizationRuleId"]),
				)
				return
			}
			// resourceId and resourceType are documented attributes of every
			// rule — the authorized resource the rule keys on. An entry that
			// carries no usable value for either would project null into a
			// documented field, which the consumer of the data source cannot
			// distinguish from a legitimate value, so the read fails
			// explicitly instead of silently publishing the degraded entry
			// (271378037) — the same line the rule-id check above and the
			// resource side's state builder hold.
			if consumerAuthorizationRuleString(object["resourceId"]).IsNull() {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: missing resourceId", consumerAuthorizationRulesTypeName),
					fmt.Sprintf("data.items entry %d of page %d carries no usable resourceId (got %T %v), so the rule's authorized resource cannot be identified and the read refuses to drop the entry silently", index, pageNumber, object["resourceId"], object["resourceId"]),
				)
				return
			}
			if consumerAuthorizationRuleString(object["resourceType"]).IsNull() {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: missing resourceType", consumerAuthorizationRulesTypeName),
					fmt.Sprintf("data.items entry %d of page %d carries no usable resourceType (got %T %v), so the rule's authorized resource cannot be identified and the read refuses to drop the entry silently", index, pageNumber, object["resourceType"], object["resourceType"]),
				)
				return
			}
			if seen[ruleId] {
				continue
			}
			seen[ruleId] = true
			fresh++
			rawItems = append(rawItems, object)
		}
		// The walk ends on the contract's completeness signals, strongest
		// first, mirroring the consumers data source: totalSize is the
		// server's own count of the raw items the query matches, so reaching
		// it ends the walk — and a page that returns no items while the count
		// still has room left means the pagination is not advancing, which
		// fails the read instead of publishing a partial result as the whole
		// listing. Without totalSize, the echoed data.pageSize tells whether
		// the page was short for the size the server actually used — a server
		// that returns fewer items per page than the requested 50 would
		// otherwise look short on the very first page and silently truncate
		// the listing (271378040); only a response that echoes neither signal
		// falls back to comparing the page length with the requested size,
		// where a short page is the last page.
		if totalSize > 0 {
			if rawSeen >= totalSize {
				break
			}
			if len(pageItems) == 0 {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: authorization rules pagination is not advancing", consumerAuthorizationRulesTypeName),
					fmt.Sprintf("the server reports %d authorization rules for the query but page %d returned no items, so the listing cannot be completed and the read refuses to publish a partial result", totalSize, pageNumber),
				)
				return
			}
		} else if echoedPageSize > 0 {
			if len(pageItems) < echoedPageSize {
				break
			}
		} else if len(pageItems) < consumerAuthorizationRulesPageSize {
			break
		}
		if fresh == 0 {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: authorization rules pagination is not advancing", consumerAuthorizationRulesTypeName),
				fmt.Sprintf("the server pagination for the authorization rules of consumer %s is not advancing: page %d is full yet holds no rule the walk has not already seen, so the listing cannot be completed and the read refuses to return a partial result", consumerId, pageNumber),
			)
			return
		}
	}
	if scanLimitReached {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: authorization rules scan limit", consumerAuthorizationRulesTypeName),
			fmt.Sprintf("the authorization rules of consumer %s span more than %d pages of %d rules (page %d was still full), which is beyond the scan limit, so the listing cannot be completed and the read refuses to silently truncate it; narrow the query with api_name_like", consumerId, consumerAuthorizationRulesScanLimitPages, consumerAuthorizationRulesPageSize, consumerAuthorizationRulesScanLimitPages+1),
		)
		return
	}

	ids := make([]string, 0)
	names := make([]interface{}, 0)
	items := make([]attr.Value, 0)
	objects := make([]map[string]interface{}, 0)

	// rawItems holds only verified objects with a usable rule id, so the
	// projection below needs no defensive re-checks: every entry is a
	// map with a non-empty consumerAuthorizationRuleId.
	for _, object := range rawItems {
		ruleId := fmt.Sprint(object["consumerAuthorizationRuleId"])
		id := fmt.Sprintf("%s:%s", consumerId, ruleId)
		apiName := consumerAuthorizationRulesApiName(object)

		if len(idsMap) > 0 {
			if _, ok := idsMap[id]; !ok {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(apiName) {
			continue
		}

		ids = append(ids, id)
		// names stays index-aligned with ids and rules: an item without API
		// info contributes an empty name instead of shifting the indexes.
		names = append(names, apiName)
		objects = append(objects, map[string]interface{}{
			"id":                             id,
			"consumer_authorization_rule_id": ruleId,
			"consumer_id":                    consumerId,
			"resource_id":                    object["resourceId"],
			"resource_type":                  object["resourceType"],
			"api_name":                       apiName,
			"expire_mode":                    object["expireMode"],
			"expire_timestamp":               object["expireTimestamp"],
			"expire_status":                  object["expireStatus"],
			"deploy_status":                  object["deployStatus"],
			"create_timestamp":               object["createTimestamp"],
			"update_timestamp":               object["updateTimestamp"],
		})

		expireTimestamp, diags := consumerAuthorizationRuleInt64(object["expireTimestamp"], "expireTimestamp")
		resp.Diagnostics.Append(diags...)
		createTimestamp, diags := consumerAuthorizationRuleInt64(object["createTimestamp"], "createTimestamp")
		resp.Diagnostics.Append(diags...)
		updateTimestamp, diags := consumerAuthorizationRuleInt64(object["updateTimestamp"], "updateTimestamp")
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		items = append(items, types.ObjectValueMust(consumerAuthorizationRulesAttrTypes, map[string]attr.Value{
			"id":                             types.StringValue(id),
			"consumer_authorization_rule_id": types.StringValue(ruleId),
			"consumer_id":                    types.StringValue(consumerId),
			"resource_id":                    consumerAuthorizationRuleString(object["resourceId"]),
			"resource_type":                  consumerAuthorizationRuleString(object["resourceType"]),
			"api_name":                       consumerAuthorizationRuleString(apiName),
			"expire_mode":                    consumerAuthorizationRuleString(object["expireMode"]),
			"expire_timestamp":               expireTimestamp,
			"expire_status":                  consumerAuthorizationRuleString(object["expireStatus"]),
			"deploy_status":                  consumerAuthorizationRuleString(object["deployStatus"]),
			"create_timestamp":               createTimestamp,
			"update_timestamp":               updateTimestamp,
		}))
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	rules, diags := types.ListValue(types.ObjectType{AttrTypes: consumerAuthorizationRulesAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.Rules = rules

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, objects); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", consumerAuthorizationRulesTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// consumerAuthorizationRulesPageItems extracts one page of items from a
// QueryConsumerAuthorizationRules response. A success response that carries no
// data envelope — the key missing or JSON null — is a contract drift, not an
// empty page: the walk cannot tell a truncated listing from an honest one, and
// treating the shape as a short page would end the walk and publish the pages
// collected so far as the whole listing (270227098). A data.items that is
// missing or null is a contract drift of the same severity: only an explicit
// empty list proves the server page is honestly empty, so anything else
// refuses the page instead of ending the walk (F-02). An empty listing is the
// documented data.items pair present and empty, which still lands here as a
// short page. A data/items of an unexpected type is a contract drift of the
// same severity and surfaces as an error instead of being swallowed.
func consumerAuthorizationRulesPageItems(response map[string]interface{}) ([]interface{}, error) {
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		if response["data"] == nil {
			return nil, fmt.Errorf("the QueryConsumerAuthorizationRules response carries no data envelope (data is missing or null), so the page cannot be inspected and the listing cannot be verified complete")
		}
		return nil, fmt.Errorf("data has unexpected type %T", response["data"])
	}
	raw, present := data["items"]
	if !present || raw == nil {
		return nil, fmt.Errorf("the QueryConsumerAuthorizationRules response carries no data.items (the key is missing or null), so only an explicit empty list would prove the page is honestly empty and the listing complete")
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("data.items has unexpected type %T", raw)
	}
	return items, nil
}

// consumerAuthorizationRulesApiName returns the name of the authorized API
// carried in the item's apiInfo object, if present.
func consumerAuthorizationRulesApiName(object map[string]interface{}) string {
	apiInfo, ok := object["apiInfo"].(map[string]interface{})
	if !ok {
		return ""
	}
	if name, ok := apiInfo["name"].(string); ok {
		return name
	}
	return ""
}
