// Package esa. Hand-written Framework data source under the datasource_source_only
// route (Framework product-package layout). It lists user/account-level WAF
// rulesets through the ESA 2024-09-10 ListUserWafRulesets API.
//
// The list response (verified against the API responseDemo) returns a top-level
// "Rulesets" array whose items carry {Id, Position, Phase, Name, Description,
// Status}; pagination is driven by PageNumber/PageSize/TotalCount. The
// composite resource id is `instance_id:ruleset_id`, matching
// alicloud_esa_user_waf_ruleset.
package esa

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const userWafRulesetsTypeName = "alicloud_esa_user_waf_rulesets"

var (
	_ datasource.DataSource              = (*userWafRulesetsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*userWafRulesetsDataSource)(nil)
)

// NewUserWafRulesetsDataSource is the Framework factory registered in
// register.go ServicePackage.DataSources.
func NewUserWafRulesetsDataSource() datasource.DataSource {
	return &userWafRulesetsDataSource{}
}

type userWafRulesetsDataSource struct {
	fwadapt.DataSourceBase
}

type userWafRulesetsModel struct {
	Id            types.String              `tfsdk:"id"`
	InstanceId    types.String              `tfsdk:"instance_id"`
	Phase         types.String              `tfsdk:"phase"`
	Ids           types.List                `tfsdk:"ids"`
	NameRegex     types.String              `tfsdk:"name_regex"`
	Status        types.String              `tfsdk:"status"`
	QueryNameLike types.String              `tfsdk:"query_name_like"`
	QueryOrderBy  types.String              `tfsdk:"query_order_by"`
	QueryDesc     types.Bool                `tfsdk:"query_desc"`
	OutputFile    types.String              `tfsdk:"output_file"`
	Names         types.List                `tfsdk:"names"`
	Sets          []userWafRulesetsSetModel `tfsdk:"sets"`
}

