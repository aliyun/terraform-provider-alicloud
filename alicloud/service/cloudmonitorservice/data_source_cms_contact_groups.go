package cloudmonitorservice

import (
	"context"
	"fmt"
	"regexp"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const contactGroupsDataSourceTypeName = "alicloud_cms_contact_groups"

// contactGroupStringValuePtr dereferences a configured string filter into the
// pointer the ROA query expects; a null or unknown filter stays nil so the
// parameter is simply not sent.
func contactGroupStringValuePtr(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	v := value.ValueString()
	return &v
}

var (
	_ datasource.DataSource              = &contactGroupsDataSource{}
	_ datasource.DataSourceWithConfigure = &contactGroupsDataSource{}
)

func NewContactGroupsDataSource() datasource.DataSource {
	return &contactGroupsDataSource{}
}

type contactGroupsDataSource struct {
	fwadapt.DataSourceBase
}

type contactGroupsDataSourceModel struct {
	Id         types.String               `tfsdk:"id"`
	Ids        types.List                 `tfsdk:"ids"`
	NameRegex  types.String               `tfsdk:"name_regex"`
	Name       types.String               `tfsdk:"name"`
	Workspace  types.String               `tfsdk:"workspace"`
	OutputFile types.String               `tfsdk:"output_file"`
	Groups     []contactGroupsObjectModel `tfsdk:"groups"`
}

type contactGroupsObjectModel struct {
	ContactGroupId types.String `tfsdk:"contact_group_id"`
	Name           types.String `tfsdk:"name"`
	Contacts       types.List   `tfsdk:"contacts"`
	Workspace      types.String `tfsdk:"workspace"`
}

var contactGroupsObjectAttrTypes = map[string]attr.Type{
	"contact_group_id": types.StringType,
	"name":             types.StringType,
	"contacts":         types.ListType{ElemType: types.StringType},
	"workspace":        types.StringType,
}

// The groups element type is spelled inline as types.ObjectType so the
// schema declaration carries the nested attribute list directly: the docs
// consistency gate reads the framework schema from source, and a var.ElemType
// selector form leaves the nested attributes unresolvable.

// contactGroupsNameRegexValidator rejects a `name_regex` that cannot compile,
// so the mismatch surfaces at plan time and no request is sent.
type contactGroupsNameRegexValidator struct{}

func (v contactGroupsNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v contactGroupsNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v contactGroupsNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *contactGroupsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = contactGroupsDataSourceTypeName
}

func (d *contactGroupsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of CMS 2.0 contact groups available in the account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of contact group IDs used to filter the results. When omitted, all contact groups that match the other filters are returned; when set, the returned list is the intersection of the configured IDs and the other filters, so an explicitly empty list yields no groups.",
			},
			"name_regex": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					contactGroupsNameRegexValidator{},
				},
				Description: "A regex string to filter results by contact group name. The filter is applied on the provider side after all pages are read.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the contact group, sent to the server as the `name` filter.",
			},
			"workspace": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the CMS workspace, sent to the server as the `workspace` filter.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "Save the result to the file after running the data source.",
			},
			"groups": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: contactGroupsObjectAttrTypes},
				Description: "A list of contact groups that match the configured filters. Each element contains the core fields returned by ListContactGroups.",
			},
		},
	}
}

func (d *contactGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state contactGroupsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := state.NameRegex.ValueString(); !state.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", contactGroupsDataSourceTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	// A configured ids list selects the intersection with the listed groups:
	// an explicitly empty list stays empty instead of falling back to the
	// unfiltered set, and the ids are also checked locally after the listing
	// so the result cannot depend on how the server narrows the
	// contactGroupIds query parameter.
	idsConfigured := !state.Ids.IsNull() && !state.Ids.IsUnknown()
	var idsFilter *[]string
	ids := contactGroupConfiguredListValues(state.Ids)
	if len(ids) > 0 {
		idsFilter = &ids
	}

	items, err := contactGroupsList(ctx, d.Meta(), idsFilter, contactGroupStringValuePtr(state.Name), contactGroupStringValuePtr(state.Workspace), nil)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", contactGroupsDataSourceTypeName, contactGroupsListAction),
			err.Error(),
		)
		return
	}

	result := make([]map[string]interface{}, 0, len(items))
	for _, object := range items {
		if nameRegex != nil && !nameRegex.MatchString(contactGroupObjectName(object)) {
			continue
		}
		if idsConfigured && !contactGroupIdsInclude(ids, contactGroupObjectID(object)) {
			continue
		}
		result = append(result, object)
	}

	objects, groupIds, records := contactGroupsStateFromObjects(result)

	idsList, diags := types.ListValueFrom(ctx, types.StringType, groupIds)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.Id = types.StringValue(helper.DataResourceIdHash([]string{
		contactGroupJoinValues(ids),
		state.NameRegex.ValueString(),
		state.Name.ValueString(),
		state.Workspace.ValueString(),
	}))
	state.Ids = idsList
	state.Groups = objects
	if err := contactGroupsWriteOutputFile(state.OutputFile, records); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", contactGroupsDataSourceTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// contactGroupsStateFromObjects converts the ListContactGroups entries into
// the data source object list, the id list, and the raw records kept for
// output_file.
func contactGroupsStateFromObjects(items []map[string]interface{}) ([]contactGroupsObjectModel, []string, []map[string]interface{}) {
	objects := make([]contactGroupsObjectModel, 0, len(items))
	groupIds := make([]string, 0, len(items))
	records := make([]map[string]interface{}, 0, len(items))
	for _, object := range items {
		id := contactGroupObjectID(object)
		groupIds = append(groupIds, id)
		objects = append(objects, contactGroupsObjectModel{
			ContactGroupId: types.StringValue(id),
			Name:           contactGroupString(object["name"]),
			Contacts:       contactGroupStringList(object, "contactIds"),
			Workspace:      contactGroupString(object["workspace"]),
		})
		records = append(records, object)
	}
	return objects, groupIds, records
}

// contactGroupIdsInclude reports whether the listed group id is one of the
// configured ids, so a configured ids filter always yields an intersection
// even when the server-side narrowing is looser than requested.
func contactGroupIdsInclude(ids []string, id string) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// contactGroupConfiguredListValues extracts the known strings of a
// types.List, skipping null or unknown elements.
func contactGroupConfiguredListValues(value types.List) []string {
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

func contactGroupJoinValues(values []string) string {
	result := ""
	for i, v := range values {
		if i > 0 {
			result += ","
		}
		result += v
	}
	return result
}

// contactGroupObjectName extracts the string name of one ListContactGroups
// entry.
func contactGroupObjectName(object map[string]interface{}) string {
	s, _ := object["name"].(string)
	return s
}

func contactGroupsWriteOutputFile(output types.String, records []map[string]interface{}) error {
	if output.IsNull() || output.IsUnknown() || output.ValueString() == "" {
		return nil
	}
	return helper.WriteToFile(output.ValueString(), records)
}
