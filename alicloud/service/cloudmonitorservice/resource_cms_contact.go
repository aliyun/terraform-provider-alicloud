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
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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
	contactTypeName   = "alicloud_cms_contact"
	contactProduct    = "Cms"
	contactAPIVersion = "2024-03-30"
	contactTimeout    = 5 * time.Minute
	// The ROA paths of the CMS 2.0 Contact family. Create and List share the
	// singular collection path, Update appends the contactId, and Delete uses
	// the plural path with the id list in the query string.
	contactCollectionPath = "/contact"
	contactDeletePath     = "/contacts"
)

var (
	_ resource.Resource                = (*contactResource)(nil)
	_ resource.ResourceWithImportState = (*contactResource)(nil)
)

func NewContactResource() resource.Resource {
	return &contactResource{}
}

type contactResource struct {
	fwadapt.ResourceBase
}

type contactResourceModel struct {
	Id          types.String `tfsdk:"id"`
	ContactId   types.String `tfsdk:"contact_id"`
	Name        types.String `tfsdk:"name"`
	Email       types.String `tfsdk:"email"`
	Phone       types.String `tfsdk:"phone"`
	PhoneCode   types.String `tfsdk:"phone_code"`
	ImUserIds   types.Map    `tfsdk:"im_user_ids"`
	Lang        types.String `tfsdk:"lang"`
	Workspace   types.String `tfsdk:"workspace"`
	GroupList   types.List   `tfsdk:"group_list"`
	EmailVerify types.Bool   `tfsdk:"email_verify"`
	PhoneVerify types.Bool   `tfsdk:"phone_verify"`
	UpdateTime  types.String `tfsdk:"update_time"`
}

func (r *contactResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = contactTypeName
}

func (r *contactResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a CMS 2.0 contact resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the contact. Same as `contact_id`.",
			},
			"contact_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the contact, returned by CreateContact.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the contact.",
			},
			"email": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The email address of the contact. The value is not reconciled from the API, so the configured value is authoritative and out-of-band changes are not detectable. Removing the attribute clears the stored address on update.",
			},
			"phone": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The phone number of the contact. Only Chinese mainland phone numbers are currently supported. The value is not reconciled from the API, so the configured value is authoritative and out-of-band changes are not detectable. Removing the attribute clears the stored number on update.",
			},
			"phone_code": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The country code of the phone number, such as `0086`. The value is not reconciled from the API, so the configured value is authoritative and out-of-band changes are not detectable. Removing the attribute clears the stored country code on update.",
			},
			"im_user_ids": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.Map{
					contactRetainedMapPlanModifier{},
				},
				Description: "The IM user IDs of the contact. The map key is the IM type, such as `DING` or `WEIXIN`, and the value is the corresponding user ID. The bindings are not reconciled from the API, so the configured value is authoritative and out-of-band changes are not detectable. Configure an empty map to clear all IM bindings on update; removing the attribute keeps the bindings unchanged.",
			},
			"lang": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf("zh_CN", "en_US"),
				},
				PlanModifiers: []planmodifier.String{
					contactRetainedStringPlanModifier{},
				},
				Description: "The language of the notification messages sent to the contact. Valid values: `zh_CN`, `en_US`. Removing the attribute from the configuration keeps the language unchanged: the API rejects an empty language, so the value cannot be cleared.",
			},
			"workspace": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					contactWorkspaceNonEmptyValidator{},
				},
				PlanModifiers: []planmodifier.String{
					contactRetainedStringPlanModifier{},
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the CMS workspace the contact belongs to. Omit it to use the default workspace of the account; an empty string is rejected because the API selects the default workspace only when the field is absent. The value is immutable after creation, and the state keeps the workspace ListContacts reports — the named workspace for contacts created in one, the account default workspace name for unconfigured contacts — so an imported contact converges instead of being replaced.",
			},
			"group_list": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The names of the contact groups the contact belongs to. The membership is managed by the contact group resources.",
			},
			"email_verify": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the email address of the contact has been verified.",
			},
			"phone_verify": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the phone number of the contact has been verified.",
			},
			"update_time": schema.StringAttribute{
				Computed:    true,
				Description: "The last update time of the contact, in `yyyy-MM-dd HH:mm:ss` format.",
			},
		},
	}
}

