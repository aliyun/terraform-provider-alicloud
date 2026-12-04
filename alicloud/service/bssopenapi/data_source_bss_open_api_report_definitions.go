package bssopenapi

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	bssReportDefinitionsTypeName   = "alicloud_bss_open_api_report_definitions"
	bssReportDefinitionsReadBudget = 10 * time.Minute
)

var (
	_ datasource.DataSource              = &bssReportDefinitionsDataSource{}
	_ datasource.DataSourceWithConfigure = &bssReportDefinitionsDataSource{}
)

// NewBssOpenApiReportDefinitionsDataSource returns the bill subscription data source.
func NewBssOpenApiReportDefinitionsDataSource() datasource.DataSource {
	return &bssReportDefinitionsDataSource{}
}

type bssReportDefinitionsDataSource struct {
	fwadapt.DataSourceBase
}

type bssReportDefinitionsModel struct {
	Id                types.String `tfsdk:"id"`
	Ids               types.List   `tfsdk:"ids"`
	Nbid              types.String `tfsdk:"nbid"`
	ReportDefinitions types.List   `tfsdk:"report_definitions"`
}

var bssReportDefinitionEntryAttrTypes = map[string]attr.Type{
	"id":                          types.StringType,
	"report_task_id":              types.Int64Type,
	"report_type":                 types.StringType,
	"report_source_type":          types.StringType,
	"report_source_name":          types.StringType,
	"begin_billing_cycle":         types.StringType,
	"oss_bucket_name":             types.StringType,
	"oss_bucket_path":             types.StringType,
	"oss_bucket_owner_account_id": types.Int64Type,
	"subscribe_create_time":       types.StringType,
}

var bssReportDefinitionEntryObjectType = types.ObjectType{AttrTypes: bssReportDefinitionEntryAttrTypes}

func (d *bssReportDefinitionsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = bssReportDefinitionsTypeName
}

func (d *bssReportDefinitionsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Bss Open Api Report Definitions, which are the bill subscriptions of the current account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the matched report task IDs.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of report task IDs to filter by. Every entry must be a report task ID; a null or empty entry is rejected. When the list is set, only the subscriptions whose task ID is in it are returned, so an empty list matches nothing. When omitted, every subscription of the account is returned. The attribute also reports the report task IDs that matched.",
			},
			"nbid": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the primary marketplace sent to ListReportDefinitions. When omitted the service uses the marketplace of the calling account.",
			},
			"report_definitions": schema.ListAttribute{
				Computed:    true,
				ElementType: bssReportDefinitionEntryObjectType,
				Description: "A list of bill subscriptions that match the configured filters.",
			},
		},
	}
}

func (d *bssReportDefinitionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// A configuration that still carries unknown values cannot be turned into a
	// complete request: the filters below treat an unknown value as absent, so the
	// read would answer a wider question than the one asked.
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", bssReportDefinitionsTypeName),
			"The configuration still contains unknown values, so the filters they define cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model bssReportDefinitionsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, bssReportDefinitionsReadBudget)
	defer cancel()

	objects, err := describeBssOpenApiReportDefinitions(ctx, d.Meta(), bssReportDefinitionsTypeName, model.Nbid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListReportDefinitions", bssReportDefinitionsTypeName),
			err.Error(),
		)
		return
	}

	// An unset ids widens the query to the whole account; a configured list,
	// including an empty one, is the query. Every configured entry must be a
	// report task ID: a null or empty entry would silently drop that condition
	// and answer a wider question than the one asked.
	filterById := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	idFilter := make(map[string]struct{})
	if filterById {
		for i, element := range model.Ids.Elements() {
			text, ok := element.(types.String)
			if !ok || text.IsNull() || text.IsUnknown() || strings.TrimSpace(text.ValueString()) == "" {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: invalid ids element", bssReportDefinitionsTypeName),
					fmt.Sprintf("ids[%d] is %v; every entry must be a report task ID such as \"123123\". Remove the entry or set the ID returned by the resource.", i, element),
				)
				return
			}
			idFilter[text.ValueString()] = struct{}{}
		}
	}
	type matchedDefinition struct {
		id     int64
		object map[string]interface{}
	}
	matched := make([]matchedDefinition, 0, len(objects))
	for i, object := range objects {
		reportTaskId, ok := bssReportDefinitionInt64(object["ReportTaskId"])
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: unusable ListReportDefinitions entry", bssReportDefinitionsTypeName),
				fmt.Sprintf("The service returned an unusable ReportTaskId at ReportDefinitions[%d]: %v", i, object["ReportTaskId"]),
			)
			return
		}
		if filterById {
			if _, ok := idFilter[fmt.Sprint(reportTaskId)]; !ok {
				continue
			}
		}
		matched = append(matched, matchedDefinition{id: reportTaskId, object: object})
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].id < matched[j].id })

	ids := make([]string, 0, len(matched))
	elements := make([]attr.Value, 0, len(matched))
	for _, definition := range matched {
		ids = append(ids, fmt.Sprint(definition.id))
		element, err := bssReportDefinitionEntry(definition.id, definition.object)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: decoding ListReportDefinitions entry", bssReportDefinitionsTypeName),
				err.Error(),
			)
			return
		}
		elements = append(elements, element)
	}

	// A cancelled or expired read must not return a partial result to state.
	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the read was cancelled or ran out of time", bssReportDefinitionsTypeName),
			ctxErr.Error(),
		)
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = bssReportDefinitionStringList(ids)
	model.ReportDefinitions = types.ListValueMust(bssReportDefinitionEntryObjectType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// bssReportDefinitionEntry decodes one subscription. The List response omits the
// MaxCompute and email arguments, so they are not part of the entry.
func bssReportDefinitionEntry(reportTaskId int64, object map[string]interface{}) (types.Object, error) {
	attributes := make(map[string]attr.Value, len(bssReportDefinitionEntryAttrTypes))
	attributes["id"] = types.StringValue(fmt.Sprint(reportTaskId))
	attributes["report_task_id"] = types.Int64Value(reportTaskId)

	readString := func(key string) types.String {
		if text, ok := object[key].(string); ok {
			return types.StringValue(text)
		}
		return types.StringNull()
	}
	attributes["report_type"] = readString("ReportType")
	attributes["report_source_type"] = readString("ReportSourceType")
	attributes["report_source_name"] = readString("ReportSourceName")
	attributes["begin_billing_cycle"] = readString("BeginBillingCycle")
	attributes["oss_bucket_name"] = readString("OssBucketName")
	attributes["oss_bucket_path"] = readString("OssBucketPath")
	attributes["subscribe_create_time"] = readString("SubscribeCreateTime")

	if value, ok := object["OssBucketOwnerAccountId"]; ok && value != nil {
		accountId, ok := bssReportDefinitionInt64(value)
		if !ok {
			return types.ObjectNull(bssReportDefinitionEntryAttrTypes), fmt.Errorf("report task %d: OssBucketOwnerAccountId %v is not an integer", reportTaskId, value)
		}
		attributes["oss_bucket_owner_account_id"] = types.Int64Value(accountId)
	} else {
		attributes["oss_bucket_owner_account_id"] = types.Int64Null()
	}

	return types.ObjectValueMust(bssReportDefinitionEntryAttrTypes, attributes), nil
}

func bssReportDefinitionStringList(values []string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.ListValueMust(types.StringType, elements)
}
