package cloudmonitorservice

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	contactGroupTypeName   = "alicloud_cms_contact_group"
	contactGroupTimeout    = 5 * time.Minute
	contactGroupProduct    = "Cms"
	contactGroupAPIVersion = "2024-03-30"
	// The ROA paths of the CMS 2.0 ContactGroup family. Create uses the
	// singular collection path and Update appends the contactGroupId to it,
	// while List and Delete use the plural path (List without and Delete with
	// the id list in the query string). The family is not symmetric with
	// Contact, whose List stays on the singular /contact path.
	contactGroupCollectionPath = "/contactGroup"
	contactGroupListPath       = "/contactGroups"
	contactGroupDeletePath     = "/contactGroups"
)

var (
	_ resource.Resource                = (*contactGroupResource)(nil)
	_ resource.ResourceWithImportState = (*contactGroupResource)(nil)
)

func NewContactGroupResource() resource.Resource {
	return &contactGroupResource{}
}

type contactGroupResource struct {
	fwadapt.ResourceBase
}

type contactGroupResourceModel struct {
	Id             types.String `tfsdk:"id"`
	ContactGroupId types.String `tfsdk:"contact_group_id"`
	Name           types.String `tfsdk:"name"`
	Contacts       types.List   `tfsdk:"contacts"`
	Workspace      types.String `tfsdk:"workspace"`
}

func (r *contactGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = contactGroupTypeName
}

func (r *contactGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a CMS 2.0 contact group resource. A contact group groups CMS 2.0 contacts so one notification target can reach many receivers.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the contact group. Same as `contact_group_id`.",
			},
			"contact_group_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the contact group, returned by CreateContactGroup.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the contact group.",
			},
			"contacts": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.List{
					contactGroupMembersPlanModifier{},
				},
				Description: "The IDs of the contacts that belong to the contact group. A configured non-empty list is the authoritative membership, so an update replaces the stored members with exactly the configured list. Omitting the attribute keeps the current members. Setting an empty list recreates the group without members, because the API keeps the stored members when the contacts field is omitted or empty and cannot detach them in place.",
			},
			"workspace": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					contactGroupWorkspacePlanModifier{},
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					contactGroupWorkspaceNonEmptyValidator{},
				},
				Description: "The name of the CMS workspace the contact group belongs to. Omit it to use the default workspace of the account; an empty string is rejected because the API assigns the default workspace only when the field is absent. The value is immutable after creation, and the state keeps the workspace the API reports for groups outside the default workspace, so an imported group converges instead of being replaced.",
			},
		},
	}
}

// contactGroupWorkspaceNonEmptyValidator rejects an explicitly empty
// workspace: the API selects the default workspace of the account only when
// the field is absent from the request, so an empty configured value could
// never converge with the reported state.
type contactGroupWorkspaceNonEmptyValidator struct{}

func (v contactGroupWorkspaceNonEmptyValidator) Description(context.Context) string {
	return "The workspace must not be an empty string; omit the attribute to use the default workspace."
}

func (v contactGroupWorkspaceNonEmptyValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v contactGroupWorkspaceNonEmptyValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Workspace",
			"The workspace must not be empty. Omit the attribute to create the contact group in the default workspace of the account.")
	}
}

// contactGroupWorkspacePlanModifier settles the planned workspace when the
// configuration omits the attribute. A group the API reports a workspace for
// keeps that value in the plan, so an imported group converges instead of
// being replaced, and a group the API reports no workspace for (the default
// workspace of the account) settles the unknown to null so the plan converges
// as well instead of showing a permanent value that is only known after
// apply.
type contactGroupWorkspacePlanModifier struct{}

func (m contactGroupWorkspacePlanModifier) Description(context.Context) string {
	return "Retains the workspace of the state when the attribute is not configured, and settles the default workspace to null."
}

func (m contactGroupWorkspacePlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m contactGroupWorkspacePlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// A configured value is planned as-is; only settle values the framework
	// cannot know yet.
	if !resp.PlanValue.IsUnknown() || !req.ConfigValue.IsNull() {
		return
	}
	// On create there is no prior state to retain, and the applied value is
	// whatever the API reports, so the unknown stays unknown.
	if req.State.Raw.IsNull() {
		return
	}
	if req.StateValue.IsNull() {
		resp.PlanValue = types.StringNull()
		return
	}
	resp.PlanValue = req.StateValue
}

