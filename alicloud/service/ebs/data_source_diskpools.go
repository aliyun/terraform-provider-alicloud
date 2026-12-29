package ebs

import (
	"context"
	"fmt"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	diskPoolsDataSourceTypeName = "alicloud_ebs_disk_pools"
	diskPoolsDataSourceAction   = "ListDiskPools"
	// diskPoolsMaxPages bounds the PageNumber loop. Reaching the cap means the
	// endpoint ignored PageNumber; returning the accumulated rows would silently
	// be a partial result.
	diskPoolsMaxPages = 1000
	// diskPoolIdsChunkSize is the maximum number of DiskPoolIds a single
	// ListDiskPools request accepts. A larger ids filter is split into chunks
	// of this size and the per-request results are merged; sending the whole
	// list would violate the contract limit, and the server silently drops the
	// ids past the limit instead of erroring (formal review F-11).
	diskPoolIdsChunkSize = 100
)

var (
	_ datasource.DataSource              = &diskPoolsDataSource{}
	_ datasource.DataSourceWithConfigure = &diskPoolsDataSource{}
)

func NewDiskPoolsDataSource() datasource.DataSource {
	return &diskPoolsDataSource{}
}

type diskPoolsDataSource struct {
	fwadapt.DataSourceBase
}

type diskPoolsDataSourceModel struct {
	Id           types.String        `tfsdk:"id"`
	Ids          types.List          `tfsdk:"ids"`
	RegionId     types.String        `tfsdk:"region_id"`
	ZoneId       types.String        `tfsdk:"zone_id"`
	DiskPoolName types.String        `tfsdk:"disk_pool_name"`
	Status       types.String        `tfsdk:"status"`
	Pools        []diskPoolItemModel `tfsdk:"pools"`
}

// diskPoolItemModel keeps only the attributes the ListDiskPools contract
// actually returns; fields the list API does not define are not exposed
// (QA V-09).
type diskPoolItemModel struct {
	Id                         types.String  `tfsdk:"id"`
	DiskPoolId                 types.String  `tfsdk:"disk_pool_id"`
	RegionId                   types.String  `tfsdk:"region_id"`
	ZoneId                     types.String  `tfsdk:"zone_id"`
	CapacityGb                 types.Int64   `tfsdk:"capacity_gb"`
	Type                       types.String  `tfsdk:"type"`
	DiskPoolName               types.String  `tfsdk:"disk_pool_name"`
	EnableAutoExpand           types.Bool    `tfsdk:"enable_auto_expand"`
	ExpandTargetThreshold      types.Float64 `tfsdk:"expand_target_threshold"`
	ExpandTriggerFreeThreshold types.Float64 `tfsdk:"expand_trigger_free_threshold"`
	Status                     types.String  `tfsdk:"status"`
}

var diskPoolItemObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                            types.StringType,
	"disk_pool_id":                  types.StringType,
	"region_id":                     types.StringType,
	"zone_id":                       types.StringType,
	"capacity_gb":                   types.Int64Type,
	"type":                          types.StringType,
	"disk_pool_name":                types.StringType,
	"enable_auto_expand":            types.BoolType,
	"expand_target_threshold":       types.Float64Type,
	"expand_trigger_free_threshold": types.Float64Type,
	"status":                        types.StringType,
}}

func (d *diskPoolsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = diskPoolsDataSourceTypeName
}

func (d *diskPoolsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Agentic DiskPools.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the returned DiskPool IDs so that it stays stable while the result set is unchanged.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of DiskPool IDs to filter results.",
			},
			"region_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The region ID of the DiskPools. It must match the region configured on the provider; a mismatch is rejected because the requests are signed and routed for the provider region. If not set, the region configured on the provider is used.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"zone_id": schema.StringAttribute{
				Optional:    true,
				Description: "The zone ID used to filter DiskPools.",
			},
			"disk_pool_name": schema.StringAttribute{
				Optional:    true,
				Description: "The DiskPool name used to filter results.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The DiskPool status used to filter results. Valid values: `Creating`, `Running` and `Deleting`.",
				Validators: []validator.String{
					stringvalidator.OneOf(diskPoolStatusCreating, diskPoolStatusRunning, diskPoolStatusDeleting),
				},
			},
			"pools": schema.ListAttribute{
				Computed:    true,
				ElementType: diskPoolItemObjectType,
				Description: "A list of DiskPools that match the configured filters. The attributes match the `alicloud_ebs_disk_pool` resource.",
			},
		},
	}
}

