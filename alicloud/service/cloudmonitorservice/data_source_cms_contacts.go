package cloudmonitorservice

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const contactsDataSourceTypeName = "alicloud_cms_contacts"

var (
	_ datasource.DataSource              = &contactsDataSource{}
	_ datasource.DataSourceWithConfigure = &contactsDataSource{}
)

func NewContactsDataSource() datasource.DataSource {
	return &contactsDataSource{}
}

type contactsDataSource struct {
	fwadapt.DataSourceBase
}

type contactsDataSourceModel struct {
	Id                     types.String          `tfsdk:"id"`
	Ids                    types.List            `tfsdk:"ids"`
	NameRegex              types.String          `tfsdk:"name_regex"`
	Name                   types.String          `tfsdk:"name"`
	Email                  types.String          `tfsdk:"email"`
	Phone                  types.String          `tfsdk:"phone"`
	GroupId                types.String          `tfsdk:"group_id"`
	QueryUngroupedContacts types.Bool            `tfsdk:"query_ungrouped_contacts"`
	Workspace              types.String          `tfsdk:"workspace"`
	OutputFile             types.String          `tfsdk:"output_file"`
	Contacts               []contactsObjectModel `tfsdk:"contacts"`
}

type contactsObjectModel struct {
	ContactId   types.String `tfsdk:"contact_id"`
	Name        types.String `tfsdk:"name"`
	Email       types.String `tfsdk:"email"`
	Phone       types.String `tfsdk:"phone"`
	ImUserIds   types.Map    `tfsdk:"im_user_ids"`
	Lang        types.String `tfsdk:"lang"`
	Workspace   types.String `tfsdk:"workspace"`
	GroupList   types.List   `tfsdk:"group_list"`
	EmailVerify types.Bool   `tfsdk:"email_verify"`
	PhoneVerify types.Bool   `tfsdk:"phone_verify"`
	UpdateTime  types.String `tfsdk:"update_time"`
}

var contactsObjectAttrTypes = map[string]attr.Type{
	"contact_id":   types.StringType,
	"name":         types.StringType,
	"email":        types.StringType,
	"phone":        types.StringType,
	"im_user_ids":  types.MapType{ElemType: types.StringType},
	"lang":         types.StringType,
	"workspace":    types.StringType,
	"group_list":   types.ListType{ElemType: types.StringType},
	"email_verify": types.BoolType,
	"phone_verify": types.BoolType,
	"update_time":  types.StringType,
}

// The provider binary serves the SDKv2 and framework providers merged over
// protocol version 5 (tf5server in main.go). Protocol version 5 has no
// representation for nested attributes, so per-field sensitivity inside the
// contacts list cannot be expressed there: a schema.ListNestedAttribute
// declaration fails to convert with "protocol version 5 cannot have Attributes
// set". The contacts list therefore stays a plain ObjectType list and is
// marked Sensitive as a whole, which redacts the contact channels (email,
// phone, im_user_ids) from plan and apply output at the cost of also redacting
// contact_id, name and group_list; the separate ids attribute stays readable.
// contactsNameRegexValidator rejects a `name_regex` that cannot compile, so
// the mismatch surfaces at plan time and no request is sent.
type contactsNameRegexValidator struct{}

func (v contactsNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v contactsNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v contactsNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *contactsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = contactsDataSourceTypeName
}

func (d *contactsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of CMS 2.0 contacts available in the account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of contact IDs used to filter the results. When set, the configured list is preserved as-is in the exported `ids` (including missing, duplicate and reordered ids) and only `contacts` is narrowed to the intersection of the configured IDs and the other filters, so an explicitly empty list yields no contacts. When omitted, `ids` is computed from the matched contacts.",
			},
			"name_regex": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					contactsNameRegexValidator{},
				},
				Description: "A regex string to filter results by contact name. The filter is applied on the provider side after all pages are read.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the contact, matched by substring. It is sent to the server as the `name` filter and also applied on the provider side, because the server drops it when `query_ungrouped_contacts` is set.",
			},
			"email": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The email address of the contact, sent to the server as the `email` filter and also applied on the provider side, because the server drops it when `query_ungrouped_contacts` is set. It is marked sensitive so the filter value is redacted from the plan output, matching the exported contact channels.",
			},
			"phone": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The phone number of the contact, sent to the server as the `phone` filter and also applied on the provider side, because the server drops it when `query_ungrouped_contacts` is set. It is marked sensitive so the filter value is redacted from the plan output, matching the exported contact channels.",
			},
			"group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of a contact group. Only contacts that belong to the group are returned. The group is resolved before listing, so a group id that matches no group returns no contacts instead of every contact of the account.",
			},
			"query_ungrouped_contacts": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to return only the contacts that belong to no contact group, sent to the server as the `queryUngroupedContacts` filter. It cannot be combined with `group_id`, which selects the members of one group. The server ignores the other contact filters once this one is sent, so they are re-applied on the provider side.",
			},
			"workspace": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the CMS workspace, sent to the server as the `workspace` filter.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "Save the result to the file after running the data source. The file is created with owner-only permissions because the records carry contact channels.",
			},
			"contacts": schema.ListAttribute{
				Computed:    true,
				Sensitive:   true,
				ElementType: types.ObjectType{AttrTypes: contactsObjectAttrTypes},
				Description: "A list of contacts that match the configured filters, marked sensitive as a whole so the contact channels (email, phone, im_user_ids) are redacted from plan and apply output; contact_id, name and group_list are redacted too, while the separate ids attribute stays readable. The phone country code is not returned by ListContacts and therefore not exported.",
			},
		},
	}
}