// contactRetainedStringPlanModifier settles the planned value of a retained
// string attribute when the configuration omits it: removing the attribute
// keeps the stored value instead of clearing it, because the API either
// rejects the empty value (lang), never reports the cleared value the way the
// scalar channels do (im_user_ids), or keeps the contact in the workspace the
// state already records (workspace). A value the API reports is carried into
// the plan so the read-back converges, and a value the API reports as absent
// settles to null so the plan converges as well instead of showing a
// permanent value that is only known after apply.
type contactRetainedStringPlanModifier struct{}

func (m contactRetainedStringPlanModifier) Description(context.Context) string {
	return "Retains the value of the state when the attribute is not configured, and settles an unreported value to null."
}

func (m contactRetainedStringPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m contactRetainedStringPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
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

// contactRetainedMapPlanModifier is the map counterpart of
// contactRetainedStringPlanModifier, used for im_user_ids: the API never
// reports an empty map, so a contact without IM bindings keeps the attribute
// null while a contact with bindings keeps them in the plan on update.
type contactRetainedMapPlanModifier struct{}

func (m contactRetainedMapPlanModifier) Description(context.Context) string {
	return "Retains the value of the state when the attribute is not configured, and settles an unreported value to null."
}

func (m contactRetainedMapPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m contactRetainedMapPlanModifier) PlanModifyMap(ctx context.Context, req planmodifier.MapRequest, resp *planmodifier.MapResponse) {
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
		resp.PlanValue = types.MapNull(types.StringType)
		return
	}
	resp.PlanValue = req.StateValue
}

// contactWorkspaceNonEmptyValidator rejects an explicitly empty workspace: the
// API selects the default workspace of the account only when the field is
// absent, so an empty string could never converge with the workspace
// ListContacts reports for the contact.
type contactWorkspaceNonEmptyValidator struct{}

func (v contactWorkspaceNonEmptyValidator) Description(context.Context) string {
	return "The workspace must not be an empty string; omit the attribute to use the default workspace."
}

func (v contactWorkspaceNonEmptyValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v contactWorkspaceNonEmptyValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Workspace",
			"The workspace must not be empty. Omit the attribute to create the contact in the default workspace of the account.")
	}
}