func (d *diskPoolsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model diskPoolsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	regionId := diskPoolRegion(model.RegionId, d.Meta().RegionId)
	// The request is signed and routed for the provider region, so a
	// configured region_id pointing elsewhere cannot be honored and is
	// rejected instead of silently listing the provider region (QA V-02).
	if region := diskPoolStringValue(model.RegionId); region != "" && region != d.Meta().RegionId {
		resp.Diagnostics.AddAttributeError(path.Root("region_id"),
			fmt.Sprintf("Reading %s: region must match the provider region", diskPoolsDataSourceTypeName),
			diskPoolRegionMismatchMessage(region, d.Meta().RegionId))
		return
	}

	idFilter := make(map[string]struct{})
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		for i, e := range model.Ids.Elements() {
			s, ok := e.(types.String)
			if !ok || s.IsNull() || s.IsUnknown() {
				resp.Diagnostics.AddAttributeError(path.Root("ids"), fmt.Sprintf("Reading %s: validating ids", diskPoolsDataSourceTypeName), fmt.Sprintf("ids[%d] must be a known, non-null string", i))
				return
			}
			idFilter[s.ValueString()] = struct{}{}
		}
	}

	items, err := d.listAllDiskPools(ctx, &model, regionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", diskPoolsDataSourceTypeName, diskPoolsDataSourceAction),
			err.Error(),
		)
		return
	}

	zoneFilter := diskPoolStringValue(model.ZoneId)
	nameFilter := diskPoolStringValue(model.DiskPoolName)
	statusFilter := diskPoolStringValue(model.Status)

	ids := make([]string, 0, len(items))
	pools := make([]diskPoolItemModel, 0, len(items))
	for _, item := range items {
		diskPoolId, ok := diskPoolStringFrom(item, "DiskPoolId")
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.DiskPools", diskPoolsDataSourceTypeName),
				"every DiskPool must contain a non-empty string DiskPoolId field",
			)
			return
		}
		if len(idFilter) > 0 {
			if _, ok := idFilter[diskPoolId]; !ok {
				continue
			}
		}
		if v, _ := diskPoolStringFrom(item, "ZoneId"); zoneFilter != "" && v != zoneFilter {
			continue
		}
		if v, _ := diskPoolStringFrom(item, "DiskPoolName"); nameFilter != "" && v != nameFilter {
			continue
		}
		if v, _ := diskPoolStringFrom(item, "Status"); statusFilter != "" && v != statusFilter {
			continue
		}
		pool, itemDiagnostics := diskPoolItemFromObject(ctx, item, regionId)
		if itemDiagnostics.HasError() {
			resp.Diagnostics.Append(itemDiagnostics...)
			return
		}
		ids = append(ids, diskPoolId)
		pools = append(pools, pool)
	}

	// ids always reports the matched set, so a configured ids filter that the
	// server ignored is narrowed by the client-side comparison and the state
	// reflects what was actually matched (QA V-12).
	idsList, idsDiagnostics := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(idsDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Ids = idsList

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.RegionId = types.StringValue(regionId)
	model.Pools = pools
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// diskPoolIdChunks splits the ids filter into ListDiskPools batches. The
// contract caps a single request's DiskPoolIds at diskPoolIdsChunkSize entries
// and the server silently drops the ids past the cap instead of rejecting the
// request, so a longer filter is split into batches of at most
// diskPoolIdsChunkSize ids and the per-batch results are merged by the caller.
// An empty filter returns a single nil batch meaning "one pass without the
// DiskPoolIds parameter" (formal review F-11).
func diskPoolIdChunks(ids []interface{}) [][]interface{} {
	if len(ids) == 0 {
		return [][]interface{}{nil}
	}
	chunks := make([][]interface{}, 0, (len(ids)+diskPoolIdsChunkSize-1)/diskPoolIdsChunkSize)
	for start := 0; start < len(ids); start += diskPoolIdsChunkSize {
		end := start + diskPoolIdsChunkSize
		if end > len(ids) {
			end = len(ids)
		}
		chunk := make([]interface{}, end-start)
		copy(chunk, ids[start:end])
		chunks = append(chunks, chunk)
	}
	return chunks
}

// listAllDiskPools reads every page of ListDiskPools, sending the configured
// server-side filters on every request. The ids filter is chunked so each
// request carries at most diskPoolIdsChunkSize ids; the per-chunk results are
// merged and deduplicated (formal review F-11).
func (d *diskPoolsDataSource) listAllDiskPools(ctx context.Context, model *diskPoolsDataSourceModel, regionId string) ([]map[string]interface{}, error) {
	filters := map[string]interface{}{
		"RegionId": regionId,
		"PageSize": helper.PageSizeLarge,
	}
	if v := diskPoolStringValue(model.Status); v != "" {
		filters["Status"] = []interface{}{v}
	}
	if v := diskPoolStringValue(model.ZoneId); v != "" {
		filters["ZoneId"] = v
	}
	if v := diskPoolStringValue(model.DiskPoolName); v != "" {
		filters["DiskPoolName"] = v
	}

	// idChunks holds the DiskPoolIds batches to request. An unset ids filter
	// is a single pass without the parameter; a configured one is split into
	// batches of at most diskPoolIdsChunkSize ids because the server silently
	// drops the ids past that limit instead of rejecting the request (formal
	// review F-11).
	var diskPoolIds []interface{}
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		diskPoolIds = make([]interface{}, 0, len(model.Ids.Elements()))
		for _, e := range model.Ids.Elements() {
			if s, ok := e.(types.String); ok {
				diskPoolIds = append(diskPoolIds, s.ValueString())
			}
		}
	}
	// The user's ids are deduplicated before chunking: the server matches
	// DiskPoolIds by value, so a repeated id would only resend an
	// already-fetched row (and a duplicate inside one chunk would otherwise be
	// misreported as a server paging duplicate). The deduplicated filter is
	// what gets split into batches (AI review 269582256).
	uniqueIds := make([]interface{}, 0, len(diskPoolIds))
	uniqueIdsSeen := make(map[string]struct{}, len(diskPoolIds))
	for _, id := range diskPoolIds {
		if s, ok := id.(string); ok {
			if _, dup := uniqueIdsSeen[s]; dup {
				continue
			}
			uniqueIdsSeen[s] = struct{}{}
		}
		uniqueIds = append(uniqueIds, id)
	}
	idChunks := diskPoolIdChunks(uniqueIds)

	items := make([]map[string]interface{}, 0)
	// Two duplicate guards apply, with different meanings. mergedSeen
	// deduplicates the merged result across chunks: the server can repeat a
	// row across batches (an id that matches more than one chunk's filter, or
	// a row moving between scans), and the caller-facing contract above merges
	// and deduplicates, so a cross-chunk repeat is skipped instead of
	// duplicated or errored. chunkSeen, fresh for every chunk, guards one
	// chunk's own pages: the server repeating a row within a single paged
	// scan means that scan's paging is unreliable and its result would be
	// incomplete, so it is reported as an error (AI review 269582256, formal
	// review F-13).
	mergedSeen := make(map[string]struct{})
	for _, chunk := range idChunks {
		request := make(map[string]interface{}, len(filters)+1)
		for key, value := range filters {
			request[key] = value
		}
		if chunk != nil {
			request["DiskPoolIds"] = chunk
		}
		chunkSeen := make(map[string]struct{})
		chunkItems, err := d.pageDiskPools(ctx, request, chunkSeen)
		if err != nil {
			return nil, err
		}
		for _, item := range chunkItems {
			diskPoolId, _ := diskPoolStringFrom(item, "DiskPoolId")
			if _, dup := mergedSeen[diskPoolId]; dup {
				continue
			}
			mergedSeen[diskPoolId] = struct{}{}
			items = append(items, item)
		}
	}
	return items, nil
}

