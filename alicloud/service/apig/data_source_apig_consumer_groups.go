package apig

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const consumerGroupsTypeName = "alicloud_apig_consumer_groups"

var (
	_ datasource.DataSource              = &consumerGroupsDataSource{}
	_ datasource.DataSourceWithConfigure = &consumerGroupsDataSource{}
)

func NewConsumerGroupsDataSource() datasource.DataSource {
	return &consumerGroupsDataSource{}
}

type consumerGroupsDataSource struct {
	fwadapt.DataSourceBase
}

type consumerGroupsModel struct {
	Ids           types.List   `tfsdk:"ids"`
	NameRegex     types.String `tfsdk:"name_regex"`
	NameLike      types.String `tfsdk:"name_like"`
	GatewayType   types.String `tfsdk:"gateway_type"`
	OutputFile    types.String `tfsdk:"output_file"`
	Id            types.String `tfsdk:"id"`
	Names         types.List   `tfsdk:"names"`
	ConsumerGroup types.List   `tfsdk:"groups"`
}

var consumerGroupsAttrTypes = map[string]attr.Type{
	"id":                types.StringType,
	"consumer_group_id": types.StringType,
	"name":              types.StringType,
	"description":       types.StringType,
	"gateway_type":      types.StringType,
	"consumer_count":    types.Int64Type,
	"create_timestamp":  types.Int64Type,
}

func (d *consumerGroupsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = consumerGroupsTypeName
}

func (d *consumerGroupsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the APIG Consumer Groups of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Consumer Group IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by Consumer Group name.",
			},
			"name_like": schema.StringAttribute{
				Optional:    true,
				Description: "The fuzzy name of the consumer group to query. The ListConsumerGroups API filters consumer groups whose names contain this string.",
			},
			"gateway_type": schema.StringAttribute{
				Required:    true,
				Description: "The type of the gateway. Valid values: `API`, `AI`. The ListConsumerGroups API requires this parameter.",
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
				Description: "A list of Consumer Group names.",
			},
			"groups": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: consumerGroupsAttrTypes},
				Description: "A list of Consumer Groups. Each element contains the following attributes:",
			},
		},
	}
}

func (d *consumerGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config consumerGroupsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// ListConsumerGroups paginates with pageNumber/pageSize; iterate until a
	// short page is returned so consumer groups beyond the first page are
	// not silently dropped, following the same pattern as the other APIG
	// data sources.
	query := map[string]*string{
		"pageSize":   helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
		"pageNumber": helper.StringPointer("1"),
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
				fmt.Sprintf("Reading %s: invalid name_regex", consumerGroupsTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	action := "/v1/consumer-groups"
	ids := make([]string, 0)
	names := make([]interface{}, 0)
	items := make([]attr.Value, 0)
	objects := make([]map[string]interface{}, 0)

	for {
		// The list dispatches through RoaGetNoRetry so the shared read
		// policy — not the SDK — owns the retry decision, and each page's
		// response is returned by the closure instead of leaking through a
		// shared variable.
		response, err := helper.RetryWithPolicy(ctx, consumerGroupTimeout, consumerGroupReadPolicy, func() (map[string]interface{}, error) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return d.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling ListConsumerGroups", consumerGroupsTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, consumerGroupsTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}

		rawItems, err := jsonpath.Get("$.data.items[*]", response)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: reading $.data.items[*]", consumerGroupsTypeName),
				errs.WrapErrorf(err, errs.FailedGetAttributeMsg, consumerGroupsTypeName, "$.data.items[*]", response).Error(),
			)
			return
		}
		// ConvertToInterfaceArray guards the response shape instead of a
		// bare type assertion, so an unexpected payload cannot panic the
		// provider.
		page := convert.ConvertToInterfaceArray(rawItems)

		for _, raw := range page {
			object, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			consumerGroupId := fmt.Sprint(object["consumerGroupId"])
			// fmt.Sprint renders a missing id as "<nil>" or ""; such entries
			// cannot be addressed and must not leak into the results.
			if consumerGroupId == "" || consumerGroupId == "<nil>" {
				continue
			}
			name := fmt.Sprint(object["name"])

			if len(idsMap) > 0 {
				if _, ok := idsMap[consumerGroupId]; !ok {
					continue
				}
			}
			if nameRegex != nil && !nameRegex.MatchString(name) {
				continue
			}

			ids = append(ids, consumerGroupId)
			names = append(names, name)
			objects = append(objects, map[string]interface{}{
				"id":                consumerGroupId,
				"consumer_group_id": consumerGroupId,
				"name":              name,
				"description":       object["description"],
				"gateway_type":      object["gatewayType"],
				"consumer_count":    object["consumerCount"],
				"create_timestamp":  object["createTimestamp"],
			})

			consumerCount, diags := consumerGroupInt64(object["consumerCount"], "consumerCount")
			resp.Diagnostics.Append(diags...)
			createTimestamp, diags := consumerGroupInt64(object["createTimestamp"], "createTimestamp")
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}

			items = append(items, types.ObjectValueMust(consumerGroupsAttrTypes, map[string]attr.Value{
				"id":                types.StringValue(consumerGroupId),
				"consumer_group_id": types.StringValue(consumerGroupId),
				"name":              types.StringValue(name),
				"description":       consumerGroupString(object["description"]),
				"gateway_type":      consumerGroupString(object["gatewayType"]),
				"consumer_count":    consumerCount,
				"create_timestamp":  createTimestamp,
			}))
		}

		if len(page) < helper.PageSizeLarge {
			break
		}
		pageNumber, err := strconv.Atoi(*query["pageNumber"])
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing pageNumber", consumerGroupsTypeName),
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
	groups, diags := types.ListValue(types.ObjectType{AttrTypes: consumerGroupsAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.ConsumerGroup = groups

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, objects); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", consumerGroupsTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