func (r *contactResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan contactResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body, err := contactRequestBody(plan, nil)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: building CreateContact request", contactTypeName),
			err.Error(),
		)
		return
	}

	// CreateContact has no idempotency token, so the conservative
	// NonIdempotentWritePolicy governs retries: only the pre-execution
	// FrequencyLimit rejection and throttling wait, transport and 5xx errors
	// fail instead of risking a duplicate contact. autoRetry=false keeps
	// helper.RetryWithPolicy the single owner of retries.
	response, err := helper.RetryWithPolicy(ctx, contactTimeout,
		helper.NonIdempotentWritePolicy().WithExtraCodes(contactRetryCodes...),
		func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaPost(contactProduct, contactAPIVersion, contactCollectionPath, nil, nil, body, false)
		})
	// The response and the body carry contact channels, so both are masked
	// before the debug log can print them.
	if logs.DebugOn() {
		logs.AddDebug("CreateContact", contactRedacted(response), contactRedacted(body))
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateContact", contactTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, contactTypeName, contactCollectionPath, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	id, ok := contactStringID(response["contactId"])
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading contactId", contactTypeName),
			fmt.Sprintf("CreateContact did not return a non-empty string contactId. Response: %v", response),
		)
		return
	}

	object, err := contactFind(ctx, r.Meta(), id, contactConfiguredWorkspace(plan.Workspace))
	if err != nil {
		// Keep the created ID in state so the contact stays trackable even when
		// the read-back fails; Terraform marks the resource as tainted. The
		// computed attributes the plan cannot know yet settle to null so the
		// persisted model carries no unknown values.
		plan.Id = types.StringValue(id)
		plan.ContactId = types.StringValue(id)
		contactSettlePlanUnknowns(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling ListContacts", contactTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListContacts", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		// Same taint path for a contact that is not visible yet: the identity
		// is persisted and the unknowns settle so the state is fully known.
		plan.Id = types.StringValue(id)
		plan.ContactId = types.StringValue(id)
		contactSettlePlanUnknowns(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: contact %s is not visible in ListContacts yet", contactTypeName, id),
			"CreateContact succeeded but the contact cannot be read back yet. Run terraform refresh to re-read the contact.",
		)
		return
	}

	model := contactStateFromObject(object, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *contactResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state contactResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ContactId.ValueString()
	if id == "" {
		id = state.Id.ValueString()
	}
	if id == "" {
		return
	}

	object, err := contactFind(ctx, r.Meta(), id, contactConfiguredWorkspace(state.Workspace))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListContacts", contactTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListContacts", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model := contactStateFromObject(object, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *contactResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan contactResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The prior state guides channel clearing: a channel the state tracked is
	// cleared when the plan dropped it, while a channel the state never
	// carried — e.g. null right after an import — is left out of the request
	// so the value stored server-side survives the update.
	var state contactResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := plan.ContactId.ValueString()
	if id == "" {
		id = plan.Id.ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing id", contactTypeName),
			"cannot update the contact without contact_id",
		)
		return
	}

	body, err := contactRequestBody(plan, &state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: building UpdateContact request", contactTypeName),
			err.Error(),
		)
		return
	}

	action := contactItemPath(id)
	// UpdateContact targets one contact by id, so the idempotent
	// DefaultWritePolicy governs retries. autoRetry=false keeps
	// helper.RetryWithPolicy the single owner of retries.
	response, err := helper.RetryWithPolicy(ctx, contactTimeout,
		helper.DefaultWritePolicy().WithExtraCodes(contactRetryCodes...),
		func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaPatch(contactProduct, contactAPIVersion, action, nil, nil, body, false)
		})
	// The response and the body carry contact channels, so both are masked
	// before the debug log can print them.
	if logs.DebugOn() {
		logs.AddDebug("UpdateContact", contactRedacted(response), contactRedacted(body))
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateContact", contactTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err := contactFind(ctx, r.Meta(), id, contactConfiguredWorkspace(plan.Workspace))
	if err != nil || object == nil {
		// The update was accepted but the read-back is inconclusive. The planned
		// model keeps the real identity and the computed attributes the plan
		// cannot know yet settle to null, so the next refresh reconciles it.
		plan.Id = types.StringValue(id)
		plan.ContactId = types.StringValue(id)
		contactSettlePlanUnknowns(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s after update: calling ListContacts", contactTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListContacts", errs.AlibabaCloudSdkGoERROR).Error(),
			)
		} else {
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Updating %s: contact %s is not visible in ListContacts yet", contactTypeName, id),
				"UpdateContact succeeded but the contact cannot be read back yet. Run terraform refresh to re-read the contact.",
			)
		}
		return
	}

	model := contactStateFromObject(object, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *contactResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state contactResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ContactId.ValueString()
	if id == "" {
		id = state.Id.ValueString()
	}
	if id == "" {
		return
	}

	service := CmsServiceV2{client: r.Meta()}
	if err := service.DeleteCmsContactWithId(ctx, id); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteContacts", contactTypeName),
			err.Error(),
		)
	}
}

func (r *contactResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// contactRequestBody builds the CreateContact or UpdateContact body. Create
// additionally carries the workspace; every other field is updatable. An
// omitted field retains the stored value server-side, so an update sends an
// explicit empty string to clear the email, phone or phone_code channel when
// the configuration removed a channel the state tracked, and the cleared
// value is what the read-back reports. A channel the state never carried —
// one that was not configured, or null after an import because the
// sensitive channels are not reconciled from the API — is omitted instead,
// so an update right after an import keeps the channels stored server-side
// rather than silently clearing them. lang is the exception: the API
// rejects an empty language with Invalidlang, so it is only sent when
// configured and removal from the configuration keeps the server-side
// value. im_user_ids is the other exception, sent as an explicit empty
// object to clear every binding because the response never reports an
// empty map the way the scalar fields report their cleared values; a null
// map leaves the member out and keeps the bindings. prior is the state the
// update starts from, nil for create, where no channel can be cleared.
func contactRequestBody(model contactResourceModel, prior *contactResourceModel) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"name": model.Name.ValueString(),
	}
	// The retained channels default to null on create; on update they carry
	// what the state tracked, so only a removal of a tracked channel clears.
	retainedEmail, retainedPhone, retainedPhoneCode := types.StringNull(), types.StringNull(), types.StringNull()
	if prior != nil {
		retainedEmail, retainedPhone, retainedPhoneCode = prior.Email, prior.Phone, prior.PhoneCode
	}
	contactBodyChannel := func(key string, value, retained types.String) {
		if v := value.ValueString(); !value.IsNull() && !value.IsUnknown() && v != "" {
			body[key] = v
		} else if !retained.IsNull() && !retained.IsUnknown() {
			body[key] = ""
		}
	}
	contactBodyChannel("email", model.Email, retainedEmail)
	contactBodyChannel("phone", model.Phone, retainedPhone)
	contactBodyChannel("phoneCode", model.PhoneCode, retainedPhoneCode)
	if v := model.Lang.ValueString(); !model.Lang.IsNull() && !model.Lang.IsUnknown() && v != "" {
		body["lang"] = v
	}
	if prior == nil {
		if v := model.Workspace.ValueString(); !model.Workspace.IsNull() && v != "" {
			body["workspace"] = v
		}
	}
	if !model.ImUserIds.IsNull() && !model.ImUserIds.IsUnknown() {
		imUserIds, err := contactImUserIdsFromMap(model.ImUserIds)
		if err != nil {
			return nil, err
		}
		// An explicitly empty map requests clearing all IM bindings; a null
		// map leaves the member out, and the schema documents only the
		// empty-map form as the way to clear.
		body["imUserIds"] = imUserIds
	}
	return body, nil
}