func (d *contactsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state contactsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := state.NameRegex.ValueString(); !state.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", contactsDataSourceTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	// A configured group_id selects the members of that contact group. The
	// group is resolved first because ListContacts silently ignores a groupId
	// that matches no group and would return every contact of the account: a
	// group that matches nothing owns no contacts, so the result is empty
	// without a listing. The members of the resolved group are also
	// intersected locally, so the result cannot depend on how the server
	// narrows the groupId query parameter.
	groupIdConfigured := !state.GroupId.IsNull() && !state.GroupId.IsUnknown() && state.GroupId.ValueString() != ""

	// query_ungrouped_contacts selects the contacts that belong to no contact
	// group, which is the complement of group_id: a member of the requested
	// group is by definition grouped. Combining the two filters asks for a
	// disjoint intersection, so the conflict is reported instead of letting
	// ListContacts decide which one to ignore.
	ungroupedOnly := !state.QueryUngroupedContacts.IsNull() && !state.QueryUngroupedContacts.IsUnknown() && state.QueryUngroupedContacts.ValueBool()
	if ungroupedOnly && groupIdConfigured {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: conflicting filters", contactsDataSourceTypeName),
			"query_ungrouped_contacts and group_id select disjoint sets of contacts; configure one of them.",
		)
		return
	}
	var groupMembers map[string]bool
	if groupIdConfigured {
		group, err := contactsLookupGroup(ctx, d.Meta(), state.GroupId.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", contactsDataSourceTypeName, contactsGroupListAction),
				err.Error(),
			)
			return
		}
		if group != nil {
			groupMembers = contactsGroupMemberSet(group)
		}
	}

	// The name, email, and phone filters are re-applied locally as well:
	// ListContacts drops them once queryUngroupedContacts is sent, so without a
	// local check the ungrouped listing would widen to every contact that
	// belongs to no group instead of the requested intersection.
	nameFilter := contactStringFilter(state.Name)
	emailFilter := contactStringFilter(state.Email)
	phoneFilter := contactStringFilter(state.Phone)

	// A configured ids list selects the intersection with the listed
	// contacts: an explicitly empty list stays empty instead of falling back
	// to the unfiltered set, and the ids are also checked locally after the
	// listing so the result cannot depend on how the server narrows the
	// contactIds query parameter. The local check runs against a set, so a
	// long ids list does not turn the intersection into a scan per contact.
	idsConfigured := !state.Ids.IsNull() && !state.Ids.IsUnknown()
	var idsFilter *[]string
	ids := contactStringListValues(state.Ids)
	if len(ids) > 0 {
		idsFilter = &ids
	}
	var idSet map[string]bool
	if idsConfigured {
		idSet = make(map[string]bool, len(ids))
		for _, id := range ids {
			idSet[id] = true
		}
	}

	// The listing runs only when it can contribute entries. An explicitly
	// empty ids list and a resolved group with no members can only produce
	// an empty result, so the pagination is skipped instead of reading the
	// account for rows that are all filtered out locally; a group id that
	// matches no group falls through with no listing for the same reason,
	// because no contact can belong to it, and ListContacts would ignore the
	// filter and return every contact of the account, so the empty result
	// stands.
	needList := !groupIdConfigured || groupMembers != nil
	if idsConfigured && len(ids) == 0 {
		needList = false
	}
	if groupMembers != nil && len(groupMembers) == 0 {
		needList = false
	}
	var items []map[string]interface{}
	if needList {
		var err error
		items, err = contactsList(ctx, d.Meta(), idsFilter, stringValuePtr(state.Name), stringValuePtr(state.Phone), stringValuePtr(state.Email), stringValuePtr(state.GroupId), stringValuePtr(state.Workspace), ungroupedOnly, nil, false)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", contactsDataSourceTypeName, contactsListAction),
				err.Error(),
			)
			return
		}
	}

	result := make([]map[string]interface{}, 0, len(items))
	for _, object := range items {
		if nameRegex != nil && !nameRegex.MatchString(contactObjectName(object)) {
			continue
		}
		// The substring match mirrors how the server narrows the same
		// parameters, so an entry the server kept with the filter applied is
		// never dropped here, and the entries a server that ignored the filter
		// returned are narrowed to the configured value.
		if nameFilter != "" && !strings.Contains(contactObjectName(object), nameFilter) {
			continue
		}
		if emailFilter != "" && !strings.Contains(contactObjectText(object, "email"), emailFilter) {
			continue
		}
		if phoneFilter != "" && !strings.Contains(contactObjectText(object, "phone"), phoneFilter) {
			continue
		}
		if idSet != nil && !idSet[contactObjectID(object)] {
			continue
		}
		if groupMembers != nil && !groupMembers[contactObjectID(object)] {
			continue
		}
		// The ungrouped filter is also checked locally against the group list
		// of each entry, so the result cannot depend on how the server narrows
		// the queryUngroupedContacts query parameter: an entry that reports a
		// non-empty group list is grouped no matter what the server returned.
		if ungroupedOnly && len(contactObjectGroups(object)) > 0 {
			continue
		}
		result = append(result, object)
	}

	objects, contactIds, records := contactsStateFromObjects(result)

	state.Id = types.StringValue(helper.DataResourceIdHash([]string{
		contactJoinValues(ids),
		state.NameRegex.ValueString(),
		state.Name.ValueString(),
		state.Email.ValueString(),
		state.Phone.ValueString(),
		state.GroupId.ValueString(),
		contactBoolHashValue(state.QueryUngroupedContacts),
		state.Workspace.ValueString(),
	}))
	// A configured ids list is preserved in the returned state: Terraform
	// requires a configured data source argument to keep its value, so the
	// intersection with the other filters is reported only through contacts.
	// When ids is omitted, the computed output lists the matched contact ids.
	if !idsConfigured {
		idsList, diags := types.ListValueFrom(ctx, types.StringType, contactIds)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		state.Ids = idsList
	}
	state.Contacts = objects
	if err := contactsWriteOutputFile(state.OutputFile, records); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", contactsDataSourceTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// contactsStateFromObjects converts the ListContacts entries into the data
