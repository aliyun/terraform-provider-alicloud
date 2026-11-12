package expressconnectrouter

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	routeMapAssociationsTypeName = "alicloud_express_connect_router_route_map_associations"
	routeMapAssociationsAction   = "ListRouteMapAssociations"
	// routeMapAssociationsMaxPages bounds the NextToken loop. The account quota
	// for route map associations is far below this, so reaching the cap means the
	// endpoint ignored NextToken; returning the accumulated rows would silently
	// be a partial result.
	routeMapAssociationsMaxPages = 1000
)

var (
	_ datasource.DataSource              = &routeMapAssociationsDataSource{}
	_ datasource.DataSourceWithConfigure = &routeMapAssociationsDataSource{}
)

func NewRouteMapAssociationsDataSource() datasource.DataSource {
	return &routeMapAssociationsDataSource{}
}

type routeMapAssociationsDataSource struct {
	fwadapt.DataSourceBase
}

type routeMapAssociationsModel struct {
	Id            types.String                    `tfsdk:"id"`
	Ids           types.List                      `tfsdk:"ids"`
	EcrId         types.String                    `tfsdk:"ecr_id"`
	RouteMapId    types.String                    `tfsdk:"route_map_id"`
	AssociationId types.String                    `tfsdk:"association_id"`
	Status        types.String                    `tfsdk:"status"`
	Associations  []routeMapAssociationsItemModel `tfsdk:"associations"`
}

type routeMapAssociationsItemModel struct {
	Id            types.String `tfsdk:"id"`
	EcrId         types.String `tfsdk:"ecr_id"`
	AssociationId types.String `tfsdk:"association_id"`
	RouteMapId    types.String `tfsdk:"route_map_id"`
	RegionIdList  types.Set    `tfsdk:"region_id_list"`
	Status        types.String `tfsdk:"status"`
}

var routeMapAssociationsItemObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":             types.StringType,
	"ecr_id":         types.StringType,
	"association_id": types.StringType,
	"route_map_id":   types.StringType,
	"region_id_list": types.SetType{ElemType: types.StringType},
	"status":         types.StringType,
}}

func (d *routeMapAssociationsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = routeMapAssociationsTypeName
}

func (d *routeMapAssociationsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Express Connect Router route map associations.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the returned associations so that it stays stable while the result set is unchanged.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of route map association IDs to filter results. Each ID is formatted as `<ecr_id>:<association_id>`.",
			},
			"ecr_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the Express Connect Router. The value is sent to the server as the `EcrId` filter, which `ListRouteMapAssociations` requires.",
			},
			"route_map_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the route map. The value is sent to the server as the `RouteMapId` filter.",
			},
			"association_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the route map association. The value is sent to the server as the `AssociationId` filter.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The status of the route map association to filter. The filter is applied on the provider side after all pages are read.",
			},
			"associations": schema.ListAttribute{
				Computed:    true,
				ElementType: routeMapAssociationsItemObjectType,
				Description: "A list of route map associations that match the configured filters. The attributes match the `alicloud_express_connect_router_route_map_association` resource.",
			},
		},
	}
}

func (d *routeMapAssociationsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model routeMapAssociationsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	idFilter := make(map[string]struct{})
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		for i, e := range model.Ids.Elements() {
			s, ok := e.(types.String)
			if !ok || s.IsNull() || s.IsUnknown() {
				resp.Diagnostics.AddAttributeError(path.Root("ids"), fmt.Sprintf("Reading %s: validating ids", routeMapAssociationsTypeName), fmt.Sprintf("ids[%d] must be a known, non-null string", i))
				return
			}
			idFilter[s.ValueString()] = struct{}{}
		}
	}

	items, err := d.listAllRouteMapAssociations(ctx, &model)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", routeMapAssociationsTypeName, routeMapAssociationsAction),
			err.Error(),
		)
		return
	}

	statusFilter := ""
	if !model.Status.IsNull() && !model.Status.IsUnknown() {
		statusFilter = model.Status.ValueString()
	}

	ids := make([]string, 0, len(items))
	associations := make([]routeMapAssociationsItemModel, 0, len(items))
	for _, item := range items {
		ecrId, ecrIdOk := item["EcrId"].(string)
		associationId, associationIdOk := item["AssociationId"].(string)
		if !ecrIdOk || ecrId == "" || !associationIdOk || associationId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.RouteMapAssociationList", routeMapAssociationsTypeName),
				"every association must contain non-empty string EcrId and AssociationId fields",
			)
			return
		}
		id := fmt.Sprintf("%s:%s", ecrId, associationId)
		// EcrId is a request-side filter, so a response that ignores it would let
		// associations of another ECR through. Compare it locally as well.
		if v := routeMapAssociationsValue(model.EcrId); v != "" && ecrId != v {
			continue
		}
		if v := routeMapAssociationsValue(model.AssociationId); v != "" && associationId != v {
			continue
		}
		if v := routeMapAssociationsValue(model.RouteMapId); v != "" && routeMapAssociationsString(item, "RouteMapId") != v {
			continue
		}
		if len(idFilter) > 0 {
			if _, ok := idFilter[id]; !ok {
				continue
			}
		}
		if statusFilter != "" && routeMapAssociationsString(item, "Status") != statusFilter {
			continue
		}
		regionIdList, err := routeMapAssociationRegionSet(item["RegionIdList"])
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.RouteMapAssociationList", routeMapAssociationsTypeName),
				err.Error(),
			)
			return
		}
		ids = append(ids, id)
		associations = append(associations, routeMapAssociationsItemModel{
			Id:            types.StringValue(id),
			EcrId:         types.StringValue(ecrId),
			AssociationId: types.StringValue(associationId),
			RouteMapId:    types.StringValue(routeMapAssociationsString(item, "RouteMapId")),
			RegionIdList:  regionIdList,
			Status:        types.StringValue(routeMapAssociationsString(item, "Status")),
		})
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = idsList
	model.Associations = associations
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// listAllRouteMapAssociations reads every page of ListRouteMapAssociations,
// sending the configured server-side filters on every request and following
// NextToken until the endpoint reports no further page.
func (d *routeMapAssociationsDataSource) listAllRouteMapAssociations(ctx context.Context, model *routeMapAssociationsModel) ([]map[string]interface{}, error) {
	client := d.Meta()
	request := routeMapAssociationsRequest(model)
	return routeMapAssociationsCollectPages(routeMapAssociationsMaxPages, func(nextToken string) ([]map[string]interface{}, string, error) {
		pageRequest := make(map[string]interface{}, len(request)+1)
		for k, v := range request {
			pageRequest[k] = v
		}
		if nextToken != "" {
			pageRequest["NextToken"] = nextToken
		}
		return routeMapAssociationsFetchPage(ctx, client, pageRequest)
	})
}

