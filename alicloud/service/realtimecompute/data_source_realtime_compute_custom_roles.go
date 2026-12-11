// Framework data source for alicloud_realtime_compute_custom_roles.
// Object-valued attributes use list of object types to stay compatible with Terraform Plugin Protocol 5.
package realtimecompute

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const customRolesTypeName = "alicloud_realtime_compute_custom_roles"

// customRolesReadTimeout bounds the single ListCustomRoles request of one data source read. The
// list endpoint has no pagination, so one response carries the complete collection.
const customRolesReadTimeout = 5 * time.Minute

var (
	_ datasource.DataSource              = &customRolesDataSource{}
	_ datasource.DataSourceWithConfigure = &customRolesDataSource{}
)

func NewCustomRolesDataSource() datasource.DataSource {
	return &customRolesDataSource{}
}

type customRolesDataSource struct {
	fwadapt.DataSourceBase
}

type customRolesModel struct {
	Id        types.String `tfsdk:"id"`
	Workspace types.String `tfsdk:"workspace"`
	Namespace types.String `tfsdk:"namespace"`
	NameRegex types.String `tfsdk:"name_regex"`
	Names     types.List   `tfsdk:"names"`
	Roles     types.List   `tfsdk:"roles"`
}

var customRolesAttrTypes = map[string]attr.Type{
	"role_id":     types.StringType,
	"role_name":   types.StringType,
	"pre_defined": types.BoolType,
	"description": types.StringType,
	"created_at":  types.Int64Type,
	"modified_at": types.Int64Type,
}

var customRolesObjType = types.ObjectType{AttrTypes: customRolesAttrTypes}

func (d *customRolesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = customRolesTypeName
}

func (d *customRolesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of custom roles of a Realtime Compute namespace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from `workspace`, `namespace` and the filters so that it stays stable across refreshes.",
			},
			"workspace": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					customRoleWorkspaceValidator{},
				},
				Description: "The ID of the Realtime Compute workspace that owns the namespace. This value is sent as the `workspace` request header. For a workspace created by `alicloud_realtime_compute_vvp_instance`, use its `resource_id` attribute, not its `id`.",
			},
			"namespace": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					vvpNamespaceNameValidator{},
				},
				Description: "The name of the project namespace whose custom roles are listed.",
			},
			"name_regex": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					vvpNamespacesNameRegexValidator{},
				},
				Description: "A regex string to filter results by role name. The filter is applied on the provider side because `ListCustomRoles` accepts no filter parameters.",
			},
			"names": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "A list of role names that match the configured filters.",
			},
			"roles": schema.ListAttribute{
				ElementType: customRolesObjType,
				Computed:    true,
				Description: "A list of custom roles that match the configured filters. Each element carries the fields `ListCustomRoles` reports; it does not contain policy details, which are available through `alicloud_realtime_compute_custom_role`.",
			},
		},
	}
}

func (d *customRolesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model customRolesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspace := model.Workspace.ValueString()
	if err := validateCustomRoleWorkspace(workspace); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("workspace"), "Reading "+customRolesTypeName+": invalid workspace", err.Error())
		return
	}
	namespace := model.Namespace.ValueString()
	if err := validateVvpNamespaceName(namespace); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("namespace"), "Reading "+customRolesTypeName+": invalid namespace", err.Error())
		return
	}
	if model.NameRegex.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("name_regex"),
			"Reading "+customRolesTypeName+": name_regex is not known yet",
			"name_regex must be known before custom roles can be read; no ListCustomRoles request was sent. Apply the configuration that defines name_regex and read the data source again.",
		)
		return
	}

	var nameRegex *regexp.Regexp
	if value := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && value != "" {
		compiled, err := regexp.Compile(value)
		if err != nil {
			resp.Diagnostics.AddError("Reading "+customRolesTypeName+": invalid name_regex", err.Error())
			return
		}
		nameRegex = compiled
	}

	rows, err := customRoleList(ctx, customRoleTransportFrom(d.Meta()), workspace, namespace, customRolesReadTimeout)
	if err != nil {
		resp.Diagnostics.AddError("Reading "+customRolesTypeName+": calling ListCustomRoles", customRoleErrorMessage(err))
		return
	}

	names := make([]attr.Value, 0, len(rows))
	elements := make([]attr.Value, 0, len(rows))
	for index, row := range rows {
		roleName, present, fieldErr := customRoleStringField(row, "roleName")
		if fieldErr != nil {
			resp.Diagnostics.AddError("Reading "+customRolesTypeName+": decoding ListCustomRoles", fmt.Sprintf("row %d: %s", index, fieldErr))
			return
		}
		if !present || roleName == "" {
			resp.Diagnostics.AddError("Reading "+customRolesTypeName+": decoding ListCustomRoles", fmt.Sprintf("row %d has no readable roleName", index))
			return
		}
		if nameRegex != nil && !nameRegex.MatchString(roleName) {
			continue
		}
		element, buildErr := customRolesObject(row)
		if buildErr != nil {
			resp.Diagnostics.AddError("Reading "+customRolesTypeName+": decoding ListCustomRoles", fmt.Sprintf("row %d: %s", index, buildErr))
			return
		}
		names = append(names, types.StringValue(roleName))
		elements = append(elements, element)
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		workspace,
		namespace,
		model.NameRegex.ValueString(),
	}))
	model.Names = types.ListValueMust(types.StringType, names)
	model.Roles = types.ListValueMust(customRolesObjType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func customRolesObject(row map[string]interface{}) (attr.Value, error) {
	roleID, present, err := customRoleStringField(row, "roleId")
	if err != nil {
		return nil, err
	}
	if !present || roleID == "" {
		return nil, fmt.Errorf("the role has no readable roleId")
	}
	roleName, _, err := customRoleStringField(row, "roleName")
	if err != nil {
		return nil, err
	}
	description, present, err := customRoleStringField(row, "description")
	if err != nil {
		return nil, err
	}
	descriptionValue := types.StringValue("")
	if present {
		descriptionValue = types.StringValue(description)
	}
	preDefined, _, err := customRoleBoolField(row, "preDefined")
	if err != nil {
		return nil, err
	}
	createdAt, _, err := customRoleInt64Field(row, "createdAt")
	if err != nil {
		return nil, err
	}
	modifiedAt, _, err := customRoleInt64Field(row, "modifiedAt")
	if err != nil {
		return nil, err
	}
	object, diags := types.ObjectValue(customRolesAttrTypes, map[string]attr.Value{
		"role_id":     types.StringValue(roleID),
		"role_name":   types.StringValue(roleName),
		"pre_defined": preDefined,
		"description": descriptionValue,
		"created_at":  createdAt,
		"modified_at": modifiedAt,
	})
	if diags.HasError() {
		return nil, fmt.Errorf("building the role element: %v", diags)
	}
	return object, nil
}
