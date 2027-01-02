package cen

import (
	"context"
	"fmt"
	"math"
	"time"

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

const (
	cenVpcRelatedTransitRouterAttachmentTypeName   = "alicloud_cen_cen_vpc_related_transit_router_attachment"
	cenVpcRelatedTransitRouterAttachmentListAction = "ListVpcRelatedTransitRouterAttachments"
	cenVpcRelatedTransitRouterAttachmentPageSize   = 100
	cenVpcRelatedTransitRouterAttachmentReadBudget = 3 * time.Minute
)

var (
	_ datasource.DataSource              = &cenVpcRelatedTransitRouterAttachmentDataSource{}
	_ datasource.DataSourceWithConfigure = &cenVpcRelatedTransitRouterAttachmentDataSource{}
)

func NewCenVpcRelatedTransitRouterAttachmentDataSource() datasource.DataSource {
	return &cenVpcRelatedTransitRouterAttachmentDataSource{}
}

type cenVpcRelatedTransitRouterAttachmentDataSource struct {
	fwadapt.DataSourceBase
}

type cenVpcRelatedTransitRouterAttachmentModel struct {
	Id                        types.String `tfsdk:"id"`
	VpcId                     types.String `tfsdk:"vpc_id"`
	RegionId                  types.String `tfsdk:"region_id"`
	TransitRouterId           types.String `tfsdk:"transit_router_id"`
	Status                    types.String `tfsdk:"status"`
	TransitRouterAttachmentId types.String `tfsdk:"transit_router_attachment_id"`
	Ids                       types.List   `tfsdk:"ids"`
	Attachments               types.List   `tfsdk:"attachments"`
	TotalCount                types.Int64  `tfsdk:"total_count"`
}

var cenVpcRelatedTransitRouterAttachmentAttrTypes = map[string]attr.Type{
	"creation_time":                         types.StringType,
	"transit_router_attachment_id":          types.StringType,
	"cen_owner_id":                          types.Int64Type,
	"status":                                types.StringType,
	"transit_router_id":                     types.StringType,
	"cen_id":                                types.StringType,
	"transit_router_attachment_description": types.StringType,
	"transit_router_attachment_name":        types.StringType,
	"resource_type":                         types.StringType,
}

func cenVpcRelatedTransitRouterAttachmentReadContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, cenVpcRelatedTransitRouterAttachmentReadBudget)
}

func (d *cenVpcRelatedTransitRouterAttachmentDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = cenVpcRelatedTransitRouterAttachmentTypeName
}

func (d *cenVpcRelatedTransitRouterAttachmentDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the CEN transit router connections associated with a virtual private cloud (VPC).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. It is a hash of the matched transit router connection IDs.",
			},
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the VPC whose associated transit router connections are queried.",
			},
			"region_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the region where the transit router is deployed. If omitted, the region configured on the provider is used.",
			},
			"transit_router_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the transit router used to filter the connections.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The status of the transit router connections used to filter the results. Valid values: `Attached`, `Attaching`, `Detaching`, and `Modifying`.",
			},
			"transit_router_attachment_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the transit router connection used to filter the results.",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of IDs of the transit router connections associated with the VPC.",
			},
			"attachments": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: cenVpcRelatedTransitRouterAttachmentAttrTypes},
				Description: "A list of transit router connections associated with the VPC. Each element contains the following attributes:",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of transit router connections that match the query conditions.",
			},
		},
	}
}