// contactImUserIdsFromMap converts the configured im_user_ids into the request
// form, an object of strings.
func contactImUserIdsFromMap(value types.Map) (map[string]interface{}, error) {
	elems := value.Elements()
	result := make(map[string]interface{}, len(elems))
	for k, v := range elems {
		s, ok := v.(types.String)
		if !ok || s.IsNull() || s.IsUnknown() {
			return nil, fmt.Errorf("im_user_ids[%q] is not a known string", k)
		}
		result[k] = s.ValueString()
	}
	return result, nil
}

// contactItemPath appends the contactId as one escaped path segment.
func contactItemPath(id string) string {
	return fmt.Sprintf("%s/%s", contactCollectionPath, url.PathEscape(id))
}

// contactConfiguredWorkspace dereferences a configured workspace into the
// pointer the ListContacts filter expects; a null, unknown or empty workspace
// stays nil so the listing is not narrowed and the widest view is kept.
func contactConfiguredWorkspace(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	if v := value.ValueString(); v != "" {
		return &v
	}
	return nil
}

// contactIdsQuery encodes the ids as the JSON array the ROA query parameter
// expects, so a quote or backslash in an imported id cannot break the query.
func contactIdsQuery(ids []string) *string {
	encoded, err := json.Marshal(ids)
	if err != nil {
		// json.Marshal of []string cannot fail.
		return helper.StringPointer(fmt.Sprintf("%v", ids))
	}
	return helper.StringPointer(string(encoded))
}

// contactStateFromObject maps one ListContacts entry into the resource model.
// ListContacts reports the workspace the contact lives in — the named
// workspace for contacts created in one, the account default workspace name
// for unconfigured contacts — so the state adopts the reported value and an
// imported contact converges; a contact whose response omits the field keeps
// the stored value instead. The sensitive contact channels — email, phone,
// phone_code and im_user_ids — are never reconciled from the response: the
// configured value is authoritative, following the ssl_certificates_service_contact
// convention. Terraform omits sensitive attributes from generated import
// configurations, so reconciling the plaintext values ListContacts reports
// would make the first plan after import report changes on every channel
// forever; out-of-band changes to them are not detectable instead.
func contactStateFromObject(object map[string]interface{}, source contactResourceModel) contactResourceModel {
	id, _ := contactStringID(object["contactId"])
	model := contactResourceModel{
		Id:          types.StringValue(id),
		ContactId:   types.StringValue(id),
		Name:        contactString(object["name"]),
		Email:       contactRetainedString(source.Email),
		Phone:       contactRetainedString(source.Phone),
		PhoneCode:   contactRetainedString(source.PhoneCode),
		ImUserIds:   contactRetainedMap(source.ImUserIds),
		Lang:        contactString(object["lang"]),
		Workspace:   contactString(object["workspace"]),
		GroupList:   contactStringList(object["groupList"]),
		EmailVerify: contactBool(object["emailVerify"]),
		PhoneVerify: contactBool(object["phoneVerify"]),
		UpdateTime:  contactString(object["updateTime"]),
	}
	if model.Workspace.IsNull() && !source.Workspace.IsNull() && !source.Workspace.IsUnknown() {
		model.Workspace = source.Workspace
	}
	return model
}

// contactRetainedString returns the stored sensitive string channel: a known
// state value is authoritative, and a null one stays null because the channel
// was never configured or was cleared by the update that planned null.
func contactRetainedString(value types.String) types.String {
	if !value.IsNull() && !value.IsUnknown() {
		return value
	}
	return types.StringNull()
}

