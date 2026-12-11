package sandbox

import (
	"context"
	"fmt"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const teamTypeName = "alicloud_sandbox_team"

var (
	_ resource.Resource                = &teamResource{}
	_ resource.ResourceWithImportState = &teamResource{}
)

func NewSandboxTeamResource() resource.Resource {
	return &teamResource{}
}

// teamResource manages an Agent Sandbox team. The Sandbox API is ROA/RESTful;
// the resource delegates every lifecycle call to the shared Service, leaving
// only schema, state mapping and import semantics here.
type teamResource struct {
	fwadapt.ResourceBase
}

type teamResourceModel struct {
	Id                  types.String `tfsdk:"id"`
	TeamId              types.String `tfsdk:"team_id"`
	TeamName            types.String `tfsdk:"team_name"`
	Description         types.String `tfsdk:"description"`
	Plan                types.String `tfsdk:"plan"`
	ResourceGroupId     types.String `tfsdk:"resource_group_id"`
	Status              types.String `tfsdk:"status"`
	CreatedTime         types.String `tfsdk:"created_time"`
	UserId              types.String `tfsdk:"user_id"`
	ReadOnly            types.Bool   `tfsdk:"read_only"`
	AllowUpdateTeamName types.Bool   `tfsdk:"allow_update_team_name"`
}

func (r *teamResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = teamTypeName
}

func (r *teamResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"team_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"team_name": schema.StringAttribute{
				Required: true,
			},
			"description": schema.StringAttribute{
				Optional: true,
			},
			"plan": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf("eco", "std", "pro", "ent"),
				},
			},
			// resource_group_id is create-time only: this provider does not
			// support changing the resource group of an existing team, so a
			// real config change forces a replacement. UseStateForUnknown keeps
			// plan=state when the config omits the attribute, so an unrelated
			// update does not trigger that replacement.
			"resource_group_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status":                 schema.StringAttribute{Computed: true},
			"created_time":           schema.StringAttribute{Computed: true},
			"user_id":                schema.StringAttribute{Computed: true},
			"read_only":              schema.BoolAttribute{Computed: true},
			"allow_update_team_name": schema.BoolAttribute{Computed: true},
		},
	}
}

func (r *teamResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan teamResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]interface{}{
		"teamName": plan.TeamName.ValueString(),
		"plan":     plan.Plan.ValueString(),
	}
	if !plan.Description.IsNull() {
		body["description"] = plan.Description.ValueString()
	}
	// resource_group_id is Optional+Computed: an unset create plan holds an
	// unknown (not null) value whose ValueString() is "". Omit it instead of
	// sending a resourceGroupID the user never configured (F-01).
	if !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown() {
		body["resourceGroupID"] = plan.ResourceGroupId.ValueString()
	}

	object, err := NewService(r.Meta()).CreateTeam(ctx, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", teamTypeName),
			errs.WrapErrorf(err, "Creating %s", teamTypeName).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, teamState(object, &plan))...)
}

func (r *teamResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state teamResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := NewService(r.Meta()).DescribeTeam(ctx, state.Id.ValueString())
	if err != nil {
		if notFound(err) {
			logs.AddDebug("Team not found, removing from state", state.Id.ValueString())
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", teamTypeName),
			errs.WrapErrorf(err, "Reading %s: %s", teamTypeName, state.Id.ValueString()).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, teamState(object, &state))...)
}