// pageDiskPools reads every page of ListDiskPools for one fixed filter set,
// appending the collected rows to items via the per-chunk seen map so rows
// the server repeats within this chunk's pages are reported instead of
// duplicated; rows repeated across chunks are the caller's merge concern
// (formal review F-13, AI review 269582256).
func (d *diskPoolsDataSource) pageDiskPools(ctx context.Context, baseRequest map[string]interface{}, seen map[string]struct{}) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	// previousPageFirstId tracks the first DiskPoolId of the previous page. The
	// live ListDiskPools clamps an out-of-range PageNumber to the last page
	// instead of returning an empty page — TotalCount=4 with PageSize=2 and
	// PageNumber=3 repeats page 2 (request id
	// 01A298AA-9278-539E-BC3F-BE37E18C1CC5), and a single-page account repeats
	// page 1 for PageNumber=2 (request id 01A298AA-1D31-54BD-928A-B50DC1BDBAF3)
	// — so a page whose first DiskPoolId repeats the previous page's first
	// DiskPoolId is that clamped last page, not new data: the loop stops there
	// and discards the page. A server that truly ignored PageNumber and kept
	// returning the first page is still caught after the loop, because the
	// collected rows would then fall short of the reported TotalCount (QA
	// V-13).
	previousPageFirstId := ""
	// totalCount is the last TotalCount the server reported; totalCountKnown
	// distinguishes an unreported TotalCount from a reported zero (formal
	// review F-17).
	var totalCount int64
	totalCountKnown := false
	for pageNumber := 1; ; pageNumber++ {
		if pageNumber > diskPoolsMaxPages {
			return nil, fmt.Errorf("%s did not terminate after %d pages, so the result was not returned because it would be incomplete", diskPoolsDataSourceAction, diskPoolsMaxPages)
		}
		request := make(map[string]interface{}, len(baseRequest)+1)
		for key, value := range baseRequest {
			request[key] = value
		}
		request["PageNumber"] = pageNumber

		response, err := NewEbsService(d.Meta()).ListDiskPools(ctx, request, diskPoolServiceTimeout)
		if err != nil {
			return nil, err
		}
		// A 200 response whose DiskPools payload is missing or null is an
		// abnormal response instead of an authoritative empty result, matching
		// the GetDiskPool convention for a missing modeled payload; freezing it
		// into a zero-result state would keep reporting an empty list on every
		// later read (formal review F-18).
		rawPools, present := response["DiskPools"]
		if !present || rawPools == nil {
			return nil, fmt.Errorf("%s returned a response without the DiskPools payload, so it was treated as an abnormal response instead of an empty result", diskPoolsDataSourceAction)
		}
		pageItems, ok := rawPools.([]interface{})
		if !ok {
			return nil, fmt.Errorf("unexpected %s response type %T for $.DiskPools", diskPoolsDataSourceAction, rawPools)
		}
		if len(pageItems) > 0 {
			first, ok := pageItems[0].(map[string]interface{})
			if ok {
				firstId, _ := diskPoolStringFrom(first, "DiskPoolId")
				if firstId != "" && firstId == previousPageFirstId {
					// The page repeats the previous page's first DiskPool. When
					// the collected rows already cover the reported TotalCount,
					// this is the server clamping the out-of-range PageNumber to
					// the last page and repeating it; the page is only discarded
					// after every row on it is confirmed already collected — a
					// repeated last page carrying a new id is an incomplete
					// result, not a clamp. Without that confirmation — TotalCount
					// unreported, or the rows still short of it — the repeat may
					// equally be a server that ignored PageNumber or shifted its
					// pages mid-scan, so it is an error instead of a silent break.
					if totalCountKnown && int64(len(items)) >= totalCount {
						if err := diskPoolClampedPageCollected(pageItems, seen, pageNumber); err != nil {
							return nil, err
						}
						break
					}
					return nil, fmt.Errorf("%s returned the same first DiskPool %q on pages %d and %d before the collected %d rows covered the reported TotalCount (known: %v, value: %d), so the result was not returned because it would be incomplete", diskPoolsDataSourceAction, firstId, pageNumber-1, pageNumber, len(items), totalCountKnown, totalCount)
				}
				previousPageFirstId = firstId
			}
		}
		for _, raw := range pageItems {
			item, ok := raw.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("unexpected %s element type %T in $.DiskPools", diskPoolsDataSourceAction, raw)
			}
			diskPoolId, ok := diskPoolStringFrom(item, "DiskPoolId")
			if !ok {
				return nil, fmt.Errorf("unexpected %s element without a non-empty string DiskPoolId in $.DiskPools", diskPoolsDataSourceAction)
			}
			if _, dup := seen[diskPoolId]; dup {
				return nil, fmt.Errorf("%s returned DiskPool %q more than once, so the result was not returned because it would be incomplete", diskPoolsDataSourceAction, diskPoolId)
			}
			seen[diskPoolId] = struct{}{}
			items = append(items, item)
		}
		if len(pageItems) == 0 {
			break
		}
		if rawTotal, ok := response["TotalCount"]; ok && rawTotal != nil {
			parsed, parseErr := diskPoolInt64(rawTotal)
			if parseErr != nil {
				// A TotalCount that fails to parse is an error instead of a
				// silent zero, which would keep looping to the page cap
				// (QA V-05, AI review 269439793).
				return nil, fmt.Errorf("$.TotalCount: %s", parseErr)
			}
			totalCount = parsed
			totalCountKnown = true
		}
		// The loop only ends on an empty page instead of stopping once the
		// accumulated rows reach TotalCount: TotalCount is a completeness
		// signal, not a truncation point, so a TotalCount that under-reports
		// does not silently drop the remaining rows (formal review F-17).
	}
	// The accumulated rows are checked against the last reported TotalCount:
	// fewer rows than TotalCount after paging ended (an empty page or a
	// clamped repeat of the last page) means the paging ended early, and
	// returning the partial result as success would silently miss DiskPools
	// from the state (formal review F-17). This is also the backstop for a
	// server that ignores PageNumber outright and keeps returning the first
	// page: the clamped-repeat termination would stop after one page, and the
	// collected rows would fall short of the reported TotalCount.
	if totalCountKnown && int64(len(items)) < totalCount {
		return nil, fmt.Errorf("%s stopped paging after %d DiskPools while TotalCount reported %d, so the result was not returned because it would be incomplete", diskPoolsDataSourceAction, len(items), totalCount)
	}
	return items, nil
}

