package eflo

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	erRouteEntriesTypeName    = "alicloud_eflo_er_route_entries"
	erRouteEntriesAction      = "ListErRouteEntries"
	erRouteEntriesAPIProduct  = "eflo"
	erRouteEntriesAPIVersion  = "2022-05-30"
	erRouteEntriesDefaultSize = int64(50)
	// erRouteEntriesMaxPages bounds the PageNumber walk only when the response
	// carries no Total field. With an authoritative Total the walk is bounded by
	// the reported total instead; without it, the walk keeps requesting pages
	// until an empty page confirms the end, and hitting this cap means
	// pagination did not terminate, so the accumulated rows are not returned.
	erRouteEntriesMaxPages           = 1000
	erRouteEntriesDefaultReadTimeout = 5 * time.Minute
)

var (
	_ datasource.DataSource              = &erRouteEntriesDataSource{}
	_ datasource.DataSourceWithConfigure = &erRouteEntriesDataSource{}
)

func NewErRouteEntriesDataSource() datasource.DataSource {
	return &erRouteEntriesDataSource{}
}

type erRouteEntriesDataSource struct {
	fwadapt.DataSourceBase
}

type erRouteEntriesModel struct {
	Id                       types.String            `tfsdk:"id"`
	ErId                     types.String            `tfsdk:"er_id"`
	RouteType                types.String            `tfsdk:"route_type"`
	NextHopId                types.String            `tfsdk:"next_hop_id"`
	NextHopType              types.String            `tfsdk:"next_hop_type"`
	Status                   types.String            `tfsdk:"status"`
	DestinationCidrBlock     types.String            `tfsdk:"destination_cidr_block"`
	InstanceId               types.String            `tfsdk:"instance_id"`
	ResourceGroupId          types.String            `tfsdk:"resource_group_id"`
	IgnoreDetailedRouteEntry types.Bool              `tfsdk:"ignore_detailed_route_entry"`
	Ids                      types.List              `tfsdk:"ids"`
	PageNumber               types.Int64             `tfsdk:"page_number"`
	PageSize                 types.Int64             `tfsdk:"page_size"`
	OutputFile               types.String            `tfsdk:"output_file"`
	Entries                  []erRouteEntryItemModel `tfsdk:"entries"`
	Timeouts                 timeouts.Value          `tfsdk:"timeouts"`
}

type erRouteEntryItemModel struct {
	Id                   types.String `tfsdk:"id"`
	ErId                 types.String `tfsdk:"er_id"`
	ErRouteEntryId       types.String `tfsdk:"er_route_entry_id"`
	DestinationCidrBlock types.String `tfsdk:"destination_cidr_block"`
	NextHopType          types.String `tfsdk:"next_hop_type"`
	NextHopId            types.String `tfsdk:"next_hop_id"`
	RouteType            types.String `tfsdk:"route_type"`
	Status               types.String `tfsdk:"status"`
	GmtModified          types.String `tfsdk:"gmt_modified"`
	ResourceGroupId      types.String `tfsdk:"resource_group_id"`
	RegionId             types.String `tfsdk:"region_id"`
	TenantId             types.String `tfsdk:"tenant_id"`
	ResourceTenantId     types.String `tfsdk:"resource_tenant_id"`
}

var erRouteEntryObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                     types.StringType,
	"er_id":                  types.StringType,
	"er_route_entry_id":      types.StringType,
	"destination_cidr_block": types.StringType,
	"next_hop_type":          types.StringType,
	"next_hop_id":            types.StringType,
	"route_type":             types.StringType,
	"status":                 types.StringType,
	"gmt_modified":           types.StringType,
	"resource_group_id":      types.StringType,
	"region_id":              types.StringType,
	"tenant_id":              types.StringType,
	"resource_tenant_id":     types.StringType,
}}

func (d *erRouteEntriesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = erRouteEntriesTypeName
}

