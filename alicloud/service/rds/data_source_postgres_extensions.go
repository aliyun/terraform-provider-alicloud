package rds

import (
	"context"
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const postgresExtensionsDataSourceTypeName = "alicloud_rds_postgres_extensions"

var (
	_ datasource.DataSource                   = &postgresExtensionsDataSource{}
	_ datasource.DataSourceWithConfigure      = &postgresExtensionsDataSource{}
	_ datasource.DataSourceWithValidateConfig = &postgresExtensionsDataSource{}
)

func NewPostgresExtensionsDataSource() datasource.DataSource {
	return &postgresExtensionsDataSource{}
}

type postgresExtensionsDataSource struct {
	fwadapt.DataSourceBase
}

type postgresExtensionsDataSourceModel struct {
	Id                    types.String `tfsdk:"id"`
	DBInstanceID          types.String `tfsdk:"db_instance_id"`
	DBName                types.String `tfsdk:"db_name"`
	Names                 types.List   `tfsdk:"names"`
	InstalledExtensions   types.List   `tfsdk:"installed_extensions"`
	UninstalledExtensions types.List   `tfsdk:"uninstalled_extensions"`
}

type postgresExtensionsObjectModel struct {
	Category         types.String `tfsdk:"category"`
	Comment          types.String `tfsdk:"comment"`
	DefaultVersion   types.String `tfsdk:"default_version"`
	InstalledVersion types.String `tfsdk:"installed_version"`
	Name             types.String `tfsdk:"name"`
	Owner            types.String `tfsdk:"owner"`
	Priority         types.String `tfsdk:"priority"`
	Requires         types.String `tfsdk:"requires"`
	Uid              types.String `tfsdk:"uid"`
}

var postgresExtensionsObjectAttrTypes = map[string]attr.Type{
	"category":          types.StringType,
	"comment":           types.StringType,
	"default_version":   types.StringType,
	"installed_version": types.StringType,
	"name":              types.StringType,
	"owner":             types.StringType,
	"priority":          types.StringType,
	"requires":          types.StringType,
	"uid":               types.StringType,
}

func (d *postgresExtensionsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = postgresExtensionsDataSourceTypeName
}

func (d *postgresExtensionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all extensions in one RDS PostgreSQL database.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The data source ID, in the format `<db_instance_id>:<db_name>`.",
			},
			"db_instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The RDS PostgreSQL instance ID.",
			},
			"db_name": schema.StringAttribute{
				Required:    true,
				Description: "The target database name.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The names of all installed and uninstalled extensions returned by the API.",
			},
			// The provider serves Framework data sources over protocol v5, which
			// cannot represent nested attributes. A plain object list keeps both
			// extension lists compatible with the production provider server.
			"installed_extensions": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: postgresExtensionsObjectAttrTypes},
				Description: "The extensions installed in the target database.",
			},
			"uninstalled_extensions": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: postgresExtensionsObjectAttrTypes},
				Description: "The extensions not installed in the target database.",
			},
		},
	}
}

func (d *postgresExtensionsDataSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	var config postgresExtensionsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(validatePostgresExtensionIdentifier("db_instance_id", config.DBInstanceID, false)...)
	resp.Diagnostics.Append(validatePostgresExtensionIdentifier("db_name", config.DBName, false)...)
}

func (d *postgresExtensionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model postgresExtensionsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	resp.Diagnostics.Append(validatePostgresExtensionIdentifier("db_instance_id", model.DBInstanceID, true)...)
	resp.Diagnostics.Append(validatePostgresExtensionIdentifier("db_name", model.DBName, true)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if d.Meta() == nil {
		resp.Diagnostics.AddError("Provider Meta Not Injected", "The PostgreSQL extensions data source did not receive the provider client. Please report this issue to the provider developers.")
		return
	}
	response, err := postgresExtensionRequest(ctx, d.Meta(), "DescribePostgresExtensions", map[string]interface{}{
		"DBInstanceId": model.DBInstanceID.ValueString(),
		"DBName":       model.DBName.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Reading alicloud_rds_postgres_extensions: calling DescribePostgresExtensions", err.Error())
		return
	}
	installed, installedNames, err := flattenPostgresExtensions(response, "InstalledExtensions")
	if err != nil {
		resp.Diagnostics.AddError("Reading alicloud_rds_postgres_extensions: invalid DescribePostgresExtensions response", err.Error())
		return
	}
	uninstalled, uninstalledNames, err := flattenPostgresExtensions(response, "UninstalledExtensions")
	if err != nil {
		resp.Diagnostics.AddError("Reading alicloud_rds_postgres_extensions: invalid DescribePostgresExtensions response", err.Error())
		return
	}
	names := make([]string, 0, len(installedNames)+len(uninstalledNames))
	names = append(names, installedNames...)
	names = append(names, uninstalledNames...)
	namesValue, diagnostics := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	objectType := types.ObjectType{AttrTypes: postgresExtensionsObjectAttrTypes}
	installedValue, diagnostics := types.ListValueFrom(ctx, objectType, installed)
	resp.Diagnostics.Append(diagnostics...)
	uninstalledValue, diagnostics := types.ListValueFrom(ctx, objectType, uninstalled)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Names = namesValue
	model.Id = types.StringValue(strings.Join([]string{model.DBInstanceID.ValueString(), model.DBName.ValueString()}, ":"))
	model.InstalledExtensions = installedValue
	model.UninstalledExtensions = uninstalledValue
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func flattenPostgresExtensions(response map[string]interface{}, field string) ([]postgresExtensionsObjectModel, []string, error) {
	rawExtensions, ok := response[field].([]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("DescribePostgresExtensions response is missing a valid `%s` list", field)
	}
	extensions := make([]postgresExtensionsObjectModel, 0, len(rawExtensions))
	names := make([]string, 0, len(rawExtensions))
	for _, raw := range rawExtensions {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			return nil, nil, fmt.Errorf("`%s` contains an invalid entry", field)
		}
		name, ok := entry["Name"].(string)
		if !ok || name == "" {
			return nil, nil, fmt.Errorf("`%s` entry is missing `Name`", field)
		}
		extensions = append(extensions, postgresExtensionsObjectModel{
			Category:         postgresExtensionsString(entry["Category"]),
			Comment:          postgresExtensionsString(entry["Comment"]),
			DefaultVersion:   postgresExtensionsString(entry["DefaultVersion"]),
			InstalledVersion: postgresExtensionsString(entry["InstalledVersion"]),
			Name:             types.StringValue(name),
			Owner:            postgresExtensionsString(entry["Owner"]),
			Priority:         postgresExtensionsString(entry["Priority"]),
			Requires:         postgresExtensionsString(entry["Requires"]),
			Uid:              postgresExtensionsString(entry["Uid"]),
		})
		names = append(names, name)
	}
	return extensions, names, nil
}

func postgresExtensionsString(value interface{}) types.String {
	text, ok := value.(string)
	if !ok || text == "" {
		return types.StringNull()
	}
	return types.StringValue(text)
}