func (r *teamResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state teamResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// UpdateTeamInput only updates explicitly passed fields. Send every non-null
	// planned value so drift is corrected on the next apply.
	body := map[string]interface{}{}
	// team_name is updatable only when the server-side allow_update_team_name
	// flag is true. Block locally with a clear message instead of letting the
	// API reject the call, so the user knows to recreate the resource.
	if plan.TeamName.ValueString() != state.TeamName.ValueString() {
		if !state.AllowUpdateTeamName.ValueBool() {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s", teamTypeName),
				"team_name cannot be updated because allow_update_team_name is false for this team; recreate the resource to change team_name",
			)
			return
		}
		body["teamName"] = plan.TeamName.ValueString()
	}
	if !plan.Description.IsNull() {
		body["description"] = plan.Description.ValueString()
	} else if !state.Description.IsNull() {
		// UpdateTeam is a patch: only explicitly passed fields are updated, so
		// removing description from the configuration must send an explicit
		// empty string to clear it server-side instead of leaving the stale
		// value behind a null plan.
		body["description"] = ""
	}
	if !plan.Plan.IsNull() {
		body["plan"] = plan.Plan.ValueString()
	}

	// resource_group_id is ForceNew (RequiresReplace) and is intentionally
	// not sent on update: this provider does not support changing the
	// resource group of an existing team, so a configuration change
	// recreates the team.

	object, err := NewService(r.Meta()).UpdateTeam(ctx, state.Id.ValueString(), body)
	if err != nil {
		if notFound(err) {
			// Update must not remove the resource from state: the Framework
			// rejects a state removal during Update and Terraform would fail
			// apply with a provider error that masks the real cause. Keep the
			// prior state (the team ID survives the failed apply) and report
			// the deletion; the next plan refreshes, Read confirms the team is
			// gone and removes the resource, so plan proposes the recreate.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s", teamTypeName),
				errs.WrapErrorf(fmt.Errorf("team %s was not found and may have been deleted after the plan was created; the resource was kept in state, re-run terraform plan to confirm the deletion and plan the recreate: %w", state.Id.ValueString(), err), "Updating %s: %s", teamTypeName, state.Id.ValueString()).Error(),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", teamTypeName),
			errs.WrapErrorf(err, "Updating %s: %s", teamTypeName, state.Id.ValueString()).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, teamState(object, &plan))...)
}

func (r *teamResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state teamResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := NewService(r.Meta()).DeleteTeam(ctx, state.Id.ValueString()); err != nil {
		if notFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", teamTypeName),
			errs.WrapErrorf(err, "Deleting %s: %s", teamTypeName, state.Id.ValueString()).Error(),
		)
		return
	}
}

func (r *teamResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// teamState maps an E2BTeam object onto the resource model, preserving prior
// (plan/state) values when the response omits or empties a field. The Sandbox
// API uses camelCase keys (teamID, teamName, resourceGroupID, createdTime,
// userID, allowUpdateTeamName, readOnly); both id and team_id carry the same
// UUID so import via id stays consistent with state after create. Create/Update
// responses are not guaranteed to echo every input field, so each attribute
// falls back to the prior value to avoid "inconsistent result after apply".
// description is the exception: its present empty string maps plan-aware so an
// explicitly planned "" stays "" while a removed attribute converges to null
// (see teamDescriptionState).
func teamState(object map[string]interface{}, prior *teamResourceModel) teamResourceModel {
	var p teamResourceModel
	if prior != nil {
		p = *prior
	}
	return teamResourceModel{
		Id:                  respStr(object, "teamID", p.Id),
		TeamId:              respStr(object, "teamID", p.TeamId),
		TeamName:            respStr(object, "teamName", p.TeamName),
		Description:         teamDescriptionState(object, p.Description),
		Plan:                respStr(object, "plan", p.Plan),
		ResourceGroupId:     respStr(object, "resourceGroupID", p.ResourceGroupId),
		Status:              respStr(object, "status", p.Status),
		CreatedTime:         respStr(object, "createdTime", p.CreatedTime),
		UserId:              respStr(object, "userID", p.UserId),
		ReadOnly:            respBool(object, "readOnly", p.ReadOnly),
		AllowUpdateTeamName: respBool(object, "allowUpdateTeamName", p.AllowUpdateTeamName),
	}
}

// teamDescriptionState maps the description response field onto the model.
// Unlike respStr it distinguishes a present empty value from an omitted field
// by key existence. An omitted or null field carries no server-side
// information and falls back to the prior value per the respStr rationale. A
// present value is authoritative, with one plan-aware carve-out for the empty
// string: the server echoes an empty or cleared description as a present "",
// and how that "" maps depends on the prior (plan/state) value:
//
//   - prior is a known "": the plan explicitly set description="" (create, or
//     a non-empty -> "" update) and the echo is that same value, so state must
//     keep "" to match the plan; mapping it to null instead fails apply with
//     "Provider produced inconsistent result after apply".
//   - prior is null: the attribute was removed from the configuration (the
//     update sent an explicit "" clear) or was never set, so null keeps the
//     removal converged and a refresh of the omitted path stays diff-free.
//   - any other prior: a non-empty description was cleared out of band, so
//     null surfaces the drift on the next plan.
func teamDescriptionState(object map[string]interface{}, prior types.String) types.String {
	if object == nil || object["description"] == nil {
		if !prior.IsNull() && !prior.IsUnknown() {
			return prior
		}
		return types.StringNull()
	}
	v := strType(object, "description")
	if !v.IsNull() {
		return v
	}
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == "" {
		return prior
	}
	return types.StringNull()
}
