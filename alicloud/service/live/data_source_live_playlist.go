package live

import (
	"context"
	"fmt"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const livePlaylistDataSourceTypeName = "alicloud_live_playlist"

var (
	_ datasource.DataSource              = &livePlaylistDataSource{}
	_ datasource.DataSourceWithConfigure = &livePlaylistDataSource{}
)

var livePlaylistObjectAttrTypes = map[string]attr.Type{
	"program_id":    types.StringType,
	"program_name":  types.StringType,
	"caster_id":     types.StringType,
	"domain_name":   types.StringType,
	"repeat_number": types.Int64Type,
	"status":        types.StringType,
}

var livePlaylistObjectType = types.ObjectType{AttrTypes: livePlaylistObjectAttrTypes}

func NewLivePlaylistDataSource() datasource.DataSource {
	return &livePlaylistDataSource{}
}

type livePlaylistDataSource struct {
	fwadapt.DataSourceBase
}

type livePlaylistDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	ProgramId  types.String `tfsdk:"program_id"`
	Ids        types.List   `tfsdk:"ids"`
	TotalCount types.Int64  `tfsdk:"total_count"`
	Playlists  types.List   `tfsdk:"playlists"`
}

func (d *livePlaylistDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = livePlaylistDataSourceTypeName
}

func (d *livePlaylistDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Live Playlists of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from `program_id` and the matched playlist IDs.",
			},
			"program_id": schema.StringAttribute{
				Optional:    true,
				Description: "The playlist ID to query, for example `alicloud_live_playlist.default.id` or an ID from the `ids` output of this data source. When set, it must be non-empty and only the playlist with this ID is returned; an empty page means no playlist matches and returns an empty result even if `total_count` is positive. When omitted, playlists of the account are listed page by page, up to 100 pages (2000 playlists with a page size of 20); if more playlists exist, reading fails with a pagination limit error, so query a specific `program_id` instead.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of playlist IDs that match the query.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of playlists reported by `ListPlaylist` for the query.",
			},
			"playlists": schema.ListAttribute{
				Computed:    true,
				ElementType: livePlaylistObjectType,
				Description: "A list of playlists that match the query. Playlists are de-duplicated across pages; when `program_id` is omitted and `ListPlaylist` stops returning new playlists before `total_count` is reached, reading fails instead of returning a truncated list. When `program_id` is set, an empty page is treated as no match and returns an empty list regardless of `total_count`. Each element contains `program_id`, `program_name`, `caster_id`, `domain_name`, `repeat_number` and `status`. See [`playlists`](#playlists) below.",
			},
		},
	}
}