// source object list, the id list, and the raw records kept for output_file.
func contactsStateFromObjects(items []map[string]interface{}) ([]contactsObjectModel, []string, []map[string]interface{}) {
	objects := make([]contactsObjectModel, 0, len(items))
	contactIds := make([]string, 0, len(items))
	records := make([]map[string]interface{}, 0, len(items))
	for _, object := range items {
		id := contactObjectID(object)
		contactIds = append(contactIds, id)
		objects = append(objects, contactsObjectModel{
			ContactId:   types.StringValue(id),
			Name:        contactString(object["name"]),
			Email:       contactString(object["email"]),
			Phone:       contactString(object["phone"]),
			ImUserIds:   contactStringMap(object["imUserIds"]),
			Lang:        contactString(object["lang"]),
			Workspace:   contactString(object["workspace"]),
			GroupList:   contactStringList(object["groupList"]),
			EmailVerify: contactBool(object["emailVerify"]),
			PhoneVerify: contactBool(object["phoneVerify"]),
			UpdateTime:  contactString(object["updateTime"]),
		})
		records = append(records, object)
	}
	return objects, contactIds, records
}

// contactStringListValues extracts the known strings of a types.List.
func contactStringListValues(value types.List) []string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	values := make([]string, 0, len(value.Elements()))
	for _, v := range value.Elements() {
		s, ok := v.(types.String)
		if !ok || s.IsNull() || s.IsUnknown() {
			continue
		}
		values = append(values, s.ValueString())
	}
	return values
}

// contactStringFilter renders an optional string filter for the local guard:
// an unset, unknown, or empty filter matches everything and is skipped, and a
// configured filter matches by substring, mirroring how the server narrows
// the same query parameter.
func contactStringFilter(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

// stringValuePtr converts an optional string attribute into the pointer form
// the ListContacts query takes, nil when unset.
func stringValuePtr(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	v := value.ValueString()
	return &v
}

func contactJoinValues(values []string) string {
	result := ""
	for i, v := range values {
		if i > 0 {
			result += ","
		}
		result += v
	}
	return result
}

// contactObjectName extracts the string name of one ListContacts entry.
func contactObjectName(object map[string]interface{}) string {
	return contactObjectText(object, "name")
}

// contactObjectText extracts the plain string of one ListContacts entry
// field, used by the local filter guards; a missing or non-string value
// reads as the empty string, which matches no non-empty filter.
func contactObjectText(object map[string]interface{}, key string) string {
	s, _ := object[key].(string)
	return s
}

// contactObjectGroups extracts the group names of one ListContacts entry; a
// contact that belongs to no group reports a missing or empty groupList, so
// an ungrouped entry yields an empty slice.
func contactObjectGroups(object map[string]interface{}) []string {
	list, _ := object["groupList"].([]interface{})
	groups := make([]string, 0, len(list))
	for _, v := range list {
		if s, ok := v.(string); ok {
			groups = append(groups, s)
		}
	}
	return groups
}

// contactBoolHashValue renders a bool filter for the data source id hash: the
// literal true/false keeps distinct filter values distinct ids, and an unset
// filter contributes an empty string.
func contactBoolHashValue(value types.Bool) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	if value.ValueBool() {
		return "true"
	}
	return "false"
}

// contactsWriteOutputFile exports the records to the configured output_file.
// The records carry contact channels, so the file is written with the
// owner-only permission mode.
func contactsWriteOutputFile(output types.String, records []map[string]interface{}) error {
	if output.IsNull() || output.IsUnknown() || output.ValueString() == "" {
		return nil
	}
	return helper.WriteToFilePrivate(output.ValueString(), records)
}