func (d *cenVpcRelatedTransitRouterAttachmentDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model cenVpcRelatedTransitRouterAttachmentModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	regionId := d.Meta().RegionId
	if !model.RegionId.IsNull() && !model.RegionId.IsUnknown() && model.RegionId.ValueString() != "" {
		regionId = model.RegionId.ValueString()
	}

	request := map[string]interface{}{
		"RegionId":   regionId,
		"ResourceId": model.VpcId.ValueString(),
		"MaxResults": cenVpcRelatedTransitRouterAttachmentPageSize,
	}
	setRequestFilter(request, "TrInstanceId", model.TransitRouterId)
	setRequestFilter(request, "Status", model.Status)
	setRequestFilter(request, "TransitRouterAttachmentId", model.TransitRouterAttachmentId)

	fetch := func(ctx context.Context, deadline time.Time, request map[string]interface{}) (map[string]interface{}, error) {
		budget := time.Until(deadline)
		if budget <= 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("no time left to call %s", cenVpcRelatedTransitRouterAttachmentListAction)
		}
		response, err := helper.RetryWithPolicy(ctx, d.Meta().GetRetryTimeout(budget), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return d.Meta().RpcPostWithContextUseNumber(ctx, "Cbn", "2017-09-12", cenVpcRelatedTransitRouterAttachmentListAction, nil, request)
		})
		logs.AddDebug(cenVpcRelatedTransitRouterAttachmentListAction, response, request)
		return response, err
	}

	items, totalCount, err := cenVpcRelatedTransitRouterAttachmentList(ctx, fetch, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", cenVpcRelatedTransitRouterAttachmentTypeName, cenVpcRelatedTransitRouterAttachmentListAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, cenVpcRelatedTransitRouterAttachmentTypeName, cenVpcRelatedTransitRouterAttachmentListAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	ids := make([]string, 0, len(items))
	attachments := make([]attr.Value, 0, len(items))
	for i, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping RelatedTransitRouterAttachments[%d]", cenVpcRelatedTransitRouterAttachmentTypeName, i),
				fmt.Sprintf("expected an object, got %T", raw),
			)
			return
		}
		attachmentId, ok := object["TransitRouterAttachmentId"].(string)
		if !ok || attachmentId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping RelatedTransitRouterAttachments[%d]", cenVpcRelatedTransitRouterAttachmentTypeName, i),
				"every attachment must contain a non-empty string TransitRouterAttachmentId",
			)
			return
		}
		cenOwnerId, err := cenVpcRelatedTransitRouterAttachmentInt64(object, "CenOwnerId")
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing RelatedTransitRouterAttachments[%d].CenOwnerId", cenVpcRelatedTransitRouterAttachmentTypeName, i),
				err.Error(),
			)
			return
		}

		ids = append(ids, attachmentId)
		attachments = append(attachments, types.ObjectValueMust(cenVpcRelatedTransitRouterAttachmentAttrTypes, map[string]attr.Value{
			"creation_time":                         cenVpcRelatedTransitRouterAttachmentString(object, "CreationTime"),
			"transit_router_attachment_id":          types.StringValue(attachmentId),
			"cen_owner_id":                          cenOwnerId,
			"status":                                cenVpcRelatedTransitRouterAttachmentString(object, "Status"),
			"transit_router_id":                     cenVpcRelatedTransitRouterAttachmentString(object, "TransitRouterId"),
			"cen_id":                                cenVpcRelatedTransitRouterAttachmentString(object, "CenId"),
			"transit_router_attachment_description": cenVpcRelatedTransitRouterAttachmentString(object, "TransitRouterAttachmentDescription"),
			"transit_router_attachment_name":        cenVpcRelatedTransitRouterAttachmentString(object, "TransitRouterAttachmentName"),
			"resource_type":                         cenVpcRelatedTransitRouterAttachmentString(object, "ResourceType"),
		}))
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	attachmentsList, diags := types.ListValue(types.ObjectType{AttrTypes: cenVpcRelatedTransitRouterAttachmentAttrTypes}, attachments)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := model
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.RegionId = types.StringValue(regionId)
	state.Ids = idsList
	state.Attachments = attachmentsList
	state.TotalCount = totalCount

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func cenVpcRelatedTransitRouterAttachmentList(ctx context.Context, fetch func(context.Context, time.Time, map[string]interface{}) (map[string]interface{}, error), request map[string]interface{}) ([]interface{}, types.Int64, error) {
	readCtx, cancel := cenVpcRelatedTransitRouterAttachmentReadContext(ctx)
	defer cancel()
	deadline, _ := readCtx.Deadline()

	items := make([]interface{}, 0)
	seenNextTokens := make(map[string]struct{})
	nextToken := ""
	totalCount := types.Int64Null()

	for {
		if err := readCtx.Err(); err != nil {
			return nil, types.Int64Null(), err
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}

		response, err := fetch(readCtx, deadline, request)
		if err != nil {
			return nil, types.Int64Null(), err
		}

		if rawTotal, ok := response["TotalCount"]; ok && rawTotal != nil {
			count, err := cenVpcRelatedTransitRouterAttachmentParseInt64(rawTotal, "TotalCount")
			if err != nil {
				return nil, types.Int64Null(), fmt.Errorf("parsing TotalCount: %w", err)
			}
			totalCount = types.Int64Value(count)
		}

		if page, ok := response["RelatedTransitRouterAttachments"]; ok && page != nil {
			pageItems, ok := page.([]interface{})
			if !ok {
				return nil, types.Int64Null(), fmt.Errorf("expected an array for $.RelatedTransitRouterAttachments, got %T", page)
			}
			items = append(items, pageItems...)
		}

		nextToken = ""
		if rawToken, ok := response["NextToken"]; ok && rawToken != nil {
			token, ok := rawToken.(string)
			if !ok {
				return nil, types.Int64Null(), fmt.Errorf("expected a string for $.NextToken, got %T", rawToken)
			}
			nextToken = token
		}
		if nextToken == "" {
			break
		}
		if _, seen := seenNextTokens[nextToken]; seen {
			return nil, types.Int64Null(), fmt.Errorf("the API returned the same NextToken %q twice, so the result cannot be completed", nextToken)
		}
		seenNextTokens[nextToken] = struct{}{}
	}

	return items, totalCount, nil
}

func setRequestFilter(request map[string]interface{}, key string, value types.String) {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		request[key] = value.ValueString()
	}
}

func cenVpcRelatedTransitRouterAttachmentParseInt64(value interface{}, name string) (int64, error) {
	if f, ok := value.(float64); ok && (f != math.Trunc(f) || math.Abs(f) > 1<<53) {
		return 0, fmt.Errorf("%s value %v cannot be represented exactly as int64", name, f)
	}
	return convert.FormatInt64(value)
}

func cenVpcRelatedTransitRouterAttachmentInt64(object map[string]interface{}, key string) (types.Int64, error) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return types.Int64Null(), nil
	}
	value, err := cenVpcRelatedTransitRouterAttachmentParseInt64(raw, key)
	if err != nil {
		return types.Int64Null(), err
	}
	return types.Int64Value(value), nil
}

func cenVpcRelatedTransitRouterAttachmentString(object map[string]interface{}, key string) types.String {
	raw, ok := object[key]
	if !ok || raw == nil {
		return types.StringNull()
	}
	if s, ok := raw.(string); ok {
		return types.StringValue(s)
	}
	return types.StringValue(fmt.Sprint(raw))
}