// contactGroupMembersPlanModifier settles the planned member list when the
// configuration omits the contacts attribute, and turns the explicit clear
// into a replacement. UpdateContactGroup keeps the stored members both when
// the contacts field is omitted and when it is sent as an empty list, so a
// non-empty configured list is the only in-place update and the empty group
// is reached by recreating the resource without members.
type contactGroupMembersPlanModifier struct{}

func (m contactGroupMembersPlanModifier) Description(context.Context) string {
	return "Retains the members of the state when the attribute is not configured; recreates the group when an explicitly empty list would clear stored members."
}

func (m contactGroupMembersPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m contactGroupMembersPlanModifier) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	// A configured empty list is the explicit request for a group without
	// members. The API keeps the stored members when the field is omitted or
	// empty, so the clear is only reachable by replacing the resource; the
	// state already being empty is a plain no-op update instead.
	if !req.ConfigValue.IsNull() && !req.PlanValue.IsUnknown() && !req.PlanValue.IsNull() && len(req.PlanValue.Elements()) == 0 {
		if !req.State.Raw.IsNull() && !req.StateValue.IsNull() && len(req.StateValue.Elements()) > 0 {
			resp.RequiresReplace = true
		}
		return
	}
	// A configured non-empty list is planned as-is; only settle values the
	// framework cannot know yet.
	if !resp.PlanValue.IsUnknown() || !req.ConfigValue.IsNull() {
		return
	}
	// On create there is no prior state to retain, and the applied value is
	// whatever the API reports, so the unknown stays unknown.
	if req.State.Raw.IsNull() {
		return
	}
	if req.StateValue.IsNull() {
		resp.PlanValue = types.ListNull(types.StringType)
		return
	}
	resp.PlanValue = req.StateValue
}

// contactGroupSettlePlanUnknowns settles the computed attributes of a plan
// that is persisted without a read-back (the create or update call succeeded
// but ListContactGroups failed or did not see the group yet). A persisted
// model must be fully known, so every attribute the plan cannot know yet
// settles to null and the next refresh reconciles the real values, following
// the same convention the dts and tag packages apply with fwKnownValue.
func contactGroupSettlePlanUnknowns(plan *contactGroupResourceModel) {
	if plan.Workspace.IsUnknown() {
		plan.Workspace = types.StringNull()
	}
	if plan.Contacts.IsUnknown() {
		plan.Contacts = types.ListNull(types.StringType)
	}
}

