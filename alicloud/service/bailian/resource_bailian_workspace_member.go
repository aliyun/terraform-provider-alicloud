package bailian

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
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
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const bailianWorkspaceMemberTypeName = "alicloud_bailian_workspace_member"

// bailianMemberTimeout replaces the SDKv2 resource-level default timeout.
const bailianMemberTimeout = 5 * time.Minute

var (
	_ resource.Resource                = &bailianWorkspaceMemberResource{}
	_ resource.ResourceWithImportState = &bailianWorkspaceMemberResource{}
)

func NewBailianWorkspaceMemberResource() resource.Resource {
	return &bailianWorkspaceMemberResource{}
}

type bailianWorkspaceMemberResource struct {
	fwadapt.ResourceBase
}

type bailianWorkspaceMemberResourceModel struct {
	Id           types.String `tfsdk:"id"`
	AccountName  types.String `tfsdk:"account_name"`
	OrgRoleCode  types.String `tfsdk:"org_role_code"`
	SpecType     types.String `tfsdk:"spec_type"`
	Status       types.String `tfsdk:"status"`
	Email        types.String `tfsdk:"email"`
	OrgId        types.String `tfsdk:"org_id"`
	GmtCreate    types.String `tfsdk:"gmt_create"`
	SeatId       types.String `tfsdk:"seat_id"`
	AccountBizId types.String `tfsdk:"account_biz_id"`
	ApiKeyId     types.String `tfsdk:"api_key_id"`
	MaskedApiKey types.String `tfsdk:"masked_api_key"`
}

func (r *bailianWorkspaceMemberResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = bailianWorkspaceMemberTypeName
}

func (r *bailianWorkspaceMemberResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Model Studio (百炼) organization member resource. Despite the name, this resource manages an organization-level member (the member APIs live under /tokenplan/organization/*); the `account_name` is the member account display name and `org_role_code` is its organization role.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The member account id.",
			},
			"account_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The member account display name. Changing this creates a new member. The server-side display name is mutable (an account rename), so Read keeps the configured value instead of adopting the echo: an out-of-band rename does not drift the state into a destroy/rebuild, and the member is still found by its immutable account id.",
			},
			"org_role_code": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf("ORG_ADMIN", "ORG_MEMBER"),
				},
				Description: "The organization role code. Valid values: `ORG_ADMIN`, `ORG_MEMBER`. Default `ORG_MEMBER`.",
			},
			"spec_type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("standard", "pro", "max"),
				},
				Description: "The spec type. Valid values: `standard`, `pro`, `max`. Changing this creates a new member. ListOrganizationMembers does not echo this field, so the configured value is preserved across refreshes.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The member status. `ACTIVE` or `FROZEN`. Out-of-band mutable (e.g. freezing from the console), so the plan does not pin the prior value.",
			},
			"email": schema.StringAttribute{
				Computed:    true,
				Description: "The member email.",
			},
			"org_id": schema.StringAttribute{
				Computed:    true,
				Description: "The organization id.",
			},
			"gmt_create": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the member (ISO 8601 string).",
			},
			"seat_id": schema.StringAttribute{
				Computed:    true,
				Description: "The seat id assigned to the member.",
			},
			"account_biz_id": schema.StringAttribute{
				Computed:    true,
				Description: "The member business id.",
			},
			"api_key_id": schema.StringAttribute{
				Computed:    true,
				Description: "The API key id bound to the member seat. Out-of-band mutable, so the plan does not pin the prior value.",
			},
			"masked_api_key": schema.StringAttribute{
				Computed:    true,
				Description: "The masked API key bound to the member seat. Out-of-band mutable, so the plan does not pin the prior value.",
			},
		},
	}
}

func (r *bailianWorkspaceMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bailianWorkspaceMemberResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	role := plan.OrgRoleCode.ValueString()
	if role == "" {
		role = "ORG_MEMBER"
	}
	action := "/tokenplan/organization/member-additions"
	query := bailianQuery(
		"AccountName", plan.AccountName.ValueString(),
		"OrgRoleCode", role,
		"SpecType", plan.SpecType.ValueString(),
	)

	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(bailianMemberTimeout, func() *retry.RetryError {
		response, err = client.RoaPost(bailianProduct, bailianVersion, action, query, nil, nil, true) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
		if err != nil {
			if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug("AddOrganizationMember", response, query)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling AddOrganizationMember", bailianWorkspaceMemberTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, plan.AccountName.ValueString(), "AddOrganizationMember", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	id := ""
	if data, ok := response["Data"].(map[string]interface{}); ok {
		id = bailianStringify(data, "AccountId").ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing AddOrganizationMember response", bailianWorkspaceMemberTypeName),
			"failed to get account id from AddOrganizationMember response",
		)
		return
	}
	// The remote member exists from here on. Persist its identity immediately
	// so a read-back failure leaves Terraform managing the object (partial
	// state) instead of orphaning it; the next apply converges or a destroy
	// removes the member (MR F-01).
	resp.Diagnostics.Append(resp.State.Set(ctx, bailianMemberCreateFallback(plan, role, id))...)
	if resp.Diagnostics.HasError() {
		return
	}
	object, err := NewService(client).DescribeWorkspaceMember(plan.AccountName.ValueString(), id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListOrganizationMembers", bailianWorkspaceMemberTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListOrganizationMembers", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	state := bailianWorkspaceMemberState(object)
	state.OrgRoleCode = types.StringValue(role)
	// account_name is a Required ForceNew field, but ListOrganizationMembers
	// echoes the account's mutable display name. Keep the configured plan value
	// — the name the member was just added by — instead of adopting a
	// server-side rename that happened before the read-back, which would
	// otherwise plan a destroy/rebuild of the just-created member (R3-01).
	state.AccountName = bailianMemberAccountNamePersisted(state.AccountName, plan.AccountName)
	// ListOrganizationMembers does not return SpecType, so the create response
	// cannot seed it and the configured value is preserved to keep the
	// post-apply state consistent with the plan. An omitted spec_type plans
	// as unknown on create, and persisting that unknown would fail apply
	// after AddOrganizationMember already committed — orphaning the member —
	// so it resolves to null instead: the server-side default applies and
	// the field reads back unset (F-01).
	state.SpecType = bailianMemberSpecTypePersisted(state.SpecType, plan.SpecType)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *bailianWorkspaceMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bailianWorkspaceMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := NewService(r.Meta()).DescribeWorkspaceMember(state.AccountName.ValueString(), state.Id.ValueString())
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListOrganizationMembers", bailianWorkspaceMemberTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "ListOrganizationMembers", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model := bailianWorkspaceMemberState(object)
	// ListOrganizationMembers does not return SpecType; keep the prior state
	// value so a refresh does not introduce drift on a create-only field.
	if model.SpecType.IsNull() {
		model.SpecType = state.SpecType
	}
	// account_name is a Required ForceNew field whose server echo is the
	// account's mutable display name: keep the prior state (configured) value
	// so an out-of-band account rename does not drift the state into a
	// destroy/rebuild of the member. The lookup itself is unaffected — it
	// matches the immutable AccountId and only uses the name as a page filter
	// (R3-01).
	model.AccountName = bailianMemberAccountNamePersisted(model.AccountName, state.AccountName)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *bailianWorkspaceMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state bailianWorkspaceMemberResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// account_name and spec_type are ForceNew; only org_role_code is updatable.
	if !plan.OrgRoleCode.Equal(state.OrgRoleCode) {
		client := r.Meta()
		role := plan.OrgRoleCode.ValueString()
		if role == "" {
			role = "ORG_MEMBER"
		}
		action := "/tokenplan/organization/members/update"
		query := bailianQuery("NewRoleCode", role)
		bailianFlatArrayEntry(query, "AccountIds", state.Id.ValueString())
		var response map[string]interface{}
		var err error
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(bailianMemberTimeout, func() *retry.RetryError {
			response, err = client.RoaPost(bailianProduct, bailianVersion, action, query, nil, nil, true) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
			if err != nil {
				if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug("UpdateOrganizationMember", response, query)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateOrganizationMember", bailianWorkspaceMemberTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "UpdateOrganizationMember", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	object, err := NewService(r.Meta()).DescribeWorkspaceMember(plan.AccountName.ValueString(), state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListOrganizationMembers", bailianWorkspaceMemberTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "ListOrganizationMembers", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model := bailianWorkspaceMemberState(object)
	if model.SpecType.IsNull() {
		model.SpecType = plan.SpecType
	}
	// Same as Read: keep the configured account_name (the ForceNew identity)
	// over the mutable server display name (R3-01).
	model.AccountName = bailianMemberAccountNamePersisted(model.AccountName, plan.AccountName)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *bailianWorkspaceMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bailianWorkspaceMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	id := state.Id.ValueString()
	action := "/tokenplan/organization/member-removals"
	query := make(map[string]*string, 1)
	bailianFlatArrayEntry(query, "AccountIds", id)
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(bailianMemberTimeout, func() *retry.RetryError {
		response, err = client.RoaPost(bailianProduct, bailianVersion, action, query, nil, nil, true) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
		if err != nil {
			if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug("RemoveOrganizationMember", response, query)
	if err != nil {
		if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling RemoveOrganizationMember", bailianWorkspaceMemberTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "RemoveOrganizationMember", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *bailianWorkspaceMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// bailianWorkspaceMemberState maps a ListOrganizationMembers item onto the
// resource model. The tokenplan member APIs use PascalCase field names
// (AccountId, AccountName, Roles, SpecType, ...).
func bailianWorkspaceMemberState(object map[string]interface{}) bailianWorkspaceMemberResourceModel {
	return bailianWorkspaceMemberResourceModel{
		Id:           bailianString(object, "AccountId"),
		AccountName:  bailianString(object, "AccountName"),
		OrgRoleCode:  bailianMemberRole(object),
		SpecType:     bailianString(object, "SpecType"),
		Status:       bailianString(object, "Status"),
		Email:        bailianString(object, "Email"),
		OrgId:        bailianString(object, "OrgId"),
		GmtCreate:    bailianString(object, "GmtCreate"),
		SeatId:       bailianString(object, "SeatId"),
		AccountBizId: bailianString(object, "AccountBizId"),
		ApiKeyId:     bailianString(object, "ApiKeyId"),
		MaskedApiKey: bailianString(object, "MaskedApiKey"),
	}
}

// bailianMemberRole derives the single org_role_code from the Roles array.
// ORG_ADMIN takes precedence if present; otherwise the first role is used,
// defaulting to ORG_MEMBER.
func bailianMemberRole(object map[string]interface{}) types.String {
	raw, ok := object["Roles"]
	if !ok || raw == nil {
		return types.StringNull()
	}
	arr, _ := raw.([]interface{})
	role := ""
	for _, v := range arr {
		if s, ok := v.(string); ok {
			if s == "ORG_ADMIN" {
				return types.StringValue("ORG_ADMIN")
			}
			if role == "" {
				role = s
			}
		}
	}
	if role == "" {
		return types.StringNull()
	}
	return types.StringValue(role)
}

// bailianMemberSpecTypePersisted resolves the spec_type to persist after a
// create: a value echoed by ListOrganizationMembers wins, a configured plan
// value is preserved to keep the state consistent with the plan, and an
// omitted one — planned unknown on create (Optional + Computed) — resolves
// to null instead of persisting the unknown: the framework rejects an
// unknown in the applied state after AddOrganizationMember has already
// committed, which would orphan the member. The server-side default applies
// and the field reads back unset (F-01).
func bailianMemberSpecTypePersisted(listed, plan types.String) types.String {
	if !listed.IsNull() {
		return listed
	}
	if !plan.IsNull() && !plan.IsUnknown() {
		return plan
	}
	return types.StringNull()
}

// bailianMemberAccountNamePersisted resolves the account_name to persist after
// a read-back: account_name is a Required ForceNew field, but the value
// ListOrganizationMembers echoes is the account's mutable display name. The
// prior (configured) value therefore wins, so an out-of-band account rename
// does not drift the state into a destroy/rebuild of the member — the plan
// stays empty because the state keeps matching the configuration. Only when
// there is no prior value (import seeds just the id) does the server echo
// fill the field (R3-01 / MR 261090146).
func bailianMemberAccountNamePersisted(listed, prior types.String) types.String {
	if !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return listed
}

// bailianMemberCreateFallback builds the minimal state persisted right after
// AddOrganizationMember succeeded, before the ListOrganizationMembers
// read-back: the id, account name, the effective role (including the
// ORG_MEMBER default) and the persisted spec_type, with every read-back-only
// computed field explicitly null. A successful read-back replaces the whole
// state; this state only survives when the read-back fails, which is exactly
// the F-01 case: the apply errors but Terraform keeps managing the created
// member instead of orphaning it.
func bailianMemberCreateFallback(plan bailianWorkspaceMemberResourceModel, role, id string) bailianWorkspaceMemberResourceModel {
	return bailianWorkspaceMemberResourceModel{
		Id:           types.StringValue(id),
		AccountName:  bailianKnownString(plan.AccountName),
		OrgRoleCode:  types.StringValue(role),
		SpecType:     bailianMemberSpecTypePersisted(types.StringNull(), plan.SpecType),
		Status:       types.StringNull(),
		Email:        types.StringNull(),
		OrgId:        types.StringNull(),
		GmtCreate:    types.StringNull(),
		SeatId:       types.StringNull(),
		AccountBizId: types.StringNull(),
		ApiKeyId:     types.StringNull(),
		MaskedApiKey: types.StringNull(),
	}
}