// contactRetainedMap is the map counterpart of contactRetainedString for
// im_user_ids: the configured bindings are authoritative, including an
// explicitly empty map that stands for no bindings.
func contactRetainedMap(value types.Map) types.Map {
	if !value.IsNull() && !value.IsUnknown() {
		return value
	}
	return types.MapNull(types.StringType)
}

// contactSettlePlanUnknowns settles the computed attributes of a plan that is
// persisted without a read-back (the create or update call succeeded but
// ListContacts failed or did not see the contact yet). A persisted model must
// be fully known, so every attribute the plan cannot know yet settles to null
// and the next refresh reconciles the real values, following the fwKnownValue
// convention of the dts and tag packages.
func contactSettlePlanUnknowns(plan *contactResourceModel) {
	plan.Workspace = fwKnownValue(plan.Workspace).(types.String)
	plan.Lang = fwKnownValue(plan.Lang).(types.String)
	plan.ImUserIds = fwKnownValue(plan.ImUserIds).(types.Map)
	plan.GroupList = fwKnownValue(plan.GroupList).(types.List)
	plan.EmailVerify = fwKnownValue(plan.EmailVerify).(types.Bool)
	plan.PhoneVerify = fwKnownValue(plan.PhoneVerify).(types.Bool)
	plan.UpdateTime = fwKnownValue(plan.UpdateTime).(types.String)
}

// fwKnownValue returns value with every unknown settled to the known null of
// its type, recursively for collections. Known values pass through unchanged.
func fwKnownValue(value attr.Value) attr.Value {
	switch v := value.(type) {
	case types.String:
		if v.IsUnknown() {
			return types.StringNull()
		}
	case types.Bool:
		if v.IsUnknown() {
			return types.BoolNull()
		}
	case types.Int64:
		if v.IsUnknown() {
			return types.Int64Null()
		}
	case types.Float64:
		if v.IsUnknown() {
			return types.Float64Null()
		}
	case types.List:
		if v.IsUnknown() {
			return types.ListNull(v.ElementType(context.Background()))
		}
		if !v.IsNull() {
			items := []attr.Value{}
			for _, item := range v.Elements() {
				items = append(items, fwKnownValue(item))
			}
			return types.ListValueMust(v.ElementType(context.Background()), items)
		}
	case types.Set:
		if v.IsUnknown() {
			return types.SetNull(v.ElementType(context.Background()))
		}
		if !v.IsNull() {
			items := []attr.Value{}
			for _, item := range v.Elements() {
				items = append(items, fwKnownValue(item))
			}
			return types.SetValueMust(v.ElementType(context.Background()), items)
		}
	case types.Map:
		if v.IsUnknown() {
			return types.MapNull(v.ElementType(context.Background()))
		}
		if !v.IsNull() {
			items := map[string]attr.Value{}
			for key, item := range v.Elements() {
				items[key] = fwKnownValue(item)
			}
			return types.MapValueMust(v.ElementType(context.Background()), items)
		}
	case types.Object:
		if v.IsUnknown() {
			return types.ObjectNull(v.AttributeTypes(context.Background()))
		}
		if !v.IsNull() {
			items := map[string]attr.Value{}
			for key, item := range v.Attributes() {
				items[key] = fwKnownValue(item)
			}
			return types.ObjectValueMust(v.AttributeTypes(context.Background()), items)
		}
	}
	return value
}

// contactStringID accepts a non-empty string id and rejects anything else,
// including a JSON number, so a malformed response fails loudly instead of
// binding state to a stringified id.
func contactStringID(raw interface{}) (string, bool) {
	s, ok := raw.(string)
	if !ok || s == "" {
		return "", false
	}
	return s, true
}

func contactString(raw interface{}) types.String {
	if s, ok := raw.(string); ok && s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}

func contactBool(raw interface{}) types.Bool {
	if b, ok := raw.(bool); ok {
		return types.BoolValue(b)
	}
	return types.BoolNull()
}

func contactStringMap(raw interface{}) types.Map {
	m, ok := raw.(map[string]interface{})
	if !ok || len(m) == 0 {
		return types.MapNull(types.StringType)
	}
	elems := make(map[string]attr.Value, len(m))
	for k, v := range m {
		s, ok := v.(string)
		if !ok {
			return types.MapNull(types.StringType)
		}
		elems[k] = types.StringValue(s)
	}
	return types.MapValueMust(types.StringType, elems)
}

func contactStringList(raw interface{}) types.List {
	list, ok := raw.([]interface{})
	if !ok || len(list) == 0 {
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