func (d *erRouteEntriesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Eflo ER route entries of the specified Lingjun HUB (ER).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the sorted returned route entry IDs so that it stays stable while the result set is unchanged.",
			},
			"er_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the Lingjun HUB (ER) whose route entries are queried. The value is sent to the server as the `ErId` filter, which `ListErRouteEntries` requires.",
			},
			"route_type": schema.StringAttribute{
				Optional:    true,
				Description: "The route type used to filter results, for example `VCC`. The value is sent to the server as the `RouteType` filter and is also applied on the provider side. An empty string applies no filter.",
			},
			"next_hop_id": schema.StringAttribute{
				Optional:    true,
				Description: "The next hop instance ID used to filter results, for example the ID of a Lingjun connection (VCC) or a Lingjun VPD. The value is sent to the server as the `NextHopId` filter and is also applied on the provider side. An empty string applies no filter.",
			},
			"next_hop_type": schema.StringAttribute{
				Optional:    true,
				Description: "The next hop instance type used to filter results, for example `VPD` or `VCC`. The value is sent to the server as the `NextHopType` filter and is also applied on the provider side. An empty string applies no filter.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The route entry status used to filter results. Valid values: `Synchronizing`, `Available`. The value is sent to the server as the `Status` filter and is also applied on the provider side. An empty string applies no filter.",
			},
			"destination_cidr_block": schema.StringAttribute{
				Optional:    true,
				Description: "The destination CIDR block used to filter results, for example `0.0.0.0/0`. The value is sent to the server as the `DestinationCidrBlock` filter and is also applied on the provider side. An empty string applies no filter.",
			},
			"instance_id": schema.StringAttribute{
				Optional:    true,
				Description: "The network instance ID used to filter results, for example the ID of a Lingjun connection (VCC) or another network instance attached to the ER. The value is sent to the server as the `InstanceId` filter. An empty string applies no filter.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The resource group ID used to filter results. The value is sent to the server as the `ResourceGroupId` filter and is also applied on the provider side against the returned entries. An empty string applies no filter.",
			},
			"ignore_detailed_route_entry": schema.BoolAttribute{
				Optional:    true,
				Description: "Specifies whether to ignore routes with a `/32` destination CIDR block. Defaults to `true`, which means the server filters out `/32` detailed routes. Set to `false` to include `/32` routes in the result.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of route entry IDs used to filter results. Each ID must be a non-empty string formatted as `<er_id>:<er_route_entry_id>`. When omitted or set to an empty list, no ID filter is applied; an empty string element is rejected. The attribute is also an output holding the IDs of the matched route entries in ascending order.",
			},
			"page_number": schema.Int64Attribute{
				Optional:    true,
				Description: "The page number to read from the server. When omitted, every page is read and the complete result is returned. When set, only that page is read.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"page_size": schema.Int64Attribute{
				Optional:    true,
				Description: "The number of records requested per page from the server. Defaults to `50`. Valid values: `1` and above. The server may return fewer records than requested on a page; pages are requested until the API reports all matching records have been collected or returns an empty page.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"entries": schema.ListAttribute{
				Computed:    true,
				ElementType: erRouteEntryObjectType,
				Description: "A list of route entries that match the configured filters, sorted by ID. Each element contains the fields returned by `ListErRouteEntries`.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx),
		},
	}
}