func (d *livePlaylistDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model livePlaylistDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, livePlaylistDefaultTimeout)
	defer cancel()

	programID := ""
	if !model.ProgramId.IsNull() && !model.ProgramId.IsUnknown() {
		programID = model.ProgramId.ValueString()
	}
	entries, totalCount, err := livePlaylistListAll(readCtx, d.Meta(), programID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListPlaylist", livePlaylistDataSourceTypeName),
			err.Error(),
		)
		return
	}

	ids := make([]string, 0, len(entries))
	playlists := make([]attr.Value, 0, len(entries))
	for i, entry := range entries {
		id, _ := livePlaylistRawString(entry, "ProgramId")
		if id == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping playlists[%d]", livePlaylistDataSourceTypeName, i),
				"ListPlaylist returned a playlist without ProgramId, so the result cannot be identified safely.",
			)
			return
		}
		statusValue, ok, err := livePlaylistRawInt64(entry, "Status")
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping playlists[%d]", livePlaylistDataSourceTypeName, i),
				fmt.Sprintf("ListPlaylist returned an invalid Status for playlist %s: %v", id, err),
			)
			return
		}
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping playlists[%d]", livePlaylistDataSourceTypeName, i),
				fmt.Sprintf("ListPlaylist returned playlist %s without Status", id),
			)
			return
		}
		status, err := livePlaylistStatusFromAPI(statusValue)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping playlists[%d]", livePlaylistDataSourceTypeName, i),
				fmt.Sprintf("ListPlaylist returned playlist %s with %v", id, err),
			)
			return
		}
		repeatNumber := int64(0)
		if value, present, err := livePlaylistRawInt64(entry, "RepeatNumber"); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping playlists[%d]", livePlaylistDataSourceTypeName, i),
				fmt.Sprintf("ListPlaylist returned an invalid RepeatNumber for playlist %s: %v", id, err),
			)
			return
		} else if present {
			repeatNumber = value
		}

		ids = append(ids, id)
		playlists = append(playlists, types.ObjectValueMust(livePlaylistObjectAttrTypes, map[string]attr.Value{
			"program_id":    types.StringValue(id),
			"program_name":  livePlaylistOptionalString(entry, "ProgramName"),
			"caster_id":     livePlaylistOptionalString(entry, "CasterId"),
			"domain_name":   livePlaylistOptionalString(entry, "DomainName"),
			"repeat_number": types.Int64Value(repeatNumber),
			"status":        types.StringValue(status),
		}))
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	playlistsList, diags := types.ListValue(livePlaylistObjectType, playlists)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{programID, fmt.Sprint(ids)}))
	model.Ids = idsList
	model.TotalCount = types.Int64Value(totalCount)
	model.Playlists = playlistsList
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func livePlaylistOptionalString(object map[string]interface{}, key string) types.String {
	if value, ok := livePlaylistRawString(object, key); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func livePlaylistListAll(ctx context.Context, client *tfclient.AliyunClient, programID string) ([]map[string]interface{}, int64, error) {
	entries := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	totalCount := int64(0)
	for page := 1; page <= livePlaylistMaxPages; page++ {
		request := map[string]interface{}{
			"RegionId": client.RegionId,
			"Page":     page,
			"PageSize": livePlaylistPageSize,
		}
		if programID != "" {
			request["ProgramId"] = programID
		}
		response, err := livePlaylistRpcPost(ctx, client, livePlaylistActionListPlaylist, request, helper.DefaultReadPolicy())
		if err != nil {
			if errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeNotFound}) {
				if page == 1 && len(entries) == 0 {
					return entries, totalCount, nil
				}
				return nil, 0, fmt.Errorf("ListPlaylist returned PlayListNotFound on page %d after %d unique playlists were collected; pagination is incomplete", page, len(seen))
			}
			return nil, 0, err
		}
		pageEntries, err := livePlaylistResponseList(response, "ProgramList", "Program")
		if err != nil {
			return nil, 0, err
		}
		total, hasTotal, err := livePlaylistRawInt64(response, "Total")
		if err != nil {
			return nil, 0, fmt.Errorf("ListPlaylist returned an invalid Total: %w", err)
		}
		if !hasTotal {
			return nil, 0, fmt.Errorf("ListPlaylist response does not contain Total")
		}
		if total > totalCount {
			totalCount = total
		}
		added := 0
		for _, entry := range pageEntries {
			id, _ := livePlaylistRawString(entry, "ProgramId")
			if id == "" {
				return nil, 0, fmt.Errorf("ListPlaylist returned a playlist without ProgramId")
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			added++
			if programID == "" || id == programID {
				entries = append(entries, entry)
			}
		}
		collected := int64(len(seen))
		if programID != "" && len(entries) > 0 {
			return entries, totalCount, nil
		}
		if len(pageEntries) == 0 {
			if programID != "" || collected >= totalCount {
				return entries, totalCount, nil
			}
			return nil, 0, fmt.Errorf("ListPlaylist returned an empty page after %d of %d unique playlists were collected; pagination is incomplete", collected, totalCount)
		}
		if added == 0 {
			return nil, 0, fmt.Errorf("ListPlaylist returned a page without new playlists although Total is %d and only %d unique playlists were read; pagination did not advance", totalCount, collected)
		}
		if programID != "" {
			if collected >= totalCount && len(pageEntries) < livePlaylistPageSize {
				return entries, totalCount, nil
			}
			continue
		}
		if collected >= totalCount {
			return entries, totalCount, nil
		}
	}
	return nil, 0, fmt.Errorf("ListPlaylist returned new playlists for %d consecutive requests (PageSize=%d), so pagination did not terminate before the %d-playlist limit and the result is incomplete; query a specific program_id to read one playlist", livePlaylistMaxPages, livePlaylistPageSize, livePlaylistMaxPages*livePlaylistPageSize)
}