func (r *contactGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan contactGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body, err := contactGroupRequestBody(plan, true)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: building CreateContactGroup request", contactGroupTypeName),
			err.Error(),
		)
		return
	}

	// Fail fast on a pre-cancelled context: sending CreateContactGroup after
	// the caller has cancelled could create a group nobody will read back.
	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: context done before CreateContactGroup call", contactGroupTypeName),
			ctxErr.Error(),
		)
		return
	}

	// CreateContactGroup has no idempotency token, so the conservative
	// NonIdempotentWritePolicy governs retries: only the pre-execution
	// FrequencyLimit rejection and throttling wait, transport and 5xx errors
	// fail instead of risking a duplicate group. autoRetry=false keeps
	// helper.RetryWithPolicy the single owner of retries.
	response, err := helper.RetryWithPolicy(ctx, contactGroupTimeout,
		helper.NonIdempotentWritePolicy().WithExtraCodes(contactGroupRetryCodes...),
		func() (map[string]interface{}, error) {
			return r.Meta().RoaPost(contactGroupProduct, contactGroupAPIVersion, contactGroupCollectionPath, nil, nil, body, false)
		})
	logs.AddDebug("CreateContactGroup", response, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateContactGroup", contactGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, contactGroupTypeName, contactGroupCollectionPath, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	id, ok := contactGroupStringID(response["contactGroupId"])
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading contactGroupId", contactGroupTypeName),
			fmt.Sprintf("CreateContactGroup did not return a non-empty string contactGroupId. Response: %v", response),
		)
		return
	}

	object, err := contactGroupFind(ctx, r.Meta(), id, contactGroupConfiguredWorkspace(plan.Workspace))
	if err != nil {
		// Keep the created ID in state so the group stays trackable even when
		// the read-back fails; Terraform marks the resource as tainted. The
		// computed attributes the plan cannot know yet settle to null so the
		// persisted model carries no unknown values.
		plan.Id = types.StringValue(id)
		plan.ContactGroupId = types.StringValue(id)
		contactGroupSettlePlanUnknowns(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling ListContactGroups", contactGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListContactGroups", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		// Same taint path for a group that is not visible yet: the identity
		// is persisted and the unknowns settle so the state is fully known.
		plan.Id = types.StringValue(id)
		plan.ContactGroupId = types.StringValue(id)
		contactGroupSettlePlanUnknowns(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: contact group %s is not visible in ListContactGroups yet", contactGroupTypeName, id),
			"CreateContactGroup succeeded but the contact group cannot be read back yet. Run terraform refresh to re-read the contact group.",
		)
		return
	}

	model := contactGroupStateFromObject(object, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *contactGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state contactGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ContactGroupId.ValueString()
	if id == "" {
		id = state.Id.ValueString()
	}
	if id == "" {
		return
	}

	object, err := contactGroupFind(ctx, r.Meta(), id, contactGroupConfiguredWorkspace(state.Workspace))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListContactGroups", contactGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListContactGroups", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model := contactGroupStateFromObject(object, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *contactGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan contactGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := plan.ContactGroupId.ValueString()
	if id == "" {
		id = plan.Id.ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing id", contactGroupTypeName),
			"cannot update the contact group without contact_group_id",
		)
		return
	}

	body, err := contactGroupRequestBody(plan, false)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: building UpdateContactGroup request", contactGroupTypeName),
			err.Error(),
		)
		return
	}

	action := contactGroupItemPath(id)
	// Fail fast on a pre-cancelled context: sending UpdateContactGroup after
	// the caller has cancelled could mutate a group nobody will read back.
	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: context done before UpdateContactGroup call", contactGroupTypeName),
			ctxErr.Error(),
		)
		return
	}

	// UpdateContactGroup targets one group by id, so the idempotent
	// DefaultWritePolicy governs retries. autoRetry=false keeps
	// helper.RetryWithPolicy the single owner of retries.
	response, err := helper.RetryWithPolicy(ctx, contactGroupTimeout,
		helper.DefaultWritePolicy().WithExtraCodes(contactGroupRetryCodes...),
		func() (map[string]interface{}, error) {
			return r.Meta().RoaPatch(contactGroupProduct, contactGroupAPIVersion, action, nil, nil, body, false)
		})
	logs.AddDebug("UpdateContactGroup", response, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateContactGroup", contactGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err := contactGroupFind(ctx, r.Meta(), id, contactGroupConfiguredWorkspace(plan.Workspace))
	if err != nil || object == nil {
		// The update was accepted but the read-back is inconclusive. The planned
		// model keeps the real identity and the computed attributes the plan
		// cannot know yet settle to null, so the next refresh reconciles it.
		plan.Id = types.StringValue(id)
		plan.ContactGroupId = types.StringValue(id)
		contactGroupSettlePlanUnknowns(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s after update: calling ListContactGroups", contactGroupTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListContactGroups", errs.AlibabaCloudSdkGoERROR).Error(),
			)
		} else {
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Updating %s: contact group %s is not visible in ListContactGroups yet", contactGroupTypeName, id),
				"UpdateContactGroup succeeded but the contact group cannot be read back yet. Run terraform refresh to re-read the contact group.",
			)
		}
		return
	}

	model := contactGroupStateFromObject(object, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *contactGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state contactGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ContactGroupId.ValueString()
	if id == "" {
		id = state.Id.ValueString()
	}
	if id == "" {
		return
	}

	service := CmsServiceV2{client: r.Meta()}
	if err := service.DeleteCmsContactGroupWithId(ctx, id); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteContactGroups", contactGroupTypeName),
			err.Error(),
		)
	}
}

func (r *contactGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// contactGroupRequestBody builds the CreateContactGroup or UpdateContactGroup
// body. Create additionally carries the workspace. The member list is sent
// only when it is non-empty: UpdateContactGroup replaces the stored members
// with exactly a non-empty list but keeps them when the contacts field is
// omitted or empty, so detaching every member is expressed by recreating the
// group (see contactGroupMembersPlanModifier) and a group is created without
// members either way.
func contactGroupRequestBody(model contactGroupResourceModel, create bool) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"name": model.Name.ValueString(),
	}
	contacts, err := contactGroupStringListValues(model.Contacts)
	if err != nil {
		return nil, err
	}
	if len(contacts) > 0 {
		body["contacts"] = contacts
	}
	if create {
		if v := model.Workspace.ValueString(); !model.Workspace.IsNull() && v != "" {
			body["workspace"] = v
		}
	}
	return body, nil
}

// contactGroupStringListValues extracts the known strings of a types.List and
// fails on any null or unknown element instead of silently dropping a member.
func contactGroupStringListValues(value types.List) ([]string, error) {
	values := make([]string, 0, len(value.Elements()))
	for _, v := range value.Elements() {
		s, ok := v.(types.String)
		if !ok || s.IsNull() || s.IsUnknown() {
			return nil, fmt.Errorf("contacts contains a null or unknown element")
		}
		values = append(values, s.ValueString())
	}
	return values, nil
}