func (d *erRouteEntriesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
		} else {
			resp.Diagnostics.AddError("Invalid configuration", "The data source configuration contains unknown values. Apply the configuration after all input values are known.")
		}
		return
	}

	var model erRouteEntriesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	erId := erRouteEntriesStringValue(model.ErId)
	if erId == "" {
		resp.Diagnostics.AddAttributeError(path.Root("er_id"), "Invalid configuration", "er_id must be a non-empty string.")
		return
	}

	idFilter := make(map[string]struct{})
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		for i, e := range model.Ids.Elements() {
			s, ok := e.(types.String)
			if !ok || s.IsNull() || s.IsUnknown() || s.ValueString() == "" {
				resp.Diagnostics.AddAttributeError(path.Root("ids"), fmt.Sprintf("Reading %s: validating ids", erRouteEntriesTypeName), fmt.Sprintf("ids[%d] must be a known, non-null, non-empty string", i))
				return
			}
			idFilter[s.ValueString()] = struct{}{}
		}
	}

	readTimeout, diags := model.Timeouts.Read(ctx, erRouteEntriesDefaultReadTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	pageSize := erRouteEntriesDefaultSize
	if !model.PageSize.IsNull() && !model.PageSize.IsUnknown() {
		pageSize = model.PageSize.ValueInt64()
	}
	singlePage := false
	pageNumber := int64(1)
	if !model.PageNumber.IsNull() && !model.PageNumber.IsUnknown() {
		pageNumber = model.PageNumber.ValueInt64()
		singlePage = true
	}

	routeType := erRouteEntriesStringValue(model.RouteType)
	nextHopId := erRouteEntriesStringValue(model.NextHopId)
	nextHopType := erRouteEntriesStringValue(model.NextHopType)
	status := erRouteEntriesStringValue(model.Status)
	destinationCidrBlock := erRouteEntriesStringValue(model.DestinationCidrBlock)
	instanceId := erRouteEntriesStringValue(model.InstanceId)
	resourceGroupId := erRouteEntriesStringValue(model.ResourceGroupId)

	filters := map[string]interface{}{}
	for key, value := range map[string]string{
		"RouteType":            routeType,
		"NextHopId":            nextHopId,
		"NextHopType":          nextHopType,
		"Status":               status,
		"DestinationCidrBlock": destinationCidrBlock,
		"InstanceId":           instanceId,
		"ResourceGroupId":      resourceGroupId,
	} {
		if value != "" {
			filters[key] = value
		}
	}
	if !model.IgnoreDetailedRouteEntry.IsNull() && !model.IgnoreDetailedRouteEntry.IsUnknown() {
		filters["IgnoreDetailedRouteEntry"] = model.IgnoreDetailedRouteEntry.ValueBool()
	}

	client := d.Meta()
	if client == nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: calling %s", erRouteEntriesTypeName, erRouteEntriesAction), "the provider client is not configured")
		return
	}

	items, err := erRouteEntriesList(opCtx, client, erId, filters, pageNumber, pageSize, singlePage, deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: calling %s", erRouteEntriesTypeName, erRouteEntriesAction), err.Error())
		return
	}

	type erRouteEntriesMatched struct {
		id    string
		entry erRouteEntryItemModel
		raw   map[string]interface{}
	}
	matched := make([]erRouteEntriesMatched, 0, len(items))
	for _, item := range items {
		itemErId := erRouteEntriesAPIField(item, "ErId")
		if itemErId == "" {
			itemErId = erId
		}
		// ErId is a request-side filter, so a response that ignores it must not
		// let route entries of another ER through.
		if itemErId != erId {
			continue
		}
		entryId := erRouteEntriesAPIField(item, "ErRouteEntryId")
		if entryId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping route entries", erRouteEntriesTypeName),
				fmt.Sprintf("%s returned a route entry without ErRouteEntryId, so the result cannot be identified safely", erRouteEntriesAction),
			)
			return
		}
		id := fmt.Sprintf("%s:%s", itemErId, entryId)
		if routeType != "" && erRouteEntriesAPIField(item, "RouteType") != routeType {
			continue
		}
		if nextHopId != "" && erRouteEntriesAPIField(item, "NextHopId") != nextHopId {
			continue
		}
		if nextHopType != "" && erRouteEntriesAPIField(item, "NextHopType") != nextHopType {
			continue
		}
		if status != "" && erRouteEntriesAPIField(item, "Status") != status {
			continue
		}
		if destinationCidrBlock != "" && erRouteEntriesAPIField(item, "DestinationCidrBlock") != destinationCidrBlock {
			continue
		}
		// InstanceId has no documented response-side counterpart, so it stays a
		// server-side filter; ResourceGroupId is returned per entry and can be
		// re-checked locally like the other echoed filters.
		if resourceGroupId != "" && erRouteEntriesAPIField(item, "ResourceGroupId") != resourceGroupId {
			continue
		}
		if len(idFilter) > 0 {
			if _, ok := idFilter[id]; !ok {
				continue
			}
		}
		matched = append(matched, erRouteEntriesMatched{
			id: id,
			entry: erRouteEntryItemModel{
				Id:                   types.StringValue(id),
				ErId:                 types.StringValue(itemErId),
				ErRouteEntryId:       types.StringValue(entryId),
				DestinationCidrBlock: erRouteEntriesAPIString(item, "DestinationCidrBlock"),
				NextHopType:          erRouteEntriesAPIString(item, "NextHopType"),
				NextHopId:            erRouteEntriesAPIString(item, "NextHopId"),
				RouteType:            erRouteEntriesAPIString(item, "RouteType"),
				Status:               erRouteEntriesAPIString(item, "Status"),
				GmtModified:          erRouteEntriesAPIString(item, "GmtModified"),
				ResourceGroupId:      erRouteEntriesAPIString(item, "ResourceGroupId"),
				RegionId:             erRouteEntriesAPIString(item, "RegionId"),
				TenantId:             erRouteEntriesAPIString(item, "TenantId"),
				ResourceTenantId:     erRouteEntriesAPIString(item, "ResourceTenantId"),
			},
			raw: map[string]interface{}{
				"id":                     id,
				"er_id":                  itemErId,
				"er_route_entry_id":      entryId,
				"destination_cidr_block": erRouteEntriesAPIField(item, "DestinationCidrBlock"),
				"next_hop_type":          erRouteEntriesAPIField(item, "NextHopType"),
				"next_hop_id":            erRouteEntriesAPIField(item, "NextHopId"),
				"route_type":             erRouteEntriesAPIField(item, "RouteType"),
				"status":                 erRouteEntriesAPIField(item, "Status"),
				"gmt_modified":           erRouteEntriesAPIField(item, "GmtModified"),
				"resource_group_id":      erRouteEntriesAPIField(item, "ResourceGroupId"),
				"region_id":              erRouteEntriesAPIField(item, "RegionId"),
				"tenant_id":              erRouteEntriesAPIField(item, "TenantId"),
				"resource_tenant_id":     erRouteEntriesAPIField(item, "ResourceTenantId"),
			},
		})
	}

	// The server does not guarantee a stable entry order across pages or calls.
	// Sorting by the composite ID keeps ids, entries, output_file and the
	// derived data source ID deterministic for the same result set.
	sort.SliceStable(matched, func(i, j int) bool { return matched[i].id < matched[j].id })
	ids := make([]string, 0, len(matched))
	entries := make([]erRouteEntryItemModel, 0, len(matched))
	entryMaps := make([]map[string]interface{}, 0, len(matched))
	for _, m := range matched {
		ids = append(ids, m.id)
		entries = append(entries, m.entry)
		entryMaps = append(entryMaps, m.raw)
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := helper.DataResourceWriteOutputFile(model.OutputFile, entryMaps); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", erRouteEntriesTypeName),
			err.Error(),
		)
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = idsList
	model.Entries = entries
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// erRouteEntriesList reads the requested page or walks every page of
// ListErRouteEntries. Each page goes through helper.RetryWithPolicy with the
// context-bound single-attempt transport, so throttling and transient errors
// use the shared read budget instead of a second SDK retry layer. When the
// response carries a Total, the total is authoritative: a walk stops once the
// reported total is collected. Without a Total, a short page is not proof of
// the last page: the walk keeps requesting pages until an empty page confirms
// the end. A repeated page, a page cap or a context deadline errors out instead
// of returning a partial result.
func erRouteEntriesList(ctx context.Context, client *tfclient.AliyunClient, erId string, filters map[string]interface{}, pageNumber, pageSize int64, singlePage bool, deadline time.Time) ([]map[string]interface{}, error) {
	if singlePage {
		items, _, _, err := erRouteEntriesFetchPage(ctx, client, erId, filters, pageNumber, pageSize, deadline)
		return items, err
	}

	items := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	totalKnown := false
	var total int64
	for page := int64(1); ; page++ {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("reading %s: the %s walk stopped before page %d with %d entries collected: %w", erRouteEntriesTypeName, erRouteEntriesAction, page, len(items), err)
		}
		if totalKnown {
			// Every non-final page that passes the progress check adds at least
			// one unique entry, so an authoritative Total cannot need more than
			// Total+1 pages; an endpoint that keeps returning new entries past
			// its reported Total is a contract drift rather than a page budget.
			if page > total+1 {
				return nil, fmt.Errorf("reading %s: %s reported Total=%d but still returned new route entries after %d pages; the result was not returned because the reported total cannot be reconciled", erRouteEntriesTypeName, erRouteEntriesAction, total, page-1)
			}
		} else if page > erRouteEntriesMaxPages {
			return nil, fmt.Errorf("reading %s: %s returned %d consecutive pages (PageSize=%d) without a Total field, so pagination did not terminate; the result was not returned because it would be incomplete", erRouteEntriesTypeName, erRouteEntriesAction, erRouteEntriesMaxPages, pageSize)
		}
		pageItems, pageTotal, hasTotal, err := erRouteEntriesFetchPage(ctx, client, erId, filters, page, pageSize, deadline)
		if err != nil {
			return nil, err
		}
		if hasTotal {
			totalKnown = true
			total = pageTotal
		}
		if len(pageItems) == 0 {
			if totalKnown && int64(len(items)) < total {
				return nil, fmt.Errorf("reading %s: %s page %d returned no route entries while %d of %d are collected", erRouteEntriesTypeName, erRouteEntriesAction, page, len(items), total)
			}
			return items, nil
		}
		added := 0
		for _, item := range pageItems {
			entryId := erRouteEntriesAPIField(item, "ErRouteEntryId")
			if entryId == "" {
				return nil, fmt.Errorf("reading %s: %s returned a route entry without ErRouteEntryId, so the result cannot be identified safely", erRouteEntriesTypeName, erRouteEntriesAction)
			}
			itemErId := erRouteEntriesAPIField(item, "ErId")
			if itemErId == "" {
				itemErId = erId
			}
			key := itemErId + "\x00" + entryId
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			items = append(items, item)
			added++
		}
		if totalKnown {
			if int64(len(items)) >= total {
				return items, nil
			}
			if added == 0 {
				return nil, fmt.Errorf("reading %s: %s returned a page without new route entries although %d of %d were collected; the server did not advance the pagination", erRouteEntriesTypeName, erRouteEntriesAction, len(items), total)
			}
			continue
		}
		// Without an authoritative Total, only an empty page above confirms the
		// end of the walk; a short page may still be followed by more entries.
		if added == 0 {
			return nil, fmt.Errorf("reading %s: %s returned a non-empty page without new route entries after %d entries were collected; the server did not advance the pagination", erRouteEntriesTypeName, erRouteEntriesAction, len(items))
		}
	}
}

