package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const consumersTypeName = "alicloud_apig_consumers"

// consumersScanLimitPages caps the ListConsumers walk so a server whose
// pagination never terminates cannot loop forever: hitting the limit means
// the listing cannot be completed, and the read fails with an explicit
// diagnostic below instead of silently truncating the result.
const consumersScanLimitPages = 100

var (
	_ datasource.DataSource              = &consumersDataSource{}
	_ datasource.DataSourceWithConfigure = &consumersDataSource{}
)

func NewConsumersDataSource() datasource.DataSource {
	return &consumersDataSource{}
}

type consumersDataSource struct {
	fwadapt.DataSourceBase
}

type consumersModel struct {
	Ids         types.List   `tfsdk:"ids"`
	NameRegex   types.String `tfsdk:"name_regex"`
	NameLike    types.String `tfsdk:"name_like"`
	GatewayType types.String `tfsdk:"gateway_type"`
	OutputFile  types.String `tfsdk:"output_file"`
	Id          types.String `tfsdk:"id"`
	Names       types.List   `tfsdk:"names"`
	Consumers   types.List   `tfsdk:"consumers"`
}

var consumersAttrTypes = map[string]attr.Type{
	"id":               types.StringType,
	"consumer_id":      types.StringType,
	"name":             types.StringType,
	"description":      types.StringType,
	"enable":           types.BoolType,
	"deploy_status":    types.StringType,
	"create_timestamp": types.Int64Type,
	"update_timestamp": types.Int64Type,
}

func (d *consumersDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = consumersTypeName
}

func (d *consumersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the APIG Consumers of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Consumer IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by consumer name.",
			},
			"name_like": schema.StringAttribute{
				Optional:    true,
				Description: "The fuzzy name of the consumer to query. The ListConsumers API filters consumers whose names contain this string.",
			},
			"gateway_type": schema.StringAttribute{
				Optional:    true,
				Description: "The type of the gateway. Valid values: `API`, `AI`.",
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
				Description: "A list of consumer names.",
			},
			"consumers": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: consumersAttrTypes},
				Description: "A list of Consumers. Each element contains the following attributes:",
			},
		},
	}
}