// routeMapAssociationsFetchPage performs one paginated ListRouteMapAssociations
// call with the shared transient retry, validates the collection container and
// returns the page with its NextToken. A non-string NextToken is an error: the
// alternative is to read it as the end of the pages and return a partial list.
func routeMapAssociationsFetchPage(ctx context.Context, client *connectivity.AliyunClient, pageRequest map[string]interface{}) ([]map[string]interface{}, string, error) {
	response, err := helper.RetryRpcPost(ctx, routeMapAssociationsAction, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ExpressConnectRouter", "2023-09-01", routeMapAssociationsAction, map[string]interface{}{}, pageRequest)
	}, 5*time.Minute, func(rpcErr error) bool {
		return errs.IsExpectedErrors(rpcErr, routeMapAssociationTransientErrors) || helper.NeedRetry(rpcErr)
	})
	logs.AddDebug(routeMapAssociationsAction, response, pageRequest)
	if err != nil {
		return nil, "", errs.WrapErrorf(err, errs.DataDefaultErrorMsg, routeMapAssociationsTypeName, routeMapAssociationsAction, errs.AlibabaCloudSdkGoERROR)
	}

	items, err := routeMapAssociationsItems(response)
	if err != nil {
		return nil, "", err
	}
	next, err := routeMapAssociationsNextToken(response)
	if err != nil {
		return nil, "", err
	}
	return items, next, nil
}

// routeMapAssociationsNextToken reads the pagination token and rejects a
// non-string value instead of treating it as the final page.
func routeMapAssociationsNextToken(response map[string]interface{}) (string, error) {
	if response == nil {
		return "", nil
	}
	raw, ok := response["NextToken"]
	if !ok || raw == nil {
		return "", nil
	}
	token, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("unexpected %s NextToken type %T", routeMapAssociationsAction, raw)
	}
	return token, nil
}

// routeMapAssociationsRequest builds the request shared by every page. Only the
// documented server-side filters are sent; ids and status are applied by the
// caller, so a server that ignores a parameter cannot widen the result.
func routeMapAssociationsRequest(model *routeMapAssociationsModel) map[string]interface{} {
	request := map[string]interface{}{
		"MaxResults":  helper.PageSizeLarge,
		"ClientToken": helper.BuildClientToken(routeMapAssociationsAction),
	}
	if v := routeMapAssociationsValue(model.EcrId); v != "" {
		request["EcrId"] = v
	}
	if v := routeMapAssociationsValue(model.RouteMapId); v != "" {
		request["RouteMapId"] = v
	}
	if v := routeMapAssociationsValue(model.AssociationId); v != "" {
		request["AssociationId"] = v
	}
	return request
}

// routeMapAssociationsCollectPages walks the requested pages and rejects a
// pagination loop that never terminates instead of returning a partial list.
func routeMapAssociationsCollectPages(maxPages int, fetch func(nextToken string) ([]map[string]interface{}, string, error)) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	nextToken := ""
	for page := 1; page <= maxPages; page++ {
		pageItems, next, err := fetch(nextToken)
		if err != nil {
			return nil, err
		}
		items = append(items, pageItems...)
		if next == "" {
			return items, nil
		}
		nextToken = next
	}
	return nil, fmt.Errorf("%s returned a NextToken for %d consecutive pages, so pagination did not terminate; the result was not returned because it would be incomplete", routeMapAssociationsAction, maxPages)
}

// routeMapAssociationsItems validates the collection container. A malformed
// shape is an error rather than an empty result, so a contract drift cannot be
// read as "no associations".
func routeMapAssociationsItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return nil, fmt.Errorf("%s returned an empty response without $.RouteMapAssociationList", routeMapAssociationsAction)
	}
	raw, ok := response["RouteMapAssociationList"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("%s response is missing the RouteMapAssociationList container", routeMapAssociationsAction)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, errs.WrapErrorf(fmt.Errorf("unexpected %s response type %T for $.RouteMapAssociationList", routeMapAssociationsAction, raw), errs.FailedGetAttributeMsg, routeMapAssociationsAction, "$.RouteMapAssociationList", response)
	}
	for _, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok {
			return nil, errs.WrapErrorf(fmt.Errorf("unexpected %s element type %T in $.RouteMapAssociationList", routeMapAssociationsAction, v), errs.FailedGetAttributeMsg, routeMapAssociationsAction, "$.RouteMapAssociationList", response)
		}
		items = append(items, item)
	}
	return items, nil
}

func routeMapAssociationsString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

func routeMapAssociationsValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}