func erRouteEntriesFetchPage(ctx context.Context, client *tfclient.AliyunClient, erId string, filters map[string]interface{}, pageNumber, pageSize int64, deadline time.Time) ([]map[string]interface{}, int64, bool, error) {
	request := make(map[string]interface{}, len(filters)+5)
	for key, value := range filters {
		request[key] = value
	}
	request["RegionId"] = client.RegionId
	request["ErId"] = erId
	request["EnablePage"] = true
	request["PageNumber"] = pageNumber
	request["PageSize"] = pageSize

	response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, erRouteEntriesAPIProduct, erRouteEntriesAPIVersion, erRouteEntriesAction, nil, request)
	})
	logs.AddDebug(erRouteEntriesAction, tfclient.RedactLogValue(response), tfclient.RedactLogValue(request))
	if err != nil {
		return nil, 0, false, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, erRouteEntriesTypeName, erRouteEntriesAction, errs.AlibabaCloudSdkGoERROR)
	}
	return erRouteEntriesParsePage(response)
}

// erRouteEntriesParsePage reads the Content object of one ListErRouteEntries
// response. A missing Content object or a non-array Data field is a contract
// drift error; an absent Data or Total field is tolerated (empty page, no
// authoritative total) so an empty result does not fail the data source.
func erRouteEntriesParsePage(response map[string]interface{}) ([]map[string]interface{}, int64, bool, error) {
	if response == nil {
		return nil, 0, false, fmt.Errorf("%s returned an empty response", erRouteEntriesAction)
	}
	rawContent, ok := response["Content"]
	if !ok || rawContent == nil {
		return nil, 0, false, fmt.Errorf("%s response does not contain Content", erRouteEntriesAction)
	}
	content, ok := rawContent.(map[string]interface{})
	if !ok {
		return nil, 0, false, fmt.Errorf("%s response Content has unexpected type %T", erRouteEntriesAction, rawContent)
	}

	items := make([]map[string]interface{}, 0)
	rawData, ok := content["Data"]
	if ok && rawData != nil {
		list, ok := rawData.([]interface{})
		if !ok {
			return nil, 0, false, fmt.Errorf("%s response Content.Data has unexpected type %T", erRouteEntriesAction, rawData)
		}
		for i, value := range list {
			item, ok := value.(map[string]interface{})
			if !ok {
				return nil, 0, false, fmt.Errorf("%s response Content.Data[%d] has unexpected type %T", erRouteEntriesAction, i, value)
			}
			items = append(items, item)
		}
	}

	rawTotal, ok := content["Total"]
	if !ok || rawTotal == nil {
		return items, 0, false, nil
	}
	total, err := erRouteEntriesInt64(rawTotal)
	if err != nil || total < 0 {
		return nil, 0, false, fmt.Errorf("%s response Content.Total is invalid: %v", erRouteEntriesAction, rawTotal)
	}
	return items, total, true, nil
}

func erRouteEntriesInt64(value interface{}) (int64, error) {
	switch v := value.(type) {
	case float64:
		if math.Trunc(v) == v && v >= math.MinInt64 && v < math.MaxInt64 {
			return int64(v), nil
		}
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n, nil
		}
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n, nil
		}
	}
	return 0, fmt.Errorf("value %v (type %T) is not an integer", value, value)
}

func erRouteEntriesStringValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func erRouteEntriesAPIField(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

func erRouteEntriesAPIString(item map[string]interface{}, key string) types.String {
	if v, ok := item[key].(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}