type userWafRulesetsSetModel struct {
	Id          types.String `tfsdk:"id"`
	RulesetId   types.String `tfsdk:"ruleset_id"`
	Phase       types.String `tfsdk:"phase"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Status      types.String `tfsdk:"status"`
	Position    types.String `tfsdk:"position"`
}

var userWafRulesetsSetObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":          types.StringType,
	"ruleset_id":  types.StringType,
	"phase":       types.StringType,
	"name":        types.StringType,
	"description": types.StringType,
	"status":      types.StringType,
	"position":    types.StringType,
}}

func (d *userWafRulesetsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = userWafRulesetsTypeName
}

func (d *userWafRulesetsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the ESA user (account-level) WAF rulesets available to the caller.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The data source ID, derived from the instance and the matched ruleset ids so it stays stable across refreshes.",
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ESA instance ID.",
			},
			"phase": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by the ruleset phase. Sent to the server.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of ruleset IDs in `instance_id:ruleset_id` format. As input it filters; as output it lists the matches.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by ruleset name. Applied on the provider side after all pages are read.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "Filter results by ruleset status. Applied case-insensitively on the provider side. Valid values: `on`, `off`.",
			},
			"query_name_like": schema.StringAttribute{
				Optional:    true,
				Description: "Server-side NameLike query argument, packed into QueryArgs.",
			},
			"query_order_by": schema.StringAttribute{
				Optional:    true,
				Description: "Server-side OrderBy query argument, packed into QueryArgs.",
			},
			"query_desc": schema.BoolAttribute{
				Optional:    true,
				Description: "Server-side Desc query argument (descending order), packed into QueryArgs.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "Save the result set to this file in JSON format.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of ruleset names that match the configured filters.",
			},
			"sets": schema.ListAttribute{
				Computed:    true,
				ElementType: userWafRulesetsSetObjectType,
				Description: "A list of rulesets that match the configured filters. Each element carries the summary fields returned by ListUserWafRuleset.",
			},
		},
	}
}

func (d *userWafRulesetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model userWafRulesetsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := model.InstanceId.ValueString()

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid name_regex", userWafRulesetsTypeName), err.Error())
			return
		}
		nameRegex = compiled
	}

	idsFilter := map[string]bool{}
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		for _, el := range model.Ids.Elements() {
			if s, ok := el.(types.String); ok {
				idsFilter[s.ValueString()] = true
			}
		}
	}

	queryArgs := buildUserWafRulesetsQueryArgs(&model)

	items, err := listUserWafRulesetsPages(ctx, d.Meta(), instanceId, model.Phase.ValueString(), queryArgs, 5*time.Minute)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: calling %s", userWafRulesetsTypeName, userWafRulesetsAction), err.Error())
		return
	}

	statusFilter := ""
	if !model.Status.IsNull() && !model.Status.IsUnknown() {
		statusFilter = model.Status.ValueString()
	}

	ids := make([]string, 0, len(items))
	names := make([]string, 0, len(items))
	sets := make([]userWafRulesetsSetModel, 0, len(items))
	mappings := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		// A list entry without a usable ruleset id is an absent attribute, not a
		// ruleset: emitting it would fabricate a ghost "<instance>:" composite id
		// into ids/names/sets and the data source id hash, whose next read
		// diverges for no reason. Skip it, mirroring the Get path's
		// empty-identity guard (isEmptyRulesetId).
		if isEmptyRulesetId(item["Id"]) {
			continue
		}
		id := fmt.Sprintf("%s:%s", instanceId, numberToString(item["Id"]))
		if len(idsFilter) > 0 && !idsFilter[id] {
			continue
		}
		name := userWafRulesetsString(item, "Name")
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		itemStatus := userWafRulesetsString(item, "Status")
		if statusFilter != "" && !strings.EqualFold(itemStatus, statusFilter) {
			continue
		}

		ids = append(ids, id)
		names = append(names, name)
		sets = append(sets, userWafRulesetsSetModel{
			Id:          types.StringValue(id),
			RulesetId:   types.StringValue(numberToString(item["Id"])),
			Phase:       types.StringValue(userWafRulesetsString(item, "Phase")),
			Name:        types.StringValue(name),
			Description: types.StringValue(userWafRulesetsString(item, "Description")),
			Status:      types.StringValue(itemStatus),
			Position:    types.StringValue(numberToString(item["Position"])),
		})
		mappings = append(mappings, map[string]interface{}{
			"id":          id,
			"ruleset_id":  numberToString(item["Id"]),
			"phase":       userWafRulesetsString(item, "Phase"),
			"name":        name,
			"description": userWafRulesetsString(item, "Description"),
			"status":      itemStatus,
			"position":    numberToString(item["Position"]),
		})
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = idsList
	model.Names = namesList
	model.Sets = sets

	if output := model.OutputFile.ValueString(); !model.OutputFile.IsNull() && output != "" {
		if err := helper.WriteToFile(output, mappings); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: writing output_file", userWafRulesetsTypeName), err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// buildUserWafRulesetsQueryArgs marshals the set query_* fields to a JSON string
// the API accepts as the QueryArgs parameter; returns "" when none are set.
func buildUserWafRulesetsQueryArgs(model *userWafRulesetsModel) string {
	args := map[string]interface{}{}
	if v := model.QueryNameLike.ValueString(); !model.QueryNameLike.IsNull() && v != "" {
		args["NameLike"] = v
	}
	if v := model.QueryOrderBy.ValueString(); !model.QueryOrderBy.IsNull() && v != "" {
		args["OrderBy"] = v
	}
	if !model.QueryDesc.IsNull() && !model.QueryDesc.IsUnknown() && model.QueryDesc.ValueBool() {
		args["Desc"] = model.QueryDesc.ValueBool()
	}
	if len(args) == 0 {
		return ""
	}
	b, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	return string(b)
}

func userWafRulesetsString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}