func (d *consumersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config consumersModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// ListConsumers paginates with pageNumber/pageSize (the server default
	// page size is 10). The walk ends on the completeness signals the
	// contract echoes in data — totalSize, the total number of raw items the
	// query matches, and pageSize, the page size the server actually honored —
	// instead of on a locally guessed short page: a server that caps the page
	// below the requested size would otherwise end the walk after one page
	// and silently publish the partial result as the whole listing.
	query := map[string]*string{
		"pageSize": helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
	}
	setString := func(key string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
			query[key] = helper.StringPointer(value.ValueString())
		}
	}
	setString("nameLike", config.NameLike)
	setString("gatewayType", config.GatewayType)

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
				fmt.Sprintf("Reading %s: invalid name_regex", consumersTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	action := "/v1/consumers"
	ids := make([]string, 0)
	names := make([]interface{}, 0)
	items := make([]attr.Value, 0)
	objects := make([]map[string]interface{}, 0)
	// seen counts the raw items the server returned, before the local ids and
	// name_regex filters: the walk terminates on the server's own totals, so
	// the count must measure what the server delivered, not what survived the
	// filters.
	seen := 0

	for pageNumber := 1; ; pageNumber++ {
		if pageNumber > consumersScanLimitPages {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: consumers scan limit", consumersTypeName),
				fmt.Sprintf("the consumers of this account span more than %d pages of %d items, which is beyond the scan limit, so the listing cannot be completed and the read refuses to silently truncate it; narrow the query with name_like", consumersScanLimitPages, helper.PageSizeLarge),
			)
			return
		}
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber))

		// The list dispatches through RoaGetNoRetry so the shared read
		// policy — not the SDK — owns the retry decision, and each page's
		// response is returned by the closure instead of leaking through a
		// shared variable.
		response, err := helper.RetryWithPolicy(ctx, consumerTimeout, consumerReadPolicy, func() (map[string]interface{}, error) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return d.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		})
		// The page items carry the consumers' credentials (jwks, ak/sk,
		// apikey); sanitize them the same way the resource read-backs do so
		// the DEBUG log never echoes a secret back. query holds only the
		// pagination and filter parameters, none of them sensitive.
		logs.AddDebug(action, consumerSanitizeLog(response), query)
		if err != nil {
			// The error channel meets the same standard: a tea.SDKError may
			// carry the raw response body in its Data, so the SDK text is
			// masked before it reaches the diagnostic.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling ListConsumers", consumersTypeName),
				errs.WrapErrorf(consumerSanitizeError(err), errs.DataDefaultErrorMsg, consumersTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}

		page, err := consumerPageItems(response)
		if err != nil {
			// The drift diagnostic embeds the response so the user can see
			// what the server answered instead of the contract; the same
			// sanitizer keeps the embedded copy free of credentials.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: reading data.items", consumersTypeName),
				errs.WrapErrorf(err, errs.FailedGetAttributeMsg, consumersTypeName, "data.items", consumerSanitizeLog(response)).Error(),
			)
			return
		}
		totalSize, echoedPageSize := consumerPageSignal(response)
		seen += len(page)

		for _, raw := range page {
			object, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			consumerId := fmt.Sprint(object["consumerId"])
			// fmt.Sprint renders a missing id as "<nil>" or ""; such entries
			// cannot be addressed and must not leak into the results.
			if consumerId == "" || consumerId == "<nil>" {
				continue
			}
			name := fmt.Sprint(object["name"])

			if len(idsMap) > 0 {
				if _, ok := idsMap[consumerId]; !ok {
					continue
				}
			}
			if nameRegex != nil && !nameRegex.MatchString(name) {
				continue
			}

			ids = append(ids, consumerId)
			names = append(names, name)
			objects = append(objects, map[string]interface{}{
				"id":               consumerId,
				"consumer_id":      consumerId,
				"name":             name,
				"description":      object["description"],
				"enable":           object["enable"],
				"deploy_status":    object["deployStatus"],
				"create_timestamp": object["createTimestamp"],
				"update_timestamp": object["updateTimestamp"],
			})

			createTimestamp, diags := consumerInt64(object["createTimestamp"], "createTimestamp")
			resp.Diagnostics.Append(diags...)
			updateTimestamp, diags := consumerInt64(object["updateTimestamp"], "updateTimestamp")
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}

			items = append(items, types.ObjectValueMust(consumersAttrTypes, map[string]attr.Value{
				"id":               types.StringValue(consumerId),
				"consumer_id":      types.StringValue(consumerId),
				"name":             types.StringValue(name),
				"description":      consumerString(object["description"]),
				"enable":           consumerBool(object["enable"]),
				"deploy_status":    consumerString(object["deployStatus"]),
				"create_timestamp": createTimestamp,
				"update_timestamp": updateTimestamp,
			}))
		}

		// The walk ends on the contract's completeness signals, strongest
		// first: totalSize is the server's own count of the raw items the
		// query matches, so reaching it ends the walk — and a page that
		// returns no items while the count still has room left means the
		// pagination is not advancing, which fails the read instead of
		// publishing a partial result as the whole listing. Without
		// totalSize, the echoed data.pageSize tells whether the page was
		// short for the size the server actually used; only a response that
		// echoes neither signal falls back to comparing the page length with
		// the requested size, where a short page is the last page.
		if totalSize > 0 {
			if seen >= totalSize {
				break
			}
			if len(page) == 0 {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: consumers pagination is not advancing", consumersTypeName),
					fmt.Sprintf("the server reports %d consumers for the query but page %d returned no items, so the listing cannot be completed and the read refuses to publish a partial result", totalSize, pageNumber),
				)
				return
			}
		} else if echoedPageSize > 0 {
			if len(page) < echoedPageSize {
				break
			}
		} else if len(page) < helper.PageSizeLarge {
			break
		}
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	consumers, diags := types.ListValue(types.ObjectType{AttrTypes: consumersAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.Consumers = consumers

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, objects); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", consumersTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// consumerPageItems extracts one page of items from a ListConsumers response.
// A missing or empty data/items pair is returned as an empty page — the account
// simply has no consumers — while a data/items of an unexpected type is a
// contract drift and surfaces as an error instead of being swallowed, matching
// the error handling of the other APIG data sources.
func consumerPageItems(response map[string]interface{}) ([]interface{}, error) {
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		if response["data"] == nil {
			return nil, nil
		}
		return nil, fmt.Errorf("data has unexpected type %T", response["data"])
	}
	raw := data["items"]
	if raw == nil {
		return nil, nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("data.items has unexpected type %T", raw)
	}
	return items, nil
}

