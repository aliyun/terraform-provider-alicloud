package esa

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const routineEnvironmentVariablesDataSourceTypeName = "alicloud_esa_routine_environment_variables"

const routineEnvironmentVariablesDataSourceReadTimeout = 5 * time.Minute

// routineEnvironmentVariablesDataSourceItemAttrTypes is declared in this file so
// the documentation consistency checker can resolve the map element fields.
var routineEnvironmentVariablesDataSourceItemAttrTypes = map[string]attr.Type{
	"type":  types.StringType,
	"value": types.StringType,
}

var (
	_ datasource.DataSource              = &routineEnvironmentVariablesDataSource{}
	_ datasource.DataSourceWithConfigure = &routineEnvironmentVariablesDataSource{}
)

func NewRoutineEnvironmentVariablesDataSource() datasource.DataSource {
	return &routineEnvironmentVariablesDataSource{}
}

type routineEnvironmentVariablesDataSource struct {
	fwadapt.DataSourceBase
}

type routineEnvironmentVariablesDataSourceModel struct {
	Id                   types.String `tfsdk:"id"`
	Env                  types.String `tfsdk:"env"`
	RoutineName          types.String `tfsdk:"routine_name"`
	Keyword              types.String `tfsdk:"keyword"`
	EnvironmentVariables types.Map    `tfsdk:"environment_variables"`
	Count                types.Int64  `tfsdk:"environment_variable_count"`
}

func (d *routineEnvironmentVariablesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = routineEnvironmentVariablesDataSourceTypeName
}

func (d *routineEnvironmentVariablesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the environment variables of an ESA Routine environment.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"routine_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the Routine.",
			},
			"env": schema.StringAttribute{
				Required:    true,
				Description: "The environment name. Valid values: `production` and `staging`.",
				Validators: []validator.String{
					stringvalidator.OneOf("production", "staging"),
				},
			},
			"keyword": schema.StringAttribute{
				Optional:    true,
				Description: "A keyword to filter environment variables by name, case insensitive.",
			},
			"environment_variables": schema.MapAttribute{
				Computed:    true,
				Sensitive:   true,
				ElementType: types.ObjectType{AttrTypes: routineEnvironmentVariablesDataSourceItemAttrTypes},
				Description: "The environment variables. The map key is the variable name and the value contains the " +
					"variable `type` (`plain_text` or `secret_text`) and `value`.",
			},
			"environment_variable_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of environment variables returned.",
			},
		},
	}
}

func (d *routineEnvironmentVariablesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config routineEnvironmentVariablesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	routineName := config.RoutineName.ValueString()
	env := config.Env.ValueString()
	keyword := config.Keyword.ValueString()

	opCtx, cancel := context.WithTimeout(ctx, routineEnvironmentVariablesDataSourceReadTimeout)
	defer cancel()

	vars, err := routineEnvironmentVariablesList(opCtx, d.Meta(), routineName, env, keyword)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", routineEnvironmentVariablesDataSourceTypeName),
			errs.WrapErrorf(err, "Reading %s", routineEnvironmentVariablesDataSourceTypeName).Error(),
		)
		return
	}

	config.Id = types.StringValue(routineEnvironmentVariablesId(routineName, env))
	config.EnvironmentVariables = routineEnvironmentVariablesFromAPI(vars)
	config.Count = types.Int64Value(int64(len(vars)))
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
