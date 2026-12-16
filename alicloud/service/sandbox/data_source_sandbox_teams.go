package sandbox

import (
	"context"
	"fmt"
	"sort"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const teamsDataSourceTypeName = "alicloud_sandbox_teams"

var (
	_ datasource.DataSource              = &teamsDataSource{}
	_ datasource.DataSourceWithConfigure = &teamsDataSource{}
)

func NewSandboxTeamsDataSource() datasource.DataSource {
	return &teamsDataSource{}
}

type teamsDataSource struct {
	fwadapt.DataSourceBase
}

type teamsDataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	TeamName        types.String `tfsdk:"team_name"`
	ResourceGroupId types.String `tfsdk:"resource_group_id"`
	Plan            types.String `tfsdk:"plan"`
	PageNumber      types.Int64  `tfsdk:"page_number"`
	PageSize        types.Int64  `tfsdk:"page_size"`
	Ids             types.List   `tfsdk:"ids"`
	Teams           types.List   `tfsdk:"teams"`
	Total           types.Int64  `tfsdk:"total"`
	OutputFile      types.String `tfsdk:"output_file"`
}

// teamObjectAttrTypes describes one element of the `teams` output list. The
// keys mirror the resource schema so a data-source consumer can read the same
// attributes it would set on alicloud_sandbox_team.
var teamObjectAttrTypes = map[string]attr.Type{
	"team_id":                types.StringType,
	"team_name":              types.StringType,
	"description":            types.StringType,
	"plan":                   types.StringType,
	"resource_group_id":      types.StringType,
	"status":                 types.StringType,
	"created_time":           types.StringType,
	"user_id":                types.StringType,
	"read_only":              types.BoolType,
	"allow_update_team_name": types.BoolType,
}

func (d *teamsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = teamsDataSourceTypeName
}

func (d *teamsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the Sandbox teams available to the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"team_name": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by exact team name.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by resource group ID.",
			},
			"plan": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by plan. Valid values: `eco`, `std`, `pro`, `ent`.",
			},
			"page_number": schema.Int64Attribute{
				Optional: true,
				Validators: []validator.Int64{
					int64validator.Between(1, 10000),
				},
				Description: "The page number. Defaults to `1`. When unset the data source auto-paginates all results.",
			},
			"page_size": schema.Int64Attribute{
				Optional: true,
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
				Description: "The page size. Defaults to `100`. Valid values: `1` to `100`.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The data source ID, derived from the filter conditions.",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of team IDs.",
			},
			"teams": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: teamObjectAttrTypes},
				Description: "A list of Sandbox teams.",
			},
			"total": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of teams matching the filters.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "Write the result to a file in JSON.",
			},
		},
	}
}

func (d *teamsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config teamsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	filters := map[string]string{}
	if !config.TeamName.IsNull() && !config.TeamName.IsUnknown() {
		filters["teamName"] = config.TeamName.ValueString()
	}
	if !config.ResourceGroupId.IsNull() && !config.ResourceGroupId.IsUnknown() {
		filters["resourceGroupID"] = config.ResourceGroupId.ValueString()
	}
	if !config.Plan.IsNull() && !config.Plan.IsUnknown() {
		filters["plan"] = config.Plan.ValueString()
	}

	pageSize := 100
	if !config.PageSize.IsNull() && !config.PageSize.IsUnknown() && config.PageSize.ValueInt64() > 0 {
		pageSize = int(config.PageSize.ValueInt64())
	}
	fixedPage := !config.PageNumber.IsNull() && !config.PageNumber.IsUnknown() && config.PageNumber.ValueInt64() > 0

	svc := NewService(d.Meta())

	var (
		allTeams []interface{}
		total    int
	)
	pageNumber := 1
	if fixedPage {
		pageNumber = int(config.PageNumber.ValueInt64())
	}
	for {
		teams, t, err := svc.ListTeams(ctx, filters, pageNumber, pageSize)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s", teamsDataSourceTypeName),
				errs.WrapErrorf(err, "Reading %s: page %d", teamsDataSourceTypeName, pageNumber).Error(),
			)
			return
		}
		total = t
		allTeams = append(allTeams, teams...)
		if fixedPage || len(allTeams) >= total || len(teams) == 0 {
			break
		}
		pageNumber++
	}

	// Stable ordering by team_id so the output is deterministic across refreshes.
	sort.SliceStable(allTeams, func(i, j int) bool {
		return stringValue(allTeams[i].(map[string]interface{}), "teamID") <
			stringValue(allTeams[j].(map[string]interface{}), "teamID")
	})

	ids := make([]string, 0, len(allTeams))
	objValues := make([]attr.Value, 0, len(allTeams))
	for _, raw := range allTeams {
		object := raw.(map[string]interface{})
		teamID := stringValue(object, "teamID")
		ids = append(ids, teamID)
		objValue, diags := types.ObjectValue(teamObjectAttrTypes, map[string]attr.Value{
			"team_id":                strType(object, "teamID"),
			"team_name":              strType(object, "teamName"),
			"description":            strType(object, "description"),
			"plan":                   strType(object, "plan"),
			"resource_group_id":      strType(object, "resourceGroupID"),
			"status":                 strType(object, "status"),
			"created_time":           strType(object, "createdTime"),
			"user_id":                strType(object, "userID"),
			"read_only":              boolType(object, "readOnly"),
			"allow_update_team_name": boolType(object, "allowUpdateTeamName"),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		objValues = append(objValues, objValue)
	}

	teamsList, diags := types.ListValue(types.ObjectType{AttrTypes: teamObjectAttrTypes}, objValues)
	resp.Diagnostics.Append(diags...)
	idsList, diags := types.ListValue(types.StringType, stringSliceToValues(ids))
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Teams = teamsList
	state.Total = types.Int64Value(int64(total))

	if !config.OutputFile.IsNull() && config.OutputFile.ValueString() != "" {
		if err := helper.WriteToFile(config.OutputFile.ValueString(), allTeams); err != nil {
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Writing %s output_file", teamsDataSourceTypeName),
				err.Error(),
			)
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// stringSliceToValues converts a []string to []attr.Value for ListValue.
func stringSliceToValues(in []string) []attr.Value {
	out := make([]attr.Value, 0, len(in))
	for _, s := range in {
		out = append(out, types.StringValue(s))
	}
	if len(out) == 0 {
		return []attr.Value{}
	}
	return out
}