// consumerPageSignal reads the pagination completeness signals the
// ListConsumers contract echoes in data: totalSize, the total number of raw
// items the query matches, and pageSize, the page size the server actually
// honored. Either may be missing or non-numeric in a response; both then
// read as 0 and the walk falls back to the remaining signals.
func consumerPageSignal(response map[string]interface{}) (totalSize, echoedPageSize int) {
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return 0, 0
	}
	return consumerPageInt(data["totalSize"]), consumerPageInt(data["pageSize"])
}

// consumerPageInt accepts the numeric shapes a JSON-decoded ROA response
// carries; anything else is not a usable signal and reads as 0.
func consumerPageInt(raw interface{}) int {
	switch v := raw.(type) {
	case json.Number:
		if parsed, err := strconv.Atoi(v.String()); err == nil {
			return parsed
		}
	case float64:
		return int(v)
	case int:
		return v
	}
	return 0
}

// consumerSanitizeError masks the raw response body a tea.SDKError may carry
// in its Data field before the error text reaches a user-facing diagnostic,
// holding the error channel to the same standard as the AddDebug path: the
// ListConsumers items carry the consumers' credentials, and the SDK error
// text must not echo them in clear text. errs.ComplexError does not implement
// Unwrap, so the chain is walked by hand and rebuilt with the masked leaf,
// preserving each wrapper's message, path and line. An error chain whose SDK
// Data is empty — or that carries no SDK error at all — is returned
// unchanged, which makes this a no-op whenever the text never carried the
// body in the first place.
func consumerSanitizeError(err error) error {
	if err == nil {
		return nil
	}
	sdkErr := consumerChainSdkError(err)
	if sdkErr == nil || tea.StringValue(sdkErr.Data) == "" {
		return err
	}
	masked := &tea.SDKError{
		Code:    sdkErr.Code,
		Message: sdkErr.Message,
		Data:    tea.String("***"),
	}
	return consumerRewriteErrorCause(err, masked)
}

// consumerChainSdkError walks an errs.ComplexError chain — which does not
// implement Unwrap — down to its tea.SDKError leaf, if it has one.
func consumerChainSdkError(err error) *tea.SDKError {
	for err != nil {
		if sdkErr, ok := err.(*tea.SDKError); ok {
			return sdkErr
		}
		complexErr, ok := err.(*errs.ComplexError)
		if !ok {
			return nil
		}
		err = complexErr.Cause
	}
	return nil
}

// consumerRewriteErrorCause rebuilds an errs.ComplexError chain with a new
// leaf error, preserving each wrapper's message, path and line.
func consumerRewriteErrorCause(err error, leaf error) error {
	if complexErr, ok := err.(*errs.ComplexError); ok {
		return &errs.ComplexError{
			Cause: consumerRewriteErrorCause(complexErr.Cause, leaf),
			Err:   complexErr.Err,
			Path:  complexErr.Path,
			Line:  complexErr.Line,
		}
	}
	return leaf
}