// diskPoolClampedPageCollected confirms every row of a repeated last page was
// already collected before the page is discarded; a row with a new or
// unreadable id means the repeated page is not a clamp and the result would be
// incomplete.
func diskPoolClampedPageCollected(pageItems []interface{}, seen map[string]struct{}, pageNumber int) error {
	for _, raw := range pageItems {
		item, ok := raw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("unexpected %s element type %T in $.DiskPools on the clamped repeat of page %d", diskPoolsDataSourceAction, raw, pageNumber)
		}
		diskPoolId, ok := diskPoolStringFrom(item, "DiskPoolId")
		if !ok {
			return fmt.Errorf("unexpected %s element without a non-empty string DiskPoolId in $.DiskPools on the clamped repeat of page %d", diskPoolsDataSourceAction, pageNumber)
		}
		if _, collected := seen[diskPoolId]; !collected {
			return fmt.Errorf("%s returned DiskPool %q on the clamped repeat of page %d that was not collected before, so the result was not returned because it would be incomplete", diskPoolsDataSourceAction, diskPoolId, pageNumber)
		}
	}
	return nil
}

// diskPoolItemFromObject maps one ListDiskPools row. Fields that are present
// but fail to parse are reported as errors instead of being replaced by zero
// values, and a missing field stays null (QA V-05). regionId backfills
// region_id for rows the API returns without a RegionId, the same fallback
// the resource read applies (formal review F-13).
func diskPoolItemFromObject(ctx context.Context, object map[string]interface{}, regionId string) (diskPoolItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	diskPoolId, _ := diskPoolStringFrom(object, "DiskPoolId")
	item := diskPoolItemModel{
		Id:                         types.StringValue(diskPoolId),
		DiskPoolId:                 types.StringValue(diskPoolId),
		RegionId:                   diskPoolString(object, "RegionId"),
		ZoneId:                     diskPoolString(object, "ZoneId"),
		Type:                       diskPoolString(object, "Type"),
		DiskPoolName:               diskPoolString(object, "DiskPoolName"),
		Status:                     diskPoolString(object, "Status"),
		CapacityGb:                 types.Int64Null(),
		EnableAutoExpand:           types.BoolNull(),
		ExpandTargetThreshold:      types.Float64Null(),
		ExpandTriggerFreeThreshold: types.Float64Null(),
	}
	if regionId != "" && item.RegionId.IsNull() {
		// The request is already scoped to one region, so the request region
		// is the correct value for rows without a RegionId (formal review
		// F-13).
		item.RegionId = types.StringValue(regionId)
	}
	if raw, ok := object["CapacityGb"]; ok && raw != nil {
		v, err := diskPoolInt64(raw)
		if err != nil {
			diags.AddError(
				fmt.Sprintf("Mapping %s: $.DiskPools.CapacityGb", diskPoolsDataSourceAction),
				fmt.Sprintf("DiskPool %q: %s", diskPoolId, err.Error()),
			)
			return item, diags
		}
		item.CapacityGb = types.Int64Value(v)
	}
	// The live ListDiskPools echoes the expansion fields only inside the
	// AutoResizePolicy JSON string, not as top-level fields, so the policy is
	// parsed as a secondary source after the top-level fields (real-cloud
	// contract capture). A malformed policy is an error (QA V-05).
	autoResizePolicy, err := diskPoolParsedAutoResizePolicy(object)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Mapping %s: $.DiskPools.AutoResizePolicy", diskPoolsDataSourceAction),
			fmt.Sprintf("DiskPool %q: %s", diskPoolId, err.Error()),
		)
		return item, diags
	}
	if raw, ok := object["EnableAutoExpand"]; ok && raw != nil {
		v, err := diskPoolBool(raw)
		if err != nil {
			diags.AddError(
				fmt.Sprintf("Mapping %s: $.DiskPools.EnableAutoExpand", diskPoolsDataSourceAction),
				fmt.Sprintf("DiskPool %q: %s", diskPoolId, err.Error()),
			)
			return item, diags
		}
		item.EnableAutoExpand = types.BoolValue(v)
	} else if autoResizePolicy.EnableAutoExpand != nil {
		// The policy is the secondary source for the switch as well, keeping
		// the data source values consistent with the resource read (AI review
		// 269464806).
		item.EnableAutoExpand = types.BoolValue(*autoResizePolicy.EnableAutoExpand)
	}
	expandTargetThreshold, err := diskPoolFloat64Field(object, "ExpandTargetThreshold")
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Mapping %s: $.DiskPools.ExpandTargetThreshold", diskPoolsDataSourceAction),
			fmt.Sprintf("DiskPool %q: %s", diskPoolId, err.Error()),
		)
		return item, diags
	}
	if expandTargetThreshold == nil {
		expandTargetThreshold = autoResizePolicy.ExpandTargetThreshold
	}
	if expandTargetThreshold != nil {
		item.ExpandTargetThreshold = types.Float64Value(*expandTargetThreshold)
	}
	expandTriggerFreeThreshold, err := diskPoolFloat64Field(object, "ExpandTriggerFreeThreshold")
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Mapping %s: $.DiskPools.ExpandTriggerFreeThreshold", diskPoolsDataSourceAction),
			fmt.Sprintf("DiskPool %q: %s", diskPoolId, err.Error()),
		)
		return item, diags
	}
	if expandTriggerFreeThreshold == nil {
		expandTriggerFreeThreshold = autoResizePolicy.ExpandTriggerFreeThreshold
	}
	if expandTriggerFreeThreshold != nil {
		item.ExpandTriggerFreeThreshold = types.Float64Value(*expandTriggerFreeThreshold)
	}
	return item, diags
}