// contactGroupItemPath appends the contactGroupId as one escaped path segment.
func contactGroupItemPath(id string) string {
	return fmt.Sprintf("%s/%s", contactGroupCollectionPath, url.PathEscape(id))
}

// contactGroupConfiguredWorkspace dereferences a configured workspace into
// the pointer the ListContactGroups filter expects; a null, unknown or empty
// workspace stays nil so the listing is not narrowed and the widest view is
// kept.
func contactGroupConfiguredWorkspace(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	if v := value.ValueString(); v != "" {
		return &v
	}
	return nil
}

// contactGroupIdsQuery encodes the ids as the JSON array the ROA query
// parameter expects, so a quote or backslash in an imported id cannot break
// the query.
func contactGroupIdsQuery(ids []string) *string {
	encoded, err := json.Marshal(ids)
	if err != nil {
		// json.Marshal of []string cannot fail.
		return helper.StringPointer(fmt.Sprintf("%v", ids))
	}
	return helper.StringPointer(string(encoded))
}

// contactGroupStateFromObject maps one ListContactGroups entry into the
// resource model. The API reports workspace only for groups outside the
// default workspace: a default-workspace group omits the field, so the value
// is taken from the response when present and otherwise kept from the source
// model. That keeps a group created in a named workspace from reporting null
// and lets an imported group converge instead of triggering a replacement.
// The member list mirrors the configured shape when the response reports no
// members: an omitted attribute stays null and an explicitly empty list stays
// empty, while a present-but-empty response with configured members stays
// empty so the drift triggers a re-attach. A response that omits the member
// field entirely with configured members keeps the stored list: the missing
// field carries no information, so a non-empty update always re-sends the
// complete desired membership anyway.
func contactGroupStateFromObject(object map[string]interface{}, source contactGroupResourceModel) contactGroupResourceModel {
	id, _ := contactGroupStringID(object["contactGroupId"])
	model := contactGroupResourceModel{
		Id:             types.StringValue(id),
		ContactGroupId: types.StringValue(id),
		Name:           contactGroupString(object["name"]),
		Contacts:       contactGroupStringList(object, "contactIds"),
		Workspace:      contactGroupString(object["workspace"]),
	}
	if model.Workspace.IsNull() && !source.Workspace.IsNull() && !source.Workspace.IsUnknown() {
		model.Workspace = source.Workspace
	}
	if model.Contacts.IsNull() || len(model.Contacts.Elements()) == 0 {
		if !source.Contacts.IsNull() && !source.Contacts.IsUnknown() && (model.Contacts.IsNull() || len(source.Contacts.Elements()) == 0) {
			// The response omits the member list, or the configured list is
			// empty: keep the configured shape so an omitted attribute and an
			// explicitly empty list both converge.
			model.Contacts = source.Contacts
		} else if source.Contacts.IsNull() || source.Contacts.IsUnknown() {
			// Unconfigured: an empty member list is stored as null so an
			// omitted attribute converges.
			model.Contacts = types.ListNull(types.StringType)
		}
	}
	return model
}

// contactGroupString maps a scalar response field to a non-null string value;
// a missing, empty or non-string field yields the null string so callers can
// apply their preserve rules.
func contactGroupString(raw interface{}) types.String {
	if s, ok := raw.(string); ok && s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}

// contactGroupStringID accepts a non-empty string id and rejects anything
// else, including a JSON number, so a malformed response fails loudly instead
// of binding state to a stringified id.
func contactGroupStringID(raw interface{}) (string, bool) {
	s, ok := raw.(string)
	if !ok || s == "" {
		return "", false
	}
	return s, true
}

// contactGroupStringList maps the member list of one ListContactGroups entry.
// A missing member yields null so the caller can keep the configured value,
// while a present-but-empty array yields an empty list so removing the last
// member is still detected as a change.
func contactGroupStringList(object map[string]interface{}, key string) types.List {
	raw, present := object[key]
	if !present || raw == nil {
		return types.ListNull(types.StringType)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return types.ListNull(types.StringType)
	}
	elems := make([]attr.Value, 0, len(list))
	for _, v := range list {
		s, ok := v.(string)
		if !ok {
			return types.ListNull(types.StringType)
		}
		elems = append(elems, types.StringValue(s))
	}
	return types.ListValueMust(types.StringType, elems)
}
